ClearTERM                                БАГ-ОТЧЁТЫ (реестр)
cterm/doc/ai/bugs/README.txt             Дата: 2026.11.16
Автор: AI-ассистент (pi)                 Статус: действует

1.  Назначение

    1.1. Каталог содержит баг-отчёты по cterm (ClearTERM) и его
         библиотекам (pkg/vt, pkg/fyneterm). Требования - cterm/SPEC.txt,
         задачи - cterm/TODO.txt, правила - cterm/doc/ai/README.txt.

2.  Формат отчёта

    2.1. Заголовок: проект/баг NNNN, дата, автор, статус
         (открыт|исправлен <дата>|отклонён <причина>), тема.
    2.2. Разделы (нумерация, отступ 4 пробела):
           1. Симптом        - что видно, как воспроизвести, чем измерено;
           2. Причина        - механизм дефекта со ссылками на код;
           3. Исправление    - что изменено (файлы, функции);
           4. Регресс        - тест, который падал до и проходит после;
           5. Остаточные ограничения - что не покрыто и почему.
    2.3. Последняя строка: // EOF: "<имя файла>".

3.  Правила

    3.1. Нумерация сквозная внутри cterm с 0001; ID не переиспользуются
         и не удаляются, отчёты не удаляются (только меняется статус).
    3.2. Каждый баг обязан иметь регресс-тест в соответствующем пакете.
    3.3. Дефекты сторонних библиотек (Fyne, x/vt и т.п.) помечаются
         «внешний»; дефекты forked/* дублируются в doc/FORK-BUGS.txt.
    3.4. Дефекты самого legacyproject (не терминала) идут в doc/ai/bugs/
         с общей нумерацией проекта.

4.  Реестр

    0150.help-list-linebreak.txt              исправлен 2026-11-25
         В окне F1 пункты списков идут сплошным текстом (нет переноса на
         границе пункта), таблица режется посимвольно в узком окне
         Регресс: `Test_HelpBlocks_MarkdownKinds`,
         `Test_HelpBlocks_ListWrapLayout`.

    0147.help-text-selection.txt              исправлен 2026-11-23
         В окне справки нельзя выделить и скопировать текст (RichText)
         Регресс: `Test_HelpBlocks_*`,
         `Test_HelpContent_BlocksSelectable/KeepsMonospace`.

    0146.shift-mouse-selection-parity.txt     исправлен 2026-11-23
         Нет паритета с терминалами: Shift не перекрывает отчёт мыши, нет
         тройного клика (строка), нет расширения по слову/строке
         Регресс: `Test_Terminal_ShiftOverridesMouseReport`,
         `Test_Terminal_TripleClickSelectsLine`,
         `Test_Terminal_DoubleClickDragExtendsByWords`,
         `Test_Terminal_TripleClickDragExtendsByLines`.

    0145.mc-arrow-keys-osk.txt               исправлен 2026-11-23
         В mc не работают стрелки Up/Down с экранной клавиатуры (DECCKM/SS3)
         Регресс: `Test_Terminal_SendKeyAppCursor`,
         `TestPanel_KeyModsForSpecialKeys`; e2e mc + снимки.

    0144.ctrl-a-select-all.txt               исправлен 2026-11-23
         Ctrl+A выделял всё вместо «в начало строки» в bash
         Регресс: `Test_Terminal_CtrlASelectAll` (падал до фикса).

    0143.font-scale-not-saved-on-tablet.txt   исправлен 2026-11-23
         На планшете не сохраняется масштаб шрифта (в т.ч. выход по сигналу)
         Регресс: `Test_State_UIScaleAutoRoundTrip`, e2e
         `cterm/harness/state-save.sh`.

    0142.file-dialog-small-on-tablet.txt      исправлен 2026-11-23
         Диалог выбора файла занимает мало места, шрифт мелкий (системно)
         Регресс: `Test_FilePicker_UsesScreen`, `Test_MenuTouchTextSize`,
         `Test_AppDialog_AllPopupsUseHelper`.

    0141.font-dialog-small-sample.txt         исправлен 2026-11-23
         Диалог шрифта занимает малую часть экрана, образец мелкий
         Регресс: `Test_FontDialog_UsesScreen`, `Test_AppDialog_FitsCanvas`.

    0140.osk-state-not-saved-without-flag.txt исправлен 2026-11-23
         Состояние клавиатуры (видимость, масштаб) не сохранялось без --osk
         Регресс: `Test_OSKState_VisibleAndScaleSaved`, `Test_WantOSKAtStart`.

    0139.dialogs-unusable-on-tablet.txt       исправлен 2026-11-23
         Диалоги (шрифт, цвет, файл) непригодны на планшете: обрезка и размеры
         Регресс: `Test_AppDialog_FitsCanvas`, `Test_AppDialog_AboveOSK`,
         `Test_AppDialog_AllPopupsUseHelper`.

    0138.window-jumps-after-reset-mobile.txt  исправлен 2026-11-23
         После --reset и запуска --mobile окно прыгает и его не видно
         Регресс: `Test_ShouldPinToBottom`, `Test_BottomPinnedPosition`,
         e2e `cterm/harness/start-modes.sh`.

    0137.theme-saved-under-builtin-name.txt   исправлен 2026-11-23
         Тема, сохранённая под именем встроенной, не применялась после старта
         Регресс: `Test_ResolveTheme_UserFileOverridesBuiltin` (падал до
         фикса); `Test_Settings_ThemeAutosaveOnOK`.

    0136.start-after-reset-race.txt           исправлен 2026-11-23
         Старт после --reset: гонка и промаргивание (окно не 800x600)
         Регресс: `Test_DetectedScale`, `Test_ApplyDefaultSizeFix`,
         `Test_DefaultSizeForScale`; e2e `cterm/harness/start-modes.sh`.

    0135.color-picker-clipped-tablet.txt      исправлен 2026-11-23
         Диалог выбора цвета на планшете: обрезается ползунок RGB
         Регресс: `Test_ColorPicker_FitsMobile`, `Test_ColorPickerSize`.

    0134.osk-ctrl-pgup-tabs.txt               исправлен 2026-11-23
         Ctrl+PgUp/PgDn с экранной клавиатуры не переключает вкладки/плитки
         Регресс: `TestPanel_ShortcutHook_CtrlSpecial` (падал до фикса);
         `Test_TabActions` (DispatchShortcut Ctrl+PgUp/PgDn).

    0133.osk-window-off-screen.txt            исправлен 2026-11-23
         После --reset с --osk окно «улетает» с рабочего стола
         Регресс: `Test_BottomPinnedPosition` (масштаб 1/1.4, окно больше
         экрана); e2e `cterm/harness/start-modes.sh` (окно целиком на экране
         и прижато к низу).

    0132.mobile-start-without-osk.txt         исправлен 2026-11-23
         В режиме --mobile cterm стартует БЕЗ экранной клавиатуры
         Регресс: `Test_Flags_Mobile`; e2e `cterm/harness/start-modes.sh`
         (--mobile: «osk shown», окно 800x600 не растёт).

    0131.start-from-icon-hangs-invoker.txt    исправлен 2026-11-22
         ClearTERM «не стартует» из меню ОС: запуск уходит в invoker/booster
         Регресс: `Test_DeployDesktop` (X-Nemo-Application-Type=no-invoker,
         [X-Sailjail] Sandboxing=Disabled).

    0130.mobile-pane-resize-grows-window.txt исправлен 2026-11-22
         На планшете «увеличить плитку» растит ОКНО за пределы экрана
         Регресс: `Test_TileHandler_TilesResizeKeepsWindow`: одна плитка — окно не трогаем;; `Test_WindowResizeAllowed`: таблица режимов (обычное окно vs; `Test_ResizeWindowByCells`: потолок — размер экрана.; e2e (Xvfb): `--mobile`, состояние `layout.mode: tiles` (1x1) — три нажатия.

    0129.tabs-grow-window-width.txt          исправлен 2026-11-22
         Добавление вкладок расширяет ОКНО по горизонтали вместо прокрутки панели
         Регресс: `Test_Tabs_BarMinSizeKeepsWindow`: 2 вкладки -> 8 вкладок с длинными; `cterm/harness/tabs-window.sh`: 5 вкладок с длинными OSC-заголовками и.

    0128.mobile-menu-parity.txt              исправлен 2026-11-22
         Паритет меню: в мобильном режиме убраны подсказки сочетаний
         Регресс: `Test_MobileMenuEntries`: у первых мобильных пунктов есть подсказки.

    0127.settings-apply-slow-mobile.txt      исправлен 2026-11-22
         «ОК»/Enter в настройках (--mobile) срабатывает с заметной задержкой
         Регресс: Прогон матрицы окна настроек (`go test -tags gui ./cmd/cterm`) — все; e2e: «ОК» в мобильных настройках закрывает оверлей быстро, вид.

    0126.osk-hide-show-same-size.txt         исправлен 2026-11-22
         Кнопки «Скрыть» и «▴» экранной клавиатуры разного размера
         Регресс: `TestPanel_HideShowSameSize`: все 4 режима (P-C, P-F, L-C, L-F) —; `TestPanel_CollapsedExpandMatchesHide` (веса не разъехались)..

    0125.osk-keys-keep-pane-focus.txt        исправлен 2026-11-22
         Смена размера клавиш / показ клавиатуры переключали активную плитку на первую
         Регресс: e2e (Xvfb): после смены высоты клавиш и цикла скрыть/показать.

    0124.osk-escape-overlay.txt              исправлен 2026-11-22
         Esc с экранной клавиатуры не закрывал справку/настройки; после
         Регресс: `Test_OverlayHost_HandleKeyFocus`: HandleKey закрывает overlay по Esc,; e2e (Xvfb, --mobile): Esc по экранной клавиатуре закрывает справку и.

    0123.single-pane-fullsize.txt            исправлен 2026-11-22
         Одна плитка ≠ одна вкладка: при Ctrl+Shift+\ менялись строки/столбцы и полосы
         Регресс: `Test_Tiles_SinglePaneFullSize`: одна плитка занимает всю площадь; `Test_Tiles_ZoomFullSize`: зум-плитка занимает всю площадь.; e2e: `terminal resize` при переключении режимов с одним листом не.

    0122.tab-label-font-too-small.txt        исправлен 2026.11.22
         кегль подписи на вкладках заметно меньше шрифта терминала

    0121.compact-tabs-invisible-and-thin-scrollbar.txt исправлен 2026-11-22
         «Компактная панель вкладок» визуально неотличима от обычной; полоса

    0120.shift-scroll-physical-keys.txt      исправлен 2026-11-22
         Shift+Up/Down и Shift+PgUp/PgDn: прокрутка с физической клавиатуры
         Регресс: `Test_Terminal_ScrollLineActions` (прокрутка на строку/страницу).; `Test_Keybindings_ScrollLineDefaults` (умолчания Shift+Up/Down).; `TestPanel_ShiftScrollHook` (Shift+стрелки с экранной клавиатуры уходят в.

    0119.settings-enter-keeps-main-window.txt не воспроизводится (поведение закреплено тестом)
         Enter в окне настроек не должен «схлопывать» главное окно
         Регресс: `cterm/harness/tabs-window.sh` («Enter в растянутом окне настроек»).; `Test_SettingsWindow_Geometry` (геометрия настроек — отдельно)..

    0118.settings-arrow-scroll.txt           исправлен 2026-11-22
         В окне настроек стрелки Up/Down не прокручивают форму
         Регресс: `Test_Settings_ArrowScroll`: Down прокручивает на строку, Up возвращает.

    0117.terminal-bottom-stick-on-grow.txt   исправлен 2026-11-22
         При росте области последняя строка не «прилипает» к низу (нет предыстории)
         Регресс: `Test_Terminal_AnchorBottomOnGrow`: 60 строк истории, область выросла; `Test_Terminal_AnchorBottomOnShrink`: рост, затем уменьшение области —; `Test_Terminal_AnchorBottomTile`: то же для плитки (маленькая → больше; `Test_Terminal_AnchorBottomAltScreen`: на alternate screen сдвига нет.; `Test_Terminal_AnchorKeptOnInput`: после роста области и ввода символа/; e2e (Xvfb): `seq 1 500`, Ctrl+Alt+K — на снимке видно больше истории,.

    0116.tiles-tabs-window-jump.txt          исправлен 2026-11-22
         После плиток и возврата во вкладки окно «прыгает» на высоту панели
         Регресс: `Test_Snapper_AdoptStoresBar`: adopt с bar=0 (плитки), затем Snap с; `Test_Snapper_ExternalResizeKeepsGrid`: после resize пользователем; `cterm/harness/tabs-window.sh` переписан под действующий инвариант.

    0115.aurora-menu-launch.txt              открыт
         На планшете NS220 (Aurora 4) ClearTERM из меню ОС не запускается (вероятно, падает при старте)
         Регресс: cterm/aurora/rpm/cterm-launcher_test.sh (make -C cterm test-aurora); cmd/cterm Test_EnsureWaylandEGL; cmd/cterm Test_AuroraRPM_InstallsLauncher.

    0114.mobile-settings-scrollbar-gutter.txt исправлен 2026.11.22
         В мобильных настройках полоса прокрутки перекрывает поля
         Регресс: cmd/cterm Test_SettingsWindow_ScrollbarGutter; cmd/cterm Test_SettingsEmbedded_MobileList.

    0113.fynepatch-normal-build.txt          исправлен 2026.11.22
         ТЕХДОЛГ — безфокусная клавиатура не работала в обычной сборке (--mobile терял фокус и каретку в полях ввода)
         Регресс: cmd/cterm Test_BuildScript_UsesPatchedFyne; pkg/fyneosk TestPanel_KeepFocusOnTap.

    0112.aurora-desktop-mobile.txt           исправлен 2026.11.22
         На Aurora 4 справка/настройки открываются отдельными окнами не на весь экран; справку нельзя закрыть, прокрутки нет
         Регресс: cmd/cterm Test_Desktop_ExecLauncher.

    0111.scrollbar-zone-centered-grid.txt    исправлен 2026.11.22
         Полоса прокрутки терминала НЕ управляется мышью (даже always); колесо работает
         Регресс: pkg/fyneterm Test_Terminal_ScrollbarZoneCenteredGrid.

    0110.osk-real-vs-screenshots.txt         исправлен 2026.11.22
         Реальные --osk / --osk-landscape НЕ совпадали со скриншотами и OSK-SPEC (язык подписей, подсказки цифр, раскладки из JSON)
         Регресс: pkg/fyneosk Test_DumpASCII (Приложение A OSK-SPEC); pkg/fyneosk/screenshots (перегенерированы, прод-путь layouts/*.json).

    0109.osk-shots-fn-layer.txt              исправлен 2026.11.22
         Скриншоты *-fn.png показывали БУКВЕННЫЙ слой (не Fn)
         Регресс: pkg/fyneosk TestPanel_LayerSurvivesModifiers; pkg/fyneosk/screenshots (35 снимков, *-fn.png).

    0108.osk-hide-expand-width.txt           исправлен 2026.11.22
         «Скрыть» и «▴» были одного весового множителя, но РАЗНОЙ ширины на экране (разный состав рядов)
         Регресс: pkg/fyneosk TestPanel_CollapsedExpandMatchesHide.

    0107.osk-shift-labels-bottom-row.txt     исправлен 2026.11.22
         В нижнем ряду подписи «,»/«.» (и «ъ»/«э» в портрете) не менялись при Shift — подпись не совпадала с вводимым символом
         Регресс: pkg/fyneosk TestPanel_LanguageState; pkg/fyneosk TestShiftUppercaseLabels.

    0106.osk-setlanguage-rebuild.txt         исправлен 2026.11.22
         SetLanguage(Russian) на свежей панели не перестраивал клавиатуру (скриншоты RU получались в EN)
         Регресс: pkg/fyneosk TestPanel_LanguageState.

    0105.osk-hard-soft-sign-hints.txt        исправлен 2026.11.22
         «ъ»/«э» остались ПОДСКАЗКАМИ в углу «х»/«ж» (данные layouts/ru.json) и могли попасть в EN-раскладку; устаревшие схемы в OSK-SPEC (RU/EN в верхнем ряду, 11 колонок)
         Регресс: pkg/fyneosk TestPanel_NoSoftSignAltHints; pkg/fyneosk TestPanel_ENHasNoCyrillicExtra; pkg/fyneosk TestPanel_LanguageKeySamePlace.

    0104.osk-landscape-language-comma.txt    исправлен 2026.11.22
         Альбомная (landscape) экранная клавиатура: НЕТ кнопки EN/RU и ДВАЖДЫ показаны «,» и «.»
         Регресс: pkg/fyneosk TestPanel_LandscapeLayout; pkg/fyneosk TestPanel_LanguageKeySamePlace.

    0103.osk-keep-focus-on-tap.txt           исправлен 2026.11.22
         Тап по экранной клавиатуре СНИМАЕТ фокус с поля (пропадает каретка и обводка) - нужна БЕЗФОКУСНАЯ клавиатура
         Регресс: pkg/fyneosk TestPanel_KeepFocusOnTap; cmd/cterm Test_BuildScript_UsesPatchedFyne.

    0102.osk-tap-keeps-focus.txt             исправлен 2026.11.21
         Нажатие клавиши экранной клавиатуры СБРАСЫВАЕТ фокус виджета Fyne; с клавиатуры нельзя перейти Tab-ом на другое поле
         Регресс: cmd/cterm Test_OSKFormRouter.

    0101.osk-special-keys-entry.txt          исправлен 2026.11.21
         С экранной клавиатуры не работают СТРЕЛКИ и Backspace в поле ввода (при вводе в настройки); фокус поля теряется
         Регресс: cmd/cterm Test_OSKFormRouter.

    0100.settings-empty-status-strip.txt     исправлен 2026.11.21
         Над кнопками [Сброс][Отмена][Применить][OK] пустая полоса высотой с ещё один ряд кнопок
         Регресс: cmd/cterm Test_SettingsStatus_HiddenWhenEmpty.

    0099.osk-shortcut-repeat.txt             исправлен 2026.11.21
         OSK Ctrl(1) + «,» открывает настройки, а после закрытия в терминале появляются «,,,»
         Регресс: pkg/fyneosk TestPanel_ShortcutStopsRepeat.

    0098.settings-compact-bottom.txt         исправлен 2026.11.21
         В окне настроек перед кнопками ОК/Применить много пустого места (на планшете съедает площадь из-за клавиатуры)
         Регресс: cmd/cterm Test_SettingsEmbedded_MobileList; cmd/cterm Test_SettingsStatus_HiddenWhenEmpty.

    0097.settings-overlay-over-keyboard.txt  исправлен 2026.11.21
         В --mobile окно настроек ЗАКРЫВАЕТ экранную клавиатуру (планировочный просчёт: как вводить значения?)
         Регресс: cmd/cterm Test_OverlayHost_BottomAboveKeyboard; cmd/cterm Test_HelpEmbedded_CollapsesOSK.

    0096.mobile-settings-tab-keys.txt        исправлен 2026.11.21
         В мобильном режиме в настройках не работают Alt+1..9 и Ctrl+PageUp/PageDown (переключение вкладок окна настроек)
         Регресс: cmd/cterm Test_SettingsEmbedded_TabShortcuts; cmd/cterm Test_SettingsWindow_TabHotkeys.

    0095.f11-focus-lost.txt                  исправлен 2026.11.21
         Физическая F11 (и F1) не работает, когда фокус не на терминале
         Регресс: cmd/cterm Test_DispatchSingleKey; cmd/cterm Test_OverlayHost_ActionKey.

    0094.mobile-settings-not-open.txt        исправлен 2026.11.21
         --mobile: окно настроек не открывается (ничего не происходит)
         Регресс: cmd/cterm Test_SettingsEmbedded_Opens.

    0093.osk-hard-sign-soft-sign.txt         исправлен 2026.11.21
         «ъ»/«э» вводятся только долгим тапом и дают ДВЕ буквы
         Регресс: pkg/fyneosk TestPanel_RUExtraLetters.

    0092.osk-oneshot-fn-sticky.txt           исправлен 2026.11.21
         Однократное нажатие Fn «залипает» после Ctrl+Z / Ctrl+D и др.
         Регресс: pkg/fyneosk TestPanel_FnOneShotResetOnCtrlKey.

    0091.help-keys-in-mobile.txt             исправлен 2026.11.21
         В мобильном режиме в окне справки не работают стрелки и PgUp/PgDn физической клавиатуры
         Регресс: cmd/cterm Test_HelpEmbeddedKeys; cmd/cterm Test_HelpWindowKeys.

    0090.fullscreen-restore-garbage.txt      исправлен 2026.11.21
         Выход из восстановленного полного экрана (F11) даёт «мусор»
         Регресс: cterm/harness/fullscreen.sh (e2e Xvfb: старт в fullscreen, F11); cmd/cterm Test_StateWithNormal_FullScreen.

    0089.f11-focus-overlay.txt               исправлен 2026.11.21
         F11 (и F1) не обрабатываются, когда фокус у экранной клавиатуры
         Регресс: cmd/cterm Test_OverlayHost_ActionKey; cmd/cterm Test_DispatchSingleKey; cmd/cterm Test_OSKKeyAction.

    0088.osk-landscape-restored.txt          исправлен 2026.11.21
         Потеряна АЛЬБОМНАЯ раскладка экранной клавиатуры (--osk-landscape)
         Регресс: pkg/fyneosk TestPanel_LandscapeLayout; pkg/fyneosk TestPanel_LanguageKeySamePlace; pkg/fyneosk Test_DumpASCII.

    0087.bar-menu-grip-scale.txt             исправлен 2026.11.21
         При большом масштабе UI иконки «три точки» и «четыре плитки» отображаются некорректно (не центрируются)
         Регресс: pkg/fyneterm Test_BarMenuSideScales; pkg/fyneterm Test_Tiles_GripScales.

    0086.osk-keys-ceiling.txt                исправлен 2026.11.21
         Потолок роста клавиш экранной клавиатуры
         Регресс: cmd/cterm Test_OskAtCeiling.

    0085.osk-fn-keys-app-first.txt           исправлен 2026.11.21
         F1 и F11 с экранной клавиатуры не работают
         Регресс: pkg/fyneosk TestPanel_FnKeysAppFirst; cmd/cterm Test_OSKKeyAction.

    0084.osk-key-step.txt                    исправлен 2026.11.21
         Шаг изменения размера клавиш экранной клавиатуры слишком грубый
         Регресс: pkg/fyneosk TestPanel_StepKeyScale.

    0083.osk-symbol-page-shift.txt           исправлен 2026.11.21
         Экранная клавиатура при Alt+Shift: дубли клавиш на ?123, нет Shift+Alt+- / Shift+Alt+=
         Регресс: pkg/fyneosk TestPanel_SymbolPageIgnoresShift; pkg/fyneosk TestPanel_FixedSymbolShortcut.

    0082.help-window-esc-keys.txt            исправлен 2026.11.21
         Из окна справки нельзя выйти по Esc; нет прокрутки клавишами
         Регресс: cmd/cterm Test_HelpWindowKeys; cmd/cterm Test_HelpEmbeddedKeys.

    0081.help-window-scale-layout.txt        исправлен 2026.11.21
         Окно справки при смене размера шрифта/масштаба UI
         Регресс: cmd/cterm Test_HelpWindow_ThemeRefresh; cmd/cterm Test_HelpWindow_Geometry (размер окна не меняется).

    0080.mobile-settings-reach.txt           ИСПРАВЛЕН 2026-11-22
         В --mobile до настроек/справки не добраться пальцем (тач-цели)
         Регресс: `Test_Tabs_TouchTargets`: в тач-режиме `menuSide()` и фактический размер; `Test_Tiles_GripTouchTarget`: ручка плитки в тач-режиме ≥ 48 px и; `Test_MobileMenuEntries`: порядок первых пяти мобильных пунктов по M4.1,.

    0079.osk-invisible-saved-keyscale.txt    ИСПРАВЛЕН 2026-11-22
         Экранная клавиатура не показывается при сохранённом key-scale
         Регресс: `Test_OverlayLayout_WidthDependentBottom` (cmd/cterm): нижний слой, чей; `TestPanel_MinSizeDegenerateWidth` (pkg/fyneosk): при ширине 1 px высота; `cterm/harness/osk-state.sh`: до фикса `mean=0.04 std=0` (пустая полоса),.

    0066.tab-close-detached.txt   исправлен 2026.11.20
         [X] был отдельной кнопкой рядом с плашкой вкладки (непонятно, к
         какой относится), а после «X внутри плашки» - маленьким текстом
         без hover. Теперь вкладка - Stack(общий фон, кнопка заголовка,
         крупная кнопка [X]); обе кнопки с подсветкой, фон из темы
         терминала. Регресс: Test_Tabs_ActiveHighlight/Compact/CloseButton.

    0065.theme-tabs-colors.txt    исправлен 2026.11.20
         На теме GOST активная вкладка сливалась с фоном, [X] был виден
         только при наведении: цвета брались из глобальной темы Fyne. В
         vt.Theme добавлены tab-active/tab-active-fg/tab-hover/tab-close
         (дефолты из background/foreground), плашка использует тему
         терминала; Tabs.RefreshBar после смены темы. Регресс:
         Test_Theme_TabColors, Test_Theme_GOST_TabColors,
         Test_Tabs_ThemeGOST.

    0064.tab-exit-closes-app.txt  исправлен 2026.11.20
         Выход процесса в ПЕРВОЙ вкладке закрывал всё приложение: горутина
         первого сеанса вызывала win.Close. Теперь она только сохраняет
         код возврата; вкладку закрывает Tabs.watch, окно - OnEmpty
         последней вкладки (с saveState). Регресс:
         cterm/harness/tab-exit.sh.

    0063.pane-click-no-focus.txt  исправлен 2026.11.20
         «Ввод не работает при двух плитках»: клик по второй плите не
         передавал ей фокус (Terminal.Tapped был пуст, Fyne не фокусирует
         Focusable по клику) - ввод уходил в первую. Теперь клик ставит
         фокус (FocusGained -> Tiles.Select); Ctrl+PageDown/PageUp в плитках
         переключают плитки (tab-next/tab-prev режимно), Tab остаётся
         программе, Ctrl+Tab не занимаем (WM/IDE).
         Регресс: Test_Tiles_ClickFocusesPane, Test_Tiles_NextPrevPane,
         Test_Layout_Actions, e2e.

    0062.menu-steals-keyboard-focus.txt  исправлен 2026.11.20
         После любого контекстного меню ввод с клавиатуры не работал:
         штатный widget.PopUpMenu забирает фокус при Show и не возвращает
         его при Dismiss. Теперь OnDismiss возвращает фокус активному
         терминалу (в плитках - «ввод не работает»). Регресс:
         Test_FyneMenuRestoresFocus + e2e с меню «Раскладка».

    0061.tiles-second-pane-blank.txt  исправлен 2026.11.20
         Вторая вкладка -> плитки: вторая плитка оставалась ЧЁРНОЙ (без
         приглашения) до Tab, ввод не отображался. Tabs.DetachAll не
         очищал content скрытой панели вкладок - виджет был ребёнком двух
         контейнеров, и скрытый раскладывал его растр в 0x0. Теперь
         content очищается; e2e проверяет непустой снимок второй плитки
         (8 -> 132 цвета). Регресс: Test_Mode_DetachClearsContent +
         cterm/harness/tiles.sh.

    0060.tiles-mode-switch-stale.txt  исправлен 2026.11.19
         После возврата из плиток в вкладки оставались «призрачные» кадры
         (вторая вкладка выглядела чёрной/сдвинутой), активный лист
         терялся. Теперь после смены контейнера полотно и активный
         терминал перерисовываются принудительно, активный лист
         переносится по виджету. Регресс: Test_SwitchLayoutMode_RoundTrip
         + e2e-снимки.

    0059.session-close-orphan.txt  исправлен 2026.11.19
         Закрытие вкладки/плитки не завершало программу: pty-мастер
         закрывался, bash оставался (сирота/зомби), плитка «не
         закрывалась». Теперь Close сигналит группе процессов (SIGHUP ->
         SIGKILL), у каждой плитки (включая NewPane) есть watchPane
         (Wait), после закрытия раскладка пересчитывается, Ctrl+Shift+W
         в плитках закрывает плитку. Регресс: Test_PTY_CloseTerminatesProcess,
         Test_Tiles_NewPaneWatch, Test_Tiles_CloseRelayout, e2e tiles.sh.

    0058.menu-submenu-hover.txt   исправлен 2026.11.19
         Подменю контекстного меню открывалось МГНОВЕННО при наведении
         и перекрывало соседние пункты: выбрать другой пункт мышью было
         нельзя (регресс исправления бага 0054, коммит a6aff7c). Теперь
         наведение только планирует открытие (пауза 300 мс, таймер
         отменяется при уходе на другой пункт), клик и стрелка вправо
         открывают сразу. Регресс - Test_MenuView_SubmenuHoverDelay,
         Test_MenuView_Submenu.

    0057.fullscreen-geometry.txt  исправлен 2026.11.19
         После F11 и обратно окно оставалось размером экрана
         (1593x1000 вместо 720x500), а закрытие в полном экране писало
         в window.yaml экранный размер. Синхронный Resize сразу после
         SetFullScreen(false) терялся (WM/GLFW возвращают окно
         асинхронно), затем подгонка принимала экранный размер за
         обычный. Теперь fullscreen - отдельный признак приложения
         (пишется в window.yaml), геометрия запоминается ДО входа, а
         после выхода восстанавливается с ожиданием и проверкой факта;
         подгонка/трекер на это время блокируются. Регресс -
         Test_StateWithNormal_FullScreen, Test_WindowSizeForGrid_TabBar,
         Test_NormalGeometry_IgnoresInvalid + e2e Xvfb/xfwm4.

    0056.settings-second-tab.txt  исправлен 2026.11.19
         При двух вкладках Ctrl+, и пункт «Настройки» во второй вкладке
         ничего не делали: обработчик действия назначался только
         реестру первой вкладки, а меню/хоткеи вызывают реестр
         АКТИВНОЙ; пункт меню при этом не отключался (выглядел
         рабочим). Обработчик ставится каждому реестру
         (installSettingsAction), привязки клавиш применяются ко всем
         вкладкам, недоступный пункт меню отключается (SPEC U1).
         Регресс - Test_SettingsAction_AllTabs,
         Test_ApplyBindingsToAllTabs, Test_BuildTerminalMenu.

    0055.focus-before-setcontent.txt исправлен 2026.11.18
         Фокус терминала ставился до win.SetContent (и из OnActiveChange
         во время NewTabs): Fyne писал «Failed to focus object which is
         not part of the canvas' content...». Helper focusTab ставит
         фокус только когда канва уже содержит содержимое; фокус первой
         вкладки ставит OnActiveChange из AttachTab.

    0054.menu-highlight-keyboard.txt исправлен 2026.11.18
         В контекстном меню не появлялась подсветка пункта (Show/Hide
         без Refresh строки) и не работала клавиатура (драйвер Fyne
         отдаёт клавиши сфокусированному терминалу, а хендлеры канвы - в
         том числе когда фокуса нет). Теперь на время меню фокус
         снимается и подменяются OnTypedKey/OnTypedRune, а при закрытии
         возвращаются; refreshBg перерисовывает строку.

    0053.menu-overflow.txt        исправлен 2026.11.18
         Пункты меню выходили за границы popup: MinSize считал сумму
         высот строк, а раскладка - container.NewVBox с межстрочными
         отступами. Введён menuLayout (та же формула в MinSize и в
         раскладке), разделитель рисуется сам. Регресс
         Test_MenuView_RowsInsideBounds.

    0052.menu-columns.txt         исправлен 2026.11.18
         В контекстном меню подпись и сочетание клавиш были склеены через
         "\t" (табуляция в Fyne не выравнивает): колонка сочетаний
         «плясала». Новый виджет pkg/fyneterm.MenuView с двумя колонками
         (подпись слева, сочетание справа), стрелка подменю, клавиатура.
         Регламент внешнего вида - cterm/doc/ai/UI-STYLE.txt.

    0051.settings-applied-without-apply.txt исправлен 2026.11.18
         Настройки (полоса прокрутки, тема, цвета, шрифт...) применялись
         без «Применить»: поле Setting.Live и живой предпросмотр цветов.
         Теперь правки - черновик, применение только по кнопке; тесты
         NoLiveApply/ThemeNoLiveApply/ColorEditNoLive.

    0050.font-zoom-shrinks-window.txt исправлен 2026.11.18
         Смена размера шрифта уменьшала окно: при смене клетки сетка
         пересчитывалась из текущих пикселей. Теперь размер окна в знаках
         - инвариант (баг найден пользователем; e2e: 80x25 на всех шагах).

    0049.settings-cancel.txt      исправлен 2026.11.18
         «Отмена» в окне настроек не откатывала живой предпросмотр цветов
         темы и не закрывала окно. Контракт Apply/OK/Cancel зафиксирован в
         SPEC U2 и man; регресс Test_SettingsWindow_Cancel/ApplyStays.

    0048.i18n-tab-groups.txt      исправлен 2026.11.18
         После перевода подписей вкладок страницы настроек открывались
         пустыми: группа бралась из переведённой подписи
         (SettingsGroup("Цвета") не существует). Теперь группа - по позиции
         вкладки (groupOf). Регресс: тесты окна настроек при локали ru.

    0047.platform-paths-and-build.txt исправлен 2026.11.18
         Пути конфигурации/состояния/тем были только XDG, а pkg/fyneterm не
         собирался вне Linux (WindowState объявлен в x11_linux.go). Теперь
         cterm/paths.go знает Windows (%APPDATA%, %LOCALAPPDATA%) и macOS
         (Application Support), тип WindowState вынесен в нейтральный
         файл, FIFO-тест - linux-only. Регресс: cterm Test_Paths_Platform,
         кросс-сборка windows/freebsd.

    0046.middle-click-paste.txt   исправлен 2026.11.18
         SPEC I6 обещал вставку из PRIMARY средней кнопкой - её не было
         (getPrimary не вызывался). Теперь средняя кнопка вставляет PRIMARY
         (или буфер обмена, если PRIMARY нет), при отчёте мыши событие
         уходит программе; учитывается bracketed paste. Регресс:
         pkg/fyneterm Test_Terminal_MiddleClickPaste.

    0045.xlib-exit-on-closed-window.txt исправлен 2026.11.18
         При завершении сеанса cterm выходил с кодом 1 и печатал
         «X Error ... BadDrawable»: запросы X11 к уже уничтоженному окну
         (defer saveState, фоновые опросы геометрии), а обработчик ошибок
         Xlib по умолчанию вызывает exit(1). Теперь ставится свой
         обработчик (XSetErrorHandler, purego.NewCallback), saveState
         выходит сразу, если состояние уже записано. Регресс: GUI-этап
         cterm/stress-find.sh (код 0), `make e2e-cterm-full`.

    0043.colors-theme-not-saved.txt исправлен 2026.11.18
         Тема, выбранная на вкладке «Цвета», применялась сразу, но Apply/OK
         её отменял: loadTheme не писал её в sw.cfg.Theme. Теперь выбор
         (и импорт) обновляет конфигурацию. Регресс:
         cmd/cterm Test_SettingsWindow_ColorsThemeSelect.

    0042.transparency-restore.txt исправлен 2026.11.18
         Сохранённая прозрачность 100% после перезапуска становилась 0%:
         WidgetConfig не выставлял OpacitySet, и 0 трактовался как «не
         задано» (1.0). Регресс: cterm Test_Config_WidgetOpacityZero.

    0041.live-settings-not-applied.txt исправлен 2026.11.18
         Режим BEL, Backspace и OSC 52 менялись только после перезапуска
         (applyLiveSettings не вызывал сеттеры; код Backspace вообще не
         доходил до EncodeKey; OSC 52 читался из захваченной копии
         конфигурации). Регресс: pkg/fyneterm Test_Terminal_SetBellMode,
         Test_Terminal_SetBackspaceOSC52; cmd/cterm
         Test_SettingsWindow_LiveScrollbar.

    0040.scrollbar-auto.txt       исправлен 2026.11.18
         Режим auto не показывал полосу по наведению (hit-test требовал,
         чтобы она уже была видна) и не гас в покое при прокрученной
         истории. Теперь зона правого края проверяется независимо от
         видимости, auto гаснет через 1.2 с. Регресс: pkg/fyneterm
         Test_Terminal_ScrollbarModes.

    0039.save-config-no-dir.txt   исправлен 2026.11.18
         На «чистой» системе Apply не сохранял конфигурацию: yconf пишет
         временный файл в каталоге конфигурации, а каталога не было.
         SaveConfig теперь создаёт его (0700). Регресс:
         cterm Test_SaveConfig_CreatesDir.

    0038.theme-fyne-colors.txt    исправлен 2026.11.18
         После смены темы на светлую окно настроек становилось нечитаемым
         (белый текст на светлом фоне): тема Fyne подменяла только фон
         канвы. Теперь newTerminalTheme выводит фон/текст/поля/меню и
         вариант (светлый/тёмный) из темы терминала.

    0037.theme-select-hang.txt    исправлен 2026.11.18
         Смена темы в окне настроек зависала: loadTheme вызывал
         Select.SetSelected, тот синхронно - OnChanged -> loadTheme
         (рекурсия; в тестах stack overflow). Теперь список не трогается
         (флаг themeLoading), импорт обновляет его через fyne.Do.
         Регресс: cmd/cterm Test_SettingsWindow_ColorsThemeSelect.

    0036.bar-height-strip.txt     исправлен 2026.11.18
         С вкладками снизу оставалась тёмная полоса: BarSize() возвращал
         MinSize панели (32), а раскладка даёт 36 - контент 496 вместо 500.
         Теперь берётся фактическая высота, вторая подгонка выравнивает
         точно. Регресс: cmd/cterm Test_Tabs_SwitchKeepsWindow, e2e
         check_cells (остаток 0x0 px).

    0035.tab-titles-and-bar-scroll.txt исправлен 2026.11.18
         «New Tab создаёт вкладку, но ничего не меняется»: длинные
         заголовки (полный путь) не влезали в панель, а прокрутка не
         показывала активную вкладку. Теперь заголовок обрезается до 20
         знаков (16 в компактном), панель прокручивается к активной,
         крестик есть и в компактном режиме. Регресс: pkg/fyneterm
         Test_TabLabel, Test_Tabs_Compact; e2e (4 вкладки видны).

    0034.settings-window-jumps.txt исправлен 2026.11.18
         Окно настроек «прыгало»: поправка позиции читала позицию ГЛАВНОГО
         окна (WindowPosition), размер ставился дважды, геометрия писалась
         после закрытия окна. Теперь requestWindowPositionAt с
         WindowPositionOfOther, один Resize до Show, сохранение в
         SetCloseIntercept. Регресс: e2e harness (геометрия сразу и через
         1.5 с), cmd/cterm Test_SettingsWindow_Geometry.

    0033.transparency-scale.txt   исправлен 2026.11.18
         Шкала в интерфейсе была обратной: 0% означал полностью прозрачный
         фон, хотя читался как «прозрачность отключена». Теперь везде
         ПРОЗРАЧНОСТЬ: 0% - непрозрачный (по умолчанию), 100% - прозрачный;
         внутри (window.yaml, --opacity) остаётся доля непрозрачности.
         Регресс: pkg/fyneterm Test_FormatTransparency,
         Test_Terminal_OpacityActions; cterm Test_Settings_Transparency.

    0032.new-tab-theme.txt        исправлен 2026.11.18
         Выбранная тема не применялась к НОВЫМ вкладкам: WidgetConfig брал
         тему у свежего движка (по умолчанию), а не из конфигурации.
         Теперь тема разрешается по конфигурации, а живая смена пишется в
         state.Config.Theme. Регресс: cterm Test_Config_WidgetTheme.

    0031.settings-open-errors.txt исправлен 2026.11.18
         Открытие окна настроек: поток «Translation failure (Select one)»
         в журнал (Fyne ищет перевод заглушки для ru) и ~0.8 с задержки
         (строились все 8 вкладок сразу). Исправление: SetDefaults для
         формы, свой конструктор Select с заглушкой «—», ленивое
         построение страниц. Замер: 828 -> 271 мс, ошибок 0.

    0030.theme-selection.txt      исправлен 2026.11.18
         Выбор темы не влиял: живые настройки применялись только к первой
         вкладке (applyLiveSettings(termWidget)), theme.name был полем
         ввода (опечатки) и не снимал theme.file. Теперь theme.name -
         выпадающий список (cterm.ThemeNames: встроенные + каталог),
         выбор снимает theme.file, живые настройки применяются ко всем
         вкладкам. Регресс: cterm Test_ThemeNames, cmd/cterm
         Test_SettingsWindow_ThemeApply.

    0029.tab-switch-intercepted.txt исправлен 2026.11.18
         Ctrl+PageUp/PageDown «не очевидно» переключали вкладки: при
         прокрученной истории TypedKey перехватывал PageUp/Down без учёта
         модификаторов. Теперь перехват только без Ctrl/Alt. Регресс:
         cmd/cterm Test_TabSwitchKeys (в т.ч. при прокрученной истории).

    0028.settings-window-resizes-main.txt исправлен 2026.11.18
         При открытых настройках главное окно «флуктуировало»: поиск окна
         по _NET_WM_PID брал САМОЕ БОЛЬШОЕ окно процесса (настройки), и
         подгонка размера/подложка/позиция описывали его. Теперь XID
         главного окна кэшируется (x11Client.mainWindow). Регресс: e2e
         cterm/harness/tabs-window.sh (сценарий с настройками).

    0027.opacity-scale.txt        исправлен 2026.11.18
         Шкала прозрачности 20..100% шагом 10% -> 0..100% шагом 5%;
         0 стал допустимым значением (Config.OpacitySet,
         WindowState.Opacity *float64, --opacity 0). Регресс:
         pkg/fyneterm Test_Terminal_SetOpacity/Test_Terminal_OpacityActions,
         cterm Test_Settings_OpacityPercent.

    0026.opacity-inverted.txt     исправлен 2026.11.18
         Прозрачность работала наоборот: при opacity 1.0 (100%) обои
         рисовались, а фон темы поверх не клался - «полная прозрачность»;
         при 90% фон почти непрозрачен - «максимальное затемнение».
         Исправление: при 100% подложка не рисуется вообще, при < 100% фон
         темы кладётся поверх с альфой opacity. Регресс:
         pkg/fyneterm Test_Terminal_OpaqueHidesWallpaper; тесты размещения
         подложки переведены на drawBackdropForTest.

    0025.opacity-percent.txt      исправлен 2026.11.18
         Прозрачность: на 100% плашка показывала слово "opaque" вместо
         "100%" (читалось как «значение не доходит до 100%»), а поле в окне
         настроек требовало долю 0.2..1.0 - ввод «90» отвергался. Теперь
         везде в интерфейсе проценты (20..100), доля осталась только во
         внешнем формате (--opacity, window.yaml). Регресс:
         pkg/fyneterm Test_FormatOpacity, Test_Terminal_OpacityActions;
         cterm Test_Settings_OpacityPercent.

    0024.tabs-window-creep-and-crash.txt исправлен 2026.11.18
         Три дефекта вокруг вкладок: (1) подгонка размера брала сетку
         активной вкладки, поэтому окно уменьшалось при появлении панели и
         переключении вкладок; (2) новые вкладки держали MinSize стартовой
         сетки, а панель - MinSize суммы кнопок, из-за чего окно
         раздувалось; (3) панель перестраивалась из горутины чтения pty
         (OSC 0/2), что давало fatal error "concurrent map writes" в Fyne.
         Исправление: snapper (желаемая сетка), SetMinGrid(1,1) для новых
         вкладок, панель в HScroll, updateBar всегда через fyne.Do,
         CloseTab терпит nil-сеанс. Регресс: cmd/cterm Test_Snapper_*,
         Test_Tabs_SwitchKeepsWindow, pkg/fyneterm Test_Tabs_NewTabMinGrid,
         Test_Tabs_CloseNilSession, Test_Tabs_TitleFromPumpGoroutine;
         e2e cterm/harness/tabs-window.sh. Практики -
         cterm/doc/ai/UI-TESTING.txt.

    0023.pty-race-resize-close.txt исправлен 2026.11.18
         Гонка при закрытии вкладки во время ресайза: `ptySession.Resize`
         вызывал ioctl по дескриптору pty без блокировки, а `Close` в это
         же время закрывал файл (и `ProcInfo` читал `Fd()` так же).
         Найдено стресс-прогоном `find /` под `-race`, а не юнит-тестом.
         Исправление: общий мьютекс сеанса (`withFile`) + `ErrSessionClosed`.
         Регресс: pkg/fyneterm Test_PTY_CloseDuringResize; стресс-сценарии
         Test_Stress_* (CTERM_STRESS=1), скрипт cterm/stress-find.sh.

    0001.mc-resize-on-start.txt   исправлен 2026.11.16
         Полноэкранные программы (mc, vim) рисуют в размере 80x24 в
         окне 100x30 из-за гонки ресайзов при старте; плюс не
         учитывался масштаб экрана (HiDPI). Регресс:
         pkg/fyneterm Test_Terminal_InitialSizeNoShrink,
         Test_Terminal_SetSessionPump, Test_Terminal_Scale.

    0003.help-modes.txt           исправлен 2026.11.16
         --help печатал и Usage, и дамп флагов; -h и --help не
         различались. Регресс: cterm Test_Usage_Modes, Test_SpecialHelp.

    0004.deadlock-and-scale.txt   исправлен 2026.11.16
         Регресс: самодедлок refreshMu и зависание тестов (1.3 ГБ RSS),
         дрожание масштаба с перезагрузкой шрифтов, невозможность
         уменьшить окно ниже 79x24, ZoomReset к неверному размеру.
         Регресс: pkg/fyneterm Test_Terminal_Scale, Test_Terminal_MinGrid,
         Test_Terminal_FontHint.

    0005.ui-thread-refresh.txt    исправлен 2026.11.16
         Зависание при смене шрифта и ресайзе: перерисовка вызывалась из
         собственной горутины (Fyne требует главную), а подгонка окна
         трогала Canvas из раскладки. Регресс: -race прогон пакетов,
         живая проверка под Xvfb (zoom и ресайз).

    0006.psevdographics-seams.txt исправлен 2026.11.16
         Псевдографика (│ █ ─) рвалась щелью на границе строк: высота
         клетки бралась из m.Height шрифта (с межстрочным зазором), а
         штрих занимает ровно ascent+descent. Заметно на шрифте по
         умолчанию (Terminus 14 pt): рамки mc/vim/tmux выглядели
         пунктирными. Исправление: cellH = ascent+descent (+ страховка
         по штриху █), клетка Terminus 9x20 вместо 9x21. Регресс:
         pkg/fyneterm Test_Fonts_CellHeightNoLineGap,
         Test_Fonts_BlockGlyphTiles, Test_Fonts_InkHeight,
         Test_Render_VerticalBarContinuous (шрифт-фикстура gomono с
         искусственным lineGap в hhea).

    0008.opacity-silent.txt       исправлен 2026.11.16
         --opacity молча ничего не делал: псевдопрозрачность (SPEC W7)
         возможна только поверх подложки, а при window.wallpaper: none
         подложка не грузилась. Теперь прозрачность сама включает снимок
         рабочего стола, явный выбор (флаг/конфиг/CTERM_WALLPAPER)
         уважается, а если подложки нет - предупреждение. Регресс:
         cterm Test_Setup_OpacityImpliesWallpaper,
         Test_Setup_OpacityWallpaperOffWarns, Test_Setup_OpacityNoCapture,
         Test_Setup_OpacityDefaultOpaque,
         Test_Setup_OpacityWallpaperFromEnvWarns, Test_ConfigSetsWallpaper.

    0009.themes-not-applied.txt   исправлен 2026.11.16
         Смена темы (--theme, theme.name, внешний YAML) не давала
         эффекта: Config.WidgetConfig не передавал тему виджету, а
         fyneterm нормализовал нулевую тему в "dark" и затирал тему
         движка. Теперь тема берётся у движка (term.Theme()) и нулевое
         поле означает «тема движка». Попутно theme green_unix
         переименована в green-unix (старое имя - совместимый псевдоним).
         Регресс: pkg/fyneterm Test_Terminal_KeepsEngineTheme, cterm
         Test_Setup_ThemeAppliedToWidget, pkg/vt Test_Theme_GreenUnixName.

    0011.config-none-and-e.txt    исправлен 2026.11.16
         «--opacity 0.5 при обычном конфиге ничего не делает»: значение
         `wallpaper: none` из СГЕНЕРИРОВАННОГО конфига (--mkconf пишет
         все ключи) считалось явным отказом и блокировало автоподложку.
         Теперь отказ - только --wallpaper none / CTERM_WALLPAPER=none.
         Вторая часть: `-e` принимал один аргумент, поэтому
         `cterm -e sh -c '...'` запускал просто sh (`-c` читался как
         --config); теперь всё после -e - команда (как в xterm).
         Регресс: cterm Test_Setup_ConfigWallpaperNoneStillTransparent,
         Test_Setup_CommandAfterE.

    0012.alpha-premultiplied.txt исправлен 2026.11.16
         Псевдопрозрачность не работала вообще: полупрозрачный фон темы
         рисовался непрозрачным, т.к. color.RGBA - премультиплицированный
         цвет, а каналы темы хранятся «как есть» с отдельной альфой.
         На тёмной подложке ошибка давала ровно фон темы (визуально
         «эффекта нет»), на светлой - неверный цвет (135 вместо 131);
         выделение и индикатор прокрутки рисовались плотнее заданного.
         Исправление: premul в точках отрисовки (fyneterm). Регресс:
         pkg/fyneterm Test_Premul,
         Test_Terminal_OpacityBlendsDarkWallpaper,
         Test_Terminal_SelectionAlpha.

    0013.wallpaper-screen-not-desktop.txt исправлен 2026.11.16
         Псевдопрозрачность показывала снимок ЭКРАНА: в подложку попадали
         все видимые окна и панели, а при перетаскивании окна картинка
         «замирала» (снимок статический, вырезка по центру экрана).
         Теперь auto/desktop берут ОБОИ рабочего стола из настроек
         окружения (XFCE/xfconf, GNOME/MATE/Cinnamon/gsettings,
         LXDE/LXQt/pcmanfm, feh, nitrogen); снимок экрана остался явным
         --wallpaper screen с предупреждением. App.WallpaperIsDesktop
         переименован в App.WallpaperCrop, добавлен App.WallpaperSource.
         Регресс: cterm Test_Setup_AutoWallpaperCrop,
         Test_Setup_OpacityNoWallpaperWarns, Test_Setup_ScreenWallpaperWarns;
         pkg/fyneterm Test_Desktop_XfceWallpaper, Test_Desktop_GsettingsURI,
         Test_Desktop_Pcmanfm, Test_Desktop_Feh, Test_Desktop_Nitrogen,
         Test_Desktop_NotFound, Test_Desktop_Unquote.

    0022.state-lost-on-session-exit.txt исправлен 2026.11.17
         При завершении сеанса (exit) размер/позиция окна не сохранялись:
         программное закрытие окна не вызывает SetCloseIntercept, а
         defer-saveState писал ПРЕЖНЕЕ состояние из файла (окно уже
         уничтожено). Теперь состояние сохраняется до закрытия окна, а
         запасная ветка берёт геометрию у трекера (fallbackState).
         Регресс: cmd/cterm Test_FallbackState.

    0021.state-atomic-write.txt исправлен 2026.11.17
         Запись window.yaml: temp+rename были, но без fsync, без
         разыменования symlink и без отказа от специальных файлов.
         Теперь fsync перед rename, запись идёт в цель ссылки, FIFO/
         устройство отвергаются (fail-closed). Регресс:
         Test_State_SaveAtomic, Test_State_SaveThroughSymlink,
         Test_State_SaveRefusesSpecialFile, Test_State_DefaultsOmitNewFields.

    0020.fullscreen-state.txt исправлен 2026.11.17
         Полноэкранный режим не сохранялся, а размер в нём - экранный:
         после перезапуска из полного экрана было не выйти. Теперь в
         window.yaml есть fullscreen, а размер/позиция сохраняются от
         ОБЫЧНОГО окна (normalGeometry); F11 переключает режим
         (SPEC I12), при выходе возвращается сохранённая геометрия.
         Регресс: Test_Setup_FullScreenFromState,
         Test_State_OpacityAndFullScreen.

    0019.opacity-hotkeys-and-state.txt исправлен 2026.11.17
         Прозрачность не управлялась на ходу и лежала в переносимой
         конфигурации. Теперь: Ctrl+Shift+Up/Down/0 (SPEC I11, шаг 0.1,
         пределы 0.2..1.0, плашка с процентом), прозрачность хранится в
         window.yaml (из cterm.yaml ключ убран, старый читается как
         запасной), при включении без подложки подхватываются обои
         рабочего стола. Регресс: Test_Terminal_OpacityActions,
         Test_Terminal_OpacityBinding, Test_Keybindings_OpacityDefaults,
         Test_FormatOpacity, Test_Setup_OpacityFromState,
         Test_Config_OpacityNotPersisted.

    0018.white-strips-on-resize.txt исправлен 2026.11.17
         Белые полосы сверху/справа при ресайзе и развороте: подгонка
         размера применялась и к развёрнутому окну, WM запрос отвергал, а
         Fyne считал его выполненным - канва расходилась с окном, и
         разница закрашивалась белым фоном канвы. Теперь развёрнутое/
         полноэкранное окно не подгоняется, канва сверяется с реальной
         геометрией X11, фон канвы Fyne перекрашен под фон терминала.
         Проверено снимками на Xvfb+xfwm4 (полос нет).

    0017.window-state-not-restored.txt исправлен 2026.11.17
         Не сохранялись/не восстанавливались размер и позиция окна:
         приоритет «конфигурация > файл состояния» (а --mkconf пишет все
         ключи) навсегда отменял состояние; позиция не читалась (есть
         только desktop.Window.RequestPosition, геттера у Fyne нет) и
         затиралась нулями повторным сохранением. Теперь приоритет
         флаги > состояние > конфигурация, позиция читается из X11
         (fyneterm.WindowPosition), ставится RequestPosition с повтором и
         поправкой на трактовку WM. Регресс: cterm
         Test_Setup_StatePrecedence, Test_App_WindowPosition,
         Test_State_PositionRoundTrip, Test_Flags_WindowPosition.
         Точка входа перенесена: cterm/cmd/cterm -> cmd/cterm.

    0016.tab-and-snap-resize.txt исправлен 2026.11.17
         Не работал TAB (Fyne забирал его в переход фокуса, виджет не
         реализовывал fyne.Tabbable), Shift+Tab не кодировался как CBT
         (CSI Z); окно не подгонялось до целых клеток, если сетка не
         менялась (987 при сетке 109x24); на каждый пиксель ресайза
         писался DEBUG-журнал, а подгонка ставила в очередь горутины с
         fyne.Do(Resize) - окно «прыгало» и UI был занят. Регресс:
         pkg/fyneterm Test_Terminal_AcceptsTab,
         Test_EncodeKey_Special/Shift+Tab, Test_Terminal_OnResize.

    0015.wallpaper-not-aligned.txt исправлен 2026.11.16
         Прозрачность показывала ВЕСЬ wallpaper, ужатый в окно, а не ту
         часть фона рабочего стола, которая скрыта под окном; каждый шаг
         ресайза пересобирал подложку (масштаб+размытие) заново. Теперь
         обои раскладываются по экрану стилем окружения, фон экрана
         готовится один раз и кэшируется, а в кадр копируется участок под
         окном по положению из X11 (WindowScreenRect, purego+libX11,
         опрос 250 мс). Регресс: pkg/fyneterm
         Test_Terminal_WallpaperAlignedToWindow,
         Test_Terminal_WallpaperScreenCached, Test_DesktopImage_Styles,
         Test_Wallpaper_CropWindow, Test_Terminal_WallpaperPixelsCrop,
         Test_Terminal_WallpaperWithoutPosition; cterm
         Test_Setup_AutoWallpaperAligned, Test_Setup_AutoWallpaperStyleFallback.

    0014.screen-capture-timeout.txt исправлен 2026.11.16
         Снимок экрана (xwd -> XGetImage корневого окна) выполнялся без
         таймаута и мог подвесить запуск терминала при сбойном X-сервере
         (разбор зависания 2026.11.16 22:26 - doc/ai/bugs/0140). Теперь
         снимок по умолчанию не делается, а у CaptureDesktop есть
         CaptureTimeout (5 с) и WaitDelay; источник подложки пишется в
         журнал. Регресс: pkg/fyneterm Test_Wallpaper_CaptureTimeout,
         Test_Wallpaper_CaptureNoXwd.

    0010.wallpaper-scale.txt     исправлен 2026.11.16
         Псевдопрозрачность «не видна»: снимок рабочего стола
         масштабировался целиком, поэтому в окне была уменьшенная копия
         всего рабочего стола (на однотонных обоях неотличима от фона
         темы), а на HiDPI подложка считалась от логического размера и
         покрывала часть растра. Снимок вырезается 1:1 (позже - по
         положению окна, см. 0015), подложка готовится под размер растра.
         Регресс: pkg/fyneterm Test_Terminal_WallpaperPixelsCrop,
         Test_Terminal_WallpaperRasterSize; cterm
         Test_Setup_FileWallpaperFill.

    0007.hidpi-scale-window.txt   исправлен 2026.11.16
         На экране с масштабом Fyne 1.4 (Settings().Scale() = 0, auto)
         терминал занимал лишь часть окна: шрифты грузились в 1/1.4 от
         нужного, кадр рисовался 810x560 в растре 1134x784. Исправление:
         масштаб берётся с полотна (Canvas.Scale()), метрики клетки
         считаются от базового кегля и не зависят от масштаба, псевдографика
         рисуется начертанием с em-боксом по клетке. Регресс:
         pkg/fyneterm Test_ScaleFromSizes, Test_Terminal_FrameCoversRaster,
         Test_Terminal_LogicalCellScaleInvariant, Test_Terminal_SnapNoDrift,
         Test_Render_BoxGlyphTilesAtScale.
         Методика: снимки GUI - только с оконным менеджером (или
         -window <client>), процессы - kill по PID.

  0067 Vim и строка приглашения рисуются неверно (по скриншотам
       пользователя). ОТКРЫТ: нужен стенд с дампом экрана и сравнением с
       xterm; гипотезы - cursor/erase/DECSTBM, alt-screen, TERM в PTY,
       SIGWINCH после первого кадра.
  0068 Цвета mc «вырви глаз»: ожидается схема mc текущего пользователя.
       ОТКРЫТ: проверить палитру темы, TERM/COLORTERM, bold-bright.
  0069 Артефакты отрисовки при небольшой псевдопрозрачности (скриншоты
       пользователя). ОТКРЫТ: двойная альфа/накопление кадров, кэш
       подложки; сравнить с opacity=1.
  0076 nvim: E1568 «Terminal did not respond to DSR request for
       'background'». ИСПРАВЛЕН 2026.11.21: vt отвечает на OSC 10;?/11;?/
       12;? цветом темы, fyneterm пробрасывает Reply в pty. Регресс
       pkg/vt Test_Parser_OSCColorQuery + e2e nvim.
  0078 Рамка активной плитки перекрывала символы у края. ИСПРАВЛЕН
       2026.11.21: постоянный отступ содержимого PaneInset (2 px), рамка
       рисуется в отступе и стала 1 px (ActivePaneStroke), отступ не
       зависит от активности; зона drop и ручка — по содержимому. Тесты
       pkg/fyneterm Test_Tiles_PaneInset, Test_Tiles_LayoutNoGaps.
  0077 Окно «схлопывалось» при уменьшении шрифта. ИСПРАВЛЕН 2026.11.21:
       утверждено правило W11b — шрифт не меняет размер окна, сетка
       пересчитывается и центрируется. Тесты Test_Snapper_CellChange,
       Test_Terminal_GridPadding.
  0075 mc + resize + Ctrl+O: остаются цветные полосы от панелей.
       ИСПРАВЛЕН 2026.11.25: screen.resize дополнял строки шириной
       текущим цветом пера (панель mc), а не фоном самой строки; после
       Ctrl+O основной экран показывал эти хвосты. Теперь используется
       l.bg; регресс Test_Resize_MainPaddingUsesLineBG. См.
       0075.mc-resize-ctrl-o-garbage.txt.
  0074 OSK: включение/выключение меняло размер окна (режим вкладок), а
       fullscreen-цикл с клавиатурой уменьшал окно на её высоту каждый
       раз. ИСПРАВЛЕН 2026.11.21: snap.adopt/quiet, пиксельная геометрия
       для всех режимов, windowSizeForGrid + oskExtraHeight. Тесты
       Test_OSKToggle_WindowSizeUnchanged, Test_Snapper_AdoptKeepsWindow,
       Test_WindowSizeForGrid_OSK.
  0073 OSK: лишний символ после долгого удержания (Tapped+DoubleTapped
       того же жеста срабатывали после окна 500 мс) и Enter без
       автоповтора. ИСПРАВЛЕН 2026.11.21: подавление по флагу до
       следующего MouseDown, Enter снова repeatable. Тесты
       TestKey_LongHoldNoExtraChar, TestKey_PressFiresOnce.
  0072 OSK: зазор между клавишами не применялся (правка Layout потеряна
       при слиянии с параллельной веткой). ИСПРАВЛЕН 2026.11.21:
       rowLayout.Layout снова делает inset gap/2 и уменьшает клавишу на
       gap; FYNEOSK_GAP (авто ~6%, 3…10 px). Регресс TestRowLayout_Gap.
  0071 OSK: самовозбуждение/«мигание» клавиатуры после EN/RU (автоповтор
       переключал состояние каждые 80 мс, таймеры уничтоженных клавиш
       продолжали работать). ИСПРАВЛЕН 2026.11.21: служебные клавиши не
       повторяются, Panel.stopLiveKeys() при перестройке. Тесты
       TestStaleRepeat_StoppedOnRebuild, TestLanguageKey_NoOscillation.
  0070 snap/tabs: tabs.BarSize() = 36 px, фактическая высота панели при
       раскладке - 32 px; тесты Test_Snapper_Rounding и
       Test_Tabs_SwitchKeepsWindow падают и на HEAD (допуск «полклетки»
       в snap.go тестом не учтён, а BarSize расходится с Layout).
       ОТКРЫТ: см. 0070.snap-tabs-bar-height.txt.
  Анализ паритета с эталонным терминалом: cterm/doc/ai/xfce4-terminal-parity.txt
  (меню и первая вкладка настроек xfce4-terminal 1.1.4, диалог
  небезопасной вставки; SPEC §6a U6-U8, TODO U-6/U-7).


5.  Перенос журнала замечаний (ERRORS.txt)

    5.1. Файл cterm/ERRORS.txt был ВРЕМЕННЫМ журналом замечаний
         пользователя: короткие записи «что случилось / что сделано».
         По мере разбора они переносятся в полноценные баг-отчёты
         (формат §2), после чего файл удаляется: единственные
         источники истины — баг-отчёты, TODO.txt (история работ) и
         аудиты doc/ai/audits/.
    5.2. Соответствие «запись журнала -> баг-отчёт» (для ссылок в коде
         и документации; ID журнала больше не используются). Внутри
         перенесённых отчётов могут встречаться ссылки вида «(E-0018)» —
         это ИСХОДНЫЕ номера журнала, разрешаются по таблице ниже:

    E-0001 -> 0081.help-window-scale-layout
    E-0002 -> 0082.help-window-esc-keys
    E-0003 -> 0083.osk-symbol-page-shift
    E-0004 -> 0079, 0080
    E-0005 -> 0084.osk-key-step
    E-0006 -> 0085.osk-fn-keys-app-first
    E-0007 -> 0086.osk-keys-ceiling
    E-0008 -> 0087.bar-menu-grip-scale
    E-0009 -> 0088.osk-landscape-restored
    E-0010 -> 0089.f11-focus-overlay
    E-0011 -> 0090.fullscreen-restore-garbage
    E-0012 -> 0091.help-keys-in-mobile
    E-0013 -> 0092.osk-oneshot-fn-sticky
    E-0014 -> 0093.osk-hard-sign-soft-sign
    E-0015 -> 0094.mobile-settings-not-open
    E-0016 -> 0095.f11-focus-lost
    E-0017 -> 0096.mobile-settings-tab-keys
    E-0018 -> 0097.settings-overlay-over-keyboard
    E-0019 -> 0098.settings-compact-bottom
    E-0020 -> 0099.osk-shortcut-repeat
    E-0021 -> 0100.settings-empty-status-strip
    E-0022 -> 0101.osk-special-keys-entry
    E-0023 -> 0102.osk-tap-keeps-focus
    E-0024 -> 0103.osk-keep-focus-on-tap
    E-0025 -> 0104.osk-landscape-language-comma
    E-0026 -> 0105.osk-hard-soft-sign-hints
    E-0027 -> 0106.osk-setlanguage-rebuild
    E-0028 -> 0107.osk-shift-labels-bottom-row
    E-0029 -> 0108.osk-hide-expand-width
    E-0030 -> 0109.osk-shots-fn-layer
    E-0031 -> 0110.osk-real-vs-screenshots
    E-0032 -> 0111.scrollbar-zone-centered-grid
    E-0033 -> 0112.aurora-desktop-mobile
    E-0034 -> 0113.fynepatch-normal-build
    E-0035 -> 0114.mobile-settings-scrollbar-gutter
    E-0036 -> 0113 (отдельной записи в журнале не было: ссылки в
              коде на «страховку» после старта/тапа)
    E-0037 -> 0115.aurora-menu-launch
    E-0038 -> 0079

// EOF: "README.txt"
