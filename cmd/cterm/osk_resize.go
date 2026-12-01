// File: "osk_resize.go"

//go:build gui

/*
Ручка изменения высоты экранной клавиатуры (SPEC L6d, SPEC-MOBILE M5.2d).

Верхняя граница OSK — draggable-полоса, как граница плитки: тянем вверх/
вниз, меняется key-scale (высота клавиш), окно НЕ меняется. Ограничения:
min/max панели и не более ПОЛОВИНЫ высоты окна (баг 0173); терминалу
всегда остаётся его MinSize. Источник истины один — key-scale, как у
Ctrl+Alt±/сброса; по отпускании состояние пишется в osk.json.

Ручка и оболочка живут в cmd/cterm (не в pkg/fyneosk): пакет клавиатуры
не должен знать про приложение/overlay; его ведёт отдельный агент.
*/
package main

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/azorg/cterm/pkg/fyneosk"
)

// oskResizeHandleHeight - видимая/hit-area высота полосы (px).
// Минимально разумная: 8 px скрадывали строку терминала; 4 px оставляют
// ручку доступной мышью, но не создают заметного зазора.
const oskResizeHandleHeight float32 = 4

// oskHalfScreen - максимальная доля высоты окна, которую может занять
// панель клавиатуры (SPEC L6d/баг 0173).
const oskHalfScreen float32 = 0.5

// oskHalfHeight возвращает половину высоты окна; 0 - размер окна ещё
// неизвестен. До первого кадра канва отдаёт 0 или 1 px, и «половина» в
// 0.5 px превращала клавиатуру в minKeyScale: при старте в --mobile после
// `--reset` она выглядела сжатой по вертикали (баг 0193). Та же природа,
// что у защиты oskFitScale от вырожденной высоты (баг 0185).
func oskHalfHeight(h float32) float32 {
	if h <= 1 {
		return 0
	}
	return h * oskHalfScreen
}

// oskMaxHeight возвращает предел высоты панели: половина окна, но не
// меньше нуля. Для nil/неразложенного окна 0 - ограничение неизвестно.
func oskMaxHeight(win fyne.Window) float32 {
	if win == nil || win.Canvas() == nil {
		return 0
	}
	return oskHalfHeight(win.Canvas().Size().Height)
}

// oskEffectiveScale возвращает действующий масштаб высоты клавиш: явный
// key-scale, а в авто-режиме (KeyScale()==0) - эквивалентный масштаб
// текущей высоты ряда. 0 - вычислить нельзя (ширина панели неизвестна).
//
// Нужен везде, где масштаб переводится в пиксели: StepKeyScale так делает
// изначально, а ручка высоты брала «сырой» KeyScale()==0 и любой сдвиг
// отдавала в SetKeyScale -> минимум (баг 0192).
func oskEffectiveScale(p *fyneosk.Panel) float32 {
	if p == nil {
		return 0
	}
	if cur := fyneosk.KeyScale(); cur > 0 {
		return cur
	}
	w := p.Size().Width
	if w <= 0 {
		w = p.MinSize().Width
	}
	row, _ := fyneosk.RowHeights()
	if w <= 0 || row <= 0 {
		return 0
	}
	return row / (w / 11)
}

// oskExpandedRows — число рядов полностью раскрытой клавиатуры
// (compact 5, full 6). В свёрнутом виде Panel.MinSize показывает только
// один ряд, поэтому ограничения по высоте нельзя считать по текущему
// MinSize: иначе свёрнутую клавиатуру можно раздуть так, что после
// раскрытия она не влезет (баг 0183/новое замечание 2026.11.25).
func oskExpandedRows(p *fyneosk.Panel) float32 {
	if p == nil {
		return 0
	}
	if p.Compact() {
		return 5
	}
	return 6
}

// oskCurrentRows — сколько рядов реально в текущем MinSize.
func oskCurrentRows(p *fyneosk.Panel) float32 {
	if p == nil {
		return 0
	}
	if p.Collapsed() {
		return 1
	}
	return oskExpandedRows(p)
}

// oskExpandedHeight — высота панели, если её раскрыть при текущем
// key-scale (даже когда сейчас она свёрнута).
func oskExpandedHeight(p *fyneosk.Panel) float32 {
	if p == nil {
		return 0
	}
	rows := oskCurrentRows(p)
	maxRows := oskExpandedRows(p)
	if rows <= 0 || maxRows <= 0 {
		return 0
	}
	return p.MinSize().Height / rows * maxRows
}

// oskScaleForHeight возвращает key-scale, при котором MinSize панели
// равен maxH. Для keyScale=0 (авто) база берётся из RowHeights/ширины.
// 0 - вычислить нельзя (панель без ширины/строк).
func oskScaleForHeight(p *fyneosk.Panel, maxH float32) float32 {
	if p == nil || maxH <= 0 {
		return 0
	}
	cur := fyneosk.KeyScale()
	h := p.MinSize().Height
	if h <= 0 {
		return 0
	}
	// MinSize панели зависит от её ШИРИНЫ (высота клавиши = ширина/11 *
	// key-scale). Пока ширина неизвестна (до первой раскладки), MinSize
	// отдаёт базовую высоту рядов, не связанную с key-scale, и любой
	// предел получается мусорным (баг 0193: на старте в --mobile выходило
	// 0.0016 и клавиатура схлопывалась в minKeyScale).
	if p.Size().Width <= 1 && p.ScaleWidth() <= 1 {
		return 0
	}
	rows := oskCurrentRows(p)
	maxRows := oskExpandedRows(p)
	if rows <= 0 || maxRows <= 0 {
		return 0
	}
	// h — высота текущего (возможно, свёрнутого) вида. На один ряд:
	unit := h / rows
	// Ограничиваем так, чтобы РАСКРЫТАЯ клавиатура (maxRows) влезла в maxH.
	if cur <= 0 {
		// Авто: масштаб на один ряд из RowHeights/ширины.
		w := p.Size().Width
		if w <= 0 {
			w = p.MinSize().Width
		}
		row, _ := fyneosk.RowHeights()
		if w <= 0 || row <= 0 {
			return 0
		}
		cur = row / (w / 11)
		// h/rows уже отражает rowH (для авто).
	}
	if cur <= 0 || unit <= 0 {
		return 0
	}
	// unit — высота одного ряда при текущем cur; пересчёт на maxRows
	// и масштаб, при котором раскрытая панель ровно maxH:
	// h/rows/cur * maxRows * newScale = maxH.
	return maxH * cur * rows / (p.MinSize().Height * maxRows)
}

// oskClampScale ограничивает явный key-scale половиной высоты окна.
// Возвращает исходное значение, если ограничение неизвестно. Нижнюю
// границу (minKeyScale) проверяет fyneosk.SetKeyScale.
func oskClampScale(p *fyneosk.Panel, scale, maxH float32) float32 {
	if p == nil || scale <= 0 {
		return scale
	}
	if limit := oskScaleForHeight(p, maxH); limit > 0 && scale > limit {
		return limit
	}
	return scale
}

// oskClampAutoScale ограничивает АВТО-режим (keyScale=0), если его
// фактическая высота уже больше половины окна. Возвращает (0,false),
// если ограничение не нужно/неизвестно. Явно заданный пользователем
// масштаб сюда не передаётся: он имеет право быть больше половины.
func oskClampAutoScale(p *fyneosk.Panel, maxH float32) (float32, bool) {
	if p == nil || maxH <= 0 || fyneosk.KeyScale() != 0 {
		return 0, false
	}
	if oskExpandedHeight(p) <= maxH+1 {
		return 0, false
	}
	lim := oskScaleForHeight(p, maxH)
	if lim <= 0 {
		return 0, false
	}
	return lim, true
}

// oskClampForWindow применяет политику: АВТО-высота ограничивается
// половиной окна, ручной выбор пользователя — нет. Возвращает новый
// key-scale и true, если его надо применить.
func oskClampForWindow(p *fyneosk.Panel, maxH float32, manual bool) (float32, bool) {
	if p == nil || maxH <= 0 || manual {
		return 0, false
	}
	if cur := fyneosk.KeyScale(); cur > 0 {
		if lim := oskClampScale(p, cur, maxH); lim < cur {
			return lim, true
		}
		return 0, false
	}
	return oskClampAutoScale(p, maxH)
}

// oskFitScale уменьшает клавиатуру, если она физически не помещается в
// окно (например, окно уменьшили по высоте). Возвращает (0,false), если
// всё помещается. Это жёсткая граница окна, а не «половина»: ручной
// размер пользователя ограничен только тем, что вообще влезает.
func oskFitScale(p *fyneosk.Panel, maxTotal float32) (float32, bool) {
	if p == nil || maxTotal <= 1 || p.Size().Width <= 1 {
		return 0, false
	}
	if oskExpandedHeight(p) <= maxTotal+1 {
		return 0, false
	}
	lim := oskScaleForHeight(p, maxTotal)
	if lim <= 0 {
		return 0, false
	}
	return lim, true
}

// oskScaleUnit - сколько пикселей высоты панели даёт единица key-scale
// (для перевода dy мыши в масштаб). 0 - вычислить нельзя.
func oskScaleUnit(p *fyneosk.Panel) float32 {
	if p == nil {
		return 0
	}
	cur := oskEffectiveScale(p)
	h := p.MinSize().Height
	if cur <= 0 || h <= 0 {
		return 0
	}
	return h / cur
}

// oskResizeHandle - полоса над панелью OSK. Реализует fyne.Draggable и
// desktop.Cursorable; drag вверх увеличивает высоту, вниз уменьшает.
type oskResizeHandle struct {
	widget.BaseWidget

	panel   *fyneosk.Panel
	onScale func(float32)
	onReset func()
	onDone  func()

	bg       *canvas.Rectangle
	hover    bool
	dragging bool
	dragDY   float32
	startSc  float32
	unit     float32
	last     time.Time
}

func newOSKResizeHandle(panel *fyneosk.Panel, onScale func(float32), onReset, onDone func()) *oskResizeHandle {
	h := &oskResizeHandle{panel: panel, onScale: onScale, onReset: onReset, onDone: onDone}
	h.bg = canvas.NewRectangle(theme.SeparatorColor())
	h.ExtendBaseWidget(h)
	return h
}

// CreateRenderer реализует fyne.Widget.
func (h *oskResizeHandle) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(h.bg)
}

// MinSize задаёт высоту полосы; ширина - родительская.
func (h *oskResizeHandle) MinSize() fyne.Size {
	return fyne.NewSize(0, oskResizeHandleHeight)
}

// Cursor реализует desktop.Cursorable.
func (h *oskResizeHandle) Cursor() desktop.Cursor { return desktop.VResizeCursor }

// MouseIn/MouseOut реализуют desktop.Hoverable: подсветка при наведении.
func (h *oskResizeHandle) MouseIn(*desktop.MouseEvent) {
	h.hover = true
	h.refreshColor()
}

func (h *oskResizeHandle) MouseOut() {
	h.hover = false
	h.refreshColor()
}

func (h *oskResizeHandle) refreshColor() {
	if h.bg == nil {
		return
	}
	if h.hover || h.dragging {
		h.bg.FillColor = theme.PrimaryColor()
	} else {
		h.bg.FillColor = theme.SeparatorColor()
	}
	h.bg.Refresh()
}

// Dragged реализует fyne.Draggable: первый вызов запоминает стартовую
// точку/масштаб, дальше переводит dy в key-scale. Окно не меняется.
func (h *oskResizeHandle) Dragged(ev *fyne.DragEvent) {
	if h == nil || ev == nil || h.onScale == nil || h.panel == nil {
		return
	}
	if !h.dragging {
		h.dragging = true
		h.hover = true
		h.dragDY = 0
		h.startSc = oskEffectiveScale(h.panel)
		h.unit = oskScaleUnit(h.panel)
		h.refreshColor()
	}
	if h.unit <= 0 || h.startSc <= 0 {
		return
	}
	// Приращение берём из ev.Dragged, а не из абсолютной ev.Position:
	// когда панель меняет высоту, ручка уезжает вместе с ней, и Fyne
	// компенсирует сдвиг объекта в Position (позиция «дёргается»).
	// Delta приходит от драйвера и от положения объекта не зависит.
	h.dragDY -= ev.Dragged.DY
	// Не перестраивать панель на каждый пиксель: не чаще ~60 Гц.
	// Пропущенные события не теряются: они уже в h.dragDY.
	now := time.Now()
	if !h.last.IsZero() && now.Sub(h.last) < 16*time.Millisecond {
		return
	}
	h.last = now
	// Положительный dy (палец/мышь вверх) увеличивает высоту клавиш.
	sc := h.startSc + h.dragDY/h.unit
	if sc < 0.1 {
		sc = 0.1
	}
	h.onScale(sc)
}

// DragEnd реализует fyne.Draggable: сохранить состояние и снять подсветку.
func (h *oskResizeHandle) DragEnd() {
	if !h.dragging {
		return
	}
	h.dragging = false
	h.hover = false
	h.refreshColor()
	if h.onDone != nil {
		h.onDone()
	}
}

// DoubleTapped реализует fyne.DoubleTappable: двойной клик по ручке —
// сброс к умолчанию режима (как Ctrl+Alt+0, SPEC L6d).
func (h *oskResizeHandle) DoubleTapped(*fyne.PointEvent) {
	if h.onReset != nil {
		h.onReset()
	}
}

// resetOSKKeyScaleClamped сбрасывает масштаб к умолчанию режима и
// дополнительно ограничивает его половиной высоты окна (баг 0173).
// Возвращает фактический key-scale.
func resetOSKKeyScaleClamped(p *fyneosk.Panel, mobile bool, maxH float32) float32 {
	resetOSKKeyScale(p, mobile)
	if p == nil {
		return 0
	}
	if cur := fyneosk.KeyScale(); cur > 0 {
		if lim := oskClampScale(p, cur, maxH); lim < cur {
			p.SetKeyScale(lim)
		}
	}
	return fyneosk.KeyScale()
}

// newOSKShell собирает нижний слой OSK: ручка сверху, панель под ней.
// MinSize оболочки = ручка + панель; overlay/applyOSKKeyScale используют
// её как единую высоту.
func newOSKShell(panel *fyneosk.Panel, onScale func(float32), onReset, onDone func()) *fyne.Container {
	handle := newOSKResizeHandle(panel, onScale, onReset, onDone)
	return container.NewVBox(handle, panel)
}

// EOF: "osk_resize.go"
