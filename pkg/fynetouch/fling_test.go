// File: "fling_test.go"

package fynetouch

import (
	"math"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_FlingOffset_Decay - смещение инерции растёт и насыщается: в начале
// почти линейно (v*t), к FlingMaxTime выходит на полку v*tau.
func Test_FlingOffset_Decay(t *testing.T) {
	const v = 1.0 // px/мс
	require.Equal(t, 0.0, FlingOffset(v, 0))
	require.Equal(t, 0.0, FlingOffset(0, 100*time.Millisecond))

	prev := 0.0
	for _, ms := range []int{10, 50, 100, 200, 400, 600} {
		got := FlingOffset(v, time.Duration(ms)*time.Millisecond)
		require.True(t, got > prev, "монотонно: %d мс %v > %v", ms, got, prev)
		prev = got
	}
	// Полка: v*tau = 250 px; за FlingMaxTime (600 мс) добирается ~91%
	// асимптоты (1-e^-2.4), это и есть «доброс» инерции.
	require.True(t, prev > 220 && prev < 250, "насыщение ~250 px: %v", prev)
	// Знак сохраняется.
	require.True(t, FlingOffset(-v, 100*time.Millisecond) < 0)
}

// Test_FlingDuration - длительность растёт со скоростью и ограничена
// FlingMaxTime; ниже порога инерции нет.
func Test_FlingDuration(t *testing.T) {
	require.Equal(t, time.Duration(0), FlingDuration(0, 0))
	require.Equal(t, time.Duration(0), FlingDuration(0.1, 0))

	slow := FlingDuration(0.5, 0)
	fast := FlingDuration(5, 0)
	require.True(t, slow > 0 && fast > slow, "быстрее - дольше: %v %v", slow, fast)
	require.True(t, fast <= time.Duration(FlingMaxTime)*time.Millisecond,
		"не дольше FlingMaxTime: %v", fast)
}

// Test_Velocity_EMA - оценка скорости по событиям движения: скорость
// считается по dx/dt, шум сглаживается, «замирание» перед отрывом гасит
// бросок, Reset обнуляет.
func Test_Velocity_EMA(t *testing.T) {
	var v Velocity
	now := time.Now()
	v.Add(0, 10, now)
	v.Add(0, 10, now.Add(10*time.Millisecond))
	vx, vy := v.Vector()
	require.Equal(t, 0.0, vx)
	require.True(t, math.Abs(vy-1.0) < 0.01, "1 px/мс: %v", vy)

	// Пауза больше окна: бросок не должен «накопиться».
	v.Add(0, 10, now.Add(500*time.Millisecond))
	_, vy = v.Vector()
	require.Equal(t, 0.0, vy, "пауза гасит скорость")

	// Медленное движение ниже порога - инерции нет.
	var slowV Velocity
	t0 := time.Now()
	slowV.Add(0, 1, t0)
	slowV.Add(0, 1, t0.Add(50*time.Millisecond))
	_, vy = slowV.Vector()
	require.Equal(t, 0.0, vy, "медленное движение - без броска")

	v.Reset()
	_, vy = v.Vector()
	require.Equal(t, 0.0, vy)
}

// Test_Pane_FlingAfterDrag - после отрыва пальца содержимое продолжает
// двигаться (инерция) и останавливается на краю. Test-драйвер Fyne
// выполняет анимацию сразу (Tick(1.0)), поэтому «доброс» применяется
// детерминированно.
func Test_Pane_FlingAfterDrag(t *testing.T) {
	pane := NewVScroll(tallContent(60))
	c := paneCanvas(t, pane, fyne.NewSize(200, 200))
	scroll := pane.Scroll()
	require.Equal(t, float32(0), scroll.Offset.Y)

	// Жест «вверх» (к концу содержимого) с заметной скоростью:
	// 20 px за 10 мс = 2 px/мс.
	pane.drag.drag(0, -20) // первый замер - только точка отсчёта
	time.Sleep(10 * time.Millisecond)
	pane.drag.drag(0, -20)
	afterDrag := scroll.Offset.Y
	require.True(t, afterDrag > 0)

	pane.DragEnd()
	require.True(t, scroll.Offset.Y > afterDrag,
		"инерция продолжила прокрутку: %v -> %v", afterDrag, scroll.Offset.Y)

	// Край: бросок не выводит за пределы содержимого.
	pane.drag.drag(0, -20)
	time.Sleep(10 * time.Millisecond)
	pane.drag.drag(0, -20)
	pane.DragEnd()
	max := scroll.Content.MinSize().Height - scroll.Size().Height
	require.True(t, scroll.Offset.Y <= max, "не за краем: %v <= %v",
		scroll.Offset.Y, max)

	_ = c
}

// Test_Pane_TouchStopsFling - новое касание останавливает инерцию: палец
// «ловит» содержимое (SPEC-TOUCH T3.5).
func Test_Pane_TouchStopsFling(t *testing.T) {
	pane := NewVScroll(tallContent(60))
	paneCanvas(t, pane, fyne.NewSize(200, 200))
	scroll := pane.Scroll()

	pane.drag.drag(0, -20)
	time.Sleep(10 * time.Millisecond)
	pane.drag.drag(0, -20)
	pane.DragEnd()
	moved := scroll.Offset.Y
	require.True(t, moved > 0)

	// Новый жест: инерция снята, смещение не продолжает расти само.
	pane.drag.drag(0, 0)
	stopped := scroll.Offset.Y
	time.Sleep(20 * time.Millisecond)
	require.Equal(t, stopped, scroll.Offset.Y, "инерция остановлена касанием")
	pane.DragEnd()
}

// Test_Grip_ShortContentNoFling - если содержимое короче окна, инерции нет
// (нет куда двигаться).
func Test_Grip_ShortContentNoFling(t *testing.T) {
	pane := NewVScroll(widget.NewLabel("short"))
	paneCanvas(t, pane, fyne.NewSize(200, 200))
	pane.drag.drag(0, -20)
	time.Sleep(10 * time.Millisecond)
	pane.drag.drag(0, -20)
	pane.DragEnd()
	require.Equal(t, float32(0), pane.Scroll().Offset.Y)

	// contentMax для nil/пустого содержимого не паникует.
	require.Equal(t, float32(0), func() float32 {
		x, _ := contentMax(container.NewVScroll(nil))
		return x
	}())
}

// EOF: "fling_test.go"
