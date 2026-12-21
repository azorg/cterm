// File: "fileio.go"

package cterm

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// maxConfigReadBytes - предел чтения файлов конфигурации/тем/состояния.
const maxConfigReadBytes = 4 << 20

// pathComponents разбирает путь БЕЗ лексического сворачивания "..":
// иначе filepath.Abs скрывает обход через <symlink>/.. (аудит AUD-2-09).
func eachPathComponent(path string, fn func(prefix string) error) error {
	if path == "" {
		return nil
	}
	vol := filepath.VolumeName(path)
	rest := path[len(vol):]
	abs := strings.HasPrefix(rest, string(filepath.Separator))
	parts := strings.Split(rest, string(filepath.Separator))
	prefix := vol
	if abs {
		prefix += string(filepath.Separator)
	}
	var stack []string
	for _, p := range parts {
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
		if err := fn(cur); err != nil {
			return err
		}
	}
	return nil
}

// checkParentsNoSymlink проверяет родительские компоненты пути при
// euid == 0 (включая отсутствие ошибок Lstat кроме ErrNotExist). Путь
// разбирается БЕЗ filepath.Abs/Clean: <symlink>/.. не должен схлопываться
// до проверки (аудит AUD-2-09).
func checkParentsNoSymlink(path string, euid int) error {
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
			if os.IsNotExist(lerr) {
				continue
			}
			return fmt.Errorf("path %q: lstat %q: %w", path, cur, lerr)
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("path %q: parent %q is a symlink", path, cur)
		}
	}
	return nil
}

// ReadRegularLimited читает обычный файл с ограничением размера, не
// следуя по симлинку под root и не блокируясь на FIFO (аудит AUD-2-10/-12).
func ReadRegularLimited(path string, maxBytes int64) ([]byte, error) {
	if path == "" {
		return nil, fmt.Errorf("empty path")
	}
	if maxBytes <= 0 {
		maxBytes = maxConfigReadBytes
	}
	if err := checkParentsNoSymlink(path, os.Geteuid()); err != nil {
		return nil, err
	}
	target := path
	fi, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		if os.Geteuid() == 0 {
			return nil, fmt.Errorf("path %q: refusing to follow symlink as root", path)
		}
		target, err = filepath.EvalSymlinks(path)
		if err != nil {
			return nil, err
		}
	}
	f, err := openReadNoFollow(target)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, fmt.Errorf("path %q is not a regular file", path)
	}
	if st.Size() > maxBytes {
		return nil, fmt.Errorf("path %q too large (%d > %d)", path, st.Size(), maxBytes)
	}
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("path %q too large", path)
	}
	return data, nil
}
