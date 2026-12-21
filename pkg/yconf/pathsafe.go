// File: "pathsafe.go"

package yconf

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// checkParentSymlinks отклоняет симлинки в родительских компонентах пути
// привилегированного процесса (euid == 0): иначе пользователь мог бы
// подменить каталог конфигурации ссылкой на системный каталог.
var geteuid = os.Geteuid

// maxConfigReadBytes - предел размера файла конфигурации (защита от OOM).
const maxConfigReadBytes = 4 << 20

// checkParentSymlinksAs разбирает путь БЕЗ filepath.Abs: иначе
// <symlink>/.. сворачивается лексически до проверки (аудит AUD-2-09).
func checkParentSymlinksAs(path string, euid int) error {
	if euid != 0 || path == "" {
		return nil
	}
	vol := filepath.VolumeName(path)
	rest := path[len(vol):]
	abs := strings.HasPrefix(rest, string(filepath.Separator))
	parts := strings.Split(rest, string(filepath.Separator))
	last := len(parts) - 1
	for last >= 0 && (parts[last] == "" || parts[last] == ".") {
		last--
	}
	prefix := vol
	if abs {
		prefix += string(filepath.Separator)
	}
	var stack []string
	for i := 0; i < last; i++ {
		p := parts[i]
		switch p {
		case "", ".":
			continue
		case "..":
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
			continue
		}
		stack = append(stack, p)
		cur := prefix + strings.Join(stack, string(filepath.Separator))
		fi, lerr := os.Lstat(cur)
		if lerr != nil {
			if errors.Is(lerr, os.ErrNotExist) {
				continue
			}
			return fmt.Errorf("config path %q: lstat %q: %w", path, cur, lerr)
		}
		if fi.Mode()&os.ModeSymlink != 0 || isReparsePoint(cur) {
			return fmt.Errorf("config path %q: parent %q is a symlink",
				path, cur)
		}
	}
	return nil
}

// checkParentSymlinks проверяет родительские компоненты пути.
func checkParentSymlinks(path string) error {
	return checkParentSymlinksAs(path, geteuid())
}

// resolveReadTarget выбирает цель чтения с учётом правила симлинков:
// под root симлинк запрещён, не-root цель разыменовывается.
func resolveReadTarget(fileName string) (string, error) {
	if err := checkParentSymlinks(fileName); err != nil {
		return "", err
	}
	fi, err := os.Lstat(fileName)
	if err != nil {
		return "", err
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		if !allowSymlinkWrite(geteuid()) {
			return "", fmt.Errorf("config %q: refusing to follow symlink as root",
				fileName)
		}
		target, err := filepath.EvalSymlinks(fileName)
		if err != nil {
			return "", err
		}
		return target, nil
	}
	return fileName, nil
}

// openRegularRead открывает путь один раз (без TOCTOU Lstat->Open) и
// проверяет обычный файл (аудит AUD-2-10/-12).
func openRegularRead(fileName string) (*os.File, os.FileInfo, error) {
	if err := checkParentSymlinks(fileName); err != nil {
		return nil, nil, err
	}
	fi, err := os.Lstat(fileName)
	if err != nil {
		return nil, nil, err
	}
	target := fileName
	if fi.Mode()&os.ModeSymlink != 0 {
		if !allowSymlinkWrite(geteuid()) {
			return nil, nil, fmt.Errorf(
				"config %q: refusing to follow symlink as root", fileName)
		}
		target, err = filepath.EvalSymlinks(fileName)
		if err != nil {
			return nil, nil, err
		}
	}
	f, err := openReadNoFollow(target)
	if err != nil {
		return nil, nil, err
	}
	st, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, nil, err
	}
	if !st.Mode().IsRegular() {
		_ = f.Close()
		return nil, nil, fmt.Errorf("config %q is not a regular file", fileName)
	}
	if st.Size() > maxConfigReadBytes {
		_ = f.Close()
		return nil, nil, fmt.Errorf("config %q is too large", fileName)
	}
	return f, st, nil
}

// statRegularConfig проверяет, что путь ведёт к обычному файлу, через
// open-дескриптор (без гонки Lstat->Open).
func statRegularConfig(fileName string) (os.FileInfo, error) {
	f, fi, err := openRegularRead(fileName)
	if err != nil {
		return nil, err
	}
	_ = f.Close()
	return fi, nil
}

// ReadRegularLimited читает обычный файл с жёстким пределом размера
// (аудит AUD-2-12). Используется genconf и внутренними путями.
func ReadRegularLimited(fileName string, maxBytes int64) ([]byte, error) {
	if maxBytes <= 0 {
		maxBytes = maxConfigReadBytes
	}
	f, fi, err := openRegularRead(fileName)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if fi.Size() > maxBytes {
		return nil, fmt.Errorf("config %q is too large", fileName)
	}
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("config %q is too large", fileName)
	}
	return data, nil
}

// readRegularConfig читает файл конфигурации только если это обычный
// файл (защита от зависания на FIFO и OOM на устройстве), через один
// дескриптор (аудит AUD-2-10).
func readRegularConfig(fileName string) ([]byte, os.FileInfo, error) {
	f, fi, err := openRegularRead(fileName)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxConfigReadBytes+1))
	if err != nil {
		return nil, nil, err
	}
	if int64(len(data)) > maxConfigReadBytes {
		return nil, nil, fmt.Errorf("config %q is too large", fileName)
	}
	return data, fi, nil
}

// isNotExist - errors.Is(err, os.ErrNotExist).
func isNotExist(err error) bool { return errors.Is(err, os.ErrNotExist) }

// EOF: "pathsafe.go"
