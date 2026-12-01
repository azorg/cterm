// File: "osk_form.go"

//go:build gui

/*
Маршрутизация экранной клавиатуры в поля ввода Fyne (баг 0101/E-0023).

Fyne (glfw, window.mouseClicked) при клике по объекту, который не реализует
fyne.Focusable, вызывает Canvas().Unfocus(), если сфокусированный виджет не
находится под точкой клика. Клавиши экранной клавиатуры нефокусируемы, а
клик всегда вне поля ввода, поэтому ЛЮБОЙ тап по клавише сбрасывал фокус:
символы ещё попадали в поле (приложение возвращало фокус вручную), но
Tab/стрелки/Backspace и переход между полями не работали.

Маршрутизатор запоминает последний сфокусированный виджет формы, возвращает
ему фокус после тапа и обрабатывает спецклавиши:
  - Tab / Shift+Tab - Canvas().FocusNext()/FocusPrevious() (переход между
    полями, как с физической клавиатуры);
  - остальные спецклавиши - в поле (TypedKey): стрелки, Home/End,
    PgUp/PgDn, Backspace, Enter.

Когда встроенные настройки закрыты, маршрутизатор не вмешивается.
*/
package main

import (
	"github.com/azorg/cterm/pkg/fyneterm"

	"fyne.io/fyne/v2"
)

// oskFormRouter направляет ввод экранной клавиатуры в поля формы.
type oskFormRouter struct {
	// win - главное окно; term - терминал (фокус по умолчанию).
	win  fyne.Window
	term *fyneterm.Terminal
	// settingsShown сообщает, открыты ли встроенные настройки.
	settingsShown func() bool
	// last - последний сфокусированный виджет формы.
	last fyne.Focusable
}

// target возвращает виджет формы, которому нужно отдать ввод, или nil
// (тогда ввод идёт в терминал).
func (r *oskFormRouter) target() fyne.Focusable {
	if r == nil || r.win == nil || r.win.Canvas() == nil ||
		r.settingsShown == nil || !r.settingsShown() {
		r.last = nil
		return nil
	}
	f := r.win.Canvas().Focused()
	if f == nil || f == fyne.Focusable(r.term) {
		return r.last
	}
	r.last = f
	return f
}

// rune отправляет символ в поле формы (true) или отдаёт терминалу (false).
func (r *oskFormRouter) rune(ch rune) bool {
	f := r.target()
	if f == nil {
		return false
	}
	if tr, ok := f.(interface{ TypedRune(rune) }); ok {
		tr.TypedRune(ch)
	}
	r.restore(f)
	return true
}

// restore возвращает фокус виджету: тап по клавиатуре его снимает.
func (r *oskFormRouter) restore(f fyne.Focusable) {
	if r == nil || r.win == nil || r.win.Canvas() == nil || f == nil {
		return
	}
	if r.win.Canvas().Focused() != f {
		r.win.Canvas().Focus(f)
	}
}

// special обрабатывает спецклавишу экранной клавиатуры: Tab/Shift+Tab
// переводят фокус, остальные идут в поле. true - клавиша обработана
// приложением (в PTY её не отправляем).
func (r *oskFormRouter) special(name fyne.KeyName, mods fyne.KeyModifier) bool {
	f := r.target()
	if f == nil {
		return false
	}
	switch name {
	case fyne.KeyTab:
		// Сначала вернуть фокус полю (тап по клавиатуре его снял): иначе
		// FocusNext начнёт обход с НАЧАЛА дерева (терминал), а не с поля.
		r.restore(f)
		if mods&fyne.KeyModifierShift != 0 {
			r.win.Canvas().FocusPrevious()
		} else {
			r.win.Canvas().FocusNext()
		}
		// Запоминаем НОВОЕ поле: следующий тап по клавиатуре снова снимет
		// фокус, и без этого ввод вернулся бы в прежнее поле.
		if nf := r.win.Canvas().Focused(); nf != nil &&
			nf != fyne.Focusable(r.term) {
			r.last = nf
		}
		return true
	}
	if tk, ok := f.(interface{ TypedKey(*fyne.KeyEvent) }); ok {
		tk.TypedKey(&fyne.KeyEvent{Name: name})
	}
	r.restore(f)
	return true
}

// EOF: "osk_form.go"
