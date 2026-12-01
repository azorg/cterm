// File: "visiblecells_test.go"

package vt

import (
	"fmt"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_VisibleCells_MatchesAccessors - снимок экрана для отрисовки
// (VisibleCells) обязан совпадать с поштучными Cell/HistoryCell/LineExtra
// в любой прокрутке истории: рендер берёт кадр одним захватом блокировки и
// не должен видеть «свою» семантику клеток (баг 0162 §8).
func Test_VisibleCells_MatchesAccessors(t *testing.T) {
	term := MustNew(12, 4)
	// Комбинирующий символ в первой строке - проверка extras.
	_, err := term.Write([]byte("ab\r\ne\u0301x\r\n"))
	require.NoError(t, err)
	for i := 0; i < 10; i++ {
		_, err := term.Write([]byte(fmt.Sprintf("h%d\r\n", i)))
		require.NoError(t, err)
	}

	var cells []Cell
	var extras []string
	for _, off := range []int{0, 1, 3, 100} {
		cells, extras, cols, rows := term.VisibleCells(off, cells, extras)
		require.Equal(t, 12, cols)
		require.Equal(t, 4, rows)
		require.Len(t, cells, cols*rows)
		require.Len(t, extras, cols*rows)
		histLen := term.ScrollbackLen()
		for y := 0; y < rows; y++ {
			for x := 0; x < cols; x++ {
				line := histLen - off + y
				var want Cell
				var wantEx string
				switch {
				case line < 0:
				case line < histLen:
					want, _ = term.HistoryCell(x, line)
				default:
					want = term.Cell(x, line-histLen)
					wantEx = term.LineExtra(x, line-histLen)
				}
				require.Equal(t, want, cells[y*cols+x],
					"клетка (%d,%d) при off=%d", x, y, off)
				require.Equal(t, wantEx, extras[y*cols+x],
					"комбинирующие (%d,%d) при off=%d", x, y, off)
			}
		}
	}

	// Срезы переиспользуются: повторный снимок с той же прокруткой даёт
	// тот же экран (и не обязан выделять память заново).
	cells, extras, _, _ = term.VisibleCells(3, cells, extras)
	before := make([]Cell, len(cells))
	copy(before, cells)
	beforeEx := make([]string, len(extras))
	copy(beforeEx, extras)
	cells, extras, _, _ = term.VisibleCells(3, cells, extras)
	require.Equal(t, before, cells, "повторный снимок даёт тот же экран")
	require.Equal(t, beforeEx, extras, "комбинирующие не «залипают»")
}

// Test_VisibleCells_AltScreen - на alternate screen история не показывается:
// снимок совпадает с клетками alt-экрана.
func Test_VisibleCells_AltScreen(t *testing.T) {
	term := MustNew(8, 3)
	_, err := term.Write([]byte("main\r\n"))
	require.NoError(t, err)
	_, err = term.Write([]byte("\x1b[?1049h"))
	require.NoError(t, err)
	_, err = term.Write([]byte("alt"))
	require.NoError(t, err)

	cells, _, cols, rows := term.VisibleCells(0, nil, nil)
	require.Equal(t, 8, cols)
	require.Equal(t, 3, rows)
	require.Equal(t, Cell{R: 'a'}, trimAttrs(cells[0]))
	require.Equal(t, Cell{R: 'l'}, trimAttrs(cells[1]))
}

// trimAttrs оставляет только руну (цвета/атрибуты в этих тестах не важны).
func trimAttrs(c Cell) Cell { return Cell{R: c.R} }

// Test_VisibleCells_ReusedSliceCleared - регресс 2026.11.24 (баг 0164):
// при переиспользовании срезов строки, ставшие КОРОЧЕ или ПУСТЫМИ, не
// очищались, и в снимок попадали клетки прошлого кадра. Рендер виджета
// вызывает VisibleCells именно с переиспользуемыми срезами, поэтому после
// выхода из mc (alternate screen возвращает основной экран, где строки
// пустые/короткие) на экране оставались панели mc, а самопроверка кадра
// (CTERM_FRAME_CHECK) этого не видела: эталон строился по тому же
// «залипшему» снимку.
func Test_VisibleCells_ReusedSliceCleared(t *testing.T) {
	term := MustNew(20, 4)

	// «Старый кадр»: весь экран заполнен длинными строками (абсолютное
	// позиционирование, без прокрутки).
	for i := 0; i < 4; i++ {
		_, err := term.Write([]byte(fmt.Sprintf("\x1b[%d;1HMC-CONTENT-0123456789", i+1)))
		require.NoError(t, err)
	}
	_, err := term.Write([]byte("\x1b[H"))
	require.NoError(t, err)
	cells, extras, cols, rows := term.VisibleCells(0, nil, nil)
	require.Equal(t, 'M', cells[0].R, "старый кадр заполнен")

	// Новый кадр: экран очищен. Снимок - В ТОТ ЖЕ срез.
	_, err = term.Write([]byte("\x1b[2J\x1b[H"))
	require.NoError(t, err)
	cells, extras, cols, rows = term.VisibleCells(0, cells, extras)
	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			require.Equal(t, term.Cell(x, y), cells[y*cols+x],
				"после очистки клетка (%d,%d) должна совпасть с Cell", x, y)
		}
	}

	// Короткая строка с фоном: хвост строки - Cell{BG: фон строки},
	// а не клетки прошлого кадра.
	_, err = term.Write([]byte("\x1b[44mab\x1b[0m"))
	require.NoError(t, err)
	cells, extras, cols, rows = term.VisibleCells(0, cells, extras)
	for x := 0; x < cols; x++ {
		require.Equal(t, term.Cell(x, 0), cells[x],
			"хвост короткой строки: клетка %d", x)
	}
}

// EOF: "visiblecells_test.go"
