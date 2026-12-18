// File: "pathsafe.go"

package yconf

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// checkParentSymlinks отклоняет симлинки в родительских компонентах пути
// привилегированного процесса (euid == 0): иначе пользователь мог бы
// подменить каталог конфигурации ссылкой на системный каталог.
var geteuid = os.Geteuid

func checkParentSymlinksAs(path string, euid int) error {
	if euid != 0 {
		return nil
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	dir := filepath.Dir(abs)
	for {
		fi, lerr := os.Lstat(dir)
		if lerr == nil && fi.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("config path %q: parent %q is a symlink",
				path, dir)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return nil
}

// statRegularConfig проверяет, что путь ведёт к обычному файлу; симлинк
// под root запрещён, иnon-root разрешается (поведение совместимости),
// но цель обязана быть обычным файлом (FIFO/устройство отвергаются).
func checkParentSymlinks(path string) error {
	return checkParentSymlinksAs(path, geteuid())
}

func statRegularConfig(fileName string) (os.FileInfo, error) {
	if err := checkParentSymlinks(fileName); err != nil {
		return nil, err
	}
	fi, err := os.Lstat(fileName)
	if err != nil {
		return nil, err
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		if !allowSymlinkWrite(geteuid()) {
			return nil, fmt.Errorf(
				"config %q: refusing to follow symlink as root",
				fileName)
		}
		fi, err = os.Stat(fileName)
		if err != nil {
			return nil, err
		}
	}
	if !fi.Mode().IsRegular() {
		return nil, fmt.Errorf("config %q is not a regular file",
			fileName)
	}
	return fi, nil
}

// readRegularConfig читает файл конфигурации только если это обычный
// файл (защита от зависания на FIFO и OOM на устройстве).
func readRegularConfig(fileName string) ([]byte, os.FileInfo, error) {
	fi, err := statRegularConfig(fileName)
	if err != nil {
		return nil, nil, err
	}
	data, err := os.ReadFile(fileName)
	if err != nil {
		return nil, nil, err
	}
	return data, fi, nil
}

// isNotExist - errors.Is(err, os.ErrNotExist).
func isNotExist(err error) bool { return errors.Is(err, os.ErrNotExist) }

// EOF: "pathsafe.go"
