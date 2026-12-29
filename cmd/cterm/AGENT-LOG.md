# AGENT-LOG — журнал ИИ-агента (cmd/cterm)

До 2026-12-13 файл назывался `ChangeLog.ai` (ai-rnd D-09/D-16, playbook E).


2026.12.27 [Вс] <AI/we>
 * ИЗМЕНЕНО: шаг `Ctrl+=` / `Ctrl+-` для `ui.scale` уменьшен вдвое
   по логарифмической шкале (SPEC W2a): 20 шагов вместо 10 на декаду.
   `Test_UIScaleNext` проверяет коэффициент, обратимость, сброс и пределы.
   Стенд `harness/state-save.sh` подтвердил `Ctrl+=`, сохранение и сброс
   к автоподбору в планшетном режиме.
 * ИСПРАВЛЕНО: 0252 — после --mobile в Wine сохраняется размер канвы,
   повторный запуск не уменьшает окно и сетку. Три запуска: 800×600, 80×15.
 * ИСПРАВЛЕНО: 0250 — каталоги тем и выбора шрифта зависят от ОС,
   справка не запускает профилирование.
 * ДОБАВЛЕНО: W7a — привязка подложки к HWND главного окна после Show,
   общий источник геометрии вкладок и плиток. Проверено под Wine 10.
 * ДОБАВЛЕНО: CT-0067, X3 — вход в служебный режим Wine до запуска GUI.
   Под Wine 10.0 приняты cmd.exe и Windows PowerShell 7.4.22 (план 0028 §8).

2026.12.25 [Пт] (модель AI-ассистент) <AI/pi>
 * ИСПРАВЛЕНО (баг 0243): добавлены переводы настроек терминальной
   графики в `translations/ru.json` («Терминальная графика», «Протоколы
   изображений: all, off или список через запятую (sixel, iterm2,
   kitty)»); `settings.go` (корень) — подсказка одним литералом.
   Регресс: `Test_Translations_Complete` PASS.

2026.12.24 [Чт] (модель AI-ассистент, opencode) <AI/opencode>
 * ДОБАВЛЕНО (SPEC IMG, CT-0066, план 0026, D-19): передача политики
   терминальной графики в виджет (`main.go`: `wc.Graphics =
   cfg.Terminal.GraphicsPolicy()`) и применение на ходу в настройках
   (`settings.go`: `SetGraphicsPolicy`). Тесты настроек/матрицы обновлены
   (вкладка «Совместимость»: ключ `terminal.graphics`).

2026.12.23 [Ср] (модель AI-ассистент, opencode) <AI/opencode>
 * ИСПРАВЛЕНО (баг 0242, SPEC U3/16.23): новый лист наследует логический
   рабочий каталог (симлинк `~/work`): `workdir.go` - `activeWorkDir`
   (OSC 7 с проверкой `os.SameFile` против `/proc/<pid>/cwd`, fallback
   физический путь), `logicalWorkDir` (URI, percent-decoding),
   `withPWD` (PWD в окружении); `main.go` `ptyOptions` ставит PWD для
   явного `--workdir`; `title.go` `procTitleFallback` показывает
   логический путь (`~/work`). Тесты: `workdir_test.go`
   (Test_InheritWorkDir_Logical, Test_WithPWD,
   Test_ExtraSheetOptions_PWD, Test_BashOSC7Hook_LogicalWorkDir),
   `title_test.go` (Test_ProcTitleFallback_LogicalDir).

2026.12.22 [Вт] (модель AI-ассистент) <AI/assistant>

- ИСПРАВЛЕНО (U6, баг 0121): отрисовка строк, подсветка, ручки и
  копирование используют границы графем; проверено при смене ширины.

2026.12.21 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (SPEC U13, план 0024, требование Автора): клавиатура всех
   модальных диалогов — ESC = «Отмена», ENTER = «ОК». dialog_keys.go:
   dialogKeys, keyedList, keyedSlider; dialog.go: dialogOpts.Keys и
   страховочный canvas.OnTypedKey при снятом фокусе. Проводка во всех
   диалогах: paste.go (ESC отмена, ENTER «Вставить», block — OK), osc52.go,
   link.go, tabs.go, closewin.go, menu.go (переименование), capture.go,
   colors.go (пикер цвета/путь темы), filepick.go, settings.go (шрифт).
   Тесты: dialog_keys_test.go (обработчик, все виды элементов, каждый
   диалог, структурный страж Keys), colors_test.go (распаковка keyedSlider).

2026.12.21 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (Audit-2 AUD-2-11/34/35/48/49/52/57, баги 0072/0095/0096/0109/
   0110/0113/0118): link.go — отказ Opaque/\///, полный URL в диалоге,
   CleanText для Cf/тегов; prof.go закрывает f; title.go очищает Cf/теги;
   stderr санитизируется; importThemeFrom проверяет ValidThemeName; main
   вызывает InitX11Threads до NewWithID. Тесты пакета.

2026.12.21 [Вс] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (CT-0064, SPEC 16.21, план 0022): окно настроек и встроенные
   мобильные настройки переключают вкладки/секции Super+1..9 вместо
   Alt+1..9 (SPEC U9b/U9c, SPEC-MOBILE M13.4); Alt+3 в настройках больше не
   перехватывается. Settings_test проверяет Super+3, отсутствие перехвата
   Alt+3 и модификатор Super в регистрации встроенных сочетаний.
   Комментарии main.go/menu.go о tab-select-N/tab-last - Super+N;
   tiles_test переименован в Test_TileSuperNSelectsPane; capture_test
   ждёт предупреждение systemWarning для Super+1/Super+0/Win+9;
   translations/ru.json - подсказка tabs.title-number про Super+1..9.

2026.12.18 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (Audit-1 AUD-1-11/22/23/24/25, баги 0043/0054/0055/0056/0057):
   winRef через ленивый геттер и fail-closed; очистка меток диалогов,
   предпросмотр вставки и фокус «Отмена»; закрытие окна pasteBlock;
   oskstate 0700/0600; prof.go O_EXCL. Тест `audit_ext1_test.go`.
2026.12.13 [Вс] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (CT-0062, баг 0031, план 0013): deploy_test.go проверяет
   рабочий каталог и иконку ярлыка make install: шаблон
   cterm-linux.desktop содержит Path=@HOME@ и Icon=@ICON@; установщик
   подставляет домашний каталог и абсолютный PNG; Makefile ставит PNG
   256x256, подставляет @ICON@ и удаляет Path из системного пункта меню.
   Тесты падали до фикса.
2026.12.13 [Вс] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (CT-0061, SPEC 16.19, план 0012): запись сочетания в
   настройках отслеживает Super (Win/Command) - KeyDown/KeyUp и
   игнорирование самих клавиш в TypedKey; capture_test.go проверяет
   запись Super+Left. Комментарии контекстных действий (main.go,
   tiles.go) и тестов переведены на Super+стрелки; README пересобран
   make doc.

2026.12.06 [Вс] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0029, CT-0056): F11 из РАЗВЁРНУТОГО окна оставлял
   пустую область («черновщину»). main.go:
   - preFullScreenMaximized (main.go:526..533) - признак «окно было
     развёрнуто WM» в момент входа в полный экран; ставится в
     toggleFullScreen до SetFullScreen(true) через
     fyneterm.WindowStateOf().Maximized (main.go:757..760);
   - planFullScreenExit (main.go:3667) - правило выхода: развёрнутое окно
     - только выровнять канву, обычное - прежний restoreNormalGeometry;
   - resyncCanvasAfterFullScreen (main.go:666..735) - ждёт снятия
     FULLSCREEN, сравнивает канву с realWindowSize и приводит её к ФАКТУ
     окна (Resize развёрнутого окна WM игнорирует), затем перерисовывает
     содержимое и листы; подгонка под клетки разрешается после этого;
   - отладочные записи "fullscreen on pre_maximized=…" и
     "fullscreen off restore_maximized=…" (main.go:762, 790).
 * ПРИЧИНА: rememberNormalGeometry не запоминает размер развёрнутого окна
   (баги 0020/0057), поэтому normalPixels оставался 800x475, а
   restoreNormalGeometry навязывал его после выхода из F11. WM Resize
   развёрнутого окна отвергает, Fyne считает запрос выполненным и сжимает
   канву - внутри окна 1600x974 терминал занимал 800x475.
 * ТЕСТЫ: fullscreen_test.go - Test_PlanFullScreenExit_Maximized (GUI-тег);
   e2e ../harness/fullscreen.sh - этап «F11 из развёрнутого окна» (на
   старом бинарнике FAIL, на новом PASS).
 * ДОКУМЕНТАЦИЯ: ../SPEC.txt (I12), ../doc/ai/bugs/0029, ../TODO.txt
   (CT-0056), ChangeLog.ai корня.

2026.12.05 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0024, CT-0051): Ctrl+Shift+T в окне, запущенном с
   командой (`cterm -e pi`, `-command <prog>`, terminal.command), открывал
   новую вкладку/плитку с ТОЙ ЖЕ командой, а не с оболочкой. newTabSession
   (main.go:1565) - общий StartSession для Tabs и Tiles - брал параметры
   запуска из ptyOptions(cfg), где Command/Args заполняются из
   cfg.Terminal.Command.
 * СДЕЛАНО: workdir.go - extraSheetOptions собирает параметры нового
   листа для pty БЕЗ команды (Command="", Args=nil); наследуются рабочий
   каталог активного листа (баг 0220), login, TERM, геометрия. Правило
   записано в SPEC U3/16.17 и в справке (usage.go: команда - первому
   листу).
 * ТЕСТЫ: workdir_test.go - Test_ExtraSheetOptions_NoCommand,
   Test_NewTab_NoCommand, Test_NewTab_PTYStartsShell (все три падают на
   коде до правки). Стенд: ../harness/new-tab-shell.sh (новый).
 * ДОКУМЕНТАЦИЯ: ChangeLog.ai корня, SPEC.txt, FEATURES.md, man,
   doc/ai/bugs/0024.

2026.12.04 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (наблюдение Автора: «после sudo make install пропадает ярлык
   на рабочем столе», SPEC W13a): make install ставил пункт меню Aurora
   (deploy/cterm.desktop) с Exec/TryExec=cterm-launcher. На настольном
   Linux лаунчера нет, а рабочие столы (fly на Astra, KDE, GNOME
   folder-view) СКРЫВАЮТ пункт, у которого TryExec не найден: файл лежал,
   иконки не было (воспроизведено снимками экрана: валидный TryExec -
   иконка есть, несуществующий - исчезает).
 * ДОБАВЛЕНО: deploy/cterm-linux.desktop - шаблон пункта меню для
   настольного Linux с абсолютным Exec/TryExec; @BINDIR@ подставляет
   make install из PREFIX (PREFIX не обязан быть в PATH графической
   сессии). Aurora-пункт остаётся для RPM (build-rpm.sh не менялся).
 * ДОБАВЛЕНО: scripts/install-desktop-icon.sh - ярлык cterm.desktop на
   рабочий стол пользователя, вызвавшего sudo: каталог из xdg-user-dir
   DESKTOP (fallback ~/Desktop, ~/Рабочий стол), chown на пользователя,
   чужой файл с именем cterm.desktop не перезаписывается, пакетная
   установка (DESTDIR) и отсутствие рабочего стола пропускаются молча.
 * ДОБАВЛЕНО: make install обновляет кэши update-desktop-database и
   gtk-update-icon-cache (если есть); make uninstall удаляет ярлык;
   make help дополнен.
 * ТЕСТЫ: Test_Desktop_LinuxEntry (deploy_test.go,
   -tags gui) - шаблон, подстановка @BINDIR@, отсутствие cterm-launcher
   и --mobile в действующих строках, требование к Makefile; пункт
   cterm-linux.desktop включён в проверки pinning-флагов, StartupWMClass
   и app id; Test_InstallDesktopIcon_Script - установка ярлыка во
   временный каталог, удаление через --remove, сохранение чужого файла.
   Проверено вживую: make && sudo make install, ярлык на рабочем столе,
   запуск через gtk-launch cterm открывает терминал.
 * ИСПРАВЛЕНО: `make uninstall` передавал скрипту ярлыка лишний аргумент -
   позиции сдвигались, и удалялся /root/Desktop/cterm.desktop вместо
   ярлыка пользователя. Скрипт теперь снимает --remove сдвигом аргументов,
   регресс - Test_InstallDesktopIcon_Script.

2026.12.04 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0018, SPEC X10, CT-0046): запуск без графической
   сессии (`ssh`, `cron`, `su -`, консоль) падал паникой NotInitialized
   из GLFW после того, как уже был поднят pty: Fyne лишь журналирует
   отказ glfw.Init, а первое окно паникует. Панику заменили две
   проверки: display.go - checkDisplay (ErrNoDisplay) вызывается в run
   ПОСЛЕ cterm.Setup (--help/--version/--print-config остаются
   headless) и ДО runGUI, а showAndRun превращает панику драйвера при
   показе окна в ErrDisplayFailed, чтобы уборка (windowClosed, sess.Close,
   сохранение состояния) шла обычным путём.
   - display.go: ErrNoDisplay, ErrDisplayFailed, checkDisplay, showAndRun;
   - display_unix.go: displayAvailable по DISPLAY/WAYLAND_DISPLAY/
     FYNE_PLATFORM (linux/bsd, кроме android);
   - display_other.go: заглушка для платформ с собственным оконным
     менеджером (Windows/macOS/Android/iOS) - всегда true;
   - main.go: run - checkDisplay после Warnings; runGUI - showAndRun
     вместо win.ShowAndRun, ошибка возвращается после штатной уборки.
 * ТЕСТЫ: display_test.go (Test_Display_ShowAndRunPanic),
   display_unix_test.go (Test_Display_Available,
   Test_Display_RunWithoutDisplay - run(nil) без дисплея даёт
   ErrNoDisplay, висел на fyne.Do до фикса).
   go test -tags gui -run Test_Display ./cmd/cterm - ok.
 * ПРОВЕРЕНО: `env -u DISPLAY -u WAYLAND_DISPLAY bin/cterm` -
   "cterm: no display available (set DISPLAY or WAYLAND_DISPLAY)",
   код 1, pty не запускался; `bin/cterm --version` без дисплея - код 0.
 * ОТЧЁТ: doc/ai/bugs/0018.no-display-panic.txt (был ошибочно заведён
   под номером 0006, занятым паникой при завершении по сигналу).

2026.12.04 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ЗАКРЫТО НА СТЕНДЕ (баг 0014): планшет NS220. Стендовый GLFW
   (<home>/opt/aurora-fyne/go-glfw34) получил wl_shell_surface_set_class,
   RPM 0.0.3 собран/установлен; WAYLAND_DEBUG=1 даёт одну строку
   wl_shell_surface@23.set_class("cterm"). Замечание: после правки
   стендового GLFW нужен go clean -cache — Go-кеш не увидел изменение
   C-файла заменённого модуля, и первая сборка осталась старой.

2026.12.03 [Чт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0014, перенесён из legacy-project 0160): Aurora/Wayland —
   окно не сообщало app_id, lipstick не связывал его с cterm.desktop и
   в свотчере рисовал подстановку вместо иконки «$_». Оба дефекта
   подтверждены по коду: main.go создавал приложение через app.New()
   (пустой id -> missing-id-<время>), а в createWlShellObjects патча
   GLFW не было wl_shell_surface_set_class (ветка wl_shell — единственная
   на прошивке Aurora 4.0).
   - const.go: appID = "cterm" (имя .desktop и StartupWMClass);
   - main.go: app.NewWithID(appID) вместо app.New();
   - aurora/patches/glfw-wl-shell.patch: set_class(window->wl.appId)
     после set_title, заголовки последующих хунков сдвинуты на 3 строки.
 * ТЕСТЫ: Test_Desktop_AppID (deploy_test.go) — appID не пуст и равен
   cterm, StartupWMClass совпадает в cterm.desktop и cterm-debian.desktop,
   main.go использует NewWithID, патч содержит set_class.
   go test -tags gui ./cmd/cterm -run Test_Desktop — ок.
 * ОСТАЁТСЯ СТЕНД: пересобрать GLFW с патчем и RPM, проверить
   WAYLAND_DEBUG (set_class("cterm")) и снимок свотчера.

2026.12.03 [Чт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0012, CT-0040): запуск из меню/панели оставлял
   курсор «занято» на ~10 с (таймаут xfwm4), хотя окно уже было готово:
   cterm не закрывал startup-последовательность libsn (StartupNotify=true
   в .desktop), а WM_CLASS окна GLFW брал из заголовка, поэтому
   StartupWMClass=cterm не совпадал.
   - startup.go: startupChunk, startupRemoveMessage ("remove: ID=..." без
     перевода строки - libsn берёт значение поля до пробела),
     startupInfoChunks (порции по 20 байт, первая
     _NET_STARTUP_INFO_BEGIN, нулевое завершение) и
     finishStartupNotification (DESKTOP_STARTUP_ID -> сообщение);
   - startup_x11.go: отправка порций в корневое окно X11
     (cgo/libX11, XSendEvent с маской libsn; подключение своё, на одно
     сообщение - без зависимости от ресурсов GLFW/Fyne);
     setX11WindowClass - X11InstanceName/X11ClassName из window.name;
   - startup_other.go: заглушки для Wayland/не-Linux (xdg_activation не
     реализован - SPEC X9);
   - main.go: setX11WindowClass(cfg.Window.Name) до Show и
     finishStartupNotification() после Show; const.go:
     startupInfoEnv/startupInfoChunk.
   Заодно window.name и флаги --name/--class, описанные как
   "WM_CLASS/имя окна", начали действовать (раньше значение нигде не
   использовалось).
 * ТЕСТЫ: Test_Startup_RemoveMessage (формат без "\n"),
   Test_Startup_Chunks (20-байтные порции, BEGIN/продолжение, нулевое
   завершение и дополнение) и Test_Desktop_StartupNotifyClass
   (StartupWMClass == ProgName, StartupNotify=true в обоих .desktop).
   e2e Xvfb+xfwm4+libsn: до - busy 0.30 -> 10.23 с; после - 0.30 ->
   0.70 с (класс совпал) и 0.30 -> 0.81 с при WMCLASS=other-app
   (сработало именно "remove"); WM_CLASS было "cterm - user@midipc: ~",
   стало "cterm","cterm".
 * ПРОВЕРКИ: go build -tags gui ./..., go vet (с тегом и без), gofmt -s
   чисто; go test ./..., go test -tags gui ./cmd/cterm (98 c),
   make test-gui (все пакеты, exit 0), make check - зелёные.

2026.12.03 [Чт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0011, найдено Автором): смена типа звонка в настройках
   («Применить»/«ОК») меняла размер шрифта. Первопричина: действующий
   масштаб UI живёт в состоянии окна (window.yaml), а settingsBase() брал
   ui.scale из файла конфигурации (обычно 1.0); Apply трактует
   c.UI.Scale как действующий и пересчитывает кегль (font.size * scale),
   поэтому масштаб «сбрасывался» и кегль уменьшался в scale раз - при
   ui.scale != 1 это делала ЛЮБАЯ правка. Теперь settingsBase копирует
   действующий ui.scale, как уже делает для прозрачности и режима
   раскладки.
 * ТЕСТ: Test_SettingsWindow_KeepsUIScale (масштаб 1.25, файл 1.0;
   меняется только bell; кегль и масштаб не меняются). До правки падал.

2026.12.03 [Чт] (модель AI-ассистент, pi) <AI/pi>
 * ОПТИМИЗИРОВАНО (CT-0037, план 0007, audit/0005): старт до появления
   окна ~1.5 с -> ~0.58 с (2.6x). Пиксель-в-пиксель поведение прежнее.
   - Подложка псевдопрозрачности для auto/desktop/screen больше не
     ищется и не декодируется в cterm.Setup (это было ~0.3 с до окна:
     gsettings/xfconf ~90 мс + декод JPEG 2560x1440 ~200 мс) - её грузит
     существующий фоновый preload после win.Show; предупреждения о
     недоступной подложке печатает он же (WallpaperWarnMessage, тексты
     те же). Явный файл (--wallpaper FILE) грузится при старте, как
     раньше: ошибка пути/формата видна сразу.
   - В журнал добавлена отладочная строка "wallpaper preloaded".
 * ТЕСТЫ: setup-тесты обновлены под фоновую загрузку (Setup не декодирует
   обои, ResolveWallpaper/preload даёт тот же результат); ручная
   проверка под Xvfb - прозрачное окно получает подложку, в журнале
   preload, ошибок нет. make test/test-gui зелёные.

2026.12.03 [Чт] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (SPEC U4, план 0005, CT-0033): опция layout.focus-on-pointer
   (bool, умолчание включено) - плитка становится активной от нажатия ЛКМ
   и колеса, как в GNOME Terminal/Windows Terminal; false - только клик
   (tmux/Terminator). Галочка «Фокус плиток при нажатии и прокрутке» на
   вкладке «Раскладка» (settings.go) и ключ cterm.yaml равноправны;
   применяется к открытым плиткам на «Применить» (applySettingsWall ->
   Term.SetFocusOnPointer). Config.WidgetConfig передаёт значение виджету.
 * ДОКУМЕНТАЦИЯ: doc/configs/cterm.yaml, man cterm.yaml.5, FEATURES.md,
   перевод ru.json; описания ключей пересобраны (make confdocs).

2026.12.02 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (CI): красный шаг `windows GUI build (mingw)` после бага 0006 -
   signals_other.go не был приведён к новой сигнатуре installExitSignals
   (mark, save, done) и импортировал fyne. Заглушка обновлена; проверено
   `make windows-gui` (bin/cterm.exe 29 МБ) и кросс-сборкой с mingw.

2026.12.02 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0006): паника `NotInitialized: The GLFW library is not
   initialized` при завершении по сигналу. Fyne разрушает драйвер ДО
   возврата из ShowAndRun (glfw.Terminate, затем drained), а драйвер сам
   обрабатывает SIGINT/SIGTERM (driver_desktop.go catchTerm) и
   останавливает цикл, не закрывая окно; наш обработчик получал тот же
   сигнал уже после Terminate и закрывал окно через fyne.Do -> паника.
   Теперь signals.go окно и App.Quit не трогает вовсе: поднимает
   windowClosed, сохраняет состояние в главном потоке и ждёт штатного
   выхода (appDone); SIGHUP/SIGQUIT драйвер не обрабатывает - по
   exitSignalGrace выходим сами, без обращения к Fyne. main.go: OnEmpty
   вкладок и плиток закрывают окно только пока windowClosed не поднят;
   OSK сохраняется в уборке после ShowAndRun. Регресс:
   Test_HandleExitSignals_* , Test_StopSignals_NoReaction,
   Test_InstallExitSignals_Quit. Стенд NS220: до 3 паник из 18, после -
   0 из 66; установлено в /usr/bin/cterm.

2026.12.02 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (замечание Автора): строка сборки в справке дублировала имя
   программы (`cterm (cterm) ...`); теперь `cterm <версия> ...`.
   Test_HelpVersionActual обновлён.

2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (U-11b): в окне руководства - явная кнопка «Copy All»
   (правый верхний угол поверх прокрутки, helpTopRightLayout): выделить
   весь текст через границы блоков нельзя, кнопка кладёт руководство в
   CLIPBOARD. Регресс Test_HelpWindow_CopyAllButton (gui).

2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ДОКУМЕНТИРОВАНО (TD-062/TD-063): гигиена маркеров Go-файлов - маркер
   `// EOF:` добавлен (92 файла) или приведён к концу файла с верным
   именем (34 файла). Код и поведение не менялись. Файлы:
   interrupt_test.go, osk_resize_test.go.

2026.11.30 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ДОКУМЕНТИРОВАНО (TD-061): гигиена маркера `// EOF:` - устранены
   дубли/сдвиг маркера в файлах: colors.go, colors_test.go,
   focus_test.go, help_test.go, icon_test.go, main.go, menu_test.go,
   osk_toggle_test.go, overlay_test.go, settings_test.go, snap_test.go,
   tabs_test.go, theme_scale_test.go, tiles_test.go. Код и поведение не
   менялись.

2026.11.30 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (TD-052, SPEC Q7): сообщение журнала при неудачной
   загрузке раскладок OSK было русским ("osk layouts: загрузка не
   удалась") - теперь "osk layouts: load failed"; поведение и уровень
   (Warn) не менялись.

2026.11.29 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0237, замечание товарища автора проекта 2026.11.29):
   в развёрнутой плите (Ctrl+Shift+Z) Alt+стрелки работали
   контроинтуитивно - фокус искался по невидимой геометрии раскладки.
   Поведение исправлено в общем пакете pkg/fynelayout (в зуме - по
   порядку, Up/Down - первая/последняя; в обычном виде - геометрия), в
   cterm обновлены только комментарии проводки (main.go, tiles.go).
 * ДОБАВЛЕНО: регресс через реестр приложения - tiles_focus_test.go
   (Test_ZoomedTilesArrowsByOrder, Test_VisibleTilesArrowsGeometry).
   Проверено: go test -tags gui ./cmd/cterm/ (91 с), go vet.

2026.11.28 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ИЗМЕНЕНО (требование пользователя): fallback базового заголовка окна -
   "cterm" вместо "cterm" (title.go); тесты composeTitle переведены
   на новое значение; перевод подсказки режима заголовка обновлён
   (translations/ru.json), иначе Test_Translations_NoExtra падал.
