// File: "focus_pointer_test.go"

package fyneterm

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// newPointerCanvas ставит терминал в тестовое окно и возвращает канвас:
// фокус клавиатуры ставится через Canvas.Focus, поэтому без окна
// проверять его бессмысленно.
func newPointerCanvas(t *testing.T, w *Terminal) fyne.Canvas {
	t.Helper()
	win := test.NewWindow(w)
	t.Cleanup(win.Close)
	win.Resize(fyne.NewSize(400, 240))
	return win.Canvas()
}

// pressPrimary - нажатие ЛКМ в точку внутри виджета (не в полосу
// прокрутки, чтобы жест пошёл обычным путём).
func pressPrimary(w *Terminal) {
	w.MouseDown(&desktop.MouseEvent{
		Button:   desktop.MouseButtonPrimary,
		Position: fyne.NewPos(10, 10),
	})
}

// Test_Terminal_FocusOnPointer_Press - SPEC U4, план 0005: при
// Config.FocusOnPointer нажатие ЛКМ делает плитку активной (фокус
// клавиатуры сразу), а при выключенном - фокус ставит только клик.
func Test_Terminal_FocusOnPointer_Press(t *testing.T) {
	on := touchConfig()
	on.FocusOnPointer = true
	w, _ := newTestTerminal(t, 20, 5, on)
	c := newPointerCanvas(t, w)
	require.True(t, c.Focused() != fyne.Focusable(w),
		"до нажатия фокуса у плитки нет")

	pressPrimary(w)
	require.True(t, c.Focused() == fyne.Focusable(w),
		"нажатие ЛКМ ставит фокус плитке")

	off := touchConfig()
	off.FocusOnPointer = false
	w2, _ := newTestTerminal(t, 20, 5, off)
	c2 := newPointerCanvas(t, w2)
	pressPrimary(w2)
	require.True(t, c2.Focused() != fyne.Focusable(w2),
		"без опции нажатие фокус не ставит")

	// Клик (Tapped) ставит фокус в обоих режимах - прежнее поведение.
	w2.Tapped(&fyne.PointEvent{Position: fyne.NewPos(10, 10)})
	require.True(t, c2.Focused() == fyne.Focusable(w2),
		"клик ставит фокус и без опции")
}

// Test_Terminal_FocusOnPointer_DragKeepsFocus - нажатие с последующей
// протяжкой (выделение текста) при включённой опции активирует плитку,
// при выключенной - нет: это и было исходное замечание Автора.
func Test_Terminal_FocusOnPointer_DragKeepsFocus(t *testing.T) {
	on := touchConfig()
	on.FocusOnPointer = true
	on.TouchScroll = false // протяжка - выделение, а не прокрутка
	w, _ := newTestTerminal(t, 20, 5, on)
	c := newPointerCanvas(t, w)

	pressPrimary(w)
	w.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{
		Position: fyne.NewPos(80, 10)}})
	w.MouseUp(&desktop.MouseEvent{Button: desktop.MouseButtonPrimary,
		Position: fyne.NewPos(80, 10)})
	require.True(t, c.Focused() == fyne.Focusable(w),
		"выделение протяжкой активирует плитку")

	off := touchConfig()
	off.FocusOnPointer = false
	off.TouchScroll = false
	w2, _ := newTestTerminal(t, 20, 5, off)
	c2 := newPointerCanvas(t, w2)

	pressPrimary(w2)
	w2.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{
		Position: fyne.NewPos(80, 10)}})
	w2.MouseUp(&desktop.MouseEvent{Button: desktop.MouseButtonPrimary,
		Position: fyne.NewPos(80, 10)})
	require.True(t, c2.Focused() != fyne.Focusable(w2),
		"без опции выделение протяжкой фокус не ставит")
}

// Test_Terminal_FocusOnPointer_Wheel - SPEC U4: колесо над неактивной
// плиткой делает её активной (опция включена) и по-прежнему листает ЕЁ
// историю; при выключенной опции история листается без смены фокуса.
func Test_Terminal_FocusOnPointer_Wheel(t *testing.T) {
	on := touchConfig()
	on.FocusOnPointer = true
	w, sess := newTestTerminal(t, 20, 5, on)
	c := newPointerCanvas(t, w)
	feedHistory(t, w, sess, 50)

	w.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, float32(WheelNotch))})
	require.True(t, c.Focused() == fyne.Focusable(w),
		"колесо активирует плитку")
	require.Equal(t, WheelScrollLines, w.ScrollOffset(),
		"история прокручена у этой же плитки")

	off := touchConfig()
	off.FocusOnPointer = false
	w2, sess2 := newTestTerminal(t, 20, 5, off)
	c2 := newPointerCanvas(t, w2)
	feedHistory(t, w2, sess2, 50)

	w2.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, float32(WheelNotch))})
	require.True(t, c2.Focused() != fyne.Focusable(w2),
		"без опции колесо фокус не ставит")
	require.Equal(t, WheelScrollLines, w2.ScrollOffset(),
		"история всё равно прокручена")
}

// Test_Terminal_FocusOnPointer_CtrlWheelNoFocus - Ctrl+колесо - масштаб
// всего интерфейса, а не действие над плиткой: фокус не меняется ни при
// включённой, ни при выключенной опции.
func Test_Terminal_FocusOnPointer_CtrlWheelNoFocus(t *testing.T) {
	for _, on := range []bool{true, false} {
		cfg := touchConfig()
		cfg.FocusOnPointer = on
		w, _ := newTestTerminal(t, 20, 5, cfg)
		c := newPointerCanvas(t, w)
		w.mods.Ctrl = true

		w.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, float32(WheelNotch))})
		require.True(t, c.Focused() != fyne.Focusable(w),
			"Ctrl+колесо не ставит фокус (опция %v)", on)
	}
}

// Test_Terminal_FocusOnPointer_MouseReporting - при включённом программой
// отчёте мыши событие всё равно уходит программе, а плитка (при опции)
// активируется: нажатие и колесо не подменяют жест.
func Test_Terminal_FocusOnPointer_MouseReporting(t *testing.T) {
	cfg := touchConfig()
	cfg.FocusOnPointer = true
	w, sess := newTestTerminal(t, 20, 5, cfg)
	_, err := w.Terminal().Write([]byte("\x1b[?1000h\x1b[?1006h"))
	require.NoError(t, err)
	w.Terminal().Flush()
	sess.reset()
	c := newPointerCanvas(t, w)

	pressPrimary(w)
	w.MouseUp(&desktop.MouseEvent{Button: desktop.MouseButtonPrimary,
		Position: fyne.NewPos(10, 10)})
	require.Contains(t, string(sess.Written()), "[<",
		"нажатие ушло программе")
	require.True(t, c.Focused() == fyne.Focusable(w),
		"и плитка стала активной")

	sess.reset()
	w.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, float32(WheelNotch))})
	require.Contains(t, string(sess.Written()), "[<64",
		"колесо ушло программе")
	require.True(t, c.Focused() == fyne.Focusable(w),
		"фокус остался у плитки")
}

// Test_Tiles_FocusOnPointerSelectsPane - в контейнере плиток нажатие и
// колесо над неактивной плиткой делают активной её (опция включена), а с
// выключенной опцией активной остаётся прежняя; клик работает всегда.
func Test_Tiles_FocusOnPointerSelectsPane(t *testing.T) {
	tiles := newTestTiles(t)
	first := newPointerPane(t, true)
	second := newPointerPane(t, true)
	require.NoError(t, tiles.Attach(first, "pane-1"))
	require.NoError(t, tiles.Attach(second, "pane-2"))

	win := test.NewWindow(tiles.Container())
	t.Cleanup(win.Close)
	win.Resize(fyne.NewSize(400, 240))

	require.NoError(t, tiles.Select("pane-1"))
	require.Equal(t, PaneID("pane-1"), tiles.ActiveID())

	second.MouseDown(&desktop.MouseEvent{Button: desktop.MouseButtonPrimary,
		Position: fyne.NewPos(10, 10)})
	second.MouseUp(&desktop.MouseEvent{Button: desktop.MouseButtonPrimary,
		Position: fyne.NewPos(10, 10)})
	require.Equal(t, PaneID("pane-2"), tiles.ActiveID(),
		"нажатие активирует плитку")
	require.True(t, win.Canvas().Focused() == fyne.Focusable(second))

	second.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, float32(WheelNotch))})
	require.NoError(t, tiles.Select("pane-1"))
	first.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, float32(WheelNotch))})
	require.Equal(t, PaneID("pane-1"), tiles.ActiveID(),
		"колесо активирует плитку под курсором")

	// Опция выключена: нажатие и колесо активную плитку не меняют.
	quiet := newTestTiles(t)
	q1 := newPointerPane(t, false)
	q2 := newPointerPane(t, false)
	require.NoError(t, quiet.Attach(q1, "pane-1"))
	require.NoError(t, quiet.Attach(q2, "pane-2"))
	qwin := test.NewWindow(quiet.Container())
	t.Cleanup(qwin.Close)
	qwin.Resize(fyne.NewSize(400, 240))
	require.NoError(t, quiet.Select("pane-1"))

	q2.MouseDown(&desktop.MouseEvent{Button: desktop.MouseButtonPrimary,
		Position: fyne.NewPos(10, 10)})
	q2.MouseUp(&desktop.MouseEvent{Button: desktop.MouseButtonPrimary,
		Position: fyne.NewPos(10, 10)})
	q2.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, float32(WheelNotch))})
	require.Equal(t, PaneID("pane-1"), quiet.ActiveID(),
		"без опции активной остаётся прежняя плитка")

	// Клик (Tapped) активирует плитку и здесь.
	q2.Tapped(&fyne.PointEvent{Position: fyne.NewPos(10, 10)})
	require.Equal(t, PaneID("pane-2"), quiet.ActiveID(),
		"клик активирует плитку всегда")
}

// newPointerPane создаёт терминал-плитку с заданной политикой фокуса.
func newPointerPane(t *testing.T, focusOnPointer bool) *Terminal {
	t.Helper()
	term, err := vt.New(20, 10)
	require.NoError(t, err)
	w, err := NewTerminal(Config{Terminal: term, Scrollback: 100,
		FocusOnPointer: focusOnPointer})
	require.NoError(t, err)
	return w
}
