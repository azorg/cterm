// File: "title_refresh_test.go"

//go:build gui

package main

import (
	"sync"
	"testing"
	"time"

	"github.com/azorg/cterm/pkg/testify/require"
)

// counter - потокобезопасный счётчик вызовов refresh.
type counter struct {
	mu sync.Mutex
	n  int
}

func (c *counter) inc() {
	c.mu.Lock()
	c.n++
	c.mu.Unlock()
}

func (c *counter) get() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}

// waitCalls ждёт, пока счётчик дойдёт до want (или истечёт таймаут).
func waitCalls(t *testing.T, c *counter, want int) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for c.get() < want {
		if time.Now().After(deadline) {
			t.Fatalf("опрос заголовков не идёт: %d вызовов, ждали %d",
				c.get(), want)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

// Test_TitleRefresh_RunsAndStops - регресс 2026.11.23: опрос заголовков
// идёт САМОСТОЯТЕЛЬНЫМ тикером и останавливается по закрытию канала.
//
// Раньше он жил в трекере X11-геометрии и на планшете (Wayland,
// --mobile-fullscreen, плитки) не выполнялся ни разу - подпись вкладки
// навсегда оставалась «Tab 2», хотя в ней работали htop/mc. Тест падает,
// если опрос снова начнут пропускать или он не остановится по выходу.
func Test_TitleRefresh_RunsAndStops(t *testing.T) {
	stop := make(chan struct{})
	var c counter
	done := make(chan struct{})
	go func() {
		defer close(done)
		startTitleRefresh(2*time.Millisecond, stop, c.inc)
	}()

	waitCalls(t, &c, 3)

	close(stop)
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("startTitleRefresh не завершился после закрытия stop")
	}
	quiet := c.get()
	time.Sleep(30 * time.Millisecond)
	require.Equal(t, quiet, c.get(),
		"после закрытия stop опрос должен прекратиться")
}

// Test_TitleRefresh_InvalidArgs - без интервала/колбэка/канала тикер не
// запускается и не паникует (fail-closed).
func Test_TitleRefresh_InvalidArgs(t *testing.T) {
	var c counter
	stop := make(chan struct{})
	defer close(stop)

	startTitleRefresh(0, stop, c.inc)
	startTitleRefresh(-time.Second, stop, c.inc)
	startTitleRefresh(time.Millisecond, nil, c.inc)
	startTitleRefresh(time.Millisecond, stop, nil)
	time.Sleep(20 * time.Millisecond)
	require.Equal(t, 0, c.get(), "некорректные аргументы - без вызовов")
}

// EOF: "title_refresh_test.go"
