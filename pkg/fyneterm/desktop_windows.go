// File: "desktop_windows.go"

//go:build windows

package fyneterm

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// Обои Windows задаются в реестре: путь - WallPaper, раскладка -
// WallpaperStyle и TileWallpaper (HKCU\Control Panel\Desktop). Чтение
// реестра не требует cgo и работает на всех поддерживаемых версиях.
const (
	// winDesktopKey - ветка реестра с параметрами рабочего стола.
	winDesktopKey = `Control Panel\Desktop`
	// winValueWallpaper - параметр пути к файлу обоев.
	winValueWallpaper = "WallPaper"
	// winValueStyle - параметр раскладки обоев.
	winValueStyle = "WallpaperStyle"
	// winValueTile - параметр «мозаика».
	winValueTile = "TileWallpaper"
	// winTileOn - значение включённой мозаики.
	winTileOn = "1"
)

// winRegistryRead читает строковый параметр реестра. Вынесено в
// переменную: тесты подменяют чтение, не залезая в настоящий реестр.
var winRegistryRead = func(key, name string) (string, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, key, registry.QUERY_VALUE)
	if err != nil {
		return "", err
	}
	defer k.Close()
	val, _, err := k.GetStringValue(name)
	return val, err
}

// wineWallpaper задаёт файл обоев хоста, не меняя реестр Wine.
func wineWallpaper() string {
	if wineVersion.Find() != nil {
		return ""
	}
	return strings.TrimSpace(os.Getenv("CTERM_WINE_WALLPAPER"))
}

// DesktopWallpaper возвращает путь к файлу обоев рабочего стола Windows.
//
// Пустое значение параметра (фон залит цветом) и нечитаемый реестр
// означают «обои не найдены».
func DesktopWallpaper() (string, error) {
	if file := wineWallpaper(); file != "" {
		return file, nil
	}
	value, err := winRegistryRead(winDesktopKey, winValueWallpaper)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrNoDesktopWallpaper, err)
	}
	if path := wallpaperFile(strings.TrimSpace(value)); path != "" {
		return path, nil
	}
	return "", fmt.Errorf("%w: %q", ErrNoDesktopWallpaper, value)
}

// DesktopWallpaperStyle возвращает раскладку обоев Windows.
//
// Мозаика приоритетнее: при TileWallpaper=1 WallpaperStyle не влияет.
// Неизвестное или отсутствующее значение - DesktopZoomed (заполнить
// экран безопаснее, чем оставить поля).
func DesktopWallpaperStyle() (DesktopStyle, error) {
	if wineWallpaper() != "" {
		return DesktopZoomed, nil
	}
	if tile, err := winRegistryRead(winDesktopKey, winValueTile); err == nil &&
		strings.TrimSpace(tile) == winTileOn {
		return DesktopTiled, nil
	}
	value, err := winRegistryRead(winDesktopKey, winValueStyle)
	if err != nil {
		return DesktopZoomed, fmt.Errorf("%w: %v", ErrNoDesktopWallpaper, err)
	}
	if style, ok := winStyleFromValue(strings.TrimSpace(value)); ok {
		return style, nil
	}
	return DesktopZoomed, fmt.Errorf("%w: WallpaperStyle=%q",
		ErrNoDesktopWallpaper, value)
}

// EOF: "desktop_windows.go"
