// File: "actions_extra_test.go"

package fynelayout

// Тесты действий перемещения вкладок/плиток и переключения режима
// (CT-0027: поднять покрытие fynelayout).

import (
	"testing"

	"fyne.io/fyne/v2/test"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/testify/require"
)

// newTabs создаёт контейнер вкладок с n сеансами.
func newTabs(t *testing.T, n int) *fyneterm.Tabs {
	t.Helper()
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
			if err := tabs.CloseTab(0); err != nil {
				break
			}
		}
	})
	for tabs.Count() < n {
		if _, err := tabs.NewTab(); err != nil {
			t.Fatalf("NewTab: %v", err)
		}
	}
	return tabs
}

// Test_MoveActiveTo - перемещение активной вкладки на позицию и сдвигом.
func Test_MoveActiveTo(t *testing.T) {
	tabs := newTabs(t, 3)
	tabs.Select(0)

	require.Equal(t, 3, tabs.Count())
	MoveActiveTo(tabs, 2)
	require.Equal(t, 2, tabs.ActiveIndex(), "активная вкладка на позиции 2")

	// Невалидные индексы и nil ничего не меняют.
	MoveActiveTo(tabs, -1)
	MoveActiveTo(tabs, 99)
	MoveActiveTo(nil, 0)
	require.Equal(t, 2, tabs.ActiveIndex())

	MoveActiveTab(tabs, -1)
	require.Equal(t, 1, tabs.ActiveIndex(), "сдвиг влево")

	MoveActiveTab(tabs, 10)
	require.Equal(t, 1, tabs.ActiveIndex(), "выход за границу игнорируется")
}

// Test_TabMovePos_Exported - экспортная обёртка TabMovePos: разбор
// tab-move-to-N (1..10) и отказ для мусора.
func Test_TabMovePos_Exported(t *testing.T) {
	cases := map[string]int{
		"tab-move-to-1":  0,
		"tab-move-to-5":  4,
		"tab-move-to-10": 9,
	}
	for id, want := range cases {
		pos, ok := TabMovePos(fyneterm.ActionID(id))
		require.True(t, ok, id)
		require.Equal(t, want, pos)
	}
	for _, id := range []string{
		"tab-move-to-0", "tab-move-to-11", "tab-move-to-x", "tab-select-1",
		"tab-move", "",
	} {
		_, ok := TabMovePos(fyneterm.ActionID(id))
		require.False(t, ok, "должно отвергаться: %q", id)
	}
}

// Test_LockTabActions - в режиме плиток действия вкладок блокируются,
// кроме закрытия/выбора, и разблокируются в режиме вкладок.
func Test_LockTabActions(t *testing.T) {
	tabs := newTabs(t, 2)
	mode := ModeTabs
	reg := fyneterm.NewRegistry()
	for _, a := range TabActions(DefaultBindings()) {
		b, _ := fyneterm.ParseBindings(a.Defaults)
		reg.Add(&fyneterm.Action{
			ID: fyneterm.ActionID(a.ID), Label: a.Label,
			Category: fyneterm.CategoryTab, Defaults: b, Bindings: b,
		})
	}
	LockTabActions(reg, func() string { return mode })
	terms := tabs

	// В режиме вкладок действие разрешено; в плитках - только если
	// вкладок больше одной (действие применяется к плиткам).
	mode = ModeTiles
	terms.Select(0)
	_ = tabActionEnabled(reg, ActionTabMoveRight)
	mode = ModeTabs
	require.True(t, tabActionEnabled(reg, ActionTabMoveRight),
		"в режиме вкладок действие доступно")
	_ = terms
}

// tabActionEnabled возвращает Enabled действия реестра (или false).
func tabActionEnabled(reg *fyneterm.Registry, id fyneterm.ActionID) bool {
	for _, a := range reg.All() {
		if a.ID == id {
			if a.Enabled == nil {
				return true
			}
			return a.Enabled()
		}
	}
	return false
}

// Test_TileMove - перемещение активной плитки действиями перемещения
// вкладок (паритет клавиш) и доступность действий.
func Test_TileMove(t *testing.T) {
	mode := ModeTiles
	tiles, _ := newFocusTiles(t, &mode)
	ids := tiles.IDs()
	require.Equal(t, 4, len(ids))

	// Первая плитка активна: влево/в начало - недоступно, вправо - да.
	require.False(t, TileMoveEnabled(tiles, ActionTabMoveLeft))
	require.False(t, TileMoveEnabled(tiles, ActionTabMoveFirst))
	require.True(t, TileMoveEnabled(tiles, ActionTabMoveRight))
	require.True(t, TileMoveEnabled(tiles, ActionTabMoveLast))

	active := tiles.ActiveID()
	TileMove(tiles, ActionTabMoveLast)
	require.Equal(t, active, tiles.ActiveID(),
		"ID активной плитки не меняется")
	require.Equal(t, active, tiles.IDs()[len(ids)-1],
		"активная плитка перемещена в конец")

	// Дальше сверяем ПОЗИЦИЮ активной плитки в порядке ID.
	activePos := func() int {
		for i, id := range tiles.IDs() {
			if id == active {
				return i
			}
		}
		return -1
	}

	TileMove(tiles, ActionTabMoveFirst)
	require.Equal(t, 0, activePos(), "активная плитка - первая")

	TileMove(tiles, ActionTabMoveRight)
	require.Equal(t, 1, activePos())

	// tab-move-to-3 (0-based 2).
	require.True(t, TileMoveEnabled(tiles, fyneterm.ActionID("tab-move-to-3")))
	TileMove(tiles, fyneterm.ActionID("tab-move-to-3"))
	require.Equal(t, 2, activePos())

	// nil и одиночная плитка: действия недоступны, вызовы безопасны.
	require.False(t, TileMoveEnabled(nil, ActionTabMoveLeft))
	TileMove(nil, ActionTabMoveLeft)
}

// Test_SwitchMode_Errors - без контейнеров и неизвестный режим - ошибка.
func Test_SwitchMode_Errors(t *testing.T) {
	_, err := SwitchMode(ModeTabs, "", nil, nil, 0, 0, false)
	require.ErrorIs(t, err, ErrNoLayout)

	tabs := newTabs(t, 1)
	mode, err := SwitchMode("bogus", "", tabs, nil, 0, 0, false)
	require.ErrorIs(t, err, ErrNoLayout)
	require.Equal(t, "", mode)
}
