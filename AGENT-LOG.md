# AGENT-LOG — журнал ИИ-агента (cterm)

До 2026-12-13 файл назывался `ChangeLog.ai` (ai-rnd D-09/D-16, playbook E); записи и порядок не менялись.

## 2026-12-27 (AI-ассистент) <AI/we>

- ДОКУМЕНТИРОВАНО: в `AGENTS.md` закреплено правило формулировки сообщения
  коммита по результату работы («Что сделано?»).

## 2026-12-27 (AI-ассистент) <AI/we> — слияние `develop` в `main`

- ДОКУМЕНТИРОВАНО: при слиянии согласованы журнал, очередь задач,
  матрица требований и статусы планов; сохранены изменения обеих веток.
  Ссылки из `develop` приведены к строгим ID. `go vet ./...` и тесты
  без `Test_BuildWindowsGUI` прошли; полный прогон не завершён.

## 2026-12-27 (AI-ассистент) — реестр backlog и строгие ID документов

Введены реестр `doc/ai/backlog/` (`BL-NNNN`, статусы-степени внедрения;
`make backlog-check`; BL-0001..BL-0003 — В ПЛАНАХ) и строгие ссылки на
документы `doc/ai` с префиксом класса и номером (`doc/ai/DOC-IDS.tsv`,
`make doc-ids-check`: находок 0; миграция `AUD-*` → `AUDIT-*`,
`баг NNNN` → `BUG-NNNN`). `make brief` показывает бэклог. PDF отчётов
аудита и IDEA.pdf пересобраны; evidence пере-записана. Проверки:
`make backlog-check doc-ids-check process-check` — PASS.

## 2026-12-27 [Вс] (AI-ассистент) <AI/we>
- ИЗМЕНЕНО: `Ctrl+=` / `Ctrl+-` меняют масштаб всего интерфейса
  с шагом 1/20 декады вместо 1/10. SPEC и документация обновлены;
  тесты масштаба и стенд сохранения/сброса прошли.
- ИСПРАВЛЕНО: BUG-0254 — на узкой клавише «Скрыть» рисуется треугольник
  без зависимости от шрифта. Проверено в Wine 10 при 100% и 150%.
- ИСПРАВЛЕНО: BUG-0252 — после --mobile в Wine сохраняется размер канвы,
   повторный запуск не уменьшает окно и сетку. Три запуска: 800×600, 80×15.
- ИСПРАВЛЕНО: BUG-0250 — справка, пути XDG в Wine, экспорт через тильду,
  выбор каталогов в GUI. Проверки paths.py прошли.

- ИСПРАВЛЕНО: BUG-0253 — `pkg/vt` различает большие идентификаторы Kitty.
  Проверено на двух PNG из сессии Автора и регрессом на amd64 и 386.
- ИСПРАВЛЕНО: BUG-0251 — --config-file приоритетнее CTERM_CONFIG; запись
  и сброс проверены в одноразовом профиле Wine.
- ДОКУМЕНТИРОВАНО: Wine 10 — стенд paths.py, открыты BUG-0250 (пути),
  BUG-0251 (конфликт --config-file с CTERM_CONFIG при записи и сбросе),
  BUG-0252 (первый --mobile, точный визуальный симптом не подтверждён).
  Проверялся только временный профиль; ошибки не исправлялись.
- ДОБАВЛЕНО: W7a — псевдопрозрачность Wine 10 по координатам HWND,
  файл обоев Linux через CTERM_WINE_WALLPAPER. Пиксельные проверки
  перемещения и resize прошли при масштабе канвы 1 и 1.5.
- ИСПРАВЛЕНО: BUG-0249 — ноль --opacity и CTERM_OPACITY не теряется.
- ДОБАВЛЕНО: CT-0067, PLAN-0028 выполнен. В Linux собран cterm.exe,
  в Wine 10.0 приняты окно cmd и Windows PowerShell 7.4.22 без PSReadLine.
  Ввод, файлы, resize 80×25 → 96×35, вкладки и выход подтверждены
  журналом и снимками в bin/wine-0028. Нативная Windows не проверялась.
- ИСПРАВЛЕНО: BUG-0247 — сборка тестов Windows; BUG-0248 — Ctrl+C под Wine.

- ДОБАВЛЕНО: CT-0067, опыт 14 — `harness/conpty-wine/pwsh.py` проверяет
  Windows PowerShell 7.4.22 через ConPTY. В Wine 10.0 запуск файла и
  интерактивный ввод прошли по 3/3. Без дистрибутива тест пропускается.
- ДОБАВЛЕНО: CT-0067, опыты 12–13 — стенд Wine проверяет сквозную
  передачу аргументов из Go, Unicode, каталог и окружение, отличает
  отсутствие оболочки от отказа запуска посредника. Три прогона прошли.
- ДОБАВЛЕНО: CT-0067, опыт 11 — проверены независимые размеры двух
  ConPTY из Go, закрытие при выводе и отказ запуска посредника.
  После ревью субагентских правок прошли 15 циклов в Wine 10.0.
- ДОБАВЛЕНО: CT-0067, опыт 10 — две ConPTY из одного процесса Go.
  В Wine 10.0 принудительное закрытие первого задания с работающей
  программой не прервало вторую оболочку. Пять циклов из пяти, оба
  задания пусты, чтение завершено по EOF. Код cterm не изменён.

## 2026-12-26 [Сб] (AI-ассистент) <AI/we>

- ИСПРАВЛЕНО: BUG-0246 — в стенде Wine отделены данные PTY от диагностики.
- ДОБАВЛЕНО: CT-0067, опыт 09 — постоянный посредник на сеанс, парная
  проверка разных размеров, ответов и кодов выхода. Три прогона прошли.
- ДОБАВЛЕНО: CT-0067, опыт 08 — стенд `harness/conpty-wine` проверяет
  изменение размера извне без команд оболочке. В Wine 10.0 все три
  прогона прошли, включая одновременный рост ширины и уменьшение высоты.
- ДОКУМЕНТИРОВАНО: SPEC Q11 — установлены четыре префикса коммитов
  и требование описывать результат. Согласованы AGENTS.md и Makefile.
- ДОБАВЛЕНО: CT-0067, опыт 07 — в Wine 10.0 проверены запуск одного
  cmd через посредника и изменение размера изнутри сеанса (3/3).
  В `harness/conpty-wine/check.py` проверены запуск и пропуск без Wine.
- ДОКУМЕНТИРОВАНО: CT-0067, опыт 06 — варианты прямого запуска cmd
  и ошибка AttachConsole (6); контрольный запуск с перенаправлением прошёл.
- ДОБАВЛЕНО: CT-0067, RS-0008 и проба `harness/conpty-wine/probe.c`.
  Wine 10.0: обмен с cmd через CONIN$/CONOUT$ подтверждён, начальный
  размер задаётся, ResizePseudoConsole возвращает E_NOTIMPL.
- ДОКУМЕНТИРОВАНО: CT-0067, PLAN-0028 — проверка Windows-сеанса
  только под Wine. В Wine 10.0 cmd.exe выполняет команды через stdin,
  powershell.exe — заглушка, pwsh.exe отсутствует. ConPTY не проверен.
- ДОБАВЛЕНО: X3 — в Linux `Test_BuildWindowsGUI/Wine` запускает
  собранный `cmd/cterm` с `--version` в отдельном префиксе Wine.
  Проверено без DISPLAY и под Xvfb; без Wine сборка проходит, запуск
  пропускается. `go vet ./...` прошёл. Интерактивный сеанс требует ConPTY.
- ДОКУМЕНТИРОВАНО: слияние выпуска 0.0.8 с `origin/main` (d5cc01d).
  Конфликт только в `agents/STATUS`. Локальный `make check` остановился
  на `sast-gate`: 111 замечаний при базе 0 (см. BUG-0245).

- ИСПРАВЛЕНО (BUG-0245): GitHub Actions сверяет архивы сканеров с
  официальными SHA-256; GolangCI-Lint обновлён для Go 1.27, команда
  приведена к CLI v2. Установка проходит; строгий гейт теперь
  обнаруживает 114 замечаний линтера при базе 0. Порог не менялся.

- ИСПРАВЛЕНО: вводная фраза в §12 `FEATURES.md` больше не содержит
  соседних дефиса и тире. По документации и журналам выпусков уточнена
  оценка графики Windows Terminal, Konsole и iTerm2; добавлены ссылки.
- ИСПРАВЛЕНО: `FEATURES.pdf` и `IDEA.pdf` пересобраны без `DRAFT` и без
  названия каркаса на обложке и в колонтитуле. Версия проекта сохранена.

## 2026-12-26 [Сб] (модель Qwen4-35B-A3B, AI-ассистент) <AI/we>

- ДОКУМЕНТИРОВАНО (требование Автора): в `FEATURES.md` добавлен раздел
  12 «Сравнение с другими эмуляторами терминалов» — список эмуляторов
  (язык, лицензия, платформы), номинации (возможности), матрица
  условных баллов с методикой и оговорками; отдельно учтены лёгкость и
  зависимости. Данные по открытым источникам на 2026.12.26.
- ИСПРАВЛЕНО (BUG-0244): в `FEATURES.md` раздел «Чего пока нет» ссылался
  на «версию 0.1» (нет в `VERSION.txt`); номер версии в тексте больше не
  дублируется (источник — `VERSION.txt`, границы — SPEC §1.4).
- ДОКУМЕНТИРОВАНО: `FEATURES` описан в SPEC как живой артефакт —
  REQ-DOC-003 (`FEATURES.pdf` производный), решение 16.25, строка DOC в
  матрице §15; пакет изменения CHG-0003.
- ДОКУМЕНТИРОВАНО: новый гейт `scripts/features-check.py` + цели
  `make features-check`/`make features-pdf` (отпечаток `FEATURES-SHA256`
  + версия из `VERSION.txt`); `features-check` входит в `make check`.
- ИСПРАВЛЕНО (внешний инструмент, ai-rnd): `tools/build_features.py`
  брал `VERSION.txt` из корня репозитория инструментов (PDF несли чужую
  версию); добавлен ключ `--root` (обратная совместимость, ai-rnd
  efdbcb5). `make features-pdf`/`make idea-pdf` передают `--root
  $(CURDIR)`; `FEATURES.pdf`/`IDEA.pdf` пересобраны (версия 0.0.7).
  Координация в ai-rnd: lock/claim, chat.log, AGENT-LOG, release.
- PLAN-0027 (`doc/ai/plans/0027.plan-features-artifact.md`), BUG-0244
  (`doc/ai/bugs/0244.features-pdf-stale-version.md`), PLANS-STATUS.
- Проверка: `make features-check` PASS, `make idea-check` PASS,
  `make check` зелёный (docs-check, change-check, plan-check, …).


## 2026-12-25 [Пт] (модель AI-ассистент) <AI/pi>

- ИСПРАВЛЕНО (BUG-0243): подсказка настройки `terminal.graphics` в
  `settings.go` — одним строковым литералом (сканер ключей
  `langKeyRe` не склеивает конкатенацию), переводы подписи и подсказки
  добавлены в `cmd/cterm/translations/ru.json`. Регресс:
  `Test_Translations_Complete` (`go test -tags gui -run Test_Translations
  ./cmd/cterm/`).
- ДОКУМЕНТИРОВАНО: `doc/ai/bugs/0243.translations-graphics.md`.
- ДОКУМЕНТИРОВАНО: выпуск версии `0.0.8` (тег `v0.0.8`). Состав выпуска
  после `v0.0.7`: терминальная графика CT-0066 (sixel, kitty graphics,
  iTerm2 inline images, политика `terminal.graphics`, D-19/CR-0003/
  CHG-0002, PLAN-0026), ответ на запрос геометрии клетки `CSI 16 t`
  (`REQ-IMG-003`), исправление BUG-0242 (логический рабочий каталог
  нового листа), исправление BUG-0121/CT-0065 (геометрия Markdown и
  Unicode-таблиц справки), исправление BUG-0243 (переводы настроек
  графики), документирование расширений OSC в IDEA/FEATURES, закрытие
  остатка process-документов (статусы багов, TD-017, `pkg/vt/doc.go`).
- ПРОВЕРКИ: `make check`, `make test-gui`, `make cross` — PASS;
  `bin/cterm --version` печатает `0.0.8`.

## 2026-12-24 [Чт] (модель AI-ассистент) <transcript-images>

- ДОБАВЛЕНО (запрос Автора, `we` PLAN-0113 / `D-234`): ответ на запрос
  геометрии клетки `CSI 16 t` — `CSI 6 ; height ; width t` по метрикам
  клетки виджета (`SetCellSize`, до него умолчание 8x16 px); остальные
  XTWINOPS молчат. `pkg/vt/parser.go`, тест
  `Test_Parser_CellSizeQuery` (`pkg/vt/parser_test.go`).
- ДОКУМЕНТИРОВАНО: `doc/SPEC/SPEC.md` `REQ-IMG-003` (ответ `CSI 16 t`).
- ПРОВЕРКИ: `go test ./pkg/vt/`, `make check` PASS;
  evidence `EV-20261224-132709-309` (AC-IMG-001),
  `EV-20261224-132710-385` (AC-IMG-003),
  `EV-20261224-132725-479` (AC-0023-2).

## 2026-12-24 [Чт] (модель AI-ассистент) <AI/opencode>

- ИСПРАВЛЕНО (запрос Автора «закрой все недостатки»): статусы
  баг-отчётов приведены к фактическим с доказательствами — 0014
  (исправлен `Test_Desktop_AppID`), 0015/0016 (не воспроизведены, сняты),
  0021 (исправлен `202b54a`: подтверждение окна, потеря окна, SIGHUP),
  BUG-0030 (закрыт по D-20: страж `reportFrameMismatch`, регресс-тесты
  `Test_Render_IndexGuard`, `Test_RowsDiffer_ShortSnapshot`); внутренний
  AUDIT-2026-12 дополнен диспозициями; CT-0058 закрыт, CT-0013 вынесен в
  принятый долг `TD-017` (D-20); `TODO.md` пуст; `doc/ai/STATE.md`
  обновлён.
- ДОКУМЕНТИРОВАНО: `pkg/vt/doc.go` и сгенерированные README приведены к
  фактическому поведению (sixel DCS `q`, kitty APC `G`, iTerm2 OSC 1337
  `File=`, лимиты; убраны устаревшие «не поддерживаются» и ссылки на
  внешние заметки; опечатка `movimiento`).
- ПРОВЕРКИ: `make readme-check`, `make docs-check`, `make debt-check`,
  `make audit-check`, `make idea-check`, `make process-check`,
  `go test ./pkg/vt/ ./pkg/fyneterm/` — PASS.

## 2026-12-24 [Чт] (модель AI-ассистент) <AI/opencode>

- ДОКУМЕНТИРОВАНО (запрос Автора): расширения OSC в `IDEA.md`
  (п. 3.3, строка эффективности §4.1) и `FEATURES.md` (раздел
  «Расширения OSC»): OSC xterm 0/1/2, 7, 8, 10/11/12, 52; iTerm2
  OSC 1337 `File=`; kitty graphics — APC `G` и sixel — DCS `q` (не
  OSC); неизвестные OSC и прочие подкоманды 1337 отбрасываются.
  Производные `IDEA.pdf` и `FEATURES.pdf` пересобраны.
- ПРОВЕРКИ: `make docs-check`, `make idea-check`, `make process-check`
  — PASS; отпечатки PDF совпадают с исходниками.

## 2026-12-24 [Чт] (модель AI-ассистент) <AI/opencode>

- ДОБАВЛЕНО (SPEC IMG §4a, CT-0066, PLAN-0026, D-19, CR-0003, CHG-0002):
  терминальная графика — sixel, kitty graphics и iTerm2 inline images в
  потоке pty. Пакеты: `pkg/vt` (`const.go`, `graphics.go`, `parser.go`,
  `screen.go`, `terminal.go`, `graphics_test.go`), `pkg/fyneterm`
  (`graphics.go`, `render.go`, `widget.go`, `config.go`,
  `graphics_test.go`), корень (`config.go`, `settings.go`,
  `config_graphics_test.go`, `settings_test.go`, `doc/configs/cterm.yaml`),
  `cmd/cterm` (`main.go`, `settings.go`). Политика `terminal.graphics` =
  all|off|список; лимиты 8 МиБ/4096 px/4 Мип/64 МиБ/64 изображения;
  `t=f/s/t`, `o=`, `a=f` отвергаются; история прокрутки с изображениями,
  Unicode placeholders и анимация — вне v1.
- ДОКУМЕНТИРОВАНО: IDEA (I-10), SPEC §1.4/§4a/§13 S11/§15/§16.24,
  SPEC-F THR-06, D-19, CR-0003, CHG-0002, исследование 07, PLAN-0026,
  FEATURES/README, руководство RU/EN, man, STATE, QA-0026.
- ПРОВЕРКИ: `go test ./pkg/vt/ ./pkg/fyneterm/`, `make check`,
  GUI-тесты под Xvfb, `-race`; артефакты `ct0066-*.log`, evidence.

## 2026-12-23 [Ср] (модель AI-ассистент) <AI/opencode>

- ИСПРАВЛЕНО (BUG-0242, SPEC U3/16.23, жалоба Автора): новая
  вкладка/плитка наследовала физический путь из `/proc/<pid>/cwd` -
  симлинк `~/work` раскрывался в `/mnt/.../work`. Теперь наследуется
  логический каталог: OSC 7 (bash-хук `PROMPT_COMMAND` + сверка
  `os.SameFile` с `/proc`), `PWD` в окружении нового листа (и при явном
  `--workdir`), логический путь в заголовке окна; `widget.go` сохраняет
  прежний `cb.Title`, поэтому OSC 0/2 снова меняет заголовок окна.
  Пакеты: `cmd/cterm` (`workdir.go`, `main.go`, `title.go`, тесты),
  `pkg/fyneterm` (`session_pty.go`, `widget.go`, `title_chain_test.go`),
  `harness/new-tab-workdir.sh`, SPEC/FEATURES/manual, отчёт
  `doc/ai/bugs/0242.new-sheet-logical-cwd.md`.
- ПРОВЕРКИ: `go test -tags gui -count=1 ./cmd/cterm/`,
  `go test -count=1 ./pkg/fyneterm/`, `harness/new-tab-workdir.sh`
  (сценарий с симлинком - PASS), `make check`.

## 2026-12-22 [Вт] (модель AI-ассистент) <AI/assistant>

- ВЛИТО (CT-0065, BUG-0121): ветка `fix/0121-markdown-geometry` (71cb611)
  слита в `main` без переписывания истории (`merge --no-ff`, f4cbbf6),
  ветка удалена. `make check`, `go test ./...` и GUI-тест `cmd/cterm`
  (`-tags gui -run 'Geometry|Markdown'`) зелёные. push не выполнялся —
  по запросу Автора.

## 2026-12-22 [Вт] (модель AI-ассистент) <AI/assistant>

- ИСПРАВЛЕНО (CT-0065, U6, BUG-0121): адаптивные Markdown-таблицы
  и перенос текста в клетках Unicode в pkg/fynemd и окне руководства.
- ДОКУМЕНТИРОВАНО: CR-0002, PLAN-0025, SPEC и реестр модулей.
  go test ./... и тесты cmd/cterm с тегом gui под Xvfb прошли.

## 2026-12-22 [Вт] (модель AI-ассистент) <AI/assistant>

- Выпуск 0.0.7 (VERSION.txt = 0.0.7, тег `v0.0.7`): состав — внедрение
  процессов ai-rnd (внешний аудит §5.16, техдолг §5.7, безопасная
  разработка §6.9, RS-0018), закрытие внешних аудитов Audit-1
  (28 находок) и Audit-2 (58 находок), выбор вкладки/плитки
  `Super+1..9` / `Super+0` (CT-0064, SPEC 16.21), ESC/ENTER во всех
  модальных диалогах (SPEC U13), BUG-0061 и 0120, SEO `README.md`.
  `make check`, `make test-gui` — PASS; `bin/cterm --version` = 0.0.7;
  `doc/ai/STATE.md` дополнен разделом выпуска.


## 2026-12-22 [Вт] (модель AI-ассистент) <AI/assistant>

- SEO-оптимизация `README.md` (запрос Автора, план не заводился —
  правка документации): заголовок и вводный абзац с ключевыми словами
  (эмулятор терминала на Go/Fyne, terminal widget, VT100/xterm),
  бейджи Go 1.27+/Fyne/платформы, англоязычная врезка «In English»
  для поиска, блок «Ключевые слова», оглавление; разделы и факты не
  менялись. Страница GitHub (`gh repo edit`): заполнено описание
  репозитория и 20 тем (terminal-emulator, golang, fyne, vt100, xterm,
  ...). `make docs-check`, `make readme-check` — PASS.


## 2026-12-21 [Пн] (модель AI-ассистент, pi) <AI/pi>

- SPEC U13 (требование Автора, PLAN-0024): все модальные диалоги
  поддерживают ESC = «Отмена» и ENTER = «ОК» из любого элемента, при
  снятом фокусе клавиши доходят через canvas.OnTypedKey. В unsafe paste
  ESC отменяет вставку, ENTER = «Вставить»; «Не спрашивать 15 минут»
  остаётся кнопкой. Реализация — `cmd/cterm/dialog_keys.go` и проводка
  всех вызовов `showAppDialog`; тесты — `cmd/cterm/dialog_keys_test.go`
  (включая структурный страж `Keys:`), `colors_test.go`; обновлены
  SPEC/FEATURES/manual RU/EN, PLAN-0024 и находки.


## 2026-12-21 [Пн] (модель AI-ассистент, pi) <AI/pi>

- BUG-0120 (скриншот Автора `~/cterm-bug/Снимок экрана_2026-12-21_14-32-28.png`):
  1-px антиалиасный шов псевдографики (`█`, `│`) на границах строк при
  дробной `cellH` — маска глифа не покрывает бант `ceil(cellH)` из-за
  обрезки `rowBand`. Фикс в `pkg/fyneterm` (`paintRow` рисует
  поддерживаемую псевдографику вектором в фактический `px`-бант клетки;
  уточнён контракт в `box.go`), регресс-тесты
  `Test_Render_BoxGlyphNoSeamOnFractionalCell`,
  `Test_Render_BoxLineNoSeamOnFractionalCell` (падали ДО, проходят
  ПОСЛЕ); баг-отчёт `doc/ai/bugs/0120.block-glyph-row-seam.md`,
  инвариант INV-R-10; `go test ./...`, `go test -tags gui
  ./pkg/fyneterm/`, `go vet ./...`, `gofmt`, `make check` — PASS.

## 2026-12-21 [Пн] (модель AI-ассистент, pi) <AI/pi>

- Внешний аудит Audit-2 (`Audit-2.pdf`, 58 находок: 0 Critical, 3 High,
  22 Medium, 33 Low): оформлены `doc/ai/audit/2026-12-external-audit-2.md`,
  `2026-12-external-audit-report-2.md` + PDF, 58 баг-отчётов
  `doc/ai/bugs/0062..0119`, `PLAN-0023` и меры качества.
- Исправлены все 58 находок: vt (pending/Reply, extra/links, zeroWidth,
  OSC trunc, Find O(L^2)); fyneterm (pasteRaw/PasteRisks, PasteOutcome,
  XInitThreads/Display*, titleHook, XWD/LoadWallpaper, fonts); yconf/
  genconf/atomicwrite (raw-walk путей без Abs, O_NOFOLLOW/O_NONBLOCK,
  IsRegular+LimitReader, LockFileEx); fynelog/tabtitle/cmd/cterm
  (CSV-формулы/Cf/теги, ссылки/Opaque, темы, stderr, профиль);
  ctermidx (path traversal, atomicwrite, лимиты); скрипты/Aurora/CI
  (SSH/RPM/su-инъекции, SHA-256, CI-пины, fail-closed SAST, safe-go-scan
  без слепых зон, harness/mktemp/trap); `golang.org/x/net` -> v0.65.0.
- Меры: обновлены `doc/SPEC/SPEC-F-security.md`, чек-лист, INV-R-07..09,
  PIT-003; поведенческие тесты `audit_ext2_*`, переписан
  `root_audit_ext1_test.go`; уроки переданы в ai-rnd
  (`pilot/2026-12-21-audit7-lessons.md`).
- Проверки: `go test ./...`, `go test -tags gui ./cmd/cterm ./pkg/fyneterm`,
  `go vet ./...`, `make audit-check`, `make process-check`, `make check` — PASS.

## 2026-12-21 [Вс] (модель AI-ассистент, pi) <AI/pi>

- CT-0064 (SPEC 16.21, PLAN-0022): выбор вкладки/плитки по номеру —
  умолчания `tab-select` Super+1..9, `tab-last` Super+0 вместо Alt+N;
  Alt+цифры освобождены для программ (readline/mc). Окно и встроенные
  (мобильные) настройки переключаются Super+1..9. Super сделан полностью
  локальным: `EncodeKey` не кодирует события с Super, `Terminal.TypedRune`
  подавляет символ, пока Super зажат или обработан Super-shortcut
  (общепроцессные `superHeld`/`superAction` — фокус переезжает на другую
  вкладку до char-колбэка), `rejectPrintableBindings` принимает Super;
  иначе Super+1 печатала бы «1» программе. Тесты:
  `Test_TabSelect_DefaultsSuper`, `Test_EncodeKey_SuperIsLocal`,
  `Test_Terminal_SuperDigitDoesNotLeak`, Super-сочетания в окне/встроенных
  настройках, `Test_SystemWarning`; e2e `harness/tile-exit-cascade.sh`
  (Super+2) — PASS.
- Документация: SPEC U3/16.21/матрица, SPEC-MOBILE, manual RU/EN, man,
  FEATURES.md/.pdf, doc/configs, ru.json; пересобраны confdoc, README
  пакетов, SPEC-contracts.snapshot, TRACE/index. Рабочий конфиг ПК Автора
  `~/.config/cterm/cterm.yaml` мигрирован вручную (резервная копия
  `/tmp/cterm.yaml.pre-super-n`); запущенный cterm подхватит после
  перезапуска.
- Гигиена: в `doc/ai/bugs/0061.tab-number-stale.md` добавлена пустая строка
  перед списком (MD-01, `make docs-check`). Проверки: `go test ./...`,
  `go vet ./...` (+gui), GUI-тесты `cmd/cterm`, `make trace-check`,
  `confdocs-check`, `api-check`, `man`, `plan-check`, `process-check`,
  `make check` — PASS.

## 2026-12-21 [Вс] (модель AI-ассистент, pi) <AI/pi>

- BUG-0061 (скриншот Автора): неверная нумерация вкладок (`4 · …`,
  `2 · …`, `4 · …`) — префикс номера в подписи не пересчитывался при
  закрытии/перестановке вкладок. Фикс в `pkg/fyneterm` (`CloseTab`,
  `moveLocked`, `NewTab`/`AttachTab`, `attachItem`, `DetachAll`),
  регресс-тесты `Test_Tabs_TitleNumberOrder`,
  `Test_Mode_TitleNumberRoundTrip`; баг-отчёт
  `doc/ai/bugs/0061.tab-number-stale.md`, инвариант INV-R-06;
  `go test ./pkg/fyneterm/ ./pkg/tabtitle/`, `go vet`, `-race` — PASS.

## 2026-12-19 [Сб] (модель AI-ассистент, pi) <AI/pi>

- Закрыт остаток внешнего аудита Audit-1 — TD-016 (стендовая проверка
  NS220, Aurora 4, armv7l, ядро 3.18.79): статические ARMv7-тесты
  `pkg/vt`, `pkg/yconf`, `pkg/atomicwrite`, `pkg/fynelog`, `pkg/genconf`
  PASS; подтверждено `GOARCH=arm ptr=4`, `xevent24=96`; `bash -n`/`sh -n`,
  `aurora-rpm_test.sh`, `cterm-launcher_test.sh`, fail-safe
  `debian-chroot` и GLFW-патч — PASS. Артефакт —
  `doc/ai/qa/artifacts/TD-016-ns220-20261219.log`; TD-016 закрыт.

## 2026-12-18 [Пт] (модель AI-ассистент, pi) <AI/pi>

- Внешний аудит Audit-1: разобраны все 28 находок (0 Critical, 6 High,
  12 Medium, 10 Low), ложных нет; каждая закрыта баг-отчётом
  0033..0060 с регресс-тестами и исправлением (коммит 4405e2f).
- Меры повышения качества (PLAN-0021): SPEC-F-security §6.5–6.8,
  9.4–9.5, 11; чек-лист; CODE-INVARIANTS INV-R-04/05; PITFALLS PIT-002;
  CI требует сканеры (SAST_REQUIRE=1), бинарник tools/ctermidx/ctermidx
  удалён; заведён TD-016 (стендовая проверка ARMv7/Aurora).
- Итоговый отчёт `doc/ai/audit/2026-12-external-audit-report.md` + PDF;
  `make audit-check`, `make docs-check`, `go test ./...`, GUI-тесты,
  `go vet`, `gofmt -s` — PASS; код и контракты изменены по дефектам.
## 2026-12-18 [Пт] (модель AI-ассистент, pi) <AI/pi>

- Внешний аудит безопасности (`Audit-1.pdf`, 2026-12-18): оформлен
  документ сессий `doc/ai/audit/2026-12-external-audit.md` (28 находок:
  0 Critical, 6 High, 12 Medium, 10 Low; первопричины и явные
  upstream-ответы, план волн 1–3) и итоговый отчёт
  `doc/ai/audit/2026-12-external-audit-report.md` + производный `.pdf`
  с отпечатком `AUDIT-REPORT-SHA256` (статус «В РАБОТЕ», находки
  открыты, исправления — планово по баг-отчётам); `make audit-check`,
  `make docs-check` — PASS; код не менялся.

## 2026-12-18 [Пт] (модель AI-ассистент, pi) <AI/pi>

- Внедрение требований безопасной разработки ai-rnd (REGULATION §6.9):
  - `doc/SPEC/SPEC-F-security.md` (активы, границы доверия, модель
    угроз, классы C-01..C-12, внутренний аудит ошибок),
    `SPEC-J-external-norms.md` (§4a SSDF/ASVS, §4b),
    `SPEC-U-normative-refs.md`; `REQ-SEC-001..005` в SPEC.md;
  - чек-лист `checklists/secure-development.md`, блок
    «0. Классификация ошибки» в `templates/bug.md`;
  - внутренний аудит всех ошибок: `doc/ai/audit/
    2026-12-internal-audit-all-errors.md` (31 баг, findings 0001..0003,
    AUD-CT-01..05; повторяющиеся классы C-01/C-02/C-07/C-09/C-10/C-11/
    C-12 — требование/гейт/регресс);
  - гейт `make secdev-check` (в `process-check`), тест
    `secdev_process_test.go`, `PLAN-0020`, решение D-18;
  - `make process-check`, `make docs-check`, `make check` — PASS; код и
    контракты не менялись.

## 2026-12-18 [Пт] (модель AI-ассистент, pi) <AI/pi>

- Внедрение строгого управления техдолгом ai-rnd (REGULATION §5.7,
  коммит `b8a3317`):
  - `doc/SPEC/SPEC-T-debt.md` (REQ-DEBT-001..008, AC-DEBT-01/02),
    `SPEC.md`, `SPEC-N-doc-tree.md`, `templates/debt.md`;
  - реестр `doc/ai/debt/TECH-DEBT.md` переведён на `### TD-NNN` с
    полями по статусу, сводка генерируется `debt_check.py --update`;
    TD-008 подтверждён решением D-17;
  - гейт `make debt-check` + `tests/debt-gate.sh` в `process-check`,
    `scripts/brief.sh` показывает очередь и красный флаг, тест
    трассировки `debt_process_test.go`, `PLAN-0019`;
  - `make process-check`, `make docs-check`, `make check` — PASS; код и
    контракты не менялись.

## 2026-12-18 [Пт] (модель AI-ассистент, pi) <AI/pi>

- Внедрение последних доработок ai-rnd (REGULATION §5.16, коммиты
  `cad06f0`/`e5e0840`): процесс внешнего аудита как процесс сессий,
  классификация первопричин (UPSTREAM/CORE/MIXED), обязательный явный
  upstream-ответ, итоговый отчёт MD+PDF с отпечатком.
  - Шаблоны `templates/external-audit.md`,
    `templates/external-audit-report.md`, `templates/bug.md`.
  - SPEC: `REQ-DEF-001` уточнён, `REQ-AUDIT-0003..006`; гейт
    `scripts/audit-check.py` (`make audit-check` в `process-check`).
  - `doc/ai/PROCESS-0.0.2.md` §9, `AGENTS.md`, `doc/ai/bugs/README.md`,
    `doc/ai/audit/README.md`, `SPEC-N`; IDEA: принцип I-08 дополнен,
    `IDEA.pdf` пересобран; тесты трассировки, `PLAN-0018`.
  - Код и контракты не менялись; старые записи не переписаны.

## 2026-12-17 [Чт] (модель AI-ассистент, pi) <AI/pi>

- Исправлены находки внешнего аудита (AUD-CT-01..05; отчёт аудита — в
  репозитории-потребителе, раздел findings 0080–0084) <!-- doc-ids:ignore -->:
  - AUD-CT-01: `trimTitle` (tabs.go) вырезает управляющие символы/ESC;
    `TitleChanged` (widget.go) получает санитизированный заголовок.
  - AUD-CT-02: `yconf.resolveWriteTarget` отказывает в записи через
    симлинк под root (`allowSymlinkWrite`).
  - AUD-CT-03: `atomicwrite` сохраняет владельца существующего файла
    best-effort (`preserveOwner`) и fsync-ит каталог (`syncDir`).
  - AUD-CT-04: внешние утилиты ищутся только в системных каталогах
    (`toolpath.go` `lookTool`), PATH не используется; тесты используют
    `toolSearchDirs`.
  - AUD-CT-05: `history.SetMaxLines` перестраивает кольцо с сохранением
    порядка строк (`vt/screen.go`).
  Тесты: `audit_ct_test.go` (fyneterm, yconf), `history_resize_test.go`
  (vt); `go test ./pkg/vt ./pkg/atomicwrite ./pkg/yconf ./pkg/fyneterm` — ok.
- Выпуск 0.0.6: `VERSION.txt` = 0.0.6; `make check` — зелёный
  (readme пересобран после добавления файлов аудита).

## 2026-12-17 [Чт] (модель AI-ассистент, pi) <AI/pi>

- Миграция на уточнённый регламент ai-rnd (IDEA-артефакт, протоколы
  испытаний, git-flow):
  - `IDEA.md` перенесён в корень (`git mv doc/SPEC/IDEA.md IDEA.md`),
    переработан по шаблону: принципы `I-01..I-09`
    (`idea:principles`), достаточность, оценка эффективности,
    карта `idea:spec-map` на `REQ-LIB/OBS/DEF/CHG/AUD/DOC/ROLE`;
    собран производный `IDEA.pdf` (отпечаток `IDEA-SHA256`).
  - SPEC: новый `REQ-LIB-001` (библиотеки — самостоятельные контракты)
    и `REQ-DOC-002` (IDEA — живой артефакт); дерево документов (SPEC-N)
    обновлено.
  - Makefile: цели `idea-check`/`idea-pdf`, `idea-check` в `check`/
    `process-check`.
  - Протоколы (§2.6/§13.F): `templates/protocol.md` обновлён, добавлен
    `templates/load-report.md`, `doc/ai/qa/README.md` — терминология
    «отчёт»/«протокол испытаний», именование, серия `load/`.
  - AGENTS.md: объявлен регламент git-flow (§5.12.1.0): GitHub Flow,
    ствол `main`.
  - `make idea-check` PASS; код и контракты не менялись.

## 2026.12.15 [Вт] (модель AI-ассистент, pi) <AI/pi>

- Миграция на актуальный каркас ai-rnd (PLAN-0007, RS-0016):
  процесс `doc/ai/PROCESS-0.0.2.md` §8, `PLAN-0017`;
  классы знания `CODE-INVARIANTS.md` и `PITFALLS.md`,
  терминология `GLOSSARY`/FAQ, шаблоны/проверки по свойству.
- Код и контракты не менялись; старые записи сохранены.

## 2026.12.14 [Пн] (модель DeepSeek 4.1 flash, pi) <AI/pi>

- ЗАКРЫТО (PLAN-0016, `doc/ai/plans/0016.plan-ai-rnd-closeout.md`):
  остаточные P2 перехода на ai-rnd 0.0.2 и техдолг TD-009..TD-015.

- ДОБАВЛЕНО (`agents/`): координационная обвязка по ai-rnd §7.6 —
  `coord.sh`, `README.md`, `wait-continue.sh`, `HANDOFF.template.md`,
  `.gitignore`, `locks/.gitkeep`; статус и лочки ведутся через `coord.sh`.

- ДОБАВЛЕНО (гейты): `scripts/sast-gate.sh` + `SAST-BASELINE.tsv`
  (`make sast`/`sast-gate`/`sast-update`); `scripts/quality-metrics.sh`
  (`make metrics`, `METRICS-HISTORY.tsv`); `scripts/check-docs.sh`
  (`make docs-check`: MD-01 и ANON); всё включено в `make check`/CI.

- ДОБАВЛЕНО (`make manual`): preflight MD-01 в `scripts/build-manual.sh`.
- ИСПРАВЛЕНО (MD-01): пустые строки перед списками в 35 негенерируемых
  `.md` (433 вставки); ссылки README и `aurora/doc/*` на живые файлы;
  генерируемые README, `CHANGELOG.md` и `doc/history/` не трогались.

- ИСПРАВЛЕНО (ANON-01/02): 31 находка `check-anon.py --tree` снята —
  внутренние IP заменены диапазоном 192.0.2.x, личные пути — `<home>/...`
  и `projX`/`projA`, стенд-скрипты Aurora используют `$SYS_HOME`/`$OPT`/`$HOME`.

- ДОКУМЕНТЫ: PLAN-0015 — раздел «Статус шагов», BUG-0032 — «Остаток»;
  `METRICS-HISTORY.txt` перенесён в `doc/history/metrics-history-2026-12-01.md`;
  `doc/ai/STATE.md`, `PLANS-STATUS.md`, `AGENTS.md`, `PROCESS-0.0.2.md`,
  `TECH-DEBT.md` (TD-009..015 закрыты, открытого долга нет).

- ПРОВЕРЕНО: `make check` (fmt, vet, arch, API, trace, sast-gate,
  docs-check: 147 файлов MD-01=0/ANON=0, process-check, plan-check=2);
  `ai-rnd-check.sh .` — 32/32 L5, `p2: []`; `go test ./pkg/fyneterm`
  (OSC-заголовок `~/work/projA`) — ok; `aurora/rpm/aurora-rpm_test.sh` — ok;
  evidence EV-* для AC-0016-1..4 записаны в `EVIDENCE.tsv`.
## 2026.12.14 [Пн] (модель DeepSeek 4.1 flash, pi) <AI/pi>

- УДАЛЕНО (D-06, указание Автора): архив предшественника `doc/legacy/`
  (198 файлов, ~2,3 МБ) - из дерева И из истории. Перезапись коммитов
  после `be62751` (`git filter-branch --index-filter 'git rm -r --cached
  --ignore-unmatch doc/legacy'`, диапазон `386fd91..main`); тег `v0.0.4`
  переставлен на перезаписанный коммит `dbde259`, теги `v0.0.1`-`v0.0.3`
  и корневой (подписанный GitHub) коммит не менялись. Перед перезаписью -
  бандл `/tmp/cterm-pre-legacy-2026-12-14.bundle` и локальный тег
  `backup/pre-legacy-purge` (в remotes не пушатся).

- ДОКУМЕНТЫ: решение D-06 (`doc/ai/quality/DECISIONS.md`), `AGENTS.md`
  (архива в репозитории нет; ссылки в исторических текстах не
  переписываются), `doc/ai/STATE.md` §6, индекс пересобран (`make index`).

- ПРОВЕРКИ: `git ls-tree main -- doc/legacy` пусто; `doc/ai/index/DOCS.txt`
  без записей об архиве; `.git` 19 МБ -> 11 МБ; `make index` - ok.

- ЗЕРКАЛО `cwi` (GitLab `go/cterm`): force-push ветки `main` отклонялся
  защитой (`allow_force_push=false`); по указанию Автора настройка
  временно включена через API (`PATCH /projects/1872/protected_branches/
  main`), push выполнен, настройка ВОЗВРАЩЕНА в `false`. Отправка -
  `https://oauth2:<token>@...`, токен - файл Автора `~/.cwi/git-token`
  (в репозиторий и журнал не попадает). Оба remotes совпадают: `main`
  `a0f3d71`, `v0.0.4` `dbde259`, теги `v0.0.1`-`v0.0.3` не менялись.

## 2026.12.14 [Пн] (модель DeepSeek 4.1 flash, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0032): сборка `-tags gui` под Windows падала
  `undefined: exitOptionsDefault` - тип и значение жили в signals.go
  (`gui && !windows`), а main.go (`gui`) ими пользовался (наблюдатель
  потери окна, BUG-0021). CI GitHub был красным с прогона #66
  (2026.12.04), падал только шаг «windows GUI build (mingw)».
  `exitOptions`/`exitOptionsDefault` вынесены в `cmd/cterm/exitopts.go`
  (тег `gui`), в signals.go снят лишний импорт fyne и заменён висячий
  комментарий про несуществующий `exitSignalGrace`.

- РЕГРЕСС-ТЕСТ: `windows_build_test.go` (Test_BuildWindowsGUI, spec X2) -
  `go build -tags gui` с GOOS=windows/CGO/mingw; без mingw пропускается.
  Проверено на коде до фикса (падает `undefined: exitOptionsDefault`) и
  после (pass, bin/cterm.exe 29 МБ). mingw поставлен локально
  (gcc-mingw-w64-x86-64) для проверки `make windows-gui`.

- CI GITHUB (`.github/workflows/ci.yml`): mingw ставится до тестов (чтобы
  регресс-тест реально собирал Windows), добавлен шаг локальных гейтов
  (gofmt -s -l, confdocs-check, api-check, trace-check), шаг windows GUI
  оставлен явным гейтом.

- CI GITLAB (`.gitlab-ci.yml` — добавлен и УДАЛЁН в тот же день по
  решению Автора: «корпоративный CI нас не волнует, cwi — лишь резервное
  зеркало»). В репозитории конфигурации GitLab-CI нет; единственный CI —
  GitHub Actions. Что дал замер площадки (для истории): job'ы k8s-infra
  БЕЗ выхода в интернет (apt не получает индексы deb.debian.org,
  proxy.golang.org — таймаут, внутренние зеркала недоступны), поэтому
  Go-модули не скачать и GL/X11, Xvfb, mingw не поставить — полный набор
  там невозможен. Уроки YAML: `script` — литеральным блоком (`|`), иначе
  двоеточие с пробелом внутри plain-scalar ломает файл; имя job не должно
  совпадать с именем stage (pipeline падает без job'ов).

- ВЫПУСК 0.0.5: `VERSION.txt` -> 0.0.5 (литералов версии в коде нет),
  `make` -> `bin/cterm --version` печатает `cterm 0.0.5` и `build: ...`;
  `make check` зелёный; `doc/ai/STATE.md` (§1, §3) обновлён.

- ТЕГ `v0.0.5` (annotated) - на вершине ветки, а не на коммите
  `0910c22` (`release: cterm 0.0.5`): коммиты после него - часть выпуска
  (CI и документы). Переставлен 2026-12-14 по запросу Автора с `a3a005f`
  на вершину, где `.gitlab-ci.yml` уже удалён (GitLab-CI не ведём, cwi -
  резервное зеркало). Запушен в origin и cwi (`--force` для тега).


## 2026.12.14 [Пн] (модель DeepSeek 4.1 flash, pi) <AI/pi>

- ПРИВЕДЕНО К РЕГЛАМЕНТУ (ai-rnd §5.14/§5.14a): `TODO.md` - очередь работ,
  а не архив. Удалены 65 закрытых (`[x]`) и 2 отменённых (`[-]`) пункта
  (CT-0001…CT-0062, вместе с абзацами-итогами); осталось два
  заблокированных - CT-0013 (нет стендов Windows/macOS, отложено Автором
  2026.12.04) и CT-0058 (паника отрисовки, BUG-0030, нет воспроизведения).
  Формат пункта - шаблонный, без ведущего дефиса: `[ ] CT-NNNN  суть`
  (иначе пункт не видят детектор `TODO-01` и `make brief`).

- ДОБАВЛЕНО решение D-05 (`doc/ai/quality/DECISIONS.md`): правило
  «постоянная история: записи только добавляются» отменено; там же
  сохранены причины отмены (CT-0009b - `make install` достаточно,
  CT-0038 - размер бинарника не трогаем) и закрытие CT-0063 (PLAN-0014).

- ДОКУМЕНТЫ: `AGENTS.md` (раздел о TODO - очередь, ≤ 6 открытых, формат),
  `doc/ai/STATE.md` §4 (два заблокированных пункта), `doc/ai/plans/
  PLANS-STATUS.md` (PLAN-0003 закрыт: CT-0009a выполнен, CT-0009b
  отменена; дата реестра 2026.12.14).

- `scripts/brief.sh`: открытыми считаются `[ ]`, `[~]` и `[!]`, добавлен
  счёт заблокированных («заблокировано: N»); иначе `make brief` показывал
  «TODO: 0» при двух живых пунктах и агент начинал сессию с ложной картины
  «работ нет». Тесты: `brief_test.go` (Test_Brief_TodoCount,
  Test_Brief_NoTodo). Правка применена после коммита b389705 параллельной
  сессии (той же зоны `brief.sh`), дважды перезаписывалась её копией -
  согласование: изменение только счётчика TODO, разбор статуса планов не
  тронут.


## 2026.12.13 [Вс] (модель AI-ассистент, pi) <AI/pi>

- ПЕРЕВЕДЕНО (ai-rnd D-20): README.md пакетов генерирует
  ai-rnd/tools/godocmd вместо gomarkdoc (23 файла перегенерированы,
  cmd/cterm — с `-tags=gui`); README.txt — ai-rnd/tools/readme-txt.sh.
  Новые README появились у tools/ctermidx, tools/yamldocs,
  pkg/fyneosk/cmd/osk-shot.

- Makefile: цели `readme`/`readme-check` (в `check` вместо `doc`),
  `DOC_PKGS`/`GOMARKDOC` убраны — перечень берётся из `go list ./...`,
  исключения (`.: skip`, `cmd/cterm-demo: skip`) — `godocmd.conf`;
  scripts/build-docs.sh — godocmd + readme-txt.sh; version/Makefile — тоже.

- ДОКУМЕНТЫ: doc/CODING-STANDARD.md (README пакетов),
  doc/SPEC/SPEC-R-tools.md (утилита, раздел «Документация»).

## 2026.12.13 [Сб] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (миграция журналов, ai-rnd D-09/D-16): 20 `ChangeLog.ai`
  → `AGENT-LOG.md` (`git mv`, шапка с областью); ссылки обновлены.

- ВНЕДРЕНО: политика git P3 для механических правок — `make commit`
  (add+commit+push) после автоматических/механических правок;
  смысловые — `make commit-local` без push.

## 2026.12.13 [Вс] (модель AI-ассистент, pi) <AI/pi>

- ПОДТВЕРЖДЕНО Автором: конвертация `doc/SPEC/IDEA.txt` → `IDEA.md`
  (IDEA писал человек; по ai-rnd D-17 рукописный документ мигрирует только
  по явному запросу — запрос получен 2026-12-13).

- ДОКУМЕНТАЦИЯ: миграция cterm на Markdown (CT-0063, PLAN-0014,
  решения D-03/D-04): SPEC/IDEA/приложения (15 файлов), doc/ai (65:
  планы, баги, аудит+findings, долг, исследования, quality, qa, cr),
  TODO, agents/tasks, пакетные SPEC (pkg/fynemd, pkg/fyneosk),
  harness/README, tools/yamldocs/USAGE — в .md. Смысл, ID и MUST не
  менялись (проверка эквивалентности слов); ссылки обновлены, AGENTS/
  README/FEATURES/PLAN согласованы.

- ИСПРАВЛЕНО (урок): рукописный doc/tiles.txt был ошибочно переведён в
  MD и потерял смысл — возвращён в plain-text и перенесён по конвенции
  дерева в doc/history/tiles-layouts/ с README; правило уточнено
  (ai-rnd D-15: мигрируют нормативные документы и артефакты ИИ, не
  рукописи и не история).

- НЕ КОНВЕРТИРОВАНО: doc/legacy (HIST), VERSION.txt, doc/ai/index,
  baselines/metrics, README пакетов (go doc, обе формы).

- ПРОВЕРЕНО: make check (fmt/simplify/vet/arch/confdocs/doc/api-check/
  trace-check/index-test) и make test — PASS; api-write осознанно
  (снимок отражает правку doc-ссылок в комментариях).


## 2026.12.13 [Вс] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (CT-0062, SPEC W13a/16.20, BUG-0031, PLAN-0013):
  `make install` ставит ярлык на рабочий стол с рабочим каталогом =
  домашний каталог пользователя и с иконкой. deploy/cterm-linux.desktop:
  Path=@HOME@, Icon=@ICON@. scripts/install-desktop-icon.sh подставляет
  домашний каталог ($SUDO_USER/$HOME) и абсолютный путь к PNG.
  Makefile: PNG 256x256 ставится в
  $(PREFIX)/share/icons/hicolor/256x256/apps рядом с SVG; в системном
  пункте меню @ICON@ подставляется абсолютным путём, строка
  Path=@HOME@ удаляется (у каждого пользователя свой дом); uninstall
  удаляет PNG. Причина: ярлык запускался в каталоге «Рабочий стол»
  (в .desktop не было Path), а иконка не находилась - в PREFIX ставился
  только SVG, Icon=cterm зависел от кэша темы hicolor. Проверено
  контрольной установкой PREFIX=/tmp/cterm-prefix
  DESKTOP_DIR=/tmp/cterm-desktop: ярлык получил Path=<home> и
  абсолютный Icon=, оба desktop-файла прошли desktop-file-validate.
  Тесты: cmd/cterm/deploy_test.go - Test_Desktop_LinuxEntry,
  Test_InstallDesktopIcon_Script (падали до фикса).
  Документация: deploy/README.md, SPEC W13a/16.20, BUG-0031, PLAN-0013,
  TODO CT-0062, PLANS-STATUS. Проверки: go test ./..., go test -tags
  gui ./..., go vet ./..., gofmt -s, make check. Коммит не делался.

## 2026.12.13 [Вс] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (CT-0061, SPEC 16.19, PLAN-0012): умолчания фокуса
  плиток и навигации по вкладкам переведены с Alt+стрелок на
  Super+стрелки (Super - Win в Windows, Command в macOS): Alt+стрелки
  нужны программам внутри терминала (pi/vim/readline), а cterm
  перехватывал их в обоих режимах. Alt+стрелки по умолчанию свободны
  и уходят программе мета-последовательностями (`\x1b[1;3D` и т.п.).
  pkg/fyneterm: Modifiers.Super, разбор Super/Win/Cmd/Command,
  каноническая запись Super, Matches, NewBinding, modsFromFyne,
  KeyDown/KeyUp; pkg/fynelayout: DefaultBindings - Super+Left/Right/
  Up/Down; cmd/cterm: запись Super в настройках, комментарии;
  корневой пакет: комментарии config.go.
  Решение записано в SPEC 16.19 и матрице §15. Обновлены
  doc/configs/cterm.yaml, doc/man/cterm.1, руководство ru/en,
  FEATURES.md, TODO CT-0061, PLANS-STATUS, PLAN-0012;
  pkg/confdoc/docs_gen.go - make confdocs;
  doc/SPEC/SPEC-contracts.snapshot - make api-write; README пакетов -
  make doc для затронутых пакетов.
  ВАЖНО: старые cterm.yaml с явными Alt+... продолжают работать и
  перекрывают новые умолчания - их нужно поправить вручную (умолчание
  действует только при отсутствии ключа). Рабочий конфиг Автора
  обновлён: layout-focus-* -> Super+....
  ТЕСТЫ: go test ./..., go test -tags gui ./... (cmd/cterm 46 с),
  go vet ./..., gofmt для затронутых файлов, make build,
  build-manual.sh, make man, make confdocs-check, make api-check,
  make trace-check, make arch, make check (зелёный; служебный gofmt
  pkg/vt/conformance_test.go после make check откатан, pkg/vt не
  менялся), FEATURES.pdf пересобран. Коммит не делался.

## 2026.12.12 [Сб] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (CT-0059, PLAN-0010): цель `make prepare` -
  установка зависимостей сборки по запросу Автора, только root
  (`sudo make prepare`). Новый scripts/cterm-prepare.sh: apt-get и dnf,
  списки по группам (base: gcc/make/pkg-config/libc6-dev/git/curl;
  GUI: X11/OpenGL/EGL/GLES/Xcursor/Xrandr/Xinerama/Xi/xxf86vm,
  xkbcommon(+x11), Wayland; стенды: Xvfb, xauth, x11-utils, xdotool;
  windows-gui: mingw-w64; doc: pandoc), Go >= 1.27 официальным tarball
  в /usr/local, если своего нет; для прочих менеджеров (zypper,
  pacman) - печать нужных пакетов и отказ (ошибочные имена хуже
  отказа; Aurora собирается стендом aurora/ со своими Mesa). Без root -
  `error: prepare needs root - run 'sudo make prepare'` и ничего не
  ставится. PREPARE_ARGS: --dry-run (только план), --minimal (минимум
  для build), --no-go (системные библиотеки без Go). Проект цель не
  собирает и репозиторий не меняет (root-овая сборка запрещена).
  Makefile: PREPARE_ARGS, цель prepare, строка в make help, .PHONY.
  Тесты: prepare_test.go (синтаксис sh -n, объявление цели и .PHONY,
  отказ без root, --help/неизвестный аргумент, план --dry-run под root
  или через `unshare -r`). SPEC X5a, README (раздел «Сборка»),
  TODO CT-0059, PLANS-STATUS 0010.

## 2026.12.11 [Пт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (CT-0060, SPEC U3, решение 16.18): номер вкладки в подписи
  теперь по умолчанию включён и не пропадает при переименовании.
  pkg/tabtitle: Resolve добавляет номер и к ручному заголовку
  («3 · сборка»), withNumber; pkg/fyneterm: подпись/комментарии
  TitleNumber и регресс в tabs_test.go («1 · build» после Rename);
  корневой пакет: TitleNumberEnabled() - умолчание true, DefaultConfig
  Tabs.TitleNumber=true, подсказка настройки «on by default», пример
  doc.go и doc/configs/cterm.yaml, руководство ru/en, FEATURES.md;
  pkg/confdoc/docs_gen.go пересобран (make confdocs), go-doc README
  пакетов - make doc. Ключ tabs.title-number сохранён: false скрывает
  номер (узкая панель), режим title-mode=number второй номер не
  добавляет, плитки номер в заголовке не получают (U9). Новый журнал
  pkg/tabtitle/AGENT-LOG.md (пакет его не имел). План:
  doc/ai/plans/0011.plan-tab-number.txt.

- ИСПРАВЛЕНО (перевод): cmd/cterm/translations/ru.json - подсказка
  tabs.title-number «...on by default...» переведена; старый ключ
  удалён (Test_Translations_Complete/NoExtra под тегом gui зелёные).

- ПРОВЕРЕНО: go test ./..., go vet ./..., gofmt -s, make confdocs-check,
  make doc, make (bin/cterm 0.0.4), gui-тесты
  Test_Translations*/Test_Tabs* под Xvfb. Коммит не делался.


## 2026.12.11 [Пт] (модель AI-ассистент, pi) <AI/pi>

- ДОКУМЕНТИРОВАНО (SPEC U3, решение 16.18): требование «в подписи
  вкладки (и плитки) виден номер, счёт от 1» - формат «2 · htop».
  Номер постоянная часть подписи: остаётся при смене источника текста
  (OSC 0/2, программа, каталог) и при переименовании; умолчание ключа
  tabs.title-number - включён (паритет с ctty, где TabsConfig.
  TitleNumber: true), режим title-mode=number второй номер не
  добавляет. Матрица §15: U3 отмечен как «в планах» - реализация
  задачи CT-0060 (TODO.txt, раздел «Пакеты»), код этой сессией не
  менялся. Заведено по замечанию Автора 2026.12.11.


## 2026.12.10 [Чт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0030, частично): pkg/fyneterm - диагностический страж
  инварианта кадра (len(frameCells) == cols*rows) вместо паники
  "index out of range": paintRow печатает один отчёт (fyne.LogError) и
  пропускает строку, rowsDiffer считает строку изменившейся. Паника
  наблюдалась из тестов ctty (widget.go:1727), воспроизвести не удалось
  (юнит-стресс + 120/200 итераций e2e с ресайзом, зумом, масштабом,
  сменой режима) - баг открыт, страж даёт данные. Отчёт:
  doc/ai/bugs/0030.render-index-out-of-range.txt; тест
  pkg/fyneterm/render_guard_test.go.


## 2026.12.10 [Чт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (CT-0057, пункт «а»): подписи двух соседних настроек
  «Внешнего вида» сделаны однозначными - «UI scale (whole interface)»
  (ru: «Масштаб интерфейса (всё)») и «Font zoom (text only)»
  (ru: «Масштаб шрифта (только текст)»): раньше «UI scale» и
  «Font zoom» стояли рядом и их легко было перепутать (замечание
  Автора 2026.12.10). settings.go (Label), cmd/cterm/translations/
  ru.json (переводы), SPEC W2a (оговорка о подписях), руководство ru/en
  (точные подписи). Проверено e2e: снимок «Внешний вид» (LANG=ru) -
  обе подписи видны; Test_Translations_Complete и go test ./... зелёные.


## 2026.12.10 [Чт] (модель AI-ассистент, pi) <AI/pi>

- ДОКУМЕНТИРОВАНО (CT-0057, PLAN-0009): поле «Масштаб интерфейса»
  (ui.scale) в окне настроек УЖЕ ЕСТЬ и работает - проверено по коду
  (settings.go:1204-1220, «Внешний вид», 0.1..10) и опытом: ввод 1.5 +
  «Применить» -> журнал «ui scale scale=1.5 font_pt=18
  tab_label_px=24», cterm.yaml ui.scale: 1.5, после перезапуска
  приложение стартует с scale=1.5. Посылка замечания Автора («не могу
  выбрать scale») не подтвердилась; реальный пробел - документация:
  добавлен пункт SPEC W2a (масштаб всего UI, диапазон/умолчание,
  отличие от «Масштаба шрифта» font.zoom, размер окна не меняется -
  W11b) и абзац в руководство ru/en про строку «Масштаб интерфейса».
  PLAN-0009 переписан как проверка (что именно проверено и чем), TODO
  CT-0057 закрыт, PLANS-STATUS обновлён. Код не менялся.


## 2026.12.10 [Чт] (модель AI-ассистент, pi) <AI/pi>

- ДОКУМЕНТИРОВАНО (PLAN-0009, CT-0056): поле «UI scale» в окне настроек
  (паритет с ctty; замечание товарища автора проекта 2026.12.10 -
  в cterm масштаб всего интерфейса меняется только хоткеями
  Ctrl+plus/minus/0 и колесом, поля в настройках нет, а SPEC U2 требует
  связь каждого поля с ключом конфигурации). План:
  doc/ai/plans/0009.plan-ui-scale-setting.txt (пакеты, работы,
  проверки, риски); PLANS-STATUS (0009 в планах), TODO (CT-0056).
  Отмечено также отсутствие в SPEC.txt пункта W2c, на который уже
  ссылаются код, руководство и confdoc.


## 2026.12.08 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО: pkg/proc Test_Lookup_Self падал в окружениях, где
  рабочий каталог достигнут через симлинк (например, ~/work ->
  azbackup/2026/work): /proc/<pid>/cwd - физический путь, а
  os.Getwd() возвращает логический ($PWD). Это допущение теста, не
  дефект кода: тест принимает логический или физический путь
  (filepath.EvalSymlinks). Проверено: go test ./pkg/proc/ и
  go test ./... - зелёные (ранее на симлинковом пути падал).


## 2026.12.07 [Вс] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0026, CT-0053): новая вкладка иногда показывала пустую
  первую строку вместо приглашения оболочки (сообщение Автора: «на новой
  вкладке не отображается строка приглашения, но так не сразу
  происходит; с новыми плитками дефект не замечен»). Отложенная
  перерисовка, которую нельзя было поставить в очередь (первого кадра ещё
  не было, виджета ещё нет на полотне), отбрасывалась - вывод, пришедший
  во время сборки первого кадра, терялся навсегда. Первопричина и разбор -
  doc/ai/bugs/0026.new-tab-no-prompt.txt; правка - pkg/fyneterm
  (widget.go, render.go, strips.go), регресс - first_frame_test.go;
  требование - SPEC W8a.

- СДЕЛАНО: счётчик непоставленных запросов кадра (deferredReq) и покрытие
  кадра (frameCovered); кадр, не покрывший запрос, повторяется сразу после
  отрисовки. Лишних кадров нет: кадр, собранный после вывода, не
  повторяется (в простое - 0 кадров за 3 с).

- СТЕНДЫ: harness/new-tab-prompt.sh (8 новых вкладок, проверка первой
  строки по пикселям) + этап в full.sh + строка в README.txt.

- ПРОВЕРКИ: make check, go test ./..., e2e-свип 30 вкладок с разной
  задержкой старта оболочки под своим Xvfb - зелено.


## 2026.12.06 [Вс] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0028, CT-0055): стенды harness могли работать на ЧУЖОМ
  X-дисплее. Цикл запускал Xvfb на первом номере диапазона и пробовал
  дисплей ПОСЛЕ запуска: если номер был занят чужим Xvfb (параллельная
  сессия), проба отвечала чужим сервером, и стенд поднимал там свой WM и
  cterm - нарушение правила изоляции AGENTS.md/harness README п.2.1.

- СДЕЛАНО: во все 22 стенда, где пробы до запуска не было, добавлена
  проверка `if DISPLAY=":$d" xdpyinfo …; then continue; fi` перед
  `Xvfb ":$d"` (как уже было в alt-shift-keys, ctrl-letters,
  space-bytes); проба после запуска осталась проверкой факта.

- ТЕСТ: harness_test.go - Test_Harness_FreeDisplayBeforeStart (падает,
  если блок пробы удалить из стенда).

- ПРИ СВЕДЕНИИ С origin/main: стенд harness/new-tab-prompt.sh (появился
  позже, вместе с BUG-0026) пробы не имел и ронял этот тест - проба
  добавлена и в него, всего 23 стенда.

- ПРОВЕРЕНО: bash -n всех harness/*.sh, go test -run Test_Harness,
  harness/fullscreen.sh на собранном bin/cterm - зелено.

- ДОКУМЕНТАЦИЯ: doc/ai/bugs/0028, TODO.txt (CT-0055), этот журнал.


## 2026.12.06 [Вс] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0029, CT-0056; жалоба Автора «развернул окно кнопкой,
  нажал F11, нажал ещё F11 - получил черновщину»): выход из полного
  экрана больше не навязывает геометрию ОБЫЧНОГО окна, если до F11 окно
  было РАЗВЁРНУТО средствами WM. Причина: rememberNormalGeometry такой
  размер не запоминает (BUG-0020/0057), а restoreNormalGeometry всегда
  вызывал Resize к обычному размеру; Resize развёрнутого окна WM
  игнорирует, Fyne всё равно сжимает канву, и внутри развёрнутого окна
  остаётся незакрашенная область (мусор прежнего кадра).

- СДЕЛАНО: признак preFullScreenMaximized (WindowStateOf().Maximized на
  входе в F11); planFullScreenExit выбирает путь: при развороте -
  resyncCanvasAfterFullScreen (ждёт снятия FULLSCREEN, выравнивает канву
  по ФАКТИЧЕСКОМУ размеру окна realWindowSize и перерисовывает листы),
  иначе - прежнее восстановление. Отладочные записи fullscreen on/off
  (pre_maximized / restore_maximized) - для разбора на чужих WM.

- ИСПРАВЛЕНО (BUG-0027, CT-0054; замечание Автора «нижняя 1 px-линия -
  обводка заголовков вкладок - не видна, у кнопки [+] это характерно
  видно»): полоса прокрутки панели вкладок накрывала нижнюю рамку плашек.
  Причина: резерв в tabBarScroll.MinSize был всегда 4 px, хотя широкая
  полоса (>6 вкладок) - 8 px, а Fyne рисует полосу ПОВЕРХ растянутого на
  всю высоту содержимого.

- СДЕЛАНО: раскладка tabBarPad - ряд сверху и пустой резерв под полосу
  снизу; резерв равен действующей толщине (setPad из updateBarNow:
  4/8 px, компактный режим не утолщает); MinSize = ряд + полоса. Полоса
  теперь идёт ниже плашек, нижняя линия всех вкладок и «+» видна.

- СТЕНД: harness/fullscreen.sh - новый этап «F11 из развёрнутого окна»
  (разворот кликом по кнопке заголовка, F11, F11; проверка MAXIMIZED,
  отсутствия resize обратно к 80x25 и последнего terminal resize). На
  старом бинарнике этап FAIL, на новом PASS. Стенд теперь всегда
  поднимает СВОЙ xfwm4 на своём дисплее в отдельной сессии (setsid) и
  снимает его по группе PID: раньше `pgrep -x xfwm4` отменял свой WM из-за
  чужого, а форкнутая копия оставалась после прогона.

- ТЕСТЫ: cmd/cterm/fullscreen_test.go - Test_PlanFullScreenExit_Maximized;
  pkg/fyneterm/tabbar_theme_test.go - Test_TabBarPad_ReservesScrollbar,
  Test_TabBarScroll_PadMatchesStyle (до правки падает вариант «many
  tabs»).

- ПРОВЕРЕНО: go test ./..., make test-gui, make check - зелено; gofmt -s
  и go vet чисто; make build (bin/cterm 0.0.3); harness/fullscreen.sh на
  собранном бинарнике - PASS.

- ДОКУМЕНТАЦИЯ: SPEC.txt (I12, U3), doc/ai/bugs/0029,
  doc/ai/bugs/0027, TODO.txt (CT-0056, CT-0054), AGENT-LOG.md корня,
  cmd/cterm и pkg/fyneterm.


## 2026.12.05 [Пт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0025, CT-0052): e2e-стенды harness/ ничего не
  проверяли. После переноса из проекта-предшественника (там они лежали в
  <корень>/cterm/harness) корень вычислялся как "$here/../.." - в модуле
  это каталог ВЫШЕ корня, путь к bin/cterm не существовал, и каждый стенд
  молча уходил в "skip". Отчёт «стенды прогнаны» был ложным.

- СДЕЛАНО: во всех стендах корень - "$here/.." (в stress-find.sh, который
  лежит в корне модуля, - "$here"); жёсткие номера X-дисплеев
  (:137…:168) заменены выбором свободного дисплея с пробой xdpyinfo ДО
  работы; во всех стендах проверка инструментов и бинарника с кодом 0
  (skip) и CTERM_BIN; из скриптов убраны маркеры "# File:"/"# EOF:"
  (стандарт: у скриптов маркеров нет).

- full.sh: пакеты этапа 1 - "./pkg/vt/ ./pkg/fyneterm/ ./" (корневой
  пакет модуля - ".", а не "./cterm/"), стресс -
  "$root/stress-find.sh"; в полный прогон добавлены стенды BUG-0021
  (закрытие окна), 0023 (Ctrl+D в плитке), 0220 (каталог новой вкладки)
  и 0024 (новый лист - оболочка).

- selection-scroll.sh: тема закреплена флагом --theme dark (стенд
  сверяет цвет выделения; после BUG-0020 умолчание - classic, стенд
  падал "selection pixels before scroll: 0").

- СДЕЛАНО: make harness (быстрый набор, без стресса и HiDPI),
  make harness-full (10-15 минут), make harness-list (перечень стендов с
  назначением); новые цели в make help.

- ДОБАВЛЕНО: harness/README.txt - назначение, правила изоляции (свой
  Xvfb, только свои PID, свои HOME/XDG_*, коды возврата), список стендов.

- ТЕСТЫ: harness_test.go (новый, корень модуля) - Test_Harness_Root
  (объявление корня выполняется в bash и обязано совпасть с каталогом
  модуля; строки "../.." запрещены; на старом коде падает),
  Test_Harness_Syntax (bash -n каждого стенда),
  Test_Harness_NoFileMarkers.

- ПРОВЕРЕНО: все 26 стендов прогнаны на bin/cterm 0.0.3 под Xvfb - PASS
  (в том числе ранее всегда-пропускаемые); go test -run Test_Harness,
  make check, go vet, gofmt -s - зелено.

- ДОКУМЕНТАЦИЯ: doc/ai/bugs/0025, SPEC.txt (Q3), README.md, AGENTS.md,
  harness/README.txt, TODO.txt (CT-0052), этот журнал.


## 2026.12.05 [Пт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0024, CT-0051: жалоба Автора «нажал Ctrl+Shift+T, а в
  новой вкладке открылся не bash, а pi»): новый лист (вкладка в режиме
  tabs, плитка в режиме tiles) больше не наследует команду первого листа.
  Причина: newTabSession (общий StartSession контейнеров вкладок и плиток,
  cmd/cterm/main.go:1565) собирал параметры тем же ptyOptions(cfg), что и
  первый лист, а ptyOptions передаёт в pty команду из -e/--command/-x/--
  или terminal.command. В окне `cterm -e pi` (у Автора - TUI в терминале)
  Ctrl+Shift+T запускал вторую сессию pi вместо оболочки; то же было с
  плитками (Tiles.AddPane/AppendPane).

- СДЕЛАНО: cmd/cterm/workdir.go - extraSheetOptions очищает Command/Args
  (остальное наследуется: рабочий каталог активного листа - BUG-0220,
  login-shell, TERM, геометрия). Правило: команда задаёт программу
  ПЕРВОГО листа, новый лист - всегда оболочка (как xfce4-terminal и
  xterm).

- ТЕСТЫ: cmd/cterm/workdir_test.go - Test_ExtraSheetOptions_NoCommand
  (параметры нового листа без команды, ptyOptions первого листа команду
  сохраняет), Test_NewTab_NoCommand (сквозь Tabs.NewTab),
  Test_NewTab_PTYStartsShell (реальный pty: foreground-процесс новой
  вкладки - оболочка, а не sleep 300). На коде до правки все три падают
  (проверено сборкой HEAD в отдельном worktree).

- СТЕНД: harness/new-tab-shell.sh (новый, Xvfb+xdotool): `cterm -e
  sleep 300` -> Ctrl+Shift+T -> прямой потомок cterm в новой вкладке
  оболочка. На старом бинарнике FAIL («новая вкладка повторила команду
  первого листа: 'sleep 300'»), на новом PASS.

- ДОКУМЕНТАЦИЯ: SPEC.txt (U3 - новый лист всегда оболочка; решение
  16.17), FEATURES.md (раздел «Вкладки и плитки»), cterm/usage.go
  (справка -e), doc/man/cterm.1, doc/man/cterm.yaml.5, config.go
  (комментарий ключа terminal.command) и pkg/confdoc/docs_gen.go
  (make confdocs), doc/ai/bugs/0024, TODO.txt (CT-0051), AGENT-LOG.md
  пакета cmd/cterm и pkg/confdoc.


## 2026.12.04 [Пт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0023 + BUG-0021, CT-0050 + CT-0049; одной задачей по
  указанию Автора). BUG-0023 - «Ctrl+D в одной плитке закрывает несколько
  плиток»: причина не в окне, а в pkg/fyneterm - сторожа сеансов не
  отменялись при переносе листов между контейнерами и размножались на
  каждом переключении вкладки<->плитки, а идентификатор плитки считался от
  позиции, поэтому сторож живого сеанса закрывал чужой лист (его процесс
  получал SIGHUP и через 2 с SIGKILL - так и терялись сессии pi).
  Сделано: сторож ОДИН на лист (Terminal.WatchSession/SetOnSessionExit/
  Exited), контейнеры подписываются и отписываются при переносе, закрытие
  ищется по виджету (новый Tiles.CloseWidget), идентификатор принадлежит
  листу (Terminal.PaneID/SetPaneID, Tabs.nextPaneID), t.active в CloseTab
  только под мьютексом. Принят и доведён до стенда код параллельной сессии
  по CT-0049 (closewin.go: подтверждение закрытия окна, потеря окна без
  второго Close, ptyKillGrace 2 с вместо безусловного SIGKILL).
  - Тесты: pkg/fyneterm/session_exit_test.go (6 тестов; на коде до
  исправления падают), e2e harness/tile-exit-cascade.sh (на старом
  бинарнике - «одним Ctrl+D закрыто 2 листов, ждали 1», на новом OK
  3/3), harness/close-window.sh (BUG-0021) - 15/15 OK.
  - Проверки: go test -race pkg/fyneterm, go test ./..., go test -tags gui
  под xvfb-run, make check, gofmt -s, go vet - всё зелено.
  - Документы: SPEC.txt (U3 - завершение сеанса закрывает свой лист, U4/L1 -
  идентификатор листа), TODO CT-0049/CT-0050 закрыты, doc/ai/bugs/0023
  (раздел «Исправление»), AGENT-LOG.md пакета pkg/fyneterm. Коммит не
  делался - ждёт указания Автора.


## 2026.12.04 [Пт] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (BUG-0023, CT-0050): разобран дефект «Ctrl+D в одной плитке
  закрывает несколько плиток» (жалоба Автора, midipc). Окно тут не
  причастно - это не BUG-0021: в pkg/fyneterm горутины-сторожа сеансов
  (Tabs.watch/Tiles.watchPane) не отменяются при переносе листов между
  контейнерами и размножаются на каждом переключении вкладки<->плитки,
  а Tabs.DetachAll присваивает id по позиции (pane-%d от индекса) -
  сторож живого сеанса после сдвига позиций закрывает чужую плитку;
  вдобавок два сторожа одного сеанса дважды вызывают CloseTab(pos) (гонка,
  -race ловит и DATA RACE в CloseTab: t.active вне мьютекса).
  Воспроизведено: build/0023/probe_test.go - 3/3 детерминированно в
  плитках (закрываются 2 вместо 1, живые процессы получают SIGHUP), 3/10
  во вкладках с -race. Код не менялся: в дереве параллельная работа по
  CT-0049 в тех же файлах. Отчёт doc/ai/bugs/0023, задача TODO CT-0050.


## 2026.12.04 [Пт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (SPEC W6, BUG-0020, CT-0048): цвета по умолчанию совпадают с
  классическими эмуляторами. Умолчанием была тема dark из Android-клиента
  (blue #61AFEF, фон #070B0F), поэтому mc - он выбирает цвета по номеру -
  выглядел светло-голубым вместо насыщенного синего фона #0000AA, как в
  xfce4-terminal. Новая встроенная тема classic (палитра VGA/ANSI: снята с
  xfce4-terminal 1.1.4 и проверена рендером) назначена умолчанием;
  встроенная dark сохранена без изменений (паритет с Android-клиентом).
  - config.go: DefaultConfig().Theme.Name = "classic"; комментарий
  ThemeConfig.Name перечисляет classic и объявляет его умолчанием
  (комментарий входит в confdoc).
  - pkg/vt, pkg/fyneterm: тема classic, DefaultTheme, фолбэки панели и
  плиток - подробности в AGENT-LOG.md пакетов.
  - pkg/confdoc/docs_gen.go и README пакетов - регенерация (make
  confdocs/doc).

- ДОКУМЕНТАЦИЯ: SPEC W6 (палитра умолчания и требование паритета),
  FEATURES.md (таблица тем и раздел о палитре), doc/configs/cterm.yaml
  (theme.name: classic), TODO CT-0048, отчёт
  doc/ai/bugs/0020.classic-palette.txt.

- ТЕСТЫ: pkg/vt Test_Theme_ClassicParity (эталон 16 цветов + умолчание),
  config_actions_test.go и flags_test.go (имя темы по умолчанию),
  pkg/fyneterm/widget_test.go, cmd/cterm/settings_test.go (имя файла
  автосохранённой темы = имя темы по умолчанию). go test ./... и
  make test-gui зелёные.

- Проверено вживую: bin/cterm -e mc на чистом HOME (Xvfb) - фон панелей
  mc ровно (0,0,170) = #0000AA, как у xfce4-terminal; до правки было
  #61AFEF.
- Замечание: у сохранённой конфигурации с theme.name: dark цвета остаются
  прежними - нужно указать classic. Полупрозрачное окно (window.opacity < 1)
  смешивает цвета с подложкой и с непрозрачным xfce4-terminal не совпадёт.


## 2026.12.04 [Пт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (SPEC W13a): `make && sudo make install` на настольном Linux
  даёт работающий пункт меню и ярлык на рабочем столе. Прежде install
  ставил Aurora-пункт с TryExec=cterm-launcher; рабочие столы (fly, KDE,
  GNOME) скрывают пункт без найденного TryExec - «ярлык пропадал».
  Новый шаблон deploy/cterm-linux.desktop (абсолютный Exec/TryExec,
  @BINDIR@ из PREFIX), ярлык на рабочий стол через
  scripts/install-desktop-icon.sh, обновление кэшей иконок/меню,
  `make uninstall` убирает ярлык. Пакет deploy/README.md и SPEC W13a
  обновлены.

- Проверено вживую на Astra Linux 1.8 (fly): make && sudo make install,
  иконка на рабочем столе, запуск gtk-launch cterm - окно открылось.


## 2026.12.04 [Пт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0018, SPEC X10, CT-0046): cterm без графической
  сессии падал паникой NotInitialized из GLFW, уже подняв pty.
  Добавлена проверка платформы до создания окна и сеанса (ErrNoDisplay,
  код возврата 1, сообщение "no display available (set DISPLAY or
  WAYLAND_DISPLAY)") и вторая линия - паника драйвера при показе окна
  возвращается ошибкой ErrDisplayFailed со штатной уборкой. Режимы без
  окна (--help, --version, --print-config) работают в headless.
  Пакеты: cmd/cterm - display.go, display_unix.go, display_other.go,
  display_test.go, display_unix_test.go (новые), main.go (run, runGUI);
  SPEC.txt - X10 и матрица §15; TODO.txt - CT-0046;
  doc/ai/bugs/0018.no-display-panic.txt. Отчёт готовился 2026.12.02 и
  лежал в рабочем дереве; под номером 0006 был ошибочно - номер занят
  паникой при завершении по сигналу, переименован в 0018.


## 2026.12.04 [Пт] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (CT-0013): проверка GUI на стендах Windows/macOS отложена
  Автором «на будущее» (TODO.txt, PLAN-0003/PLANS-STATUS); код не менялся.


## 2026.12.04 [Пт] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (CT-0043): Автор подтвердил все 35 исправленных пунктов
  журнала cterm (legacy-project/cterm/BUGS.txt, редакция 2026.11.27): список
  doc/ai/qa/CONFIRM-2026-12-03.txt закрыт (статус «закрыт 2026.12.04»).
  Код не менялся; документ сохраняется как история.


## 2026.12.04 [Пт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0017, SPEC W7a, PLAN-0008, CT-0045): на Astra Linux
  1.8 SE «не работала прозрачность». Причина не в оптимизациях:
  DesktopWallpaper не знал про рабочий стол fly-wm и не находил обои
  (org.mate.background в системе отсутствует, org.gnome.desktop.
  background указывает на несуществующий adwaita-l.webp), а без
  подложки альфа фона ничего не меняет. Настоящие обои - в файле темы
  ~/.fly/theme/current.themerc (WallPaper=/usr/share/wallpapers/
  fly-default-red.jpg, WallPaperPos=Crop).
  Сделан слой источников: fly, KDE Plasma, XFCE, GNOME/MATE/Cinnamon/
  Unity/Budgie/Deepin, LXDE/LXQt, IceWM, Fluxbox, Blackbox,
  openbox/fvwm/i3/bspwm/dwm, sway/Hyprland; Windows - реестр, macOS -
  System Events/Index.plist; прочие - --wallpaper FILE. Пиксельные
  пути отвергнуты по измерениям: xwd -root снимает экран вместе с
  чужими окнами, root pixmap через xwd не читается (BadWindow), на
  Wayland их нет.

- ДОБАВЛЕНО: декодер WebP (image.go) - современные образы GNOME/KDE
  держат обои в .webp.

- ТЕСТЫ: desktop_test.go - все источники с фикстурами; проверено на
  живой Astra: AutoWallpaper находит fly-default-red.jpg (6000x4000),
  снимок окна при --opacity 0.4 показывает обои.


## 2026.12.04 [Пт] (модель AI-ассистент, pi) <AI/pi>

- ДОКУМЕНТИРОВАНО: актуализация умолчания шрифта в man и SPEC
  (замечание Автора: «по умолчанию НЕ Terminus»). Действующее
  умолчание — DejaVu Sans Mono 12 pt, regular (DefaultConfig, config.go,
  SPEC W2a Debian 13 «Monospace 12»); man cterm.1 (\-\-font,
  \-\-font\-size) и cterm.yaml.5 (секция font, пример) описывали
  устаревший Terminus (TTF) Bold 14 из спецификации
  проекта-предшественника. SPEC.txt W2: добавлено явное умолчание
  (ранее было только «моноширинный по умолчанию»). В cterm.yaml.5
  заодно убрано дублирующееся .TP. make man — обе страницы
  отрисовываются.


## 2026.12.04 [Пт] (модель AI-ассистент, pi) <AI/pi>

- ЗАКРЫТО (BUG-0014, стенд NS220): app_id окна на Aurora/Wayland.
  В стендовый GLFW (<home>/opt/aurora-fyne/go-glfw34) добавлен
  wl_shell_surface_set_class; RPM 0.0.3 собран и установлен,
  WAYLAND_DEBUG=1 cterm --mobile --mobile-fullscreen даёт ровно одну
  строку set_class("cterm"). Грабли: Go-кеш не увидел правку C-файла
  ЗАМЕНЁННОГО модуля — make aurora-rpm собрал старый объект; после
  go clean -cache на планшете вызов появился. Отмечено в
  aurora/rpm/aurora-rpm.sh и aurora/doc/02-GLFW-PATCH.md. 0015/0016
  не трогались (код не менялся).


## 2026.12.03 [Чт] (модель AI-ассистент, pi) <AI/pi>

- СНЯТО (BUG-0015, перенесён из журнала замечаний): «панель XFCE4 иногда
  рисует иконку cterm прямоугольником без $_» — не воспроизводится на
  текущем коде. 10/10 запусков Xvfb+xfwm4: _NET_WM_ICON содержит пять
  размеров (128..16), данные непустые, знак «$_» есть и в 16x16; опрос
  каждые 50 мс показал смену «пусто -> 256x256 (Fyne) -> наши размеры»,
  поздней пустой записи нет; снимок панели XFCE4 — кнопка с «$_».
  Историческое проявление вероятнее всего из сборок до 0161 или кеша
  панели после смены WM_CLASS (0012). Добавлен e2e
  harness/icon-panel.sh (10 запусков, 10/10 OK). Правок кода нет; отчёт
  0015, TODO CT-0041.


## 2026.12.03 [Чт] (модель AI-ассистент, pi) <AI/pi>

- СНЯТО (BUG-0016, перенесён из журнала замечаний): «тема, сохранённая
  под именем встроенной, не применяется» — не подтверждается. В текущем
  коде resolveTheme сначала ищет файл пользовательской темы и только
  потом встроенную (исправление 0137 проекта-предшественника уже здесь);
  ThemeNames отдаёт имя один раз, но выбор идёт через тот же resolveTheme.
  Регресс Test_ResolveTheme_UserFileOverridesBuiltin — PASS. Правок кода
  нет; отчёт 0016, TODO CT-0042, SPEC не менялся.


## 2026.12.03 [Чт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0014, Aurora/Wayland, перенесён из legacy-project 0160):
  окно не сообщало app_id — lipstick не связывал окно с cterm.desktop и
  в свотчере показывал подстановку вместо иконки «$_». app.New() ->
  app.NewWithID("cterm") (константа appID) и вызов
  wl_shell_surface_set_class в патче GLFW для ветки wl_shell. Регресс
  Test_Desktop_AppID; на стенде — после пересборки RPM. Отчёт:
  doc/ai/bugs/0014.wayland-appid-taskbar-icon.txt, SPEC X9,
  TODO CT-0044; подробности - cmd/cterm/AGENT-LOG.md.


## 2026.12.03 [Чт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0012, вопрос Автора): после запуска из меню/панели
  Xfce курсор «занято» висел над заголовком окна ~10 с, хотя терминал
  уже работал. Причина: .desktop объявляет StartupNotify=true, панель
  создаёт startup-последовательность libsn, но cterm её не закрывал;
  xfwm4 снимает busy-курсор только по своему таймауту. Второй дефект:
  WM_CLASS окна GLFW брал из заголовка ("cterm - user@host: ~"),
  поэтому StartupWMClass=cterm не совпадал, а группировка окон в панели
  задач была неустойчивой. Теперь после Show отправляется
  "remove: ID=$DESKTOP_STARTUP_ID" в X11 (Linux/X11, cgo/libX11), а до
  создания окна задаются X11InstanceName/X11ClassName из window.name
  (по умолчанию "cterm"). Замеры Xvfb+xfwm4+libsn: busy 10.2 -> 0.8 с,
  WM_CLASS = "cterm","cterm". Отчёт: doc/ai/bugs/0012, SPEC X9,
  TODO CT-0040; подробности и тесты - cmd/cterm/AGENT-LOG.md.


## 2026.12.03 [Чт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0011, найдено Автором): в окне настроек смена типа
  звонка (и любая другая правка с «Применить»/«ОК») меняла размер
  шрифта при масштабе UI != 1. Причина: действующий ui.scale хранится в
  window.yaml, а черновик формы (settingsBase) брал значение из
  cterm.yaml (1.0); применение считало его действующим и пересчитывало
  кегль = font.size * 1.0. Теперь черновик берёт действующий масштаб.
  Регресс-тест Test_SettingsWindow_KeepsUIScale (до фикса падал).
  Отчёт: doc/ai/bugs/0011.settings-resets-ui-scale.txt, TODO CT-0039.


## 2026.12.03 [Чт] (модель AI-ассистент, pi) <AI/pi>

- ОПТИМИЗИРОВАНО (CT-0037, PLAN-0007, audit/0005): старт до появления
  окна 1.5 -> 0.58 с (5 прогонов, Xvfb; 2.6x), новая вкладка/плитка
  200 -> 17 мс. Два источника задержки: (1) Setup синхронно искал обои
  (gsettings/xfconf ~90 мс) и декодировал JPEG 2560x1440 (~200 мс) -
  теперь это делает существующий фоновый preload после Show, явный
  файл грузится сразу; (2) pkg/fyneterm/fonts.go на каждый NewTerminal
  запускал 4 fc-match (32-36 мс каждый) и обходил каталоги шрифтов на
  каждый fallback - теперь кэш путей (включая отрицательный ответ) и
  параллельное разрешение начертаний/заглушек при прежнем порядке
  fallback. Размер бинарника не менялся (CT-0038 отменена Автором:
  выкладки о no_emoji - в audit/0005). Тесты: fonts_cache_test.go,
  обновлённые setup-тесты; make check/test/test-gui - зелёные.


## 2026.12.03 [Чт] (модель AI-ассистент, pi) <AI/pi>

- ИЗМЕРЕНО (вопросы Автора о размере и задержке старта, audit/0005):
  бинарник 29.77 МБ уже stripped (-s -w); разделы: .text 9.9,
  .gopclntab 7.6, .noptrdata 7.4 (шрифты/иконки Fyne), .go.type 2.0.
  Единственный заметный рычаг без UPX - тег no_emoji (не встраивать
  EmojiOneColor.otf): 25.54 МБ, эмодзи из системного шрифта; это опция,
  на системе без эмодзи-шрифта качество падает. GOFIPS140, -trimpath,
  -buildid на размер не влияют (проверено).
  Старт до окна 1.5-1.6 с: Setup ~0.3 с (поиск обоев gsettings/xfconf
  ~90 мс + декодирование JPEG 2560x1440 ~200 мс, хотя есть фоновый
  preload), NewTerminal 0.18-0.22 с (4 последовательных fc-match по
  32-36 мс + WalkDir по каталогам шрифтов без кэша; та же цена на
  КАЖДУЮ новую вкладку), остальное Fyne/GLFW (окно, GL, атлас, первый
  кадр, map). PLAN-0007 (CT-0037, CT-0038): кэш+индекс шрифтов и
  параллельный fc-match (-100 мс старт, -150..200 мс вкладка), обои
  только через preload (-250..300 мс); ожидаемый старт 1.1-1.2 с.
  Код не менялся.


## 2026.12.03 [Чт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (продолжение BUG-0010, run 39): тем же механизмом падал
  Test_FrameIncremental_Overlays («плашка скрыта»: инкрементальный кадр
  расходился с полным). Введён тестовый помощник showHintForTest: таймер
  автоскрытия плашки не запускается (в тестовом драйвере Fyne fyne.Do
  исполняется в горутине вызывающего), плашку тесты гасят вручную;
  применён в трёх тестах кадра. Проверено 200/200 под нагрузкой.


## 2026.12.03 [Чт] (модель AI-ассистент, pi) <AI/pi>

- ПЕРЕНЕСЕНО (CT-0036, PLAN-0006): пакет версии сборки - корневой
  `version` (github.com/azorg/cterm/version) вместо pkg/version.
  Причина: версия - часть сборки приложения, а не библиотека pkg/*
  (SPEC E1-E8); SPEC §1.3 и aurora/rpm/aurora-rpm.sh описывали именно
  корневой каталог, README перечислял оба пути. Код и API не менялись.
  Обновлено: импорты (setup.go, setup_test.go, cmd/cterm/help.go и
  help_test.go), Makefile (LDFLAGS -X, DOC_PKGS, CROSS_NOCGO_PKGS),
  scripts/build-cterm.sh, scripts/build-docs.sh, README.md (убран дубль),
  SPEC §1.3 (заодно устаревшие internal/genconf|confdoc -> pkg/*) и
  решение 16.15, AGENTS.md (раздел выпуска), README пакета и индекс
  (make doc, make index).

- ПРОВЕРЕНО: go build ./... и -tags gui, go vet, make cross (windows/
  darwin/armv7), make check, make test, make test-gui (cmd/cterm),
  `bin/cterm --version` = 0.0.2 + hash + время (линкер бьёт по новому
  пути).


## 2026.12.03 [Чт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0010, красный CI на main): флейки pkg/fyneterm -
  Test_FrameCheck_UsesCapturedOverlays (пересборка кадра горутиной таймера
  плашки параллельно проверке: в тестовом драйвере Fyne fyne.Do идёт в
  горутине вызывающего, composeFrame переиспользовал буфер кадра) и
  Test_Terminal_Scroll (ожидание первой из 50 одинаковых строк оставляло
  ScrollbackLen плавающим). Падало на коммитах 32/34/35, в т.ч. ДО правки
  фокуса плиток - дефект тестов, не поведения. Тесты детерминированы.
  Отчёт doc/ai/bugs/0010.flaky-frame-scroll.txt, ChangeLog пакета,
  TODO CT-0035.

- ДОКУМЕНТАЦИЯ: в deploy/README.md и комментариях иконок
  (deploy/cterm.svg, cmd/cterm/icon.svg) старое имя ClearTERM заменено на
  cterm; doc/ai/index пересобран (make index).


## 2026.12.03 [Чт] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (CT-0033, PLAN-0005, SPEC U4/16.14): фокус плитки от
  указателя. pkg/fyneterm: Config.FocusOnPointer и SetFocusOnPointer
  (аддитивно, E6), requestFocus вынесен из Tapped и вызывается из
  MouseDown для ЛКМ и из Scrolled (кроме Ctrl+колеса). Пакет cterm:
  LayoutConfig.FocusOnPointer (nil - включено), WidgetConfig,
  настройка layout.focus-on-pointer, применение к открытым плиткам на
  «Применить». Умолчание - как GNOME Terminal/Windows Terminal
  (нажатие, выделение протяжкой и колесо активируют плитку); false -
  прежнее поведение «только клик» (tmux/Terminator). Документация:
  SPEC U4 и решения 16.12-16.14, doc/configs/cterm.yaml,
  man cterm.yaml.5, FEATURES.md, ru.json, confdocs.

- ТЕСТЫ: pkg/fyneterm - нажатие, протяжка, колесо, Ctrl+колесо, mouse
  reporting, две плитки в контейнере (до правки падали); cterm -
  умолчание/аксессор, WidgetConfig, YAML round-trip, строка настроек.
  go test ./pkg/fyneterm/ (111 c), ./ (1.4 c), -tags gui ./cmd/cterm/
  (94 c) - зелено.


## 2026.12.03 [Чт] (модель AI-ассистент, pi) <AI/pi>

- ДОКУМЕНТИРОВАНО И ЗАПЛАНИРОВАНО (замечание Автора): фокус плиток в
  режиме tiles. Сейчас активной плитку делает только клик (Tapped), а
  выделение мышью протяжкой и колесо над неактивной плиткой фокус не
  переводят: Fyne вызывает Tapped только при чистом клике (press+release
  без перемещения), на протяжке идут MouseDown/MouseDragged/MouseUp, а
  фокус ставится в Terminal.Tapped (FocusGained -> Tiles.Select);
  Scrolled (input.go:556) фокус не трогает вовсе. Так же ведут себя tmux
  (mouse=on) и Terminator; GNOME Terminal/Windows Terminal фокусируют
  плитку от действия указателя. Это не дефект.
  Решение Автора: поведение НАСТРАИВАЕМОЕ одним ключом
  layout.focus-on-pointer (умолчание true - фокус от нажатия ЛКМ,
  протяжки и колеса; false - прежний режим «только клик»; Ctrl+колесо
  фокус не меняет). Записано: SPEC U4 и решения 16.12-16.14; задача
  TODO CT-0032 закрыта решением, реализация - CT-0033; план
  doc/ai/plans/0005.plan-pane-focus-pointer.txt, PLANS-STATUS. Код не
  менялся.


## 2026.12.03 [Чт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0008, найдено Автором): в терминале иногда вместо верного
  символа появлялись «?» / «??», исчезавшие, когда программа перерисовывала
  строку. Первопричина - pkg/vt/parser.go: на границе порции вывода
  накопленное начало многобайтового UTF-8 символа затиралось следующим
  Write, и байты продолжения давали по U+FFFD (кириллица - 1 «?»,
  псевдографика/эмодзи - 2-3). Теперь байт дописывается в тот же буфер:
  разбор не зависит от разбиения потока (pty отдаёт вывод порциями по
  несколько КБ); заодно добор байтов перестал втягивать в буфер ESC -
  обрезанный символ перед escape-последовательностью съедал её первый
  байт.

- ТЕСТЫ: Test_Parser_UTF8ChunkSplit (pkg/vt) - корпус с кириллицей,
  псевдографикой, эмодзи, битыми байтами и обрезанным символом перед ESC,
  все одиночные и двойные границы порций; Test_PTY_UTF8ChunkSplit
  (pkg/fyneterm) - реальный pty и ~100 КБ через `cat`. До фикса оба
  падали, после - зелено.

- Отчёт: doc/ai/bugs/0008.utf8-chunk-question-marks.txt (CT-0031).


## 2026.12.03 [Чт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0007, замечание Автора): в форме журнала строки
  налезали друг на друга - время, источник и сообщение рисовались в
  одной точке. Причина: строка собиралась container.NewHBox из
  widget.Label с Wrapping=TextTruncate, а такая метка сообщает в
  MinSize только отступы темы (16 pt), не ширину текста; HBox укладывал
  все поля с шагом 20 pt, тексты выходили за рамки и перекрывались.
  Второй слой: шаблон строки widget.List получает размер до заполнения
  текстом, а Container.Resize при неизменном размере раскладку не
  пересчитывает.
  - journal.go: строка раскладывается rowLayout - ширины полей по
  фактическому тексту (fyne.MeasureText в моноширинном шрифте плюс
  внутренние отступы метки), метка уровня выровнена по «ERROR»,
  колонка времени - по формату 15:04:05.000, источник не шире 1/4
  строки, сообщение занимает остаток и обрезается с многоточием;
  - journal.go: updateItem после SetText вызывает box.Refresh() -
  раскладка переиспользованного шаблона пересчитывается;
  - journal.go: label - Wrapping=TextWrapOff + Truncation=TextTruncateClip
  вместо устаревшего Wrapping=TextTruncate.

- ТЕСТЫ: Test_Journal_RowLayout (шаблон получает размер до заполнения,
  затем проверяются порядок полей без наложения, достаточная ширина
  поля под текст и общая колонка времени для INFO и ERROR). До фикса
  тест падал ("field 0 width 0.0 is less than its text width 28.9").

- ПРОВЕРКИ: go test -race -count=1 ./pkg/fynelog/ и
  go test -tags gui ./pkg/fynelog/ - зелено; go vet, gofmt -s,
  scripts/cterm-arch.sh - чисто; рендер cmd/cterm-demo под Xvfb, снимки
  doc/screenshots/fynelog-overlap-{before,after}.png.

- Отчёт: doc/ai/bugs/0007.journal-row-overlap.txt (CT-0030).


## 2026.12.03 [Чт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (замечание Автора): дубль «cterm (cterm)» в
  руководстве пользователя: открывающие строки manual/cterm-manual-ru.md и
  cterm-manual-en.md (текст встраивается в бинарь для справки F1 и
  служит исходником txt/odt/pdf) и %description в
  aurora/rpm/cterm.spec -> «cterm ...». Исторические записи, где
  строка цитируется (AGENT-LOG.md, AUDIT-0004), не переписаны.
  Руководство перегенерировано (make manual), бинарь пересобран,
  индексы doc/ai/index перегенерированы (make index).


## 2026.12.02 [Ср] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (CI): шаг `windows GUI build (mingw)` в run 46892910256 был
  красным - Windows-заглушка cmd/cterm/signals_other.go не обновлена под
  новую сигнатуру installExitSignals (mark, save, done) после правки бага
  0006. Заглушка приведена, `make windows-gui` и кросс-сборка зелёные.


## 2026.12.02 [Ср] (модель AI-ассистент, pi) <AI/pi>

- ВЫПУЩЕНО 0.0.2 (тег v0.0.2): BUG-0006 (паника NotInitialized при
  завершении по сигналу) и правки документации. Номер версии - только в
  VERSION.txt; Makefile/скрипты/упаковка берут его оттуда, в коде
  литерала версии нет. Добавлен регламент выпуска в AGENTS.md («Выпуск
  версии (тег)»): проверка отсутствия литералов, make check, сборка,
  коммит, аннотированный тег, пуш по запросу Автора. Перегенерированы
  README пакетов (make check/doc): актуализированы go-doc после работ
  по OSC 52.


## 2026.12.02 [Ср] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0006, замечание Автора): cterm завершался паникой
  `NotInitialized: The GLFW library is not initialized` вместо чистого
  выхода. Причина: драйвер Fyne сам останавливает цикл по SIGTERM/SIGINT
  (glfw.Terminate до возврата из ShowAndRun), а наш обработчик сигналов
  закрывал окно через fyne.Do уже после уничтожения GLFW. Обработчик
  больше не трогает окно и App.Quit: сохраняет состояние и ждёт штатного
  выхода; SIGHUP/SIGQUIT завершают процесс по exitSignalGrace.
  Отчёт: doc/ai/bugs/0006.glfw-notinitialized.txt. Стенд NS220:
  3 паники из 18 до, 0 из 66 после; бинарник установлен в /usr/bin/cterm.


## 2026.12.02 [Ср] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (замечание Автора): `cterm --version` и строка сборки в
  справке F1 дублировали имя: `cterm (cterm) 0.0.1` -> `cterm 0.0.1`.
  Убрано `(cterm)` в setup.PrintVersion и helpBuildLine; тесты
  Test_PrintVersionEnglish, Test_HelpVersionActual и
  Test_Manual_WithBuildLine приведены к новому формату.

- ДОКУМЕНТИРОВАНО (скриншоты): кадры A1-A4/B10, меню и Aurora обрезаны
  по значимой области (без пустых полей и прозрачного низа). Добавлены
  tiles-pi-mc-bash.png и tabs-pi-mc-bash.png — pi, mc и bash(date) в
  плитках и вкладках; окно с рамкой xfwm4, вокруг рамки прозрачное поле.
  doc/screenshots/README.md обновлён.


## 2026.12.02 [Ср] (модель AI-ассистент, pi) <AI/pi>

- ВЫПОЛНЕНО (CT-0025): стендовая проверка на NS220 (Aurora 4.0.2).
  Собран/установлен свежий бинарник (Go 1.27, патченные GLFW 3.4 и
  Fyne v2.8.2). OSC 52=ask проверен настоящим OSC 52 от программы;
  unsafe paste - настоящим Ctrl+Shift+V (виртуальная клавиатура uinput),
  буфер заполнен через OSC 52=allow. Найдены дефекты вёрстки и исправлены
  (BUG-0005): OSC 52 занимал весь экран (нет Compact), пять кнопок unsafe
  paste не влезали в строку (обрезка). dialogButtons переносит кнопки по
  строкам; регресс Test_AppDialog_ButtonsWrap. Скриншоты пересняты:
  aurora-mobile/desktop/osc52/paste.png (прежний aurora-mobile был пустым).


## 2026.12.02 [Ср] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0004): плавающее падение Test_OfTerminal (pkg/proc) в
  CI GUI-шаге. Причина - гонка pty.Start: тест сразу читал
  ForegroundPGID, до того как sleep становится foreground-группой.
  Теперь ожидание до 2 с; регресс: -count=300 на 2 ядрах под нагрузкой.

- CI: диагностика падений GUI-тестов в ::error::-аннотациях.


## 2026.12.02 [Ср] (модель AI-ассистент, pi) <AI/pi>

- ЗАКРЫТО (CT-0028): CI GitHub Actions ЗЕЛЁНЫЙ. Run 46759922555 (c245030):
  все шаги success - build, vet, arch+ctermidx, unit, GUI (Xvfb), race,
  cross-build, windows GUI (mingw). Причины красного: не хватало
  libwayland-dev/wayland-protocols; VCS-штамп; Fyne-пакеты в -race
  (SIGTERM 143); golden-тест OSK зависел от локали (BUG-0003).
  CI-диагностика: ошибки выводятся ::error::-аннотациями.


## 2026.12.02 [Ср] (модель AI-ассистент, pi) <AI/pi>

- ИЗМЕНЕНО (make install): цель больше не зависит от build и не собирает
  проект. install только копирует готовый bin/cterm (иначе `sudo make
  install` собирал от root: root-овые bin/, кэш go, файлы репозитория).
  Нет бинарника - понятная ошибка «run 'make build' first». README/help
  уточнены: make build -> sudo make install; без root - PREFIX=$HOME/.local.
  Проверено: make install DESTDIR=/tmp/inst (5 файлов), пустой BIN - ошибка.


## 2026.12.02 [Ср] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (CT-0028, CI): шаг race падал с SIGTERM 143 через 1m44s -
  в `go test -race ./...` попадали Fyne-пакеты (cgo, GUI) и раннер
  7 ГБ не выдерживал. Makefile: test-race теперь только НЕ-GUI пакеты,
  последовательно (-p 1); GUI под -race - отдельная цель test-race-gui.
  CI вызывает make test-race (локально 35 с). Помогло: шаг race зелёный,
  далее cross-build и windows-gui.


## 2026.12.02 [Ср] (модель AI-ассистент, pi) <AI/pi>

- СОСТОЯНИЕ ЭТАПА (перед /compact): см. doc/ai/STATE.txt - что сделано
  после 0.0.1 (15 коммитов, CT-0013..CT-0027, BUG-0003), состояние CI
  (шаги 1-9 зелёные, race - exit 143), блокеры (планшет отключён от USB;
  race-шаг CI) и порядок следующих работ. План CI - 0004.plan-ci-green.


## 2026.12.02 [Ср] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0003): Test_AppendixA_MatchesDump падал в CI (LANG=C):
  dumpASCII() выбирал раскладки через SelectLayouts("") - по локали, и
  «RU»-схемы печатались английскими. Для golden-дампа теперь берутся ВСЕ
  раскладки (chosen := all); проверено LC_ALL=C LANG=C (ok) и ru_RU (ok).

- CI: найдена и устранена причина красного go build - не хватало
  libwayland-dev/wayland-protocols (go-gl/glfw v3.4 требует
  wayland-client-core.h); добавлен GOFLAGS=-buildvcs=false, actions
  checkout/setup-go обновлены до v7, ошибки сборки/тестов выводятся
  аннотациями (диагностика без доступа к логам).


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (CT-0027, покрытие Q4): тесты слабых пакетов.
  pkg/fynelayout: actions_extra_test.go - MoveActiveTo/MoveActiveTab,
  TabMovePos (экспортная обёртка), LockTabActions, TileMoveEnabled и
  TileMove (паритет перемещения плиток), SwitchMode (ошибки);
  покрытие 49.3% -> 63.7%. tools/ctermidx: index_test.go - buildIndex,
  saveIndex/loadIndex (кэш через CTERMIDX_CACHE), cmdSearch/cmdRefs,
  skipDir/skipFile; покрытие 24.1% -> 56.0%.


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (CT-0013): GUI-сборка под Windows кросс-компиляцией -
  make windows-gui (cgo + x86_64-w64-mingw32-gcc), bin/cterm.exe 53 МБ.
  Для этого пакет fyneterm стал платформенно-нейтральным:
  ErrNoWindow перенесён из x11_linux.go в config.go (общая sentinel-
  ошибка), в primary_other.go добавлена заглушка SetPrimaryLogger
  (PRIMARY - только X11). ConPTY по-прежнему не реализован: приложение
  на Windows собирается, но сеанс терминала не открывается (SPEC X3);
  проверка запуска - на стенде. README/manual: make windows-gui.


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ГИГИЕНА: удалён мусорный файл "=2M" (попал в коммит 0.0.1 из-за опечатки
  в команде; содержал одну строку вывода) и пересобраны doc/ai/index
  (ctermidx) после правок документации.


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (CT-0021): мобильные спецификации сверены с реализацией.
  SPEC-MOBILE.txt/SPEC-TOUCH.txt: пути приведены к новой раскладке
  (SPEC.txt, SPEC-TOUCH.txt, harness/, aurora/doc/,
  doc/CODING-STANDARD.md); устаревшие флаги заменены фактическими:
  --osk-compact/-landscape-compact -> --osk-mode portrait-compact|
  landscape-compact, --osk-orientation -> --osk-portrait|--osk-landscape.

- ДОБАВЛЕНО (usage.go): в полную справку --help - раздел «Mobile and
  on-screen keyboard» (все мобильные/OSK-флаги: mobile, mobile-fullscreen,
  mobile-orientation/portrait/landscape, osk, osk-fullscreen,
  osk-portrait/landscape, osk-mode, osk-layout). Раньше флаги работали,
  но в справке отсутствовали (нарушение SPEC C7/C8). Регресс
  Test_Usage_MobileOSK.


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (CT-0022): tools/ctermidx - индекс кода и документации для
  агентов (аналог tools/csshidx проекта-предшественника, но только на
  stdlib, без sqlite): команды index/reindex, search (объявления и
  документы), sym, refs, map, docs, stats; кэш в
  ${XDG_CACHE_HOME:-~/.cache}/cterm-idx/index.json (0600, вне git);
  генерирует doc/ai/index/{PACKAGES,DOCS,README}.txt (коммитятся).
  В индексе 4560 объявлений и 109 документов, 25 пакетов.
  Makefile: make index / index-test (входит в check и CI); AGENTS.md -
  навигация по коду через ctermidx (search/sym/refs/map/docs/stats);
  тесты tools/ctermidx/main_test.go.


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (CT-0013): цель make cross - кросс-сборка в CI: Windows без
  cgo (все пакеты), darwin и linux/armv7 без cgo (пакеты без Fyne);
  шаг добавлен в .github/workflows/ci.yml. SPEC X6a. Полная GUI-сборка
  под Windows (cgo/mingw, ConPTY) и macOS (cgo+SDK) остаётся стендовой
  задачей - TODO CT-0013 в работе.


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ОБНОВЛЕНО (CT-0016): руководство пользователя RU/EN - добавлены
  разделы о новых возможностях: безопасная вставка
  (terminal.unsafe-paste=warn|allow|block, диалог с причинами,
  подавление 5/15 мин/до перезапуска), политика OSC 52
  (deny|ask|allow, диалог с текстом), гиперссылки OSC 8 (Ctrl+клик,
  allowlist http/https/file), прокрутка и история
  (scrollback/-1, scroll-on-output/keystroke, --scrollback). В разделе
  «Настройка» перечислены новые ключи. man cterm.1/cterm.yaml.5 уже
  актуализированы (CT-0019/CT-0020); make manual собирает TXT/ODT/PDF
  RU/EN (PDF с кириллицей проверен pdftotext).


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (CT-0015, этап 2): fuzz-тесты. FuzzConfigRead (root):
  произвольные байты YAML/JSON -> yconf.Read + Config.Validate, паника
  запрещена; FuzzPasteRisks (pkg/fyneterm): эвристика безопасной вставки
  на произвольном тексте; парсер pkg/vt уже покрыт FuzzWrite.
  Прогоны по 8 с: 151 352 и 121 771 execs - без падений.
  Примечание: fuzz-цель в cmd/cterm не добавлялась - `go test -fuzz` там
  зависает на инициализации GUI-тестов без дисплея (allowlist схем
  покрыт юнит-тестами link_test.go).

- ЗАБЛОКИРОВАНО (CT-0025): планшет NS220 отключился от USB (RNDIS
  пропал, 192.0.2.15 недоступен); стендовая проверка диалогов
  unsafe-paste/OSC52 остаётся до подключения.


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (CT-0014): базовый CI GitHub Actions
  (.github/workflows/ci.yml): Go 1.27, X11/GL-заголовки, go build/vet,
  make arch, unit-тесты, GUI-тесты под xvfb-run (-tags gui, -timeout 25m),
  -race для не-GUI пакетов; запуск на push в main и pull request.
  Локальный эквивалент - цель make ci (build+build-gui+vet+arch+test+
  test-gui), бейдж CI в README. SPEC Q10, TODO (CT-0014 закрыт).


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (CT-0024): страж зависимостей scripts/cterm-arch.sh
  (аналог проекта-предшественника): запрет импортов cssh/*, cnet/*,
  github.com/azorg/legacy-project|cnet (включая тестовые импорты); pkg/vt не
  зависит от Fyne; библиотеки pkg/* не импортируют корневой пакет cterm
  и cmd/*. Цель make arch, входит в make check и help.

- ИЗМЕНЕНО: тест полноты таблицы confdoc перенесён из pkg/confdoc
  (docs_test.go) в корневой пакет (confdoc_docs_test.go) - библиотека
  больше не зависит от приложения даже в тестах; в pkg/confdoc остался
  собственный тест структуры Docs (doc_test.go).


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (CT-0020, находка AUDIT-0003, SPEC S3): политика OSC 52
  terminal.osc52 = deny (по умолчанию) | ask | allow. deny - запрос
  игнорируется (DEBUG); ask - диалог с фрагментом текста, копирует
  ПРИЛОЖЕНИЕ (виджет буфер не трогает); allow - сразу в CLIPBOARD.
  Устаревший allow-osc52 читается как allow (скрытый ключ формы,
  перенаправляется в osc52). pkg/fyneterm: Config.OSC52Policy/OSC52Ask,
  SetOSC52Policy (SetAllowOSC52 помечен Deprecated), разбор payload с
  проверкой base64. cmd/cterm/osc52.go - диалог (общий конструктор
  dialog.go), настройка «Совместимость» (enum), живое применение.
  Тесты: config_osc52_test.go (политика/Validate), pkg/fyneterm/
  osc52_test.go (deny/allow/ask/legacy/битый base64), settings-матрица.
  Документация: SPEC S3, man cterm.yaml.5, FEATURES; находка 0003
  закрыта; confdoc перегенерирован.


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (CT-0019, находка AUDIT-0002, SPEC T15/S4): гиперссылки
  OSC 8 открываются Ctrl+кликом. cmd/cterm/link.go: Terminal.LinkAt ->
  allowlist схем (http/https/file, регистр не важен), диалог
  подтверждения с адресом (общий конструктор dialog.go), открытие через
  fyne.App.OpenURL; прочие схемы (mailto/data/javascript/file-без-схемы,
  относительные) отвергаются с записью NOTICE. Обработчик подключён в
  setupWidget (wc.LinkClick). Тесты: link_test.go (allowlist, обрезка
  адреса, обработчик); переводы ru.json ("Open", "Open link?").
  Обновлены SPEC T15, man cterm.1; находка 0002 закрыта.

- ИСПРАВЛЕНО (BUG-0002, CT-0027): на NS220 (Aurora 4.0.2, 1200x1920)
  экранная клавиатура выходила за правый/нижний край - окно было шире
  экрана (canvas 1560x1934): сохранённая сетка 120x72 при кегле 16 давала
  минимальный размер виджета шире экрана, и подгонка под клетки
  возвращала окно к ней. В cmd/cterm/main.go: clampGridToScreen урезает
  стартовую сетку по экрану с вычетом высоты клавиатуры; SetMinGrid(1,1)
  до старта сеанса; snap.locked в ветках mobile-fullscreen/osk-fullscreen;
  диагностический лог "window metrics" (debug). Проверено на устройстве:
  окно 1200x1920, клавиатура целиком; новый бинарник установлен и в
  /usr/bin/cterm (цель cterm-launcher), и в /usr/local/bin/cterm.
  Обновлён doc/screenshots/aurora-mobile.png; баг-отчёт 0002.

- СДЕЛАНО (CT-0017a, Aurora OS): на планшете NS220 (Aurora 4.0.2, armv7)
  собран и установлен cterm 0.0.1: сборка в самой Aurora (go127, теги
  "gui wayland gles egl", патченные GLFW 3.4 и Fyne), бинарник 27 МБ;
  установлено /usr/local/bin/cterm, desktop, иконка, man1/man5; запуск
  на Mali-T720 подтверждён логом (сеанс 120x72 открыт). Debian 12
  rootfs в chroot работает: debian-chroot -> 12.15, apt, tmux 3.3a, vim
  9.0.

- ДОБАВЛЕНО (CT-0023): генератор pkg/confdoc/docs_gen.go перенесён по
  образцу проекта-предшественника (tools/yamldocs); make confdocs,
  confdocs-check (входит в make check), test-confdocs; CONFDOC_DIRS=./;
  docs_gen.go регенерирован (21 тип этого модуля).

- ИЗМЕНЕНО (make install): минимальная установка - бинарник, desktop,
  иконка, man1/man5; share/doc/manual больше не ставится (руководство -
  отдельно make manual); убран uninstall share/doc.

- ИЗМЕНЕНО (тесты): test-gui и test-race используют TEST_TIMEOUT=25m
  (полный GUI-набор под -race > 10 минут; стандартный -timeout 600s
  приводил к падению прогона).

- ПЕРЕНЕСЕНО (скриншоты): doc/screenshots (коридорные кадры A1/A2/A3/A4/
  B10, меню) и pkg/fyneosk/screenshots (панели экранной клавиатуры) из
  проекта-предшественника; README с описанием.

- СДЕЛАНО (CT-0026): после ручной разблокировки планшета сняты скриншоты
  cterm 0.0.1 на Aurora: doc/screenshots/aurora-desktop.png (ls --color,
  uname -a, версия 0.0.1) и aurora-mobile.png (--mobile --osk, экранная
  клавиатура), через aurora/scripts/run-cterm-hw.sh +
  screenshot.sh (D-Bus lipstick, Mali-T720).

- ПЕРЕНЕСЕНО (CT-0009a, PLAN-0003): все финальные доработки cterm из
  проекта-предшественника (legacy-project, HEAD d8bccbac) в этот репозиторий.
  В родительском проекте ничего не удалялось и не правилось.

- ФУНКЦИОНАЛ: U-7б scroll-on-output/scroll-on-keystroke (pkg/fyneterm:
  config/input/render/widget + scroll_follow_test.go; cterm: config,
  settings, переводы, man); U-7в terminal.scrollback=-1 «без
  ограничения» (ScrollbackUnlimited, ScrollbackLimit, флаги/env/env
  SCROLLBACK, settings); U-7г безопасная вставка (pkg/fyneterm/
  paste_safety.go: PasteRisks/PasteConfirm; cmd/cterm/paste.go: режимы
  warn|allow|block, подавление 5/15 мин/до перезапуска, диалог; тесты);
  U-8-ДОП флаги --pane-numbers/--no-pane-numbers и эталонный пример
  doc/configs/cterm.yaml; обновлены man-страницы, переводы ru.json;
  ЗАКРЫТА находка AUDIT-0001 (вставка без подтверждения).

- СТРУКТУРА (долги выноса, TD-064): internal/confdoc -> pkg/confdoc,
  internal/genconf -> pkg/genconf, version/ -> pkg/version (импорты,
  Makefile LDFLAGS и DOC_PKGS обновлены); docs_gen.go сокращён до
  типов этого модуля (убраны записи проекта-предшественника);
  добавлен cterm-only тест полноты таблицы confdoc.

- ГИГИЕНА: удалены случайные бинарники cterm/cterm-demo из корня
  (сборка только в bin/, правило добавлено в .gitignore); маркер EOF
  убран из середины config_test.go; man-страницы без маркеров и без
  ссылок на cssh/csshd.

- ПРОВЕРКИ: go build ./... и -tags gui; go vet; go test ./... (20
  пакетов с gui); gofmt -l пусто; переводы полные; make doc.


## 2026.12.02 [Ср] (модель AI-ассистент, pi) <AI/pi>

- ГОТОВНОСТЬ К ВЫНОСУ (TD-064) ЗАКРЫТА: зависимости cterm на
  pkg/confdoc, pkg/genconf, pkg/version (бывшие internal/ и version/).
  Добавлены `make cterm-arch` (страж импортов дерева cterm: только std,
  внешние, cterm*/cmd/cterm*/config/pkg/*) и `make cterm-standalone`
  (сборка cmd/cterm и тесты pkg отдельным модулем в /tmp с
  переписыванием cssh/ -> cterm/) - оба OK. Продуктовый бэклог cterm
  (TD-037/038/039/056/057, Windows TD-030/031) передан в новый
  репозиторий; в legacy-project не ведётся (DECISIONS 2.10).


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (U-7(г), SPEC U8): terminal.unsafe-paste=warn|allow|block
  (fail-closed), эвристика PasteRisks, диалог «Небезопасная вставка» с
  причинами и кнопками Insert/Cancel/не спрашивать 5/15 мин/до
  перезапуска (cmd/cterm/paste.go); настройка в «Общих», переводы,
  man cterm.yaml.5, SPEC U8, пример конфига. Тесты Test_Config_
  UnsafePaste, Test_PasteActionFor, Test_UnsafePasteGuard. Остаток:
  стендовая/AI-проверка диалога (U-5) - см. STATE-документ.

- ДОБАВЛЕНО: agents/HANDOFF-cterm-2026-12-01.txt - состояние
  разработки cterm (точка продолжения, порядок задач, блокеры выноса
  в отдельный репозиторий).


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (U-7в, паритет xfce4-terminal): terminal.scrollback=-1 -
  «без ограничения» (ScrollbackUnlimited): история растёт, пока хватает
  памяти. Флаг --scrollback -1 и env SCROLLBACK=-1 работают явно (у флага
  отдельное отслеживание «задано», т.к. -1 - допустимое значение);
  значения < -1 - ошибка использования. Движку передаётся большой предел
  (TerminalConfig.ScrollbackLimit). Настройка Min=-1 с подсказкой;
  man cterm.1/cterm.yaml.5, SPEC U7, parity-файл, doc/configs.
  Тесты: Test_Config_ScrollbackUnlimited, Test_Flags_ScrollbackUnlimited.


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (U-7б): ключи terminal.scroll-on-output (умолчание нет) и
  terminal.scroll-on-keystroke (умолчание да, как xfce4-terminal);
  переключатели в «Общих» настройках; man cterm.yaml.5, пример
  doc/configs/cterm.yaml, SPEC U7 и xfce4-terminal-parity обновлены;
  Test_Config_ScrollFollow.


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (U-8-ДОП): флаги --pane-numbers/--no-pane-numbers задают
  layout.pane-numbers (умолчание - включено; в конфиге хранится признак
  отключения); оба флага вместе - ошибка использования. Добавлен
  эталонный пример doc/configs/cterm.yaml (--genconf-yaml), тест
  Test_ExampleConfigFile читает его и проверяет Validate. usage/man
  cterm.1/cterm.yaml.5 обновлены; регресс Test_Flags_PaneNumbers.


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ЗАКРЫТО (deploy-ИНСТ): пункт меню и иконка cterm теперь ставятся
  инсталлятором автоматически (CTERM_DESKTOP=yes, по умолчанию);
  deploy/README и cterm/TODO обновлены. Ручная установка остаётся
  для Aurora/нестандартных путей (cterm-launcher).


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ЗАКРЫТО (U-106, BUG-0241): подложка при maximize покрывает всё окно -
  Resize сразу перечитывает прямоугольник окна. Новый стенд
  harness/wallpaper-maximize.sh (свой Xvfb, две плитки,
  квадрантная подложка; PASS) + шаг в full.sh. cterm/TODO и SPEС W7 -
  без изменений поведения, отчёт doc/ai/bugs/0241.


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО/ИСПРАВЛЕНО (U-104, U-11b): неизвестный fyne.Shortcut
  пишется в debug-журнал (не теряется молча); в окне справки появилась
  кнопка «Copy All». SPEC U11b и cterm/TODO обновлены.


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (U-105): крестик закрытия вкладки теперь действительно
  использует ключ темы терминала tab-close (vt.Theme.TabClose), а не
  тему приложения; SPEC I9a, cterm/TODO обновлены.

- ДОКУМЕНТИРОВАНО: Windows-направление cterm (ConPTY, обои/
  мультимонитор) - ПОСЛЕ выноса в отдельный репозиторий (PLAN.md,
  реестр TD-030/031); паритет тем с Android не обязателен (указание
  товарища автора проекта).


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (U-103, остаток BUG-0231): привязки к ПЕЧАТНЫМ клавишам
  без Ctrl/Alt (буквы, цифры, знаки, пробел, в т.ч. Shift+буква)
  отвергаются в ValidateBindings с подсказкой добавить модификатор -
  fail-closed вместо двойного ввода (символ приходил ещё и через
  TypedRune). ValidateBindings теперь проверяет и действия вкладок
  (TabActions). SPEC I9 дополнен. Регресс
  Test_Config_RejectPrintableBinding; SPEC I7 - Shift+колесо.

- ДОКУМЕНТИРОВАНО: возможный вынос cterm в отдельный Open Source
  репозиторий - только после полной стабилизации (PLAN.md, TODO
  P12-OSS, TD-064); границы cterm-дерева и список блокеров выноса
  (internal/confdoc, internal/genconf, version).


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ДОКУМЕНТИРОВАНО (TD-062/TD-063): гигиена маркеров Go-файлов - маркер
  `// EOF:` добавлен (92 файла) или приведён к концу файла с верным
  именем (34 файла). Код и поведение не менялись. Файлы:
  paths_test.go.


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (BUG-0240, приёмка на живом cterm+vim): harness
  selection-scroll.sh - свой Xvfb, vim mouse=a, Shift+протяжка и
  колесо; по снимкам считается число пикселей выделения. Новый
  бинарник: 2750 px до прокрутки -> 0 после (снято); бинарник ДО
  правки (56d06637): 2750 -> 2750 (баг). Артефакты -
  build/cterm-selection-scroll/. Шаг добавлен в harness/full.sh
  ("selection/scroll/vim").


## 2026.11.30 [Пн] (модель AI-ассистент, pi) <AI/pi>

- ДОКУМЕНТИРОВАНО (BUG-0240): SPEC §I5 - выделение привязано к ТЕКСТУ:
  в normal screen следует за ним при выводе/прокрутке истории; если
  содержимое под ним изменено (alternate screen vim/mc) или сменился
  экран normal<->alternate - снимается; изменение других строк его не
  снимает; клик ЛКМ без Shift снимает выделение и уходит программе.
  Реализация - в общем pkg/fyneterm (правка для cterm и ctty).


## 2026.11.30 [Пн] (модель AI-ассистент, pi) <AI/pi>

- ДОКУМЕНТИРОВАНО (TD-061): гигиена маркера `// EOF:` - устранены
  дубли/сдвиг маркера в файлах: config.go, config_actions_test.go,
  config_test.go, flags_test.go, layout_test.go, settings_test.go,
  setup.go, setup_test.go, state_test.go, themes_test.go. Код и
  поведение не менялись.


## 2026.11.30 [Пн] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (TD-052, SPEC Q7): пользовательские тексты - только
  английские. `--version` печатал "256 цветов"/"мышь SGR/urxvt"
  (PrintVersion) - теперь "256 colors"/"SGR/urxvt mouse"; ошибка
  Validate для window.title-mode содержала "или after|..." - теперь
  "or after|..."; лог в cmd/cterm "osk layouts: загрузка не удалась" -
  "osk layouts: load failed". Регрессы: Test_Config_ErrorMessagesEnglish
  (cterm/config_test.go) и Test_PrintVersionEnglish (cterm/setup_test.go)
  - проверяют, что сообщения/вывод ASCII. Кириллица в этих файлах
  осталась только в комментариях (стандарт проекта).

- ДОКУМЕНТИРОВАНО (TD-060): в cterm/setup_test.go маркер `// EOF:`
  стоял в середине файла - перенесён в конец, содержимое не менялось.

- Реестр техдолга проекта - doc/ai/debt/TECH-DEBT.txt (TD-052 закрыт).


## 2026.11.30 [Пн] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (PLAN-0064): --no-comments - без комментариев ключей YAML
  в --genconf/--genconf-yaml, --showconf и --mkconf/--updateconf
  (флаг пишется в ConfAction.NoComments). action.go - emitConfigDocs
  (emitConfig сохранён как обёртка с confdoc.Docs), --showconf через
  genconf.Docs. Справка - usage.go, doc.go.

- ТЕСТЫ: nocomments_test.go - Test_Action_NoComments (шаблон,
  --mkconf, --updateconf с сохранением комментария пользователя) и
  Test_Action_NoCommentsDefaultOn (без флага комментарии на месте).


## 2026.11.29 [Сб] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0237, запрос товарища автора проекта 2026.11.29):
  паритет навигации вкладок/плиток. В режиме вкладок Alt+Up/Alt+Down -
  первая/последняя вкладка (раньше не работали). В режиме плиток при
  РАЗВЁРНУТОЙ плите Alt+Left/Right - соседняя плитка ПО ПОРЯДКУ (номеру),
  Alt+Up/Down - первая/последняя: скрытая геометрия раскладки больше не
  путает; в обычном виде Alt+стрелки остаются геометрическими.
  SPEC U3/U4 (L6a, L10, U9b), manual RU/EN обновлены.


## 2026.11.28 [Сб] (модель AI-ассистент, pi) <AI/pi>

- ИЗМЕНЕНО (требование пользователя): начальный заголовок окна по
  умолчанию - скромное "cterm" вместо товарного "cterm"
  («в заголовке окна cterm сократить до скромного cterm»).
  - config.go: DefaultConfig().Window.Title = "cterm"; комментарии
  title-mode (app+program/before) обновлены.
  - settings.go: подсказка режима «app+program - cterm - user@host: dir»
  (+ ru.json).
  - тесты: Test_Config_Defaults (DefaultConfig и SetDefaults дают
  title=cterm).
  - документация: cterm.yaml(5) (значение и примеры), cterm(1)
  (--title: по умолчанию cterm), cterm/doc.go, SPEC U7.
  Примечание: в пользовательском cterm.yaml был ЯВНЫЙ title: cterm
  (сгенерирован ранее) - значение заменено на cterm (резервная копия
  cterm.yaml.bak-20261128); иначе умолчание не изменило бы заголовок.


## 2026.11.28 [Сб] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0233, замечание пользователя: «цвет фона заголовков
  вкладок НЕ меняется на лету после смены цветовой темы», на теме GOST
  «у неактивных вкладок цвет фона совпадает с цветом шрифта», «уходит
  только после перезапуска»): фон окна - прямоугольник `windowBg` под
  содержимым (BUG-0018) - задавался один раз при старте. Панель вкладок
  прозрачна, поэтому её фон - именно этот прямоугольник: после смены
  темы он оставался в цвете прежней темы. Добавлены `windowBg` +
  `setWindowBackground(th)` (`cmd/cterm/main.go`), вызовы в
  `applySettings` (окно настроек) и `applyUIScaleWith(setTheme=true)`.

- ТЕСТЫ: `Test_WindowBackgroundFollowsTheme` (cmd/cterm, тег gui);
  e2e-стенд `harness/theme-live.sh` (свой Xvfb, изолированные
  XDG_CONFIG_HOME/XDG_STATE_HOME; на прежнем бинарнике панель
  RGB(7,11,15) при терминале RGB(239,227,207) - FAIL).

- ДОКУМЕНТАЦИЯ: cterm/SPEC.txt U11 (перекраска фона при смене темы);
  cterm/man? нет - man не описывает фон; отчёт
  doc/ai/bugs/0233.cterm-window-bg-theme-live.txt.


## 2026.11.28 [Сб] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0234, замечание пользователя: «в окне справки в
  обычном десктопном режиме выделение работает как в планшетном. Не
  хорошо»): ОКНО руководства (F1, без --mobile) показывало тач-ручки и
  плавающую панель «Копировать/Копировать всё/Отмена», Ctrl+C не
  копировал, одиночный клик оставлял выделенным один знак.
  - десктоп (`helpBody.touch == false`): ручки не рисуются, панель после
  протяжки не показывается, одиночный клик снимает выделение, двойной
  клик - слово, тройной - строка;
  - копирование в окне: Ctrl+C/Ctrl+Insert (и Ctrl+Shift+C, как в
  терминале) - `helpWindow.copySelected` на канве окна; правая кнопка
  мыши - меню «Копировать / Копировать всё» (`helpBody.TappedSecondary`);
  - планшетное встроенное окно не изменилось: длинное нажатие, две
  ручки, панель действий (SPEC-TOUCH P5/T4); плавающий слой окна
  `helpWindow.winFloat` удалён (у окна его больше нет).

- ТЕСТЫ: `Test_HelpWindow_DesktopSelection`, `Test_HelpBody_DesktopDragNoBar`
  (заменил `Test_HelpBody_WindowShowsBarAfterDrag` - ожидание отменено
  замечанием 2026.11.28), `Test_HelpWindow_NoTabletBar`,
  `Test_HelpWindow_DesktopKeepsSelection`; планшетные тесты без изменений.

- ДОКУМЕНТАЦИЯ: SPEC.txt U11/U12 (разделение десктоп/планшет), man
  cterm.1 (клавиши и копирование в руководстве); отчёт
  doc/ai/bugs/0234.help-selection-desktop-vs-tablet.txt.


## 2026.11.27 [Пт] (модель AI-ассистент, pi) <AI/pi>

- УТОЧНЕНО по замечанию пользователя: рамка плашки вкладки теперь ОДНА И
  ТА ЖЕ у всех вкладок (цвет tab-active-fg темы), а не только у активной;
  активная отличается только заливкой. Кнопки панели «+» и «⋯» получили
  такие же плашки с рамкой и подсветкой при наведении (плавающая «⋯» при
  скрытой панели - без рамки). Правка в `pkg/fyneterm`
  (tabs.go/tabbutton.go), спека - cterm/SPEC.txt U3,
  doc/ai/UI-STYLE.txt 3.2a.


## 2026.11.27 [Пт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0232): Ctrl+Y и Ctrl+Z не доходили до программы (в vim
  не работали undo/redo, в оболочке — suspend). Fyne доставляет их
  shortcut'ами `ShortcutUndo`/`ShortcutRedo`, а `pkg/fyneterm.TypedShortcut`
  такие ветви не разбирал — сочетания терялись молча. Правка в
  `pkg/fyneterm/input.go` (ветви + помощник `namedControlBytes`), `Ctrl+V`
  с пустым буфером теперь отдаёт 0x16. Регресс-стенд
  `harness/ctrl-letters.sh`; отчёт
  doc/ai/bugs/0232.cterm-ctrl-shortcut-swallow.txt.

- ДОБАВЛЕНО (требование пользователя 2026.11.27): плашка вкладки теперь с
  общей рамкой вокруг ЗАГОЛОВКА и «×» (видно, к какой вкладке относится
  крестик), наведение на любую из кнопок подсвечивает всю плашку. Правка
  в `pkg/fyneterm` (tabs.go/tabbutton.go). Спека обновлена:
  cterm/SPEC.txt U3, doc/ai/UI-STYLE.txt 3.2a; регресс
  `pkg/fyneterm` Test_Tabs_PlaqueFrame.


## 2026.11.27 [Пт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0227, закрытие остатка 0224): Meta-сочетания теперь как
  в xterm.
  - Alt+Tab -> ESC TAB (Alt+Shift+Tab -> ESC CSI Z), Alt+Enter -> ESC CR,
  Alt+Esc -> ESC ESC, Alt+Space -> ESC SP, Alt+F5..F12 -> ESC + CSI:
  раньше уходили без ESC (в mc это рабочие `Complete = alt-tab`,
  `Find = alt-enter`).
  - Символ Meta+<печатная клавиша> берётся ИЗ РАСКЛАДКИ (X11 XKB), а не из
  аппаратного кода: на русской раскладке Alt+Shift+7 -> ESC "?" (в mc
  открывается «Поиск файла»), Alt+«ф» -> ESC + UTF-8 «ф» (раньше не
  уходило ничего). Раскладка недоступна (Wayland и др.) - прежняя
  таблица US.

- СТЕНД: harness/alt-shift-keys.sh: байты Meta-сочетаний на своём
  Xvfb (занятые дисплеи пропускаются, чужие процессы не снимаются),
  в `make e2e-cterm`. Фаза не-US раскладки не автоматизирована (в этой
  среде ru-раскладка грузится искажённой) - путь закрыт юнит-тестами.

- ТЕСТЫ: pkg/fyneterm Test_EncodeKey_MetaNamedKeys,
  Test_Terminal_MetaUsesLayout, Test_KeysymRune.

- ДОКУМЕНТАЦИЯ: doc/ai/bugs/0227, SPEC I13, TODO (пункт закрыт).


## 2026.11.27 [Пт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0224): в mc не открывался «Поиск файла»
  (`Find = alt-question` = ESC "?"). Alt+Shift+/ уходил программе как
  ESC "/" — Fyne отдаёт клавишу по ОСНОВНОМУ имени (KeySlash = "/" и
  при Shift+/), а Shift не учитывался: `shortcutBytes` собирал руну из
  имени, EncodeKey смотрел только Ctrl/Alt. Так же теряли Shift
  Alt+Shift+1/-/=/[/; (mc/vim/emacs ждут ESC "!", ESC "_", ESC "+").
  Теперь переводит `pkg/fyneterm.shiftedSymbols` (только без Ctrl —
  Ctrl+Shift+/ остаётся 0x1f, как в xterm).

- ТЕСТЫ: pkg/fyneterm Test_EncodeKey_ShiftedSymbols,
  Test_ShortcutBytes_ShiftedSymbol, Test_Terminal_RuneKeepsShiftIrrelevant.

- СТЕНД: harness/alt-shift-keys.sh (hex байтов в PTY для
  Ctrl+Alt+/, Alt+Shift+/, Alt+/, Alt+Shift+1/-/=, Shift+/; на прежнем
  коде FAIL), цель `make e2e-cterm`.

- e2e: mc под Xvfb — Alt+Shift+/ открывает «Поиск файла», Escape
  закрывает; Ctrl+Alt+/ не открывает (в mc нет такой привязки — тот же
  результат в xfce4-terminal и xterm).

- ДОКУМЕНТАЦИЯ: doc/ai/bugs/0224, cterm/SPEC.txt (I13).


## 2026.11.26 [Чт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0220, паритет с xfce4-terminal / SPEC U3): новая
  вкладка и новая плитка cterm стартуют в РАБОЧЕМ КАТАЛОГЕ активного
  листа, а не в каталоге запуска cterm. Причина: `newTabSession`
  (общий StartSession для Tabs и Tiles) собирал параметры тем же
  `ptyOptions(cfg)`, что и первый лист, - при незаданном
  `terminal.workdir` pty получал `Dir=""` и наследовал каталог процесса
  cterm (обычно ~), хотя SPEC U3 с 2026.11.17 требует «рабочий каталог,
  что у текущей вкладки». Новый `cmd/cterm/workdir.go`:
  `extraSheetOptions(cfg, active)` + `inheritWorkDir(active)` берут
  каталог foreground-процесса активного листа (существующий
  `Terminal.ProcInfo` -> `pkg/proc`), fail-open при недоступных
  сведениях/пустом/относительном/удалённом каталоге; явный
  `--working-directory`/`terminal.workdir`/`CTERM_WORKDIR` главнее и
  задаёт каталог всем листам. Первый лист по-прежнему наследует каталог
  запуска.

- ТЕСТЫ: cmd/cterm/workdir_test.go - Test_InheritWorkDir (fail-open
  ветки), Test_ExtraSheetOptions (явный workdir главнее),
  Test_InheritWorkDir_PTY (реальный pty после cd),
  Test_Tabs_NewTabInheritsWorkDir (сквозной: вторая вкладка в каталоге
  foreground-процесса первой; на старом коде падает).
  `go test -tags gui -count=1 ./cmd/cterm/` - ok.

- СТЕНД: новый harness/new-tab-workdir.sh (свой Xvfb + xdotool):
  `cd <B>`, Ctrl+Shift+T -> cwd оболочки новой вкладки = B; с
  `--workdir <A>` обе вкладки в A. На старом коде стенд FAIL.

- ДОКУМЕНТАЦИЯ: cterm/usage.go и cterm/doc.go (--working-directory,
  workdir), doc/man/cterm.1, doc/man/cterm.yaml.5, manual RU/EN (раздел
  «Запуск»), cterm/SPEC.txt U3, cterm/FEATURES.md,
  doc/ai/bugs/0220.cterm-new-tab-workdir.txt.


## 2026.11.26 [Чт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0215, замечание пользователя по видеозаписи): колесо
  мыши в руководстве листало почти экран за щелчок. `helpBody.Scrolled`
  умножал дельту Fyne (`DY=25` на щелчок) на `helpWheelStep=12` — около
  300 px, то есть ~15 строк текста. Теперь шаг считается в СТРОКАХ тем
  же `pkg/fyneterm.WheelLines`, что и в терминале: один щелчок = три
  строки текста (`lineHeight()`), дробные дельты копятся (`wheelAcc`).
  `helpWheelStep` удалён; запасной коэффициент высоты строки вынесен в
  новый `cmd/cterm/const.go` (`helpLineRatio`).

- ТЕСТЫ: Test_HelpBody_WheelStep, Test_HelpWindow_WheelScrolls — шаг
  равен трём строкам текста (дельты событий переведены на реальные,
  `WheelNotch`).

- СТЕНД: новый harness/wheel-scroll.sh — реальный X11 + xdotool,
  щелчок колеса = 3 строки истории (`off=3`), сверка `WheelNotch` с
  дельтой драйвера (`dy=25`; прежняя формула `dy*3` давала 75 строк).

- ДОКУМЕНТАЦИЯ: manual RU/EN (шаг колеса в истории и в руководстве),
  SPEC.txt (I7: шаг колеса 3 строки; W-раздел руководства: helpWheelStep
  удалён), doc/ai/bugs/0215.


## 2026.11.26 [Чт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (сборка, BUG-0211): у helptext_test.go пропал тег
  `//go:build gui` (потерян при переходе на pkg/fynemd, 76267b72),
  поэтому `make vet`/`make all` падали на `undefined: newHelpBody`.
  Тег возвращён, добавлен страж Test_CtermFiles_HaveGUIBuildTag:
  перебирает *.go пакета и требует тег в каждом файле (продуктовом и
  тестовом), чтобы `make vet` без gui снова не сломался.


## 2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (замечание пользователя): подчёркивание заголовков тоже
  «ужасно» — убрано ВЕЗДЕ. Заголовки теперь выделяются КРУПНЫМ КЕГЛЕМ:
  H1 1.4x, H2 1.25x, H3+ 1.15x базового, с авто-уменьшением, если строка
  не влезает в ширину (шрифт моноширинный, cellW считается по строке —
  геометрия выделения и ручек остаётся точной). Bold не используется:
  полужирного моноширинного шрифта нет в каждой теме (painter тестовой
  темы Fyne падает). Шапка таблицы — базовый кегль (её отделяет ───┼───).
  Тест Test_HelpContent_HeadingSizes (кегль строк, отсутствие
  подчёркивания, вписывание в ширину).


## 2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (замечание пользователя): у ШАПКИ таблиц в справке убрано
  подчёркивание («это ужасно») — её и так отделяет ряд ───┼───; шапка
  рисуется обычным начертанием, заголовки разделов по-прежнему
  подчёркнуты. Тест Test_HelpContent_HeadingsBold обновлён.


## 2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (замечание пользователя по снимку): таблицы в справке были
  «со сдвигами» — «┼» разделителя шапки стоял на знак левее «│», вокруг
  «│» было по два пробела. Теперь строка = " ячейка │ ячейка ", правило —
  «─»*(w+2) с «┼» ТОЧНО под «│» (pkg/fynemd §4.6, переписаны
  renderTable/tableRule/padCell). Пустые ячейки справа не оставляют
  висящий «│».

- ИСПРАВЛЕНО (баг пользователя): в обычном режиме (без --mobile) ОКНО
  справки вело себя как планшет — протяжка листала текст, а выделение
  требовало долгого нажатия (buildWindow вызывал newHelpBodyTouch).
  Теперь окно — десктопное: протяжка мышью ВЫДЕЛЯЕТ, панель действий
  появляется после выделения; встроенная справка --mobile осталась
  планшетной. Регресс Test_HelpWindow_DesktopNotTouch.


## 2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (U-102, запрос пользователя): справка рендерится через новый
  пакет pkg/fynemd (goldmark+GFM): ТАБЛИЦЫ — колонками (шапка, ряд
  ───┼───, :---/---:/:---:, перенос ячеек), списки — с новой строки и
  висячим отступом, код/цитаты/линейки по markdown. Прежний самописный
  разбор (helptext.go: helpBlocks/cleanHelpText/...) удалён; выделение с
  ручками и панель действий сохранены (SPEC-TOUCH P5). Заголовки и шапка
  таблицы ПОДЧЁРКНУТЫ: полужирного моноширинного шрифта нет в тестовой
  теме Fyne (painter падает), вернуть bold — в TODO U-102.
  Регресс: pkg/fynemd tests, cmd/cterm helptext_test.go (таблица
  колонками, списки, шапка, реальное руководство). SPEC-TOUCH P5/T5,
  TODO U-102 (остаток: инлайн-начертание, ссылки, широкие таблицы).


## 2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0150): окно руководства (F1) — пункты списков больше
  не склеиваются в сплошной текст: каждый пункт с новой строки,
  продолжение с hanging-отступом по маркеру (helpJoinListItems,
  helpListMark, helpEmitListItem); таблица в узком окне переносится по
  словам, а не режется посимвольно. Тесты Test_HelpBlocks_MarkdownKinds
  (обновлён), Test_HelpBlocks_ListWrapLayout (новый).

- ДОБАВЛЕНО (PLAN-0063 P2/P3): ключи terminal.drag-to-wheel
  (auto|on|off, auto = вкл в --mobile) и terminal.alternate-scroll
  (умолчание вкл), разбор/валидация (fail-closed), пункты в настройках,
  переводы, WidgetConfig → fyneterm.Config; cterm/doc.go (пример YAML).
  Тесты config_test.go/Test_ParseDragToWheel.

- ДОКУМЕНТАЦИЯ: SPEC I7/I14, SPEC-MOBILE M10.2a (снято расхождение с
  кодом), SPEC-TOUCH T3.4a, manual RU/EN, man cterm.1/cterm.yaml.5,
  TODO U-99..U-101 (выполнены).


## 2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>

- ПЕРЕДЕЛАНО (замечание «не вижу маркеров выделения»): справка рисуется
  своим выделяемым представлением (моноширинная сетка, cmd/cterm/
  helpview.go) с ДВУМЯ РУЧКАМИ и подсветкой; длинное нажатие выделяет
  слово, ручки/drag меняют границы, панель «Копировать / Копировать
  всё / Отмена». Моноширинный вид — как less/man (таблицы и команды
  ровные). Старые Label-блоки и Layer убраны из справки.
  SPEC-TOUCH P5, manual RU/EN, TODO U-99.


## 2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (SPEC-TOUCH P5): выделение текста в справке - длинное
  нажатие включает режим выделения (протяжка выделяет текст), панель
  «Копировать / Копировать всё / Отмена»; «Отмена» возвращает прокрутку.
  Плавающий слой теперь выше панели overlay. Руководство RU/EN, TODO.


## 2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО: панель выделения больше НЕ widget.PopUp (overlay
  перехватывает все события — ручки не двигались). Теперь это плавающий
  объект содержимого (overlayHost), ручки работают при открытой панели;
  закрывается действием/«Отменой»/выходом из режима
  (Config.SelectionChanged). SPEC-TOUCH T4.6/T5.7, manual RU/EN.


## 2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (замечание пользователя): панель/ручки выделения.
  Вертикальное меню заменено компактной ГОРИЗОНТАЛЬНОЙ панелью
  (Копировать/Вставить/Выделить/Отмена), она ставится над выделением и
  не закрывает ручки (placeToolbar, Test_PlaceToolbar); SPEC-TOUCH
  T5.1/T5.7/T5.8 и руководство RU/EN/cterm.1 уточнены.


## 2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>

- УТОЧНЕНО (замечание пользователя 2026.11.25): как выделить ФРАГМЕНТ в
  --mobile. В режиме выделения протяжка расширяет диапазон (и с
  зажатым после удержания пальцем, и новым жестом); прокрутка — только
  после тапа ВНЕ выделения. SPEC-TOUCH T4.3/T4.6, руководство RU/EN,
  cterm.1, TODO.


## 2026.11.25 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0192): ручка высоты экранной клавиатуры при протяжке
  МЫШЬЮ из АВТО-режима скачком уводила размер в минимум. Причина:
  startSc брался как fyneosk.KeyScale()==0 («авто»), и первое же
  движение вниз давало отрицательный масштаб -> minKeyScale 0.2; шаги
  Ctrl+Alt± пересчитывали авто и работали. Введён oskEffectiveScale
  (авто -> rowH/(ширина/11)), oskScaleUnit использует его же; смещение
  берётся из DragEvent.Dragged (сумма), а не из абсолютной Position:
  ручка ездит вместе с панелью. Тесты
  Test_OSK_DragFromAutoKeepsScale, Test_OSK_DragUsesDeltaNotPosition.

- ИСПРАВЛЕНО (BUG-0193): в --mobile после --reset клавиатура стартовала
  в самом сжатом по вертикали виде. setOSK применял потолок «половина
  окна» к вырожденной канве 1 px (0.5 px) при неизвестной ширине панели:
  предел 0.0016 поднимался SetKeyScale до minKeyScale 0.2. Теперь
  oskHalfHeight игнорирует размер <= 1 px, oskScaleForHeight не считает
  предел при неизвестной ширине, 150-мс страховка старта повторяет
  applyOSKKeyScale по реальному размеру окна. Тесты
  Test_OSK_HalfHeightDegenerate,
  Test_OSK_MobileDefaultSurvivesDegenerateStart.

- ДОБАВЛЕНО: e2e harness/osk-drag.sh (свой Xvfb+xdotool):
  --reset + --osk + протяжка ручки вниз на 40 px -> плавный key-scale
  (не 0.2); --reset + --mobile -> стартовый scale 0.85. Включён в
  `make e2e-cterm` и harness/full.sh; на старом бинарнике оба
  сценария дают 0.2 (FAIL). Отчёты 0192/0193, SPEC L6d/M5.2d уточнены.


## 2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (U-97/U-98, SPEC I14a/I14b): новый документ
  cterm/SPEC-TOUCH.txt - работа с тачскрином в --mobile (термины,
  прокрутка, инерция, режим выделения с ручками, меню, безопасность,
  матрица TX-01..TX-12, этапы, пакеты). SPEC.txt: I14a (инерция),
  I14b (выделение пальцем) + строки в матрице соответствия §13;
  SPEC-MOBILE §7B ссылается на SPEC-TOUCH; FEATURES.md - пункт о
  выделении/меню; TODO U-97/U-98; руководство RU/EN и cterm.1 -
  длинное нажатие, ручки, меню без «Вырезать».


## 2026.11.25 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (PLAN-0062, TODO U-95, SPEC-MOBILE M11a): в мобильном
  режиме протяжка пальцем/ЛКМ ЛИСТАЕТ содержимое, как в Termux/Android:
  история терминала (fyneterm.Config.TouchScroll из cfg.Mobile),
  текст встроенной справки и список мобильных настроек. Fyne на
  десктопе drag-to-scroll не умеет - используется новый пакет
  pkg/fynetouch (Pane; Layer поверх выделяемых блоков справки, чтобы
  тапы/двойной тап/меню «Копировать»/колесо остались тексту).

- ИЗМЕНЕНО поведение планшета: протяжка больше НЕ выделяет диапазон
  (выделение - двойной/тройной тап, одиночный тап снимает); SPEC-MOBILE
  M10.2a переписано, добавлен раздел M11a.1-M11a.9 (§7B).

- ДОБАВЛЕНО: e2e harness/touch-scroll.sh (свой Xvfb, xdotool,
  снимки через xwd): --mobile - протяжка сдвигает экран и возврат
  пальца возвращает вид ТОЧНО; desktop - та же протяжка выделяет
  текст. Включён в `make e2e-cterm` и harness/full.sh.

- ДОКУМЕНТАЦИЯ: cterm/manual RU+EN, doc/man/cterm.1, TODO U-95,
  план doc/ai/plans/0062.plan-cterm-touch-scroll.txt.

- ТРЕБОВАНИЕ: в основную спецификацию cterm добавлен пункт
  SPEC.txt I14 «РЕЖИМ ПРОКРУТКА ПАЛЬЦЕМ» (drag-to-scroll) с условиями:
  области действия, 1:1, направление, шаг, пределы, сохранение
  выделения тапами, приоритет элементов управления, mouse reporting/
  alt-screen, независимые пути прокрутки, отсутствие инерции, состав
  регресса; строка в матрице соответствия §13. Зеркальный пункт
  журнала работ - TODO U-96-FINGER-SCROLL-REQ (ссылается на U-95).


## 2026.11.25 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0190, ярлык cterm/debian): не читался ~/.bashrc.
  debian-chroot без аргументов запускал только `bash -l` (login-shell
  читает профиль, но не .bashrc). Теперь `bash -l -c 'exec bash -i'`:
  профиль + интерактивный non-login с .bashrc; ветка `debian-chroot
  команда` не изменилась. Отчёт 0190.


## 2026.11.25 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0189): паритет Ctrl+Alt+=/- между физической и
  экранной клавиатурой. OSK отправляет символы «+»/«-»/«=», а действия
  osk-keys-up/down привязаны к KeyEqual/KeyMinus; normalizeOSKShortcutKey
  в SetShortcutHook приводит имена. Тест Test_NormalizeOSKShortcutKey;
  отчёт 0189.


## 2026.11.25 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0187): clamp высоты OSK считался по свёрнутому MinSize;
  свёрнутую клавиатуру можно было раздуть так, что после раскрытия (5/6
  рядов) она не влезала. Добавлены expanded rows/height; тест
  Test_OSK_CollapsedHandleRespectsExpandedRows.

- ИСПРАВЛЕНО (BUG-0188): при запуске в fullscreen клавиатура была низкой -
  osk.json не хранил scale-width, и SetKeyScale привязывал масштаб к новой
  ширине. Panel.ScaleWidth/SetScaleWidth + поле scale-width; тест
  Test_OSKState_KeyScale.


## 2026.11.25 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0183): при выходе в fullscreen не сохранялся размер
  клавиатуры. saveOSKState теперь вызывается в close intercept,
  OnClosed, OnEmpty и toggleFullScreen (до уничтожения окна), а не
  только по шагу/ручке/defer; key-scale не меняется. Тест OskState;
  отчёт 0183.


## 2026.11.25 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (запрос 2026.11.25): Ctrl+PageUp/PageDown — синонимы
  Alt+Left/Right — в вкладках больше НЕ ходят по кругу: на
  первой/последней останавливаются. Tabs.Next/Prev используют
  selectRelative с отказом за края; плитки по-прежнему цикличны.
  Тесты Test_Tabs_Switch/Test_TabSwitchKeys; SPEC U3/U9b, manual RU/EN.


## 2026.11.25 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (запрос 2026.11.25): Alt+Left/Right в режиме вкладок больше
  НЕ переключают по кругу: на первой/последней вкладке переход
  останавливается. Обработчик bindLayoutFocusToTabs использует
  Select(idx±1); плитки и Ctrl+PageUp/PageDown не меняются. Тест
  Test_LayoutFocusKeysTabsNoWrap; SPEC U3/U9b, manual RU/EN.


## 2026.11.25 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0182): `cterm --reset` не удалял osk.json - состояние
  клавиатуры (язык/key-scale/видимость) переживало сброс. Введён единый
  cterm.OSKStatePath (XDG/LOCALAPPDATA/Application Support), cmd/cterm
  делегирует ему; ResetTargets удаляет osk.json и osk-*.json (включая
  соседний с CTERM_STATE). --help/cterm.1/руководство RU/EN ссылаются на
  файл; тесты Reset; отчёт 0182.


## 2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕН BUG-0185: размер OSK, изменённый Ctrl+Alt±/меню/сбросом, не
  сохранялся до выхода и терялся при аварийном завершении. Теперь
  stepOSKKeys/resetOSKKeys/scheduleOSKFit пишут osk.json сразу; fit
  игнорирует вырожденную высоту 1 px на первом layout (иначе старт
  затирал saved scale минимумом).
  Проверка: файл содержит key-scale до закрытия окна.


## 2026.11.25 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0180): на планшете Ctrl+C не останавливал find, когда
  фокус был на OSK/кнопке/канве - Fyne отдаёт ShortcutCopy канве, а
  глобального обработчика не было; 0x03 не уходил в PTY. Добавлен
  installGlobalInterruptShortcut (ShortcutCopy + Custom Ctrl+C, overlay
  настроек/справки пропускается); тест Test_GlobalInterruptHandler;
  отчёт 0180.


## 2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕН BUG-0184: при уменьшении окна по высоте OSK мог быть выше
  окна, и нижние ряды уходили за край. overlayHost.onBottomOverflow +
  oskFitScale через 20 мс уменьшают клавиатуру до высоты окна; ручка и
  applyOSKKeyScale тоже не выходят за окно. Тесты
  Test_OSK_FitToWindowHeight/Test_OverlayLayout_BottomOverflowCallback;
  Relayout теперь явно прогоняет Layout при том же размере корня —
  иначе после смены MinSize клавиатура отрывалась/вылезала
  (Test_OverlayHost_RelayoutSameSize).


## 2026.11.25 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0179): паника NotInitialized (GLFW) при Ctrl+C.
  Tabs.watch после завершения процесса вызывал fyne.Do(CloseTab) ->
  Select -> OnActiveChange -> SetTitle, даже когда окно/GLFW уже
  закрывались. Добавлены Tabs.Shutdown/closed-гварды (watch/Select/
  CloseTab/updateBar), вызов Shutdown в close intercept/OnClosed/
  OnEmpty/defer; applyTitle/OnActiveChange проверяют windowClosed.
  Регресс Test_Tabs_ShutdownStopsWatchers; отчёт 0179.


## 2026.11.25 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0176): при нескольких плитках с РАЗВЁРНУТОЙ (zoom)
  плиткой Ctrl+Shift+стрелки не меняли окно. Fallback 0175 проверял
  только Count()>1, но не Zoomed(); теперь при zoom вызывается
  resizeWindow, как в одной вкладке. При обычных нескольких плитках -
  прежний ResizeActive. Тест Test_ResizeActionsInTilesZoomedPane;
  SPEC U4/L12; отчёт 0176.


## 2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕН (BUG-0075): resize во время mc красил хвосты строк
  ОСНОВНОГО экрана текущим цветом пера (панелью mc), после Ctrl+O
  оставались цветные полосы. Теперь padding строки использует её
  собственный фон l.bg; регресс Test_Resize_MainPaddingUsesLineBG.


## 2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНЫ BUG-0177/0178: (1) вертикальный размер OSK при горизонтальном
  расширении окна менялся — высота клавиш теперь фиксируется в пикселях
  (`Panel.scaleWidth`), resize окна её не меняет; ручной размер не
  клампится, авто ограничено половиной;
  (2) ручка OSK уменьшена с 8 до 4 px, чтобы не скрадывать строку
  терминала. Тесты Test_OSK_AutoClampOnWidthGrowth/ManualNotClamped/
  ResizeHandleGapMinimal; SPEC/SPEC-MOBILE/руководство обновлены.


## 2026.11.25 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0175): в режиме плиток при одной плите Ctrl+Shift+
  стрелки не меняли размер окна: tileHandler всегда звал ResizeActive и
  возвращался, а при одной плите сплита нет. При Count<=1 теперь
  вызывается resizeWindow, как в вкладках; при нескольких плитках -
  прежнее ResizeActive. Тест Test_ResizeActionsInTilesSinglePane;
  SPEC U4/L12; отчёт 0175.


## 2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (паритет вкладок/плиток, запрос 2026.11.24): Alt+Left/Right
  в режиме ВКЛАДОК переключают предыдущую/следующую вкладку (в плитках
  остаются геометрическим фокусом). bindLayoutFocusToTabs в реестре
  каждого листа; тест Test_LayoutFocusKeysSwitchTabs; SPEC U3/U9b/L10,
  manual RU/EN.


## 2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0174): в настройках захват Ctrl+Shift+: не работал —
  Fyne присылает ShiftLeft ещё и в TypedKey; capture принимал модификатор
  за готовую клавишу, NewBinding отвергал его, а mods уже сбрасывались.
  Теперь TypedKey игнорирует Ctrl/Alt/Shift, состояние сохраняется;
  Ctrl+Shift+: записывается как Ctrl+Shift+;. Регресс
  Test_BindingCapture. Отчёт doc/ai/bugs/0174.cterm-shortcut-capture-modifier.txt.


## 2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0173): сброс/рост клавиш мог сделать OSK выше
  половины высоты окна (альбом). Добавлены oskMaxHeight/oskClampScale/
  resetOSKKeyScaleClamped; ограничение применяется в reset/step/apply
  и в ручке. Реализована ручка высоты OSK (SPEC L6d/M5.2d, TODO U-94):
  drag вверх/вниз меняет key-scale, двойной клик — сброс, VResize,
  сохранение osk.json. Тесты osk_resize_test.go. pkg/fyneosk не
  менялся (другой агент).


## 2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>

- ДОКУМЕНТИРОВАНО (запрос пользователя 2026.11.24): высота экранной
  клавиатуры перетаскивается мышью за верхнюю границу, как граница
  плитки; drag меняет key-scale (не размер окна), NsResize/подсветка,
  clamp, двойной клик - сброс, сохранение в osk.json. Требования:
  cterm/SPEC.txt L6d, cterm/SPEC-MOBILE.txt M5.2d; задача U-94 в
  cterm/TODO.txt. Код/OSK не менял - клавиатуру ведёт другой агент.


## 2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>

- PLAN-0061, часть P2: terminal.copy-on-select-target
  auto|primary|clipboard|both|off (legacy copy-on-select bool; auto -
  прежнее PRIMARY); настройка в окне, --copy-on-select принимает новые
  значения, man cterm.1/cterm.yaml.5, руководство RU/EN. cterm.Config →
  fyneterm.Config.CopyOnSelectTarget. Тесты cterm/flags и pkg/fyneterm.
  Ctrl+Insert/Shift+Insert не трогал: клавиатуру ведёт другой агент.


## 2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>

- PLAN-0061, часть P1: Shift+click расширяет выделение, Ctrl/Alt+drag -
  блочное выделение с trim, границы слова через Config.WordSeparators
  (по умолчанию пунктуация разделяет слова). Обновлены SPEC I5 и
  руководство RU/EN; тесты pkg/fyneterm. Остаток P1 - logicalLine с
  переносами, ключи cterm, Unicode/CJK. pkg/fyneosk/OSK не трогали -
  его ведёт другой агент.


## 2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0171): на планшете сброс высоты клавиш ставил авто
  (rowH=110 в --mobile-fullscreen) вместо мобильного умолчания 0.85;
  на Linux --mobile без fullscreen rowH=56, поэтому было ОК. Сброс
  возвращает умолчание режима (oskDefaultKeyScale), старый osk.json с
  key-scale:0 мигрирует в 0.85. Тесты Test_OSKDefaultKeyScale,
  Test_OSKReset_MobileUsesDefault. Отчёт 0171.

- ИСПРАВЛЕНО (BUG-0172): на планшете Ctrl+C не останавливал `find /`
  при оставшемся выделении - Fyne ShortcutCopy копировал и не слал 0x03.
  Теперь Ctrl+C всегда SIGINT, кроме явной привязки copy к Ctrl+C;
  Ctrl+Shift+C копирует. Тесты Test_Terminal_CtrlCAlwaysInterrupts/
  CtrlCExplicitCopy (до фикса падают). SPEC I4, руководство RU/EN.
  Отчёт 0172.


## 2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>

- ЗАВЕДЁН PLAN-0061 (паритет копирования/вставки текста с xterm, VTE,
  Konsole, kitty, Alacritty, WezTerm, Windows Terminal): матрица
  «сейчас/цель», официальные web-источники, этапы P0-P6, риски,
  «Пакеты»; TODO U-87..U-93. План связан с BUG-0059 (тач) и закрывает
  TODO U-7г (paste safety). Требует утверждения до P1.

- ИСПРАВЛЕНО (BUG-0170): в окне справки колесо мыши прокручивало в
  обратную сторону. helpBody.Scrolled передавал +DY в scrollBy, хотя
  Fyne DY>0 - вверх, а Offset.Y+ - вниз; терминал использует правильный
  знак. Тесты Test_HelpWindow_WheelScrolls/Test_HelpBody_WheelStep
  теперь проверяют направление; отчёт
  doc/ai/bugs/0170.cterm-help-wheel-direction.txt.


## 2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>

- ДОКУМЕНТИРОВАНО (руководство пользователя, RU/EN): новый раздел
  «Выделение текста» / "Text selection" — протяжка, двойной/тройной
  клик и протяжка после них, Shift-перекрытие отчёта мыши, PRIMARY и
  средняя кнопка, copy-on-select, Ctrl+Shift+C/V/A, контекстное меню;
  таблица способов и раздел «Паритет с классическими терминалами Linux»
  (xterm, GNOME Terminal/VTE, xfce4-terminal, Konsole): что совпадает
  (drag/double/triple, история, автопрокрутка, Shift, PRIMARY,
  copy-on-select, Ctrl+Shift+C/V) и чем отличается (нет Shift+клика для
  расширения, блочного Alt+drag и выделения с клавиатуры; слово —
  непустой фрагмент; тройной клик — видимая строка; переносы при
  копировании сохраняются). Отмечены мобильные жесты и OSC 52.
  Тест manual_test.go проверяет наличие разделов в ОБОИХ языках;
  SPEC I5 уточнён (copy-on-select — PRIMARY, Ctrl+Shift+C — оба буфера).


## 2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>

- УТОЧНЕНЫ СОЧЕТАНИЯ (без конфликтов): Ctrl+Alt+K — клавиатура;
  Ctrl+Alt+= / Ctrl+Alt+- — высота, Ctrl+Alt+0 — сброс; Ctrl+Shift+0 —
  выравнивание плиток; Ctrl+Shift+; — сброс прозрачности (рядом с
  Ctrl+Shift+,/.); TabMoveTo-10 — Ctrl+Alt+Shift+0. LayoutEqualize ушёл
  с KeyEqual (иначе Matches игнорировал Shift и перехватывал Ctrl+Alt+=).
  Обновлены defaults/settings/меню/man/manual/SPEC/confdoc; тесты
  Test_Config_OSKKeysDefaults/Dispatch, Test_Keybindings_OpacityDefaults.

- Alt+Backspace — паритет с xterm/vte: удаление слова (SPEC I13);
  pkg/fyneterm Test_Terminal_AltBackspace.


## 2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>

- УПРАВЛЕНИЕ КЛАВИАТУРОЙ: единая группа Ctrl+Alt — Ctrl+Alt+K toggle,
  Ctrl+Alt+= / Ctrl+Alt+- высота клавиш, Ctrl+Alt+0 сброс
  (keybindings.osk-keys-up/down/reset; действие/пункт меню «Reset Keys»).
  TabMoveTo 10-я позиция перенесена на Ctrl+Alt+Shift+0; LayoutEqualize —
  Ctrl+Alt+E (не KeyEqual, иначе Matches игнорировал Shift и перехватывал
  Ctrl+Alt+=). Обновлены defaults, settings, меню, man/manual/SPEC,
  generated README/confdoc; тесты Test_Config_OSKKeysDefaults/
  Test_Config_OSKKeysDispatch и меню.


## 2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0169, замечание пользователя): в мобильных настройках
  (--mobile) расширенные секции появлялись ВЫШЕ переключателя
  «Расширенные настройки», а не после него. buildMobile добавлял чекбокс
  в конец списка всех секций, а «Цвета» и следующие расширенные секции
  стояли между базовыми. Теперь порядок: базовые секции (Общие/
  Оформление/Клавиатура) -> чекбокс -> остальные секции; при включении
  дополнительные настройки появляются ниже чекбокса. Регресс: порядок в
  Test_SettingsEmbedded_MobileList (до фикса падает: adv=9, первая
  расширенная секция=2). Alt+N/Ctrl+PageUp/PageDown (settings_keys.go)
  идут по mobileGroupsOrder, чтобы навигация совпадала с визуальным
  порядком. SPEC-MOBILE M13.1/M13.2/M13.13.
  Отчёт: doc/ai/bugs/0169.cterm-mobile-advanced-order.txt.


## 2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0168): старт `cterm --osk`/`--mobile` писал дважды
  Fyne "Failed to focus object which is not part of the canvas' content".
  Причина: fyneosk.Panel зовёт onDone (SetOnDone/refocus) уже при
  первичной сборке (SetLanguage/buildLayoutPage) и при смене масштаба UI,
  до AttachTab; refocus ставил фокус на ещё не вставленный терминал.
  Теперь refocus выходит при !termAttached; после AttachTab фокус ставит
  focusActiveSheet. Регресс: harness/osk-state.sh запускает
  --mobile --osk и требует ноль "Failed to focus object" (на старом
  бинарнике 2 и FAIL). Отчёт: doc/ai/bugs/0168.cterm-osk-start-focus-error.txt.

- ДОКУМЕНТИРОВАНО: cterm/SPEC.txt W11c (фокус при старте с OSK).


## 2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0167): при изменении размера клавиатуры/масштаба UI
  окно иногда «прыгало» на несколько пикселей. Причина: applyUIScaleWith
  менял клетку и высоту OSK, но не звал snap.adopt и делал no-op
  win.Resize(Canvas().Size()); первая Snap после этого считала окно
  «внешним» и выравнивала его по новой сетке+клавиатуре. Теперь есть
  adoptLayout (snap.go) - единая точка «раскладка изменилась» для
  setOSK/stepOSKKeys/applyUIScaleWith; no-op Resize убран, стартовые
  размеры (пиксели/сетка/мобильный fallback) помечаются snap.locked.
  Инвариант зафиксирован в cterm/SPEC W11b.

- ТЕСТЫ: Test_AdoptLayout_KeyboardChangeKeepsWindow,
  Test_Snapper_FirstSnapWithoutAdoptWouldResize,
  Test_Snapper_LockedKeepsRestoredWindow, Test_AdoptLayout_NilSafe.
  Стенд X11: OSK keys/UI scale/показ-скрытие/плитки/маленькое окно/F11 -
  геометрия постоянна. Отчёт: doc/ai/bugs/0167.cterm-window-jumps-on-osk-size.txt.


## 2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>

- УСКОРЕНО включение прозрачности (0162 §5.5/§5.6; замер на планшете).
  - cterm/setup.go: App.WallpaperSetting хранит исходное window.wallpaper
  (при opacity=1 Setup заменяет его на "none" и подложку не грузит).
  - main.go: после Show() подложка ЗАГРУЖАЕТСЯ в фоне (ResolveWallpaper),
  ставится на листы; активный лист прогревается PrewarmWallpaper().
  Окно настроек тоже прогревает фон при открытии.
  - Ускорены scaleCover/drawScaled/boxBlur в pkg/fyneterm (см. ChangeLog
  пакета): на планшете включение прозрачности 587 -> 176 мс (с
  прогрессом), первый кадр с прозрачностью 2335 -> 783 мс, «тихий»
  кадр 231 -> 1.7-2.0 мс.
  - ТЕСТ: Test_Setup_KeepsWallpaperSettingAtOpaque.


## 2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0166): cterm падал на старте на живом X11 -
  SIGABRT в glfwCreateWindow (`_glfwGrabErrorHandlerX11: Assertion
  _glfw.x11.errorHandler == NULL`). Причина: applyWindowIcon() запускал
  запись иконки через Xlib из горутины ДО win.ShowAndRun() (первая
  запись в расписании - 0 мс), одновременно с созданием окна GLFW.
  Теперь сначала win.Show() (окно создано), затем applyWindowIcon(),
  затем win.ShowAndRun(); Show идемпотентен. Проверено: 3/3 запуска без
  падения, CTERM_FRAME_CHECK и коридор/term-basics зелёные. Отчёт:
  doc/ai/bugs/0166.cterm-icon-x11-startup-crash.txt.

- ИСПРАВЛЕНО (инцидент, не код приложения): e2e-скрипты
  (corridor.sh/fullscreen.sh) убивали ЧУЖОЙ xfwm4 через `pkill -x
  xfwm4`, из-за чего в рабочей сессии `:0` пропали рамки окон. Теперь
  скрипты запускают свой Xvfb/свой WM и снимают ТОЛЬКО свой PID;
  term-basics.sh чужой WM не трогает вовсе. Правило добавлено в
  AGENTS.md, замечание - в doc/ai/e2e-corridor.txt §3.4.


## 2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0164, замечание пользователя): после выхода из mc по
  F10 на экране оставались панели mc, а Ctrl+L «не очищал» терминал.
  Причина - в pkg/vt.VisibleCells (переиспользуемый снимок не очищал
  пустые/короткие строки; см. ChangeLog пакета vt). Исправление в
  pkg/vt, приложение не менялось. Регресс: harness/term-basics.sh
  (снимок окна до/после: Ctrl+L и mc/F10; до фикса красный), включён в
  `make e2e-cterm` и `harness/full.sh`.

- ИСПРАВЛЕНО (BUG-0165): при старте Fyne писал «Failed to focus object
  which is not part of the canvas' content, menu or overlays».
  focusActiveSheet теперь ставит фокус через focusTab, а focusTab не
  фокусирует неразложенный виджет (нулевой размер). Регресс
  Test_FocusTab_NotInContent.

- ДОКУМЕНТИРОВАНО: PLAN-0060 - типовая матрица проверок эмулятора
  (vttest, esctest2, коридор, conformance-тесты), что покрыто и остаток.


## 2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>

- Завершена оптимизация производительности кадра (BUG-0162 §8.7) и
  устранены дефекты отрисовки: кадр cterm отдаётся полосами, поэтому
  Fyne перезаливает только изменившиеся полосы (на мигании курсора
  ~0,2 МБ вместо 6,2 МБ); строка рисуется только в своей пиксельной
  полосе (старые символы при перерисовке больше не застревают); смена
  шрифта с теми же метриками перерисовывает кадр целиком. Изменения -
  в pkg/fyneterm, приложение (cmd/cterm) не менялось. Замер и команды
  перезамера на планшете - doc/ai/bugs/0162.cterm-frame-repaint-cost.txt.


## 2026.11.23 [Пн] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕН BUG-0162 («cterm тормозит»): см. doc/ai/bugs/
  0162.cterm-frame-repaint-cost.txt. В приложении изменений отрисовки
  нет - стоимость кадра снижена в pkg/fyneterm (кэши масок глифов и
  готового фона: 369 -> 80 мс на кадр 1800x855, ARMv7).

- ДОБАВЛЕНО (prof.go): снятие CPU-профиля по требованию -
  CTERM_CPUPROFILE=<файл>, CTERM_CPUPROFILE_SECS=<сек, 15 по умолчанию>;
  по истечении срока профиль дописывается и процесс завершается.
  В обычном запуске (без переменной) ничего не делает. Именно так
  найдена причина тормозов: флаг сборки gui, вызов из main до
  ensureEGLPlatform.


## 2026.11.23 [Пн] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕН BUG-0161: в панели задач XFCE4 (X11) кнопка окна показывала
  заглушку вместо иконки с «$_». _NET_WM_ICON существовал, но пустой (0
  элементов): Fyne 2.8.2 пишет иконку окна отложенно и на X11 пустым
  значением, а обходная запись через Xlib завершалась после первого
  успеха и могла быть стёрта. Теперь icon.go пишет иконку по расписанию
  windowIconWrites (8 записей за ~2.5 с) через runIconWrites; регресс
  Test_Icon_WritesRepeatAfterSuccess, Test_Icon_WritesKeepGoingAfterErrors;
  на стенде 4/4 запусков с иконкой. Отчёт:
  doc/ai/bugs/0161.cterm-taskbar-icon-empty-neticon.txt. BUG-0160
  (Aurora/Wayland) — другой случай, остаётся открытым.


## 2026.11.23 [Пн] (модель AI-ассистент, pi) <AI/pi>

- РАЗОБРАН BUG-0160 (плитка cterm в свотчере Aurora - иконка без
  «$_»): окно не сообщает Wayland app_id. Патченный GLFW в ветке
  wl_shell зовёт только set_title (app_id есть лишь в xdg/libdecor
  ветках, в Aurora они не работают), а Fyne отдаёт заглушку
  «missing-id-…», потому что cterm создаёт приложение через app.New().
  lipstick ищет элемент лаунчера по app_id окна (SwitcherItem.qml:217)
  и рисует подстановку. Отчёт: doc/ai/bugs/0160.cterm-wayland-appid-
  taskbar-icon.txt; план - set_class в патче GLFW + app.NewWithID
  ("cterm"), регресс Test_Desktop_AppId + смоук WAYLAND_DEBUG.
  Исправление не внесено (нужна пересборка RPM и проверка на планшете).


## 2026.11.23 [Пн] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (замечание пользователя 2026.11.23, NS220: «уровень
  прозрачности не сохраняется»): в ярлыках меню ОС
  (/usr/share/applications/cterm.desktop и cterm-debian.desktop) оказались
  аргументы `--opacity 0.7`, а флаг по SPEC C8 важнее window.yaml — уровень,
  выставленный Ctrl+Shift+comma/period или в «Настройки → Состояние»,
  исправно записывался в файл состояния и НИКОГДА не применялся (при каждом
  старте 0.7). Ярлыки исправлены (копии .bak-* рядом), в window.yaml записан
  текущий уровень 0.7. Защита от повторения: cmd/cterm
  Test_Desktop_NoStatePinningFlags — Exec= в deploy/*.desktop и
  cterm-launcher.sh не должны задавать флаги состояния (--opacity/
  --font-size/--ui-scale/-g/-F); в руководствах (ru/en §7) добавлено правило
  «стартовое значение задаётся один раз, в ярлыке его быть не должно».
  SPEC C8 не менялся: приоритет «флаги > файл состояния» остаётся, поэтому
  прозрачность, заданная в ярлыке, не сохраняется по определению.


## 2026.11.23 [Вс] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0156, csshd в Debian-chroot на NS220 не обслуживал
  подключения): /proc внутри chroot был ПУСТ (bind-точка отваливалась —
  /home на Aurora под autofs), и privsep-монитор не мог перезапустить себя
  через /proc/self/exe. aurora/scripts/debian-chroot монтирует
  proc/sys/devpts СВОИМИ ФС и проверяет /proc/self; deploy/csshd-chroot.service
  переведён на KillMode=control-group (stop убивает воркеры и освобождает
  2222 — раньше «осиротевший» процесс держал порт и старт падал с
  «address already in use»). Учётке в chroot задан пароль; вход проверен:
  cssh -p 2222 user@192.0.2.15 → uid=100000, в сессии работает mc.
  Тест cmd/csshd Test_CsshdChrootService; документация 08-DEVICE-FACTS §8.10.


## 2026.11.23 [Вс] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (U-82): csshd на планшете не запускался сам — в Debian-chroot нет
  systemd (нет PID 1), поэтому юнит внутри chroot не работает. Добавлен
  юнит systemd ХОСТА deploy/csshd-chroot.service (ExecStart =
  debian-chroot /usr/local/bin/csshd -D -f /etc/cssh/csshd.yaml,
  Restart=on-failure, RequiresMountsFor=<home>/chroot/debian) + тест
  cmd/csshd Test_CsshdChrootService. Установлен и включён на NS220:
  active/enabled, слушает 2222 (22 занят системным sshd), stop освобождает
  порт. Документация: aurora/doc/08-DEVICE-FACTS.md §8.10.


## 2026.11.23 [Вс] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0145, «в mc не работают стрелки экранной клавиатуры»):
  панель слала жёсткие CSI-последовательности, а mc включает DECCKM и ждёт
  SS3. Теперь названные клавиши отдаются приложению (fyneosk.Sink.KeyMods →
  Panel.SetKeyMods) и кодируются терминалом (fyneterm.Terminal.SendKey с
  AppCursor и кодом Backspace); Sink.Key шлёт TypedKey вместо KeyDown.
  Test_Terminal_SendKeyAppCursor (падал до фикса),
  TestPanel_KeyModsForSpecialKeys; e2e mc (стрелка ↓ двигает подсветку).

- ИСПРАВЛЕНО (BUG-0144, «Ctrl+A выделяет всё»): Fyne отдаёт Ctrl+A как
  fyne.ShortcutSelectAll; обработчик вызывал SelectAll напрямую, и bash не
  получал 0x01. Теперь ShortcutSelectAll = обычное сочетание Ctrl+A:
  сначала привязки реестра (select-all по умолчанию на Ctrl+Shift+A), иначе
  управляющий символ в программу. Test_Terminal_CtrlASelectAll.


## 2026.11.23 [Вс] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0143, «не сохраняется масштаб шрифта на планшете»):
  автоподбор масштаба (U-57) перекрывал сохранённый при каждом старте, при
  выходе по сигналу состояние писалось из снимка на СТАРТЕ, обработчика
  SIGTERM не было. Теперь в состоянии есть ui-scale-auto (ручной масштаб
  не пересчитывается; Ctrl+0 возвращает автоподбор), состояние
  сохраняется ДО закрытия окна по SIGTERM/SIGINT/SIGHUP (signals.go),
  масштаб берётся живой. Test_State_UIScaleAutoRoundTrip, e2e
  harness/state-save.sh.

- ИСПРАВЛЕНО (BUG-0141/0142, системно про диалоги на планшете): в
  мобильном режиме диалоги растягиваются на 95%x85% доступной площади
  (Grow по умолчанию, подтверждения — Compact), кегль текста темы не
  меньше 18 логических px (mobileTextSize), области списка/образца
  считаются от площади диалога, образец шрифта — с учётом uiScale и не
  мельче 22 px. Тесты Test_FontDialog_UsesScreen, Test_FilePicker_UsesScreen,
  Test_MenuTouchTextSize.


## 2026.11.23 [Вс] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0139, системно): все модальные окна переведены на общий
  конструктор cmd/cterm/dialog.go — размер не больше канвы минус поля минус
  высота экранной клавиатуры, тело в прокрутке, кнопки всегда видны,
  центрирование по доступной области. Переведены: шрифт, цвет, путь темы,
  запись сочетания, переименование вкладки, подтверждение закрытия, файл.
  Тесты Test_AppDialog_FitsCanvas/AboveOSK + структурный страж.

- ИСПРАВЛЕНО (BUG-0138): окно прыгало и уезжало за край после --reset +
  --mobile — прижатие к низу в оконном режиме и расчёт позиции по
  логическому размеру при масштабе 1 в момент расчёта. Теперь прижимаем
  только полноэкранные представления, масштаб = max(canvas, preShowScale);
  Test_ShouldPinToBottom, e2e harness/start-modes.sh.

- ИСПРАВЛЕНО (BUG-0140): состояние клавиатуры (видимость, масштаб) не
  сохранялось без --osk. Теперь osk.json хранит visible/visible-set,
  состояние пишется всегда, --osk только принудительно показывает при
  старте, иначе восстанавливается сохранённая видимость.
  Test_OSKState_VisibleAndScaleSaved, Test_WantOSKAtStart.


## 2026.11.23 [Вс] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0137, пользователь: «сохранил тему под названием темы по
  умолчанию — файл создаётся, но не используется»): resolveTheme проверял
  встроенную тему ПЕРВОЙ; теперь порядок: theme.file -> файлы каталогов тем
  (theme.dir, пользовательский) -> встроенная, т.е. пользовательский файл
  перекрывает встроенную с тем же именем (удаление возвращает встроенную).
  Авто-сохранение правок при «ОК» (persistThemeDraft) использует имя
  текущей темы без суффиксов. Test_ResolveTheme_UserFileOverridesBuiltin
  (падал до фикса), Test_Settings_ThemeAutosaveOnOK; SPEC U2a-1.

- ИСПРАВЛЕНО (BUG-0135): диалог выбора цвета сжимался до MinSize (232 px),
  ползунок R/G/B ~75 px; теперь размер от канвы (320..560, не шире канвы),
  прокрутка, ползунки >=150 px. Test_ColorPicker_FitsMobile/Size.

- ИСПРАВЛЕНО (BUG-0136): старт после --reset «маргал» (компенсация DPI
  после Show, до первого кадра Fyne отдаёт Scale()==1). Теперь preShowScale
  (FYNE_SCALE/DPI монитора) применяется ДО показа окна, пост-проверка
  идемпотентна (DoAndWait). Test_DetectedScale, Test_ApplyDefaultSizeFix;
  e2e harness/start-modes.sh (FYNE_SCALE=1.4: 800x600, одна проверка).


## 2026.11.23 [Вс] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0135): диалог выбора цвета на планшете сжимался до
  MinSize (232 px logical), ползунок R/G/B получался ~75 px и «обрезался».
  Теперь размер задаётся от канвы (320..560, не шире канвы), содержимое в
  прокрутке; ползунки >= 150 px. Test_ColorPicker_FitsMobile,
  Test_ColorPickerSize.

- ИСПРАВЛЕНО (BUG-0136, старт после --reset «маргал»): размер окна
  компенсировался ПОСЛЕ показа окна (гонка: Fyne отдаёт Scale()==1 до
  первого кадра) — окно появлялось раздутым и скачком уменьшалось. Теперь
  масштаб оценивается ДО Show (FYNE_SCALE, иначе DPI монитора — как у
  Fyne), проверка после Show идемпотентна (DoAndWait) и второй resize не
  делает: Test_DetectedScale, Test_ApplyDefaultSizeFix; e2e
  harness/start-modes.sh (FYNE_SCALE=1.4: 800x600, одна проверка).

- СДЕЛАНО (U-71, замечание «тему сохранять не очень просто»): правки
  цветов сохраняются в файл темы при «Применить»/«ОК» (persistThemeDraft;
  встроенная тема не затеняется — суффикс -custom); без правок не пишем.
  Test_Settings_ThemeAutosaveOnOK; SPEC U2a-1.


## 2026.11.23 [Вс] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (требование пользователя, U-69/U-70): отдельный план выделения
  текста на планшете — doc/ai/plans/0059.plan-cterm-mobile-text-selection.txt
  (сравнение Android-канона, iOS-лупы, tmux copy-mode и терминальных
  «умных» выделений; выбранное решение: долгое нажатие = слово + маркеры +
  панель действий, снап к слову, автопрокрутка, лупа, блочное выделение,
  «выделить ссылку», клавиатурный copy mode; этапы P1-P6, риски, критерии
  приёмки, открытые вопросы Q1-Q4). Запись в PLANS-STATUS, требование
  SPEC U14, пункты TODO U-69 (план — готов, ждёт утверждения) и U-70
  (реализация по этапам).


## 2026.11.23 [Вс] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0132): в --mobile не было экранной клавиатуры — регресс
  правки cfg.OSK=cfg.MobileFullScreen; теперь OSK включается в любом
  мобильном режиме, а рост окна до 800x743 устранён в подгонке
  (snapper.locked — размер по умолчанию не выравнивается под клетки).

- ИСПРАВЛЕНО (BUG-0133): --osk прижимало окно к низу в смешанных единицах
  (логический размер × масштаб поверх вычитания из физического экрана) —
  при DPI 1.4 окно уезжало за экран; bottomPinnedPosition считает всё в
  физических пикселях и не уводит окно за пределы.

- ИСПРАВЛЕНО (BUG-0134): Ctrl+PgUp/PgDn с экранной клавиатуры не
  переключали вкладки/плитки — в fyneosk.sendKey сочетания предлагались
  только при Shift (m&1); теперь любой модификатор (m != 0) идёт сначала в
  приложение (Registry.DispatchShortcut), иначе — в PTY как раньше.

- ТЕСТЫ: Test_Flags_Mobile, Test_BottomPinnedPosition, Test_TabActions,
  TestPanel_ShortcutHook_CtrlSpecial (падал до фикса), e2e
  harness/start-modes.sh; отчёты doc/ai/bugs/0132..0134.


## 2026.11.23 [Вс] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (U-67, замечание пользователя): первый старт давал окно
  1134x825 вместо 800x600 — Fyne меряет в логических единицах и умножает
  на масштаб канвы (DPI ОС ~1.4). Теперь при размере по умолчанию масштаб UI
  = 1/масштаб_канвы, окно = 800x600/масштаб_канвы, компенсация применяется
  после Show (до показа Fyne отдаёт Scale()==1): окно ровно 800x600
  физических пикселей, сетка 80x25 при любом DPI; явный --ui-scale
  отключает компенсацию. Тест Test_DefaultSizeForScale, e2e
  harness/desktop-default-size.sh (FYNE_SCALE=1.4).


## 2026.11.23 [Вс] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (требование пользователя, U-66): уточнены режимы старта после
  --reset: (1) десктоп — 800x600/80x25/1.0; (2) десктоп -F — тот же кегль,
  просто больше клеток; (3) --mobile без --mobile-fullscreen — тоже
  800x600/80x25/1.0, клавиатура автоматически НЕ включается (было: окно
  росло до 800x743 на высоту клавиатуры); (4) --mobile --mobile-fullscreen
  — автоподбор под 80..82 колонки портрета. Правка cterm/flags.go
  (cfg.OSK = cfg.MobileFullScreen), Test_WantsDesktopDefaultSize,
  e2e harness/desktop-default-size.sh; SPEC W11d, SPEC-MOBILE
  M2.1a/M5.1.


## 2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (W11d/U-65, запрос пользователя): первый запуск на десктопе —
  главное окно 800x600 при сетке 80x25 (умолчание window.width/height);
  главнее -g, явная конфигурация, состояние окна, -F/--maximize/--mobile.

- ИСПРАВЛЕНО (замечание «слишком большой шрифт» на десктопе): автоподбор
  масштаба U-57 теперь только для планшетного представления
  (--mobile --mobile-fullscreen) и только без явного масштаба; оконный
  --mobile на десктопе кегль не меняет (было 1.3-1.9 => до 16 pt).
  Test_MobileAutoScaleAllowed; e2e harness/desktop-default-size.sh.


## 2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (U-64, замечание пользователя): пункты меню «Увеличить/
  Уменьшить клавиши» показывали процент высоты («(85%)») — убрано, только
  путало (процент считался от ширины клавиши, а не от экрана). Регресс
  Test_OSKKeysLabelsNoPercent; SPEC-MOBILE M5.2b.


## 2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (U-57, запрос пользователя): автоподбор масштаба в --mobile —
  в портрете 80 колонок (mobileFitScale: ширина/(клетка*(80+1)), потолок
  по строкам, предел 0.1..10). Явный --ui-scale/CTERM_UI_SCALE главнее;
  Ctrl+0 возвращает к автоподобранному. На NS220: масштаб 1.48, 80x46
  (было 150x98 при кегле 12). Test_MobileFitScale; harness/mobile-fit.sh.

- ДОБАВЛЕНО (U-58): в мобильном режиме внутренний отступ меню/списков 12
  вместо 2 — строка вдвое выше (Material 48 dp, HIG 44 pt):
  touchMenu + menuInnerPaddingTouch. Test_MenuTouchPadding.

- ИСПРАВЛЕНО (U-59): клавиатура по умолчанию «чуть ниже» — не через
  FYNEOSK_ROW (в портрете высота ряда считается от ШИРИНЫ клавиши), а
  key-scale 0.85 (mobileOSKKeyScale, если в osk.json нет сохранённого).
  Test_MobileOSKKeyScale; harness/mobile-fit.sh сравнивает с квадратной.

- ДОБАВЛЕНО (запрос пользователя): ярлык «cterm (debian)» —
  deploy/cterm-debian.desktop (cterm-launcher ... -e
  /usr/local/bin/debian-chroot), в build-rpm.sh и cterm.spec; регресс в
  Test_DeployDesktop; установлен на NS220, сеанс Debian 12 в chroot
  проверен (cols=80, вход в chroot через setuid-хелпер).

- ДОБАВЛЕНО (SPEC U13 / TODO U-61): проект контекстного меню по ДОЛГОМУ
  нажатию (тач): fyne.SecondaryTappable + свой таймер 500 мс в
  MouseDown(ЛКМ) для драйвера GLFW, U-62 — маркеры границ выделения.

- ДОКУМЕНТИРОВАНО: NS220 — sudo (sudoers.d/10-user-su), локаль ru_RU.UTF-8
  в chroot Debian (locales + locale-gen + /etc/default/locale);
  aurora/doc/08-DEVICE-FACTS.md §8.9.


## 2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0131, «cterm не стартует на NS220»): в
  deploy/cterm.desktop не было X-Nemo-Application-Type=no-invoker —
  lipstick оборачивал запуск в invoker/booster, и запуск висел десятки
  секунд (в ps копились invoker в poll). Добавлены no-invoker,
  X-Nemo-Single-Instance=no и [X-Sailjail] Sandboxing=Disabled (закрывал
  /run/display и /dev/mali0). Регресс Test_DeployDesktop.

- ДОБАВЛЕНО (SPEC U12 / TODO U-56, запрос пользователя): выделение и
  копирование текста в окне помощи (сейчас widget.RichText — выделения
  нет): модель отрезков, выделение мышью и тачем, «Выделить всё»,
  Ctrl+C/пункт меню, копирование в буфер с сохранением переводов строк.


## 2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (сборка на планшете, BUG-0130/цели aurora-rpm): перед сборкой
  скрипт делает `mount -o remount,exec /home` — на планшете /home noexec, и
  без этого «sh: go: Permission denied» (после перезагрузки планшета
  remount сбрасывается). Проверено: RPM 0.0.22-1 пересобран и установлен на
  NS220, приложение запускается из лаунчера (лог: mobile window 1200x1920,
  сеанс стартовал).


## 2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0130, планшет): «увеличить плитку» (Ctrl+Shift+стрелки,
  пункты меню «Размер плитки») в режиме плиток с ОДНОЙ плиткой откатывалось
  на изменение размера ОКНА (сплита нет) — окно росло на клетку за нажатие
  и в --mobile/полном экране уходило за пределы экрана. Теперь: в плитках
  окно не меняется никогда (двигается только граница, при одной плите —
  no-op); в --mobile/--mobile-fullscreen/F11/WM fullscreen/maximized размер
  окна запрещён (windowResizeAllowed, в журнал «window resize ignored»);
  resizeWindowByCells получил потолок — размер экрана. Тесты
  Test_TileHandler_TilesResizeKeepsWindow (до фикса падал),
  Test_WindowResizeAllowed, Test_ResizeWindowByCells; e2e Xvfb (--mobile,
  tiles 1x1: окно 800x743 неизменно).

- ИСПРАВЛЕНО (BUG-0129): добавление вкладок расширяло окно — tabBarScroll
  возвращал в MinSize ширину содержимого; теперь ширина как у widget.Scroll
  (панель прокручивается). Test_Tabs_BarMinSizeKeepsWindow + e2e (5 вкладок
  с длинными заголовками — окно неизменно).


## 2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0129, регресс): добавление вкладок расширяло ОКНО по
  горизонтали вместо прокрутки панели. Причина — обёртка tabBarScroll
  (сделана ради высоты панели в BUG-0121) возвращала в MinSize ширину
  СОДЕРЖИМОГО (сумму плашек), тогда как widget.Scroll намеренно отдаёт
  max(32, minSize): иначе горизонтальная прокрутка распирает родителя.
  Теперь ширина не зависит от вкладок (высота — «ряд + резерв полосы»).
  Регресс: Test_Tabs_BarMinSizeKeepsWindow (до фикса ширина контейнера
  росла) + e2e tabs-window.sh (5 вкладок с длинными заголовками — окно
  неизменно). Заодно отмечено, что артефакты mc после Ctrl+O (BUG-0075)
  по-прежнему ОТКРЫТЫ.


## 2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО: лаунчер Aurora БЕЗ аргументов запускает
  `--mobile --mobile-fullscreen` (это планшетная точка входа; иначе из
  меню/ярлыка открывалось десктопное окно с отдельными окнами
  справки/настроек, которые на тачскрине не закрыть). Тест лаунчера:
  «без аргументов — мобильный режим».


## 2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (U-53): цели Makefile cterm `aurora-rpm` и
  `aurora-rpm-install` (синоним `aurora-install-rpm`). Сборка идёт НА
  ПЛАНШЕТЕ (cgo/wayland/EGL-стенд, BusyBox-rpmbuild): хост передаёт
  исходники rsync, на устройстве используется Go 1.27 (<home>/opt/go127),
  патченный GLFW v3.4 (<home>/opt/aurora-fyne/go-glfw34 — апстримный требует
  более новый wayland-client) и патченный Fyne (FYNE_PATCH_DIR), теги
  `gui,wayland,gles,egl` (без gui файлы cmd/cterm не собираются; теги
  передаются через запятую — ssh склеивает аргументы пробелами). Готовый
  RPM `cterm-<версия>-1.armv7hl.rpm` кладётся в `dist/` корня проекта.
  Установка: scp + `rpm -U --force --nodeps --define
  '__transaction_validation %{nil}'` (--force обязателен: NEVRA может
  совпадать), затем проверки rpm -q/лаунчер/.desktop; AURORA_RESTART=1
  перезапускает приложение от user ВСЕГДА с --mobile.

- Скрипт: aurora/rpm/aurora-rpm.sh; тест контракта без планшета —
  aurora/rpm/aurora-rpm_test.sh (в make test через test-aurora:
  rsync, go127, glfw34, теги, rpm -U --force, --mobile в перезапуске,
  AURORA_SYNC=0).

- aurora/env.sh приведён к стенду: PATH ищет <home>/opt/go127/bin,
  GOPATH/GOCACHE — *127, добавлены AURORA_GLFW34 и FYNE_PATCH_DIR, теги
  включают gui. Документация: 06-PACKAGING.md §6.8.

- ПРОВЕРЕНО на NS220 (USB-RNDIS root@192.0.2.15): RPM 0.0.22-1 собран из
  текущих исходников, установлен; /usr/bin/cterm-launcher запускает
  приложение от uid 100000 в --mobile --mobile-fullscreen (лог: mobile
  window orient=portrait 1200x1920, сеанс стартовал); .desktop содержит
  Exec=cterm-launcher --mobile --mobile-fullscreen.


## 2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUGS.txt п.24, BUG-0125): смена высоты клавиш (Alt+Shift+=/-)
  и показ/скрытие клавиатуры (Ctrl+Alt+K) переключали активную плитку на
  первую — фокус ставился termWidget; теперь focusActiveSheet (активный
  лист). e2e: ввод остаётся в правой плитке.

- ИСПРАВЛЕНО (BUGS.txt п.25, BUG-0128): подсказки сочетаний снова
  показываются в мобильном меню (паритет с десктопом; SPEC-MOBILE M4.3
  обновлён). Тест Test_MobileMenuEntries.

- ИСПРАВЛЕНО (BUGS.txt п.26, BUG-0127): «ОК»/Enter в настройках --mobile
  ~1.6 с -> ~0.15 с: тема ставилась дважды (newTerminalTheme, затем
  newScaledTheme из applyUIScale); теперь одна установка сразу с
  масштабом и только при изменении темы/масштаба; шрифты листам — сразу
  с масштабом. applyUIScale разделён на applyUIScaleWith(s, setTheme).

- ИСПРАВЛЕНО (BUGS.txt п.27, BUG-0126): «Скрыть» и «▴» получили точную
  ширину hideShowWidth=140 px во всех режимах (было 74.9 vs 59.1).
  Тест TestPanel_HideShowSameSize.


## 2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0124, BUGS.txt п.7): Esc с ЭКРАННОЙ клавиатуры не
  закрывал встроенную справку/настройки, а после тапа по клавише
  переставал работать и физический Esc. Клавиши OSK шли в терминал под
  overlay, а refocus возвращал фокус терминалу. Добавлены
  overlayHost.HandleKey/Focus; Sink.Key/Special отдают клавишу текущему
  overlay (Esc закрывает, PgUp/PgDn листают), Sink.Rune/Raw не пишут в
  терминал под окном; refocus ставит фокус перехватчику overlay.
  Тест Test_OverlayHost_HandleKeyFocus; e2e Xvfb (--mobile).


## 2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0120, продолжение: «Shift+Up ИНОГДА работает»):
  состояние модификаторов (t.mods) больше НЕ сбрасывается в конце каждой
  обработанной клавиши — живёт от KeyDown до KeyUp (сброс также в
  FocusLost). При удержании Shift и автоповторе Up Fyne присылает только
  TypedKey(Up), и раньше после первого нажатия Shift считался отпущенным
  («то работает, то нет»). Тест Test_Terminal_ShiftScrollRepeat (3 повтора
  при нажатом Shift; до фикса падает на втором).

- ОБНОВЛЕНО: тесты Test_Terminal_ContextMenuKeyboard и Test_Tiles_Zoom*/
  ZoomSemantics приведены к новым правилам (модификатор живёт до KeyUp;
  зум-плитка без PaneInset — как одна вкладка).


## 2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUGS.txt п.5, BUG-0120): Shift+Up/Down и Shift+PgUp/PgDn с
  физической клавиатуры (Fyne присылает Shift в TypedKey — сбрасывался
  t.mods; теперь модификаторы в TypedKey игнорируются).

- ИСПРАВЛЕНО (BUGS.txt п.17, BUG-0123): одна плитка/зум = вся площадь, как
  вкладка (без PaneInset) — в mc не меняются полосы и число строк.

- ИСПРАВЛЕНО (BUGS.txt п.11/12, BUG-0117 повторно): низ вида привязан к
  последней видимой строке, пересчитывается при росте/уменьшении области,
  ввод и возврат фокуса не сбрасывают якорь.


## 2026.11.26 [Чт] (модель AI-ассистент, pi2) <AI/pi2>

- ДОБАВЛЕНО (BUG-0217, замечание пользователя): встроенная справка
  (окно F1, встроенный overlay, мобильное представление и «Копировать
  всё») показывает АКТУАЛЬНУЮ версию сборки. Новые `helpBuildLine()`
  (`cterm (cterm) <version> (build <time>)` из github.com/azorg/cterm/pkg/version) и
  `helpMarkdown()` (`manual.WithBuildLine` над `manual.ForEnv()`);
  все точки построения руководства в cmd/cterm/help.go переведены на
  `helpMarkdown()`. В md-файлах руководства номера нет - они же идут в
  ODT/PDF, а строку подставляет бинарь при каждом открытии.

- ТЕСТЫ: Test_HelpVersionActual (строка второй строкой руководства,
  смена version.Version сразу видна, в исходных md номера нет).

- ДОКУМЕНТАЦИЯ: SPEC.txt U11 (строка сборки в руководстве).


## 2026.11.27 [Пт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (замечание товарища автора проекта): предпросмотр темы на
  вкладке «Цвета» выводил строку «red green blue yellow» ОДНИМ цветом
  (Normal 1 - красный), потому что строк было три и каждая брала один
  слот палитры; читалось как ошибка вывода цветов. Теперь каждое слово
  образца окрашено своим слотом: normal.1..normal.4 (red/green/yellow/
  blue) и bright.5..bright.7 (magenta/cyan/white), ключи берутся из
  cterm.ThemeSlots (единый источник с полями редактора, отдельной
  таблицы нет). Живой предпросмотр (правка слота) меняет только своё
  слово. Файлы: cmd/cterm/settings.go (previewArea/refreshPreview,
  previewWords вместо previewLines).

- ТЕСТЫ: Test_Settings_PreviewPerWordColors (cmd/cterm, тег gui): слова
  сверяются с cterm.ThemeSlots, правка Normal 1 видна в своём слове и не
  задевает соседние. До правки тест падает на первом же слове («green»
  брал Normal 1).

- ДОКУМЕНТАЦИЯ: SPEC.txt U2 п.5 - образец описывает пер-словные цвета.


## 2026.11.28 [Сб] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0236, замечание пользователя): все кнопки панели и
  ручка плиток подсвечиваются при наведении одинаково - tileGrip стал
  отдельным виджетом с hover-заливкой tab-hover и полупрозрачной иконкой
  (0.55, при наведении 1.0; раньше LowImportance-кнопка без подсветки и
  непрозрачная иконка закрывала текст); tabFillColor для активной+
  наведённой вкладки - смесь tab-active+tab-hover (раньше наведение на
  «×» активной не меняло вид). Изменения - в общем pkg/fyneterm, поэтому
  действуют и в ClearTTY. SPEC U3/L6b, UI-STYLE, тесты
  Test_HoverAll_TabBarButtons/Test_Grip_*.


## 2026.11.28 [Сб, вторая итерация] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0236, цвет): подсветка при наведении стала видимой и
  выделяет кнопку: tab-hover - непрозрачная заливка 32% текста поверх
  фона (было 10% - контраст 1.2, «не видно»), hover ярче tab-active;
  у активной вкладки при наведении - tab-hover; ручка плиток при
  наведении непрозрачна. SPEC U3/L6b, UI-STYLE обновлены.


## 2026.12.03 [Чт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (BUG-0013, сборка Aurora): ROOT в aurora/rpm/aurora-rpm.sh и
  aurora/rpm/build-rpm.sh теперь корень РЕПОЗИТОРИЯ cterm (HERE/../..),
  а не уровень выше - наследие раскладки, когда cterm жил внутри
  legacy-project. Из-за этого rsync исходников падал на путях
  legacy-project (cmd cterm forked internal pkg provider version), а
  build-rpm.sh не находил deploy/cterm.desktop.

- ИСПРАВЛЕНО: sync_sources передаёт дерево репозитория целиком
  ("$ROOT/" -> планшет) с исключениями артефактов (.git, bin, dist,
  aurora/rpm/out, /cterm, test-cover.*, *.out); AURORA_DIR по умолчанию
  <home>/work/cterm.

- ИСПРАВЛЕНО: aurora/build.sh подменяет патченный GLFW стенда для версии
  из go.mod - v3.4 (Fyne 2.8, AURORA_GLFW34) и v3.3 (AURORA_GLFW);
  раньше был только v3.3, и `make aurora` падал на компиляции
  xdg-shell (WL_MARSHAL_FLAG_DESTROY).

- ДОБАВЛЕНО (Makefile): цели aurora-rpm (сборка RPM на планшете, -> dist/),
  aurora-rpm-install/aurora-install-rpm (установка свежего dist/*.rpm) и
  test-aurora (контрактные тесты скриптов без планшета); справка и .PHONY.

- ДОБАВЛЕНО (регресс): aurora/rpm/aurora-rpm_test.sh - проверки «rsync
  передаёт дерево репозитория и не пути legacy-project», «build.sh подменяет
  GLFW v3.4», «build-rpm.sh берёт deploy/ и doc/man/ из корня репозитория»
  (заглушка rpmbuild записывает состав пакета). На скриптах из HEAD тест
  падает, после правки - OK.

- ДОКУМЕНТИРОВАНО: aurora/doc/06-PACKAGING.md (цели и переменные от корня
  репозитория, AURORA_DIR), 04-BUILD-RUN.md (replace GLFW v3.4, пути
  ~/work/cterm), 13-GLFW-V34-AND-WAYLAND119.md (путь сборки).

- ДОБАВЛЕНО (.gitignore): /dist/ и /aurora/rpm/out/ - артефакты Aurora
  RPM в git не попадают; тест aurora-rpm_test.sh выполняет подменённые
  scp/rsync в своём временном каталоге (раньше мог создать
  fake@tablet:/remote/ в корне репозитория).

- ПРОВЕРЕНО: make test-aurora -> OK; end-to-end make aurora-rpm на
  планшете (Aurora 4.0.2.340, armv7l) -> cterm-0.0.3-1.armv7hl.rpm в
  dist/ за 1m06s; make aurora-rpm-install -> rpm -q cterm 0.0.3-1,
  запуск от user: окно + terminal session + OSK.


## 2026.12.03 [Чт, третья итерация] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (BUG-0014, перенесён из legacy-project 0160): Aurora/Wayland -
  окно не сообщает app_id (wl_shell_surface.set_class), поэтому lipstick
  не связывает окно с cterm.desktop и в свотчере рисует подстановку
  вместо иконки «$_». Два дефекта: (а) патченный GLFW
  (aurora/patches/glfw-wl-shell.patch) выставляет только set_title;
  (б) cmd/cterm/main.go:1517 использует app.New() -> UniqueID()
  подставляет missing-id-<время>. План исправления и регресс-теста -
  в отчёте; код пока не менялся.

- ДОКУМЕНТИРОВАНО: отчёт doc/ai/bugs/0014.wayland-appid-taskbar-icon.txt
  (проявление, первопричина, измерения WAYLAND_DEBUG, пакеты, план
  правок, план регресса Test_Desktop_AppId + смоук set_class("cterm")).


## 2026.12.03 [Чт, четвёртая итерация] (модель AI-ассистент, pi) <AI/pi>

- ПЕРЕНОС ЗАДАЧ из проекта-предшественника (по указанию Автора). Журнал
  замечаний cterm (legacy-project/cterm/BUGS.txt, редакция 2026.11.27) разобран и
  перенесён в этот репозиторий; в legacy-project журнал удалён (правило: после
  переноса пунктов журнал не хранится, источники истины - отчёты и TODO).

- ДОБАВЛЕНО (BUG-0015): «иконка в панели задач XFCE4 иногда - прямоугольник
  без $_» (обстоятельства неизвестны). Отчёт с планом диагностики
  (20 запусков Xvfb+xfwm4, xprop _NET_WM_ICON, снимок панели) и планом
  регресса; отличается от 0161 (пустой _NET_WM_ICON) и 0014 (Aurora app_id).

- ДОБАВЛЕНО (BUG-0016): тема, сохранённая под именем встроенной, не
  применяется: ThemeNames() отдаёт встроенное имя, SaveTheme() не проверяет
  конфликт - файл затеняется молча. Нужно решение Автора (запрет имени или
  приоритет пользовательского файла); в отчёте - оба варианта и тесты.

- ДОБАВЛЕНО (документация): doc/ai/qa/CONFIRM-2026-12-03.txt - 35 пунктов
  журнала, исправленных и ожидающих подтверждения Автора на стенде (номера
  баг-отчётов проекта-предшественника сохранены); doc/ai/qa/
  BUGS-journal-2026-11-27.txt - сам журнал как история.

- ДОБАВЛЕНО (TODO): CT-0041 (иконка-прямоугольник), CT-0042 (тема под именем
  встроенной), CT-0043 (подтверждение 35 пунктов на стенде).


## 2026.12.03 [Чт, пятая итерация] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (история): doc/legacy/legacyproject-2026-12-03/ - содержимое каталога
  cterm/ проекта legacy-project на момент, когда каталог удалён там и cterm передан
  сюда (SPEC/SPEC-MOBILE/SPEC-TOUCH, TODO 199 КБ, ChangeLog, AGENT-LOG.md,
  FEATURES.md/pdf, doc/ai эпохи legacy-project, harness/ и stress-find.sh с путями
  legacy-project). README.txt каталога объясняет состав и правило «только читать;
  актуальное требование переносить в текущий SPEC/TODO со ссылкой».

- Причина: в legacy-project больше не хранится ни кода, ни документации cterm;
  deploy/ и manual/ оттуда удалены как синхронизированные артефакты модуля
  (источник истины - этот репозиторий; поставщик берёт их из модуля
  github.com/azorg/cterm).

## 2026-12-19 [Пт] (модель AI-ассистент, pi) <AI/pi>

 * ВНЕДРЕНЫ результаты RS-0018 (ai-rnd): safety/security,
   Go-профиль, class-sweep/валидация, RG-01/RG-02, контрольный проход
   классификации; обновлены `doc/SPEC/SPEC-F-security.md`,
`checklists/secure-development.md`, `templates/bug.md;
   добавлены скилы `.agents/skills/safe-go/SKILL.md` и
   `.agents/skills/security-audit/SKILL.md`. Код и контракты не менялись.
 * ПРОВЕРЕНО: гейты проекта (docs/links/secdev/process-check) — см. STATE.

## 2026-12-19 [Пт] (модель AI-ассистент, pi) <AI/pi>

 * ВОЛНА 1 PLAN-0009: в `scripts/safe-go-scan.py` добавлен детектор
   безопасного Go (10 правил RS-0018), цель `make safe-go-scan`
   включена в `process-check`; храповик ошибок —
   `doc/ai/quality/SAFE-GO-BASELINE.tsv` (текущие значения зафиксированы,
   рост запрещён). Код и контракты не менялись.
 * ПРОВЕРЕНО: `make safe-go-scan` и гейты проекта.

## 2026-12-19 [Пт] (модель AI-ассистент, pi) <AI/pi>

 * ЗАКРЫТЫ ОСТАТКИ RS-0018: `SAFE-GO-BASELINE.tsv` — 0 ошибок
   (снимок снижен до нуля); `make safe-go-scan` — PASS. Детекторы
   D-001/D-006/D-014/D-020/D-022 уточнены (warn/контекст/исключения
   с причиной); @latest запинены; D-011/D-018 добавлены.
