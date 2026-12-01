package fynetouch // import "github.com/azorg/cterm/pkg/fynetouch"

Package fynetouch — прокрутка содержимого «пальцем» (drag-to-scroll).

Fyne сам прокручивает container.Scroll перетаскиванием ТОЛЬКО в мобильных
сборках (Dragged/DragEnd объявлены в internal/widget/scroller_mobile.go
под тегами android/ios/mobile/ci). В обычной десктопной сборке (glfw)
container.Scroll не реализует fyne.Draggable, поэтому протяжка мышью или пальцем
по области прокрутки ничего не делает — а на планшете это единственный привычный
способ листать (так работает Termux на Android).

Пакет восполняет этот пробел, не копируя Fyne: содержимое двигается штатным
Scroll.ScrollToOffset, жест — обычный fyne.Draggable.

Два инструмента:

  - Pane — прокручиваемое содержимое, которое листается протяжкой (контент
    «следует за пальцем» 1:1). Оборачивает container.Scroll; колесо, полоса
    прокрутки, поля ввода и ползунки внутри работают как раньше: Fyne отдаёт
    перетаскивание САМОМУ ГЛУБОКОМУ Draggable, и элемент управления внутри
    получает жест раньше Pane.

  - Layer — прозрачный слой ПОВЕРХ содержимого для случаев, когда внутренний
    объект сам является Draggable, но жест должен листать: выделяемый текст Fyne
    (widget.Label с Selectable) при протяжке выделяет, а на планшете ожидается
    прокрутка. Слой забирает перетаскивание себе, а тапы/двойные тапы пропускает
    вниз: он не реализует fyne.Tappable, поэтому Fyne находит текст под ним.

Типовое применение (cterm, режим --mobile):

    scroll := container.NewVScroll(body)
    pane := fynetouch.New(scroll)      // или NewWithDirection(scroll, dir)

    // Выделяемый текст: слой поверх каждого блока.
    block := container.NewStack(label, fynetouch.NewLayer(scroll))

Направление и пределы берутся у самого Scroll (Direction, MinSize содержимого):
за края содержимого прокрутка не выходит, дробные пиксели накапливаются, поэтому
медленный жест не «теряется».

Инерция после отрыва пальца (fling) в этой версии НЕ реализована: сначала
проверяется «жёсткий» скролл 1:1 (SPEC-MOBILE M11.8). События приходят из
UI-потока Fyne (Dragged), никаких своих горутин пакет не заводит.

CONSTANTS

const (
	// FlingMinVelocity - минимальная скорость броска (px/мс): ниже неё
	// прокрутка просто останавливается (без «подталкивания»).
	FlingMinVelocity = 0.15

	// FlingTau - постоянная времени затухания (мс): 250 мс даёт
	// привычное «Android» ощущение — движение гаснет примерно за 0.5 с.
	FlingTau = 250.0

	// FlingMaxTime - максимальная длительность инерции (мс).
	FlingMaxTime = 600.0

	// FlingMaxScreens - максимальный «доброс» в экранах: длинный бросок
	// не должен улетать в начало истории.
	FlingMaxScreens = 1.5

	// FlingWindow - окно оценки скорости (мс): движения старше не
	// учитываются, чтобы «замирание» перед отрывом гасило бросок.
	FlingWindow = 80 * time.Millisecond
)
    Параметры инерции (единицы Fyne, время — миллисекунды).

const (
	// LongPressDelay - время удержания до срабатывания.
	LongPressDelay = 500 * time.Millisecond
	// LongPressSlop - допустимое движение, px.
	LongPressSlop = 10.0
)
    Параметры длинного нажатия на слое (SPEC-TOUCH T4.1: те же, что у терминала
    — 500 мс и ход не больше 10 px).


FUNCTIONS

func FlingDuration(vx, vy float64) time.Duration
    FlingDuration возвращает длительность инерции для скорости v: до
    FlingMaxTime, пока скорость не упадёт ниже порога.

func FlingLimit(v, offset, max float32) float64
    FlingLimit ограничивает «доброс» инерции по оси: не больше FlingMaxScreens
    экранов и не больше доступного хода прокрутки (offset - текущее смещение,
    max - максимальное).

func FlingOffset(v float64, elapsed time.Duration) float64
    FlingOffset возвращает НАКОПЛЕННОЕ смещение за elapsed при начальной
    скорости v (px/мс): s(t) = v*tau*(1-exp(-t/tau)).

    Функция чистая: одинаковые аргументы дают одинаковый результат, поэтому её
    легко проверить тестом и посчитать в кадре без состояния.

func ScrollOf(obj fyne.CanvasObject) *container.Scroll
    ScrollOf возвращает контейнер прокрутки внутри объекта: сам объект
    (container.Scroll), Pane или слой fynetouch. nil - прокрутки нет.

    Нужен приложению, которое хранит ссылку на Scroll, но в мобильном режиме
    оборачивает его в Pane (клавиши листания, ScrollToTop).


TYPES

type Layer struct {
	widget.BaseWidget

	// Has unexported fields.
}
    Layer — прозрачный слой поверх содержимого, который забирает перетаскивание
    себе и превращает его в прокрутку target.

    Зачем: выделяемый текст Fyne (widget.Label с Selectable, widget.Entry) сам
    является fyne.Draggable — протяжка по нему выделяет текст. На планшете же
    ожидается, что протяжка листает содержимое (Termux, Android), а выделение
    делается двойным/тройным тапом. Слой стоит ВЫШЕ текста, поэтому выигрывает
    поиск Draggable у драйвера.

    Тапы слой НЕ перехватывает: он не реализует fyne.Tappable,
    fyne.SecondaryTappable и fyne.Scrollable, поэтому клик, двойной клик
    (слово), тройной (строка), контекстное меню «Копировать» и колесо
    по-прежнему достаются тексту под слоем.

    Слой кладётся в container.NewStack поверх блока текста и растягивается по
    его размеру; собственных размеров (MinSize) он не навязывает.

func NewLayer(target *container.Scroll) *Layer
    NewLayer создаёт слой перетаскивания, который прокручивает target.

func (l *Layer) CreateRenderer() fyne.WidgetRenderer
    CreateRenderer реализует fyne.Widget: полностью прозрачный прямоугольник.

func (l *Layer) DragEnd()
    DragEnd реализует fyne.Draggable.

func (l *Layer) Dragged(ev *fyne.DragEvent)
    Dragged реализует fyne.Draggable: листает содержимое под слоем.

func (l *Layer) MouseDown(ev *desktop.MouseEvent)
    MouseDown реализует desktop.Mouseable: взводит ожидание удержания.

func (l *Layer) MouseUp(*desktop.MouseEvent)
    MouseUp реализует desktop.Mouseable: отпускание отменяет удержание.

func (l *Layer) SetLongPress(fn func(fyne.Position))
    SetLongPress задаёт обработчик ДЛИННОГО НАЖАТИЯ по слою (SPEC-TOUCH T4.1):
    приложение включает режим выделения в тексте под слоем. nil - удержание не
    нужно.

func (l *Layer) Target() *container.Scroll
    Target возвращает контейнер прокрутки, которым управляет слой.

type Pane struct {
	widget.BaseWidget

	// Has unexported fields.
}
    Pane — прокручиваемое содержимое, которое листается протяжкой (аналог
    container.Scroll из мобильной сборки Fyne).

    Внутренние элементы управления сохраняют приоритет: Fyne передаёт
    перетаскивание САМОМУ ГЛУБОКОМУ объекту, реализующему fyne.Draggable,
    поэтому ползунок, поле ввода или бегунок полосы прокрутки получают жест
    раньше Pane.

func New(scroll *container.Scroll) *Pane
    New оборачивает готовый контейнер прокрутки в Pane.

func NewScroll(content fyne.CanvasObject) *Pane
    NewScroll создаёт Pane с прокруткой в обе стороны (как container.NewScroll).

func NewVScroll(content fyne.CanvasObject) *Pane
    NewVScroll создаёт Pane с вертикальной прокруткой содержимого — замена
    container.NewVScroll для мобильного представления.

func (p *Pane) CreateRenderer() fyne.WidgetRenderer
    CreateRenderer реализует fyne.Widget: рисуется обёрнутый Scroll.

func (p *Pane) DragEnd()
    DragEnd реализует fyne.Draggable: жест закончен.

func (p *Pane) Dragged(ev *fyne.DragEvent)
    Dragged реализует fyne.Draggable: содержимое следует за пальцем.

func (p *Pane) Scroll() *container.Scroll
    Scroll возвращает обёрнутый контейнер прокрутки: нужен приложению для клавиш
    листания (PgUp/PgDn), ScrollToTop и настройки MinSize.

type Velocity struct {
	// Has unexported fields.
}
    Velocity — оценка скорости пальца (px/мс) по последним событиям.

    Нулевое значение готово к использованию: первый замер только запоминает
    точку. Знак — направление движения ПАЛЬЦА (вниз/вправо — положительный),
    как у fyne.Delta; вызывающий сам переводит его в смещение прокрутки.

func (v *Velocity) Add(dx, dy float32, now time.Time)
    Add учитывает смещение пальца (dx, dy) с меткой времени now.

func (v *Velocity) Reset()
    Reset сбрасывает оценку (новый жест, отмена инерции).

func (v *Velocity) Vector() (vx, vy float64)
    Vector возвращает текущую оценку скорости (px/мс). Нет данных или движение
    ниже порога — нули (броска не будет).

