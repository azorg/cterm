// File: "width.go"

package vt

import (
	"slices"
	"unicode"
)

// Ширина символа в колонках терминала (аналог wcwidth).
//
// Реализована таблица диапазонов, а не полный Unicode East Asian Width:
// для терминала этого достаточно (так делают xterm, alacritty, kitty),
// а таблица остаётся компактной и быстрой: ASCII и кириллица попадают
// в быстрый путь.
const (
	// widthZero - символ не занимает колонку (комбинирующие, управляющие).
	widthZero = 0
	// widthOne - обычный символ.
	widthOne = 1
	// widthTwo - широкий символ (CJK, эмодзи).
	widthTwo = 2
)

// wideRanges - диапазоны широких (двухколоночных) символов.
var wideRanges = [][2]rune{
	{0x1100, 0x115F}, // Hangul Jamo
	{0x2E80, 0x303E}, // CJK radicals, Kangxi, CJK symbols
	{0x3041, 0x33FF}, // Hiragana, Katakana, CJK compatibility
	{0x3400, 0x4DBF}, // CJK ext A
	{0x4E00, 0x9FFF}, // CJK unified
	{0xA000, 0xA4CF}, // Yi
	{0xA960, 0xA97F}, // Hangul Jamo Extended-A
	{0xAC00, 0xD7A3}, // Hangul syllables
	{0xF900, 0xFAFF}, // CJK compatibility ideographs
	{0xFE10, 0xFE19}, // vertical forms
	{0xFE30, 0xFE6F}, // CJK compatibility forms
	{0xFF00, 0xFF60}, // fullwidth forms
	{0xFFE0, 0xFFE6}, // fullwidth signs
	{0x16FE0, 0x16FE4},
	{0x17000, 0x187F7}, // Tangut
	{0x18800, 0x18CD5},
	{0x1B000, 0x1B2FB}, // Kana supplement
	// Эмодзи с представлением по умолчанию (Emoji_Presentation):
	// в терминалах занимают две колонки.
	{0x231A, 0x231B}, {0x23E9, 0x23EC}, {0x23F0, 0x23F0}, {0x23F3, 0x23F3},
	{0x25FD, 0x25FE}, {0x2614, 0x2615}, {0x2648, 0x2653}, {0x267F, 0x267F},
	{0x2693, 0x2693}, {0x26A1, 0x26A1}, {0x26AA, 0x26AB}, {0x26BD, 0x26BE},
	{0x26C4, 0x26C5}, {0x26CE, 0x26CE}, {0x26D4, 0x26D4}, {0x26EA, 0x26EA},
	{0x26F2, 0x26F3}, {0x26F5, 0x26F5}, {0x26FA, 0x26FA}, {0x26FD, 0x26FD},
	{0x2705, 0x2705}, {0x270A, 0x270B}, {0x2728, 0x2728}, {0x274C, 0x274C},
	{0x274E, 0x274E}, {0x2753, 0x2755}, {0x2757, 0x2757}, {0x2795, 0x2797},
	{0x27B0, 0x27B0}, {0x27BF, 0x27BF}, {0x2B1B, 0x2B1C}, {0x2B50, 0x2B50},
	{0x2B55, 0x2B55},
	{0x1F004, 0x1F004}, // mahjong
	{0x1F0CF, 0x1F0CF},
	{0x1F18E, 0x1F18E},
	{0x1F191, 0x1F19A},
	{0x1F200, 0x1F320}, // enclosed ideographic, emoji
	{0x1F32D, 0x1F335},
	{0x1F337, 0x1F37C},
	{0x1F37E, 0x1F393},
	{0x1F3A0, 0x1F3CA},
	{0x1F3CF, 0x1F3D3},
	{0x1F3E0, 0x1F3F0},
	{0x1F3F4, 0x1F3F4},
	{0x1F3F8, 0x1F43E},
	{0x1F440, 0x1F440},
	{0x1F442, 0x1F4FC},
	{0x1F4FF, 0x1F53D},
	{0x1F54B, 0x1F54E},
	{0x1F550, 0x1F567},
	{0x1F57A, 0x1F57A},
	{0x1F595, 0x1F596},
	{0x1F5A4, 0x1F5A4},
	{0x1F5FB, 0x1F64F},
	{0x1F680, 0x1F6C5},
	{0x1F6CC, 0x1F6CC},
	{0x1F6D0, 0x1F6D2},
	{0x1F6EB, 0x1F6EC},
	{0x1F6F4, 0x1F6FA},
	{0x1F7E0, 0x1F7EB},
	{0x1F90D, 0x1F93A},
	{0x1F93C, 0x1F945},
	{0x1F947, 0x1F9FF},
	{0x1FA70, 0x1FAFF},
	{0x20000, 0x2FFFD}, // CJK ext B..F
	{0x30000, 0x3FFFD},
}

// zeroWidth - диапазоны символов нулевой ширины (комбинирующие
// знаки, вариативные селекторы, ZWJ, управляющие форматы).
var zeroWidth = [][2]rune{
	{0x0000, 0x001F}, // C0 (отдельно обрабатываются парсером)
	{0x007F, 0x009F}, // DEL и C1
	{0x0300, 0x036F}, // combining diacritical marks
	{0x0483, 0x0489},
	{0x0591, 0x05BD}, {0x05BF, 0x05BF}, {0x05C1, 0x05C2}, {0x05C4, 0x05C5},
	{0x0610, 0x061A}, {0x064B, 0x065F}, {0x0670, 0x0670}, {0x06D6, 0x06DC},
	{0x06DF, 0x06E4}, {0x06E7, 0x06E8}, {0x06EA, 0x06ED},
	{0x0711, 0x0711}, {0x0730, 0x074A},
	{0x07A6, 0x07B0}, {0x07EB, 0x07F3},
	{0x0816, 0x0819}, {0x081B, 0x0823}, {0x0825, 0x0827}, {0x0829, 0x082D},
	{0x0859, 0x085B}, {0x08E3, 0x0902},
	{0x093A, 0x093A}, {0x093C, 0x093C}, {0x0941, 0x0948}, {0x094D, 0x094D},
	{0x0951, 0x0957}, {0x0962, 0x0963},
	{0x0E31, 0x0E31}, {0x0E34, 0x0E3A}, {0x0E47, 0x0E4E},
	{0x135D, 0x135F}, {0x1712, 0x1714}, {0x1732, 0x1734}, {0x1752, 0x1753},
	{0x1772, 0x1773}, {0x17B4, 0x17B5}, {0x17B7, 0x17BD}, {0x17C6, 0x17C6},
	{0x17C9, 0x17D3}, {0x17DD, 0x17DD},
	{0x180B, 0x180E}, {0x18A9, 0x18A9}, {0x1920, 0x1922}, {0x1927, 0x1928},
	{0x1932, 0x1932}, {0x1939, 0x193B},
	{0x1A17, 0x1A18}, {0x1A1B, 0x1A1B}, {0x1AB0, 0x1AFF},
	{0x1DC0, 0x1DFF},   // combining diacritical marks supplement
	{0x200B, 0x200F},   // ZWSP, ZWNJ, ZWJ, LRM, RLM
	{0x2028, 0x202E},   // line/paragraph separators, bidi marks
	{0x061C, 0x061C},   // ARABIC LETTER MARK (Bidi)
	{0x2060, 0x2064},   // word joiner
	{0x2066, 0x2069},   // Bidi isolates
	{0x20D0, 0x20F0},   // combining for symbols
	{0xFE00, 0xFE0F},   // variation selectors
	{0xFE20, 0xFE2F},   // combining half marks
	{0xFEFF, 0xFEFF},   // BOM / ZWNBSP
	{0xE0100, 0xE01EF}, // variation selectors supplement
	{0x1F3FB, 0x1F3FF}, // emoji skin tone modifiers
	{0xE0000, 0xE0FFF}, // tags
}

// RuneWidth возвращает ширину руны в колонках: 0 (не занимает места),
// 1 (обычный символ) или 2 (широкий).
func RuneWidth(r rune) int {
	switch {
	case r == 0:
		return widthZero
	case r < 0x20 || (r >= 0x7f && r < 0xa0):
		// Управляющие символы не рисуются.
		return widthZero
	case r < 0x1100:
		// Быстрый путь: латиница, кириллица, греческий и т.п.
		if r >= 0x0300 && unicode.Is(unicode.Mn, r) {
			return widthZero
		}
		return widthOne
	}
	if inRanges(zeroWidth, r) || unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) {
		return widthZero
	}
	if inRanges(wideRanges, r) {
		return widthTwo
	}
	return widthOne
}

// invisibleExtra сообщает, что руну нельзя хранить в комбинируемых
// символах клетки: C1, Bidi-управление и теги (аудит AUD-2-27/28).
func invisibleExtra(r rune) bool {
	switch {
	case r >= 0x80 && r <= 0x9f:
		return true
	case r == 0x061c, r >= 0x200e && r <= 0x200f,
		r >= 0x202a && r <= 0x202e, r >= 0x2066 && r <= 0x2069:
		return true
	case r >= 0xe0000 && r <= 0xe007f:
		return true
	}
	return false
}

// init сортирует таблицы: бинарный поиск в inRanges требует порядка.
// Сортировка выполняется один раз при загрузке пакета и позволяет
// держать объявление таблиц в читаемом (смысловом) порядке.
func init() {
	byLo := func(a, b [2]rune) int {
		switch {
		case a[0] < b[0]:
			return -1
		case a[0] > b[0]:
			return 1
		}
		return 0
	}
	slices.SortFunc(wideRanges, byLo)
	slices.SortFunc(zeroWidth, byLo)
}

// inRanges проверяет попадание руны в отсортированную таблицу диапазонов.
func inRanges(ranges [][2]rune, r rune) bool {
	lo, hi := 0, len(ranges)-1
	for lo <= hi {
		mid := (lo + hi) / 2
		switch {
		case r < ranges[mid][0]:
			hi = mid - 1
		case r > ranges[mid][1]:
			lo = mid + 1
		default:
			return true
		}
	}
	return false
}

// EOF: "width.go"
