// File: "overlay_parity_test.go"

// Паритет накладок-иконок: плавающая «⋯» (режим вкладок с одной
// вкладкой) и ручка 2x2 (режим плиток) должны иметь одинаковый размер,
// прозрачность иконки и подсветку при наведении (требование
// пользователя 2026.11.28).
package fyneterm

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"

	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// newSingleTabTabs создаёт контейнер вкладок с ОДНОЙ вкладкой и меню
// (панель скрыта, видна плавающая «⋯»).
func newSingleTabTabs(t *testing.T) *Tabs {
	t.Helper()
	tabs, err := NewTabs(TabsConfig{
		WidgetConfig: func(term *vt.Terminal) Config {
			return Config{Terminal: term, Scrollback: 100}
		},
		StartSession: func(cols, rows int) (Session, error) {
			return newTestTabSession(cols, rows), nil
		},
		BarMenu: func(*Terminal, fyne.PointEvent) {},
	})
	require.NoError(t, err)
	tabs.noAsyncUI = true
	t.Cleanup(func() {
		for tabs.Count() > 0 {
			if err := tabs.CloseTab(0); err != nil {
				break
			}
		}
	})
	_, err = tabs.NewTab()
	require.NoError(t, err)
	tabs.RefreshBar()
	return tabs
}

// Test_Overlay_ParityTabsTiles - «⋯» (одна вкладка) и ручка плиток (одна
// плитка): одинаковые размер, прозрачность иконки и подсветка.
func Test_Overlay_ParityTabsTiles(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	tabs := newSingleTabTabs(t)
	twin := test.NewWindow(tabs.Container())
	t.Cleanup(twin.Close)
	twin.Resize(fyne.NewSize(800, 600))
	twin.Canvas().Refresh(twin.Content())

	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-1"))
	twin2 := test.NewWindow(tiles.Container())
	t.Cleanup(twin2.Close)
	twin2.Resize(fyne.NewSize(800, 600))
	twin2.Canvas().Refresh(twin2.Content())

	f := tabs.floatBtn
	g := tiles.grip
	require.NotNil(t, f, "плавающая «⋯»")
	require.NotNil(t, g, "ручка плиток")
	require.True(t, f.Visible(), "«⋯» видна при скрытой панели")
	require.True(t, g.Visible(), "ручка видна при одной плите")

	// Размер: одна формула (иконка темы + отступы, минимум GripSize).
	require.Equal(t, g.MinSize(), f.MinSize(), "MinSize «⋯» и ручки")
	require.Equal(t, g.Size(), f.Size(), "фактический размер одинаков")

	// Покой: прозрачный фон, полупрозрачная иконка, без рамки.
	for name, obj := range map[string]struct {
		bg   *canvas.Rectangle
		icon *canvas.Image
	}{"float": {f.bg, f.icon}, "grip": {g.bg, g.icon}} {
		require.Equal(t, color.Transparent, obj.bg.FillColor, "%s: фон", name)
		require.Equal(t, float32(0), obj.bg.StrokeWidth, "%s: рамки нет", name)
		require.Equal(t, GripTranslucency, obj.icon.Translucency,
			"%s: прозрачность иконки", name)
	}

	// Наведение: одна заливка, одна рамка, непрозрачная иконка.
	f.MouseIn(&desktop.MouseEvent{})
	g.MouseIn(&desktop.MouseEvent{})
	require.Equal(t, g.bg.FillColor, f.bg.FillColor, "заливка наведения")
	require.Equal(t, g.bg.StrokeColor, f.bg.StrokeColor, "цвет рамки")
	require.Equal(t, g.bg.StrokeWidth, f.bg.StrokeWidth, "толщина рамки")
	require.Equal(t, g.icon.Translucency, f.icon.Translucency,
		"прозрачность иконки при наведении")
	require.Equal(t, float64(gripHoverTranslucency), f.icon.Translucency)
	require.Equal(t, float32(TabFrameStroke), f.bg.StrokeWidth)

	// Уход: одинаковый возврат в покой.
	f.MouseOut()
	g.MouseOut()
	require.Equal(t, g.bg.FillColor, f.bg.FillColor)
	require.Equal(t, g.bg.StrokeWidth, f.bg.StrokeWidth)
	require.Equal(t, g.icon.Translucency, f.icon.Translucency)
	require.Equal(t, GripTranslucency, f.icon.Translucency)

	// Иконки намеренно разные (режим): «⋯» и сетка 2x2.
	require.Equal(t, theme.MoreHorizontalIcon(), f.icon.Resource)
	require.Equal(t, theme.GridIcon(), g.icon.Resource)
}

// Test_FloatMenuButton_Behaviour - «⋯» кликабельна (меню вкладок),
// курсор-указатель и интерфейсы Fyne, как у ручки плиток.
func Test_FloatMenuButton_Behaviour(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	tabs := newSingleTabTabs(t)
	f := tabs.floatBtn
	require.NotNil(t, f)
	var _ fyne.Tappable = f
	var _ desktop.Hoverable = f
	var _ desktop.Cursorable = f
	require.Equal(t, desktop.PointerCursor, f.Cursor())
	var got *Terminal
	tabs.cfg.BarMenu = func(w *Terminal, _ fyne.PointEvent) { got = w }
	test.Tap(f)
	require.NotNil(t, got, "клик по «⋯» открывает меню вкладок")
}

// EOF: "overlay_parity_test.go"
