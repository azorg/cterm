# AGENT-LOG — журнал ИИ-агента (pkg/fynelayout)

До 2026-12-13 файл назывался `ChangeLog.ai` (ai-rnd D-09/D-16, playbook E).

2026.12.21 [Вс] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (CT-0064, SPEC 16.21, план 0022): умолчания `tab-select` -
   Super+1..Super+9, `tab-last` - Super+0 вместо Alt+N; Alt+цифры не
   заняты и уходят программе. actions_test.go проверяет новые умолчания.

2026.12.13 [Вс] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (CT-0061, SPEC 16.19, план 0012): умолчания
   LayoutFocusLeft/Right/Up/Down - Super+Left/Right/Up/Down вместо
   Alt+...; Alt+стрелки больше не перехватываются и уходят программе
   (pi/vim/readline). Обновлены комментарии BindFocusToTabs и
   focus_test.go (поведение обработчиков не менялось - только
   умолчания). Риск: WM/DE может занимать Super+стрелки; сочетания
   настраиваются в keybindings.layout-focus-*.

2026.11.29 [Сб] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0237, замечание товарища автора проекта 2026.11.29):
   фокус плиток в РАЗВЁРНУТОМ виде шёл по геометрии СКРЫТОЙ раскладки -
   Alt+Left/Right «не находили» соседа, Alt+Down уводил на невидимую
   плитку. В зуме (Tiles.Zoomed() != "") навигация теперь по ПОРЯДКУ
   depth-first и без круга: Left/Right - соседняя, Up/Down -
   первая/последняя (focusOrdered, направление - focusDelta). В обычном
   виде фокус остаётся геометрическим (FocusNeighbor) - прежнее
   поведение и SPEC L10 сохранены.
 * ДОБАВЛЕНО (паритет вкладок/плиток): BindFocusToTabs перекрывает все
   четыре Alt+стрелки - в режиме вкладок Up/Down ведут на первую/
   последнюю вкладку (раньше этих действий в вкладках не было), Left/
   Right без круга как раньше.
 * ТЕСТЫ: focus_test.go - Test_Tiles_FocusOrderedWhenZoomed,
   Test_Tiles_FocusGeometricWhenVisible, Test_Tabs_FocusFirstLast
   (на старом actions.go падают). Отчёт
   doc/ai/bugs/0237.cterm-alt-arrows-zoomed-tiles.txt.

2026.11.26 [Чт] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕН пакет: общие действия/обработчики вкладок и плиток для
   cterm и ctty (P0). Вынесены ID, подписи, умолчания и обработчики из
   cterm/cmd/cterm; cterm использует пакет как потребитель.
 * ДОБАВЛЕНО: SwitchMode (tabs<->tiles, detach/attach), LockTabActions,
   BindFocusToTabs, TileMoveEnabled/TileMove, NewPaneOrTab.
 * ТЕСТЫ: actions_test (метаданные/умолчания), tabs_test (реальные
   fyneterm.Tabs/Tiles: new/select/move, split/zoom/toggle).
 * P0 ЗАВЕРШЁН: cterm полностью делегирует метаданные/умолчания и
   обработчики/политику (SwitchMode, LockTabActions, BindFocusToTabs,
   TileMove*) в этот пакет; cterm остаётся потребителем.
