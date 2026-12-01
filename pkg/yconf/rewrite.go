// File: "rewrite.go"

package yconf

import (
	"fmt"
)

// Rewrite записывает конфигурацию cfg в существующий файл, сохраняя
// комментарии YAML, порядок ключей и неизвестные ключи.
//
// Отличие от Migrate:
//   - Migrate только ДОБАВЛЯЕТ отсутствующие ключи, а заданные
//     значения не трогает (файл - источник истины);
//   - Rewrite приводит файл к cfg: значения существующих ключей
//     заменяются значениями из cfg (обычно это дефолты + файл +
//     env + флаги, то есть итоговая конфигурация), отсутствующие
//     ключи добавляются, неизвестные ключи остаются как были.
//     Комментарии пользователя сохраняются (кроме комментариев
//     ВНУТРИ заменяемых списков/секций - они относятся к старым
//     значениям).
//
// Нет файла или он пуст - поведение Write; JSON - значения
// заменяются/добавляются, неизвестные ключи сохраняются (комментариев
// в JSON нет, порядок ключей - алфавитный). Запись атомарная, права и
// владелец файла сохраняются; backup=true - копия `<файл>.bak`.
func Rewrite(cfg any, fileName string, backup bool) error {
	return RewriteCommented(cfg, fileName, backup, nil)
}

// RewriteCommented - Rewrite, где значения и (для новых ключей)
// комментарии берутся из конфигурации в памяти, а комментарии
// пользователя сохраняются (см. DocComments).
func RewriteCommented(cfg any, fileName string, backup bool,
	docs DocComments) error {

	return WithLock(fileName, func() error {
		return rewriteLocked(cfg, fileName, backup, docs)
	})
}

// rewriteLocked - Rewrite без блокировки (вызывается под WithLock).
func rewriteLocked(cfg any, fileName string, backup bool,
	docs DocComments) error {

	if IsJSON(fileName) {
		return updateExisting(cfg, fileName, backup, nil,
			func(data []byte) ([]byte, int, error) {
				return rewriteJSON(cfg, data)
			})
	}
	return updateExisting(cfg, fileName, backup, docs,
		func(data []byte) ([]byte, int, error) {
			defaults, err := marshalYAML(cfg, docs)
			if err != nil {
				return nil, 0, fmt.Errorf(
					"rewrite: marshal config: %w", err)
			}
			return rewriteYAML(data, defaults)
		})
}

// EOF: "rewrite.go"
