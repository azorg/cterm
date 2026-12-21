// File: "osc52.go"

//go:build gui

package main

// Политика OSC 52 (SPEC S3): программа просит положить текст в буфер
// обмена. Режимы terminal.osc52: deny (по умолчанию), ask, allow.
//
//	deny  - запрос игнорируется (журнал DEBUG);
//	allow - текст сразу попадает в CLIPBOARD;
//	ask   - диалог с фрагментом текста: пользователь видит, ЧТО и куда
//	        копируется, и решает сам (копирование выполняет приложение).
//
// Диалог строится общим конструктором (dialog.go) - fyne.io/.../dialog
// тянет лишнюю зависимость.

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/widget"

	"github.com/azorg/xlog"
)

// maxOSC52Preview - сколько символов текста показывать в диалоге.
const maxOSC52Preview = 400

// osc52Preview обрезает текст для показа в диалоге и журнале.
func osc52Preview(text string) string {
	text = cleanDisplay(text)
	runes := []rune(text)
	if len(runes) <= maxOSC52Preview {
		return text
	}
	return string(runes[:maxOSC52Preview]) + "..."
}

// showOSC52Confirm показывает подтверждение записи в буфер обмена по
// OSC 52 (политика ask); копирует приложение, а не виджет.
func showOSC52Confirm(win fyne.Window, text string, log *xlog.Logger) {
	if win == nil {
		return
	}
	var d *appDialog
	hide := func() {
		if d != nil {
			d.Hide()
		}
	}
	copyAction := func() {
		hide()
		if app := fyne.CurrentApp(); app != nil && app.Clipboard() != nil {
			app.Clipboard().SetContent(text)
		}
		if log != nil {
			log.Notice("OSC 52 clipboard write allowed",
				"size", len(text))
		}
	}
	denyAction := func() {
		hide()
		if log != nil {
			log.Notice("OSC 52 clipboard write denied", "size", len(text))
		}
	}
	// Esc = «Отмена» (запрет записи), Enter = OK (копировать) — SPEC U13.
	keys := newDialogKeys(denyAction, copyAction)
	copyBtn := newKeyedButton(lang.L("Copy"), keys.handle, copyAction)
	copyBtn.Importance = widget.HighImportance
	denyBtn := newKeyedButton(lang.L("Cancel"), keys.handle, denyAction)
	denyBtn.Importance = widget.LowImportance

	body := widget.NewLabel(osc52Preview(strings.TrimSpace(text)))
	body.Wrapping = fyne.TextWrapWord
	d = showAppDialog(win, dialogOpts{
		Title:   lang.L("Copy to clipboard?"),
		Compact: true,
		Buttons: []fyne.CanvasObject{denyBtn, copyBtn},
		Width:   520,
		Keys:    keys,
	}, body)
	if d != nil && win.Canvas() != nil {
		win.Canvas().Focus(denyBtn)
	}
}
