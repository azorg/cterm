// File: "lock_windows.go"

//go:build windows

package yconf

import (
	"fmt"
	"os"

	"golang.org/x/sys/windows"
)

// acquireLock для Windows: эксклюзивная блокировка LockFileEx на файле
// <lock>. Файл-маркер не используется, поэтому падение процесса не
// оставляет «залипшую» блокировку (аудит AUD-2-38). Симлинки/reparse
// points и родительские каталоги проверяются до открытия.
func acquireLock(lockPath string) (func(), error) {
	if err := checkParentSymlinks(lockPath); err != nil {
		return nil, err
	}
	if err := lockDir(lockPath); err != nil {
		return nil, err
	}
	if isReparsePoint(lockPath) {
		return nil, fmt.Errorf("config lock: %s is a reparse point", lockPath)
	}
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("config lock: open %s: %w", lockPath, err)
	}
	if st, serr := f.Stat(); serr != nil || !st.Mode().IsRegular() {
		_ = f.Close()
		if serr != nil {
			return nil, fmt.Errorf("config lock: stat %s: %w", lockPath, serr)
		}
		return nil, fmt.Errorf("config lock: %s is not a regular file", lockPath)
	}
	h := windows.Handle(f.Fd())
	var ol windows.Overlapped
	err = lockWait(func() (bool, error) {
		lerr := windows.LockFileEx(h,
			windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY,
			0, 1, 0, &ol)
		if lerr == nil {
			return true, nil
		}
		if lerr == windows.ERROR_LOCK_VIOLATION ||
			lerr == windows.ERROR_IO_PENDING {
			return false, nil
		}
		return false, fmt.Errorf("config lock: %w", lerr)
	})
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	return func() {
		_ = windows.UnlockFileEx(h, 0, 1, 0, &ol)
		_ = f.Close()
	}, nil
}

// EOF: "lock_windows.go"
