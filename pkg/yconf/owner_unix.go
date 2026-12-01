// File: "owner_unix.go"

//go:build !windows

package yconf

import (
	"os"
	"syscall"
)

// fileOwner возвращает uid/gid файла (Unix-подобные ОС).
func fileOwner(fi os.FileInfo) (uid, gid int, ok bool) {
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, 0, false
	}
	return int(st.Uid), int(st.Gid), true
}

// setOwner переносит владельца и группу на файл (нужно root;
// не-root может «переставить» те же uid/gid своего файла).
func setOwner(f *os.File, uid, gid int) error {
	return f.Chown(uid, gid)
}

// EOF: "owner_unix.go"
