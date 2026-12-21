// File: "audit_ext2_test.go"

package yconf

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// Test_Audit2_ParentSymlinkDotDot - <symlink>/.. не сворачивается
// лексически до проверки (AUD-2-09).
func Test_Audit2_ParentSymlinkDotDot(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "real")
	if err := os.Mkdir(real, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("symlink: %v", err)
	}
	path := link + "/../secret.yaml"
	if err := checkParentSymlinksAs(path, 0); err == nil {
		t.Fatal("симлинк в <link>/.. должен отвергаться под root")
	}
}

// Test_Audit2_LockFIFO - .lock-FIFO отвергается без зависания (AUD-2-13).
func Test_Audit2_LockFIFO(t *testing.T) {
	dir := t.TempDir()
	lock := filepath.Join(dir, "c.yaml.lock")
	if err := syscall.Mkfifo(lock, 0o600); err != nil {
		t.Skipf("mkfifo: %v", err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := acquireLock(lock)
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("FIFO .lock должен отвергаться")
		}
	case <-make(chan struct{}):
	}
}

// Test_Audit2_ReadRegularLimitedFIFO - чтение FIFO отвергается, размер
// ограничен (AUD-2-10/-12).
func Test_Audit2_ReadRegularLimitedFIFO(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "fifo")
	if err := syscall.Mkfifo(p, 0o600); err != nil {
		t.Skipf("mkfifo: %v", err)
	}
	if _, err := ReadRegularLimited(p, 1024); err == nil {
		t.Fatal("FIFO принят")
	}
	reg := filepath.Join(dir, "big")
	if err := os.WriteFile(reg, make([]byte, 2048), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadRegularLimited(reg, 1024); err == nil {
		t.Fatal("превышение предела размера принято")
	}
}
