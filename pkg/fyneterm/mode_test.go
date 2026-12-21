// File: "mode_test.go"

package fyneterm

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// Test_Mode_TreeFromItems - форма дерева при переносе листов: пресет при
// совпадении числа плиток, иначе равные колонки; id/заголовки в DFS.
func Test_Mode_TreeFromItems(t *testing.T) {
	items := []PaneItem{
		{ID: "a", Title: "build"},
		{ID: "b"},
		{ID: "c"},
		{ID: "d"},
	}
	// 4 листа + пресет 2x2: форма H(V(a,b),V(c,d)).
	root := TreeFromItems(items, "2x2")
	require.Equal(t, []PaneID{"a", "b", "c", "d"}, paneIDs(root))
	top := root.(*Split)
	// Каталог (2x2): две строки по две колонки - V(H,H).
	require.Equal(t, SplitV, top.Orient)
	require.Equal(t, SplitH, top.A.(*Split).Orient)
	require.Equal(t, "build", top.A.(*Split).A.(*Pane).Title,
		"заголовок переносится")

	// 4 листа без пресета: каталог даёт 2x2 (две строки по две).
	root = TreeFromItems(items, "")
	require.Equal(t, []PaneID{"a", "b", "c", "d"}, paneIDs(root))
	require.Equal(t, SplitV, root.(*Split).Orient)

	// Несовпадение числа: 3 листа + 2x2 -> колонки (не «терять» листы).
	root = TreeFromItems(items[:3], "2x2")
	require.Equal(t, 3, Count(root))
	require.Equal(t, []PaneID{"a", "b", "c"}, paneIDs(root))

	require.Nil(t, TreeFromItems(nil, "2x2"))
}

// Test_Mode_TabsTilesRoundTrip - перенос всех терминалов между вкладками
// и плитками без пересоздания виджетов/сеансов (SPEC U4/L1).
func Test_Mode_TabsTilesRoundTrip(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	var sessions []*testTabSession
	tabs, err := NewTabs(TabsConfig{
		WidgetConfig: func(term *vt.Terminal) Config {
			return Config{Terminal: term}
		},
		StartSession: func(cols, rows int) (Session, error) {
			s := newTestTabSession(cols, rows)
			sessions = append(sessions, s)
			return s, nil
		},
	})
	require.NoError(t, err)
	for i := 0; i < 3; i++ {
		_, err = tabs.NewTab()
		require.NoError(t, err)
	}
	widgets := tabs.Widgets()

	tiles, err := NewTiles(TilesConfig{
		WidgetConfig: func(term *vt.Terminal) Config {
			return Config{Terminal: term}
		},
		StartSession: func(cols, rows int) (Session, error) {
			return newTestTabSession(cols, rows), nil
		},
	})
	require.NoError(t, err)

	// tabs -> tiles: все вкладки изъяты, сеансы живы.
	items := tabs.DetachAll()
	require.Equal(t, 3, len(items))
	require.Equal(t, 0, tabs.Count(), "панель пуста")
	for i, it := range items {
		require.True(t, it.Widget == widgets[i])
		require.True(t, it.Session == sessions[i])
	}
	require.NoError(t, tiles.AttachAll(items, "3x1"))
	require.Equal(t, 3, tiles.Count())
	require.Equal(t, widgets, tiles.Panes())

	// Обратный переход: плитки -> вкладки в порядке DFS, те же виджеты.
	back := tiles.DetachAll()
	require.Equal(t, 3, len(back))
	require.Equal(t, 0, tiles.Count())
	require.NoError(t, tabs.AttachAll(back))
	require.Equal(t, 3, tabs.Count())
	require.Equal(t, widgets, tabs.Widgets())

	// Сеансы не закрывались ни на одном шаге.
	for i, s := range sessions {
		select {
		case <-s.done:
			t.Fatalf("сеанс %d закрыт при смене режима", i)
		default:
		}
	}
	t.Cleanup(func() {
		for tabs.Count() > 0 {
			_ = tabs.CloseTab(0)
		}
	})
}

// Test_Mode_TitleNumberRoundTrip - перенос tabs->tiles->tabs не задваивает
// и не теряет префикс номера (tabs.title-number): номер принадлежит
// контейнеру вкладок, в плитках его нет (баг 0061).
// spec: U3
func Test_Mode_TitleNumberRoundTrip(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	tabs, err := NewTabs(TabsConfig{
		WidgetConfig: func(term *vt.Terminal) Config {
			return Config{Terminal: term}
		},
		StartSession: func(cols, rows int) (Session, error) {
			return newTestTabSession(cols, rows), nil
		},
		TitleNumber: true,
	})
	require.NoError(t, err)
	tabs.noAsyncUI = true
	t.Cleanup(func() {
		for tabs.Count() > 0 {
			_ = tabs.CloseTab(0)
		}
	})
	for i := 0; i < 2; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	for i, name := range []string{"a", "b"} {
		require.NoError(t, tabs.Rename(tabs.Widgets()[i], name))
	}
	require.Equal(t, []string{"1 · a", "2 · b"}, tabs.Titles())

	items := tabs.DetachAll()
	require.Equal(t, 2, len(items))
	require.Equal(t, "a", items[0].Title,
		"в плитки идёт подпись без номера вкладки")
	require.NoError(t, tabs.AttachAll(items))
	require.Equal(t, []string{"1 · a", "2 · b"}, tabs.Titles(),
		"после обратной сборки префикс номера один")
}

// Test_Mode_AttachAllNotEmpty - AttachAll не перезаписывает непустой
// контейнер (fail-closed).
func Test_Mode_AttachAllNotEmpty(t *testing.T) {
	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-1"))
	item := PaneItem{ID: "pane-2", Widget: newTileTerminal(t, 20, 10)}
	require.ErrorIs(t, tiles.AttachAll([]PaneItem{item}, "1x1"),
		ErrBadConfig)
	require.Equal(t, 1, tiles.Count())
}

// Test_Tiles_FocusNeighbor - перемещение фокуса по геометрии (SPEC
// U4/L10): вправо/влево/вниз/вверх, отсутствие соседа - false.
func Test_Tiles_FocusNeighbor(t *testing.T) {
	tiles := newTestTiles(t)
	items := []PaneItem{
		{ID: "a", Widget: newTileTerminal(t, 20, 10)},
		{ID: "b", Widget: newTileTerminal(t, 20, 10)},
		{ID: "c", Widget: newTileTerminal(t, 20, 10)},
		{ID: "d", Widget: newTileTerminal(t, 20, 10)},
	}
	require.NoError(t, tiles.AttachAll(items, "2x2"))
	tiles.Container().Resize(fyne.NewSize(400, 300))
	require.Equal(t, []PaneID{"a", "b", "c", "d"}, tiles.IDs())

	// Каталог 2x2: строки - a,b сверху, c,d снизу.
	require.NoError(t, tiles.Select("a"))
	require.True(t, tiles.FocusNeighbor(1, 0), "вправо: b")
	require.Equal(t, PaneID("b"), tiles.ActiveID())
	require.True(t, tiles.FocusNeighbor(0, 1), "вниз: d")
	require.Equal(t, PaneID("d"), tiles.ActiveID())
	require.True(t, tiles.FocusNeighbor(-1, 0), "влево: c")
	require.Equal(t, PaneID("c"), tiles.ActiveID())
	require.True(t, tiles.FocusNeighbor(0, -1), "вверх: a")
	require.Equal(t, PaneID("a"), tiles.ActiveID())

	require.False(t, tiles.FocusNeighbor(-1, 0), "левее a никого")
	require.False(t, tiles.FocusNeighbor(0, -1), "выше a никого")
	require.False(t, tiles.FocusNeighbor(0, 0), "нулевое направление")
}

// Test_Mode_Restore - восстановление сохранённого дерева: существующие
// плитки переиспользуются, недостающие создаются фабрикой, лишние
// закрываются (SPEC U4/L7/L9).
func Test_Mode_Restore(t *testing.T) {
	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-1"))
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-2"))
	old := tiles.Panes()

	// Сохранённое дерево 2x2: pane-1/2 из прошлого запуска + 3/4 новые.
	saved := `{"split":["H",0.5,
		{"split":["V",0.5,{"pane":{"id":"pane-1"}},{"pane":{"id":"pane-2"}}]},
		{"split":["V",0.5,{"pane":{"id":"pane-3","title":"build"}},
		           {"pane":{"id":"pane-4"}}]}]}`
	root, err := Deserialize([]byte(saved))
	require.NoError(t, err)

	created := make(map[PaneID]bool)
	factory := func(id PaneID, title string, cols, rows int) (*Terminal, error) {
		created[id] = true
		require.True(t, cols > 0 && rows > 0, "сетка нового сеанса")
		if id == "pane-3" {
			require.Equal(t, "build", title, "заголовок из состояния")
		}
		return newTileTerminal(t, 20, 10), nil
	}
	require.NoError(t, tiles.Restore(root, factory))
	require.Equal(t, []PaneID{"pane-1", "pane-2", "pane-3", "pane-4"},
		tiles.IDs())
	require.Equal(t, 4, tiles.Count())
	require.True(t, tiles.Panes()[0] == old[0], "pane-1 переиспользован")
	require.True(t, tiles.Panes()[1] == old[1], "pane-2 переиспользован")
	require.True(t, created["pane-3"] && created["pane-4"])

	// Дерево 1x1 из состояния: лишние плитки закрываются.
	one, err := Deserialize([]byte(`{"pane":{"id":"pane-1"}}`))
	require.NoError(t, err)
	require.NoError(t, tiles.Restore(one, factory))
	require.Equal(t, 1, tiles.Count())
	require.Equal(t, []PaneID{"pane-1"}, tiles.IDs())

	// Ошибки: пустое дерево/без фабрики.
	require.ErrorIs(t, tiles.Restore(nil, factory), ErrBadLayout)
	two, _ := Deserialize([]byte(saved))
	tiles.mu.Lock()
	delete(tiles.panes, "pane-3")
	tiles.mu.Unlock()
	require.ErrorIs(t, tiles.Restore(two, nil), ErrBadConfig)
}

// Test_Mode_DetachClearsContent - после DetachAll виджеты не остаются
// детьми скрытого контейнера вкладок (иначе он раскладывает их в 0x0 и
// вторая плитка остаётся чёрной до фокуса - регресс 2026.11.19).
func Test_Mode_DetachClearsContent(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	tabs, err := NewTabs(TabsConfig{
		WidgetConfig: func(term *vt.Terminal) Config {
			return Config{Terminal: term}
		},
		StartSession: func(cols, rows int) (Session, error) {
			return newTestTabSession(cols, rows), nil
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		for tabs.Count() > 0 {
			_ = tabs.CloseTab(0)
		}
	})
	for i := 0; i < 2; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	widgets := tabs.Widgets()
	items := tabs.DetachAll()
	require.Equal(t, 2, len(items))
	// content контейнера вкладок пуст: виджеты освобождены.
	require.Equal(t, 0, len(tabs.content.Objects),
		"скрытые вкладки не должны держать виджеты")
	for i, w := range widgets {
		require.True(t, items[i].Widget == w)
	}

	// Обратная сборка возвращает ровно эти виджеты в content.
	require.NoError(t, tabs.AttachAll(items))
	require.Equal(t, 1, len(tabs.content.Objects),
		"в content активная вкладка")
	require.True(t, tabs.content.Objects[0] == widgets[len(widgets)-1] ||
		tabs.content.Objects[0] == widgets[0])
}

// EOF: "mode_test.go"
