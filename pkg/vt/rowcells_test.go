// File: "rowcells_test.go"

package vt

import (
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_RowCells - строки в абсолютных координатах (баг 0240): история,
// экран, комбинирующие символы, выход за буфер.
func Test_RowCells(t *testing.T) {
	term, err := New(10, 3)
	require.NoError(t, err)
	term.SetScrollback(100)

	// Экран: пишем две строки.
	_, err = term.Write([]byte("hello\r\nworld"))
	require.NoError(t, err)
	require.Equal(t, 0, term.ScrollbackLen())

	// Строка экрана (абсолютный индекс = 0 при пустой истории).
	cells, extras, ok := term.RowCells(0)
	require.True(t, ok)
	require.Equal(t, 10, len(cells))
	require.Equal(t, 'h', cells[0].R)
	require.True(t, len(extras) == 0 || extras[0] == "")

	_, _, ok = term.RowCells(2)
	require.True(t, ok, "последняя строка экрана")
	_, _, ok = term.RowCells(3)
	require.False(t, ok, "за экраном строки нет")
	_, _, ok = term.RowCells(-1)
	require.False(t, ok)

	// Прокрутка: верхняя строка уходит в историю.
	_, err = term.Write([]byte("\r\nthird\r\nfourth"))
	require.NoError(t, err)
	hist := term.ScrollbackLen()
	require.True(t, hist >= 1, "верхняя строка должна уйти в историю")
	cells, _, ok = term.RowCells(hist - 1)
	require.True(t, ok, "строка истории")
	require.Equal(t, 'h', cells[0].R)
	cells, _, ok = term.RowCells(hist)
	require.True(t, ok, "первая строка экрана после прокрутки")
	require.Equal(t, 'w', cells[0].R)

	// Комбинирующий символ на экране попадает в extras.
	_, err = term.Write([]byte("\x1b[3;1He\u0301x"))
	require.NoError(t, err)
	cols := term.ScrollbackLen()
	cells, extras, ok = term.RowCells(cols + 2)
	require.True(t, ok)
	require.Equal(t, 'e', cells[0].R)
	require.Equal(t, "\u0301", extras[0],
		"комбинирующий символ возвращается в extras")
}

// EOF: "rowcells_test.go"
