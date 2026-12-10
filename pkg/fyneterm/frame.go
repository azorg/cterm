// File: "frame.go"

package fyneterm

import (
	"image"
	"image/draw"
	"math"

	"github.com/azorg/cterm/pkg/vt"
)

/*
Инкрементальный кадр (баг 0162 §8).

Раньше каждый кадр перерисовывал ВСЕ клетки сетки и все накладки. После
кэша масок глифов и кэша фона (баг 0162 §4) кадр 1800x855 стоит ~80 мс, а
мигание курсора (перерисовка раз в 530 мс) заставляло платить эту цену
целиком.

Теперь виджет помнит СВОЙ прошлый кадр (содержимое сетки и картинку в
буфере) и перерисовывает только строки, которые действительно изменились,
плюс строку курсора. Решение принимается по СРАВНЕНИЮ снимков сетки, а не
по отметкам «грязных» строк эмулятора: сравнение 8100 клеток стоит доли
миллисекунды и не может «пропустить» изменение (ошибка отметок давала бы
застрявший кадр - худший из возможных дефектов отрисовки).

Полная перерисовка нужна, когда меняется не содержимое сетки, а всё
остальное: геометрия (размер растра, метрики клетки, отступы центрирования,
число колонок/строк), тема, прозрачность и подложка, выделение, «звонок»
(BEL), а также при промахе кэша фона (frameKey).

Накладки (полоса прокрутки, номер плитки, плашка размера) рисуются с
прозрачностью, поэтому повторное наложение поверх самих себя темнило бы
их. Для них сохраняется копия пикселей под накладкой (overlaySave): кадр
начинается с восстановления копии, а после перерисовки строк накладки
рисуются заново. Так отрисовка накладки становится идемпотентной, и
инкрементальный кадр даёт ТО ЖЕ изображение, что и полный.
*/

// frameGeom - геометрия кадра: размер растра, метрики клетки, отступы
// центрирования сетки и число колонок/строк.
type frameGeom struct {
	w, h  int
	cellW float64
	cellH float64
	cols  int
	rows  int
	padX  float64
	padY  float64
}

// pxX возвращает пиксельную границу колонки по её индексу.
func (g frameGeom) pxX(col int) int {
	return int(g.padX + math.Round(float64(col)*g.cellW))
}

// pxY возвращает пиксельную границу строки по её индексу.
func (g frameGeom) pxY(row int) int {
	return int(g.padY + math.Round(float64(row)*g.cellH))
}

// rowBand возвращает пиксельную полосу строки (обрезается по кадру).
func (g frameGeom) rowBand(row int) image.Rectangle {
	r := image.Rect(0, g.pxY(row), g.w, g.pxY(row+1))
	return r.Intersect(image.Rect(0, 0, g.w, g.h))
}

// frameKey - всё, кроме содержимого сетки, от чего зависит кадр. Смена
// любого поля требует ПОЛНОЙ перерисовки: инкрементальный кадр обновляет
// только строки, поэтому фон/отступы/цвета «сами» не обновятся.
type frameKey struct {
	geom     frameGeom
	theme    uint64 // сводка темы (палитра и основные цвета)
	font     uint64 // поколение набора шрифтов (начертание/жирность/файл)
	bg       bgStamp
	opacity  float64
	selStart int
	selEnd   int
	flash    bool
}

// themeStamp - компактная сводка темы для ключа кадра: палитра 256 цветов
// и основные цвета (сравнивать vt.Theme напрямую нельзя - в нём срезы).
func themeStamp(th *vt.Theme) uint64 {
	const (
		offset = 14695981039346656037
		prime  = 1099511628211
	)
	h := uint64(offset)
	add := func(r, g, b, a uint8) {
		for _, c := range [4]uint8{r, g, b, a} {
			h ^= uint64(c)
			h *= prime
		}
	}
	for _, c := range th.Palette {
		add(c.R, c.G, c.B, c.A)
	}
	for _, c := range []struct{ r, g, b, a uint8 }{
		{th.Background.R, th.Background.G, th.Background.B, th.Background.A},
		{th.Foreground.R, th.Foreground.G, th.Foreground.B, th.Foreground.A},
		{th.Cursor.R, th.Cursor.G, th.Cursor.B, th.Cursor.A},
		{th.Selection.R, th.Selection.G, th.Selection.B, th.Selection.A},
		{th.BgDefault.R, th.BgDefault.G, th.BgDefault.B, th.BgDefault.A},
	} {
		add(c.r, c.g, c.b, c.a)
	}
	return h
}

// rowsDiffer сравнивает две строки сетки по клеткам и комбинирующим
// символам: true - строку надо перерисовать.
func rowsDiffer(cur, prev []vt.Cell, curEx, prevEx []string, cols, y int) bool {
	i := y * cols
	// Инвариант: в снимке ровно cols*rows клеток (баг 0030). При
	// нарушении считаем строку изменившейся - так кадр перерисуется,
	// а не упадёт с "index out of range".
	if i+cols > len(cur) || i+cols > len(prev) ||
		i+cols > len(curEx) || i+cols > len(prevEx) {
		return true
	}
	for x := 0; x < cols; x++ {
		j := i + x
		if cur[j] != prev[j] || curEx[j] != prevEx[j] {
			return true
		}
	}
	return false
}

// frameOverlays - накладки кадра, зафиксированные на момент отрисовки.
//
// Видимость и положение полосы прокрутки (автоскрытие) и плашки размера
// (таймер) зависят от ВРЕМЕНИ. Пересчитывать их между отрисовкой кадра и
// его эталоном (самопроверка CTERM_FRAME_CHECK) нельзя: состояние может
// измениться в пределах кадра, и проверка дала бы ложное расхождение
// (плашка успевала истечь между отрисовкой и эталоном). Поэтому набор
// накладок считается ОДИН раз в начале кадра и используется и кадром, и
// эталоном.
type frameOverlays struct {
	bar    image.Rectangle
	barOn  bool
	pane   paneSign
	paneOn bool
	hint   image.Rectangle
	lines  hintLines
	hintOn bool
	// Ручки выделения пальцем (SPEC-TOUCH §5): рисуются только в режиме
	// выделения, поэтому в обычном кадре накладок не прибавляется.
	hs, he     image.Rectangle
	hsOn, heOn bool
}

// overlaySave - пиксели кадра ПОД накладкой (полоса прокрутки, номер
// плитки, плашка). Накладки полупрозрачные: повторное наложение поверх
// себя темнило бы их, поэтому кадр начинается с восстановления копии.
type overlaySave struct {
	rect image.Rectangle
	img  *image.RGBA
}

// save сохраняет пиксели кадра под прямоугольником r (буфер переиспользуется).
func (s *overlaySave) save(dst *image.RGBA, r image.Rectangle) {
	r = r.Intersect(dst.Bounds())
	if r.Empty() {
		s.rect = image.Rectangle{}
		return
	}
	n := 4 * r.Dx() * r.Dy()
	if s.img == nil || cap(s.img.Pix) < n {
		s.img = &image.RGBA{Pix: make([]byte, n)}
	}
	img := s.img
	img.Pix = img.Pix[:n]
	img.Stride = 4 * r.Dx()
	img.Rect = image.Rect(0, 0, r.Dx(), r.Dy())
	draw.Draw(img, img.Bounds(), dst, r.Min, draw.Src)
	s.rect = r
}

// restore возвращает сохранённые пиксели в кадр и СБРАСЫВАЕТ
// прямоугольник: копия одноразовая.
//
// Накладка может ИСЧЕЗНУТЬ (плашка размера истекла, полоса прокрутки
// автоскрылась). Если восстанавливать копию на каждом следующем кадре,
// то изменения содержимого под этой областью будут стираться сразу после
// перерисовки строки - область «замерзает» со старым изображением (баг
// 0162 §10.4). Поэтому restore одноразовый: новый прямоугольник
// появляется только при повторном сохранении (drawOverlays).
func (s *overlaySave) restore(dst *image.RGBA) {
	if s.img == nil || s.rect.Empty() {
		return
	}
	draw.Draw(dst, s.rect, s.img, image.Point{}, draw.Src)
	s.rect = image.Rectangle{}
}

// EOF: "frame.go"
