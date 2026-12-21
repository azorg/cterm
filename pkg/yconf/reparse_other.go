// File: "reparse_other.go"

//go:build !windows

package yconf

// isReparsePoint на Unix не требуется (симлинки ловит Lstat).
func isReparsePoint(string) bool { return false }
