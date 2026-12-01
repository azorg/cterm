// File: "signals_other.go"

//go:build gui && windows

package main

import "fyne.io/fyne/v2"

// installExitSignals на Windows: SIGTERM/SIGHUP нет, закрытие окна —
// штатный путь (см. signals.go).
func installExitSignals(win fyne.Window, before func()) func() {
	return func() {}
}

// signalState - заглушка (см. signals.go).
var signalState interface {
	Warn(msg string, kv ...any)
}

// EOF: "signals_other.go"
