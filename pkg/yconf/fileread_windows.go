// File: "fileread_windows.go"

//go:build windows

package yconf

import "os"

// openReadNoFollow на Windows: проверка Lstat выполняется до открытия.
func openReadNoFollow(path string) (*os.File, error) {
	return os.Open(path)
}
