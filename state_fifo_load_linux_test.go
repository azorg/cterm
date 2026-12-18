// File: "state_fifo_load_linux_test.go"

//go:build linux

package cterm

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// Test_State_LoadRejectsFIFO - LoadState не зависает на FIFO (AUD-1-12).
func Test_State_LoadRejectsFIFO(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "window.yaml")
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Skipf("mkfifo: %v", err)
	}
	if _, _, err := LoadState(path); err == nil {
		t.Fatal("LoadState должен отвергнуть FIFO")
	}
}

// Test_State_RootSymlinkRejected - под root симлинк состояния и
// родительский симлинк отвергаются (AUD-1-12).
func Test_State_RootSymlinkRejected(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.yaml")
	if err := os.WriteFile(target, []byte("width: 80\nheight: 25\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link.yaml")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink: %v", err)
	}
	old := stateEUID
	stateEUID = func() int { return 0 }
	t.Cleanup(func() { stateEUID = old })
	if _, _, err := LoadState(link); err == nil {
		t.Fatal("LoadState под root должен отвергнуть симлинк")
	}
}
