// File: "touchselection_test.go"

package fyneterm

import (
	"image"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"github.com/azorg/cterm/pkg/testify/require"
)

// touchSelectTerminal - терминал с текстом и мобильным выделением.
func touchSelectTerminal(t *testing.T) *Terminal {
	t.Helper()
	w, sess := newTestTerminal(t, 40, 6, touchConfig())
	sess.Feed([]byte("hello world\r\nsecond line"))
	waitOutput(t, w, "second line")
	return w
}

// fireLongPress отменяет реальный таймер и срабатывает удержание сразу
// (тест не должен ждать 500 мс и зависеть от планировщика).
func fireLongPress(w *Terminal, p fyne.Position) {
	w.cancelLongPress()
	w.longPressFire(p)
}

// Test_TouchSelection_LongPressWord - регресс SPEC-TOUCH T4.1: длинное
// нажатие выделяет СЛОВО под пальцем и включает режим выделения (ручки).
func Test_TouchSelection_LongPressWord(t *testing.T) {
	w := touchSelectTerminal(t)
	require.False(t, w.InTouchSelection())

	var menu []fyne.PointEvent
	w.cfg.ContextMenu = func(_ *Terminal, ev fyne.PointEvent) {
		menu = append(menu, ev)
	}

	p := cellPos(w, 2, 0) // внутри "hello"
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: p},
		Button:     desktop.MouseButtonPrimary,
	})
	fireLongPress(w, p)

	require.True(t, w.sel.active, "слово выделено")
	require.Equal(t, "hello", w.SelectionText())
	require.True(t, w.InTouchSelection(), "включён режим выделения")

	// Ручки видны (накладки в кадре), и их две.
	g := w.frameGeomOf()
	start, end, startOn, endOn := w.selectionHandleRects(g)
	require.True(t, startOn && endOn, "две ручки")
	require.False(t, start.Empty() || end.Empty())

	// Отпускание пальца показывает меню действий у выделения.
	w.MouseUp(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: p},
		Button:     desktop.MouseButtonPrimary,
	})
	require.Equal(t, 1, len(menu), "меню показано")
	require.True(t, menu[0].Position.Y >= 0)
}

// Test_TouchSelection_LongPressNeedsStillFinger - движение сверх порога
// отменяет удержание: это протяжка-прокрутка (SPEC-TOUCH T4.1).
func Test_TouchSelection_LongPressNeedsStillFinger(t *testing.T) {
	w := touchSelectTerminal(t)
	p := cellPos(w, 2, 1)
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: p},
		Button:     desktop.MouseButtonPrimary,
	})
	w.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{
		Position: p.Add(fyne.NewPos(40, 0))},
		Dragged: fyne.NewDelta(40, 0)})
	require.True(t, w.pressMoved, "движение отменило удержание")
	w.cancelLongPress()
	w.longPressFire(p)
	require.False(t, w.sel.active, "выделение не включилось")
	require.False(t, w.InTouchSelection())
}

// Test_TouchSelection_HandleDrag - перетаскивание ручки двигает ТОЛЬКО
// свою границу (SPEC-TOUCH T4.4): конец расширяется по символам, начало
// не меняется.
func Test_TouchSelection_HandleDrag(t *testing.T) {
	w := touchSelectTerminal(t)
	p := cellPos(w, 2, 0)
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: p},
		Button:     desktop.MouseButtonPrimary,
	})
	fireLongPress(w, p)
	startBefore, endBefore := w.sel.start, w.sel.end
	require.Equal(t, "hello", w.SelectionText())
	w.MouseUp(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: p},
		Button:     desktop.MouseButtonPrimary,
	})

	// Точка ручки конца: середина кружка под строкой (логические px).
	g := w.frameGeomOf()
	x, y, up, ok := selectionHandleAnchor(g, w.topLine(), endBefore, true)
	require.True(t, ok)
	r := selectionHandleRadius(g)
	scale := w.scale
	if scale <= 0 {
		scale = 1
	}
	cy := y + r
	if up {
		cy = y - r
	}
	handle := fyne.NewPos(x/float32(scale), cy/float32(scale))

	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: handle},
		Button:     desktop.MouseButtonPrimary,
	})
	require.Equal(t, handleEnd, w.selHandle, "взяли ручку конца")

	// Тянем на два слова вправо (в "world").
	w.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{
		Position: cellPos(w, 8, 0)}, Dragged: fyne.NewDelta(60, 0)})
	require.Equal(t, startBefore, w.sel.start, "начало не сдвинулось")
	require.True(t, w.sel.end > endBefore, "конец расширился")
	require.Contains(t, w.SelectionText(), "hello")

	w.MouseUp(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: cellPos(w, 8, 0)},
		Button:     desktop.MouseButtonPrimary,
	})
	require.True(t, w.InTouchSelection(), "режим выделения сохраняется")
}

// Test_TouchSelection_DragAfterReleaseExtends - регресс вопроса
// пользователя 2026.11.25: «как выделить фрагмент?» после того, как слово
// выделено длинным нажатием и палец ОТПУЩЕН, новый жест-протяжка в режиме
// выделения РАСШИРЯЕТ диапазон, а не листает историю; отпускание
// показывает меню и не запускает инерцию.
func Test_TouchSelection_DragAfterReleaseExtends(t *testing.T) {
	w := touchSelectTerminal(t)
	var menus int
	w.cfg.ContextMenu = func(*Terminal, fyne.PointEvent) { menus++ }

	p := cellPos(w, 2, 0)
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: p},
		Button:     desktop.MouseButtonPrimary,
	})
	fireLongPress(w, p)
	w.MouseUp(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: p},
		Button:     desktop.MouseButtonPrimary,
	})
	require.True(t, w.InTouchSelection())
	_, endBefore := w.sel.start, w.sel.end
	offBefore := w.ScrollOffset()
	menusBefore := menus

	// Новый жест: нажатие и протяжка вправо по терминалу.
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: cellPos(w, 3, 0)},
		Button:     desktop.MouseButtonPrimary,
	})
	w.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{
		Position: cellPos(w, 9, 0)}, Dragged: fyne.NewDelta(70, 0)})
	require.True(t, w.sel.end > endBefore,
		"протяжка расширила выделение: %d -> %d", endBefore, w.sel.end)
	require.Equal(t, offBefore, w.ScrollOffset(), "история не листалась")

	w.MouseUp(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: cellPos(w, 9, 0)},
		Button:     desktop.MouseButtonPrimary,
	})
	w.DragEnd()
	require.Equal(t, offBefore, w.ScrollOffset(), "инерции нет")
	require.Equal(t, menusBefore+1, menus, "меню показано после протяжки")
	require.True(t, w.InTouchSelection(), "режим выделения сохранён")
}

// Test_TouchSelection_NotifyChanged - приложение узнаёт о включении и
// выключении режима выделения (показ/скрытие панели действий), в том
// числе при выходе тапом вне и по ExitTouchSelection.
func Test_TouchSelection_NotifyChanged(t *testing.T) {
	w := touchSelectTerminal(t)
	var events []bool
	w.cfg.SelectionChanged = func(active bool) { events = append(events, active) }

	p := cellPos(w, 2, 0)
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: p},
		Button:     desktop.MouseButtonPrimary,
	})
	fireLongPress(w, p)
	require.Equal(t, []bool{true}, events, "включение режима")

	w.MouseUp(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: p},
		Button:     desktop.MouseButtonPrimary,
	})
	w.Tapped(&fyne.PointEvent{Position: cellPos(w, 5, 4)})
	require.Equal(t, []bool{true, false}, events, "тап вне выключил режим")

	// ExitTouchSelection тоже уведомляет (Esc/смена вкладки).
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: p},
		Button:     desktop.MouseButtonPrimary,
	})
	fireLongPress(w, p)
	w.ExitTouchSelection()
	require.Equal(t, []bool{true, false, true, false}, events)
}

// Test_TouchSelection_TapOutsideExits - тап вне выделения снимает режим;
// тап внутри показывает меню (SPEC-TOUCH T4.6).
func Test_TouchSelection_TapOutsideExits(t *testing.T) {
	w := touchSelectTerminal(t)
	var calls int
	w.cfg.ContextMenu = func(*Terminal, fyne.PointEvent) { calls++ }

	p := cellPos(w, 2, 0)
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: p},
		Button:     desktop.MouseButtonPrimary,
	})
	fireLongPress(w, p)
	w.MouseUp(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: p},
		Button:     desktop.MouseButtonPrimary,
	})
	require.True(t, w.InTouchSelection())
	before := calls

	// Тап по выделению - снова меню.
	w.Tapped(&fyne.PointEvent{Position: cellPos(w, 3, 0)})
	require.Equal(t, before+1, calls, "тап по выделению показывает меню")

	// Тап вне (другая строка) - выход из режима.
	w.Tapped(&fyne.PointEvent{Position: cellPos(w, 5, 4)})
	require.False(t, w.InTouchSelection(), "тап вне снял режим")
	require.False(t, w.sel.active)
}

// Test_TouchSelection_MouseReportSkips - программа с отчётом мыши владеет
// жестом: длинное нажатие не включает выделение (SPEC-TOUCH T4.7).
func Test_TouchSelection_MouseReportSkips(t *testing.T) {
	w := touchSelectTerminal(t)
	enableMouseReport(t, w)
	p := cellPos(w, 2, 0)
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: p},
		Button:     desktop.MouseButtonPrimary,
	})
	fireLongPress(w, p)
	require.False(t, w.sel.active)
	require.False(t, w.InTouchSelection())
}

// Test_TouchSelection_HandlesHiddenWithoutMode - ручки не рисуются вне
// режима выделения (обычный кадр не получает лишних накладок) и при
// выделении мышью на десктопе.
func Test_TouchSelection_HandlesHiddenWithoutMode(t *testing.T) {
	w := touchSelectTerminal(t)
	g := w.frameGeomOf()
	_, _, startOn, endOn := w.selectionHandleRects(g)
	require.False(t, startOn || endOn, "без режима ручек нет")

	// Обычное (десктопное) выделение мышью: selMode не включается.
	p := cellPos(w, 1, 1)
	w2, _ := newTestTerminal(t, 40, 6, selectionConfig())
	w2.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: p},
		Button:     desktop.MouseButtonPrimary,
	})
	require.True(t, w2.sel.dragging)
	require.False(t, w2.InTouchSelection(), "на десктопе режима ручек нет")
}

// Test_TouchSelection_ExitOnTap - ExitTouchSelection сбрасывает режим (для
// Esc/смены листа в приложении).
func Test_TouchSelection_ExitOnTap(t *testing.T) {
	w := touchSelectTerminal(t)
	p := cellPos(w, 2, 0)
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: p},
		Button:     desktop.MouseButtonPrimary,
	})
	fireLongPress(w, p)
	require.True(t, w.InTouchSelection())
	w.ExitTouchSelection()
	require.False(t, w.InTouchSelection())
	require.False(t, w.sel.active)
}

// Test_TouchSelection_HandlesWithScrollback - регресс 2026.11.25:
// при НЕПУСТОЙ истории (обычный терминал после вывода) ручки рисовались на
// строках истории, то есть за экраном, и их не было видно. Абсолютные
// координаты выделения (posAt) отсчитываются от ScrollbackLen(), поэтому
// ручки и меню обязаны вычитать ScrollbackLen()-scrollOff (topLine).
func Test_TouchSelection_HandlesWithScrollback(t *testing.T) {
	w, sess := newTestTerminal(t, 20, 5, touchConfig())
	for i := 0; i < 40; i++ {
		sess.Feed([]byte("line\r\n"))
	}
	sess.Feed([]byte("hello world"))
	waitOutput(t, w, "hello world")
	require.True(t, w.Terminal().ScrollbackLen() > 0, "история непустая")

	// Длинное нажатие по нижней видимой строке (там "hello world").
	p := cellPos(w, 2, 4)
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: p},
		Button:     desktop.MouseButtonPrimary,
	})
	fireLongPress(w, p)
	require.True(t, w.InTouchSelection())
	require.Equal(t, "hello", w.SelectionText())

	g := w.frameGeomOf()
	start, end, startOn, endOn := w.selectionHandleRects(g)
	require.True(t, startOn && endOn, "обе ручки видны при непустой истории")
	height := g.padY + float64(g.rows)*g.cellH
	for _, r := range []struct {
		name string
		rect image.Rectangle
	}{{"start", start}, {"end", end}} {
		require.True(t, r.rect.Min.Y >= 0 && float64(r.rect.Max.Y) <= height,
			"%s-ручка в пределах терминала: %v (высота %.0f)",
			r.name, r.rect, height)
		require.True(t, r.rect.Max.X <= g.w,
			"%s-ручка не за правым краем: %v (ширина %d)",
			r.name, r.rect, g.w)
	}
}

// Test_TouchSelection_HandlesAtBottomRow - замечание пользователя
// 2026.11.25: у НИЖНЕЙ строки ручки рисуются НАД строкой (иначе уходят за
// край терминала/под клавиатуру и их не видно), хит-зона при этом
// совпадает с видимым кружком, а меню ставится ВЫШЕ выделения и ручек не
// закрывает.
func Test_TouchSelection_HandlesAtBottomRow(t *testing.T) {
	w := touchSelectTerminal(t)
	cols, rows := w.Terminal().Size()
	require.True(t, rows >= 3)

	// Строка у самого нижнего края видимой области.
	last := cellPos(w, 2, rows-1)
	pos := last
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: pos},
		Button:     desktop.MouseButtonPrimary,
	})
	// Пустая строка внизу: пустое выделение, но режим и ручка видны.
	fireLongPress(w, pos)
	require.True(t, w.InTouchSelection())

	g := w.frameGeomOf()
	_, end, _, endOn := w.selectionHandleRects(g)
	require.True(t, endOn, "ручка конца видна")
	bottom := g.padY + float64(rows)*g.cellH
	require.True(t, float64(end.Max.Y) <= bottom+1,
		"ручка не уходит за нижний край: %v (низ %.0f)", end, bottom)

	// Хит-зона совпадает с местом кружка (ручка «над строкой»).
	x, y, up, ok := selectionHandleAnchor(g, w.topLine(), w.sel.end, true)
	require.True(t, ok)
	require.True(t, up, "у нижнего края ручка над строкой")
	r := selectionHandleRadius(g)
	scale := w.scale
	if scale <= 0 {
		scale = 1
	}
	hit := fyne.NewPos(x/float32(scale), (y-r)/float32(scale))
	require.Equal(t, handleEnd, w.touchSelectionHit(hit),
		"хит-зона ручки совпадает с кружком")

	// Меню ставится выше выделения (не поверх ручек).
	menu := w.selectionMenuPoint()
	selTop := (y - float32(g.cellH)) / float32(scale)
	require.True(t, menu.Y <= selTop+1,
		"меню выше выделения: menu=%.1f selTop=%.1f", menu.Y, selTop)

	// Ручка крупная: видимый радиус не меньше 8 px.
	require.True(t, r >= selectionHandleMin, "радиус ручки: %v", r)
	_ = cols
}

// EOF: "touchselection_test.go"
