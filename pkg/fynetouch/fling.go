// File: "fling.go"

package fynetouch

/*
Инерция прокрутки («fling») — SPEC-TOUCH T3.

Общая арифметика для всех, кто листает содержимое пальцем: Pane/Layer
(pkg/fynetouch) и терминал (pkg/fyneterm). Здесь только ЧИСТЫЕ функции и
оценка скорости — никакого Fyne и никаких горутин: анимацию запускает
вызывающий (fyne.NewAnimation), поэтому цену кадра контролирует он.

Зачем EMA, а не «последний кадр»: события движения приходят неравномерно
и с шумом; средневзвешенная скорость по последним ~80 мс даёт стабильный
бросок без дёрганья (так делают Android ListView/RecyclerView при
аппроксимации velocity tracker).
*/

import (
	"math"
	"time"
)

// Параметры инерции (единицы Fyne, время — миллисекунды).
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

	// flingAlpha - вес нового замера в экспоненциальном среднем.
	flingAlpha = 0.4
)

// Velocity — оценка скорости пальца (px/мс) по последним событиям.
//
// Нулевое значение готово к использованию: первый замер только запоминает
// точку. Знак — направление движения ПАЛЬЦА (вниз/вправо — положительный),
// как у fyne.Delta; вызывающий сам переводит его в смещение прокрутки.
type Velocity struct {
	vx, vy float64
	has    bool

	lastX, lastY float64
	last         time.Time
	accX, accY   float64
	accT         float64 // мс в окне
}

// Add учитывает смещение пальца (dx, dy) с меткой времени now.
func (v *Velocity) Add(dx, dy float32, now time.Time) {
	if v == nil || !isFinite(dx) || !isFinite(dy) {
		return
	}
	if !v.has || v.last.IsZero() {
		v.has, v.last = true, now
		v.lastX, v.lastY = float64(dx), float64(dy)
		return
	}
	dt := now.Sub(v.last)
	v.last = now
	// Окно: движения старше FlingWindow сбрасывают накопление (палец
	// остановился перед отрывом — броска быть не должно).
	if dt > FlingWindow {
		v.vx, v.vy = 0, 0
		v.accX, v.accY, v.accT = 0, 0, 0
		v.has = true
		return
	}
	if dt <= 0 {
		return
	}
	ms := float64(dt/time.Microsecond) / 1000.0
	// Мгновенная скорость этого события и экспоненциальное среднее.
	ix, iy := float64(dx)/ms, float64(dy)/ms
	if v.accT == 0 {
		v.vx, v.vy = ix, iy
	} else {
		v.vx = flingAlpha*ix + (1-flingAlpha)*v.vx
		v.vy = flingAlpha*iy + (1-flingAlpha)*v.vy
	}
	v.accX += float64(dx)
	v.accY += float64(dy)
	v.accT += ms
	if v.accT > float64(FlingWindow/time.Millisecond)*2 {
		v.accX, v.accY, v.accT = 0, 0, 0
	}
}

// Vector возвращает текущую оценку скорости (px/мс). Нет данных или
// движение ниже порога — нули (броска не будет).
func (v *Velocity) Vector() (vx, vy float64) {
	if v == nil || !v.has {
		return 0, 0
	}
	if math.Abs(v.vx) < FlingMinVelocity {
		v.vx = 0
	}
	if math.Abs(v.vy) < FlingMinVelocity {
		v.vy = 0
	}
	return v.vx, v.vy
}

// Reset сбрасывает оценку (новый жест, отмена инерции).
func (v *Velocity) Reset() {
	if v == nil {
		return
	}
	*v = Velocity{}
}

// FlingOffset возвращает НАКОПЛЕННОЕ смещение за elapsed при начальной
// скорости v (px/мс): s(t) = v*tau*(1-exp(-t/tau)).
//
// Функция чистая: одинаковые аргументы дают одинаковый результат, поэтому
// её легко проверить тестом и посчитать в кадре без состояния.
func FlingOffset(v float64, elapsed time.Duration) float64 {
	if v == 0 || elapsed <= 0 {
		return 0
	}
	t := float64(elapsed / time.Microsecond / 1000) // мс
	return v * FlingTau * (1 - math.Exp(-t/FlingTau))
}

// FlingDuration возвращает длительность инерции для скорости v: до
// FlingMaxTime, пока скорость не упадёт ниже порога.
func FlingDuration(vx, vy float64) time.Duration {
	v := math.Hypot(vx, vy)
	if v < FlingMinVelocity {
		return 0
	}
	// Время, за которое экспонента гасит скорость до порога:
	// v*exp(-t/tau) = FlingMinVelocity.
	t := FlingTau * math.Log(v/FlingMinVelocity)
	if t > FlingMaxTime {
		t = FlingMaxTime
	}
	if t <= 0 {
		return 0
	}
	return time.Duration(t) * time.Millisecond
}

// FlingLimit ограничивает «доброс» инерции по оси: не больше
// FlingMaxScreens экранов и не больше доступного хода прокрутки
// (offset - текущее смещение, max - максимальное).
func FlingLimit(v, offset, max float32) float64 {
	if !isFinite(v) || !isFinite(offset) || !isFinite(max) {
		return 0
	}
	limit := float64(max) * FlingMaxScreens
	// В сторону края доступно меньше: ограничиваем остатком хода.
	room := 0.0
	if v > 0 {
		room = float64(offset)
	} else if v < 0 {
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

// EOF: "fling.go"
