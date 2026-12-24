// File: "render.go"

package fyneterm

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"os"
	"time"

	"fyne.io/fyne/v2"
	"github.com/azorg/cterm/pkg/vt"
)

// lastPaint — время предыдущего кадра (диагностика FPS).
var lastPaint time.Time

// frameBuf - переиспользуемый буфер кадра (без аллокаций на кадр).
type frameBuf struct {
	img *image.RGBA
}

// get возвращает буфер нужного размера (содержимое не определено).
func (b *frameBuf) get(w, h int) *image.RGBA {
	if b.img == nil || b.img.Bounds().Dx() != w || b.img.Bounds().Dy() != h {
		b.img = image.NewRGBA(image.Rect(0, 0, w, h))
	}
	return b.img
}

// renderer - реализация fyne.WidgetRenderer для виджета терминала.
//
// Кадр отдаётся полосами (см. strips.go): у каждой полосы свой
// canvas.Raster и своя текстура, поэтому Refresh перезаливает только
// изменённые полосы, а не весь кадр (6,2 МБ на 1800x855).
type renderer struct {
	term    *Terminal
	strips  []*stripRaster
	objects []fyne.CanvasObject // кэш Objects() (полосы в порядке отрисовки)
	pw, ph  int                 // пиксельный размер кадра под текущие полосы
	scale   float64             // масштаб, под который считались полосы
	seq     uint64              // номер цикла отрисовки (см. Terminal.composed)
}

// CreateRenderer реализует fyne.Widget.
func (t *Terminal) CreateRenderer() fyne.WidgetRenderer {
	t.ExtendBaseWidget(t)
	return &renderer{term: t}
}

// Layout реализует fyne.WidgetRenderer.
func (r *renderer) Layout(size fyne.Size) {
	r.term.resizeToPixels(int(size.Width), int(size.Height))
	r.layoutStrips(size)
}

// MinSize реализует fyne.WidgetRenderer (сериализовано с перерисовкой).
func (r *renderer) MinSize() fyne.Size {
	r.term.refreshMu.Lock()
	defer r.term.refreshMu.Unlock()
	return r.term.minSize()
}

// Refresh реализует fyne.WidgetRenderer: собирает кадр (только изменившиеся
// строки) и просит Fyne перерисовать лишь полосы с изменениями.
func (r *renderer) Refresh() { r.refreshStrips() }

// Objects реализует fyne.WidgetRenderer: полосы кадра.
func (r *renderer) Objects() []fyne.CanvasObject {
	if len(r.objects) == 0 {
		// Первый вызов до Layout (Fyne может спросить объекты раньше):
		// строим полосы по текущему размеру виджета, но только если он
		// уже известен - иначе ждём Layout.
		if s := r.term.Size(); s.Width > 0 && s.Height > 0 {
			r.layoutStrips(s)
		}
	}
	return r.objects
}

// Destroy реализует fyne.WidgetRenderer: помечает виджет закрытым,
// чтобы фоновые горутины (мигание курсора, опрос положения окна)
// завершились.
func (r *renderer) Destroy() {
	r.term.mu.Lock()
	r.term.closed = true
	r.term.mu.Unlock()
}

// drawFrame формирует кадр и возвращает готовое изображение.
//
// Тонкая обёртка над composeFrame для тестов и прямых вызовов: Fyne
// получает кадр не целиком, а полосами (см. strips.go).
func (t *Terminal) drawFrame(w, h int) image.Image {
	img, _, _ := t.composeFrame(w, h)
	t.markPainted()
	return img
}

// markPainted отмечает, что кадр виджета действительно отрисован (Fyne
// запросил пиксели или тест вызвал drawFrame). До этого отложенные
// перерисовки не заказываются, а считаются (см. scheduleRefreshIn).
func (t *Terminal) markPainted() {
	t.mu.Lock()
	t.painted = true
	t.mu.Unlock()
}

// paintStale сообщает, что перерисовку просили ПОСЛЕ снимка экрана, из
// которого собран последний кадр (см. deferredReq).
//
// Такой запрос не был поставлен в очередь (кадр заказать было нельзя), и сам
// он в собранный кадр не попал - кадр нужно повторить, иначе изменения
// останутся невидимыми (баг 0026).
func (t *Terminal) paintStale() bool {
	return t.deferredReq.Load() != t.frameCovered
}

// composeFrame формирует кадр: фон (или подложка), клетки, курсор.
//
// Кадр ИНКРЕМЕНТАЛЬНЫЙ (баг 0162 §8): виджет помнит прошлый снимок сетки
// и прошлую картинку, поэтому перерисовываются только изменившиеся строки
// плюс строка курсора. Полная перерисовка - при первом кадре и при смене
// геометрии/темы/фона/выделения/звонка (ключ frameKey, см. frame.go).
//
// Возвращает изображение, прямоугольники ИЗМЕНЁННЫХ пикселей (по ним
// обновляются полосы кадра) и признак полной перерисовки.
func (t *Terminal) composeFrame(w, h int) (*image.RGBA, []image.Rectangle, bool) {
	start := time.Now()
	defer func() {
		if debugOn() {
			now := time.Now()
			gap := time.Duration(0)
			if !lastPaint.IsZero() {
				gap = now.Sub(lastPaint)
			}
			lastPaint = now
			debugf("drawFrame %dx%d: %v, интервал %v", w, h, time.Since(start), gap)
		}
	}()
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	// Fyne отдаёт размер растра в пикселях: подстраиваем шрифты под
	// масштаб экрана (HiDPI) и рисуем пиксельными метриками.
	t.syncScale(w)
	// Первый кадр - окно Fyne уже создано: можно спросить его положение,
	// чтобы подложка была выровнена по фону рабочего стола сразу.
	t.ensureWindowRect()
	// Scroll on output (U-7б): заявка от горутины вывода применяется
	// здесь, в UI-потоке, до снимка сетки.
	if t.scrollBottomReq.Swap(false) {
		t.releaseToBottom()
	}
	t.mu.Lock()
	t.pxWidth, t.pxHeight = w, h
	t.mu.Unlock()
	// Если вид «прилип» к низу (bottomAnchor > 0), при выводе/вводе
	// держим последнюю строку у нижнего края: свободная высота
	// заполняется историей (баг 0117). Пересчёт — перед отрисовкой, в
	// UI-потоке (владелец scrollOff).
	if t.bottomAnchor > 0 && t.scrollOff == t.bottomAnchor {
		t.scrollOff = t.stickBottom()
	}
	img := t.buf.get(w, h)

	// Снимок сетки: ОДИН захват блокировки эмулятора на кадр (раньше
	// каждая клетка брала мьютекс трижды).
	cells, extras, cols, rows := t.term.VisibleCells(t.scrollOff,
		t.frameCells, t.frameExtras)
	t.frameCells, t.frameExtras = cells, extras
	// Снимок изображений (SPEC IMG): тот же кадр, под тем же замком
	// эмулятора отдельным вызовом (движок блокирует сам).
	images := t.term.VisibleImages(t.scrollOff, t.frameImages)
	t.frameImages = images
	// Что кадр покрывает: запросы перерисовки до этого места уже учтены
	// снимком (см. deferredReq/paintStale).
	t.frameCovered = t.deferredReq.Load()
	// Баг 0240: выделение следует за текстом (normal screen) или
	// снимается, когда программа уничтожила текст под ним (alternate).
	t.reconcileSelection(cells, extras, cols, rows)

	g := t.frameGeom(w, h, cols, rows)
	if g.cellW < 1 || g.cellH < 1 || g.cols < 1 || g.rows < 1 {
		// Метрики/размер ещё не годятся для отрисовки: обновлять нечего.
		return img, nil, false
	}
	th := &t.cfg.Theme
	flash := t.flashState()
	selStart, selEnd := t.selectionRange()
	cur := t.cursorState(g)
	// Накладки (полоса, номер плитки, плашка) фиксируются ОДИН раз: их
	// видимость зависит от времени, и эталон для самопроверки обязан
	// рисовать ровно тот же набор (см. frameOverlays).
	ov := t.collectOverlays(img, g)

	// Ключ кадра и промах кэша фона требуют полной перерисовки.
	key := frameKey{geom: g, theme: themeStamp(th), font: t.fontGen,
		bg: t.bgStamp(w, h), opacity: t.cfg.Opacity,
		selStart: selStart, selEnd: selEnd, flash: flash}
	bgComp, bgOK := t.bgCached(w, h)
	full := !t.frameValid || key != t.frameKey || !bgOK

	// Копии пикселей под накладками возвращаем всегда: накладки
	// полупрозрачные, и наложение поверх самих себя темнило бы их.
	// Старые прямоугольники накладок тоже изменились - их обязаны
	// получить заново те полосы, что их содержат.
	oldBar, oldPane, oldHint := t.saveBar.rect, t.savePane.rect, t.saveHint.rect
	oldHS, oldHE := t.saveHandleS.rect, t.saveHandleE.rect
	t.restoreOverlays(img)

	dirty := t.dirtyRows(full, g, cur)
	dirty = t.imagesDirtyRows(g, full, dirty, images, t.frameImagesPrev)
	if full {
		t.drawBackground(img)
	} else {
		for _, y := range dirty {
			if band := g.rowBand(y); !band.Empty() {
				draw.Draw(img, band, bgComp, band.Min, draw.Src)
			}
		}
	}
	for _, y := range dirty {
		t.paintRow(img, g, y, th, flash, selStart, selEnd, cur)
	}
	// Изображения рисуются поверх текста в пределах перерисованных полос:
	// строки, не затронутые изменениями, сохраняют прошлые пиксели.
	t.frameBands = t.imageClips(g, full, dirty, t.frameBands)
	t.paintImages(img, g, images, t.frameBands)
	if cur.on {
		t.drawCursor(img, cur)
	}
	t.drawOverlays(img, ov, g)

	// Что изменилось в пикселях: для полного кадра - всё, иначе -
	// полосы перерисованных строк и области накладок (старые и новые).
	rects := t.frameRects[:0]
	if full {
		rects = append(rects, image.Rect(0, 0, w, h))
	} else {
		for _, y := range dirty {
			if band := g.rowBand(y); !band.Empty() {
				rects = append(rects, band)
			}
		}
		for _, r := range [5]image.Rectangle{oldBar, oldPane, oldHint,
			oldHS, oldHE} {
			if !r.Empty() {
				rects = append(rects, r)
			}
		}
		for _, r := range [5]image.Rectangle{t.saveBar.rect, t.savePane.rect,
			t.saveHint.rect, t.saveHandleS.rect, t.saveHandleE.rect} {
			if !r.Empty() {
				rects = append(rects, r)
			}
		}
	}
	t.frameRects, t.frameFull = rects, full

	t.frameKey = key
	t.frameValid = true
	t.frameCursorOn, t.frameCursorRow = cur.on, cur.y
	t.frameCellsPrev = append(t.frameCellsPrev[:0], cells...)
	t.frameExtrasPrev = append(t.frameExtrasPrev[:0], extras...)
	t.frameImagesPrev = append(t.frameImagesPrev[:0], images...)
	if frameCheckOn() {
		t.checkFrame(img, g, ov, th, flash, selStart, selEnd, cur)
	}
	return img, rects, full
}

// frameCheckOn сообщает, включена ли самопроверка кадра (CTERM_FRAME_CHECK=1).
//
// Диагностика для «перерисовка неверна» на реальном устройстве: визуальные
// артефакты невозможно воспроизвести в тесте стенда (другой шрифт, DPI,
// композитор), поэтому включается по переменной окружения и проверяет
// КАЖДЫЙ кадр: рисует полный эталон в отдельный буфер и сравнивает
// пиксели. Стоимость - второй полный кадр, поэтому по умолчанию выключено.
var frameCheckOn = func() bool {
	v := os.Getenv("CTERM_FRAME_CHECK")
	return v == "1" || v == "true" || v == "on"
}

// checkFrame рисует полный эталон кадра и сравнивает с инкрементальным,
// сообщая в stderr число и координаты расхождений.
func (t *Terminal) checkFrame(got *image.RGBA, g frameGeom, ov frameOverlays,
	th *vt.Theme, flash bool, selStart, selEnd int, cur cursorPaint) {
	ref := t.paintReferenceFrame(g, ov, th, flash, selStart, selEnd, cur)
	n, first := 0, image.Point{-1, -1}
	var last image.Point
	for y := ref.Bounds().Min.Y; y < ref.Bounds().Max.Y; y++ {
		for x := ref.Bounds().Min.X; x < ref.Bounds().Max.X; x++ {
			if got.RGBAAt(x, y) == ref.RGBAAt(x, y) {
				continue
			}
			n++
			if first.X < 0 {
				first = image.Pt(x, y)
			}
			last = image.Pt(x, y)
		}
	}
	if n > 0 {
		fmt.Fprintf(os.Stderr,
			"fyneterm: НЕВЕРНЫЙ КАДР %dx%d: %d пикселей, с (%d,%d) по (%d,%d)\n",
			g.w, g.h, n, first.X, first.Y, last.X, last.Y)
	}
}

// reportFrameMismatch сообщает о нарушении инварианта кадра (баг 0030):
// длина снимка сетки меньше геометрии кадра. Паника заменена
// диагностикой: в журнал попадает один отчёт на виджет (дальше молчим,
// чтобы не забивать вывод), кадр будет перерисован целиком при следующей
// смене ключа.
func (t *Terminal) reportFrameMismatch(g frameGeom, need int) {
	if !t.frameMismatch.CompareAndSwap(false, true) {
		return
	}
	fyne.LogError("fyneterm: frame snapshot shorter than geometry",
		fmt.Errorf("cells=%d extras=%d need=%d grid=%dx%d frame=%dx%d",
			len(t.frameCells), len(t.frameExtras), need,
			g.cols, g.rows, g.w, g.h))
}

// paintReferenceFrame рисует кадр с нуля в НОВЫЙ буфер: фон, все строки,
// курсор и накладки. Используется только самопроверкой (checkFrame), на
// состояние виджета не влияет: кэши фона/подложки только читаются, копии
// пикселей под накладками не сохраняются.
func (t *Terminal) paintReferenceFrame(g frameGeom, ov frameOverlays,
	th *vt.Theme, flash bool, selStart, selEnd int, cur cursorPaint) *image.RGBA {
	ref := image.NewRGBA(image.Rect(0, 0, g.w, g.h))
	t.paintBackground(ref)
	for y := 0; y < g.rows; y++ {
		t.paintRow(ref, g, y, th, flash, selStart, selEnd, cur)
	}
	t.paintImages(ref, g, t.frameImages, nil)
	t.drawCursor(ref, cur)
	if ov.barOn {
		t.drawScrollbar(ref, ov.bar)
	}
	if ov.paneOn {
		ov.pane.draw(ref)
	}
	if ov.hintOn {
		t.drawResizeHint(ref, ov.hint, ov.lines)
	}
	if ov.hsOn || ov.heOn {
		t.drawSelectionHandles(ref, g)
	}
	return ref
}

// frameGeom собирает геометрию кадра.
//
// Метрики клетки остаются ДРОБНЫМИ: у многих шрифтов ширина глифа нецелая
// (10.5 px и т.п.), и округление до целых давало щели в псевдографике и
// накопленный сдвиг текста (баг 0006). Сетка центрируется в площади
// виджета (утверждённое правило 2026.11.21): при смене размера шрифта окно
// не меняется, поэтому остаток меньше клетки распределяется поровну —
// текст «по центру».
func (t *Terminal) frameGeom(w, h, cols, rows int) frameGeom {
	g := frameGeom{w: w, h: h, cellW: t.pxCellW, cellH: t.pxCellH,
		cols: cols, rows: rows}
	g.padX = math.Round((float64(w) - float64(cols)*g.cellW) / 2)
	g.padY = math.Round((float64(h) - float64(rows)*g.cellH) / 2)
	if g.padX < 0 {
		g.padX = 0
	}
	if g.padY < 0 {
		g.padY = 0
	}
	return g
}

// dirtyRows выбирает строки для перерисовки: изменившиеся с прошлого
// кадра и строки курсора (его могли стереть или переместить). full -
// перерисовать весь кадр. Срез и маска переиспользуются между кадрами.
func (t *Terminal) dirtyRows(full bool, g frameGeom, cur cursorPaint) []int {
	rows := t.frameDirty[:0]
	if full || len(t.frameCellsPrev) != len(t.frameCells) {
		for y := 0; y < g.rows; y++ {
			rows = append(rows, y)
		}
		t.frameDirty = rows
		return rows
	}
	mark := t.frameMark
	if len(mark) < g.rows {
		mark = make([]bool, g.rows)
	}
	mark = mark[:g.rows]
	for i := range mark {
		mark[i] = false
	}
	t.frameMark = mark
	for y := 0; y < g.rows; y++ {
		if rowsDiffer(t.frameCells, t.frameCellsPrev, t.frameExtras,
			t.frameExtrasPrev, g.cols, y) {
			mark[y] = true
		}
	}
	if t.frameCursorOn && t.frameCursorRow >= 0 && t.frameCursorRow < g.rows {
		mark[t.frameCursorRow] = true
	}
	if cur.on && cur.y >= 0 && cur.y < g.rows {
		mark[cur.y] = true
	}
	for y := 0; y < g.rows; y++ {
		if mark[y] {
			rows = append(rows, y)
		}
	}
	t.frameDirty = rows
	return rows
}

// cursorPaint - как рисовать курсор в этом кадре.
type cursorPaint struct {
	on       bool // курсор виден (мигание, фокус, положение)
	x, y     int  // позиция в сетке
	negative bool // курсор «негативный»: клетка инвертирована целиком
	rect     image.Rectangle
	block    bool // блок рисуется рамкой (чтобы не закрывать символ)
}

// cursorState вычисляет состояние курсора для кадра (SPEC W4).
func (t *Terminal) cursorState(g frameGeom) cursorPaint {
	blink := t.cursorVisible()
	cx, cy, shown := t.term.Cursor()
	// Курсор виден, пока вид «прилип» к низу живого экрана (в том числе
	// после роста области: bottomAnchor, баг 0117/0118). При ручной
	// прокрутке в историю он скрыт, как и раньше.
	if t.scrollOff > t.bottomAnchor {
		shown = false
	} else if t.scrollOff > 0 {
		cy += t.scrollOff
	}
	shown = shown && blink && cx >= 0 && cx < g.cols && cy >= 0 && cy < g.rows
	style := t.cfg.CursorStyle
	c := cursorPaint{on: shown, x: cx, y: cy}
	if !shown {
		return c
	}
	if style == CursorNegative {
		// Негативный курсор рисуется инверсией самой клетки (см. paintRow).
		c.negative = true
		return c
	}
	rect := image.Rect(g.pxX(cx), g.pxY(cy), g.pxX(cx+1), g.pxY(cy+1))
	shape := 0
	if style == CursorAuto {
		shape, _ = t.term.CursorShape()
	}
	underline, bar := shape == 3 || shape == 4,
		shape == 5 || shape == 6
	switch style {
	case CursorUnderline:
		underline = true
	case CursorBar:
		bar = true
	}
	switch {
	case underline:
		rect = image.Rect(g.pxX(cx), g.pxY(cy+1)-2, g.pxX(cx+1), g.pxY(cy+1))
	case bar:
		rect = image.Rect(g.pxX(cx), g.pxY(cy), g.pxX(cx)+2, g.pxY(cy+1))
	default:
		c.block = true
	}
	c.rect = rect
	return c
}

// drawCursor рисует курсор (кроме негативного: он уже нарисован инверсией
// клетки в paintRow).
func (t *Terminal) drawCursor(img *image.RGBA, c cursorPaint) {
	if !c.on || c.negative {
		return
	}
	col := t.cfg.Theme.Cursor
	if c.block {
		// Блок: рисуем рамкой, чтобы не закрывать символ.
		t.strokeRect(img, c.rect, col)
		return
	}
	if c.rect.Max.X > c.rect.Min.X {
		t.fillRect(img, c.rect, col)
	}
}

// paintRow рисует клетки строки y; фон строки уже на месте.
//
// Строка рисуется ТОЛЬКО в своей пиксельной полосе (под-изображение
// img с границами полосы). Маска глифа может выходить за клетку по
// вертикали (псевдографика шрифта на 1 px выше клетки, курсив,
// комбинирующие знаки), и без обрезки пиксели строки попадали бы в
// соседнюю. Инкрементальный кадр перерисовывает строки по отдельности,
// поэтому такой «чужой» пиксель в неочищенной соседней полосе остался
// бы старым (баг 0162 §10: «при перерисовке остались старые символы»).
// Горизонтальной обрезки нет: широкий глиф по замыслу накладывается на
// соседнюю клетку (баг 0006).
func (t *Terminal) paintRow(img *image.RGBA, g frameGeom, y int,
	th *vt.Theme, flash bool, selStart, selEnd int, cur cursorPaint) {
	if y < 0 || y >= g.rows {
		return
	}
	row, ok := img.SubImage(g.rowBand(y)).(*image.RGBA)
	if !ok || row.Bounds().Empty() {
		return
	}
	cols := g.cols
	base := y * cols
	// Инвариант кадра: в снимке ровно cols*rows клеток (frameGeom получает
	// cols/rows из того же снимка). Нарушение не должно случаться; раньше
	// оно давало панику "index out of range" (баг 0030) - вместо неё
	// печатаем диагностику и прекращаем строку.
	if base+cols > len(t.frameCells) || base+cols > len(t.frameExtras) {
		t.reportFrameMismatch(g, base+cols)
		return
	}
	for x := 0; x < cols; x++ {
		i := base + x
		cell := t.frameCells[i]
		w2 := cell.Width()
		if w2 < 1 {
			w2 = 1
		}
		px := image.Rect(g.pxX(x), g.pxY(y), g.pxX(x+w2), g.pxY(y+1))
		if px.Max.X > g.w {
			px.Max.X = g.w
		}
		if px.Max.Y > g.h {
			px.Max.Y = g.h
		}
		fg, bg, bgSet := t.cellColors(cell, th)

		// Выделение перекрывает фон клетки.
		if t.inSelection(x, y, selStart, selEnd) {
			// Выделение - с ИЗМЕРИМОЙ видимостью (WCAG 2.1, SPEC W5):
			// бледный цвет темы доводится до 3:1 к фону, а текст на
			// выделении - до 4.5:1 (иначе инвертируется).
			bg = th.SelectionVisible()
			fg = th.SelectionText(fg)
			bgSet = true
		}
		if flash {
			// Визуальный звонок: инверсия фона клеток (SPEC T13).
			bg = blend(bg, th.Cursor, 0.35)
			bgSet = true
		}
		negCell := cur.negative && x == cur.x && y == cur.y
		if negCell {
			// Негативный курсор: клетка инвертируется целиком -
			// фон = цвет текста темы, символ = цвет фона. Не зависит
			// от цветов программы (как в xfce4-terminal).
			bg = th.ForegroundColor()
			fg = th.BackgroundColor()
			bgSet = true
		}
		if bgSet {
			t.fillRect(row, px, bg)
		}
		if cell.R == 0 {
			continue
		}
		text := t.runeText(cell.R)
		if ex := t.frameExtras[i]; ex != "" {
			text += ex
		}
		attrs := cell.A
		if attrs&vt.AttrConceal != 0 {
			continue
		}
		fgCol := fg
		if attrs&vt.AttrFaint != 0 && !negCell {
			fgCol = blend(fgCol, th.BackgroundColor(), 0.5)
		}
		// Псевдографика рисуется вектором в ФАКТИЧЕСКИЙ пиксельный
		// прямоугольник клетки (px), а не глифом из кэш-маски: при
		// дробной высоте клетки банты строк чередуются floor/ceil, и
		// маска шрифта в банте ceil оставляет 1-px антиалиасный шов на
		// стыке строк (баг 0120). Векторная заливка/линии доходят ровно
		// до границ px, поэтому щелей нет по построению.
		if isBoxRune(cell.R) && t.frameExtras[i] == "" &&
			drawBoxVector(row, px, cell.R, premul(fgCol)) {
			t.drawDecorations(row, px, cell, fgCol, g.cellH)
			continue
		}
		t.drawText(row, text, g.pxX(x), g.pxY(y), g.cellW, g.cellH,
			attrs&vt.AttrBold != 0, attrs&vt.AttrItalic != 0, fgCol)
		t.drawDecorations(row, px, cell, fgCol, g.cellH)
	}
}

// restoreOverlays возвращает в кадр пиксели, сохранённые под накладками.
//
// Порядок ОБРАТЕН порядку отрисовки (плашка, номер плитки, полоса): копия,
// снятая раньше, уже содержит пиксели накладок, нарисованных до неё, и
// восстановление в прямом порядке накладывало бы полосу прокрутки поверх
// её же копии (номер плитки перекрывается полосой) - стык темнел.
func (t *Terminal) restoreOverlays(img *image.RGBA) {
	t.saveHandleE.restore(img)
	t.saveHandleS.restore(img)
	t.saveHint.restore(img)
	t.savePane.restore(img)
	t.saveBar.restore(img)
}

// collectOverlays собирает накладки кадра (см. frameOverlays в frame.go):
// прямоугольник полосы прокрутки, номер плитки и плашку размера.
func (t *Terminal) collectOverlays(img *image.RGBA, g frameGeom) frameOverlays {
	var ov frameOverlays
	ov.bar, ov.barOn = t.scrollbarRect(g)
	ov.pane, ov.paneOn = t.paneNumberSign(img)
	ov.hint, ov.lines, ov.hintOn = t.hintBox(g)
	ov.hs, ov.he, ov.hsOn, ov.heOn = t.selectionHandleRects(g)
	return ov
}

// drawOverlays рисует накладки поверх кадра, сохраняя пиксели под ними
// (см. шапку frame.go).
func (t *Terminal) drawOverlays(img *image.RGBA, ov frameOverlays, g frameGeom) {
	if ov.barOn {
		t.saveBar.save(img, ov.bar)
		t.drawScrollbar(img, ov.bar)
	}
	if ov.paneOn {
		t.savePane.save(img, ov.pane.rect.Inset(-2))
		ov.pane.draw(img)
	}
	if ov.hintOn {
		// Запас 2 px: у плашки курсивный текст, и глиф может выступать
		// за прямоугольник на пиксель-другой.
		t.saveHint.save(img, ov.hint.Inset(-2))
		t.drawResizeHint(img, ov.hint, ov.lines)
	}
	if ov.hsOn || ov.heOn {
		// Ручки рисуются ПОСЛЕДНИМИ (поверх выделения и текста): их
		// сохранение/восстановление - как у остальных накладок.
		if ov.hsOn {
			t.saveHandleS.save(img, ov.hs)
		}
		if ov.heOn {
			t.saveHandleE.save(img, ov.he)
		}
		t.drawSelectionHandles(img, g)
	}
}

// drawBackground заполняет фон: тема и подложка (псевдопрозрачность).
//
// Готовый фон кэшируется (wallComp): пока входные данные не изменились,
// кадр получает его одной копией. Это убирает из кадра полупрозрачную
// заливку всего окна (~94 мс против ~7 мс копии, замер 2026.11.23).
func (t *Terminal) drawBackground(img *image.RGBA) {
	bounds := img.Bounds()
	stamp := t.bgStamp(bounds.Dx(), bounds.Dy())
	if comp, ok := t.bgCached(bounds.Dx(), bounds.Dy()); ok {
		draw.Draw(img, bounds, comp, image.Point{}, draw.Src)
		return
	}
	t.paintBackground(img)
	t.wallMu.Lock()
	comp, ok := t.wallComp, t.wallComp != nil
	if !ok || comp.Bounds() != bounds {
		comp = image.NewRGBA(bounds)
	}
	copy(comp.Pix, img.Pix)
	t.wallComp, t.wallCompKey = comp, stamp
	t.wallMu.Unlock()
}

// bgCached отдаёт готовый фон кадра, если он отвечает текущим входным
// данным (bgStamp). Промах означает, что фон надо собрать заново, а значит
// перерисовать кадр целиком (инкрементальный кадр копирует только строки).
func (t *Terminal) bgCached(w, h int) (*image.RGBA, bool) {
	stamp := t.bgStamp(w, h)
	t.wallMu.Lock()
	comp, key := t.wallComp, t.wallCompKey
	t.wallMu.Unlock()
	if comp == nil || comp.Bounds() != image.Rect(0, 0, w, h) || key != stamp {
		return nil, false
	}
	return comp, true
}

// bgStamp собирает ключ кэша готового фона.
//
// Прямоугольник окна берётся в том же виде, в каком его использует
// drawScreenPart: при известном положении окна это прямоугольник ВИДЖЕТА
// на экране (в плитках он свой у каждого листа), поэтому его смена тоже
// пересобирает фон.
func (t *Terminal) bgStamp(w, h int) bgStamp {
	th := &t.cfg.Theme
	base := th.Background
	if base.A == 0 {
		base = th.BackgroundColor()
	}
	st := bgStamp{w: w, h: h, base: base}
	if t.cfg.Opacity < 1 {
		st.alpha = uint8(t.cfg.Opacity * 255)
	}
	st.darken = t.cfg.WallpaperDarken
	t.wallMu.Lock()
	st.src, st.mode, st.style, st.blur = t.wallSrc, t.wallMode,
		t.wallStyle, t.wallBlur
	st.screen, st.crop, st.known = t.screenRec, t.winRect, t.rectKnown
	t.wallMu.Unlock()
	if st.known && (st.mode == WallpaperDesktop || st.mode == WallpaperPixels) {
		st.crop = t.widgetScreenRect(st.crop)
	}
	return st
}

// paintBackground рисует фон с нуля: тема, подложка, полупрозрачная
// заливка. Вызывается при промахе кэша готового фона.
func (t *Terminal) paintBackground(img *image.RGBA) {
	bounds := img.Bounds()
	th := &t.cfg.Theme

	// База - цвет темы: непокрытые подложкой места (стили «по центру» и
	// «вписать») остаются цветом темы.
	base := th.Background
	if base.A == 0 {
		base = th.BackgroundColor()
	}
	draw.Draw(img, bounds, &image.Uniform{base}, image.Point{}, draw.Src)

	// Непрозрачный фон (opacity 1.0): подложка НЕ рисуется вообще.
	// Раньше она рисовалась всегда, а фон темы клался поверх только при
	// opacity < 1 - поэтому 100% выглядело как полная прозрачность, а 90%
	// как максимальное затемнение (баг 0026: шкала была перевёрнута).
	if t.cfg.Opacity >= 1 {
		return
	}
	if !t.drawWallpaper(img) {
		return
	}
	// Полупрозрачный фон темы поверх подложки: альфа 0..1, каналы
	// премультиплицируются (иначе цвет рисовался бы непрозрачным).
	bg := th.Background
	bg.A = uint8(t.cfg.Opacity * 255)
	draw.Draw(img, bounds, &image.Uniform{premul(bg)}, image.Point{}, draw.Over)
}

// drawWallpaper рисует подложку в кадре; false - подложки нет.
//
// Подложка не масштабируется в окно, а вырезается из фона экрана
// 1:1 - показывается та часть фона рабочего стола, которая скрыта под
// окном (как в xfce4-terminal/konsole). Поэтому картинка фона
// готовится один раз в размере экрана (screenBackdrop), а в каждом
// кадре из неё только копируется нужный прямоугольник: при изменении
// размера окна и при перемещении окна пересчёта масштаба нет
// (баг 0015).
func (t *Terminal) drawWallpaper(img *image.RGBA) bool {
	if !t.hasWallpaper() {
		return false
	}
	if t.wallpaperMode() == WallpaperFill {
		src := t.windowBackdrop(img.Bounds().Dx(), img.Bounds().Dy())
		if src == nil {
			return false
		}
		draw.Draw(img, img.Bounds(), src, image.Point{}, draw.Src)
		return true
	}
	desk, screen := t.screenBackdrop()
	if desk == nil {
		// Положение окна неизвестно (нет X11/окно ещё не создано):
		// остаётся прежнее поведение - масштабирование по окну.
		src := t.windowBackdrop(img.Bounds().Dx(), img.Bounds().Dy())
		if src == nil {
			return false
		}
		draw.Draw(img, img.Bounds(), src, image.Point{}, draw.Src)
		return true
	}
	t.drawScreenPart(img, desk, screen)
	return true
}

// drawScreenPart копирует в кадр ту часть фона экрана, которая видна в
// окне.
//
// Пиксель (0,0) кадра - левый верхний угол ОКНА, а фон экрана начинается
// с (0,0) экрана, поэтому прямоугольники отличаются на положение окна.
func (t *Terminal) drawScreenPart(img *image.RGBA, desk *image.RGBA,
	screen image.Rectangle) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	_, win, ok := t.wallpaperWindow()
	if ok {
		// Каждый лист (плитка) показывает СВОЮ часть фона: прямоугольник
		// виджета на экране = окно + смещение виджета внутри окна, иначе
		// все плитки рисовали один и тот же кусок обоев (баг 2026.11.20).
		win = t.widgetScreenRect(win)
	}
	if !ok {
		// Центральная часть экрана - лучшее, что можно сделать без
		// положения окна (старое поведение cropCenter).
		win = image.Rect(screen.Min.X+(screen.Dx()-w)/2,
			screen.Min.Y+(screen.Dy()-h)/2, 0, 0)
		win.Max = win.Min.Add(image.Pt(w, h))
	}
	// Видимая часть окна (в пикселях экрана).
	visible := win.Intersect(screen)
	if visible.Empty() {
		return
	}
	src := visible.Sub(screen.Min) // в координатах фона
	dst := visible.Sub(win.Min)    // в координатах кадра
	clip := dst.Intersect(img.Bounds())
	if clip.Empty() {
		return
	}
	// Точка фона, соответствующая левому верхнему углу вырезки.
	sp := src.Min.Add(clip.Min.Sub(dst.Min))
	draw.Draw(img, clip, desk, sp, draw.Over)
}

// widgetScreenRect возвращает прямоугольник ЭТОГО виджета на экране
// (пиксели экрана): положение окна + смещение и размер виджета с учётом
// масштаба канвы. В режиме плиток виджеты делят окно, поэтому фон под ними
// разный (баг 2026.11.20: у каждой плитки был один и тот же фон).
func (t *Terminal) widgetScreenRect(win image.Rectangle) image.Rectangle {
	app := fyne.CurrentApp()
	if app == nil || app.Driver() == nil {
		return win
	}
	d := app.Driver()
	scale := float64(1)
	if c := d.CanvasForObject(t); c != nil && c.Scale() > 0 {
		scale = float64(c.Scale())
	}
	off := d.AbsolutePositionForObject(t)
	size := t.Size()
	if size.Width <= 0 || size.Height <= 0 {
		return win
	}
	x0 := win.Min.X + int(math.Round(float64(off.X)*scale))
	y0 := win.Min.Y + int(math.Round(float64(off.Y)*scale))
	x1 := x0 + int(math.Round(float64(size.Width)*scale))
	y1 := y0 + int(math.Round(float64(size.Height)*scale))
	return image.Rect(x0, y0, x1, y1)
}

// wallpaperMode возвращает действующий режим подложки.
func (t *Terminal) wallpaperMode() WallpaperMode {
	t.wallMu.Lock()
	defer t.wallMu.Unlock()
	return t.wallMode
}

// premul приводит цвет темы к виду, который ожидает image/draw.
//
// color.RGBA по контракту ПРЕМУЛЬТИПЛИРОВАННЫЙ: его метод RGBA() не
// умножает каналы на альфу. А темы (встроенные, YAML, Android) хранят
// каналы «как есть» с отдельной альфой (0x66A8322A - это R=0xA8, A=0x66).
// Если такой цвет отдать в draw.Draw, полупрозрачная заливка нарисуется
// полностью яркой: псевдопрозрачность фона (альфа фона темы) не давала
// эффекта, а выделение было слишком плотным (баг 0012).
func premul(c color.RGBA) color.RGBA {
	// Полностью прозрачный цвет обязан быть (0,0,0,0): при A=0 ненулевые
	// RGB нарушают премультиплицированный формат RGBA, и draw.Over
	// подмешивает их к подложке - при 100% прозрачности цвета искажались
	// (баг 2026.11.20). Для A=0xff каналы уже прямые.
	if c.A == 0 {
		return color.RGBA{}
	}
	if c.A == 0xff {
		return c
	}
	a := uint32(c.A)
	return color.RGBA{
		R: uint8(uint32(c.R) * a / 0xff),
		G: uint8(uint32(c.G) * a / 0xff),
		B: uint8(uint32(c.B) * a / 0xff),
		A: c.A,
	}
}

// cellColors возвращает цвета текста и фона клетки с учётом темы,
// инверсии и прозрачности. bgSet=false означает «фон темы» (рисовать не нужно).
func (t *Terminal) cellColors(cell vt.Cell, th *vt.Theme) (fg, bg color.RGBA, bgSet bool) {
	fg = th.Color(cell.FG, th.ForegroundColor())
	bg = th.Color(cell.BG, th.BackgroundColor())
	if cell.A&vt.AttrReverse != 0 {
		fg, bg = bg, fg
		bgSet = true
	}
	if cell.BG != 0 || cell.A&vt.AttrReverse != 0 {
		bgSet = true
	}
	if bgSet && t.cfg.Opacity < 1 && t.hasWallpaper() {
		// Фон клетки становится полупрозрачным: подложка просвечивает.
		bg.A = uint8(float64(bg.A) * t.cfg.Opacity)
	}
	// Цвета остаются «прямыми»: премультипликация - в точках отрисовки
	// (fillRect, drawText, фон), чтобы не применить альфу дважды.
	return fg, bg, bgSet
}

// runeText возвращает строку из одной руны, переиспользуя её между
// кадрами: `string(rune)` аллоцирует маленькую строку, а в кадре это
// вызов на каждую непустую клетку (8100 аллокаций на полный кадр,
// ~7 мс по профилю, баг 0162 §8). Кэш живёт в UI-потоке (как и кадр),
// поэтому блокировка не нужна.
func (t *Terminal) runeText(r rune) string {
	if r >= 0 && int(r) < len(t.runeCache) {
		if s := t.runeCache[r]; s != "" {
			return s
		}
		s := string(r)
		t.runeCache[r] = s
		return s
	}
	if s, ok := t.runeCacheBig[r]; ok {
		return s
	}
	if t.runeCacheBig == nil || len(t.runeCacheBig) >= runeCacheLimit {
		t.runeCacheBig = make(map[rune]string, 256)
	}
	s := string(r)
	t.runeCacheBig[r] = s
	return s
}

// runeCacheLimit - предел большого кэша строк рун (иероглифы, рамки):
// при переполнении кэш пересоздаётся, чтобы не расти без границ.
const runeCacheLimit = 4096

// drawText рисует строку текста в клетку (x, y) шириной cellW.
//
// Шаг всегда равен ширине клетки (для широких символов - двум клеткам):
// глиф, оказавшийся шире клетки, рисуется с наложением на соседнюю, но
// сетка не «плывёт». Ранее шаг брался из метрики глифа, и на нецелых
// ширинах текст уезжал на клетку (баг 0006).
func (t *Terminal) drawText(img *image.RGBA, text string, x, y int, cellW, cellH float64,
	bold, italic bool, col color.RGBA) {
	if t.fonts == nil || text == "" {
		return
	}
	baseY := y + int(math.Round(t.ascent))
	penX := float64(x)
	boldAttr, _ := t.fonts.attrib(bold, italic)
	synthetic := boldAttr && t.fonts.syntheticBold
	u := &image.Uniform{C: premul(col)}
	for _, r := range text {
		width := vt.RuneWidth(r)
		if width < 1 {
			width = 1
		}
		box := isBoxRune(r)
		if box && !boxMainHasGlyph(t.fonts, r, bold, italic) {
			// Основной шрифт символа не содержит: рисуем линии сами -
			// глиф заглушки не совпадает с сеткой и рвёт рамки (SPEC W2).
			cell := image.Rect(int(math.Round(penX)), y,
				int(math.Round(penX))+int(math.Round(cellW))*width,
				y+int(math.Round(cellH)))
			if drawBoxVector(img, cell, r, premul(col)) {
				penX += float64(width) * cellW
				continue
			}
		}
		lf, face := t.fonts.pickFace(r, bold, italic, box)
		gm := lf.mask(face, r, box)
		px := int(math.Round(penX))
		// Глиф выводится из ГОТОВОЙ маски (растеризация - только при
		// первом появлении руны, дальше - копирование с альфой).
		blitGlyph(img, gm, px, baseY, u)
		if synthetic {
			// Синтетическое жирное начертание: истинного Bold-файла нет
			// (fontconfig отдал Medium), поэтому утолщаем глиф второй
			// отрисовкой со сдвигом на 1 px - как Pango/VTE. Без этого
			// «жирный» Terminus (TTF) выглядел обычным, а строчная «в»
			// читалась как прописная (SPEC W2a).
			blitGlyph(img, gm, px+1, baseY, u)
		}
		penX += float64(width) * cellW
	}
}

// blitGlyph накладывает готовую маску глифа в точку (x, y) базовой линии.
//
// Обычный случай (маска *image.Alpha и цвет из color.RGBA) идёт БЫСТРЫМ
// путём: формула image/draw.drawGlyphOver сводится к целочисленной
//
//	out = 257*(dst*(255-m) + c*m) / 65280
//
// (m - покрытие глифа, c - канал цвета). Общий draw.DrawMask делит на
// ПЕРЕМЕННОЕ 65535 дважды на каждый пиксель, а на ARMv7 аппаратного
// деления нет - на кадр 180x45 это десятки миллионов делений (баг 0162
// §8). Совпадение с draw.GlyphOver проверено перебором всех 16,7 млн
// сочетаний (m, c, dst) и фиксируется Test_GlyphMask_MatchesFontDrawer.
func blitGlyph(dst *image.RGBA, gm *glyphMask, x, y int, src *image.Uniform) {
	if gm == nil || gm.img == nil || gm.img.Bounds().Empty() {
		return
	}
	dp := image.Pt(x+gm.dx, y+gm.dy)
	if c, ok := src.C.(color.RGBA); ok {
		blitMaskOver(dst, gm.img, dp, c)
		return
	}
	draw.DrawMask(dst, gm.img.Bounds().Add(dp), src, image.Point{},
		gm.img, gm.img.Bounds().Min, draw.Over)
}

// blitMaskOver накладывает маску глифа цветом c (см. blitGlyph).
func blitMaskOver(dst *image.RGBA, mask *image.Alpha, dp image.Point,
	c color.RGBA) {
	mb := mask.Bounds()
	r := mb.Add(dp).Intersect(dst.Bounds())
	if r.Empty() {
		return
	}
	// Пиксель маски, соответствующий левому верхнему пикселю r.
	mp := mask.PixOffset(mb.Min.X+r.Min.X-dp.X, mb.Min.Y+r.Min.Y-dp.Y)
	cr, cg, cb, ca := uint32(c.R), uint32(c.G), uint32(c.B), uint32(c.A)
	w := r.Dx() * 4
	for py := r.Min.Y; py < r.Max.Y; py++ {
		di := dst.PixOffset(r.Min.X, py)
		for i := 0; i < w; i += 4 {
			m := uint32(mask.Pix[mp+i/4])
			if m == 0 {
				continue
			}
			u := 255 - m
			p := dst.Pix[di+i : di+i+4 : di+i+4]
			p[0] = uint8(257 * (uint32(p[0])*u + cr*m) / 65280)
			p[1] = uint8(257 * (uint32(p[1])*u + cg*m) / 65280)
			p[2] = uint8(257 * (uint32(p[2])*u + cb*m) / 65280)
			p[3] = uint8(257 * (uint32(p[3])*u + ca*m) / 65280)
		}
		mp += mask.Stride
	}
}

// isBoxRune сообщает, что руна - псевдографика (рамки и блоки).
func isBoxRune(r rune) bool { return r >= 0x2500 && r <= 0x259f }

// boxMainHasGlyph сообщает, есть ли символ псевдографики в ОСНОВНОМ
// начертании (переменная - тесты включают векторную отрисовку, не подменяя
// шрифт).
var boxMainHasGlyph = func(fs *fontSet, r rune, bold, italic bool) bool {
	return fs.mainHasGlyph(r, bold, italic)
}

// drawDecorations рисует подчёркивание и зачёркивание.
func (t *Terminal) drawDecorations(img *image.RGBA, rect image.Rectangle, cell vt.Cell,
	col color.RGBA, cellH float64) {
	switch cell.Underline() {
	case vt.UnderlineNone:
	default:
		y := rect.Max.Y - 2
		t.fillRect(img, image.Rect(rect.Min.X, y, rect.Max.X, y+1), col)
	}
	if cell.A&vt.AttrStrike != 0 {
		y := rect.Min.Y + int(cellH/2)
		t.fillRect(img, image.Rect(rect.Min.X, y, rect.Max.X, y+1), col)
	}
}

// fillRect заливает прямоугольник цветом (альфа учитывается: цвет
// премультиплицируется, см. premul).
func (t *Terminal) fillRect(img *image.RGBA, r image.Rectangle, c color.RGBA) {
	if r.Empty() {
		return
	}
	draw.Draw(img, r.Intersect(img.Bounds()), &image.Uniform{premul(c)}, image.Point{}, draw.Over)
}

// strokeRect рисует рамку толщиной 1 пиксель.
func (t *Terminal) strokeRect(img *image.RGBA, r image.Rectangle, c color.RGBA) {
	t.fillRect(img, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+1), c)
	t.fillRect(img, image.Rect(r.Min.X, r.Max.Y-1, r.Max.X, r.Max.Y), c)
	t.fillRect(img, image.Rect(r.Min.X, r.Min.Y, r.Min.X+1, r.Max.Y), c)
	t.fillRect(img, image.Rect(r.Max.X-1, r.Min.Y, r.Max.X, r.Max.Y), c)
}

// blend смешивает цвета: t=0 - a, t=1 - b.
func blend(a, b color.RGBA, t float64) color.RGBA {
	mix := func(x, y uint8) uint8 {
		return uint8(float64(x)*(1-t) + float64(y)*t)
	}
	return color.RGBA{R: mix(a.R, b.R), G: mix(a.G, b.G), B: mix(a.B, b.B), A: 0xff}
}

// EOF: "render.go"
