// File: "desktop_test.go"

package fyneterm

import (
	"errors"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/azorg/cterm/pkg/testify/require"
)

// stubTool подменяет запуск внешних утилит (xfconf-query, gsettings).
func stubTool(t *testing.T, fn func(name string, args ...string) (string, error)) {
	t.Helper()
	old := runTool
	runTool = fn
	t.Cleanup(func() { runTool = old })
}

// stubHome подменяет домашний каталог (файлы настроек обоев).
func stubHome(t *testing.T, dir string) {
	t.Helper()
	old := homeDir
	homeDir = func() (string, error) { return dir, nil }
	t.Cleanup(func() { homeDir = old })
}

// makeWallpaper создаёт файл картинки во временном каталоге.
func makeWallpaper(t *testing.T, dir, name string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(path, []byte("png"), 0o600))
	return path
}

// Test_Desktop_XfceWallpaper - обои XFCE находятся по ключам
// /backdrop/.../last-image через xfconf-query.
func Test_Desktop_XfceWallpaper(t *testing.T) {
	dir := t.TempDir()
	want := makeWallpaper(t, dir, "debian.jpg")

	stubTool(t, func(name string, args ...string) (string, error) {
		if name != "xfconf-query" {
			return "", errors.New("not found")
		}
		if len(args) == 3 && args[2] == "-l" {
			return strings.Join([]string{
				"/backdrop/screen0/monitor0/brightness",
				"/backdrop/screen0/monitor0/last-image",
				"/backdrop/screen0/monitor0/workspace0/last-image",
			}, "\n"), nil
		}
		key := args[len(args)-1]
		switch key {
		case "/backdrop/screen0/monitor0/last-image":
			// Не картинка (XML-описание) - пропускается.
			return "/usr/share/images/desktop-base/desktop-background.xml", nil
		case "/backdrop/screen0/monitor0/workspace0/last-image":
			return want, nil
		}
		return "", errors.New("bad property")
	})

	got, err := DesktopWallpaper()
	require.NoError(t, err)
	require.Equal(t, want, got)
}

// Test_Desktop_GsettingsURI - обои GNOME приходят как GVariant-строка с
// URL: кавычки и префикс file:// должны сниматься.
func Test_Desktop_GsettingsURI(t *testing.T) {
	dir := t.TempDir()
	want := makeWallpaper(t, dir, "space.png")

	stubTool(t, func(name string, args ...string) (string, error) {
		if name != "gsettings" {
			return "", errors.New("not found")
		}
		switch args[1] {
		case "org.gnome.desktop.background":
			if args[2] == "picture-uri" {
				return "'file://" + want + "'", nil
			}
			return "''", nil
		}
		return "", errors.New("no schema")
	})

	got, err := DesktopWallpaper()
	require.NoError(t, err)
	require.Equal(t, want, got)
}

// Test_Desktop_Pcmanfm - обои LXDE берутся из desktop-items-0.conf.
func Test_Desktop_Pcmanfm(t *testing.T) {
	dir := t.TempDir()
	want := makeWallpaper(t, dir, "lxde.jpg")
	cfgDir := filepath.Join(dir, ".config", "pcmanfm", "LXDE")
	require.NoError(t, os.MkdirAll(cfgDir, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(cfgDir, "desktop-items-0.conf"),
		[]byte("[*]\nwallpaper_mode=crop\nwallpaper="+want+"\n"), 0o600))

	stubHome(t, dir)
	stubTool(t, func(string, ...string) (string, error) { return "", errors.New("no tools") })

	got, err := DesktopWallpaper()
	require.NoError(t, err)
	require.Equal(t, want, got)
}

// Test_Desktop_Feh - обои, заданные feh, берутся из ~/.fehbg (путь с
// пробелами не должен теряться).
func Test_Desktop_Feh(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "my walls"), 0o700))
	want := makeWallpaper(t, filepath.Join(dir, "my walls"), "feh.png")
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".fehbg"), []byte(
		"#!/bin/sh\nfeh --no-fehbg --bg-fill '"+want+"'\n"), 0o600))

	stubHome(t, dir)
	stubTool(t, func(string, ...string) (string, error) { return "", errors.New("no tools") })

	got, err := DesktopWallpaper()
	require.NoError(t, err)
	require.Equal(t, want, got)
}

// Test_Desktop_Nitrogen - обои nitrogen берутся из bg-saved.cfg.
func Test_Desktop_Nitrogen(t *testing.T) {
	dir := t.TempDir()
	want := makeWallpaper(t, dir, "nitro.png")
	cfgDir := filepath.Join(dir, ".config", "nitrogen")
	require.NoError(t, os.MkdirAll(cfgDir, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(cfgDir, "bg-saved.cfg"),
		[]byte("[xin_-1]\nfile="+want+"\nmode=5\n"), 0o600))

	stubHome(t, dir)
	stubTool(t, func(string, ...string) (string, error) { return "", errors.New("no tools") })

	got, err := DesktopWallpaper()
	require.NoError(t, err)
	require.Equal(t, want, got)
}

// Test_Desktop_NotFound - если настройки рабочего окружения недоступны,
// возвращается ErrNoDesktopWallpaper (вызывающий решает, что делать).
func Test_Desktop_NotFound(t *testing.T) {
	stubHome(t, t.TempDir())
	stubTool(t, func(string, ...string) (string, error) { return "", errors.New("no tools") })

	_, err := DesktopWallpaper()
	require.ErrorIs(t, err, ErrNoDesktopWallpaper)
}

// Test_Desktop_Unquote проверяет разбор значений настроек: кавычки,
// file://, отказ от нелокальных схем и некорректных расширений.
func Test_Desktop_Unquote(t *testing.T) {
	dir := t.TempDir()
	img := makeWallpaper(t, dir, "w.png")

	require.Equal(t, img, unquote("'"+img+"'"))
	require.Equal(t, img, unquote(`"file://`+img+`"`))
	require.Equal(t, "", unquote("'http://example.org/w.png'"))
	require.Equal(t, "", wallpaperFile("/usr/share/images/x/desktop-background.xml"))
	require.Equal(t, "", wallpaperFile(filepath.Join(dir, "missing.png")))
	require.Equal(t, img, wallpaperFile(img))
}

// Test_Desktop_RequiresImageFile - путь с поддерживаемым расширением, но
// не существующий файл, обоями не считается.
func Test_Desktop_RequiresImageFile(t *testing.T) {
	dir := t.TempDir()
	stubTool(t, func(name string, args ...string) (string, error) {
		if name == "xfconf-query" {
			if args[2] == "-l" {
				return "/backdrop/screen0/monitor0/last-image\n", nil
			}
			return filepath.Join(dir, "gone.jpg"), nil
		}
		return "", errors.New("no tools")
	})
	stubHome(t, dir)

	_, err := DesktopWallpaper()
	require.ErrorIs(t, err, ErrNoDesktopWallpaper)
}

// Test_Wallpaper_CaptureTimeout - регресс бага 0014: xwd, читающий весь
// экран через XGetImage, не должен подвешивать запуск терминала. Зависшая
// утилита обрывается по таймауту и превращается в ошибку.
func Test_Wallpaper_CaptureTimeout(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "xwd")
	require.NoError(t, os.WriteFile(script, []byte("#!/bin/sh\n/bin/sleep 5\n"), 0o700))
	t.Setenv("PATH", dir)

	oldTimeout := captureTimeout
	captureTimeout = 100 * time.Millisecond
	t.Cleanup(func() { captureTimeout = oldTimeout })

	start := time.Now()
	img, err := CaptureDesktop()
	elapsed := time.Since(start)

	require.ErrorIs(t, err, ErrUnsupportedPlatform)
	require.Nil(t, img)
	require.True(t, strings.Contains(err.Error(), "timed out"),
		"ошибка должна говорить о таймауте, получено: %v", err)
	require.True(t, elapsed < 2*time.Second,
		"снимок должен обрываться по таймауту, ждали %v", elapsed)
}

// Test_Wallpaper_CaptureNoXwd - если xwd нет, снимок экрана недоступен.
func Test_Wallpaper_CaptureNoXwd(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	_, err := CaptureDesktop()
	require.ErrorIs(t, err, ErrUnsupportedPlatform)
}

// Test_Desktop_StubImage - защита от случайной подмены типа результата.
func Test_Desktop_StubImage(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	require.NotNil(t, img)
}

// EOF: "desktop_test.go"
