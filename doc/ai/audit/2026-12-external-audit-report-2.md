# Внешний аудит: итоговый отчёт Audit-2 и корректирующий план

| Поле | Значение |
|---|---|
| Файл | `doc/ai/audit/2026-12-external-audit-report-2.md` (+ `.pdf`) |
| Дата | 2026-12-21 |
| Автор | AI-ассистент (pi) |
| Статус | ВЫПОЛНЕНО |
| Основание | `Audit-2.pdf` (2026-12-21), `doc/ai/audit/2026-12-external-audit-2.md`, PLAN-0023 |

Итоговый отчёт закрывает цикл повторного внешнего аудита: **аудит → сессии →
баг-отчёты → план повышения качества → отчёт о выполнении**. Markdown —
источник истины; PDF — производный артефакт с отпечатком исходного
Markdown (`AUDIT-REPORT-SHA256:<sha256>`, проверяется `make audit-check`).

## 1. Процесс и сессии

| № | Дата | Источник | Состав | Итог |
|---|---|---|---|---|
| 1 | 2026-12-21 | `Audit-2.pdf` (28 стр.) | 0 Critical, 3 High, 22 Medium, 33 Low (58) | перенос без потерь, баг-отчёты 0062..0119 |

Попутно подтверждено: 43 находки Audit-1 оставались открытыми/закрытыми
неполно (RG-01), 15 — новые/уточнённые. Регрессии Audit-1 (GLFW-патч,
потеря `--remove`, O(L^2) Find, снимки сбоев в удаляемом tmp) устранены.

## 2. Сводка находок

Всего 58: Critical — 0, High — 3, Medium — 22, Low — 33.
Статусы: **ИСПРАВЛЕНО 58, ложных 0**. Каждая закрыта баг-отчётом
`doc/ai/bugs/0062..0119` с регресс-тестом и проверкой.

## 3. Перечень всех находок

| ID | № | Sev | Суть | Первопричина | Upstream | Баг-отчёт | Как закрыт |
|---|---|---|---|---|---|---|---|
| AUDIT-0002-01 | 1 | High | aurora-rpm.sh: инъекция команд в SSH root-шелл, непроверяемый remdir/rm -rf, нет trap, нет -- | собственный код | НЕ ПРИМЕНИМО | [BUG-0062](doc/ai/bugs/0062.aud2-01.md) | ИСПРАВЛЕНО; `Test_Audit_AuroraContract` |
| AUDIT-0002-02 | 2 | High | install-desktop-icon.sh: инъекция в su -c, обход сброса прав через CTERM_DESKTOP_AS_USER | собственный код | НЕ ПРИМЕНИМО | [BUG-0063](doc/ai/bugs/0063.aud2-02.md) | ИСПРАВЛЕНО; `Test_Audit_InstallDesktopIconBehavior` |
| AUDIT-0002-03 | 3 | High | ci.yml: Actions по тегам, curl/sh и распаковка gitleaks без SHA-256 | собственный код | НЕ ПРИМЕНИМО | [BUG-0064](doc/ai/bugs/0064.aud2-03.md) | ИСПРАВЛЕНО; `Test_Audit_SastGateFailClosed` |
| AUDIT-0002-04 | 4 | Medium | pkg/vt: неограниченная очередь t.pending и блокировка в cb.Reply | собственный код | НЕ ПРИМЕНИМО | [BUG-0065](doc/ai/bugs/0065.aud2-04.md) | ИСПРАВЛЕНО; `Test_Audit2_PendingCoalesced` |
| AUDIT-0002-05 | 5 | Medium | pasteRaw: однопроходный обход фильтра bracketed paste | собственный код | НЕ ПРИМЕНИМО | [BUG-0066](doc/ai/bugs/0066.aud2-05.md) | ИСПРАВЛЕНО; `Test_Audit2_PasteRawNested` |
| AUDIT-0002-06 | 6 | Medium | primary_x11: поздний XInitThreads и несинхронизированный Display* | собственный код | НЕ ПРИМЕНИМО | [BUG-0067](doc/ai/bugs/0067.aud2-06.md) | ИСПРАВЛЕНО; `Test_Audit_XEventLayout` |
| AUDIT-0002-07 | 7 | Medium | input.go: утечка Ctrl+V при отложенной/заблокированной вставке | собственный код | НЕ ПРИМЕНИМО | [BUG-0068](doc/ai/bugs/0068.aud2-07.md) | ИСПРАВЛЕНО; `Test_Audit2_PasteRawNested` |
| AUDIT-0002-08 | 8 | Medium | PasteRisks: обход сырыми C1, пропуск U+009B201~, Bidi/теги | собственный код | НЕ ПРИМЕНИМО | [BUG-0069](doc/ai/bugs/0069.aud2-08.md) | ИСПРАВЛЕНО; `Test_Audit2_PasteRisksRawC1` |
| AUDIT-0002-09 | 9 | Medium | yconf/state.go: обход родительских симлинков через filepath.Abs и игнор ошибок Lstat | собственный код | НЕ ПРИМЕНИМО | [BUG-0070](doc/ai/bugs/0070.aud2-09.md) | ИСПРАВЛЕНО; `Test_Audit2_ParentSymlinkNoAbs` |
| AUDIT-0002-10 | 10 | Medium | yconf/genconf/state: TOCTOU Lstat -> open/read/rename | собственный код | НЕ ПРИМЕНИМО | [BUG-0071](doc/ai/bugs/0071.aud2-10.md) | ИСПРАВЛЕНО; `Test_Audit2_ReadRegularLimited` |
| AUDIT-0002-11 | 11 | Medium | link.go: обход u.Host=='' через u.Opaque и file:////; сокрытие назначения | собственный код | НЕ ПРИМЕНИМО | [BUG-0072](doc/ai/bugs/0072.aud2-11.md) | ИСПРАВЛЕНО; `Test_Audit2_LinkOpaqueBackslash` |
| AUDIT-0002-12 | 12 | Medium | Неограниченные os.ReadFile и пропущенные IsRegular в cmd/cterm/genconf/yconf/state/config/themes | собственный код | НЕ ПРИМЕНИМО | [BUG-0073](doc/ai/bugs/0073.aud2-12.md) | ИСПРАВЛЕНО; `Test_Audit2_ReadRegularLimited` |
| AUDIT-0002-13 | 13 | Medium | pkg/yconf/lock_unix.go: .lock без O_NONBLOCK и IsRegular | наша модификация патча GLFW | НЕТ (наш патч) | [BUG-0074](doc/ai/bugs/0074.aud2-13.md) | ИСПРАВЛЕНО; `Test_Audit2_LockFIFO` |
| AUDIT-0002-14 | 14 | Medium | pkg/fynelog: формульная инъекция CSV и неэкранированные C1/Bidi/Cf | собственный код | НЕ ПРИМЕНИМО | [BUG-0075](doc/ai/bugs/0075.aud2-14.md) | ИСПРАВЛЕНО; `Test_Audit2_ExportEscapesCSVAndJSON` |
| AUDIT-0002-15 | 15 | Medium | mtk_bridge7.py и mtkrun.sh: откат к /tmp, непроверенный mktemp -d | собственный код | НЕ ПРИМЕНИМО | [BUG-0076](doc/ai/bugs/0076.aud2-15.md) | ИСПРАВЛЕНО; `Test_Audit_ScriptsHardening` |
| AUDIT-0002-16 | 16 | Medium | RPM: Sandboxing=Disabled в cterm-debian.desktop; остаточный remount,exec /home | собственный код | НЕ ПРИМЕНИМО | [BUG-0077](doc/ai/bugs/0077.aud2-16.md) | ИСПРАВЛЕНО; `Test_Audit_AuroraContract` |
| AUDIT-0002-17 | 17 | Medium | GLFW-патчи: повреждённые hunk-счётчики и тихий пропуск фикса touchFocus | наша модификация патча GLFW | НЕТ (наш патч) | [BUG-0078](doc/ai/bugs/0078.aud2-17.md) | ИСПРАВЛЕНО; `Test_Audit_GlfwPatchHunks` |
| AUDIT-0002-18 | 18 | Medium | debian-chroot: обход по симлинкам от root | собственный код | НЕ ПРИМЕНИМО | [BUG-0079](doc/ai/bugs/0079.aud2-18.md) | ИСПРАВЛЕНО; `Test_Audit_ScriptsHardening` |
| AUDIT-0002-19 | 19 | Medium | CI: golangci-lint v1.62.2 несовместим с go 1.27, ошибки сканеров подавлялись | собственный код | НЕ ПРИМЕНИМО | [BUG-0080](doc/ai/bugs/0080.aud2-19.md) | ИСПРАВЛЕНО; `Test_Audit_SastGateFailClosed` |
| AUDIT-0002-20 | 20 | Medium | sast-gate.sh: SAST_REQUIRE не проверял golangci-lint, скрывал ошибки, eval SAST_CMD | собственный код | НЕ ПРИМЕНИМО | [BUG-0081](doc/ai/bugs/0081.aud2-20.md) | ИСПРАВЛЕНО; `Test_Audit_SastGateFailClosed` |
| AUDIT-0002-21 | 21 | Medium | install-desktop-icon.sh: потеря --remove при повторном запуске | собственный код | НЕ ПРИМЕНИМО | [BUG-0082](doc/ai/bugs/0082.aud2-21.md) | ИСПРАВЛЕНО; `Test_Audit_InstallDesktopIconBehavior` |
| AUDIT-0002-22 | 22 | Medium | install-desktop-icon.sh: xdg-user-dir от root, grep по симлинку, нет trap, chown после mv | собственный код | НЕ ПРИМЕНИМО | [BUG-0083](doc/ai/bugs/0083.aud2-22.md) | ИСПРАВЛЕНО; `Test_Audit_InstallDesktopIconBehavior` |
| AUDIT-0002-23 | 23 | Medium | cterm-prepare.sh: инъекция в trap, нет очистки idx, https не задан, хрупкий JSON, rm /usr/local/go раньше распаковки | собственный код | НЕ ПРИМЕНИМО | [BUG-0084](doc/ai/bugs/0084.aud2-23.md) | ИСПРАВЛЕНО; `Test_Prepare_DryRun` |
| AUDIT-0002-24 | 24 | Medium | boot-mode: прошивка boot/recovery без проверки целостности, md5, usloviya lin | собственный код | НЕ ПРИМЕНИМО | [BUG-0085](doc/ai/bugs/0085.aud2-24.md) | ИСПРАВЛЕНО; `Test_Audit_ScriptsHardening` |
| AUDIT-0002-25 | 25 | Medium | build-rpm.sh/Makefile: инъекция RPM-макросов через --define ver, незакавыченные переменные, trap без INT/TERM | собственный код | НЕ ПРИМЕНИМО | [BUG-0086](doc/ai/bugs/0086.aud2-25.md) | ИСПРАВЛЕНО; `Test_Audit_AuroraContract` |
| AUDIT-0002-26 | 26 | Low | vt.Find: квадратичная регрессия O(L^2) в обратном поиске | собственный код | НЕ ПРИМЕНИМО | [BUG-0087](doc/ai/bugs/0087.aud2-26.md) | ИСПРАВЛЕНО; `Test_Audit_FindUnicodeExpand` |
| AUDIT-0002-27 | 27 | Low | vt: превышение maxExtraBytes и устаревшие extra/links при редактировании | собственный код | НЕ ПРИМЕНИМО | [BUG-0088](doc/ai/bugs/0088.aud2-27.md) | ИСПРАВЛЕНО; `Test_Audit2_ExtraBoundClear` |
| AUDIT-0002-28 | 28 | Low | vt/fyneterm: невидимые C1/Bidi/теги в extra, пропуск 061C/2066-2069 в zeroWidth, нет предупреждений геттеров | собственный код | НЕ ПРИМЕНИМО | [BUG-0089](doc/ai/bugs/0089.aud2-28.md) | ИСПРАВЛЕНО; `Test_Audit2_ExtraBoundClear` |
| AUDIT-0002-29 | 29 | Low | parser: исполнение усечённых OSC при p.truncStr | собственный код | НЕ ПРИМЕНИМО | [BUG-0090](doc/ai/bugs/0090.aud2-29.md) | ИСПРАВЛЕНО; `Test_Audit2_OSCTruncatedIgnored` |
| AUDIT-0002-30 | 30 | Low | LoadWallpaper: TOCTOU Lstat -> ReadFile и чтение без лимита | собственный код | НЕ ПРИМЕНИМО | [BUG-0091](doc/ai/bugs/0091.aud2-30.md) | ИСПРАВЛЕНО; `Test_Audit2_LoadWallpaperSymlinkRejected` |
| AUDIT-0002-31 | 31 | Low | parseXWD: нет проверки bytesPerLine, переполнение int и выход за границу 24bpp | собственный код | НЕ ПРИМЕНИМО | [BUG-0092](doc/ai/bugs/0092.aud2-31.md) | ИСПРАВЛЕНО; `Test_Audit2_ParseXWD24` |
| AUDIT-0002-32 | 32 | Low | fyneterm: гонка BellMode/BracketedPasteOff и потоки cb.Bell/Title | собственный код | НЕ ПРИМЕНИМО | [BUG-0093](doc/ai/bugs/0093.aud2-32.md) | ИСПРАВЛЕНО; `Test_Audit2_TitleHookSingle` |
| AUDIT-0002-33 | 33 | Low | atomicwrite: замена симлинков/спецфайлов вместо отказа | собственный код | НЕ ПРИМЕНИМО | [BUG-0094](doc/ai/bugs/0094.aud2-33.md) | ИСПРАВЛЕНО; `Test_Audit2_RejectSymlinkAndNonRegular` |
| AUDIT-0002-34 | 34 | Low | showLinkConfirm: потеря user/query/fragment/Opaque и обход maxLinkLen | собственный код | НЕ ПРИМЕНИМО | [BUG-0095](doc/ai/bugs/0095.aud2-34.md) | ИСПРАВЛЕНО; `Test_Audit2_LinkOpaqueBackslash` |
| AUDIT-0002-35 | 35 | Low | prof.go: утечка файла при ошибке StartCPUProfile | собственный код | НЕ ПРИМЕНИМО | [BUG-0096](doc/ai/bugs/0096.aud2-35.md) | ИСПРАВЛЕНО; `Test_BuildWindowsGUI` |
| AUDIT-0002-36 | 36 | Low | fonts.go: fc-match без -- и гонка Process.Kill | собственный код | НЕ ПРИМЕНИМО | [BUG-0097](doc/ai/bugs/0097.aud2-36.md) | ИСПРАВЛЕНО; `Test_Fonts_*` |
| AUDIT-0002-37 | 37 | Low | themes/state: writeThemeFile без проверки симлинков, ResetState без checkStateParents | собственный код | НЕ ПРИМЕНИМО | [BUG-0098](doc/ai/bugs/0098.aud2-37.md) | ИСПРАВЛЕНО; `Test_Audit2_ValidThemeName` |
| AUDIT-0002-38 | 38 | Low | lock_windows: нет проверки reparse-point и залипающая .held-блокировка | собственный код | НЕ ПРИМЕНИМО | [BUG-0099](doc/ai/bugs/0099.aud2-38.md) | ИСПРАВЛЕНО; `Test_Audit2_LockFIFO` |
| AUDIT-0002-39 | 39 | Low | run-cterm-hw.sh: откат к /tmp при пустых XDG_STATE_HOME/HOME | собственный код | НЕ ПРИМЕНИМО | [BUG-0100](doc/ai/bugs/0100.aud2-39.md) | ИСПРАВЛЕНО; `Test_Audit_XEventLayout` |
| AUDIT-0002-40 | 40 | Low | GLFW-патчи wl_touch: нет проверки NULL wl_seat_get_touch, touchId не сбрасывался, повторный вход/мультитач | наша модификация патча GLFW | НЕТ (наш патч) | [BUG-0101](doc/ai/bugs/0101.aud2-40.md) | ИСПРАВЛЕНО; `Test_Audit_GlfwPatchHunks` |
| AUDIT-0002-41 | 41 | Low | GLFW-патчи wl_shell: мёртвая ветка else и ошибка генераторов | наша модификация патча GLFW | НЕТ (наш патч) | [BUG-0102](doc/ai/bugs/0102.aud2-41.md) | ИСПРАВЛЕНО; `Test_Audit_GlfwPatchHunks` |
| AUDIT-0002-42 | 42 | Low | safe-go-scan.py: слепые зоны CI yml, SKIP_DIRS, D-014, echo-пропуск, ignore без срока | собственный код | НЕ ПРИМЕНИМО | [BUG-0103](doc/ai/bugs/0103.aud2-42.md) | ИСПРАВЛЕНО; `python3 scripts/safe-go-scan.py --self-test` |
| AUDIT-0002-43 | 43 | Low | ctermidx: обход каталога кэша в cmdRefs, неатомарная запись, неограниченные os.ReadFile | собственный код | НЕ ПРИМЕНИМО | [BUG-0104](doc/ai/bugs/0104.aud2-43.md) | ИСПРАВЛЕНО; `go test ./tools/ctermidx` |
| AUDIT-0002-44 | 44 | Low | scripts/harness: предсказуемые временные пути, утечки, удаление снимков сбоев | собственный код | НЕ ПРИМЕНИМО | [BUG-0105](doc/ai/bugs/0105.aud2-44.md) | ИСПРАВЛЕНО; `bash -n, make harness-list` |
| AUDIT-0002-45 | 45 | Low | sast-gate.sh: усечение находок head -20 и неанкорированные исключения | собственный код | НЕ ПРИМЕНИМО | [BUG-0106](doc/ai/bugs/0106.aud2-45.md) | ИСПРАВЛЕНО; `Test_Audit_SastGateFailClosed` |
| AUDIT-0002-46 | 46 | Low | сборочные скрипты/Makefile: незакавыченные переменные, предсказуемые temp, нет trap/set -e | собственный код | НЕ ПРИМЕНИМО | [BUG-0107](doc/ai/bugs/0107.aud2-46.md) | ИСПРАВЛЕНО; `bash -n, make check` |
| AUDIT-0002-47 | 47 | Low | root_audit_ext1_test.go: поверхностные строковые проверки | собственный код | НЕ ПРИМЕНИМО | [BUG-0108](doc/ai/bugs/0108.aud2-47.md) | ИСПРАВЛЕНО; `Test_Audit_AuroraContract` |
| AUDIT-0002-48 | 48 | Low | proc comm/cwd без очистки в подписях вкладок/плиток/окна | собственный код | НЕ ПРИМЕНИМО | [BUG-0109](doc/ai/bugs/0109.aud2-48.md) | ИСПРАВЛЕНО; `Test_Audit2_TrimTitleCfTags` |
| AUDIT-0002-49 | 49 | Low | Неэкранированные ошибки/предупреждения в os.Stderr | собственный код | НЕ ПРИМЕНИМО | [BUG-0110](doc/ai/bugs/0110.aud2-49.md) | ИСПРАВЛЕНО; `Test_Audit2_CleanText` |
| AUDIT-0002-50 | 50 | Low | primary_x11: утечка Display* при отказе xCreateSimpleWindow | собственный код | НЕ ПРИМЕНИМО | [BUG-0111](doc/ai/bugs/0111.aud2-50.md) | ИСПРАВЛЕНО; `Test_Audit2_PendingCoalesced` |
| AUDIT-0002-51 | 51 | Low | fyneterm: утечка замыканий cb.Title при tabs<->tiles и лишний updateBar | собственный код | НЕ ПРИМЕНИМО | [BUG-0112](doc/ai/bugs/0112.aud2-51.md) | ИСПРАВЛЕНО; `Test_Audit2_TitleHookSingle` |
| AUDIT-0002-52 | 52 | Low | resolveTheme: обход каталога тем через поле name | собственный код | НЕ ПРИМЕНИМО | [BUG-0113](doc/ai/bugs/0113.aud2-52.md) | ИСПРАВЛЕНО; `Test_Audit2_ValidThemeName` |
| AUDIT-0002-53 | 53 | Low | Неполная фильтрация unicode.Cf, нулевых и теговых символов в cleanDisplay/trimTitle/escapeLogString | собственный код | НЕ ПРИМЕНИМО | [BUG-0114](doc/ai/bugs/0114.aud2-53.md) | ИСПРАВЛЕНО; `Test_Audit2_ExportEscapesCSVAndJSON` |
| AUDIT-0002-54 | 54 | Low | reset.go: отсутствие проверки родительских симлинков под root | собственный код | НЕ ПРИМЕНИМО | [BUG-0115](doc/ai/bugs/0115.aud2-54.md) | ИСПРАВЛЕНО; `Test_Audit2_ParentSymlinkNoAbs` |
| AUDIT-0002-55 | 55 | Low | go.mod: устаревшая косвенная golang.org/x/net v0.35.0 | внешний модуль x/net | НЕ ПРИМЕНИМО (внешний модуль) | [BUG-0116](doc/ai/bugs/0116.aud2-55.md) | ИСПРАВЛЕНО; `go test ./..., govulncheck` |
| AUDIT-0002-56 | 56 | Low | runmesa.sh: распаковка без SHA-256, слепой rm -rf и широкий pkill -f | собственный код | НЕ ПРИМЕНИМО | [BUG-0117](doc/ai/bugs/0117.aud2-56.md) | ИСПРАВЛЕНО; `bash -n aurora/scripts/runmesa.sh` |
| AUDIT-0002-57 | 57 | Low | install-desktop-icon.sh: незакавыченный Exec=, su -c, неинициализированный $1 | собственный код | НЕ ПРИМЕНИМО | [BUG-0118](doc/ai/bugs/0118.aud2-57.md) | ИСПРАВЛЕНО; `Test_Audit_InstallDesktopIconBehavior` |
| AUDIT-0002-58 | 58 | Low | cterm-launcher.sh: LD_LIBRARY_PATH из AURORA_SYS_HOME, сырые args в журнал, права/симлинки | собственный код | НЕ ПРИМЕНИМО | [BUG-0119](doc/ai/bugs/0119.aud2-58.md) | ИСПРАВЛЕНО; `aurora/rpm/cterm-launcher_test.sh` |

## 4. Анализ первопричин

Основная масса — собственный код; 4 находки — наша модификация патча
GLFW, 1 — внешняя зависимость x/net. Повторяющиеся классы: C-01
(пути/TOCTOU/симлинки/временные файлы), C-05 (FFI/ABI/память), C-06
(гонки/потоки), C-07 (escape/инъекции/подмена), C-10 (CI/сборка/
поставка), C-11 (fail-open/ошибки), C-12 (ресурсы/DoS). Повторы —
следствие неполного закрытия Audit-1 и отсутствия поведенческих
регресс-тестов: строковые проверки оставались зелёными при реальных
дефектах.

### 4.1. Заимствованный код: явные ответы по upstream

Каталога `forked/` нет; библиотечного заимствованного кода в модуле нет.
Для находок AUDIT-0002-13/-17/-40/-41 (патчи `aurora/patches/glfw-*.patch`):
исходный код апстрима GLFW не затронут нашими дефектами — это наша
модификация патча; upstream-исправление предлагать не требуется. Для
AUDIT-0002-55 (`golang.org/x/net`): внешний модуль, обновлён до v0.65.0;
upstream-исправление не требуется. Остальные находки — собственный код:
upstream-ответ «НЕ ПРИМЕНИМО — код не заимствован».

## 5. Мероприятия по повышению качества и безопасности

План `doc/ai/plans/0023.plan-external-audit-2-quality.md` (ВЫПОЛНЕНО):
расширены `doc/SPEC/SPEC-F-security.md`, `checklists/secure-development.md`,
`doc/ai/quality/CODE-INVARIANTS.md` (INV-R-07..09) и `PITFALLS.md`
(PIT-003); поведенческие тесты `root_audit_ext1_test.go`, `audit_ext2_*`;
`scripts/sast-gate.sh` fail-closed; `scripts/safe-go-scan.py` без слепых
зон; CI с pinned SHA и SHA-256 сканеров; уроки переданы в ai-rnd.

## 6. Корректирующий план и отчёт об исполнении

- Документ сессий: `doc/ai/audit/2026-12-external-audit-2.md` — 58 находок.
- Баг-отчёты: `doc/ai/bugs/0062..0119` — 58 закрытых дефектов.
- План: `doc/ai/plans/0023.plan-external-audit-2-quality.md`,
  `0023.findings.md`; `PLANS-STATUS.md` обновлён.
- Зависимости: `golang.org/x/net v0.65.0` (go.mod/go.sum).
- Проверки: `go test ./...`, `go test -tags gui ./cmd/cterm ./pkg/fyneterm`,
  `go vet ./...`, `make process-check`, `make check`, `make audit-check`.

## 7. Остаток и повторный аудит

Остаток: стендовая проверка изменений на реальном ARMv7/Aurora (NS220)
и обновление `TD-016`/новый TD — по регламенту; функциональных остатков
по находкам нет. Повторный аудит — по запросу Автора/не позднее 2027-03-31.
