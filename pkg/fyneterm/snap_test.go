// File: "snap_test.go"

package fyneterm

import (
	"sync"
	"testing"

	"fyne.io/fyne/v2/test"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// Test_Snap_ExactSize - регресс SPEC W11: точный размер окна для сетки
// кратен размеру клетки (без остатка на полосы справа и снизу).
func Test_Snap_ExactSize(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	term, err := vt.New(80, 25)
	require.NoError(t, err)
	w, err := NewTerminal(Config{Terminal: term, Scrollback: 10})
	require.NoError(t, err)

	cw, ch := w.CellSize()
	for _, sz := range [][2]int{{80, 25}, {1, 1}, {132, 43}, {37, 11}} {
		got := w.ExactSize(sz[0], sz[1])
		wantW := float32(float64(sz[0]) * cw)
		wantH := float32(float64(sz[1]) * ch)
		if absFloat64(float64(got.Width-wantW)) > 0.01 ||
			absFloat64(float64(got.Height-wantH)) > 0.01 {
			t.Fatalf("ExactSize(%d,%d) = %vx%v, want %vx%v",
				sz[0], sz[1], got.Width, got.Height, wantW, wantH)
		}
	}

	// Некорректные значения поднимаются до одной клетки.
	got := w.ExactSize(0, -5)
	require.Equal(t, float32(cw), got.Width)
	require.Equal(t, float32(ch), got.Height)
}

// Test_Snap_OnGridChange - регресс SPEC W11: при изменении сетки
// вызывается OnGridChange ровно с новыми значениями.
func Test_Snap_OnGridChange(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	term, err := vt.New(40, 12)
	require.NoError(t, err)

	var mu sync.Mutex
	var grids [][2]int
	w, err := NewTerminal(Config{
		Terminal:   term,
		Scrollback: 10,
		OnGridChange: func(cols, rows int) {
			mu.Lock()
			grids = append(grids, [2]int{cols, rows})
			mu.Unlock()
		},
	})
	require.NoError(t, err)

	// Раскладка на 60x18 клеток должна дать один вызов с этими значениями.
	cw, ch := w.CellSize()
	w.Resize(exactSize(60, 18, cw, ch))

	mu.Lock()
	defer mu.Unlock()
	require.True(t, len(grids) > 0, "OnGridChange должен вызываться")
	last := grids[len(grids)-1]
	require.Equal(t, 60, last[0])
	require.Equal(t, 18, last[1])
}

// Test_Snap_Disabled проверяет, что при отключённом индикаторе/подгонке
// виджет работает так же (регресс к нулевой конфигурации).
func Test_Snap_ZeroConfig(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	term, err := vt.New(20, 5)
	require.NoError(t, err)
	w, err := NewTerminal(Config{Terminal: term})
	require.NoError(t, err)
	// Нулевая конфигурация не должна паниковать и обязана дать размер.
	sz := w.ExactSize(20, 5)
	require.True(t, sz.Width > 0 && sz.Height > 0)
}

// EOF: "snap_test.go"
