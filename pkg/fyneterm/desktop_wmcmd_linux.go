// File: "desktop_wmcmd_linux.go"

//go:build linux

package fyneterm

import (
	"os"
	"path/filepath"
	"strings"
)

// Обои у «ручных» оконных менеджеров (openbox, i3, bspwm, dwm, fvwm,
// fluxbox, blackbox, icewm) не хранятся отдельным ключом: их ставит
// утилита, вызванная из файла автозапуска, - feh, nitrogen, xwallpaper,
// hsetroot, fbsetbg, Esetroot, fvwm-root. Поэтому надёжнее разобрать
// командные строки этих файлов: так работает и Arch, и ALT, и RedOS, где
// пользователь собирает рабочий стол сам.

// wmStartupFiles - файлы автозапуска и настройки WM, где ищутся команды
// установки обоев (путь относительно домашнего каталога).
var wmStartupFiles = []string{
	".xinitrc",
	".xsessionrc",
	".xsession",
	".config/openbox/autostart",
	".fluxbox/startup",
	".fluxbox/init",
	".fluxbox/lastwallpaper",
	".blackboxrc",
	".config/i3/config",
	".i3/config",
	".config/bspwm/bspwmrc",
	".fvwm/config",
	".fvwm/.fvwm2rc",
	".fvwm2rc",
	".config/sway/config",
	".config/hypr/hyprland.conf",
	".config/hypr/hyprpaper.conf",
}

// wmWallpaperSetter - утилита установки обоев и её ключи раскладки.
type wmWallpaperSetter struct {
	// name - имя утилиты (сравнение без учёта регистра).
	name string
	// flags - ключи раскладки и соответствующие им стили.
	flags map[string]DesktopStyle
	// modes - значения режима отдельным словом (swaybg -m fill).
	modes map[string]DesktopStyle
}

// wmMods - общие имена режимов раскладки (swaybg, sway, hyprpaper).
var wmModes = map[string]DesktopStyle{
	"fill":    DesktopZoomed,
	"fit":     DesktopScaled,
	"max":     DesktopScaled,
	"stretch": DesktopStretched,
	"center":  DesktopCentered,
	"tile":    DesktopTiled,
	"zoom":    DesktopZoomed,
	"crop":    DesktopZoomed,
	"scaled":  DesktopStretched,
}

// wmWallpaperSetters - поддерживаемые утилиты установки обоев.
//
// Семантика ключей: feh --bg-scale растягивает без сохранения пропорций,
// --bg-max вписывает целиком, --bg-fill заполняет с обрезкой; у nitrogen
// --set-scaled растягивает, --set-zoom вписывает, --set-zoom-fill
// заполняет; xwallpaper и hsetroot называют то же иначе.
var wmWallpaperSetters = []wmWallpaperSetter{
	{name: "feh", flags: map[string]DesktopStyle{
		"--bg-fill":   DesktopZoomed,
		"--bg-max":    DesktopScaled,
		"--bg-scale":  DesktopStretched,
		"--bg-center": DesktopCentered,
		"--bg-tile":   DesktopTiled,
	}},
	{name: "fbsetbg", flags: map[string]DesktopStyle{
		"-f": DesktopZoomed,
		"-a": DesktopScaled,
		"-s": DesktopStretched,
		"-c": DesktopCentered,
		"-t": DesktopTiled,
	}},
	{name: "nitrogen", flags: map[string]DesktopStyle{
		"--set-zoom-fill": DesktopZoomed,
		"--set-zoom":      DesktopScaled,
		"--set-scaled":    DesktopStretched,
		"--set-auto":      DesktopScaled,
		"--set-centered":  DesktopCentered,
		"--set-tiled":     DesktopTiled,
		"--set-color":     DesktopTiled,
	}},
	{name: "xwallpaper", flags: map[string]DesktopStyle{
		"--zoom":    DesktopZoomed,
		"--max":     DesktopScaled,
		"--stretch": DesktopStretched,
		"--center":  DesktopCentered,
		"--tile":    DesktopTiled,
	}},
	{name: "hsetroot", flags: map[string]DesktopStyle{
		"-fill":   DesktopZoomed,
		"-cover":  DesktopZoomed,
		"-full":   DesktopStretched,
		"-center": DesktopCentered,
		"-tile":   DesktopTiled,
	}},
	{name: "swaybg", modes: wmModes},
	{name: "swww", flags: map[string]DesktopStyle{}},
	// Утилиты с одним аргументом-путём: раскладка не важна или задана
	// самим файлом (Esetroot/fvwm-root растягивают по размеру экрана).
	{name: "esetroot"},
	{name: "fvwm-root"},
	{name: "bsetroot"},
	{name: "hsetroot-legacy"},
}

// wmCommandHit - найденная команда установки обоев.
type wmCommandHit struct {
	// path - файл обоев.
	path string
	// style - раскладка из ключей команды.
	style DesktopStyle
	// hasStyle - раскладка была указана явно.
	hasStyle bool
}

// wmCommandWallpaper ищет обои по командам автозапуска WM.
func wmCommandWallpaper() string {
	hit, ok := lastWallpaperCommand(wmStartupFiles)
	if !ok {
		return ""
	}
	return hit.path
}

// wmCommandStyle возвращает раскладку из той же команды, что дала файл.
func wmCommandStyle() (DesktopStyle, bool) {
	hit, ok := lastWallpaperCommand(wmStartupFiles)
	if !ok || !hit.hasStyle {
		return DesktopZoomed, false
	}
	return hit.style, true
}

// fluxboxWallpaper ищет обои Fluxbox: rootCommand из init и записи
// fbsetbg в ~/.fluxbox/lastwallpaper.
func fluxboxWallpaper() string {
	hit, ok := lastWallpaperCommand([]string{
		".fluxbox/init",
		".fluxbox/startup",
		".fluxbox/lastwallpaper",
	})
	if !ok {
		return ""
	}
	return hit.path
}

// blackboxWallpaper ищет обои Blackbox: файл стиля из ~/.blackboxrc
// задаёт их командой rootCommand (bsetroot, bbimage, feh).
func blackboxWallpaper() string {
	style := configValueFromHome(".blackboxrc", "session.styleFile")
	for _, line := range readLines(homeRelative(style)) {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "rootCommand:") {
			continue
		}
		value := strings.TrimSpace(strings.TrimPrefix(line, "rootCommand:"))
		if hit, ok := parseWallpaperCommand(value); ok {
			return hit.path
		}
	}
	return ""
}

// lastWallpaperCommand разбирает файлы и возвращает ПОСЛЕДНЮЮ команду с
// настоящим файлом картинки: при запуске WM выполняется последняя, и
// именно её результат виден на рабочем столе.
func lastWallpaperCommand(files []string) (wmCommandHit, bool) {
	var (
		last wmCommandHit
		ok   bool
	)
	for _, rel := range files {
		for _, line := range readLines(homeRelative(rel)) {
			hit, found := parseWallpaperCommand(line)
			if !found {
				continue
			}
			last, ok = hit, true
		}
	}
	return last, ok
}

// homeRelative возвращает путь к файлу в домашнем каталоге (или сам
// путь, если он абсолютный).
func homeRelative(rel string) string {
	if filepath.IsAbs(rel) || strings.HasPrefix(rel, "~/") {
		return expandHome(rel)
	}
	home, err := homeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, rel)
}

// readLines читает файл и возвращает его строки ("ключ: значение" и
// команды); нечитаемый файл - пустой список.
func readLines(path string) []string {
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return strings.Split(string(data), "\n")
}

// configValueFromHome читает "ключ: значение" из файла в домашнем каталоге.
func configValueFromHome(rel, key string) string {
	for _, line := range readLines(homeRelative(rel)) {
		line = strings.TrimSpace(line)
		i := strings.Index(line, ":")
		if i < 0 || strings.TrimSpace(line[:i]) != key {
			continue
		}
		return strings.TrimSpace(line[i+1:])
	}
	return ""
}

// parseWallpaperCommand находит в строке известную утилиту установки
// обоев и разбирает её аргументы.
//
// Строка может быть как чистой командой ("feh --bg-fill /w.png") - так
// пишут fbsetbg, rootCommand и автозапуск, - так и командой внутри
// оболочки ("exec feh --bg-scale ~/w.png"), поэтому разбираются слова
// строки, а не её начало.
func parseWallpaperCommand(line string) (wmCommandHit, bool) {
	if hit, ok := parseDesktopDirective(line); ok {
		return hit, true
	}
	words := commandWords(line)
	if len(words) == 0 {
		return wmCommandHit{}, false
	}
	for i, word := range words {
		setter, ok := wmSetterByName(word)
		if !ok {
			continue
		}
		hit := wmCommandHit{}
		for _, arg := range words[i+1:] {
			if style, ok := setterStyle(setter, arg); ok {
				hit.style, hit.hasStyle = style, true
				continue
			}
			if hit.path != "" {
				continue
			}
			if img := wallpaperFile(expandHome(strings.Trim(arg, `'"`))); img != "" {
				hit.path = img
			}
		}
		if hit.path != "" {
			return hit, true
		}
	}
	return wmCommandHit{}, false
}

// parseDesktopDirective разбирает строки, где обои задаёт не команда, а
// директива самого рабочего стола: "output * bg PATH fill" (sway/i3 в
// swim-режиме) и "wallpaper = MONITOR,PATH"/"preload = PATH" (hyprpaper).
func parseDesktopDirective(line string) (wmCommandHit, bool) {
	words := commandWords(line)
	if len(words) > 0 && words[0] == "output" {
		for i, word := range words {
			if word != "bg" || i+1 >= len(words) {
				continue
			}
			img := wallpaperFile(expandHome(words[i+1]))
			if img == "" {
				return wmCommandHit{}, false
			}
			hit := wmCommandHit{path: img}
			if i+2 < len(words) {
				if style, ok := wmModes[strings.ToLower(words[i+2])]; ok {
					hit.style, hit.hasStyle = style, true
				}
			}
			return hit, true
		}
		return wmCommandHit{}, false
	}
	key, value, ok := splitConfigKey(strings.TrimSpace(line))
	if !ok {
		return wmCommandHit{}, false
	}
	switch strings.ToLower(key) {
	case "wallpaper", "preload":
		// hyprpaper: "wallpaper = DP-1,/path/w.png" (монитор отделён
		// запятой; пустой монитор - все мониторы).
		if i := strings.LastIndex(value, ","); i >= 0 {
			value = value[i+1:]
		}
		if img := wallpaperFile(expandHome(strings.Trim(strings.TrimSpace(value), `'"`))); img != "" {
			return wmCommandHit{path: img}, true
		}
	}
	return wmCommandHit{}, false
}

// wmSetterByName ищет утилиту по имени (путь и регистр не важны).
func wmSetterByName(word string) (wmWallpaperSetter, bool) {
	name := strings.ToLower(filepath.Base(strings.Trim(word, `'"`)))
	for _, setter := range wmWallpaperSetters {
		if setter.name == name {
			return setter, true
		}
	}
	return wmWallpaperSetter{}, false
}

// setterStyle переводит аргумент команды в стиль раскладки.
func setterStyle(setter wmWallpaperSetter, arg string) (DesktopStyle, bool) {
	key := strings.ToLower(strings.Trim(arg, `'"`))
	if style, ok := setter.flags[key]; ok {
		return style, true
	}
	if style, ok := setter.modes[key]; ok {
		return style, true
	}
	return DesktopZoomed, false
}

// commandWords разбивает командную строку на слова, не разрывая пути в
// кавычках и в экранированных пробелах.
func commandWords(line string) []string {
	var (
		words   []string
		current strings.Builder
		quote   rune
	)
	flush := func() {
		if current.Len() > 0 {
			words = append(words, current.String())
			current.Reset()
		}
	}
	for _, r := range line {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
				continue
			}
			current.WriteRune(r)
		case r == '\'' || r == '"':
			quote = r
		case r == '\\':
			// Экранирование пробела: следующий символ попадает в слово.
			current.WriteRune(r)
		case r == ' ' || r == '\t' || r == ';' || r == '&' || r == '|':
			flush()
		case r == '#':
			flush()
			return words
		default:
			current.WriteRune(r)
		}
	}
	flush()
	return words
}

// EOF: "desktop_wmcmd_linux.go"
