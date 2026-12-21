// File: "fileopen_unix.go"

//go:build !windows

package cterm

import (
	"os"
	"syscall"
)

// openReadNoFollow открывает файл на чтение, не следуя по симлинку и не
// блокируясь на FIFO (аудит AUD-2-10/-12).
func openReadNoFollow(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
}
