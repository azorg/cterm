// File: "lock_windows.go"

//go:build windows

package yconf

import (
	"fmt"
	"os"
)

// acquireLock для Windows: flock нет, поэтому блокировка - отдельный
// файл-маркер `<lock>.held`, создаваемый эксклюзивно (O_EXCL).
// Освобождение удаляет маркер; при падении процесса маркер остаётся,
// и запись будет отклонена по таймауту (fail-closed, как и у flock).
func acquireLock(lockPath string) (func(), error) {
	if err := lockDir(lockPath); err != nil {
		return nil, err
	}
	held := lockPath + ".held"
	err := lockWait(func() (bool, error) {
		f, err := os.OpenFile(held,
			os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			_ = f.Close()
			return true, nil
		}
		if os.IsExist(err) {
			return false, nil
		}
		return false, fmt.Errorf("config lock: %w", err)
	})
	if err != nil {
		return nil, err
	}
	return func() { _ = os.Remove(held) }, nil
}

// EOF: "lock_windows.go"
