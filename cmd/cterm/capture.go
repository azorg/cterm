// File: "capture.go"

//go:build gui

/*
Запись сочетания клавиш нажатием (SPEC U2 п.7).

Вкладка «Клавиатура» окна настроек даёт на каждое действие кнопку записи:
нажатие комбинации сразу превращается в строку конфигурации (тот же вид,
что и при наборе руками), поэтому пользователю не нужно помнить имена
клавиш. Запись идёт через fyneterm.NewBinding: сочетание проверяется
обратным разбором, «неименуемые» клавиши и сами модификаторы отвергаются.

Отдельно предупреждаем о сочетаниях, которые обычно заняты оконным
менеджером или рабочим окружением (Alt+Tab, Ctrl+Alt+T, Super+...):
если WM их перехватывает, настройка окажется «фантомной» (SPEC C7) -
пользователь должен узнать об этом в момент записи. Это же относится
к Super+стрелкам: они стоят в умолчаниях фокуса, но многие WM/DE
занимают их для тайлинга окон.
*/
package main

import (
	"strings"

	"github.com/azorg/cterm/pkg/fyneterm"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/widget"
)

// systemBindings - сочетания, которые обычно забирает WM/рабочее
// окружение (текст - предупреждение пользователю).
var systemBindings = map[string]string{
	"Alt+Tab":            "window switching is handled by the window manager",
	"Alt+F4":             "closing windows is handled by the window manager",
	"Ctrl+Alt+Delete":    "the desktop environment reserves this combination",
	"Ctrl+Alt+T":         "many desktops open a terminal on this combination",
	"Ctrl+Alt+Left":      "workspace switching is handled by the window manager",
	"Ctrl+Alt+Right":     "workspace switching is handled by the window manager",
	"Ctrl+Alt+Up":        "workspace switching is handled by the window manager",
	"Ctrl+Alt+Down":      "workspace switching is handled by the window manager",
	"Ctrl+Alt+F1":        "virtual terminals are switched by the kernel",
	"Ctrl+Alt+Backspace": "the X server may terminate on this combination",
	"Super":              "the desktop environment uses the Super key",
}

// systemAltFunctions - Alt+F1..F12, которые обычно забирает WM
// (переключение рабочих столов, меню, перемещение окон).
var systemAltFunctions = map[string]bool{
	"Alt+F1": true, "Alt+F2": true, "Alt+F3": true, "Alt+F7": true,
	"Alt+F8": true, "Alt+F9": true, "Alt+F10": true,
}

// systemWarning возвращает предупреждение для сочетания ("" - обычное
// сочетание, конфликтов с системой не ожидается).
func systemWarning(b fyneterm.Binding) string {
	name := b.String()
	if msg, ok := systemBindings[name]; ok {
		return lang.L("Warning: ") + msg + " (" + name + ")"
	}
	if systemAltFunctions[name] {
		return lang.L("Warning: the window manager usually handles ") + name
	}
	if strings.HasPrefix(name, "Super+") {
		return lang.L("Warning: the desktop environment uses the Super key")
	}
	return ""
}

// bindingCapture - поле записи сочетания: ловит клавиши и модификаторы.
//
// Модификаторы Fyne присылает отдельными событиями (KeyDown/KeyUp), а саму
// клавишу - через TypedKey/TypedRune, поэтому состояние Ctrl/Alt/Shift
// виджет хранит сам (так же делает терминал).
type bindingCapture struct {
	widget.BaseWidget

	label    *widget.Label
	mods     fyneterm.Modifiers
	onChange func(fyneterm.Binding)
	// hook - Esc/Enter диалога (SPEC U13): проверяется до записи
	// сочетания, поэтому эти клавиши управляют диалогом, а не становятся
	// привязкой.
	hook keyHook
}

// newBindingCapture создаёт поле записи.
func newBindingCapture(onChange func(fyneterm.Binding)) *bindingCapture {
	c := &bindingCapture{label: widget.NewLabel(lang.L("Press a key combination…")),
		onChange: onChange}
	c.ExtendBaseWidget(c)
	return c
}

// CreateRenderer реализует fyne.Widget: подпись с отступом.
func (c *bindingCapture) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewPadded(c.label))
}

// FocusGained реализует fyne.Focusable (ничего не делает).
func (c *bindingCapture) FocusGained() {}

// FocusLost реализует fyne.Focusable: сбросить зажатые модификаторы,
// иначе после потери фокуса запись продолжится с «залипшим» Ctrl.
func (c *bindingCapture) FocusLost() { c.mods = fyneterm.Modifiers{} }

// KeyDown реализует desktop.Keyable: отслеживание модификаторов.
func (c *bindingCapture) KeyDown(ev *fyne.KeyEvent) {
	switch ev.Name {
	case desktop.KeyControlLeft, desktop.KeyControlRight:
		c.mods.Ctrl = true
	case desktop.KeyAltLeft, desktop.KeyAltRight:
		c.mods.Alt = true
	case desktop.KeyShiftLeft, desktop.KeyShiftRight:
		c.mods.Shift = true
	case desktop.KeySuperLeft, desktop.KeySuperRight:
		c.mods.Super = true
	}
}

// KeyUp реализует desktop.Keyable.
func (c *bindingCapture) KeyUp(ev *fyne.KeyEvent) {
	switch ev.Name {
	case desktop.KeyControlLeft, desktop.KeyControlRight:
		c.mods.Ctrl = false
	case desktop.KeyAltLeft, desktop.KeyAltRight:
		c.mods.Alt = false
	case desktop.KeyShiftLeft, desktop.KeyShiftRight:
		c.mods.Shift = false
	case desktop.KeySuperLeft, desktop.KeySuperRight:
		c.mods.Super = false
	}
}

// TypedKey реализует fyne.Focusable: служебная клавиша завершает запись.
// Сами модификаторы Fyne может прислать и сюда (после KeyDown): их нельзя
// считать готовым сочетанием, иначе нажатие Ctrl+Shift+: сначала даёт
// «Cannot use LeftShift», а запись теряет уже нажатые модификаторы.
func (c *bindingCapture) TypedKey(ev *fyne.KeyEvent) {
	if c.hook != nil && c.hook(ev) {
		return
	}
	switch ev.Name {
	case desktop.KeyControlLeft, desktop.KeyControlRight,
		desktop.KeyAltLeft, desktop.KeyAltRight,
		desktop.KeyShiftLeft, desktop.KeyShiftRight,
		desktop.KeySuperLeft, desktop.KeySuperRight:
		return
	}
	c.capture(ev.Name)
}

// TypedRune реализует fyne.Focusable: печатный символ завершает запись.
func (c *bindingCapture) TypedRune(r rune) {
	if r >= 0x20 && r < 0x7f {
		c.capture(fyne.KeyName(strings.ToUpper(string(r))))
	}
}

// capture собирает сочетание и отдаёт его обработчику.
func (c *bindingCapture) capture(key fyne.KeyName) {
	mods := c.mods
	c.mods = fyneterm.Modifiers{}
	b, err := fyneterm.NewBinding(key, mods)
	if err != nil {
		c.label.SetText(lang.L("Cannot use ") + string(key) + lang.L(" as a shortcut"))
		return
	}
	c.label.SetText(b.String())
	if c.onChange != nil {
		c.onChange(b)
	}
}

// showBindingCapture показывает диалог записи сочетания (SPEC U2 п.7).
//
// apply вызывается по «OK» с записанным сочетанием; nil - диалог не
// создаётся.
func showBindingCapture(win fyne.Window, action string,
	apply func(fyneterm.Binding)) *widget.PopUp {

	if win == nil {
		return nil
	}
	var recorded fyneterm.Binding
	have := false
	warn := widget.NewLabel("")
	warn.Wrapping = fyne.TextWrapWord
	warn.TextStyle = fyne.TextStyle{Italic: true}

	capture := newBindingCapture(func(b fyneterm.Binding) {
		recorded, have = b, true
		if msg := systemWarning(b); msg != "" {
			warn.SetText(msg)
			return
		}
		warn.SetText("")
	})

	var pop *widget.PopUp
	hide := func() {
		if pop != nil {
			pop.Hide()
		}
	}
	okAction := func() {
		if !have {
			return
		}
		hide()
		if apply != nil {
			apply(recorded)
		}
	}
	// Esc = «Отмена», Enter = OK (применить записанное) — SPEC U13.
	keys := newDialogKeys(hide, okAction)
	capture.hook = keys.handle
	okBtn := newKeyedButton(lang.L("OK"), keys.handle, okAction)
	cancelBtn := newKeyedButton(lang.L("Cancel"), keys.handle, hide)
	cancelBtn.Importance = widget.LowImportance

	body := container.NewVBox(
		widget.NewLabel(lang.L("Shortcut for ")+action+":"),
		capture,
		warn,
	)
	// Общий конструктор диалогов (dialog.go, баг 0139).
	if d := showAppDialog(win, dialogOpts{
		Buttons: []fyne.CanvasObject{cancelBtn, okBtn},
		Width:   520,
		Keys:    keys,
	}, body); d != nil {
		pop = d.pop
	}
	if pop == nil {
		return nil
	}
	win.Canvas().Focus(capture)
	return pop
}

// addBinding добавляет сочетание к строке формы привязок, не дублируя его.
func addBinding(current, binding string) string {
	list := strings.Fields(current)
	for _, item := range list {
		if item == binding {
			return current
		}
	}
	list = append(list, binding)
	return strings.Join(list, " ")
}

// EOF: "capture.go"
