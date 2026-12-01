// File: "gesture.go"

package touchscroll

import "math"

// Коды evdev, нужные для мультитача (linux/input-event-codes.h).
const (
	evSyn = 0x00
	evKey = 0x01
	evAbs = 0x03

	synReport = 0x00

	btnTouch = 0x14a

	absMTX          = 0x35
	absMTY          = 0x36
	absMTSlot       = 0x2f
	absMTTrackingID = 0x39
)

// Event — одно событие evdev (подмножество struct input_event).
type Event struct {
	Type  uint16
	Code  uint16
	Value int32
}

// Gesture — распознаватель «двух пальцев» из потока событий.
//
// Состояние: слоты ABS_MT_*. Жест активен, когда ровно ДВА слота имеют
// координаты; один палец — обычный тап (пакет не трогаем), три и больше —
// жест не распознаём (например, это не прокрутка, а игра/масштаб).
type Gesture struct {
	lineHeight int // высота строки в пикселях (>=4)
	threshold  int // мёртвая зона начала движения, px (по умолчанию 8)

	slots map[int32]*slot
	cur   int32 // текущий слот (ABS_MT_SLOT)

	gesture bool    // жест начат (два пальца)
	lastY   float64 // среднее Y на прошлом SYN
	acc     float64 // накопленное движение, px
}

type slot struct {
	active bool
	x, y   int32
}

// New создаёт распознаватель жеста: lineHeight — высота строки терминала в
// пикселях (по ней считается число строк на пиксель движения).
func New(lineHeight int) *Gesture {
	if lineHeight < 4 {
		lineHeight = 4
	}
	return &Gesture{lineHeight: lineHeight, threshold: 8,
		slots: make(map[int32]*slot)}
}

// Feed обрабатывает одно событие. Возвращает шаг прокрутки в строках
// (положительный — вверх, в историю) и признак, что шаг есть.
//
// Вызывать строго по одному событию в порядке чтения устройства; дроби
// накапливаются до целой строки, поэтому медленный жест не теряется.
func (g *Gesture) Feed(ev Event) (int, bool) {
	switch ev.Type {
	case evAbs:
		switch ev.Code {
		case absMTSlot:
			g.cur = ev.Value
			return 0, false // текущий слот для следующих координат
		case absMTTrackingID:
			// -1 — палец оторван; иначе назначен новый идентификатор.
			s := g.slot(g.currentSlot())
			if ev.Value < 0 {
				s.active = false
			} else {
				s.active = true
			}
		case absMTX:
			g.slot(g.currentSlot()).x = ev.Value
		case absMTY:
			g.slot(g.currentSlot()).y = ev.Value
		}
		return 0, false
	case evKey:
		if ev.Code == btnTouch && ev.Value == 0 {
			// Все пальцы оторваны: жест закончился.
			g.end()
		}
		return 0, false
	case evSyn:
		if ev.Code != synReport {
			return 0, false
		}
		return g.sync()
	}
	return 0, false
}

// currentSlot — активный слот мультитача (ABS_MT_SLOT).
func (g *Gesture) currentSlot() int32 { return g.cur }

// slot возвращает состояние слота (создаёт при необходимости).
func (g *Gesture) slot(id int32) *slot {
	s, ok := g.slots[id]
	if !ok {
		s = &slot{}
		g.slots[id] = s
	}
	return s
}

// activeCount считает пальцы с координатами.
func (g *Gesture) activeCount() int {
	n := 0
	for _, s := range g.slots {
		if s.active {
			n++
		}
	}
	return n
}

// avgY — средняя вертикальная координата двух активных пальцев.
func (g *Gesture) avgY() float64 {
	var sum float64
	var n int
	for _, s := range g.slots {
		if s.active {
			sum += float64(s.y)
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return sum / float64(n)
}

// sync вызывается на SYN_REPORT: пересчитывает состояние жеста.
func (g *Gesture) sync() (int, bool) {
	n := g.activeCount()
	if n != 2 {
		g.end()
		return 0, false
	}
	y := g.avgY()
	if !g.gesture {
		// Начало жеста: запоминаем точку, движения ещё нет.
		g.gesture = true
		g.lastY = y
		g.acc = 0
		return 0, false
	}
	dy := g.lastY - y // палец вверх (y уменьшается) => положительное dy
	g.lastY = y
	if math.Abs(dy) < 1 {
		return 0, false
	}
	g.acc += dy
	// Мёртвая зона: пока палец не сдвинулся на threshold, не скроллим.
	if g.acc > 0 && g.acc < float64(g.threshold) {
		return 0, false
	}
	if g.acc < 0 && g.acc > -float64(g.threshold) {
		return 0, false
	}
	lines := int(g.acc / float64(g.lineHeight))
	if lines == 0 {
		return 0, false
	}
	g.acc -= float64(lines * g.lineHeight)
	return lines, true
}

// end сбрасывает жест (палец оторван, пальцев не два и т.п.).
func (g *Gesture) end() {
	g.gesture = false
	g.lastY = 0
	g.acc = 0
}

// EOF: "gesture.go"
