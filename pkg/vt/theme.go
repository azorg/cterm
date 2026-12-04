// File: "theme.go"

package vt

import (
	"fmt"
	"image/color"
	"sort"
	"strings"

	"github.com/goccy/go-yaml"
)

// Theme - цветовая тема терминала: палитра 256 цветов, цвета текста,
// фона, курсора и выделения.
//
// Палитра строится из 8 нормальных и 8 ярких цветов: индексы 0..15 -
// базовые, 16..231 - куб 6x6x6, 232..255 - серая шкала. Такая раскладка
// совпадает с xterm, поэтому программы, использующие 256 цветов,
// выглядят предсказуемо.
type Theme struct {
	// Name - идентификатор темы ("dark", "light", ...).
	Name string `yaml:"name" json:"name"`

	// Description - человекочитаемое описание (для --theme-list).
	Description string `yaml:"description,omitempty" json:"description,omitempty"`

	// Background - цвет фона терминала.
	Background color.RGBA `yaml:"background" json:"background"`

	// Foreground - цвет текста по умолчанию.
	Foreground color.RGBA `yaml:"foreground" json:"foreground"`

	// Cursor - цвет курсора.
	Cursor color.RGBA `yaml:"cursor" json:"cursor"`

	// Selection - цвет выделения (альфа-канал учитывается при отрисовке).
	Selection color.RGBA `yaml:"selection" json:"selection"`

	// Normal - 8 нормальных цветов ANSI (индексы палитры 0..7).
	Normal []color.RGBA `yaml:"normal" json:"normal"`

	// Bright - 8 ярких цветов ANSI (индексы палитры 8..15).
	Bright []color.RGBA `yaml:"bright" json:"bright"`

	// Цвета ПАНЕЛИ ВКЛАДОК (SPEC U3 п.2): активная/неактивная плашки,
	// наведение и крестик. Если не заданы в теме (старые/пользовательские
	// файлы), Build выводит их из Background/Foreground - контраст
	// гарантирован при любой палитре (баг 2026.11.20: на теме GOST
	// активная вкладка сливалась с фоном, крестик был почти невидим).
	TabActive   color.RGBA `yaml:"tab-active,omitempty" json:"tab-active,omitempty"`
	TabActiveFg color.RGBA `yaml:"tab-active-fg,omitempty" json:"tab-active-fg,omitempty"`
	TabHover    color.RGBA `yaml:"tab-hover,omitempty" json:"tab-hover,omitempty"`
	TabClose    color.RGBA `yaml:"tab-close,omitempty" json:"tab-close,omitempty"`

	// Opacity - псевдопрозрачность фона: 1.0 - непрозрачный, 0.0 -
	// полностью прозрачный (видна подложка). В yaml необязателен.
	Opacity float64 `yaml:"opacity,omitempty" json:"opacity,omitempty"`

	// Palette - итоговая палитра 256 цветов; заполняется Build.
	Palette [256]color.RGBA `yaml:"-" json:"-"`

	// BgDefault - фон темы с учётом Opacity (используется рендером).
	BgDefault color.RGBA `yaml:"-" json:"-"`
}

// ErrBadTheme - тема не проходит проверку (нет цветов, неверный hex и т.п.).
var ErrBadTheme = fmt.Errorf("vt: bad theme")

// StandardThemeNames - имена встроенных тем в порядке показа.
//
// Первой идёт тема по умолчанию - classic (палитра классических
// эмуляторов, SPEC W6), затем собственные темы legacyproject, затем
// популярные палитры (Dracula, Gruvbox, Nord, Catppuccin, Tokyo Night,
// One Dark, One Half) - их значения взяты из официальных палитр авторов
// тем.
var StandardThemeNames = []string{
	"classic",
	"dark", "light", "green-unix", "youth", "cyberpunk",
	"dracula", "gruvbox", "nord", "catppuccin", "tokyo-night",
	"one-dark", "one-half",
	"gost",
}

// rgb собирает color.RGBA из значения 0xRRGGBB (альфа - 0xff).
func rgb(v uint32) color.RGBA {
	return color.RGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xff}
}

// rgba собирает color.RGBA из 0xAARRGGBB.
func rgba(v uint32) color.RGBA {
	return color.RGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: uint8(v >> 24)}
}

// TabHoverMix - доля цвета текста в заливке наведения (SPEC U3/UI-STYLE).
//
// 0.50 даёт контраст к фону 2.8..4.5 на встроенных палитрах (WCAG для
// элементов управления - 3:1) и остаётся читаемым для подписи
// (контраст текста к заливке >= 2.3). Прежние 0.10 (контраст ~1.2) и
// 0.32 (~2:1) пользователь воспринимал как отсутствие реакции (баг 0236,
// третья итерация 2026.11.28).
const TabHoverMix = 0.50

// blendRGB смешивает fg с bg в пропорции k (0 - bg, 1 - fg), альфа 0xff.
func blendRGB(bg, fg color.RGBA, k float64) color.RGBA {
	mix := func(a, b uint8) uint8 {
		return uint8(float64(a)*(1-k) + float64(b)*k)
	}
	return color.RGBA{R: mix(bg.R, fg.R), G: mix(bg.G, fg.G),
		B: mix(bg.B, fg.B), A: 0xff}
}

// builtinThemes - встроенные темы. Шесть «своих» тем (dark, light,
// green-unix, youth, cyberpunk, gost) перенесены 1:1 из
// android/common/src/main/java/org/legacyproject/android/common/ui/term/
// TerminalTheme.kt и описаны в android/doc/TERMINAL-THEMES.txt;
// classic - палитра классических эмуляторов, популярные темы - по
// официальным палитрам их авторов.
var builtinThemes = map[string]Theme{
	// classic - палитра классических терминалов (VGA/ANSI) и тема по
	// умолчанию (SPEC W6, баг 0020).
	//
	// Значения сняты с xfce4-terminal 1.1.4 (Debian 13): свойство
	// ColorPalette по умолчанию (строка в бинарнике) и фактический
	// рендер на чистом HOME - совпали до байта. Тот же набор цветов
	// используют консоль Linux и xterm в режиме ANSI-цветов.
	//
	// Почему это важно: программы со своей цветовой схемой (mc, vim,
	// htop) выбирают цвета по номеру, а не по RGB. При «своей»
	// палитре mc (панели - lightgray на blue) выглядел сине-голубым
	// вместо привычного насыщенного синего фона: blue был #61AFEF
	// вместо #0000AA (замечание Автора 2026.12.04).
	//
	// Выделение - инверсия, как у xfce4-terminal по умолчанию
	// (ColorSelectionUseDefault): непрозрачный белый фон, текст
	// доводится до чёрного SelectionText.
	"classic": {
		Name:        "classic",
		Description: "Classic ANSI/VGA: black background, xfce4-terminal colors",
		Background:  rgb(0x000000),
		Foreground:  rgb(0xFFFFFF),
		Cursor:      rgb(0xFFFFFF),
		Selection:   rgba(0xFFFFFFFF),
		Normal: []color.RGBA{
			rgb(0x000000), rgb(0xAA0000), rgb(0x00AA00), rgb(0xAA5500),
			rgb(0x0000AA), rgb(0xAA00AA), rgb(0x00AAAA), rgb(0xAAAAAA),
		},
		Bright: []color.RGBA{
			rgb(0x555555), rgb(0xFF5555), rgb(0x55FF55), rgb(0xFFFF55),
			rgb(0x5555FF), rgb(0xFF55FF), rgb(0x55FFFF), rgb(0xFFFFFF),
		},
	},
	"dark": {
		Name:        "dark",
		Description: "legacyproject dark: soft blue-grey background, muted colors",
		Background:  rgb(0x070B0F),
		Foreground:  rgb(0xD6E2EA),
		Cursor:      rgb(0xD6E2EA),
		Selection:   rgba(0x66A8322A),
		Normal: []color.RGBA{
			rgb(0x1B222B), rgb(0xE06C75), rgb(0x7CE38B), rgb(0xE5C07B),
			rgb(0x61AFEF), rgb(0xC678DD), rgb(0x56B6C2), rgb(0xC7D0D9),
		},
		Bright: []color.RGBA{
			rgb(0x5C6370), rgb(0xFF7B86), rgb(0x9CF0A8), rgb(0xF5D38A),
			rgb(0x7CC0FF), rgb(0xD89BF0), rgb(0x7FD6E0), rgb(0xFFFFFF),
		},
	},
	"light": {
		Name:        "light",
		Description: "legacyproject light: warm paper background, dark text",
		Background:  rgb(0xF6EFE3),
		Foreground:  rgb(0x211A16),
		Cursor:      rgb(0x211A16),
		Selection:   rgba(0x33A8322A),
		Normal: []color.RGBA{
			rgb(0x4A3F36), rgb(0xA8322A), rgb(0x4E6A3A), rgb(0x8F6A1A),
			rgb(0x2F5C8A), rgb(0x7C3A68), rgb(0x2F6B72), rgb(0x5A504A),
		},
		Bright: []color.RGBA{
			rgb(0x7A6E64), rgb(0xC4503F), rgb(0x6E8A4E), rgb(0xB08A2E),
			rgb(0x4A7CB0), rgb(0xA05A90), rgb(0x4E8B92), rgb(0x8A8078),
		},
	},
	"green-unix": {
		Name:        "green-unix",
		Description: "Phosphor green terminal (Pip-Boy/Unix)",
		Background:  rgb(0x000000),
		Foreground:  rgb(0x00EE00),
		Cursor:      rgb(0x00FF00),
		Selection:   rgba(0x66003300),
		Normal: []color.RGBA{
			rgb(0x002F00), rgb(0x008E00), rgb(0x00EE00), rgb(0x005F00),
			rgb(0x00AA00), rgb(0x007A00), rgb(0x00CC00), rgb(0x004700),
		},
		Bright: []color.RGBA{
			rgb(0x005F00), rgb(0x00AA00), rgb(0x32FF32), rgb(0x007A00),
			rgb(0x00CC00), rgb(0x009900), rgb(0x55FF55), rgb(0x99FF99),
		},
	},
	"youth": {
		Name:        "youth",
		Description: "Neon on dark blue (Hotline Miami)",
		Background:  rgb(0x0A0F1E),
		Foreground:  rgb(0xB8B8FF),
		Cursor:      rgb(0xFF4FD8),
		Selection:   rgba(0x332EF9B6),
		Normal: []color.RGBA{
			rgb(0x1A2040), rgb(0xB8B8FF), rgb(0x2EF9B6), rgb(0x7A5CFF),
			rgb(0xFF4FD8), rgb(0xFF2E88), rgb(0x55EAD4), rgb(0xE0E0FF),
		},
		Bright: []color.RGBA{
			rgb(0x2A2F45), rgb(0xD0D0FF), rgb(0x5CFFCE), rgb(0x9A7CFF),
			rgb(0xFF7BE0), rgb(0xFF5CA0), rgb(0x7CFBE4), rgb(0xFFFFFF),
		},
	},
	"cyberpunk": {
		Name:        "cyberpunk",
		Description: "Night City: black, cyan, magenta (Cyberpunk 2077)",
		Background:  rgb(0x0D0E15),
		Foreground:  rgb(0x00F0FF),
		Cursor:      rgb(0xFFE600),
		Selection:   rgba(0x33FF007F),
		Normal: []color.RGBA{
			rgb(0x15161E), rgb(0xC5003C), rgb(0x55EAD4), rgb(0xF3E600),
			rgb(0x00F0FF), rgb(0xFF007F), rgb(0x7000FF), rgb(0x9AA5B1),
		},
		Bright: []color.RGBA{
			rgb(0x2A2F45), rgb(0xFF2E88), rgb(0x7CFBE4), rgb(0xFFE600),
			rgb(0x5CF5FF), rgb(0xFF4FA0), rgb(0x9A5CFF), rgb(0xFFFFFF),
		},
	},
	// Dracula - официальная палитра https://draculatheme.com/contribute
	"dracula": {
		Name:        "dracula",
		Description: "Dracula: purple night, pink and green accents",
		Background:  rgb(0x282A36),
		Foreground:  rgb(0xF8F8F2),
		Cursor:      rgb(0xF8F8F2),
		Selection:   rgba(0x6644475A),
		Normal: []color.RGBA{
			rgb(0x21222C), rgb(0xFF5555), rgb(0x50FA7B), rgb(0xF1FA8C),
			rgb(0xBD93F9), rgb(0xFF79C6), rgb(0x8BE9FD), rgb(0xF8F8F2),
		},
		Bright: []color.RGBA{
			rgb(0x6272A4), rgb(0xFF6E6E), rgb(0x69FF94), rgb(0xFFFFA5),
			rgb(0xD6ACFF), rgb(0xFF92DF), rgb(0xA4FFFF), rgb(0xFFFFFF),
		},
	},
	// Gruvbox dark - официальная палитра morhetz/gruvbox.
	"gruvbox": {
		Name:        "gruvbox",
		Description: "Gruvbox dark: warm retro, orange and olive",
		Background:  rgb(0x282828),
		Foreground:  rgb(0xEBDBB2),
		Cursor:      rgb(0xEBDBB2),
		Selection:   rgba(0x66504945),
		Normal: []color.RGBA{
			rgb(0x282828), rgb(0xCC241D), rgb(0x98971A), rgb(0xD79921),
			rgb(0x458588), rgb(0xB16286), rgb(0x689D6A), rgb(0xA89984),
		},
		Bright: []color.RGBA{
			rgb(0x928374), rgb(0xFB4934), rgb(0xB8BB26), rgb(0xFABD2F),
			rgb(0x83A598), rgb(0xD3869B), rgb(0x8EC07C), rgb(0xEBDBB2),
		},
	},
	// Nord - официальная палитра nordtheme.com (Polar Night, Frost,
	// Aurora).
	"nord": {
		Name:        "nord",
		Description: "Nord: arctic blue-grey, muted frost accents",
		Background:  rgb(0x2E3440),
		Foreground:  rgb(0xD8DEE9),
		Cursor:      rgb(0xD8DEE9),
		Selection:   rgba(0x66434C5E),
		Normal: []color.RGBA{
			rgb(0x3B4252), rgb(0xBF616A), rgb(0xA3BE8C), rgb(0xEBCB8B),
			rgb(0x81A1C1), rgb(0xB48EAD), rgb(0x88C0D0), rgb(0xE5E9F0),
		},
		Bright: []color.RGBA{
			rgb(0x4C566A), rgb(0xBF616A), rgb(0xA3BE8C), rgb(0xEBCB8B),
			rgb(0x81A1C1), rgb(0xB48EAD), rgb(0x8FBCBB), rgb(0xECEFF4),
		},
	},
	// Catppuccin Mocha - официальная палитра catppuccin.com.
	"catppuccin": {
		Name:        "catppuccin",
		Description: "Catppuccin Mocha: pastel warm dark, soft pink",
		Background:  rgb(0x1E1E2E),
		Foreground:  rgb(0xCDD6F4),
		Cursor:      rgb(0xF5E0DC),
		Selection:   rgba(0x66585B70),
		Normal: []color.RGBA{
			rgb(0x45475A), rgb(0xF38BA8), rgb(0xA6E3A1), rgb(0xF9E2AF),
			rgb(0x89B4FA), rgb(0xF5C2E7), rgb(0x94E2D5), rgb(0xBAC2DE),
		},
		Bright: []color.RGBA{
			rgb(0x585B70), rgb(0xF38BA8), rgb(0xA6E3A1), rgb(0xF9E2AF),
			rgb(0x89B4FA), rgb(0xF5C2E7), rgb(0x94E2D5), rgb(0xA6ADC8),
		},
	},
	// Tokyo Night - официальная палитра folke/tokyonight.nvim.
	"tokyo-night": {
		Name:        "tokyo-night",
		Description: "Tokyo Night: deep indigo night, neon blue",
		Background:  rgb(0x1A1B26),
		Foreground:  rgb(0xC0CAF5),
		Cursor:      rgb(0xC0CAF5),
		Selection:   rgba(0x66283457),
		Normal: []color.RGBA{
			rgb(0x15161E), rgb(0xF7768E), rgb(0x9ECE6A), rgb(0xE0AF68),
			rgb(0x7AA2F7), rgb(0xBB9AF7), rgb(0x7DCFFF), rgb(0xA9B1D6),
		},
		Bright: []color.RGBA{
			rgb(0x414868), rgb(0xF7768E), rgb(0x9ECE6A), rgb(0xE0AF68),
			rgb(0x7AA2F7), rgb(0xBB9AF7), rgb(0x7DCFFF), rgb(0xC0CAF5),
		},
	},
	// One Dark - палитра Atom One Dark (наиболее распространённый
	// терминальный порт).
	"one-dark": {
		Name:        "one-dark",
		Description: "Atom One Dark: neutral grey, blue cursor",
		Background:  rgb(0x282C34),
		Foreground:  rgb(0xABB2BF),
		Cursor:      rgb(0x528BFF),
		Selection:   rgba(0x663E4451),
		Normal: []color.RGBA{
			rgb(0x282C34), rgb(0xE06C75), rgb(0x98C379), rgb(0xE5C07B),
			rgb(0x61AFEF), rgb(0xC678DD), rgb(0x56B6C2), rgb(0xABB2BF),
		},
		Bright: []color.RGBA{
			rgb(0x5C6370), rgb(0xE06C75), rgb(0x98C379), rgb(0xE5C07B),
			rgb(0x61AFEF), rgb(0xC678DD), rgb(0x56B6C2), rgb(0xFFFFFF),
		},
	},
	// One Half Dark - палитра sonph/onehalf (мягче One Dark: светлее
	// яркий чёрный, ровнее фон).
	"one-half": {
		Name:        "one-half",
		Description: "One Half Dark: softer One Dark, light grey text",
		Background:  rgb(0x282C34),
		Foreground:  rgb(0xDCDFE4),
		Cursor:      rgb(0xDCDFE4),
		Selection:   rgba(0x66474E5D),
		Normal: []color.RGBA{
			rgb(0x282C34), rgb(0xE06C75), rgb(0x98C379), rgb(0xE5C07B),
			rgb(0x61AFEF), rgb(0xC678DD), rgb(0x56B6C2), rgb(0xDCDFE4),
		},
		Bright: []color.RGBA{
			rgb(0x5A6374), rgb(0xE06C75), rgb(0x98C379), rgb(0xE5C07B),
			rgb(0x61AFEF), rgb(0xC678DD), rgb(0x56B6C2), rgb(0xDCDFE4),
		},
	},
	"gost": {
		Name:        "gost",
		Description: "Restrained document palette (GOST), warm paper",
		Background:  rgb(0xEFE3CF),
		Foreground:  rgb(0x211A16),
		Cursor:      rgb(0xA8322A),
		Selection:   rgba(0x33A8322A),
		Normal: []color.RGBA{
			rgb(0x4A3F36), rgb(0xA8322A), rgb(0x6E6A4E), rgb(0x8F6A1A),
			rgb(0x5A4A3A), rgb(0x7C241F), rgb(0xB08A4A), rgb(0x5A504A),
		},
		Bright: []color.RGBA{
			rgb(0x7A6E64), rgb(0xC4503F), rgb(0x9A966F), rgb(0xB08A2E),
			rgb(0x7A6A5A), rgb(0xA8402F), rgb(0xC99A3F), rgb(0x8A8078),
		},
	},
}

// themeAliases - прежние имена встроенных тем (после переименований).
// Нужны, чтобы сохранённые конфигурации и файлы состояния продолжали
// работать; в списках тем и в --theme-list показываются только
// актуальные имена.
var themeAliases = map[string]string{
	// до 2026.11.16: имя приведено к общему стилю (через дефис).
	"green_unix": "green-unix",
}

// BuiltinTheme возвращает копию встроенной темы по имени.
// Второй результат - false, если темы с таким именем нет.
func BuiltinTheme(name string) (Theme, bool) {
	name = strings.TrimSpace(name)
	if canonical, ok := themeAliases[name]; ok {
		name = canonical
	}
	t, ok := builtinThemes[name]
	if !ok {
		return Theme{}, false
	}
	t.Build()
	return t, true
}

// BuiltinThemeNames возвращает отсортированный список встроенных тем.
func BuiltinThemeNames() []string {
	names := make([]string, 0, len(builtinThemes))
	for n := range builtinThemes {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// DefaultTheme возвращает встроенную тему "classic" - палитру
// классических эмуляторов (SPEC W6, баг 0020).
//
// Программа, рассчитанная на привычные цвета (mc, vim, htop), по
// умолчанию выглядит так же, как в xfce4-terminal и консоли Linux.
func DefaultTheme() Theme {
	t, _ := BuiltinTheme("classic")
	return t
}

// Build проверяет тему и достраивает палитру 256 цветов и фон с учётом
// прозрачности. Метод идемпотентен; вызывается после загрузки YAML.
func (t *Theme) Build() error {
	if len(t.Normal) != 8 || len(t.Bright) != 8 {
		return fmt.Errorf("%w %q: normal и bright должны содержать по 8 цветов (есть %d и %d)",
			ErrBadTheme, t.Name, len(t.Normal), len(t.Bright))
	}
	if t.Name == "" {
		t.Name = "custom"
	}
	for i := 0; i < 8; i++ {
		t.Palette[i] = t.Normal[i]
		t.Palette[i+8] = t.Bright[i]
	}
	// Куб 6x6x6: индексы 16..231 (уровни 0, 95, 135, 175, 215, 255).
	levels := [6]uint8{0, 95, 135, 175, 215, 255}
	for r := 0; r < 6; r++ {
		for g := 0; g < 6; g++ {
			for b := 0; b < 6; b++ {
				idx := 16 + 36*r + 6*g + b
				t.Palette[idx] = color.RGBA{
					R: levels[r], G: levels[g], B: levels[b], A: 0xff,
				}
			}
		}
	}
	// Серая шкала: индексы 232..255.
	for i := 0; i < 24; i++ {
		v := uint8(8 + i*10)
		t.Palette[232+i] = color.RGBA{R: v, G: v, B: v, A: 0xff}
	}
	if t.Opacity <= 0 || t.Opacity > 1 {
		if t.Opacity != 0 {
			t.Opacity = 1
		}
	}
	if t.Opacity == 0 {
		t.Opacity = 1
	}
	// Цвета панели вкладок: если тема их не задаёт, выводим из
	// фона/текста с достаточным контрастом (активная плашка заметно
	// отличается от фона, крестик читается).
	//
	// TabHover - заливка ПРИ НАВЕДЕНИИ: она должна быть ВИДНА, поэтому
	// 50% цвета текста поверх фона (контраст к фону 2.8..4.5 на тёмных и
	// светлых палитрах). Прежние 10% (контраст 1.2) и 32% (~2:1) давали
	// «подсветку», которую почти не видно: у кнопок «×»/«+»/«⋯» и ручки
	// плиток наведение выглядело как отсутствие реакции (замечание
	// пользователя 2026.11.28, баг 0236, третья итерация). TabHover ярче
	// TabActive (22%): наведение на активную вкладку тоже видно.
	if t.TabActive.A == 0 {
		t.TabActive = blendRGB(t.Background, t.Foreground, 0.22)
	}
	if t.TabActiveFg.A == 0 {
		t.TabActiveFg = t.Foreground
	}
	if t.TabHover.A == 0 {
		t.TabHover = blendRGB(t.Background, t.Foreground, TabHoverMix)
	}
	// Видимость наведения - не вкусовщина: тема могла задать tab-hover
	// почти равным фону, и подсветка кнопок пропадала (баг 0236,
	// четвёртая итерация). Доводим до HoverMinContrast (WCAG 1.4.11).
	t.EnsureHoverContrast()
	if t.TabClose.A == 0 {
		t.TabClose = blendRGB(t.Background, t.Foreground, 0.60)
	}
	// Цвет выделения в теме НЕ меняется (данные тем сверяются с Android
	// байт в байт); видимость обеспечивается при отрисовке -
	// Theme.SelectionVisible/SelectionText доводят контраст до WCAG
	// (см. contrast.go).
	bg := t.Background
	bg.A = uint8(float64(bg.A) * t.Opacity)
	if bg.A == 0 {
		bg.A = 0xff
	}
	t.BgDefault = bg
	return nil
}

// Clone возвращает глубокую копию темы (срезы цветов копируются).
func (t Theme) Clone() Theme {
	c := t
	c.Normal = append([]color.RGBA(nil), t.Normal...)
	c.Bright = append([]color.RGBA(nil), t.Bright...)
	return c
}

// LoadTheme читает тему из YAML (или JSON - goccy/go-yaml понимает оба
// формата по содержимому).
func LoadTheme(data []byte) (Theme, error) {
	var t Theme
	if err := yaml.Unmarshal(data, &t); err != nil {
		return Theme{}, fmt.Errorf("%w: %v", ErrBadTheme, err)
	}
	if err := t.Build(); err != nil {
		return Theme{}, err
	}
	return t, nil
}

// MarshalTheme сериализует тему в YAML (используется для --genconf темы
// и для сохранения пользовательских тем).
func MarshalTheme(t Theme) ([]byte, error) {
	out := t.Clone()
	out.Palette = [256]color.RGBA{}
	out.BgDefault = color.RGBA{}
	return yaml.Marshal(out)
}

// BackgroundColor возвращает фон темы с учётом прозрачности.
func (t *Theme) BackgroundColor() color.RGBA {
	if t == nil {
		return color.RGBA{A: 0xff}
	}
	if t.BgDefault.A != 0 {
		return t.BgDefault
	}
	return t.Background
}

// ForegroundColor возвращает цвет текста по умолчанию.
func (t *Theme) ForegroundColor() color.RGBA {
	if t == nil {
		return color.RGBA{R: 0xd0, G: 0xd0, B: 0xd0, A: 0xff}
	}
	return t.Foreground
}

// EnsurePalette достраивает палитру, если тема собрана не через Build.
func (t *Theme) EnsurePalette() {
	if t == nil {
		return
	}
	if t.Palette[255].A == 0 {
		_ = t.Build()
	}
}

// EOF: "theme.go"
