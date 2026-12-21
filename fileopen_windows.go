// File: "fileopen_windows.go"

//go:build windows

package cterm

import "os"

// openReadNoFollow на Windows: симлинки проверяются Lstat до открытия.
func openReadNoFollow(path string) (*os.File, error) {
	return os.Open(path)
}
