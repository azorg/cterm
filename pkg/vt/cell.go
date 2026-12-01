// File: "cell.go"

package vt

import "image/color"

// Cell - клетка экрана. Размер структуры ровно 16 байт (проверяется
// тестом Test_Cell_Size): руна, цвет текста, цвет фона и упакованные
// атрибуты с шириной.
type Cell struct {
	// R - базовая руна клетки; 0 означает пустую клетку.
	//
	// Комбинирующие символы (диакритика, эмодзи-последовательности) в
	// клетку не помещаются: они хранятся в line.extra по номеру колонки
	// (редкий случай, поэтому платим за него только когда он встречается).
	R rune

	// FG - цвет текста в упакованном виде (см. PackedColor), 0 - умолчание темы.
	FG uint32

	// BG - цвет фона в упакованном виде, 0 - умолчание темы.
	BG uint32

	// A - атрибуты: младшие 8 бит - Attr*, биты 16..23 - ширина (1 или 2),
	// биты 24..26 - стиль подчёркивания.
	A uint32
}

// Атрибуты клетки (младшие биты поля Cell.A).
const (
	// AttrBold - жирный текст (SGR 1).
	AttrBold uint32 = 1 << iota
	// AttrFaint - приглушённый текст (SGR 2).
	AttrFaint
	// AttrItalic - курсив (SGR 3).
	AttrItalic
	// AttrUnderline - подчёркивание (SGR 4).
	AttrUnderline
	// AttrBlink - мигание (SGR 5), медленное.
	AttrBlink
	// AttrReverse - инверсия цветов (SGR 7).
	AttrReverse
	// AttrConceal - невидимый текст (SGR 8).
	AttrConceal
	// AttrStrike - зачёркивание (SGR 9).
	AttrStrike
)

// Атрибуты стиля, которые хранятся в <mark>Cell.A</mark>, но приходят не
// из SGR-битов, а из отдельных параметров.
const (
	// attrWide - клетка занимает две колонки (широкий символ CJK).
	attrWide uint32 = 1 << 8
)

// Сдвиги упакованных значений в Cell.A.
const (
	widthShift     = 16 // ширина клетки (1 или 2)
	underlineShift = 24 // стиль подчёркивания (see Underline*)
	attrMask       = 0xff
	widthMask      = 0xff
)

// Стили подчёркивания (SGR 4:x).
const (
	// UnderlineNone - без подчёркивания.
	UnderlineNone = iota
	// UnderlineSingle - обычная линия (SGR 4).
	UnderlineSingle
	// UnderlineDouble - двойная линия (SGR 4:2).
	UnderlineDouble
	// UnderlineCurly - волнистая линия (SGR 4:3).
	UnderlineCurly
	// UnderlineDotted - пунктир (SGR 4:4).
	UnderlineDotted
	// UnderlineDashed - штрих (SGR 4:5).
	UnderlineDashed
)

// Width возвращает ширину клетки в колонках (1 или 2).
func (c Cell) Width() int {
	if w := int((c.A >> widthShift) & widthMask); w > 0 {
		return w
	}
	return 1
}

// Underline возвращает стиль подчёркивания клетки.
func (c Cell) Underline() int { return int((c.A >> underlineShift) & 0x7) }

// setWidth устанавливает ширину клетки.
func (c *Cell) setWidth(w int) {
	c.A = c.A&^(widthMask<<widthShift) | uint32(w&widthMask)<<widthShift
}

// setUnderline устанавливает стиль подчёркивания.
func (c *Cell) setUnderline(u int) {
	c.A = c.A&^(0x7<<underlineShift) | uint32(u&0x7)<<underlineShift
}

// IsZero сообщает, что клетка пустая и без оформления.
func (c Cell) IsZero() bool { return c.R == 0 && c.FG == 0 && c.BG == 0 && c.A == 0 }

// Маркеры упакованных цветов (старший байт):
//
//	0x00 - цвет не задан (умолчание темы);
//	0x01 - индекс палитры 0..255 (младший байт);
//	0x02 - прямой RGB в младших 24 битах.
const (
	colorNone    uint32 = 0x00000000
	colorPalette uint32 = 0x01000000
	colorRGB     uint32 = 0x02000000
)

// PackedColor - цвет в упакованном виде для Cell.FG/Cell.BG.
type PackedColor = uint32

// PaletteColor упаковывает индекс палитры (0..255).
func PaletteColor(i int) PackedColor {
	return colorPalette | uint32(i&0xff)
}

// RGBColor упаковывает прямой цвет (truecolor).
func RGBColor(r, g, b uint8) PackedColor {
	return colorRGB | uint32(r)<<16 | uint32(g)<<8 | uint32(b)
}

// IsNone сообщает, что цвет не задан (используется умолчание темы).
func IsNone(c PackedColor) bool { return c == colorNone }

// PaletteIndex возвращает индекс палитры и true, если цвет - индекс.
func PaletteIndex(c PackedColor) (int, bool) {
	if c&0xff000000 == colorPalette {
		return int(c & 0xff), true
	}
	return 0, false
}

// Split возвращает компоненты прямого цвета и true, если цвет - RGB.
func Split(c PackedColor) (r, g, b uint8, ok bool) {
	if c&0xff000000 == colorRGB {
		return uint8(c >> 16), uint8(c >> 8), uint8(c), true
	}
	return 0, 0, 0, false
}

// Color преобразует упакованный цвет в color.RGBA с учётом палитры темы.
// Если цвет не задан, возвращается def.
func (t *Theme) Color(c PackedColor, def color.RGBA) color.RGBA {
	if i, ok := PaletteIndex(c); ok {
		if t != nil {
			return t.Palette[i&0xff]
		}
		return def
	}
	if r, g, b, ok := Split(c); ok {
		return color.RGBA{R: r, G: g, B: b, A: 0xff}
	}
	return def
}

// EOF: "cell.go"
