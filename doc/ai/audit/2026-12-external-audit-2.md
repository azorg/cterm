# Внешний аудит: документ аудита Audit-2 (процесс сессий)

| Поле | Значение |
|---|---|
| Файл | `doc/ai/audit/2026-12-external-audit-2.md` |
| Дата | 2026-12-21 |
| Автор | AI-ассистент (pi) |
| Статус | ЗАКРЫТО (2026-12-21) |
| Основание | отчёт внешнего аудитора `Audit-2.pdf` (28 стр., 2026-12-21), запрос Автора |

## 1. Плановая задача и происхождение

Повторный внешний аудит безопасности cterm (`Audit-2.pdf`, 2026-12-21) на
снимке после закрытия Audit-1. Подтверждено 58 находок (0 Critical,
3 High, 22 Medium, 33 Low), включая 43 открытые/неполно закрытые из
Audit-1 и 15 новых/уточнённых. Границы доверия TB1–TB5 сохранены.

## 2. Учёт сессий

| № | Дата | Источник | Состав | Итог |
|---|---|---|---|---|
| 1 | 2026-12-21 | `Audit-2.pdf` (внешний аудитор) | 0 Critical, 3 High, 22 Medium, 33 Low (58) | перенос без потерь, исправления, отчёт |

## 3. Рабочая установка и критерий закрытия

Работы велись по ai-rnd REGULATION §5.16 и `SPEC.md` REQ-AUD-003..006:
находки перенесены без потерь, по каждой даны первопричина и upstream-ответ,
исправления — через баг-отчёты `doc/ai/bugs/0062..0119` с регресс-тестами.
Критерий закрытия: все 58 находок закрыты исправлением+тестом; итоговый
отчёт `2026-12-external-audit-report-2.md` (+PDF) и `make audit-check`.

## 4. План мероприятий

Аудит → документ сессий → баг-отчёты 0062..0119 → план 0023 (меры
качества) → исправления волнами → отчёт и PDF.

## 5. Находки (перенос без потерь)

### 5.1. Сводная таблица

| ID | № | Sev | CWE | Суть | Первопричина | Баг |
|---|---|---|---|---|---|---|
| AUD-2-01 | 1 | High | CWE-78, CWE-88, CWE-459 | aurora-rpm.sh: инъекция команд в SSH root-шелл, непроверяемый remdir/rm -rf, нет trap, нет -- | собственный/патч | [0062](doc/ai/bugs/0062.aud2-01.md) |
| AUD-2-02 | 2 | High | CWE-78, CWE-269 | install-desktop-icon.sh: инъекция в su -c, обход сброса прав через CTERM_DESKTOP_AS_USER | собственный/патч | [0063](doc/ai/bugs/0063.aud2-02.md) |
| AUD-2-03 | 3 | High | CWE-829, CWE-494 | ci.yml: Actions по тегам, curl|sh и распаковка gitleaks без SHA-256 | собственный/патч | [0064](doc/ai/bugs/0064.aud2-03.md) |
| AUD-2-04 | 4 | Medium | CWE-400, CWE-833 | pkg/vt: неограниченная очередь t.pending и блокировка в cb.Reply | собственный/патч | [0065](doc/ai/bugs/0065.aud2-04.md) |
| AUD-2-05 | 5 | Medium | CWE-150, CWE-77 | pasteRaw: однопроходный обход фильтра bracketed paste | собственный/патч | [0066](doc/ai/bugs/0066.aud2-05.md) |
| AUD-2-06 | 6 | Medium | CWE-362, CWE-833 | primary_x11: поздний XInitThreads и несинхронизированный Display* | собственный/патч | [0067](doc/ai/bugs/0067.aud2-06.md) |
| AUD-2-07 | 7 | Medium | CWE-150, CWE-755 | input.go: утечка Ctrl+V при отложенной/заблокированной вставке | собственный/патч | [0068](doc/ai/bugs/0068.aud2-07.md) |
| AUD-2-08 | 8 | Medium | CWE-184, CWE-77, CWE-150 | PasteRisks: обход сырыми C1, пропуск U+009B201~, Bidi/теги | собственный/патч | [0069](doc/ai/bugs/0069.aud2-08.md) |
| AUD-2-09 | 9 | Medium | CWE-59, CWE-706 | yconf/state.go: обход родительских симлинков через filepath.Abs и игнор ошибок Lstat | собственный/патч | [0070](doc/ai/bugs/0070.aud2-09.md) |
| AUD-2-10 | 10 | Medium | CWE-367, CWE-59 | yconf/genconf/state: TOCTOU Lstat -> open/read/rename | собственный/патч | [0071](doc/ai/bugs/0071.aud2-10.md) |
| AUD-2-11 | 11 | Medium | CWE-20, CWE-284, CWE-451, CWE-601 | link.go: обход u.Host=='' через u.Opaque и file:////; сокрытие назначения | собственный/патч | [0072](doc/ai/bugs/0072.aud2-11.md) |
| AUD-2-12 | 12 | Medium | CWE-400, CWE-770 | Неограниченные os.ReadFile и пропущенные IsRegular в cmd/cterm/genconf/yconf/state/config/themes | собственный/патч | [0073](doc/ai/bugs/0073.aud2-12.md) |
| AUD-2-13 | 13 | Medium | CWE-362, CWE-400 | pkg/yconf/lock_unix.go: .lock без O_NONBLOCK и IsRegular | собственный/патч | [0074](doc/ai/bugs/0074.aud2-13.md) |
| AUD-2-14 | 14 | Medium | CWE-1236, CWE-117, CWE-150 | pkg/fynelog: формульная инъекция CSV и неэкранированные C1/Bidi/Cf | собственный/патч | [0075](doc/ai/bugs/0075.aud2-14.md) |
| AUD-2-15 | 15 | Medium | CWE-377, CWE-59 | mtk_bridge7.py и mtkrun.sh: откат к /tmp, непроверенный mktemp -d | собственный/патч | [0076](doc/ai/bugs/0076.aud2-15.md) |
| AUD-2-16 | 16 | Medium | CWE-250, CWE-732 | RPM: Sandboxing=Disabled в cterm-debian.desktop; остаточный remount,exec /home | собственный/патч | [0077](doc/ai/bugs/0077.aud2-16.md) |
| AUD-2-17 | 17 | Medium | CWE-416, CWE-693 | GLFW-патчи: повреждённые hunk-счётчики и тихий пропуск фикса touchFocus | собственный/патч | [0078](doc/ai/bugs/0078.aud2-17.md) |
| AUD-2-18 | 18 | Medium | CWE-59 | debian-chroot: обход по симлинкам от root | собственный/патч | [0079](doc/ai/bugs/0079.aud2-18.md) |
| AUD-2-19 | 19 | Medium | CWE-1395, CWE-755 | CI: golangci-lint v1.62.2 несовместим с go 1.27, ошибки сканеров подавлялись | собственный/патч | [0080](doc/ai/bugs/0080.aud2-19.md) |
| AUD-2-20 | 20 | Medium | CWE-755, CWE-95 | sast-gate.sh: SAST_REQUIRE не проверял golangci-lint, скрывал ошибки, eval SAST_CMD | собственный/патч | [0081](doc/ai/bugs/0081.aud2-20.md) |
| AUD-2-21 | 21 | Medium | CWE-840 | install-desktop-icon.sh: потеря --remove при повторном запуске | собственный/патч | [0082](doc/ai/bugs/0082.aud2-21.md) |
| AUD-2-22 | 22 | Medium | CWE-59, CWE-362, CWE-269 | install-desktop-icon.sh: xdg-user-dir от root, grep по симлинку, нет trap, chown после mv | собственный/патч | [0083](doc/ai/bugs/0083.aud2-22.md) |
| AUD-2-23 | 23 | Medium | CWE-78, CWE-494, CWE-755 | cterm-prepare.sh: инъекция в trap, нет очистки idx, https не задан, хрупкий JSON, rm /usr/local/go раньше распаковки | собственный/патч | [0084](doc/ai/bugs/0084.aud2-23.md) |
| AUD-2-24 | 24 | Medium | CWE-494, CWE-327, CWE-59 | boot-mode: прошивка boot/recovery без проверки целостности, md5, usloviya lin | собственный/патч | [0085](doc/ai/bugs/0085.aud2-24.md) |
| AUD-2-25 | 25 | Medium | CWE-94, CWE-78, CWE-459 | build-rpm.sh/Makefile: инъекция RPM-макросов через --define ver, незакавыченные переменные, trap без INT/TERM | собственный/патч | [0086](doc/ai/bugs/0086.aud2-25.md) |
| AUD-2-26 | 26 | Low | CWE-407 | vt.Find: квадратичная регрессия O(L^2) в обратном поиске | собственный/патч | [0087](doc/ai/bugs/0087.aud2-26.md) |
| AUD-2-27 | 27 | Low | CWE-682, CWE-451 | vt: превышение maxExtraBytes и устаревшие extra/links при редактировании | собственный/патч | [0088](doc/ai/bugs/0088.aud2-27.md) |
| AUD-2-28 | 28 | Low | CWE-150, CWE-451, CWE-176 | vt/fyneterm: невидимые C1/Bidi/теги в extra, пропуск 061C/2066-2069 в zeroWidth, нет предупреждений геттеров | собственный/патч | [0089](doc/ai/bugs/0089.aud2-28.md) |
| AUD-2-29 | 29 | Low | CWE-20, CWE-682 | parser: исполнение усечённых OSC при p.truncStr | собственный/патч | [0090](doc/ai/bugs/0090.aud2-29.md) |
| AUD-2-30 | 30 | Low | CWE-367, CWE-770 | LoadWallpaper: TOCTOU Lstat -> ReadFile и чтение без лимита | собственный/патч | [0091](doc/ai/bugs/0091.aud2-30.md) |
| AUD-2-31 | 31 | Low | CWE-190, CWE-125, CWE-789 | parseXWD: нет проверки bytesPerLine, переполнение int и выход за границу 24bpp | собственный/патч | [0092](doc/ai/bugs/0092.aud2-31.md) |
| AUD-2-32 | 32 | Low | CWE-362 | fyneterm: гонка BellMode/BracketedPasteOff и потоки cb.Bell/Title | собственный/патч | [0093](doc/ai/bugs/0093.aud2-32.md) |
| AUD-2-33 | 33 | Low | CWE-59, CWE-363 | atomicwrite: замена симлинков/спецфайлов вместо отказа | собственный/патч | [0094](doc/ai/bugs/0094.aud2-33.md) |
| AUD-2-34 | 34 | Low | CWE-451 | showLinkConfirm: потеря user/query/fragment/Opaque и обход maxLinkLen | собственный/патч | [0095](doc/ai/bugs/0095.aud2-34.md) |
| AUD-2-35 | 35 | Low | CWE-775 | prof.go: утечка файла при ошибке StartCPUProfile | собственный/патч | [0096](doc/ai/bugs/0096.aud2-35.md) |
| AUD-2-36 | 36 | Low | CWE-88, CWE-476 | fonts.go: fc-match без -- и гонка Process.Kill | собственный/патч | [0097](doc/ai/bugs/0097.aud2-36.md) |
| AUD-2-37 | 37 | Low | CWE-59 | themes/state: writeThemeFile без проверки симлинков, ResetState без checkStateParents | собственный/патч | [0098](doc/ai/bugs/0098.aud2-37.md) |
| AUD-2-38 | 38 | Low | CWE-59, CWE-400 | lock_windows: нет проверки reparse-point и залипающая .held-блокировка | собственный/патч | [0099](doc/ai/bugs/0099.aud2-38.md) |
| AUD-2-39 | 39 | Low | CWE-377 | run-cterm-hw.sh: откат к /tmp при пустых XDG_STATE_HOME/HOME | собственный/патч | [0100](doc/ai/bugs/0100.aud2-39.md) |
| AUD-2-40 | 40 | Low | CWE-476, CWE-416 | GLFW-патчи wl_touch: нет проверки NULL wl_seat_get_touch, touchId не сбрасывался, повторный вход/мультитач | собственный/патч | [0101](doc/ai/bugs/0101.aud2-40.md) |
| AUD-2-41 | 41 | Low | CWE-561 | GLFW-патчи wl_shell: мёртвая ветка else и ошибка генераторов | собственный/патч | [0102](doc/ai/bugs/0102.aud2-41.md) |
| AUD-2-42 | 42 | Low | CWE-693 | safe-go-scan.py: слепые зоны CI yml, SKIP_DIRS, D-014, echo-пропуск, ignore без срока | собственный/патч | [0103](doc/ai/bugs/0103.aud2-42.md) |
| AUD-2-43 | 43 | Low | CWE-22, CWE-59, CWE-400 | ctermidx: обход каталога кэша в cmdRefs, неатомарная запись, неограниченные os.ReadFile | собственный/патч | [0104](doc/ai/bugs/0104.aud2-43.md) |
| AUD-2-44 | 44 | Low | CWE-377, CWE-459 | scripts/harness: предсказуемые временные пути, утечки, удаление снимков сбоев | собственный/патч | [0105](doc/ai/bugs/0105.aud2-44.md) |
| AUD-2-45 | 45 | Low | CWE-693 | sast-gate.sh: усечение находок head -20 и неанкорированные исключения | собственный/патч | [0106](doc/ai/bugs/0106.aud2-45.md) |
| AUD-2-46 | 46 | Low | CWE-78, CWE-377 | сборочные скрипты/Makefile: незакавыченные переменные, предсказуемые temp, нет trap/set -e | собственный/патч | [0107](doc/ai/bugs/0107.aud2-46.md) |
| AUD-2-47 | 47 | Low | CWE-693 | root_audit_ext1_test.go: поверхностные строковые проверки | собственный/патч | [0108](doc/ai/bugs/0108.aud2-47.md) |
| AUD-2-48 | 48 | Low | CWE-451, CWE-117 | proc comm/cwd без очистки в подписях вкладок/плиток/окна | собственный/патч | [0109](doc/ai/bugs/0109.aud2-48.md) |
| AUD-2-49 | 49 | Low | CWE-117, CWE-150 | Неэкранированные ошибки/предупреждения в os.Stderr | собственный/патч | [0110](doc/ai/bugs/0110.aud2-49.md) |
| AUD-2-50 | 50 | Low | CWE-401 | primary_x11: утечка Display* при отказе xCreateSimpleWindow | собственный/патч | [0111](doc/ai/bugs/0111.aud2-50.md) |
| AUD-2-51 | 51 | Low | CWE-401, CWE-400 | fyneterm: утечка замыканий cb.Title при tabs<->tiles и лишний updateBar | собственный/патч | [0112](doc/ai/bugs/0112.aud2-51.md) |
| AUD-2-52 | 52 | Low | CWE-22 | resolveTheme: обход каталога тем через поле name | собственный/патч | [0113](doc/ai/bugs/0113.aud2-52.md) |
| AUD-2-53 | 53 | Low | CWE-451, CWE-1007 | Неполная фильтрация unicode.Cf, нулевых и теговых символов в cleanDisplay/trimTitle/escapeLogString | собственный/патч | [0114](doc/ai/bugs/0114.aud2-53.md) |
| AUD-2-54 | 54 | Low | CWE-59 | reset.go: отсутствие проверки родительских симлинков под root | собственный/патч | [0115](doc/ai/bugs/0115.aud2-54.md) |
| AUD-2-55 | 55 | Low | CWE-1395 | go.mod: устаревшая косвенная golang.org/x/net v0.35.0 | собственный/патч | [0116](doc/ai/bugs/0116.aud2-55.md) |
| AUD-2-56 | 56 | Low | CWE-494, CWE-732, CWE-59 | runmesa.sh: распаковка без SHA-256, слепой rm -rf и широкий pkill -f | собственный/патч | [0117](doc/ai/bugs/0117.aud2-56.md) |
| AUD-2-57 | 57 | Low | CWE-20, CWE-88, CWE-78 | install-desktop-icon.sh: незакавыченный Exec=, su -c, неинициализированный $1 | собственный/патч | [0118](doc/ai/bugs/0118.aud2-57.md) |
| AUD-2-58 | 58 | Low | CWE-426, CWE-532 | cterm-launcher.sh: LD_LIBRARY_PATH из AURORA_SYS_HOME, сырые args в журнал, права/симлинки | собственный/патч | [0119](doc/ai/bugs/0119.aud2-58.md) |

### 5.2. Детализация находок

#### AUD-2-01. aurora-rpm.sh: инъекция команд в SSH root-шелл, непроверяемый remdir/rm -rf, нет trap, нет --

- **Критичность:** High.
- **CWE:** CWE-78, CWE-88, CWE-459.
- **Код:** `aurora/rpm/aurora-rpm.sh, aurora/rpm/aurora-rpm_test.sh`.
- **Механизм:** ssh склеивает аргументы и удалённая оболочка root разбирает их; remdir из mktemp -a не проверялся; нет trap/--.
- **Исправление:** Строгая проверка версии/remdir, экранирование аргументов POSIX-оболочки (shq), удалённый trap и -- в ssh/scp/rsync.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0062.aud2-01.md` (регресс `Test_Audit_AuroraContract`).
#### AUD-2-02. install-desktop-icon.sh: инъекция в su -c, обход сброса прав через CTERM_DESKTOP_AS_USER

- **Критичность:** High.
- **CWE:** CWE-78, CWE-269.
- **Код:** `scripts/install-desktop-icon.sh`.
- **Механизм:** su -c интерполировал пути в строку; флаг окружения отключал сброс привилегий.
- **Исправление:** Сброс прав только по uid, фиксированная команда su с env-переменными/runuser, позиционные аргументы.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0063.aud2-02.md` (регресс `Test_Audit_InstallDesktopIconBehavior`).
#### AUD-2-03. ci.yml: Actions по тегам, curl|sh и распаковка gitleaks без SHA-256

- **Критичность:** High.
- **CWE:** CWE-829, CWE-494.
- **Код:** ` .github/workflows/ci.yml`.
- **Механизм:** actions по изменяемым тегам; установка сканеров через curl|sh/без суммы; golangci-lint v1 устарел.
- **Исправление:** Actions закреплены 40-hex SHA; сканеры golangci-lint v2/gitleaks v8.30.1 скачиваются в файл, проверяются sha256sum, распаковываются.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0064.aud2-03.md` (регресс `Test_Audit_SastGateFailClosed`).
#### AUD-2-04. pkg/vt: неограниченная очередь t.pending и блокировка в cb.Reply

- **Критичность:** Medium.
- **CWE:** CWE-400, CWE-833.
- **Код:** `pkg/vt/terminal.go, pkg/vt/parser.go, pkg/fyneterm/widget.go`.
- **Механизм:** коалесцировался только Damage; события копились без предела; cb.Reply писал в pty синхронно из горутины чтения.
- **Исправление:** Коалесцирование событий по ключам, ограниченный буфер ответов, cb.Reply через ограниченную неблокирующую очередь.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0065.aud2-04.md` (регресс `Test_Audit2_PendingCoalesced`).
#### AUD-2-05. pasteRaw: однопроходный обход фильтра bracketed paste

- **Критичность:** Medium.
- **CWE:** CWE-150, CWE-77.
- **Код:** `pkg/fyneterm/widget.go`.
- **Механизм:** два однопроходных ReplaceAll оставляли вложенные маркеры, собирающиеся заново.
- **Исправление:** Циклическое удаление ESC[201~, 0x9b201~ и UTF-8 U+009B201~ до неподвижной точки.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0066.aud2-05.md` (регресс `Test_Audit2_PasteRawNested`).
#### AUD-2-06. primary_x11: поздний XInitThreads и несинхронизированный Display*

- **Критичность:** Medium.
- **CWE:** CWE-362, CWE-833.
- **Код:** `pkg/fyneterm/primary_x11_linux.go, pkg/fyneterm/x11threads_linux.go, pkg/fyneterm/x11_linux.go, cmd/cterm/main.go`.
- **Механизм:** XInitThreads вызывался лениво после GLFW; owner.dpy и reader.dpy использовались без согласованной блокировки.
- **Исправление:** InitX11Threads до app.NewWithID с проверкой возврата, все Xlib-вызовы owner под p.mu, getPrimary под мьютексом.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0067.aud2-06.md` (регресс `Test_Audit_XEventLayout`).
#### AUD-2-07. input.go: утечка Ctrl+V при отложенной/заблокированной вставке

- **Критичность:** Medium.
- **CWE:** CWE-150, CWE-755.
- **Код:** `pkg/fyneterm/widget.go, pkg/fyneterm/input.go`.
- **Механизм:** Paste() возвращал false и для пустого буфера, и для диалога/блокировки, поэтому 0x16 уходил в pty.
- **Исправление:** Три исхода вставки (PasteOutcome): Ctrl+V отправляется только при пустом буфере.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0068.aud2-07.md` (регресс `Test_Audit2_PasteRawNested`).
#### AUD-2-08. PasteRisks: обход сырыми C1, пропуск U+009B201~, Bidi/теги

- **Критичность:** Medium.
- **CWE:** CWE-184, CWE-77, CWE-150.
- **Код:** `pkg/fyneterm/paste_safety.go, pkg/vt/width.go, pkg/fyneterm/widget.go`.
- **Механизм:** range декодировал одиночные C1 как U+FFFD; zeroWidth не содержал 061C/2066-2069; UTF-8 C1-маркер не удалялся.
- **Исправление:** Проверка сырых C1/utf8.ValidString/Cf/Bidi/тегов, дополнены zeroWidth, удаление UTF-8 маркеров в pasteRaw.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0069.aud2-08.md` (регресс `Test_Audit2_PasteRisksRawC1`).
#### AUD-2-09. yconf/state.go: обход родительских симлинков через filepath.Abs и игнор ошибок Lstat

- **Критичность:** Medium.
- **CWE:** CWE-59, CWE-706.
- **Код:** `pkg/yconf/pathsafe.go, state.go, fileio.go`.
- **Механизм:** filepath.Abs лексически сворачивал <symlink>/..; ошибки Lstat кроме NotExist игнорировались; migrate использовал os.Geteuid напрямую.
- **Исправление:** Разбор компонентов пути без лексического сворачивания, fail-closed на ошибках Lstat, geteuid().
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0070.aud2-09.md` (регресс `Test_Audit2_ParentSymlinkNoAbs`).
#### AUD-2-10. yconf/genconf/state: TOCTOU Lstat -> open/read/rename

- **Критичность:** Medium.
- **CWE:** CWE-367, CWE-59.
- **Код:** `pkg/yconf/pathsafe.go, pkg/yconf/migrate.go, pkg/genconf/genconf.go, state.go`.
- **Механизм:** проверка пути Lstat и последующее открытие по имени без O_NOFOLLOW/O_NONBLOCK и f.Stat.
- **Исправление:** Открытие одним дескриптором с O_NOFOLLOW|O_NONBLOCK, f.Stat IsRegular, лимит io.LimitReader, атомарная запись genconf.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0071.aud2-10.md` (регресс `Test_Audit2_ReadRegularLimited`).
#### AUD-2-11. link.go: обход u.Host=='' через u.Opaque и file:////; сокрытие назначения

- **Критичность:** Medium.
- **CWE:** CWE-20, CWE-284, CWE-451, CWE-601.
- **Код:** `cmd/cterm/link.go`.
- **Механизм:** url.Parse допускал opaque/обратные слеши/UNC; диалог показывал только scheme://host/path.
- **Исправление:** Отклонение Opaque, \, //; полный очищенный URL в диалоге; повторная проверка в openLink.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0072.aud2-11.md` (регресс `Test_Audit2_LinkOpaqueBackslash`).
#### AUD-2-12. Неограниченные os.ReadFile и пропущенные IsRegular в cmd/cterm/genconf/yconf/state/config/themes

- **Критичность:** Medium.
- **CWE:** CWE-400, CWE-770.
- **Код:** `fileio.go, cmd/cterm/oskstate.go, cmd/cterm/fontsource.go, config.go, themes.go, state.go, pkg/genconf/file.go, pkg/yconf/pathsafe.go`.
- **Механизм:** прямые os.ReadFile без проверки обычного файла и предела размера читали FIFO/устройства и большие файлы.
- **Исправление:** Общий помощник ReadRegularLimited (O_NOFOLLOW/O_NONBLOCK, IsRegular, LimitReader) и его применение.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0073.aud2-12.md` (регресс `Test_Audit2_ReadRegularLimited`).
#### AUD-2-13. pkg/yconf/lock_unix.go: .lock без O_NONBLOCK и IsRegular

- **Критичность:** Medium.
- **CWE:** CWE-362, CWE-400.
- **Код:** `pkg/yconf/lock_unix.go`.
- **Механизм:** открытие FIFO .lock блокировалось до Flock.
- **Исправление:** O_NONBLOCK и проверка f.Stat().Mode().IsRegular() до Flock.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0074.aud2-13.md` (регресс `Test_Audit2_LockFIFO`).
#### AUD-2-14. pkg/fynelog: формульная инъекция CSV и неэкранированные C1/Bidi/Cf

- **Критичность:** Medium.
- **CWE:** CWE-1236, CWE-117, CWE-150.
- **Код:** `pkg/fynelog/entry.go, pkg/fynelog/export.go, pkg/fynelog/journal.go`.
- **Механизм:** exportCSV/JSON/ournal выводили сырые поля; escapeLogString пропускал Cf/теги.
- **Исправление:** Расширенный escapeLogString (Cf/Cf/Bidi/теги), csvCell с формульным префиксом ', очистка JSON/GUI.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0075.aud2-14.md` (регресс `Test_Audit2_ExportEscapesCSVAndJSON`).
#### AUD-2-15. mtk_bridge7.py и mtkrun.sh: откат к /tmp, непроверенный mktemp -d

- **Критичность:** Medium.
- **CWE:** CWE-377, CWE-59.
- **Код:** `aurora/scripts/mtk_bridge7.py, aurora/scripts/mtkrun.sh`.
- **Механизм:** mtk_bridge7.py по умолчанию брал /tmp и открывал bridge.log без O_NOFOLLOW; mtkrun без set -e/проверки.
- **Исправление:** Обязательный приватный CTERM_MTK_TMPDIR (0700, owner, без симлинков), O_NOFOLLOW 0600, set -eu и проверка mktemp.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0076.aud2-15.md` (регресс `Test_Audit_ScriptsHardening`).
#### AUD-2-16. RPM: Sandboxing=Disabled в cterm-debian.desktop; остаточный remount,exec /home

- **Критичность:** Medium.
- **CWE:** CWE-250, CWE-732.
- **Код:** `aurora/rpm/build-rpm.sh, aurora/rpm/cterm.spec, aurora/env.sh, aurora/build.sh, aurora/run.sh, aurora/rpm/aurora-rpm.sh`.
- **Механизм:** ярлык с отключённой песочницей входил в основной RPM; скрипты снимали noexec с /home.
- **Исправление:** cterm-debian.desktop исключён из основного RPM; remount,exec удалён из env/build/run/aurora-rpm.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0077.aud2-16.md` (регресс `Test_Audit_AuroraContract`).
#### AUD-2-17. GLFW-патчи: повреждённые hunk-счётчики и тихий пропуск фикса touchFocus

- **Критичность:** Medium.
- **CWE:** CWE-416, CWE-693.
- **Код:** `aurora/patches/glfw-aurora.patch, aurora/patches/patch_glfw34.py, aurora/patches/patch_glfw_touch.py`.
- **Механизм:** два hunk имели неверные счётчики; патчеры применяли touch-фикс только внутри ветки createWlShellObjects.
- **Исправление:** Счётчики hunk пересчитаны, патчеры независимо применяют touch-фикс; проверка hunk-счётчиков тестом.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0078.aud2-17.md` (регресс `Test_Audit_GlfwPatchHunks`).
#### AUD-2-18. debian-chroot: обход по симлинкам от root

- **Критичность:** Medium.
- **CWE:** CWE-59.
- **Код:** `aurora/scripts/debian-chroot`.
- **Механизм:** проверки [ -d ]/stat не отвергали симлинки на rootfs и целевые компоненты; mount/ln/cp следовали ссылкам.
- **Исправление:** check_under_R проверяет отсутствие симлинков в цепочке и префикс readlink -f перед mount/ln/cp.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0079.aud2-18.md` (регресс `Test_Audit_ScriptsHardening`).
#### AUD-2-19. CI: golangci-lint v1.62.2 несовместим с go 1.27, ошибки сканеров подавлялись

- **Критичность:** Medium.
- **CWE:** CWE-1395, CWE-755.
- **Код:** `.github/workflows/ci.yml, scripts/sast-gate.sh`.
- **Механизм:** устаревший golangci-lint и подавление кодов возврата превращали сбой в 0 находок.
- **Исправление:** golangci-lint v2, фиксированные версии с SHA-256, проверка кодов возврата и fail-closed при SAST_REQUIRE=1.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0080.aud2-19.md` (регресс `Test_Audit_SastGateFailClosed`).
#### AUD-2-20. sast-gate.sh: SAST_REQUIRE не проверял golangci-lint, скрывал ошибки, eval SAST_CMD

- **Критичность:** Medium.
- **CWE:** CWE-755, CWE-95.
- **Код:** `scripts/sast-gate.sh`.
- **Механизм:** проверка требование было только для gitleaks; вывод/коды глушились; использовался eval.
- **Исправление:** set -euo pipefail, fail-closed для обоих сканеров, анализ кодов возврата, удалён eval.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0081.aud2-20.md` (регресс `Test_Audit_SastGateFailClosed`).
#### AUD-2-21. install-desktop-icon.sh: потеря --remove при повторном запуске

- **Критичность:** Medium.
- **CWE:** CWE-840.
- **Код:** `scripts/install-desktop-icon.sh`.
- **Механизм:** shift удалял --remove до re-exec su/runuser; дочерний процесс ставил ярлык вместо удаления.
- **Исправление:** Сохранение --remove при повторном запуске (runuser и su-ветка).
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0082.aud2-21.md` (регресс `Test_Audit_InstallDesktopIconBehavior`).
#### AUD-2-22. install-desktop-icon.sh: xdg-user-dir от root, grep по симлинку, нет trap, chown после mv

- **Критичность:** Medium.
- **CWE:** CWE-59, CWE-362, CWE-269.
- **Код:** `scripts/install-desktop-icon.sh`.
- **Механизм:** xdg-user-dir и чтение цели выполнялись до сброса прав; временный файл не чистился trap; chown после rename.
- **Исправление:** xdg-user-dir после сброса прав, отказ на симлинк, trap очистки tmp, работа от владельца без файлового chown.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0083.aud2-22.md` (регресс `Test_Audit_InstallDesktopIconBehavior`).
#### AUD-2-23. cterm-prepare.sh: инъекция в trap, нет очистки idx, https не задан, хрупкий JSON, rm /usr/local/go раньше распаковки

- **Критичность:** Medium.
- **CWE:** CWE-78, CWE-494, CWE-755.
- **Код:** `scripts/cterm-prepare.sh`.
- **Механизм:** trap с двойными кавычками раскрывал tmpdir; curl без --proto/https; sed/tr вместо JSON; старый Go удалялся до успеха.
- **Исправление:** Одинарные кавычки в trap, tmpdir для idx, --proto '=https' --tlsv1.2, python3-разбор JSON, замена /usr/local/go после распаковки.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0084.aud2-23.md` (регресс `Test_Prepare_DryRun`).
#### AUD-2-24. boot-mode: прошивка boot/recovery без проверки целостности, md5, usloviya lin

- **Критичность:** Medium.
- **CWE:** CWE-494, CWE-327, CWE-59.
- **Код:** `aurora/scripts/boot-mode`.
- **Механизм:** write_part следовал симлинкам, не проверял SHA-256/подпись, маскировал код dd конвейером, считал MD5, secure писал imaoff в recovery.
- **Исправление:** Права 0700 root на /boot-modes, проверка симлинков, SHA-256 sidecar, без конвейера dd, secure пишет IMAON в boot и recovery.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0085.aud2-24.md` (регресс `Test_Audit_ScriptsHardening`).
#### AUD-2-25. build-rpm.sh/Makefile: инъекция RPM-макросов через --define ver, незакавыченные переменные, trap без INT/TERM

- **Критичность:** Medium.
- **CWE:** CWE-94, CWE-78, CWE-459.
- **Код:** `aurora/rpm/build-rpm.sh, aurora/rpm/cterm.spec, Makefile`.
- **Механизм:** VER очищался только tr; попадал в rpmbuild --define и Makefile без строгой проверки/кавычек; trap только EXIT; /tmp жёсткий.
- **Исправление:** Строгий шаблон VER, закавычивание аргументов Makefile, mktemp в TMPDIR, trap EXIT INT TERM, убран устаревший комментарий spec.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0086.aud2-25.md` (регресс `Test_Audit_AuroraContract`).
#### AUD-2-26. vt.Find: квадратичная регрессия O(L^2) в обратном поиске

- **Критичность:** Low.
- **CWE:** CWE-407.
- **Код:** `pkg/vt/find.go`.
- **Механизм:** flatStart пересчитывал строку от нуля для каждого символа.
- **Исправление:** foldWithCells возвращает массив смещений flatStart; обратный поиск использует его.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0087.aud2-26.md` (регресс `Test_Audit_FindUnicodeExpand`).
#### AUD-2-27. vt: превышение maxExtraBytes и устаревшие extra/links при редактировании

- **Критичность:** Low.
- **CWE:** CWE-682, CWE-451.
- **Код:** `pkg/vt/screen.go`.
- **Механизм:** проверка len(extra)<max до добавления руны пропускала +3 байта; операции shift/erase не чистили карты.
- **Исправление:** Проверка len+utf8.RuneLen<=max; очистка/сдвиг extra/links во всех операциях.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0088.aud2-27.md` (регресс `Test_Audit2_ExtraBoundClear`).
#### AUD-2-28. vt/fyneterm: невидимые C1/Bidi/теги в extra, пропуск 061C/2066-2069 в zeroWidth, нет предупреждений геттеров

- **Критичность:** Low.
- **CWE:** CWE-150, CWE-451, CWE-176.
- **Код:** `pkg/vt/width.go, pkg/vt/screen.go, pkg/vt/terminal.go`.
- **Механизм:** символы нулевой ширины попадали в extra; таблица zeroWidth неполна; документация геттеров молчала.
- **Исправление:** invisibleExtra отбрасывает C1/Bidi/теги, zeroWidth дополнен 061C/2066-2069, предупреждения в doc геттеров.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0089.aud2-28.md` (регресс `Test_Audit2_ExtraBoundClear`).
#### AUD-2-29. parser: исполнение усечённых OSC при p.truncStr

- **Критичность:** Low.
- **CWE:** CWE-20, CWE-682.
- **Код:** `pkg/vt/parser.go`.
- **Механизм:** при переполнении maxStringLen executeOSC всё равно вызывался с обрезанным префиксом; parseOSCColor не проверял длину.
- **Исправление:** Пропуск executeOSC при truncStr, строгая проверка длин компонент parseOSCColor.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0090.aud2-29.md` (регресс `Test_Audit2_OSCTruncatedIgnored`).
#### AUD-2-30. LoadWallpaper: TOCTOU Lstat -> ReadFile и чтение без лимита

- **Критичность:** Low.
- **CWE:** CWE-367, CWE-770.
- **Код:** `pkg/fyneterm/image.go, pkg/fyneterm/fileopen_unix.go`.
- **Механизм:** повторное открытие по имени и отсутствие LimitReader позволяли подмену/большой файл.
- **Исправление:** openReadNoFollow + f.Stat IsRegular + io.LimitReader(maxImageBytes+1).
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0091.aud2-30.md` (регресс `Test_Audit2_LoadWallpaperSymlinkRejected`).
#### AUD-2-31. parseXWD: нет проверки bytesPerLine, переполнение int и выход за границу 24bpp

- **Критичность:** Low.
- **CWE:** CWE-190, CWE-125, CWE-789.
- **Код:** `pkg/fyneterm/wallpaper_linux.go`.
- **Механизм:** bytesPerLine не сверялся с width*bpp; смещения int; чтение p[3] в 24bpp.
- **Исправление:** Проверка maxImageDim/Pixels, bytesPerLine>=width*bpp, int64-смещения, корректное 3-байтовое чтение 24bpp.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0092.aud2-31.md` (регресс `Test_Audit2_ParseXWD24`).
#### AUD-2-32. fyneterm: гонка BellMode/BracketedPasteOff и потоки cb.Bell/Title

- **Критичность:** Low.
- **CWE:** CWE-362.
- **Код:** `pkg/fyneterm/widget.go, pkg/fyneterm/config.go`.
- **Механизм:** сеттеры меняли t.cfg под мьютексом, а чтение в bell/pasteRaw шло без него; callback без контракта потока.
- **Исправление:** Чтение под t.mu, копирование callback под замком, явный потоковый контракт в документации Config.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0093.aud2-32.md` (регресс `Test_Audit2_TitleHookSingle`).
#### AUD-2-33. atomicwrite: замена симлинков/спецфайлов вместо отказа

- **Критичность:** Low.
- **CWE:** CWE-59, CWE-363.
- **Код:** `pkg/atomicwrite/atomicwrite.go`.
- **Механизм:** preserveOwner возвращался молча, затем os.Rename заменял ссылку/спецфайл.
- **Исправление:** validateTarget до записи и перед rename отвергает симлинк/не-обычный файл и родительские симлинки под root.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0094.aud2-33.md` (регресс `Test_Audit2_RejectSymlinkAndNonRegular`).
#### AUD-2-34. showLinkConfirm: потеря user/query/fragment/Opaque и обход maxLinkLen

- **Критичность:** Low.
- **CWE:** CWE-451.
- **Код:** `cmd/cterm/link.go`.
- **Механизм:** строка пересобиралась из scheme://host+path, теряя части URL и лимит.
- **Исправление:** Диалог показывает полный очищенный и усечённый shortLink(link).
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0095.aud2-34.md` (регресс `Test_Audit2_LinkOpaqueBackslash`).
#### AUD-2-35. prof.go: утечка файла при ошибке StartCPUProfile

- **Критичность:** Low.
- **CWE:** CWE-775.
- **Код:** `cmd/cterm/prof.go`.
- **Механизм:** ранний return не закрывал f.
- **Исправление:** Закрытие f на ветке ошибки.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0096.aud2-35.md` (регресс `Test_BuildWindowsGUI`).
#### AUD-2-36. fonts.go: fc-match без -- и гонка Process.Kill

- **Критичность:** Low.
- **CWE:** CWE-88, CWE-476.
- **Код:** `fonts.go`.
- **Механизм:** family без разделителя опций; ручной таймер мог разыменовать nil Process.
- **Исправление:** Аргумент после --, exec.CommandContext с таймаутом.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0097.aud2-36.md` (регресс `Test_Fonts_*`).
#### AUD-2-37. themes/state: writeThemeFile без проверки симлинков, ResetState без checkStateParents

- **Критичность:** Low.
- **CWE:** CWE-59.
- **Код:** `themes.go, state.go`.
- **Механизм:** rename перезаписывал цель через симлинк; ResetState удалял без проверки родителей под root.
- **Исправление:** Проверка родительских симлинков и цели (симлинк/не-regular) перед rename; checkStateParents в ResetState.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0098.aud2-37.md` (регресс `Test_Audit2_ValidThemeName`).
#### AUD-2-38. lock_windows: нет проверки reparse-point и залипающая .held-блокировка

- **Критичность:** Low.
- **CWE:** CWE-59, CWE-400.
- **Код:** `pkg/yconf/lock_windows.go, pkg/yconf/reparse_windows.go, pkg/yconf/pathsafe.go`.
- **Механизм:** маркер .held оставался при аварии; родители/reparse не проверялись.
- **Исправление:** LockFileEx на файле блокировки, проверка reparse-point (isReparsePoint), без .held.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0099.aud2-38.md` (регресс `Test_Audit2_LockFIFO`).
#### AUD-2-39. run-cterm-hw.sh: откат к /tmp при пустых XDG_STATE_HOME/HOME

- **Критичность:** Low.
- **CWE:** CWE-377.
- **Код:** `aurora/scripts/run-cterm-hw.sh`.
- **Механизм:** STATE_DIR=${HOME:-/tmp}/.local/state давал предсказуемый путь.
- **Исправление:** Fallback /run/user/$(id -u)/state.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0100.aud2-39.md` (регресс `Test_Audit_XEventLayout`).
#### AUD-2-40. GLFW-патчи wl_touch: нет проверки NULL wl_seat_get_touch, touchId не сбрасывался, повторный вход/мультитач

- **Критичность:** Low.
- **CWE:** CWE-476, CWE-416.
- **Код:** `aurora/patches/glfw-aurora.patch, patch_glfw34.py, patch_glfw_touch.py`.
- **Механизм:** wl_seat_get_touch мог вернуть NULL; Up/Cancel не сбрасывали touchId; колбэк до сброса; второе касание перезаписывало первое.
- **Исправление:** Проверка NULL, игнор вторичного касания, сброс touchFocus/touchId до RELEASE, независимая доводка патчеров.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0101.aud2-40.md` (регресс `Test_Audit_GlfwPatchHunks`).
#### AUD-2-41. GLFW-патчи wl_shell: мёртвая ветка else и ошибка генераторов

- **Критичность:** Low.
- **CWE:** CWE-561.
- **Код:** `aurora/patches/glfw-aurora.patch, patch_glfw34.py, patch_glfw.py`.
- **Механизм:** регулярка guard повторно оборачивала вызов, создавая тройное if и висячий else if.
- **Исправление:** Исправлена ветка заголовка (внешний if/else if), патчеры применяют доводку независимо.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0102.aud2-41.md` (регресс `Test_Audit_GlfwPatchHunks`).
#### AUD-2-42. safe-go-scan.py: слепые зоны CI yml, SKIP_DIRS, D-014, echo-пропуск, ignore без срока

- **Критичность:** Low.
- **CWE:** CWE-693.
- **Код:** `scripts/safe-go-scan.py`.
- **Механизм:** не сканировались .github/workflows/*.yml; 'tests/pilot'/'templates' исключали нужное; D-014 узок; ignore без срока.
- **Исправление:** Включены CI yml без лишних SKIP_DIRS, расширен D-014 и многострочный разбор, ignore требует причину и until.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0103.aud2-42.md` (регресс `python3 scripts/safe-go-scan.py --self-test`).
#### AUD-2-43. ctermidx: обход каталога кэша в cmdRefs, неатомарная запись, неограниченные os.ReadFile

- **Критичность:** Low.
- **CWE:** CWE-22, CWE-59, CWE-400.
- **Код:** `tools/ctermidx/query.go, tools/ctermidx/index.go, tools/ctermidx/util.go`.
- **Механизм:** rel из кэша не проверялся на выход из root; запись без temp/rename/nofollow; чтение без лимита/IsRegular.
- **Исправление:** Проверка filepath.Rel, атомарная запись atomicwrite, readRegularLimited с O_NOFOLLOW и лимитом.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0104.aud2-43.md` (регресс `go test ./tools/ctermidx`).
#### AUD-2-44. scripts/harness: предсказуемые временные пути, утечки, удаление снимков сбоев

- **Критичность:** Low.
- **CWE:** CWE-377, CWE-459.
- **Код:** `harness/*.sh, stress-find.sh, pkg/fyneosk/screenshots/make.sh, scripts/trace.sh`.
- **Механизм:** множество скриптов не чистили tmp на INT/TERM; снимки ошибок клались в удаляемый tmp; не закавычен cmd.
- **Исправление:** mktemp/TMPDIR, trap EXIT INT TERM, артефакты сбоев вне удаляемого tmp, sh -c с закавыченным cmd.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0105.aud2-44.md` (регресс `bash -n, make harness-list`).
#### AUD-2-45. sast-gate.sh: усечение находок head -20 и неанкорированные исключения

- **Критичность:** Low.
- **CWE:** CWE-693.
- **Код:** `scripts/sast-gate.sh`.
- **Механизм:** head обрезал подсчёт находок; awk искал исключения неанкорированной regex.
- **Исправление:** подсчёт без усечения, анкорированное сопоставление исключений.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0106.aud2-45.md` (регресс `Test_Audit_SastGateFailClosed`).
#### AUD-2-46. сборочные скрипты/Makefile: незакавыченные переменные, предсказуемые temp, нет trap/set -e

- **Критичность:** Low.
- **CWE:** CWE-78, CWE-377.
- **Код:** `scripts/check-docs.sh, scripts/build-cterm.sh, scripts/patch-fyne.sh, scripts/check-external.sh, scripts/build-manual.sh, aurora/scripts/build_fyne_ws.sh, aurora/scripts/fix_ws.sh, Makefile`.
- **Механизм:** незакавыченный cat в check-docs, build-cterm.mod в корне, rm без проверки, set +e без кавычек, sed без экранирования.
- **Исправление:** xargs -d, mktemp, --trap, set -euo pipefail и строгое кавычивание; экранирование sed в Makefile.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0107.aud2-46.md` (регресс `bash -n, make check`).
#### AUD-2-47. root_audit_ext1_test.go: поверхностные строковые проверки

- **Критичность:** Low.
- **CWE:** CWE-693.
- **Код:** `root_audit_ext1_test.go`.
- **Механизм:** тесты искали подстроки и оставались зелёными при реальных регрессах.
- **Исправление:** Поведенческие тесты: install-desktop-icon, fail-closed sast-gate, валидация hunk-заголовков GLFW, контракт Aurora.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0108.aud2-47.md` (регресс `Test_Audit_AuroraContract`).
#### AUD-2-48. proc comm/cwd без очистки в подписях вкладок/плиток/окна

- **Критичность:** Low.
- **CWE:** CWE-451, CWE-117.
- **Код:** `pkg/tabtitle/tabtitle.go, pkg/fyneterm/tabs.go, pkg/fyneterm/tiles.go, pkg/fyneterm/mode.go, cmd/cterm/title.go`.
- **Механизм:** info.Name/info.Dir/PaneItem.Title/composeTitle попадали в UI без trimTitle/cleanDisplay и Cf.
- **Исправление:** Очистка info.Name/Dir, PaneItem.Title, tabtitle.Resolve и composeTitle через trimTitle/CleanText.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0109.aud2-48.md` (регресс `Test_Audit2_TrimTitleCfTags`).
#### AUD-2-49. Неэкранированные ошибки/предупреждения в os.Stderr

- **Критичность:** Low.
- **CWE:** CWE-117, CWE-150.
- **Код:** `cmd/cterm/main.go, reset.go, textsafe.go, setup.go`.
- **Механизм:** текст ошибок YAML/имён файлов писался в stderr без очистки управляющих/CSV/Bidi.
- **Исправление:** CleanText применяется к сообщениям об ошибках/предупреждениях перед os.Stderr.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0110.aud2-49.md` (регресс `Test_Audit2_CleanText`).
#### AUD-2-50. primary_x11: утечка Display* при отказе xCreateSimpleWindow

- **Критичность:** Low.
- **CWE:** CWE-401.
- **Код:** `pkg/fyneterm/primary_x11_linux.go`.
- **Механизм:** при нулевом окне соединение не закрывалось.
- **Исправление:** xCloseDisplay и обнуление dpy при отказе создания окна.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0111.aud2-50.md` (регресс `Test_Audit2_PendingCoalesced`).
#### AUD-2-51. fyneterm: утечка замыканий cb.Title при tabs<->tiles и лишний updateBar

- **Критичность:** Low.
- **CWE:** CWE-401, CWE-400.
- **Код:** `pkg/fyneterm/widget.go, pkg/fyneterm/tabs.go, pkg/fyneterm/tiles.go, pkg/fyneterm/mode.go`.
- **Механизм:** каждый attach оборачивал cb.Title, старые замыкания держали виджеты; setTitle обновлял панель для отсоединённых.
- **Исправление:** Единый titleHook на Terminal, сброс в DetachAll, проверка принадлежности item в Tabs.setTitle.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0112.aud2-51.md` (регресс `Test_Audit2_TitleHookSingle`).
#### AUD-2-52. resolveTheme: обход каталога тем через поле name

- **Критичность:** Low.
- **CWE:** CWE-22.
- **Код:** `config.go, themes.go, cmd/cterm/settings.go`.
- **Механизм:** resolveTheme/LoadTheme/importThemeFrom допускали /,\ ,.,.. в имени.
- **Исправление:** Общий validThemeName (ValidThemeName) в resolveTheme/SaveTheme/importThemeFrom.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0113.aud2-52.md` (регресс `Test_Audit2_ValidThemeName`).
#### AUD-2-53. Неполная фильтрация unicode.Cf, нулевых и теговых символов в cleanDisplay/trimTitle/escapeLogString

- **Критичность:** Low.
- **CWE:** CWE-451, CWE-1007.
- **Код:** `cmd/cterm/link.go, pkg/fyneterm/tabs.go, pkg/fynelog/entry.go, textsafe.go`.
- **Механизм:** явные диапазоны пропускали Cf (200B..200D, 2060..2065, FEFF, 00AD) и теги.
- **Исправление:** Использование unicode.IsControl/Is(Cf)/2028/2029/тегов во всех трёх функциях.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0114.aud2-53.md` (регресс `Test_Audit2_ExportEscapesCSVAndJSON`).
#### AUD-2-54. reset.go: отсутствие проверки родительских симлинков под root

- **Критичность:** Low.
- **CWE:** CWE-59.
- **Код:** `reset.go, fileio.go`.
- **Механизм:** Reset удалял файлы напрямую без проверки родительской цепочки.
- **Исправление:** Проверка checkParentsNoSymlink перед os.Remove под root.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0115.aud2-54.md` (регресс `Test_Audit2_ParentSymlinkNoAbs`).
#### AUD-2-55. go.mod: устаревшая косвенная golang.org/x/net v0.35.0

- **Критичность:** Low.
- **CWE:** CWE-1395.
- **Код:** `go.mod, go.sum`.
- **Механизм:** версия предшествовала исправлениям CVE-2025-22870/CVE-2025-22872.
- **Исправление:** Обновление golang.org/x/net до v0.65.0 (и согласованных x/sys/x/text).
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0116.aud2-55.md` (регресс `go test ./..., govulncheck`).
#### AUD-2-56. runmesa.sh: распаковка без SHA-256, слепой rm -rf и широкий pkill -f

- **Критичность:** Low.
- **CWE:** CWE-494, CWE-732, CWE-59.
- **Код:** `aurora/scripts/runmesa.sh`.
- **Механизм:** set +e, удаление $OPT/mesa, tar в LD_LIBRARY_PATH без проверки, pkill по подстроке.
- **Исправление:** set -eu, обязательный SHA-256 sidecar, распаковка в mktemp и атомарная замена, PID-файл вместо pkill.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0117.aud2-56.md` (регресс `bash -n aurora/scripts/runmesa.sh`).
#### AUD-2-57. install-desktop-icon.sh: незакавыченный Exec=, su -c, неинициализированный $1

- **Критичность:** Low.
- **CWE:** CWE-20, CWE-88, CWE-78.
- **Код:** `scripts/install-desktop-icon.sh, deploy/cterm-linux.desktop, Makefile`.
- **Механизм:** Exec=@BINDIR@/cterm без кавычек, sed без экранирования, su -c с интерполяцией, $1 без :-.
- **Исправление:** Exec="@BINDIR@/cterm", экранирование sed, фиксированная su-команда с env, ${1:-}.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0118.aud2-57.md` (регресс `Test_Audit_InstallDesktopIconBehavior`).
#### AUD-2-58. cterm-launcher.sh: LD_LIBRARY_PATH из AURORA_SYS_HOME, сырые args в журнал, права/симлинки

- **Критичность:** Low.
- **CWE:** CWE-426, CWE-532.
- **Код:** `aurora/rpm/cterm-launcher.sh`.
- **Механизм:** путь библиотек не проверялся по владельцу/правам; args=$* писал пароли/управляющие; umask/симлинки.
- **Исправление:** umask 077, проверка owner/прав и отсутствия симлинков, журнал без args, ограничение размера и очистка управляющих.
- **Предварительная первопричина:** собственный код/наша модификация патча (см. карточку).
- **Upstream-ответ:** НЕ ПРИМЕНИМО — код не заимствован (кроме GLFW-патчей: наша модификация; внешний модуль x/net — обновление).
- **Закрыто:** `doc/ai/bugs/0119.aud2-58.md` (регресс `aurora/rpm/cterm-launcher_test.sh`).


## 6. Исключённые гипотезы и сверка с реестром

Исключённые аудитором гипотезы (паника data[0] при пустом text, O(N^2)
recalcAllLocked как безопасность, буквальная инъекция через sed, CVE
gitleaks при текущих флагах, права log.file-mode, функциональные ошибки
Find, duration NaN, format=8 TARGETS, избыточный || в PasteRisks, утечка
второго tmp tabs-window, баг 0061) сверены: подтверждены как не-уязвимости
либо функциональные дефекты. Регрессии Audit-1 (glfw-aurora.patch,
потеря --remove, O(L^2) Find, снимки сбоев в удаляемом tmp) устранены.

## 7. Приоритетный план и текущее состояние

Волна 1 (High): SSH/RPM, su -c/сброс прав, CI/сканеры — исправлено.
Волна 2 (Medium): вставка/OSC 8/X11/PTY/yconf/state/Aurora/GLFW-патчи —
исправлено. Волна 3 (Low): O(L^2), extra/links/zeroWidth/OSC, XWD,
atomicwrite/themes/reset, fynelog, ctermidx, harness, скрипты, x/net —
исправлено. Остаток: стендовая проверка на реальном ARMv7/Aurora.

## 8. Журнал

2026-12-21 | сессия 1 | анализ Audit-2, 58 находок перенесены, исправления и тесты | коммит сессии Audit-2.
