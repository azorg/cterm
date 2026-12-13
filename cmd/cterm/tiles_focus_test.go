// File: "tiles_focus_test.go"

//go:build gui

package main

import (
	"testing"

	"github.com/azorg/cterm"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/testify/require"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// newFocusTilesForApp создаёт контейнер из трёх плиток столбцом (порядок
// DFS: a, b, c) и реестр действий приложения с теми же обработчиками, что
// в main: действия раскладки + контекст Super+стрелок.
func newFocusTilesForApp(t *testing.T) (*fyneterm.Tiles, *fyneterm.Registry) {
	t.Helper()
	app := test.NewApp()
	t.Cleanup(app.Quit)
	tiles := newTestTilesContainer(t)
	// Пресет «1|2»: a слева, b/c - столбцом справа (порядок DFS: a,b,c).
	items := []fyneterm.PaneItem{
		{ID: "a", Widget: newTestTileTerminal(t)},
		{ID: "b", Widget: newTestTileTerminal(t)},
		{ID: "c", Widget: newTestTileTerminal(t)},
	}
	require.NoError(t, tiles.AttachAll(items, "1|2"))
	tiles.Container().Resize(fyne.NewSize(400, 300))
	require.Equal(t, []fyneterm.PaneID{"a", "b", "c"}, tiles.IDs())
	t.Cleanup(func() {
		for tiles.Count() > 0 {
			if err := tiles.ClosePane(tiles.ActiveID()); err != nil {
				break
			}
		}
	})
	cfg := cterm.DefaultConfig()
	reg := cfg.Actions()
	mode := cterm.LayoutTiles
	addTileActions(reg, func() *fyneterm.Tiles { return tiles },
		func() string { return mode }, func() error { return nil },
		func() *fyneterm.Tiles { return tiles }, nil,
		func(dx, dy int) bool { return false }, cfg.Keybindings)
	bindLayoutFocusToTabs(reg, func() string { return mode },
		func() *fyneterm.Tabs { return nil })
	return tiles, reg
}

// Test_ZoomedTilesArrowsByOrder - регресс баг 0237: при РАЗВЁРНУТОЙ плите
// раскладка не видна, поэтому Super+Left/Right идут по ПОРЯДКУ плиток (как
// вкладки), а Super+Up/Down - на первую/последнюю; геометрический фокус по
// скрытым координатам больше не запутывает пользователя.
func Test_ZoomedTilesArrowsByOrder(t *testing.T) {
	tiles, reg := newFocusTilesForApp(t)
	require.NoError(t, tiles.Select("b"))
	require.True(t, reg.Invoke(cterm.ActionLayoutZoom))
	require.Equal(t, fyneterm.PaneID("b"), tiles.Zoomed())

	require.True(t, reg.Invoke(cterm.ActionLayoutFocusRight))
	require.Equal(t, fyneterm.PaneID("c"), tiles.ActiveID(),
		"Super+Right в зуме - следующая плитка по порядку")
	require.Equal(t, fyneterm.PaneID("c"), tiles.Zoomed(),
		"разворот следует за активной плиткой")

	require.True(t, reg.Invoke(cterm.ActionLayoutFocusRight))
	require.Equal(t, fyneterm.PaneID("c"), tiles.ActiveID(),
		"на последней Super+Right не двигает (без круга)")

	require.True(t, reg.Invoke(cterm.ActionLayoutFocusUp))
	require.Equal(t, fyneterm.PaneID("a"), tiles.ActiveID(),
		"Super+Up в зуме - первая плитка")
	require.Equal(t, fyneterm.PaneID("a"), tiles.Zoomed())

	require.True(t, reg.Invoke(cterm.ActionLayoutFocusDown))
	require.Equal(t, fyneterm.PaneID("c"), tiles.ActiveID(),
		"Super+Down в зуме - последняя плитка")
	require.True(t, reg.Invoke(cterm.ActionLayoutFocusLeft))
	require.Equal(t, fyneterm.PaneID("b"), tiles.ActiveID())
}

// Test_VisibleTilesArrowsGeometry - без зума плитки видны и Super+стрелки
// остаются ГЕОМЕТРИЧЕСКИМИ: у b справа соседей нет, фокус не
// «перескакивает» на следующую по порядку c (прежнее поведение цело).
func Test_VisibleTilesArrowsGeometry(t *testing.T) {
	tiles, reg := newFocusTilesForApp(t)
	require.NoError(t, tiles.Select("b"))
	require.Equal(t, fyneterm.PaneID(""), tiles.Zoomed())

	require.True(t, reg.Invoke(cterm.ActionLayoutFocusRight))
	require.Equal(t, fyneterm.PaneID("b"), tiles.ActiveID(),
		"в обычном виде справа от b никого - фокус на месте")
	require.True(t, reg.Invoke(cterm.ActionLayoutFocusDown))
	require.Equal(t, fyneterm.PaneID("c"), tiles.ActiveID(),
		"вниз - плитка под активной")
}

// EOF: "tiles_focus_test.go"
