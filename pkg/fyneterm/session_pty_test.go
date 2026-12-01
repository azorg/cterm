// File: "session_pty_test.go"

//go:build !windows

package fyneterm

import (
	"testing"
	"time"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_PTY_CloseTerminatesProcess - закрытие сеанса завершает программу
// (SPEC U3 п.4). Регресс 2026.11.19: закрытие только pty-мастера оставляло
// интерактивный bash сиротой - вкладка/плитка «не закрывалась».
func Test_PTY_CloseTerminatesProcess(t *testing.T) {
	s, err := StartPTY(PTYOptions{Command: "sh",
		Args: []string{"-c", "sleep 60"}, Cols: 40, Rows: 10})
	require.NoError(t, err)
	ps, ok := s.(*ptySession)
	require.True(t, ok)
	require.NotNil(t, ps.cmd.Process)
	pid := ps.cmd.Process.Pid
	require.NoError(t, s.Close())

	// Wait (как watch вкладки/плитки) должен завершиться быстро: процесс
	// получил SIGHUP/SIGKILL и переиспользован. Проверять kill(pid,0)
	// нельзя: до Wait процесс виден как зомби.
	done := make(chan error, 1)
	go func() { done <- s.Wait() }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatalf("процесс %d не завершился после Close", pid)
	}
}

// EOF: "session_pty_test.go"
