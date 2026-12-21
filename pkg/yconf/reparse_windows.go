// File: "reparse_windows.go"

//go:build windows

package yconf

import "golang.org/x/sys/windows"

// isReparsePoint сообщает, что путь — точка повторной обработки (junction,
// symlink) Windows (аудит AUD-2-38).
func isReparsePoint(path string) bool {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return true
	}
	attrs, err := windows.GetFileAttributes(p)
	if err != nil {
		return false
	}
	return attrs&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0
}
