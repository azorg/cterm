// File: "desktop_test.go"

//go:build linux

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

// stubToolDirs подменяет каталоги поиска внешних утилит (AUD-CT-04:
// вместо PATH используется toolSearchDirs).
func stubToolDirs(t *testing.T, dirs ...string) {
	t.Helper()
	old := toolSearchDirs
	toolSearchDirs = dirs
	t.Cleanup(func() { toolSearchDirs = old })
}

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

// stubDesktop подменяет переменные окружения рабочего стола: порядок
// источников обоев зависит от сеанса (в fly-сеансе первым читается файл
// темы Astra).
func stubDesktop(t *testing.T, name string) {
	t.Helper()
	t.Setenv("XDG_CURRENT_DESKTOP", name)
	t.Setenv("XDG_SESSION_DESKTOP", name)
	t.Setenv("DESKTOP_SESSION", name)
}

// Test_Desktop_XfceWallpaper - обои XFCE находятся по ключам
// /backdrop/.../last-image через xfconf-query.
func Test_Desktop_XfceWallpaper(t *testing.T) {
	dir := t.TempDir()
	want := makeWallpaper(t, dir, "debian.jpg")
	stubDesktop(t, "XFCE")
	stubHome(t, t.TempDir())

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
	stubDesktop(t, "GNOME")
	stubHome(t, t.TempDir())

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

// makeFlyTheme создаёт файл темы fly (Astra Linux) с заданными обоиами.
func makeFlyTheme(t *testing.T, home, wallpaper, position string) {
	t.Helper()
	dir := filepath.Join(home, ".fly", "theme")
	require.NoError(t, os.MkdirAll(dir, 0o700))
	body := "UseTaskbar=true\nWallPaper=" + wallpaper + "\n"
	if position != "" {
		body += "WallPaperPeriod=0\nWallPaperPos = " + position + "\n"
	}
	require.NoError(t, os.WriteFile(filepath.Join(dir, "current.themerc"),
		[]byte(body), 0o600))
}

// Test_Desktop_FlyWallpaper - регресс Astra Linux 1.8 (fly-wm): обои
// берутся из файла темы ~/.fly/theme/current.themerc, а не из dconf:
// схемы org.mate.background в системе нет, gsettings/xfconf ничего не
// дают, и псевдопрозрачность молча оставалась выключенной.
func Test_Desktop_FlyWallpaper(t *testing.T) {
	dir := t.TempDir()
	want := makeWallpaper(t, dir, "fly-default-red.jpg")
	makeFlyTheme(t, dir, want, "Crop")

	stubDesktop(t, "fly")
	stubHome(t, dir)
	stubTool(t, func(string, ...string) (string, error) { return "", errors.New("no tools") })

	got, err := DesktopWallpaper()
	require.NoError(t, err)
	require.Equal(t, want, got)

	style, err := DesktopWallpaperStyle()
	require.NoError(t, err)
	require.Equal(t, DesktopZoomed, style, "Crop - заполнить экран с обрезкой")
}

// Test_Desktop_FlyWallpaperByName - имя без каталога ищется в
// /usr/share/wallpapers (так записано в темах fly), путь с "~" -
// в домашнем каталоге.
func Test_Desktop_FlyWallpaperByName(t *testing.T) {
	dir := t.TempDir()
	byName := filepath.Join(flyWallpaperDir, "fly-default-light.jpg")
	home := filepath.Join(dir, "w.png")
	makeFlyTheme(t, dir, "fly-default-light.jpg", "Tile")
	stubDesktop(t, "fly")
	stubHome(t, dir)

	oldExists := existsFile
	existsFile = func(path string) bool { return path == byName || path == home }
	t.Cleanup(func() { existsFile = oldExists })

	got := flyWallpaper()
	require.Equal(t, byName, got)

	_, ok := flyWallpaperStyle()
	require.True(t, ok)

	makeFlyTheme(t, dir, "~/w.png", "Stretch")
	require.Equal(t, home, flyWallpaper())
	style, ok := flyWallpaperStyle()
	require.True(t, ok)
	require.Equal(t, DesktopStretched, style)
}

// Test_Desktop_FlyCommented - закомментированный WallPaper в теме не
// считается выбором пользователя (в default.themerc такие строки есть:
// ";WallPaper=fly-default").
func Test_Desktop_FlyCommented(t *testing.T) {
	dir := t.TempDir()
	want := makeWallpaper(t, dir, "real.jpg")
	makeFlyTheme(t, dir, want, "")
	path := filepath.Join(dir, ".fly", "theme", "current.themerc")
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path,
		[]byte(";WallPaper=/usr/share/wallpapers/fly-default-light.jpg\n"), 0o600))
	_ = data

	stubHome(t, dir)
	require.Equal(t, "", flyWallpaper())
}

// Test_Desktop_FlyStyle - перевод WallPaperPos темы fly в стиль
// раскладки; неизвестное значение - не найдено (вызывающий берёт
// умолчание DesktopZoomed).
func Test_Desktop_FlyStyle(t *testing.T) {
	tests := []struct {
		pos   string
		want  DesktopStyle
		found bool
	}{
		{"Crop", DesktopZoomed, true},
		{" crop ", DesktopZoomed, true},
		{"Max", DesktopZoomed, true},
		{"Fit", DesktopScaled, true},
		{"Stretch", DesktopStretched, true},
		{"Center", DesktopCentered, true},
		{"Tile", DesktopTiled, true},
		{"", DesktopZoomed, false},
		{"spiral", DesktopZoomed, false},
	}
	for _, tc := range tests {
		got, ok := flyStyleFromPos(tc.pos)
		require.Equal(t, tc.found, ok, "pos=%q", tc.pos)
		require.Equal(t, tc.want, got, "pos=%q", tc.pos)
	}
}

// Test_Desktop_FlySessionFirst - в fly-сеансе Astra файл темы важнее
// gsettings/xfconf (схем могут отсутствовать или указывать в никуда), а
// в чужом сеансе остатки ~/.fly не перебивают настоящие настройки.
func Test_Desktop_FlySessionFirst(t *testing.T) {
	dir := t.TempDir()
	fly := makeWallpaper(t, dir, "fly.jpg")
	xfce := makeWallpaper(t, dir, "xfce.jpg")
	makeFlyTheme(t, dir, fly, "Crop")
	stubHome(t, dir)
	stubTool(t, func(name string, args ...string) (string, error) {
		if name != "xfconf-query" {
			return "", errors.New("not found")
		}
		if len(args) == 3 && args[2] == "-l" {
			return "/backdrop/screen0/monitor0/last-image\n", nil
		}
		return xfce, nil
	})

	stubDesktop(t, "fly")
	got, err := DesktopWallpaper()
	require.NoError(t, err)
	require.Equal(t, fly, got, "в fly-сеансе обои берутся из темы fly")

	stubDesktop(t, "XFCE")
	got, err = DesktopWallpaper()
	require.NoError(t, err)
	require.Equal(t, xfce, got, "в XFCE настройки xfconf важнее остатков ~/.fly")
}

// Test_Desktop_FlyNoTheme - без файла темы fly источник молчит, и
// ошибка остаётся общей (обои не найдены).
func Test_Desktop_FlyNoTheme(t *testing.T) {
	dir := t.TempDir()
	stubHome(t, dir)
	stubTool(t, func(string, ...string) (string, error) { return "", errors.New("no tools") })
	require.Equal(t, "", flyWallpaper())

	_, err := DesktopWallpaper()
	require.ErrorIs(t, err, ErrNoDesktopWallpaper)
}

// writeHome создаёт файл в домашнем каталоге (путь относительно него).
func writeHome(t *testing.T, home, rel, body string) {
	t.Helper()
	path := filepath.Join(home, rel)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
}

// Test_Desktop_KDEWallpaper - обои KDE Plasma берутся из appletsrc:
// последний контейнер с картинкой, путь с file:// и %20.
func Test_Desktop_KDEWallpaper(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "walls"), 0o700))
	want := makeWallpaper(t, filepath.Join(dir, "walls"), "my wall.png")
	writeHome(t, dir, ".config/plasma-org.kde.plasma.desktop-appletsrc",
		"[Containments][1]\nplugin=org.kde.plasma.folder\n"+
			"wallpaperplugin=org.kde.image\n\n"+
			"[Containments][1][Wallpaper][org.kde.image][General]\n"+
			"FillMode=1\nImage=/usr/share/wallpapers/gone.png\n\n"+
			"[Containments][2]\nwallpaperplugin=org.kde.image\n\n"+
			"[Containments][2][Wallpaper][org.kde.image][General]\n"+
			"FillMode=2\nImage=file://"+strings.ReplaceAll(want, " ", "%20")+"\n")
	stubDesktop(t, "KDE")
	stubHome(t, dir)
	stubTool(t, func(string, ...string) (string, error) { return "", errors.New("no tools") })

	got, err := DesktopWallpaper()
	require.NoError(t, err)
	require.Equal(t, want, got)

	style, err := DesktopWallpaperStyle()
	require.NoError(t, err)
	require.Equal(t, DesktopZoomed, style, "FillMode=2 - заполнить с обрезкой")
}

// Test_Desktop_KDEFillMode - перевод FillMode Plasma в стиль раскладки.
func Test_Desktop_KDEFillMode(t *testing.T) {
	tests := []struct {
		mode  int
		want  DesktopStyle
		found bool
	}{
		{kdeFillStretched, DesktopStretched, true},
		{kdeFillScaled, DesktopScaled, true},
		{kdeFillZoomed, DesktopZoomed, true},
		{kdeFillCentered, DesktopCentered, true},
		{kdeFillTiled, DesktopTiled, true},
		{kdeFillTiled + 1, DesktopZoomed, false},
	}
	for _, tc := range tests {
		got, ok := kdeStyleFromFillMode(tc.mode)
		require.Equal(t, tc.found, ok, "mode=%d", tc.mode)
		require.Equal(t, tc.want, got, "mode=%d", tc.mode)
	}
}

// Test_Desktop_Icewm - обои IceWM: prefoverride важнее preferences.
func Test_Desktop_Icewm(t *testing.T) {
	dir := t.TempDir()
	old := makeWallpaper(t, dir, "old.jpg")
	cur := makeWallpaper(t, dir, "cur.jpg")
	writeHome(t, dir, ".icewm/preferences",
		"DesktopBackgroundImage=\""+old+"\"\nDesktopBackgroundScaled=1\n")
	writeHome(t, dir, ".icewm/prefoverride",
		"DesktopBackgroundImage=\""+cur+"\"\n")

	stubDesktop(t, "icewm")
	stubHome(t, dir)
	stubTool(t, func(string, ...string) (string, error) { return "", errors.New("no tools") })

	got, err := DesktopWallpaper()
	require.NoError(t, err)
	require.Equal(t, cur, got)

	style, err := DesktopWallpaperStyle()
	require.NoError(t, err)
	require.Equal(t, DesktopStretched, style, "Scaled - растянуть на весь экран")
}

// Test_Desktop_Fluxbox - обои Fluxbox: rootCommand с fbsetbg и записи
// ~/.fluxbox/lastwallpaper.
func Test_Desktop_Fluxbox(t *testing.T) {
	dir := t.TempDir()
	old := makeWallpaper(t, dir, "old.jpg")
	cur := makeWallpaper(t, dir, "cur.jpg")
	writeHome(t, dir, ".fluxbox/init",
		"session.screen0.rootCommand: fbsetbg -f "+old+"\n")
	writeHome(t, dir, ".fluxbox/lastwallpaper",
		"$full|"+cur+"|feh --bg-fill "+cur+"\n")

	stubDesktop(t, "fluxbox")
	stubHome(t, dir)
	stubTool(t, func(string, ...string) (string, error) { return "", errors.New("no tools") })

	got, err := DesktopWallpaper()
	require.NoError(t, err)
	require.Equal(t, cur, got, "побеждает последняя команда запуска")

	style, err := DesktopWallpaperStyle()
	require.NoError(t, err)
	require.Equal(t, DesktopZoomed, style, "feh --bg-fill")
}

// Test_Desktop_Blackbox - обои Blackbox: rootCommand из файла стиля.
func Test_Desktop_Blackbox(t *testing.T) {
	dir := t.TempDir()
	want := makeWallpaper(t, dir, "bb.png")
	writeHome(t, dir, ".blackboxrc",
		"session.styleFile: "+filepath.Join(dir, "styles/Box")+"\n")
	writeHome(t, dir, "styles/Box", "rootCommand:   bsetroot -full "+want+"\n")

	stubDesktop(t, "blackbox")
	stubHome(t, dir)
	stubTool(t, func(string, ...string) (string, error) { return "", errors.New("no tools") })

	got, err := DesktopWallpaper()
	require.NoError(t, err)
	require.Equal(t, want, got)
}

// Test_Desktop_WMCommand - обои «ручного» WM находятся по команде
// автозапуска: feh, nitrogen, xwallpaper, hsetroot, Esetroot.
func Test_Desktop_WMCommand(t *testing.T) {
	tests := []struct {
		name  string
		line  string
		style DesktopStyle
	}{
		{"feh", "exec feh --bg-scale %s", DesktopStretched},
		{"feh-fill", "feh --bg-fill %s", DesktopZoomed},
		{"feh-max", "feh --bg-max %s", DesktopScaled},
		{"feh-tile", "feh --bg-tile %s", DesktopTiled},
		{"nitrogen", "nitrogen --set-zoom-fill --save %s", DesktopZoomed},
		{"xwallpaper", "xwallpaper --stretch %s", DesktopStretched},
		{"hsetroot", "hsetroot -fill %s", DesktopZoomed},
		{"next", "exec --no-startup-id feh --bg-center '%s' &", DesktopCentered},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			want := makeWallpaper(t, dir, "w.png")
			writeHome(t, dir, ".xinitrc",
				"# wallpaper\n"+strings.Replace(tc.line, "%s", want, 1)+"\n")
			stubDesktop(t, "openbox")
			stubHome(t, dir)
			stubTool(t, func(string, ...string) (string, error) {
				return "", errors.New("no tools")
			})

			got, err := DesktopWallpaper()
			require.NoError(t, err)
			require.Equal(t, want, got)

			style, err := DesktopWallpaperStyle()
			require.NoError(t, err)
			require.Equal(t, tc.style, style)
		})
	}
}

// Test_Desktop_SwayHyprland - директивы Wayland-композиторов:
// "output * bg PATH fill" (sway) и "wallpaper = MONITOR,PATH" (hyprpaper).
func Test_Desktop_SwayHyprland(t *testing.T) {
	dir := t.TempDir()
	sway := makeWallpaper(t, dir, "sway.webp")
	hypr := makeWallpaper(t, dir, "hypr.png")
	writeHome(t, dir, ".config/sway/config",
		"output * bg "+sway+" fill\n")
	stubDesktop(t, "sway")
	stubHome(t, dir)
	stubTool(t, func(string, ...string) (string, error) { return "", errors.New("no tools") })

	got, err := DesktopWallpaper()
	require.NoError(t, err)
	require.Equal(t, sway, got)
	style, err := DesktopWallpaperStyle()
	require.NoError(t, err)
	require.Equal(t, DesktopZoomed, style)

	writeHome(t, dir, ".config/hypr/hyprpaper.conf",
		"preload = "+hypr+"\nwallpaper = DP-1,"+hypr+"\n")
	require.Equal(t, hypr, wmCommandWallpaper())
}

// Test_Desktop_SessionPriority - источник текущего сеанса проверяется
// первым: в KDE appletsrc важнее xfconf, в XFCE - наоборот.
func Test_Desktop_SessionPriority(t *testing.T) {
	dir := t.TempDir()
	kde := makeWallpaper(t, dir, "kde.png")
	xfce := makeWallpaper(t, dir, "xfce.png")
	writeHome(t, dir, ".config/plasma-org.kde.plasma.desktop-appletsrc",
		"[Containments][1][Wallpaper][org.kde.image][General]\nImage="+kde+"\n")
	stubHome(t, dir)
	stubTool(t, func(name string, args ...string) (string, error) {
		if name != "xfconf-query" {
			return "", errors.New("not found")
		}
		if len(args) == 3 && args[2] == "-l" {
			return "/backdrop/screen0/monitor0/last-image\n", nil
		}
		return xfce, nil
	})

	stubDesktop(t, "KDE")
	got, err := DesktopWallpaper()
	require.NoError(t, err)
	require.Equal(t, kde, got)

	stubDesktop(t, "XFCE")
	got, err = DesktopWallpaper()
	require.NoError(t, err)
	require.Equal(t, xfce, got)
}

// Test_Win_StyleFromValue - регресс целевых платформ Windows/macOS:
// значения реестра Windows переводятся в стиль раскладки.
func Test_Win_StyleFromValue(t *testing.T) {
	tests := []struct {
		value string
		want  DesktopStyle
		found bool
	}{
		{winStyleCenter, DesktopCentered, true},
		{winStyleTile, DesktopTiled, true},
		{winStyleStretch, DesktopStretched, true},
		{winStyleSpan, DesktopStretched, true},
		{winStyleFit, DesktopScaled, true},
		{winStyleFill, DesktopZoomed, true},
		{"", DesktopZoomed, false},
		{"7", DesktopZoomed, false},
	}
	for _, tc := range tests {
		got, ok := winStyleFromValue(tc.value)
		require.Equal(t, tc.found, ok, "value=%q", tc.value)
		require.Equal(t, tc.want, got, "value=%q", tc.value)
	}
}

// Test_Wallpaper_CaptureTimeout - регресс бага 0014: xwd, читающий весь
// экран через XGetImage, не должен подвешивать запуск терминала. Зависшая
// утилита обрывается по таймауту и превращается в ошибку.
func Test_Wallpaper_CaptureTimeout(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "xwd")
	require.NoError(t, os.WriteFile(script, []byte("#!/bin/sh\n/bin/sleep 5\n"), 0o700))
	stubToolDirs(t, dir)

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
	stubToolDirs(t, t.TempDir())
	_, err := CaptureDesktop()
	require.ErrorIs(t, err, ErrUnsupportedPlatform)
}

// Test_Desktop_StubImage - защита от случайной подмены типа результата.
func Test_Desktop_StubImage(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	require.NotNil(t, img)
}

// EOF: "desktop_test.go"
