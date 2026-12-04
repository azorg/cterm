// File: "desktop_fly_linux.go"

//go:build linux

package fyneterm

import (
	"os"
	"path/filepath"
	"strings"
)

// Обои Astra Linux: рабочий стол рисует fly-wm, и путь к картинке
// хранится не в dconf/xfconf, а в файле темы fly (ключ WallPaper).
// Поэтому на Astra не срабатывал ни один источник из DesktopWallpaper -
// ни gsettings (схемы org.mate.background в системе нет, а
// org.gnome.desktop.background указывает на отсутствующий файл), ни
// xfconf. Псевдопрозрачность (SPEC W7) при этом оставалась выключенной:
// предупреждение «desktop wallpaper not found» и сплошной фон.
const (
	// flyThemeSubdir - путь файла темы fly относительно домашнего каталога.
	flyThemeSubdir = ".fly/theme"
	// flyThemeName - действующая тема fly (обои и их раскладка).
	flyThemeName = "current.themerc"
	// flyWallpaperDir - каталог, где fly ищет обои по имени без каталога.
	flyWallpaperDir = "/usr/share/wallpapers"
	// flyKeyWallpaper - ключ пути к картинке обоев в файле темы.
	flyKeyWallpaper = "WallPaper"
	// flyKeyPosition - ключ раскладки обоев в файле темы.
	flyKeyPosition = "WallPaperPos"
	// flyKeyValueSep - разделитель ключа и значения в файле темы: fly
	// пишет и "Key=value", и "Key = value".
	flyKeyValueSep = "="
)

// flyThemePath возвращает путь к действующему файлу темы fly ("" - нет
// домашнего каталога).
func flyThemePath() string {
	home, err := homeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, flyThemeSubdir, flyThemeName)
}

// flyThemeValue читает значение ключа из файла темы fly.
//
// Формат - ini без секций, пробелы вокруг разделителя допустимы:
// "WallPaper=/path", "WallPaperPos = Crop". Закомментированные строки
// (";WallPaper=...") не начинаются с ключа и пропускаются, а ключ с тем
// же началом (WallPaperPos при поиске WallPaper) не совпадает целиком.
func flyThemeValue(path, key string) string {
	if path == "" {
		return ""
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		i := strings.Index(line, flyKeyValueSep)
		if i < 0 || !strings.EqualFold(strings.TrimSpace(line[:i]), key) {
			continue
		}
		return strings.Trim(strings.TrimSpace(line[i+1:]), `'"`)
	}
	return ""
}

// flyWallpaper ищет обои рабочего стола Astra Linux (fly-wm).
//
// Источник - WallPaper из файла темы. Значение может быть именем без
// каталога (тогда файл лежит в /usr/share/wallpapers) или полным путём,
// в том числе с "~". Форматы, которые пакет не декодирует (SVG-шаблоны
// /usr/share/wallpapers/*/*.svg.in), отбрасываются: подложка должна быть
// готовой картинкой.
func flyWallpaper() string {
	path := flyThemePath()
	val := flyThemeValue(path, flyKeyWallpaper)
	if val == "" {
		return ""
	}
	if img := wallpaperFile(flyResolveWallpaper(val)); img != "" {
		return img
	}
	return ""
}

// flyResolveWallpaper приводит значение WallPaper к пути к файлу.
func flyResolveWallpaper(val string) string {
	val = strings.TrimSpace(val)
	if val == "" || filepath.IsAbs(val) || strings.HasPrefix(val, "~/") {
		return val
	}
	return filepath.Join(flyWallpaperDir, val)
}

// flyWallpaperStyle читает раскладку обоев (WallPaperPos) из темы fly.
func flyWallpaperStyle() (DesktopStyle, bool) {
	path := flyThemePath()
	if path == "" {
		return DesktopZoomed, false
	}
	return flyStyleFromPos(flyThemeValue(path, flyKeyPosition))
}

// flyStyleFromPos переводит WallPaperPos темы fly в стиль раскладки.
//
// Значения fly: Center, Tile, Stretch, Crop (так они перечислены в самом
// файле темы), а также Fit и Max у fly-wm. Неизвестное значение не
// считается найденным: вызывающий возьмёт умолчание (DesktopZoomed -
// заполнить экран безопаснее, чем оставить поля).
func flyStyleFromPos(pos string) (DesktopStyle, bool) {
	switch strings.ToLower(strings.TrimSpace(pos)) {
	case "crop":
		// Заполнить экран, лишнее обрезать.
		return DesktopZoomed, true
	case "max":
		// Растянуть насколько возможно, пропорции сохранены.
		return DesktopZoomed, true
	case "fit":
		// Вписать целиком (поля по краям).
		return DesktopScaled, true
	case "stretch":
		return DesktopStretched, true
	case "center", "centered":
		return DesktopCentered, true
	case "tile":
		return DesktopTiled, true
	}
	return DesktopZoomed, false
}

// EOF: "desktop_fly_linux.go"
