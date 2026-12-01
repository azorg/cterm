// File: "interrupt.go"

//go:build gui

package main

import (
	"github.com/azorg/cterm/pkg/fyneterm"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
)

// installGlobalInterruptShortcut страхует Ctrl+C, когда фокус не на
// терминале: экранная клавиатура/кнопка/канва не являются
// fyne.Shortcutable, и Fyne отдаёт ShortcutCopy канве. Терминал при этом
// Ctrl+C не получает, и `find /` на планшете не остановить (баг 0180).
//
// На focused terminal обработчик не срабатывает: Fyne сначала отдаёт
// ShortcutCopy самому терминалу (Shortcutable), и там Ctrl+C уже всегда
// SIGINT (0172). Регистрируем и ShortcutCopy, и CustomShortcut Ctrl+C:
// Fyne называет их по-разному ("Copy" vs "Ctrl+C").
func globalInterruptHandler(active func() *fyneterm.Terminal,
	overlay func() bool) func(fyne.Shortcut) {

	return func(fyne.Shortcut) {
		if overlay != nil && overlay() {
			return // настройки/справка: Ctrl+C принадлежит их полям
		}
		if tw := active(); tw != nil {
			_, _ = tw.Write([]byte{0x03})
		}
	}
}

func installGlobalInterruptShortcut(win fyne.Window,
	active func() *fyneterm.Terminal, overlay func() bool) {

	if win == nil || win.Canvas() == nil || active == nil {
		return
	}
	interrupt := globalInterruptHandler(active, overlay)
	win.Canvas().AddShortcut(&fyne.ShortcutCopy{}, interrupt)
	win.Canvas().AddShortcut(&desktop.CustomShortcut{
		KeyName: fyne.KeyC, Modifier: fyne.KeyModifierControl,
	}, interrupt)
}

// EOF: "interrupt.go"
