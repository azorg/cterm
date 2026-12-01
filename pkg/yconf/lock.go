// File: "lock.go"

package yconf

// Межпроцессная блокировка записи конфигурации (SPEC §17.9.2):
// два cchat/cnet или скрипт и интерактивный `/config set` не должны
// перезаписывать файл одновременно (потеря чужих ключей/комментариев).
// Блокировка - flock на файл `<конфиг>.lock` (не на сам конфиг: он
// заменяется атомарным rename, и flock на старом inode терялся бы).
// Платформенные части - lock_unix.go (flock) и lock_windows.go
// (эксклюзивный файл-маркер: flock в Windows нет).

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// LockTimeout - сколько ждём чужую блокировку, прежде чем отказать.
var LockTimeout = 10 * time.Second

// lockRetry - шаг опроса неблокирующей блокировки.
const lockRetry = 50 * time.Millisecond

// WithLock выполняет fn, удерживая эксклюзивную блокировку записи
// файла fileName. Файл блокировки `<fileName>.lock` создаётся 0600 и
// (Unix) не удаляется: удаление гоняется с другим процессом (flock на
// новом inode уже не защищает). Ошибка внутри fn возвращается как есть.
func WithLock(fileName string, fn func() error) error {
	if fileName == "" {
		return ErrEmptyFileName
	}
	release, err := acquireLock(fileName + ".lock")
	if err != nil {
		return err
	}
	defer release()
	return fn()
}

// lockWait выполняет попытку взятия блокировки до LockTimeout и
// возвращает ошибку ожидания (общая часть платформ).
func lockWait(try func() (bool, error)) error {
	deadline := time.Now().Add(LockTimeout)
	for {
		ok, err := try()
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("config is locked by another process "+
				"(waited %s)", LockTimeout)
		}
		time.Sleep(lockRetry)
	}
}

// lockDir создаёт каталог для файла блокировки.
func lockDir(lockPath string) error {
	if err := os.MkdirAll(filepath.Dir(lockPath), 0o700); err != nil {
		return fmt.Errorf("config lock: create dir: %w", err)
	}
	return nil
}

// isBusy - ошибка «блокировка занята» (платформенная проверка).
var errLockBusy = errors.New("lock busy")

// EOF: "lock.go"
