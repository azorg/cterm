// File: "osk_toggle.go"

//go:build gui

/*
Действие «Экранная клавиатура» (SPEC-MOBILE M10).

Обработчик ставится в реестр КАЖДОЙ вкладки/плитки, как у «Настроек» и
«Помощи»: меню и сочетание клавиш вызывают реестр АКТИВНОГО листа. Само
действие объявлено в cterm.Config.Actions (умолчание Ctrl+Alt+K): это
единственный способ включить клавиатуру, если она выключена, поэтому
действие доступно всегда и не имеет проверки «уже включена».

Из самой экранной клавиатуры действие НЕ вызывается - в панели нет такой
клавиши. Значит, выключить клавиатуру «изнутри» нельзя и «запереться»
без физической клавиатуры/меню невозможно.
*/
package main

import (
	"strings"
	"sync"
	"time"

	"github.com/azorg/cterm"
	"github.com/azorg/cterm/pkg/fyneterm"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
)

// oskToggleDebounce - окно дебаунса: одно физическое нажатие может прийти
// дважды (реестр терминала + shortcut канвы), а двойное переключение
// выглядит как «не работает».
const oskToggleDebounce = 150 * time.Millisecond

// newOSKToggler оборачивает переключатель дебаунсом.
func newOSKToggler(set func()) func() {
	var last time.Time
	return func() {
		now := time.Now()
		if now.Sub(last) < oskToggleDebounce {
			return
		}
		last = now
		set()
	}
}

// installOSKToggleShortcut ставит сочетание включения/выключения OSK на
// УРОВНЕ КАНВЫ: оно срабатывает независимо от того, какой виджет в фокусе
// (терминал, клавиатура, поле ввода). Сочетание берётся из реестра действий
// (keybindings.osk-toggle), поэтому настройка остаётся единой.
func installOSKToggleShortcut(win fyne.Window, bindings []fyneterm.Binding,
	toggle func()) {

	if win == nil || win.Canvas() == nil || toggle == nil {
		return
	}
	for _, b := range bindings {
		b := b
		var mods fyne.KeyModifier
		if b.Mods.Ctrl {
			mods |= fyne.KeyModifierControl
		}
		if b.Mods.Alt {
			mods |= fyne.KeyModifierAlt
		}
		if b.Mods.Shift {
			mods |= fyne.KeyModifierShift
		}
		for _, keyName := range shortcutKeyVariants(b.Key) {
			win.Canvas().AddShortcut(&desktop.CustomShortcut{
				KeyName: keyName, Modifier: mods,
			}, func(fyne.Shortcut) { toggle() })
		}
	}
}

// oskKeyAction проверяет, является ли клавиша, нажатая на ЭКРАННОЙ
// клавиатуре, действием приложения (F1 - справка, F11 - полный экран,
// стрелки/Tab/Enter - нет).
//
// Сочетания приложения регистрируются на КАНВЕ окна: физическое нажатие
// доходит до них, а панель отправляет клавишу напрямую виджету терминала
// (KeyDown), минуя канву, - поэтому F1/F11 с экранной клавиатуры не
// работали (баг 0085). Сначала спрашиваем реестр действий.
func oskKeyAction(reg *fyneterm.Registry, n fyne.KeyName) bool {
	return dispatchSingleKey(reg, n)
}

// dispatchSingleKey отдаёт ОДИНОЧНУЮ клавишу (F1, F11 — без модификатора)
// действиям приложения (баг 0089/E-0016, баги 0089/0095).
//
// Fyne не считает клавишу без модификатора сочетанием (triggersShortcut
// собирает CustomShortcut только при modifier != 0), поэтому F1/F11
// доходят ТОЛЬКО до сфокусированного виджета. Когда фокус не на терминале
// (кнопка «⋯», встроенное окно, поле настроек), клавишу надо отдать
// действиям явно: из canvas.OnTypedKey, из overlayFocus и из экранной
// клавиатуры — один и тот же путь.
func dispatchSingleKey(reg *fyneterm.Registry, n fyne.KeyName) bool {
	if reg == nil {
		return false
	}
	return reg.DispatchShortcut(&desktop.CustomShortcut{KeyName: n})
}

// shortcutKeyVariants возвращает варианты имени клавиши для регистрации
// глобального сочетания: реестр хранит буквы в верхнем регистре ("T"), а
// Fyne присылает строчные ("t") — регистрируем оба (баг 2026.11.21).
func shortcutKeyVariants(key fyne.KeyName) []fyne.KeyName {
	out := []fyne.KeyName{key}
	if len(key) != 1 {
		return out
	}
	low := strings.ToLower(string(key))
	up := strings.ToUpper(low)
	for _, k := range []string{low, up} {
		if fyne.KeyName(k) != key {
			out = append(out, fyne.KeyName(k))
		}
	}
	return out
}

// installGlobalActionShortcuts ставит сочетания действий приложения на
// уровень КАНВЫ: они работают при любом фокусе, в т.ч. когда фокус у
// экранной клавиатуры (иначе Ctrl+Shift+T «не создавал вкладку», баг
// 2026.11.21). Дебаунс на действие не даёт сработать дважды, когда то же
// сочетание обрабатывает и реестр терминала.
func installGlobalActionShortcuts(win fyne.Window, reg *fyneterm.Registry,
	active func() *fyneterm.Terminal) {

	if win == nil || win.Canvas() == nil || reg == nil || active == nil {
		return
	}
	var mu sync.Mutex
	last := make(map[fyneterm.ActionID]time.Time)
	for _, a := range reg.All() {
		if a == nil || len(a.Bindings) == 0 {
			continue
		}
		id := a.ID
		for _, b := range a.Bindings {
			b := b
			var mods fyne.KeyModifier
			if b.Mods.Ctrl {
				mods |= fyne.KeyModifierControl
			}
			if b.Mods.Alt {
				mods |= fyne.KeyModifierAlt
			}
			if b.Mods.Shift {
				mods |= fyne.KeyModifierShift
			}
			for _, keyName := range shortcutKeyVariants(b.Key) {
				win.Canvas().AddShortcut(&desktop.CustomShortcut{
					KeyName: keyName, Modifier: mods,
				}, func(fyne.Shortcut) {
					mu.Lock()
					if time.Since(last[id]) < 150*time.Millisecond {
						mu.Unlock()
						return
					}
					last[id] = time.Now()
					mu.Unlock()
					if w := active(); w != nil {
						w.Actions().Invoke(id)
					}
				})
			}
		}
	}
}

// normalizeOSKShortcutKey приводит символ, пришедший с ЭКРАННОЙ
// клавиатуры, к имени физической клавиши Fyne. Символьные клавиши OSK
// присылают rune («+», «-», «=»), а физическая — KeyEqual/KeyMinus;
// без нормализации Ctrl+Alt+=/- не находили привязки osk-keys-up/down
// только в мобильном режиме (паритет, баг 0189).
func normalizeOSKShortcutKey(k fyne.KeyName) fyne.KeyName {
	switch string(k) {
	case "+", "=", "equal", "plus":
		return fyne.KeyEqual
	case "-", "minus":
		return fyne.KeyMinus
	}
	return k
}

// installOSKKeysActions ставит обработчики «Увеличить/Уменьшить/Сбросить
// клавиши» (SPEC-MOBILE M5.2): пункты есть только при показанной клавиатуре.
func installOSKKeysActions(reg *fyneterm.Registry, up, down, reset func(),
	active func() bool) {

	if reg == nil {
		return
	}
	set := func(id fyneterm.ActionID, fn func()) {
		if a := reg.Get(id); a != nil {
			a.Handler = fn
			if active != nil {
				a.Enabled = active
			}
		}
	}
	set(cterm.ActionOSKKeysUp, up)
	set(cterm.ActionOSKKeysDown, down)
	set(cterm.ActionOSKKeysReset, reset)
}

// installOSKToggleAction привязывает действие «Экранная клавиатура» к
// реестру листа.
func installOSKToggleAction(reg *fyneterm.Registry, toggle func()) {
	if reg == nil || toggle == nil {
		return
	}
	if a := reg.Get(cterm.ActionToggleOSK); a != nil {
		a.Handler = toggle
	}
}

// EOF: "osk_toggle.go"
