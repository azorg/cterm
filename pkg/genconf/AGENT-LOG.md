# AGENT-LOG — журнал ИИ-агента (pkg/genconf)

До 2026-12-13 файл назывался `ChangeLog.ai` (ai-rnd D-09/D-16, playbook E).


2026.12.21 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (Audit-2 AUD-2-10/12, баги 0071/0073): force-запись через
   временный файл (atomicFileWriter, без O_TRUNC/симлинков), чтение Apply через
   yconf.ReadRegularLimited. Тесты пакета.

2026.12.18 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (Audit-1 AUD-1-06, баг 0038): Open — атомарный O_EXCL и
   отказ перезаписи не-regular файлов вместо гонки os.Stat/os.OpenFile.
2026.12.02 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ПЕРЕМЕЩЕНО: internal/genconf -> pkg/genconf (TD-064): механизм
   --genconf/--mkconf/--updateconf нужен cterm и другим приложениям вне
   internal. Импорты (в т.ч. 25 потребителей), Makefile и README
   обновлены; поведение не менялось.

2026.11.30 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (план 0064): --no-comments для шаблона и файлов
   конфигурации. genconf.go - Docs(noComments bool) (yconf.NoComments()
   либо confdoc.Docs), EmitWith(w, format, conf, docs) (Emit делегирует
   с confdoc.Docs - прежние вызовы и тесты не менялись); file.go -
   FileAction.NoComments (в Apply выключает комментарии из
   документации; Docs==nil по-прежнему означает confdoc.Docs).
 * ТЕСТЫ: nocomments_test.go - EmitWith/Docs (YAML без комментариев,
   JSON не зависит), FileAction: --mkconf без комментариев,
   --updateconf сохраняет пользовательский и не добавляет новых.

2026.11.19 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО: комментарии ключей YAML из doc-комментариев Go-структур
   конфигурации (общая схема cnet/legacy-project, pkg/yconf + tools/confdocs).
   FileAction получил поле Docs (nil - брать общую таблицу
   internal/confdoc.Docs), Apply использует yconf.RewriteCommented/
   MigrateCommented; Emit для YAML - yconf.MarshalYAMLCommented.
   Итог: --mkconf/--updateconf и --genconf-yaml пишут YAML с
   пояснениями к ключам, существующие комментарии пользователя не
   меняются; JSON - без комментариев (их там не бывает).
 * Документация полей больше не дублируется в doc/config/ вручную:
   источник истины - doc-комментарии структур, таблица генерируется
   `make confdocs` (tools/confdocs), свежесть проверяет
   `make confdocs-check`, полноту - TestDocsComplete в internal/confdoc.

2026.11.16 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО: FileAction (--mkconf/--updateconf/--backup) и FilePath -
   общий механизм управления существующим файлом конфигурации для csshd
   и клиентских апплетов. --mkconf -> yconf.Rewrite (значения приводятся
   к текущей конфигурации, комментарии/порядок/неизвестные ключи
   сохраняются), --updateconf -> yconf.Migrate (только новые ключи).
 * FilePath: явный -f/-F, иначе найденный <base>.{yaml,yml,json} в
   заданных каталогах, иначе первый доступный для записи каталог;
   каталог создаётся с правами DIR_MODE.
 * Apply/Write: сообщают, изменился ли файл; диагностика yconf (slog) на
   время CLI-действия подавляется, результат - в stderr вызывающего.
 * ТЕСТЫ: file_test.go (действия, .bak, конфликт флагов, выбор пути).
2026.10.23 [ПТ] (модель deepseek-v4.1-flash, opencode)
 * ИЗМЕНЕНО: Target стал алиасом flagoptional.Flag (pkg/flagoptional);
   собственная реализация String/Set/IsBoolFlag удалена, Requested
   использует Enabled(), Select - Enabled()/Value(). Поведение:
   --genconf-yaml (stdout, Value=""), --genconf-yaml=true/"false" -
   литеральные имена файлов, а не выключение опции.

2026.10.16 [ПТ] (модель z-ai/glm-5.3-flash, opencode)
 * ИЗМЕНЕНО: Emit больше НЕ выводит шапку-комментарий (удалены writeHeader
   и NewHeader; сигнатура Emit(w, f, conf)). Шаблон --genconf-yaml теперь
   без комментариев - чистые значения по умолчанию (round-trip-safe, как
   и JSON). Обновлены вызовы (csshd, keygen, ssh/scp/sftp) и тесты
   (Test_Genconf_Emit_YAML_NoComments, csshd Test_Genconf_YAML).

2026.10.16 [ПТ] (модель big-pickle, opencode)
 * ДОБАВЛЕНО: пакет internal/genconf - общий механизм генерации шаблона
   конфигурации по опциям --genconf-yaml/--genconf-json (план 0014).
   Формат: Format (FormatYAML/FormatJSON), String, ParseFormat.
   Target - flag.Value - фильтр --genconf-*[=FILE] (""/ "-" = stdout);
   Requested, Select(yaml,json) (взаимоисключение -> ErrConflicting,
   отсутствие -> ErrNoneRequested). Open(path,force) (stdout через
   nopCloser; существующий файл без force -> ErrFileExists; права
   yconf.FILE_MODE). Emit(w,f,header,conf) - YAML с шапкой-комментарием
   (#), JSON (indent 2) без шапки; writeHeader, NewHeader(app). Тесты
   genconf_test.go (разбор формата, разбор флагов, Select, round-trip
   YAML с шапкой, JSON без шапки, Open stdout/файл, права файла).