// File: "scrollbar_test.go"

package fyneterm

import (
	"image"
	"image/color"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_ParseScrollbarMode - режимы полосы прокрутки из конфигурации
// (SPEC W12): off/auto/always, мусор отвергается.
func Test_ParseScrollbarMode(t *testing.T) {
	for in, want := range map[string]ScrollbarMode{
		"":       ScrollbarOff,
		"off":    ScrollbarOff,
		"auto":   ScrollbarAuto,
		"always": ScrollbarAlways,
		"ON":     ScrollbarAuto,
	} {
		got, err := ParseScrollbarMode(in)
		require.NoError(t, err, "режим %q", in)
		require.Equal(t, want, got, "режим %q", in)
	}
	_, err := ParseScrollbarMode("sometimes")
	require.ErrorIs(t, err, ErrBadConfig)
	require.Equal(t, "auto", ScrollbarAuto.String())
	require.Equal(t, "off", ScrollbarOff.String())
}

// Test_ScrollbarThumb - геометрия бегунка: на «живом» экране он внизу, в
// начале истории - вверху, высота пропорциональна видимой части.
func Test_ScrollbarThumb(t *testing.T) {
	const height = 400.0
	// 25 видимых строк, 100 всего (75 строк истории).
	y, h := scrollbarThumb(height, 25, 100, 0)
	require.Equal(t, float32(height-h), y, "без прокрутки бегунок внизу")
	require.True(t, h > 99 && h < 101, "высота ~1/4 области: %v", h)

	y, h = scrollbarThumb(height, 25, 100, 75)
	require.True(t, y < 1, "в начале истории бегунок вверху: %v", y)

	// Минимальная высота бегунка: при огромной истории он не исчезает.
	_, h = scrollbarThumb(height, 25, 100000, 0)
	require.Equal(t, float32(ScrollbarMinThumb), h)

	// Истории нет - бегунок во всю высоту.
	_, h = scrollbarThumb(height, 25, 25, 0)
	require.Equal(t, float32(height), h)
}

// Test_ScrollbarOffset - обратное преобразование: перетаскивание вверх
// даёт начало истории, вниз - «живой» экран.
func Test_ScrollbarOffset(t *testing.T) {
	const height = 400.0
	_, th := scrollbarThumb(height, 25, 100, 0)
	require.Equal(t, 0, scrollbarOffset(height-th, height, 25, 100),
		"низ - живой экран")
	require.Equal(t, 75, scrollbarOffset(0, height, 25, 100),
		"верх - начало истории")
	mid := scrollbarOffset((height-th)/2, height, 25, 100)
	require.True(t, mid > 0 && mid < 75, "середина: %d", mid)
	require.Equal(t, 0, scrollbarOffset(0, height, 25, 25),
		"истории нет - смещения нет")
}

// newScrollbarTerminal создаёт виджет с историей и заданным режимом полосы.
func newScrollbarTerminal(t *testing.T, mode ScrollbarMode) (*Terminal, *recSession) {
	t.Helper()
	cfg := DefaultConfig()
	cfg.Scrollbar = mode
	cfg.ScrollbarHideDelay = 50 * time.Millisecond
	w, sess := newTestTerminal(t, 20, 5, cfg)
	sess.Feed([]byte("\x1b[2J"))
	for i := 0; i < 60; i++ {
		sess.Feed([]byte("line\r\n"))
	}
	waitOutput(t, w, "line")
	return w, sess
}

// Test_Terminal_ScrollbarModes - видимость полосы: off - никогда,
// always - всегда при истории, auto - при прокрутке и гаснет (SPEC W12).
func Test_Terminal_ScrollbarModes(t *testing.T) {
	off, _ := newScrollbarTerminal(t, ScrollbarOff)
	require.False(t, off.scrollbarVisible(), "off - полосы нет")

	always, _ := newScrollbarTerminal(t, ScrollbarAlways)
	require.True(t, always.scrollbarVisible(), "always - полоса есть")

	auto, _ := newScrollbarTerminal(t, ScrollbarAuto)
	require.False(t, auto.scrollbarVisible(), "auto без прокрутки - скрыта")
	auto.ScrollBy(5)
	require.True(t, auto.scrollbarVisible(), "прокрутили - полоса видна")
	// В покое полоса гаснет, даже если история осталась прокрученной:
	// «пропадающая» (баг 0040).
	waitScrollbarHidden(t, auto, "после прокрутки")
	require.True(t, auto.ScrollOffset() > 0, "история остаётся прокрученной")

	// Наведение на правый край показывает полосу, уход - гасит.
	hoverScrollbar(t, auto, true)
	require.True(t, auto.scrollbarVisible(), "наведение показывает полосу")
	waitScrollbarHidden(t, auto, "после наведения")
}

// waitScrollbarHidden ждёт, пока полоса погаснет (режим auto).
func waitScrollbarHidden(t *testing.T, w *Terminal, stage string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for w.scrollbarVisible() && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	require.False(t, w.scrollbarVisible(), "полоса должна погаснуть: %s", stage)
}

// hoverScrollbar имитирует наведение мыши на правый край терминала.
func hoverScrollbar(t *testing.T, w *Terminal, inside bool) {
	t.Helper()
	x := float32(10)
	if inside {
		x = float32(float64(w.cols)*w.cellW) - 2
	}
	w.MouseMoved(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(x, 10)},
	})
}

// Test_Terminal_ScrollbarDrag - перетаскивание бегунка мышью прокручивает
// историю (нужно для мышей без колеса, SPEC W12).
func Test_Terminal_ScrollbarDrag(t *testing.T) {
	w, _ := newScrollbarTerminal(t, ScrollbarAlways)
	require.True(t, w.scrollbarVisible())
	require.True(t, w.Terminal().ScrollbackLen() > 0, "история есть")

	// Правый край виджета - полоса прокрутки.
	width := float32(float64(w.cols) * w.cellW)
	x := width - 2
	require.True(t, w.scrollbarHit(fyne.NewPos(x, 10)),
		"точка у правого края - в полосе")
	require.False(t, w.scrollbarHit(fyne.NewPos(10, 10)),
		"середина - не полоса")

	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(x, 10)},
		Button:     desktop.MouseButtonPrimary,
	})
	require.True(t, w.barDrag, "началось перетаскивание бегунка")
	require.True(t, w.ScrollOffset() > 0, "история прокручена вверх")

	// Тянем вниз - к «живому» экрану.
	w.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{
		Position: fyne.NewPos(x, float32(float64(w.rows)*w.cellH))}})
	require.Equal(t, 0, w.ScrollOffset(), "внизу - живой экран")

	w.MouseUp(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(x, 10)},
		Button:     desktop.MouseButtonPrimary,
	})
	require.False(t, w.barDrag, "перетаскивание завершено")

	// Нажатие в полосе не уходит программе (событий мыши нет).
	sess := w.Session().(*recSession)
	sess.mu.Lock()
	written := len(sess.writ)
	sess.mu.Unlock()
	require.Equal(t, 0, written, "событие не ушло программе")
}

// Test_Terminal_ScrollbarFrame - полоса рисуется в кадре у правого края.
func Test_Terminal_ScrollbarFrame(t *testing.T) {
	w, _ := newScrollbarTerminal(t, ScrollbarAlways)
	img := w.drawFrame(200, 100).(*image.RGBA)

	// Правые 8 px - полоса: там есть пиксели, отличные от фона.
	bg := w.cfg.Theme.BackgroundColor()
	found := false
	for x := 193; x < 200; x++ {
		for y := 0; y < 100; y++ {
			if c := img.RGBAAt(x, y); c != bg && c.A > 0 {
				found = true
			}
		}
	}
	require.True(t, found, "полоса прокрутки должна быть видна в кадре")

	// В режиме off её нет.
	off, _ := newScrollbarTerminal(t, ScrollbarOff)
	imgOff := off.drawFrame(200, 100).(*image.RGBA)
	for x := 193; x < 200; x++ {
		for y := 0; y < 100; y++ {
			c := imgOff.RGBAAt(x, y)
			require.True(t, c == bg || c == color.RGBA{},
				"off: в правом крае фон, а не полоса (%v)", c)
		}
	}
}

// Test_Terminal_ScrollbarZoneCenteredGrid - регресс баг 0111: сетка
// знаков ЦЕНТРИРУЕТСЯ (SPEC W11b/U-13), а полоса прокрутки рисуется у края
// ВИДЖЕТА. Зона попадания должна считаться от ширины виджета, иначе мышь
// по видимой полосе не работает (работало только колесо).
func Test_Terminal_ScrollbarZoneCenteredGrid(t *testing.T) {
	w, _ := newScrollbarTerminal(t, ScrollbarAlways)
	// Виджет шире сетки: появляется горизонтальное поле-центрирование.
	gridW := float32(float64(w.cols) * w.cellW)
	w.Resize(fyne.NewSize(gridW+200, float32(float64(w.rows)*w.cellH)))
	require.True(t, w.scrollbarVisible())

	// ВИДИМАЯ полоса — у правого края виджета.
	right := float32(w.Size().Width) - 2
	require.True(t, w.scrollbarHit(fyne.NewPos(right, 10)),
		"правый край виджета - в полосе")
	// Правый край СЕТКИ (середина виджета) полосой не является.
	require.False(t, w.scrollbarHit(fyne.NewPos(gridW-2, 10)),
		"край сетки - не полоса при центрировании")

	// Клик по видимой полосе начинает перетаскивание.
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(right, 10)},
		Button:     desktop.MouseButtonPrimary,
	})
	require.True(t, w.barDrag, "мышь по полосе работает")
	w.MouseUp(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(right, 10)},
	})
}

// Test_Terminal_ScrollLineActions - Shift+Up/Down листают историю ПО ОДНОЙ
// строке, Shift+PgUp/PgDn - страницей (SPEC W11c, стандарт эмуляторов).
func Test_Terminal_ScrollLineActions(t *testing.T) {
	w, _ := newScrollbarTerminal(t, ScrollbarAlways)
	reg := w.Actions()
	require.NotNil(t, reg)
	require.True(t, w.Terminal().ScrollbackLen() > 2, "история есть")

	// Одна строка вверх.
	require.True(t, reg.Invoke(ActionScrollLineUp), "действие доступно")
	require.Equal(t, 1, w.ScrollOffset(), "ровно одна строка вверх")
	require.True(t, reg.Invoke(ActionScrollLineUp), "действие доступно")
	require.Equal(t, 2, w.ScrollOffset())
	// Одна строка вниз.
	require.True(t, reg.Invoke(ActionScrollLineDown))
	require.Equal(t, 1, w.ScrollOffset())

	// Страница: больше, чем строка.
	before := w.ScrollOffset()
	require.True(t, reg.Invoke(ActionScrollUp))
	page := w.ScrollOffset() - before
	require.True(t, page > 1, "страница больше строки: %d", page)
}

// Test_Keybindings_ScrollLineDefaults - умолчания Shift+Up/Down для
// построчной прокрутки (SPEC W11c); настраиваются как остальные.
func Test_Keybindings_ScrollLineDefaults(t *testing.T) {
	kb := DefaultKeybindings()
	require.Len(t, kb.ScrollLineUp, 1)
	require.Len(t, kb.ScrollLineDown, 1)
	require.Equal(t, fyne.KeyUp, kb.ScrollLineUp[0].Key)
	require.Equal(t, fyne.KeyDown, kb.ScrollLineDown[0].Key)
	require.True(t, kb.ScrollLineUp[0].Mods.Shift)
	require.True(t, kb.ScrollLineDown[0].Mods.Shift)
}

// EOF: "scrollbar_test.go"
