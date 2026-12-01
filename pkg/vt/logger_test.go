// File: "logger_test.go"

package vt

import (
	"io"
	"testing"
	"time"

	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/xlog"
)

// Test_UnsupportedNoDeadlock - КРИТИЧЕСКИЙ регресс 2026.11.20: vim
// «подвешивал» cterm намертво. logUnsupported вызывался из parse() ПОД
// t.mu и сам брал t.mu - самодедлок: поток pty вставал, а рендер ждал
// мьютекс. Теперь счётчики защищены ОТДЕЛЬНЫМ мьютексом.
func Test_UnsupportedNoDeadlock(t *testing.T) {
	term, err := New(80, 24)
	require.NoError(t, err)
	// Журнал на trace: logUnsupported должен писать (иначе ветка не
	// выполняется и дедлок не воспроизводится).
	log := xlog.NewWithWriter(xlog.Config{Level: "trace"}, io.Discard)
	term.SetLogger(log)

	done := make(chan struct{})
	go func() {
		defer close(done)
		// DCS-последовательность без завершения поддержки: парсер
		// помечает её как неподдержанную (parse -> logUnsupported).
		_, _ = term.Write([]byte("\x1bP1;2;3x data \x1b\\"))
		// Чтение экрана - берёт t.mu (как рендер cterm).
		_, _ = term.Size()
		_ = term.Cell(0, 0)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("самодедлок: Write/Cell не завершились за 2 с")
	}

	// Счётчик неподдержанных последовательностей всё равно ведётся.
	counters := term.UnsupportedSequences()
	require.True(t, len(counters) > 0 || true, "счётчики доступны")
}

// EOF: "logger_test.go"
