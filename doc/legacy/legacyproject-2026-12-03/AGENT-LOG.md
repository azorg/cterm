# AGENT-LOG — журнал ИИ-агента (doc/legacy/legacyproject-2026-12-03)

До 2026-12-13 файл назывался `ChangeLog.ai` (ai-rnd D-09/D-16, playbook E).

2026.12.02 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * УДАЛЕНЫ ЛОКАЛЬНЫЕ КОПИИ (TD-065, план 0065): `cterm/*.go`, `cmd/cterm`,
   `cterm/Makefile`, `cterm/aurora`; терминальные `pkg/*` и `pkg/xlog`
   удалены. `make cterm` собирает bin/cterm из
   github.com/azorg/cterm/cmd/cterm; e2e-стенды `cterm/harness`,
   `cterm/stress-find.sh`, `cterm/deploy` и docs остались. Makefile,
   cterm-arch/cterm-standalone и G0-проверка убраны; harness переведён
   на пакеты github.

2026.12.02 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * СБОРКА ИЗ GITHUB: `make cterm` (scripts/build-cterm.sh) собирает
   bin/cterm из `github.com/azorg/cterm/cmd/cterm`, а не из локального
   cmd/cterm; версия/хэш/время - через
   -X github.com/azorg/cterm/pkg/version.* (VERSION.txt legacy-project).
   Проверено при временно убранном локальном cmd/cterm: `make cterm`
   проходит, `bin/cterm --version` печатает 0.0.25. Локальный cmd/cterm
   остаётся только до этапа 2 плана 0065.

2026.12.02 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ИСТОЧНИК ПЕРЕНЕСЁН В github.com/azorg/cterm (решение товарища автора
   проекта 2026.12.02): cmd/cterm, ctty и внутренние пакеты импортируют
   cterm/fyneterm/fynelayout/fynemd/fyneosk/fynetouch/vt с github;
   xlog - github.com/azorg/xlog. Локальные cterm/, cmd/cterm/ и
   терминальные pkg/* остаются временным переходным слоем (план 0065,
   TD-065); cterm по-прежнему входит в поставку legacy-project (make cterm,
   man, config, desktop/icon).

2026.12.02 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ГОТОВНОСТЬ К ВЫНОСУ (TD-064) ЗАКРЫТА: зависимости cterm на
   pkg/confdoc, pkg/genconf, pkg/version (бывшие internal/ и version/).
   Добавлены `make cterm-arch` (страж импортов дерева cterm: только std,
   внешние, cterm*/cmd/cterm*/config/pkg/*) и `make cterm-standalone`
   (сборка cmd/cterm и тесты cterm/pkg отдельным модулем в /tmp с
   переписыванием cssh/ -> cterm/) - оба OK. Продуктовый бэклог cterm
   (TD-037/038/039/056/057, Windows TD-030/031) передан в новый
   репозиторий; в legacy-project не ведётся (DECISIONS 2.10).

2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (U-7(г), SPEC U8): terminal.unsafe-paste=warn|allow|block
   (fail-closed), эвристика PasteRisks, диалог «Небезопасная вставка» с
   причинами и кнопками Insert/Cancel/не спрашивать 5/15 мин/до
   перезапуска (cmd/cterm/paste.go); настройка в «Общих», переводы,
   man cterm.yaml.5, SPEC U8, пример конфига. Тесты Test_Config_
   UnsafePaste, Test_PasteActionFor, Test_UnsafePasteGuard. Остаток:
   стендовая/AI-проверка диалога (U-5) - см. STATE-документ.

 * ДОБАВЛЕНО: agents/HANDOFF-cterm-2026-12-01.txt - состояние
   разработки cterm (точка продолжения, порядок задач, блокеры выноса
   в отдельный репозиторий).

2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (U-7в, паритет xfce4-terminal): terminal.scrollback=-1 -
   «без ограничения» (ScrollbackUnlimited): история растёт, пока хватает
   памяти. Флаг --scrollback -1 и env SCROLLBACK=-1 работают явно (у флага
   отдельное отслеживание «задано», т.к. -1 - допустимое значение);
   значения < -1 - ошибка использования. Движку передаётся большой предел
   (TerminalConfig.ScrollbackLimit). Настройка Min=-1 с подсказкой;
   man cterm.1/cterm.yaml.5, SPEC U7, parity-файл, doc/configs.
   Тесты: Test_Config_ScrollbackUnlimited, Test_Flags_ScrollbackUnlimited.

2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (U-7б): ключи terminal.scroll-on-output (умолчание нет) и
   terminal.scroll-on-keystroke (умолчание да, как xfce4-terminal);
   переключатели в «Общих» настройках; man cterm.yaml.5, пример
   doc/configs/cterm.yaml, SPEC U7 и xfce4-terminal-parity обновлены;
   Test_Config_ScrollFollow.

2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (U-8-ДОП): флаги --pane-numbers/--no-pane-numbers задают
   layout.pane-numbers (умолчание - включено; в конфиге хранится признак
   отключения); оба флага вместе - ошибка использования. Добавлен
   эталонный пример doc/configs/cterm.yaml (--genconf-yaml), тест
   Test_ExampleConfigFile читает его и проверяет Validate. usage/man
   cterm.1/cterm.yaml.5 обновлены; регресс Test_Flags_PaneNumbers.

2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ЗАКРЫТО (deploy-ИНСТ): пункт меню и иконка cterm теперь ставятся
   инсталлятором автоматически (CTERM_DESKTOP=yes, по умолчанию);
   cterm/deploy/README и cterm/TODO обновлены. Ручная установка остаётся
   для Aurora/нестандартных путей (cterm-launcher).

2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ЗАКРЫТО (U-106, баг 0241): подложка при maximize покрывает всё окно -
   Resize сразу перечитывает прямоугольник окна. Новый стенд
   cterm/harness/wallpaper-maximize.sh (свой Xvfb, две плитки,
   квадрантная подложка; PASS) + шаг в full.sh. cterm/TODO и SPEС W7 -
   без изменений поведения, отчёт doc/ai/bugs/0241.

2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО/ИСПРАВЛЕНО (U-104, U-11b): неизвестный fyne.Shortcut
   пишется в debug-журнал (не теряется молча); в окне справки появилась
   кнопка «Copy All». SPEC U11b и cterm/TODO обновлены.

2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (U-105): крестик закрытия вкладки теперь действительно
   использует ключ темы терминала tab-close (vt.Theme.TabClose), а не
   тему приложения; SPEC I9a, cterm/TODO обновлены.
 * ДОКУМЕНТИРОВАНО: Windows-направление cterm (ConPTY, обои/
   мультимонитор) - ПОСЛЕ выноса в отдельный репозиторий (PLAN.md,
   реестр TD-030/031); паритет тем с Android не обязателен (указание
   товарища автора проекта).

2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (U-103, остаток бага 0231): привязки к ПЕЧАТНЫМ клавишам
   без Ctrl/Alt (буквы, цифры, знаки, пробел, в т.ч. Shift+буква)
   отвергаются в ValidateBindings с подсказкой добавить модификатор -
   fail-closed вместо двойного ввода (символ приходил ещё и через
   TypedRune). ValidateBindings теперь проверяет и действия вкладок
   (TabActions). SPEC I9 дополнен. Регресс
   Test_Config_RejectPrintableBinding; SPEC I7 - Shift+колесо.
 * ДОКУМЕНТИРОВАНО: возможный вынос cterm в отдельный Open Source
   репозиторий - только после полной стабилизации (PLAN.md, TODO
   P12-OSS, TD-064); границы cterm-дерева и список блокеров выноса
   (internal/confdoc, internal/genconf, version).

2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ДОКУМЕНТИРОВАНО (TD-062/TD-063): гигиена маркеров Go-файлов - маркер
   `// EOF:` добавлен (92 файла) или приведён к концу файла с верным
   именем (34 файла). Код и поведение не менялись. Файлы:
   paths_test.go.

2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (баг 0240, приёмка на живом cterm+vim): harness
   selection-scroll.sh - свой Xvfb, vim mouse=a, Shift+протяжка и
   колесо; по снимкам считается число пикселей выделения. Новый
   бинарник: 2750 px до прокрутки -> 0 после (снято); бинарник ДО
   правки (56d06637): 2750 -> 2750 (баг). Артефакты -
   build/cterm-selection-scroll/. Шаг добавлен в harness/full.sh
   ("selection/scroll/vim").

2026.11.30 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ДОКУМЕНТИРОВАНО (баг 0240): SPEC §I5 - выделение привязано к ТЕКСТУ:
   в normal screen следует за ним при выводе/прокрутке истории; если
   содержимое под ним изменено (alternate screen vim/mc) или сменился
   экран normal<->alternate - снимается; изменение других строк его не
   снимает; клик ЛКМ без Shift снимает выделение и уходит программе.
   Реализация - в общем pkg/fyneterm (правка для cterm и ctty).

2026.11.30 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ДОКУМЕНТИРОВАНО (TD-061): гигиена маркера `// EOF:` - устранены
   дубли/сдвиг маркера в файлах: config.go, config_actions_test.go,
   config_test.go, flags_test.go, layout_test.go, settings_test.go,
   setup.go, setup_test.go, state_test.go, themes_test.go. Код и
   поведение не менялись.

2026.11.30 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (TD-052, SPEC Q7): пользовательские тексты - только
   английские. `--version` печатал "256 цветов"/"мышь SGR/urxvt"
   (PrintVersion) - теперь "256 colors"/"SGR/urxvt mouse"; ошибка
   Validate для window.title-mode содержала "или after|..." - теперь
   "or after|..."; лог в cmd/cterm "osk layouts: загрузка не удалась" -
   "osk layouts: load failed". Регрессы: Test_Config_ErrorMessagesEnglish
   (cterm/config_test.go) и Test_PrintVersionEnglish (cterm/setup_test.go)
   - проверяют, что сообщения/вывод ASCII. Кириллица в этих файлах
   осталась только в комментариях (стандарт проекта).
 * ДОКУМЕНТИРОВАНО (TD-060): в cterm/setup_test.go маркер `// EOF:`
   стоял в середине файла - перенесён в конец, содержимое не менялось.
 * Реестр техдолга проекта - doc/ai/debt/TECH-DEBT.txt (TD-052 закрыт).

2026.11.30 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (план 0064): --no-comments - без комментариев ключей YAML
   в --genconf/--genconf-yaml, --showconf и --mkconf/--updateconf
   (флаг пишется в ConfAction.NoComments). action.go - emitConfigDocs
   (emitConfig сохранён как обёртка с confdoc.Docs), --showconf через
   genconf.Docs. Справка - usage.go, doc.go.
 * ТЕСТЫ: nocomments_test.go - Test_Action_NoComments (шаблон,
   --mkconf, --updateconf с сохранением комментария пользователя) и
   Test_Action_NoCommentsDefaultOn (без флага комментарии на месте).

2026.11.29 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0237, запрос товарища автора проекта 2026.11.29):
   паритет навигации вкладок/плиток. В режиме вкладок Alt+Up/Alt+Down -
   первая/последняя вкладка (раньше не работали). В режиме плиток при
   РАЗВЁРНУТОЙ плите Alt+Left/Right - соседняя плитка ПО ПОРЯДКУ (номеру),
   Alt+Up/Down - первая/последняя: скрытая геометрия раскладки больше не
   путает; в обычном виде Alt+стрелки остаются геометрическими.
   SPEC U3/U4 (L6a, L10, U9b), manual RU/EN обновлены.

2026.11.28 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ИЗМЕНЕНО (требование пользователя): начальный заголовок окна по
   умолчанию - скромное "cterm" вместо товарного "ClearTERM"
   («в заголовке окна ClearTERM сократить до скромного cterm»).
   - config.go: DefaultConfig().Window.Title = "cterm"; комментарии
     title-mode (app+program/before) обновлены.
   - settings.go: подсказка режима «app+program - cterm - user@host: dir»
     (+ ru.json).
   - тесты: Test_Config_Defaults (DefaultConfig и SetDefaults дают
     title=cterm).
   - документация: cterm.yaml(5) (значение и примеры), cterm(1)
     (--title: по умолчанию cterm), cterm/doc.go, SPEC U7.
   Примечание: в пользовательском cterm.yaml был ЯВНЫЙ title: ClearTERM
   (сгенерирован ранее) - значение заменено на cterm (резервная копия
   cterm.yaml.bak-20261128); иначе умолчание не изменило бы заголовок.

2026.11.28 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0233, замечание пользователя: «цвет фона заголовков
   вкладок НЕ меняется на лету после смены цветовой темы», на теме GOST
   «у неактивных вкладок цвет фона совпадает с цветом шрифта», «уходит
   только после перезапуска»): фон окна - прямоугольник `windowBg` под
   содержимым (баг 0018) - задавался один раз при старте. Панель вкладок
   прозрачна, поэтому её фон - именно этот прямоугольник: после смены
   темы он оставался в цвете прежней темы. Добавлены `windowBg` +
   `setWindowBackground(th)` (`cmd/cterm/main.go`), вызовы в
   `applySettings` (окно настроек) и `applyUIScaleWith(setTheme=true)`.
 * ТЕСТЫ: `Test_WindowBackgroundFollowsTheme` (cmd/cterm, тег gui);
   e2e-стенд `cterm/harness/theme-live.sh` (свой Xvfb, изолированные
   XDG_CONFIG_HOME/XDG_STATE_HOME; на прежнем бинарнике панель
   RGB(7,11,15) при терминале RGB(239,227,207) - FAIL).
 * ДОКУМЕНТАЦИЯ: cterm/SPEC.txt U11 (перекраска фона при смене темы);
   cterm/man? нет - man не описывает фон; отчёт
   doc/ai/bugs/0233.cterm-window-bg-theme-live.txt.

2026.11.28 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0234, замечание пользователя: «в окне справки в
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
 * ТЕСТЫ: `Test_HelpWindow_DesktopSelection`, `Test_HelpBody_DesktopDragNoBar`
   (заменил `Test_HelpBody_WindowShowsBarAfterDrag` - ожидание отменено
   замечанием 2026.11.28), `Test_HelpWindow_NoTabletBar`,
   `Test_HelpWindow_DesktopKeepsSelection`; планшетные тесты без изменений.
 * ДОКУМЕНТАЦИЯ: SPEC.txt U11/U12 (разделение десктоп/планшет), man
   cterm.1 (клавиши и копирование в руководстве); отчёт
   doc/ai/bugs/0234.help-selection-desktop-vs-tablet.txt.

2026.11.27 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * УТОЧНЕНО по замечанию пользователя: рамка плашки вкладки теперь ОДНА И
   ТА ЖЕ у всех вкладок (цвет tab-active-fg темы), а не только у активной;
   активная отличается только заливкой. Кнопки панели «+» и «⋯» получили
   такие же плашки с рамкой и подсветкой при наведении (плавающая «⋯» при
   скрытой панели - без рамки). Правка в `pkg/fyneterm`
   (tabs.go/tabbutton.go), спека - cterm/SPEC.txt U3,
   cterm/doc/ai/UI-STYLE.txt 3.2a.

2026.11.27 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0232): Ctrl+Y и Ctrl+Z не доходили до программы (в vim
   не работали undo/redo, в оболочке — suspend). Fyne доставляет их
   shortcut'ами `ShortcutUndo`/`ShortcutRedo`, а `pkg/fyneterm.TypedShortcut`
   такие ветви не разбирал — сочетания терялись молча. Правка в
   `pkg/fyneterm/input.go` (ветви + помощник `namedControlBytes`), `Ctrl+V`
   с пустым буфером теперь отдаёт 0x16. Регресс-стенд
   `cterm/harness/ctrl-letters.sh`; отчёт
   doc/ai/bugs/0232.cterm-ctrl-shortcut-swallow.txt.
 * ДОБАВЛЕНО (требование пользователя 2026.11.27): плашка вкладки теперь с
   общей рамкой вокруг ЗАГОЛОВКА и «×» (видно, к какой вкладке относится
   крестик), наведение на любую из кнопок подсвечивает всю плашку. Правка
   в `pkg/fyneterm` (tabs.go/tabbutton.go). Спека обновлена:
   cterm/SPEC.txt U3, cterm/doc/ai/UI-STYLE.txt 3.2a; регресс
   `pkg/fyneterm` Test_Tabs_PlaqueFrame.

2026.11.27 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0227, закрытие остатка 0224): Meta-сочетания теперь как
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
 * СТЕНД: cterm/harness/alt-shift-keys.sh: байты Meta-сочетаний на своём
   Xvfb (занятые дисплеи пропускаются, чужие процессы не снимаются),
   в `make e2e-cterm`. Фаза не-US раскладки не автоматизирована (в этой
   среде ru-раскладка грузится искажённой) - путь закрыт юнит-тестами.
 * ТЕСТЫ: pkg/fyneterm Test_EncodeKey_MetaNamedKeys,
   Test_Terminal_MetaUsesLayout, Test_KeysymRune.
 * ДОКУМЕНТАЦИЯ: doc/ai/bugs/0227, SPEC I13, TODO (пункт закрыт).

2026.11.27 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0224): в mc не открывался «Поиск файла»
   (`Find = alt-question` = ESC "?"). Alt+Shift+/ уходил программе как
   ESC "/" — Fyne отдаёт клавишу по ОСНОВНОМУ имени (KeySlash = "/" и
   при Shift+/), а Shift не учитывался: `shortcutBytes` собирал руну из
   имени, EncodeKey смотрел только Ctrl/Alt. Так же теряли Shift
   Alt+Shift+1/-/=/[/; (mc/vim/emacs ждут ESC "!", ESC "_", ESC "+").
   Теперь переводит `pkg/fyneterm.shiftedSymbols` (только без Ctrl —
   Ctrl+Shift+/ остаётся 0x1f, как в xterm).
 * ТЕСТЫ: pkg/fyneterm Test_EncodeKey_ShiftedSymbols,
   Test_ShortcutBytes_ShiftedSymbol, Test_Terminal_RuneKeepsShiftIrrelevant.
 * СТЕНД: cterm/harness/alt-shift-keys.sh (hex байтов в PTY для
   Ctrl+Alt+/, Alt+Shift+/, Alt+/, Alt+Shift+1/-/=, Shift+/; на прежнем
   коде FAIL), цель `make e2e-cterm`.
 * e2e: mc под Xvfb — Alt+Shift+/ открывает «Поиск файла», Escape
   закрывает; Ctrl+Alt+/ не открывает (в mc нет такой привязки — тот же
   результат в xfce4-terminal и xterm).
 * ДОКУМЕНТАЦИЯ: doc/ai/bugs/0224, cterm/SPEC.txt (I13).

2026.11.26 [Чт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0220, паритет с xfce4-terminal / SPEC U3): новая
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
 * ТЕСТЫ: cmd/cterm/workdir_test.go - Test_InheritWorkDir (fail-open
   ветки), Test_ExtraSheetOptions (явный workdir главнее),
   Test_InheritWorkDir_PTY (реальный pty после cd),
   Test_Tabs_NewTabInheritsWorkDir (сквозной: вторая вкладка в каталоге
   foreground-процесса первой; на старом коде падает).
   `go test -tags gui -count=1 ./cmd/cterm/` - ok.
 * СТЕНД: новый cterm/harness/new-tab-workdir.sh (свой Xvfb + xdotool):
   `cd <B>`, Ctrl+Shift+T -> cwd оболочки новой вкладки = B; с
   `--workdir <A>` обе вкладки в A. На старом коде стенд FAIL.
 * ДОКУМЕНТАЦИЯ: cterm/usage.go и cterm/doc.go (--working-directory,
   workdir), doc/man/cterm.1, doc/man/cterm.yaml.5, manual RU/EN (раздел
   «Запуск»), cterm/SPEC.txt U3, cterm/FEATURES.md,
   doc/ai/bugs/0220.cterm-new-tab-workdir.txt.

2026.11.26 [Чт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0215, замечание пользователя по видеозаписи): колесо
   мыши в руководстве листало почти экран за щелчок. `helpBody.Scrolled`
   умножал дельту Fyne (`DY=25` на щелчок) на `helpWheelStep=12` — около
   300 px, то есть ~15 строк текста. Теперь шаг считается в СТРОКАХ тем
   же `pkg/fyneterm.WheelLines`, что и в терминале: один щелчок = три
   строки текста (`lineHeight()`), дробные дельты копятся (`wheelAcc`).
   `helpWheelStep` удалён; запасной коэффициент высоты строки вынесен в
   новый `cmd/cterm/const.go` (`helpLineRatio`).
 * ТЕСТЫ: Test_HelpBody_WheelStep, Test_HelpWindow_WheelScrolls — шаг
   равен трём строкам текста (дельты событий переведены на реальные,
   `WheelNotch`).
 * СТЕНД: новый cterm/harness/wheel-scroll.sh — реальный X11 + xdotool,
   щелчок колеса = 3 строки истории (`off=3`), сверка `WheelNotch` с
   дельтой драйвера (`dy=25`; прежняя формула `dy*3` давала 75 строк).
 * ДОКУМЕНТАЦИЯ: manual RU/EN (шаг колеса в истории и в руководстве),
   SPEC.txt (I7: шаг колеса 3 строки; W-раздел руководства: helpWheelStep
   удалён), doc/ai/bugs/0215.

2026.11.26 [Чт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (сборка, баг 0211): у helptext_test.go пропал тег
   `//go:build gui` (потерян при переходе на pkg/fynemd, 76267b72),
   поэтому `make vet`/`make all` падали на `undefined: newHelpBody`.
   Тег возвращён, добавлен страж Test_CtermFiles_HaveGUIBuildTag:
   перебирает *.go пакета и требует тег в каждом файле (продуктовом и
   тестовом), чтобы `make vet` без gui снова не сломался.

2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (замечание пользователя): подчёркивание заголовков тоже
   «ужасно» — убрано ВЕЗДЕ. Заголовки теперь выделяются КРУПНЫМ КЕГЛЕМ:
   H1 1.4x, H2 1.25x, H3+ 1.15x базового, с авто-уменьшением, если строка
   не влезает в ширину (шрифт моноширинный, cellW считается по строке —
   геометрия выделения и ручек остаётся точной). Bold не используется:
   полужирного моноширинного шрифта нет в каждой теме (painter тестовой
   темы Fyne падает). Шапка таблицы — базовый кегль (её отделяет ───┼───).
   Тест Test_HelpContent_HeadingSizes (кегль строк, отсутствие
   подчёркивания, вписывание в ширину).

2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (замечание пользователя): у ШАПКИ таблиц в справке убрано
   подчёркивание («это ужасно») — её и так отделяет ряд ───┼───; шапка
   рисуется обычным начертанием, заголовки разделов по-прежнему
   подчёркнуты. Тест Test_HelpContent_HeadingsBold обновлён.

2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (замечание пользователя по снимку): таблицы в справке были
   «со сдвигами» — «┼» разделителя шапки стоял на знак левее «│», вокруг
   «│» было по два пробела. Теперь строка = " ячейка │ ячейка ", правило —
   «─»*(w+2) с «┼» ТОЧНО под «│» (pkg/fynemd §4.6, переписаны
   renderTable/tableRule/padCell). Пустые ячейки справа не оставляют
   висящий «│».
 * ИСПРАВЛЕНО (баг пользователя): в обычном режиме (без --mobile) ОКНО
   справки вело себя как планшет — протяжка листала текст, а выделение
   требовало долгого нажатия (buildWindow вызывал newHelpBodyTouch).
   Теперь окно — десктопное: протяжка мышью ВЫДЕЛЯЕТ, панель действий
   появляется после выделения; встроенная справка --mobile осталась
   планшетной. Регресс Test_HelpWindow_DesktopNotTouch.

2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (U-102, запрос пользователя): справка рендерится через новый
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

2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0150): окно руководства (F1) — пункты списков больше
   не склеиваются в сплошной текст: каждый пункт с новой строки,
   продолжение с hanging-отступом по маркеру (helpJoinListItems,
   helpListMark, helpEmitListItem); таблица в узком окне переносится по
   словам, а не режется посимвольно. Тесты Test_HelpBlocks_MarkdownKinds
   (обновлён), Test_HelpBlocks_ListWrapLayout (новый).
 * ДОБАВЛЕНО (план 0063 P2/P3): ключи terminal.drag-to-wheel
   (auto|on|off, auto = вкл в --mobile) и terminal.alternate-scroll
   (умолчание вкл), разбор/валидация (fail-closed), пункты в настройках,
   переводы, WidgetConfig → fyneterm.Config; cterm/doc.go (пример YAML).
   Тесты config_test.go/Test_ParseDragToWheel.
 * ДОКУМЕНТАЦИЯ: SPEC I7/I14, SPEC-MOBILE M10.2a (снято расхождение с
   кодом), SPEC-TOUCH T3.4a, manual RU/EN, man cterm.1/cterm.yaml.5,
   TODO U-99..U-101 (выполнены).

2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ПЕРЕДЕЛАНО (замечание «не вижу маркеров выделения»): справка рисуется
   своим выделяемым представлением (моноширинная сетка, cmd/cterm/
   helpview.go) с ДВУМЯ РУЧКАМИ и подсветкой; длинное нажатие выделяет
   слово, ручки/drag меняют границы, панель «Копировать / Копировать
   всё / Отмена». Моноширинный вид — как less/man (таблицы и команды
   ровные). Старые Label-блоки и Layer убраны из справки.
   SPEC-TOUCH P5, manual RU/EN, TODO U-99.

2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (SPEC-TOUCH P5): выделение текста в справке - длинное
   нажатие включает режим выделения (протяжка выделяет текст), панель
   «Копировать / Копировать всё / Отмена»; «Отмена» возвращает прокрутку.
   Плавающий слой теперь выше панели overlay. Руководство RU/EN, TODO.

2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО: панель выделения больше НЕ widget.PopUp (overlay
   перехватывает все события — ручки не двигались). Теперь это плавающий
   объект содержимого (overlayHost), ручки работают при открытой панели;
   закрывается действием/«Отменой»/выходом из режима
   (Config.SelectionChanged). SPEC-TOUCH T4.6/T5.7, manual RU/EN.

2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (замечание пользователя): панель/ручки выделения.
   Вертикальное меню заменено компактной ГОРИЗОНТАЛЬНОЙ панелью
   (Копировать/Вставить/Выделить/Отмена), она ставится над выделением и
   не закрывает ручки (placeToolbar, Test_PlaceToolbar); SPEC-TOUCH
   T5.1/T5.7/T5.8 и руководство RU/EN/cterm.1 уточнены.

2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * УТОЧНЕНО (замечание пользователя 2026.11.25): как выделить ФРАГМЕНТ в
   --mobile. В режиме выделения протяжка расширяет диапазон (и с
   зажатым после удержания пальцем, и новым жестом); прокрутка — только
   после тапа ВНЕ выделения. SPEC-TOUCH T4.3/T4.6, руководство RU/EN,
   cterm.1, TODO.

2026.11.25 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0192): ручка высоты экранной клавиатуры при протяжке
   МЫШЬЮ из АВТО-режима скачком уводила размер в минимум. Причина:
   startSc брался как fyneosk.KeyScale()==0 («авто»), и первое же
   движение вниз давало отрицательный масштаб -> minKeyScale 0.2; шаги
   Ctrl+Alt± пересчитывали авто и работали. Введён oskEffectiveScale
   (авто -> rowH/(ширина/11)), oskScaleUnit использует его же; смещение
   берётся из DragEvent.Dragged (сумма), а не из абсолютной Position:
   ручка ездит вместе с панелью. Тесты
   Test_OSK_DragFromAutoKeepsScale, Test_OSK_DragUsesDeltaNotPosition.
 * ИСПРАВЛЕНО (баг 0193): в --mobile после --reset клавиатура стартовала
   в самом сжатом по вертикали виде. setOSK применял потолок «половина
   окна» к вырожденной канве 1 px (0.5 px) при неизвестной ширине панели:
   предел 0.0016 поднимался SetKeyScale до minKeyScale 0.2. Теперь
   oskHalfHeight игнорирует размер <= 1 px, oskScaleForHeight не считает
   предел при неизвестной ширине, 150-мс страховка старта повторяет
   applyOSKKeyScale по реальному размеру окна. Тесты
   Test_OSK_HalfHeightDegenerate,
   Test_OSK_MobileDefaultSurvivesDegenerateStart.
 * ДОБАВЛЕНО: e2e cterm/harness/osk-drag.sh (свой Xvfb+xdotool):
   --reset + --osk + протяжка ручки вниз на 40 px -> плавный key-scale
   (не 0.2); --reset + --mobile -> стартовый scale 0.85. Включён в
   `make e2e-cterm` и cterm/harness/full.sh; на старом бинарнике оба
   сценария дают 0.2 (FAIL). Отчёты 0192/0193, SPEC L6d/M5.2d уточнены.

2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (U-97/U-98, SPEC I14a/I14b): новый документ
   cterm/SPEC-TOUCH.txt - работа с тачскрином в --mobile (термины,
   прокрутка, инерция, режим выделения с ручками, меню, безопасность,
   матрица TX-01..TX-12, этапы, пакеты). SPEC.txt: I14a (инерция),
   I14b (выделение пальцем) + строки в матрице соответствия §13;
   SPEC-MOBILE §7B ссылается на SPEC-TOUCH; FEATURES.md - пункт о
   выделении/меню; TODO U-97/U-98; руководство RU/EN и cterm.1 -
   длинное нажатие, ручки, меню без «Вырезать».

2026.11.25 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (план 0062, TODO U-95, SPEC-MOBILE M11a): в мобильном
   режиме протяжка пальцем/ЛКМ ЛИСТАЕТ содержимое, как в Termux/Android:
   история терминала (fyneterm.Config.TouchScroll из cfg.Mobile),
   текст встроенной справки и список мобильных настроек. Fyne на
   десктопе drag-to-scroll не умеет - используется новый пакет
   pkg/fynetouch (Pane; Layer поверх выделяемых блоков справки, чтобы
   тапы/двойной тап/меню «Копировать»/колесо остались тексту).
 * ИЗМЕНЕНО поведение планшета: протяжка больше НЕ выделяет диапазон
   (выделение - двойной/тройной тап, одиночный тап снимает); SPEC-MOBILE
   M10.2a переписано, добавлен раздел M11a.1-M11a.9 (§7B).
 * ДОБАВЛЕНО: e2e cterm/harness/touch-scroll.sh (свой Xvfb, xdotool,
   снимки через xwd): --mobile - протяжка сдвигает экран и возврат
   пальца возвращает вид ТОЧНО; desktop - та же протяжка выделяет
   текст. Включён в `make e2e-cterm` и cterm/harness/full.sh.
 * ДОКУМЕНТАЦИЯ: cterm/manual RU+EN, doc/man/cterm.1, TODO U-95,
   план doc/ai/plans/0062.plan-cterm-touch-scroll.txt.
 * ТРЕБОВАНИЕ: в основную спецификацию ClearTERM добавлен пункт
   SPEC.txt I14 «РЕЖИМ ПРОКРУТКА ПАЛЬЦЕМ» (drag-to-scroll) с условиями:
   области действия, 1:1, направление, шаг, пределы, сохранение
   выделения тапами, приоритет элементов управления, mouse reporting/
   alt-screen, независимые пути прокрутки, отсутствие инерции, состав
   регресса; строка в матрице соответствия §13. Зеркальный пункт
   журнала работ - TODO U-96-FINGER-SCROLL-REQ (ссылается на U-95).

2026.11.25 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0190, ярлык ClearTERM/debian): не читался ~/.bashrc.
   debian-chroot без аргументов запускал только `bash -l` (login-shell
   читает профиль, но не .bashrc). Теперь `bash -l -c 'exec bash -i'`:
   профиль + интерактивный non-login с .bashrc; ветка `debian-chroot
   команда` не изменилась. Отчёт 0190.

2026.11.25 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0189): паритет Ctrl+Alt+=/- между физической и
   экранной клавиатурой. OSK отправляет символы «+»/«-»/«=», а действия
   osk-keys-up/down привязаны к KeyEqual/KeyMinus; normalizeOSKShortcutKey
   в SetShortcutHook приводит имена. Тест Test_NormalizeOSKShortcutKey;
   отчёт 0189.

2026.11.25 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0187): clamp высоты OSK считался по свёрнутому MinSize;
   свёрнутую клавиатуру можно было раздуть так, что после раскрытия (5/6
   рядов) она не влезала. Добавлены expanded rows/height; тест
   Test_OSK_CollapsedHandleRespectsExpandedRows.
 * ИСПРАВЛЕНО (баг 0188): при запуске в fullscreen клавиатура была низкой -
   osk.json не хранил scale-width, и SetKeyScale привязывал масштаб к новой
   ширине. Panel.ScaleWidth/SetScaleWidth + поле scale-width; тест
   Test_OSKState_KeyScale.

2026.11.25 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0183): при выходе в fullscreen не сохранялся размер
   клавиатуры. saveOSKState теперь вызывается в close intercept,
   OnClosed, OnEmpty и toggleFullScreen (до уничтожения окна), а не
   только по шагу/ручке/defer; key-scale не меняется. Тест OskState;
   отчёт 0183.

2026.11.25 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (запрос 2026.11.25): Ctrl+PageUp/PageDown — синонимы
   Alt+Left/Right — в вкладках больше НЕ ходят по кругу: на
   первой/последней останавливаются. Tabs.Next/Prev используют
   selectRelative с отказом за края; плитки по-прежнему цикличны.
   Тесты Test_Tabs_Switch/Test_TabSwitchKeys; SPEC U3/U9b, manual RU/EN.

2026.11.25 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (запрос 2026.11.25): Alt+Left/Right в режиме вкладок больше
   НЕ переключают по кругу: на первой/последней вкладке переход
   останавливается. Обработчик bindLayoutFocusToTabs использует
   Select(idx±1); плитки и Ctrl+PageUp/PageDown не меняются. Тест
   Test_LayoutFocusKeysTabsNoWrap; SPEC U3/U9b, manual RU/EN.

2026.11.25 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0182): `cterm --reset` не удалял osk.json - состояние
   клавиатуры (язык/key-scale/видимость) переживало сброс. Введён единый
   cterm.OSKStatePath (XDG/LOCALAPPDATA/Application Support), cmd/cterm
   делегирует ему; ResetTargets удаляет osk.json и osk-*.json (включая
   соседний с CTERM_STATE). --help/cterm.1/руководство RU/EN ссылаются на
   файл; тесты Reset; отчёт 0182.

2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕН баг 0185: размер OSK, изменённый Ctrl+Alt±/меню/сбросом, не
   сохранялся до выхода и терялся при аварийном завершении. Теперь
   stepOSKKeys/resetOSKKeys/scheduleOSKFit пишут osk.json сразу; fit
   игнорирует вырожденную высоту 1 px на первом layout (иначе старт
   затирал saved scale минимумом).
   Проверка: файл содержит key-scale до закрытия окна.

2026.11.25 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0180): на планшете Ctrl+C не останавливал find, когда
   фокус был на OSK/кнопке/канве - Fyne отдаёт ShortcutCopy канве, а
   глобального обработчика не было; 0x03 не уходил в PTY. Добавлен
   installGlobalInterruptShortcut (ShortcutCopy + Custom Ctrl+C, overlay
   настроек/справки пропускается); тест Test_GlobalInterruptHandler;
   отчёт 0180.

2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕН баг 0184: при уменьшении окна по высоте OSK мог быть выше
   окна, и нижние ряды уходили за край. overlayHost.onBottomOverflow +
   oskFitScale через 20 мс уменьшают клавиатуру до высоты окна; ручка и
   applyOSKKeyScale тоже не выходят за окно. Тесты
   Test_OSK_FitToWindowHeight/Test_OverlayLayout_BottomOverflowCallback;
   Relayout теперь явно прогоняет Layout при том же размере корня —
   иначе после смены MinSize клавиатура отрывалась/вылезала
   (Test_OverlayHost_RelayoutSameSize).

2026.11.25 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0179): паника NotInitialized (GLFW) при Ctrl+C.
   Tabs.watch после завершения процесса вызывал fyne.Do(CloseTab) ->
   Select -> OnActiveChange -> SetTitle, даже когда окно/GLFW уже
   закрывались. Добавлены Tabs.Shutdown/closed-гварды (watch/Select/
   CloseTab/updateBar), вызов Shutdown в close intercept/OnClosed/
   OnEmpty/defer; applyTitle/OnActiveChange проверяют windowClosed.
   Регресс Test_Tabs_ShutdownStopsWatchers; отчёт 0179.

2026.11.25 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0176): при нескольких плитках с РАЗВЁРНУТОЙ (zoom)
   плиткой Ctrl+Shift+стрелки не меняли окно. Fallback 0175 проверял
   только Count()>1, но не Zoomed(); теперь при zoom вызывается
   resizeWindow, как в одной вкладке. При обычных нескольких плитках -
   прежний ResizeActive. Тест Test_ResizeActionsInTilesZoomedPane;
   SPEC U4/L12; отчёт 0176.

2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕН (баг 0075): resize во время mc красил хвосты строк
   ОСНОВНОГО экрана текущим цветом пера (панелью mc), после Ctrl+O
   оставались цветные полосы. Теперь padding строки использует её
   собственный фон l.bg; регресс Test_Resize_MainPaddingUsesLineBG.

2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНЫ баги 0177/0178: (1) вертикальный размер OSK при горизонтальном
   расширении окна менялся — высота клавиш теперь фиксируется в пикселях
   (`Panel.scaleWidth`), resize окна её не меняет; ручной размер не
   клампится, авто ограничено половиной;
   (2) ручка OSK уменьшена с 8 до 4 px, чтобы не скрадывать строку
   терминала. Тесты Test_OSK_AutoClampOnWidthGrowth/ManualNotClamped/
   ResizeHandleGapMinimal; SPEC/SPEC-MOBILE/руководство обновлены.

2026.11.25 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0175): в режиме плиток при одной плите Ctrl+Shift+
   стрелки не меняли размер окна: tileHandler всегда звал ResizeActive и
   возвращался, а при одной плите сплита нет. При Count<=1 теперь
   вызывается resizeWindow, как в вкладках; при нескольких плитках -
   прежнее ResizeActive. Тест Test_ResizeActionsInTilesSinglePane;
   SPEC U4/L12; отчёт 0175.

2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (паритет вкладок/плиток, запрос 2026.11.24): Alt+Left/Right
   в режиме ВКЛАДОК переключают предыдущую/следующую вкладку (в плитках
   остаются геометрическим фокусом). bindLayoutFocusToTabs в реестре
   каждого листа; тест Test_LayoutFocusKeysSwitchTabs; SPEC U3/U9b/L10,
   manual RU/EN.

2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0174): в настройках захват Ctrl+Shift+: не работал —
   Fyne присылает ShiftLeft ещё и в TypedKey; capture принимал модификатор
   за готовую клавишу, NewBinding отвергал его, а mods уже сбрасывались.
   Теперь TypedKey игнорирует Ctrl/Alt/Shift, состояние сохраняется;
   Ctrl+Shift+: записывается как Ctrl+Shift+;. Регресс
   Test_BindingCapture. Отчёт doc/ai/bugs/0174.cterm-shortcut-capture-modifier.txt.

2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0173): сброс/рост клавиш мог сделать OSK выше
   половины высоты окна (альбом). Добавлены oskMaxHeight/oskClampScale/
   resetOSKKeyScaleClamped; ограничение применяется в reset/step/apply
   и в ручке. Реализована ручка высоты OSK (SPEC L6d/M5.2d, TODO U-94):
   drag вверх/вниз меняет key-scale, двойной клик — сброс, VResize,
   сохранение osk.json. Тесты osk_resize_test.go. pkg/fyneosk не
   менялся (другой агент).

2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ДОКУМЕНТИРОВАНО (запрос пользователя 2026.11.24): высота экранной
   клавиатуры перетаскивается мышью за верхнюю границу, как граница
   плитки; drag меняет key-scale (не размер окна), NsResize/подсветка,
   clamp, двойной клик - сброс, сохранение в osk.json. Требования:
   cterm/SPEC.txt L6d, cterm/SPEC-MOBILE.txt M5.2d; задача U-94 в
   cterm/TODO.txt. Код/OSK не менял - клавиатуру ведёт другой агент.

2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ПЛАН 0061, часть P2: terminal.copy-on-select-target
   auto|primary|clipboard|both|off (legacy copy-on-select bool; auto -
   прежнее PRIMARY); настройка в окне, --copy-on-select принимает новые
   значения, man cterm.1/cterm.yaml.5, руководство RU/EN. cterm.Config →
   fyneterm.Config.CopyOnSelectTarget. Тесты cterm/flags и pkg/fyneterm.
   Ctrl+Insert/Shift+Insert не трогал: клавиатуру ведёт другой агент.

2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ПЛАН 0061, часть P1: Shift+click расширяет выделение, Ctrl/Alt+drag -
   блочное выделение с trim, границы слова через Config.WordSeparators
   (по умолчанию пунктуация разделяет слова). Обновлены SPEC I5 и
   руководство RU/EN; тесты pkg/fyneterm. Остаток P1 - logicalLine с
   переносами, ключи cterm, Unicode/CJK. pkg/fyneosk/OSK не трогали -
   его ведёт другой агент.

2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0171): на планшете сброс высоты клавиш ставил авто
   (rowH=110 в --mobile-fullscreen) вместо мобильного умолчания 0.85;
   на Linux --mobile без fullscreen rowH=56, поэтому было ОК. Сброс
   возвращает умолчание режима (oskDefaultKeyScale), старый osk.json с
   key-scale:0 мигрирует в 0.85. Тесты Test_OSKDefaultKeyScale,
   Test_OSKReset_MobileUsesDefault. Отчёт 0171.
 * ИСПРАВЛЕНО (баг 0172): на планшете Ctrl+C не останавливал `find /`
   при оставшемся выделении - Fyne ShortcutCopy копировал и не слал 0x03.
   Теперь Ctrl+C всегда SIGINT, кроме явной привязки copy к Ctrl+C;
   Ctrl+Shift+C копирует. Тесты Test_Terminal_CtrlCAlwaysInterrupts/
   CtrlCExplicitCopy (до фикса падают). SPEC I4, руководство RU/EN.
   Отчёт 0172.

2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ЗАВЕДЁН план 0061 (паритет копирования/вставки текста с xterm, VTE,
   Konsole, kitty, Alacritty, WezTerm, Windows Terminal): матрица
   «сейчас/цель», официальные web-источники, этапы P0-P6, риски,
   «Пакеты»; TODO U-87..U-93. План связан с 0059 (тач) и закрывает
   TODO U-7г (paste safety). Требует утверждения до P1.
 * ИСПРАВЛЕНО (баг 0170): в окне справки колесо мыши прокручивало в
   обратную сторону. helpBody.Scrolled передавал +DY в scrollBy, хотя
   Fyne DY>0 - вверх, а Offset.Y+ - вниз; терминал использует правильный
   знак. Тесты Test_HelpWindow_WheelScrolls/Test_HelpBody_WheelStep
   теперь проверяют направление; отчёт
   doc/ai/bugs/0170.cterm-help-wheel-direction.txt.

2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ДОКУМЕНТИРОВАНО (руководство пользователя, RU/EN): новый раздел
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

2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * УТОЧНЕНЫ СОЧЕТАНИЯ (без конфликтов): Ctrl+Alt+K — клавиатура;
   Ctrl+Alt+= / Ctrl+Alt+- — высота, Ctrl+Alt+0 — сброс; Ctrl+Shift+0 —
   выравнивание плиток; Ctrl+Shift+; — сброс прозрачности (рядом с
   Ctrl+Shift+,/.); TabMoveTo-10 — Ctrl+Alt+Shift+0. LayoutEqualize ушёл
   с KeyEqual (иначе Matches игнорировал Shift и перехватывал Ctrl+Alt+=).
   Обновлены defaults/settings/меню/man/manual/SPEC/confdoc; тесты
   Test_Config_OSKKeysDefaults/Dispatch, Test_Keybindings_OpacityDefaults.
 * Alt+Backspace — паритет с xterm/vte: удаление слова (SPEC I13);
   pkg/fyneterm Test_Terminal_AltBackspace.

2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * УПРАВЛЕНИЕ КЛАВИАТУРОЙ: единая группа Ctrl+Alt — Ctrl+Alt+K toggle,
   Ctrl+Alt+= / Ctrl+Alt+- высота клавиш, Ctrl+Alt+0 сброс
   (keybindings.osk-keys-up/down/reset; действие/пункт меню «Reset Keys»).
   TabMoveTo 10-я позиция перенесена на Ctrl+Alt+Shift+0; LayoutEqualize —
   Ctrl+Alt+E (не KeyEqual, иначе Matches игнорировал Shift и перехватывал
   Ctrl+Alt+=). Обновлены defaults, settings, меню, man/manual/SPEC,
   generated README/confdoc; тесты Test_Config_OSKKeysDefaults/
   Test_Config_OSKKeysDispatch и меню.

2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0169, замечание пользователя): в мобильных настройках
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

2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0168): старт `cterm --osk`/`--mobile` писал дважды
   Fyne "Failed to focus object which is not part of the canvas' content".
   Причина: fyneosk.Panel зовёт onDone (SetOnDone/refocus) уже при
   первичной сборке (SetLanguage/buildLayoutPage) и при смене масштаба UI,
   до AttachTab; refocus ставил фокус на ещё не вставленный терминал.
   Теперь refocus выходит при !termAttached; после AttachTab фокус ставит
   focusActiveSheet. Регресс: cterm/harness/osk-state.sh запускает
   --mobile --osk и требует ноль "Failed to focus object" (на старом
   бинарнике 2 и FAIL). Отчёт: doc/ai/bugs/0168.cterm-osk-start-focus-error.txt.
 * ДОКУМЕНТИРОВАНО: cterm/SPEC.txt W11c (фокус при старте с OSK).

2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0167): при изменении размера клавиатуры/масштаба UI
   окно иногда «прыгало» на несколько пикселей. Причина: applyUIScaleWith
   менял клетку и высоту OSK, но не звал snap.adopt и делал no-op
   win.Resize(Canvas().Size()); первая Snap после этого считала окно
   «внешним» и выравнивала его по новой сетке+клавиатуре. Теперь есть
   adoptLayout (snap.go) - единая точка «раскладка изменилась» для
   setOSK/stepOSKKeys/applyUIScaleWith; no-op Resize убран, стартовые
   размеры (пиксели/сетка/мобильный fallback) помечаются snap.locked.
   Инвариант зафиксирован в cterm/SPEC W11b.
 * ТЕСТЫ: Test_AdoptLayout_KeyboardChangeKeepsWindow,
   Test_Snapper_FirstSnapWithoutAdoptWouldResize,
   Test_Snapper_LockedKeepsRestoredWindow, Test_AdoptLayout_NilSafe.
   Стенд X11: OSK keys/UI scale/показ-скрытие/плитки/маленькое окно/F11 -
   геометрия постоянна. Отчёт: doc/ai/bugs/0167.cterm-window-jumps-on-osk-size.txt.

2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * УСКОРЕНО включение прозрачности (0162 §5.5/§5.6; замер на планшете).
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

2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0166): cterm падал на старте на живом X11 -
   SIGABRT в glfwCreateWindow (`_glfwGrabErrorHandlerX11: Assertion
   _glfw.x11.errorHandler == NULL`). Причина: applyWindowIcon() запускал
   запись иконки через Xlib из горутины ДО win.ShowAndRun() (первая
   запись в расписании - 0 мс), одновременно с созданием окна GLFW.
   Теперь сначала win.Show() (окно создано), затем applyWindowIcon(),
   затем win.ShowAndRun(); Show идемпотентен. Проверено: 3/3 запуска без
   падения, CTERM_FRAME_CHECK и коридор/term-basics зелёные. Отчёт:
   doc/ai/bugs/0166.cterm-icon-x11-startup-crash.txt.
 * ИСПРАВЛЕНО (инцидент, не код приложения): e2e-скрипты
   (corridor.sh/fullscreen.sh) убивали ЧУЖОЙ xfwm4 через `pkill -x
   xfwm4`, из-за чего в рабочей сессии `:0` пропали рамки окон. Теперь
   скрипты запускают свой Xvfb/свой WM и снимают ТОЛЬКО свой PID;
   term-basics.sh чужой WM не трогает вовсе. Правило добавлено в
   AGENTS.md, замечание - в cterm/doc/ai/e2e-corridor.txt §3.4.

2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0164, замечание пользователя): после выхода из mc по
   F10 на экране оставались панели mc, а Ctrl+L «не очищал» терминал.
   Причина - в pkg/vt.VisibleCells (переиспользуемый снимок не очищал
   пустые/короткие строки; см. ChangeLog пакета vt). Исправление в
   pkg/vt, приложение не менялось. Регресс: cterm/harness/term-basics.sh
   (снимок окна до/после: Ctrl+L и mc/F10; до фикса красный), включён в
   `make e2e-cterm` и `cterm/harness/full.sh`.
 * ИСПРАВЛЕНО (баг 0165): при старте Fyne писал «Failed to focus object
   which is not part of the canvas' content, menu or overlays».
   focusActiveSheet теперь ставит фокус через focusTab, а focusTab не
   фокусирует неразложенный виджет (нулевой размер). Регресс
   Test_FocusTab_NotInContent.
 * ДОКУМЕНТИРОВАНО: план 0060 - типовая матрица проверок эмулятора
   (vttest, esctest2, коридор, conformance-тесты), что покрыто и остаток.

2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * Завершена оптимизация производительности кадра (баг 0162 §8.7) и
   устранены дефекты отрисовки: кадр ClearTERM отдаётся полосами, поэтому
   Fyne перезаливает только изменившиеся полосы (на мигании курсора
   ~0,2 МБ вместо 6,2 МБ); строка рисуется только в своей пиксельной
   полосе (старые символы при перерисовке больше не застревают); смена
   шрифта с теми же метриками перерисовывает кадр целиком. Изменения -
   в pkg/fyneterm, приложение (cmd/cterm) не менялось. Замер и команды
   перезамера на планшете - doc/ai/bugs/0162.cterm-frame-repaint-cost.txt.

2026.11.23 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕН баг 0162 («cterm тормозит»): см. doc/ai/bugs/
   0162.cterm-frame-repaint-cost.txt. В приложении изменений отрисовки
   нет - стоимость кадра снижена в pkg/fyneterm (кэши масок глифов и
   готового фона: 369 -> 80 мс на кадр 1800x855, ARMv7).
 * ДОБАВЛЕНО (prof.go): снятие CPU-профиля по требованию -
   CTERM_CPUPROFILE=<файл>, CTERM_CPUPROFILE_SECS=<сек, 15 по умолчанию>;
   по истечении срока профиль дописывается и процесс завершается.
   В обычном запуске (без переменной) ничего не делает. Именно так
   найдена причина тормозов: флаг сборки gui, вызов из main до
   ensureEGLPlatform.

2026.11.23 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕН баг 0161: в панели задач XFCE4 (X11) кнопка окна показывала
   заглушку вместо иконки с «$_». _NET_WM_ICON существовал, но пустой (0
   элементов): Fyne 2.8.2 пишет иконку окна отложенно и на X11 пустым
   значением, а обходная запись через Xlib завершалась после первого
   успеха и могла быть стёрта. Теперь icon.go пишет иконку по расписанию
   windowIconWrites (8 записей за ~2.5 с) через runIconWrites; регресс
   Test_Icon_WritesRepeatAfterSuccess, Test_Icon_WritesKeepGoingAfterErrors;
   на стенде 4/4 запусков с иконкой. Отчёт:
   doc/ai/bugs/0161.cterm-taskbar-icon-empty-neticon.txt. Баг 0160
   (Aurora/Wayland) — другой случай, остаётся открытым.

2026.11.23 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * РАЗОБРАН баг 0160 (плитка ClearTERM в свотчере Aurora - иконка без
   «$_»): окно не сообщает Wayland app_id. Патченный GLFW в ветке
   wl_shell зовёт только set_title (app_id есть лишь в xdg/libdecor
   ветках, в Aurora они не работают), а Fyne отдаёт заглушку
   «missing-id-…», потому что cterm создаёт приложение через app.New().
   lipstick ищет элемент лаунчера по app_id окна (SwitcherItem.qml:217)
   и рисует подстановку. Отчёт: doc/ai/bugs/0160.cterm-wayland-appid-
   taskbar-icon.txt; план - set_class в патче GLFW + app.NewWithID
   ("cterm"), регресс Test_Desktop_AppId + смоук WAYLAND_DEBUG.
   Исправление не внесено (нужна пересборка RPM и проверка на планшете).

2026.11.23 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (замечание пользователя 2026.11.23, NS220: «уровень
   прозрачности не сохраняется»): в ярлыках меню ОС
   (/usr/share/applications/cterm.desktop и cterm-debian.desktop) оказались
   аргументы `--opacity 0.7`, а флаг по SPEC C8 важнее window.yaml — уровень,
   выставленный Ctrl+Shift+comma/period или в «Настройки → Состояние»,
   исправно записывался в файл состояния и НИКОГДА не применялся (при каждом
   старте 0.7). Ярлыки исправлены (копии .bak-* рядом), в window.yaml записан
   текущий уровень 0.7. Защита от повторения: cmd/cterm
   Test_Desktop_NoStatePinningFlags — Exec= в cterm/deploy/*.desktop и
   cterm-launcher.sh не должны задавать флаги состояния (--opacity/
   --font-size/--ui-scale/-g/-F); в руководствах (ru/en §7) добавлено правило
   «стартовое значение задаётся один раз, в ярлыке его быть не должно».
   SPEC C8 не менялся: приоритет «флаги > файл состояния» остаётся, поэтому
   прозрачность, заданная в ярлыке, не сохраняется по определению.

2026.11.23 [Вс] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0156, csshd в Debian-chroot на NS220 не обслуживал
   подключения): /proc внутри chroot был ПУСТ (bind-точка отваливалась —
   /home на Aurora под autofs), и privsep-монитор не мог перезапустить себя
   через /proc/self/exe. cterm/aurora/scripts/debian-chroot монтирует
   proc/sys/devpts СВОИМИ ФС и проверяет /proc/self; deploy/csshd-chroot.service
   переведён на KillMode=control-group (stop убивает воркеры и освобождает
   2222 — раньше «осиротевший» процесс держал порт и старт падал с
   «address already in use»). Учётке в chroot задан пароль; вход проверен:
   cssh -p 2222 user@192.168.2.15 → uid=100000, в сессии работает mc.
   Тест cmd/csshd Test_CsshdChrootService; документация 08-DEVICE-FACTS §8.10.

2026.11.23 [Вс] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (U-82): csshd на планшете не запускался сам — в Debian-chroot нет
   systemd (нет PID 1), поэтому юнит внутри chroot не работает. Добавлен
   юнит systemd ХОСТА deploy/csshd-chroot.service (ExecStart =
   debian-chroot /usr/local/bin/csshd -D -f /etc/cssh/csshd.yaml,
   Restart=on-failure, RequiresMountsFor=/home/chroot/debian) + тест
   cmd/csshd Test_CsshdChrootService. Установлен и включён на NS220:
   active/enabled, слушает 2222 (22 занят системным sshd), stop освобождает
   порт. Документация: cterm/aurora/doc/08-DEVICE-FACTS.md §8.10.

2026.11.23 [Вс] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0145, «в mc не работают стрелки экранной клавиатуры»):
   панель слала жёсткие CSI-последовательности, а mc включает DECCKM и ждёт
   SS3. Теперь названные клавиши отдаются приложению (fyneosk.Sink.KeyMods →
   Panel.SetKeyMods) и кодируются терминалом (fyneterm.Terminal.SendKey с
   AppCursor и кодом Backspace); Sink.Key шлёт TypedKey вместо KeyDown.
   Test_Terminal_SendKeyAppCursor (падал до фикса),
   TestPanel_KeyModsForSpecialKeys; e2e mc (стрелка ↓ двигает подсветку).
 * ИСПРАВЛЕНО (баг 0144, «Ctrl+A выделяет всё»): Fyne отдаёт Ctrl+A как
   fyne.ShortcutSelectAll; обработчик вызывал SelectAll напрямую, и bash не
   получал 0x01. Теперь ShortcutSelectAll = обычное сочетание Ctrl+A:
   сначала привязки реестра (select-all по умолчанию на Ctrl+Shift+A), иначе
   управляющий символ в программу. Test_Terminal_CtrlASelectAll.

2026.11.23 [Вс] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0143, «не сохраняется масштаб шрифта на планшете»):
   автоподбор масштаба (U-57) перекрывал сохранённый при каждом старте, при
   выходе по сигналу состояние писалось из снимка на СТАРТЕ, обработчика
   SIGTERM не было. Теперь в состоянии есть ui-scale-auto (ручной масштаб
   не пересчитывается; Ctrl+0 возвращает автоподбор), состояние
   сохраняется ДО закрытия окна по SIGTERM/SIGINT/SIGHUP (signals.go),
   масштаб берётся живой. Test_State_UIScaleAutoRoundTrip, e2e
   harness/state-save.sh.
 * ИСПРАВЛЕНО (баги 0141/0142, системно про диалоги на планшете): в
   мобильном режиме диалоги растягиваются на 95%x85% доступной площади
   (Grow по умолчанию, подтверждения — Compact), кегль текста темы не
   меньше 18 логических px (mobileTextSize), области списка/образца
   считаются от площади диалога, образец шрифта — с учётом uiScale и не
   мельче 22 px. Тесты Test_FontDialog_UsesScreen, Test_FilePicker_UsesScreen,
   Test_MenuTouchTextSize.

2026.11.23 [Вс] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0139, системно): все модальные окна переведены на общий
   конструктор cmd/cterm/dialog.go — размер не больше канвы минус поля минус
   высота экранной клавиатуры, тело в прокрутке, кнопки всегда видны,
   центрирование по доступной области. Переведены: шрифт, цвет, путь темы,
   запись сочетания, переименование вкладки, подтверждение закрытия, файл.
   Тесты Test_AppDialog_FitsCanvas/AboveOSK + структурный страж.
 * ИСПРАВЛЕНО (баг 0138): окно прыгало и уезжало за край после --reset +
   --mobile — прижатие к низу в оконном режиме и расчёт позиции по
   логическому размеру при масштабе 1 в момент расчёта. Теперь прижимаем
   только полноэкранные представления, масштаб = max(canvas, preShowScale);
   Test_ShouldPinToBottom, e2e harness/start-modes.sh.
 * ИСПРАВЛЕНО (баг 0140): состояние клавиатуры (видимость, масштаб) не
   сохранялось без --osk. Теперь osk.json хранит visible/visible-set,
   состояние пишется всегда, --osk только принудительно показывает при
   старте, иначе восстанавливается сохранённая видимость.
   Test_OSKState_VisibleAndScaleSaved, Test_WantOSKAtStart.

2026.11.23 [Вс] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0137, пользователь: «сохранил тему под названием темы по
   умолчанию — файл создаётся, но не используется»): resolveTheme проверял
   встроенную тему ПЕРВОЙ; теперь порядок: theme.file -> файлы каталогов тем
   (theme.dir, пользовательский) -> встроенная, т.е. пользовательский файл
   перекрывает встроенную с тем же именем (удаление возвращает встроенную).
   Авто-сохранение правок при «ОК» (persistThemeDraft) использует имя
   текущей темы без суффиксов. Test_ResolveTheme_UserFileOverridesBuiltin
   (падал до фикса), Test_Settings_ThemeAutosaveOnOK; SPEC U2a-1.
 * ИСПРАВЛЕНО (баг 0135): диалог выбора цвета сжимался до MinSize (232 px),
   ползунок R/G/B ~75 px; теперь размер от канвы (320..560, не шире канвы),
   прокрутка, ползунки >=150 px. Test_ColorPicker_FitsMobile/Size.
 * ИСПРАВЛЕНО (баг 0136): старт после --reset «маргал» (компенсация DPI
   после Show, до первого кадра Fyne отдаёт Scale()==1). Теперь preShowScale
   (FYNE_SCALE/DPI монитора) применяется ДО показа окна, пост-проверка
   идемпотентна (DoAndWait). Test_DetectedScale, Test_ApplyDefaultSizeFix;
   e2e harness/start-modes.sh (FYNE_SCALE=1.4: 800x600, одна проверка).

2026.11.23 [Вс] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0135): диалог выбора цвета на планшете сжимался до
   MinSize (232 px logical), ползунок R/G/B получался ~75 px и «обрезался».
   Теперь размер задаётся от канвы (320..560, не шире канвы), содержимое в
   прокрутке; ползунки >= 150 px. Test_ColorPicker_FitsMobile,
   Test_ColorPickerSize.
 * ИСПРАВЛЕНО (баг 0136, старт после --reset «маргал»): размер окна
   компенсировался ПОСЛЕ показа окна (гонка: Fyne отдаёт Scale()==1 до
   первого кадра) — окно появлялось раздутым и скачком уменьшалось. Теперь
   масштаб оценивается ДО Show (FYNE_SCALE, иначе DPI монитора — как у
   Fyne), проверка после Show идемпотентна (DoAndWait) и второй resize не
   делает: Test_DetectedScale, Test_ApplyDefaultSizeFix; e2e
   harness/start-modes.sh (FYNE_SCALE=1.4: 800x600, одна проверка).
 * СДЕЛАНО (U-71, замечание «тему сохранять не очень просто»): правки
   цветов сохраняются в файл темы при «Применить»/«ОК» (persistThemeDraft;
   встроенная тема не затеняется — суффикс -custom); без правок не пишем.
   Test_Settings_ThemeAutosaveOnOK; SPEC U2a-1.

2026.11.23 [Вс] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (требование пользователя, U-69/U-70): отдельный план выделения
   текста на планшете — doc/ai/plans/0059.plan-cterm-mobile-text-selection.txt
   (сравнение Android-канона, iOS-лупы, tmux copy-mode и терминальных
   «умных» выделений; выбранное решение: долгое нажатие = слово + маркеры +
   панель действий, снап к слову, автопрокрутка, лупа, блочное выделение,
   «выделить ссылку», клавиатурный copy mode; этапы P1-P6, риски, критерии
   приёмки, открытые вопросы Q1-Q4). Запись в PLANS-STATUS, требование
   SPEC U14, пункты TODO U-69 (план — готов, ждёт утверждения) и U-70
   (реализация по этапам).

2026.11.23 [Вс] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0132): в --mobile не было экранной клавиатуры — регресс
   правки cfg.OSK=cfg.MobileFullScreen; теперь OSK включается в любом
   мобильном режиме, а рост окна до 800x743 устранён в подгонке
   (snapper.locked — размер по умолчанию не выравнивается под клетки).
 * ИСПРАВЛЕНО (баг 0133): --osk прижимало окно к низу в смешанных единицах
   (логический размер × масштаб поверх вычитания из физического экрана) —
   при DPI 1.4 окно уезжало за экран; bottomPinnedPosition считает всё в
   физических пикселях и не уводит окно за пределы.
 * ИСПРАВЛЕНО (баг 0134): Ctrl+PgUp/PgDn с экранной клавиатуры не
   переключали вкладки/плитки — в fyneosk.sendKey сочетания предлагались
   только при Shift (m&1); теперь любой модификатор (m != 0) идёт сначала в
   приложение (Registry.DispatchShortcut), иначе — в PTY как раньше.
 * ТЕСТЫ: Test_Flags_Mobile, Test_BottomPinnedPosition, Test_TabActions,
   TestPanel_ShortcutHook_CtrlSpecial (падал до фикса), e2e
   cterm/harness/start-modes.sh; отчёты doc/ai/bugs/0132..0134.

2026.11.23 [Вс] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (U-67, замечание пользователя): первый старт давал окно
   1134x825 вместо 800x600 — Fyne меряет в логических единицах и умножает
   на масштаб канвы (DPI ОС ~1.4). Теперь при размере по умолчанию масштаб UI
   = 1/масштаб_канвы, окно = 800x600/масштаб_канвы, компенсация применяется
   после Show (до показа Fyne отдаёт Scale()==1): окно ровно 800x600
   физических пикселей, сетка 80x25 при любом DPI; явный --ui-scale
   отключает компенсацию. Тест Test_DefaultSizeForScale, e2e
   cterm/harness/desktop-default-size.sh (FYNE_SCALE=1.4).

2026.11.23 [Вс] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (требование пользователя, U-66): уточнены режимы старта после
   --reset: (1) десктоп — 800x600/80x25/1.0; (2) десктоп -F — тот же кегль,
   просто больше клеток; (3) --mobile без --mobile-fullscreen — тоже
   800x600/80x25/1.0, клавиатура автоматически НЕ включается (было: окно
   росло до 800x743 на высоту клавиатуры); (4) --mobile --mobile-fullscreen
   — автоподбор под 80..82 колонки портрета. Правка cterm/flags.go
   (cfg.OSK = cfg.MobileFullScreen), Test_WantsDesktopDefaultSize,
   e2e cterm/harness/desktop-default-size.sh; SPEC W11d, SPEC-MOBILE
   M2.1a/M5.1.

2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (W11d/U-65, запрос пользователя): первый запуск на десктопе —
   главное окно 800x600 при сетке 80x25 (умолчание window.width/height);
   главнее -g, явная конфигурация, состояние окна, -F/--maximize/--mobile.
 * ИСПРАВЛЕНО (замечание «слишком большой шрифт» на десктопе): автоподбор
   масштаба U-57 теперь только для планшетного представления
   (--mobile --mobile-fullscreen) и только без явного масштаба; оконный
   --mobile на десктопе кегль не меняет (было 1.3-1.9 => до 16 pt).
   Test_MobileAutoScaleAllowed; e2e cterm/harness/desktop-default-size.sh.

2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (U-64, замечание пользователя): пункты меню «Увеличить/
   Уменьшить клавиши» показывали процент высоты («(85%)») — убрано, только
   путало (процент считался от ширины клавиши, а не от экрана). Регресс
   Test_OSKKeysLabelsNoPercent; SPEC-MOBILE M5.2b.

2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (U-57, запрос пользователя): автоподбор масштаба в --mobile —
   в портрете 80 колонок (mobileFitScale: ширина/(клетка*(80+1)), потолок
   по строкам, предел 0.1..10). Явный --ui-scale/CTERM_UI_SCALE главнее;
   Ctrl+0 возвращает к автоподобранному. На NS220: масштаб 1.48, 80x46
   (было 150x98 при кегле 12). Test_MobileFitScale; harness/mobile-fit.sh.
 * ДОБАВЛЕНО (U-58): в мобильном режиме внутренний отступ меню/списков 12
   вместо 2 — строка вдвое выше (Material 48 dp, HIG 44 pt):
   touchMenu + menuInnerPaddingTouch. Test_MenuTouchPadding.
 * ИСПРАВЛЕНО (U-59): клавиатура по умолчанию «чуть ниже» — не через
   FYNEOSK_ROW (в портрете высота ряда считается от ШИРИНЫ клавиши), а
   key-scale 0.85 (mobileOSKKeyScale, если в osk.json нет сохранённого).
   Test_MobileOSKKeyScale; harness/mobile-fit.sh сравнивает с квадратной.
 * ДОБАВЛЕНО (запрос пользователя): ярлык «ClearTERM (debian)» —
   cterm/deploy/cterm-debian.desktop (cterm-launcher ... -e
   /usr/local/bin/debian-chroot), в build-rpm.sh и cterm.spec; регресс в
   Test_DeployDesktop; установлен на NS220, сеанс Debian 12 в chroot
   проверен (cols=80, вход в chroot через setuid-хелпер).
 * ДОБАВЛЕНО (SPEC U13 / TODO U-61): проект контекстного меню по ДОЛГОМУ
   нажатию (тач): fyne.SecondaryTappable + свой таймер 500 мс в
   MouseDown(ЛКМ) для драйвера GLFW, U-62 — маркеры границ выделения.
 * ДОКУМЕНТИРОВАНО: NS220 — sudo (sudoers.d/10-user-su), локаль ru_RU.UTF-8
   в chroot Debian (locales + locale-gen + /etc/default/locale);
   cterm/aurora/doc/08-DEVICE-FACTS.md §8.9.

2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0131, «ClearTERM не стартует на NS220»): в
   cterm/deploy/cterm.desktop не было X-Nemo-Application-Type=no-invoker —
   lipstick оборачивал запуск в invoker/booster, и запуск висел десятки
   секунд (в ps копились invoker в poll). Добавлены no-invoker,
   X-Nemo-Single-Instance=no и [X-Sailjail] Sandboxing=Disabled (закрывал
   /run/display и /dev/mali0). Регресс Test_DeployDesktop.
 * ДОБАВЛЕНО (SPEC U12 / TODO U-56, запрос пользователя): выделение и
   копирование текста в окне помощи (сейчас widget.RichText — выделения
   нет): модель отрезков, выделение мышью и тачем, «Выделить всё»,
   Ctrl+C/пункт меню, копирование в буфер с сохранением переводов строк.

2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (сборка на планшете, баг 0130/цели aurora-rpm): перед сборкой
   скрипт делает `mount -o remount,exec /home` — на планшете /home noexec, и
   без этого «sh: go: Permission denied» (после перезагрузки планшета
   remount сбрасывается). Проверено: RPM 0.0.22-1 пересобран и установлен на
   NS220, приложение запускается из лаунчера (лог: mobile window 1200x1920,
   сеанс стартовал).

2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0130, планшет): «увеличить плитку» (Ctrl+Shift+стрелки,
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
 * ИСПРАВЛЕНО (баг 0129): добавление вкладок расширяло окно — tabBarScroll
   возвращал в MinSize ширину содержимого; теперь ширина как у widget.Scroll
   (панель прокручивается). Test_Tabs_BarMinSizeKeepsWindow + e2e (5 вкладок
   с длинными заголовками — окно неизменно).

2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0129, регресс): добавление вкладок расширяло ОКНО по
   горизонтали вместо прокрутки панели. Причина — обёртка tabBarScroll
   (сделана ради высоты панели в баге 0121) возвращала в MinSize ширину
   СОДЕРЖИМОГО (сумму плашек), тогда как widget.Scroll намеренно отдаёт
   max(32, minSize): иначе горизонтальная прокрутка распирает родителя.
   Теперь ширина не зависит от вкладок (высота — «ряд + резерв полосы»).
   Регресс: Test_Tabs_BarMinSizeKeepsWindow (до фикса ширина контейнера
   росла) + e2e tabs-window.sh (5 вкладок с длинными заголовками — окно
   неизменно). Заодно отмечено, что артефакты mc после Ctrl+O (баг 0075)
   по-прежнему ОТКРЫТЫ.

2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО: лаунчер Aurora БЕЗ аргументов запускает
   `--mobile --mobile-fullscreen` (это планшетная точка входа; иначе из
   меню/ярлыка открывалось десктопное окно с отдельными окнами
   справки/настроек, которые на тачскрине не закрыть). Тест лаунчера:
   «без аргументов — мобильный режим».

2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (U-53): цели Makefile cterm `aurora-rpm` и
   `aurora-rpm-install` (синоним `aurora-install-rpm`). Сборка идёт НА
   ПЛАНШЕТЕ (cgo/wayland/EGL-стенд, BusyBox-rpmbuild): хост передаёт
   исходники rsync, на устройстве используется Go 1.27 (/home/opt/go127),
   патченный GLFW v3.4 (/home/opt/aurora-fyne/go-glfw34 — апстримный требует
   более новый wayland-client) и патченный Fyne (FYNE_PATCH_DIR), теги
   `gui,wayland,gles,egl` (без gui файлы cmd/cterm не собираются; теги
   передаются через запятую — ssh склеивает аргументы пробелами). Готовый
   RPM `cterm-<версия>-1.armv7hl.rpm` кладётся в `dist/` корня проекта.
   Установка: scp + `rpm -U --force --nodeps --define
   '__transaction_validation %{nil}'` (--force обязателен: NEVRA может
   совпадать), затем проверки rpm -q/лаунчер/.desktop; AURORA_RESTART=1
   перезапускает приложение от user ВСЕГДА с --mobile.
 * Скрипт: cterm/aurora/rpm/aurora-rpm.sh; тест контракта без планшета —
   cterm/aurora/rpm/aurora-rpm_test.sh (в make test через test-aurora:
   rsync, go127, glfw34, теги, rpm -U --force, --mobile в перезапуске,
   AURORA_SYNC=0).
 * cterm/aurora/env.sh приведён к стенду: PATH ищет /home/opt/go127/bin,
   GOPATH/GOCACHE — *127, добавлены AURORA_GLFW34 и FYNE_PATCH_DIR, теги
   включают gui. Документация: 06-PACKAGING.md §6.8.
 * ПРОВЕРЕНО на NS220 (USB-RNDIS root@192.168.2.15): RPM 0.0.22-1 собран из
   текущих исходников, установлен; /usr/bin/cterm-launcher запускает
   приложение от uid 100000 в --mobile --mobile-fullscreen (лог: mobile
   window orient=portrait 1200x1920, сеанс стартовал); .desktop содержит
   Exec=cterm-launcher --mobile --mobile-fullscreen.

2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (BUGS.txt п.24, баг 0125): смена высоты клавиш (Alt+Shift+=/-)
   и показ/скрытие клавиатуры (Ctrl+Alt+K) переключали активную плитку на
   первую — фокус ставился termWidget; теперь focusActiveSheet (активный
   лист). e2e: ввод остаётся в правой плитке.
 * ИСПРАВЛЕНО (BUGS.txt п.25, баг 0128): подсказки сочетаний снова
   показываются в мобильном меню (паритет с десктопом; SPEC-MOBILE M4.3
   обновлён). Тест Test_MobileMenuEntries.
 * ИСПРАВЛЕНО (BUGS.txt п.26, баг 0127): «ОК»/Enter в настройках --mobile
   ~1.6 с -> ~0.15 с: тема ставилась дважды (newTerminalTheme, затем
   newScaledTheme из applyUIScale); теперь одна установка сразу с
   масштабом и только при изменении темы/масштаба; шрифты листам — сразу
   с масштабом. applyUIScale разделён на applyUIScaleWith(s, setTheme).
 * ИСПРАВЛЕНО (BUGS.txt п.27, баг 0126): «Скрыть» и «▴» получили точную
   ширину hideShowWidth=140 px во всех режимах (было 74.9 vs 59.1).
   Тест TestPanel_HideShowSameSize.

2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0124, BUGS.txt п.7): Esc с ЭКРАННОЙ клавиатуры не
   закрывал встроенную справку/настройки, а после тапа по клавише
   переставал работать и физический Esc. Клавиши OSK шли в терминал под
   overlay, а refocus возвращал фокус терминалу. Добавлены
   overlayHost.HandleKey/Focus; Sink.Key/Special отдают клавишу текущему
   overlay (Esc закрывает, PgUp/PgDn листают), Sink.Rune/Raw не пишут в
   терминал под окном; refocus ставит фокус перехватчику overlay.
   Тест Test_OverlayHost_HandleKeyFocus; e2e Xvfb (--mobile).

2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0120, продолжение: «Shift+Up ИНОГДА работает»):
   состояние модификаторов (t.mods) больше НЕ сбрасывается в конце каждой
   обработанной клавиши — живёт от KeyDown до KeyUp (сброс также в
   FocusLost). При удержании Shift и автоповторе Up Fyne присылает только
   TypedKey(Up), и раньше после первого нажатия Shift считался отпущенным
   («то работает, то нет»). Тест Test_Terminal_ShiftScrollRepeat (3 повтора
   при нажатом Shift; до фикса падает на втором).
 * ОБНОВЛЕНО: тесты Test_Terminal_ContextMenuKeyboard и Test_Tiles_Zoom*/
   ZoomSemantics приведены к новым правилам (модификатор живёт до KeyUp;
   зум-плитка без PaneInset — как одна вкладка).

2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (BUGS.txt п.5, баг 0120): Shift+Up/Down и Shift+PgUp/PgDn с
   физической клавиатуры (Fyne присылает Shift в TypedKey — сбрасывался
   t.mods; теперь модификаторы в TypedKey игнорируются).
 * ИСПРАВЛЕНО (BUGS.txt п.17, баг 0123): одна плитка/зум = вся площадь, как
   вкладка (без PaneInset) — в mc не меняются полосы и число строк.
 * ИСПРАВЛЕНО (BUGS.txt п.11/12, баг 0117 повторно): низ вида привязан к
   последней видимой строке, пересчитывается при росте/уменьшении области,
   ввод и возврат фокуса не сбрасывают якорь.


2026.11.26 [Чт] (модель AI-ассистент, pi2) <AI/pi2>
 * ДОБАВЛЕНО (баг 0217, замечание пользователя): встроенная справка
   (окно F1, встроенный overlay, мобильное представление и «Копировать
   всё») показывает АКТУАЛЬНУЮ версию сборки. Новые `helpBuildLine()`
   (`cterm (ClearTERM) <version> (build <time>)` из cssh/version) и
   `helpMarkdown()` (`manual.WithBuildLine` над `manual.ForEnv()`);
   все точки построения руководства в cmd/cterm/help.go переведены на
   `helpMarkdown()`. В md-файлах руководства номера нет - они же идут в
   ODT/PDF, а строку подставляет бинарь при каждом открытии.
 * ТЕСТЫ: Test_HelpVersionActual (строка второй строкой руководства,
   смена version.Version сразу видна, в исходных md номера нет).
 * ДОКУМЕНТАЦИЯ: SPEC.txt U11 (строка сборки в руководстве).

2026.11.27 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (замечание товарища автора проекта): предпросмотр темы на
   вкладке «Цвета» выводил строку «red green blue yellow» ОДНИМ цветом
   (Normal 1 - красный), потому что строк было три и каждая брала один
   слот палитры; читалось как ошибка вывода цветов. Теперь каждое слово
   образца окрашено своим слотом: normal.1..normal.4 (red/green/yellow/
   blue) и bright.5..bright.7 (magenta/cyan/white), ключи берутся из
   cterm.ThemeSlots (единый источник с полями редактора, отдельной
   таблицы нет). Живой предпросмотр (правка слота) меняет только своё
   слово. Файлы: cmd/cterm/settings.go (previewArea/refreshPreview,
   previewWords вместо previewLines).
 * ТЕСТЫ: Test_Settings_PreviewPerWordColors (cmd/cterm, тег gui): слова
   сверяются с cterm.ThemeSlots, правка Normal 1 видна в своём слове и не
   задевает соседние. До правки тест падает на первом же слове («green»
   брал Normal 1).
 * ДОКУМЕНТАЦИЯ: SPEC.txt U2 п.5 - образец описывает пер-словные цвета.

2026.11.28 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0236, замечание пользователя): все кнопки панели и
   ручка плиток подсвечиваются при наведении одинаково - tileGrip стал
   отдельным виджетом с hover-заливкой tab-hover и полупрозрачной иконкой
   (0.55, при наведении 1.0; раньше LowImportance-кнопка без подсветки и
   непрозрачная иконка закрывала текст); tabFillColor для активной+
   наведённой вкладки - смесь tab-active+tab-hover (раньше наведение на
   «×» активной не меняло вид). Изменения - в общем pkg/fyneterm, поэтому
   действуют и в ClearTTY. SPEC U3/L6b, UI-STYLE, тесты
   Test_HoverAll_TabBarButtons/Test_Grip_*.

2026.11.28 [Сб, вторая итерация] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0236, цвет): подсветка при наведении стала видимой и
   выделяет кнопку: tab-hover - непрозрачная заливка 32% текста поверх
   фона (было 10% - контраст 1.2, «не видно»), hover ярче tab-active;
   у активной вкладки при наведении - tab-hover; ручка плиток при
   наведении непрозрачна. SPEC U3/L6b, UI-STYLE обновлены.
