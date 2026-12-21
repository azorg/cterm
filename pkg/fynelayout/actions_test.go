// File: "actions_test.go"

package fynelayout

import (
	"testing"

	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_DefaultActions - общий набор действий вкладок/раскладки: ID,
// подписи и умолчания заданы один раз для cterm и ctty.
func Test_DefaultActions(t *testing.T) {
	kb := DefaultBindings()
	tabs := TabActions(kb)
	require.Equal(t, 28, len(tabs),
		"9 базовых + 10 move-to + 9 select")
	require.Equal(t, "tab-new", tabs[0].ID)
	require.Equal(t, []string{"Ctrl+Shift+T"}, tabs[0].Defaults)
	require.Equal(t, "tab-move-to-1", tabs[9].ID)
	require.Equal(t, "tab-select-9", tabs[len(tabs)-1].ID)

	layouts := LayoutActions(kb)
	require.Equal(t, 14, len(layouts))
	require.Equal(t, string(ActionLayoutTile), layouts[0].ID)
	require.Equal(t, "layout-focus-down", layouts[len(layouts)-1].ID)
	for _, a := range append(append([]Action{}, tabs...), layouts...) {
		require.True(t, a.ID != "", "пустой ID")
		require.True(t, a.Label != "", "пустая подпись %s", a.ID)
	}
}

// Test_Actions_Override - nil означает умолчание, пустой список -
// осознанно снятую привязку.
func Test_Actions_Override(t *testing.T) {
	kb := DefaultBindings()
	kb.TabNew = nil
	kb.TabClose = []string{}
	kb.LayoutTile = []string{"Ctrl+Alt+T"}
	tabs := TabActions(kb)
	require.Equal(t, []string{"Ctrl+Shift+T"}, tabs[0].Defaults)
	require.Equal(t, 0, len(tabs[1].Defaults))
	layouts := LayoutActions(kb)
	require.Equal(t, []string{"Ctrl+Alt+T"}, layouts[0].Defaults)
}

// Test_Defaults - обязательные умолчания не пусты; 2x2/номера относятся к
// fyneterm, здесь проверяется только контракт действий.
func Test_Defaults(t *testing.T) {
	kb := DefaultBindings()
	for name, v := range map[string][]string{
		"tab-new": kb.TabNew, "tab-close": kb.TabClose,
		"tab-next": kb.TabNext, "tab-prev": kb.TabPrev,
		"layout-tile": kb.LayoutTile, "layout-zoom": kb.LayoutZoom,
		"layout-equalize": kb.LayoutEqualize,
	} {
		require.True(t, len(v) > 0, "%s без умолчания", name)
	}
	require.Equal(t, 10, len(kb.TabMoveTo))
	require.Equal(t, 9, len(kb.TabSelect))
	require.Equal(t, []string{"Super+0"}, kb.TabLast)
	require.Equal(t, []string{"Super+1", "Super+2", "Super+3",
		"Super+4", "Super+5", "Super+6", "Super+7", "Super+8",
		"Super+9"}, kb.TabSelect)
}

// Test_TabEnabled_Nil - без контейнера действия недоступны.
func Test_TabEnabled_Nil(t *testing.T) {
	require.False(t, TabEnabled(nil, ActionTabNew))
	require.False(t, TabEnabled(nil, ActionTabClose))
}

// Test_TabMovePos - разбор tab-move-to-N.
func Test_TabMovePos(t *testing.T) {
	for _, tc := range []struct {
		id  fyneterm.ActionID
		pos int
		ok  bool
	}{
		{"tab-move-to-1", 0, true},
		{"tab-move-to-10", 9, true},
		{"tab-move-to-0", 0, false},
		{"tab-move-to-11", 0, false},
		{"tab-move-left", 0, false},
	} {
		pos, ok := tabMovePos(tc.id)
		require.Equal(t, tc.ok, ok, "%s", tc.id)
		require.Equal(t, tc.pos, pos, "%s", tc.id)
	}
}

// Test_NewPaneOrTab_Nil - без контейнеров ошибки нет, паники нет.
func Test_NewPaneOrTab_Nil(t *testing.T) {
	require.NoError(t, NewPaneOrTab(nil, nil,
		func() bool { return false }, func(int) string { return "" }, nil))
	require.NoError(t, NewPaneOrTab(nil, nil,
		func() bool { return true }, func(int) string { return "" }, nil))
}

// Test_TileEnabled_Nil - без плиток доступно только переключение режима
// и изменение размера окна.
func Test_TileEnabled_Nil(t *testing.T) {
	require.True(t, TileEnabled(ActionLayoutTile, nil, ModeTabs))
	require.True(t, TileEnabled(ActionLayoutResizeLeft, nil, ModeTabs))
	require.False(t, TileEnabled(ActionLayoutSplitH, nil, ModeTiles))
	require.False(t, TileEnabled(ActionLayoutZoom, nil, ModeTiles))
}

// EOF: "actions_test.go"
