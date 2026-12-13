// File: "focus_test.go"

package fynelayout

import (
	"testing"

	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// newFocusTiles создаёт контейнер из четырёх плиток 2x2 (порядок DFS:
// a, b, c, d; геометрия: a,b сверху, c,d снизу) и реестр действий
// раскладки с обработчиками, как в приложении.
func newFocusTiles(t *testing.T, mode *string) (*fyneterm.Tiles, *fyneterm.Registry) {
	t.Helper()
	app := test.NewApp()
	t.Cleanup(app.Quit)
	tiles, err := fyneterm.NewTiles(fyneterm.TilesConfig{
		WidgetConfig: widgetConfig,
		StartSession: func(c, r int) (fyneterm.Session, error) {
			return newDemoSession(c, r), nil
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		for tiles.Count() > 0 {
			if err := tiles.ClosePane(tiles.ActiveID()); err != nil {
				break
			}
		}
	})
	items := []fyneterm.PaneItem{
		{ID: "a", Widget: newFocusTerminal(t)},
		{ID: "b", Widget: newFocusTerminal(t)},
		{ID: "c", Widget: newFocusTerminal(t)},
		{ID: "d", Widget: newFocusTerminal(t)},
	}
	require.NoError(t, tiles.AttachAll(items, "2x2"))
	tiles.Container().Resize(fyne.NewSize(400, 300))
	require.Equal(t, []fyneterm.PaneID{"a", "b", "c", "d"}, tiles.IDs())

	reg := fyneterm.NewRegistry()
	for _, a := range LayoutActions(DefaultBindings()) {
		id := fyneterm.ActionID(a.ID)
		b, perr := fyneterm.ParseBindings(a.Defaults)
		require.NoError(t, perr)
		reg.Add(&fyneterm.Action{
			ID: id, Label: a.Label, Category: fyneterm.CategoryLayout,
			Defaults: b, Bindings: b,
			Handler: TileHandler(id, TileCallbacks{
				GetTiles:     func() *fyneterm.Tiles { return tiles },
				Mode:         func() string { return *mode },
				EnsureTiles:  func() *fyneterm.Tiles { return tiles },
				ResizeWindow: func(int, int) bool { return true },
			}),
			Enabled: func() bool { return TileEnabled(id, tiles, *mode) },
		})
	}
	return tiles, reg
}

// newFocusTerminal создаёт терминал без сеанса - для тестов раскладки
// достаточно виджета с движком vt.
func newFocusTerminal(t *testing.T) *fyneterm.Terminal {
	t.Helper()
	term, err := vt.New(20, 10)
	require.NoError(t, err)
	w, err := fyneterm.NewTerminal(fyneterm.Config{Terminal: term, Scrollback: 100})
	require.NoError(t, err)
	return w
}

// Test_Tiles_FocusOrderedWhenZoomed - в РАЗВЁРНУТОЙ плите Super+стрелки
// идут по ПОРЯДКУ depth-first, а не по скрытой геометрии (баг 0237):
// Left/Right - соседняя плитка без круга, Up/Down - первая/последняя;
// зум переносится на выбранную плитку.
func Test_Tiles_FocusOrderedWhenZoomed(t *testing.T) {
	mode := ModeTiles
	tiles, reg := newFocusTiles(t, &mode)
	require.NoError(t, tiles.Select("b"))
	require.True(t, reg.Invoke(ActionLayoutZoom))
	require.Equal(t, fyneterm.PaneID("b"), tiles.Zoomed())

	// Вправо по ПОРЯДКУ - c: справа от b геометрических соседей нет
	// (b - правая верхняя плитка), поэтому сработать может только порядок.
	require.True(t, reg.Invoke(ActionLayoutFocusRight))
	require.Equal(t, fyneterm.PaneID("c"), tiles.ActiveID())
	require.Equal(t, fyneterm.PaneID("c"), tiles.Zoomed(),
		"зум переходит на выбранную плитку")

	require.True(t, reg.Invoke(ActionLayoutFocusRight))
	require.Equal(t, fyneterm.PaneID("d"), tiles.ActiveID())
	require.True(t, reg.Invoke(ActionLayoutFocusRight))
	require.Equal(t, fyneterm.PaneID("d"), tiles.ActiveID(),
		"на последней плитке вправо не двигает (без круга)")

	require.True(t, reg.Invoke(ActionLayoutFocusLeft))
	require.Equal(t, fyneterm.PaneID("c"), tiles.ActiveID())
	require.True(t, reg.Invoke(ActionLayoutFocusLeft))
	require.Equal(t, fyneterm.PaneID("b"), tiles.ActiveID())
	require.True(t, reg.Invoke(ActionLayoutFocusLeft))
	require.Equal(t, fyneterm.PaneID("a"), tiles.ActiveID())
	require.True(t, reg.Invoke(ActionLayoutFocusLeft))
	require.Equal(t, fyneterm.PaneID("a"), tiles.ActiveID(),
		"на первой плите влево не двигает (без круга)")
	require.Equal(t, fyneterm.PaneID("a"), tiles.Zoomed())

	// Крайние по порядку: Down - последняя, Up - первая.
	require.True(t, reg.Invoke(ActionLayoutFocusDown))
	require.Equal(t, fyneterm.PaneID("d"), tiles.ActiveID())
	require.Equal(t, fyneterm.PaneID("d"), tiles.Zoomed())
	require.True(t, reg.Invoke(ActionLayoutFocusUp))
	require.Equal(t, fyneterm.PaneID("a"), tiles.ActiveID())
}

// Test_Tiles_FocusGeometricWhenVisible - без зума плитки видны и фокус
// остаётся ГЕОМЕТРИЧЕСКИМ (прежнее поведение не сломано): от a вниз -
// c (плитка под a), а не b (следующая по порядку).
func Test_Tiles_FocusGeometricWhenVisible(t *testing.T) {
	mode := ModeTiles
	tiles, reg := newFocusTiles(t, &mode)
	require.NoError(t, tiles.Select("a"))
	require.Equal(t, fyneterm.PaneID(""), tiles.Zoomed())

	require.True(t, reg.Invoke(ActionLayoutFocusDown))
	require.Equal(t, fyneterm.PaneID("c"), tiles.ActiveID(),
		"в обычном виде вниз - плитка под активной")
	require.True(t, reg.Invoke(ActionLayoutFocusRight))
	require.Equal(t, fyneterm.PaneID("d"), tiles.ActiveID(),
		"в обычном виде вправо - правая соседка")
	require.True(t, reg.Invoke(ActionLayoutFocusUp))
	require.Equal(t, fyneterm.PaneID("b"), tiles.ActiveID())
}

// Test_Tabs_FocusFirstLast - в режиме ВКЛАДОК Super+Up/Super+Down - первая и
// последняя вкладка (паритет режимов, баг 0237), Super+Left/Right - соседняя
// без круга.
func Test_Tabs_FocusFirstLast(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	tabs, err := fyneterm.NewTabs(fyneterm.TabsConfig{
		WidgetConfig: widgetConfig,
		StartSession: func(c, r int) (fyneterm.Session, error) {
			return newDemoSession(c, r), nil
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		for tabs.Count() > 0 {
			_ = tabs.CloseTab(0)
		}
	})
	for i := 0; i < 3; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	require.Equal(t, 3, tabs.Count())

	mode := ModeTabs
	reg := fyneterm.NewRegistry()
	for _, a := range LayoutActions(DefaultBindings()) {
		id := fyneterm.ActionID(a.ID)
		b, perr := fyneterm.ParseBindings(a.Defaults)
		require.NoError(t, perr)
		reg.Add(&fyneterm.Action{
			ID: id, Label: a.Label, Category: fyneterm.CategoryLayout,
			Defaults: b, Bindings: b,
			Handler: TileHandler(id, TileCallbacks{
				Mode: func() string { return mode },
			}),
			Enabled: func() bool { return TileEnabled(id, nil, mode) },
		})
	}
	BindFocusToTabs(reg, func() string { return mode },
		func() *fyneterm.Tabs { return tabs })

	tabs.Select(1)
	require.True(t, reg.Invoke(ActionLayoutFocusUp))
	require.Equal(t, 0, tabs.ActiveIndex(), "Super+Up - первая вкладка")
	require.True(t, reg.Invoke(ActionLayoutFocusUp))
	require.Equal(t, 0, tabs.ActiveIndex(), "на первой вкладке Super+Up не двигает")

	require.True(t, reg.Invoke(ActionLayoutFocusDown))
	require.Equal(t, 2, tabs.ActiveIndex(), "Super+Down - последняя вкладка")
	require.True(t, reg.Invoke(ActionLayoutFocusDown))
	require.Equal(t, 2, tabs.ActiveIndex(), "на последней Super+Down не двигает")

	require.True(t, reg.Invoke(ActionLayoutFocusLeft))
	require.Equal(t, 1, tabs.ActiveIndex())
	require.True(t, reg.Invoke(ActionLayoutFocusRight))
	require.Equal(t, 2, tabs.ActiveIndex())
}

// EOF: "focus_test.go"
