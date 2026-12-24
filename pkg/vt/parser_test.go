// File: "parser_test.go"

package vt

import (
	"strings"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// newTest создаёт терминал 10x4 для тестов.
func newTest(t *testing.T) *Terminal {
	t.Helper()
	term, err := New(10, 4)
	require.NoError(t, err)
	return term
}

// writeStr пишет строку в терминал.
func writeStr(t *testing.T, term *Terminal, s string) {
	t.Helper()
	if _, err := term.Write([]byte(s)); err != nil {
		t.Fatalf("Write(%q) = %v", s, err)
	}
}

// Test_Parser_PlainText проверяет простой текст, CR/LF и автоперенос.
func Test_Parser_PlainText(t *testing.T) {
	term := newTest(t)
	// Одиночный LF двигает курсор вниз, сохраняя колонку (как в xterm:
	// перевод строки в pty обычно приходит как CRLF).
	writeStr(t, term, "abc\ndef")
	require.Equal(t, "abc\n   def", term.ScreenText())

	// Автоперенос на границе экрана (10 колонок).
	term = newTest(t)
	writeStr(t, term, strings.Repeat("x", 10)+"Y")
	require.Equal(t, strings.Repeat("x", 10)+"\nY", term.ScreenText())

	// CR возвращает курсор в начало строки, LF опускает на строку.
	term = newTest(t)
	writeStr(t, term, "abc\rX")
	require.Equal(t, "Xbc", term.ScreenText())
}

// Test_Parser_Cursor проверяет движения курсора.
func Test_Parser_Cursor(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"CUP", "\x1b[2;3HA", "\n  A"},
		{"CUP default", "\x1b[HA", "A"},
		{"CUU/CUD/CUF/CUB", "a\x1b[2Bb\x1b[2Ac", "a c\n\n b"},
		{"CHA", "abcdef\x1b[2GX", "aXcdef"},
		{"VPA", "a\x1b[3dB", "a\n\n B"},
		{"CNL", "a\x1b[2EB", "a\n\nB"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			term := newTest(t)
			writeStr(t, term, c.in)
			require.Equal(t, c.want, term.ScreenText())
		})
	}
}

// Test_Parser_Erase проверяет ED и EL.
func Test_Parser_Erase(t *testing.T) {
	term := newTest(t)
	// После записи в последнюю колонку курсор «ждёт переноса» на ней же,
	// поэтому CUB 2 даёт колонку 8 (1-based), а EL0 оставляет 7 символов.
	writeStr(t, term, "abcdefghij\x1b[2D\x1b[K")
	require.Equal(t, "abcdefg", term.ScreenText())

	term = newTest(t)
	writeStr(t, term, "abcdefghij\x1b[1;3H\x1b[1K")
	require.Equal(t, "   defghij", term.ScreenText())

	term = newTest(t)
	writeStr(t, term, "line1\r\nline2\x1b[2J")
	require.Equal(t, "", term.ScreenText())
}

// Test_Parser_SGR проверяет цвета и атрибуты.
func Test_Parser_SGR(t *testing.T) {
	term := newTest(t)

	// Базовый цвет текста (SGR 31) и фона (SGR 42).
	writeStr(t, term, "\x1b[31;42mA")
	c := term.Cell(0, 0)
	require.Equal(t, PackedColor(PaletteColor(1)), c.FG)
	require.Equal(t, PackedColor(PaletteColor(2)), c.BG)

	// Яркий цвет (SGR 91 -> палитра 9).
	writeStr(t, term, "\x1b[0m\x1b[91mB")
	require.Equal(t, PackedColor(PaletteColor(9)), term.Cell(1, 0).FG)

	// 256 цветов.
	writeStr(t, term, "\x1b[0m\x1b[38;5;123mC")
	require.Equal(t, PackedColor(PaletteColor(123)), term.Cell(2, 0).FG)

	// truecolor.
	writeStr(t, term, "\x1b[0m\x1b[38;2;10;20;30mD")
	require.Equal(t, PackedColor(RGBColor(10, 20, 30)), term.Cell(3, 0).FG)
	r, g, b, ok := Split(term.Cell(3, 0).FG)
	require.True(t, ok)
	require.Equal(t, uint8(10), r)
	require.Equal(t, uint8(20), g)
	require.Equal(t, uint8(30), b)

	// Атрибуты и сброс.
	writeStr(t, term, "\x1b[0m\x1b[1;4;7mE\x1b[0mF")
	require.True(t, term.Cell(4, 0).A&AttrBold != 0)
	require.True(t, term.Cell(4, 0).A&AttrUnderline != 0)
	require.True(t, term.Cell(4, 0).A&AttrReverse != 0)
	require.Equal(t, UnderlineSingle, term.Cell(4, 0).Underline())
	require.Equal(t, uint32(0), term.Cell(5, 0).A&AttrBold)

	// Стиль подчёркивания SGR 4:3 (волнистое).
	writeStr(t, term, "\x1b[0m\x1b[4:3mG")
	require.Equal(t, UnderlineCurly, term.Cell(6, 0).Underline())
}

// Test_Parser_WideChars проверяет широкие символы и их перезапись.
func Test_Parser_WideChars(t *testing.T) {
	term := newTest(t)
	writeStr(t, term, "世A")
	c := term.Cell(0, 0)
	require.Equal(t, rune('世'), c.R)
	require.Equal(t, 2, c.Width())
	// Вторая колонка пустая, символ 'A' стоит в третьей.
	require.Equal(t, rune('A'), term.Cell(2, 0).R)

	// Перезапись второй половины широкого символа чистит первую.
	term = newTest(t)
	writeStr(t, term, "世\x1b[1;2HX")
	require.Equal(t, rune(0), term.Cell(0, 0).R)
	require.Equal(t, rune('X'), term.Cell(1, 0).R)
}

// Test_Parser_InsertDelete проверяет ICH/DCH/ECH/IL/DL.
func Test_Parser_InsertDelete(t *testing.T) {
	term := newTest(t)
	writeStr(t, term, "abcdef\x1b[1;3H\x1b[2@")
	require.Equal(t, "ab  cdef", term.ScreenText())

	term = newTest(t)
	writeStr(t, term, "abcdef\x1b[1;3H\x1b[2P")
	require.Equal(t, "abef", term.ScreenText())

	term = newTest(t)
	writeStr(t, term, "abcdef\x1b[1;3H\x1b[2X")
	require.Equal(t, "ab  ef", term.ScreenText())

	term = newTest(t)
	// IL 2 в строке 2: вставляются две пустые строки, «3» и «4» уходят вниз.
	writeStr(t, term, "1\r\n2\r\n3\r\n4\x1b[2;1H\x1b[2L")
	require.Equal(t, "1\n\n\n2", term.ScreenText())

	// DL 2 в строке 2: удаляются «2» и «3», «4» поднимается.
	term = newTest(t)
	writeStr(t, term, "1\r\n2\r\n3\r\n4\x1b[2;1H\x1b[2M")
	require.Equal(t, "1\n4", term.ScreenText())
}

// Test_Parser_ScrollRegion проверяет DECSTBM и прокрутку внутри области.
func Test_Parser_ScrollRegion(t *testing.T) {
	term := newTest(t)
	// Область прокрутки со 2-й по 3-ю строку.
	writeStr(t, term, "top\r\n2\x1b[2;3r\x1b[3;1H\n\nX")
	// Строка «top» вне области прокрутки остаётся, «2» выдавлена вверх,
	// X печатается в последней строке области.
	require.Equal(t, "top\n\nX", term.ScreenText())
}

// Test_Parser_AltScreen проверяет alternate screen (1049).
func Test_Parser_AltScreen(t *testing.T) {
	term := newTest(t)
	writeStr(t, term, "main")
	writeStr(t, term, "\x1b[?1049h")
	require.True(t, term.Modes().AltScreen)
	require.Equal(t, "", term.ScreenText())

	writeStr(t, term, "alt")
	require.Equal(t, "alt", term.ScreenText())

	writeStr(t, term, "\x1b[?1049l")
	require.False(t, term.Modes().AltScreen)
	require.Equal(t, "main", term.ScreenText())
}

// Test_Parser_Charset проверяет DEC special graphics (ESC ( 0).
func Test_Parser_Charset(t *testing.T) {
	term := newTest(t)
	writeStr(t, term, "\x1b(0lqk\x1b(B")
	require.Equal(t, "┌─┐", term.ScreenText())

	// После ESC ( B обычные символы рисуются как есть.
	term = newTest(t)
	writeStr(t, term, "\x1b(0q\x1b(Bq")
	require.Equal(t, "─q", term.ScreenText())
}

// Test_Parser_OSC проверяет заголовок, cwd, гиперссылку и клипборд.
func Test_Parser_OSC(t *testing.T) {
	term := newTest(t)
	var title, cwd, link, clip string
	var bell int
	term.SetCallbacks(Callbacks{
		Title:            func(s string) { title = s },
		WorkingDirectory: func(s string) { cwd = s },
		Hyperlink:        func(s string) { link = s },
		Clipboard:        func(s string) { clip = s },
		Bell:             func() { bell++ },
	})

	writeStr(t, term, "\x1b]0;my title\x07")
	require.Equal(t, "my title", title)
	require.Equal(t, "my title", term.Title())

	writeStr(t, term, "\x1b]7;file://host/tmp/dir\x1b\\")
	require.Equal(t, "/tmp/dir", cwd)

	writeStr(t, term, "\x1b]8;;https://example.com\x07")
	require.Equal(t, "https://example.com", link)

	writeStr(t, term, "\x1b]52;c;YWJj\x07")
	require.Equal(t, "YWJj", clip)

	writeStr(t, term, "\x07")
	require.Equal(t, 1, bell)

	// OSC 8 без URL снимает ссылку.
	writeStr(t, term, "\x1b]8;;\x07")
	require.Equal(t, "", link)
}

// Test_Parser_DSR проверяет ответы на запросы (позиция курсора).
func Test_Parser_DSR(t *testing.T) {
	term := newTest(t)
	var replies [][]byte
	term.SetCallbacks(Callbacks{Reply: func(b []byte) { replies = append(replies, b) }})

	writeStr(t, term, "\x1b[3;4H\x1b[6n")
	require.Equal(t, 1, len(replies))
	require.Equal(t, "\x1b[3;4R", string(replies[0]))

	writeStr(t, term, "\x1b[5n")
	require.Equal(t, "\x1b[0n", string(replies[1]))
}

// Test_Parser_CellSizeQuery проверяет ответ на запрос геометрии клетки
// CSI 16 t (we масштабирует inline-изображения по ответу CSI 6;h;wt).
func Test_Parser_CellSizeQuery(t *testing.T) {
	term := newTest(t)
	var replies [][]byte
	term.SetCallbacks(Callbacks{Reply: func(b []byte) { replies = append(replies, b) }})

	// До SetCellSize - метрики клетки по умолчанию.
	writeStr(t, term, "\x1b[16t")
	require.Equal(t, "\x1b[6;16;8t", string(replies[0]))

	// После SetCellSize - реальная геометрия виджета.
	term.SetCellSize(10, 22)
	writeStr(t, term, "\x1b[16t")
	require.Equal(t, "\x1b[6;22;10t", string(replies[1]))

	// Другие запросы XTWINOPS и параметр без 16 не отвечают.
	writeStr(t, term, "\x1b[14t\x1b[18t")
	require.Equal(t, 2, len(replies))
}

// Test_Parser_Modes проверяет режимы мыши и bracketed paste.
func Test_Parser_Modes(t *testing.T) {
	term := newTest(t)
	writeStr(t, term, "\x1b[?1000h")
	require.Equal(t, MouseButton, term.Modes().MouseMode)
	writeStr(t, term, "\x1b[?1002h")
	require.Equal(t, MouseDrag, term.Modes().MouseMode)
	writeStr(t, term, "\x1b[?1000l")
	require.Equal(t, MouseDrag, term.Modes().MouseMode, "выключение 1000 не должно ломать 1002")
	writeStr(t, term, "\x1b[?1002l")
	require.Equal(t, MouseOff, term.Modes().MouseMode)
	writeStr(t, term, "\x1b[?1006h\x1b[?2004h")
	require.True(t, term.Modes().MouseSGR)
	require.True(t, term.Modes().BracketedPaste)
}

// Test_Parser_UTF8Broken проверяет, что битые байты не рвут поток.
func Test_Parser_UTF8Broken(t *testing.T) {
	term := newTest(t)
	writeStr(t, term, "a\xffb")
	got := term.ScreenText()
	require.Contains(t, got, "a")
	require.Contains(t, got, "b")

	// Неполная последовательность: Flush не должен паниковать.
	term = newTest(t)
	writeStr(t, term, "\xd0")
	term.Flush()
}

// Test_Parser_Reset проверяет RIS (ESC c).
func Test_Parser_Reset(t *testing.T) {
	term := newTest(t)
	writeStr(t, term, "text\x1b[31m\x1b[?1000h\x1b[?1049h")
	writeStr(t, term, "\x1bc")
	require.Equal(t, "", term.ScreenText())
	require.Equal(t, MouseOff, term.Modes().MouseMode)
	require.False(t, term.Modes().AltScreen)
	require.True(t, term.Modes().CursorVisible)
}

// Test_Parser_DECALN проверяет ESC # 8.
func Test_Parser_DECALN(t *testing.T) {
	term := newTest(t)
	writeStr(t, term, "\x1b#8")
	require.Equal(t, strings.Repeat("E", 10), strings.Split(term.ScreenText(), "\n")[0])
}

// Test_Parser_TabStops проверяет табуляцию и её сброс.
func Test_Parser_TabStops(t *testing.T) {
	term := newTest(t)
	writeStr(t, term, "\tX")
	require.Equal(t, "        X", term.ScreenText())

	// Сброс всех остановок: табуляция уводит в конец строки.
	term = newTest(t)
	writeStr(t, term, "\x1b[3g\tX")
	require.Equal(t, "         X", term.ScreenText())
}

// Test_Parser_Repeat проверяет REP (CSI b).
func Test_Parser_Repeat(t *testing.T) {
	term := newTest(t)
	writeStr(t, term, "a\x1b[3b")
	require.Equal(t, "aaaa", term.ScreenText())
}

// Test_Parser_CTRLChars проверяет BS, HT, SO/SI и перезапись.
func Test_Parser_CTRLChars(t *testing.T) {
	term := newTest(t)
	writeStr(t, term, "abc\bX")
	require.Equal(t, "abX", term.ScreenText())
}

// Test_Parser_EraseScrollback проверяет ED 3 (очистка истории).
func Test_Parser_EraseScrollback(t *testing.T) {
	term := newTest(t)
	term.SetScrollback(100)
	writeStr(t, term, strings.Repeat("line\n", 20))
	require.True(t, term.ScrollbackLen() > 0)
	writeStr(t, term, "\x1b[3J")
	require.Equal(t, 0, term.ScrollbackLen())
}

// Test_Parser_OriginMode проверяет DECOM (CSI ?6h).
func Test_Parser_OriginMode(t *testing.T) {
	term := newTest(t)
	writeStr(t, term, "\x1b[2;3r\x1b[?6h\x1b[1;1HX")
	// В origin mode строка 1 - это верх области прокрутки (строка 2).
	require.Equal(t, "\nX", term.ScreenText())
}

// Test_Parser_NoWrap проверяет DECAWM off: символы не переносятся.
func Test_Parser_NoWrap(t *testing.T) {
	term := newTest(t)
	writeStr(t, term, "\x1b[?7l"+strings.Repeat("x", 5))
	writeStr(t, term, strings.Repeat("y", 10))
	lines := strings.Split(term.ScreenText(), "\n")
	require.Equal(t, 1, len(lines))
	require.Equal(t, 10, len(lines[0]))
}

// Test_Parser_SoftReset проверяет DECSTR (CSI ! p).
func Test_Parser_SoftReset(t *testing.T) {
	term := newTest(t)
	writeStr(t, term, "\x1b[31;1m\x1b[?1h\x1b[!p")
	require.False(t, term.Modes().AppCursor)
	writeStr(t, term, "x")
	require.Equal(t, PackedColor(colorNone), term.Cell(0, 0).FG)
}

// Test_Parser_OSCColorQuery - регресс 2026.11.21: nvim (и vim) спрашивают
// цвет фона/текста через OSC 10;?/11;?/12;?. Без ответа nvim завершается
// с E1568 «Terminal did not respond to DSR request for 'background'».
func Test_Parser_OSCColorQuery(t *testing.T) {
	term, err := New(20, 5)
	require.NoError(t, err)
	var replies [][]byte
	term.SetCallbacks(Callbacks{Reply: func(b []byte) {
		replies = append(replies, append([]byte(nil), b...))
	}})
	writeStr(t, term, "\x1b]11;?\x07")
	require.Equal(t, 1, len(replies), "нет ответа на запрос цвета фона")
	got := string(replies[0])
	require.Contains(t, got, "\x1b]11;rgb:")
	require.Contains(t, got, "\x1b\\")

	// Установка цвета (не запрос) по-прежнему работает.
	writeStr(t, term, "\x1b]11;rgb:00/00/00\x07")
	bg := term.Theme().Background
	require.Equal(t, uint8(0), bg.R)
	require.Equal(t, uint8(0), bg.G)
	require.Equal(t, uint8(0), bg.B)
}

// Test_Parser_UTF8ChunkSplit - разбор не зависит от разбиения потока на
// порции (регресс бага 0008).
//
// Вывод программы приходит из pty порциями произвольного размера
// (widget.pump: Read -> Terminal.Write), и граница порции может попасть
// ВНУТРЬ многобайтовой UTF-8 последовательности. До исправления
// накопленная часть последовательности затиралась при следующем Write:
// ведущие байты терялись, а байты продолжения давали по символу замены
// (U+FFFD, рисуется вопросиком) на каждый. Для кириллицы (2 байта) это
// один «?» вместо буквы, для псевдографики и эмодзи (3-4 байта) - «??» и
// «???».
func Test_Parser_UTF8ChunkSplit(t *testing.T) {
	// Корпус: ASCII, кириллица, псевдографика, эмодзи, комбинирующие
	// знаки, битые байты и escape-последовательности вперемешку.
	corpus := []string{
		"привет мир",
		"a─b│c┌d",
		"x😀y👍z",
		"й\xcc\x81e", // «й» + комбинирующий акут
		"a\xffb",
		"текст\x1b[31mкрасный\x1b[0m",
		"\x1b[1;31mрамка─┬─┐\x1b[0m",
		"файл: /home/user/пример.txt (100%)",
		// Обрезанный символ перед управляющим байтом и перед ASCII:
		// накопленный хвост не должен «прилипать» к следующему символу.
		"\xe2\x94\x1b[31mb",
		"a\xe2\x94b",
		// Обрезанный символ в самом конце (сброс - Flush).
		"хвост\xe2\x94",
	}
	for _, src := range corpus {
		want := utf8Screen(t, src, nil)
		b := []byte(src)
		// Одна граница порции в любом месте.
		for at := 0; at <= len(b); at++ {
			got := utf8Screen(t, src, []int{at})
			require.Equal(t, want, got,
				"%q split at %d", src, at)
		}
		// Две границы: все пары (в т.ч. порции по одному байту).
		for a := 0; a <= len(b); a++ {
			for c := a; c <= len(b); c++ {
				got := utf8Screen(t, src, []int{a, c})
				require.Equal(t, want, got,
					"%q split at %d,%d", src, a, c)
			}
		}
	}
}

// utf8Screen разбирает src порциями, разрезанными в точках splits, и
// возвращает текст экрана; nil - одной порцией.
func utf8Screen(t *testing.T, src string, splits []int) string {
	t.Helper()
	term, err := New(40, 4)
	require.NoError(t, err)
	b := []byte(src)
	prev := 0
	for _, at := range splits {
		if at < prev || at > len(b) {
			t.Fatalf("bad split %d for %q", at, src)
		}
		term.Write(b[prev:at])
		prev = at
	}
	term.Write(b[prev:])
	term.Flush()
	return term.ScreenText()
}

// EOF: "parser_test.go"
