// File: "audit_fifo_linux_test.go"

//go:build linux

package yconf

import (
	"path/filepath"
	"syscall"
	"testing"
)

// Test_Audit_ReadRejectsFIFO - чтение FIFO отвергается до открытия
// (AUD-1-06).
func Test_Audit_ReadRejectsFIFO(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "c.yaml")
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Skipf("mkfifo: %v", err)
	}
	if _, _, err := readRegularConfig(path); err == nil {
		t.Fatal("FIFO должен отвергаться")
	}
}
