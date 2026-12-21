// File: "fileopen_windows.go"

//go:build windows

package fyneterm

import "os"

// openReadNoFollow на Windows: симлинк проверяется Lstat до открытия.
func openReadNoFollow(path string) (*os.File, error) { return os.Open(path) }
