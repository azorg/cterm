// File: "lock_unix.go"

//go:build !windows

package yconf

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

// acquireLock берёт flock(LOCK_EX|LOCK_NB) на lockPath с ожиданием
// LockTimeout и возвращает функцию освобождения.
func acquireLock(lockPath string) (func(), error) {
	if err := checkParentSymlinks(lockPath); err != nil {
		return nil, err
	}
	if err := lockDir(lockPath); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(lockPath,
		os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0o600)
	if err != nil {
		return nil, fmt.Errorf("config lock: open %s: %w", lockPath, err)
	}
	err = lockWait(func() (bool, error) {
		ferr := syscall.Flock(int(f.Fd()),
			syscall.LOCK_EX|syscall.LOCK_NB)
		if ferr == nil {
			return true, nil
		}
		if errors.Is(ferr, syscall.EWOULDBLOCK) ||
			errors.Is(ferr, syscall.EAGAIN) {
			return false, nil
		}
		return false, fmt.Errorf("config lock: %w", ferr)
	})
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	return func() {
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		_ = f.Close()
	}, nil
}

// EOF: "lock_unix.go"
