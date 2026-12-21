// File: "menu.go"

//go:build gui

/*
Контекстное меню терминала (SPEC U1).

Меню строится из ЕДИНОГО реестра действий (pkg/fyneterm.Registry): те же
действия вызываются горячими клавишами, меню и редактором клавиш, поэтому
пункты не дублируют обработчики. Недоступные по контексту пункты
отключаются (disabled), а не исчезают молча: пользователь видит, что
действие существует.

Открытие: Shift+правая кнопка - ВСЕГДА (перекрытие отчёта мыши, как в
xterm/vte), обычная правая - только когда программа не захватила мышь
(см. fyneterm.Config.ContextMenu и Terminal.wantsContextMenu).

Меню собирается по реестру АКТИВНОЙ вкладки: действия правки (копировать,
вставить) привязаны к конкретному виджету, поэтому чужой реестр копировал
бы из первой вкладки.
*/
package main

import (
	"math"
	"strings"

	"github.com/azorg/cterm"
	"github.com/azorg/cterm/pkg/fyneterm"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// tabTopActions - действия вкладок, которые остаются в верхнем уровне
// меню: за ними открывают меню чаще всего. Остальные (переключение,
// перестановка) - в подменю «Tabs».
var tabTopActions = map[fyneterm.ActionID]bool{
	actionTabNew:   true,
	actionTabClose: true,
}

// menuTopLevel - группы, которые показываются пунктами верхнего уровня
// (SPEC U1): вкладки (частично) и правка - то, за чем открывают меню.
var menuTopLevel = []string{
	fyneterm.CategoryEdit,
}

// menuSubmenus - группы, которые сворачиваются в подменю.
//
// Иначе меню терминала не помещается в окно и требует прокрутки: в нём
// больше 30 пунктов (вкладки, правка, вид, прокрутка, окно, настройки).
var menuSubmenus = []struct {
	category string
	label    func() string
}{
	{fyneterm.CategoryLayout, func() string { return lang.L("Layout") }},
	{fyneterm.CategoryView, func() string { return lang.L("View") }},
	{fyneterm.CategoryScroll, func() string { return lang.L("Scroll") }},
}

// menuSkip сообщает, что действие в меню не показываем.
//
// Переход на вкладку по номеру (Super+1..9) убран из меню: это девять
// пунктов, из-за которых меню не помещалось в окно. Он остаётся
// сочетаниями клавиш и в редакторе клавиш окна настроек.
func menuSkip(a *fyneterm.Action) bool {
	if a == nil {
		return true
	}
	const prefix = "tab-select-"
	id := string(a.ID)
	return len(id) == len(prefix)+1 && id[:len(prefix)] == prefix
}

// buildTerminalMenu собирает меню из реестра действий.
//
// Группы разделяются линиями; пункт отключён, если действие недоступно
// сейчас (Action.Enabled). Подпись дополняется первым сочетанием клавиш,
// чтобы меню и редактор клавиш говорили на одном языке.
func buildTerminalMenu(reg *fyneterm.Registry) []fyneterm.MenuEntry {
	if reg == nil {
		return nil
	}
	var items []fyneterm.MenuEntry
	// Вкладки: «Новая»/«Закрыть» - сразу, остальное - в подменю Tabs.
	var tabTop, tabRest []fyneterm.MenuEntry
	for _, a := range reg.ByCategory(fyneterm.CategoryTab) {
		if menuSkip(a) {
			continue
		}
		item := menuItem(reg, a)
		if tabTopActions[a.ID] {
			tabTop = append(tabTop, item)
			continue
		}
		tabRest = append(tabRest, item)
	}
	items = append(items, tabTop...)
	if len(tabRest) > 0 {
		items = append(items, submenuItem(lang.L("Tabs"), tabRest))
	}
	for _, category := range menuTopLevel {
		list := menuActions(reg, category)
		if len(list) == 0 {
			continue
		}
		if len(items) > 0 {
			items = append(items, fyneterm.MenuEntry{Separator: true})
		}
		items = append(items, list...)
	}
	// Вид и прокрутка - подменю (сокращают высоту меню).
	for _, sub := range menuSubmenus {
		list := menuActions(reg, sub.category)
		if len(list) == 0 {
			continue
		}
		items = append(items, submenuItem(sub.label(), list))
	}
	// Остальное (окно, приложение) - обычными пунктами в конце.
	for _, category := range []string{fyneterm.CategoryWindow,
		fyneterm.CategoryApp} {
		list := menuActions(reg, category)
		if len(list) == 0 {
			continue
		}
		if len(items) > 0 {
			items = append(items, fyneterm.MenuEntry{Separator: true})
		}
		items = append(items, list...)
	}
	return items
}

// menuActions собирает пункты одной категории (без пропущенных действий).
func menuActions(reg *fyneterm.Registry, category string) []fyneterm.MenuEntry {
	var items []fyneterm.MenuEntry
	for _, a := range reg.ByCategory(category) {
		if menuSkip(a) {
			continue
		}
		items = append(items, menuItem(reg, a))
	}
	return items
}

// menuItem создаёт пункт меню для действия (с обработчиком и disabled).
func menuItem(reg *fyneterm.Registry, a *fyneterm.Action) fyneterm.MenuEntry {
	action := a
	item := fyneterm.MenuEntry{
		Action: func() { reg.Invoke(action.ID) },
	}
	item.Label, item.Shortcut = menuLabel(action)
	// Доступность - по РЕЕСТРУ: действие без обработчика (например,
	// «настройки» во вкладке, которой его не дали) не должно выглядеть
	// кликабельным и молча ничего не делать (баг 0056).
	item.Disabled = !reg.Enabled(action.ID)
	return item
}

// submenuItem создаёт пункт-подменю с готовыми пунктами.
func submenuItem(label string, items []fyneterm.MenuEntry) fyneterm.MenuEntry {
	return fyneterm.MenuEntry{Label: label, Children: items}
}

// menuLabel возвращает подпись и первое сочетание клавиш пункта.
//
// Это ДВЕ колонки меню (SPEC U2a): подпись выравнивается по левому краю,
// сочетание - по правому. Раньше они склеивались через "\t", и колонка
// сочетаний «плясала» вместе с длиной подписи.
func menuLabel(a *fyneterm.Action) (label, shortcut string) {
	if a == nil {
		return "", ""
	}
	// Подпись переводится В МОМЕНТ ПОКАЗА (SPEC Q9): в реестре она
	// хранится канонической английской (это ключ перевода), иначе
	// `cterm --help` зависел бы от локали пользователя.
	if len(a.Bindings) == 0 {
		return lang.L(a.Label), ""
	}
	return lang.L(a.Label), a.Bindings[0].String()
}

// buildTabMenu собирает меню заголовка вкладки (SPEC U1 п.5).
//
// Пункты, недоступные по контексту, отключены, а не скрыты: при одной
// вкладке недоступны «Закрыть другие», у крайних - перемещение за край.
func buildTabMenu(tabs *fyneterm.Tabs, w *fyneterm.Terminal,
	win fyne.Window) []fyneterm.MenuEntry {

	if tabs == nil {
		return nil
	}
	count := tabs.Count()
	index := tabs.IndexOf(w)

	item := func(label string, disabled bool, fn func()) fyneterm.MenuEntry {
		return fyneterm.MenuEntry{Label: label, Action: fn, Disabled: disabled}
	}
	newTab := func() { _, _ = tabs.NewTab() }
	rename := func() { showRenameTab(win, tabs, w) }
	duplicate := func() { _, _ = tabs.NewTab() }
	closeTab := func() { _ = tabs.RequestCloseTab(index) }
	closeOthers := func() { _ = tabs.CloseOthers(w) }
	moveLeft := func() { _ = tabs.MoveTab(index, index-1) }
	moveRight := func() { _ = tabs.MoveTab(index, index+1) }

	return []fyneterm.MenuEntry{
		item(lang.L("New Tab"), false, newTab),
		{Separator: true},
		item(lang.L("Rename…"), index < 0, rename),
		item(lang.L("Duplicate"), index < 0, duplicate),
		item(lang.L("Close Tab"), index < 0, closeTab),
		item(lang.L("Close Other Tabs"), index < 0 || count < 2, closeOthers),
		{Separator: true},
		item(lang.L("Move Left"), index <= 0, moveLeft),
		item(lang.L("Move Right"), index < 0 || index >= count-1, moveRight),
	}
}

// showTabMenu показывает меню заголовка вкладки в точке pos (координаты
// канвы окна).
//
// Используется ШТАТНОЕ меню Fyne (widget.PopUpMenu): подменю рисуется в
// том же overlay, поэтому наведение на другой пункт сразу переключает/
// закрывает подменю (как в GTK/xfce4-terminal). Наш MenuView с отдельными
// PopUp-подменю перехватывал мышь overlay'ом - был регресс 2026.11.19.
func showTabMenu(win fyne.Window, tabs *fyneterm.Tabs,
	w *fyneterm.Terminal, pos fyne.Position) *widget.PopUpMenu {

	if win == nil {
		return nil
	}
	return showFyneMenu(win, buildTabMenu(tabs, w, win), pos, func() {
		if aw := tabs.Active(); aw != nil {
			focusTab(win, aw)
		}
	})
}

// showRenameTab показывает диалог переименования вкладки (SPEC U1 п.5).
//
// Свой modal-popup вместо пакета fyne dialog (тот тянет fancyfs): поле
// ввода с текущим заголовком, OK применяет, Cancel/Esc отменяет.
func showRenameTab(win fyne.Window, tabs *fyneterm.Tabs,
	w *fyneterm.Terminal) *widget.PopUp {

	if win == nil || tabs == nil {
		return nil
	}
	entry := newKeyedEntry(nil, false)
	index := tabs.IndexOf(w)
	titles := tabs.Titles()
	if index >= 0 && index < len(titles) {
		entry.SetText(titles[index])
	}

	var pop *widget.PopUp
	hide := func() {
		if pop != nil {
			pop.Hide()
		}
	}
	apply := func() {
		hide()
		if err := tabs.Rename(w, entry.Text); err != nil {
			// Пустой заголовок - не ошибка пользователя на экране:
			// просто не переименовываем (fail-closed).
			return
		}
	}
	// Esc = «Отмена», Enter = OK (применить) — SPEC U13.
	keys := newDialogKeys(hide, apply)
	entry.hook = keys.handle
	okBtn := newKeyedButton("OK", keys.handle, apply)
	cancelBtn := newKeyedButton("Cancel", keys.handle, hide)
	cancelBtn.Importance = widget.LowImportance
	entry.OnSubmitted = func(string) { apply() }

	body := container.NewVBox(entry)
	// Общий конструктор диалогов (dialog.go, баг 0139).
	if d := showAppDialog(win, dialogOpts{
		Title:   "Tab title:",
		Buttons: []fyne.CanvasObject{cancelBtn, okBtn},
		Width:   460,
		Keys:    keys,
	}, body); d != nil {
		pop = d.pop
	}
	if pop == nil {
		return nil
	}
	win.Canvas().Focus(entry)
	return pop
}

// showTerminalMenu показывает контекстное меню в точке pos (координаты
// канвы окна win) штатным меню Fyne (см. showTabMenu).
func showTerminalMenu(win fyne.Window, reg *fyneterm.Registry,
	pos fyne.Position, restore func()) *widget.PopUpMenu {

	if win == nil {
		return nil
	}
	return showFyneMenu(win, buildTerminalMenu(reg), pos, restore)
}

// showTouchToolbar показывает КОМПАКТНУЮ ГОРИЗОНТАЛЬНУЮ панель действий
// выделения (Android-стиль): Копировать / Вставить / Выделить всё /
// Отмена (SPEC-TOUCH T5.1).
//
// Панель — ОБЫЧНЫЙ объект содержимого (плавающий слой overlayHost), а НЕ
// widget.PopUp: PopUp в Fyne — это overlay, который перехватывает ВСЕ
// события, и пока он показан, ручки выделения нельзя тянуть (баг
// 2026.11.25: «не могу двигать маркеры начала и конца выделения»). Вне
// прямоугольника панели события доходят до терминала.
//
// «Вырезать» сознательно отсутствует: вывод программы не редактируется
// (SPEC-TOUCH T5.6).
func showTouchToolbar(host *overlayHost, w *fyneterm.Terminal,
	reg *fyneterm.Registry, anchor fyne.Position,
	cancel func()) *fyne.Container {

	if host == nil || host.win == nil || reg == nil {
		return nil
	}
	dismiss := func() {
		host.HideFloating()
		if cancel != nil {
			cancel()
		}
	}
	bar := buildTouchToolbar(reg, dismiss)
	if bar == nil {
		return nil
	}
	canvasSize := host.win.Canvas().Size()
	var cellH float32
	if w != nil {
		_, h := w.CellSize()
		cellH = float32(h)
	}
	x, y := toolbarPos(canvasSize, anchor, bar.MinSize(), cellH)
	host.ShowFloating(bar, fyne.NewPos(x, y))
	return bar
}

// buildTouchToolbar собирает горизонтальную панель действий выделения
// (SPEC-TOUCH T5.1) по реестру: Копировать / Вставить / Выделить всё /
// Отмена. Каждая кнопка после действия закрывает панель (dismiss).
func buildTouchToolbar(reg *fyneterm.Registry,
	dismiss func()) *fyne.Container {

	entries := touchSelectionEntries(reg, dismiss)
	if len(entries) == 0 {
		return nil
	}
	var objs []fyne.CanvasObject
	for _, e := range entries {
		if e.Separator {
			continue
		}
		item := e
		objs = append(objs, widget.NewButton(item.Label, func() {
			if item.Action != nil {
				item.Action()
			}
			if dismiss != nil {
				dismiss()
			}
		}))
	}
	if len(objs) == 0 {
		return nil
	}
	return container.NewHBox(objs...)
}

// toolbarPos возвращает позицию панели: НАД точкой выделения, а если
// сверху места нет — под строкой, ниже ручек (~2.6 клетки). Панель не
// выходит за окно.
func toolbarPos(size fyne.Size, anchor fyne.Position, bar fyne.Size,
	cellH float32) (x, y float32) {

	if cellH <= 0 {
		cellH = 24
	}
	x = anchor.X
	if x+bar.Width > size.Width {
		x = size.Width - bar.Width
	}
	if x < 0 {
		x = 0
	}
	y = anchor.Y - bar.Height - 6
	if y < 0 {
		y = anchor.Y + 2.6*cellH
	}
	if y+bar.Height > size.Height {
		y = size.Height - bar.Height
	}
	if y < 0 {
		y = 0
	}
	return x, y
}

// touchSelectionEntries собирает пункты панели выделения пальцем
// (SPEC-TOUCH T5.1): Копировать / Вставить / Выделить всё / Отмена.
func touchSelectionEntries(reg *fyneterm.Registry,
	cancel func()) []fyneterm.MenuEntry {

	if reg == nil {
		return nil
	}
	var entries []fyneterm.MenuEntry
	for _, id := range []fyneterm.ActionID{
		fyneterm.ActionCopy, fyneterm.ActionPaste,
		fyneterm.ActionSelectAll} {
		a := reg.Get(id)
		if a == nil {
			continue
		}
		entries = append(entries, menuItem(reg, a))
	}
	if cancel != nil {
		entries = append(entries, fyneterm.MenuEntry{Separator: true},
			fyneterm.MenuEntry{Label: lang.L("Cancel"), Action: cancel})
	}
	return entries
}

// showPaneMenu показывает меню АКТИВНОЙ ПЛИТКИ (клик по ручке): действия
// берутся из реестра вкладки (закрыть/зум/сплит), без дублирования
// обработчиков (SPEC U4/L5).
func showPaneMenu(win fyne.Window, tiles *fyneterm.Tiles,
	w *fyneterm.Terminal, pos fyne.Position) *widget.PopUpMenu {

	if win == nil || w == nil {
		return nil
	}
	entries := paneMenuEntries(tiles, w.Actions())
	return showFyneMenu(win, entries, pos, func() {
		if tiles != nil {
			if aw := tiles.Active(); aw != nil {
				focusTab(win, aw)
			}
		}
	})
}

// mobileMenu — приложение в МОБИЛЬНОМ режиме (SPEC-MOBILE M4): меню «⋮»
// начинается с мобильных пунктов (настройки, помощь, шрифт ±, поворот),
// чтобы до них можно было добраться ОДНИМ тапом с планшета.
// Значение ставит runGUI по cfg.Mobile; в обычном режиме пунктов нет.
var mobileMenu bool

// oskActive — экранная клавиатура показана: пункты «Увеличить/Уменьшить
// клавиши» есть только тогда (SPEC-MOBILE M5.2). Ставит runGUI.
var oskActive bool

// oskKeysLabels возвращает подписи пунктов высоты клавиш (SPEC-MOBILE
// M5.2/R46). Процент высоты НЕ показываем (замечание пользователя
// 2026.11.22): «Увеличить клавиши (85%)» путает - процент считается от
// ширины клавиши, а не от экрана, и ничего не говорит пальцу; видно и так,
// что клавиши стали выше или ниже.
func oskKeysLabels() (up, down, reset string) {
	return lang.L("Increase Keys"), lang.L("Decrease Keys"),
		lang.L("Reset Keys")
}

// menuAddLabeled добавляет пункт с ЯВНОЙ подписью (переводимой литералом,
// чтобы строка была видна проверке переводов): действие берётся из
// реестра, подпись/подсказка - как у него.
func menuAddLabeled(entries []fyneterm.MenuEntry, reg *fyneterm.Registry,
	id fyneterm.ActionID, label string) []fyneterm.MenuEntry {

	a := reg.Get(id)
	if a == nil {
		return entries
	}
	shortcut := ""
	if len(a.Bindings) > 0 {
		shortcut = a.Bindings[0].String()
	}
	return append(entries, fyneterm.MenuEntry{
		Label:    label,
		Shortcut: shortcut,
		Disabled: !reg.Enabled(id),
		Action:   func() { reg.Invoke(id) },
	})
}

// mobileMenuEntries возвращает мобильные пункты меню (SPEC-MOBILE M4.1):
// «Настройки», «Помощь», «Шрифт +», «Шрифт −», «Повернуть экран» —
// первыми в «⋮», чтобы до них был ОДИН тап с планшета. Пусто в обычном
// режиме.
//
// Подсказки сочетаний ПОКАЗЫВАЕМ и в мобильном режиме: паритет с
// десктопным меню (замечание пользователя 2026.11.22 — «в мобильном
// режиме убраны сочетания горячих клавиш. Зачем?!»); к планшету может быть
// подключена физическая клавиатура. Шрифт ± — те же действия, что
// Ctrl+plus/minus (M4.4: глобальный кегль всех листов).
func mobileMenuEntries(reg *fyneterm.Registry) []fyneterm.MenuEntry {
	if !mobileMenu || reg == nil {
		return nil
	}
	entries := make([]fyneterm.MenuEntry, 0, 8)
	shortcutOf := func(id fyneterm.ActionID) string {
		if a := reg.Get(id); a != nil && len(a.Bindings) > 0 {
			return a.Bindings[0].String()
		}
		return ""
	}
	add := func(id fyneterm.ActionID) {
		a := reg.Get(id)
		if a == nil {
			return
		}
		entries = append(entries, fyneterm.MenuEntry{
			Label:    lang.L(a.Label),
			Shortcut: shortcutOf(id),
			Disabled: !reg.Enabled(id),
			Action:   func() { reg.Invoke(id) },
		})
	}
	add(cterm.ActionSettings)
	add(cterm.ActionHelp)
	add(fyneterm.ActionZoomIn)
	add(fyneterm.ActionZoomOut)
	entries = append(entries, fyneterm.MenuEntry{Separator: true})
	add(cterm.ActionMobileRotate)
	entries = append(entries, fyneterm.MenuEntry{Separator: true})
	return entries
}

// barMenuEntries собирает меню вкладок: «⋯» на панели вкладок (или
// плавающая кнопка, когда панель скрыта — одна вкладка).
//
// Состав и порядок (SPEC U3, замечание пользователя 2026.11.21):
//
//	Открыть новую вкладку, Закрыть вкладку, Экранная клавиатура.
//
// У каждого пункта — подсказка ДЕЙСТВУЮЩЕГО сочетания клавиш.
func barMenuEntries(reg *fyneterm.Registry) []fyneterm.MenuEntry {
	if reg == nil {
		return nil
	}
	entries := mobileMenuEntries(reg)
	shortcutOf := func(id fyneterm.ActionID) string {
		if a := reg.Get(id); a != nil && len(a.Bindings) > 0 {
			return a.Bindings[0].String()
		}
		return ""
	}
	addAction := func(id fyneterm.ActionID) {
		a := reg.Get(id)
		if a == nil {
			return
		}
		entries = append(entries, fyneterm.MenuEntry{
			Label:    lang.L(a.Label),
			Shortcut: shortcutOf(id),
			Disabled: !reg.Enabled(id),
			Action:   func() { reg.Invoke(id) },
		})
	}
	addAction(actionTabNew)
	addAction(actionTabClose)
	entries = append(entries, fyneterm.MenuEntry{Separator: true})
	// Переключение режима (Ctrl+Shift+\): подпись показывает ЦЕЛЬ.
	if a := reg.Get(cterm.ActionLayoutTile); a != nil {
		entries = append(entries, fyneterm.MenuEntry{
			Label:    lang.L("Tiles"),
			Shortcut: shortcutOf(cterm.ActionLayoutTile),
			Action:   func() { reg.Invoke(cterm.ActionLayoutTile) },
		})
	}
	// Шрифт: те же действия, что Ctrl+plus/Ctrl+minus (глобальный размер).
	// В мобильном режиме они уже стоят в НАЧАЛЕ меню (M4.1/M4.4) —
	// повторять их ниже нельзя.
	if !mobileMenu {
		addAction(fyneterm.ActionZoomIn)
		addAction(fyneterm.ActionZoomOut)
	}
	// Высота клавиш OSK — только при показанной клавиатуре.
	if oskActive {
		up, down, reset := oskKeysLabels()
		entries = menuAddLabeled(entries, reg, cterm.ActionOSKKeysUp, up)
		entries = menuAddLabeled(entries, reg, cterm.ActionOSKKeysDown, down)
		entries = menuAddLabeled(entries, reg, cterm.ActionOSKKeysReset, reset)
	}
	entries = append(entries, fyneterm.MenuEntry{Separator: true})
	addAction(cterm.ActionToggleOSK)
	return entries
}

// showBarMenu показывает меню вкладок в точке pos (абсолютные координаты).
func showBarMenu(win fyne.Window, tabs *fyneterm.Tabs,
	w *fyneterm.Terminal, pos fyne.Position) *widget.PopUpMenu {

	if win == nil {
		return nil
	}
	var reg *fyneterm.Registry
	if w != nil {
		reg = w.Actions()
	}
	return showFyneMenu(win, barMenuEntries(reg), pos, func() {
		if tabs != nil {
			if aw := tabs.Active(); aw != nil {
				focusTab(win, aw)
			}
		}
	})
}

// paneMenuEntries собирает меню ПЛИТКИ (ручка активной плитки). Состав и
// порядок (SPEC U4/L5, замечание пользователя 2026.11.21):
//
//	Закрыть плитку, Увеличить плитку, Разбить вправо, Разбить вниз,
//	Экранная клавиатура.
//
// Подсказки — действующие сочетания; при развёрнутой плите «Увеличить
// плитку» заменяется на «Уменьшить плитку» (SPEC U4/L6).
func paneMenuEntries(tiles *fyneterm.Tiles,
	reg *fyneterm.Registry) []fyneterm.MenuEntry {

	if reg == nil {
		return nil
	}
	entries := mobileMenuEntries(reg)
	shortcutOf := func(id fyneterm.ActionID) string {
		if a := reg.Get(id); a != nil && len(a.Bindings) > 0 {
			return a.Bindings[0].String()
		}
		return ""
	}
	addAction := func(id fyneterm.ActionID) {
		a := reg.Get(id)
		if a == nil {
			return
		}
		entries = append(entries, fyneterm.MenuEntry{
			Label:    lang.L(a.Label),
			Shortcut: shortcutOf(id),
			Disabled: !reg.Enabled(id),
			Action:   func() { reg.Invoke(id) },
		})
	}
	// Закрыть плитку: Ctrl+Shift+W в плитках уже закрывает плитку; здесь
	// тот же обработчик реестра с понятной подписью.
	entries = append(entries, fyneterm.MenuEntry{
		Label:    lang.L("Close Pane"),
		Shortcut: shortcutOf(actionTabClose),
		Disabled: !reg.Enabled(actionTabClose),
		Action:   func() { reg.Invoke(actionTabClose) },
	})
	entries = append(entries, fyneterm.MenuEntry{Separator: true})
	if tiles != nil && tiles.Zoomed() != "" {
		if a := reg.Get(cterm.ActionLayoutZoom); a != nil {
			entries = append(entries, fyneterm.MenuEntry{
				Label:    lang.L("Restore Panes"),
				Shortcut: shortcutOf(cterm.ActionLayoutZoom),
				Action:   func() { reg.Invoke(cterm.ActionLayoutZoom) },
			})
		}
	} else {
		addAction(cterm.ActionLayoutZoom)
	}
	addAction(cterm.ActionLayoutSplitH)
	addAction(cterm.ActionLayoutSplitV)
	// Следующая раскладка (Ctrl+Shift+L): пункт нужен для мобильной версии
	// (одно касание) и как самодокументация сочетания (запрос 2026.11.21).
	addAction(cterm.ActionLayoutCycle)
	entries = append(entries, fyneterm.MenuEntry{Separator: true})
	// Переключение режима (Ctrl+Shift+\\): подпись показывает ЦЕЛЬ.
	if a := reg.Get(cterm.ActionLayoutTile); a != nil {
		entries = append(entries, fyneterm.MenuEntry{
			Label:    lang.L("Tabs"),
			Shortcut: shortcutOf(cterm.ActionLayoutTile),
			Action:   func() { reg.Invoke(cterm.ActionLayoutTile) },
		})
	}
	// Шрифт: те же действия, что Ctrl+plus/Ctrl+minus (глобальный размер);
	// в мобильном режиме они уже в начале меню (M4.1/M4.4).
	if !mobileMenu {
		addAction(fyneterm.ActionZoomIn)
		addAction(fyneterm.ActionZoomOut)
	}
	// Высота клавиш OSK — только при показанной клавиатуре.
	if oskActive {
		up, down, reset := oskKeysLabels()
		entries = menuAddLabeled(entries, reg, cterm.ActionOSKKeysUp, up)
		entries = menuAddLabeled(entries, reg, cterm.ActionOSKKeysDown, down)
		entries = menuAddLabeled(entries, reg, cterm.ActionOSKKeysReset, reset)
	}
	entries = append(entries, fyneterm.MenuEntry{Separator: true})
	// Экранная клавиатура — во всех режимах и всегда доступна
	// (SPEC-MOBILE M10/Д-M11).
	addAction(cterm.ActionToggleOSK)
	return entries
}

// showFyneMenu показывает меню Fyne в точке pos канвы win.
//
// ВАЖНО: widget.PopUpMenu.Show забирает фокус клавиатуры себе
// (canvas.Focus(p)) и после закрытия его НЕ возвращает - терминал
// перестаёт принимать ввод (регресс 2026.11.20). Поэтому OnDismiss
// возвращает фокус активному терминалу (restore) или прежнему владельцу.
func showFyneMenu(win fyne.Window, entries []fyneterm.MenuEntry,
	pos fyne.Position, restore func()) *widget.PopUpMenu {

	if win == nil || win.Canvas() == nil {
		return nil
	}
	c := win.Canvas()
	prev := c.Focused()
	pm := widget.NewPopUpMenu(fyneMenu(entries), c)
	if pm == nil {
		return nil
	}
	pm.OnDismiss = func() {
		pm.Hide()
		if restore != nil {
			restore()
			return
		}
		if prev != nil {
			c.Focus(prev)
		}
	}
	pm.ShowAtPosition(pos)
	return pm
}

// inlineShortcutGap - промежуток между подписью и сочетанием клавиш.
const inlineShortcutGap = "  "

// inlineShortcuts возвращает подписи пунктов меню с сочетаниями клавиш,
// выровненными в ПРАВУЮ колонку В САМОМ ТЕКСТЕ подписи.
//
// Fyne рисует MenuItem.Shortcut с непрозрачностью 20% (widget.
// shortcutColor: alpha = 0.198 * alpha(foreground)), и подсказки
// сочетаний почти не видны на тёмном фоне (замечание пользователя
// 2026.11.20). Своя колонка в подписи идёт обычным цветом текста;
// выравнивание - неразрывными пробелами по самой длинной подписи МЕНЮ,
// поэтому колонки остаются ровными (SPEC U2a).
func inlineShortcuts(entries []fyneterm.MenuEntry) []string {
	labels := make([]string, len(entries))
	var width float32
	for _, e := range entries {
		if e.Separator {
			continue
		}
		if w := menuTextWidth(e.Label); w > width {
			width = w
		}
	}
	nbsp := menuTextWidth("\u00a0")
	for i, e := range entries {
		if e.Separator {
			continue
		}
		label := e.Label
		if e.Shortcut == "" {
			labels[i] = label
			continue
		}
		if nbsp > 0 && width > 0 {
			pad := int(math.Round(float64((width - menuTextWidth(label)) / nbsp)))
			if pad > 0 {
				label += strings.Repeat("\u00a0", pad)
			}
		}
		labels[i] = label + inlineShortcutGap + e.Shortcut
	}
	return labels
}

// menuTextWidth измеряет ширину текста в шрифте меню (0 - нет приложения,
// например в консольной проверке).
func menuTextWidth(text string) float32 {
	app := fyne.CurrentApp()
	if app == nil || app.Driver() == nil {
		return 0
	}
	size := fyne.CurrentApp().Settings().Theme().Size(theme.SizeNameText)
	ts, _ := app.Driver().RenderedTextSize(text, size, fyne.TextStyle{}, nil)
	return ts.Width
}

// fyneMenu переводит пункты приложения в штатное меню Fyne.
//
// Сочетания клавиш встраиваются в подпись (inlineShortcuts): колонка
// item.Shortcut у Fyne нечитаемо бледная (см. inlineShortcuts).
func fyneMenu(entries []fyneterm.MenuEntry) *fyne.Menu {
	labels := inlineShortcuts(entries)
	items := make([]*fyne.MenuItem, 0, len(entries))
	for i, e := range entries {
		if e.Separator {
			items = append(items, fyne.NewMenuItemSeparator())
			continue
		}
		item := fyne.NewMenuItem(labels[i], e.Action)
		item.Disabled = e.Disabled
		if len(e.Children) > 0 {
			// У пункта с подменю действия нет: Fyne открывает ChildMenu.
			item.Action = nil
			item.ChildMenu = fyneMenu(e.Children)
		}
		items = append(items, item)
	}
	return fyne.NewMenu("", items...)
}

// EOF: "menu.go"
