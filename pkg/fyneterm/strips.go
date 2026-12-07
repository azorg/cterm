// File: "strips.go"

package fyneterm

import (
	"fmt"
	"image"
	"image/draw"
	"math"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
)

/*
Полосы кадра (баг 0162 §8.7).

Fyne создаёт отдельную текстуру на КАЖДЫЙ canvas-объект и при Refresh
перезаливает её целиком. Кадр одним canvas.Raster означал 6,2 МБ
(1800x855x4) на каждую перерисовку - даже когда менялась одна строка
курсора. Поэтому кадр разделён на горизонтальные полосы: у каждой свой
canvas.Raster и своя текстура, а Refresh получают только полосы,
пересекающие изменённые строки/накладки (composeFrame возвращает их
прямоугольники).

Пиксели кадра остаются в ОДНОМ буфере (t.buf), а полоса - представление
(view) своей части буфера с Bounds().Min = (0,0) и общей памятью: оба
отрисовщика Fyne (GL через TexImage2D и software через draw.Draw) забирают
пиксели полосы напрямую, без копирования и без сдвигов. Ширина полосы
равна ширине кадра, поэтому строки в памяти идут подряд (Stride совпадает
со шириной кадра) - именно это позволяет отдать пиксели в GL одним куском.

Полоса НЕ может быть меньше строки сетки или «рвать» её: прямоугольники
изменений - целые полосы строк (rowBand), а полоса кадра их пересекает.
Решение о перерисовке принимается ОДИН раз на цикл отрисовки (Refresh), а
генераторы полос только отдают готовые представления; поэтому порядок
вызова генераторов Fyne не важен.
*/

// Параметры нарезки кадра на полосы. Цель - не мельчить объекты (draw
// call на каждую полосу) и не перезаливать лишние мегабайты: при 180x45
// полоса в 2 строки даёт ~23 объекта и ~0,3 МБ на строку курсора.
const (
	stripTargetCellRows = 2  // целевая высота полосы, строк сетки
	stripMinPixelHeight = 8  // не делать полосы тоньше (мелкий шрифт)
	stripMaxCount       = 32 // предел числа объектов на кадр (draw call)
)

// stripRaster - полоса кадра: отдельный canvas.Raster и его пиксельная
// полоса в координатах кадра.
type stripRaster struct {
	raster *canvas.Raster
	band   image.Rectangle
}

// layoutStrips пересобирает полосы под размер виджета Fyne. Вызывается из
// renderer.Layout; при том же размере и масштабе ничего не делает.
func (r *renderer) layoutStrips(size fyne.Size) {
	scale := r.term.scale
	if s := canvasScaleOf(r.term); s > 0 {
		scale = s
	}
	if scale <= 0 {
		scale = 1
	}
	pw := int(math.Round(float64(size.Width) * scale))
	ph := int(math.Round(float64(size.Height) * scale))
	if pw < 1 {
		pw = 1
	}
	if ph < 1 {
		ph = 1
	}
	if r.pw == pw && r.ph == ph && math.Abs(r.scale-scale) < 0.001 &&
		len(r.strips) > 0 {
		return
	}
	r.pw, r.ph, r.scale = pw, ph, scale
	r.rebuildStrips()
}

// rebuildStrips создаёт полосы заново под r.pw x r.ph.
func (r *renderer) rebuildStrips() {
	t := r.term
	// Буфер кадра: представления полос ссылаются на его пиксели.
	t.buf.get(r.pw, r.ph)

	cellH := t.pxCellH
	if cellH < 1 {
		cellH = 1
	}
	bandH := int(math.Round(stripTargetCellRows * cellH))
	if bandH < stripMinPixelHeight {
		bandH = stripMinPixelHeight
	}
	if n := (r.ph + bandH - 1) / bandH; n > stripMaxCount {
		bandH = (r.ph + stripMaxCount - 1) / stripMaxCount
		if bandH < 1 {
			bandH = 1
		}
	}

	r.strips = r.strips[:0]
	r.objects = r.objects[:0]
	for y := 0; y < r.ph; y += bandH {
		y1 := y + bandH
		if y1 > r.ph {
			y1 = r.ph
		}
		s := &stripRaster{band: image.Rect(0, y, r.pw, y1)}
		s.raster = canvas.NewRaster(r.stripGenerator(s))
		s.raster.ScaleMode = canvas.ImageScaleFastest
		// Пиксельная полоса -> единицы Fyne ровно обратным делением на
		// масштаб: Fyne снова умножит и округлит, получив те же пиксели.
		s.raster.Move(fyne.NewPos(0, float32(float64(y)/r.scale)))
		s.raster.Resize(fyne.NewSize(
			float32(float64(r.pw)/r.scale),
			float32(float64(s.band.Dy())/r.scale)))
		r.strips = append(r.strips, s)
		r.objects = append(r.objects, s.raster)
	}
	// Полосы новые: следующий генератор обязан собрать кадр заново.
	r.seq++
	t.composed = 0
}

// refreshStrips собирает кадр и просит Fyne перерисовать только полосы с
// изменениями. Кадр без изменений (мигание курсора вне видимой области,
// «тихий» Refresh) не вызывает ни одной заливки текстуры.
func (r *renderer) refreshStrips() {
	if r.pw <= 0 || r.ph <= 0 || len(r.strips) == 0 {
		// Раскладки ещё не было: пусть генераторы соберут кадр сами.
		for _, s := range r.strips {
			s.raster.Refresh()
		}
		return
	}
	r.seq++
	rects, full := r.compose(r.seq)
	if full {
		for _, s := range r.strips {
			s.raster.Refresh()
		}
		if os.Getenv("ZZSTRIP") != "" {
			fmt.Fprintf(os.Stderr, "ZZSTRIP full=true (all %d)\n", len(r.strips))
		}
		return
	}
	n := 0
	for _, s := range r.strips {
		if rectsHit(rects, s.band) {
			s.raster.Refresh()
			n++
		}
	}
	if os.Getenv("ZZSTRIP") != "" {
		fmt.Fprintf(os.Stderr, "ZZSTRIP full=%v rects=%v refresh=%d/%d\n", full, rects, n, len(r.strips))
	}
}

// compose собирает кадр не более одного раза за цикл отрисовки seq.
func (r *renderer) compose(seq uint64) ([]image.Rectangle, bool) {
	t := r.term
	if t.composed == seq {
		return t.frameRects, t.frameFull
	}
	_, rects, full := t.composeFrame(r.pw, r.ph)
	t.composed = seq
	return rects, full
}

// stripGenerator возвращает генератор Fyne для полосы: кадр к этому
// моменту уже собран (или собирается здесь), остаётся отдать его часть.
func (r *renderer) stripGenerator(s *stripRaster) func(w, h int) image.Image {
	return func(w, h int) image.Image {
		r.drawStrip(s)
		return r.term.stripView(s.band, w, h)
	}
}

// drawStrip - полоса отрисована: Fyne запросил её пиксели.
//
// Кадр собран из снимка экрана, а вывод программы мог прийти ПОСЛЕ снимка:
// тогда в кадр он не попал. Если заказать кадр в тот момент было нельзя
// (виджета нет на полотне, первого кадра ещё не было), запрос остался бы
// невыполненным, и изменения пропали бы навсегда - новая вкладка оставалась
// без строки приглашения оболочки (баг 0026). Поэтому кадр, не покрывший
// такие запросы, повторяется.
func (r *renderer) drawStrip(s *stripRaster) {
	r.compose(r.seq)
	// Кадр отмечен отрисованным ДО заявки: иначе повторный кадр снова
	// попал бы в «заказать нельзя» и не был бы поставлен вовсе.
	r.term.markPainted()
	if r.term.paintStale() {
		planRepaint(r.term)
	}
}

// rectsHit сообщает, пересекает ли полоса хотя бы один изменённый
// прямоугольник кадра.
func rectsHit(rects []image.Rectangle, band image.Rectangle) bool {
	for _, r := range rects {
		if r.Overlaps(band) {
			return true
		}
	}
	return false
}

// stripView отдаёт представление полосы в буфере кадра: общая память, свой
// прямоугольник с Min = (0,0) и полная ширина кадра.
//
// w, h - размер, который запросил Fyne (округлённый размер полосы в
// пикселях). Он должен совпасть с полосой; расхождение возможно только на
// округлении дробного масштаба, и тогда берётся высота Fyne, чтобы
// текстура не растягивалась.
func (t *Terminal) stripView(band image.Rectangle, w, h int) image.Image {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	img := t.buf.img
	if img == nil {
		return image.NewRGBA(image.Rect(0, 0, w, h))
	}
	b := band
	if h != b.Dy() {
		b.Max.Y = b.Min.Y + h
	}
	b = b.Intersect(img.Bounds())
	if b.Empty() {
		return image.NewRGBA(image.Rect(0, 0, w, h))
	}
	if b.Min.X != img.Rect.Min.X || b.Dx() != w || w != img.Rect.Dx() {
		// Ширина полосы обязана совпадать с шириной кадра: только тогда
		// строки в памяти лежат подряд. Иначе (не должно случаться) -
		// отдаём копию нужного размера.
		dst := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.Draw(dst, dst.Bounds(), img, image.Pt(b.Min.X, b.Min.Y), draw.Src)
		return dst
	}
	return &image.RGBA{
		Pix:    img.Pix[img.PixOffset(b.Min.X, b.Min.Y):],
		Stride: img.Stride,
		Rect:   image.Rect(0, 0, img.Rect.Dx(), b.Dy()),
	}
}

// EOF: "strips.go"
