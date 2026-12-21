# AGENT-LOG — журнал ИИ-агента (pkg/yconf)

До 2026-12-13 файл назывался `ChangeLog.ai` (ai-rnd D-09/D-16, playbook E).


2026.12.21 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (Audit-2 AUD-2-09/10/12/13/38, баги 0070/0071/0073/0074/0099):
   raw-walk компонентов пути без filepath.Abs (закрыт <symlink>/..), fail-closed
   на ошибках Lstat; openRegularRead одним дескриптором O_NOFOLLOW|O_NONBLOCK,
   f.Stat IsRegular и лимит; O_NONBLOCK/IsRegular для lock_unix; LockFileEx и
   reparse-point для Windows; ReadRegularLimited для genconf. Тесты
   `audit_ext2_test.go`.

2026.12.18 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (Audit-1 AUD-1-06, баг 0038): pathsafe.go — проверка
   родительских симлинков под root, O_NOFOLLOW для .lock, IsRegular до
   чтения, O_EXCL в genconf. Тесты `audit_ext1_test.go`,
   `audit_fifo_linux_test.go`.
2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ДОКУМЕНТИРОВАНО (TD-062/TD-063): гигиена маркеров Go-файлов - маркер
   `// EOF:` добавлен (92 файла) или приведён к концу файла с верным
   именем (34 файла). Код и поведение не менялись. Файлы:
   comments_test.go, diff.go, preview.go.

2026.11.19 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО: комментарии ключей YAML из doc-комментариев Go-структур
   конфигурации - yconf.DocComments/TypeDoc, комментарии ставятся на
   узлы КЛЮЧЕЙ дерева go.yaml.in/yaml/v3 (decorateYAML), поэтому
   Migrate/Rewrite добавляют их только новым ключам, а комментарии
   пользователя сохраняются. Функции: WriteCommented,
   WriteYAMLCommented, ShowYAMLCommented, MigrateCommented,
   RewriteCommented, PreviewMigrateCommented, MarshalYAMLCommented
   (текст в свой io.Writer - для шаблонов --genconf).
 * ПОДДЕРЖКА: вложенные структуры/указатели, последовательности,
   массивы, отображения, inline-поля; комментарий поля - по имени
   Go-поля, при отсутствии - doc-комментарий типа значения.
 * ИСПРАВЛЕНО: файл, в котором ТОЛЬКО комментарии пользователя (ни
   одного ключа), раньше давал "parse YAML: EOF" на Migrate/Rewrite
   (найдено при синхронизации с legacy-project, 2026.11.19). Теперь такой
   файл считается «нет данных»: конфигурация дописывается после
   комментариев, шапка пользователя остаётся выше ключей
   (isEmptyYAML/appendYAMLDefaults).
 * ТЕСТЫ: comments_test.go - TestWriteCommentedYAML (вложенность,
   inline, списки, JSON), TestWriteCommentedNoDocs (байт-в-байт как
   без docs), TestMigrateCommented (идемпотентность, комментарий
   пользователя сохранён), TestRewriteCommented,
   TestPreviewMigrateCommented, TestMarshalYAMLCommented,
   TestCommentsOnlyFile, TestCommentsOnlyNoNewline; покрытие 91.9%.

2026.11.19 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * СИНХРОНИЗАЦИЯ с проектом cnet (эталон pkg/yconf,
   doc/ai/plans/0065.plan-conf-comments.txt): перенесены целиком
   comments.go/comments_test.go, diff.go, lock*.go, preview*.go и
   обновлены doc.go/migrate.go/rewrite.go/yconf.go.
 * ДОБАВЛЕНО: комментарии ключей YAML из doc-комментариев Go-структур
   конфигурации - yconf.DocComments/TypeDoc, WriteCommented,
   WriteYAMLCommented, ShowYAMLCommented, MigrateCommented,
   RewriteCommented, PreviewMigrateCommented. Прежние функции
   делегируют с docs=nil (поведение не меняется).
 * Зависимостей не добавлено: go.yaml.in/yaml/v3 в go.mod уже есть.
 * Проверено: `go test -race ./pkg/yconf/` - ok.

2026.11.16 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * СИНХРОНИЗАЦИЯ с проектом cnet: код, тесты, doc.go и Makefile пакета
   приведены к единому виду; README генерируются в каждом проекте,
   ChangeLog.ai ведётся отдельно.
 * ПЕРЕНЕСЕНО в cnet: decodeYAML/ErrDecodePanic (паника декодера YAML
   превращается в ошибку) и регресс Test_Read_DecoderPanic.
 * ПЕРЕНЕСЕНО из cnet: тесты явных WriteYAML/WriteJSON, чтения
   отсутствующего JSON и ошибок кодирования этих функций.
 * ДОБАВЛЕНО (в обоих проектах): атомарная запись разыменовывает
   symlink (пишет в цель, не заменяет ссылку) и отклоняет специальные
   файлы (устройства, FIFO, каталоги); тесты symlink/dangling/non-regular.
   xattrs/ACL/SELinux-метки при замене файла не переносятся - отмечено в
   документации пакета.
 * ТЕСТЫ: покрытие 94.9%, все экспортируемые функции - 100%.

2026.11.16 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ПЕРЕНОС из проекта cnet: Migrate/Rewrite и атомарная запись.
 * ДОБАВЛЕНО: Migrate(cfg, fileName, backup) - обновление существующего
   YAML/JSON-конфига: отсутствующие ключи добавляются со значениями из
   cfg, заданные значения, комментарии YAML, порядок и неизвестные ключи
   сохраняются; нет файла/пустой файл - поведение Write.
 * ДОБАВЛЕНО: Rewrite(cfg, fileName, backup) - приведение файла к cfg
   (значения заменяются, недостающие ключи добавляются) с сохранением
   комментариев YAML, порядка и неизвестных ключей.
 * ДОБАВЛЕНО: WriteYAML/WriteJSON (явный формат), атомарная запись
   (temp+rename, fsync), сохранение прав и владельца файла; backup=true -
   <файл>.bak, ошибка бэкапа отменяет запись.
 * YAML: дерево go.yaml.in/yaml/v3 (комментарии/стиль/строки),
   хирургическая вставка текста новых ключей; fallback на перезапись
   дерева для flow-style/CRLF; отказ (файл не меняется) на
   мульти-документ/дубликаты/не-mapping корень/битый YAML.
 * JSON: миграция/перезапись через map[string]json.RawMessage (числовые
   литералы сохраняются дословно), неизвестные ключи сохраняются.
 * СОХРАНЕНО: защита Read от паники декодера (ErrDecodePanic, баг 0133).
 * ТЕСТЫ: migrate_*.go, rewrite_*.go (создание, комментарии, якоря,
   кавычки, вложенные секции, CRLF, flow-style, права/владелец, бэкап,
   ошибки, идемпотентность). Тест ошибки записи переведён с /dev/full
   на цель-каталог: после перехода на атомарную запись (temp+rename)
   запись в /dev/full под root заменила бы устройство обычным файлом.

2026.11.13 [ПТ] (модель AI-ассистент, pi) <AI/pi>
 * УСИЛЕНЫ ТЕСТЫ (мутационный прогон, план 0053/P3): pkg/yconf
   76.92% -> 88.46%. Добавлены: граница IsYAML/IsJSON (имя ровно
   ".yaml"/".json", регистр), ошибка КОДИРОВАНИЯ Write для YAML и JSON
   (канал в конфиге) и ошибка записи (/dev/full, ENOSPC). Остальные
   живые мутанты эквивалентны (ветка логирования closeFile).

2026.11.13 [ПТ] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0133): паника стороннего YAML-декодера
   (goccy/go-yaml v1.19.2, nil-deref на "network:\n ports: !00 00")
   роняла процесс при загрузке конфигурации. Разбор вынесен в
   decodeYAML с recover: возвращается ErrDecodePanic. Регресс:
   Test_Read_DecoderPanic + seed фаззера csshd/testdata/fuzz.
