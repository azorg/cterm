// File: "graphics.go"

package fyneterm

import (
	"image"
	"math"
	"sort"

	"github.com/azorg/cterm/pkg/vt"
)

/*
Отрисовка терминальных изображений (SPEC IMG).

Движок (pkg/vt) декодирует sixel/kitty/iTerm2 в RGBA и хранит размещения в
клетках экрана. Виджет получает видимые размещения (VisibleImages), рисует
их прямо в полосы кадра (буфер *image.RGBA) ближайшим соседом.

Кадр остаётся ИНКРЕМЕНТАЛЬНЫМ: снимок изображений сравнивается с прошлым
(rev, геометрия, источник), и при различии помечаются строки, пересекающие
старое и новое размещение. При перерисовке строки изображения рисуются
заново только в пределах изменённых полос строк - так инкрементальный кадр
совпадает с полным (и полупрозрачные пиксели не накладываются дважды).
*/

// imageBlendMax - полная шкала альфы (8 бит).
const imageBlendMax = 255

// imageRect возвращает пиксельный прямоугольник размещения в кадре.
func imageRect(g frameGeom, p vt.GraphicPlacement) image.Rectangle {
	x0 := g.pxX(p.Col) + int(math.Round(p.OffsetX*g.cellW))
	y0 := g.pxY(p.Row) + int(math.Round(p.OffsetY*g.cellH))
	w := int(math.Round(p.Cols * g.cellW))
	h := int(math.Round(p.Rows * g.cellH))
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	return image.Rect(x0, y0, x0+w, y0+h)
}

// sameImagePlacement сообщает, что размещение не изменилось с прошлого
// кадра (сравниваются друг с другом текущий и прошлый снимки).
func sameImagePlacement(a, b vt.GraphicPlacement) bool {
	return a.ID == b.ID && a.Revision == b.Revision &&
		a.Protocol == b.Protocol &&
		a.ImageWidth == b.ImageWidth && a.ImageHeight == b.ImageHeight &&
		a.Col == b.Col && a.Row == b.Row &&
		a.Cols == b.Cols && a.Rows == b.Rows &&
		a.OffsetX == b.OffsetX && a.OffsetY == b.OffsetY &&
		a.SrcX == b.SrcX && a.SrcY == b.SrcY &&
		a.SrcW == b.SrcW && a.SrcH == b.SrcH && a.Z == b.Z
}

// imagesDirtyRows добавляет к строкам перерисовки строки, пересекающие
// появившиеся, изменившиеся или исчезнувшие изображения.
func (t *Terminal) imagesDirtyRows(g frameGeom, full bool, dirty []int,
	cur, prev []vt.GraphicPlacement) []int {
	if full || len(cur) == 0 && len(prev) == 0 || len(dirty) == g.rows {
		return dirty
	}
	mark := t.frameMark
	if len(mark) < g.rows {
		mark = make([]bool, g.rows)
	}
	mark = mark[:g.rows]
	for i := range mark {
		mark[i] = false
	}
	for _, y := range dirty {
		if y >= 0 && y < g.rows {
			mark[y] = true
		}
	}
	addRows := func(p vt.GraphicPlacement) {
		r := imageRect(g, p).Intersect(image.Rect(0, 0, g.w, g.h))
		if r.Empty() {
			return
		}
		// Переводим пиксельный прямоугольник в диапазон строк сетки.
		y0 := int(math.Floor((float64(r.Min.Y) - g.padY) / g.cellH))
		y1 := int(math.Ceil((float64(r.Max.Y) - g.padY) / g.cellH))
		for y := y0; y < y1; y++ {
			if y >= 0 && y < g.rows {
				mark[y] = true
			}
		}
	}
	// Сравниваем снимки по индексам: порядок размещений стабилен, а
	// лишние пометки (при сдвиге порядка) лишь вызовут лишнюю перерисовку.
	for i := range cur {
		if i >= len(prev) || !sameImagePlacement(cur[i], prev[i]) {
			addRows(cur[i])
		}
	}
	for i := range prev {
		if i >= len(cur) || !sameImagePlacement(cur[i], prev[i]) {
			addRows(prev[i])
		}
	}
	t.frameMark = mark
	rows := t.frameDirty[:0]
	for y := 0; y < g.rows; y++ {
		if mark[y] {
			rows = append(rows, y)
		}
	}
	t.frameDirty = rows
	return rows
}

// imageClips строит полосы строк, в пределах которых нужно перерисовать
// изображения: при полном кадре - nil (весь кадр), иначе - полосы dirty.
func (t *Terminal) imageClips(g frameGeom, full bool,
	dirty []int, dst []image.Rectangle) []image.Rectangle {
	if full {
		return nil
	}
	dst = dst[:0]
	for _, y := range dirty {
		if b := g.rowBand(y); !b.Empty() {
			dst = append(dst, b)
		}
	}
	return dst
}

// paintImages рисует изображения в кадр (в порядке Z, затем в порядке
// размещения). clips - полосы, которые нужно перерисовать (nil - весь кадр).
func (t *Terminal) paintImages(img *image.RGBA, g frameGeom,
	images []vt.GraphicPlacement, clips []image.Rectangle) {
	if len(images) == 0 {
		return
	}
	sort.SliceStable(images, func(i, j int) bool {
		return images[i].Z < images[j].Z
	})
	full := image.Rect(0, 0, g.w, g.h)
	for i := range images {
		p := &images[i]
		if len(p.Pix) == 0 || p.ImageWidth <= 0 || p.ImageHeight <= 0 {
			continue
		}
		dest := imageRect(g, *p)
		if dest.Empty() || !dest.Overlaps(full) {
			continue
		}
		src := image.Rect(p.SrcX, p.SrcY, p.SrcX+p.SrcW, p.SrcY+p.SrcH)
		src = src.Intersect(image.Rect(0, 0, p.ImageWidth, p.ImageHeight))
		if src.Empty() {
			continue
		}
		if clips == nil {
			blitPlacement(img, *p, src, dest, dest.Intersect(full))
			continue
		}
		for _, cl := range clips {
			r := dest.Intersect(cl).Intersect(full)
			if !r.Empty() {
				blitPlacement(img, *p, src, dest, r)
			}
		}
	}
}

// blitPlacement копирует часть изображения p (источник src, масштаб в
// прямоугольник dstFull) в область clip приёмника dst (ближайший сосед,
// альфа-смешивание premultiplied).
func blitPlacement(dst *image.RGBA, p vt.GraphicPlacement,
	src, dstFull, clip image.Rectangle) {
	if clip.Empty() || dstFull.Empty() || src.Empty() {
		return
	}
	iw := p.ImageWidth
	pix := p.Pix
	if iw <= 0 || len(pix) == 0 {
		return
	}
	dw, dh := dstFull.Dx(), dstFull.Dy()
	sw, sh := src.Dx(), src.Dy()
	for y := clip.Min.Y; y < clip.Max.Y; y++ {
		sy := src.Min.Y + (y-dstFull.Min.Y)*sh/dh
		if sy < src.Min.Y {
			sy = src.Min.Y
		}
		if sy >= src.Max.Y {
			sy = src.Max.Y - 1
		}
		rowOff := sy * iw * 4
		do := dst.PixOffset(clip.Min.X, y)
		for x := clip.Min.X; x < clip.Max.X; x++ {
			sx := src.Min.X + (x-dstFull.Min.X)*sw/dw
			if sx < src.Min.X {
				sx = src.Min.X
			}
			if sx >= src.Max.X {
				sx = src.Max.X - 1
			}
			so := rowOff + sx*4
			if so+3 >= len(pix) || do+3 >= len(dst.Pix) {
				continue
			}
			a := pix[so+3]
			if a == 0 {
				do += 4
				continue
			}
			if a == imageBlendMax {
				copy(dst.Pix[do:do+4], pix[so:so+4])
				do += 4
				continue
			}
			ia := uint32(imageBlendMax - a)
			for c := 0; c < 3; c++ {
				dst.Pix[do+c] = uint8(uint32(pix[so+c]) +
					(uint32(dst.Pix[do+c])*ia+imageBlendMax/2)/imageBlendMax)
			}
			dst.Pix[do+3] = imageBlendMax
			do += 4
		}
	}
}
