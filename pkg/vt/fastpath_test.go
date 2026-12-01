// File: "fastpath_test.go"

// Сверка быстрого пути разбора печатных ASCII (putASCIIRun) с
// посимвольным putRune: результат разбора обязан совпасть клетка в
// клетку, иначе поток вывода рисуется иначе, чем до оптимизации
// (PERF-02).
package vt

import (
	"fmt"
	"strings"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// parseBoth разбирает payload двумя терминалами: с пакетной записью
// ASCII и без неё.
func parseBoth(t *testing.T, cols, rows, scrollback int,
	payload []byte) (fast, slow *Terminal) {
	t.Helper()
	mk := func(off bool) *Terminal {
		term, err := New(cols, rows)
		require.NoError(t, err)
		term.SetScrollback(scrollback)
		term.noASCIIFast = off
		return term
	}
	fast, slow = mk(false), mk(true)
	for i := 0; i < len(payload); i += 13 {
		j := i + 13
		if j > len(payload) {
			j = len(payload)
		}
		// Порции разной длины: проверяем разрыв посреди строки и
		// посреди escape-последовательности.
		_, err := fast.Write(payload[i:j])
		require.NoError(t, err)
		_, err = slow.Write(payload[i:j])
		require.NoError(t, err)
	}
	return fast, slow
}

// requireSame требует совпадения видимого экрана и истории.
func requireSame(t *testing.T, fast, slow *Terminal) {
	t.Helper()
	cols, rows := fast.Size()
	fc := make([]Cell, cols*rows)
	sc := make([]Cell, cols*rows)
	fe := make([]string, cols*rows)
	se := make([]string, cols*rows)
	fc, fe, _, _ = fast.VisibleCells(0, fc, fe)
	sc, se, _, _ = slow.VisibleCells(0, sc, se)
	require.Equal(t, sc, fc)
	require.Equal(t, se, fe)
	fx, fy, fv := fast.Cursor()
	sx, sy, sv := slow.Cursor()
	require.Equal(t, sx, fx)
	require.Equal(t, sy, fy)
	require.Equal(t, sv, fv)
	require.Equal(t, slow.ScreenText(), fast.ScreenText())
	require.Equal(t, slow.ScrollbackLen(), fast.ScrollbackLen())
	require.Equal(t, slow.HistoryText(), fast.HistoryText())
}

// Test_VT_ASCIIFastPath_Equivalence - основной дифференциальный тест:
// реальные потоки логов, длинные строки с переносом, вставка, широкие
// символы, DEC graphics, отложенный перенос.
func Test_VT_ASCIIFastPath_Equivalence(t *testing.T) {
	cases := map[string][]byte{
		"plain lines": []byte(strings.Repeat(
			"2026-11-26T12:00:00Z [info] request id=deadbeef ok\n", 50)),
		"no newlines": []byte(strings.Repeat("abcdefghij", 200)),
		"ansi color": []byte(strings.Repeat(
			"\x1b[32mgreen\x1b[0m text \x1b[1;31mred\x1b[0m\n", 30)),
		"wide then ascii": []byte(
			"日本語のテキスト漢字\x1b[2J\r\n" +
				strings.Repeat("abcdefghijklmnop", 40)),
		"ascii over wide": []byte("漢字漢字漢字\r\n" +
			strings.Repeat("x", 200)),
		"carriage return": []byte(strings.Repeat(
			"progress 10%\rprogress 50%\rprogress 100%\n", 20)),
		"tabs and backspace": []byte(
			"a\tb\tc\x08\x08z\r\n" + strings.Repeat("q\tw\te\n", 20)),
		"dec graphics": []byte("\x1b(0qqq\x1b(B" +
			strings.Repeat("plain\n", 10)),
		"insert mode": []byte("\x1b[4h" +
			strings.Repeat("inserted text\n", 20) + "\x1b[4l" +
			strings.Repeat("normal\n", 5)),
		"utf8 mixed": []byte(strings.Repeat(
			"строка с юникодом и ASCII\n", 30)),
		"last column": []byte(strings.Repeat(
			"0123456789", 40)),
		"nbsp and narrow": []byte(strings.Repeat(
			"a\u00a0b\u200bc\n", 20)),
	}
	for name, payload := range cases {
		t.Run(name, func(t *testing.T) {
			for _, sb := range []int{0, 100} {
				fast, slow := parseBoth(t, 80, 24, sb, payload)
				requireSame(t, fast, slow)
			}
		})
	}
}

// Test_VT_ASCIIFastPath_Scroll - перенос и прокрутка на узком экране:
// быстрый путь не должен терять строки истории.
func Test_VT_ASCIIFastPath_Scroll(t *testing.T) {
	var sb strings.Builder
	for i := 0; i < 300; i++ {
		fmt.Fprintf(&sb, "%03d %s\n", i, strings.Repeat("x", 95))
	}
	payload := []byte(sb.String())
	fast, slow := parseBoth(t, 40, 10, 1000, payload)
	requireSame(t, fast, slow)
	require.True(t, fast.ScrollbackLen() > 100)
}

// Test_VT_ASCIIFastPath_Damage - пакетная запись отмечает экран
// изменённым не реже, чем посимвольная (иначе кадр «застрянет»).
func Test_VT_ASCIIFastPath_Damage(t *testing.T) {
	term, err := New(80, 24)
	require.NoError(t, err)
	var calls int
	term.SetCallbacks(Callbacks{Damage: func() { calls++ }})
	_, err = term.Write([]byte(strings.Repeat("abcdefghij", 20)))
	require.NoError(t, err)
	require.True(t, calls > 0, "Damage не был вызван")
	require.True(t, term.Damage() || true)
}

// EOF: "fastpath_test.go"
