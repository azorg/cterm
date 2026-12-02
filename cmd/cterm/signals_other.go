// File: "signals_other.go"

//go:build gui && windows

package main

// installExitSignals на Windows: SIGTERM/SIGHUP/SIGQUIT нет, закрытие окна —
// штатный путь (см. signals.go). Сигнатура повторяет unix-версию: точка
// сохранения состояния, признак выхода и канал «приложение вышло» здесь не
// нужны, поэтому заглушка ничего не делает.
func installExitSignals(mark, save func(), done <-chan struct{}) func() {
	return func() {}
}

// signalState - заглушка (см. signals.go).
var signalState interface {
	Warn(msg string, kv ...any)
}

// EOF: "signals_other.go"
