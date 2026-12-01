// File: "screen_test.go"

package vt

import (
	"fmt"
	"strings"
	"testing"
	"unsafe"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_Cell_Size проверяет, что клетка занимает ровно 16 байт: от этого
// зависит память под историю (100 тыс. строк при 120 колонках).
func Test_Cell_Size(t *testing.T) {
	require.Equal(t, uintptr(16), unsafe.Sizeof(Cell{}))
}

// Test_Cell_Width проверяет упаковку ширины и стиля подчёркивания.
func Test_Cell_Width(t *testing.T) {
	var c Cell
	require.Equal(t, 1, c.Width(), "по умолчанию ширина 1")
	c.setWidth(2)
	require.Equal(t, 2, c.Width())
	c.setWidth(1)
	require.Equal(t, 1, c.Width())
	require.Equal(t, UnderlineNone, c.Underline())

	c.setUnderline(UnderlineCurly)
	require.Equal(t, UnderlineCurly, c.Underline())
	require.Equal(t, 1, c.Width(), "стиль подчёркивания не портит ширину")
	require.Equal(t, uintptr(16), unsafe.Sizeof(c))
}

// Test_Color_Packing проверяет упаковку цветов.
func Test_Color_Packing(t *testing.T) {
	require.True(t, IsNone(colorNone))

	i, ok := PaletteIndex(PaletteColor(196))
	require.True(t, ok)
	require.Equal(t, 196, i)

	_, ok = PaletteIndex(RGBColor(1, 2, 3))
	require.False(t, ok)

	r, g, b, ok := Split(RGBColor(1, 2, 3))
	require.True(t, ok)
	require.Equal(t, uint8(1), r)
	require.Equal(t, uint8(2), g)
	require.Equal(t, uint8(3), b)

	_, _, _, ok = Split(colorNone)
	require.False(t, ok)
}

// Test_RuneWidth проверяет ширину символов.
func Test_RuneWidth(t *testing.T) {
	cases := []struct {
		r    rune
		want int
	}{
		{'a', 1},
		{'Я', 1},
		{'ё', 1},
		{'│', 1}, // box drawing - узкий
		{'世', 2}, // CJK
		{'界', 2},
		{'あ', 2},      // катакана
		{'한', 2},      // хангыль
		{'⇄', 1},      // стрелка
		{'⚡', 2},      // эмодзи
		{'🔒', 2},      // эмодзи
		{'́', 0},      // комбинирующее ударение
		{'\u200b', 0}, // zero width space
		{0x00, 0},
		{0x07, 0}, // BEL
		{0x0300, 0},
	}
	for _, c := range cases {
		if got := RuneWidth(c.r); got != c.want {
			t.Fatalf("RuneWidth(%q U+%04X) = %d, want %d", c.r, c.r, got, c.want)
		}
	}
}

// Test_History_Basic проверяет порядок строк в истории.
func Test_History_Basic(t *testing.T) {
	term := newTest(t) // 10x4
	term.SetScrollback(100)
	require.Equal(t, 100, term.ScrollbackMax())

	writeStr(t, term, "one\r\ntwo\r\nthree\r\nfour\r\nfive\r\nsix")
	require.Equal(t, 2, term.ScrollbackLen(), "экран 4 строки, ушли 2")

	c, ok := term.HistoryCell(0, 0)
	require.True(t, ok)
	require.Equal(t, rune('o'), c.R)

	c, ok = term.HistoryCell(0, 1)
	require.True(t, ok)
	require.Equal(t, rune('t'), c.R)

	_, ok = term.HistoryCell(0, 2)
	require.False(t, ok, "за пределами истории")
}

// Test_History_Limit проверяет ограничение глубины истории.
func Test_History_Limit(t *testing.T) {
	term := newTest(t)
	term.SetScrollback(3)
	for i := 0; i < 20; i++ {
		writeStr(t, term, fmt.Sprintf("%d\r\n", i))
	}
	require.Equal(t, 3, term.ScrollbackLen(), "история не должна расти выше лимита")
}

// Test_History_Disabled проверяет, что при 0 истории нет.
func Test_History_Disabled(t *testing.T) {
	term := newTest(t)
	writeStr(t, term, strings.Repeat("x\r\n", 100))
	require.Equal(t, 0, term.ScrollbackLen())
}

// Test_History_100k проверяет удержание 100 тыс. строк и порядок.
func Test_History_100k(t *testing.T) {
	term, err := New(80, 24)
	require.NoError(t, err)
	term.SetScrollback(100000)

	for i := 0; i < 100000; i++ {
		writeStr(t, term, fmt.Sprintf("%d\r\n", i))
	}
	got := term.ScrollbackLen()
	require.True(t, got > 99000, fmt.Sprintf("история слишком мала: %d", got))

	// Самая старая строка истории - начало вывода (0, 1, 2, ...).
	var first strings.Builder
	for x := 0; x < 8; x++ {
		c, ok := term.HistoryCell(x, 0)
		if !ok || c.R == 0 {
			break
		}
		first.WriteRune(c.R)
	}
	require.Equal(t, "0", first.String())

	// Последняя строка истории - «100000» (или близко к концу).
	var last strings.Builder
	n := term.ScrollbackLen() - 1
	for x := 0; x < 8; x++ {
		c, ok := term.HistoryCell(x, n)
		if !ok || c.R == 0 {
			break
		}
		last.WriteRune(c.R)
	}
	require.Equal(t, "99976", last.String())
}

// Test_History_Clear проверяет очистку истории.
func Test_History_Clear(t *testing.T) {
	term := newTest(t)
	term.SetScrollback(10)
	writeStr(t, term, strings.Repeat("x\r\n", 20))
	require.True(t, term.ScrollbackLen() > 0)
	term.ClearScrollback()
	require.Equal(t, 0, term.ScrollbackLen())
}

// Test_Resize_KeepContent проверяет сохранение текста при ресайзе.
func Test_Resize_KeepContent(t *testing.T) {
	term := newTest(t)
	writeStr(t, term, "a\r\nb\r\nc")
	require.NoError(t, term.Resize(20, 6))
	cols, rows := term.Size()
	require.Equal(t, 20, cols)
	require.Equal(t, 6, rows)
	lines := strings.Split(term.ScreenText(), "\n")
	require.Equal(t, "c", lines[len(lines)-1], "нижняя строка остаётся нижней")
	require.Contains(t, term.ScreenText(), "a")
	require.Contains(t, term.ScreenText(), "b")
}

// Test_Resize_ShrinkPushesHistory проверяет, что при уменьшении высоты
// верхние строки уходят в историю.
func Test_Resize_ShrinkPushesHistory(t *testing.T) {
	term, err := New(10, 6)
	require.NoError(t, err)
	term.SetScrollback(100)
	writeStr(t, term, "1\r\n2\r\n3\r\n4\r\n5\r\n6")
	require.Equal(t, 0, term.ScrollbackLen())

	require.NoError(t, term.Resize(10, 3))
	require.Equal(t, 3, term.ScrollbackLen(), "три верхние строки ушли в историю")
	c, ok := term.HistoryCell(0, 0)
	require.True(t, ok)
	require.Equal(t, rune('1'), c.R)
}

// Test_Resize_Grow проверяет, что при увеличении высоты новые строки
// добавляются сверху и текст не съезжает.
func Test_Resize_Grow(t *testing.T) {
	term := newTest(t)
	writeStr(t, term, "top")
	require.NoError(t, term.Resize(10, 8))
	lines := strings.Split(term.ScreenText(), "\n")
	require.Equal(t, "top", lines[len(lines)-1])
}

// Test_Resize_BadSize проверяет отказ на некорректном размере.
func Test_Resize_BadSize(t *testing.T) {
	term := newTest(t)
	require.ErrorIs(t, term.Resize(0, 5), ErrSmallSize)
	require.ErrorIs(t, term.Resize(5, -1), ErrSmallSize)
}

// Test_New_BadSize проверяет отказ конструктора.
func Test_New_BadSize(t *testing.T) {
	_, err := New(0, 10)
	require.ErrorIs(t, err, ErrSmallSize)
	_, err = New(10, 0)
	require.ErrorIs(t, err, ErrSmallSize)
}

// Test_Terminal_API проверяет базовый API.
func Test_Terminal_API(t *testing.T) {
	term, err := New(10, 4)
	require.NoError(t, err)

	n, err := term.Write([]byte("hello"))
	require.NoError(t, err)
	require.Equal(t, 5, n)

	x, y, visible := term.Cursor()
	require.Equal(t, 5, x)
	require.Equal(t, 0, y)
	require.True(t, visible)

	shape, blink := term.CursorShape()
	require.Equal(t, 1, shape)
	require.True(t, blink)
	require.True(t, term.Damage())

	writeStr(t, term, "\x1b[2;3H")
	x, y, _ = term.Cursor()
	require.Equal(t, 2, x)
	require.Equal(t, 1, y)
}

// Test_Damage проверяет сброс признака изменения.
func Test_Damage(t *testing.T) {
	term := newTest(t)
	require.True(t, term.Damage(), "новый терминал требует отрисовки")
	require.False(t, term.Damage(), "после сброса изменений нет")
	writeStr(t, term, "x")
	require.True(t, term.Damage())
}

// Test_ScrollbackMemory проверяет, что память под историю разумна:
// 100 тыс. коротких строк не должны требовать гигабайт (проверяется
// косвенно - числом строк и отсутствием паники при обходе).
func Test_ScrollbackMemory(t *testing.T) {
	term, err := New(120, 40)
	require.NoError(t, err)
	term.SetScrollback(100000)
	for i := 0; i < 100000; i++ {
		writeStr(t, term, fmt.Sprintf("line %d\r\n", i))
	}
	require.True(t, term.ScrollbackLen() > 99000)
	// Обход всей истории не должен паниковать и обязан быть быстрым.
	cells := 0
	for i := 0; i < term.ScrollbackLen(); i += 997 {
		for x := 0; x < 120; x += 13 {
			if _, ok := term.HistoryCell(x, i); ok {
				cells++
			}
		}
	}
	require.True(t, cells > 0)
}

// EOF: "screen_test.go"
