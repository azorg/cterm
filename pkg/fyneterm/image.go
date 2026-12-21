// File: "image.go"

package fyneterm

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"io"
	"math"

	_ "image/gif"  // регистрация декодера GIF
	_ "image/jpeg" // регистрация декодера JPEG
	_ "image/png"  // регистрация декодера PNG
	"os"

	_ "golang.org/x/image/webp" // регистрация декодера WebP (SPEC W7a)
)

// Пределы декодирования изображений (защита от OOM-бомб).
const (
	maxImageBytes  = 16 << 20
	maxImageDim    = 16384
	maxImagePixels = 64 << 20
)

// scaleCover масштабирует изображение так, чтобы оно заполнило w×h
// (лишнее обрезается по центру). Простое масштабирование ближайшим
// соседом: подложка размывается или затемняется, поэтому качество
// интерполяции не критично, а скорость важна.
func scaleCover(src image.Image, w, h int) *image.RGBA {
	if w <= 0 || h <= 0 {
		return image.NewRGBA(image.Rect(0, 0, 1, 1))
	}
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	if sw <= 0 || sh <= 0 {
		return dst
	}
	// Коэффициент «заполнить целиком».
	scaleX := float64(w) / float64(sw)
	scaleY := float64(h) / float64(sh)
	scale := scaleX
	if scaleY > scaleX {
		scale = scaleY
	}
	// Смещение для центрирования.
	offX := (float64(sw)*scale - float64(w)) / 2
	offY := (float64(sh)*scale - float64(h)) / 2
	// Быстрый путь: приводим источник к *image.RGBA (если он уже такой -
	// без копии) и копируем пиксели напрямую по Pix. Старый путь звал
	// src.At/dst.Set на каждый пиксель (интерфейсы + премультипликация) -
	// на ARMv7 масштаб 1920x1080 -> 1800x855 стоил ~641 мс; это одна из
	// двух причин задержки при включении прозрачности (0162 §5.5).
	s := toRGBA(src)
	sb = s.Bounds()
	sw, sh = sb.Dx(), sb.Dy()
	if sw <= 0 || sh <= 0 {
		return dst
	}
	// Горизонтальные индексы одинаковы для всех строк - считаем один раз.
	xs := make([]int, w)
	for x := 0; x < w; x++ {
		sx := int((float64(x)+offX)/scale) + sb.Min.X
		if sx < sb.Min.X {
			sx = sb.Min.X
		}
		if sx >= sb.Max.X {
			sx = sb.Max.X - 1
		}
		xs[x] = sx
	}
	for y := 0; y < h; y++ {
		sy := int((float64(y)+offY)/scale) + sb.Min.Y
		if sy < sb.Min.Y {
			sy = sb.Min.Y
		}
		if sy >= sb.Max.Y {
			sy = sb.Max.Y - 1
		}
		sp := s.PixOffset(sb.Min.X, sy)
		dp := dst.PixOffset(0, y)
		for x, sx := range xs {
			so := sp + (sx-sb.Min.X)*4
			do := dp + x*4
			dst.Pix[do] = s.Pix[so]
			dst.Pix[do+1] = s.Pix[so+1]
			dst.Pix[do+2] = s.Pix[so+2]
			dst.Pix[do+3] = s.Pix[so+3]
		}
	}
	return dst
}

// boxBlur размывает изображение прямоугольным фильтром radius пикселей
// (два прохода: по строкам и по столбцам).
func boxBlur(src *image.RGBA, radius int) *image.RGBA {
	if radius < 1 {
		return src
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	tmp := image.NewRGBA(b)
	dst := image.NewRGBA(b)

	// Быстрые проходы без замыканий и без PixOffset на каждый пиксель:
	// окно - скользящая сумма, пиксели - прямая индексация Pix. Старый
	// вариант (замыкания get/set) стоил ~1197 мс на ARMv7 при r=8 -
	// вторая причина задержки при включении прозрачности (0162 §5.5).
	//
	// Деление sr/count (три на пиксель) на ARMv7 без аппаратного деления -
	// основная оставшаяся стоимость. Внутри строки count постоянен
	// (2*radius+1, у краёв меньше), поэтому для него строится таблица
	// sr/k (точное целочисленное деление), а у краёв (единицы пикселей)
	// остаётся прямое деление.
	kmin := 2*radius + 1
	if kmin > w && w > 0 {
		kmin = w
	}
	if kmin < 1 {
		kmin = 1
	}
	table := make([]uint8, 255*kmin+1)
	for i := range table {
		table[i] = uint8(uint32(i) / uint32(kmin))
	}
	kfull := uint32(kmin)

	// Проход по строкам.
	for y := 0; y < h; y++ {
		sp := src.Pix[src.PixOffset(b.Min.X, b.Min.Y+y):]
		tp := tmp.Pix[tmp.PixOffset(b.Min.X, b.Min.Y+y):]
		var sr, sg, sb uint32
		count := uint32(0)
		for i := 0; i <= radius && i < w; i++ {
			p := i * 4
			sr += uint32(sp[p])
			sg += uint32(sp[p+1])
			sb += uint32(sp[p+2])
			count++
		}
		for i := 0; i < w; i++ {
			if count > 0 {
				p := i * 4
				if count == kfull && int(sr) < len(table) {
					tp[p] = table[sr]
					tp[p+1] = table[sg]
					tp[p+2] = table[sb]
				} else {
					tp[p] = uint8(sr / count)
					tp[p+1] = uint8(sg / count)
					tp[p+2] = uint8(sb / count)
				}
				tp[p+3] = 0xff
			}
			if out := i - radius; out >= 0 && out < w {
				p := out * 4
				sr -= uint32(sp[p])
				sg -= uint32(sp[p+1])
				sb -= uint32(sp[p+2])
				count--
			}
			if in := i + radius + 1; in >= 0 && in < w {
				p := in * 4
				sr += uint32(sp[p])
				sg += uint32(sp[p+1])
				sb += uint32(sp[p+2])
				count++
			}
		}
	}
	// Проход по столбцам (своя длина - своя таблица).
	kmin = 2*radius + 1
	if kmin > h && h > 0 {
		kmin = h
	}
	if kmin < 1 {
		kmin = 1
	}
	table = make([]uint8, 255*kmin+1)
	for i := range table {
		table[i] = uint8(uint32(i) / uint32(kmin))
	}
	kfull = uint32(kmin)
	stride := tmp.Stride
	for x := 0; x < w; x++ {
		sp := tmp.Pix[tmp.PixOffset(b.Min.X+x, b.Min.Y):]
		dp := dst.Pix[dst.PixOffset(b.Min.X+x, b.Min.Y):]
		var sr, sg, sb uint32
		count := uint32(0)
		for i := 0; i <= radius && i < h; i++ {
			p := i * stride
			sr += uint32(sp[p])
			sg += uint32(sp[p+1])
			sb += uint32(sp[p+2])
			count++
		}
		for i := 0; i < h; i++ {
			if count > 0 {
				p := i * stride
				if count == kfull && int(sr) < len(table) {
					dp[p] = table[sr]
					dp[p+1] = table[sg]
					dp[p+2] = table[sb]
				} else {
					dp[p] = uint8(sr / count)
					dp[p+1] = uint8(sg / count)
					dp[p+2] = uint8(sb / count)
				}
				dp[p+3] = 0xff
			}
			if out := i - radius; out >= 0 && out < h {
				p := out * stride
				sr -= uint32(sp[p])
				sg -= uint32(sp[p+1])
				sb -= uint32(sp[p+2])
				count--
			}
			if in := i + radius + 1; in >= 0 && in < h {
				p := in * stride
				sr += uint32(sp[p])
				sg += uint32(sp[p+1])
				sb += uint32(sp[p+2])
				count++
			}
		}
	}
	return dst
}

// LoadWallpaper читает подложку из файла (PNG/JPEG/GIF).
func LoadWallpaper(path string) (image.Image, error) {
	if fi, err := os.Lstat(path); err == nil {
		if fi.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("wallpaper: %q is a symlink", path)
		}
	} else {
		return nil, err
	}
	f, err := openReadNoFollow(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() || fi.Size() > maxImageBytes {
		return nil, fmt.Errorf("wallpaper: %q is not a regular file or is too large", path)
	}
	data, err := io.ReadAll(io.LimitReader(f, maxImageBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxImageBytes {
		return nil, fmt.Errorf("wallpaper: %q is too large", path)
	}
	return decodeImageFile(data)
}

// decodeImageFile декодирует картинку из памяти с проверкой размеров до
// полного декодирования (защита от decompression bomb).
func decodeImageFile(data []byte) (image.Image, error) {
	if len(data) > maxImageBytes {
		return nil, fmt.Errorf("image: file too large")
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > maxImageDim ||
		cfg.Height > maxImageDim || cfg.Width*cfg.Height > maxImagePixels {
		return nil, fmt.Errorf("image: dimensions %dx%d too large",
			cfg.Width, cfg.Height)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	return img, err
}

// drawOpaque копирует изображение в приёмник (утилита для тестов).
func drawOpaque(dst draw.Image, src image.Image) {
	draw.Draw(dst, dst.Bounds(), src, image.Point{}, draw.Src)
}

// toRGBA приводит изображение к *image.RGBA с началом координат (0,0):
// если тип и границы уже подходят, копии не делает.
func toRGBA(src image.Image) *image.RGBA {
	if r, ok := src.(*image.RGBA); ok && r.Bounds().Min == (image.Point{}) {
		return r
	}
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
	return dst
}

// cropWindow возвращает прямоугольник фона экрана, который виден в окне.
//
// screen - прямоугольник экрана, win - прямоугольник окна в тех же
// пиксельных координатах; результат - в системе координат изображения
// фона (левый верхний угол экрана = (0,0)), обрезанный по его границам.
// Если окно целиком вне экрана, возвращается пустой прямоугольник.
func cropWindow(screen, win image.Rectangle) image.Rectangle {
	rel := win.Sub(screen.Min)
	bounds := image.Rect(0, 0, screen.Dx(), screen.Dy())
	return rel.Intersect(bounds)
}

// desktopImage раскладывает картинку по прямоугольнику экрана согласно
// стилю рабочего стола и возвращает изображение размером с экран.
//
// Непокрытые области (стили «по центру» и «вписать») остаются
// прозрачными: вызывающий рисует их поверх фона темы.
func desktopImage(src image.Image, screen image.Rectangle, style DesktopStyle) *image.RGBA {
	w, h := screen.Dx(), screen.Dy()
	if w <= 0 || h <= 0 {
		w, h = 1, 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	if sw <= 0 || sh <= 0 {
		return dst
	}
	full := image.Rect(0, 0, w, h)
	switch style {
	case DesktopStretched:
		drawScaled(dst, src, full)
	case DesktopCentered:
		drawScaled(dst, src, centeredRect(image.Rect(0, 0, sw, sh), full))
	case DesktopTiled:
		drawTiled(dst, src)
	case DesktopScaled:
		factor := math.Min(float64(w)/float64(sw), float64(h)/float64(sh))
		box := centeredRect(image.Rect(0, 0, scaledLen(sw, factor),
			scaledLen(sh, factor)), full)
		drawScaled(dst, src, box)
	default: // DesktopZoomed
		factor := math.Max(float64(w)/float64(sw), float64(h)/float64(sh))
		box := centeredRect(image.Rect(0, 0, scaledLen(sw, factor),
			scaledLen(sh, factor)), full)
		drawScaled(dst, src, box)
	}
	return dst
}

// scaledLen возвращает длину после масштабирования (минимум 1 пиксель).
func scaledLen(n int, factor float64) int {
	v := int(math.Round(float64(n) * factor))
	if v < 1 {
		return 1
	}
	return v
}

// centeredRect центрирует прямоугольник size внутри area (с отсечением
// по границам area не требуется - это делает drawScaled).
func centeredRect(size, area image.Rectangle) image.Rectangle {
	x := area.Min.X + (area.Dx()-size.Dx())/2
	y := area.Min.Y + (area.Dy()-size.Dy())/2
	return image.Rect(x, y, x+size.Dx(), y+size.Dy())
}

// drawScaled рисует src в прямоугольнике box приёмника dst методом
// ближайшего соседа (подложка размывается/затемняется, качество
// интерполяции не критично, а скорость важна). Часть box за границами
// dst отсекается.
func drawScaled(dst *image.RGBA, src image.Image, box image.Rectangle) {
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	if sw <= 0 || sh <= 0 || box.Empty() {
		return
	}
	clip := box.Intersect(dst.Bounds())
	if clip.Empty() {
		return
	}
	// Быстрый путь (см. scaleCover): источник - в *image.RGBA, пиксели
	// копируются напрямую по Pix, индексы по X считаются один раз.
	s := toRGBA(src)
	sb = s.Bounds()
	sw, sh = sb.Dx(), sb.Dy()
	if sw <= 0 || sh <= 0 {
		return
	}
	xs := make([]int, clip.Dx())
	for i := 0; i < len(xs); i++ {
		x := clip.Min.X + i
		sx := sb.Min.X + (x-box.Min.X)*sw/box.Dx()
		if sx < sb.Min.X {
			sx = sb.Min.X
		}
		if sx >= sb.Max.X {
			sx = sb.Max.X - 1
		}
		xs[i] = sx
	}
	for y := clip.Min.Y; y < clip.Max.Y; y++ {
		sy := sb.Min.Y + (y-box.Min.Y)*sh/box.Dy()
		if sy >= sb.Max.Y {
			sy = sb.Max.Y - 1
		}
		sp := s.PixOffset(sb.Min.X, sy)
		dp := dst.PixOffset(clip.Min.X, y)
		for i, sx := range xs {
			so := sp + (sx-sb.Min.X)*4
			do := dp + i*4
			dst.Pix[do] = s.Pix[so]
			dst.Pix[do+1] = s.Pix[so+1]
			dst.Pix[do+2] = s.Pix[so+2]
			dst.Pix[do+3] = s.Pix[so+3]
		}
	}
}

// drawTiled заполняет dst копиями src натурального размера (мозаика от
// левого верхнего угла).
func drawTiled(dst *image.RGBA, src image.Image) {
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	if sw <= 0 || sh <= 0 {
		return
	}
	b := dst.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y += sh {
		for x := b.Min.X; x < b.Max.X; x += sw {
			draw.Draw(dst, image.Rect(x, y, x+sw, y+sh).Intersect(b), src, sb.Min, draw.Src)
		}
	}
}

// EOF: "image.go"
