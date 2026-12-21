// File: "atomicwrite.go"

/*
atomicwrite - это микропакет для атомарного сохранения файла
*/
package atomicwrite

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// AtomicWrite производит атомарное сохранение файла
//
//	filename - имя файла
//	data - данные
//	perm - заданные права доступа
func AtomicWrite(filename string, data []byte, perm os.FileMode) error {
	if err := validateTarget(filename); err != nil {
		return err
	}

	// Получаем директорию целевого файла
	dir := filepath.Dir(filename)
	base := filepath.Base(filename)

	// Создаем временный файл в ТОЙ ЖЕ директории (это критично для атомарного os.Rename)
	tmpFile, err := os.CreateTemp(dir, base+"-atomic-*.tmp")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpName := tmpFile.Name()

	// Гарантируем удаление временного файла, если что-то пойдет не так
	defer func() {
		if err != nil {
			_ = tmpFile.Close()
			_ = os.Remove(tmpName)
		}
	}()

	// Записываем данные во временный файл
	if _, err = tmpFile.Write(data); err != nil {
		return fmt.Errorf("failed to write to temp file: %w", err)
	}

	// Сохраняем владельца/группу существующего файла best-effort (аудит
	// AUD-CT-03): иначе под root новый файл получил бы root:root.
	// Делается ДО Chmod и Close (f.Chown на закрытом файле — ErrClosed).
	preserveOwner(tmpFile, filename)

	// Выставляем нужные права доступа (после chown: он может сбросить биты)
	if err = tmpFile.Chmod(perm); err != nil {
		return fmt.Errorf("failed to chmod temp file: %w", err)
	}

	// Сбрасываем кэш ОС на физический диск
	if err = tmpFile.Sync(); err != nil {
		return fmt.Errorf("failed to sync temp file: %w", err)
	}

	// Закрываем файл перед переименованием (особенно важно для Windows)
	if err = tmpFile.Close(); err != nil {
		return fmt.Errorf("failed to close temp file: %w", err)
	}

	// Повторная проверка цели перед rename (TOCTOU, аудит AUD-2-33).
	if err = validateTarget(filename); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	// Атомарно заменяем целевой файл временным
	if err = os.Rename(tmpName, filename); err != nil {
		return fmt.Errorf("failed to rename temp file to destination: %w", err)
	}
	// fsync каталога — устойчивость переименования при сбое питания.
	syncDir(dir)

	return nil
}

// EOF: "atomicwrite.go"

// validateTarget отвергает симлинк и не-обычный файл, а под root —
// симлинки в родительской цепочке (аудит AUD-2-33).
func validateTarget(filename string) error {
	if filename == "" {
		return fmt.Errorf("atomicwrite: empty target path")
	}
	if os.Geteuid() == 0 {
		parts := strings.Split(filepath.Clean(filename), string(filepath.Separator))
		prefix := ""
		if filepath.IsAbs(filename) {
			prefix = string(filepath.Separator)
		}
		for i := 0; i < len(parts)-1; i++ {
			if parts[i] == "" || parts[i] == "." {
				continue
			}
			cur := filepath.Join(prefix, filepath.Join(parts[:i+1]...))
			fi, err := os.Lstat(cur)
			if err != nil {
				if os.IsNotExist(err) {
					break
				}
				return fmt.Errorf("atomicwrite: lstat %q: %w", cur, err)
			}
			if fi.Mode()&os.ModeSymlink != 0 {
				return fmt.Errorf("atomicwrite: parent %q is a symlink", cur)
			}
		}
	}
	fi, err := os.Lstat(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("atomicwrite: lstat %q: %w", filename, err)
	}
	if fi.Mode()&os.ModeSymlink != 0 || !fi.Mode().IsRegular() {
		return fmt.Errorf("atomicwrite: %q is not a regular file", filename)
	}
	return nil
}
