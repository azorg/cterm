// File: "layer.go"

package fynetouch

import (
	"image/color"
	"math"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

// Параметры длинного нажатия на слое (SPEC-TOUCH T4.1: те же, что у
// терминала — 500 мс и ход не больше 10 px).
const (
	// LongPressDelay - время удержания до срабатывания.
	LongPressDelay = 500 * time.Millisecond
	// LongPressSlop - допустимое движение, px.
	LongPressSlop = 10.0
)

// Layer — прозрачный слой поверх содержимого, который забирает
// перетаскивание себе и превращает его в прокрутку target.
//
// Зачем: выделяемый текст Fyne (widget.Label с Selectable, widget.Entry)
// сам является fyne.Draggable — протяжка по нему выделяет текст. На
// планшете же ожидается, что протяжка листает содержимое (Termux,
// Android), а выделение делается двойным/тройным тапом. Слой стоит
// ВЫШЕ текста, поэтому выигрывает поиск Draggable у драйвера.
//
// Тапы слой НЕ перехватывает: он не реализует fyne.Tappable,
// fyne.SecondaryTappable и fyne.Scrollable, поэтому клик, двойной клик
// (слово), тройной (строка), контекстное меню «Копировать» и колесо
// по-прежнему достаются тексту под слоем.
//
// Слой кладётся в container.NewStack поверх блока текста и растягивается
// по его размеру; собственных размеров (MinSize) он не навязывает.
type Layer struct {
	widget.BaseWidget

	drag grip

	// longPress - обработчик удержания (приложение включает режим
	// выделения в тексте под слоем). Слой реализует desktop.Mouseable,
	// поэтому получает нажатие/отпускание, но НЕ реализует Tappable:
	// тапы, двойной/тройной тап и колесо по-прежнему доходят до текста.
	longPress func(fyne.Position)

	// mu защищает состояние удержания: таймер срабатывает в СВОЕЙ
	// горутине (time.AfterFunc), а нажатие/протяжка/отпускание приходят
	// из горутины Fyne. Без замка `go test -race` ловит гонку на
	// timer/moved/pressPos (и на обработчике longPress).
	mu       sync.Mutex
	timer    *time.Timer
	pressPos fyne.Position
	moved    bool
}

// Ассерты интерфейсов Fyne.
var (
	_ fyne.Widget       = (*Layer)(nil)
	_ fyne.Draggable    = (*Layer)(nil)
	_ desktop.Mouseable = (*Layer)(nil)
)

// NewLayer создаёт слой перетаскивания, который прокручивает target.
func NewLayer(target *container.Scroll) *Layer {
	l := &Layer{}
	l.drag.scroll = target
	l.ExtendBaseWidget(l)
	return l
}

// Target возвращает контейнер прокрутки, которым управляет слой.
func (l *Layer) Target() *container.Scroll {
	if l == nil {
		return nil
	}
	return l.drag.scroll
}

// CreateRenderer реализует fyne.Widget: полностью прозрачный прямоугольник.
func (l *Layer) CreateRenderer() fyne.WidgetRenderer {
	rect := canvas.NewRectangle(color.Transparent)
	rect.StrokeColor = color.Transparent
	return widget.NewSimpleRenderer(rect)
}

// SetLongPress задаёт обработчик ДЛИННОГО НАЖАТИЯ по слою (SPEC-TOUCH
// T4.1): приложение включает режим выделения в тексте под слоем. nil -
// удержание не нужно.
func (l *Layer) SetLongPress(fn func(fyne.Position)) {
	if l == nil {
		return
	}
	l.mu.Lock()
	l.longPress = fn
	l.mu.Unlock()
}

// MouseDown реализует desktop.Mouseable: взводит ожидание удержания.
func (l *Layer) MouseDown(ev *desktop.MouseEvent) {
	if l == nil || ev == nil {
		return
	}
	l.mu.Lock()
	if l.longPress == nil {
		l.mu.Unlock()
		return
	}
	if l.timer != nil {
		l.timer.Stop()
		l.timer = nil
	}
	l.pressPos = ev.Position
	l.moved = false
	pos := ev.Position
	l.timer = time.AfterFunc(LongPressDelay, func() {
		fyne.Do(func() { l.fireLongPress(pos) })
	})
	l.mu.Unlock()
}

// MouseUp реализует desktop.Mouseable: отпускание отменяет удержание.
func (l *Layer) MouseUp(*desktop.MouseEvent) { l.cancelLongPress() }

// fireLongPress вызывает обработчик, если палец не сдвинулся.
//
// Замок берётся только на чтение состояния: обработчик (это код
// приложения, он может звать методы слоя) вызывается БЕЗ замка.
func (l *Layer) fireLongPress(pos fyne.Position) {
	l.mu.Lock()
	l.timer = nil
	fn := l.longPress
	if l.moved || fn == nil {
		l.mu.Unlock()
		return
	}
	l.mu.Unlock()
	fn(pos)
}

// cancelLongPress отменяет ожидание удержания.
func (l *Layer) cancelLongPress() {
	if l == nil {
		return
	}
	l.mu.Lock()
	if l.timer != nil {
		l.timer.Stop()
		l.timer = nil
	}
	l.mu.Unlock()
}

// noteMove отмечает движение сверх порога (это протяжка, а не удержание).
func (l *Layer) noteMove(p fyne.Position) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.moved {
		return
	}
	if math.Hypot(float64(p.X-l.pressPos.X), float64(p.Y-l.pressPos.Y)) <= LongPressSlop {
		return
	}
	l.moved = true
	if l.timer != nil {
		l.timer.Stop()
		l.timer = nil
	}
}

// Dragged реализует fyne.Draggable: листает содержимое под слоем.
func (l *Layer) Dragged(ev *fyne.DragEvent) {
	if ev == nil {
		return
	}
	l.noteMove(ev.Position)
	l.drag.drag(ev.Dragged.DX, ev.Dragged.DY)
}

// DragEnd реализует fyne.Draggable.
func (l *Layer) DragEnd() {
	l.cancelLongPress()
	l.drag.end()
}

// EOF: "layer.go"
