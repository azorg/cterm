// File: "helpview.go"

//go:build gui

package main

/*
Встроенное руководство как ВЫДЕЛЯЕМЫЙ текст с ручками (SPEC-TOUCH P5).

Зачем своя сетка, а не widget.Label: Fyne не даёт программе задавать
ГРАНИЦЫ выделения (у Label есть только SelectedText), поэтому «две ручки
начала/конца», как в Android и в терминале, у Label сделать нельзя.

Поэтому руководство рисуется МОНОШИРИННОЙ СЕТКОЙ (как less/man в
терминале): строка = набор знаков фиксированной ширины, выделение =
(строка, колонка), ручки = границы клеток. Геометрия точная по
построению, перенос строк считаем сами (по словам), поэтому ручки всегда
попадают на текст. Таблицы и примеры команд в моноширинном шрифте
выглядят ровно так, как набраны в markdown.

Жесты (SPEC-TOUCH T4/T5):
  - протяжка (вне режима выделения) листает руководство;
  - длинное нажатие 500 мс — слово под пальцем, режим выделения, ручки,
    панель действий (колбэк приложения);
  - протяжка в режиме выделения — расширяет диапазон;
  - ручка тянется пальцем/мышью (хит-зона 22 px), вторая не двигается;
  - тап вне выделения — выход, тап внутри — снова панель;
  - двойной тап — слово, тройной — строка (как в терминале).
*/

import (
	"math"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/azorg/cterm/pkg/fynemd"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/clipperhouse/displaywidth"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Параметры выделения в руководстве.
const (
	// helpLongPress — удержание, включающее режим выделения.
	helpLongPress = 500 * time.Millisecond
	// helpLongSlop — допустимое движение при удержании (px).
	helpLongSlop = 10.0
	// helpHandleHit — радиус хит-зоны ручки (px, тап-цель 44 px).
	helpHandleHit = 22.0
	// helpPad — внутренние поля текста (px).
	helpPad = 8.0
	// helpHandleR — видимый радиус ручки (px).
	helpHandleR = 9.0
	// helpBlockGap — пустая строка между блоками (px).
	helpBlockGap = 10.0
)

// helpBoundary связывает индекс графемы со смещениями в строке и сетке.
type helpBoundary struct{ offset, cell int }

// helpGrid содержит и правую границу последней графемы.
func helpGrid(text string) []helpBoundary {
	grid := make([]helpBoundary, 1, utf8.RuneCountInString(text)+1)
	var end helpBoundary
	g := displaywidth.StringGraphemes(text)
	for g.Next() {
		end.offset += len(g.Value())
		end.cell += g.Width()
		grid = append(grid, end)
	}
	return grid
}

// helpLine — строка руководства после переноса (моноширинная сетка).
type helpLine struct {
	text   string
	style  fyne.TextStyle
	size   float32        // кегль
	cellW  float32        // ширина знака (моноширинного)
	lineH  float32        // высота строки (включая межстрочный интервал)
	y      float32        // верх строки в координатах виджета
	cols   int            // графем в строке
	grid   []helpBoundary // границы графем в байтах и клетках
	start  int            // линейный индекс первой графемы (для выделения)
	height float32        // высота строки без интервала (для прямоугольника)
}

// helpSel — выделение в линейных индексах графем (по всем строкам).
type helpSel struct {
	active     bool
	start, end int
}

// helpHandleKind — какую границу тянет палец.
type helpHandleKind int

const (
	helpHandleNone helpHandleKind = iota
	helpHandleStart
	helpHandleEnd
)

// helpBody — выделяемое представление руководства (см. шапку файла).
type helpBody struct {
	widget.BaseWidget

	md    string
	doc   *fynemd.Document
	lines []helpLine
	width float32

	// scroll листает внешний container.Scroll (шаг - WheelScrollLines строк
	// на щелчок колеса, см. Scrolled); touch - мобильное поведение
	// (протяжка листает, удержание выделяет).
	scroll func(dy float64)
	touch  bool
	// onMenu показывает панель действий у точки (приложение);
	// onSel сообщает о включении/выключении режима выделения.
	onMenu func(fyne.Position)
	onSel  func(active bool)

	sel    helpSel
	mode   bool
	handle helpHandleKind

	press    fyne.Position
	moved    bool
	longDone bool
	timer    *time.Timer

	lastTap  time.Time
	lastPos  fyne.Position
	tapCount int

	// wheelAcc - накопитель колеса в строках текста (дробный остаток
	// плавного колеса/тачпада): один щелчок - WheelScrollLines строк
	// (баг 0215, см. fyneterm.WheelLines).
	wheelAcc float64
}

// Ассерты интерфейсов Fyne.
var (
	_ fyne.Widget            = (*helpBody)(nil)
	_ fyne.Scrollable        = (*helpBody)(nil)
	_ desktop.Mouseable      = (*helpBody)(nil)
	_ fyne.Draggable         = (*helpBody)(nil)
	_ fyne.Tappable          = (*helpBody)(nil)
	_ fyne.SecondaryTappable = (*helpBody)(nil)
)

// newHelpBody собирает руководство для ОТДЕЛЬНОГО окна (десктоп):
// протяжка мышью выделяет текст (как в обычных окнах).
func newHelpBody(md string, scroll func(dy float64)) *helpBody {
	return newHelpBodyMode(md, scroll, false, nil)
}

// newHelpBodyTouch собирает руководство для ВСТРОЕННОГО окна (мобильный
// режим): протяжка листает, длинное нажатие включает выделение и
// показывает панель действий через onMenu.
func newHelpBodyTouch(md string, scroll func(dy float64),
	onMenu func(fyne.Position)) *helpBody {
	return newHelpBodyMode(md, scroll, true, onMenu)
}

// newHelpBodyMode создаёт представление с нужным поведением жестов.
func newHelpBodyMode(md string, scroll func(dy float64), touch bool,
	onMenu func(fyne.Position)) *helpBody {

	h := &helpBody{md: md, doc: fynemd.Parse(md), scroll: scroll,
		touch: touch, onMenu: onMenu}
	h.ExtendBaseWidget(h)
	return h
}

// SelectedText возвращает выделенный текст (строки разделены "\n").
func (h *helpBody) SelectedText() string {
	if h == nil || !h.sel.active {
		return ""
	}
	start, end := h.sel.start, h.sel.end
	if start > end {
		start, end = end, start
	}
	var b strings.Builder
	for i, line := range h.lines {
		from, to := line.start, line.start+line.cols-1
		if to < start || from > end {
			continue
		}
		if from < start {
			from = start
		}
		if to > end {
			to = end
		}
		if from > to {
			continue
		}
		a, z := from-line.start, to-line.start+1
		b.WriteString(line.text[line.grid[a].offset:line.grid[z].offset])
		if i < len(h.lines)-1 {
			b.WriteByte('\n')
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

// InSelection сообщает, включён ли режим выделения (видны ручки).
func (h *helpBody) InSelection() bool { return h != nil && h.mode }

// ExitSelection выключает режим выделения (панель, Esc, выход из справки).
func (h *helpBody) ExitSelection() {
	if h == nil {
		return
	}
	h.cancelLongPress()
	h.mode = false
	h.handle = helpHandleNone
	h.sel.active = false
	if h.onSel != nil {
		h.onSel(false)
	}
	h.Refresh()
}

// notifySel сообщает приложению о включении режима выделения.
func (h *helpBody) notifySel(active bool) {
	if h.onSel != nil {
		h.onSel(active)
	}
}

// Scrolled реализует fyne.Scrollable: колесо листает руководство на
// fyneterm.WheelScrollLines СТРОК текста за щелчок - тот же шаг, что у
// терминала и у xfce4-terminal (баг 0215). Дельта колеса приходит в
// «пиксельных» единицах Fyne (щелчок = fyneterm.WheelNotch), поэтому она
// переводится в строки через fyneterm.WheelLines, а не умножается на
// магический коэффициент: раньше helpWheelStep=12 давал около 300 px
// (~15 строк) на щелчок. Знак DY переводится по багу 0170: DY>0 - вверх,
// Offset.Y уменьшается.
func (h *helpBody) Scrolled(ev *fyne.ScrollEvent) {
	if h == nil || h.scroll == nil || ev == nil {
		return
	}
	lines := fyneterm.WheelLines(float64(ev.Scrolled.DY), &h.wheelAcc)
	if lines == 0 {
		return
	}
	h.scroll(-float64(lines) * float64(h.lineHeight()))
}

// lineHeight возвращает высоту СТРОКИ руководства (с межстрочным
// интервалом): по первой разложенной строке, иначе - по кеглю темы.
func (h *helpBody) lineHeight() float32 {
	if h == nil {
		return 0
	}
	for _, l := range h.lines {
		if l.lineH > 0 {
			return l.lineH
		}
	}
	return theme.Size(theme.SizeNameText) * helpLineRatio
}

// CreateRenderer реализует fyne.Widget.
func (h *helpBody) CreateRenderer() fyne.WidgetRenderer {
	return &helpBodyRenderer{body: h}
}

// layout пересобирает строки под заданную ширину (кэшируется по ширине).
func (h *helpBody) layout(width float32) {
	if h == nil || width <= 0 {
		return
	}
	if h.lines != nil && math.Abs(float64(width-h.width)) < 0.5 {
		return
	}
	h.width = width
	h.lines = h.buildLines(width)
}

// buildLines переводит доступную ширину в клетки и раскладывает документ
// через pkg/fynemd. Для заголовка отдельно подбирается кегль.
func (h *helpBody) buildLines(width float32) []helpLine {
	base := theme.Size(theme.SizeNameText)
	style := fyne.TextStyle{Monospace: true}
	cellW := fyne.MeasureText("M", base, style).Width
	if cellW <= 0 {
		cellW = base / 2
	}
	avail := width - 2*helpPad
	if avail < 40 {
		avail = 40
	}
	cols := int(avail / cellW)
	if cols < 16 {
		cols = 16
	}
	rendered := fynemd.Render(h.doc, cols)
	out := make([]helpLine, 0, len(rendered))
	y := float32(helpPad)
	idx := 0
	for _, l := range rendered {
		// Кегль заголовков КРУПНЕЕ базового (замечание пользователя
		// 2026.11.25: подчёркивание «ужасно», а полужирного моноширинного
		// шрифта нет в каждой теме — painter тестовой темы Fyne падает).
		// Крупный моноширинный кегль не меняет число знаков на строку,
		// поэтому колонки и ручки остаются точными; размер ограничиваем
		// так, чтобы строка гарантированно влезла в ширину.
		grid := helpGrid(l.Text)
		size := base
		switch l.Kind {
		case fynemd.LineHeading:
			scale := float32(1.15)
			switch l.Level {
			case 1:
				scale = 1.4
			case 2:
				scale = 1.25
			}
			size = base * scale
			if n := grid[len(grid)-1].cell; n > 0 {
				if maxSize := base * avail / (float32(n) * cellW); maxSize < size {
					size = maxSize
				}
			}
			if size < base {
				size = base
			}
		}
		w := fyne.MeasureText("M", size, style).Width
		if w <= 0 {
			w = cellW
			size = base
		}
		lineH := fyne.MeasureText("Mg", size, style).Height
		if lineH <= 0 {
			lineH = size * helpLineRatio
		}
		n := len(grid) - 1
		out = append(out, helpLine{text: l.Text, style: style, size: size,
			cellW: w, lineH: lineH, cols: n, grid: grid, y: y, start: idx,
			height: lineH})
		idx += n + 1 // +1: перевод строки в линейном индексе
		y += lineH
	}
	return out
}

// totalHeight возвращает высоту всего текста (для MinSize контейнера).
func (h *helpBody) totalHeight() float32 {
	if len(h.lines) == 0 {
		return helpPad * 2
	}
	last := h.lines[len(h.lines)-1]
	return last.y + last.lineH + helpPad
}

// MinSize реализует fyne.Widget: минимальная ШИРИНА — как у окна
// руководства (360), иначе длинная строка кода раздувала MinSize контента
// и Scroll, и окно не помещалось в 800x600. Перенос считаем по фактической
// ширине в Resize.
func (h *helpBody) MinSize() fyne.Size {
	if h.lines == nil {
		h.layout(HelpMinWidth)
	}
	return fyne.NewSize(HelpMinWidth, h.totalHeight())
}

// привязка к ширине контейнера: Scroll вызывает Resize контента.

// Resize реализует fyne.CanvasObject: при новой ширине пересобираем строки.
func (h *helpBody) Resize(sz fyne.Size) {
	h.BaseWidget.Resize(sz)
	h.layout(sz.Width)
}

// indexAt переводит точку виджета в линейный индекс знака.
func (h *helpBody) indexAt(p fyne.Position) int {
	if len(h.lines) == 0 {
		return 0
	}
	line := h.lineAt(p.Y)
	l := h.lines[line]
	cell := int((p.X - helpPad) / l.cellW)
	col := sort.Search(l.cols, func(i int) bool { return l.grid[i+1].cell > cell })
	return l.start + min(col, max(0, l.cols-1))
}

// lineAt возвращает индекс строки по координате Y.
func (h *helpBody) lineAt(y float32) int {
	lo, hi := 0, len(h.lines)-1
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if h.lines[mid].y <= y {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return lo
}

// lineOfIndex возвращает строку и колонку по линейному индексу.
func (h *helpBody) lineOfIndex(idx int) (line, col int) {
	if len(h.lines) == 0 {
		return 0, 0
	}
	if idx < 0 {
		idx = 0
	}
	lo, hi := 0, len(h.lines)-1
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if h.lines[mid].start <= idx {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	line = lo
	col = idx - h.lines[line].start
	if col < 0 {
		col = 0
	}
	if col > h.lines[line].cols {
		col = h.lines[line].cols
	}
	return line, col
}

// wordBounds возвращает границы слова вокруг линейного индекса.
func (h *helpBody) wordBounds(idx int) (start, end int) {
	line, col := h.lineOfIndex(idx)
	l := h.lines[line]
	if l.cols == 0 {
		return l.start, l.start
	}
	if col >= l.cols {
		col = l.cols - 1
	}
	sep := func(i int) bool {
		r, _ := utf8.DecodeRuneInString(l.text[l.grid[i].offset:])
		return r == ' ' || r == '\t' || strings.ContainsRune(".,;:!?()[]{}\"'`<>|/*-+=", r)
	}
	a, z := col, col
	if sep(col) {
		return l.start + col, l.start + col
	}
	for a > 0 && !sep(a-1) {
		a--
	}
	for z < l.cols-1 && !sep(z+1) {
		z++
	}
	return l.start + a, l.start + z
}

// selectWord выделяет слово под точкой.
func (h *helpBody) selectWord(p fyne.Position) {
	idx := h.indexAt(p)
	a, z := h.wordBounds(idx)
	if a == z && a < 0 {
		return
	}
	h.sel = helpSel{active: true, start: a, end: z}
	h.mode = true
	h.notifySel(true)
	h.Refresh()
}

// extendTo расширяет выделение до точки.
func (h *helpBody) extendTo(p fyne.Position) {
	idx := h.indexAt(p)
	if idx < h.sel.start {
		h.sel.start, h.sel.end = h.sel.end, idx
		if h.sel.end < h.sel.start {
			// диапазон развернулся: начало снова левее
			h.sel.start, h.sel.end = idx, h.sel.start
		}
	} else {
		h.sel.end = idx
	}
	h.Refresh()
}

// moveHandle двигает границу, за которую взялся палец.
func (h *helpBody) moveHandle(kind helpHandleKind, p fyne.Position) {
	idx := h.indexAt(p)
	switch kind {
	case helpHandleStart:
		if idx > h.sel.end {
			h.sel.start, h.sel.end = h.sel.end, idx
			h.handle = helpHandleEnd
			h.Refresh()
			return
		}
		h.sel.start = idx
	case helpHandleEnd:
		if idx < h.sel.start {
			h.sel.end, h.sel.start = h.sel.start, idx
			h.handle = helpHandleStart
			h.Refresh()
			return
		}
		h.sel.end = idx
	}
	h.Refresh()
}

// handleHit возвращает ручку под точкой (ближайшую в пределах хит-зоны).
func (h *helpBody) handleHit(p fyne.Position) helpHandleKind {
	if !h.mode || !h.sel.active {
		return helpHandleNone
	}
	best, dist := helpHandleNone, math.MaxFloat64
	for _, k := range []helpHandleKind{helpHandleStart, helpHandleEnd} {
		cx, cy, ok := h.handleCenter(k)
		if !ok {
			continue
		}
		d := math.Hypot(float64(p.X-cx), float64(p.Y-cy))
		if d <= helpHandleHit && d < dist {
			best, dist = k, d
		}
	}
	return best
}

// handleCenter возвращает центр кружка ручки (координаты виджета).
func (h *helpBody) handleCenter(kind helpHandleKind) (x, y float32, ok bool) {
	if len(h.lines) == 0 {
		return 0, 0, false
	}
	idx := h.sel.start
	atEnd := false
	if kind == helpHandleEnd {
		idx = h.sel.end
		atEnd = true
	}
	line, col := h.lineOfIndex(idx)
	l := h.lines[line]
	if atEnd && col < l.cols {
		col++
	}
	x = helpPad + float32(l.grid[col].cell)*l.cellW
	// У нижней строки ручка рисуется НАД строкой (как в терминале).
	if line >= len(h.lines)-1 {
		y = l.y - l.lineH*0.25
	} else {
		y = l.y + l.lineH*0.95
	}
	if x-helpHandleR < 0 {
		x = helpHandleR
	}
	if x+helpHandleR > h.Size().Width {
		x = h.Size().Width - helpHandleR
	}
	return x, y, true
}

// armLongPress взводит ожидание удержания (только мобильный режим).
func (h *helpBody) armLongPress(p fyne.Position) {
	h.cancelLongPress()
	h.press = p
	h.moved = false
	h.longDone = false
	pos := p
	h.timer = time.AfterFunc(helpLongPress, func() {
		fyne.Do(func() { h.longPressFire(pos) })
	})
}

// cancelLongPress отменяет ожидание удержания.
func (h *helpBody) cancelLongPress() {
	if h != nil && h.timer != nil {
		h.timer.Stop()
		h.timer = nil
	}
}

// longPressFire включает режим выделения со словом под пальцем.
func (h *helpBody) longPressFire(p fyne.Position) {
	h.timer = nil
	if h.moved {
		return
	}
	h.longDone = true
	h.selectWord(p)
	if h.onMenu != nil {
		h.onMenu(p)
	}
}

// noteMove отмечает движение сверх порога удержания.
func (h *helpBody) noteMove(p fyne.Position) {
	if h.moved {
		return
	}
	if math.Hypot(float64(p.X-h.press.X), float64(p.Y-h.press.Y)) <= helpLongSlop {
		return
	}
	h.moved = true
	h.cancelLongPress()
}

// MouseDown реализует desktop.Mouseable.
func (h *helpBody) MouseDown(ev *desktop.MouseEvent) {
	if ev == nil {
		return
	}
	if k := h.handleHit(ev.Position); k != helpHandleNone {
		h.handle = k
		h.press = ev.Position
		h.moved = false
		h.longDone = true
		return
	}
	h.handle = helpHandleNone
	if h.touch {
		h.armLongPress(ev.Position)
		return
	}
	// Десктоп: протяжка мышью выделяет текст (как в окнах терминала).
	idx := h.indexAt(ev.Position)
	h.sel = helpSel{active: true, start: idx, end: idx}
	h.mode = true
	h.press = ev.Position
	h.moved = false
	h.notifySel(true)
	h.Refresh()
}

// MouseUp реализует desktop.Mouseable.
func (h *helpBody) MouseUp(ev *desktop.MouseEvent) {
	if h == nil {
		return
	}
	h.cancelLongPress()
	if h.handle != helpHandleNone {
		h.handle = helpHandleNone
		if h.onMenu != nil {
			x, y, ok := h.handleCenter(helpHandleEnd)
			if !ok {
				x, y = ev.Position.X, ev.Position.Y
			}
			h.onMenu(fyne.NewPos(x, y))
		}
		return
	}
}

// Dragged реализует fyne.Draggable.
func (h *helpBody) Dragged(ev *fyne.DragEvent) {
	if ev == nil {
		return
	}
	if h.handle != helpHandleNone {
		h.moveHandle(h.handle, ev.Position)
		h.noteMove(ev.Position)
		return
	}
	if h.mode && h.sel.active {
		h.noteMove(ev.Position)
		h.extendTo(ev.Position)
		return
	}
	if h.touch {
		h.noteMove(ev.Position)
		if h.scroll != nil {
			h.scroll(-float64(ev.Dragged.DY))
		}
		return
	}
	// Десктоп: протяжка = выделение.
	h.noteMove(ev.Position)
	h.extendTo(ev.Position)
}

// DragEnd реализует fyne.Draggable.
//
// В мобильном режиме панель действий показывает удержание (T4.1) и тап по
// выделению (T4.6), а протяжка там листает/расширяет. В ОКНЕ справки
// (мышь, не тач) выделение ведёт себя как в обычном десктопном окне:
// подсветка остаётся, ручек и плавающей панели нет, копирование -
// Ctrl+C/Ctrl+Insert или правая кнопка (баг 0234: прежде окно показывало
// планшетные ручки и панель «Копировать/Копировать всё/Отмена»).
func (h *helpBody) DragEnd() {
	if h == nil {
		return
	}
	h.cancelLongPress()
	if h.handle != helpHandleNone {
		h.handle = helpHandleNone
	}
	if h.touch && h.mode && h.sel.active && h.onMenu != nil {
		if x, y, ok := h.handleCenter(helpHandleEnd); ok {
			h.onMenu(fyne.NewPos(x, y))
		}
	}
}

// Tapped реализует fyne.Tappable: двойной тап — слово, тройной — строка.
//
// В ОКНЕ справки (мышь) одиночный клик снимает выделение - как в любом
// обычном окне и в терминале; ручек и панели там нет (баг 0234). В
// планшетном режиме тап внутри выделения показывает панель действий, тап
// вне - выходит из режима (SPEC-TOUCH T4.6).
func (h *helpBody) Tapped(ev *fyne.PointEvent) {
	if ev == nil {
		return
	}
	count := 1
	if !h.lastTap.IsZero() && time.Since(h.lastTap) <= 400*time.Millisecond &&
		math.Hypot(float64(ev.Position.X-h.lastPos.X),
			float64(ev.Position.Y-h.lastPos.Y)) <= 4 {
		count = h.tapCount + 1
	}
	h.lastTap, h.lastPos, h.tapCount = time.Now(), ev.Position, count
	if h.touch && h.mode && h.sel.active && h.handle == helpHandleNone {
		idx := h.indexAt(ev.Position)
		if idx >= h.sel.start && idx <= h.sel.end {
			if h.onMenu != nil {
				h.onMenu(ev.Position)
			}
			return
		}
		h.ExitSelection()
		return
	}
	if count == 2 {
		h.selectWord(ev.Position)
		return
	}
	if count >= 3 {
		h.tapCount = 0
		idx := h.indexAt(ev.Position)
		line, _ := h.lineOfIndex(idx)
		l := h.lines[line]
		h.sel = helpSel{active: true, start: l.start,
			end: l.start + l.cols - 1}
		h.mode = true
		h.notifySel(true)
		h.Refresh()
		return
	}
	if !h.touch {
		// Одиночный клик мышью: снять выделение, не оставляя плашку на
		// одном знаке (раньше оставалось выделение символа с ручками).
		h.ExitSelection()
	}
}

// TappedSecondary реализует fyne.SecondaryTappable: правая кнопка мыши в
// ОКНЕ справки открывает меню «Копировать / Копировать всё» (десктопный
// путь копирования, баг 0234); в планшетном режиме - панель действий.
func (h *helpBody) TappedSecondary(ev *fyne.PointEvent) {
	if h == nil || ev == nil {
		return
	}
	if h.touch {
		if h.onMenu != nil {
			h.onMenu(ev.Position)
		}
		return
	}
	app := fyne.CurrentApp()
	if app == nil || app.Driver() == nil {
		return
	}
	c := app.Driver().CanvasForObject(h)
	if c == nil {
		return
	}
	items := []*fyne.MenuItem{
		fyne.NewMenuItem(lang.L("Copy"), func() { h.copyToClipboard(false) }),
		fyne.NewMenuItem(lang.L("Copy All"),
			func() { h.copyToClipboard(true) }),
	}
	widget.ShowPopUpMenuAtPosition(fyne.NewMenu("", items...), c,
		ev.AbsolutePosition)
}

// copyToClipboard кладёт в CLIPBOARD выделение (или всё руководство).
func (h *helpBody) copyToClipboard(all bool) {
	text := ""
	if h != nil {
		if all {
			text = h.md
		} else {
			text = h.SelectedText()
		}
	}
	if text == "" {
		return
	}
	if app := fyne.CurrentApp(); app != nil && app.Clipboard() != nil {
		app.Clipboard().SetContent(text)
	}
}

// helpBodyRenderer рисует строки руководства, подсветку и ручки.
type helpBodyRenderer struct {
	body  *helpBody
	texts []*canvas.Text
	bgs   []*canvas.Rectangle
	h     [2]*canvas.Circle
	stem  [2]*canvas.Line
	objs  []fyne.CanvasObject
}

// Layout реализует fyne.WidgetRenderer.
func (r *helpBodyRenderer) Layout(size fyne.Size) {
	r.body.layout(size.Width)
	r.rebuild()
}

// MinSize реализует fyne.WidgetRenderer.
func (r *helpBodyRenderer) MinSize() fyne.Size {
	return fyne.NewSize(r.body.width, r.body.totalHeight())
}

// Refresh реализует fyne.WidgetRenderer: обновляет подсветку и ручки.
func (r *helpBodyRenderer) Refresh() {
	r.updateSelection()
}

// rebuild пересобирает объекты строк (при смене ширины).
func (r *helpBodyRenderer) rebuild() {
	b := r.body
	if b == nil {
		return
	}
	next := make([]*canvas.Text, 0, len(b.lines))
	bgs := make([]*canvas.Rectangle, 0, len(b.lines))
	fg := theme.Color(theme.ColorNameForeground)
	for i := range b.lines {
		l := b.lines[i]
		// Запасной шрифт Fyne может отвести широкому знаку одну клетку.
		// Обычный текст рисуем сериями, а после сложной графемы начинаем
		// новый объект с вычисленной позиции, не накапливая смещение.
		draw := func(first, last int) {
			if first == last {
				return
			}
			var t *canvas.Text
			if len(next) < len(r.texts) {
				t = r.texts[len(next)]
			} else {
				t = canvas.NewText("", fg)
			}
			left, right := l.grid[first], l.grid[last]
			t.Text = l.text[left.offset:right.offset]
			t.TextSize = l.size
			t.TextStyle = l.style
			t.Color = fg
			t.Resize(fyne.NewSize(float32(right.cell-left.cell)*l.cellW, l.lineH))
			t.Move(fyne.NewPos(helpPad+float32(left.cell)*l.cellW, l.y))
			next = append(next, t)
		}
		first := 0
		for j := 0; j < l.cols; j++ {
			left, right := l.grid[j], l.grid[j+1]
			if right.cell-left.cell != 1 || utf8.RuneCountInString(l.text[left.offset:right.offset]) != 1 {
				draw(first, j)
				draw(j, j+1)
				first = j + 1
			}
		}
		draw(first, l.cols)
		if i < len(r.bgs) {
			bgs = append(bgs, r.bgs[i])
		} else {
			bgs = append(bgs, canvas.NewRectangle(nil))
		}
		bg := bgs[i]
		bg.Resize(fyne.NewSize(0, 0))
		if b.mode && b.sel.active {
			x, w := r.lineSpan(i)
			if w > 0 {
				bg.Resize(fyne.NewSize(w, l.height))
				bg.Move(fyne.NewPos(x, l.y))
			}
		}
	}
	r.texts, r.bgs = next, bgs
	// Ручки создаются один раз.
	for i := range r.h {
		if r.h[i] == nil {
			r.h[i] = canvas.NewCircle(theme.Color(theme.ColorNameForeground))
			r.stem[i] = canvas.NewLine(theme.Color(theme.ColorNameForeground))
		}
	}
	r.objs = r.objs[:0]
	for _, bg := range r.bgs {
		r.objs = append(r.objs, bg)
	}
	for _, t := range r.texts {
		r.objs = append(r.objs, t)
	}
	for i := range r.h {
		r.objs = append(r.objs, r.stem[i], r.h[i])
	}
	r.updateSelection()
	canvas.Refresh(r.body)
}

// lineSpan возвращает x и ширину подсветки строки i в пределах выделения.
func (r *helpBodyRenderer) lineSpan(i int) (x, w float32) {
	b := r.body
	l := b.lines[i]
	from, to := l.start, l.start+l.cols // [from, to)
	s, e := min(b.sel.start, b.sel.end), max(b.sel.start, b.sel.end)+1
	if to <= s || from >= e {
		return 0, 0
	}
	if from < s {
		from = s
	}
	if to > e {
		to = e
	}
	left, right := l.grid[from-l.start].cell, l.grid[to-l.start].cell
	x = helpPad + float32(left)*l.cellW
	w = float32(right-left) * l.cellW
	return x, w
}

// updateSelection обновляет подсветку и позиции ручек.
func (r *helpBodyRenderer) updateSelection() {
	b := r.body
	if b == nil {
		return
	}
	sel := theme.Color(theme.ColorNameSelection)
	fg := theme.Color(theme.ColorNameForeground)
	shown := b.mode && b.sel.active
	for i, bg := range r.bgs {
		if !shown {
			bg.Hide()
			continue
		}
		x, w := r.lineSpan(i)
		if w <= 0 {
			bg.Hide()
			continue
		}
		l := b.lines[i]
		bg.FillColor = sel
		bg.Resize(fyne.NewSize(w, l.height))
		bg.Move(fyne.NewPos(x, l.y))
		bg.Show()
	}
	// Ручки - планшетный элемент (тянутся пальцем). В окне справки
	// (мышь) их нет: выделение там ведёт себя как в обычном десктопном
	// окне - подсветка и Ctrl+C/правая кнопка (баг 0234).
	for i, k := range []helpHandleKind{helpHandleStart, helpHandleEnd} {
		c, s := r.h[i], r.stem[i]
		if !shown || !b.touch {
			c.Hide()
			s.Hide()
			continue
		}
		x, y, ok := b.handleCenter(k)
		if !ok {
			c.Hide()
			s.Hide()
			continue
		}
		c.FillColor = fg
		c.StrokeColor = theme.Color(theme.ColorNameBackground)
		c.StrokeWidth = 2
		c.Resize(fyne.NewSize(2*helpHandleR, 2*helpHandleR))
		c.Move(fyne.NewPos(x-helpHandleR, y-helpHandleR))
		c.Show()
		s.StrokeColor = fg
		s.StrokeWidth = 1.5
		s.Position1 = fyne.NewPos(x, y)
		s.Position2 = fyne.NewPos(x, y-helpHandleR)
		s.Show()
	}
	for _, t := range r.texts {
		t.Refresh()
	}
}

// CreateRenderer/Objects/Destroy — остальная часть интерфейса рендерера.
func (r *helpBodyRenderer) Objects() []fyne.CanvasObject { return r.objs }

// Destroy реализует fyne.WidgetRenderer.
func (r *helpBodyRenderer) Destroy() {}

// EOF: "helpview.go"
