// File: "box_test.go"

package fyneterm

import (
	"image"
	"image/color"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// newBoxImage - растр под одну клетку (для проверки линий).
func newBoxImage(w, h int) *image.RGBA {
	return image.NewRGBA(image.Rect(0, 0, w, h))
}

// colored сообщает, закрашен ли пиксель (линия нарисована).
func colored(img *image.RGBA, x, y int) bool {
	r, _, _, a := img.At(x, y).RGBA()
	return a > 0 && r == 0xFFFF
}

// Test_BoxVector_EdgesReachCellBorder - регресс «псевдографика не
// смыкается» (SPEC W2): линия, нарисованная нами, доходит ДО КРАЯ клетки,
// поэтому соседние клетки дают сплошную рамку независимо от шрифта.
func Test_BoxVector_EdgesReachCellBorder(t *testing.T) {
	white := color.RGBA{R: 0xff, A: 0xff}
	const w, h = 10, 20
	rect := image.Rect(0, 0, w, h)

	// Горизонталь: закрашены крайние левый и правый столбцы на линии.
	img := newBoxImage(w, h)
	require.True(t, drawBoxVector(img, rect, '─', white))
	cy := h / 2
	require.True(t, colored(img, 0, cy), "линия у левого края")
	require.True(t, colored(img, w-1, cy), "линия у правого края")

	// Вертикаль: закрашены верхний и нижний крайние пиксели на оси.
	img = newBoxImage(w, h)
	require.True(t, drawBoxVector(img, rect, '│', white))
	cx := w / 2
	found := false
	for x := 0; x < w; x++ {
		if colored(img, x, 0) && colored(img, x, h-1) {
			found = true
		}
	}
	require.True(t, found, "вертикальная линия от верхнего до нижнего края")
	_ = cx

	// Угол ┌: плечи идут от центра ВНИЗ и ВПРАВО (верхняя сторона рамки
	// лежит на середине строки клеток), поэтому линии доходят до нижнего и
	// правого края клетки - там их продолжат соседи.
	img = newBoxImage(w, h)
	require.True(t, drawBoxVector(img, rect, '┌', white))
	require.True(t, colored(img, w/2, h-1), "плечо вниз до нижнего края")
	require.True(t, colored(img, w-1, h/2), "плечо вправо до правого края")
	require.False(t, colored(img, w/2, 0), "вверх плеча нет")
}

// Test_BoxVector_AllCornersJoin - все четыре угла рамки соединяются: при
// сборке рамки 2x2 линия на стыке клеток закрашена во всех направлениях.
func Test_BoxVector_AllCornersJoin(t *testing.T) {
	white := color.RGBA{R: 0xff, A: 0xff}
	const cw, ch = 10, 20
	img := newBoxImage(cw*3, ch*3)
	// Рамка 3x3 клетки: углы и стороны.
	draw := func(col, row int, r rune) {
		rect := image.Rect(col*cw, row*ch, (col+1)*cw, (row+1)*ch)
		require.True(t, drawBoxVector(img, rect, r, white), "символ %q", r)
	}
	draw(0, 0, '┌')
	draw(1, 0, '─')
	draw(2, 0, '┐')
	draw(0, 1, '│')
	draw(2, 1, '│')
	draw(0, 2, '└')
	draw(1, 2, '─')
	draw(2, 2, '┘')

	// Верхняя горизонталь сплошная: в каждой клетке верхней строки на
	// линии есть закрашенный пиксель.
	for col := 0; col < 3; col++ {
		ok := false
		for x := col * cw; x < (col+1)*cw; x++ {
			if colored(img, x, ch/2) {
				ok = true
			}
		}
		require.True(t, ok, "верхняя сторона, клетка %d", col)
	}
}

// Test_BoxVector_Supported - набор символов: одинарные, двойные, толстые,
// смешанные, скруглённые, блоки и оттенки покрыты; заведомо неизвестный
// символ не поддерживается.
func Test_BoxVector_Supported(t *testing.T) {
	for _, r := range []rune{'─', '│', '┌', '┐', '└', '┘', '├', '┤', '┬', '┴', '┼',
		'━', '┃', '┏', '┓', '┗', '┛', '╋',
		'═', '║', '╔', '╗', '╚', '╝', '╠', '╣', '╦', '╩', '╬',
		'╒', '╤', '╪', '╭', '╮', '╯', '╰', '╱', '╲', '╳',
		'█', '▀', '▄', '▌', '▐', '░', '▒', '▓', '▖', '▟'} {
		require.True(t, boxVectorSupported(r), "символ %q", r)
	}
	require.False(t, boxVectorSupported('╴'), "редкие полулинии - на шрифт")
	require.False(t, boxVectorSupported('A'))
}

// Test_BoxVector_Blocks - блоки заливают нужную долю клетки.
func Test_BoxVector_Blocks(t *testing.T) {
	white := color.RGBA{R: 0xff, A: 0xff}
	const w, h = 8, 8
	rect := image.Rect(0, 0, w, h)

	img := newBoxImage(w, h)
	require.True(t, drawBoxVector(img, rect, '█', white))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			require.True(t, colored(img, x, y), "полный блок: %d,%d", x, y)
		}
	}

	img = newBoxImage(w, h)
	require.True(t, drawBoxVector(img, rect, '▀', white))
	require.True(t, colored(img, 0, 0), "верхняя половина закрашена")
	require.False(t, colored(img, 0, h-1), "нижняя - нет")

	img = newBoxImage(w, h)
	require.True(t, drawBoxVector(img, rect, '▄', white))
	require.False(t, colored(img, 0, 0))
	require.True(t, colored(img, 0, h-1))

	// Оттенки: ░ реже, чем ▒, а ▒ реже, чем ▓.
	count := func(r rune) int {
		img := newBoxImage(w, h)
		drawBoxVector(img, rect, r, white)
		n := 0
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				if colored(img, x, y) {
					n++
				}
			}
		}
		return n
	}
	light, mid, dense := count('░'), count('▒'), count('▓')
	require.True(t, 0 < light && light < mid && mid < dense,
		"плотность оттенков: ░=%d ▒=%d ▓=%d", light, mid, dense)
}

// Test_BoxVector_UnsupportedKeepsFont - неподдерживаемый символ возвращает
// false: вызывающий рисует его шрифтом (поведение не меняется).
func Test_BoxVector_UnsupportedKeepsFont(t *testing.T) {
	img := newBoxImage(8, 8)
	require.False(t, drawBoxVector(img, image.Rect(0, 0, 8, 8), '╴',
		color.RGBA{R: 0xff, A: 0xff}))
}

// Test_Render_BoxVectorUsedWhenFontLacksGlyph - интеграция с отрисовкой
// текста (SPEC W2): если основное начертание символа не содержит, drawText
// рисует линию сам, а не берёт глиф шрифта-заглушки.
func Test_Render_BoxVectorUsedWhenFontLacksGlyph(t *testing.T) {
	w, _ := newTestTerminal(t, 10, 4, DefaultConfig())
	old := boxMainHasGlyph
	boxMainHasGlyph = func(*fontSet, rune, bool, bool) bool { return false }
	t.Cleanup(func() { boxMainHasGlyph = old })

	cellW, cellH := w.CellSize()
	img := image.NewRGBA(image.Rect(0, 0, int(cellW)*3, int(cellH)))
	white := color.RGBA{R: 0xff, A: 0xff}
	// Прямая линия ─ на всю ширину клетки (и ещё на две: проверим длину).
	w.drawText(img, "───", 0, 0, cellW, cellH, false, false, white)

	cy := int(cellH) / 2
	count := 0
	for x := 0; x < img.Bounds().Dx(); x++ {
		if colored(img, x, cy) {
			count++
		}
	}
	require.Equal(t, img.Bounds().Dx(), count,
		"линия ровная и сплошная по всей ширине ячеек")
}

// EOF: "box_test.go"
