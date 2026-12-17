// File: "desktop_darwin.go"

//go:build darwin

package fyneterm

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Обои macOS: актуальный путь отдаёт AppleScript (System Events), а
// современные версии хранят его же в Index.plist рабочего стола.
// Раскладку надёжно узнать нельзя (настройки лежат в бинарном plist
// без стабильного формата), поэтому используется DesktopZoomed:
// заполнить экран безопаснее, чем оставить поля.
const (
	// darwinDetectTimeout - предел ожидания утилит macOS.
	darwinDetectTimeout = 3 * time.Second
	// darwinWallpaperIndex - хранилище обоев современных macOS.
	darwinWallpaperIndex = "Library/Application Support/com.apple.wallpaper/Store/Index.plist"
)

// darwinRun подменяется тестами: внешние утилиты в тестах не
// запускаются.
var darwinRun = func(name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), darwinDetectTimeout)
	defer cancel()
	path, lerr := lookTool(name)
	if lerr != nil {
		return "", lerr
	}
	out, err := exec.CommandContext(ctx, path, args...).Output()
	return string(out), err
}

// darwinScriptWallpaper спрашивает путь у System Events: подходит и для
// старых, и для новых macOS (Ventura+).
func darwinScriptWallpaper() string {
	out, err := darwinRun("osascript", "-e",
		`tell application "System Events" to get picture of current desktop`)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(out, "\n") {
		if img := wallpaperFile(strings.TrimSpace(line)); img != "" {
			return img
		}
	}
	return ""
}

// darwinIndexWallpaper читает путь из Index.plist: файл бинарный,
// поэтому переводится в XML через plutil, а ссылки вида file:///...
// выбираются из текста (полноценный разбор plist не нужен).
func darwinIndexWallpaper() string {
	home, err := homeDir()
	if err != nil || home == "" {
		return ""
	}
	path := filepath.Join(home, darwinWallpaperIndex)
	if !existsFile(path) {
		return ""
	}
	out, err := darwinRun("plutil", "-convert", "xml1", "-o", "-", path)
	if err != nil {
		return ""
	}
	for _, token := range strings.Fields(out) {
		token = strings.Trim(token, "<>/string data key")
		if !strings.HasPrefix(token, "file://") {
			continue
		}
		if img := wallpaperFile(desktopFileURL(token)); img != "" {
			return img
		}
	}
	return ""
}

// DesktopWallpaper возвращает путь к файлу обоев рабочего стола macOS.
//
// Порядок: AppleScript (универсально), затем Index.plist (если
// System Events недоступны). Встроенные обои macOS лежат в .heic -
// такой формат пакет не декодирует, и подложка остаётся файлу из
// --wallpaper FILE.
func DesktopWallpaper() (string, error) {
	for _, find := range []func() string{darwinScriptWallpaper, darwinIndexWallpaper} {
		if path := find(); path != "" {
			return path, nil
		}
	}
	return "", fmt.Errorf("%w: desktop wallpaper", ErrNoDesktopWallpaper)
}

// DesktopWallpaperStyle возвращает DesktopZoomed: способ раскладки
// обоев macOS надёжно не читается.
func DesktopWallpaperStyle() (DesktopStyle, error) {
	return DesktopZoomed, fmt.Errorf("%w: desktop wallpaper style",
		ErrNoDesktopWallpaper)
}

// EOF: "desktop_darwin.go"
