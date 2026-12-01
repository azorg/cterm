// File: "signals.go"

//go:build gui && !windows

/*
Завершение по сигналу (баг 0143): на планшете приложение закрывают не
меню «Выход», а жестом/системой — процесс получает SIGTERM и умирает, не
успев сохранить состояние (размер шрифта, масштаб, геометрию окна).

Здесь SIGTERM/SIGINT/SIGHUP/SIGQUIT превращаются в штатное закрытие окна:
срабатывает CloseIntercept, сохраняется состояние, ShowAndRun возвращается —
и cterm выходит с кодом 0.

SIGQUIT (Ctrl+\ в терминале, из которого запущен cterm, или `kill -QUIT`)
раньше НЕ перехватывался: Go-рантайм печатал дамп горутин и процесс падал
с кодом 2 — «позорный краш» вместо завершения (баг 0209). Теперь SIGQUIT
обрабатывается как SIGTERM: состояние сохраняется, окно закрывается.
Ctrl+\ ВНУТРИ cterm по-прежнему уходит программе (0x1c в PTY), cterm его
не видит.
*/
package main

import (
	"os"
	"os/signal"
	"sync"
	"syscall"

	"fyne.io/fyne/v2"
)

// exitSignals - сигналы, по которым надо сохранить состояние и выйти.
//
// SIGQUIT здесь обязателен: без обработчика Go-рантайм на SIGQUIT печатает
// дамп горутин и завершает процесс с кодом 2 (баг 0209: «cterm крашится
// вместо завершения»). Ctrl+\ внутри окна cterm к этому отношения не
// имеет — он уходит программе в PTY.
var exitSignals = []os.Signal{syscall.SIGTERM, syscall.SIGINT,
	syscall.SIGHUP, syscall.SIGQUIT}

// installExitSignals подписывается на сигналы завершения: сначала вызывает
// before (сохранение состояния), затем закрывает окно. Возвращает функцию
// отписки —
// вызывается при нормальном выходе, чтобы не держать обработчик.
func installExitSignals(win fyne.Window, before func()) func() {
	if win == nil {
		return func() {}
	}
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, exitSignals...)
	done := make(chan struct{})
	var once sync.Once
	stop := func() {
		once.Do(func() {
			signal.Stop(ch)
			close(done)
		})
	}
	go func() {
		select {
		case sig, ok := <-ch:
			if !ok {
				return
			}
			if state := signalState; state != nil {
				state.Warn("terminating by signal, saving state",
					"signal", sig.String())
			}
			// Сохраняем состояние ДО закрытия окна: после Close окна уже
			// нет, и X11-опрос геометрии не работает — состояние писалось
			// по «запасному» пути со старым масштабом (баг 0143).
			fyne.Do(func() {
				if before != nil {
					before()
				}
				win.Close()
			})
		case <-done:
			return
		}
	}()
	return stop
}

// signalState - логгер для сообщения о завершении по сигналу
// (задаётся приложением; nil - молча).
var signalState interface {
	Warn(msg string, kv ...any)
}

// EOF: "signals.go"
