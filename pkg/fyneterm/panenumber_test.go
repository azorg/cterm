// File: "panenumber_test.go"

package fyneterm

import (
	"image"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// Test_Tiles_PaneNumbers - номера плиток (SPEC U9): нумерация по порядку
// DFS (тот же, в котором работают Ctrl+PageUp/PageDown и Ctrl+Shift+N),
// пересчёт при создании/закрытии/перестановке, скрытие при ОДНОЙ плите и
// при выключенной настройке.
func Test_Tiles_PaneNumbers(t *testing.T) {
	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "a"))
	require.Equal(t, 0, tiles.Panes()[0].PaneNumber(),
		"одна плитка - номера нет")

	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "b"))
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "c"))
	nums := func() []int {
		var out []int
		for _, w := range tiles.Panes() {
			out = append(out, w.PaneNumber())
		}
		return out
	}
	require.Equal(t, []int{1, 2, 3}, nums(), "номера по порядку DFS")

	// Перестановка: номера следуют за новым порядком.
	require.NoError(t, tiles.Select("c"))
	require.True(t, tiles.MoveActiveTo(0))
	require.Equal(t, []int{1, 2, 3}, nums())
	require.Equal(t, PaneID("c"), tiles.IDs()[0])
	require.Equal(t, 1, tiles.Panes()[0].PaneNumber())

	// Закрытие: номера пересчитываются без пропусков.
	require.NoError(t, tiles.ClosePane("c"))
	require.Equal(t, []int{1, 2}, nums())

	// Выключенная настройка снимает номера на ходу.
	tiles.SetShowNumbers(false)
	require.Equal(t, []int{0, 0}, nums())
	tiles.SetShowNumbers(true)
	require.Equal(t, []int{1, 2}, nums())

	// Переход в вкладки - номера снимаются.
	tiles.ClearPaneNumbers()
	require.Equal(t, []int{0, 0}, nums())
}

// Test_PaneNumberColor - ИЗМЕРИМАЯ видимость знака: контраст к фону не
// меньше PaneNumberMinContrast для всех встроенных тем (WCAG 2.1).
func Test_PaneNumberColor(t *testing.T) {
	for _, name := range vt.StandardThemeNames {
		th, ok := vt.BuiltinTheme(name)
		require.True(t, ok, name)
		c := PaneNumberColor(th)
		c.A = 0xff
		ratio := vt.ContrastRatio(c, th.BackgroundColor())
		require.True(t, ratio >= PaneNumberMinContrast,
			"%s: контраст номера %.2f", name, ratio)
	}
}

// Test_PaneNumber_NoBorderOverlap - регресс 2026.11.20: цифра номера
// плитки накладывалась на границу (рамку) и частично обрезалась. Знак не
// должен попадать в полосу PaneNumberMarginPx по правому/нижнему краю, в
// том числе в УЗКОЙ плите (минимум клеток) и для двухзначного номера.
func Test_PaneNumber_NoBorderOverlap(t *testing.T) {
	for _, tc := range []struct{ cols, num int }{
		{20, 1}, {20, 12}, {2, 2}, {3, 12},
	} {
		w, _ := newTestTerminal(t, tc.cols, 3, DefaultConfig())
		w.SetPaneNumber(tc.num)
		cw, ch := w.CellSize()
		img := w.drawFrame(int(cw)*tc.cols, int(ch)*3).(*image.RGBA)
		bg := w.cfg.Theme.BackgroundColor()
		// Внешняя полоса (граница/рамка) должна остаться фоном.
		m := PaneNumberMarginPx - 1
		if m < 1 {
			m = 1
		}
		for x := img.Bounds().Max.X - m; x < img.Bounds().Max.X; x++ {
			for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
				require.Equal(t, bg, img.RGBAAt(x, y),
					"cols=%d num=%d: знак задел правую границу (x=%d)",
					tc.cols, tc.num, x)
			}
		}
		for y := img.Bounds().Max.Y - m; y < img.Bounds().Max.Y; y++ {
			for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
				require.Equal(t, bg, img.RGBAAt(x, y),
					"cols=%d num=%d: знак задел нижнюю границу (y=%d)",
					tc.cols, tc.num, y)
			}
		}
	}
}

// EOF: "panenumber_test.go"
