# cterm — СОСТОЯНИЕ РАЗРАБОТКИ

| Поле | Значение |
|---|---|
| doc/ai/STATE.md | Дата: 2026.12.25 |
| Автор: AI-ассистент (pi) | Статус: действует |

## 2026-12-25 — BUG-0243

Найдено `make test-gui`: нет переводов настроек терминальной графики
(`Terminal graphics`, `Image protocols: ...`). Исправлено: подсказка в
`settings.go` одним литералом, переводы в `cmd/cterm/translations/ru.json`;
регресс — `Test_Translations_Complete`. Отчёт:
[BUG-0243](bugs/0243.translations-graphics.md).

## 2026-12-25 — выпуск 0.0.8

Релиз `0.0.8` (тег `v0.0.8`) от `main`. Состав после `v0.0.7`:
терминальная графика (CT-0066: sixel, kitty graphics, iTerm2 inline
images; политика `terminal.graphics`), ответ `CSI 16 t` (REQ-IMG-003),
BUG-0242 (логический cwd нового листа), BUG-0121/CT-0065 (геометрия
Markdown и Unicode-таблиц справки), BUG-0243 (переводы настроек
графики), расширения OSC в IDEA/FEATURES, закрытие остатка
process-документов. TODO пуст, открытого долга и красного флага нет.

## 2026-12-24 — закрытие остатка

Статусы баг-отчётов BUG-0014–BUG-0016, BUG-0021 и BUG-0030 приведены к фактическим
(закрытие с доказательствами); внутренний AUDIT-2026-12 дополнен
диспозициями; CT-0058 закрыт (BUG-0030: страж и регресс-тесты
`Test_Render_IndexGuard`, `Test_RowsDiffer_ShortSnapshot`), CT-0013
вынесен в принятый долг `TD-017` (D-20). `pkg/vt/doc.go` и README
актуализированы под терминальную графику CT-0066. TODO пуст, открытого
долга и красного флага нет.

## 2026-12-24 — CT-0066

Терминальная графика: sixel, kitty graphics, iTerm2 inline images в
`pkg/vt` (модель, декодирование, лимиты) и `pkg/fyneterm` (блит в полосы
кадра); политика `terminal.graphics`. PLAN-0026, D-19, CR-0003,
CHG-0002; протокол `doc/ai/qa/0026.protocol-terminal-graphics.md`.

## 2026-12-23 — BUG-0242

Новый лист (вкладка/плитка) наследует логический рабочий каталог
активного (симлинки и `~/...` сохраняются): OSC 7 + `pwd`/`PWD`,
bash-хук `PROMPT_COMMAND`, заголовок окна по OSC 0/2. Регресс и
проверки — [BUG-0242](bugs/0242.new-sheet-logical-cwd.md).

## 2026-12-22 — CT-0065

Уточнено U6: таблицы, перенос по графемам и выделение в руководстве.
Регресс и границы проверки — [BUG-0121](bugs/0121.markdown-geometry.md).

## 1. Где остановились

Репозиторий github.com/azorg/cterm, ветка main, релиз 0.0.1 (5508d93). После
релиза выполнено 15 коммитов (CT-0013..CT-0027, BUG-0003): гиперссылки OSC 8,
политика OSC 52, страж импортов, CI, fuzz, руководство RU/EN, кросс-сборка +
Windows GUI (mingw), индекс ctermidx, сверка мобильных спецификаций, тесты
покрытия, CI-диагностика.

Планшет NS220 снова подключён (RNDIS, 192.0.2.15): на нём собран свежий
бинарник и выполнена CT-0025 (диалоги OSC 52 и unsafe paste, скриншоты
пересняты); найден и исправлен BUG-0005 (вёрстка диалогов на планшете).

Последнее (2026.12.02, CT-0029): исправлена паника NotInitialized при
завершении по сигналу (BUG-0006) - обработчик сигналов больше не закрывает
окно и не вызывает App.Quit после остановки драйвера Fyne. Новый бинарник
собран на NS220 и установлен в /usr/bin/cterm и /usr/local/bin/cterm.

Выпуск 0.0.2 (тег v0.0.2): номер версии - только в VERSION.txt (его
подставляет линкер); регламент выпуска - AGENTS.md, раздел «Выпуск версии
(тег)». Затем (2026.12.03): BUG-0007-0010 (строки формы журнала, UTF-8 на
границах порций pty, флейки CI), фокус плитки от указателя (опция
layout.focus-on-pointer), пакет версии перенесён в корневой version, ускорен
старт (1.5 -> 0.58 с). Выпуск 0.0.3 - VERSION.txt 0.0.3.

Последнее (2026.12.03, BUG-0012, CT-0040): запуск из меню/панели больше не
оставляет курсор «занято» на ~10 с - cterm закрывает
startup-последовательность libsn сразу после Show (X11), а WM_CLASS/instance
задаются из window.name (по умолчанию "cterm") и совпадают со StartupWMClass.
Подробности - doc/ai/bugs/0012.

Выпуск 0.0.5 (2026.12.14): починка CI (BUG-0032), зеркало cwi в GitLab
(резервное, без CI), архив предшественника doc/legacy удалён из дерева и
истории (D-06), TODO переведён в очередь работ (D-05).

Затем (2026.12.03): Aurora RPM собирается из корня репозитория (BUG-0013);
перенесены отчёты 0014-0016 из журнала задачи предшественника; 0014 исправлен
(app_id "cterm" на Wayland, патч GLFW), 0015 и 0016 сняты как не
воспроизводящиеся/исправленные ранее. 35 пунктов журнала ждут подтверждения
Автора на стенде (CT-0043).

Затем (2026.12.07, BUG-0026, CT-0053): новая вкладка иногда оставалась без
строки приглашения оболочки - отброшенная отложенная перерисовка (вывод,
пришедший между снимком экрана и отметкой «кадр отрисован»). Кадр, не
покрывший такие запросы, теперь повторяется; требование - SPEC W8a, разбор -
doc/ai/bugs/0026, стенд - harness/new-tab-prompt.sh.

2026.12.14, PLAN-0016: переход на ai-rnd 0.0.2 (0015) закрыт
полностью — сняты 8 P2 (координация agents/, sast-gate, METRICS-HISTORY.tsv,
статус шагов/остаток, обезличивание ANON, evidence EV-*, MD-01/ссылки).
Открытого техдолга нет; на 2026.12.24 TODO пуст: CT-0058 закрыт с багом
0030, CT-0013 вынесен в принятый долг TD-017 (D-20).

## 2. Что сделано (после 0.0.1)

```
    CT-0019   ссылки OSC 8: Ctrl+клик, allowlist http/https/file, диалог
    CT-0020   OSC 52 deny|ask|allow (+ диалог, настройка, man)
    CT-0021   SPEC-MOBILE/SPEC-TOUCH сверены; в --help добавлены mobile/OSK
    CT-0022   tools/ctermidx (search/sym/refs/map/docs/stats) + doc/ai/index
    CT-0024   scripts/cterm-arch.sh + make arch (в check)
    CT-0014   GitHub Actions CI + make ci (badge)
    CT-0015-2 fuzz: FuzzConfigRead, FuzzPasteRisks (vt уже был)
    CT-0016   руководство RU/EN: новые возможности; make manual ок
    CT-0013   make cross; GUI под Windows кросс-сборкой (mingw), 53 МБ;
              fyneterm стал платформенно-нейтральным (ErrNoWindow в
              config.go, SetPrimaryLogger-заглушка)
    CT-0027   покрытие: fynelayout 49->64 %, ctermidx 24->56 %
    баг 0003  golden-тест схем OSK больше не зависит от локали (CI)
    баг 0007  строки журнала не налезают (rowLayout по фактическим текстам)
    баг 0008  UTF-8 не рвётся на границах порций pty (parser + pty-тест)
    баг 0009  флейк TestKey_AutoRepeat (барьер fyne.DoAndWait в тесте)
    баг 0010  флейки кадра/прокрутки на CI (таймер плашки, ожидание вывода)
    CT-0033   фокус плитки от нажатия и колеса: layout.focus-on-pointer
              (умолчание вкл.; false - только клик), галочка в настройках
    CT-0036   пакет версии - корневой version (был pkg/version)
    CT-0037   старт: кэш путей шрифтов + параллельный fc-match, обои -
              в фоновом preload (1.5 -> 0.58 с; новая вкладка 200 -> 17 мс)
    CT-0040   меню/панель: busy-курсор 10 с -> 0.8 с (startup notification
              закрывается после Show), WM_CLASS = window.name (баг 0012)
    баг 0026  новая вкладка: отложенная перерисовка не теряется - кадр,
              собранный до вывода, повторяется (SPEC W8a, CT-0053)
```

## 3. CI

Run 43 (ecd9dae): все шаги success - setup, checkout, setup-go,
GUI-зависимости, go build, vet, arch+ctermidx, unit, GUI (Xvfb), race,
cross-build, windows GUI (mingw). Флейки pkg/fyneterm (BUG-0010) устранены;
причины - в doc/ai/bugs/0010.

2026.12.14: CI был КРАСНЫМ с прогона #66 (2026-12-04) - падал только шаг
«windows GUI build (mingw)»: `undefined: exitOptionsDefault` (BUG-0032,
расхождение build-тегов `gui` и `gui && !windows`). Исправлено: настройка
exitOptions/exitOptionsDefault вынесена в `cmd/cterm/exitopts.go` (тег
`gui`); регресс-тест `windows_build_test.go` (spec X2) собирает GUI под
Windows при наличии mingw, иначе пропускается - поэтому mingw в обоих CI
ставится ДО тестов. В GitHub-workflow добавлен шаг локальных гейтов
(gofmt, confdocs, api, trace, sast-gate, docs-check).

GitLab (`cwi`) - только резервное зеркало: CI там не ведётся (решение
Автора 2026.12.14; корпоративная площадка нам не нужна). `.gitlab-ci.yml`
удалён; единственный CI - GitHub Actions.

Что исправлено в CI:

   - libwayland-dev + wayland-protocols (без них glfw 3.4 не собирался:
wayland-client-core.h);

   - GOFLAGS=-buildvcs=false (штамп VCS не нужен);
   - actions/checkout@v7, setup-go@v7 (Node 24);
   - ошибки go build/тестов выводятся ::error::-аннотациями (логи
GitHub без admin-токена недоступны; диагностика через
/check-runs/<job>/annotations);

   - BUG-0003: golden-тест схем OSK брал раскладки по локали, на
LANG=C RU-схемы печатались как EN - для дампа берутся все;

   - race: `go test -race ./...` включал Fyne-пакеты (cgo) -> SIGTERM
143 на раннере 7 ГБ через 1m44s. Makefile: test-race - только не-GUI пакеты,
последовательно (-p 1, 35 с); GUI под -race - test-race-gui. CI зовёт make
test-race.

## 4. Ближайшие шаги (порядок)

1) `TODO.md` пуст; `CT-0013` (Windows ConPTY и macOS GUI) — принятый долг
`TD-017` с пересмотром 2027-06-30 (нужны стенды), `CT-0058` закрыт вместе с
BUG-0030 (страж + регресс-тесты, D-20). 2) Дальше — новая задача по
порядку ai-rnd §5.14b. CT-0038 «лёгкая сборка» отменена решением Автора
2026.12.03, CT-0009b (инсталлятор) - 2026.12.01 (причины - решение D-05).

## 5. Полезные команды

```
    make ci                 # локальный аналог CI (build+vet+arch+test+gui)
    make index              # индекс + doc/ai/index
    make arch               # страж зависимостей
    make process-check      # change/plan/decisions/evidence
    make sast-gate          # секреты/SAST против базы
    make docs-check         # MD-01 и обезличивание ANON
    make metrics            # строка в METRICS-HISTORY.tsv
    go test -race -timeout 15m ./...   # проблемный шаг CI
    Виджет Aurora: CTERM_BIN=/usr/local/bin/cterm CTERM_GPU=auto \
      sh aurora/scripts/run-cterm-hw.sh --mobile --mobile-fullscreen --osk
    Скриншот планшета: aurora/scripts/screenshot.sh <home>/shot.png
      (после req_display_state_on/req_tklock_mode_change unlocked).
```

## 6. Ключевые факты

  - Модуль github.com/azorg/cterm (без /vN), Go 1.27, журналирование -
внешний github.com/azorg/xlog v1.5.0.

  - Aurora: сборка НА устройстве (go127, tags "gui wayland gles egl",
патченные GLFW 3.4 и Fyne); экранная клавиатура вписана в экран (BUG-0002), но
вариант --osk без --mobile-fullscreen требует перепроверки.

  - Архив предшественника (`doc/legacy/`, 198 файлов) удалён из дерева и
из истории 2026.12.14 (D-06, указание Автора); тег `v0.0.4` переставлен
на перезаписанный коммит, `v0.0.1`-`v0.0.3` не менялись.

  - CI без admin-токена: логи недоступны, только аннотации check-runs.
  - Docker на хосте доступен только через sudo; podman rootless не
работает (нет newuidmap).

## 7. Долг (2026.12.14)

Открытого техдолга нет: TD-001..007 закрыты (A-G, API-гейт,
трассировка, наследование), TD-008 принят (исторические ID),
TD-009..TD-015 закрыты 2026.12.14 (PLAN-0016: координация, SAST,
метрики TSV, статус/остаток, ANON, evidence, MD-01). Полный охват
TRACE-COVERAGE - метрика, не долг.

## Миграция ai-rnd 0007 (2026-12-15)

- Процесс: `doc/ai/PROCESS-0.0.2.md` §8; `PLAN-0017`.
- Практики 0007 по свойству; терминология — `doc/ai/GLOSSARY.md`/FAQ.
- Код и контракты не менялись; старые записи сохранены.

## Миграция ai-rnd §5.16 (2026-12-18)

- Процесс внешнего аудита, первопричины, явный upstream-ответ:
  `doc/ai/PROCESS-0.0.2.md` §9; `PLAN-0018`.
- Шаблоны: `templates/external-audit.md`,
  `templates/external-audit-report.md`, `templates/bug.md`; гейт
  `make audit-check`; SPEC `REQ-DEF-001`, `REQ-AUDIT-0003..006`.
- Внешний аудит не ведётся; старые записи не переписаны.

## Миграция ai-rnd §5.7: техдолг (2026-12-18)

- `PLAN-0019`; `doc/SPEC/SPEC-T-debt.md` (REQ-DEBT-001..008),
  `templates/debt.md`, реестр `doc/ai/debt/TECH-DEBT.md` (канонические
  TD-001..015, сводка генерируется), гейт `make debt-check` и
  `tests/debt-gate.sh`, `make brief` показывает очередь и флаг.
- TD-008 подтверждён решением D-17; активного долга нет, красный флаг
  НЕТ; старые записи не переписаны.

2026.12.18, PLAN-0020: внедрены требования безопасной разработки
(SPEC-F/J/U, классы C-01..C-12, внутренний аудит всех ошибок, чек-лист
`checklists/secure-development.md`, гейт `make secdev-check`, тесты
трассировки REQ-SEC-001..005; решение D-18).

## 2026-12-19: внедрение RS-0018 (безопасная разработка Go)

- Внесены safety/security, Go-профиль, class-sweep/валидация,
  RG-01/RG-02 и контрольный проход классификации в
`doc/SPEC/SPEC-F-security.md` и
  `checklists/secure-development.md`; обновлён шаблон бага.
- Добавлены скилы `.agents/skills/safe-go/SKILL.md` и
  `.agents/skills/security-audit/SKILL.md`.
- Код и контракты не менялись; гейты — см. журнал.

## 2026-12-19: волна 1 PLAN-0009 — safe-go-scan

- Добавлен `scripts/safe-go-scan.py` (D-001/004/006/008/010/012/014/
  020/022/024), цель `make safe-go-scan` в `process-check`, храповик
  `doc/ai/quality/SAFE-GO-BASELINE.tsv` (снимок ошибок; рост запрещён).
- Код и контракты не менялись; гейты — см. журнал.

## 2026-12-19: остатки 0018 закрыты

- `SAFE-GO-BASELINE.tsv`: 0 ошибок (baseline снижен до нуля).
- `safe-go-scan`: 0 errors; D-011/D-018 добавлены; D-001/D-006/
  D-014/D-020/D-022 уточнены; `make safe-go-scan` PASS.

## 2026-12-22: выпуск 0.0.7

- Процессы ai-rnd: внешний аудит (§5.16, PLAN-0018), техдолг (§5.7,
  PLAN-0019), безопасная разработка (§6.9, PLAN-0020), RS-0018
  (safe-go-scan с нулевым храповиком, скилы safe-go/security-audit);
  TD-001..TD-016 закрыты, активного техдолга нет.
- Внешние аудиты закрыты полностью: Audit-1 (28 находок, баг-отчёты
  0033..0060) и Audit-2 (58 находок, 0062..0119); отчёты и PDF —
  `doc/ai/audit/2026-12-external-audit[-report][-2].*`.
- Возможности: выбор вкладки/плитки `Super+1..9` / `Super+0` (CT-0064,
  PLAN-0022, SPEC 16.21); ESC/ENTER во всех модальных диалогах
  (SPEC U13, PLAN-0024); исправлены BUG-0061 (номер вкладки при смене
  порядка) и BUG-0120 (1-px шов псевдографики на дробной cellH).
- Документация: SEO-оптимизация `README.md` (заголовок, бейджи, врезка
  EN), навигация по репозиторию в `AGENTS.md`.
- Выпуск 0.0.7: `VERSION.txt` = 0.0.7; `make check`, `make test-gui` —
  PASS; `bin/cterm --version` печатает 0.0.7; тег `v0.0.7`.

## 2026-12-23: сверка каркаса (режим 1, плейбук B)

- Уточнены правила независимого ревью и участия ИИ в SPEC.
- Справка начала сессии учитывает незакрытые дефекты.
- Долг перенесён в отдельные записи с прежними ID.
- Стандарт кодирования и поведение продукта не менялись.

## 2026-12-27: реестр backlog и строгие ID документов

- Введён бэклог `doc/ai/backlog/` (`BL-NNNN`; `make backlog-check`):
  BL-0001 (полный охват трассировки), BL-0002 (встраиваемые библиотеки),
  BL-0003 (крупные UI-возможности).
- Введены строгие ID документов `doc/ai` (`doc/ai/DOC-IDS.tsv`,
  `make doc-ids-check`); ссылки мигрированы, находок 0.
