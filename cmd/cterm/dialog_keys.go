// File: "dialog_keys.go"

//go:build gui

// Клавиатура модальных диалогов (SPEC U13): Esc = «Отмена», Enter = «ОК».
//
// Fyne передаёт клавишу только объекту в фокусе (canvas.OnTypedKey при
// установленном фокусе не вызывается), поэтому элементы диалога создаются
// обёртками с перехватом клавиш (keyedEntry/keyedButton/keyedCheck/
// keyedSelect из settings_keys.go, keyedList/keyedSlider здесь). Диалог
// передаёт всем обёрткам один и тот же обработчик dialogKeys; showAppDialog
// дополнительно ставит страховочный canvas.OnTypedKey на случай снятого
// фокуса.
package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// dialogKeys - действия диалога по горячим клавишам.
type dialogKeys struct {
	cancel func()
	ok     func()
}

// newDialogKeys создаёт обработчик клавиш диалога. cancel вызывается по
// Esc, ok - по Enter (основная кнопка/действие диалога).
func newDialogKeys(cancel, ok func()) *dialogKeys {
	return &dialogKeys{cancel: cancel, ok: ok}
}

// handle обрабатывает Esc/Enter. Возвращает true, если клавиша принадлежит
// диалогу (её не нужно передавать вложенному виджету).
func (k *dialogKeys) handle(ev *fyne.KeyEvent) bool {
	if k == nil || ev == nil {
		return false
	}
	switch ev.Name {
	case fyne.KeyEscape:
		if k.cancel != nil {
			k.cancel()
			return true
		}
	case fyne.KeyReturn, fyne.KeyEnter:
		if k.ok != nil {
			k.ok()
			return true
		}
	}
	return false
}

// keyedList - список с перехватом Esc/Enter диалога.
//
// Как и у keyedEntry, виджет собирается структурой (а не NewList):
// конструктор Fyne уже закрепил бы super за внутренним списком, и
// перехват клавиш в обёртке не сработал бы.
type keyedList struct {
	*widget.List
	hook keyHook
}

// newKeyedList создаёт список с перехватом клавиш диалога.
func newKeyedList(hook keyHook, length func() int,
	createItem func() fyne.CanvasObject,
	updateItem func(widget.ListItemID, fyne.CanvasObject)) *keyedList {

	l := &keyedList{List: &widget.List{
		Length:     length,
		CreateItem: createItem,
		UpdateItem: updateItem,
	}, hook: hook}
	l.ExtendBaseWidget(l)
	return l
}

// TypedKey перехватывает Esc/Enter, остальное отдаёт списку.
func (l *keyedList) TypedKey(ev *fyne.KeyEvent) {
	if l.hook != nil && l.hook(ev) {
		return
	}
	l.List.TypedKey(ev)
}

// keyedSlider - ползунок с перехватом Esc/Enter диалога.
type keyedSlider struct {
	*widget.Slider
	hook keyHook
}

// newKeyedSlider создаёт горизонтальный ползунок с перехватом клавиш.
func newKeyedSlider(hook keyHook, min, max float64) *keyedSlider {
	s := &keyedSlider{Slider: &widget.Slider{
		Min:         min,
		Max:         max,
		Step:        1,
		Orientation: widget.Horizontal,
	}, hook: hook}
	s.ExtendBaseWidget(s)
	return s
}

// TypedKey перехватывает Esc/Enter, остальное отдаёт ползунку
// (стрелки меняют значение).
func (s *keyedSlider) TypedKey(ev *fyne.KeyEvent) {
	if s.hook != nil && s.hook(ev) {
		return
	}
	s.Slider.TypedKey(ev)
}

// EOF: "dialog_keys.go"
