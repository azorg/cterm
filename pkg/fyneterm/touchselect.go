// File: "touchselect.go"

package fyneterm

/*
Выделение текста пальцем в мобильном представлении (SPEC-TOUCH §5-§6).

Android-подобная модель: ДЛИННОЕ НАЖАТИЕ (500 мс) по терминалу выделяет
слово и включает «режим выделения» — видны две ручки (начало и конец
выделения) и меню действий (Копировать/Вставить/Выделить всё/Отмена,
собирает приложение через Config.ContextMenu). Протяжка после срабатывания
длинного нажатия расширяет диапазон по символам; перетаскивание ручки
двигает только свою границу.

Ручки рисуются В КАДРЕ терминала (виджет рисует себя одной картинкой) как
накладки — с сохранением пикселей под ними (overlaySave), чтобы
инкрементальный кадр не «размазывал» их и не темнил при повторном
наложении (см. шапку frame.go и баг 0162 §10.4).

События мыши/пальца остаются у терминала: режим не включается, когда
программа запросила отчёт мыши (жест уходит ей, SPEC I7), а в
альтернативном экране выделение доступно (там нет scrollback, но текст
виден).
*/

import (
	"image"
	"image/color"
	"math"
	"time"

	"fyne.io/fyne/v2"
)

// Параметры выделения пальцем (SPEC-TOUCH §5).
const (
	// TouchLongPressDelay - через сколько удержание включает выделение.
	TouchLongPressDelay = 500 * time.Millisecond

	// TouchLongPressSlop - допустимое движение до срабатывания (px):
	// больше - это протяжка (прокрутка), а не удержание.
	TouchLongPressSlop = 10.0

	// SelectionHandleHit - радиус хит-зоны ручки (логические px): тап-цель
	// не меньше 44x44 px (SPEC-MOBILE M10.4), поэтому 22 px радиуса.
	SelectionHandleHit = 22.0

	// selectionHandleMin/Max - видимый радиус кружка (px кадра):
	// 8..16 px - крупная заметная ручка на любом DPI, по ней легко
	// попасть пальцем (хит-зона - SelectionHandleHit).
	selectionHandleMin = 8.0
	selectionHandleMax = 16.0
)

// handleKind - какую границу выделения тянет палец.
type handleKind int

const (
	handleNone handleKind = iota
	handleStart
	handleEnd
)

// longPressScheduled сообщает, что удержание ещё ожидается.
func (t *Terminal) longPressScheduled() bool { return t.longTimer != nil }

// armLongPress запускает ожидание длинного нажатия в точке pos.
//
// Таймер один и живёт до срабатывания/отмены (любое движение сверх
// TouchLongPressSlop, отпускание, новое нажатие). Срабатывание
// переключается в UI-поток через fyne.Do (правило Fyne).
func (t *Terminal) armLongPress(pos fyne.Position) {
	t.cancelLongPress()
	t.longPressDone = false
	t.pressPos = pos
	t.pressAt = time.Now()
	t.pressMoved = false
	p := pos
	t.longTimer = time.AfterFunc(TouchLongPressDelay, func() {
		fyne.Do(func() { t.longPressFire(p) })
	})
}

// cancelLongPress отменяет ожидание удержания.
func (t *Terminal) cancelLongPress() {
	if t.longTimer != nil {
		t.longTimer.Stop()
		t.longTimer = nil
	}
}

// longPressFire срабатывает по удержанию: выделяет слово (или строку) под
// пальцем и включает режим выделения. Вызывается в UI-потоке.
func (t *Terminal) longPressFire(pos fyne.Position) {
	t.longTimer = nil
	if !t.cfg.TouchScroll || t.reportsMouse(nil) {
		return
	}
	if t.pressMoved {
		// Палец уже ушёл - это была протяжка, а не удержание.
		return
	}
	t.longPressDone = true
	t.enterSelectionAt(pos)
}

// notifySelection сообщает приложению о включении/выключении режима
// выделения (панель действий: показать/скрыть).
func (t *Terminal) notifySelection(active bool) {
	if t.cfg.SelectionChanged != nil {
		t.cfg.SelectionChanged(active)
	}
}

// enterSelectionAt включает режим выделения с зерном «слово» (пустое
// слово - строка, пустая строка - пустой диапазон в точке нажатия).
func (t *Terminal) enterSelectionAt(pos fyne.Position) {
	p := t.posAt(pos)
	start, end := t.wordAt(p)
	if start == end {
		if ls, le := t.lineAt(p); t.lineHasText(ls, le) {
			start, end = ls, le
		} else {
			start, end = p, p
		}
	}
	t.sel = selection{active: true, start: start, end: end,
		grain: grainChar, anchor: p}
	t.selMode = true
	t.selHandle = handleNone
	t.notifySelection(true)
	t.refresh()
}

// lineHasText сообщает, есть ли в диапазоне строки непробельные клетки.
func (t *Terminal) lineHasText(start, end int) bool {
	for i := start; i <= end; i++ {
		c, ok := t.cellByAbsolute(i)
		if ok && c.R != 0 && c.R != ' ' {
			return true
		}
	}
	return false
}

// extendSelectionTo расширяет выделение до позиции пальца (протяжка после
// длинного нажатия): граница, ближайшая к пальцу, следует за ним.
func (t *Terminal) extendSelectionTo(pos fyne.Position) {
	p := t.posAt(pos)
	// Двигаем КОНЕЦ (как Android при выделении слова): если палец ушёл
	// левее начала - диапазон разворачивается.
	if p < t.sel.start {
		t.sel.end, t.sel.start = t.sel.start, p
		return
	}
	t.sel.end = p
	t.refresh()
}

// moveHandle двигает границу выделения, за которую взялся палец: вторая
// граница не меняется, при пересечении диапазон разворачивается.
func (t *Terminal) moveHandle(kind handleKind, pos fyne.Position) {
	if !t.selMode {
		return
	}
	p := t.posAt(pos)
	switch kind {
	case handleStart:
		if p > t.sel.end {
			t.sel.start, t.sel.end = t.sel.end, p
			t.selHandle = handleEnd
			return
		}
		t.sel.start = p
	case handleEnd:
		if p < t.sel.start {
			t.sel.end, t.sel.start = t.sel.start, p
			t.selHandle = handleStart
			return
		}
		t.sel.end = p
	}
	t.refresh()
}

// exitSelection снимает выделение и выходит из режима (тап вне
// выделения, Esc, смена листа).
func (t *Terminal) exitSelection() {
	t.cancelLongPress()
	t.selMode = false
	t.selHandle = handleNone
	t.sel.active = false
	t.pressMoved = false
	t.longPressDone = false
	t.notifySelection(false)
	t.refresh()
}

// markPressMoved отмечает движение пальца сверх порога удержания: это
// протяжка, а не длинное нажатие.
func (t *Terminal) markPressMoved(p fyne.Position) {
	if t.pressMoved {
		return
	}
	dx := float64(p.X - t.pressPos.X)
	dy := float64(p.Y - t.pressPos.Y)
	if math.Hypot(dx, dy) <= TouchLongPressSlop {
		return
	}
	t.pressMoved = true
	t.cancelLongPress()
}

// selectionContains сообщает, что точка попадает в выделенный диапазон.
func (t *Terminal) selectionContains(p fyne.Position) bool {
	if !t.sel.active {
		return false
	}
	pos := t.posAt(p)
	return pos >= t.sel.start && pos <= t.sel.end
}

// showTouchSelectionMenu показывает меню действий у выделения (позиция -
// НАД выделением; приложение решает, куда развернуть меню). Меню не
// должно закрывать ручки: они рисуются под строкой (или над строкой у
// нижнего края), а меню ставится строкой выше.
func (t *Terminal) showTouchSelectionMenu() {
	if t.cfg.ContextMenu == nil || !t.sel.active {
		return
	}
	t.cfg.ContextMenu(t, fyne.PointEvent{Position: t.selectionMenuPoint()})
}

// selectionMenuPoint возвращает точку виджета НАД началом выделения:
// приложение рисует меню от неё, поэтому ручки (под/над строкой) остаются
// видны и доступны (замечание пользователя 2026.11.25: меню всплывало
// поверх ручек и их не было видно).
func (t *Terminal) selectionMenuPoint() fyne.Position {
	g := t.frameGeomOf()
	if g.cols > 0 {
		row, col := t.sel.start/g.cols, t.sel.start%g.cols
		vis := row - t.topLine()
		y := float32(g.padY) + float32(vis)*float32(g.cellH) -
			float32(g.cellH)
		if y < 0 {
			y = 0
		}
		x := float32(g.padX) + float32(col)*float32(g.cellW)
		scale := t.scale
		if scale <= 0 {
			scale = 1
		}
		return fyne.NewPos(x/float32(scale), y/float32(scale))
	}
	return t.pressPos
}

// tapTouchSelection обрабатывает короткий тап в режиме выделения: тап по
// выделению/ручке - снова меню, тап вне - выход (SPEC-TOUCH T4.6).
func (t *Terminal) tapTouchSelection(p fyne.Position) {
	if !t.selMode {
		return
	}
	if t.touchSelectionHit(p) != handleNone || t.selectionContains(p) {
		t.showTouchSelectionMenu()
		return
	}
	t.exitSelection()
}

// InTouchSelection сообщает, что включён режим выделения пальцем.
func (t *Terminal) InTouchSelection() bool { return t.selMode }

// ExitTouchSelection выходит из режима выделения (для приложения: Esc,
// смена листа, закрытие overlay).
func (t *Terminal) ExitTouchSelection() {
	if t.selMode {
		t.exitSelection()
	}
}

// touchSelectionHit возвращает ручку под точкой (или handleNone).
//
// Хит-зоны ручек БОЛЬШИЕ (SelectionHandleHit = 22 px, тап-цель 44 px) и
// могут перекрываться у короткого выделения, поэтому выбирается БЛИЖАЙШАЯ
// ручка, а не первая подходящая: иначе у пустого/короткого выделения
// «конец» было бы невозможно взять (замечание 2026.11.25).
func (t *Terminal) touchSelectionHit(pos fyne.Position) handleKind {
	if !t.selMode || !t.sel.active {
		return handleNone
	}
	g := t.frameGeomOf()
	scale := t.scale
	if scale <= 0 {
		scale = 1
	}
	best, bestDist := handleNone, math.MaxFloat64
	for _, h := range []struct {
		kind  handleKind
		idx   int
		atEnd bool
	}{
		{handleStart, t.sel.start, false},
		{handleEnd, t.sel.end, true},
	} {
		x, y, up, ok := selectionHandleAnchor(g, t.topLine(), h.idx, h.atEnd)
		if !ok {
			continue
		}
		r := selectionHandleRadius(g)
		cy := y + r
		if up {
			cy = y - r
		}
		cx := x / float32(scale)
		cy /= float32(scale)
		d := math.Hypot(float64(pos.X-cx), float64(pos.Y-cy))
		if d <= SelectionHandleHit && d < bestDist {
			best, bestDist = h.kind, d
		}
	}
	return best
}

// frameGeomOf собирает геометрию кадра текущего размера (для hit-test
// ручек без отрисовки).
func (t *Terminal) frameGeomOf() frameGeom {
	w, h := t.frameGeomSize()
	cols, rows := t.term.Size()
	return t.frameGeom(w, h, cols, rows)
}

// frameGeomSize возвращает пиксельный размер канвы терминала.
func (t *Terminal) frameGeomSize() (int, int) {
	sz := t.Size()
	scale := t.scale
	if scale <= 0 {
		scale = 1
	}
	return int(float64(sz.Width) * scale), int(float64(sz.Height) * scale)
}

// topLine возвращает АБСОЛЮТНЫЙ номер первой видимой строки (с учётом
// прокрутки истории). Выделение хранится в абсолютных координатах
// (posAt: ScrollbackLen()-scrollOff+y), поэтому ручки и меню обязаны
// отсчитывать видимые строки от этого значения, а не от scrollOff: иначе
// при непустой истории ручки рисовались на строках истории — ЗА экраном,
// и их не было видно (замечание пользователя 2026.11.25: «органов
// управления для смены области выделения не вижу»).
func (t *Terminal) topLine() int {
	top := t.term.ScrollbackLen() - t.scrollOff
	if top < 0 {
		top = 0
	}
	return top
}

// selectionHandleAnchor возвращает точку крепления ручки (px кадра):
// x - граница выделения, y - край строки (низ или верх, см. up).
//
// Когда выделение у НИЖНЕГО края видимой области, ручка рисуется НАД
// строкой: иначе она ушла бы за край терминала (или под экранную
// клавиатуру) и её было бы не видно — именно это и означает «органов
// управления для смены области выделения не вижу» (замечание
// пользователя 2026.11.25).
func selectionHandleAnchor(g frameGeom, topLine, idx int, atEnd bool) (x, y float32, up bool, ok bool) {
	if g.cols <= 0 || idx < 0 {
		return 0, 0, false, false
	}
	row, col := idx/g.cols, idx%g.cols
	vis := row - topLine
	if vis < 0 || vis >= g.rows {
		return 0, 0, false, false
	}
	x = float32(g.padX) + float32(col)*float32(g.cellW)
	if atEnd {
		x += float32(g.cellW)
	}
	// Кружок ручки не должен вылезать за край кадра: у границы выделения
	// на первой/последней колонке половина ручки иначе обрезалась.
	r := selectionHandleRadius(g)
	if x-r < 0 {
		x = r
	}
	if x+r > float32(g.w) {
		x = float32(g.w) - r
	}
	up = vis >= g.rows-1
	if up {
		y = float32(g.padY) + float32(vis)*float32(g.cellH)
	} else {
		y = float32(g.padY) + float32(vis+1)*float32(g.cellH)
	}
	return x, y, up, true
}

// selectionHandleRadius - видимый радиус кружка ручки (px кадра).
//
// Кружок крупный намеренно (8..16 px): по нему видно, что выделение можно
// менять, и по нему легко попасть пальцем (хит-зона ещё больше -
// SelectionHandleHit).
func selectionHandleRadius(g frameGeom) float32 {
	r := float32(g.cellH) * 0.45
	if r < selectionHandleMin {
		r = selectionHandleMin
	}
	if r > selectionHandleMax {
		r = selectionHandleMax
	}
	return r
}

// selectionHandleRects возвращает прямоугольники накладок ручек (px кадра)
// и признак их видимости. Ручки рисуются ТОЛЬКО в режиме выделения.
func (t *Terminal) selectionHandleRects(g frameGeom) (start, end image.Rectangle,
	startOn, endOn bool) {
	if !t.selMode || !t.sel.active || g.cellH < 1 {
		return image.Rectangle{}, image.Rectangle{}, false, false
	}
	r := selectionHandleRadius(g)
	stem := r * 0.6
	mk := func(idx int, atEnd bool) (image.Rectangle, bool) {
		x, y, up, ok := selectionHandleAnchor(g, t.topLine(), idx, atEnd)
		if !ok {
			return image.Rectangle{}, false
		}
		// Прямоугольник включает ножку и запас 2 px под контур кружка.
		minX := int(math.Floor(float64(x - r - 2)))
		maxX := int(math.Ceil(float64(x + r + 2)))
		minY, maxY := 0, 0
		if up {
			minY = int(math.Floor(float64(y - stem - 2*r - 2)))
			maxY = int(math.Ceil(float64(y)))
		} else {
			minY = int(math.Floor(float64(y)))
			maxY = int(math.Ceil(float64(y + stem + 2*r + 2)))
		}
		if maxX <= minX || maxY <= minY {
			return image.Rectangle{}, false
		}
		return image.Rect(minX, minY, maxX, maxY), true
	}
	start, startOn = mk(t.sel.start, false)
	end, endOn = mk(t.sel.end, true)
	if debugOn() {
		debugf("selection: sel=%d..%d top=%d cell=%.1fx%.1f "+
			"pad=%.0f,%.0f rows=%d scale=%.2f start=%v end=%v",
			t.sel.start, t.sel.end, t.topLine(), g.cellW, g.cellH,
			g.padX, g.padY, g.rows, t.scale, start, end)
	}
	// Пустое выделение - одна ручка (конец), чтобы не рисовать две в
	// одной точке.
	if t.sel.start == t.sel.end {
		startOn = false
	}
	return start, end, startOn, endOn
}

// drawSelectionHandles рисует ручки поверх кадра (после текста/курсора).
//
// Кружок рисуется с контуром цвета фона: он виден и на светлой, и на
// тёмной теме, и не сливается с выделением.
func (t *Terminal) drawSelectionHandles(img *image.RGBA, g frameGeom) {
	start, end, startOn, endOn := t.selectionHandleRects(g)
	col := t.cfg.Theme.Cursor
	if col.A == 0 {
		col = t.cfg.Theme.Foreground
	}
	outline := t.cfg.Theme.Background
	r := selectionHandleRadius(g)
	stem := r * 0.6
	draw := func(rect image.Rectangle, idx int, atEnd bool) {
		if rect.Empty() {
			return
		}
		x, y, up, ok := selectionHandleAnchor(g, t.topLine(), idx, atEnd)
		if !ok {
			return
		}
		cx := int(math.Round(float64(x)))
		var cy int
		if up {
			cy = int(math.Round(float64(y - stem - r)))
		} else {
			cy = int(math.Round(float64(y + stem + r)))
		}
		// Ножка от строки к кружку.
		if up {
			t.fillRect(img, image.Rect(cx, cy+int(r),
				cx+1, int(math.Round(float64(y)))), col)
		} else {
			t.fillRect(img, image.Rect(cx, int(math.Round(float64(y))),
				cx+1, cy-int(r)), col)
		}
		fillCircle(img, cx, cy, int(math.Round(float64(r)))+2, outline)
		fillCircle(img, cx, cy, int(math.Round(float64(r))), col)
	}
	if startOn {
		draw(start, t.sel.start, false)
	}
	if endOn {
		draw(end, t.sel.end, true)
	}
}

// fillCircle заливает круг радиусом r (в пикселях кадра) цветом col.
// Небольшой радиус (до ~18 px): стоимость накладки ничтожна по сравнению
// с кадром и не влияет на «тихий» кадр (накладки рисуются только в режиме
// выделения).
func fillCircle(img *image.RGBA, cx, cy, r int, col color.RGBA) {
	if img == nil || r <= 0 {
		return
	}
	b := img.Bounds()
	r2 := r * r
	for y := cy - r; y <= cy+r; y++ {
		for x := cx - r; x <= cx+r; x++ {
			dx, dy := x-cx, y-cy
			if dx*dx+dy*dy > r2 {
				continue
			}
			if x < b.Min.X || x >= b.Max.X || y < b.Min.Y || y >= b.Max.Y {
				continue
			}
			img.SetRGBA(x, y, col)
		}
	}
}

// EOF: "touchselect.go"
