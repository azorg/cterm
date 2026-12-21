// File: "tabs.go"

//go:build gui

/*
Подключение контейнера вкладок (pkg/fyneterm.Tabs) к приложению (SPEC U3).

Здесь: действия вкладок для реестра (новая, закрыть, следующая/предыдущая
по кругу, последняя, по номеру) и политика «закрыли последнюю вкладку -
закрывается окно». Первая вкладка создаётся приложением (окно получает
размер до старта процесса, баг 0001) и передаётся в контейнер через
AttachTab; остальные - через NewTab с фабрикой из main.
*/
package main

import (
	"github.com/azorg/cterm"
	"github.com/azorg/cterm/pkg/fynelayout"
	"github.com/azorg/cterm/pkg/fyneterm"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/widget"
)

// Идентификаторы действий вкладок (общие с ctty).
const (
	actionTabNew   = fynelayout.ActionTabNew
	actionTabClose = fynelayout.ActionTabClose
	actionTabNext  = fynelayout.ActionTabNext
	actionTabPrev  = fynelayout.ActionTabPrev
	actionTabLast  = fynelayout.ActionTabLast

	actionTabMoveLeft  = fynelayout.ActionTabMoveLeft
	actionTabMoveRight = fynelayout.ActionTabMoveRight
	actionTabMoveFirst = fynelayout.ActionTabMoveFirst
	actionTabMoveLast  = fynelayout.ActionTabMoveLast
)

// tabMoveToPrefix - префикс действий «переместить вкладку на позицию N».
const tabMoveToPrefix = fynelayout.TabMoveToPrefix

// tabAction - действие вкладки с обработчиком.
type tabAction struct {
	id       fyneterm.ActionID
	label    string
	defaults []string
	handler  func(tabs *fyneterm.Tabs)
}

// tabActions возвращает действия вкладок с обработчиками (SPEC U3).
//
// Подписи и умолчания берутся из cterm.TabActions - там они объявлены
// один раз (их же печатает --help), а здесь к ним добавляются обработчики:
// действиям вкладок нужен контейнер.
func tabActions(kb cterm.KeybindingsConfig) []tabAction {
	list := cterm.TabActions(kb)
	out := make([]tabAction, 0, len(list))
	for _, a := range list {
		out = append(out, tabAction{
			id:       fyneterm.ActionID(a.ID),
			label:    a.Label,
			defaults: a.Defaults,
			handler:  tabHandler(a.ID),
		})
	}
	return out
}

// tabHandler возвращает обработчик действия вкладки по идентификатору.
func tabHandler(id string) func(tabs *fyneterm.Tabs) {
	return fynelayout.TabHandler(fyneterm.ActionID(id))
}

// tabBarPosition переводит положение панели вкладок из конфигурации
// (tabs.position) в значение виджета (SPEC U3 п.2).
func tabBarPosition(pos string) fyneterm.TabBarPosition {
	if pos == cterm.TabsBottom {
		return fyneterm.TabBarBottom
	}
	return fyneterm.TabBarTop
}

// tabLabelSize переводит размер шрифта терминала в ПУНКТАХ в кегль
// подписи на кнопке вкладки в единицах Fyne (px).
//
// Глифы терминала растрируются с FontDPI = 96 (pkg/fyneterm/fonts.go),
// то есть em в px = pt*96/72, а размер текста Fyne задаётся сразу в px.
// Без пересчёта подписи вкладок выходили мельче вывода терминала
// (требование пользователя 2026.11.22, баг 0122).
//
// pт <= 0 - кегль не задан (0: tabBarTheme берёт размер из темы).
func tabLabelSize(pt float64) float32 {
	if pt <= 0 {
		return 0
	}
	return float32(pt * fyneterm.FontDPI / 72)
}

// showCloseTabConfirm показывает модальное подтверждение закрытия вкладки,
// в которой ещё работает процесс (SPEC U3 п.4).
//
// Используется свой modal-popup, а не пакет fyne.io/fyne/v2/dialog: тот
// тянет зависимость github.com/FyshOS/fancyfs (диалоги файлов), которая
// терминалу не нужна. Клавиатура (SPEC U13): Esc - «Отмена», Enter - OK
// («Закрыть вкладку»); начальный фокус остаётся на «Cancel».
func showCloseTabConfirm(win fyne.Window, onClose func()) *widget.PopUp {
	var pop *widget.PopUp
	hide := func() {
		if pop != nil {
			pop.Hide()
		}
	}
	closeAction := func() {
		hide()
		if onClose != nil {
			onClose()
		}
	}
	keys := newDialogKeys(hide, closeAction)
	closeBtn := newKeyedButton(lang.L("Close Tab"), keys.handle, closeAction)
	cancelBtn := newKeyedButton(lang.L("Cancel"), keys.handle, hide)
	cancelBtn.Importance = widget.LowImportance

	body := container.NewVBox(
		widget.NewLabel(lang.L("A process is still running in this tab.")),
		widget.NewLabel(lang.L("Closing the tab terminates it.")),
	)
	// Общий конструктор диалогов (dialog.go, баг 0139).
	if d := showAppDialog(win, dialogOpts{
		Buttons: []fyne.CanvasObject{cancelBtn, closeBtn},
		Width:   460,
		Keys:    keys,
	}, body); d != nil {
		pop = d.pop
	}
	if pop == nil {
		return nil
	}
	win.Canvas().Focus(cancelBtn)
	return pop
}

// moveActiveTo перемещает активную вкладку на позицию index (0-based).
func moveActiveTo(tabs *fyneterm.Tabs, index int) {
	fynelayout.MoveActiveTo(tabs, index)
}

// moveActiveTab сдвигает активную вкладку на delta позиций (SPEC U3 п.6).
func moveActiveTab(tabs *fyneterm.Tabs, delta int) {
	fynelayout.MoveActiveTab(tabs, delta)
}

// addTabActions добавляет действия вкладок в реестр виджета.
//
// Одна и та же логика для всех вкладок: действия работают с контейнером,
// а не с конкретным виджетом.
func addTabActions(reg *fyneterm.Registry, getTabs func() *fyneterm.Tabs,
	kb cterm.KeybindingsConfig) {

	for _, a := range tabActions(kb) {
		id, handler := a.id, a.handler
		bindings, err := fyneterm.ParseBindings(a.defaults)
		if err != nil {
			bindings = nil
		}
		reg.Add(&fyneterm.Action{
			ID:       id,
			Label:    a.label,
			Category: fyneterm.CategoryTab,
			Defaults: bindings,
			Bindings: bindings,
			Handler: func() {
				// Контейнер создаётся после первого виджета, поэтому
				// берём его на момент вызова.
				if tabs := getTabs(); tabs != nil {
					handler(tabs)
				}
			},
			Enabled: func() bool { return tabActionEnabled(getTabs(), id) },
		})
	}
}

// tabActionEnabled сообщает, доступно ли действие вкладки сейчас.
func tabActionEnabled(tabs *fyneterm.Tabs, id fyneterm.ActionID) bool {
	return fynelayout.TabEnabled(tabs, id)
}

// EOF: "tabs.go"
