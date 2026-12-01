// File: "desktop_linux.go"

//go:build linux

package fyneterm

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// detectTimeout - предел ожидания внешней утилиты при поиске обоев
// (xfconf-query, gsettings). Зависшая утилита не должна задерживать
// запуск терминала.
const detectTimeout = 3 * time.Second

// Внешние операции вынесены в переменные: тесты подменяют их, не
// запуская настоящие утилиты и не трогая файловую систему пользователя.
var (
	// runTool выполняет утилиту и возвращает её stdout.
	runTool = func(name string, args ...string) (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), detectTimeout)
		defer cancel()
		out, err := exec.CommandContext(ctx, name, args...).Output()
		return string(out), err
	}
	// existsFile сообщает, есть ли обычный читаемый файл.
	existsFile = func(path string) bool {
		st, err := os.Stat(path)
		return err == nil && st.Mode().IsRegular()
	}
	// homeDir возвращает домашний каталог пользователя.
	homeDir = os.UserHomeDir
)

// wallpaperExts - расширения картинок, которые умеет декодировать
// пакет (image/png, image/jpeg, image/gif). SVG и XML-описания
// (desktop-background.xml) не годятся.
var wallpaperExts = map[string]bool{
	".png":  true,
	".jpg":  true,
	".jpeg": true,
	".gif":  true,
}

// DesktopWallpaper возвращает путь к файлу обоев рабочего стола.
//
// Нужен для псевдопрозрачности: подложкой должен быть ТОЛЬКО фон
// рабочего стола. Снимок экрана (CaptureDesktop) для этого не годится:
// в него попадают чужие окна, и при перетаскивании терминала подложка
// «замирает» вместе с их изображениями (баг cterm 0013).
//
// Источники перебираются в порядке распространённости: XFCE
// (xfconf-query), GNOME/MATE/Cinnamon (gsettings), LXDE/LXQt (pcmanfm),
// feh (~/.fehbg), nitrogen (bg-saved.cfg). Если ничего не найдено -
// ErrNoDesktopWallpaper: вызывающий решает, что делать (предупредить и
// остаться без псевдопрозрачности либо взять снимок экрана).
func DesktopWallpaper() (string, error) {
	for _, find := range []func() string{
		xfceWallpaper,
		gsettingsWallpaper,
		pcmanfmWallpaper,
		fehWallpaper,
		nitrogenWallpaper,
	} {
		if path := find(); path != "" {
			return path, nil
		}
	}
	return "", fmt.Errorf("%w", ErrNoDesktopWallpaper)
}

// xfceWallpaper ищет обои XFCE через xfconf-query.
//
// Канал xfce4-desktop хранит путь в ключах вида
// /backdrop/screen0/monitor0/workspace0/last-image (по ключу на монитор
// и рабочий стол); годятся также устаревшие monitor0/last-image.
func xfceWallpaper() string {
	out, err := runTool("xfconf-query", "-c", "xfce4-desktop", "-l")
	if err != nil {
		return ""
	}
	for _, key := range strings.Split(out, "\n") {
		key = strings.TrimSpace(key)
		if !strings.HasSuffix(key, "/last-image") {
			continue
		}
		val, err := runTool("xfconf-query", "-c", "xfce4-desktop", "-p", key)
		if err != nil {
			continue
		}
		if path := wallpaperFile(strings.TrimSpace(val)); path != "" {
			return path
		}
	}
	return ""
}

// gsettingsWallpaper ищет обои GNOME, MATE и Cinnamon.
//
// gsettings отдаёт GVariant-строку в кавычках, а GNOME - ещё и URL
// (file:///path). Значение может быть XML-описанием
// (desktop-background.xml) - такие пути отбрасываются.
func gsettingsWallpaper() string {
	for _, schema := range []struct {
		name string
		keys []string
	}{
		{"org.gnome.desktop.background", []string{"picture-uri", "picture-uri-dark"}},
		{"org.mate.background", []string{"picture-filename"}},
		{"org.cinnamon.desktop.background", []string{"picture-uri"}},
	} {
		for _, key := range schema.keys {
			val, err := runTool("gsettings", "get", schema.name, key)
			if err != nil {
				continue
			}
			if path := wallpaperFile(unquote(val)); path != "" {
				return path
			}
		}
	}
	return ""
}

// pcmanfmWallpaper ищет обои LXDE/LXQt в конфигурации pcmanfm.
func pcmanfmWallpaper() string {
	home, err := homeDir()
	if err != nil || home == "" {
		return ""
	}
	cfg := filepath.Join(home, ".config")
	paths := []struct {
		file string
		key  string
	}{
		{filepath.Join(cfg, "pcmanfm", "LXDE", "desktop-items-0.conf"), "wallpaper="},
		{filepath.Join(cfg, "pcmanfm", "LXDE-rc", "desktop-items-0.conf"), "wallpaper="},
		{filepath.Join(cfg, "pcmanfm-qt", "lxqt", "settings.conf"), "Wallpaper="},
	}
	// На многомониторных системах файлов desktop-items-N.conf несколько.
	if glob, err := filepath.Glob(filepath.Join(cfg, "pcmanfm", "*", "desktop-items-*.conf")); err == nil {
		for _, g := range glob {
			paths = append(paths, struct {
				file string
				key  string
			}{g, "wallpaper="})
		}
	}
	for _, p := range paths {
		if path := iniValue(p.file, p.key); path != "" {
			if img := wallpaperFile(path); img != "" {
				return img
			}
		}
	}
	return ""
}

// fehWallpaper разбирает ~/.fehbg (строку, которую пишет feh --bg-*).
func fehWallpaper() string {
	home, err := homeDir()
	if err != nil || home == "" {
		return ""
	}
	data, err := os.ReadFile(filepath.Join(home, ".fehbg"))
	if err != nil {
		return ""
	}
	// Путь в кавычках: feh --no-fehbg --bg-fill '/home/user/wall.png'.
	matches := fehPathRe.FindAllStringSubmatch(string(data), -1)
	for i := len(matches) - 1; i >= 0; i-- {
		if path := wallpaperFile(matches[i][1]); path != "" {
			return path
		}
	}
	return ""
}

// fehPathRe выделяет путь в кавычках из командной строки в ~/.fehbg.
var fehPathRe = regexp.MustCompile(`'([^']+)'`)

// nitrogenWallpaper разбирает ~/.config/nitrogen/bg-saved.cfg.
func nitrogenWallpaper() string {
	home, err := homeDir()
	if err != nil || home == "" {
		return ""
	}
	path := filepath.Join(home, ".config", "nitrogen", "bg-saved.cfg")
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "file=") {
			continue
		}
		if img := wallpaperFile(strings.TrimSpace(strings.TrimPrefix(line, "file="))); img != "" {
			return img
		}
	}
	return ""
}

// iniValue читает значение ключа из ini-подобного файла (pcmanfm).
func iniValue(path, key string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, key) {
			return strings.TrimSpace(strings.TrimPrefix(line, key))
		}
	}
	return ""
}

// unquote снимает кавычки GVariant и префикс file:// у URL.
func unquote(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, `'"`)
	if strings.HasPrefix(s, "file://") {
		s = strings.TrimPrefix(s, "file://")
	}
	if i := strings.Index(s, "://"); i >= 0 {
		// Прочие схемы (http, smb) локальным файлом не являются.
		return ""
	}
	return s
}

// wallpaperFile возвращает путь, если это существующий файл картинки
// поддерживаемого формата, иначе "".
func wallpaperFile(path string) string {
	if path == "" {
		return ""
	}
	if strings.HasPrefix(path, "~/") {
		home, err := homeDir()
		if err != nil || home == "" {
			return ""
		}
		path = filepath.Join(home, path[2:])
	}
	if !wallpaperExts[strings.ToLower(filepath.Ext(path))] {
		return ""
	}
	if !existsFile(path) {
		return ""
	}
	return path
}

// DesktopWallpaperStyle возвращает стиль раскладки обоев рабочего
// стола: подложка должна повторять именно то, как окружение рисует
// обои, иначе видимая под окном часть фона не совпадёт с настоящей.
//
// Источники: XFCE (xfconf-query, image-style: 0 none, 1 centered,
// 2 tiled, 3 stretched, 4 scaled, 5 zoomed), GNOME/MATE/Cinnamon
// (gsettings picture-options). Если стиль узнать не удалось -
// DesktopZoomed: заполнить экран безопаснее, чем оставить поля.
func DesktopWallpaperStyle() (DesktopStyle, error) {
	for _, find := range []func() (DesktopStyle, bool){
		xfceWallpaperStyle,
		gsettingsWallpaperStyle,
	} {
		if style, ok := find(); ok {
			return style, nil
		}
	}
	return DesktopZoomed, fmt.Errorf("%w", ErrNoDesktopWallpaper)
}

// xfceWallpaperStyle читает image-style из канала xfce4-desktop
// (по ключу на монитор и рабочий стол; достаточно первого).
func xfceWallpaperStyle() (DesktopStyle, bool) {
	out, err := runTool("xfconf-query", "-c", "xfce4-desktop", "-l")
	if err != nil {
		return DesktopZoomed, false
	}
	for _, key := range strings.Split(out, "\n") {
		key = strings.TrimSpace(key)
		if !strings.HasSuffix(key, "/image-style") {
			continue
		}
		val, err := runTool("xfconf-query", "-c", "xfce4-desktop", "-p", key)
		if err != nil {
			continue
		}
		n, err := strconv.Atoi(strings.TrimSpace(val))
		if err != nil {
			continue
		}
		return DesktopStyleFromXFCE(n), true
	}
	return DesktopZoomed, false
}

// gsettingsWallpaperStyle читает picture-options (GNOME/MATE/Cinnamon).
func gsettingsWallpaperStyle() (DesktopStyle, bool) {
	for _, schema := range []struct {
		name string
		key  string
	}{
		{"org.gnome.desktop.background", "picture-options"},
		{"org.mate.background", "picture-options"},
		{"org.cinnamon.desktop.background", "picture-options"},
	} {
		val, err := runTool("gsettings", "get", schema.name, schema.key)
		if err != nil {
			continue
		}
		if style, ok := desktopStyleFromName(unquote(val)); ok {
			return style, true
		}
	}
	return DesktopZoomed, false
}

// desktopStyleFromName переводит имя режима обоев в стиль раскладки.
func desktopStyleFromName(name string) (DesktopStyle, bool) {
	switch name {
	case "none":
		return DesktopTiled, true
	case "wallpaper":
		return DesktopTiled, true
	case "centered":
		return DesktopCentered, true
	case "scaled":
		return DesktopScaled, true
	case "stretched":
		return DesktopStretched, true
	case "zoom":
		return DesktopZoomed, true
	case "spanned":
		return DesktopStretched, true
	}
	return DesktopZoomed, false
}

// EOF: "desktop_linux.go"
