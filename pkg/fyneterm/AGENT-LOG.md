# AGENT-LOG — журнал ИИ-агента (pkg/fyneterm)

До 2026-12-13 файл назывался `ChangeLog.ai` (ai-rnd D-09/D-16, playbook E).


2026.12.27 [Вс] <AI/we>
 * ДОБАВЛЕНО: W7a — клиентский прямоугольник Win32 относительно начала
   виртуального экрана и обои хоста из CTERM_WINE_WALLPAPER под Wine.
   Проверены координаты, DPI, неверный HWND и пиксели при переносе окна.
 * ДОБАВЛЕНО: CT-0067, X3 — сеанс ConPTY, Job Object, параметры запуска,
   режим посредника Wine 10 и интеграционные тесты Windows. Проверены
   две оболочки, resize, EOF и закрытие при заполненном канале.
 * ИСПРАВЛЕНО: 0247 — платформенные тесты отделены; 0248 — Ctrl+C
   в обработанном режиме Wine доставляется через событие консоли.

2026.12.24 [Чт] (модель AI-ассистент, opencode) <AI/opencode>
 * ДОБАВЛЕНО (SPEC IMG, CT-0066, план 0026, D-19): отрисовка терминальной
   графики в полосы кадра. `graphics.go` — `imageRect`, сравнение снимков
   размещений (`sameImagePlacement`), `imagesDirtyRows` (пометка строк при
   появлении/изменении/удалении/прокрутке), `paintImages`/`blitPlacement`
   (масштаб ближайшим соседом, альфа-смешивание premultiplied, обрезка по
   полосам dirty и границам кадра, z-порядок); `render.go` — снимок
   `VisibleImages`, пометка строк, блит после текста, `paintReferenceFrame`;
   `widget.go` — снимки `frameImages/Prev`, `frameBands`,
   `SetCellSize` при смене шрифта, `SetGraphicsPolicy`/`GraphicsPolicy`;
   `config.go` — `Config.Graphics` (all|off|список), проверка в `validate`.
   `graphics_test.go` — пиксельные тесты iTerm2/sixel/kitty, инкрементальный
   паритет с полным кадром, полупрозрачность, alt screen, политика.
 * ПРОВЕРЕНО: `go test ./pkg/fyneterm/`.

2026.12.23 [Ср] (модель AI-ассистент, opencode) <AI/opencode>
 * ИСПРАВЛЕНО (баг 0242, SPEC U3/16.23): `session_pty.go` -
   `withBashOSC7`/`bashOSC7Hook`: bash получает PROMPT_COMMAND, сообщающий
   OSC 7 с логическим `$PWD` (управляющие байты - `%XX`, `$?` сохраняется;
   существующий PROMPT_COMMAND не перезаписывается). `widget.go` -
   `Terminal.WorkingDirectory()` (OSC 7) и сохранение прежнего `cb.Title`
   при создании виджета (OSC 0/2 снова доходит до заголовка окна).
   Тесты: `title_chain_test.go` (Test_NewTerminal_PreservesTitleCallback).

2026.12.21 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0120, SPEC W2/W3): 1-px антиалиасный шов
   псевдографики на границах строк при дробной `cellH`. `paintRow`
   рисует поддерживаемую псевдографику вектором (`drawBoxVector`) в
   ФАКТИЧЕСКИЙ пиксельный прямоугольник клетки `px` (`pxX`/`pxY`), а не
   глифом из кэш-маски: банты строк чередуются floor/ceil, и маска в
   банте ceil не покрывала последний пиксель. `box.go` — уточнён
   контракт. Шрифтовой путь `drawText`/`lf.box` сохранён для прямых
   вызовов и неподдерживаемых полулиний.
 * ТЕСТЫ: fonts_test.go:Test_Render_BoxGlyphNoSeamOnFractionalCell,
   Test_Render_BoxLineNoSeamOnFractionalCell (оба падали ДО: пиксель
   {180 180 180} вместо {255 255 255} при cellH≈25,3; ПОСЛЕ — PASS).
   Баг-отчёт doc/ai/bugs/0120.block-glyph-row-seam.md, INV-R-10.

2026.12.21 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (Audit-2 AUD-2-05/06/07/08/30/31/32/40/41/48/50/51/53, баги
   0066/0067/0068/0069/0091/0092/0093/0101/0102/0109/0111/0112/0114):
   циклическое удаление маркеров bracketed paste и UTF-8 U+009B; PasteOutcome
   (Ctrl+V только при пустом буфере); PasteRisks raw C1/Cf/Bidi/теги; XInitThreads
   до UI/NewWithID, блокировка Display* owner/reader, закрытие Display* при
   отказе окна; LoadWallpaper O_NOFOLLOW+LimitReader; parseXWD границы/24bpp;
   titleHook без накопления замыканий; чтение BellMode/BracketedPasteOff под
   t.mu; trimTitle/tabtitle против Cf/тегов; независимые touch-фиксы патчеров.
   Тесты `audit_ext2_test.go`.
 * ИСПРАВЛЕНО (GLFW): пересчитаны hunk-счётчики glfw-aurora.patch, исправлены
   dead else if и NULL/повторный вход в wl_touch.

2026.12.21 [Вс] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (CT-0064, SPEC 16.21, план 0022): Super-сочетания полностью
   локальные и не попадают в PTY. EncodeKey возвращает nil при
   Modifiers.Super; Terminal.TypedRune подавляет символ, пока Super зажат
   или обработан Super-shortcut (общепроцессные superHeld/superAction:
   при переключении вкладки фокус уже на другом терминале, и локальный
   t.mods.Super сброшен FocusLost); иначе Super+1 переключала бы вкладку
   И печатала «1» программе. Комментарии подсказки title-number переведены
   на Super+1..9.
 * ТЕСТЫ: keys_test.go Test_EncodeKey_SuperIsLocal; widget_test.go
   Test_Terminal_SuperDigitDoesNotLeak (Super+1 выбирает вкладку, в PTY
   пусто; после отпускания Super цифра снова уходит). E2E:
   harness/tile-exit-cascade.sh (super+2) — PASS.

2026.12.21 [Вс] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0061, SPEC U3 п.7): нумерация вкладок в подписи
   (tabs.title-number). Номер кэшировался в tab.title и не пересчитывался
   при смене порядка/состава: CloseTab и moveLocked (MoveTab/dragBy)
   теперь вызывают recalcAllLocked() под мьютексом; NewTab/AttachTab —
   после append; attachItem (mode.go) считает заголовок после добавления
   (раньше numberLocked() до append давал 0 и номер терялся); DetachAll
   передаёт в плитки подпись без префикса (tab.displayTitleLocked(false)),
   иначе при обратной сборке номер задваивался.
 * ТЕСТЫ: tabs_test.go:Test_Tabs_TitleNumberOrder (падал ДО: после
   закрытия/MoveTab/dragBy номера не 1..N), mode_test.go:
   Test_Mode_TitleNumberRoundTrip (tabs->tiles->tabs без потери/дубля).
   Баг-отчёт doc/ai/bugs/0061.tab-number-stale.md, INV-R-06.

2026.12.18 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (Audit-1 AUD-1-03/04/05/09/10/13/20/21, баги
   0035/0036/0037/0041/0042/0045/0052/0053): XInitThreads, Xlib-типы
   uintptr и словные индексы XEvent/ABI32; fyne.Do для clipboard/OSC52;
   PasteRisks (\r/C1/U+2028/2029) и удаление терминатора bracketed paste;
   XFree до n==0 и DecodeConfig-лимиты; trimTitle без Bidi. Тесты
   `audit_ext1_test.go`, `audit_ext1_linux_test.go`.
2026.12.13 [Вс] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (CT-0061, SPEC 16.19, план 0012): поддержка модификатора
   Super в сочетаниях. Modifiers.Super; ParseBinding принимает
   Super/Win/Cmd/Command (каноническая запись - Super), String выводит
   Super, Matches сравнивает его; NewBinding отвергает сами клавиши
   Super; modsFromFyne и KeyDown/KeyUp передают состояние Super.
   Причина: умолчания фокуса/вкладок переведены на Super+стрелки,
   чтобы Alt+стрелки уходили программе (pi/vim/readline).
 * ТЕСТЫ: binding_test.go - разбор/запись/Matches, отказ голого Super;
   registry_test.go - DispatchShortcut с KeyModifierSuper;
   widget_test.go - Super+Left вызывает действие, Alt+Left/Up пишут
   CSI-последовательности. README пересобран make doc.

2026.12.11 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (CT-0059, SPEC U3, решение 16.18): подпись вкладки
   показывает номер по умолчанию и не теряет его при переименовании
   (номер добавляет pkg/tabtitle.Resolve, tabtitle_test.go). Уточнены
   комментарии TabsConfig.TitleNumber и SetTitleNumber: умолчание
   задаёт приложение cterm (tabs.title-number по умолчанию true, как в
   ctty), хозяин встроенного виджета решает сам - нулевое значение
   поля означает «без номера».
 * ТЕСТЫ: Test_Tabs_TitleModes - после Rename подпись «1 · build»
   (TitleNumber true), без номера - «build»; режимы и прежние проверки
   без изменений.

2026.12.10 [Чт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0030, частично): в отрисовке кадра поставлен
   ДИАГНОСТИЧЕСКИЙ страж вместо паники. Инвариант кадра -
   len(frameCells) == cols*rows (frameGeom получает cols/rows из того же
   снимка сетки); при его нарушении paintRow (render.go) печатает ОДИН
   отчёт через fyne.LogError (длина снимка, требуемый индекс, сетка,
   размер кадра; флаг frameMismatch в widget.go) и пропускает строку, а
   rowsDiffer (frame.go) считает такую строку изменившейся (полная
   перерисовка). Паника "index out of range [140] with length 140"
   наблюдалась из тестов ctty 2026.12.10 (widget.go:1727); воспроизвести
   не удалось (юнит-стресс, 120 и 200 итераций e2e с ресайзом/зумом/
   масштабом/режимами) - баг остаётся открытым до воспроизводимого
   сценария. Регресс: render_guard_test.go (Test_Render_IndexGuard,
   Test_RowsDiffer_ShortSnapshot).

2026.12.07 [Вс] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0026, CT-0053): новая вкладка иногда оставалась без
   строки приглашения оболочки (виден был только курсор), приглашение
   появлялось лишь после нажатия клавиши. Причина - отброшенная отложенная
   перерисовка: кадр собирается из снимка экрана, отметка «кадр отрисован»
   (painted) ставится после сборки, а cb.Damage -> scheduleRefreshIn при
   painted == false (и при canvasScaleOf == 0 - виджета ещё нет на полотне)
   просто возвращал, не поставив кадр. Вывод, пришедший МЕЖДУ снимком и
   отметкой, не попадал ни в собранный кадр, ни в очередь кадров. «Не
   сразу» - потому что первые новые вкладки лечатся побочно: появляется
   панель вкладок, идёт перераскладка/resize/SIGWINCH и новый кадр; у
   следующих размер уже не меняется.
   - widget.go: Terminal.deferredReq (atomic.Uint64) - счётчик запросов
     перерисовки, которые нельзя было поставить в очередь; тестовый путь
     (noScheduledRefresh) и виджет без сеанса по-прежнему игнорируются.
   - render.go: composeFrame сразу после снимка экрана запоминает
     покрытие (frameCovered = deferredReq.Load()); paintStale() сообщает,
     что запрос пришёл ПОСЛЕ снимка; markPainted больше не возвращает
     значение (решение принимает drawStrip).
   - strips.go: stripGenerator -> drawStrip: кадр отмечается отрисованным
     и, если он не покрыл такие запросы, повторяется (planRepaint);
     порядок «markPainted, затем заявка» обязателен - иначе повтор снова
     попал бы в «заказать нельзя».
   - Test: first_frame_test.go (5 сценариев) - сценарий «вывод во время
     сборки кадра» падал до фикса; кадр, собранный ПОСЛЕ вывода, не
     повторяется (лишних кадров нет; в простое 0 кадров за 3 с).
   - Механизм подтверждён инжектором задержки в composeFrame (в коммит не
     входит): на старом коде первая строка новой вкладки - только курсор
     (190 нефоновых пикселей против 656 с приглашением).
   - Проверки: go test ./pkg/fyneterm/ ./pkg/fynelayout/, e2e-свип 30
     вкладок с задержкой старта оболочки, новый стенд
     harness/new-tab-prompt.sh.

2026.12.06 [Вс] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0027, CT-0054): полоса прокрутки панели вкладок
   накрывала нижнюю 1 px-линию рамки плашек (у кнопок «+»/«⋯» она
   оставалась видимой - «у кнопки [+] это характерно видно»).
 * ПРИЧИНА: tabBarScroll.MinSize (tabbar_theme.go) всегда прибавлял
   TabBarScrollbarSize (4 px), хотя широкая полоса при >6 вкладок равна
   TabBarScrollbarWide (8 px). container.Scroll из Fyne растягивает
   содержимое на всю высоту и рисует полосу ПОВЕРХ него - резерв ни от
   чего не защищал, полупрозрачная полоса ложилась на рамку.
 * СДЕЛАНО: tabbar_theme.go:
   - tabBarPad (строки 207..247) - раскладка «ряд сверху + пустой резерв
     под полосу снизу»: MinSize = высота ряда + pad, Layout оставляет
     снизу pad;
   - newTabBarScroll оборачивает ряд в tabBarPad (по умолчанию
     TabBarScrollbarSize), tabBarScroll.pad + setPad(p) меняют резерв;
   - tabBarScroll.MinSize (строки 273..288) = высота содержимого без
     повторного +4: панель = ряд + толщина действующей полосы.
   tabs.go:1662 - updateBarNow вызывает setPad(style.scrollbarSize())
   (4 px тонкая, 8 px широкая; компактный режим не утолщает).
 * ТЕСТЫ: tabbar_theme_test.go - Test_TabBarPad_ReservesScrollbar
   (резерв снизу, ряд заканчивается над полосой),
   Test_TabBarScroll_PadMatchesStyle (MinSize = ряд + толщина стиля; на
   старом коде «many tabs» падает: 24+8 ожидалось, было 24+4).
 * ПРОВЕРЕНО: go test ./pkg/fyneterm/, make test-gui, make check - зелено;
   снимок панели с 10 вкладками (конфигурация Автора, theme dark-green,
   ui scale 0.899): полоса ниже плашек, нижняя линия всех вкладок и «+»
   видна.
 * ДОКУМЕНТАЦИЯ: ../SPEC.txt (U3), ../doc/ai/bugs/0027, ../TODO.txt
   (CT-0054), ChangeLog.ai корня.

2026.12.04 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0023, CT-0050): завершение сеанса закрывает РОВНО СВОЙ
   лист; Ctrl+D в одной плитке больше не закрывает соседние (жалоба Автора,
   midipc). Причина: контейнеры сами ждали Session.Wait, сторожа не
   отменялись при переносе листа между вкладками и плитками и размножались
   на каждом переключении режима (N+1 после N переключений), а
   Tabs.DetachAll присваивал идентификатор по ПОЗИЦИИ (pane-%d от индекса) -
   сторож живого сеанса после закрытия соседнего листа закрывал ЧУЖУЮ
   плитку, её процесс получал SIGHUP/SIGKILL. Два сторожа одного сеанса
   вдобавок дважды вызывали CloseTab(pos) (гонка).
   - widget.go: единственный сторож на лист (WatchSession, watchOnce),
     подписка SetOnSessionExit, признак Exited (atomic); PaneID/SetPaneID -
     идентификатор принадлежит листу; Session() под мьютексом.
   - tabs.go: adopt/unadopt (подписка при подключении, отписка при
     переносе), onSessionExit -> CloseWidget (поиск по виджету, не по
     позиции), tab.alive (Running/RequestCloseTab учитывают Exited),
     selectTab(index, force) - t.active больше не пишется вне блокировки
     (DATA RACE в CloseTab, найден -race), paneSeq для стабильных номеров;
     удалены watch и запуски go t.watch (4 места).
   - tiles.go: adopt/unadopt, onSessionExit, новый CloseWidget (поиск id по
     виджету), Running не считает вышедшие сеансы, exitUI - точка подмены
     доставки в тестах; удалён watchPane.
   - mode.go: DetachAll обоих контейнеров снимают подписку (лист без
     владельца ничего не закрывает), AttachAll/attachItem/Restore
     подписывают заново и записывают номер в лист; Tabs.nextPaneID выдаёт
     номер один раз и поднимает счётчик выше номеров из плиток; удалён
     watchPane.
   - session_exit_test.go (новый): 6 регресс-тестов - каскад в плитках и
     вкладках, лист без владельца, стабильность номеров, единственность
     сторожа (счётчик Wait), выход после Shutdown. На коде до исправления
     падают (проверено сборкой HEAD в отдельном worktree), на исправленном
     зелены, в том числе под -race.
   - Стоимость: pkg/fyneterm -race 100 с (как и раньше, набор тот же).
   Проверки: go test ./pkg/fyneterm/ -race -count=1, go test ./..., go test
   -tags gui ./... под xvfb-run, make check, harness/tile-exit-cascade.sh
   (новый, e2e - на старом бинарнике «одним Ctrl+D закрыто 2 листов» на
   новом OK 3/3), tiles.sh, tab-exit.sh.

2026.12.04 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0020, CT-0048): фолбэк "тема по умолчанию" больше не
   берётся как vt.BuiltinTheme("dark") - имя умолчания задаётся в одном
   месте (vt.DefaultTheme, теперь classic). Затронуты панель вкладок
   (tabs.go barFallbackTheme), кнопки вкладки и плавающие кнопки
   (tabbutton.go, floatbutton.go), наведение/перетаскивание (tiles_drag.go),
   ручка и цвет обводки активной плитки (tiles.go).
 * ДОКУМЕНТИРОВАНО: комментарии Config.Theme и Config.normalize (у нового
   терминала тема classic), пример в doc.go.
 * ТЕСТЫ: widget_test.go - ожидание имени темы по умолчанию; проверки
   псевдопрозрачности (Test_Terminal_OpacityBlendsDarkWallpaper) и
   полупрозрачного выделения (Test_Terminal_SelectionVisible) привязаны к
   теме dark явно: у classic фон чёрный (смешение с чёрной подложкой
   вырождается), а выделение непрозрачное - инверсия.

2026.12.04 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (SPEC W7a, баг 0017, план 0008, CT-0045): поиск обоев
   рабочего стола для подложки псевдопрозрачности вынесен в таблицу
   источников (desktop_sources_linux.go) с приоритетом по
   XDG_CURRENT_DESKTOP; переменные сеанса больше не смешиваются -
   читается первая непустая (XDG_CURRENT_DESKTOP, XDG_SESSION_DESKTOP,
   DESKTOP_SESSION): у Astra DESKTOP_SESSION остаётся от другого
   рабочего стола и перебивал источник сеанса.
   Новые источники: Astra/fly-wm - desktop_fly_linux.go (файл темы
   ~/.fly/theme/current.themerc: WallPaper, WallPaperPos); KDE Plasma -
   desktop_kde_linux.go (appletsrc, Image/SlidePaths + FillMode);
   IceWM - desktop_icewm_linux.go (preferences/prefoverride);
   Fluxbox, Blackbox, openbox/fvwm/i3/bspwm/dwm, sway, Hyprland -
   desktop_wmcmd_linux.go (команды feh, nitrogen, xwallpaper, hsetroot,
   Esetroot, fbsetbg, swaybg, bsetroot; директивы bg/wallpaper/preload).
   Windows - desktop_windows.go (реестр HKCU\Control Panel\Desktop:
   WallPaper, WallpaperStyle, TileWallpaper) + desktop_win_style.go;
   macOS - desktop_darwin.go (System Events, Index.plist через plutil);
   прочие ОС - desktop_other.go (явный --wallpaper FILE).
   Общее: wallpaper_path.go (проверка файла картинки, unquote),
   desktopFileURL (%XX в путях Plasma), декодер WebP в image.go,
   expandHome через homeDir (подменяется в тестах).
 * ТЕСТЫ: desktop_test.go (build-тег linux) - fly (файл, имя без
   каталога, комментарий, стили, сеанс, отсутствие темы), KDE
   (appletsrc + FillMode), IceWM, Fluxbox, Blackbox, команды WM
   (feh/nitrogen/xwallpaper/hsetroot), sway/hyprpaper, приоритет
   источников по сеансу, winStyleFromValue. Существующие тесты
   изолированы от реального ~/.fly и от переменных окружения стенда.
 * ПРОВЕРЕНО на машине Автора (Astra 1.8 SE, fly-wm): AutoWallpaper ->
   /usr/share/wallpapers/fly-default-red.jpg, style zoomed, 6000x4000;
   cterm --opacity 0.4 - обои видны сквозь фон.

2026.12.03 [Чт] (модель AI-ассистент, pi) <AI/pi>
 * ОПТИМИЗИРОВАНО (CT-0037, план 0007, audit/0005): создание терминала
   стоило 180-220 мс на КАЖДУЮ вкладку/плитку. Первопричина - шрифты:
   четыре последовательных запуска fc-match (по 32-36 мс) и обход всех
   каталогов шрифтов (filepath.WalkDir) на каждый fallback-шрифт, без
   кэша. Теперь: fcMatch и findFontFileExact кэшируются (включая
   отрицательный ответ), четыре начертания разрешаются параллельно,
   fallback-пути ищутся параллельно, а загружаются в прежнем порядке
   (приоритет шрифта для символа сохранён). Поведение и метрики шрифтов
   не менялись: тот же файл, тот же стиль, тот же порядок fallback.
 * ТЕСТЫ: fonts_cache_test.go - кэш попадания и промаха (подставной
   fc-match со счётчиком запусков), кэш обхода каталогов, параллельное
   разрешение четырёх начертаний, конкурентный доступ к кэшу (под -race);
   Benchmark_NewTerminal. Замер: 180-220 -> 63 мс (первый) и 17 мс
   (повторные); полный тест-набор пакета ~100-114 -> ~19 с.

2026.12.03 [Чт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0010, красный CI на main): два флейка тестов пакета.
   Test_FrameCheck_UsesCapturedOverlays - горутина таймера плашки звала
   fyne.Do(Refresh), а тестовый драйвер Fyne исполняет Do в ВЫЗЫВАЮЩЕЙ
   горутине (test/driver.go), поэтому composeFrame шёл параллельно
   проверке и переиспользовал буфер кадра: got без плашки, ref с ней
   («НЕВЕРНЫЙ КАДР», 8 падений из 120 под нагрузкой). Тест отключает
   таймер (hintTimer до showResizeHint) и гасит плашку вручную.
   Тот же механизм валил Test_FrameIncremental_Overlays (run 39, GUI-шаг).
   Все три теста с плашкой используют showHintForTest: таймер не
   запускается, плашка гасится вручную.
   Test_Terminal_Scroll - вывод из одинаковых «line» ждался по первой
   строке, ScrollbackLen менялся между клампингом и проверкой; теперь
   строки разные и ждём последнюю. Поведение виджета не менялось.

2026.12.03 [Чт] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (SPEC U4, план 0005, CT-0033): Config.FocusOnPointer и
   SetFocusOnPointer - плитка становится активной от действия указателя:
   нажатие ЛКМ (в т.ч. когда жест стал выделением протяжкой) и колесо над
   ней. Так работают GNOME Terminal и Windows Terminal; false - прежнее
   поведение, фокус ставит только клик (tmux mouse=on, Terminator).
   requestFocus() вынесен из Tapped и вызывается ещё из MouseDown (ЛКМ) и
   Scrolled; Ctrl+колесо (масштаб UI) фокус не меняет.
 * ТЕСТЫ: Test_Terminal_FocusOnPointer_Press/DragKeepsFocus/Wheel/
   CtrlWheelNoFocus/MouseReporting, Test_Tiles_FocusOnPointerSelectsPane.
   До правки падали (нажатие, протяжка, колесо фокус не ставили).

2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (SPEC U8): PasteRisks(text) - эвристика небезопасной
   вставки (многострочность, трейлинг-\n, sudo/su/doas/pkexec,
   управляющие символы); Config.PasteConfirm/PasteConfirmed и проверка в
   pasteText (риск -> спросить приложение, отказ -> ничего не вставляем).
   Тесты Test_PasteRisks, Test_Terminal_PasteConfirm.

2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (U-7б): Config.ScrollOnOutput и
   Config.ScrollOnKeystrokeOff. Вывод программы возвращает вид к низу
   только при включённом ScrollOnOutput (по умолчанию нет: история не
   убегает); ввод возвращает к приглашению, если не выключен keystroke
   (по умолчанию да). Изменение scrollOff из горутины вывода - через
   fyne.Do. Тесты Test_ScrollOnOutput, Test_ScrollOnKeystroke.

2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (U-106, баг 0241): подложка после разворота окна на весь
   экран вырезалась по СТАРОМУ прямоугольнику до очередного тика опроса
   (250 мс) - фон «не на весь экран», полосы. Terminal.Resize теперь
   сразу вызывает updateWindowRect (один запрос X11 на resize); опрос
   остаётся для перемещений окна без resize. Регресс
   Test_Terminal_WallpaperMaximizeCoversScreen (падал ДО).

2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (U-104, остаток бага 0232): неизвестный тип fyne.Shortcut
   больше не теряется молча - в debug-журнал пишется «unhandled fyne
   shortcut» (тип/имя), нерасшифровываемое CustomShortcut - «shortcut
   not encodable» (ключ/модификатор). Поведение (что уходит в PTY) не
   менялось; регресс Test_Terminal_UnknownShortcutLogged.

2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (U-105, фантомный ключ темы): крестик закрытия вкладки
   рисовался theme.CancelIcon() и красился темой ПРИЛОЖЕНИЯ - ключ
   vt.Theme.TabClose не использовался. Теперь у «×» своя PNG-иконка
   (tabCloseIcon, кэш по цвету) с цветом темы панели
   (tabButtonTheme -> TabClose; альфа учитывается), при смене темы
   панель пересобирается (Tabs.SetTheme) и иконка перекрашивается.
   Тесты: Test_TabCloseIcon_Color/ThemeColor, расширен
   Test_Tabs_SetTheme. Паритет тем с Android при этом не требуется
   (решение товарища автора проекта).

2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (SPEC I7, U-11 остаток): Shift+колесо перекрывает отчёт
   мыши и листает ЛОКАЛЬНУЮ историю (как Shift при нажатиях, баг 0146);
   программа колеса не получает. Без Shift поведение прежнее. Регресс:
   Test_Terminal_ShiftWheelScrollsHistory.

2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ДОКУМЕНТИРОВАНО (TD-062/TD-063): гигиена маркеров Go-файлов - маркер
   `// EOF:` добавлен (92 файла) или приведён к концу файла с верным
   именем (34 файла). Код и поведение не менялись. Файлы:
   binding_test.go, box_test.go, config.go, cursor_test.go,
   fonts_test.go, frame.go, frame_test.go, hint_test.go, image_test.go,
   layout_test.go, mode_test.go, mouse_test.go, panenumber_test.go,
   render_cache_test.go, scrollbar_test.go, session_pipe_test.go,
   stress_test.go, strips_test.go, tabbar_theme.go, tabs_test.go,
   tiles.go, tiles_drag.go, tiles_test.go, touchscroll_test.go,
   touchselection_test.go, zz_prep_bench_test.go.

2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * РАСШИРЕНО (баг 0240): регресс-тесты и обработка краевых случаев.
   reconcileSelection: переключение normal<->alternate screen снимает
   выделение; строки, ушедшие из вида, сверяются через vt.RowCells
   (вытеснение истории обнаруживается); сравнение extras терпимо к
   отсутствию среза (история). Новые тесты:
   Test_Selection_ClearedWhenTextOverwritten,
   Test_Selection_ClearedOnHistoryEviction,
   Test_Selection_ClearedOnScreenModeSwitch,
   Test_Selection_StableFramesKeepSelection,
   Test_Selection_BlockClearedOnChange,
   Test_Selection_ShiftClickStillExtends,
   Test_Selection_SurvivesViewportScroll. Полный go test
   ./pkg/fyneterm/ - ok.

2026.11.30 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0240): выделение мышью «зависало» на прежнем месте
   экрана, когда текст под ним сдвигался/перерисовывался. Новый
   selection_reconcile.go: на кадре снимается снимок строк под
   выделением; если строка под ним изменилась (alternate screen
   vim/mc; normal screen: текст перезаписан или вытеснен историей) -
   выделение снимается; изменения других строк его не трогают;
   переключение normal<->alternate - тоже снимает. В normal screen
   выделение следует за текстом (абсолютные индексы стабильны).
   input.go: клик ЛКМ без Shift снимает выделение и УХОДИТ программе
   (как xterm/VTE) - раньше при отчёте мыши старое выделение нельзя было
   погасить. Тесты: selection_reconcile_test.go (4 регресса; два падали
   до фикса). Полный go test ./pkg/fyneterm/ - ok.

2026.11.28 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО/ИСПРАВЛЕНО (баг 0236, шестая итерация): полный паритет
   накладок-иконок «⋯» (одна вкладка, панель скрыта) и ручки 2x2 (одна
   плитка) - требование пользователя: «полное однообразие и паритет
   режиму вкладки vs плитки».
   - НОВЫЙ overlayicon.go: общие overlayMinSize/overlayLayout/
     overlayApply и overlayIconRenderer (фон + иконка). tileGrip переведён
     на них (tileGripRenderer/gripMinSize удалены) - поведение прежнее.
   - НОВЫЙ floatbutton.go: floatMenuButton вместо widget.Button для
     плавающей «⋯»: тот же отрисовщик, прозрачность 0.55 в покое,
     HoverFill+рамка и непрозрачная иконка при наведении, PointerCursor,
     Tappable (меню вкладок), тема терминала активной вкладки.
   - tabs.go: floatBtn - новый тип; barOverlayLayout.Layout считает
     размер в момент раскладки (floatSide/overlaySide: MinSize, минимум
     GripSize, TouchTarget в мобильном) - после смены кегля размеры не
     расходятся.
   - тесты: overlay_parity_test.go (Test_Overlay_ParityTabsTiles,
     Test_FloatMenuButton_Behaviour).
   - pkg/fyneterm синхронизирован с cnet (check OK), cnet: сборка/
     тесты/README.

2026.11.28 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ИЗМЕНЕНО (баг 0236, пятая итерация): наведение на «×» подсвечивает
   ТОЛЬКО кнопку крестика, а не всю плашку вкладки (требование
   пользователя: «как было, когда [X] был отдельной кнопкой»).
   - tabbutton.go: у tabCloseButton свой фон (bg) и setHover: заливка
     HoverFill + рамка tab-active-fg 1 px только кнопки; MouseIn/Out
     больше не вызывают Tabs.setHover.
   - tabs.go: tab.closeBg; в плашке «×» лежит в Stack(closeBg, closeBtn),
     слой наведения плашки (plaqueHover) перенесён ПОД ряд кнопок -
     заголовок/промежуток подсвечивают плашку, крестик - только себя.
   - тесты: hover_all_test.go (Test_HoverAll_CloseButtonLocal; case
     «close» проверяет closeBg и толщину рамки 1 px), tabs_test.go
     (слои плашки и переход заголовок→крестик).
   - pkg/fyneterm синхронизирован с cnet (check OK), cnet: сборка/тесты/
     README.

2026.11.28 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0236, четвёртая итерация): подсветка [×], [+], «⋯» и
   активной вкладки не была видна при пользовательской теме с tab-hover
   почти равным фону.
   - tabs.go/tabbutton.go/tiles_drag.go: заливка наведения берётся из
     vt.Theme.HoverFill (контраст к фону >= 3.0 гарантирован), а не из
     «сырого» TabHover.
   - НОВЫЙ plaquehover.go: прозрачный слой наведения на ВСЮ плашку
     вкладки и кнопок «+»/«⋯» - подсветка срабатывает и в промежутке
     между подписью и «×», и на отступах/рамке (раньше там была
     «мёртвая зона»: наведение в 7 px от крестика ничего не делало).
     Клики/перетаскивание слой не перехватывает (не Tappable/Draggable).
   - тесты: hover_all_test.go (Test_HoverAll_LowContrastTheme,
     Test_PlaqueHover_Callbacks), grip_hover_test.go (HoverFill,
     HoverMinContrast), tabs_test.go (плашка = фон + кнопки + слой).
   - pkg/vt и pkg/fyneterm синхронизированы с cnet (check OK), cnet -
     сборка/тесты/README.

2026.11.28 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0236, третья итерация): подсветка при наведении не
   была видна, а ручка плиток при наведении ИСЧЕЗАЛА.
   - tiles_drag.go: в Fyne canvas.Image.Translucency 0 - непрозрачно,
     1 - полностью прозрачно (шкала обратна интуитивной), поэтому
     hover-значение 1.0 стирало иконку 2x2. Теперь в покое 0.55
     (GripTranslucency), при наведении gripHoverTranslucency = 0
     (непрозрачна); добавлена рамка tab-active-fg 1 px.
   - tabs.go/tabbutton.go: при наведении плашка получает не только
     заливку TabHover (в vt стало 50%), но и утолщённую рамку
     TabFrameHoverStroke = 2 px - состояние видно даже при близких
     цветах палитры (applyTabPlaque, plaqueButton.setHover).
   - Регресс: grip_hover_test.go (Translucency 0 на наведении, рамка,
     контраст), hover_all_test.go (заливка И рамка у всех кнопок),
     Test_Theme_TabHoverVisible в pkg/vt.
   - pkg/vt и pkg/fyneterm синхронизированы с cnet (pkg-sync apply/check
     OK), README пересобраны make doc.

2026.11.28 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0235, жалоба пользователя: «полоса прокрутки при
   большом числе вкладок не перерисовывается в реальном масштабе
   времени»): `Tabs.scrollBarToActive` считал смещение панели по
   `Content.Size()`, а Fyne обновляет его в `Layout` ПОСЛЕ обновления
   полосы в том же `Refresh` - ширина всегда была на шаг старой. Теперь
   ширина берётся из `Content.MinSize()`, смещение ограничено диапазоном
   [0, content-view] и доводится до конца, когда активна ПОСЛЕДНЯЯ
   вкладка (иначе кнопка «+» в том же прокручиваемом ряду обрезана), а
   при ещё не разложенной панели планируется один отложенный повтор через
   `fyne.Do` (`barScrollPending` защищает от зацикливания).
 * ТЕСТЫ: Test_Tabs_ScrollBarReachesEnd (на прежнем коде FAIL:
   off+view=720.8 при content=772.8).
 * ДОКУМЕНТАЦИЯ: cterm/SPEC.txt U3 п.2 (прокрутка в реальном времени,
   кнопка «+»); отчёт doc/ai/bugs/0235.cterm-tabbar-scroll-lag.txt.

2026.11.27 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * УТОЧНЕНО по замечанию пользователя (продолжение правки плашки вкладки):
   рамка должна быть ОДНОЙ И ТОЙ ЖЕ у ВСЕХ плашек панели, а не только у
   активной вкладки, и кнопке «+» (а по целостности панели - и «⋯») нужна
   такая же плашка.
   - `tabFrameColor(th)` больше не различает активную/неактивную: цвет
     рамки у всех - `tab-active-fg` темы терминала; отличается только
     заливка (`tabFillColor`: активная - `tab-active`, наведение -
     `tab-hover`, иначе прозрачно);
   - `newPlaqueBg(th)` - общий фон-плашка для вкладки и кнопок панели;
   - `plaqueButton` (tabbutton.go) + `newBarPlaque`: кнопки «+» и «⋯» на
     таких же плашках с рамкой и подсветкой всей плашки при наведении
     (штатная подсветка Fyne подавлена - иначе вторая рамка внутри);
     у «⋯» рамка обновляется при смене темы (`plaqueButton.setTheme` из
     `Tabs.updateBarNow`: кнопка создаётся один раз в NewTabs);
   - плавающая «⋯» при скрытой панели (одна вкладка) намеренно БЕЗ рамки:
     это накладка поверх текста терминала, рамка принадлежит панели.
   Регресс: `Test_Tabs_PlaqueFrame` расширен (одинаковый цвет рамки у всех
   вкладок, рамка и подсветка «+», рамка «⋯»). Проверено глазами на Xvfb
   (3 вкладки, наведение на вкладку/«+»/«⋯»).

2026.11.27 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (требование пользователя 2026.11.27): заголовок вкладки и
   кнопка закрытия «×» оформлены ОДНОЙ плашкой с общей рамкой - видно,
   к какой вкладке относится крестик. Раньше фон рисовался только у
   активной вкладки, и у неактивных «×» визуально висел между заголовками.
   - `tabs.go`: плашка получает `StrokeWidth = TabFrameStroke` (1 px) и
     цвета из темы ТЕРМИНАЛА (`tabFrameColor`: активная -
     `tab-active-fg`, неактивная - `tab-active`); заливка вынесена в
     `tabFillColor` (активная - `tab-active`, наведение - `tab-hover`,
     иначе прозрачно). Ключ темы `tab-hover` до этого не использовался
     вовсе (фантомный параметр);
   - `Tabs.setHover` + счётчик `tab.hover`: наведение на ЗАГОЛОВОК ИЛИ на
     «×» подсвечивает всю плашку (счётчик, а не флаг: при переходе
     курсора между кнопками MouseOut/MouseIn приходят парой, и флаг
     гасил бы подсветку в момент, когда курсор ещё на плашке);
   - `tabbutton.go`: `tabCloseButton` (свой тип вместо голого
     widget.Button) и переопределённые MouseIn/MouseOut у `tabButton` и
     `tabCloseButton`; штатная подсветка кнопок Fyne намеренно не
     вызывается - внутри рамки появлялась бы вторая рамка.
   Регресс: `Test_Tabs_PlaqueFrame` (рамка у каждой вкладки, заголовок и
   «×» в одном Stack, цвета активной/неактивной, подсветка наведением с
   заголовка и с крестика). Проверено глазами на Xvfb (3 вкладки).
   Спецификация: cterm/SPEC.txt U3, doc/ai/UI-STYLE.txt 3.2a.
 * ДОКУМЕНТИРОВАНО: `cterm/TODO.txt` U-105 - ключ темы `tab-close` всё ещё
   не используется (крестик красит тема приложения, а не терминала).

2026.11.27 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0232): Ctrl+Z и Ctrl+Y не доходили до программы.
   Fyne доставляет эти сочетания не нажатием клавиши, а готовыми
   shortcut'ами (`fyne.ShortcutUndo`/`ShortcutRedo`,
   fyne/internal/driver/glfw/window.go:858-866), а `TypedShortcut` разбирал
   только `CustomShortcut` и Copy/Paste/Cut/SelectAll — сочетания
   исчезали молча (в bash не работал suspend, в vim — undo/redo; на
   экранной клавиатуре кнопки Ctrl+X/Ctrl+Y работали, они пишут код
   напрямую). Теперь:
   - `TypedShortcut`: ветви `*fyne.ShortcutUndo` (Ctrl+Z -> 0x1a) и
     `*fyne.ShortcutRedo` (Ctrl+Y -> 0x19); сначала привязка пользователя
     из `keybindings`, затем управляющий код (как у Ctrl+C/Ctrl+A, баги
     0172/0144);
   - новый `Terminal.namedControlBytes(letter)` — одно место для правила
     «Fyne отдал сочетание shortcut'ом» (привязка + `shortcutBytes`);
   - `*fyne.ShortcutPaste`: при пустом буфере в программу уходит 0x16
     (раньше сочетание терялось целиком); при непустом — вставка, как
     раньше (паритет с Windows Terminal, план 0061).
   Регресс: `Test_Terminal_CtrlUndoRedo`,
   `Test_Terminal_CtrlUndoExplicitBinding`; стенд
   `harness/ctrl-letters.sh` (на прежнем бинарнике `ctrl_y`,
   `ctrl_z`, `ctrl_v` = пусто).

2026.11.27 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0231): пробел уходил программе ДВАЖДЫ, а Ctrl+Space —
   пробелом вместо NUL. Fyne доставляет нажатие ключа (`TypedKey` с
   `fyne.KeySpace`) И печатный символ (`TypedRune(' ')` из char-колбэка),
   а `EncodeKey` после правки бага 0227 тоже отдавал пробел по имени
   клавиши — два байта на одно нажатие (`space` = `20 20`, замер на
   стенде). Теперь:
   - `EncodeKey`: имя `fyne.KeySpace` кодируется тем же правилом, что и
     руна (пробел убран из `plainKeys`): без модификаторов/Shift — `20`,
     Ctrl — `00` (NUL, readline set-mark), Alt — `1b 20` (Meta-Space,
     баг 0227 сохранён), Ctrl+Alt — `1b 00`;
   - `Terminal.TypedKey`: пробел БЕЗ Ctrl/Alt не пишется (его отправляет
     `TypedRune`); с Ctrl/Alt путь остаётся — GLFW там char-событие не
     присылает. Пропуск стоит после `runKeyBinding`.
   Регресс: `Test_EncodeKey_Space`, `Test_Terminal_SpaceOnce` (9 подтестов
   падали на прежнем коде), стенд `harness/space-bytes.sh`.

2026.11.27 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0229): гонка в тестах вкладок — `Tabs.mark` (вызывается
   из горутины чтения pty) перестраивал панель через `fyne.Do`, а
   тестовый драйвер Fyne выполняет `DoFromGoroutine` в ТОЙ ЖЕ горутине,
   поэтому виджеты перестраивались параллельно с Fyne-вызовами теста
   (гонка внутри кэша Fyne, `go test -race`). Добавлен `Tabs.noAsyncUI`
   (по образцу `Terminal.noScheduledRefresh`): в тестах обновление панели
   из pty-горутины пропускается, метки активности ставятся как раньше,
   панель тесты обновляют сами (`updateBarNow`).

2026.11.27 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0227): Meta-сочетания не по xterm.
   (1) ESC-префикс для Alt был только у Backspace: Alt+Tab уходил как
   обычный TAB, Alt+Enter — как CR, Alt+Esc — как ESC, Alt+Space не уходил
   вовсе, Alt+F5..F12 — без Meta. Теперь Meta = ESC-префикс для всех
   клавиш без CSI-формы (`plainKeys`; Tab — ESC TAB / ESC CSI Z, Space
   добавлен в таблицу), клавиши с CSI-формой не меняются.
   (2) Символ знака брался из таблицы US, хотя Fyne отдаёт клавишу по
   АППАРАТНОМУ коду (fyne.Key7 = "7" и на русской раскладке, где Shift+7 —
   "?"), а не-US буквы терялись целиком (CustomShortcut с пустым именем).
   Теперь символ берётся ИЗ РАСКЛАДКИ: `Terminal.KeyDown` запоминает X11
   keycode (`Physical.ScanCode`), `metaShortcutBytes` спрашивает
   XkbGetState (группа) + XkbKeycodeToKeysym (уровень: Shift), `keysymRune`
   переводит keysym в символ (ASCII/Latin-1/кириллица/Unicode-keysym;
   таблица кириллицы сгенерирована из keysymdef.h и сверена с ним). Не
   вышло (Wayland, нет X11, неизвестный keysym) — прежний путь: таблица
   US. Ctrl главнее раскладки (Ctrl+Alt+/ = 0x1f).
 * ДОБАВЛЕНО: `keylayout.go` (хук `keyRuneLayout`), `keylayout_linux.go`
   (X11 XKB через существующий purego-слой x11_linux.go),
   `keylayout_other.go` (заглушка), `keysym.go` (keysym -> символ).
 * ТЕСТЫ: keys_test.go — Test_EncodeKey_MetaNamedKeys (11 случаев),
   Test_Terminal_MetaUsesLayout; keysym_test.go — Test_KeysymRune. На
   прежнем keys.go 4 подтеста MetaNamedKeys падают (проверено git stash).
 * СТЕНД: harness/alt-shift-keys.sh — фаза US (байты Meta-сочетаний):
   на прежнем бинарнике FAIL; путь «символ из не-US раскладки» закрыт
   юнит-тестами (в этой среде ru-раскладка не воспроизводится).
 * ДОКУМЕНТАЦИЯ: doc/ai/bugs/0227, cterm/SPEC.txt (I13), cterm/TODO.txt.

2026.11.27 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0224): Meta-сочетание со ЗНАКОМ теряло Shift.
   `shortcutBytes` собирал руну из ИМЕНИ клавиши Fyne (fyne.KeySlash —
   это "/", и при Shift+/), а EncodeKey для печатных символов смотрел
   только Ctrl/Alt: Alt+Shift+/ уходил как ESC "/" (alt-slash) вместо
   ESC "?" (alt-question), и в mc не открывался «Поиск файла»
   (`Find = alt-question`). Так же страдали Alt+Shift+1/-/=/[/;/\.
   Теперь `shiftedSymbols` (keys.go) переводит основной знак в
   «шифрованный» (US), но только когда Ctrl НЕ нажат: Ctrl+Shift+/ =
   Ctrl+/ = 0x1f, Ctrl+Alt+Shift+/ = ESC 0x1f — как в xterm.
 * ИСПРАВЛЕНО (тот же баг, побочный риск): `TypedRune` больше НЕ
   передаёт Shift в EncodeKey — символ уже пришёл от раскладки
   ("/" без Shift, "?" с ним), иначе «Shift+цифра» с цифрового блока
   (NumLock) превращалась бы в знак.
 * ТЕСТЫ: keys_test.go — Test_EncodeKey_ShiftedSymbols (12 случаев),
   Test_ShortcutBytes_ShiftedSymbol (путь Fyne: CustomShortcut
   KeySlash+Alt|Shift), Test_Terminal_RuneKeepsShiftIrrelevant.
   На прежнем коде первые два падают (проверено git stash).
 * СТЕНД: harness/alt-shift-keys.sh (байты Meta-сочетаний в PTY,
   PASS/FAIL по hex), добавлен в `make e2e-cterm`.
 * ДОКУМЕНТАЦИЯ: doc/ai/bugs/0224, cterm/SPEC.txt (I13).

2026.11.26 [Чт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0215): колесо мыши листало историю на 75 строк за
   щелчок вместо трёх. Причина — единицы fyne.ScrollEvent: Scrolled.DY
   это «пиксели» Fyne (щелчок = 25 на Linux: glfw scrollSpeed), а код
   трактовал дельту как строки и умножал на 3. Теперь дельту переводит
   в строки `WheelLines(dy, *acc)`: один щелчок =
   `WheelScrollLines` (3) строки, как в xfce4-terminal/VTE; дробные
   дельты плавного колеса/тачпада копятся в `Terminal.wheelAcc`,
   смена направления начинает счёт заново. Alternate scroll (SPEC I7)
   отправляет столько же стрелок с прежним пределом
   `altScrollStepsMax`; отладочная печать при FYNETERM_DEBUG=1 —
   `wheel dy=`, `wheel lines=... off=` (итоговое смещение).
 * ДОБАВЛЕНО: `const.go` (WheelScrollLines, dragToWheelSlop,
   altScrollStepsMax, wheelAccEps), `wheel.go` (`WheelLines`),
   `wheel_notch.go` / `wheel_notch_darwin.go` (`WheelNotch` = 25 / 10 —
   значение scrollSpeed glfw-драйвера Fyne, сверяется стендом
   harness/wheel-scroll.sh).
 * ТЕСТЫ: wheel_test.go (Test_WheelLines_Units/Accumulator/
   DirectionReset, Test_Terminal_WheelScrollThreeLinesPerNotch/
   SmoothDelta, WheelReportedToProgram, WheelNoHistory); обновлены
   ожидания в mouse_drag_test.go (AlternateScrollWheel,
   WheelHistory_DesktopRegress) и touchscroll_test.go.
 * ДОКУМЕНТАЦИЯ: doc/ai/bugs/0215, руководство cterm RU/EN (шаг колеса).

2026.11.26 [Чт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0214): снятие выделения было недоступно, если программе
   включён отчёт мыши (mc/vim, mouse=a): левый клик уходит программе,
   Shift+клик только расширяет диапазон, правая кнопка по конвенции
   открывает меню, а `ClearSelection` не был привязан ни к клавише, ни к
   меню (вызывался только из тестов). Теперь нажатие ЛЮБОЙ клавиши снимает
   выделение и при этом доходит до программы (паритет с VTE/GNOME
   Terminal): new `Terminal.clearSelectionOnInput`, вызовы в TypedRune,
   TypedKey, SendKey и в ветке CustomShortcut, которая передаёт
   управляющий символ программе. В режиме выделения пальцем клавиша
   вызывает exitSelection (ручки/меню прячутся, SelectionChanged(false)).
   Привязки реестра (copy/select-all) по-прежнему выполняются ДО снятия.
 * ТЕСТЫ: Test_Terminal_KeyClearsSelection (Esc/символ/SendKey/Ctrl+буква
   снимают выделение и доходят до программы — падал до фикса),
   Test_Terminal_KeyExitsTouchSelection (падал до фикса),
   Test_Terminal_CopyBindingKeepsSelection (контроль порядка).
 * ДОКУМЕНТАЦИЯ: doc/ai/bugs/0214, руководство RU/EN (снятие выделения
   любой клавишей; правая кнопка = меню, а не сброс), ChangeLog.ai.

2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0210): Ctrl+колесо идёт через реестр действий
   (ActionZoomIn/ActionZoomOut), а не напрямую ZoomIn/ZoomOut — теперь в
   cterm оба способа меняют глобальный масштаб UI и сохраняются.
   Отладочная строка wheel dy/ctrl под FYNETERM_DEBUG=1. Тесты
   Test_Terminal_WheelZoomUsesAction/Fallback.

2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (план 0063, баг 0194): протяжка при отчёте мыши отправляет
   ДВИЖЕНИЕ (бит 32, 1002/1003; `reportsMouseDrag`, `programDragged`,
   прореживание по клетке); `Config.DragToWheel` — вертикальная протяжка
   в мобильном режиме превращается в КОЛЕСО 64/65 (порог 4 px, ось
   жеста, накопление по cellH); `Config.AlternateScrollOff` —
   alternate scroll колесом в alt-screen (стрелки ↑/↓, не больше 3);
   `SetDragToWheel`/`SetAlternateScroll`. Тесты mouse_drag_test.go.
 * ДОКУМЕНТАЦИЯ: doc.go (отчёт мыши, протяжка→колесо, alternate scroll),
   ChangeLog.ai.

2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО: Config.SelectionChanged(active bool) — приложение узнаёт о
   включении/выключении режима выделения пальцем (показ/скрытие панели
   действий). Уведомления из enterSelectionAt/exitSelection и при
   тап-выделении (двойной/тройной тап). Регресс
   Test_TouchSelection_NotifyChanged.

2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО: ручки выделения и точка меню считались от scrollOff, а
   выделение — в абсолютных координатах (posAt: ScrollbackLen()-scrollOff+
   y): при непустой истории ручки оказывались за экраном (пользователь:
   «органов управления не вижу»). Добавлен topLine(), anchor/menu его
   используют; регресс Test_TouchSelection_HandlesWithScrollback.
 * УЛУЧШЕНО: видимый радиус ручек 8..16 px с контуром цвета фона; у
   нижней видимой строки ручки рисуются НАД строкой (не уходят за
   край/под клавиатуру); при перекрытии хит-зон берётся БЛИЖАЙШАЯ ручка;
   кружок не вылезает за край кадра (clamp по X).
   Тесты Test_TouchSelection_HandlesAtBottomRow/HandlesWithScrollback.

2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (замечание пользователя 2026.11.25): после длинного
   нажатия и ОТПУСКАНИЯ пальца выделение нельзя было расширить —
   протяжка в мобильном режиме листала историю. Теперь в режиме
   выделения (selMode) любая протяжка РАСШИРЯЕТ диапазон по символам
   (не только при неотпущенном пальце), выставляет selExtend, а
   DragEnd показывает меню и НЕ запускает инерцию; прокрутка — после
   тапа вне выделения (режим снимается). Регресс:
   Test_TouchSelection_DragAfterReleaseExtends; обновлён
   Test_Terminal_TouchScrollKeepsSelection.

2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (SPEC I14a/I14b, SPEC-TOUCH T3-T5): инерция прокрутки
   пальцем (Config.TouchScroll): поле touchVel (fynetouch.Velocity),
   startTouchFling/stopTouchFling, анимация Fyne с затуханием
   (fynetouch.FlingOffset), стоп по касанию/краю, в alt-screen ≤ 2
   шагов колеса/стрелок.
 * ДОБАВЛЕНО: выделение пальцем (touchselect.go) - long-press 500 мс
   (TouchLongPressDelay/Slop) выделяет слово/строку и включает режим
   выделения; две ручки под строкой (selectionHandleRects, накладки
   кадра с overlaySave), drag ручки по символам (moveHandle), протяжка
   после удержания расширяет диапазон (extendSelectionTo), тап внутри -
   меню (Config.ContextMenu), тап вне/Esc - выход, при отчёте мыши
   режим не включается; выход при смене вкладки (Tabs.Select).
   Tapped: в мобильном режиме двойной/тройной тап включает ручки.
 * ТЕСТЫ: touchselection_test.go (Test_TouchSelection_*),
   touchscroll_test.go (Test_Terminal_TouchScrollFling*), fling_test.go
   (FlingOffset/FlingDuration/Velocity).

2026.11.25 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (план 0062, TODO U-95): Config.TouchScroll - протяжка
   ОДНИМ пальцем/нажатой ЛКМ по терминалу ЛИСТАЕТ историю (как в
   Termux/Android), а не выделяет текст. MouseDown не начинает
   выделение, Dragged копит пиксели и листает по высоте строки
   (dragScroll: дробный остаток переносится), MouseUp/DragEnd
   завершают жест. Выделение остаётся: двойной тап - слово, тройной -
   строка, одиночный снимает; Shift+клик и Ctrl/Alt-блок работают как
   раньше. При отчёте мыши жест уходит программе; в alt-screen -
   колесо 64/65 или стрелки вверх/вниз (scrollLines, SPEC-MOBILE
   M11a.6). По умолчанию режим выключен (десктопное поведение не
   меняется).
 * ТЕСТЫ: touchscroll_test.go - Test_Terminal_TouchScrollDrag/Clamps/
   Accumulates/KeepsSelection/MouseReport/AltScreen/WheelMode,
   Test_Terminal_NoTouchScrollSelects, Test_Config_TouchScrollDefault.
 * ДОКУМЕНТАЦИЯ: doc.go (жест и его место рядом с pkg/fynetouch),
   SPEC-MOBILE M11a.

2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (план 0061 P2, часть): Config.CopyOnSelectTarget
   (auto/"" — legacy bool, off, primary, clipboard, both) и
   Terminal.SetCopyOnSelectTarget/copyOnSelectNow. copy-on-select теперь
   может писать в CLIPBOARD/both, а не только в PRIMARY; неизвестное
   значение fail-closed. Тесты Test_CopyOnSelectTargetModes/
   TargetCopiesToClipboard. Ctrl+Insert/Shift+Insert не добавлял —
   клавиатуру ведёт другой агент.

2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (план 0061 P1, паритет выделения): Shift+click расширяет
   уже начатое выделение (и по-прежнему перекрывает mouse reporting);
   Ctrl+drag (VTE/GNOME) и Alt+drag (Windows Terminal) - прямоугольное
   выделение с обрезкой хвостовых пробелов; Config.WordSeparators задаёт
   границы слова (по умолчанию пунктуация не входит в слово, как в
   VTE/Windows Terminal); SelectAll сбрасывает блочный режим.
   Тесты: Test_Terminal_ShiftClickExtendsSelection,
   Test_Terminal_BlockSelection, Test_Terminal_WordSeparators,
   Test_Terminal_SelectAllAfterBlock. SPEC I5, cterm/manual RU/EN,
   doc.go. Остаток P1: логическая строка с переносами, ключи cterm,
   Unicode/CJK-таблицы.

2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0172): TypedShortcut/ShortcutCopy перехватывал Ctrl+C
   при любом выделении и копировал вместо отправки 0x03; на планшете
   оставшееся от касания выделение не давало остановить `find /`.
   Теперь Ctrl+C всегда уходит программе как SIGINT, кроме случая, когда
   пользователь ЯВНО привязал copy к Ctrl+C в keybindings; копирование -
   Ctrl+Shift+C. Регресс: Test_Terminal_CtrlCAlwaysInterrupts,
   Test_Terminal_CtrlCExplicitCopy (на старом коде первый падает).

2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (паритет с xterm/vte): Alt+Backspace (Meta-Backspace) уходил
   как обычный 0x7f, потому что Alt терялся; теперь ESC+код Backspace
   (0x1b 0x7f; при terminal.backspace=0x08 — 0x1b 0x08), readline делает
   backward-kill-word. TypedShortcut теперь раскодирует и Alt-сочетания,
   а не только Ctrl. Test_EncodeKey_Backspace, Test_Terminal_AltBackspace.
 * ИЗМЕНЕНО: OpacityReset по умолчанию — Ctrl+Shift+; (рядом с
   Ctrl+Shift+,/.), чтобы освободить Ctrl+Shift+0 для выравнивания плиток.
   Парсер понимает ":"/"colon" и печатает "Ctrl+Shift+;".
 * cterm/SPEC: I13 — требование паритета клавишных последовательностей.

2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * УСКОРЕНО включение прозрачности (0162 §5.5/§5.6), замер на планшете.
   - image.go: scaleCover и drawScaled приводят источник к *image.RGBA и
     копируют пиксели напрямую по Pix (индексы X - один раз), boxBlur -
     без замыканий/PixOffset, с таблицей целочисленного деления для
     постоянного окна. На x86: масштаб 68-73 -> 16-18 мс, desktopImage
     88-90 -> 17-20, boxBlur r=8 100-117 -> 49-54 (на ARM ожидаемо ~2x).
   - ДОБАВЛЕНО: Terminal.PrewarmWallpaper() - подготовка подложки в фоне
     (окно настроек и предзагрузка в приложении). При opacity=1 кадр
     подложку не рисует, и раньше первое включение прозрачности платило
     масштаб/размытие целиком.
   - ТЕСТЫ: Test_ScaleCover/DrawScaled/BoxBlur_MatchesNaive (быстрый путь
     попиксельно равен прежнему), Test_PrewarmWallpaper (кэш заполнен
     заранее и кадр его переиспользует); бенчмарки Benchmark_Prep_* и
     Benchmark_FrameOpacityToggle.
   - ЗАМЕР на NS220 (ARMv7, llvmpipe, окно 1188x1332, 66x37): «тихий»
     кадр с прозрачностью 231 -> 1.7-2.0 мс (~120x); первый кадр с
     прозрачностью 2335 -> 783 мс; включение прозрачности на ходу
     587 мс без прогрева -> 176 мс с прогревом (старый первый кадр
     2335 мс). Отчёт 0162 §5.5/§5.6.

2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (регресс баг 0164): Test_FrameIncremental_AltScreenRestoreNoStaleCells -
   после `?1049h`/`?1049l` (mc/vim) снимок кадра обязан совпадать с Cell,
   клеток alt-экрана в нём быть не может. Дефект был в vt.VisibleCells
   (не очищал переиспользуемые строки), но самопроверка кадра его НЕ
   видела: эталон строится по тому же снимку. Теперь виджетный уровень
   ловит расхождение снимка с аксессорами. Отчёт:
   doc/ai/bugs/0164.cterm-visiblecells-stale-artifacts.txt.
 * ЗАМЕР (0162 §5.4): после всех правок полный кадр 8.2-8.8 мс, кадр без
   изменений 0.11-0.23 мс (база 06449ab9: 49.1-49.4 мс на каждый кадр;
   заливка текстур 6 156 000 -> 194 400 Б). Правки корректности (0164)
   регресса не дали: микробенчмарк снимка +~2 мкс на кадр.
 * ПРИМЕЧАНИЕ: CTERM_FRAME_CHECK сравнивает инкрементальный кадр с полным
   по одному снимку; он не заменяет проверку «снимок == Cell/HistoryCell»
   (её делают Test_VisibleCells_MatchesAccessors и новый тест).

2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ЗАВЕРШЕНА производительность кадра (баг 0162 §8.7, §10): полосы
   вместо одного canvas.Raster + два дефекта инкрементального кадра.
   - ДОБАВЛЕНО (strips.go): кадр отдаётся горизонтальными полосами по
     2 строки сетки, у каждой свой canvas.Raster и своя текстура. Fyne
     перезаливает только полосы, пересекающие изменённые строки/области
     накладок (composeFrame возвращает frameRects; renderer.Refresh
     инвалидирует только их). Пиксели остаются в ОДНОМ буфере (t.buf), а
     полоса - представление своей части с Min=(0,0) и общей памятью: GL
     (TexImage2D) берёт её одним куском, software - draw.Draw без сдвига.
     Замер (x86_64, 1800x855, 180x45, прозрачность 0.85): полный кадр
     7.7-8.3 мс, кадр без изменений 0.13-0.22 мс; заливка текстур на «тихом»
     кадре 6 156 000 -> 194 400 Б (~32x). ARM-перезамер - в отчёте 0162.
   - ИСПРАВЛЕНО (дефект «при перерисовке остались старые символы»):
     маска глифа выступает за клетку по вертикали (псевдографика «│» на
     1 px выше клетки), и её пиксели оставались в соседней строке.
     paintRow рисует строку в под-изображение своей пиксельной полосы
     (img.SubImage(rowBand)) - строки независимы, горизонтальной обрезки
     нет (широкие глифы по-прежнему накладываются на соседнюю клетку).
     Регресс: Test_FrameIncremental_GlyphOverhangClipped.
   - ИСПРАВЛЕНО (дефект «смена шрифта не перерисовывала кадр»):
     начертание/файл шрифта с теми же метриками не меняет клеток сетки,
     поэтому старый шрифт оставался во всех строках, кроме курсорной.
     В frameKey добавлено поколение шрифта fontGen (applyFont/applyScale).
     Регресс: Test_FrameIncremental_FontGenerationRepaintsAll,
     _FontChangeBumpsGeneration.
   - ИСПРАВЛЕНО (гонка -race, была и до сессии): отложенный кадр
     планировался до первого кадра и для виджета вне полотна; тестовый
     драйвер Fyne выполняет fyne.Do в горутине вызывающего. Теперь
     scheduleRefreshIn требует painted и canvasScaleOf>0; в тестах
     кадр рисуется только явно (noScheduledRefresh). Убрало гонку в
     Test_Tabs_Position.
   - ИСПРАВЛЕНО (самопроверка кадра): накладки (плашка размера,
     полоса прокрутки) зависят от времени, и эталон CTERM_FRAME_CHECK
     пересчитывал их заново - на resize плашка успевала истечь между
     кадром и эталоном и проверка давала ~10 тыс. ложных «неверных»
     пикселей. Теперь frameOverlays считается ОДИН раз на кадр, им же
     рисуется эталон (frameOverlays/drawOverlays/paintReferenceFrame/
     checkFrame). Проверено GUI-прогоном на X11 (масштаб 1.26,
     прозрачность 0.75, 6 resize через xdotool): 0 расхождений.
     Регресс: Test_FrameCheck_UsesCapturedOverlays (падал до фикса).
   - ИСПРАВЛЕНО (дефект «область под исчезнувшей накладкой замерзает»):
     overlaySave.restore восстанавливал копию пикселей под накладкой на
     КАЖДОМ следующем кадре. После исчезновения плашки размера/полосы
     прокрутки изменения содержимого в этой области стирались - область
     застревала со старым изображением до полной перерисовки. Найдено
     самопроверкой кадра на реальном GUI (после resize под плашкой
     оставались старые строки). Теперь restore одноразовый (сбрасывает
     прямоугольник). Регресс:
     Test_FrameIncremental_OverlayDisappearNoFreeze (падал до фикса).
   - АНАЛИТИКА ЦЕНЫ (баг 0162 §11): +855 строк прод-кода и +872 строк
     тестов на три пакета (pkg/fyneterm +780/+805, pkg/vt +44/+67,
     cmd/cterm +31/0), +542 строк комментариев; в pkg/fyneterm это
     +7.3% прод-кода, но тестов добавлено больше, чем кода. Рост оплачен
     измеримым выигрышем (369->80 мс полный кадр, 67->0.9 мс кадр без
     изменений на ARMv7; 6.2->0.19 МБ заливки текстур). Новые сущности
     по одной на каждый найденный дефект, у каждой регресс; сдвиг кадра
     при прокрутке и свой painter осознанно не делались.
   - ТЕСТЫ: strips_test.go (покрытие кадра, общая память/оба
     отрисовщика Fyne, пиксельное равенство, обновление только грязных
     полос, resize, накладки, Benchmark_Strips_Incremental с upload_B);
     frame_test.go - два регресса дефектов. Полный прогон пакета и
     -race зелёные (кроме пре-существующей гонки панели вкладок, баг
     0163). Отчёт: doc/ai/bugs/0162.cterm-frame-repaint-cost.txt.

2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО: самопроверка кадра для реального устройства (переменная
   окружения CTERM_FRAME_CHECK=1): после каждого кадра рисуется полный
   эталон (paintReferenceFrame) и сравнивается пиксельно с
   инкрементальным, расхождения печатаются в stderr («НЕВЕРНЫЙ КАДР
   WxH: N пикселей, с (x,y) по (x,y)», checkFrame). Нужна потому, что
   артефакты на планшете (шрифт, DPI, композитор, llvmpipe) не
   воспроизводятся на стенде. По умолчанию выключена (стоимость - второй
   полный кадр).
 * ТЕСТЫ: Test_FrameCheck_ReportsMismatch (детектор обязан замечать порчу
   кадра), Test_FrameCheck_NoMismatchOnIncremental (на обычной
   последовательности кадров расхождений нет).

2026.11.24 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (баг 0162 §8, инкрементальный кадр): виджет помнит снимок
   сетки прошлого кадра и перерисовывает только изменившиеся строки плюс
   строку курсора (frame.go: frameGeom/frameKey/rowsDiffer/overlaySave,
   render.go: drawFrame/dirtyRows/paintRow/cursorState). Строки выбираются
   СРАВНЕНИЕМ снимков, а не флагами «грязных строк»: пропущенное изменение
   дало бы застрявший кадр. Накладки (полоса прокрутки, номер плитки,
   плашка) восстанавливают пиксели под собой (в обратном порядке) - иначе
   повторное наложение темнило их. Попутно: снимок сетки одним запросом
   (vt.VisibleCells вместо трёх мьютексов на клетку) и быстрый блит маски
   глифа (blitGlyph/blitMaskOver: формула drawGlyphOver с делением на
   константу вместо переменного 65535 - на ARMv7 нет аппаратного деления).
 * ИЗМЕРЕНО (1800x855, 180x45, прозрачность 0.85, ARMv7): полный кадр
   73,4 -> 67,2 мс; кадр без изменений - 0,9 мс (было 67 мс). Баг 0162 §5.
 * ТЕСТЫ: frame_test.go - инкрементальный кадр пиксельно РАВЕН полному
   после любой последовательности изменений (ввод, атрибуты, прокрутка,
   псевдографика, широкие символы, выделение, тема, прозрачность,
   накладки, мигание курсора, сдвиг отступа); бенчмарки
   Benchmark_FrameFull / Benchmark_FrameIncremental.
 * СЛЕДУЮЩИЙ ШАГ (не сделано): кадр - один canvas.Raster на всё окно, а
   Fyne создаёт текстуру на объект, т.е. Refresh перезаливает 6,2 МБ;
   нужен кадр из полос (штатная гранулярность Fyne, ср. widget.TextGrid).

2026.11.23 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0162, «cterm тормозит»): кадр стоил сотни миллисекунд
   CPU - каждый глиф растеризовался заново в каждом кадре, а
   полупрозрачный фон окна заливался поверх подложки заново.
   - ДОБАВЛЕНО: кэш масок глифов (fonts.go: glyphCache/glyphMask/
     rasterizeGlyph, loadedFace.glyphs; ключ «руна + псевдографика»).
     Маска не зависит от цвета и строится вызовом face.Glyph в точку
     (0,0); границы берутся у растеризатора, а не у GlyphBounds
     (нехинтованный бокс обрезал штрихи). drawText выводит маску через
     draw.DrawMask (blitGlyph); синтетическое жирное - второй blit +1 px.
   - ДОБАВЛЕНО: выбор начертания сведён в pickFace(r, bold, italic, box);
     face/boxFace делегируют ему (поведение прежнее).
   - ДОБАВЛЕНО: кэш готового фона кадра wallComp (render.go:
     drawBackground/paintBackground/bgStamp, widget.go: поля и сброс в
     invalidateWallpaper): копия 7 мс вместо полупрозрачной заливки 94 мс.
   - Замер (ARMv7, llvmpipe, окно 1800x855, сетка 180x45): кадр с
     прозрачностью 369 мс -> 80 мс; непрозрачный 247 мс (та же
     пропорция). Микробенчмарки: копия подложки 7 мс, заливка с альфой
     94 мс, бокс-блюр r=8 однократно 1197 мс, масштаб обоев 641 мс.
   - ТЕСТЫ: render_cache_test.go - Test_GlyphMask_MatchesFontDrawer,
     Test_GlyphMask_CachedAndReused, Test_BgCache_MatchesUncached,
     Test_BgCache_Invalidated, Benchmark_FrameIncremental.
   Осталось (раздел 8 отчёта): инкрементальный кадр по «грязным» строкам.
   Отчёт: doc/ai/bugs/0162.cterm-frame-repaint-cost.txt.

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
 * ИСПРАВЛЕНО (баг 0120, BUGS.txt п.5): Shift+Up/Down и Shift+PgUp/PgDn с
   физической клавиатуры не листали историю. Fyne присылает Shift дважды —
   в KeyDown и в TypedKey; TypedKey сбрасывал t.mods, и к моменту Up Shift
   был «отпущен». Теперь клавиши-модификаторы в TypedKey игнорируются
   (isModifierKey). Тест Test_Terminal_ShiftScrollPhysical воспроизводит
   последовательность Fyne (раньше тесты звали TypedShortcut напрямую и
   дефект не ловили).
 * ИСПРАВЛЕНО (баг 0123, BUGS.txt п.17): одна плитка теперь как одна
   вкладка — Tiles.applyLayout не применяет PaneInset при одной плите и в
   зуме, minSize без отступа (было 796x471/79x24 вместо 800x475/80x25;
   в mc менялись чёрные полосы и число строк). Тесты
   Test_Tiles_SinglePaneFullSize, Test_Tiles_ZoomFullSize.
 * ИСПРАВЛЕНО (баг 0117, повторно): низ вида привязан к последней видимой
   строке, а не к низу движка; пересчитывается и при уменьшении области;
   ввод/клик не сбрасывают якорь (releaseToBottom). Тесты
   Test_Terminal_AnchorBottomOnShrink/AnchorBottomTile/AnchorKeptOnInput.

2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0120, BUGS.txt п.5): Shift+Up/Down и Shift+PgUp/PgDn с
   физической клавиатуры не листали историю. Fyne присылает Shift дважды —
   в KeyDown и в TypedKey; TypedKey сбрасывал t.mods, и к моменту Up Shift
   был «отпущен». Теперь клавиши-модификаторы в TypedKey игнорируются
   (isModifierKey). Тест Test_Terminal_ShiftScrollPhysical воспроизводит
   последовательность Fyne (раньше тесты звали TypedShortcut напрямую и
   дефект не ловили).
 * ИСПРАВЛЕНО (баг 0123, BUGS.txt п.17): одна плитка теперь как одна
   вкладка — Tiles.applyLayout не применяет PaneInset при одной плите и в
   зуме, minSize без отступа (было 796x471/79x24 вместо 800x475/80x25;
   в mc менялись чёрные полосы и число строк). Тесты
   Test_Tiles_SinglePaneFullSize, Test_Tiles_ZoomFullSize.

2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0117, повторно по замечанию пользователя «нижняя строка
   не прилипает»): якорь низа теперь считается по ПОСЛЕДНЕЙ ВИДИМОЙ строке
   (последняя непустая клетка или строка курсора), а не по низу движка:
   после большого вывода рост области добавлял пустые строки, и
   приглашение оказывалось на строку выше края (в т.ч. в плитках/вкладках).
   При уменьшении области якорь пересчитывается (раньше смещение оставалось
   прежним и низ уезжал вверх); если экран не был заполнен — обычный вид.
   Пока якорь активен, он пересчитывается при выводе/вводе в UI-потоке.
   Тесты Test_Terminal_AnchorBottomOnShrink/AnchorBottomTile (падают до
   фикса), SPEC W11a обновлён.

2026.11.22 [Вс] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0122, требование пользователя): кегль подписи на
   вкладках был заметно меньше шрифта терминала (тема Fyne 14 px, в
   компактном режиме ещё и 0.85 -> 11.9 px против em терминала
   12 pt*96/72 = 16 px). Появились `TabsConfig.LabelSize` (Fyne px, 0 - из
   темы), `Tabs.SetLabelSize`/`LabelSize`, `tabBarStyle.LabelSize` и отдача
   кегля в `tabBarTheme.Size(SizeNameText)`; компактный режим кегль больше
   НЕ уменьшает (`CompactLabelScale` удалён; отступы `CompactPadScale`
   0.34, иконки `CompactIconScale` 0.6). `FontDPI` (96) экспортирован из
   fonts.go, чтобы приложение пересчитывало pt -> px без магических чисел.
   Тесты Test_Tabs_LabelSize, Test_Tabs_SetLabelSize,
   Test_TabBarTheme_LabelSize; Test_TabBar_ScrollbarAdaptive поправлен.

2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (баг 0121): параметрическая тема панели вкладок
   (tabBarStyle/newTabBarTheme: полоса прокрутки, кегль, отступы, иконки),
   tabBarStyleFor(compact, tabs), компактный режим уменьшает панель и
   подписи (CompactLabelScale 0.85, PadScale 0.5, IconScale 0.7,
   CompactTitleLen 12), полоса прокрутки 8 px при > TabBarScrollbarAfter
   вкладок. Обёртка tabBarScroll снимает минимум Scroll 32 px, чтобы панель
   могла стать ниже. Тема применяется к каждой плашке (кнопки, созданные
   после применения темы, иначе оставались с темой приложения), tabButton
   собирается с ExtendBaseWidget(tabButton).
 * ТЕСТЫ: Test_Tabs_CompactShrinksBar, Test_Tabs_CompactKeepsButtons,
   Test_TabBar_ScrollbarAdaptive.

2026.11.22 [Вс] (модель AI-ассистент, pi) <AI/pi>
 * ДОКУМЕНТИРОВАНО (баг 0121, doc/ai/bugs/0121.*): компактный режим
   панели вкладок сейчас влияет только на предел обрезки заголовка
   (CompactTitleLen 16 против TabTitleLen 20, tabLabel), поэтому визуально
   почти неотличим от обычного; полоса прокрутки панели задана жёсткими
   константами TabBarScrollbarSize=4/TabBarScrollbarAlpha=0x88 и не зависит
   от числа вкладок. Требуемое поведение (к реализации): параметрическая
   тема панели (tabbar_theme.go) — в компактном режиме меньше кегль,
   отступы, иконка «×» и высота панели (крестик/«+»/«⋯» остаются); полоса
   прокрутки адаптивная — тонкая, пока вкладки влезают, и TabBarScrollbarWide
   с большей непрозрачностью при переполнении панели.

2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (баг 0117, BUGS.txt п.8/9): «прилипание» низа при РОСТЕ
   видимой области. Если вид был у живого низа, добавленная высота
   заполняется историей: Terminal.bottomAnchor, anchorBottom/releaseAnchor
   в resizeToPixels; курсор при якоре остаётся видимым (render.go рисует
   его со сдвигом на scrollOff); ручная прокрутка (ScrollBy/ScrollTo)
   снимает якорь; alternate screen не сдвигается.
 * ТЕСТЫ: Test_Terminal_AnchorBottomOnGrow, Test_Terminal_AnchorBottomAltScreen.

2026.11.22 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (SPEC-MOBILE M4.3/M10.4, ERRORS E-0004): тач-цели для
   мобильного режима — константа TouchTarget=48, поле TabsConfig.TouchTargets
   (кнопка меню «⋯» на панели и плавающая получают сторону не меньше 48
   через Tabs.menuSide/barOverlayLayout.side) и TilesConfig.TouchTargets
   (ручка плитки в placeGrip не меньше 48). Мышиный режим не меняется.
 * ТЕСТЫ: Test_Tabs_TouchTargets, Test_Tiles_GripTouchTarget (в тач-режиме
   не меньше 48 px и больше мышиного варианта).

2026.11.21 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (ERRORS E-0008): при крупном масштабе UI значки «⋯» (меню
   вкладок, в т.ч. плавающая кнопка) и «четыре плитки» (ручка активной
   плитки) не центрировались/обрезались: размеры были жёсткими (28x28 и
   GripSize=24). Теперь сторона считается от темы (иконка + отступы,
   barMenuSide; ручка - не меньше GripSize и не меньше иконки+отступы) и
   масштабируется вместе с ui.scale. Тесты Test_BarMenuSideScales,
   Test_Tiles_GripScales (через ThemeOverride).

2026.11.21 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0078, замечание пользователя 2026.11.21): рамка
   активной плитки перекрывала символы у края. Введён ПОСТОЯННЫЙ отступ
   содержимого PaneInset (2 px) — одинаков для активной и неактивной
   плитки и при зуме, поэтому содержимое не сдвигается при смене фокуса;
   рамка рисуется по внешнему прямоугольнику (в отступе) и стала тоньше
   (ActivePaneStroke 2 -> 1 px). Зона приёма drag&drop и подсветка цели
   считаются по содержимому плитки, ручка «три точки» ставится в угол
   содержимого (placeGrip), MinSize контейнера учитывает отступы.
 * ТЕСТЫ: Test_Tiles_PaneInset (отступ постоянен, рамка тоньше отступа,
   смена фокуса не двигает содержимое), Test_Tiles_LayoutNoGaps (плитки +
   разделитель + отступы = площадь контейнера); обновлены ожидания
   тестов зума/перетаскивания разделителей/закрытия с учётом отступа.
 * ДОБАВЛЕНО: fyneterm.MinUIScale/MaxUIScale (пределы масштаба UI, SPEC
   W2c) как общий источник для приложения/конфигурации.

2026.11.21 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ИЗМЕНЕНО (SPEC U3/U10/L6b, запрос пользователя): меню «три точки»
   зависит от режима и различается иконкой:
   - ВКЛАДКИ: «⋯» на панели вкладок (вкладок >= tabs.min), при одной
     вкладке — плавающая «⋯» в правом верхнем углу терминала (место в
     рабочей области не занимает). Пункты: Открыть новую вкладку
     (Ctrl+Shift+T), Закрыть вкладку (Ctrl+Shift+W), Экранная клавиатура
     (Ctrl+Alt+K).
   - ПЛИТКИ: ручка активной плитки с иконкой-СЕТКОЙ 2x2 (четыре клетки);
     пункты: Закрыть плитку, Увеличить/Уменьшить плитку, Разбить вправо,
     Разбить вниз, Экранная клавиатура — с подсказками сочетаний.
   TabsConfig.BarMenu + кнопка на панели/плавающая (pkg/fyneterm/tabs.go),
   barOverlayLayout; меню собирают barMenuEntries/paneMenuEntries.
   Тесты: pkg/fyneterm Test_Tabs_BarMenuButton, Test_Tiles_OneDotsButton
   (иконка-сетка); cmd/cterm Test_BarMenuEntries, Test_PaneMenuEntries_Order.

2026.11.21 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (SPEC W2a): режим синтетического жирного начертания
   FontConfig.SyntheticBold (auto|on|off) + ParseSyntheticBold; auto -
   синтез только при отсутствии настоящего Bold-файла, on - всегда,
   off - никогда. Тест Test_SyntheticBold_Modes.

2026.11.21 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (жалоба: «строчная „в“ выглядит как прописная»): в системе
   Terminus (TTF) установлен только Medium; fontconfig на :style=Bold
   отдаёт ТОТ ЖЕ файл, и «жирный» текст рисовался обычным. Добавлено
   СИНТЕТИЧЕСКОЕ жирное начертание (fontSet.syntheticBold: двойная
   отрисовка глифа со сдвигом 1 px, как Pango/VTE) - при истинном
   Bold-файле не включается. Тест Test_FontStyle_SyntheticBold.

2026.11.21 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (SPEC W2a): базовое НАЧЕРТАНИЕ шрифта - FontConfig.Style
   (regular/bold/italic/bold-italic), FontStyle + ParseFontStyle
   (псевдонимы normal/oblique/semibold/bolditalic/bi; неизвестное -
   ErrBadConfig). fontSet: boldBase/italicBase применяются ПОВЕРХ атрибутов
   программы (attrib), метрики берутся с базового начертания (baseIndex).
   Тест Test_FontStyle_Base. Это позволяет выбрать шрифт как в
   xfce4-terminal («Terminus (TTF) Bold 14»).

2026.11.20 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО: SetWindowIconByTitle - _NET_WM_ICON для ВСПОМОГАТЕЛЬНОГО окна
   процесса по заголовку (настройки/справка). Раньше иконка ставилась только
   главному окну, и панель задач показывала для этих окон заглушку или
   иконку без знака «$_» (баг 2026.11.20). setIconOn вынесен из
   SetWindowIcon; заглушка для не-X11 платформ.

2026.11.20 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО: WindowPositionByTitle - позиция вспомогательного окна по
  ЗАГОЛОВКУ (_NET_WM_NAME/WM_NAME, точное совпадение затем вхождение).
  WindowPositionOfOther возвращал «самое большое» вспомогательное окно, и
  при двух окнах (настройки + справка) позиция одного окна сохранялась в
  геометрию другого (баг 2026.11.20). Заглушка для не-X11 платформ.

2026.11.20 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (артефакт «•» в заголовке сразу после плитки->вкладки):
   индикатор активности ставился на перерисовку программы по SIGWINCH.
   Добавлено окно MarkGrace (400 мс) после подключения вкладки
   (tab.attachAt): в нём активность не помечается. Индикаторы: "▸" -
   активная, "!" - BEL, "•" - был вывод в НЕактивной вкладке.
   Регресс: Test_Tabs_NoActivityOnAttach; Test_Tabs_Indicators «состаривает»
   вкладки, чтобы проверять обычное поведение.

2026.11.20 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (ложная история после перестановки плиток): MoveActiveTo/Move/
   Zoom/Unzoom меняли размеры плиток «промежуточно», и vt выталкивал строки
   экрана в историю - прокрутка показывала то, чего в терминале не было.
   Добавлен Tiles.withSizesHold: на время программной перестройки сетка
   приостановлена, итоговый размер применяется один раз.
   Регресс: Test_Move_NoFalseHistory (2x2: 6 перестановок не меняют ни
   историю, ни сетку).

2026.11.20 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИЗМЕНЕНО (SPEC U4/L13, doc/tiles.txt): Tiles.AddPane больше НЕ
   раскладывает весь набор по каталогу - новая плитка добавляется В КОНЕЦ,
   существующие остаются на местах (ось сплита выбирается по «альбомности»
   клеток, 4:3..16:9). Каталог (1|4, 1+4, 2x2 …) применяется Ctrl+Shift+L
   (CycleLayout) и любимым вариантом при переходе вкладки→плитки.
   Регресс: Test_Tiles_AddPane (плитка не переезжает, variant пуст).

2026.11.20 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (регресс «ложная история» при вкладки->плитки): при переносе
   листа Fyne на короткое время давал промежуточные размеры, и vt
   выталкивал строки экрана в историю (полосой прокрутки было видно то,
   чего в терминале не было). Добавлен Terminal.SetResizeSuspended: на время
   переноса (Tabs/Tiles DetachAll/AttachAll) сетка и SIGWINCH не меняются, а
   итоговый размер применяется ОДИН раз при снятии флага.
   Регресс: Test_ModeSwitch_NoFalseHistory.

2026.11.20 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (SPEC W9): плашка размера показывалась при ПРОГРАММНЫХ
   перестройках раскладки (перестановка плиток Ctrl+Shift+PgUp/PgDn, смена
   раскладки Ctrl+Shift+L, зум) - размер менял не пользователь. Добавлены
   Terminal.SetResizeHintSuppressed и Tiles.suppressHints; ApplyLayout
   гасит плашки. Регресс: Test_Tiles_LayoutCycleNoHints,
   Test_Tiles_MoveNoResizeHint.
 * ИСПРАВЛЕНО (содержимое «менялось само собой» при переходе
   плитки<->вкладки): при сужении панели vt обрезал строки по новой ширине
   НАВСЕГДА, и хвост длинных строк/история терялись. Теперь строка не
   обрезается (отрисовка ограничена cols), дополняется фоном при
   расширении. Тест pkg/vt Test_Resize_KeepsLineContent.

2026.11.20 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (SPEC U10, защита от повторения): инвариант «в контейнере
   плиток ровно ОДНА кнопка с иконкой ⋯» - ручка активной плитки. Ранее
   дублирование (индикатор режима + ручка) убиралось вручную; теперь это
   ловит Test_Tiles_OneDotsButton (одна плитка, две, зум, смена раскладки).

2026.11.20 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (SPEC U10, «то нет, то две»): в правом верхнем углу было ДВЕ
   кнопки с иконкой «⋯» - отдельный индикатор режима (badge) и ручка
   плитки (grip). Отдельная кнопка удалена; индикатор и вход в меню - ручка
   активной плитки, она теперь видна и при ОДНОЙ плите (drag при этом
   ничего не делает). Убраны TilesConfig.OnModeMenu и ModeBadge*.
   Регресс: Test_Tiles_GripIsModeIndicator, Test_Tiles_Grip,
   Test_Tiles_SinglePaneNoFrame (рамка при одной плите скрыта).

2026.11.20 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг «вкладки получают имя bash»): заголовок OSC 0/2 теперь
   хранится в САМОМ виджете (Terminal.oscTitle/LastOSCTitle) и
   подхватывается при переносе листа (Tabs.attachItem, Tiles.RefreshTitles):
   заголовок не теряется, даже если контейнер плиток его не записал.
   Регресс: Test_Tiles_OSCTitleSurvivesMove, Test_Tiles_TitlesToTabs.
 * ИСПРАВЛЕНО (псевдопрозрачность в плитках): каждый виджет рисует СВОЮ
   часть фона - прямоугольник на экране = окно + смещение виджета
   (widgetScreenRect), а не весь фон окна. Test_WidgetScreenRect.

2026.11.20 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (SPEC U4/L6a): зум плитки был недоделан - Zoom не вызывал
   relayout (повторное нажатие не возвращало к плиткам), а переключение при
   зуме оставляло выбранную плитку скрытой. Теперь Zoom/Unzoom делают
   relayout, Select при развороте ПЕРЕНОСИТ зум на выбранную плитку,
   добавлены Tiles.Unzoom/Zoomed. Регресс: Test_Tiles_ZoomSemantics.
 * ДОБАВЛЕНО: Tiles хранит заголовки плиток (OSC 0/2 + имя
   foreground-процесса): RefreshTitles/paneOSCTitle; PaneItem.OSCTitle -
   при переходе в вкладки заголовок больше не «bash» (баг 2026.11.20).
   Test_Tiles_TitlesToTabs, Test_Tabs_SetTheme.
 * ДОБАВЛЕНО: LayoutVariants дедуплицирует варианты по форме;
   CycleLayout выбирает следующий вариант ДРУГОЙ формы (Ctrl+Shift+L не
   требует двойного нажатия). Test_Tiles_CycleLayoutNoDoublePress.

2026.11.20 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг пользователя): Ctrl+Shift+L (layout-cycle) иногда «не
   менял» раскладку и требовал второго нажатия. LayoutVariants теперь
   дедуплицирует варианты по ФОРМЕ (для 4 плиток «2x2» и «tiled» - одна
   сетка), CycleLayout выбирает следующий вариант с ДРУГОЙ формой (при
   неизвестном variant - от варианта с текущей формой). Регресс:
   Test_Tiles_CycleLayoutNoDoublePress, Test_Tiles_CatalogLayouts.
 * ИСПРАВЛЕНО: номер плитки накладывался на границу и обрезался - отступ в
   пикселях больше толщины рамки (PaneNumberMarginPx), размер не крупнее
   шрифта терминала и не больше четверти панели, растр знака с полями под
   курсив, блиттинг по пикселям назначения (без дыр при дробном масштабе).
   Регресс: Test_PaneNumber_NoBorderOverlap.
 * ДОБАВЛЕНО: Tabs.SetTheme - тема оформления панели вкладок ставится
   приложением при смене темы и пересобирает плашки (раньше цвета брались
   только из конфигурации виджетов, и панель «ждала перезапуска»).
 * ИСПРАВЛЕНО: правая кнопка мыши в плитках открывала меню у АКТИВНОЙ
   плитки, а не под курсором: Config.ContextMenu теперь получает виджет
   (func(*Terminal, fyne.PointEvent)); приложение активирует плитку под
   курсором. Тесты: Test_Terminal_ContextMenuWidget,
   cmd/cterm Test_SelectPaneWidget.
 * ИСПРАВЛЕНО: при ОДНОЙ плите не рисуются рамка активной плитки и ручка
   перетаскивания (частный случай, замечание пользователя).
   Test_Tiles_SinglePaneNoFrame.

2026.11.20 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (SPEC U9): номера плиток в правом нижнем углу - «рукописный»
   курсивный знак размером со шрифт терминала (panenumber.go: SetPaneNumber/
   PaneNumber, PaneNumberColor с измеримым контрастом WCAG >= 3:1,
   отступ от рамки). Tiles.refreshNumbers нумерует по порядку DFS (как
   Ctrl+PageUp/PageDown и Ctrl+Shift+N), пересчитывает при создании/
   закрытии/перестановке/смене раскладки, НЕ рисует при одной плите, в
   режиме вкладок и при выключенной настройке (TilesConfig.ShowNumbers,
   SetShowNumbers, ClearPaneNumbers). SPEC U9.
 * ДОБАВЛЕНО (SPEC U10): индикатор режима «три точки» в правом верхнем углу
   контейнера плиток (Tiles.badge, ModeBadge*): по клику - меню раскладки
   (TilesConfig.OnModeMenu); при одной плите это единственный видимый
   признак режима. При одной плите также скрыты рамка активной плитки и
   ручка перетаскивания (частный случай).
 * ТЕСТЫ: Test_Tiles_PaneNumbers, Test_PaneNumberColor,
   Test_Terminal_PaneNumberWatermark, Test_Tiles_SinglePaneNoFrame,
   Test_Tiles_ModeBadge.

2026.11.20 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * УТОЧНЕНО (SPEC U4/L13/L14): Tiles.AddPane раскладывает набор по каталогу
   для нового числа плиток (любимый вариант/пресет), а не только делит
   последнюю; MoveActiveTo меняет листья в существующем дереве, поэтому
   доли сплитов при перестановке сохраняются. Тесты Test_Tiles_AddPane,
   Test_Tiles_AppendPaneEnd.

2026.11.20 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (SPEC W5): выделение рисуется SelectionVisible/SelectionText
   темы (WCAG >= 3:1 к фону, текст >= 4.5:1, иначе инверсия), а не сырым
   полупрозрачным Selection. Регресс бага 0012 сохранён тестом
   Test_Terminal_SelectionVisible (цвет клетки = ровно SelectionVisible).
 * ДОБАВЛЕНО (SPEC U4/L13): Tiles.AddPane - новая плитка В КОНЦЕ набора +
   раскладка КАТАЛОГА для нового числа (любимый вариант/пресет), как
   «новая вкладка + переход в плитки»; активной остаётся новая.
   Тест Test_Tiles_AddPane. AppendPane оставлен как структурное добавление.
 * УТОЧНЕНО: умолчания pkg/fyneterm/fyneterm.Config - ParseCursorStyle("")
   теперь negative (решение пользователя), скроллбар в cterm - auto.
 * ДОБАВЛЕНО: DefaultFontSize=14 (умолчание размера шрифта, единая точка).
 * ТЕСТЫ: Test_Terminal_TapWithoutDoubleTapDelay,
   Test_Tiles_ResizeDividerDirection, Test_Tiles_AppendPaneEnd,
   Test_TabBarTheme_Scrollbar, Test_Terminal_SelectionVisible.

2026.11.20 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (жалоба пользователя): выбор плитки/вкладки кликом запаздывал.
   Причина - реализация fyne.DoubleTappable у Terminal: драйвер Fyne
   откладывает одиночный клик до истечения окна двойного клика (300-500 мс).
   Двойной клик (выделение слова) теперь распознаётся в Tapped (400 мс, 4 px
   допуска); фокус ставится сразу.
 * ТЕСТЫ: Test_Terminal_TapWithoutDoubleTapDelay (одиночный клик не
   выделяет, двойной выделяет слово, третий снова одиночный).
 * ИСПРАВЛЕНО (SPEC U4/L12): ResizeActive ДВИГАЕТ границу в сторону стрелки
   (+1 - вправо/вниз, -1 - влево/вверх) независимо от стороны активной
   плитки; раньше растилась/уменьшалась именно активная плитка.
 * ТЕСТЫ: Test_Tiles_ResizeDividerDirection (верхняя/нижняя плитка, правая).
 * ДОБАВЛЕНО (SPEC U4/L13): Tiles.AppendPane - новая плитка В КОНЦЕ
   раскладки (делится последняя плитка в порядке обхода), становится
   активной; attach/attachAt вынесены, AttachAll/NewPane не изменились.
 * ТЕСТ: Test_Tiles_AppendPaneEnd.
 * ДОБАВЛЕНО (SPEC U3): тема панели вкладок TabBarTheme - полоса прокрутки
   ровно 4 px и полупрозрачная (alpha 0x88), фон полосы прозрачный; панель
   обёрнута container.NewThemeOverride. Стандартные 8 px закрывали низ
   кнопок вкладок.
 * ТЕСТ: Test_TabBarTheme_Scrollbar (размеры, альфа, прозрачный фон, прочие
   цвета/размеры - из темы приложения); Test_Tabs_Position переведён на
   barBox.
 * ДОКУМЕНТИРОВАНО: SPEC U3/L12/L13, cterm/TODO (2026.11.20), ChangeLog cterm.

2026.11.20 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * УТОЧНЕНО (SPEC W4): умолчание формы курсора - block (прямоугольник).
   Форма auto переименована в program (псевдоним auto в конфигурации):
   это уважение DECSCUSR (CSI Ps SP q) от ПРОГРАММЫ, а не определение
   "курсора ОС" (такого детекта нет и не требуется). Явные формы
   block/negative/underline/bar перекрывают DECSCUSR.
 * ТЕСТЫ обновлены: ParseCursorStyle ("" -> block, program/auto -> program),
   cterm Test_Settings_CursorStyle (умолчание block, program в списке).

2026.11.20 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (SPEC W4): формы курсора. fyneterm.CursorStyle (auto/block/
   negative/underline/bar) + ParseCursorStyle (псевдонимы rectangle/
   inverse/reverse/under/ibeam; пустая строка - auto), Config.CursorStyle,
   Terminal.SetCursorStyle/CursorStyleSetting. auto уважает DECSCUSR
   программы; явная форма перекрывает. negative - инверсия клетки (фон =
   цвет текста темы, символ = цвет фона; как в xfce4-terminal), не зависит
   от цветов программы. underline/bar - подчёркивание/черта.
 * ТЕСТЫ: Test_CursorStyle_Parse, Test_CursorStyle_Negative (центр клетки =
   Foreground против фона у block), Test_CursorStyle_Shapes,
   Test_CursorStyle_AutoHonoursDECSCUSR (4 q -> underline; настройка bar
   перекрывает; SetCursorStyle на ходу).
 * ДОКУМЕНТАЦИЯ: SPEC W4.

 * ИСПРАВЛЕНО (задержка ввода): из пути ввода убраны искусственные кадровые
   паузы.
   - Terminal.scheduleRefreshNow() — немедленная перерисовка при вводе
     (TypedRune); scheduleRefreshIn(delay) вместо жёстких 16 мс;
   - FrameInterval по умолчанию 0 (коалесинг делает флаг pending), т.к. эхо
     клавиши приходит через damage-путь и тоже отставало на 16 мс;
   - диагностика: FYNETERM_DEBUG=1 печатает «paint: <время> (delay, от
     последнего ввода)».
   Замер: от ввода до перерисовки 0.4–3.3 мс (было ≥16 мс на каждом шаге),
   CPU под потоком вывода ~3.5%.

2026.11.27 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (TERM-03, ctty P9): Config.LinkClick - Ctrl+клик по клетке
   (приоритет над выделением); Terminal.LinkAt(x, y) - гиперссылка OSC 8
   клетки экрана. Общий слой: cterm/ctty получают ссылки одинаково.

2026-11-27: LinkClick/LinkAt перенесены в cnet (apply pkg/fyneterm);
cnet: go test ./pkg/fyneterm/ и ./cmd/cnet-desktop/ (тег gui) - зелёные.

2026.11.28 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (TERM-02, ctty CT-GO-096): FindNext(text, backward) -
   поиск по истории/экрану от текущего выделения (или видимой части),
   прокрутка к совпадению и ВЫДЕЛЕНИЕ его (подсветка + «Копировать»),
   поиск по кругу при достижении края; ClearFind. Общий код cterm/ctty.
 * ТЕСТЫ: find_test.go - история+экран, повторы вперёд/назад, пустой
   запрос, экран без истории.

2026.11.28 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0236): tileGrip - отдельный виджет (BaseWidget +
   рендерер: фон + canvas.Image) вместо LowImportance-кнопки: hover-заливка
   TabHover темы, прозрачность иконки GripTranslucency=0.55 (при наведении
   1.0), сохранены Tappable/Draggable/Cursor/MinSize; MouseMoved для
   desktop.Hoverable. tabs.go: tabFillColor для active+hovered - смесь
   TabActive+TabHover 50/50 (blendColor), иначе наведение на «×» активной
   вкладки не было видно.
 * ТЕСТЫ: grip_hover_test.go (hover/интерфейсы/диапазон прозрачности),
   hover_all_test.go (заголовок, «×», «+», «⋯» меняют заливку и
   возвращают фон), tiles_test.go - клик по ручке через test.Tap.

2026.11.28 [Сб, вторая итерация] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0236): tabFillColor при наведении ВСЕГДА возвращает
   TabHover (прежняя смесь 50/50 active(22%)+hover(10%) давала 16% -
   тусклее активной, наведение на «×» активной вкладки не было видно);
   ручка плиток при наведении получает НЕПРОЗРАЧНУЮ заливку TabHover и
   иконку 1.0 («кнопка перестаёт быть прозрачной»). Тесты обновлены:
   Test_HoverAll_TabBarButtons (заливка RGBA alpha=0xff),
   Test_Grip_HoverHighlight (контраст заливки к фону >= 1.8).