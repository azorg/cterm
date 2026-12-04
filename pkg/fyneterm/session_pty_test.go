// File: "session_pty_test.go"

//go:build !windows

package fyneterm

import (
	"os"
	"path/filepath"
	"syscall"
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

// Test_PTY_Close_NoKillAfterGracefulExit - регресс бага 0021 (вариант B):
// процесс, вышедший по SIGHUP, НЕ получает SIGKILL, а его потомок,
// игнорирующий SIGHUP, успевает сохранить состояние.
//
// Прежняя реализация ждала 500 мс и слала SIGKILL группе БЕЗУСЛОВНО:
// потомок, который по SIGHUP дописывал файл, обрывался на середине (для
// pi/TUI это потеря несохранённого состояния, для редактора - файла).
// Тест ловит именно это: метка потомка появляется через 1 с после
// закрытия; при SIGKILL на 500-й мс её не будет.
func Test_PTY_Close_NoKillAfterGracefulExit(t *testing.T) {
	dir := t.TempDir()
	ready := filepath.Join(dir, "ready.txt")
	marker := filepath.Join(dir, "grandchild.txt")
	// Лидер группы (sh) выходит по SIGHUP; его потомок SIGHUP игнорирует,
	// сообщает о готовности и пишет метку через секунду. Готовность нужна,
	// чтобы SIGHUP не пришёл РАНЬШЕ, чем потомок успел поставить trap
	// (иначе его убивает действие по умолчанию, и тест ловит не тот
	// механизм).
	script := `sh -c 'trap "" HUP; echo ready > ` + ready +
		`; sleep 1; echo ok > ` + marker + `; sleep 30' & sleep 30`
	s, err := StartPTY(PTYOptions{Command: "/bin/sh",
		Args: []string{"-c", script}, Cols: 40, Rows: 10})
	require.NoError(t, err)
	ps, ok := s.(*ptySession)
	require.True(t, ok)
	pid := ps.cmd.Process.Pid
	// Уборка: тест не должен оставлять потомка жить после себя.
	t.Cleanup(func() { _ = syscall.Kill(-pid, syscall.SIGKILL) })
	waitForFile(t, ready, 3*time.Second)

	require.NoError(t, s.Close())
	done := make(chan error, 1)
	go func() { done <- s.Wait() }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatalf("лидер группы %d не вышел по SIGHUP", pid)
	}

	// 1.4 с - больше секунды до метки и меньше окна SIGKILL (2 с).
	time.Sleep(1400 * time.Millisecond)
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("потомок убит SIGKILL, не дописав состояние: %v", err)
	}
}

// Test_PTY_Close_KillsStubbornProcess - процесс, ПРОИГНОРИРОВАВШИЙ SIGHUP,
// всё равно завершается (SPEC U3 п.4, регресс 2026.11.19: сирота bash
// после закрытия вкладки). Политика бага 0021: SIGKILL остаётся, но
// только для тех, кто не вышел сам, и с окном в 2 с.
func Test_PTY_Close_KillsStubbornProcess(t *testing.T) {
	dir := t.TempDir()
	ready := filepath.Join(dir, "ready.txt")
	// Готовность - чтобы SIGHUP не пришёл раньше trap: иначе процесс
	// гибнет от действия по умолчанию и тест проверяет не то.
	script := `trap '' HUP; echo ready > ` + ready +
		`; while :; do sleep 0.2; done`
	s, err := StartPTY(PTYOptions{Command: "/bin/sh",
		Args: []string{"-c", script}, Cols: 40, Rows: 10})
	require.NoError(t, err)
	ps, ok := s.(*ptySession)
	require.True(t, ok)
	pid := ps.cmd.Process.Pid
	waitForFile(t, ready, 3*time.Second)
	start := time.Now()
	require.NoError(t, s.Close())

	done := make(chan error, 1)
	go func() { done <- s.Wait() }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatalf("процесс %d пережил SIGKILL", pid)
	}
	// SIGKILL - только после окна ожидания, а не сразу (баг 0021).
	if elapsed := time.Since(start); elapsed < ptyKillGrace-300*time.Millisecond {
		t.Fatalf("SIGKILL через %s, ожидалось не раньше %s", elapsed, ptyKillGrace)
	}
}

// waitForFile ждёт появления файла (готовность программы в тесте).
func waitForFile(t *testing.T, path string, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("файл %s не появился за %s", path, timeout)
}

// EOF: "session_pty_test.go"
