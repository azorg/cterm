// File: "clipboard.go"

package fyneterm

import "fyne.io/fyne/v2"

// getClipboard читает CLIPBOARD через Fyne.
func getClipboard() string {
	app := fyne.CurrentApp()
	if app == nil {
		return ""
	}
	cb := app.Clipboard()
	if cb == nil {
		return ""
	}
	return cb.Content()
}

// setClipboard пишет текст в CLIPBOARD через Fyne.
func setClipboard(text string) {
	app := fyne.CurrentApp()
	if app == nil {
		return
	}
	if cb := app.Clipboard(); cb != nil {
		cb.SetContent(text)
	}
}

// EOF: "clipboard.go"
