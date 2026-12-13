# cterm — ПОРЯДОК РАБОТ

| Поле | Значение |
|---|---|
| Файл | `TODO.md` |
| Дата | 2026.12.01 (формат 2026.12.13) |
| Автор проекта (приоритеты) | редакция: AI-ассистент (pi) |
| Статус | действует |

## Назначение

Единственный источник порядка задач проекта. Требования — `doc/SPEC/SPEC.md`; подробные планы — `doc/ai/plans/` (файл на задачу), здесь — строка статуса и ссылка. Файл — ПОСТОЯННАЯ история: записи только добавляются и помечаются, не удаляются и не чистятся.

Статусы: `[ ]` в планах; `[~]` в работе; `[x]` сделано; `[-]` отменено (с причиной); `[!]` заблокировано (с причиной и условием снятия).

Правила: задача без раздела «Пакеты» в плане не берётся в работу; задача без тестов не закрывается; найденный дефект останавливает работы (`AGENTS.md`).

## Этап 1. ОСНОВА ПРОЕКТА (спецификация и документация)

- [x] **CT-0001** — Создать репозиторий и каркас проекта

  Сделано 2026.12.01: git, LICENSE (MIT), VERSION.txt, ChangeLog (Автор), .gitignore.

- [x] **CT-0002** — Спецификация требований

  Сделано 2026.12.01: SPEC.md v0.1 - назначение, границы, архитектура слоёв, требования T/I/W/U/L/E/C/P/X/Q/S, правила переноса (M), матрица состояния, журнал решений.

- [x] **CT-0003** — Кодинг-стандарт проекта

  Сделано 2026.12.01: doc/CODING-STANDARD.md (ред. 1) - адаптирован из проекта-предшественника: убраны SSH/ГОСТ- разделы, добавлены безопасность терминального парсера и готовность к встраиванию.

- [x] **CT-0004** — Документация верхнего уровня и аналитическая серия

  Сделано 2026.12.01: README.md, FEATURES.md, FEATURES.pdf, AGENTS.md, AGENT-LOG.md (корень), doc/ai/README.md, doc/ai/plans/ (README, PLANS-STATUS, 0001.plan-bootstrap), doc/ai/bugs/README.md, doc/ai/audit/README.md.

## Этап 2. ПЕРЕНОС БИБЛИОТЕК (с сохранением истории)

- [x] **CT-0005** — Перенести движок pkg/vt

  Сделано 2026.12.01: 31 файл (+fuzz/conformance-тесты), импорты адаптированы; go test ./pkg/vt/ и -race зелёные; AGENT-LOG.md пакета сохранён. Источник: legacyproject pkg/vt. Требования: T1-T16, S1, S2. План: doc/ai/plans/0002.plan-port-vt.txt. Приёмка: go build/test ./pkg/vt/, fuzz-прогон, AGENT-LOG.md пакета перенесён и продолжен.

- [x] **CT-0006** — Перенести виджет pkg/fyneterm

  Сделано 2026.12.01: виджет, сеансы pty/pipe, вкладки, плитки; GUI-тесты (go test -tags gui) зелёные. Источник: legacyproject pkg/fyneterm. Требования: W1-W13, I1-I14. План: doc/ai/plans/0003.plan-port-fyneterm.txt. Приёмка: сборка с Fyne, GUI-тесты, коридорные прогоны.

- [x] **CT-0007** — Перенести вспомогательные пакеты

  Сделано 2026.12.01: fynelayout, fynemd, fyneosk, fynetouch, touchscroll, yconf, duration, atomicwrite, expandhome, flagoptional, proc, tabtitle, testify, internal/genconf, internal/confdoc. Проверки зелёные. Источник: legacyproject pkg/{fynelayout,fynemd,fyneosk,fynetouch, touchscroll,yconf,duration,atomicwrite,proc,tabtitle, testify}. Требования: E1-E3, E6-E10. xlog НЕ переносится: внешний модуль (CT-0006a). План: doc/ai/plans/0004.plan-port-support-pkgs.txt.

- [x] **CT-0006a** — Подключить xlog как внешний модуль

  Сделано 2026.12.01: модуль github.com/azorg/xlog v1.5.0 (репозиторий azorg/xlog), cterm.NewLogger в log.go, тест. Локальная копия pkg/xlog запрещена (SPEC M9).

- [x] **CT-0008** — Перенести пакет конфигурации cterm

  Сделано 2026.12.01: конфиг, флаги, действия, темы, пути, состояние, настройки; тесты пакета зелёные. Источник: legacyproject cterm/. Требования: C1-C12. План: doc/ai/plans/0005.plan-port-cterm-app.txt.

- [x] **CT-0009** — Перенести приложение cmd/cterm, harness, manual, deploy

  Сделано 2026.12.01: приложение (тег gui), руководство ru/en, man-страницы, harness, deploy, aurora, scripts сборки; make build/test/test-gui зелёные. Источник: legacyproject cmd/cterm/, cterm/{harness,manual,deploy}/ Требования: U1-U12, L1-L7, X1-X7, Q9. План: doc/ai/plans/0005.plan-port-cterm-app.txt (шаг 2).

## Этап 3. НОВЫЕ ВОЗМОЖНОСТИ

- [x] **CT-0009a** — Перенести финальные правки cterm из legacy-project

  Сделано 2026.12.01 (план 0003): U-7б (scroll-on-output/ keystroke), U-7в (scrollback=-1), U-7г (безопасная вставка), U-8-ДОП (--pane-numbers, doc/configs/cterm.yaml), переводы, man, harness/deploy/aurora; пакеты вынесения - pkg/confdoc, pkg/genconf, pkg/version.

- [-] **CT-0009b** — Перенести упаковку/инсталлятор cterm (TD-041)

  ОТМЕНЕНО решением Автора 2026.12.01: инсталлятор в этом проекте не нужен; достаточно `make install` (бинарник, desktop, иконка, man1/man5).

- [x] **CT-0010** — Форма журнала pkg/fynelog (новый пакет)

  Сделано 2026.12.01: Entry/Store/Filter/Export/Journal; тесты (store/filter/export/entry/journal) и -race зелёные. Требования E4, E5, Q4 (покрытие пакета - CT-0014). Требования: E4, E5, Q4. План: 0006.plan-fynelog.txt. Приёмка: API, виртуализованная прокрутка, фильтры/поиск, экспорт text/CSV/JSON, покрытие >= 60 %, пример.

- [x] **CT-0011** — Демонстрационное приложение-хозяин

  Сделано 2026.12.01: cmd/cterm-demo (тег gui) - терминал (pkg/fyneterm на PipeSession) + форма журнала (pkg/fynelog), пауза и фильтр; make demo. Сборка - ok (SPEC E). Окно с терминалом и формой журнала; доказательство встраиваемости (SPEC E, критерий приёмки). План: 0007.plan-demo-host.txt.

- [x] **CT-0012** — Бенчмарки и подтверждение P1-P6 на новом дереве

  Сделано 2026.12.01: Benchmark_Terminal_WriteLines (604 тыс. строк/с, P1 >= 300 тыс.), Test_Memory_PerLine (2075 Б/строка, P2 порог 2150), HistoryLine 28.9 нс (P3), кадры FrameFull 12.8 мс / FrameIncremental 0.11 мс (P5); fynelog: Append 72 нс/0 аллокаций. Baseline: doc/ai/quality/. P4 (флуд через GUI <= 3 с) - требует GUI-стенда. Замеры движка, истории, флуда, кадра; отчёт в doc/ai/.

- [~] **CT-0013** — Платформы: macOS и Windows (ConPTY)

  Требования: X2, X3, X6. Сделано 2026.12.01: цель make cross (входит в CI): Windows без cgo - все пакеты; darwin и linux/armv7 без cgo - пакеты без Fyne. Windows GUI требует cgo/mingw (ConPTY не реализован), macOS - cgo+SDK, Aurora - стенд (CT-0017a). Остаток - проверка GUI на стендах. 2026.12.04: отложено Автором «на будущее» - до появления стендов Windows/macOS; статус [~] сохранён.

## Этап 4. КАЧЕСТВО И СОПРОВОЖДЕНИЕ

- [x] **CT-0014** — Покрытие тестами по Q4 и базовый CI

  Сделано 2026.12.01: .github/workflows/ci.yml (Go 1.27, X11/GL-заголовки, go build/vet, make arch, unit-тесты, GUI-тесты под xvfb-run, -race без GUI); цель make ci (build+build-gui+vet+arch+test+test-gui), бейдж в README. Пороги покрытия Q4 - в doc/ai/quality/COVERAGE-BASELINE.txt.

- [x] **CT-0027** — Добавить тесты для слабых пакетов (CT-0014, Q4)

  Сделано 2026.12.01: pkg/fynelayout 49.3% -> 63.7% (actions_extra_test.go: MoveActiveTo/MoveActiveTab, TabMovePos, LockTabActions, TileMoveEnabled/TileMove, SwitchMode-ошибки); tools/ctermidx 24.1% -> 56.0% (index_test.go: buildIndex, save/load, search/refs, skipDir/skipFile). Текущее (2026.12.01): итого 74.1 %, корень 86.0 %, cmd/cterm 55.1 %, pkg/fynelog 91.1 %, pkg/fyneterm 80.5 %, pkg/vt 78.7 %. GUI-тесты: 20 пакетов ok (make test-gui).

- [x] **CT-0014a** — Разобрать флейк Test_Terminal_BellOff (баг 0001)

  Наблюдался 1 сбой из прогонов; воспроизведение - x10/-shuffle. Цели покрытия, пороги, отчёты в build/.

- [x] **CT-0015** — Аудит безопасности (этап 2): fuzz-тесты

  Сделано 2026.12.01: FuzzConfigRead (произвольный YAML -> Config.Validate без паник), FuzzPasteRisks (эвристика безопасной вставки), существующий pkg/vt FuzzWrite (парсер); прогоны -fuzztime=8s - без падений (151k/122k execs). Примечание: `go test -fuzz` в cmd/cterm зависает из-за инициализации GUI-тестов без дисплея - fuzz-цель там не добавлялась (allowlist схем покрыт юнит-тестами).

- [x] **CT-0015** — Аудит безопасности с чистого листа (этап 1)

  Сделано 2026.12.01: модель угроз, матрица поверхности атаки, реестр находок (doc/ai/audit/0001-0003). Проверено: лимиты парсера (32 CSI / 8192 OSC), OSC 52 запрещён по умолчанию, argv без shell, атомарная запись конфигурации (0700/0600). Открыто: 0001 вставка без подтверждения (CT-0018), 0002 ссылки OSC 8 (CT-0019), 0003 политика ask (CT-0020). Модель угроз, матрица поверхности атаки, реестр находок (doc/ai/audit/), fuzz и лимиты (S1-S10).

- [x] **CT-0016** — Man-страница, руководство пользователя, окно помощи

  Сделано 2026.12.01: руководство RU/EN дополнено новыми возможностями (безопасная вставка, OSC 52 deny|ask|allow, гиперссылки Ctrl+клик и allowlist схем, прокрутка и история: scrollback/-1, scroll-on-output/keystroke); man cterm.yaml.5 и cterm.1 актуализированы; make manual собирает TXT/ODT/PDF (RU/EN, кириллица проверена). Требования: Q9, U6, C8.

- [x] **CT-0017** — Упаковка: desktop-файл, иконки, RPM/DEB-заготовки

  Сделано 2026.12.01: deploy/ (desktop, иконки), aurora/ (RPM, launcher, patches), scripts/build-cterm.sh; цель make install. Требование: X7.

- [x] **CT-0017a** — Сборка на стенде Aurora OS и проверка запуска (X1, X7)

  Сделано 2026.12.01 на NS220 (Aurora 4.0.2, armv7): сборка в самой Aurora (go127, tags "gui wayland gles egl", патченные GLFW 3.4/Fyne) - bin/cterm 27 МБ; установлен /usr/local/bin/cterm + desktop + иконка + man; запуск на Mali-T720 (лог: gpu hw, сеанс открыт). Debian 12 chroot: debian-chroot (apt/tmux/vim) - работает.

- [x] **CT-0027** — Экранная клавиатура выходила за границы экрана NS220 (баг 0002)

  Сделано 2026.12.01: clampGridToScreen (сетка окна по экрану с вычетом высоты клавиатуры), SetMinGrid(1,1) до старта сеанса, snap.locked в полноэкранных ветках; новый бинарник установлен в /usr/bin/cterm (цель лаунчера) и /usr/local/bin/cterm. Проверено на устройстве: окно 1200x1920, клавиатура целиком (doc/screenshots/aurora-mobile.png).

- [x] **CT-0026** — Скриншот экрана планшета Aurora

  Сделано 2026.12.01 после разблокировки: doc/screenshots/ aurora-desktop.png (ls --color, uname -a) и aurora-mobile.png (--mobile --osk, экранная клавиатура). Сняты через D-Bus lipstick на Mali-T720.

ЗАБЛОКИРОВАНО / ОТЛОЖЕНО

- [x] **CT-0018** — Вставка с подтверждением (находка 0001, SPEC S5)

  Закрыто переносом U-7г из legacy-project 2026.12.01: pkg/fyneterm/paste_safety.go (PasteRisks), PasteConfirm, cmd/cterm/paste.go (warn|allow|block, подавление), регресс-тесты paste_safety_test.go/paste_test.go.

- [x] **CT-0019** — Гиперссылки OSC 8: открытие с allowlist схем (0002, T15/S4)

  Сделано 2026.12.01: cmd/cterm/link.go - Ctrl+клик по клетке (fyneterm.Config.LinkClick + Terminal.LinkAt), проверка схемы (http/https/file), диалог с адресом, открытие через fyne.App.OpenURL; прочие схемы - NOTICE и отказ. Тесты: link_test.go (allowlist, обрезка адреса, обработчик), переводы ru.json. SPEC T15 и man cterm.1 обновлены.

- [x] **CT-0020** — OSC 52: политика deny|ask|allow + UI/настройки (0003, S3)

  Сделано 2026.12.01: terminal.osc52 (deny по умолчанию, ask, allow) + устаревший allow-osc52 как совместимость; pkg/fyneterm (OSC52Policy, OSC52Ask, SetOSC52Policy); cmd/cterm/osc52.go - диалог с фрагментом текста (копирует приложение); настройка «Совместимость»; тесты config_osc52, pkg/fyneterm/osc52_test; man cterm.yaml.5 и SPEC S3.

- [x] **CT-0021** — Мобильный режим: сверка SPEC-MOBILE/SPEC-TOUCH с реализацией

  Сделано 2026.12.01: пути и ссылки приведены к новой раскладке (SPEC.md, harness/, aurora/doc/, doc/CODING- STANDARD); устаревшие флаги --osk-compact/ --osk-landscape-compact/--osk-orientation заменены на актуальные (--osk-mode portrait-compact|landscape-compact, --osk-portrait|--osk-landscape); в справку --help добавлен раздел «Mobile and on-screen keyboard» (SPEC C7/C8); регресс Test_Usage_MobileOSK. Ждёт: CT-0006, CT-0009; спецификация мобильного режима переносится отдельным документом.

- [x] **CT-0022** — Индекс кода и документов для агентов (аналог tools/csshidx)

  Сделано 2026.12.01: tools/ctermidx (только stdlib, без sqlite): index/reindex, search, sym, refs, map, docs, stats; кэш ${XDG_CACHE_HOME:-~/.cache}/cterm-idx/index.json (0600, вне git); генерирует doc/ai/index/{PACKAGES,DOCS,README}.txt. make index / index-test (в check и CI); AGENTS.md - навигация через ctermidx; тесты main_test.go. Ждёт: CT-0005..CT-0009 (пока навигация - rg/go doc).

- [x] **CT-0023** — Процедура регенерации pkg/confdoc/docs_gen.go

  Сделано 2026.12.01: перенесён tools/yamldocs (по образцу проекта-предшественника); make confdocs / confdocs-check / test-confdocs; CONFDOC_DIRS=./ (только этот модуль); check включает confdocs-check. docs_gen.go регенерирован (21 тип, без чужих записей).

- [x] **CT-0024** — Страж импортов (аналог scripts/cterm-arch.sh)

  Сделано 2026.12.01: scripts/cterm-arch.sh - запрет импортов cssh/cnet/legacy-project, pkg/vt без Fyne, библиотеки pkg/* без корневого пакета и cmd/*; цель make arch, входит в make check. Тест полноты confdoc перенесён в корневой пакет (тест библиотеки больше не зависит от приложения).

- [x] **CT-0028** — Довести CI GitHub Actions до зелёного (план 0004)

  Сделано 2026.12.02. Причины и правки: - go build: не хватало libwayland-dev/wayland-protocols (glfw 3.4 требует wayland-client-core.h); - GOFLAGS=-buildvcs=false, actions checkout/setup-go v7; - ошибки сборки/тестов выводятся ::error::-аннотациями; - баг 0003: golden-тест OSK зависел от локали (LANG=C); - race: в go test -race ./... попадали Fyne-пакеты (cgo) -> SIGTERM 143 на раннере 7 ГБ; Makefile: test-race - не-GUI пакеты, -p 1; GUI под -race - test-race-gui. Run 46759922555 (c245030): все шаги success (build, vet, arch, unit, GUI Xvfb, race, cross-build, windows-gui).

- [x] **CT-0025** — Стендовая GUI-проверка диалогов unsafe paste и OSC 52

  Сделано 2026.12.02 на NS220 (Aurora 4.0.2, armv7): - собран и установлен свежий бинарник (Go 1.27, патченные GLFW 3.4/Fyne v2.8.2, теги gui wayland gles egl) в /usr/bin/cterm и /usr/local/bin/cterm; - OSC 52 ask: настоящий OSC 52 от программы -> диалог «Скопировать в буфер обмена?»; - unsafe paste: буфер заполнен через OSC 52 allow (текст с \n и \r), затем настоящий Ctrl+Shift+V (виртуальная клавиатура uinput, /home/user/uinkb.py) -> диалог с причинами риска; - найдены и исправлены дефекты планшетной вёрстки (баг 0005): OSC 52 занимал весь экран, кнопки unsafe paste обрезались; регресс Test_AppDialog_ButtonsWrap; - скриншоты: doc/screenshots/aurora-{mobile,desktop,osc52, paste}.png (старые aurora-mobile/desktop пересняты; прежний aurora-mobile показывал пустой экран).

- [x] **CT-0029** — Паника NotInitialized при завершении cterm по сигналу (баг 0006)

  Сделано 2026.12.02: обработчик сигналов не закрывает окно и не вызывает App.Quit (драйвер Fyne останавливает цикл по SIGTERM/SIGINT сам, glfw.Terminate - до возврата из ShowAndRun); сохраняет состояние в главном потоке и ждёт штатного выхода, SIGHUP/SIGQUIT завершают процесс по exitSignalGrace. OnEmpty вкладок/плиток закрывают окно только пока windowClosed не поднят. Стенд NS220: 3 паники из 18 до, 0 из 66 после (три режима). Отчёт: doc/ai/bugs/0006.glfw-notinitialized.txt; регресс - cmd/cterm/signals_test.go.

- [x] **CT-0030** — Строки формы журнала налезают друг на друга (баг 0007)

  Сделано 2026.12.03: строка pkg/fynelog собирается раскладкой rowLayout по фактическим текстам (HBox не мог разложить widget.Label с Truncation=Clip - его MinSize = только отступы); после SetText шаблон строки пересчитывает раскладку (box.Refresh). Колонки уровня и времени выровнены, источник ограничен 1/4 строки, сообщение занимает остаток и обрезается с многоточием. Отчёт: doc/ai/bugs/0007.journal-row-overlap.txt; регресс - Test_Journal_RowLayout; снимки до/после - doc/screenshots/fynelog-overlap-{before,after}.png.

- [x] **CT-0031** — «?» / «??» вместо символов на границах порций вывода (баг 0008)

  Сделано 2026.12.03: parse() в pkg/vt начинал сборку UTF-8 символа с чистого буфера, затирая начало последовательности, сохранённое с прошлой порции Write (pty отдаёт вывод порциями по несколько КБ); байты продолжения давали по U+FFFD - 1 «?» вместо кириллической буквы, 2-3 вместо псевдографики/эмодзи. Теперь байт дописывается в накопленный буфер, разбор не зависит от разбиения потока; заодно добор байтов последовательности перестал втягивать ESC (обрезанный символ съедал первый байт следующей escape-последовательности), Flush разбирает хвост по байтам. Отчёт: doc/ai/bugs/0008.utf8-chunk-question-marks.txt; регресс - Test_Parser_UTF8ChunkSplit (pkg/vt), Test_PTY_UTF8ChunkSplit (pkg/fyneterm, реальный pty).

- [x] **CT-0032** — Решить: фокус плитки по нажатию, а не по чистому клику

  Заведено 2026.12.03 по замечанию Автора: в режиме плиток выделение текста мышью на неактивной плитке её активной не делает (фокус ставит Terminal.Tapped, а Fyne зовёт Tapped только при клике без протяжки). Сейчас это зафиксировано как нормальное поведение (SPEC U4, решение 16.12). Возможное решение - ставить фокус в Terminal.MouseDown, как GNOME Terminal и Windows Terminal. Цена: пройтись по mouse reporting (vim/mc), тач-жестам и двойному клику (баг 0146), плюс регресс-тест; документация - SPEC U4/16.12, FEATURES.md. Пакеты: pkg/fyneterm - input.go (MouseDown/MouseDragged), tiles.go (Select); cmd/cterm - справка/подсказки, если поведение меняется. Решено 2026.12.03 (Автор): дефекта нет - поведение делаем НАСТРАИВАЕМЫМ (SPEC U4, решения 16.13/16.14): умолчание - фокус по нажатию (GNOME/Windows Terminal), прежний режим - галочкой в настройках. Реализация - CT-0033, план 0005.

- [x] **CT-0033** — Фокус плитки от указателя: опция layout.focus-on-pointer

  Заведено 2026.12.03 (план 0005). Умолчание - плитка становится активной от нажатия ЛКМ (и клик, и выделение протяжкой) и от колеса над ней (SPEC U4/16.14); layout.focus-on-pointer=false возвращает прежний режим «только клик» (tmux/Terminator). Одна галочка «Фокус при нажатии и прокрутке» на вкладке «Раскладка» и ключ focus-on-pointer в cterm.yaml - равноправные способы. Ctrl+колесо (масштаб UI) фокус не меняет. Условия: регресс-тесты на оба режима (нажатие, колесо, mouse reporting, тач, двойной клик), confdocs, FEATURES/man/ справка, ChangeLog затронутых пакетов. Пакеты: pkg/fyneterm - input.go (MouseDown, Scrolled -> фокус), config.go (Config.FocusOnPointer + Set-аксессор), widget.go; cmd/cterm - config.go (LayoutConfig, WidgetConfig), settings.go (SettingBool), translations/ru.json; документация - doc/configs/cterm.yaml, doc/man/cterm.yaml.5, FEATURES.md. Сделано 2026.12.03: Config.FocusOnPointer + SetFocusOnPointer (pkg/fyneterm), requestFocus вынесен из Tapped и вызывается из MouseDown (ЛКМ) и Scrolled (кроме Ctrl+колеса); в приложении - LayoutConfig.FocusOnPointer (nil - включено), WidgetConfig, галочка layout.focus-on-pointer и применение к открытым плиткам при «Применить». Тесты: 6 новых в pkg/fyneterm (до правки падали), layout/settings/YAML в корне; make confdocs, man и FEATURES обновлены.

- [x] **CT-0034** — Флейк TestKey_AutoRepeat в pkg/fyneosk (баг 0009)

  Сделано 2026.12.03: падение полного make test «после отпускания повторы продолжились: 4 -> 5». Первопричина в тесте: тик автоповтора идёт через fyne.Do, а MouseUp тест зовёт из горутины теста (в приложении оба - главный поток); тик в полёте успевал добавить символ после отпускания. Тест получил барьер fyne.DoAndWait, поведение не менялось. Отчёт: doc/ai/bugs/0009.flaky-osk-autorepeat.txt. Пакеты: pkg/fyneosk - panel_test.go (правка только теста).

- [x] **CT-0035** — Красный CI: флейки pkg/fyneterm (баг 0010)

  Заведено и сделано 2026.12.03: CI падал на main в run 32/34/35 на Test_FrameCheck_UsesCapturedOverlays (unit и GUI шаги) и Test_Terminal_Scroll. Причина в тестах: горутина таймера плашки через fyne.Do пересобирала кадр параллельно проверке (тестовый драйвер Fyne исполняет Do в горутине вызывающего), а ожидание первой из 50 одинаковых строк оставляло ScrollbackLen плавающим. Продолжение (run 39): тем же таймером плашки валился Test_FrameIncremental_Overlays - все три теста кадра с плашкой используют showHintForTest (таймер не запускается). Тесты детерминированы; поведение не менялось. Отчёт: doc/ai/bugs/0010.flaky-frame-scroll.txt. Пакеты: pkg/fyneterm - frame_test.go, widget_test.go.

- [x] **CT-0036** — Перенести pkg/version в корневой пакет version

  Сделано 2026.12.03 (план 0006, SPEC 16.15): каталог pkg/version -> version, импорт github.com/azorg/cterm/version (setup.go, setup_test.go, cmd/cterm/help.go, help_test.go); Makefile (LDFLAGS -X, DOC_PKGS, CROSS_NOCGO_PKGS), scripts/build-cterm.sh, scripts/build-docs.sh; README.md (удалён дубль pkg/version), SPEC 1.3 (заодно internal/genconf| confdoc -> pkg/*), AGENTS.md; README пакета и индекс пересобраны. Код и API не менялись. Пакеты: version (бывший pkg/version), cterm, cmd/cterm; документация - README.md, SPEC.md, AGENTS.md, doc/ai/plans.

- [x] **CT-0037** — Ускорить старт: обои в фон, шрифты без повторного поиска

  Заведено 2026.12.03 по замерам (audit/0005, план 0007). Сейчас до окна 1.5-1.6 с: Setup синхронно ищет (gsettings/ xfconf ~90 мс) и декодирует обои 2560x1440 (~200 мс), хотя в runGUI есть фоновый preload; NewTerminal тратит 180-220 мс на 4 последовательных fc-match (32-36 мс каждый) и WalkDir по каталогам шрифтов без кэша - то же на каждой новой вкладке/плитке. План: кэш+индекс шрифтов, parallel fc-match, обои - только через preload. Ожидается ~1.1-1.2 с старт и ~40-60 мс новая вкладка. Пакеты: pkg/fyneterm (fonts.go), cterm (setup.go), cmd/cterm (main.go, preload), Makefile, README/FEATURES.

Сделано 2026.12.03 (CT-0037): pkg/fyneterm/fonts.go - кэш

путей (fc-match и обход каталогов) и параллельное разрешение

четырёх начертаний; cterm.Setup больше не ищет и не

декодирует обои для auto/desktop/screen - это делает

существующий preload в runGUI (явный файл по-прежнему

грузится при старте, ошибки видны сразу); предупреждения о

недоступной подложке сохранены (WallpaperWarnMessage,

печатает preload). Замеры: старт 1.5 -> 0.58 с, NewTerminal

180-217 -> 63/17 мс, тесты pkg/fyneterm 100-114 -> 19 с.

Тесты: fonts_cache_test.go (кэш, отрицательный кэш, параллель,

гонка), обновлённые setup-тесты; make check/test/test-gui

зелёные. Отчёт: audit/0005.

- [-] **CT-0038** — Цель build-lean: сборка с тегом no_emoji (-4.2 МБ)

  Заведено 2026.12.03 (audit/0005, план 0007). Бинарник 29.77 МБ уже stripped; единственный заметный рычаг без UPX - не встраивать EmojiOneColor.otf (тег no_emoji): 25.54 МБ, эмодзи из системного шрифта. На системе без эмодзи-шрифта - потеря качества, поэтому только ОПЦИЯ (make build-lean), умолчание полное. Пакеты: Makefile, README.md, FEATURES.md. Отменено 2026.12.03 (Автор): размер бинарника не трогаем; выкладки оставлены в audit/0005 п.2.

- [x] **CT-0039** — Смена настроек сбрасывает масштаб UI и кегль (баг 0011)

  Заведено и сделано 2026.12.03 по жалобе Автора: при ui.scale != 1 «Применить»/«ОК» в настройках (например, после смены типа звонка) сбрасывал масштаб к значению из cterm.yaml (1.0) и кегль менялся в scale раз. settingsBase теперь копирует действующий ui.scale из состояния окна (как прозрачность и режим раскладки). Регресс-тест Test_SettingsWindow_KeepsUIScale (до фикса падал). Отчёт: doc/ai/bugs/0011.settings-resets-ui-scale.txt. Пакеты: cmd/cterm - settings.go, settings_test.go.

- [x] **CT-0040** — Курсор «занято» ~10 с после запуска и WM_CLASS=заголовок (баг 0012)

  Заведено и сделано 2026.12.03 по вопросу Автора: при запуске из xfce4-panel (StartupNotify=true) курсор «занято» висел на заголовке окна ~10 с, хотя терминал уже работал. Первопричина: cterm не закрывал startup-последовательность libsn, а WM_CLASS окна GLFW брал из заголовка, поэтому StartupWMClass=cterm не совпадал. Исправление: после Show отправляется "remove: ID=$DESKTOP_STARTUP_ID" в X11 (cgo, libX11; Linux/X11), до создания окна задаются X11InstanceName/X11ClassName = window.name (умолчание cterm). Регресс-тесты: Test_Startup_RemoveMessage, Test_Startup_Chunks, Test_Desktop_StartupNotifyClass; e2e Xvfb+xfwm4: 10.2 -> 0.8 с. Отчёт: doc/ai/bugs/0012.startup-notify-busy-cursor.txt. Пакеты: cmd/cterm - startup.go, startup_x11.go, startup_other.go, startup_test.go, const.go, main.go, deploy_test.go; deploy/README.md; SPEC X9, TODO, ChangeLog.

- [x] **CT-0041** — Иконка в панели задач XFCE4 иногда — прямоугольник без «$_»

  Снято 2026.12.03: не воспроизводится. 10/10 запусков (Xvfb+xfwm4) — _NET_WM_ICON с пятью размерами, знак «$_» есть во всех, панель рисует иконку. Добавлен e2e harness/icon-panel.sh. Отчёт 0015, п.9 (doc/ai/bugs/0015.taskbar-icon-rectangle-x11.txt).

- [x] **CT-0042** — Тема, сохранённая под именем встроенной, не применяется

  Снято 2026.12.03: не подтверждается. resolveTheme сначала читает пользовательский файл и только потом встроенную тему (исправление 0137 уже перенесено); регресс Test_ResolveTheme_UserFileOverridesBuiltin — PASS. Отчёт 0016 (doc/ai/bugs/0016.builtin-theme-name-shadowed.txt).

- [x] **CT-0043** — Подтвердить у Автора 35 исправленных пунктов журнала cterm

  Подтверждено Автором 2026.12.04: все 35 пунктов закрыты (doc/ai/qa/CONFIRM-2026-12-03.txt, статус «закрыт»). Исходные отчёты — в истории проекта-предшественника (legacy-project/doc/ai/ bugs/); сам журнал сохранён как история: doc/ai/qa/ BUGS-journal-2026-11-27.txt.

- [x] **CT-0044** — Aurora/Wayland: app_id окна равен cterm (баг 0014)

  app.NewWithID("cterm") + wl_shell_surface_set_class в патче GLFW; регресс Test_Desktop_AppID. Стенд NS220 2026.12.04: RPM собран/установлен, WAYLAND_DEBUG даёт set_class("cterm"). Грабли: после правки стендового GLFW нужен go clean -cache (Go-кеш не видит C-файлы заменённого модуля). Отчёт 0014, п.9.

- [x] **CT-0045** — Слой поиска обоев рабочего стола (Astra/fly + другие DE/WM,

  Windows, macOS) - баг 0017 DesktopWallpaper не находил обои на Astra Linux 1.8 SE (fly-wm хранит их в ~/.fly/theme/current.themerc), поэтому псевдопрозрачность была выключена. Сделано: таблица источников с приоритетом по XDG_CURRENT_DESKTOP (fly, KDE, XFCE, GNOME/MATE/Cinnamon/Unity/Budgie/Deepin, LXDE/LXQt, IceWM, Fluxbox, Blackbox, openbox/fvwm/i3/bspwm/dwm, sway/Hyprland), Windows - реестр, macOS - System Events/Index.plist, WebP-декодер. SPEC W7a; план 0008; отчёт 0017; тесты desktop_test.go. Проверено на машине Автора: AutoWallpaper -> fly-default-red.jpg, снимок окна при --opacity 0.4 показывает обои. Осталось (нужны машины): стендовая проверка KDE/IceWM/Fluxbox/Blackbox и GUI-прогон Windows/macOS.

- [x] **CT-0047** — Установка на ПК: `make && sudo make install` ставит

  рабочий пункт меню и ярлык на рабочем столе (баг 0019) Было: цель install ставила Aurora-пункт с TryExec=cterm-launcher, которого на настольном Linux нет; рабочие столы (fly/KDE/GNOME) скрывают пункт с ненайденным TryExec - «ярлык пропадает». Сделано: шаблон deploy/cterm-linux.desktop (абсолютный Exec/TryExec, @BINDIR@ из PREFIX), scripts/install-desktop-icon.sh (ярлык в рабочий стол $SUDO_USER, владелец - пользователь), обновление кэшей меню/иконок, `make uninstall` убирает ярлык. SPEC W13a, отчёт 0019, регресс Test_Desktop_LinuxEntry. Проверено на машине Автора (Astra Linux 1.8, fly): иконка на рабочем столе, запуск через gtk-launch открывает окно.

- [x] **CT-0046** — Запуск без дисплея: ошибка вместо паники GLFW (баг 0018)

  Заведено и сделано 2026.12.04 (фикс подготовлен 2026.12.02, доведён и внесён в HEAD): `bin/cterm` без графической сессии падал паникой NotInitialized из GLFW после запуска pty, с трассировкой и кодом 2. Теперь run() проверяет платформу ДО создания окна и сеанса (checkDisplay, ErrNoDisplay после cterm.Setup - --help/--version остаются headless), а паника драйвера при показе окна возвращается ошибкой ErrDisplayFailed (showAndRun), после чего сеанс закрывается и состояние сохраняется штатно. SPEC X10; отчёт 0018; регресс-тесты display_test.go, display_unix_test.go. Пакеты: cmd/cterm - display.go, display_unix.go, display_other.go, display_test.go, display_unix_test.go (новые), main.go (run, runGUI); документация - SPEC.md (X10, матрица §15), doc/ai/bugs/0018.

- [x] **CT-0048** — Палитра по умолчанию классическая (баг 0020)

  Заведено и сделано 2026.12.04: тема по умолчанию - classic, палитра классических терминалов (VGA/ANSI, как xfce4-terminal 1.1.4 и консоль Linux): фон #000000, текст #FFFFFF, 0..15 = 000000 AA0000 00AA00 AA5500 0000AA AA00AA 00AAAA AAAAAA / 555555 FF5555 55FF55 FFFF55 5555FF FF55FF 55FFFF FFFFFF, выделение - инверсия. Было: умолчанием была тема dark (Android-клиент, blue #61AFEF), поэтому mc - он выбирает цвета по номеру - рисовал панели светло-голубыми вместо привычного синего. Тема dark не изменена (паритет с Android, SPEC Q3). SPEC W6; отчёт 0020; регресс Test_Theme_ClassicParity. Пакеты: pkg/vt - theme.go (тема classic, StandardThemeNames, DefaultTheme), terminal.go (комментарий), theme_test.go, theme_parity_test.go; cterm - config.go (умолчание classic, комментарий ThemeConfig.Name), config_actions_test.go, flags_test.go; pkg/fyneterm - tabbutton.go, floatbutton.go, tabs.go, tiles.go, tiles_drag.go (фолбэк через vt.DefaultTheme()), config.go, doc.go, widget_test.go; cmd/cterm - settings_test.go (имя темы по умолчанию); pkg/confdoc - docs_gen.go, README (регенерация); документация - SPEC.md (W6), FEATURES.md, doc/configs/cterm.yaml, doc/ai/bugs/0020.

- [x] **CT-0049** — Закрытие окна убивает работающие сессии без подтверждения;

  cterm живёт без окна, если окно уничтожено извне (баг 0021) Заведено 2026.12.04 по инциденту Автора: при закрытии окон потеряны три сессии pi (cnet). Подтверждено на стенде Xvfb+xfwm4 (cterm 0.0.3): (1) закрытие окна немедленно уничтожает все вкладки, диалога нет - подтверждение есть только для одиночной вкладки и по умолчанию выключено (tabs.confirm-close: false, 2026.11.21); (2) если окно уничтожено извне (xkill, падение WM, XDestroyWindow), cterm продолжает работать без окна с живыми сессиями и не сохраняет состояние; (3) при завершении последней сессии в этом состоянии - двойное разрушение окна в Fyne/GLFW и падение SIGABRT (munmap_chunk: invalid pointer); (4) ptySession.Close через 500 мс безусловно шлёт SIGKILL. СДЕЛАНО 2026.12.04 (вариант A+B, одной задачей с CT-0050): подтверждение закрытия ОКНА при работающих сессиях (новый ключ window.confirm-close, нулевое значение - спрашивать; умолчание tabs.confirm-close не менялось), потеря окна - сохранение состояния и штатный выход без Close по мёртвому окну и без второго glfwDestroyWindow, ptySession.Close не шлёт SIGKILL процессу, вышедшему по SIGHUP (окно ожидания ptyKillGrace 2 с вместо 500 мс). Стенд: harness/close-window.sh - все 15 проверок OK. Пакеты: cmd/cterm - main.go, closewin.go (новый), closewin.go - подтверждение/потеря окна, settings.go (переключатель), translations/ru.json; pkg/fyneterm - session_pty.go (Close, ptyKillGrace), session_pty_test.go, tabs.go (Running, isClosed), tiles.go (Running, isClosed, Shutdown); cterm - config.go (window.confirm-close), config_test.go, doc/configs/cterm.yaml, pkg/confdoc/docs_gen.go; документация - SPEC.md (U3), doc/ai/bugs/0021, harness/close-window.sh, AGENT-LOG.md.

- [x] **CT-0050** — Ctrl+D в одном листе закрывает НЕСКОЛЬКО листов (баг 0023)

  Заведено 2026.12.04 по жалобе Автора (midipc): «закрываю плитку Ctrl+D, а закрывается сразу несколько плиток». Причина не в закрытии окна (это баг 0021), а в pkg/fyneterm: (1) горутины-сторожа сеансов (Tabs.watch/Tiles.watchPane) не отменялись при переносе листов между контейнерами и размножались при каждом переключении вкладки<->плитки - Tabs.DetachAll/Tiles.DetachAll переносили листы, но сторожа оставались в Wait (mode.go:65,166,253,424; tabs.go:462,498; tiles.go:412); (2) Tabs.DetachAll присваивал id по позиции (pane-%d от индекса), поэтому сторож живого сеанса после сдвига позиций закрывал ЧУЖУЮ плитку; (3) два сторожа одного сеанса успевали вычислить одну и ту же позицию и дважды вызвать CloseTab(pos) - вторая вкладка живая (гонка; -race ловил и DATA RACE в CloseTab: t.active вне мьютекса, tabs.go:921). Закрытый «не тот» лист получал sess.Close() - SIGHUP и через 2 с SIGKILL: потеря работы (pi/TUI), а если он последний - OnEmpty закрывал окно. Воспроизведение до исправления: doc/ai/bugs/0023, пробник build/0023 (3/3 детерминированно в плитках; 3/10 с -race во вкладках), e2e harness/tile-exit-cascade.sh на старом бинарнике («одним Ctrl+D закрыто 2 листов, ждали 1»). СДЕЛАНО 2026.12.04 одной задачей с CT-0049 (решение Автора: «делай хорошо и надёжно, одной задачей»), вариант 2: сторож сеанса ОДИН и живёт в листе (Terminal.WatchSession, SetOnSessionExit, Exited); контейнеры подписываются и отписываются при переносе (Tabs.adopt/unadopt, Tiles.adopt/ unadopt), закрытие ищется ПО ВИДЖЕТУ (Tabs.CloseWidget, новый Tiles.CloseWidget), а не по позиции; идентификатор плитки принадлежит листу (Terminal.PaneID/SetPaneID, Tabs.nextPaneID) и не пересчитывается по индексу; t.active в CloseTab меняется только под мьютексом (selectTab). Тесты: pkg/fyneterm/session_exit_test.go (6 тестов, падают на коде до исправления), e2e harness/tile-exit-cascade.sh (после исправления OK 3/3). Проверки: go test -race pkg/fyneterm, go test ./..., go test -tags gui под xvfb-run, make check, harness (tile-exit-cascade.sh, tiles.sh, tab-exit.sh, close-window.sh) - зелено. Пакеты: pkg/fyneterm - widget.go (WatchSession, SetOnSessionExit, Exited, PaneID/SetPaneID, Session под мьютексом), tabs.go (adopt/unadopt, onSessionExit, selectTab, alive, paneSeq), tiles.go (adopt/unadopt, onSessionExit, CloseWidget, Running по Exited), mode.go (DetachAll/AttachAll/attachItem/Restore), session_exit_test.go (новый); SPEC.md (U3, U4/L1), doc/ai/bugs/0023, harness/tile-exit-cascade.sh (новый), AGENT-LOG.md (корень и pkg/fyneterm).

- [x] **CT-0051** — Ctrl+Shift+T в окне с командой открывает не оболочку, а

  ВТОРУЮ копию этой команды (баг 0024) Заведено 2026.12.05 по жалобе Автора: «У меня был запущен pi. Я нажал Ctrl+Shift+T и в новой вкладке/плитке открылась не сессия bash, а pi». Причина: newTabSession (общий StartSession для вкладок и плиток) собирал параметры новым листом тем же ptyOptions(cfg), что и первым (main.go:1565, workdir.go:41, main.go:3617), а ptyOptions передаёт в pty команду из -e/--command/-x/-- и terminal.command. Правка бага 0220 (каталог нового листа) этот путь расширила, но команду не отфильтровала. СДЕЛАНО 2026.12.05: команда первого листа новому листу не передаётся (extraSheetOptions очищает Command/Args; каталог активного листа, login, TERM наследуются как прежде). Правило в SPEC U3 и решении 16.17: команда - программа ПЕРВОГО листа, новый лист всегда запускает оболочку (как xfce4-terminal/xterm). Тесты: cmd/cterm/workdir_test.go - Test_ExtraSheetOptions_ NoCommand, Test_NewTab_NoCommand, Test_NewTab_PTYStartsShell (на коде до правки падают), e2e harness/new-tab-shell.sh (на старом бинарнике FAIL: «новая вкладка повторила команду первого листа: 'sleep 300'», на новом PASS). Пакеты: cmd/cterm - workdir.go, workdir_test.go, usage.go; cterm - config.go (комментарий terminal.command); pkg/confdoc - docs_gen.go (make confdocs); harness - new-tab-shell.sh (новый); документация - SPEC.md (U3, 16.17), FEATURES.md, doc/man/cterm.1, doc/man/cterm.yaml.5, doc/ai/bugs/0024, AGENT-LOG.md (корень и cmd/cterm).

- [x] **CT-0052** — Доработка e2e-стендов harness: они ничего не проверяли

  (баг 0025) Заведено 2026.12.05 в ходе доработки harness после бага 0024: обнаружено, что все harness/*.sh молча уходят в "skip" даже при собранном bin/cterm. Причина - перенос из проекта-предшественника: там стенды лежали в <корень>/cterm/harness и считали корень как "$here/../.."; в модуле это каталог ВЫШЕ корня, путь к бинарнику не существовал. СДЕЛАНО 2026.12.05: корень модуля во всех стендах ("$here/..", в stress-find.sh - "$here"); свободный X-дисплей вместо жёстких :137…:168; единый контракт (проверка инструментов и бинарника -> skip, CTERM_BIN во всех стендах); маркеры "# File:"/"# EOF:" из скриптов убраны; full.sh - пакеты "./pkg/vt/ ./pkg/fyneterm/ ./", стресс "$root/stress-find.sh", новые этапы (close-window, tile-exit-cascade, new-tab-workdir, new-tab-shell); selection-scroll.sh - закреплена тема dark (после бага 0020 умолчание classic); цели make harness / harness-full / harness-list; новый harness/README.txt. Тесты: harness_test.go - Test_Harness_Root (падает на "../.."), Test_Harness_Syntax, Test_Harness_NoFileMarkers. Проверки: все 26 стендов прогнаны на bin/cterm 0.0.3 под Xvfb - PASS; make check, go vet, gofmt -s, go test ./... - зелено. Пакеты: harness - все *.sh, full.sh, README.txt (новый); stress-find.sh (корень модуля); Makefile - цели harness, harness-full, harness-list; корневой пакет - harness_test.go (новый); документация - SPEC.md (Q3), README.md, AGENTS.md, doc/ai/bugs/0025, AGENT-LOG.md.

- [x] **CT-0053** — Новая вкладка иногда без строки приглашения (баг 0026)

  Заведено 2026.12.07 по сообщению Автора: при создании новой вкладки (Ctrl+Shift+T, «+») её первая строка остаётся пустой, приглашение оболочки не появляется; дефект плавающий («не сразу» - у первых вкладок всё в порядке), в плитках не замечен. Причина - отброшенная отложенная перерисовка: вывод оболочки, пришедший между снимком экрана и отметкой «кадр отрисован», не попадал ни в собранный кадр, ни в очередь кадров (виджет ещё не на полотне / кадра ещё не было). СДЕЛАНО 2026.12.07: Terminal.deferredReq + frameCovered, renderer.drawStrip повторяет кадр, не покрывший такие запросы; лишних кадров нет (проверено счётчиком в простое). Тесты: pkg/fyneterm/first_frame_test.go (4 сценария); стенд harness/new-tab-prompt.sh; SPEC W8a. Проверки: make check, go test ./... и стенды (new-tab-prompt, new-tab-shell, tabs-window) под своим Xvfb - зелено. Пакеты: pkg/fyneterm (widget.go, render.go, strips.go, first_frame_test.go); harness (new-tab-prompt.sh, full.sh, README.txt); документация - SPEC.md, doc/ai/bugs/0026, AGENT-LOG.md.

- [x] **CT-0056** — F11 из РАЗВЁРНУТОГО окна оставляет «черновщину» (баг 0029)

  Заведено 2026.12.06 по жалобе Автора: «Разворачиваю окно на весь экран (кнопка слева от крестика). Нажимаю F11 - полный экран. Нажимаю ещё F11 и получаю черновщину». Причина: перед F11 окно было развёрнуто WM, rememberNormalGeometry такой размер не запоминает (баг 0020/0057), а выход из fullscreen всегда звал restoreNormalGeometry и навязывал «обычный» размер (800x475). Resize развёрнутого окна WM игнорирует, Fyne всё равно ставит канву 800x475 - внутри окна 1600x974 остаётся незакрашенная область. СДЕЛАНО 2026.12.06: preFullScreenMaximized (состояние WM при входе в F11); planFullScreenExit: при развороте геометрия НЕ навязывается, resyncCanvasAfterFullScreen выравнивает канву по фактическому размеру окна и перерисовывает содержимое; обычное окно - прежний путь. Тесты: cmd/cterm/fullscreen_test.go - Test_PlanFullScreenExit_Maximized; e2e harness/fullscreen.sh - этап «F11 из развёрнутого окна» (на старом бинарнике FAIL: resize80 0 -> 1, на новом PASS). Стенд теперь поднимает свой xfwm4 в отдельной сессии (setsid) на своём дисплее и снимает его по группе PID (иначе оставался форкнутый WM). Пакеты: cmd/cterm - main.go, fullscreen_test.go; harness - fullscreen.sh; документация - SPEC.md (I12), doc/ai/bugs/0029, AGENT-LOG.md (корень и cmd/cterm).

- [x] **CT-0054** — Нижняя 1 px-линия рамки вкладок скрыта полосой прокрутки

  (баг 0027) Заведено 2026.12.06 по замечанию Автора: «нижняя тонкая линия (в один пиксель) - обводка заголовков вкладок - НЕ видна. Ошибка на пиксель похоже. У кнопки [+] это характерно видно». Причина: tabBarScroll.MinSize всегда резервировал 4 px под полосу, хотя широкая полоса (больше 6 вкладок) - 8 px; Fyne растягивает содержимое прокрутки на всю высоту и рисует полосу ПОВЕРХ него, поэтому полупрозрачная полоса накрывала нижнюю рамку плашек. СДЕЛАНО 2026.12.06: раскладка tabBarPad - ряд сверху, пустой резерв под полосу снизу; резерв равен действующей толщине (tabBarScroll.setPad из updateBarNow); MinSize больше не прибавляет фиксированные 4 px. Панель = ряд + полоса, ряд сохраняет естественную высоту. Тесты: pkg/fyneterm/tabbar_theme_test.go - Test_TabBarPad_ReservesScrollbar, Test_TabBarScroll_ PadMatchesStyle (вариант «many tabs» на старом коде падает). Проверено снимком панели с 10 вкладками (конфигурация Автора): полоса ниже плашек, нижняя линия всех вкладок и «+» видна. Пакеты: pkg/fyneterm - tabbar_theme.go, tabs.go, tabbar_theme_test.go; документация - SPEC.md (U3), doc/ai/bugs/0027, AGENT-LOG.md (корень и pkg/fyneterm).

- [x] **CT-0055** — Стенды harness работали на ЧУЖОМ X-дисплее (баг 0028)

  Заведено 2026.12.06 при разборе бага 0029: стенд запускал Xvfb на первом номере диапазона и проверял дисплей ПОСЛЕ запуска. Если номер был занят чужим Xvfb (параллельная сессия), проба отвечала чужим сервером, и стенд поднимал на чужом дисплее свой WM и cterm - прямое нарушение правила изоляции AGENTS.md и просьбы Автора не мешать другим работающим cterm. СДЕЛАНО 2026.12.06: во все 22 стенда, где пробы до запуска не было, добавлена проверка занятости дисплея с continue (как уже было в alt-shift-keys, ctrl-letters, space-bytes); проба после запуска осталась как проверка факта. Тест: harness_test.go - Test_Harness_FreeDisplayBeforeStart (при удалении блока из fullscreen.sh падает). Проверки: bash -n всех стендов, go test -run Test_Harness, harness/fullscreen.sh на собранном bin/cterm - PASS. Пакеты: harness - 22 *.sh (+ new-tab-prompt.sh при сведении с origin/main); корневой пакет - harness_test.go; документация - doc/ai/bugs/0028, AGENT-LOG.md.

- [x] **CT-0057** — Поле «UI scale» в окне настроек (паритет с ctty)

  СДЕЛАНО 2026.12.10 как ПРОВЕРКА: поле уже есть (settings.go:1204-1220, «Масштаб интерфейса», 0.1..10) и работает - e2e: ввод 1.5 -> «Применить» -> журнал «ui scale scale=1.5 font_pt=18», cterm.yaml ui.scale: 1.5, после перезапуска scale=1.5. Реальный пробел - документация: добавлен SPEC W2a (масштаб UI, отличие от font.zoom) и абзац в руководство ru/en про строку «Масштаб интерфейса»; подписи формы уточнены - «UI scale (whole interface)» и «Font zoom (text only)» (ru: «Масштаб интерфейса (всё)» / «Масштаб шрифта (только текст)»), переводы добавлены. Пакеты: SPEC.md, manual/cterm-manual-ru.md, manual/cterm-manual-en.md. Код не менялся. Заведено 2026.12.10 по замечанию товарища автора проекта: масштаб всего интерфейса меняется только хоткеями (Ctrl+plus/minus/0, Ctrl+колесо), в окне настроек поля нет - SPEC U2 («каждое поле связано с ключом конфигурации») для ui.scale не выполнен. План: doc/ai/plans/0009.plan-ui-scale-setting.txt. Пакеты: cterm - settings.go (Setting "ui.scale"), settings_test.go; cmd/cterm - settings.go (применение через applyUIScale), main.go (отключение автоподбора), harness (снимок до/после); SPEC.md (новый пункт W2c), man/cterm.1, man/cterm.yaml.5, manual/cterm-manual-ru.md и -en.md; AGENT-LOG.md.

- [!] **CT-0058** — Редкая паника "index out of range" в отрисовке кадра (баг 0030)

  Заведено 2026.12.10 по падению тестов ctty (widget.go:1727, "index out of range [140] with length 140"). Поставлен диагностический страж (pkg/fyneterm/render.go, frame.go) - паники нет, в журнал идёт отчёт с числами. Заблокировано: нет воспроизводимого сценария (проверено: юнит-стресс 40x60, e2e 120 ресайзов, e2e 200 итераций ресайз+зум+масштаб+режимы). Условие снятия: воспроизведение или полный стек паники. Пакеты: pkg/fyneterm - render.go, frame.go, render_guard_test.go; отчёт doc/ai/bugs/0030.

- [x] **CT-0059** — Цель make prepare: установка зависимостей сборки

  СДЕЛАНО 2026.12.12 по запросу Автора: `sudo make prepare` (scripts/cterm-prepare.sh, только root) ставит gcc/make/ pkg-config, заголовки X11/OpenGL/EGL/GLES/Wayland (Fyne), Xvfb/xauth/x11-utils/xdotool (стенды), mingw-w64 (windows-gui), pandoc (doc) и Go >= 1.27 из официального tarball в /usr/local, если своего нет; apt-get и dnf, для прочих менеджеров - список пакетов и отказ. Без root - отказ с подсказкой «sudo make prepare»; PREPARE_ARGS='--dry-run' печатает план без установки, '--minimal' - только сборка. Проект цель не собирает и репозиторий не меняет. Пакеты: scripts/cterm-prepare.sh (новый), Makefile (цель, PREPARE_ARGS, make help, .PHONY), cterm - prepare_test.go, SPEC.md (X5a), README.md. План: doc/ai/plans/0010.plan-make-prepare.txt.

- [x] **CT-0060** — Номер вкладки в подписи (SPEC U3, решение 16.18)

  Заведено 2026.12.11 по замечанию Автора: в подписи вкладки (и плитки) виден номер, счёт от 1 - «2 · htop», как в ctty (TabsConfig.TitleNumber: true). Сейчас ключ tabs.title-number есть, но по умолчанию выключен, а ручной заголовок показывается без номера. Сделать: pkg/tabtitle.Resolve - префикс и к ручному заголовку; pkg/fyneterm.TabsConfig - умолчание TitleNumber true; корневой пакет - tabs.title-number по умолчанию true (config.go, settings.go, doc.go, doc/configs/cterm.yaml); руководство ru/en, FEATURES.md; make confdocs. Тесты: pkg/tabtitle (ручной заголовок, режим number), pkg/fyneterm/tabs_test.go (TitleNumber по умолчанию), config_test.go, settings_test.go. Пакеты: pkg/tabtitle - tabtitle.go, tabtitle_test.go; pkg/fyneterm - tabs.go, tabs_test.go; cterm - config.go, settings.go, doc.go, config_test.go, settings_test.go; cmd/cterm - main.go (применение); pkg/confdoc - docs_gen.go (только make confdocs); doc/configs/cterm.yaml, manual/cterm-manual-ru.md, manual/cterm-manual-en.md, FEATURES.md. СДЕЛАНО 2026.12.11: pkg/tabtitle.Resolve добавляет номер и к ручному заголовку (withNumber), Default («Tab N») второй номер не получает; TitleNumberEnabled() - умолчание true, DefaultConfig.Tabs.TitleNumber=true, подсказка настройки, пример doc.go/doc/configs/cterm.yaml, руководство ru/en и FEATURES обновлены; pkg/confdoc/docs_gen.go пересобран (make confdocs), руками не правился. Тесты: pkg/tabtitle - ручной заголовок с номером и режим number; pkg/fyneterm/tabs_test.go - «1 · build» после Rename; settings_test.go - умолчание true и явный false. План: doc/ai/plans/0011.plan-tab-number.txt. Пакеты фактические: pkg/tabtitle, pkg/fyneterm, cterm (config.go, settings.go, doc.go), pkg/confdoc/docs_gen.go, doc/configs/cterm.yaml, manual ru/en, FEATURES.md, SPEC.md, TODO.md, doc/ai/plans, cmd/cterm/translations/ru.json (перевод подсказки).

- [x] **CT-0061** — Фокус плиток/вкладок: Super+стрелки вместо Alt+стрелок

  Заведено 2026.12.13 по замечанию Автора: в pi (TUI) используется Alt+Up, а cterm перехватывает Alt+стрелки - в плитках для фокуса, в вкладках для навигации. Решение: умолчания layout-focus-left/right/up/down - Super+Left/ Right/Up/Down (Super = Win в Windows, Command в macOS); Alt+стрелки свободны и уходят программе. Риск конфликта с WM/DE, занимающим Super+стрелки, принят Автором. Сделать: pkg/fyneterm - Modifiers.Super, разбор Super/Win/Cmd/Command, каноническая запись, Matches, modsFromFyne, запись сочетания; pkg/fynelayout - умолчания; корневой пакет - комментарии config.go; cmd/cterm - capture.go и комментарии; документация - SPEC 16.19, doc/configs/cterm.yaml, doc/man/cterm.1, manual ru/en, FEATURES.md; make confdocs, make doc, make api-write. Тесты: pkg/fyneterm (разбор, Matches, DispatchShortcut, Alt+стрелки уходят программе), cterm/layout_test.go, cmd/cterm/capture_test.go. Пакеты: pkg/fyneterm - keys.go, binding.go, actions.go, input.go, tiles.go, binding_test.go, registry_test.go, widget_test.go, tiles_test.go; pkg/fynelayout - actions.go, focus_test.go; cterm - config.go, layout_test.go; cmd/cterm - capture.go, capture_test.go, main.go, tiles.go, tabs_test.go, tiles_focus_test.go; pkg/confdoc - docs_gen.go, README.md/README.txt (make); doc/SPEC/SPEC.md, doc/SPEC/SPEC-contracts.snapshot, doc/configs/cterm.yaml, doc/man/cterm.1, manual/cterm-manual-ru.md, manual/cterm-manual-en.md, FEATURES.md, FEATURES.pdf, TODO.md, doc/ai/plans/0012*.txt, PLANS-STATUS.md, AGENT-LOG.md (корневой, pkg/fyneterm, pkg/fynelayout, pkg/confdoc, cmd/cterm, manual); README пакетов - make doc. План: doc/ai/plans/0012.plan-super-focus-keys.txt.

- [x] **CT-0062** — make install: рабочий каталог ярлыка и иконка (баг 0031)

  Заведено 2026.12.13 по замечанию Автора: ярлык на рабочем столе запускает cterm в каталоге «Рабочий стол», иконка не отображается. Сделать: deploy/cterm-linux.desktop - Path=@HOME@ и Icon=@ICON@; scripts/install-desktop-icon.sh - подстановка домашнего каталога и абсолютного PNG; Makefile - PNG 256x256 в hicolor/256x256/apps, @ICON@ в системном пункте, удаление Path=@HOME@ из системного пункта, uninstall PNG; deploy/README.md, SPEC W13a и решение 16.20; баг-отчёт 0031, план 0013. Тесты: cmd/cterm/deploy_test.go - Test_Desktop_LinuxEntry, Test_InstallDesktopIcon_Script (падали до фикса). Пакеты: Makefile, deploy/cterm-linux.desktop, scripts/install-desktop-icon.sh, cmd/cterm/deploy_test.go, deploy/README.md, README.md, doc/SPEC/SPEC.md, TODO.md, doc/ai/plans/0013*.txt, PLANS-STATUS.md, AGENT-LOG.md. План: doc/ai/plans/0013.plan-install-desktop-cwd-icon.txt.

## Этап 5. ФОРМАТ ДОКУМЕНТОВ (ai-rnd 0.2.0)

- [~] **CT-0063** — Перевод документов проекта на Markdown (ai-rnd §4.10)

  Заведено 2026.12.13 по указанию Автора: SPEC/IDEA/приложения, doc/ai (планы, баги, аудит, долг, quality), TODO, agents/tasks, пакетные SPEC - в .md; TXT остаётся только у машинных реестров/данных и сгенерированных README (README.txt + README.md, D-14). Основание: решение D-03, исследование RSCH-0001, playbook D ai-rnd. Смысл/ID/формулировки MUST не меняются - только формат. Пакеты: doc/SPEC/*.txt, doc/ai/**, TODO.md, agents/tasks/*.txt, pkg/fynemd/SPEC.md, pkg/fyneosk/{OSK-SPEC,TODO}.txt, doc/tiles.txt, AGENTS.md, doc/ai/README.md, Makefile/scripts (ссылки), AGENT-LOG.md. Тесты: make check (doc, api-check, trace-check, confdocs-check, index-test), make test; git grep остатков \.txt; doc-metrics до/после. План: doc/ai/plans/0014.plan-md-migration.md.

             Сделано 2026.12.13 (планы 0014, D-03/D-04): SPEC/IDEA/
             приложения (15), doc/ai (65), TODO, agents/tasks, пакетные
             SPEC/harness/tools — в .md; ссылки обновлены, смысл/ID
             сохранены (эквивалентность слов проверена). Не конвертированы:
             рукописный doc/tiles.txt (перенесён в doc/history/
             tiles-layouts/ с README), история doc/legacy, реестры/
             baselines/index, README пакетов (две формы, D-14).
             Проверено: make check PASS (doc, api-check, trace-check,
             confdocs-check, index-test), make test PASS; снимок
             контрактов перезаписан осознанно (make api-write).
