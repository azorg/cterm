// File: "pane.go"

package fynetouch

import (
	"math"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// Pane — прокручиваемое содержимое, которое листается протяжкой
// (аналог container.Scroll из мобильной сборки Fyne).
//
// Внутренние элементы управления сохраняют приоритет: Fyne передаёт
// перетаскивание САМОМУ ГЛУБОКОМУ объекту, реализующему fyne.Draggable,
// поэтому ползунок, поле ввода или бегунок полосы прокрутки получают жест
// раньше Pane.
type Pane struct {
	widget.BaseWidget

	scroll *container.Scroll
	drag   grip
}

// Ассерты интерфейсов Fyne.
var (
	_ fyne.Widget    = (*Pane)(nil)
	_ fyne.Draggable = (*Pane)(nil)
)

// New оборачивает готовый контейнер прокрутки в Pane.
func New(scroll *container.Scroll) *Pane {
	p := &Pane{scroll: scroll}
	p.drag.scroll = scroll
	p.ExtendBaseWidget(p)
	return p
}

// NewVScroll создаёт Pane с вертикальной прокруткой содержимого — замена
// container.NewVScroll для мобильного представления.
func NewVScroll(content fyne.CanvasObject) *Pane {
	return New(container.NewVScroll(content))
}

// NewScroll создаёт Pane с прокруткой в обе стороны (как
// container.NewScroll).
func NewScroll(content fyne.CanvasObject) *Pane {
	return New(container.NewScroll(content))
}

// Scroll возвращает обёрнутый контейнер прокрутки: нужен приложению для
// клавиш листания (PgUp/PgDn), ScrollToTop и настройки MinSize.
func (p *Pane) Scroll() *container.Scroll {
	if p == nil {
		return nil
	}
	return p.scroll
}

// CreateRenderer реализует fyne.Widget: рисуется обёрнутый Scroll.
func (p *Pane) CreateRenderer() fyne.WidgetRenderer {
	if p.scroll == nil {
		return widget.NewSimpleRenderer(container.NewWithoutLayout())
	}
	return widget.NewSimpleRenderer(p.scroll)
}

// Dragged реализует fyne.Draggable: содержимое следует за пальцем.
func (p *Pane) Dragged(ev *fyne.DragEvent) {
	if ev == nil {
		return
	}
	p.drag.drag(ev.Dragged.DX, ev.Dragged.DY)
}

// DragEnd реализует fyne.Draggable: жест закончен.
func (p *Pane) DragEnd() { p.drag.end() }

// ScrollOf возвращает контейнер прокрутки внутри объекта: сам объект
// (container.Scroll), Pane или слой fynetouch. nil - прокрутки нет.
//
// Нужен приложению, которое хранит ссылку на Scroll, но в мобильном
// режиме оборачивает его в Pane (клавиши листания, ScrollToTop).
func ScrollOf(obj fyne.CanvasObject) *container.Scroll {
	switch o := obj.(type) {
	case *container.Scroll:
		return o
	case *Pane:
		return o.Scroll()
	case *Layer:
		return o.Target()
	}
	return nil
}

// grip — состояние одного жеста перетаскивания: накопленное смещение,
// начало жеста и инерция после отрыва (SPEC-TOUCH T3). Общий код Pane и
// Layer.
type grip struct {
	scroll *container.Scroll

	active bool
	off    fyne.Position // смещение на начало жеста (px)

	// vel — скорость пальца для инерции; anim — текущая анимация
	// «доброса». Анимация останавливается новым касанием, достижением
	// края содержимого или сменой размера.
	vel  Velocity
	anim *fyne.Animation
}

// drag применяет смещение пальца (dx, dy в пикселях) к прокрутке.
//
// Знак — «контент следует за пальцем»: палец вниз (dy > 0) тянет
// содержимое вниз, то есть открывает более ранние строки (Offset.Y
// уменьшается). Так же ведут себя Termux, Android и мобильная сборка
// Fyne (Scroll.Dragged: updateOffset(e.Dragged.DX, e.Dragged.DY)).
func (g *grip) drag(dx, dy float32) {
	s := g.scroll
	if s == nil {
		return
	}
	if !isFinite(dx) || !isFinite(dy) {
		return
	}
	switch s.Direction {
	case fyne.ScrollNone:
		return
	case fyne.ScrollVerticalOnly:
		dx = 0
	case fyne.ScrollHorizontalOnly:
		dy = 0
	}
	if !g.active {
		// Начало жеста: отсчёт от ТЕКУЩЕГО смещения (его мог поставить
		// колесо или клавиши до нажатия). Инерцию останавливаем: палец
		// «ловит» содержимое в текущей точке (SPEC-TOUCH T3.5).
		g.stopFling()
		g.active = true
		g.off = s.Offset
		g.vel.Reset()
	}
	// Скорость считаем по движению ПАЛЬЦА (для инерции после отрыва).
	g.vel.Add(dx, dy, time.Now())
	min := s.Content.MinSize()
	size := s.Size()
	// Скроллим только на реальную разницу: если содержимое короче окна,
	// пределы нулевые и жест ничего не двигает.
	g.off.X = clampOffset(g.off.X-dx, min.Width-size.Width)
	g.off.Y = clampOffset(g.off.Y-dy, min.Height-size.Height)
	s.ScrollToOffset(g.off)
}

// end завершает жест: следующая протяжка снова начнётся от текущего
// смещения; при достаточной скорости запускается инерция (SPEC-TOUCH T3).
func (g *grip) end() {
	if !g.active {
		g.vel.Reset()
		return
	}
	g.active = false
	g.startFling()
}

// stopFling останавливает инерцию (новое касание, край, смена размера).
func (g *grip) stopFling() {
	if g.anim != nil {
		g.anim.Stop()
		g.anim = nil
	}
}

// startFling продолжает прокрутку после отрыва пальца.
//
// Знак: скорость измеряется по движению пальца, а содержимое следует за
// пальцем, поэтому смещение прокрутки меняется на ПРОТИВОПОЛОЖНУЮ
// величину (-v*t). Затухание — FlingOffset (экспонента, см. fling.go).
func (g *grip) startFling() {
	vx, vy := g.vel.Vector()
	g.vel.Reset()
	s := g.scroll
	if s == nil || (vx == 0 && vy == 0) {
		return
	}
	switch s.Direction {
	case fyne.ScrollNone:
		return
	case fyne.ScrollVerticalOnly:
		vx = 0
	case fyne.ScrollHorizontalOnly:
		vy = 0
	}
	off := s.Offset
	maxX, maxY := contentMax(s)
	// Доступный «доброс»: не больше FlingMaxScreens и не больше хода до
	// края (SPEC-TOUCH T3.4).
	limX := flingRoom(-vx, off.X, maxX)
	limY := flingRoom(-vy, off.Y, maxY)
	if limX <= 0 && limY <= 0 {
		return
	}
	dur := FlingDuration(vx, vy)
	if dur <= 0 {
		return
	}
	// Начало инерции: позиция считается от смещения в момент отрыва.
	g.stopFling()
	var anim *fyne.Animation
	anim = fyne.NewAnimation(dur, func(p float32) {
		elapsed := time.Duration(float64(dur) * float64(p))
		dx := FlingOffset(vx, elapsed)
		dy := FlingOffset(vy, elapsed)
		x, y := off.X, off.Y
		hitX, hitY := limX > 0 && dx >= limX, limY > 0 && dy >= limY
		if hitX {
			dx = limX
		}
		if hitY {
			dy = limY
		}
		x = clampOffset(off.X-float32(dx), maxX)
		y = clampOffset(off.Y-float32(dy), maxY)
		s.ScrollToOffset(fyne.NewPos(x, y))
		if hitX || hitY || p >= 1 {
			// Край содержимого или конец анимации: дальше не двигаем.
			anim.Stop()
			if g.anim == anim {
				g.anim = nil
			}
		}
	})
	anim.Curve = fyne.AnimationLinear
	g.anim = anim
	anim.Start()
}

// contentMax возвращает предельные смещения прокрутки (по осям).
func contentMax(s *container.Scroll) (float32, float32) {
	if s == nil || s.Content == nil {
		return 0, 0
	}
	min := s.Content.MinSize()
	size := s.Size()
	return float32(math.Max(0, float64(min.Width-size.Width))),
		float32(math.Max(0, float64(min.Height-size.Height)))
}

// flingRoom — сколько пикселей ещё можно «добросить» по оси при скорости v
// (знак — направление смещения прокрутки): не больше FlingMaxScreens и не
// больше остатка до края.
func flingRoom(v float64, offset, max float32) float64 {
	if !isFinite(float32(v)) || !isFinite(offset) || !isFinite(max) || v == 0 {
		return 0
	}
	limit := float64(max) * FlingMaxScreens
	room := 0.0
	if v > 0 {
		room = float64(offset)
	} else {
		room = float64(max - offset)
	}
	if room < limit {
		limit = room
	}
	if limit < 0 {
		limit = 0
	}
	return limit
}

// clampOffset ограничивает смещение прокрутки диапазоном 0..limit
// (limit < 0 - содержимое короче окна, прокрутки нет).
func clampOffset(v, limit float32) float32 {
	if !isFinite(v) {
		return 0
	}
	if limit <= 0 {
		return 0
	}
	if v < 0 {
		return 0
	}
	if v > limit {
		return limit
	}
	return v
}

// isFinite сообщает, что значение пригодно для арифметики прокрутки
// (NaN/Inf от драйвера не должны ломать смещение).
func isFinite(v float32) bool {
	f := float64(v)
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

// EOF: "pane.go"
