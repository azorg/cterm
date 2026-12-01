// File: "menu_test.go"

//go:build gui

package main

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/test"
	"github.com/azorg/cterm"
	"github.com/azorg/cterm/pkg/fyneosk"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// Test_MenuLabel - подпись и сочетание клавиш пункта меню - ДВЕ колонки
// (SPEC U2a): название отдельно, первое сочетание отдельно.
func Test_MenuLabel(t *testing.T) {
	b, err := fyneterm.ParseBinding("Ctrl+Shift+C")
	require.NoError(t, err)
	label, shortcut := menuLabel(&fyneterm.Action{
		ID: fyneterm.ActionCopy, Label: "Copy",
		Bindings: []fyneterm.Binding{b},
	})
	require.Equal(t, lang.L("Copy"), label,
		"подпись переводится при показе (SPEC Q9)")
	require.Equal(t, b.String(), shortcut,
		"сочетание - отдельное поле, а не часть подписи через табуляцию")

	// Без привязок - только название, колонки сочетаний нет.
	label, shortcut = menuLabel(&fyneterm.Action{
		ID: fyneterm.ActionClear, Label: "Clear",
	})
	require.Equal(t, lang.L("Clear"), label)
	require.Equal(t, "", shortcut)

	label, shortcut = menuLabel(nil)
	require.Equal(t, "", label)
	require.Equal(t, "", shortcut)
}

// entryByLabel ищет пункт меню по подписи.
func entryByLabel(entries []fyneterm.MenuEntry, label string) *fyneterm.MenuEntry {
	for i := range entries {
		if entries[i].Label == label {
			return &entries[i]
		}
	}
	return nil
}

// Test_BuildTerminalMenu - меню собирается из реестра действий: вкладки и
// правка - пунктами верхнего уровня, вид и прокрутка - подменю,
// недоступные действия отключены, а не скрыты (SPEC U1).
func Test_BuildTerminalMenu(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	reg := fyneterm.NewRegistry()
	enabled := false
	reg.Add(&fyneterm.Action{
		ID: fyneterm.ActionCopy, Label: "Copy",
		Category: fyneterm.CategoryEdit,
		Bindings: mustBindings(t, "Ctrl+Shift+C"),
		Handler:  func() {},
	})
	reg.Add(&fyneterm.Action{
		ID: fyneterm.ActionClear, Label: "Clear",
		Category: fyneterm.CategoryEdit,
		Bindings: mustBindings(t, "Ctrl+Shift+K"),
		Enabled:  func() bool { return enabled },
	})
	reg.Add(&fyneterm.Action{
		ID: actionTabClose, Label: "Close Tab",
		Category: fyneterm.CategoryTab,
	})
	// Переключение вкладок - в подменю Tabs; переход по номеру в меню
	// НЕ показывается (SPEC U1).
	reg.Add(&fyneterm.Action{
		ID: actionTabNext, Label: "Next Tab",
		Category: fyneterm.CategoryTab,
	})
	reg.Add(&fyneterm.Action{
		ID: "tab-select-1", Label: "Tab 1",
		Category: fyneterm.CategoryTab,
	})
	reg.Add(&fyneterm.Action{
		ID: fyneterm.ActionZoomIn, Label: "Increase Font Size",
		Category: fyneterm.CategoryView,
	})
	reg.Add(&fyneterm.Action{
		ID: fyneterm.ActionScrollTop, Label: "Scroll to Top",
		Category: fyneterm.CategoryScroll,
	})
	reg.Add(&fyneterm.Action{
		ID:       cterm.ActionSettings,
		Label:    "Preferences…",
		Category: fyneterm.CategoryApp,
	})

	menu := buildTerminalMenu(reg)
	require.True(t, len(menu) > 0)
	require.Nil(t, entryByLabel(menu, "Tab 1"),
		"переход на вкладку по номеру убран из меню")

	// Короткое меню - без прокрутки (SPEC U1).
	require.True(t, len(menu) <= 11,
		"меню должно помещаться без прокрутки: %d пунктов", len(menu))

	require.Equal(t, lang.L("Close Tab"), menu[0].Label)
	tabs := entryByLabel(menu, lang.L("Tabs"))
	require.NotNil(t, tabs, "переключение/перестановка - в подменю Tabs")
	require.Nil(t, entryByLabel(tabs.Children, "Tab 1"),
		"перехода на вкладку по номеру в меню нет")

	copyItem := entryByLabel(menu, lang.L("Copy"))
	require.NotNil(t, copyItem)
	require.Equal(t, mustBindings(t, "Ctrl+Shift+C")[0].String(),
		copyItem.Shortcut, "сочетание - в правой колонке")
	require.False(t, copyItem.Disabled, "Copy доступен")

	clearItem := entryByLabel(menu, lang.L("Clear"))
	require.NotNil(t, clearItem)
	require.Equal(t, mustBindings(t, "Ctrl+Shift+K")[0].String(),
		clearItem.Shortcut)
	require.True(t, clearItem.Disabled,
		"недоступное действие отключено, а не скрыто")

	require.NotNil(t, entryByLabel(menu, lang.L("Preferences…")))
	// Действие без обработчика отключено, а не «кликабельно, но
	// молча ничего не делает» (регресс бага 0056: во второй вкладке
	// обработчика настроек не было).
	pref := entryByLabel(menu, lang.L("Preferences…"))
	require.True(t, pref.Disabled, "без обработчика пункт отключён")
	// Обработчик назначен реестру (как это делает приложение для
	// КАЖДОЙ вкладки) - пункт снова доступен и вызывается.
	opened := 0
	installSettingsAction(reg, func() { opened++ })
	menu = buildTerminalMenu(reg)
	pref = entryByLabel(menu, lang.L("Preferences…"))
	require.NotNil(t, pref)
	require.False(t, pref.Disabled, "с обработчиком пункт доступен")
	pref.Action()
	require.Equal(t, 1, opened, "пункт меню вызывает действие")

	// Подменю: вид и прокрутка со своими пунктами.
	view := entryByLabel(menu, lang.L("View"))
	require.NotNil(t, view)
	require.Equal(t, lang.L("Increase Font Size"), view.Children[0].Label)
	scroll := entryByLabel(menu, lang.L("Scroll"))
	require.NotNil(t, scroll)
	require.Equal(t, lang.L("Scroll to Top"), scroll.Children[0].Label)

	// Пункт (в том числе в подменю) вызывает действие реестра.
	invoked := 0
	reg.Add(&fyneterm.Action{
		ID: fyneterm.ActionPaste, Label: "Paste",
		Category: fyneterm.CategoryEdit,
		Handler:  func() { invoked++ },
	})
	menu = buildTerminalMenu(reg)
	entryByLabel(menu, lang.L("Paste")).Action()
	require.Equal(t, 1, invoked)

	// Пустой реестр - пустое меню, без паники.
	require.Equal(t, 0, len(buildTerminalMenu(fyneterm.NewRegistry())))
	require.Equal(t, 0, len(buildTerminalMenu(nil)))
}

// Test_ShowTerminalMenu - меню показывается в точке канвы; без окна -
// nil, а не паника (SPEC U1).
func Test_ShowTerminalMenu(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	reg := fyneterm.NewRegistry()
	reg.Add(&fyneterm.Action{
		ID: fyneterm.ActionCopy, Label: "Copy",
		Category: fyneterm.CategoryEdit,
	})

	win := app.NewWindow("menu")
	t.Cleanup(win.Close)
	menu := showTerminalMenu(win, reg, fyne.NewPos(10, 20), nil)
	require.NotNil(t, menu)
	menu.Hide()

	require.Nil(t, showTerminalMenu(nil, reg, fyne.NewPos(0, 0), nil))
}

// mustBindings разбирает сочетания для теста.
func mustBindings(t *testing.T, list ...string) []fyneterm.Binding {
	t.Helper()
	b, err := fyneterm.ParseBindings(list)
	require.NoError(t, err)
	return b
}

// Test_BuildTabMenu - меню заголовка вкладки (SPEC U1 п.5): состав
// пунктов, недоступные по контексту отключены (одна вкладка, крайние
// позиции), действия работают с контейнером.
func Test_BuildTabMenu(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("tabmenu")
	t.Cleanup(win.Close)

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

	// Пустой контейнер: пункты вкладки недоступны, «New Tab» - доступен.
	menu := buildTabMenu(tabs, nil, win)
	require.Equal(t, 9, len(menu))
	require.Equal(t, lang.L("New Tab"), menu[0].Label)
	require.False(t, menu[0].Disabled)
	require.True(t, menu[2].Disabled, "Rename без вкладки")
	require.True(t, menu[6].Separator)
	require.True(t, menu[7].Disabled, "Move Left без вкладки")
	require.True(t, menu[8].Disabled, "Move Right без вкладки")

	// Одна вкладка: «Закрыть другие» и перемещение недоступны.
	_, err = tabs.NewTab()
	require.NoError(t, err)
	w := tabs.Active()
	menu = buildTabMenu(tabs, w, win)
	require.False(t, entryByLabel(menu, lang.L("Rename…")).Disabled)
	require.False(t, entryByLabel(menu, lang.L("Close Tab")).Disabled)
	require.True(t, entryByLabel(menu, lang.L("Close Other Tabs")).Disabled,
		"одна вкладка")
	require.True(t, entryByLabel(menu, lang.L("Move Left")).Disabled,
		"первая вкладка")
	require.True(t, entryByLabel(menu, lang.L("Move Right")).Disabled,
		"последняя вкладка")

	// Две вкладки: «Закрыть другие» доступно, перемещение из первой вправо.
	_, err = tabs.NewTab()
	require.NoError(t, err)
	first := tabs.Widgets()[0]
	menu = buildTabMenu(tabs, first, win)
	require.False(t, entryByLabel(menu, lang.L("Close Other Tabs")).Disabled)
	require.False(t, entryByLabel(menu, lang.L("Move Right")).Disabled)
	require.True(t, entryByLabel(menu, lang.L("Move Left")).Disabled)

	// Действия меню работают: переименование и закрытие других.
	require.NoError(t, tabs.Rename(first, "work"))
	entryByLabel(menu, lang.L("Close Other Tabs")).Action()
	require.Equal(t, 1, tabs.Count())
	require.Equal(t, []string{"work"}, tabs.Titles())

	// «New Tab» из меню добавляет вкладку.
	entryByLabel(menu, lang.L("New Tab")).Action()
	require.Equal(t, 2, tabs.Count())
	require.NotNil(t, showTabMenu(win, tabs, tabs.Active(), fyne.NewPos(5, 5)))
	require.Nil(t, showTabMenu(nil, tabs, tabs.Active(), fyne.NewPos(0, 0)))

	// Штатное меню Fyne: подменю внутри одного меню, пункты/disabled/
	// сочетания переносятся (регресс меню 2026.11.19).
	m := fyneMenu([]fyneterm.MenuEntry{
		{Label: "Copy", Shortcut: "Ctrl+Shift+C", Action: func() {}},
		{Label: "Disabled", Disabled: true},
		{Separator: true},
		{Label: "Layout", Children: []fyneterm.MenuEntry{
			{Label: "Tabs / Tiles", Action: func() {}},
		}},
	})
	require.Equal(t, 4, len(m.Items))
	// Сочетание ВСТРОЕНО в подпись (колонка Fyne слишком бледная, см.
	// inlineShortcuts), отдельного Shortcut нет.
	require.Contains(t, m.Items[0].Label, "Copy")
	require.Contains(t, m.Items[0].Label, "Ctrl+Shift+C")
	require.Nil(t, m.Items[0].Shortcut)
	require.True(t, m.Items[1].Disabled)
	require.True(t, m.Items[2].IsSeparator)
	require.NotNil(t, m.Items[3].ChildMenu, "подменю Fyne")
	require.Equal(t, "Tabs / Tiles", m.Items[3].ChildMenu.Items[0].Label)
	require.Nil(t, m.Items[3].Action, "у подменю действие открывает ChildMenu")
}

// Test_ShowRenameTab - диалог переименования вкладки (SPEC U1 п.5):
// пустой заголовок не применяется, Esc/Cancel закрывают без изменений.
func Test_ShowRenameTab(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("rename")
	t.Cleanup(win.Close)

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
	_, err = tabs.NewTab()
	require.NoError(t, err)
	w := tabs.Active()

	pop := showRenameTab(win, tabs, w)
	require.NotNil(t, pop)
	pop.Hide()

	require.Nil(t, showRenameTab(nil, tabs, w))
	require.Nil(t, showRenameTab(win, nil, w))
}

// Test_BarMenuEntries - меню вкладок («⋯»): Открыть новую вкладку,
// Закрыть вкладку, Экранная клавиатура — с подсказками действующих
// сочетаний (замечание пользователя 2026.11.21, SPEC U3).
func Test_BarMenuEntries(t *testing.T) {
	cfg := cterm.DefaultConfig()
	reg := cfg.Actions()
	addTabActions(reg, func() *fyneterm.Tabs { return nil }, cfg.Keybindings)
	entries := barMenuEntries(reg)
	require.Equal(t, 8, len(entries), "6 пунктов и 2 разделителя")
	require.Equal(t, lang.L("New Tab"), entries[0].Label)
	require.Equal(t, "Ctrl+Shift+T", entries[0].Shortcut)
	require.Equal(t, lang.L("Close Tab"), entries[1].Label)
	require.Equal(t, "Ctrl+Shift+W", entries[1].Shortcut)
	require.True(t, entries[2].Separator)
	require.Equal(t, lang.L("Tiles"), entries[3].Label,
		"переключатель режима (цель - плитки)")
	require.Equal(t, lang.L("Increase Font Size"), entries[4].Label)
	require.Equal(t, lang.L("Decrease Font Size"), entries[5].Label)
	require.True(t, entries[6].Separator)
	require.Equal(t, lang.L("On-Screen Keyboard"), entries[7].Label)
	require.Equal(t, "Ctrl+Alt+K", entries[7].Shortcut)
	for _, e := range entries {
		if !e.Separator {
			require.NotNil(t, e.Action)
		}
	}
}

// Test_PaneMenuEntries_Order - меню плитки: Закрыть плитку, Увеличить
// плитку, Разбить вправо, Разбить вниз, Экранная клавиатура (в этом
// порядке), с подсказками сочетаний.
func Test_PaneMenuEntries_Order(t *testing.T) {
	cfg := cterm.DefaultConfig()
	reg := cfg.Actions()
	tiles, err := fyneterm.NewTiles(fyneterm.TilesConfig{
		WidgetConfig: func(term *vt.Terminal) fyneterm.Config {
			return fyneterm.Config{Terminal: term}
		},
		StartSession: func(cols, rows int) (fyneterm.Session, error) {
			return fyneterm.NewPipeSession(cols, rows), nil
		},
	})
	require.NoError(t, err)
	entries := paneMenuEntries(tiles, reg)
	var labels []string
	for _, e := range entries {
		if !e.Separator {
			labels = append(labels, e.Label)
		}
	}
	require.Equal(t, []string{
		lang.L("Close Pane"),
		lang.L(reg.Get(cterm.ActionLayoutZoom).Label),
		lang.L(reg.Get(cterm.ActionLayoutSplitH).Label),
		lang.L(reg.Get(cterm.ActionLayoutSplitV).Label),
		lang.L(reg.Get(cterm.ActionLayoutCycle).Label),
		lang.L("Tabs"),
		lang.L("Increase Font Size"),
		lang.L("Decrease Font Size"),
		lang.L("On-Screen Keyboard"),
	}, labels)
	// Самодокументация: подсказка «следующей раскладки» - Ctrl+Shift+L.
	require.Equal(t, "Ctrl+Shift+L", entries[indexOfLabel(entries,
		lang.L(reg.Get(cterm.ActionLayoutCycle).Label))].Shortcut)
}

// Test_MobileMenuEntries - в мобильном режиме «⋮» начинается с мобильных
// пунктов (Настройки, Помощь, Шрифт +, Шрифт −, Повернуть) — до них можно
// добраться одним тапом (SPEC-MOBILE M4.1, баги 0079/0080). Сочетаний в
// подписях мобильных пунктов нет (M4.3).
func Test_MobileMenuEntries(t *testing.T) {
	old := mobileMenu
	mobileMenu = true
	t.Cleanup(func() { mobileMenu = old })

	cfg := cterm.DefaultConfig()
	reg := cfg.Actions()
	addTabActions(reg, func() *fyneterm.Tabs { return nil }, cfg.Keybindings)

	entries := barMenuEntries(reg)
	var labels []string
	for _, e := range entries {
		if !e.Separator {
			labels = append(labels, e.Label)
		}
	}
	require.True(t, len(labels) >= 8, "мало пунктов: %v", labels)
	// M4.1: мобильные пункты идут ПЕРВЫМИ, в этом порядке.
	require.Equal(t, []string{
		lang.L("Preferences…"),
		lang.L("User Manual"),
		lang.L("Increase Font Size"),
		lang.L("Decrease Font Size"),
		lang.L("Rotate Screen"),
	}, labels[:5])
	// Паритет с десктопным меню: подсказки сочетаний ЕСТЬ и в мобильном
	// режиме (замечание пользователя 2026.11.22).
	require.Equal(t, "Ctrl+,", entries[indexOfLabel(entries,
		lang.L("Preferences…"))].Shortcut,
		"подсказка «Настройки»")
	require.Equal(t, "F1", entries[indexOfLabel(entries,
		lang.L("User Manual"))].Shortcut)
	require.NotEqual(t, "", entries[indexOfLabel(entries,
		lang.L("Increase Font Size"))].Shortcut)
	require.NotEqual(t, "", entries[indexOfLabel(entries,
		lang.L("Rotate Screen"))].Shortcut)
	// Шрифт ± в мобильном меню один раз (M4.1): ниже они не дублируются.
	n := 0
	for _, e := range entries {
		if e.Label == lang.L("Increase Font Size") {
			n++
		}
	}
	require.Equal(t, 1, n, "«Шрифт +» в мобильном меню один раз")
	require.Equal(t, lang.L("New Tab"), labels[5])
	require.Equal(t, "Ctrl+Shift+T", entries[indexOfLabel(entries,
		lang.L("New Tab"))].Shortcut)

	// В обычном режиме мобильных пунктов нет.
	mobileMenu = false
	if got := mobileMenuEntries(reg); len(got) != 0 {
		t.Fatalf("в обычном режиме мобильные пункты не нужны: %v", got)
	}
}

// indexOfLabel возвращает индекс пункта с подписью (или -1).
func indexOfLabel(entries []fyneterm.MenuEntry, label string) int {
	for i, e := range entries {
		if e.Label == label {
			return i
		}
	}
	return -1
}

// Test_Menus_OSKKeys - пункты «Увеличить/Уменьшить/Сбросить клавиши»
// есть только при показанной экранной клавиатуре и идут перед пунктом о
// клавиатуре
// (SPEC-MOBILE M5.2).
func Test_Menus_OSKKeys(t *testing.T) {
	oldActive := oskActive
	t.Cleanup(func() { oskActive = oldActive })

	cfg := cterm.DefaultConfig()
	reg := cfg.Actions()
	addTabActions(reg, func() *fyneterm.Tabs { return nil }, cfg.Keybindings)

	hasKeys := func(entries []fyneterm.MenuEntry) bool {
		for i, e := range entries {
			if e.Label == lang.L("Increase Keys") && i+2 < len(entries) &&
				entries[i+1].Label == lang.L("Decrease Keys") &&
				entries[i+2].Label == lang.L("Reset Keys") {
				return true
			}
		}
		return false
	}

	oskActive = false
	if hasKeys(barMenuEntries(reg)) {
		t.Fatal("без клавиатуры пунктов «клавиши +/-» быть не должно")
	}
	oskActive = true
	entries := barMenuEntries(reg)
	require.True(t, hasKeys(entries), "нет пунктов «клавиши +/-»: %v", entries)
	// Пункт о клавиатуре — последний.
	require.Equal(t, lang.L("On-Screen Keyboard"), entries[len(entries)-1].Label)
}

// Test_FyneMenuRestoresFocus - регресс 2026.11.20: PopUpMenu Fyne забирает
// фокус клавиатуры при показе и не возвращает после закрытия. Меню
// приложения обязано вернуть фокус активному терминалу, иначе ввод в
// плитках/вкладках «не работает» после любого меню.
func Test_FyneMenuRestoresFocus(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	win := app.NewWindow("menu-focus")
	t.Cleanup(win.Close)
	term := newTestTileTerminal(t)
	win.SetContent(term)
	win.Resize(fyne.NewSize(400, 200))
	win.Canvas().Focus(term)
	require.True(t, win.Canvas().Focused() == fyne.Focusable(term))

	pm := showFyneMenu(win, []fyneterm.MenuEntry{
		{Label: "Copy", Action: func() {}},
	}, fyne.NewPos(10, 10), func() { win.Canvas().Focus(term) })
	require.NotNil(t, pm)
	require.True(t, win.Canvas().Focused() == fyne.Focusable(pm),
		"меню забирает фокус на время показа")
	pm.Dismiss()
	require.True(t, win.Canvas().Focused() == fyne.Focusable(term),
		"фокус вернулся терминалу")
}

// Test_InlineShortcuts - регресс: подсказки сочетаний клавиш в меню ВИДНЫ.
// Fyne рисует item.Shortcut с непрозрачностью 20% (widget.shortcutColor), и
// на тёмном фоне подсказок почти не было (замечание пользователя
// 2026.11.20). Сочетание встраивается в подпись обычным цветом, а колонка
// выравнивается неразрывными пробелами по самой длинной подписи меню.
func Test_InlineShortcuts(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	entries := []fyneterm.MenuEntry{
		{Label: "Copy", Shortcut: "Ctrl+Shift+C"},
		{Label: "Increase Font Size", Shortcut: "Ctrl+plus"},
		{Label: "Separator"},
		{Separator: true},
		{Label: "Disabled"},
	}
	labels := inlineShortcuts(entries)
	require.Contains(t, labels[0], "Copy")
	require.Contains(t, labels[0], "Ctrl+Shift+C")
	require.Contains(t, labels[1], "Ctrl+plus")
	// Короткая подпись дополнена, длинная - нет: колонки ровные.
	require.Contains(t, labels[0], "\u00a0")
	require.NotContains(t, labels[1], "\u00a0")
	// Без сочетания подпись не меняется; разделитель пуст.
	require.Equal(t, "Disabled", labels[4])
	require.Equal(t, "", labels[3])

	// Штатное меню получает подписи уже с сочетанием.
	m := fyneMenu(entries)
	require.Contains(t, m.Items[0].Label, "Ctrl+Shift+C")
	require.Nil(t, m.Items[0].Shortcut)
}

// Test_OSKKeysLabelsNoPercent - регресс замечания пользователя
// 2026.11.22: подписи «Увеличить/Уменьшить клавиши» НЕ показывают процент
// (он путал: считался от ширины клавиши, а не от экрана). Подписи - чистые,
// независимо от текущего размера клавиш.
func Test_OSKKeysLabelsNoPercent(t *testing.T) {
	p := fyneosk.New(fyneosk.Sink{})
	p.SetKeyScale(1.12)
	t.Cleanup(func() { p.SetKeyScale(0) })

	up, down, reset := oskKeysLabels()
	require.NotContains(t, up, "%")
	require.NotContains(t, down, "%")
	require.Equal(t, lang.L("Increase Keys"), up)
	require.Equal(t, lang.L("Decrease Keys"), down)
	require.Equal(t, lang.L("Reset Keys"), reset)

	p.SetKeyScale(0.6)
	up, down, _ = oskKeysLabels()
	require.NotContains(t, up, "%")
	require.NotContains(t, down, "%")
	require.Equal(t, lang.L("Increase Keys"), up)
}

// EOF: "menu_test.go"
