// File: "touchscroll_test.go"

package fyneterm

import (
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// touchConfig - конфигурация мобильного представления: протяжка листает
// историю (Config.TouchScroll), копирование в PRIMARY выключено.
func touchConfig() Config {
	cfg := DefaultConfig()
	cfg.CopyOnSelect = false
	cfg.MouseReporting = true
	cfg.TouchScroll = true
	return cfg
}

// feedHistory заполняет историю строками line-0..line-n и ждёт вывода.
func feedHistory(t *testing.T, w *Terminal, sess *recSession, n int) {
	t.Helper()
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteString("line-")
		b.WriteString(itoa(i))
		b.WriteString("\r\n")
	}
	sess.Feed([]byte(b.String()))
	waitOutput(t, w, "line-"+itoa(n-1))
}

// itoa - маленький помощник без импорта strconv (тест читается проще).
func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	var d []byte
	for v > 0 {
		d = append([]byte{byte('0' + v%10)}, d...)
		v /= 10
	}
	return string(d)
}

// pressDrag выполняет один жест: нажатие ЛКМ/палец, движение на dy
// пикселей, отпускание.
func pressDrag(w *Terminal, col, row int, dy float32) {
	pos := cellPos(w, col, row)
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: pos},
		Button:     desktop.MouseButtonPrimary,
	})
	w.Dragged(&fyne.DragEvent{
		PointEvent: fyne.PointEvent{Position: pos},
		Dragged:    fyne.NewDelta(0, dy),
	})
	w.DragEnd()
	w.MouseUp(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: pos},
		Button:     desktop.MouseButtonPrimary,
	})
}

// Test_Terminal_TouchScrollDrag - регресс U-95 (SPEC-MOBILE M11a):
// в мобильном режиме протяжка ОДНИМ пальцем/ЛКМ листает историю, как в
// Termux, а не выделяет текст.
func Test_Terminal_TouchScrollDrag(t *testing.T) {
	w, sess := newTestTerminal(t, 20, 5, touchConfig())
	feedHistory(t, w, sess, 50)
	require.Equal(t, 0, w.ScrollOffset(), "сначала живой экран")

	_, ch := w.CellSize()
	lineH := float32(ch)
	require.True(t, lineH > 0)

	// Палец вверх (dy < 0) - к более новым строкам нельзя (мы на живом
	// экране), поэтому сначала листаем В ИСТОРИЮ: палец вниз.
	pressDrag(w, 2, 2, lineH*3)
	require.Equal(t, 3, w.ScrollOffset(), "три строки в историю")
	require.False(t, w.sel.active, "выделение не начиналось")

	// Палец вверх возвращает к живым строкам.
	pressDrag(w, 2, 2, -lineH*2)
	require.Equal(t, 1, w.ScrollOffset(), "две строки назад")
}

// Test_Terminal_TouchScrollClamps - за пределы истории жест не выводит:
// прокрутка упирается в 0 и в глубину scrollback, но не «залипает».
func Test_Terminal_TouchScrollClamps(t *testing.T) {
	w, sess := newTestTerminal(t, 20, 5, touchConfig())
	feedHistory(t, w, sess, 50)
	_, ch := w.CellSize()
	lineH := float32(ch)

	pressDrag(w, 1, 1, lineH*10000)
	require.Equal(t, w.Terminal().ScrollbackLen(), w.ScrollOffset(),
		"дальше начала истории не уходит")

	pressDrag(w, 1, 1, -lineH*10000)
	require.Equal(t, 0, w.ScrollOffset(), "ниже живого экрана не уходит")
}

// Test_Terminal_TouchScrollAccumulates - мелкие движения накапливаются
// (SPEC-MOBILE M11.3): сумма меньше строки ничего не делает, ровно
// строка - ровно одна строка прокрутки.
func Test_Terminal_TouchScrollAccumulates(t *testing.T) {
	w, sess := newTestTerminal(t, 20, 5, touchConfig())
	feedHistory(t, w, sess, 50)
	_, ch := w.CellSize()
	lineH := float32(ch)
	pos := cellPos(w, 1, 1)
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: pos},
		Button:     desktop.MouseButtonPrimary,
	})
	w.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: pos},
		Dragged: fyne.NewDelta(0, lineH*0.4)})
	require.Equal(t, 0, w.ScrollOffset(), "меньше строки - без движения")
	w.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: pos},
		Dragged: fyne.NewDelta(0, lineH*0.7)})
	require.Equal(t, 1, w.ScrollOffset(), "остаток не потерян")
	w.DragEnd()
}

// Test_Terminal_TouchScrollKeepsSelection - двойной тап по-прежнему
// выделяет слово, а одиночный тап снимает выделение (как в Termux):
// выделение на планшете доступно тапами, протяжка - только прокрутка.
func Test_Terminal_TouchScrollKeepsSelection(t *testing.T) {
	w, sess := newTestTerminal(t, 40, 4, touchConfig())
	// История нужна для проверки прокрутки после выхода из выделения;
	// "hello world" печатается последней и стоит в нижней строке экрана.
	for i := 0; i < 40; i++ {
		sess.Feed([]byte("line\r\n"))
	}
	sess.Feed([]byte("hello world"))
	waitOutput(t, w, "hello world")

	pos := cellPos(w, 2, 3)
	w.Tapped(&fyne.PointEvent{Position: pos})
	w.Tapped(&fyne.PointEvent{Position: pos})
	require.True(t, w.sel.active, "двойной тап выделил слово")
	require.Equal(t, "hello", w.SelectionText())

	// В мобильном режиме после тап-выделения включается режим выделения
	// (ручки): протяжка в этом режиме РАСШИРЯЕТ выделение, а не листает
	// (SPEC-TOUCH T4.3/T4.6).
	require.True(t, w.InTouchSelection(), "тап-выделение включило ручки")
	beforeOff := w.ScrollOffset()
	_, ch := w.CellSize()
	pressDrag(w, 12, 3, float32(ch))
	require.Equal(t, beforeOff, w.ScrollOffset(), "история не листалась")
	require.Contains(t, w.SelectionText(), "hello",
		"протяжка расширила выделение: %q", w.SelectionText())

	// Тап ВНЕ выделения снимает его и режим: после этого протяжка снова
	// листает историю.
	outside := cellPos(w, 30, 3)
	w.Tapped(&fyne.PointEvent{Position: outside})
	require.False(t, w.sel.active, "тап вне выделения снял его")
	require.False(t, w.InTouchSelection())
	pressDrag(w, 2, 2, float32(ch))
	require.True(t, w.ScrollOffset() > 0, "вне выделения протяжка листает")
}

// Test_Terminal_NoTouchScrollSelects - без TouchScroll (десктоп)
// поведение прежнее: протяжка выделяет текст, история не двигается.
func Test_Terminal_NoTouchScrollSelects(t *testing.T) {
	cfg := selectionConfig()
	w, sess := newTestTerminal(t, 40, 6, cfg)
	sess.Feed([]byte("hello world second line"))
	waitOutput(t, w, "second line")

	pos := cellPos(w, 1, 0)
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: pos},
		Button:     desktop.MouseButtonPrimary,
	})
	w.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{
		Position: cellPos(w, 8, 0)}, Dragged: fyne.NewDelta(80, 0)})
	require.True(t, w.sel.dragging, "десктопная протяжка выделяет")
	require.Equal(t, 0, w.ScrollOffset(), "история не двигается")
	w.MouseUp(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: pos},
		Button:     desktop.MouseButtonPrimary,
	})
}

// Test_Terminal_TouchScrollMouseReport - если программа включила отчёт
// мыши, жест уходит ей (как колесо), прокрутки истории нет.
func Test_Terminal_TouchScrollMouseReport(t *testing.T) {
	w, sess := newTestTerminal(t, 20, 5, touchConfig())
	feedHistory(t, w, sess, 50)
	enableMouseReport(t, w)
	sess.reset()

	_, ch := w.CellSize()
	pos := cellPos(w, 2, 2)
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: pos},
		Button:     desktop.MouseButtonPrimary,
	})
	require.True(t, len(sess.Written()) > 0, "нажатие ушло программе")
	w.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: pos},
		Dragged: fyne.NewDelta(0, float32(ch)*2)})
	require.Equal(t, 0, w.ScrollOffset(), "история не листается")
	require.False(t, w.touchDrag, "жест не наш")
}

// Test_Terminal_TouchScrollAltScreen - в альтернативном экране истории
// нет: жест отправляет стрелки вверх/вниз (программа не получает мышь,
// отчёт выключен в конфигурации) или колесо 64/65, если отчёт мыши в
// конфигурации включён, но Shift «перекрывает» его (SPEC-MOBILE M11.6).
func Test_Terminal_TouchScrollAltScreen(t *testing.T) {
	// Отчёт мыши выключен в конфигурации - стрелки.
	cfg := touchConfig()
	cfg.MouseReporting = false
	w, sess := newTestTerminal(t, 20, 5, cfg)
	_, err := w.Terminal().Write([]byte("\x1b[?1049h"))
	require.NoError(t, err)
	w.Terminal().Flush()
	require.True(t, w.Terminal().Modes().AltScreen)
	sess.reset()

	_, ch := w.CellSize()
	pressDrag(w, 2, 2, float32(ch)*2)
	require.Equal(t, "\x1b[A\x1b[A", string(sess.Written()),
		"палец вниз = вверх по стрелкам (ранние строки)")

	sess.reset()
	pressDrag(w, 2, 2, -float32(ch)*3)
	require.Equal(t, "\x1b[B\x1b[B\x1b[B", string(sess.Written()))

	// Отчёт мыши включён, программа его включила: обычный жест уходит
	// программе (см. ниже), а с Shift получаем колесо.
	w2, sess2 := newTestTerminal(t, 20, 5, touchConfig())
	_, err = w2.Terminal().Write([]byte("\x1b[?1049h"))
	require.NoError(t, err)
	w2.Terminal().Flush()
	enableMouseReport(t, w2)
	sess2.reset()

	_, ch2 := w2.CellSize()
	pos := cellPos(w2, 1, 1)
	w2.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: pos},
		Button:     desktop.MouseButtonPrimary,
		Modifier:   fyne.KeyModifierShift,
	})
	w2.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: pos},
		Dragged: fyne.NewDelta(0, float32(ch2))})
	w2.DragEnd()
	written := string(sess2.Written())
	require.True(t, strings.Contains(written, "[<64;"),
		"колесо вверх: %q", written)
	require.Equal(t, 0, w2.ScrollOffset(), "истории на alt screen нет")
}

// Test_Terminal_TouchScrollWheelMode - режим TouchScroll не мешает
// обычному колесу мыши: оно по-прежнему листает историю шагом
// WheelScrollLines строк на щелчок (баг 0215).
func Test_Terminal_TouchScrollWheelMode(t *testing.T) {
	w, sess := newTestTerminal(t, 20, 5, touchConfig())
	feedHistory(t, w, sess, 50)
	w.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, float32(WheelNotch))})
	require.Equal(t, WheelScrollLines, w.ScrollOffset(), "колесо листает историю")
}

// Test_Config_TouchScrollDefault - по умолчанию режим выключен:
// десктопная сборка ведёт себя как раньше.
func Test_Config_TouchScrollDefault(t *testing.T) {
	require.False(t, DefaultConfig().TouchScroll)
	require.True(t, touchConfig().TouchScroll)
	// Конфигурация без явного значения не включает режим и после
	// normalize (fail-closed для изменения поведения).
	var c Config
	c.normalize()
	require.False(t, c.TouchScroll)
	_ = vt.Modes{}
}

// Test_Terminal_TouchScrollFling - инерция прокрутки пальцем
// (SPEC-TOUCH T3): после отрыва пальца история продолжает листаться и
// затухает; новое касание останавливает «доброс».
func Test_Terminal_TouchScrollFling(t *testing.T) {
	w, sess := newTestTerminal(t, 20, 5, touchConfig())
	feedHistory(t, w, sess, 200)
	_, ch := w.CellSize()
	lineH := float32(ch)
	pos := cellPos(w, 2, 2)

	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: pos},
		Button:     desktop.MouseButtonPrimary,
	})
	// Жест со скоростью ~2 px/мс: 20 px за 10 мс.
	w.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: pos},
		Dragged: fyne.NewDelta(0, lineH)})
	time.Sleep(10 * time.Millisecond)
	w.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: pos},
		Dragged: fyne.NewDelta(0, lineH)})
	afterDrag := w.ScrollOffset()
	require.True(t, afterDrag >= 2, "протяжка пролистала: %d", afterDrag)

	// Test-драйвер выполняет анимацию сразу (Tick(1.0)): инерция
	// добавляет детерминированный «доброс».
	w.DragEnd()
	require.True(t, w.ScrollOffset() > afterDrag,
		"инерция продолжила прокрутку: %d -> %d", afterDrag, w.ScrollOffset())

	// Новое касание останавливает инерцию: смещение не меняется само.
	stopped := w.ScrollOffset()
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: pos},
		Button:     desktop.MouseButtonPrimary,
	})
	require.Equal(t, stopped, w.ScrollOffset(), "касание остановило инерцию")
	w.MouseUp(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: pos},
		Button:     desktop.MouseButtonPrimary,
	})
}

// Test_Terminal_TouchScrollFlingAltScreen - в альтернативном экране
// инерции нет: за отрыв отправляется не больше двух шагов вверх/вниз,
// чтобы vim/mc не получили лавину событий (SPEC-TOUCH T3.4).
func Test_Terminal_TouchScrollFlingAltScreen(t *testing.T) {
	cfg := touchConfig()
	cfg.MouseReporting = false
	w, sess := newTestTerminal(t, 20, 5, cfg)
	_, err := w.Terminal().Write([]byte("\x1b[?1049h"))
	require.NoError(t, err)
	w.Terminal().Flush()
	sess.reset()

	_, ch := w.CellSize()
	lineH := float32(ch)
	pos := cellPos(w, 1, 1)
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: pos},
		Button:     desktop.MouseButtonPrimary,
	})
	w.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: pos},
		Dragged: fyne.NewDelta(0, lineH*3)})
	time.Sleep(10 * time.Millisecond)
	w.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: pos},
		Dragged: fyne.NewDelta(0, lineH*3)})
	// Считаем ТОЛЬКО события инерции (после отрыва).
	sess.reset()
	w.DragEnd()

	written := string(sess.Written())
	steps := strings.Count(written, "\x1b[A")
	require.True(t, steps >= 0 && steps <= 2,
		"не больше пары шагов инерции: %q", written)
}

// EOF: "touchscroll_test.go"
