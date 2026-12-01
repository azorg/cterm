// File: "doc.go"

/*
confdoc - комментарии ключей YAML из документации Go-структур
конфигурации.

Пакет не содержит логики: docs_gen.go генерируется tools/confdocs из
doc-комментариев полей структур conf-пакетов (internal/client, csshd,
cterm) и передаётся в pkg/yconf, который расставляет комментарии в
YAML при записи конфигурации.

Зачем отдельный пакет: таблица комментариев нужна и механизму
--genconf/--mkconf/--updateconf (internal/genconf), и TUI (cterm), а
импортировать их самих нельзя (цикл: genconf и cterm работают с
конфигурацией). Здесь только данные, зависимость - одна:
pkg/yconf.

Перегенерация после правки doc-комментария поля в исходниках:

	make confdocs           # перезаписать docs_gen.go
	make confdocs-check     # проверить свежесть (расхождение = ошибка)

Полнота таблицы (нет забытого пакета в CONFDOC_DIRS) проверяется
тестом TestDocsComplete в этом пакете.
*/
package confdoc

// EOF: "doc.go"
