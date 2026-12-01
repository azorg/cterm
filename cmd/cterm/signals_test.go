// File: "signals_test.go"

//go:build gui && !windows

package main

import (
	"os"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/azorg/cterm/pkg/testify/require"

	"fyne.io/fyne/v2/test"
)

// Test_ExitSignals_ContainsQuit - регресс бага 0209: SIGQUIT обязан быть в
// списке обрабатываемых сигналов. Без этого Go-рантайм на SIGQUIT
// печатает дамп горутин и завершает процесс с кодом 2 («cterm крашится
// вместо аварийного завершения»). Ctrl+\ ВНУТРИ cterm при этом уходит
// программе (0x1c в PTY) и к этому списку отношения не имеет.
func Test_ExitSignals_ContainsQuit(t *testing.T) {
	var hasQuit, hasTerm, hasInt, hasHup bool
	for _, sig := range exitSignals {
		switch sig {
		case syscall.SIGQUIT:
			hasQuit = true
		case syscall.SIGTERM:
			hasTerm = true
		case syscall.SIGINT:
			hasInt = true
		case syscall.SIGHUP:
			hasHup = true
		}
	}
	require.True(t, hasQuit, "SIGQUIT обрабатывается (иначе — дамп и краш)")
	require.True(t, hasTerm && hasInt && hasHup,
		"остальные сигналы завершения на месте")
}

// Test_InstallExitSignals_Quit - SIGQUIT, посланный процессу, приводит к
// штатному завершению: состояние сохраняется (before), окно закрывается
// (CloseIntercept), процесс продолжает работу до выхода из цикла.
//
// Тест «настоящий»: если обработчик SIGQUIT не установлен, тестовый
// процесс получит дамп горутин и упадёт — это и есть регресс.
func Test_InstallExitSignals_Quit(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	// Окно закроет сам обработчик; отдельный Cleanup(win.Close) дал бы
	// двойное закрытие (паника test-драйвера Fyne).
	win := app.NewWindow("signals")

	saved := make(chan struct{})
	var once sync.Once
	stop := installExitSignals(win, func() {
		once.Do(func() { close(saved) })
	})
	defer stop()

	require.NoError(t, syscall.Kill(os.Getpid(), syscall.SIGQUIT))
	select {
	case <-saved:
	case <-time.After(3 * time.Second):
		t.Fatal("SIGQUIT не обработан: обработчик не сработал (ждали бы дамп)")
	}
	// Главное — процесс жив и дампа горутин в stderr не было: без
	// обработчика SIGQUIT тестовый бинарник уже упал бы с дампом.
}

// EOF: "signals_test.go"
