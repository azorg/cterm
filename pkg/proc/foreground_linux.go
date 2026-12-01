// File: "foreground_linux.go"

//go:build linux

package proc

import (
	"fmt"

	"golang.org/x/sys/unix"
)

// foregroundPGID возвращает pgid foreground-процесса терминала fd.
//
// TIOCGPGRP - тот же запрос, который делают xterm и vte: ядро отдаёт
// группу процессов, которой сейчас принадлежит терминал (то есть
// программу на переднем плане, а не оболочку).
func foregroundPGID(fd uintptr) (int, error) {
	pgid, err := unix.IoctlGetInt(int(fd), unix.TIOCGPGRP)
	if err != nil {
		return 0, fmt.Errorf("proc: tcgetpgrp: %w", err)
	}
	return pgid, nil
}

// EOF: "foreground_linux.go"
