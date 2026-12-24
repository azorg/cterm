// File: "graphics_test.go"

package fyneterm

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// escGraphics - ESC и ST для сборки escape-последовательностей в тестах.
var (
	escGraphics = string([]byte{0x1b})
	stGraphics  = string([]byte{0x1b, 0x5c})
)

// testImagePNG кодирует однотонную картинку w×h в PNG.
func testImagePNG(t *testing.T, w, h int, c color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

// itermImageSeq собирает OSC 1337;File= для inline-изображения.
func itermImageSeq(args string, pngData []byte) []byte {
	return []byte(escGraphics + "]1337;File=" + args + ":" +
		base64.StdEncoding.EncodeToString(pngData) + escGraphics + "\\")
}

// newGraphicsWidget создаёт терминал и виджет для тестов отрисовки
// изображений (SPEC IMG).
func newGraphicsWidget(t *testing.T, cols, rows int) (*Terminal, *vt.Terminal) {
	t.Helper()
	term, err := vt.New(cols, rows)
	require.NoError(t, err)
	w, err := NewTerminal(Config{Terminal: term})
	require.NoError(t, err)
	return w, term
}

// pixelAt возвращает пиксель кадра в координатах клеток (доли клетки).
func pixelAt(t *testing.T, w *Terminal, img *image.RGBA, cols, rows int,
	col, row, fracX, fracY float64) color.RGBA {
	t.Helper()
	fw, fh := frameSize(t, w)
	g := w.frameGeom(fw, fh, cols, rows)
	x := g.pxX(0) + int((float64(col)+fracX)*g.cellW)
	y := g.pxY(0) + int((float64(row)+fracY)*g.cellH)
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if x >= img.Bounds().Dx() {
		x = img.Bounds().Dx() - 1
	}
	if y >= img.Bounds().Dy() {
		y = img.Bounds().Dy() - 1
	}
	return img.RGBAAt(x, y)
}

// Test_Graphics_Render_ITerm2 - iTerm2-изображение рисуется в кадр в
// клетках размещения; курсор и текст не мешают (SPEC IMG).
// spec: REQ-IMG-002
func Test_Graphics_Render_ITerm2(t *testing.T) {
	w, term := newGraphicsWidget(t, 20, 6)
	red := testImagePNG(t, 16, 16, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	_, err := term.Write(itermImageSeq("inline=1;width=2;height=1", red))
	require.NoError(t, err)
	img := renderFrame(t, w)
	got := pixelAt(t, w, img, 20, 6, 1, 0, 0.5, 0.5)
	require.True(t, got.R > 200 && got.G < 60 && got.B < 60,
		"ожидался красный пиксель изображения, получен %v", got)
	// Пиксель вне размещения (колонка 4) - фон, не изображение.
	out := pixelAt(t, w, img, 20, 6, 4, 0, 0.5, 0.5)
	require.True(t, out.R < 100, "вне изображения должен быть фон: %v", out)
}

// Test_Graphics_Render_SixelAndKitty - sixel и kitty проходят весь путь до
// кадра одинаково (движок -> снимок -> блит).
// spec: REQ-IMG-002, REQ-IMG-005
func Test_Graphics_Render_SixelAndKitty(t *testing.T) {
	w, term := newGraphicsWidget(t, 20, 6)
	// Sixel: зелёная полоса 8x16 (одна клетка при клетке 8x16 по умолчанию
	// виджета может быть иной - проверяем только наличие зелёного).
	green := testImagePNG(t, 16, 16, color.RGBA{R: 0, G: 255, B: 0, A: 255})
	seq := escGraphics + "Pq#1;2;0;100;0#1~~~~~~~~~~" + escGraphics + "\\"
	_, err := term.Write([]byte(seq))
	require.NoError(t, err)
	img := renderFrame(t, w)
	got := pixelAt(t, w, img, 20, 6, 0, 0, 0.5, 0.1)
	require.True(t, got.G > 200 && got.R < 60 && got.B < 60,
		"sixel: ожидался зелёный, получен %v", got)

	// Kitty: PNG через APC G, картинка с координаты (колонка 3, строка 0).
	b64 := base64.StdEncoding.EncodeToString(green)
	full := escGraphics + "_Ga=T,f=100,i=42,c=2,r=1,C=1;" + b64 + escGraphics + "\\"
	_, err = term.Write([]byte(escGraphics + "[1;4H" + full))
	require.NoError(t, err)
	img = renderFrame(t, w)
	got = pixelAt(t, w, img, 20, 6, 4, 0, 0.5, 0.5)
	require.True(t, got.G > 200, "kitty: ожидался зелёный, получен %v", got)
}

// Test_Graphics_IncrementalParity - появление, прокрутка и удаление
// изображений дают тот же кадр, что и полная перерисовка.
// spec: REQ-IMG-002
func Test_Graphics_IncrementalParity(t *testing.T) {
	w, term := newGraphicsWidget(t, 20, 6)
	renderFrame(t, w)
	red := testImagePNG(t, 16, 16, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	_, err := term.Write(itermImageSeq("inline=1;width=2;height=2;doNotMoveCursor=1", red))
	require.NoError(t, err)
	renderFrame(t, w)
	requireFullRepaintMatches(t, w, "появление изображения")

	// Прокрутка на строку (изображение сдвигается).
	_, err = term.Write([]byte(escGraphics + "[6;1H\n"))
	require.NoError(t, err)
	renderFrame(t, w)
	requireFullRepaintMatches(t, w, "прокрутка изображения")

	// Полная очистка экрана.
	_, err = term.Write([]byte(escGraphics + "[2J"))
	require.NoError(t, err)
	renderFrame(t, w)
	requireFullRepaintMatches(t, w, "очистка изображения")
}

// Test_Graphics_DisabledAndLimits - политика off выключает отрисовку;
// недоверенный поток с огромными размерами не паникует.
// spec: REQ-IMG-003, REQ-IMG-004
func Test_Graphics_DisabledAndLimits(t *testing.T) {
	term, err := vt.New(20, 6)
	require.NoError(t, err)
	w, err := NewTerminal(Config{Terminal: term, Graphics: "off"})
	require.NoError(t, err)
	red := testImagePNG(t, 16, 16, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	_, err = term.Write(itermImageSeq("inline=1;width=2;height=1", red))
	require.NoError(t, err)
	renderFrame(t, w)
	require.Equal(t, 0, len(term.VisibleImages(0, nil)))
	require.Equal(t, "off", w.GraphicsPolicy())

	// Включение на ходу и валидация неизвестной политики.
	require.NoError(t, w.SetGraphicsPolicy("sixel,kitty"))
	require.Equal(t, "sixel,kitty", w.GraphicsPolicy())
	require.Error(t, w.SetGraphicsPolicy("bogus"))
	require.Equal(t, "sixel,kitty", w.GraphicsPolicy())

	// Огромные/битые последовательности не роняют отрисовку.
	_, err = term.Write([]byte(escGraphics + "_Ga=T,f=24,s=999999,v=999999;AAAA" + stGraphics))
	require.NoError(t, err)
	_, err = term.Write([]byte(escGraphics + "Pq\"1;1;999999;999999~" + stGraphics))
	require.NoError(t, err)
	renderFrame(t, w)
}

// Test_Graphics_AltScreenAndClip - alt screen не показывает основное
// изображение; выход возвращает; изображение за границей кадра обрезается.
// spec: REQ-IMG-002, REQ-IMG-006
func Test_Graphics_AltScreenAndClip(t *testing.T) {
	w, term := newGraphicsWidget(t, 10, 4)
	red := testImagePNG(t, 16, 16, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	// Изображение шире экрана (20 клеток при 10 колонках).
	_, err := term.Write(itermImageSeq("inline=1;width=20;height=2;preserveAspectRatio=0;doNotMoveCursor=1", red))
	require.NoError(t, err)
	img := renderFrame(t, w)
	got := pixelAt(t, w, img, 10, 4, 9, 1, 0.5, 0.5)
	require.True(t, got.R > 200, "обрезанное изображение должно быть видно: %v", got)

	// Alt screen пуст; выход возвращает основное изображение.
	_, err = term.Write([]byte(escGraphics + "[?1049h"))
	require.NoError(t, err)
	img = renderFrame(t, w)
	got = pixelAt(t, w, img, 10, 4, 0, 0, 0.5, 0.5)
	require.True(t, got.R < 100, "в alt screen не должно быть изображения: %v", got)
	_, err = term.Write([]byte(escGraphics + "[?1049l"))
	require.NoError(t, err)
	img = renderFrame(t, w)
	got = pixelAt(t, w, img, 10, 4, 0, 0, 0.5, 0.5)
	require.True(t, got.R > 200, "после alt screen изображение пропало: %v", got)
	requireFullRepaintMatches(t, w, "alt screen")
}

// Test_Graphics_SemiTransparentIdempotent - полупрозрачное изображение не
// накладывается повторно при кадрах без изменений.
// spec: REQ-IMG-002
func Test_Graphics_SemiTransparentIdempotent(t *testing.T) {
	w, term := newGraphicsWidget(t, 20, 6)
	half := testImagePNG(t, 16, 16, color.RGBA{R: 200, G: 200, B: 200, A: 128})
	_, err := term.Write(itermImageSeq("inline=1;width=2;height=2;doNotMoveCursor=1", half))
	require.NoError(t, err)
	first := renderFrame(t, w)
	c1 := pixelAt(t, w, first, 20, 6, 1, 1, 0.5, 0.5)
	// Повторный кадр без изменений не должен менять пиксель.
	second := renderFrame(t, w)
	c2 := pixelAt(t, w, second, 20, 6, 1, 1, 0.5, 0.5)
	require.Equal(t, c1, c2, "полупрозрачное изображение перерисовано повторно")
	requireFullRepaintMatches(t, w, "полупрозрачное изображение")
}
