// File: "conformance_test.go"

package vt

import (
	"strings"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Conformance-набор парсера: те же сценарии, что в golden-тестах
// Android-клиента (android/common/src/test/java/org/legacyproject/android/common/
// ui/term/VtTest.kt). Один движок - два клиента (Kotlin и Go), и поведение
// должно совпадать: сценарий, принятый в Android, обязан проходить и здесь.
//
// Отличия модели (и почему сценарий адаптирован, а не ослаблен):
//   - Android пишет в клетку готовый ARGB, мы - упакованный индекс цвета
//     (vt.PaletteColor), который разрешается темой при отрисовке: SGR-цвета
//     проверяются индексом палитры;
//   - стёртая клетка у нас ПУСТАЯ (R == 0, «умолчание»), в Android - ' '.
//     Наблюдаемое поведение одно (экран пустой), поэтому проверяется
//     ScreenText и допустимость обоих представлений;
//   - прокрутка ВНУТРИ региона (DECSTBM) в историю не попадает - так же,
//     как в xterm/VTE: в историю уходят только прокрутки всего экрана.
//     Android-тест ждал историю после региональной прокрутки - это
//     расхождение Android, здесь проверяется семантика xterm.
//
// spec: T1
func Test_Conformance_PlainTextAppears(t *testing.T) {
	// VtTest.plainTextAppears
	term, err := New(20, 5)
	require.NoError(t, err)
	_, _ = term.Write([]byte("hello"))

	require.Equal(t, 'h', term.Cell(0, 0).R)
	require.Equal(t, 'o', term.Cell(4, 0).R)
	require.Contains(t, term.ScreenText(), "hello")
}

// spec: T1
func Test_Conformance_CursorPosition(t *testing.T) {
	// VtTest.cursorPosition
	term, err := New(20, 5)
	require.NoError(t, err)
	_, _ = term.Write([]byte("\x1b[3;5H"))

	x, y, _ := term.Cursor()
	require.Equal(t, 4, x, "колонка 5 -> индекс 4")
	require.Equal(t, 2, y, "строка 3 -> индекс 2")
}

// spec: T1
func Test_Conformance_ClearDisplay(t *testing.T) {
	// VtTest.clearDisplay
	term, err := New(10, 3)
	require.NoError(t, err)
	_, _ = term.Write([]byte("abc"))
	_, _ = term.Write([]byte("\x1b[2J"))

	for y := 0; y < 3; y++ {
		for x := 0; x < 10; x++ {
			r := term.Cell(x, y).R
			require.True(t, r == 0 || r == ' ',
				"клетка %d,%d пустая или пробел, получено %q", x, y, r)
		}
	}
	require.Equal(t, "", strings.TrimSpace(term.ScreenText()), "экран пуст")
}

// spec: T1
func Test_Conformance_EraseLine(t *testing.T) {
	// VtTest.eraseLine
	term, err := New(10, 3)
	require.NoError(t, err)
	_, _ = term.Write([]byte("abc"))
	_, _ = term.Write([]byte("\x1b[2K"))

	for x := 0; x < 10; x++ {
		r := term.Cell(x, 0).R
		require.True(t, r == 0 || r == ' ',
			"колонка %d стёрта, получено %q", x, r)
	}
}

// spec: T1
func Test_Conformance_SGRForeground(t *testing.T) {
	// VtTest.sgrForeground: в Android клетка хранит 0xFFE06C75 (тема dark).
	term, err := New(10, 3)
	require.NoError(t, err)
	_, _ = term.Write([]byte("\x1b[31mx"))

	require.Equal(t, PaletteColor(1), term.Cell(0, 0).FG, "ANSI-красный")
	// Через тему тот же цвет, что в Android: E06C75.
	dark, ok := BuiltinTheme("dark")
	require.True(t, ok)
	require.Equal(t, uint8(0xE0), dark.Color(term.Cell(0, 0).FG, dark.Foreground).R)
	require.Equal(t, uint8(0x6C), dark.Color(term.Cell(0, 0).FG, dark.Foreground).G)
	require.Equal(t, uint8(0x75), dark.Color(term.Cell(0, 0).FG, dark.Foreground).B)
}

// spec: T1
func Test_Conformance_SGRBold(t *testing.T) {
	// VtTest.sgrBold
	term, err := New(10, 3)
	require.NoError(t, err)
	_, _ = term.Write([]byte("\x1b[1mx"))
	require.True(t, term.Cell(0, 0).A&AttrBold != 0, "атрибут bold")
}

// spec: T1
func Test_Conformance_ScrollRegion(t *testing.T) {
	// VtTest.scrollRegion
	term, err := New(10, 5)
	require.NoError(t, err)
	term.SetScrollback(1000)
	_, _ = term.Write([]byte("\x1b[1;3r"))
	_, _ = term.Write([]byte("\x1b[3;1H"))
	_, _ = term.Write([]byte("a\nb"))
	// Внутри региона: 'a' поднялось на строку, 'b' - на следующей.
	// LF двигает курсор вниз, НЕ возвращая его в начало строки (xterm):
	// 'b' попадает в колонку 1, а не 0 (Android-движок делает CR+LF).
	require.Equal(t, 'a', term.Cell(0, 1).R)
	require.Equal(t, 'b', term.Cell(1, 2).R)
	// В историю региональная прокрутка не попадает (как в xterm/VTE).
	require.Equal(t, 0, term.ScrollbackLen(),
		"прокрутка региона не уходит в историю")
}

// spec: T1
func Test_Conformance_AltScreen(t *testing.T) {
	// VtTest.altScreen
	term, err := New(10, 3)
	require.NoError(t, err)
	_, _ = term.Write([]byte("main"))
	_, _ = term.Write([]byte("\x1b[?1049h"))
	_, _ = term.Write([]byte("\x1b[2Jalt"))
	require.True(t, term.Modes().AltScreen, "alternate screen включён")
	_, _ = term.Write([]byte("\x1b[?1049l"))
	require.False(t, term.Modes().AltScreen, "alternate screen выключен")
	require.Equal(t, 'm', term.Cell(0, 0).R, "основной экран сохранён")
}

// spec: T1
func Test_Conformance_DSRResponse(t *testing.T) {
	// VtTest.dsrResponse
	term, err := New(10, 3)
	require.NoError(t, err)
	var replies []string
	term.SetCallbacks(Callbacks{Reply: func(b []byte) {
		replies = append(replies, string(b))
	}})
	_, _ = term.Write([]byte("\x1b[6n"))
	require.True(t, len(replies) > 0, "ответ на DSR")
	found := false
	for _, r := range replies {
		if strings.Contains(r, "1;1R") {
			found = true
		}
	}
	require.True(t, found, "курсор в 1;1: %v", replies)
}

// spec: T1
func Test_Conformance_BracketedPasteMode(t *testing.T) {
	// VtTest.bracketedPasteMode
	term, err := New(10, 3)
	require.NoError(t, err)
	_, _ = term.Write([]byte("\x1b[?2004h"))
	require.True(t, term.Modes().BracketedPaste)
	_, _ = term.Write([]byte("\x1b[?2004l"))
	require.False(t, term.Modes().BracketedPaste)
}

// spec: T1
func Test_Conformance_BackspaceAndTab(t *testing.T) {
	// VtTest.backspaceAndTab
	term, err := New(20, 3)
	require.NoError(t, err)
	_, _ = term.Write([]byte("ab"))
	_, _ = term.Write([]byte("\b"))
	x, _, _ := term.Cursor()
	require.Equal(t, 1, x, "Backspace сдвинул курсор на клетку")
	_, _ = term.Write([]byte("\t"))
	x, _, _ = term.Cursor()
	require.Equal(t, 8, x, "табуляция до следующей позиции (8)")
}

// spec: T1
func Test_Conformance_ScrollbackLimit(t *testing.T) {
	// VtTest.scrollbackLimit
	term, err := New(10, 3)
	require.NoError(t, err)
	term.SetScrollback(5)
	for i := 0; i < 7; i++ {
		_, _ = term.Write([]byte("line\n"))
	}
	require.True(t, term.ScrollbackLen() <= 5,
		"история ограничена 5 строками, сейчас %d", term.ScrollbackLen())
}

// spec: T1
func Test_Conformance_NewlineWraps(t *testing.T) {
	// VtTest.newlineWraps
	term, err := New(5, 3)
	require.NoError(t, err)
	_, _ = term.Write([]byte("abcde"))
	_, _ = term.Write([]byte("f"))
	require.Equal(t, 'f', term.Cell(0, 1).R, "перенос на следующую строку")
}

// EOF: "conformance_test.go"
