// File: "state_fifo_linux_test.go"

//go:build linux

package cterm

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_State_SaveRefusesSpecialFile - запись в устройство/FIFO
// отвергается (fail-closed): rename подменил бы его обычным файлом.
func Test_State_SaveRefusesSpecialFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "window.yaml")
	require.NoError(t, syscall.Mkfifo(path, 0o600))
	err := SaveState(path, WindowState{Width: 80, Height: 25})
	require.Error(t, err)
	require.ErrorIs(t, err, ErrBadState)
	fi, statErr := os.Lstat(path)
	require.NoError(t, statErr)
	require.True(t, fi.Mode()&os.ModeNamedPipe != 0,
		"FIFO должен остаться FIFO")
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Equal(t, 1, len(entries), "временных файлов быть не должно")
}

// EOF: "state_fifo_linux_test.go"
