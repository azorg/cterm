// File: "fileopen_unix.go"

//go:build !windows

package fyneterm

import (
	"os"
	"syscall"
)

// openReadNoFollow открывает файл на чтение без следования симлинку и
// без блокировки на FIFO (аудит AUD-2-30).
func openReadNoFollow(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
}
