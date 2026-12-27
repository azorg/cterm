# Внешний аудит: итоговый отчёт и корректирующий план

| Поле | Значение |
|---|---|
| Файл | `doc/ai/audit/2026-12-external-audit-report.md` (+ `.pdf`) |
| Дата | 2026-12-18 |
| Автор | AI-ассистент (pi) |
| Статус | ВЫПОЛНЕНО |
| Основание | внешний аудит `Audit-1.pdf` (2026-12-18), документ сессий `doc/ai/audit/2026-12-external-audit.md`, PLAN-0021 |

Итоговый отчёт закрывает цикл внешнего аудита: **аудит → план → дефект →
план повышения качества/безопасности → отчёт об исправлении и выполнении
корректирующего плана**. Markdown — источник истины; PDF — производный
артефакт с отпечатком исходного Markdown (`AUDIT-REPORT-SHA256:<sha256>`,
проверяется гейтом).

## 1. Процесс и сессии

| № | Дата | Источник | Состав | Итог |
|---|---|---|---|---|
| 1 | 2026-12-18 | `Audit-1.pdf` (внешний аудитор, 17 стр.) | 0 Critical, 6 High, 12 Medium, 10 Low (28 находок) | документ сессий, перенос без потерь |
| 2 | 2026-12-18 | проверка находок по коду и исправления | ложных находок нет; 28 закрыто | баг-отчёты 0033..0060, коммит `4405e2f`, регресс-тесты, отчёт, PLAN-0021 |

Попутно отмечено: `AUD-CT-01/02/03` были исправлены неполно (вошли как
AUDIT-0001-06/-21/-24); `0004.precommit-audit.md:38` опровергнут наличием
ELF64 `tools/ctermidx/ctermidx` (AUDIT-0001-28).

## 2. Сводка находок

Всего 28: Critical — 0, High — 6, Medium — 12, Low — 10.
Статусы на 2026-12-18: **ИСПРАВЛЕНО 28, ложных 0**.
Каждая находка закрыта баг-отчётом (0033..0060) с регресс-тестом.
Остаток: нет — стендовая проверка на NS220 (ARMv7/Aurora) выполнена
2026-12-19, TD-016 закрыт (`doc/ai/qa/artifacts/TD-016-ns220-20261219.log`).

## 3. Перечень всех находок

| ID | № | Sev | Суть | Первопричина | Upstream | Баг-отчёт | Как закрыт и проверен |
|---|---|---|---|---|---|---|---|
| AUDIT-0001-01 | 1 | High | неограниченный REP (CSI b) и переполнение очереди t.pending | собственный код | НЕ ПРИМЕНИМО | [BUG-0033](doc/ai/bugs/0033.repl-amplification.md) | ИСПРАВЛЕНО; Test_Audit_REP_Bounded; `4405e2f` |
| AUDIT-0001-02 | 2 | High | квадратичный рост памяти на комбинируемых символах | собственный код | НЕ ПРИМЕНИМО | [BUG-0034](doc/ai/bugs/0034.combining-blowup.md) | ИСПРАВЛЕНО; Test_Audit_CombiningBounded; `4405e2f` |
| AUDIT-0001-03 | 3 | High | несинхронизированный Display* без XInitThreads | собственный код | НЕ ПРИМЕНИМО | [BUG-0035](doc/ai/bugs/0035.xlib-threads.md) | ИСПРАВЛЕНО; Test_Audit_XEventLayout; `4405e2f` |
| AUDIT-0001-04 | 4 | High | Xlib ABI на 32-битном Linux (ARMv7) | собственный код | НЕ ПРИМЕНИМО | [BUG-0036](doc/ai/bugs/0036.xlib-abi32.md) | ИСПРАВЛЕНО; Test_Audit_XEventLayout; `4405e2f` |
| AUDIT-0001-05 | 5 | High | setClipboard и OSC52Ask вне главного UI-потока | собственный код | НЕ ПРИМЕНИМО | [BUG-0037](doc/ai/bugs/0037.clipboard-ui-thread.md) | ИСПРАВЛЕНО; Test_OSC52_Allow/Ask; `4405e2f` |
| AUDIT-0001-06 | 6 | High | yconf/genconf: родительские симлинки, .lock без O_NOFOLLOW, FIFO | собственный код | НЕ ПРИМЕНИМО | [BUG-0038](doc/ai/bugs/0038.yconf-path-bypass.md) | ИСПРАВЛЕНО; Test_Audit_ParentSymlinkRoot/LockNoFollow/ReadRejectsFIFO; `4405e2f` |
| AUDIT-0001-07 | 7 | Medium | паника Find при UTF-8 lower и переполнении | собственный код | НЕ ПРИМЕНИМО | [BUG-0039](doc/ai/bugs/0039.find-utf8-panic.md) | ИСПРАВЛЕНО; Test_Audit_FindUnicodeExpand; `4405e2f` |
| AUDIT-0001-08 | 8 | Medium | tabBackward без выхода при x <= 0 | собственный код | НЕ ПРИМЕНИМО | [BUG-0040](doc/ai/bugs/0040.tabbackward-loop.md) | ИСПРАВЛЕНО; Test_Audit_TabBackward; `4405e2f` |
| AUDIT-0001-09 | 9 | Medium | обход PasteRisks через \r, C1, U+2028/U+2029 | собственный код | НЕ ПРИМЕНИМО | [BUG-0041](doc/ai/bugs/0041.paste-risks-bypass.md) | ИСПРАВЛЕНО; Test_Audit_PasteRisksCR; `4405e2f` |
| AUDIT-0001-10 | 10 | Medium | выход из bracketed paste в pasteRaw | собственный код | НЕ ПРИМЕНИМО | [BUG-0042](doc/ai/bugs/0042.bracketed-paste-escape.md) | ИСПРАВЛЕНО; Test_Audit_PasteRawStrip; `4405e2f` |
| AUDIT-0001-11 | 11 | Medium | обход подтверждения OSC 8 и file:// | собственный код | НЕ ПРИМЕНИМО | [BUG-0043](doc/ai/bugs/0043.link-confirm-bypass.md) | ИСПРАВЛЕНО; Test_Audit_LinkSchemes; `4405e2f` |
| AUDIT-0001-12 | 12 | Medium | state.go: симлинки под root и чтение FIFO | собственный код | НЕ ПРИМЕНИМО | [BUG-0044](doc/ai/bugs/0044.state-symlink-fifo.md) | ИСПРАВЛЕНО; Test_State_LoadRejectsFIFO/RootSymlinkRejected; `4405e2f` |
| AUDIT-0001-13 | 13 | Medium | Use-After-Free _glfw.wl.touchFocus | MIXED (наш патч GLFW) | НЕТ (наш патч)/НЕТ/наша модификация | [BUG-0045](doc/ai/bugs/0045.glfw-touch-uaf.md) | ИСПРАВЛЕНО; Test_Audit_ScriptsHardening; `4405e2f` |
| AUDIT-0001-14 | 14 | Medium | debian-chroot: пароль 1234, DEB_SU_PASS, привилегии | собственный код | НЕ ПРИМЕНИМО | [BUG-0046](doc/ai/bugs/0046.debian-chroot-password.md) | ИСПРАВЛЕНО; Test_Audit_ScriptsHardening; `4405e2f` |
| AUDIT-0001-15 | 15 | Medium | aurora-rpm.sh: SSH-ключи off, sshpass, /tmp, обход RPM | собственный код | НЕ ПРИМЕНИМО | [BUG-0047](doc/ai/bugs/0047.aurora-rpm-ssh.md) | ИСПРАВЛЕНО; aurora/rpm/aurora-rpm_test.sh; `4405e2f` |
| AUDIT-0001-16 | 16 | Medium | mtkrun.sh: код из /tmp и предсказуемые /tmp-файлы | собственный код | НЕ ПРИМЕНИМО | [BUG-0048](doc/ai/bugs/0048.mtk-tmp.md) | ИСПРАВЛЕНО; Test_Audit_ScriptsHardening; `4405e2f` |
| AUDIT-0001-17 | 17 | Medium | install-desktop-icon.sh: симлинки, chown, xdg-user-dir | собственный код | НЕ ПРИМЕНИМО | [BUG-0049](doc/ai/bugs/0049.desktop-icon-priv.md) | ИСПРАВЛЕНО; Test_Audit_ScriptsHardening; `4405e2f` |
| AUDIT-0001-18 | 18 | Medium | cterm-prepare.sh: Go из /tmp без SHA-256 | собственный код | НЕ ПРИМЕНИМО | [BUG-0050](doc/ai/bugs/0050.prepare-sha256.md) | ИСПРАВЛЕНО; Test_Audit_ScriptsHardening, prepare_test.go; `4405e2f` |
| AUDIT-0001-19 | 19 | Low | нефильтрованные строки OSC внешним потребителям pkg/vt | собственный код | НЕ ПРИМЕНИМО | [BUG-0051](doc/ai/bugs/0051.vt-osc-contract.md) | ИСПРАВЛЕНО; go test ./pkg/vt; `4405e2f` |
| AUDIT-0001-20 | 20 | Low | утечка XFree при n == 0 и неограниченное декодирование изображений | собственный код | НЕ ПРИМЕНИМО | [BUG-0052](doc/ai/bugs/0052.xfree-image-dos.md) | ИСПРАВЛЕНО; Test_Audit_ImageLimit, Test_IconCardinals; `4405e2f` |
| AUDIT-0001-21 | 21 | Low | Bidi в trimTitle и неэкранированный fynelog | собственный код | НЕ ПРИМЕНИМО | [BUG-0053](doc/ai/bugs/0053.bidi-log-injection.md) | ИСПРАВЛЕНО; Test_Audit_TrimTitleBidi, Test_Audit_EntryStringEscapesControl; `4405e2f` |
| AUDIT-0001-22 | 22 | Low | подмена содержимого диалогов подтверждения | собственный код | НЕ ПРИМЕНИМО | [BUG-0054](doc/ai/bugs/0054.dialog-spoofing.md) | ИСПРАВЛЕНО; Test_Audit_LinkSchemes; `4405e2f` |
| AUDIT-0001-23 | 23 | Low | незакрываемое окно при unsafe-paste=block | собственный код | НЕ ПРИМЕНИМО | [BUG-0055](doc/ai/bugs/0055.paste-block-modal.md) | ИСПРАВЛЕНО; go test -tags gui ./cmd/cterm; `4405e2f` |
| AUDIT-0001-24 | 24 | Low | atomicwrite/oskstate: preserveOwner после Close, os.Stat, права | собственный код | НЕ ПРИМЕНИМО | [BUG-0056](doc/ai/bugs/0056.atomicwrite-owner.md) | ИСПРАВЛЕНО; Test_Audit_PreserveOwnerRegular/Lstat; `4405e2f` |
| AUDIT-0001-25 | 25 | Low | prof.go: os.Create следует симлинку | собственный код | НЕ ПРИМЕНИМО | [BUG-0057](doc/ai/bugs/0057.prof-symlink.md) | ИСПРАВЛЕНО; go test -tags gui ./cmd/cterm; `4405e2f` |
| AUDIT-0001-26 | 26 | Low | предсказуемые журналы в /tmp (aurora) | собственный код | НЕ ПРИМЕНИМО | [BUG-0058](doc/ai/bugs/0058.aurora-tmp-logs.md) | ИСПРАВЛЕНО; aurora/rpm/cterm-launcher_test.sh; `4405e2f` |
| AUDIT-0001-27 | 27 | Low | предсказуемые временные файлы в /tmp (scripts, harness) | собственный код | НЕ ПРИМЕНИМО | [BUG-0059](doc/ai/bugs/0059.scripts-tmp.md) | ИСПРАВЛЕНО; bash -n, make harness-list; `4405e2f` |
| AUDIT-0001-28 | 28 | Low | закоммиченный ELF tools/ctermidx/ctermidx и фиктивный sast-gate | собственный код | НЕ ПРИМЕНИМО | [BUG-0060](doc/ai/bugs/0060.ctermidx-sast-ci.md) | ИСПРАВЛЕНО; Test_Audit_ScriptsHardening, make sast-gate; `4405e2f` |

Сложность: все 28 закрыты за одну сессию исправлений (1 итерация на
находку); объём — 61 файл, коммит `4405e2f`. Проверки: `go test ./...`,
`go test -tags gui ./cmd/cterm ./pkg/fyneterm ./pkg/fynelog`,
`go vet ./...`, `gofmt -s`, `bash aurora/rpm/aurora-rpm_test.sh`,
`make audit-check`, `make docs-check` — PASS.

## 4. Анализ первопричин

28 из 28 — собственный код. Повторяющиеся классы:

- **C-12/CWE-400/770/834 (ресурсы/DoS):** AUDIT-0001-01, -02, -06, -08, -12,
  -20, -23 — отсутствие лимитов на недоверенном потоке и при чтении
  файлов. Мера: SPEC-F §6.5, 6.7; INV-R-04; регресс-тесты.
- **C-01/CWE-59/377/494/732 (пути/симлинки/временные файлы/права):**
  AUDIT-0001-06, -12, -14..-18, -24..-28 — неполные проверки путей, секреты и
  предсказуемые `/tmp`, фиктивный зелёный CI. Мера: SPEC-F §6.7–6.8,
  9.4–9.5; INV-R-05; PIT-002.
- **C-06/CWE-362/820/662 (гонки/потоки):** AUDIT-0001-03, -05, -06, -17 —
  вызовы UI/Xlib/файлов вне контракта потока. Мера: SPEC-F §6.6.
- **C-07/CWE-451/184/77/74/150 (подмена/обход защиты):** AUDIT-0001-09,
  -10, -11, -21, -22 — неполная нормализация и fail-open. Мера:
  SPEC-F §7 (C-07), чек-лист.
- **C-05/CWE-125/843/681/416 (память/ABI/FFI):** AUDIT-0001-04, -07, -13,
  -20 — 64-битные предпосылки в Xlib и UAF в патче GLFW. Мера:
  SPEC-F §6.6, INV-R-04.

Первопричина повторов — **пробелы SPEC**: до аудита не были заданы
нормативные требования на лимиты REP/комбинируемых символов, потоковый
контракт UI/Xlib и FFI-ABI, проверку родительских симлинков/FIFO,
гигиену `/tmp` и скриптов, обязательность сканеров в CI. Требования
внесены (SPEC-F §6.5–6.8, 9.4–9.5, 11), чек-лист и инварианты
обновлены.

### 4.1. Заимствованный код: явные ответы по upstream

Каталога `forked/` нет; заимствованного кода в модуле нет.

- Для AUDIT-0001-01..-12, -14..-28: исходный апстрим не затронут
  (**НЕ ПРИМЕНИМО — код не заимствован**), вывод — собственный код.
- Для AUDIT-0001-13 (`aurora/patches/glfw-*.patch`, `patch_glfw34.py`,
  `patch_glfw_touch.py`): затронут ли исходный код апстрима — **НЕТ**
  (указатель `touchFocus` добавлен нашим патчем); уместно ли
  upstream-исправление — **НЕТ**; вывод — **наша модификация патча**.
  Upstream-исправления предлагать не требуется.

## 5. Мероприятия по повышению качества и безопасности

Мероприятия — анализ классов, а не перечисление исправлений (дефекты
устранены в §3). Внедрено (PLAN-0021, `doc/ai/plans/0021.plan-external-audit-quality.md`):

1. **Уточнение SPEC** (`doc/SPEC/SPEC-F-security.md`): §6.5 лимиты
   недоверенного потока (REP, комбинируемые символы, CSI Z, Damage);
   §6.6 потоковый контракт UI/Xlib и FFI-ABI; §6.7 файловая гигиена
   привилегированного процесса (родительские симлинки, `O_NOFOLLOW`,
   `IsRegular`+лимит); §6.8 временные файлы; §9.4 скрипты/секреты/SSH/
   SHA-256/`/tmp`/RPM; §9.5 целостность CI и инструментария; §11
   `SAST_REQUIRE=1`.
2. **Чек-лист** (`checklists/secure-development.md`): добавлены проверки
   лимитов escape-последовательностей, UI/Xlib контракта, root-путей,
   `/tmp` и скриптов, целостности CI.
3. **Инварианты** (`doc/ai/quality/CODE-INVARIANTS.md`): INV-R-04
   (лимиты до цикла/аллокации), INV-R-05 (fail-closed пути/временные
   файлы/секреты).
4. **Ловушки** (`doc/ai/quality/PITFALLS.md`): PIT-002 — «зелёный» гейт
   без установленного сканера.
5. **Гейты и CI**: `sast-gate.sh` требует сканеры при `SAST_REQUIRE=1`,
   исправлен `xargs`; CI устанавливает зафиксированные версии
   `golangci-lint`/`gitleaks`; бинарник `tools/ctermidx/ctermidx` удалён
   и в `.gitignore`.
6. **Регресс-тесты и трассировка**: `audit_ext1_test.go` в `pkg/vt`,
   `pkg/fyneterm`, `pkg/yconf`, `pkg/atomicwrite`, `pkg/fynelog`,
   `cmd/cterm`, корневые `root_audit_ext1_test.go`,
   `state_fifo_load_linux_test.go`, `aurora/rpm/aurora-rpm_test.sh`.

Статус: ВНЕДРЕНО (PLAN-0021 выполнен 2026-12-18).

## 6. Корректирующий план и отчёт об исполнении

- Документ сессий: `doc/ai/audit/2026-12-external-audit.md` — заполнен,
  28 находок перенесены, статус ЗАКРЫТО.
- Баг-отчёты: `doc/ai/bugs/0033..0060` — 28 закрытых дефектов с
  классификацией, первопричиной, upstream-ответом, исправлением и
  регрессом.
- План повышения качества/безопасности: `doc/ai/plans/0021.plan-external-audit-quality.md`
  (ВЫПОЛНЕНО), `0021.findings.md`; `PLANS-STATUS.md` обновлён.
- Нормативные документы: `SPEC-F-security.md`, `checklists/secure-development.md`,
  `CODE-INVARIANTS.md`, `PITFALLS.md`.
- Технический долг: TD-016 закрыт 2026-12-19 (стендовая проверка NS220 выполнена).

## 7. Остаток и повторный аудит

Остаток: **нет.** Стендовая проверка на NS220 (Aurora 4, armv7l,
ядро 3.18.79, IMA off) выполнена 2026-12-19: `GOARCH=arm ptr=4`,
`xevent24=96`; статические ARMv7-тесты `pkg/vt` (REP/комбинируемые
символы/Find/tabBackward), `pkg/yconf` (родительские симлинки,
`O_NOFOLLOW`, FIFO), `pkg/atomicwrite`, `pkg/fynelog`, `pkg/genconf` —
PASS; `bash -n`/`sh -n`, `aurora-rpm_test.sh`, `cterm-launcher_test.sh`,
fail-safe `debian-chroot`, проверка GLFW-патча — PASS. Артефакт:
`doc/ai/qa/artifacts/TD-016-ns220-20261219.log`; `TD-016` закрыт.
Повторный аудит — при следующем внешнем аудите/сессии.

Повторный аудит: после прогона стендовых проверок/не позднее 2027-03-31
или после следующего внешнего аудита (сессия 2), с верификацией
`make check`, `make process-check`, `make audit-check`.
