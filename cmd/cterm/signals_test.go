// File: "signals_test.go"

//go:build gui && !windows

package main

import (
	"os"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/azorg/cterm/pkg/testify/require"

	"fyne.io/fyne/v2/test"
)

// testExitOptions - настройка обработчика сигналов для тестов: работа
// выполняется сразу (без главного потока Fyne), ожидание короткое, выход
// из процесса не делается.
func testExitOptions(grace time.Duration, exited *atomic.Int32) exitOptions {
	return exitOptions{
		doAndWait: func(f func()) { f() },
		grace:     grace,
		exit: func(int) {
			if exited != nil {
				exited.Add(1)
			}
		},
	}
}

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
// штатному завершению: состояние сохраняется (save), процесс продолжает
// работу до выхода из цикла.
//
// Тест «настоящий»: если обработчик SIGQUIT не установлен, тестовый
// процесс получит дамп горутин и упадёт — это и есть регресс.
func Test_InstallExitSignals_Quit(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	saved := make(chan struct{})
	var once sync.Once
	done := make(chan struct{})
	stop := installExitSignals(nil, func() {
		once.Do(func() { close(saved) })
	}, done)
	defer stop()

	require.NoError(t, syscall.Kill(os.Getpid(), syscall.SIGQUIT))
	select {
	case <-saved:
	case <-time.After(3 * time.Second):
		t.Fatal("SIGQUIT не обработан: обработчик не сработал (ждали бы дамп)")
	}
	close(done) // приложение «вышло»: обработчик не ждёт grace
	// Главное — процесс жив и дампа горутин в stderr не было: без
	// обработчика SIGQUIT тестовый бинарник уже упал бы с дампом.
}

// Test_HandleExitSignals_SavesThenWaits - порядок реакции на сигнал:
// сначала признак «приложение выходит», затем сохранение состояния;
// при штатном выходе (done закрыт) процесс сами не завершаем (баг 0006/0143).
func Test_HandleExitSignals_SavesThenWaits(t *testing.T) {
	var (
		mu    sync.Mutex
		order []string
	)
	ch := make(chan os.Signal, 1)
	done := make(chan struct{})
	stop := handleExitSignals(ch,
		func() {
			mu.Lock()
			order = append(order, "mark")
			mu.Unlock()
		},
		func() {
			mu.Lock()
			order = append(order, "save")
			mu.Unlock()
			close(done) // приложение завершилось штатно
		}, done, testExitOptions(time.Second, nil))
	defer stop()

	ch <- syscall.SIGTERM
	time.Sleep(100 * time.Millisecond)

	mu.Lock()
	got := append([]string(nil), order...)
	mu.Unlock()
	require.Equal(t, []string{"mark", "save"}, got,
		"признак выхода поднимается до сохранения состояния")
}

// Test_HandleExitSignals_ExitsWhenDriverIgnores - SIGHUP/SIGQUIT драйвер
// Fyne не обрабатывает: если приложение не вышло за grace, обработчик
// завершает процесс сам — и при этом НЕ трогает окно и приложение через
// Fyne (иначе паника NotInitialized, баг 0006).
func Test_HandleExitSignals_ExitsWhenDriverIgnores(t *testing.T) {
	var exited atomic.Int32
	ch := make(chan os.Signal, 1)
	done := make(chan struct{}) // так и не закроется: драйвер сигнал игнорирует
	stop := handleExitSignals(ch, nil, func() {}, done,
		testExitOptions(20*time.Millisecond, &exited))
	defer stop()

	ch <- syscall.SIGHUP

	deadline := time.Now().Add(3 * time.Second)
	for exited.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	require.Equal(t, int32(1), exited.Load(),
		"без штатного выхода процесс завершается сам (без обращения к Fyne)")
}

// Test_HandleExitSignals_NilDone - без признака завершения (приложение не
// запущено) обработчик только сохраняет состояние.
func Test_HandleExitSignals_NilDone(t *testing.T) {
	var exited atomic.Int32
	saved := make(chan struct{})
	ch := make(chan os.Signal, 1)
	stop := handleExitSignals(ch, nil, func() { close(saved) }, nil,
		testExitOptions(20*time.Millisecond, &exited))
	defer stop()

	ch <- syscall.SIGTERM
	select {
	case <-saved:
	case <-time.After(3 * time.Second):
		t.Fatal("состояние не сохранено")
	}
	time.Sleep(50 * time.Millisecond)
	require.Equal(t, int32(0), exited.Load(), "процесс не завершается")
}

// Test_StopSignals_NoReaction - после отписки сигнал не обрабатывается:
// нормальный выход из приложения не должен тянуть за собой сохранение.
func Test_StopSignals_NoReaction(t *testing.T) {
	var saved atomic.Int32
	ch := make(chan os.Signal, 1)
	stop := handleExitSignals(ch, nil, func() { saved.Add(1) }, nil,
		testExitOptions(time.Second, nil))
	stop()

	ch <- syscall.SIGTERM
	time.Sleep(100 * time.Millisecond)
	require.Equal(t, int32(0), saved.Load(), "после отписки реакции нет")
}

// EOF: "signals_test.go"
