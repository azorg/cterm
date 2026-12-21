// File: "paste.go"

//go:build gui

// Диалог небезопасной вставки (SPEC U8, S3): текст, похожий на команды
// (несколько строк, трейлинг-\n, sudo/su/doas, управляющие символы),
// вставляется только после подтверждения; ключ terminal.unsafe-paste =
// warn (по умолчанию) | allow | block.
package main

import (
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"fyne.io/fyne/v2/lang"
	"github.com/azorg/cterm"
	"github.com/azorg/cterm/pkg/fyneterm"
)

// pasteAction - решение по небезопасной вставке.
type pasteAction int

const (
	// pasteAsk - спросить пользователя (warn).
	pasteAsk pasteAction = iota
	// pasteAllow - вставить без вопросов (allow или подавление).
	pasteAllow
	// pasteBlock - не вставлять (block).
	pasteBlock
)

// pasteActionFor принимает решение по режиму terminal.unsafe-paste и
// активному подавлению (уже согласились вставлять 5/15 минут/до
// перезапуска). Неизвестный режим трактуется как warn (fail-closed).
func pasteActionFor(mode string, suppressed bool) pasteAction {
	switch mode {
	case "allow":
		return pasteAllow
	case "block":
		return pasteBlock
	}
	if suppressed {
		return pasteAllow
	}
	return pasteAsk
}

// unsafePasteGuard - подавление диалога после «Не спрашивать» (SPEC U8):
// до времени или до перезапуска приложения. Процесс один, состояние
// глобальное; при перезапуске сбрасывается.
type unsafePasteState struct {
	mu     sync.Mutex
	until  time.Time
	always bool
}

var unsafePasteGuard unsafePasteState

// suppressed сообщает, что пользователь разрешил вставлять без вопросов.
func (g *unsafePasteState) suppressed() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.always {
		return true
	}
	if g.until.IsZero() {
		return false
	}
	if time.Now().Before(g.until) {
		return true
	}
	g.until = time.Time{}
	return false
}

// suppressFor подавляет диалог на d (5 или 15 минут).
func (g *unsafePasteState) suppressFor(d time.Duration) {
	g.mu.Lock()
	g.until = time.Now().Add(d)
	g.always = false
	g.mu.Unlock()
}

// suppressUntilRestart подавляет диалог до перезапуска приложения.
func (g *unsafePasteState) suppressUntilRestart() {
	g.mu.Lock()
	g.always = true
	g.until = time.Time{}
	g.mu.Unlock()
}

// reset сбрасывает подавление (тесты и смена настройки).
func (g *unsafePasteState) reset() {
	g.mu.Lock()
	g.always = false
	g.until = time.Time{}
	g.mu.Unlock()
}

// pasteReasonLabel возвращает переводимую подпись причины риска.
func pasteReasonLabel(r fyneterm.PasteRiskReason) string {
	switch r {
	case fyneterm.PasteRiskMultiline:
		return lang.L("Paste contains multiple lines")
	case fyneterm.PasteRiskTrailingNewline:
		return lang.L("Paste ends with a newline; the command runs immediately")
	case fyneterm.PasteRiskPrivileged:
		return lang.L("Paste contains a privileged command (sudo/su/doas)")
	case fyneterm.PasteRiskControlChars:
		return lang.L("Paste contains control characters")
	}
	return lang.L("Paste may contain commands")
}

// confirmUnsafePaste показывает диалог для небезопасной вставки (SPEC U8)
// и возвращает true, если текст можно вставить СРАЗУ. Для warn/block
// возвращается false: вставка выполняется из обработчика кнопки
// «Вставить» (insert) или не выполняется вовсе.
func confirmUnsafePaste(win fyne.Window, cfg *cterm.Config, text string,
	reasons []fyneterm.PasteRiskReason, insert func()) bool {

	mode := "warn"
	if cfg != nil {
		mode = cfg.Terminal.UnsafePasteMode()
	}
	if len(reasons) == 0 {
		return true
	}
	switch pasteActionFor(mode, unsafePasteGuard.suppressed()) {
	case pasteAllow:
		return true
	case pasteBlock:
		var d *appDialog
		hide := func() {
			if d != nil {
				d.Hide()
			}
		}
		keys := newDialogKeys(hide, hide)
		okBtn := newKeyedButton(lang.L("OK"), keys.handle, hide)
		d = showAppDialog(win, dialogOpts{
			Compact: true,
			Width:   420,
			Buttons: []fyne.CanvasObject{okBtn},
			Keys:    keys,
		}, widget.NewLabel(lang.L("Paste blocked by terminal.unsafe-paste=block.")))
		if d != nil && win != nil && win.Canvas() != nil {
			win.Canvas().Focus(okBtn)
		}
		return false
	}

	var pop *widget.PopUp
	hide := func() {
		if pop != nil {
			pop.Hide()
		}
	}
	insertAnd := func(extra func()) {
		hide()
		if extra != nil {
			extra()
		}
		insert()
	}
	insertAction := func() { insertAnd(nil) }
	// Esc = отмена, Enter = OK (вставка). «Не спрашивать 15 минут»
	// остаётся отдельной кнопкой (SPEC U13).
	keys := newDialogKeys(hide, insertAction)
	cancel := newKeyedButton(lang.L("Cancel"), keys.handle, hide)
	cancel.Importance = widget.LowImportance
	insertBtn := newKeyedButton(lang.L("Insert"), keys.handle, insertAction)
	dont5 := newKeyedButton(lang.L("Don't ask for 5 min"), keys.handle,
		func() {
			insertAnd(func() { unsafePasteGuard.suppressFor(5 * time.Minute) })
		})
	dont15 := newKeyedButton(lang.L("Don't ask for 15 min"), keys.handle,
		func() {
			insertAnd(func() { unsafePasteGuard.suppressFor(15 * time.Minute) })
		})
	dontRestart := newKeyedButton(lang.L("Don't ask until restart"),
		keys.handle, func() { insertAnd(unsafePasteGuard.suppressUntilRestart) })

	body := container.NewVBox(widget.NewLabel(lang.L("The clipboard text may contain commands. Insert it?")))
	snippet := []rune(cleanDisplay(text))
	if len(snippet) > 80 {
		snippet = append(snippet[:80], []rune("...")...)
	}
	if len(snippet) > 0 {
		preview := widget.NewLabel(string(snippet))
		preview.Wrapping = fyne.TextWrapWord
		body.Add(preview)
	}
	for _, r := range reasons {
		body.Add(widget.NewLabel("• " + pasteReasonLabel(r)))
	}
	if d := showAppDialog(win, dialogOpts{
		Title:   lang.L("Unsafe paste"),
		Compact: true,
		Width:   520,
		Buttons: []fyne.CanvasObject{cancel, dont5, dont15,
			dontRestart, insertBtn},
		Keys: keys,
	}, body); d != nil {
		pop = d.pop
	}
	if pop == nil {
		// Без окна/канвы диалог не построить: fail-closed - не вставляем.
		return false
	}
	if win != nil && win.Canvas() != nil {
		win.Canvas().Focus(cancel)
	}
	return false
}

// EOF: "paste.go"
