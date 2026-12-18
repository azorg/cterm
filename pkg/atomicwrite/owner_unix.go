//go:build !windows

// File: "owner_unix.go"

package atomicwrite

import (
	"os"
	"syscall"
)

// preserveOwner переносит uid/gid существующего файла на временный
// (best-effort; нужен root, иначе EPERM игнорируется).
func preserveOwner(f *os.File, path string) {
	fi, err := os.Lstat(path)
	if err != nil {
		return
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		if os.Geteuid() == 0 {
			return
		}
		fi, err = os.Stat(path)
		if err != nil {
			return
		}
	}
	if !fi.Mode().IsRegular() {
		return
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return
	}
	_ = f.Chown(int(st.Uid), int(st.Gid))
}

// syncDir сбрасывает метаданные каталога на диск (best-effort).
func syncDir(dir string) {
	d, err := os.Open(dir)
	if err != nil {
		return
	}
	_ = d.Sync()
	_ = d.Close()
}
