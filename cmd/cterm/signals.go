// File: "signals.go"

//go:build gui && !windows

/*
Завершение по сигналу (баг 0143): на планшете приложение закрывают не
меню «Выход», а жестом/системой — процесс получает SIGTERM и умирает, не
успев сохранить состояние (размер шрифта, масштаб, геометрию окна).

SIGQUIT (Ctrl+\ в терминале, из которого запущен cterm, или `kill -QUIT`)
раньше НЕ перехватывался: Go-рантайм печатал дамп горутин и процесс падал
с кодом 2 — «позорный краш» вместо завершения (баг 0209). Ctrl+\ ВНУТРИ
cterm по-прежнему уходит программе (0x1c в PTY), cterm его не видит.

Чего обработчик НЕ делает: он не закрывает окно и не вызывает
fyne.App.Quit. Причина — баг 0006. Драйвер Fyne сам обрабатывает
SIGTERM/SIGINT (internal/driver/glfw/driver_desktop.go, catchTerm:
fyne.Do(d.Quit)) и останавливает главный цикл: сначала glfw.Terminate, и
только потом ShowAndRun возвращает управление. Наш обработчик получает
тот же сигнал (os/signal рассылает его всем подписчикам) и нередко
срабатывает уже после уничтожения GLFW — тогда window.Close() (и
fyneApp.Quit, который закрывает окна) паникует:

	panic: NotInitialized: The GLFW library is not initialized

Поэтому по сигналу мы только сохраняем состояние (на главном потоке,
пока цикл жив). Дальше приложение завершается само — цикл останавливает
драйвер; если сигнал драйвер не обрабатывает (SIGHUP, SIGQUIT), выходим
по истечении небольшой паузы, не трогая ни Fyne, ни GLFW: окно снимается
вместе с процессом, а дочерние процессы получают SIGHUP при закрытии
ведущей стороны pty.
*/
package main

import (
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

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

// exitSignalGrace - сколько ждать штатного завершения после сохранения
// состояния. Драйвер Fyne останавливает цикл по SIGTERM/SIGINT за
// миллисекунды; остальное время нужно на уборку (закрытие сеансов).
// Если за это время приложение не вышло (SIGHUP/SIGQUIT драйвер не
// обрабатывает), обработчик завершает процесс сам.
// exitOptions - как реагировать на сигнал: точка выполнения работы в
// главном потоке Fyne, задержка ожидания штатного выхода и аварийный
// выход, если драйвер сигнал не обрабатывает. Отдельная структура нужна,
// чтобы тесты не меняли общие переменные пакета (гонка с уже запущенным
// обработчиком).
type exitOptions struct {
	doAndWait func(func())   // выполнить работу в главном потоке Fyne
	grace     time.Duration  // сколько ждать штатного выхода
	exit      func(code int) // выход, если драйвер сигнал не обработал
}

// exitOptionsDefault - рабочая настройка: главный поток Fyne, секунда
// ожидания, обычный выход процесса.
var exitOptionsDefault = exitOptions{
	doAndWait: fyne.DoAndWait,
	grace:     1 * time.Second,
	exit:      os.Exit,
}

// installExitSignals подписывается на сигналы завершения и возвращает
// функцию отписки (вызывается при нормальном выходе, чтобы не держать
// обработчик).
//
// mark вызывается первым: он поднимает общий признак «приложение
// выходит» (windowClosed), чтобы отложенные обработчики не трогали окно
// (баг 0006/0179). save - сохранение состояния. done закрывается сразу
// после возврата из ShowAndRun: пока он не закрыт, приложение живо и
// обработчик ждёт (не дольше exitSignalGrace).
func installExitSignals(mark, save func(), done <-chan struct{}) func() {
	if save == nil {
		return func() {}
	}
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, exitSignals...)
	stop := handleExitSignals(ch, mark, save, done, exitOptionsDefault)
	return func() {
		signal.Stop(ch)
		stop()
	}
}

// handleExitSignals - тело обработчика для канала сигналов. Отделено от
// подписки, чтобы проверяться без посылки настоящих сигналов процессу.
func handleExitSignals(ch <-chan os.Signal, mark, save func(),
	done <-chan struct{}, opt exitOptions) func() {
	finish := make(chan struct{})
	var once sync.Once
	stop := func() {
		once.Do(func() { close(finish) })
	}
	go func() {
		select {
		case sig, ok := <-ch:
			if !ok {
				return
			}
			// Отписка могла произойти одновременно с сигналом: после неё
			// обработчик не работает (нормальный выход уже начался).
			select {
			case <-finish:
				return
			default:
			}
			if mark != nil {
				mark()
			}
			if state := signalState; state != nil {
				state.Warn("terminating by signal, saving state",
					"signal", sig.String())
			}
			// Сохраняем состояние ДО остановки цикла: после Close окна уже
			// нет, и X11-опрос геометрии не работает — состояние писалось
			// по «запасному» пути со старым масштабом (баг 0143).
			opt.doAndWait(func() {
				if save != nil {
					save()
				}
			})
			if done == nil {
				return
			}
			// Ждём штатного выхода: цикл останавливает либо драйвер Fyne
			// (SIGTERM/SIGINT), либо закрытие окна. Не дождались — сигнал
			// драйвер не обрабатывает (SIGHUP/SIGQUIT): выходим сами, не
			// обращаясь к уже уничтоженному Fyne (баг 0006).
			select {
			case <-done:
			case <-time.After(opt.grace):
				opt.exit(0)
			}
		case <-finish:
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
