// File: "fileread_unix.go"

//go:build !windows

package yconf

import (
	"os"
	"syscall"
)

// openReadNoFollow открывает файл на чтение без следования симлинку и
// без блокировки на FIFO (аудит AUD-2-10/-13).
func openReadNoFollow(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
}
