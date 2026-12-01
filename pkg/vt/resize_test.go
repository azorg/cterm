// File: "resize_test.go"

package vt

import (
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_Resize_KeepsLineContent - регресс 2026.11.20: при временном сужении
// (переход плитки<->вкладки) хвост длинной строки обрезался НАВСЕГДА, и
// содержимое/история «менялись сами собой». Теперь строка не обрезается:
// при возврате ширины текст виден целиком.
func Test_Resize_KeepsLineContent(t *testing.T) {
	term, err := New(20, 3)
	require.NoError(t, err)
	_, err = term.Write([]byte("0123456789ABCDEFGHIJ"))
	require.NoError(t, err)

	require.NoError(t, term.Resize(10, 3))
	// В узком экране видно только первые 10 знаков.
	require.Equal(t, '0', term.Cell(0, 0).R)
	require.Equal(t, '9', term.Cell(9, 0).R)

	// Ширина вернулась - хвост строки на месте (не потерян при сужении).
	require.NoError(t, term.Resize(20, 3))
	require.Equal(t, 'J', term.Cell(19, 0).R)
	require.Equal(t, 'A', term.Cell(10, 0).R)
}

// Test_Resize_GrowKeepsTop - рост: содержимое остаётся на месте, пустые
// строки добавляются снизу; история НЕ подтягивается (SPEC W11a).
func Test_Resize_GrowKeepsTop(t *testing.T) {
	term, err := New(20, 4)
	require.NoError(t, err)
	term.SetScrollback(100)
	_, err = term.Write([]byte("first\r\nsecond"))
	require.NoError(t, err)
	require.Equal(t, 'f', term.Cell(0, 0).R)

	require.NoError(t, term.Resize(20, 8))
	require.Equal(t, 'f', term.Cell(0, 0).R, "первая строка осталась первой")
	require.Equal(t, 's', term.Cell(0, 1).R)
	for y := 4; y < 8; y++ {
		if got := term.Cell(0, y).R; got != 0 && got != ' ' {
			t.Fatalf("строка %d должна быть пустой, получено %q", y, got)
		}
	}
}

// Test_Resize_ShrinkKeepsPrompt - регресс 2026.11.20: при сужении высоты
// (перестановка/перестройка раскладки) ПУСТЫЕ строки снизу убираются без
// отправки в историю, поэтому приглашение программы (python3, оболочка) в
// начале экрана остаётся видимым, а не «уезжает» в прокрутку.
func Test_Resize_ShrinkKeepsPrompt(t *testing.T) {
	term, err := New(20, 6)
	require.NoError(t, err)
	term.SetScrollback(100)
	// Приглашение в первой строке, ниже - пустые строки экрана.
	_, err = term.Write([]byte(">>> "))
	require.NoError(t, err)

	require.NoError(t, term.Resize(20, 3))
	// Приглашение на месте, истории не прибавилось.
	require.Equal(t, '>', term.Cell(0, 0).R)
	require.Equal(t, int32(0), int32(term.ScrollbackLen()),
		"пустые строки не должны попадать в историю")
}

// Test_Resize_GrowKeepsContentAtTop - SPEC W11a: при увеличении высоты
// строки на экране остаются на местах, снизу появляются пустые; история
// НЕ подтягивается (иначе полноэкранные программы «съезжают»: mc при
// resize + Ctrl+O оставлял «грязный» экран, регресс 2026.11.21).
func Test_Resize_GrowKeepsContentAtTop(t *testing.T) {
	term, err := New(20, 4)
	require.NoError(t, err)
	term.SetScrollback(100)
	// 10 строк в экране высотой 4 → 6 строк уходят в историю.
	_, err = term.Write([]byte("l0\r\nl1\r\nl2\r\nl3\r\nl4\r\nl5\r\nl6\r\nl7\r\nl8\r\nl9"))
	require.NoError(t, err)
	require.Equal(t, 'l', term.Cell(0, 0).R)
	require.Equal(t, '6', term.Cell(1, 0).R, "на экране последние 4 строки")

	scrollback := term.ScrollbackLen()
	require.NoError(t, term.Resize(20, 8))
	require.Equal(t, '6', term.Cell(1, 0).R,
		"первая видимая строка осталась на месте (l6)")
	require.Equal(t, '9', term.Cell(1, 3).R, "последняя на месте (l9)")
	require.Equal(t, scrollback, term.ScrollbackLen(),
		"рост не тянет строки из истории")
	for y := 4; y < 8; y++ {
		if got := term.Cell(0, y).R; got != 0 && got != ' ' {
			t.Fatalf("строка %d должна быть пустой, получено %q", y, got)
		}
	}
}

// Test_Resize_MainShrinkPushesTop - обычный экран: сужение уводит верхние
// строки в историю (как в xterm).
func Test_Resize_MainShrinkPushesTop(t *testing.T) {
	term, err := New(20, 4)
	require.NoError(t, err)
	term.SetScrollback(100)
	if _, err := term.Write([]byte("one\r\ntwo\r\nthree\r\nfour")); err != nil {
		t.Fatal(err)
	}
	if err := term.Resize(20, 2); err != nil {
		t.Fatal(err)
	}
	if n := term.ScrollbackLen(); n != 2 {
		t.Fatalf("в историю ушло %d строк, ждали 2", n)
	}
	if got := term.Cell(0, 0).R; got != 't' {
		t.Fatalf("первая видимая строка %q, ждали 'three'", got)
	}
}

// EOF: "resize_test.go"
