// File: "preview.go"

package yconf

// Предпросмотр миграции конфигурации без записи (P2.7): --dry-run
// печатает unified diff, --check завершается кодом 1, если файл
// отстал от текущей версии программы (CI).

import (
	"bytes"
	"errors"
	"fmt"
	"os"
)

// PreviewMigrate возвращает обновлённое содержимое файла, число
// добавленных ключей и признак «файла нет» (тогда out — полная
// конфигурация, как её записал бы Migrate).
//
// Файл не меняется: ни запись, ни бэкап, ни логи об изменении.
// Ошибка разбора/валидации возвращается как есть.
func PreviewMigrate(cfg any, fileName string) (out []byte, changed int,
	missing bool, err error) {

	return PreviewMigrateCommented(cfg, fileName, nil)
}

// PreviewMigrateCommented - PreviewMigrate с комментариями ключей из
// DocComments: предпросмотр совпадает с тем, что записал бы
// MigrateCommented (иначе --dry-run/--check показывали бы файл без
// комментариев).
func PreviewMigrateCommented(cfg any, fileName string,
	docs DocComments) (out []byte, changed int, missing bool,
	err error) {

	if fileName == "" {
		return nil, 0, false, ErrEmptyFileName
	}
	info, statErr := os.Stat(fileName)
	if errors.Is(statErr, os.ErrNotExist) {
		data, merr := marshalYAML(cfg, docs)
		if merr != nil {
			return nil, 0, false, fmt.Errorf(
				"preview: marshal defaults: %w", merr)
		}
		return data, countLines(data), true, nil
	}
	if statErr != nil {
		return nil, 0, false, statErr
	}
	if info.IsDir() {
		return nil, 0, false, fmt.Errorf(
			"config %q is a directory", fileName)
	}
	data, rerr := os.ReadFile(fileName)
	if rerr != nil {
		return nil, 0, false, rerr
	}
	// Пустой файл - «файла нет»: полная конфигурация.
	if len(bytes.TrimSpace(data)) == 0 {
		out, merr := marshalYAML(cfg, docs)
		if merr != nil {
			return nil, 0, false, fmt.Errorf(
				"preview: marshal defaults: %w", merr)
		}
		return out, countLines(out), true, nil
	}
	if IsJSON(fileName) {
		out, changed, err = migrateJSON(cfg, data)
		return out, changed, false, err
	}
	defaults, merr := marshalYAML(cfg, docs)
	if merr != nil {
		return nil, 0, false, fmt.Errorf(
			"preview: marshal defaults: %w", merr)
	}
	out, changed, err = mergeYAML(data, defaults)
	return out, changed, false, err
}

// countLines - число непустых строк (для «файл создаётся целиком»).
func countLines(data []byte) int {
	n := 0
	for _, line := range bytes.Split(data, []byte("\n")) {
		if len(bytes.TrimSpace(line)) != 0 {
			n++
		}
	}
	return n
}

// EOF: "preview.go"
