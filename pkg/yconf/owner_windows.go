// File: "owner_windows.go"

//go:build windows

package yconf

import "os"

// fileOwner: в Windows uid/gid файла нет - владельца не переносим.
func fileOwner(os.FileInfo) (uid, gid int, ok bool) {
	return 0, 0, false
}

// setOwner: в Windows не поддерживается.
func setOwner(*os.File, int, int) error {
	return nil
}

// EOF: "owner_windows.go"
