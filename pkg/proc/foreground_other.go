// File: "foreground_other.go"

//go:build !linux

package proc

// foregroundPGID - заглушка для платформ без платформенного слоя
// (SPEC U3 п.7).
//
// Точки расширения на будущее:
//   - macOS/BSD: ioctl TIOCGPGRP через golang.org/x/sys/unix;
//   - Windows: у ConPTY нет pty-файла, foreground-процесс берётся из
//     списка процессов консоли (после реализации ConPTY, TODO X3).
func foregroundPGID(fd uintptr) (int, error) {
	return 0, ErrUnsupportedPlatform
}

// EOF: "foreground_other.go"
