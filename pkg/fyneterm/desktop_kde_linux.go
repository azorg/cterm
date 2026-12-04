// File: "desktop_kde_linux.go"

//go:build linux

package fyneterm

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Обои KDE Plasma (5 и 6) хранятся в appletsrc по контейнерам (монитор +
// рабочий стол): ключ Image в секции плагина обоев. Отдельной утилиты
// запроса нет, поэтому файл читается напрямую.
const (
	// kdeAppletsRC - файл с настройками плазмоидов.
	kdeAppletsRC = ".config/plasma-org.kde.plasma.desktop-appletsrc"
	// kdeKeyImage - ключ пути к картинке обоев.
	kdeKeyImage = "Image"
	// kdeKeySlidePaths - ключ каталогов/файлов слайдшоу.
	kdeKeySlidePaths = "SlidePaths"
	// kdeKeyFillMode - ключ способа раскладки.
	kdeKeyFillMode = "FillMode"
	// kdeKeyWallpaperPlugin - ключ плагина обоев контейнера.
	kdeKeyWallpaperPlugin = "wallpaperplugin"
	// kdeImagesSep - разделитель списка в SlidePaths.
	kdeImagesSep = ","
)

// Значения FillMode в Plasma (порядок пунктов меню «Масштабирование»).
const (
	kdeFillStretched = 0
	kdeFillScaled    = 1
	kdeFillZoomed    = 2
	kdeFillCentered  = 3
	kdeFillTiled     = 4
)

// kdeAppletsPath возвращает путь к appletsrc ("" - нет домашнего каталога).
func kdeAppletsPath() string {
	home, err := homeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, kdeAppletsRC)
}

// kdeWallpaper ищет обои Plasma: последний контейнер с картинкой.
//
// В файле несколько секций [Containments][N][Wallpaper][<плагин>][General]
// (по одному на монитор и рабочий стол). Берётся последняя, чей Image
// (или первый существующий SlidePaths при слайдшоу) - настоящий файл
// картинки: порядок секций совпадает с порядком создания контейнеров, а
// видны они все одновременно, поэтому выбор любой из них корректен.
func kdeWallpaper() string {
	path := kdeAppletsPath()
	entries := kdeWallpaperEntries(path)
	if len(entries) == 0 {
		return ""
	}
	return entries[len(entries)-1].path
}

// kdeWallpaperStyle возвращает раскладку обоев Plasma по FillMode того
// же контейнера, чей файл выбран kdeWallpaper.
func kdeWallpaperStyle() (DesktopStyle, bool) {
	entries := kdeWallpaperEntries(kdeAppletsPath())
	if len(entries) == 0 {
		return DesktopZoomed, false
	}
	last := entries[len(entries)-1]
	if last.fillMode < 0 {
		return DesktopZoomed, false
	}
	return kdeStyleFromFillMode(last.fillMode)
}

// kdeStyleFromFillMode переводит FillMode Plasma в стиль раскладки.
func kdeStyleFromFillMode(mode int) (DesktopStyle, bool) {
	switch mode {
	case kdeFillStretched:
		return DesktopStretched, true
	case kdeFillScaled:
		return DesktopScaled, true
	case kdeFillZoomed:
		return DesktopZoomed, true
	case kdeFillCentered:
		return DesktopCentered, true
	case kdeFillTiled:
		return DesktopTiled, true
	}
	return DesktopZoomed, false
}

// kdeWallpaperEntry - обои одного контейнера Plasma.
type kdeWallpaperEntry struct {
	path     string
	fillMode int // -1 - FillMode не задан
}

// kdeWallpaperEntries разбирает appletsrc и возвращает контейнеры с
// найденным файлом обоев в порядке файла.
func kdeWallpaperEntries(path string) []kdeWallpaperEntry {
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var entries []kdeWallpaperEntry
	current := kdeWallpaperEntry{fillMode: -1}
	flush := func() {
		if current.path != "" {
			entries = append(entries, current)
		}
		current = kdeWallpaperEntry{fillMode: -1}
	}
	inWallpaper := false
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") {
			flush()
			// Секция обоев: [Containments][N][Wallpaper][plugin][General].
			inWallpaper = strings.Contains(line, "][Wallpaper]")
			continue
		}
		key, value, ok := splitConfigKey(line)
		if !ok {
			continue
		}
		switch {
		case inWallpaper && key == kdeKeyImage:
			// Картинка обоев текущего контейнера.
			if img := wallpaperFile(desktopFileURL(value)); img != "" {
				current.path = img
			}
		case inWallpaper && key == kdeKeySlidePaths && current.path == "":
			// Слайдшоу: берём первый существующий файл списка.
			for _, item := range strings.Split(value, kdeImagesSep) {
				if img := wallpaperFile(desktopFileURL(item)); img != "" {
					current.path = img
					break
				}
			}
		case inWallpaper && key == kdeKeyFillMode:
			if n, err := strconv.Atoi(strings.TrimSpace(value)); err == nil {
				current.fillMode = n
			}
		}
	}
	flush()
	return entries
}

// splitConfigKey разбивает строку "key=value" файла настроек.
func splitConfigKey(line string) (string, string, bool) {
	i := strings.Index(line, "=")
	if i < 0 {
		return "", "", false
	}
	return strings.TrimSpace(line[:i]), strings.TrimSpace(line[i+1:]), true
}

// EOF: "desktop_kde_linux.go"
