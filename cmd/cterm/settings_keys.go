// File: "settings_keys.go"

//go:build gui

/*
Клавиатура окна настроек (SPEC U2): Esc - «Отмена», Enter - «ОК».

Fyne передаёт клавишу ТОЛЬКО объекту в фокусе (canvas.OnTypedKey при
наличии фокуса не вызывается), поэтому перехват сделан обёртками над
элементами формы: обёртка - объект дерева канвы (она и получает фокус), а
непонятную ей клавишу передаёт вложенному виджету. Так Esc/Enter работают
из любого поля, списка и флажка, не мешая штатной навигации
TAB/Shift+TAB (её по-прежнему делает Fyne через fyne.Focusable).

Enter не перехватывается у списков и кнопок: у списка Enter открывает
вариант, у кнопки - нажимает её (так пользователь может клавиатурой уйти,
например, на «Отмена» и нажать Enter). Esc не перехватывается, пока над
окном открыт диалог (запись сочетания, выбор файла/цвета) или раскрыт
список: его клавиши принадлежат диалогу, а «Отмена» закрыла бы окно
настроек вместе с несохранёнными правками.
*/
package main

import (
	"github.com/azorg/cterm"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

// keyHook обрабатывает клавишу ДО вложенного виджета: true - клавиша
// обработана окном (Esc/Enter, переключение вкладок), false - передать
// элементу формы.
type keyHook func(ev *fyne.KeyEvent) bool

// scHook обрабатывает СОЧЕТАНИЕ (Ctrl+PageDown и т.п.) до вложенного
// виджета: Fyne отдаёт такие события фокусу, поэтому переключение вкладок
// окна настроек работает и из поля ввода (SPEC U2).
type scHook func(s fyne.Shortcut) bool

// keyedEntry - поле ввода, перехватывающее Esc/Enter окна настроек.
type keyedEntry struct {
	*widget.Entry
	hook keyHook
	sc   scHook
}

// newKeyedEntry создаёт поле ввода с перехватом клавиш окна.
//
// Поле собирается СТРУКТУРОЙ, а не widget.NewEntry: конструктор Fyne уже
// вызывает ExtendBaseWidget(entry), и повторный ExtendBaseWidget(обёртка)
// ничего не делает (super() != nil). Тогда фокус и клавиши достались бы
// внутреннему полю, а перехват Esc/Enter в обёртке не срабатывал (регресс
// 2026.11.20: «Esc и Enter в настройках не имеют эффекта»).
func newKeyedEntry(hook keyHook, multiLine bool) *keyedEntry {
	return newKeyedEntrySC(hook, nil, multiLine)
}

// newKeyedEntrySC создаёт поле ввода с обработчиками клавиш и сочетаний.
func newKeyedEntrySC(hook keyHook, sc scHook, multiLine bool) *keyedEntry {
	e := &keyedEntry{Entry: &widget.Entry{
		MultiLine: multiLine,
		Wrapping:  fyne.TextWrap(fyne.TextTruncateClip),
	}, hook: hook, sc: sc}
	e.ExtendBaseWidget(e) // super = обёртка: фокус и клавиши приходят ей
	return e
}

// TypedShortcut перехватывает сочетания окна (переключение вкладок) и
// передаёт остальные полю ввода (копировать/вставить и т.п.).
func (e *keyedEntry) TypedShortcut(s fyne.Shortcut) {
	if e.sc != nil && e.sc(s) {
		return
	}
	e.Entry.TypedShortcut(s)
}

// TypedKey перехватывает Esc/Enter, остальное отдаёт полю ввода.
func (e *keyedEntry) TypedKey(ev *fyne.KeyEvent) {
	if e.hook != nil && e.hook(ev) {
		return
	}
	e.Entry.TypedKey(ev)
}

// keyedCheck - флажок с перехватом Esc/Enter окна настроек.
type keyedCheck struct {
	*widget.Check
	hook keyHook
	sc   scHook
}

// newKeyedCheck создаёт флажок с перехватом клавиш окна.
//
// Как и у поля ввода, виджет собирается структурой: конструктор Fyne уже
// закрепил super за внутренним флажком (см. newKeyedEntry).
func newKeyedCheck(label string, hook keyHook,
	changed func(bool)) *keyedCheck {

	c := &keyedCheck{Check: &widget.Check{Text: label, OnChanged: changed},
		hook: hook}
	c.ExtendBaseWidget(c)
	return c
}

// TypedShortcut перехватывает сочетания окна настроек.
func (c *keyedCheck) TypedShortcut(s fyne.Shortcut) {
	if c.sc != nil && c.sc(s) {
		return
	}
	// Check не реализует fyne.Shortcutable: необработанные сочетания
	// просто игнорируются (как и в исходном виджете).
}

// TypedKey перехватывает Esc/Enter, остальное отдаёт флажку.
func (c *keyedCheck) TypedKey(ev *fyne.KeyEvent) {
	if c.hook != nil && c.hook(ev) {
		return
	}
	c.Check.TypedKey(ev)
}

// keyedSelect - выпадающий список с перехватом Esc окна настроек.
type keyedSelect struct {
	*widget.Select
	hook keyHook
	sc   scHook
}

// newKeyedSelect оборачивает готовый список (поля Options/PlaceHolder/
// OnChanged заполняет вызывающий: свой список нужен из-за заглушки
// перевода, баг 0031).
func newKeyedSelect(sel *widget.Select, hook keyHook) *keyedSelect {
	s := &keyedSelect{Select: sel, hook: hook}
	s.ExtendBaseWidget(s)
	return s
}

// TypedShortcut перехватывает сочетания окна настроек.
func (s *keyedSelect) TypedShortcut(sc fyne.Shortcut) {
	if s.sc != nil && s.sc(sc) {
		return
	}
	// Select не реализует fyne.Shortcutable.
}

// TypedKey перехватывает Esc/Enter окна настроек (Enter = «ОК»; раскрытый
// список перехватывает клавиши сам - см. overlayOpen), остальное отдаёт
// списку.
func (s *keyedSelect) TypedKey(ev *fyne.KeyEvent) {
	if s.hook != nil && s.hook(ev) {
		return
	}
	s.Select.TypedKey(ev)
}

// keyedButton - кнопка с перехватом Esc окна настроек.
type keyedButton struct {
	*widget.Button
	hook keyHook
	sc   scHook
}

// newKeyedButton создаёт кнопку с перехватом Esc.
func newKeyedButton(label string, hook keyHook, tapped func()) *keyedButton {
	b := &keyedButton{Button: &widget.Button{Text: label, OnTapped: tapped},
		hook: hook}
	b.ExtendBaseWidget(b)
	return b
}

// newKeyedButtonWithIcon создаёт кнопку с иконкой и перехватом Esc.
func newKeyedButtonWithIcon(label string, icon fyne.Resource, hook keyHook,
	tapped func()) *keyedButton {

	b := &keyedButton{Button: &widget.Button{Text: label, Icon: icon,
		OnTapped: tapped}, hook: hook}
	b.ExtendBaseWidget(b)
	return b
}

// TypedShortcut перехватывает сочетания окна настроек.
func (b *keyedButton) TypedShortcut(sc fyne.Shortcut) {
	if b.sc != nil && b.sc(sc) {
		return
	}
	// Button не реализует fyne.Shortcutable.
}

// TypedKey перехватывает Esc, остальное отдаёт кнопке (Enter нажимает её).
func (b *keyedButton) TypedKey(ev *fyne.KeyEvent) {
	if b.hook != nil && b.hook(ev) {
		return
	}
	b.Button.TypedKey(ev)
}

// overlayOpen сообщает, что над окном настроек открыт диалог или
// раскрытый список: их клавиши окно не перехватывает.
func (sw *settingsWindow) overlayOpen() bool {
	if sw == nil || sw.win == nil {
		return true
	}
	c := sw.win.Canvas()
	if c == nil {
		return true
	}
	stack := c.Overlays()
	return stack != nil && len(stack.List()) > 0
}

// shortcut переключает вкладки окна настроек ТЕМИ ЖЕ сочетаниями, что и
// вкладки терминала (SPEC U9b): Ctrl+PageDown/PageUp и Super+1..9.
//
// Fyne отдаёт сочетания объекту в фокусе, поэтому обёртки элементов формы
// вызывают этот обработчик (scHook), а для случая «ничего не в фокусе»
// те же сочетания зарегистрированы на канве окна.
func (sw *settingsWindow) shortcut(s fyne.Shortcut) bool {
	cs, ok := s.(*desktop.CustomShortcut)
	if !ok || sw.overlayOpen() || sw.tabs == nil {
		return false
	}
	if cs.Modifier == fyne.KeyModifierControl {
		switch cs.KeyName {
		case fyne.KeyPageDown:
			sw.selectTab(sw.currentTab() + 1)
			return true
		case fyne.KeyPageUp:
			sw.selectTab(sw.currentTab() - 1)
			return true
		}
	}
	if cs.Modifier == fyne.KeyModifierSuper {
		if n, ok := tabDigit(cs.KeyName); ok {
			sw.selectTab(n)
			return true
		}
	}
	return false
}

// tabDigit переводит клавишу 1..9 в индекс вкладки (0..8).
func tabDigit(k fyne.KeyName) (int, bool) {
	switch k {
	case fyne.Key1:
		return 0, true
	case fyne.Key2:
		return 1, true
	case fyne.Key3:
		return 2, true
	case fyne.Key4:
		return 3, true
	case fyne.Key5:
		return 4, true
	case fyne.Key6:
		return 5, true
	case fyne.Key7:
		return 6, true
	case fyne.Key8:
		return 7, true
	case fyne.Key9:
		return 8, true
	}
	return 0, false
}

// currentTab возвращает индекс видимой вкладки окна настроек.
func (sw *settingsWindow) currentTab() int {
	if sw.tabs == nil || sw.tabs.Selected() == nil {
		return 0
	}
	for i, it := range sw.tabs.Items {
		if it == sw.tabs.Selected() {
			return i
		}
	}
	return 0
}

// selectSection переходит к следующей/предыдущей СЕКЦИИ мобильного
// списка настроек (Ctrl+PageDown/PageUp). Текущая секция запоминается в
// selectTab: без этого оба сочетания всегда уходили в первую секцию.
func (sw *settingsWindow) selectSection(delta int) {
	if sw == nil {
		return
	}
	n := len(cterm.SettingsGroups())
	if n == 0 {
		return
	}
	sw.selectTab(sw.mobileSection + delta)
}

// selectTab делает вкладку окна настроек активной (с зажимом по кругу):
// страница строится лениво, как и при клике.
func (sw *settingsWindow) selectTab(index int) {
	// Мобильный список (SPEC-MOBILE 6A/M13): вкладок нет — Super+1..9 и
	// Ctrl+PageUp/PageDown переходят к СЕКЦИИ (прокрутка к заголовку).
	if sw.tabs == nil {
		groups := mobileGroupsOrder()
		n := len(groups)
		if n == 0 {
			return
		}
		for index < 0 {
			index += n
		}
		sw.mobileSection = index % n
		sw.scrollToSection(groups[sw.mobileSection])
		return
	}
	n := len(sw.tabs.Items)
	for index < 0 {
		index += n
	}
	index %= n
	item := sw.tabs.Items[index]
	sw.buildPage(sw.groupOf(item), item)
	sw.tabs.SelectIndex(index)
}

// scrollToSection прокручивает мобильный список к секции и показывает её
// (даже если она скрыта базовым набором или фильтром поиска).
func (sw *settingsWindow) scrollToSection(group cterm.SettingsGroup) {
	if sw == nil || sw.mobileSections == nil || sw.body == nil {
		return
	}
	sec := sw.mobileSections[group]
	if sec == nil {
		return
	}
	sec.Show()
	sw.body.Refresh()
	y := sec.Position().Y
	if y < 0 {
		y = 0
	}
	sw.body.Offset = fyne.NewPos(sw.body.Offset.X, y)
	sw.body.Refresh()
}

// enterOK обрабатывает Esc/Enter как «Отмена»/«ОК» (SPEC U2).
//
// Используется полями ввода и флажками: в них Enter ничего не значит,
// поэтому он сохраняет настройки и закрывает окно.
func (sw *settingsWindow) enterOK(ev *fyne.KeyEvent) bool {
	if ev == nil || sw.overlayOpen() {
		return false
	}
	switch ev.Name {
	case fyne.KeyEscape:
		sw.cancel()
		return true
	case fyne.KeyReturn, fyne.KeyEnter:
		sw.save(true)
		return true
	}
	return false
}

// escCancel обрабатывает только Esc как «Отмена»: Enter остаётся
// элементу (список открывает варианты, кнопка нажимается).
func (sw *settingsWindow) escCancel(ev *fyne.KeyEvent) bool {
	if ev == nil || ev.Name != fyne.KeyEscape || sw.overlayOpen() {
		return false
	}
	sw.cancel()
	return true
}

// EOF: "settings_keys.go"
