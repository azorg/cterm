# AGENT-LOG — журнал ИИ-агента (pkg/fynetouch)

До 2026-12-13 файл назывался `ChangeLog.ai` (ai-rnd D-09/D-16, playbook E).

2026.11.30 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ДОКУМЕНТИРОВАНО (TD-061): гигиена маркера `// EOF:` - устранены
   дубли/сдвиг маркера в файлах: layer_test.go. Код и поведение не
   менялись.

2026.11.27 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0229): гонка данных в `Layer` — состояние удержания
   (`timer`, `moved`, `pressPos`, обработчик `longPress`) читалось из
   горутины таймера (`time.AfterFunc`) и писалось из горутины Fyne без
   синхронизации (`go test -race`). Добавлен `sync.Mutex`: обработчик
   вызывается БЕЗ замка (он может звать методы слоя), отмена/сдвиг/сброс
   таймера — под замком. Регресс: Test_Layer_* под `-race` (тест
   синхронизирует свой срез результатов).
 * ДОБАВЛЕНО: `Makefile` (make = fmt+simplify+vet+test+doc, `make doc`
   собирает README.txt/README.md).

2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО: Layer.SetLongPress(fn) + desktop.Mouseable - длинное
   нажатие по слою (500 мс, ход <= 10 px) вызывает обработчик (режим
   выделения в тексте справки); отпускание и движение сверх порога
   отменяют. Слой остаётся НЕ Tappable: тапы/двойной-тройной тап/колесо
   по-прежнему доходят до текста. Тесты Test_Layer_LongPress*.

2026.11.25 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (SPEC-TOUCH T3): fling.go - общая арифметика инерции
   прокрутки: Velocity (EMA скорости по последним ~80 мс), FlingOffset
   (экспоненциальное затухание, tau 250 мс), FlingDuration (до 600 мс),
   FlingLimit и константы FlingMinVelocity/FlingMaxScreens. Функции
   чистые, без Fyne: анимацию запускает вызывающий (fyne.Animation).
 * ДОБАВЛЕНО: Pane/Layer запускают инерцию после отрыва пальца
   (grip.startFling/stopFling): «доброс» ограничен краем и 1.5 экрана,
   новое касание останавливает, знак — контент следует за пальцем.
 * ТЕСТЫ: fling_test.go (затухание/длительность/EMA, инерция Pane,
   остановка касанием, короткое содержимое).

2026.11.25 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * СОЗДАН пакет (план 0062, TODO U-95): прокрутка содержимого
   перетаскиванием (drag-to-scroll) для десктопной сборки Fyne. Fyne
   2.8 сам листает container.Scroll перетаскиванием только в мобильных
   сборках (scroller_mobile.go под тегами android/ios/mobile/ci), а на
   планшете это единственный привычный жест (Termux/Android).
 * ДОБАВЛЕНО: Pane - обёртка Scroll, реализующая fyne.Draggable
   (New/NewVScroll/NewScroll/Scroll); содержимое следует за пальцем 1:1,
   пределы берутся у Scroll, дробные пиксели не теряются, NaN/Inf
   отбрасываются. Вложенные ползунки/поля ввода/бегунок сохраняют
   приоритет (Fyne отдаёт жест самому глубокому Draggable).
 * ДОБАВЛЕНО: Layer - прозрачный слой поверх ВЫДЕЛЯЕМОГО текста (Label с
   Selectable сам является Draggable): забирает перетаскивание в
   прокрутку, но не реализует Tappable/SecondaryTappable/Scrollable,
   поэтому тап/двойной тап/меню «Копировать»/колесо остаются тексту.
 * ДОБАВЛЕНО: ScrollOf - достать внутренний *container.Scroll из Scroll,
   Pane или Layer (приложению нужны клавиши листания и ScrollToTop).
 * ТЕСТЫ: Test_Pane_DragScrolls/ClampsAtEdges/Direction/ShortContentNoDrag/
   InnerDraggableWins, Test_Layer_StealsDrag/KeepsTaps/
   RealSelectableLabel/WithoutLayerLabelSelects, Test_ScrollOf,
   Test_ClampOffset.
