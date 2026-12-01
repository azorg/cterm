// File: "mouse_drag_test.go"

package fyneterm

/*
Протяжка при отчёте мыши (SPEC I7) и drag→wheel (SPEC I14, план 0063).

До этой правки `Dragged` не отправлял ДВИЖЕНИЕ программе вообще: pi/vim/mc
получали press и release, то есть для них протяжка была кликом, а не
прокруткой/выделением. Тесты фиксируют:

  - движение с битом 32 в режимах 1002/1003 (и его отсутствие в 1000);
  - прореживание «не чаще одного события на клетку»;
  - Shift по-прежнему перекрывает отчёт (локальное выделение, баг 0146);
  - горизонтальная протяжка — motion, вертикальная при DragToWheel —
    колесо 64/65 (как Termux), с накоплением и переносом остатка;
  - колесо в alternate screen без отчёта мыши — стрелки ↑/↓ (alternate
    scroll, как VTE), не больше 3 шагов за событие.
*/

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"github.com/azorg/cterm/pkg/testify/require"
)

// enableMouseMode включает отчёт мыши в заданном режиме (SGR 1006).
func enableMouseMode(t *testing.T, w *Terminal, mode string) {
	t.Helper()
	_, err := w.Terminal().Write([]byte("\x1b[?" + mode + "h\x1b[?1006h"))
	require.NoError(t, err)
	w.Terminal().Flush()
}

// dragMouse ведёт палец/мышь из клетки (c1,r1) в (c2,r2) по клетке за шаг.
func dragMouse(w *Terminal, c1, r1, c2, r2 int) {
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: cellPos(w, c1, r1)},
		Button:     desktop.MouseButtonPrimary,
	})
	step := 1
	if c2 < c1 {
		step = -1
	}
	for c := c1 + step; c != c2+step; c += step {
		w.Dragged(&fyne.DragEvent{
			PointEvent: fyne.PointEvent{Position: cellPos(w, c, r2)},
			Dragged:    fyne.NewDelta(float32(w.cellW), float32(r2-r1)*float32(w.cellH)),
		})
	}
	w.MouseUp(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: cellPos(w, c2, r2)},
		Button:     desktop.MouseButtonPrimary,
	})
	w.DragEnd()
}

// Test_Terminal_DragMotion_1002 - регресс бага 0194: в режиме 1002
// движение при нажатой кнопке уходит программе с битом 32 (SPEC I7).
func Test_Terminal_DragMotion_1002(t *testing.T) {
	cfg := selectionConfig()
	w, sess := newTestTerminal(t, 20, 5, cfg)
	enableMouseMode(t, w, "1002")
	sess.reset()

	dragMouse(w, 1, 1, 3, 1)
	written := string(sess.Written())
	require.True(t, strings.Contains(written, "[<32;"), "motion с битом 32: %q", written)
	require.True(t, strings.Contains(written, "[<0;"), "press тоже ушёл: %q", written)
}

// Test_Terminal_DragMotion_1003 - режим 1003: движение тоже с битом 32.
func Test_Terminal_DragMotion_1003(t *testing.T) {
	cfg := selectionConfig()
	w, sess := newTestTerminal(t, 20, 5, cfg)
	enableMouseMode(t, w, "1003")
	sess.reset()

	dragMouse(w, 1, 1, 4, 1)
	require.Contains(t, string(sess.Written()), "[<32;")
}

// Test_Terminal_DragMotion_Mode1000 - в режиме 1000 (только нажатия)
// движения НЕ отправляются: программа их не просила.
func Test_Terminal_DragMotion_Mode1000(t *testing.T) {
	cfg := selectionConfig()
	w, sess := newTestTerminal(t, 20, 5, cfg)
	enableMouseMode(t, w, "1000")
	sess.reset()

	dragMouse(w, 1, 1, 4, 1)
	require.False(t, strings.Contains(string(sess.Written()), "[<32;"),
		"в 1000 движения нет: %q", sess.Written())
}

// Test_Terminal_DragMotion_Throttle - прореживание: несколько Dragged в
// одну клетку дают одно событие (иначе pi перерисовывается на каждый
// пиксель — лавина в PTY).
func Test_Terminal_DragMotion_Throttle(t *testing.T) {
	cfg := selectionConfig()
	w, sess := newTestTerminal(t, 20, 5, cfg)
	enableMouseMode(t, w, "1002")
	pos := cellPos(w, 2, 2)
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: pos},
		Button:     desktop.MouseButtonPrimary,
	})
	sess.reset()
	for i := 0; i < 10; i++ {
		w.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: pos},
			Dragged: fyne.NewDelta(1, 0)})
	}
	written := string(sess.Written())
	require.Equal(t, 1, strings.Count(written, "[<32;"),
		"одно событие на клетку: %q", written)
	w.MouseUp(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: pos},
		Button:     desktop.MouseButtonPrimary,
	})
}

// Test_Terminal_DragMotion_ShiftLocal - Shift перекрывает отчёт мыши
// (баг 0146): в PTY ничего, работает локальное выделение.
func Test_Terminal_DragMotion_ShiftLocal(t *testing.T) {
	cfg := selectionConfig()
	w, sess := newTestTerminal(t, 20, 5, cfg)
	enableMouseMode(t, w, "1002")
	sess.reset()

	w.mods.Shift = true
	defer func() { w.mods.Shift = false }()
	p := cellPos(w, 1, 1)
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: p},
		Button:     desktop.MouseButtonPrimary,
	})
	w.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{
		Position: cellPos(w, 5, 1)}, Dragged: fyne.NewDelta(40, 0)})
	require.True(t, w.sel.dragging, "локальное выделение работает")
	require.Equal(t, 0, len(sess.Written()), "в PTY ничего: %q",
		sess.Written())
}

// Test_Terminal_DragToWheel_Mobile - SPEC I14: вертикальная протяжка при
// DragToWheel уходит программе КОЛЕСОМ 64/65, локальная история не
// листается, накопление и перенос остатка работают.
func Test_Terminal_DragToWheel_Mobile(t *testing.T) {
	cfg := selectionConfig()
	cfg.DragToWheel = true
	cfg.TouchScroll = true
	w, sess := newTestTerminal(t, 20, 5, cfg)
	enableMouseMode(t, w, "1002")

	_, ch := w.CellSize()
	pos := cellPos(w, 2, 1)
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: pos},
		Button:     desktop.MouseButtonPrimary,
	})
	sess.reset() // press программе уже ушёл
	// Первое движение меньше порога 4 px — ни колеса, ни motion.
	w.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: pos},
		Dragged: fyne.NewDelta(0, 2)})
	require.Equal(t, 0, len(sess.Written()), "до порога событий нет")
	// 2.5 клетки вниз: два колеса «вверх» (64), остаток переносится.
	w.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: pos},
		Dragged: fyne.NewDelta(0, float32(2.5*ch))})
	written := string(sess.Written())
	require.Equal(t, 2, strings.Count(written, "[<64;"),
		"два шага колеса вверх: %q", written)
	require.False(t, strings.Contains(written, "[<32;"),
		"вертикаль не шлёт motion: %q", written)
	require.Equal(t, 0, w.ScrollOffset(), "локальная история не листалась")
	w.MouseUp(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: pos},
		Button:     desktop.MouseButtonPrimary,
	})
}

// Test_Terminal_DragToWheel_Horizontal - горизонтальная протяжка при
// DragToWheel остаётся motion (выделение в программе).
func Test_Terminal_DragToWheel_Horizontal(t *testing.T) {
	cfg := selectionConfig()
	cfg.DragToWheel = true
	cfg.TouchScroll = true
	w, sess := newTestTerminal(t, 20, 5, cfg)
	enableMouseMode(t, w, "1002")
	sess.reset()

	p := cellPos(w, 1, 1)
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: p},
		Button:     desktop.MouseButtonPrimary,
	})
	w.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: p},
		Dragged: fyne.NewDelta(40, 1)})
	written := string(sess.Written())
	require.Contains(t, written, "[<32;", "горизонталь — motion: %q", written)
	require.NotContains(t, written, "[<64", "колеса нет")
	require.NotContains(t, written, "[<65", "колеса нет")
}

// Test_Terminal_AlternateScrollWheel - SPEC I7: колесо в alternate screen
// без отчёта мыши отправляет стрелки ↑/↓ (alternate scroll), не больше
// altScrollStepsMax шагов за событие; выключение ключом возвращает прежнее
// поведение. Шаг считается в строках (WheelLines): один щелчок колеса -
// WheelScrollLines стрелок (баг 0215).
func Test_Terminal_AlternateScrollWheel(t *testing.T) {
	cfg := touchConfig()
	cfg.MouseReporting = false
	w, sess := newTestTerminal(t, 20, 5, cfg)
	_, err := w.Terminal().Write([]byte("\x1b[?1049h"))
	require.NoError(t, err)
	w.Terminal().Flush()
	sess.reset()

	w.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, float32(WheelNotch))})
	require.Equal(t, strings.Repeat("\x1b[A", WheelScrollLines), string(sess.Written()),
		"один щелчок вверх - по стрелке на строку шага")

	sess.reset()
	w.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, float32(-2*WheelNotch))})
	require.Equal(t, strings.Repeat("\x1b[B", altScrollStepsMax), string(sess.Written()),
		"два щелчка вниз - не больше %d шагов", altScrollStepsMax)

	// Не больше altScrollStepsMax шагов за событие.
	sess.reset()
	w.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, float32(10*WheelNotch))})
	require.Equal(t, altScrollStepsMax, strings.Count(string(sess.Written()), "\x1b[A"))

	// Выключено: стрелки не отправляются, история (пустая в alt) не
	// двигается — приложение получило ровно то, что просило.
	cfg2 := touchConfig()
	cfg2.MouseReporting = false
	cfg2.AlternateScrollOff = true
	w2, sess2 := newTestTerminal(t, 20, 5, cfg2)
	_, err = w2.Terminal().Write([]byte("\x1b[?1049h"))
	require.NoError(t, err)
	w2.Terminal().Flush()
	sess2.reset()
	w2.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, float32(WheelNotch))})
	require.Equal(t, 0, len(sess2.Written()))
}

// Test_Terminal_WheelHistory_DesktopRegress - обычный экран: колесо
// листает историю, как раньше (alternate scroll не мешает), шаг -
// WheelScrollLines строк на щелчок (баг 0215).
func Test_Terminal_WheelHistory_DesktopRegress(t *testing.T) {
	w, sess := newTestTerminal(t, 20, 5, touchConfig())
	feedHistory(t, w, sess, 50)
	require.False(t, w.Terminal().Modes().AltScreen)
	w.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, float32(WheelNotch))})
	require.Equal(t, WheelScrollLines, w.ScrollOffset(),
		"один щелчок колеса - %d строк истории", WheelScrollLines)
}

// Test_Terminal_WheelZoomUsesAction - регресс бага 0210: Ctrl+колесо
// обязано менять ТО ЖЕ, что горячие клавиши zoom-in/zoom-out — то есть
// идти через реестр действий (приложение переопределяет их на глобальный
// масштаб UI, который сохраняется). Прямой t.ZoomIn менял только кегль
// одного виджета, и при выходе размер не сохранялся.
func Test_Terminal_WheelZoomUsesAction(t *testing.T) {
	cfg := selectionConfig()
	cfg.Actions = NewRegistry()
	w, _ := newTestTerminal(t, 20, 5, cfg)

	var in, out int
	require.NotNil(t, w.Actions().Get(ActionZoomIn))
	w.Actions().Get(ActionZoomIn).Handler = func() { in++ }
	w.Actions().Get(ActionZoomOut).Handler = func() { out++ }
	fontBefore := w.cfg.Font.Size

	w.mods.Ctrl = true
	w.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, 1)})
	require.Equal(t, 1, in, "Ctrl+колесо вверх вызывает действие zoom-in")
	require.Equal(t, 0, out)
	require.Equal(t, fontBefore, w.cfg.Font.Size,
		"кегль виджета не меняется напрямую (масштаб ведёт приложение)")

	w.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, -1)})
	require.Equal(t, 1, out, "Ctrl+колесо вниз вызывает zoom-out")
	w.mods.Ctrl = false
}

// Test_Terminal_WheelZoomFallback - без приложения (реестр действий не
// переопределён) Ctrl+колесо меняет кегль виджета, как раньше.
func Test_Terminal_WheelZoomFallback(t *testing.T) {
	cfg := selectionConfig()
	cfg.Actions = NewRegistry()
	w, _ := newTestTerminal(t, 20, 5, cfg)
	before := w.cfg.Font.Size

	w.mods.Ctrl = true
	w.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, 1)})
	require.True(t, w.cfg.Font.Size > before,
		"без переопределения кегль вырос: %.1f -> %.1f",
		before, w.cfg.Font.Size)
	w.mods.Ctrl = false
}

// EOF: "mouse_drag_test.go"

// Test_Terminal_ShiftWheelScrollsHistory - U-11/SPEC I7: Shift+колесо
// «перекрывает» отчёт мыши (как Shift при нажатиях, баг 0146): листается
// локальная история, программа колеса НЕ получает. Без Shift колесо
// по-прежнему уходит программе.
func Test_Terminal_ShiftWheelScrollsHistory(t *testing.T) {
	cfg := selectionConfig()
	w, sess := newTestTerminal(t, 20, 5, cfg)
	feedHistory(t, w, sess, 50)
	enableMouseReport(t, w)

	// Без Shift: колесо уходит программе (кнопка 64), история стоит.
	w.mods.Shift = false
	sess.reset()
	w.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, float32(WheelNotch))})
	require.Contains(t, string(sess.Written()), "[<64",
		"без Shift колесо уходит программе")
	require.Equal(t, 0, w.ScrollOffset())

	// Со Shift: программа ничего не получает, история листается.
	w.mods.Shift = true
	sess.reset()
	w.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, float32(WheelNotch))})
	require.Equal(t, 0, len(sess.Written()),
		"Shift+колесо не должно уходить программе")
	require.Equal(t, WheelScrollLines, w.ScrollOffset(),
		"Shift+колесо листает историю на %d строк", WheelScrollLines)
	w.mods.Shift = false
}
