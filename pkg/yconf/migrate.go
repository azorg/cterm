// File: "migrate.go"

package yconf

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
)

// Migrate - обновление существующего файла конфигурации.
//
// Зачем: после смены версии программы в конфигурации появляются новые
// ключи. Нужно, чтобы они появились В ФАЙЛЕ (их видно и можно
// изменить), но уже заданные значения, комментарии пользователя,
// порядок ключей, форматирование и неизвестные ключи остались как
// были. Полная перезапись (Write) этого не умеет: она маршалит
// структуру и теряет комментарии, порядок и чужие ключи.
//
// Правила (одинаковые для YAML и JSON):
//   - файла нет или он пуст - поведение Write (создание);
//   - недостающие ключи из cfg (обычно это конфигурация по
//     умолчанию) добавляются со своими значениями;
//   - УЖЕ ЗАДАННЫЕ значения не заменяются значениями из cfg, даже
//     если те отличаются: файл - источник истины для пользователя;
//   - отсутствующие НЕПУСТЫЕ последовательности не добавляются:
//     их отсутствие - осознанный выбор пользователя (например,
//     отключенные консоли/прокси), а не «незаданное значение»;
//     пустые списки добавляются (они ничего не меняют);
//   - вложенные отображения (секции) добавляются целиком, если
//     секции в файле нет; существующие секции дополняются;
//   - результат обязан снова читаться как конфигурация и быть
//     полным (повторный Migrate ничего не добавляет) - иначе ошибка
//     и файл не меняется;
//   - запись атомарная (temp + rename, fsync), права файла
//     сохраняются (по умолчанию FILE_MODE);
//   - резервная копия `<файл>.bak` делается только при backup=true:
//     бэкап - осознанное действие, а не побочный эффект.
//
// YAML: разбор в дерево go.yaml.in/yaml/v3 (комментарии, стиль, якоря
// и номера строк), затем хирургическая вставка ТЕКСТА новых ключей в
// исходник - старые строки не переписываются. Если файл использует
// flow-style (или CRLF), вставка невозможна: файл переписывается
// целиком с сохранением значений и комментариев (форматирование
// нормализуется, пишется предупреждение).
//
// JSON: разбор в map[string]json.RawMessage (значения сохраняются
// дословно), рекурсивное добавление отсутствующих ключей. Порядок
// ключей при записи становится алфавитным (в JSON он не семантичен).
func Migrate(cfg any, fileName string, backup bool) error {
	return MigrateCommented(cfg, fileName, backup, nil)
}

// MigrateCommented - Migrate, где новые ключи добавляются вместе с
// комментариями из документации Go-структур конфигурации (см.
// DocComments).
//
// Комментарии берутся из docs для тех ключей, которых в файле ещё нет:
// уже заданные ключи остаются со своими (пользовательскими)
// комментариями - файл по-прежнему источник истины. Если файла нет или
// он пуст, он создаётся целиком - со всеми комментариями.
func MigrateCommented(cfg any, fileName string, backup bool,
	docs DocComments) error {

	return WithLock(fileName, func() error {
		return migrateLocked(cfg, fileName, backup, docs)
	})
}

// migrateLocked - Migrate без блокировки (вызывается под WithLock).
func migrateLocked(cfg any, fileName string, backup bool,
	docs DocComments) error {

	if IsJSON(fileName) {
		return updateExisting(cfg, fileName, backup, nil,
			func(data []byte) ([]byte, int, error) {
				return migrateJSON(cfg, data)
			})
	}
	return updateExisting(cfg, fileName, backup, docs,
		func(data []byte) ([]byte, int, error) {
			defaults, err := marshalYAML(cfg, docs)
			if err != nil {
				return nil, 0, fmt.Errorf(
					"migrate: marshal defaults: %w", err)
			}
			return mergeYAML(data, defaults)
		})
}

// updateExisting - общий путь Migrate/Rewrite: проверить файл,
// применить apply (YAML или JSON), при необходимости сделать бэкап и
// записать результат атомарно, сохранив права и владельца.
//
// docs используются при создании файла (файла нет или он пуст): он
// пишется целиком, со всеми комментариями.
func updateExisting(cfg any, fileName string, backup bool,
	docs DocComments, apply func(existing []byte) (out []byte,
		changed int, err error)) error {

	if fileName == "" {
		slog.Error("update config file fail", "err",
			ErrEmptyFileName)
		return ErrEmptyFileName
	}
	info, err := os.Stat(fileName)
	if errors.Is(err, os.ErrNotExist) {
		return WriteCommented(cfg, fileName, docs)
	}
	if err != nil {
		slog.Error("update config file fail", "err", err,
			"fileName", fileName)
		return err
	}
	if info.IsDir() {
		err = fmt.Errorf("config %q is a directory", fileName)
		slog.Error("update config file fail", "err", err)
		return err
	}
	data, err := os.ReadFile(fileName)
	if err != nil {
		slog.Error("read config file fail", "err", err,
			"fileName", fileName)
		return err
	}
	// Пустой файл - это «файла нет»: пишем конфигурацию целиком.
	if len(bytes.TrimSpace(data)) == 0 {
		return WriteCommented(cfg, fileName, docs)
	}

	out, changed, err := apply(data)
	if err != nil {
		slog.Error("update config file fail", "err", err,
			"fileName", fileName)
		return err
	}
	if changed == 0 {
		slog.Debug("update config file: nothing changed",
			"fileName", fileName)
		return nil
	}
	if backup {
		uid, gid, hasOwner := fileOwner(info)
		if err = writeAtomicAs(fileName+".bak", data,
			info.Mode().Perm(), uid, gid, hasOwner); err != nil {
			slog.Error("backup config file fail", "err", err,
				"fileName", fileName)
			return err
		}
	}
	if err = writeAtomic(fileName, out, info.Mode().Perm()); err != nil {
		slog.Error("write config file fail", "err", err,
			"fileName", fileName)
		return err
	}
	slog.Info("config file updated", "fileName", fileName,
		"changed", changed, "bytes", len(out))
	return nil
}

// writeAtomic пишет файл атомарно: временный файл в том же каталоге,
// fsync и rename; права - mode (по умолчанию FILE_MODE), владелец и
// группа - как у существующего файла (иначе - как получится).
//
// Символьные ссылки сохраняются: запись идёт в цель ссылки, а не
// заменяет саму ссылку. Запись в не-regular файлы (устройства, FIFO,
// каталоги) отклоняется. Расширенные атрибуты (xattrs/ACL/SELinux-
// метки) при замене файла не переносятся.
func writeAtomic(fileName string, data []byte, mode os.FileMode) error {
	return writeAtomicAs(fileName, data, mode, 0, 0, false)
}

// allowSymlinkWrite сообщает, допустимо ли следование симлинку при
// записи конфигурации (аудит AUD-CT-02): под root запись через симлинк
// в контролируемом пользователем каталоге позволяла бы заменить
// произвольный файл; fail-closed.
func allowSymlinkWrite(euid int) bool { return euid != 0 }

// resolveWriteTarget возвращает путь, по которому можно безопасно
// делать атомарную замену (temp+rename).
//
// rename заменяет сам файл по пути, поэтому запись в symlink заменила
// бы ссылку обычным файлом, а запись в устройство/FIFO - само
// устройство. Ссылка разыменовывается (запись идёт в цель), специальные
// файлы не принимаются: fail-closed лучше потери устройства или
// управляемой ссылки на конфигурацию.
func resolveWriteTarget(fileName string) (string, error) {
	fi, err := os.Lstat(fileName)
	if err != nil {
		if os.IsNotExist(err) {
			return fileName, nil
		}
		return "", err
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		if !allowSymlinkWrite(os.Geteuid()) {
			return "", fmt.Errorf(
				"config %q: refusing to write through symlink as root",
				fileName)
		}
		target, err := filepath.EvalSymlinks(fileName)
		if err != nil {
			return "", fmt.Errorf(
				"config %q: resolve symlink: %w", fileName, err)
		}
		fi, err = os.Stat(target)
		if err != nil {
			return "", err
		}
		if !fi.Mode().IsRegular() {
			return "", fmt.Errorf(
				"config %q: target %q is not a regular file",
				fileName, target)
		}
		return target, nil
	}
	if !fi.Mode().IsRegular() {
		return "", fmt.Errorf(
			"config %q is not a regular file", fileName)
	}
	return fileName, nil
}

// writeAtomicAs - writeAtomic с явным владельцем (hasOwner).
// Нужен бэкапу: <файл>.bak - это копия существующего файла, и он
// должен быть того же владельца/группы, иначе под sudo бэкап
// окажется root:root и будет недоступен пользователю сервиса.
func writeAtomicAs(fileName string, data []byte, mode os.FileMode,
	uid, gid int, hasOwner bool) error {
	if mode == 0 {
		mode = FILE_MODE
	}
	target, err := resolveWriteTarget(fileName)
	if err != nil {
		return err
	}
	dir := filepath.Dir(target)
	tmp, err := os.CreateTemp(dir, ".yconf-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()
	// Владелец и группа: rename создаёт файл от текущего процесса, и
	// при записи под sudo получается root:root. Если файл принадлежал
	// другому пользователю (например, сервис), потерял бы к нему
	// доступ. Переносим владельца best-effort (нужен root): явно
	// заданного (бэкап) или от существующего файла (миграция/запись).
	if !hasOwner {
		if fi, serr := os.Stat(target); serr == nil {
			uid, gid, hasOwner = fileOwner(fi)
		}
	}
	if hasOwner {
		if oerr := setOwner(tmp, uid, gid); oerr != nil {
			slog.Debug("write config file: keep owner failed",
				"fileName", fileName, "err", oerr)
		}
	}
	// chmod - после chown: chown может сбросить биты режима.
	if err = tmp.Chmod(mode); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err = tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err = tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, target)
}

// EOF: "migrate.go"
