// File: "tiles_test.go"

//go:build gui

package main

import (
	"testing"

	"github.com/azorg/cterm"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/testify/require"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/test"
	"github.com/azorg/cterm/pkg/vt"
	"github.com/goccy/go-yaml"
)

// newTestTabsForMode создаёт контейнер вкладок с сеансами-заглушками.
func newTestTabsForMode(t *testing.T) *fyneterm.Tabs {
	t.Helper()
	app := test.NewApp()
	t.Cleanup(app.Quit)
	tabs, err := fyneterm.NewTabs(fyneterm.TabsConfig{
		WidgetConfig: func(term *vt.Terminal) fyneterm.Config {
			return fyneterm.Config{Terminal: term}
		},
		StartSession: func(cols, rows int) (fyneterm.Session, error) {
			return &blockSession{PipeSession: fyneterm.NewPipeSession(cols, rows),
				done: make(chan struct{})}, nil
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		for tabs.Count() > 0 {
			_ = tabs.CloseTab(0)
		}
	})
	return tabs
}

// newTestTilesContainer создаёт контейнер плиток с сеансами-заглушками.
func newTestTilesContainer(t *testing.T) *fyneterm.Tiles {
	t.Helper()
	tiles, err := fyneterm.NewTiles(fyneterm.TilesConfig{
		WidgetConfig: func(term *vt.Terminal) fyneterm.Config {
			return fyneterm.Config{Terminal: term}
		},
		StartSession: func(cols, rows int) (fyneterm.Session, error) {
			return &blockSession{PipeSession: fyneterm.NewPipeSession(cols, rows),
				done: make(chan struct{})}, nil
		},
	})
	require.NoError(t, err)
	return tiles
}

// Test_SwitchLayoutMode_RoundTrip - перенос всех терминалов tabs -> tiles
// -> tabs без пересоздания виджетов/сеансов (SPEC U4/L1, P5).
func Test_SwitchLayoutMode_RoundTrip(t *testing.T) {
	tabs := newTestTabsForMode(t)
	for i := 0; i < 2; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	widgets := tabs.Widgets()

	tiles := newTestTilesContainer(t)
	mode, err := switchLayoutMode(cterm.LayoutTiles, "2x1", tabs,
		tiles, 2, 1, false)
	require.NoError(t, err)
	require.Equal(t, cterm.LayoutTiles, mode)
	require.Equal(t, 0, tabs.Count(), "вкладки изъяты")
	require.Equal(t, 2, tiles.Count(), "обе вкладки стали плитками")
	require.Equal(t, widgets, tiles.Panes(), "те же виджеты (pty живы)")

	mode, err = switchLayoutMode(cterm.LayoutTabs, "", tabs, tiles, 2, 1, false)
	require.NoError(t, err)
	require.Equal(t, cterm.LayoutTabs, mode)
	require.Equal(t, 0, tiles.Count())
	require.Equal(t, 2, tabs.Count(), "плитки собраны обратно в вкладки")
	require.Equal(t, widgets, tabs.Widgets(), "порядок DFS сохранён")
}

// Test_SwitchLayoutMode_OneTabRestore - восстановление сохранённого
// режима на старте: одна сессия переезжает в плитки (allowSingle), вторая
// НЕ создаётся (SPEC U4/L14).
func Test_SwitchLayoutMode_OneTabRestore(t *testing.T) {
	tabs := newTestTabsForMode(t)
	_, err := tabs.NewTab()
	require.NoError(t, err)
	tiles := newTestTilesContainer(t)

	mode, err := switchLayoutMode(cterm.LayoutTiles, "", tabs, tiles,
		2, 1, true)
	require.NoError(t, err)
	require.Equal(t, cterm.LayoutTiles, mode, "режим восстановлен")
	require.Equal(t, 0, tabs.Count())
	require.Equal(t, 1, tiles.Count(), "одна плитка, без второй сессии")
}

// Test_SwitchLayoutMode_OneTabNoop - Ctrl+Shift+\ при единственной
// вкладке НЕ создаёт вторую сессию; с allowSingle=false переключение
// остаётся no-op (старое поведение для вызовов без восстановления режима).
// Интерактивное действие приложения передаёт allowSingle=true: одна
// вкладка переезжает в плитки - режим ВИДЕН по индикатору «три точки»
// (SPEC U10, замечание пользователя 2026.11.20).
func Test_SwitchLayoutMode_OneTabNoop(t *testing.T) {
	tabs := newTestTabsForMode(t)
	_, err := tabs.NewTab()
	require.NoError(t, err)
	first := tabs.Active()

	tiles := newTestTilesContainer(t)
	mode, err := switchLayoutMode(cterm.LayoutTiles, "2x2", tabs,
		tiles, 2, 1, false)
	require.NoError(t, err)
	require.Equal(t, cterm.LayoutTabs, mode, "остаёмся во вкладках")
	require.Equal(t, 1, tabs.Count(), "вкладка одна и та же")
	require.True(t, tabs.Active() == first)
	require.Equal(t, 0, tiles.Count(), "вторая плитка не создана")

	// Повторное нажатие тоже ничего не делает.
	mode, err = switchLayoutMode(cterm.LayoutTiles, "", tabs, tiles, 2, 1, false)
	require.NoError(t, err)
	require.Equal(t, cterm.LayoutTabs, mode)
	require.Equal(t, 1, tabs.Count())
	require.Equal(t, 0, tiles.Count())
}

// Test_SwitchLayoutMode_Errors - пустые контейнеры/неизвестный режим:
// ошибка без потери терминалов (fail-closed).
func Test_SwitchLayoutMode_Errors(t *testing.T) {
	tabs := newTestTabsForMode(t)
	tiles := newTestTilesContainer(t)

	mode, err := switchLayoutMode(cterm.LayoutTiles, "", tabs, tiles, 2, 1, false)
	require.NoError(t, err)
	require.Equal(t, cterm.LayoutTabs, mode, "нет вкладок - no-op")
	_, err = switchLayoutMode(cterm.LayoutTabs, "", tabs, tiles, 2, 1, false)
	require.Error(t, err, "нет плиток")
	_, err = switchLayoutMode("grid", "", tabs, tiles, 2, 1, false)
	require.Error(t, err, "неизвестный режим")

	_, err = switchLayoutMode(cterm.LayoutTiles, "", nil, tiles, 2, 1, false)
	require.Error(t, err, "нет контейнера вкладок")
	_, err = switchLayoutMode(cterm.LayoutTiles, "", tabs, nil, 2, 1, false)
	require.Error(t, err, "нет контейнера плиток")
}

// Test_TileActions - действия раскладки: категория Layout, доступность в
// режимах, обработчики (сплит/зум/равнение/фокус) (SPEC U4/L5).
func Test_TileActions(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	mode := cterm.LayoutTabs
	getMode := func() string { return mode }
	tiles := newTestTilesContainer(t)
	require.NoError(t, tiles.Attach(newTestTileTerminal(t), "pane-1"))
	require.NoError(t, tiles.Attach(newTestTileTerminal(t), "pane-2"))

	reg := fyneterm.NewRegistry()
	// cfg.Actions() даёт раскладке привязки из конфигурации.
	cfg := cterm.DefaultConfig()
	for _, a := range cfg.Actions().All() {
		if a.Category == fyneterm.CategoryLayout {
			reg.Add(a)
		}
	}
	addTileActions(reg, func() *fyneterm.Tiles { return tiles }, getMode,
		func() error { mode = cterm.LayoutTiles; return nil },
		func() *fyneterm.Tiles { return tiles }, nil, nil,
		cfg.Keybindings)
	lockTabActionsToTabsMode(reg, getMode)

	for _, id := range []fyneterm.ActionID{cterm.ActionLayoutTile,
		cterm.ActionLayoutSplitH, cterm.ActionLayoutSplitV,
		cterm.ActionLayoutZoom, cterm.ActionLayoutEqualize,
		cterm.ActionLayoutFocusLeft, cterm.ActionLayoutFocusRight,
		cterm.ActionLayoutFocusUp, cterm.ActionLayoutFocusDown} {
		a := reg.Get(id)
		require.NotNil(t, a, "нет действия %q", id)
		require.Equal(t, fyneterm.CategoryLayout, a.Category)
	}

	// Переключение режима доступно всегда.
	require.True(t, reg.Get(cterm.ActionLayoutTile).Enabled())
	// Сплит/зум в режиме вкладок недоступны (меню покажет disabled).
	require.False(t, reg.Get(cterm.ActionLayoutSplitH).Enabled())
	require.False(t, reg.Invoke(cterm.ActionLayoutSplitH))

	// В плитках: сплит работает, фокус переключается.
	mode = cterm.LayoutTiles
	require.True(t, reg.Get(cterm.ActionLayoutSplitH).Enabled())
	require.True(t, reg.Get(cterm.ActionLayoutFocusLeft).Enabled())
	require.True(t, reg.Invoke(cterm.ActionLayoutSplitH))
	require.Equal(t, 3, tiles.Count())

	require.NoError(t, tiles.Select("pane-2"))
	require.True(t, reg.Invoke(cterm.ActionLayoutFocusLeft) ||
		reg.Invoke(cterm.ActionLayoutFocusRight),
		"фокус переключается стрелками")

	require.True(t, reg.Invoke(cterm.ActionLayoutEqualize))
	require.True(t, reg.Invoke(cterm.ActionLayoutZoom))
	require.Equal(t, tiles.ActiveID(), tiles.Tree().Zoomed)

	// Действия вкладок в режиме плиток отключены.
	tabReg := fyneterm.NewRegistry()
	addTabActions(tabReg, func() *fyneterm.Tabs { return nil },
		cterm.DefaultKeybindingsConfig())
	lockTabActionsToTabsMode(tabReg, getMode)
	require.False(t, tabReg.Get(actionTabNew).Enabled())
}

// Test_TileAction_ClosePane - Ctrl+Shift+W в режиме плиток закрывает
// активную плитку, а не вкладку (SPEC U4/L4).
func Test_TileAction_ClosePane(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	tiles := newTestTilesContainer(t)
	require.NoError(t, tiles.Attach(newTestTileTerminal(t), "pane-1"))
	require.NoError(t, tiles.Attach(newTestTileTerminal(t), "pane-2"))
	require.NoError(t, tiles.Select("pane-2"))

	// Обработчик как в setupWidget: в плитках - ClosePane.
	mode := cterm.LayoutTiles
	closeActive := func() {
		if mode == cterm.LayoutTiles && tiles != nil {
			_ = tiles.ClosePane(tiles.ActiveID())
			return
		}
	}
	closeActive()
	require.Equal(t, 1, tiles.Count())
	require.Equal(t, []fyneterm.PaneID{"pane-1"}, tiles.IDs())
}

// newTestTileTerminal создаёт виджет терминала (вкладки/плитки в тестах).
func newTestTileTerminal(t *testing.T) *fyneterm.Terminal {
	t.Helper()
	term, err := vt.New(20, 10)
	require.NoError(t, err)
	w, err := fyneterm.NewTerminal(fyneterm.Config{Terminal: term})
	require.NoError(t, err)
	return w
}

// testPaneRegistry собирает реестр действий как приложение: встроенные,
// приложения и действия раскладки (меню плитки).
func testPaneRegistry(t *testing.T,
	tiles *fyneterm.Tiles) *fyneterm.Registry {

	t.Helper()
	cfg := cterm.DefaultConfig()
	reg := cfg.Actions()
	mode := cterm.LayoutTiles
	addTileActions(reg, func() *fyneterm.Tiles { return tiles },
		func() string { return mode }, func() error { return nil },
		func() *fyneterm.Tiles { return tiles }, nil,
		func(dx, dy int) bool { return false }, cfg.Keybindings)
	return reg
}

// Test_PaneMenuZoomLabels - меню плитки («три точки») подсказывает клавиши
// и меняет подпись «Увеличить плитку» на «Уменьшить плитку», когда плитка
// развёрнута; туда и обратно - один переключатель Ctrl+Shift+Z (SPEC
// U4/L6a, требование пользователя 2026.11.20).
func Test_PaneMenuZoomLabels(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	tiles := newTestTilesContainer(t)
	require.NoError(t, tiles.Attach(newTestTileTerminal(t), "p1"))
	require.NoError(t, tiles.Attach(newTestTileTerminal(t), "p2"))

	reg := testPaneRegistry(t, tiles)
	entries := paneMenuEntries(tiles, reg)
	zoom := entryByLabel(entries, lang.L("Zoom Pane"))
	require.NotNil(t, zoom, "в обычном виде - «Увеличить плитку»")
	require.Equal(t, "Ctrl+Shift+Z", zoom.Shortcut)
	require.Nil(t, entryByLabel(entries, lang.L("Restore Panes")))

	// Сплиты: подсказка основного сочетания (и альтернативных в реестре).
	splitH := entryByLabel(entries, lang.L("Split Right"))
	require.NotNil(t, splitH)
	require.Contains(t, splitH.Shortcut, "Ctrl+Shift+E")
	splitV := entryByLabel(entries, lang.L("Split Down"))
	require.NotNil(t, splitV)
	require.Contains(t, splitV.Shortcut, "Ctrl+Shift+O")

	// Развернуть плитку: подпись меняется на «Уменьшить плитку».
	require.NoError(t, tiles.Zoom(tiles.ActiveID()))
	entries = paneMenuEntries(tiles, reg)
	require.Nil(t, entryByLabel(entries, lang.L("Zoom Pane")))
	restore := entryByLabel(entries, lang.L("Restore Panes"))
	require.NotNil(t, restore, "при зуме - «Уменьшить плитку»")
	require.Equal(t, "Ctrl+Shift+Z", restore.Shortcut,
		"возврат - тот же переключатель, что и разворот")

	// Пункт возвращает обычную раскладку (переключатель).
	restore.Action()
	require.Equal(t, fyneterm.PaneID(""), tiles.Zoomed())
}

// Test_TileMenuParity - паритет клавиатуры/меню (план 0057 §7.4): каждое
// действие раскладки есть в реестре и в меню «Раскладка»; у действия есть
// привязка или явная пометка «только меню» (пустой список в конфигурации).
func Test_TileMenuParity(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	tiles := newTestTilesContainer(t)
	require.NoError(t, tiles.Attach(newTestTileTerminal(t), "pane-1"))
	require.NoError(t, tiles.Attach(newTestTileTerminal(t), "pane-2"))

	cfg := cterm.DefaultConfig()
	mode := cterm.LayoutTiles
	reg := fyneterm.NewRegistry()
	for _, a := range cfg.Actions().All() {
		reg.Add(a)
	}
	addTileActions(reg, func() *fyneterm.Tiles { return tiles },
		func() string { return mode },
		func() error { mode = cterm.LayoutTabs; return nil },
		func() *fyneterm.Tiles { return tiles }, nil, nil,
		cfg.Keybindings)

	// Меню собирается по реестру: подменю «Раскладка» содержит все
	// действия категории Layout.
	menu := fyneterm.MenuEntry{Children: buildTerminalMenu(reg)}
	layout := entryByLabel(menu.Children, lang.L("Layout"))
	require.NotNil(t, layout, "в меню нет подменю «Раскладка»")

	menuIDs := make(map[fyneterm.ActionID]bool)
	for _, it := range layout.Children {
		if it.Label == "" {
			continue
		}
		for _, a := range reg.ByCategory(fyneterm.CategoryLayout) {
			label, _ := menuLabel(a)
			if label == it.Label {
				menuIDs[a.ID] = true
			}
		}
	}
	for _, a := range cterm.LayoutActions(cfg.Keybindings) {
		id := fyneterm.ActionID(a.ID)
		require.NotNil(t, reg.Get(id), "нет действия %q в реестре", id)
		require.True(t, menuIDs[id], "нет пункта меню для %q", id)
		// Привязка по умолчанию или явная пометка «только меню».
		hasBinding := len(reg.Get(id).Bindings) > 0
		menuOnly := a.ID == string(cterm.ActionLayoutEqualize) &&
			len(a.Defaults) == 0
		require.True(t, hasBinding || menuOnly,
			"у действия %q нет ни привязки, ни пометки «только меню»", id)
	}
}

// Test_ResizeWindowByCells - в режиме вкладок те же клавиши меняют размер
// ОКНА на одну клетку (SPEC U4/L12), не меньше клетки.
func Test_ResizeWindowByCells(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("resize")
	t.Cleanup(win.Close)
	w := newTestTileTerminal(t)
	win.SetContent(w)
	win.Resize(fyne.NewSize(400, 240))
	cw, ch := w.CellSize()
	before := win.Canvas().Size()

	require.True(t, resizeWindowByCells(win, w, +1, 0, fyne.Size{}))
	require.Equal(t, before.Width+float32(cw), win.Canvas().Size().Width)
	require.Equal(t, before.Height, win.Canvas().Size().Height)

	require.True(t, resizeWindowByCells(win, w, 0, +1, fyne.Size{}))
	require.Equal(t, before.Height+float32(ch), win.Canvas().Size().Height)

	// Уменьшение и нижняя граница (одна клетка).
	require.True(t, resizeWindowByCells(win, w, -1, -1, fyne.Size{}))
	require.Equal(t, before, win.Canvas().Size())

	// Потолок — экран (баг 0130): окно не растёт больше экрана.
	limit := fyne.NewSize(before.Width+float32(cw)/2, before.Height)
	require.True(t, resizeWindowByCells(win, w, +3, 0, limit))
	require.Equal(t, limit.Width, win.Canvas().Size().Width,
		"окно ограничено размером экрана")
	require.False(t, resizeWindowByCells(nil, w, 1, 1, fyne.Size{}))
}

// Test_TileMoveEnabled - перестановка плиток теми же действиями, что и
// вкладок: доступность по позиции в DFS (SPEC U4/L4).
func Test_TileMoveEnabled(t *testing.T) {
	tiles := newTestTilesContainer(t)
	for _, id := range []string{"a", "b", "c"} {
		require.NoError(t, tiles.Attach(newTestTileTerminal(t), fyneterm.PaneID(id)))
	}
	require.NoError(t, tiles.Select("b"))
	require.True(t, tileMoveEnabled(tiles, actionTabMoveLeft))
	require.True(t, tileMoveEnabled(tiles, actionTabMoveRight))
	require.True(t, tileMoveEnabled(tiles, actionTabMoveFirst))
	require.True(t, tileMoveEnabled(tiles, actionTabMoveLast))
	require.False(t, tileMoveEnabled(tiles,
		fyneterm.ActionID(tabMoveToPrefix+"2")), "уже на позиции 2")
	require.True(t, tileMoveEnabled(tiles,
		fyneterm.ActionID(tabMoveToPrefix+"3")))
	require.False(t, tileMoveEnabled(tiles,
		fyneterm.ActionID(tabMoveToPrefix+"9")))

	tileMove(tiles, actionTabMoveFirst)
	require.Equal(t, []fyneterm.PaneID{"b", "a", "c"}, tiles.IDs())
	require.Equal(t, fyneterm.PaneID("b"), tiles.ActiveID())
}

// Test_ResizeActionsInTabs - вне режима плиток Ctrl+Shift+стрелки меняют
// размер ОКНА на клетку: действия доступны и вызывают обработчик окна
// (SPEC U4/L12).
func Test_ResizeActionsInTabs(t *testing.T) {
	tiles := newTestTilesContainer(t)
	mode := cterm.LayoutTabs
	called := [][2]int{}
	reg := fyneterm.NewRegistry()
	cfg := cterm.DefaultConfig()
	for _, a := range cfg.Actions().All() {
		if a.Category == fyneterm.CategoryLayout {
			reg.Add(a)
		}
	}
	addTileActions(reg, func() *fyneterm.Tiles { return tiles },
		func() string { return mode }, func() error { return nil },
		func() *fyneterm.Tiles { return tiles }, nil,
		func(dx, dy int) bool { called = append(called, [2]int{dx, dy}); return true },
		cfg.Keybindings)

	for _, id := range []fyneterm.ActionID{cterm.ActionLayoutResizeLeft,
		cterm.ActionLayoutResizeRight, cterm.ActionLayoutResizeUp,
		cterm.ActionLayoutResizeDown} {
		require.True(t, reg.Get(id).Enabled(), "%s доступно в вкладках", id)
		require.True(t, reg.Invoke(id), "%s выполняется", id)
	}
	require.Equal(t, [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}, called,
		"Right/Down растят окно, Left/Up уменьшают")
}

// Test_TileAction_NewPane - регресс SPEC U4/L12: Ctrl+Shift+T в режиме
// плиток создаёт НОВУЮ ПЛИТКУ В КОНЦЕ раскладки (как новая вкладка +
// переход в плитки), а не разбивает активную; активной становится новая.
func Test_TileAction_NewPane(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	tiles := newTestTilesContainer(t)
	require.NoError(t, tiles.Attach(newTestTileTerminal(t), "pane-1"))
	require.NoError(t, tiles.Attach(newTestTileTerminal(t), "pane-2"))
	require.NoError(t, tiles.Select("pane-1"))
	before := tiles.Count()
	active := tiles.ActiveID()

	require.NoError(t, newPaneOrTab(nil, tiles,
		func() bool { return true }, func(int) string { return "" }, nil))
	require.Equal(t, before+1, tiles.Count(), "новая плитка создана")
	ids := tiles.IDs()
	require.Equal(t, active, ids[0], "порядок прежних плиток не изменился")
	require.Equal(t, tiles.ActiveID(), ids[len(ids)-1],
		"новая плитка - В КОНЦЕ раскладки и активна")
	// Прежняя активная плитка не разбита: обе старые плитки на месте.
	require.Contains(t, ids, fyneterm.PaneID("pane-1"))
	require.Contains(t, ids, fyneterm.PaneID("pane-2"))
}

// tabsCount - безопасный счётчик вкладок (nil - 0).
func tabsCount(t *fyneterm.Tabs) int {
	if t == nil {
		return 0
	}
	return t.Count()
}

// Test_ApplyOpacityToWidgets - прозрачность применяется ко ВСЕМ листам,
// а не только к активному (баг 2026.11.20: у плиток был разный фон).
func Test_ApplyOpacityToWidgets(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	a := newTestTileTerminal(t)
	b := newTestTileTerminal(t)
	applyOpacityToWidgets([]*fyneterm.Terminal{a, b}, 0.55)
	require.Equal(t, 0.55, a.Opacity())
	require.Equal(t, 0.55, b.Opacity())
	// Вне диапазона - зажимается.
	applyOpacityToWidgets([]*fyneterm.Terminal{a, b}, -1)
	require.Equal(t, fyneterm.MinOpacity, a.Opacity())
	require.Equal(t, fyneterm.MinOpacity, b.Opacity())
	applyOpacityToWidgets([]*fyneterm.Terminal{a, b}, 2)
	require.Equal(t, fyneterm.MaxOpacity, a.Opacity())
}

// Test_LayoutParamsForSave - регресс: в файл состояния пишутся ПАРАМЕТРЫ
// раскладки - РЕЖИМ (tabs|tiles, «как пользователь работал») и пресет, -
// но НЕ дерево плиток и НЕ состав вкладок (при закрытии набор сеансов не
// сохраняется, окно открывается с одной сессией; SPEC U4/L14).
func Test_LayoutParamsForSave(t *testing.T) {
	ls := layoutParamsForSave(cterm.LayoutTiles, "2x2")
	require.Equal(t, cterm.LayoutTiles, ls.Mode,
		"режим раскладки сохраняется как состояние")
	require.Equal(t, "2x2", ls.Preset, "пресет раскладки сохраняется")
	require.Equal(t, "", ls.Tree, "дерево плиток не сохраняется")

	data, err := yaml.Marshal(cterm.WindowState{Width: 80, Height: 25,
		Layout: ls})
	require.NoError(t, err)
	require.NotContains(t, string(data), "tree:", "в состоянии нет дерева")
}

// Test_SelectPaneWidget - регресс бага 2026.11.20: контекстное меню в
// режиме плиток открывалось у АКТИВНОЙ плитки, а не под курсором. Меню
// получает виджет, на котором нажали, и плитка этого виджета становится
// активной.
func Test_SelectPaneWidget(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	tiles := newTestTilesContainer(t)
	first := newTestTileTerminal(t)
	second := newTestTileTerminal(t)
	require.NoError(t, tiles.Attach(first, "p-1"))
	require.NoError(t, tiles.Attach(second, "p-2"))
	require.NoError(t, tiles.Select("p-1"))
	require.Equal(t, fyneterm.PaneID("p-1"), tiles.ActiveID())

	// Правая кнопка на второй плите: она становится активной.
	selectPaneWidget(tiles, second)
	require.Equal(t, fyneterm.PaneID("p-2"), tiles.ActiveID())

	// Неизвестный виджет ничего не меняет и не паникует.
	selectPaneWidget(tiles, newTestTileTerminal(t))
	require.Equal(t, fyneterm.PaneID("p-2"), tiles.ActiveID())
	selectPaneWidget(nil, second)
	selectPaneWidget(tiles, nil)
}

// Test_TileSuperNSelectsPane - регресс 2026.11.20: в режиме плиток
// Super+1..9 и Super+0 переключают плитки (паритет с вкладками, SPEC
// 16.21). Super+N выбирает ПЛИТКУ по порядку DFS, Super+0 - последнюю.
func Test_TileSuperNSelectsPane(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	tiles := newTestTilesContainer(t)
	for _, id := range []fyneterm.PaneID{"a", "b", "c"} {
		require.NoError(t, tiles.Attach(newTestTileTerminal(t), id))
	}
	require.NoError(t, tiles.Select("a"))

	cfg := cterm.DefaultConfig()
	reg := cfg.Actions()
	// Действия вкладок (включая Super+N = tab-select-N) добавляет приложение.
	addTabActions(reg, func() *fyneterm.Tabs { return nil }, cfg.Keybindings)
	mode := cterm.LayoutTiles
	addTileActions(reg, func() *fyneterm.Tiles { return tiles },
		func() string { return mode }, func() error { return nil },
		func() *fyneterm.Tiles { return tiles }, nil,
		func(dx, dy int) bool { return false }, cfg.Keybindings)
	// Повторить логику приложения: Super+N -> плитка по индексу.
	bindSuperN := func(i int, id fyneterm.ActionID) {
		a := reg.Get(id)
		require.NotNil(t, a, "нет действия %s", id)
		index := i - 1
		a.Enabled = func() bool { return index < tiles.Count() }
		a.Handler = func() {
			ids := tiles.IDs()
			if index >= 0 && index < len(ids) {
				_ = tiles.Select(ids[index])
			}
		}
	}
	bindSuperN(2, "tab-select-2")
	reg.Invoke("tab-select-2")
	require.Equal(t, fyneterm.PaneID("b"), tiles.ActiveID(),
		"Super+2 выбирает вторую плитку")

	bindSuperN(3, "tab-select-3")
	reg.Invoke("tab-select-3")
	require.Equal(t, fyneterm.PaneID("c"), tiles.ActiveID(),
		"Super+3 выбирает третью плитку")
}

// Test_WindowResizeAllowed - регресс баг 0130: в --mobile/полном экране
// размер ОКНА действием «размер плитки» менять нельзя (планшетное окно
// занимает экран — оно «уезжало» за край); внутри окна меняются только
// плитки/клавиатура.
func Test_WindowResizeAllowed(t *testing.T) {
	cases := []struct {
		name                                     string
		mobile, mobileFull, appFull, wmFull, max bool
		want                                     bool
	}{
		{"обычное окно", false, false, false, false, false, true},
		{"--mobile", true, false, false, false, false, false},
		{"--mobile-fullscreen", true, true, false, false, false, false},
		{"F11 приложения", false, false, true, false, false, false},
		{"WM fullscreen", false, false, false, true, false, false},
		{"WM maximized", false, false, false, false, true, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.want, windowResizeAllowed(c.mobile,
				c.mobileFull, c.appFull, c.wmFull, c.max))
		})
	}
}

// Test_TileHandler_TilesResizeSinglePaneFallback - регресс багов 0130 и
// 0175: в режиме ПЛИТОК при НЕСКОЛЬКИХ плитках действие «размер плитки»
// двигает ГРАНИЦУ внутри окна и окно не меняет; при ОДНОЙ плите делить
// нечего, поэтому меняется ОКНО, как в режиме вкладок (иначе Ctrl+Shift+
// стрелки молчали).
func Test_TileHandler_TilesResizeSinglePaneFallback(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	mode := cterm.LayoutTiles
	tiles := newTestTilesContainer(t)
	require.NoError(t, tiles.Attach(newTestTileTerminal(t), "pane-1"))

	resized := 0
	cfg := cterm.DefaultConfig()
	reg := fyneterm.NewRegistry()
	for _, a := range cfg.Actions().All() {
		if a.Category == fyneterm.CategoryLayout {
			reg.Add(a)
		}
	}
	addTileActions(reg, func() *fyneterm.Tiles { return tiles },
		func() string { return mode }, func() error { return nil },
		func() *fyneterm.Tiles { return tiles }, nil,
		func(dx, dy int) bool { resized++; return true },
		cfg.Keybindings)

	// Одна плитка: сплита нет — ведём себя как вкладки и меняем окно.
	_ = reg.Invoke(cterm.ActionLayoutResizeRight)
	require.Equal(t, 1, resized,
		"при одной плите меняется размер окна (баг 0175)")

	// Две плитки: двигается граница, окно не трогаем.
	require.NoError(t, tiles.Attach(newTestTileTerminal(t), "pane-2"))
	tiles.Container().Resize(fyne.NewSize(400, 240))
	require.NoError(t, tiles.Select("pane-1"))
	before := tiles.Panes()[0].Size()
	require.True(t, reg.Invoke(cterm.ActionLayoutResizeRight))
	require.NotEqual(t, before, tiles.Panes()[0].Size(),
		"граница плитки сдвинулась")
	require.Equal(t, 1, resized, "окно не меняется и со сплитом")

	// Режим ВКЛАДОК: там действие по-прежнему меняет размер окна.
	mode = cterm.LayoutTabs
	require.True(t, reg.Invoke(cterm.ActionLayoutResizeRight))
	require.Equal(t, 2, resized, "во вкладках действие меняет окно")
}

// Test_ResizeActionsInTilesSinglePane - регресс бага 0175: в режиме
// плиток при ОДНОЙ плите Ctrl+Shift+стрелки не могут делить плитку
// (ResizeActive=false), поэтому должны менять размер ОКНА, как вкладки,
// а не молчать. При двух плитках остаётся ResizeActive.
func Test_ResizeActionsInTilesSinglePane(t *testing.T) {
	tiles := newTestTilesContainer(t)
	require.NoError(t, tiles.Attach(newTestTileTerminal(t), "only"))
	mode := cterm.LayoutTiles
	called := [][2]int{}
	reg := fyneterm.NewRegistry()
	cfg := cterm.DefaultConfig()
	for _, a := range cfg.Actions().All() {
		if a.Category == fyneterm.CategoryLayout {
			reg.Add(a)
		}
	}
	addTileActions(reg, func() *fyneterm.Tiles { return tiles },
		func() string { return mode }, func() error { return nil },
		func() *fyneterm.Tiles { return tiles }, nil,
		func(dx, dy int) bool {
			called = append(called, [2]int{dx, dy})
			return true
		}, cfg.Keybindings)

	for _, id := range []fyneterm.ActionID{cterm.ActionLayoutResizeLeft,
		cterm.ActionLayoutResizeRight, cterm.ActionLayoutResizeUp,
		cterm.ActionLayoutResizeDown} {
		require.True(t, reg.Get(id).Enabled(), "%s доступно", id)
		require.True(t, reg.Invoke(id), "%s выполняется", id)
	}
	require.Equal(t, [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}, called,
		"при одной плите меняется размер окна")
}

// Test_ResizeActionsInTilesZoomedPane - регресс бага 0176: если в плитках
// несколько плиток, но одна РАЗВЁРНУТА (zoom), границы не видно -
// Ctrl+Shift+стрелки должны менять размер ОКНА, как в одной вкладке, а
// не молчать из-за ResizeActive.
func Test_ResizeActionsInTilesZoomedPane(t *testing.T) {
	tiles := newTestTilesContainer(t)
	require.NoError(t, tiles.Attach(newTestTileTerminal(t), "p1"))
	require.NoError(t, tiles.Attach(newTestTileTerminal(t), "p2"))
	require.NoError(t, tiles.Select("p1"))
	require.NoError(t, tiles.Zoom("p1"))
	require.Equal(t, fyneterm.PaneID("p1"), tiles.Zoomed())
	require.Equal(t, 2, tiles.Count())

	called := [][2]int{}
	reg := fyneterm.NewRegistry()
	cfg := cterm.DefaultConfig()
	for _, a := range cfg.Actions().All() {
		if a.Category == fyneterm.CategoryLayout {
			reg.Add(a)
		}
	}
	addTileActions(reg, func() *fyneterm.Tiles { return tiles },
		func() string { return cterm.LayoutTiles },
		func() error { return nil },
		func() *fyneterm.Tiles { return tiles }, nil,
		func(dx, dy int) bool {
			called = append(called, [2]int{dx, dy})
			return true
		}, cfg.Keybindings)

	for _, id := range []fyneterm.ActionID{cterm.ActionLayoutResizeLeft,
		cterm.ActionLayoutResizeRight, cterm.ActionLayoutResizeUp,
		cterm.ActionLayoutResizeDown} {
		require.True(t, reg.Get(id).Enabled(), "%s доступно", id)
		require.True(t, reg.Invoke(id), "%s выполняется", id)
	}
	require.Equal(t, [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}, called,
		"при развёрнутой плите меняется размер окна")
}

// EOF: "tiles_test.go"
