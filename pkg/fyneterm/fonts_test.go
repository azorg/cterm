// File: "fonts_test.go"

package fyneterm

import (
	"encoding/binary"
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/math/fixed"
)

// inkHeight измеряет высоту штриха глифа в пикселях (тем же hinting, что и
// при отрисовке). ok=false - глифа нет или он пуст.
func inkHeightOf(lf *loadedFace, r rune) (h float64, ok bool) {
	if !lf.hasGlyph(r) {
		return 0, false
	}
	m := lf.face.Metrics()
	const w, ht = 64, 128
	img := image.NewAlpha(image.Rect(0, 0, w, ht))
	d := &font.Drawer{
		Dst:  img,
		Src:  image.Opaque,
		Face: lf.face,
		Dot:  fixed.P(0, int(m.Ascent)/64),
	}
	d.DrawString(string(r))
	minY, maxY := -1, -1
	for y := 0; y < ht; y++ {
		for x := 0; x < w; x++ {
			if img.AlphaAt(x, y).A == 0 {
				continue
			}
			if minY < 0 {
				minY = y
			}
			maxY = y
			break
		}
	}
	if maxY < 0 {
		return 0, false
	}
	return float64(maxY - minY + 1), true
}

// withLineGap возвращает копию шрифта с заданным lineGap в таблице hhea.
//
// Шрифты, у которых m.Height больше ascent+descent (как Terminus: 21 против
// 20), как раз и вскрывали дефект «пунктирной» псевдографики. Встроенный
// Go Mono такого зазора не имеет, поэтому зазор вводится искусственно -
// тест не зависит от набора шрифтов машины.
func withLineGap(t *testing.T, data []byte, gap uint16) []byte {
	t.Helper()
	cp := make([]byte, len(data))
	copy(cp, data)
	n := int(binary.BigEndian.Uint16(cp[4:]))
	for i := 0; i < n; i++ {
		rec := 12 + i*16
		if string(cp[rec:rec+4]) != "hhea" {
			continue
		}
		off := binary.BigEndian.Uint32(cp[rec+8:])
		binary.BigEndian.PutUint16(cp[off+8:], gap)
		return cp
	}
	t.Fatalf("таблица hhea не найдена")
	return nil
}

// newTestFontSet собирает fontSet из готового шрифта (без fontconfig).
func newTestFontSet(t *testing.T, data []byte, size, dpi float64) (*fontSet, *loadedFace) {
	t.Helper()
	lf, err := loadFaceData(data, size, size, dpi)
	require.NoError(t, err)
	fs := &fontSet{cache: make(map[rune]int)}
	for i := 0; i < numFaces; i++ {
		fs.main[i] = lf
	}
	return fs, lf
}

// newFractionalBoxFontSet собирает fontSet так же, как loadFontSet при
// дробном масштабе: метрики базового кегля (с хинтингом) умножаются на
// ratio, а начертание псевдографики подгоняется по em к высоте клетки.
func newFractionalBoxFontSet(t *testing.T, base, ratio, dpi float64) (*fontSet, *loadedFace, float64, float64, float64) {
	t.Helper()
	size := base * ratio
	lf, err := loadFaceData(gomono.TTF, size, base, dpi)
	require.NoError(t, err)
	fs := &fontSet{cache: make(map[rune]int)}
	for i := 0; i < numFaces; i++ {
		fs.main[i] = lf
	}
	fs.cellW, fs.cellH, fs.ascent = fs.metrics()
	em := unhintedEm(lf.sfnt, size, dpi)
	require.True(t, em > 0, "em-бокс шрифта должен быть положительным")
	bf, err := newFace(lf.sfnt, size*fs.cellH/em, dpi, font.HintingNone)
	require.NoError(t, err)
	lf.box = bf
	return fs, lf, fs.cellW, fs.cellH, fs.ascent
}

// Test_Fonts_CellHeightNoLineGap - регресс бага 0006: высота клетки должна
// браться как ascent+descent, а не m.Height шрифта.
func Test_Fonts_CellHeightNoLineGap(t *testing.T) {
	data := withLineGap(t, gomono.TTF, 400)
	fs, lf := newTestFontSet(t, data, 14, 96)

	m := lf.face.Metrics()
	em := float64(m.Ascent+m.Descent) / 64
	require.True(t, float64(m.Height)/64 > em,
		"фикстура должна иметь межстрочный зазор: height=%v em=%v",
		float64(m.Height)/64, em)

	_, cellH, ascent := fs.metrics()
	require.Equal(t, em, cellH, "клетка не должна включать межстрочный зазор шрифта")
	require.Equal(t, float64(m.Ascent)/64, ascent)
}

// Test_Fonts_BlockGlyphTiles - регресс бага 0006: блочный глиф (█) обязан
// закрывать клетку по высоте, иначе рамки mc/vim/tmux выглядят пунктирными.
func Test_Fonts_BlockGlyphTiles(t *testing.T) {
	for _, gap := range []uint16{0, 400} {
		data := withLineGap(t, gomono.TTF, gap)
		fs, lf := newTestFontSet(t, data, 14, 96)
		_, cellH, _ := fs.metrics()

		block, ok := inkHeightOf(lf, '█')
		require.True(t, ok, "в шрифте нет блочного глифа")
		require.True(t, block >= cellH,
			"зазор между строками: штрих █=%v < клетки %v (lineGap=%d)",
			block, cellH, gap)
		require.True(t, block <= cellH+1,
			"слишком большой наплыв блочного глифа: %v против %v", block, cellH)
	}
}

// Test_Fonts_InkHeight проверяет измерение штриха глифа.
func Test_Fonts_InkHeight(t *testing.T) {
	fs, lf := newTestFontSet(t, gomono.TTF, 14, 96)
	m := lf.face.Metrics()
	em := float64(m.Ascent+m.Descent) / 64

	bar, ok := inkHeightOf(lf, '│')
	require.True(t, ok)
	require.Equal(t, em, bar, "вертикальная черта должна занимать весь em-бокс")

	line, ok := inkHeightOf(lf, '─')
	require.True(t, ok)
	require.True(t, line >= 1 && line <= em/2, "толщина горизонтали: %v", line)

	if _, ok := inkHeightOf(lf, '世'); ok {
		// В Go Mono нет CJK; если появится - штрих должен быть непустым.
		t.Log("в шрифте нашёлся CJK-глиф, проверка заглушки пропущена")
	} else {
		_, ok := inkHeightOf(fs.main[faceRegular], '世')
		require.False(t, ok)
	}
}

// Test_Render_VerticalBarContinuous - регресс бага 0006 на уровне кадра:
// вертикальные черты в двух строках подряд должны смыкаться без щели.
func Test_Render_VerticalBarContinuous(t *testing.T) {
	data := withLineGap(t, gomono.TTF, 400)
	fs, _ := newTestFontSet(t, data, 14, 96)
	cellW, cellH, ascent := fs.metrics()

	term := &Terminal{fonts: fs, ascent: ascent, cfg: DefaultConfig()}
	term.cfg.Theme = vt.DefaultTheme()

	bg := color.RGBA{R: 0, G: 0, B: 0, A: 0xff}
	fg := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	const rows = 4
	w := int(cellW) * 2
	h := int(cellH*rows) + 2
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, bg)
		}
	}
	for r := 0; r < rows; r++ {
		y := int(float64(r) * cellH)
		term.drawText(img, "│", 0, y, cellW, cellH, false, false, fg)
	}

	// В колонке штриха не должно быть ни одного пикселя фона между
	// первой и последней строкой (раньше на каждой границе был 1 px щели).
	var col int = -1
	for x := 0; x < w; x++ {
		lit := 0
		for y := 0; y < h; y++ {
			if img.RGBAAt(x, y) != bg {
				lit++
			}
		}
		if lit > h/2 {
			col = x
			break
		}
	}
	require.True(t, col >= 0, "штрих вертикальной черты не найден")

	gaps := 0
	for y := 0; y < rows*int(cellH); y++ {
		if img.RGBAAt(col, y) == bg {
			gaps++
		}
	}
	require.Equal(t, 0, gaps, "щели в вертикальной черте: %d px", gaps)
}

// Test_ScaleFromSizes - регресс бага 0007: масштаб отрисовки выводится из
// отношения размера растра (пиксели) к логическому размеру виджета.
func Test_ScaleFromSizes(t *testing.T) {
	// Полотно 810x560 единиц Fyne на экране с масштабом 1.4 даёт растр
	// 1134x784 - именно так Fyne отдаёт размер генератору растра.
	require.Equal(t, 1.4, scaleFromSizes(1134, 810))
	require.Equal(t, 1.4, scaleFromSizes(1123, 802))
	require.Equal(t, 1.0, scaleFromSizes(810, 810))
	require.Equal(t, 2.0, scaleFromSizes(1980, 990))
	// Неизвестные размеры - 0 (тогда берутся настройки).
	require.Equal(t, 0.0, scaleFromSizes(0, 810))
	require.Equal(t, 0.0, scaleFromSizes(810, 0))
}

// Test_Terminal_FrameCoversRaster - регресс бага 0007: при масштабе экрана
// 1.4 кадр обязан покрывать весь растр. Раньше масштаб брался только из
// Settings().Scale() (в режиме auto он равен 0), шрифты грузились в 1/1.4 от
// нужного, и терминал занимал лишь часть окна - остальное пустовало.
func Test_Terminal_FrameCoversRaster(t *testing.T) {
	w, _ := newTestTerminal(t, 40, 12, DefaultConfig())
	const scale = 1.4
	// Тестовый драйвер Fyne всегда отдаёт полотно с масштабом 1, поэтому
	// масштаб экрана 1.4 задаётся явно (как на реальном экране с DPI != 120).
	old := canvasScaleOf
	canvasScaleOf = func(*Terminal) float64 { return scale }
	t.Cleanup(func() { canvasScaleOf = old })

	cols, rows := w.GridSize()
	// Первый кадр применяет масштаб (перезагружает шрифты).
	w.drawFrame(1, 1)
	require.Equal(t, scale, w.scale, "масштаб отрисовки не применён")

	// Растр, который Fyne отдаёт генератору: логический размер × масштаб.
	logW := math.Round(float64(cols) * w.cellW)
	logH := math.Round(float64(rows) * w.cellH)
	devW := int(math.Round(logW * scale))
	devH := int(math.Round(logH * scale))

	img := w.drawFrame(devW, devH)
	require.Equal(t, devW, img.Bounds().Dx())
	require.Equal(t, devH, img.Bounds().Dy())

	// Пиксельная клетка - логическая × масштаб, сетка покрывает растр.
	require.True(t, math.Abs(w.pxCellW-w.cellW*scale) <= 0.2,
		"pxCellW=%v, ожидалось %v", w.pxCellW, w.cellW*scale)
	require.True(t, math.Abs(w.pxCellH-w.cellH*scale) <= 0.6,
		"pxCellH=%v, ожидалось %v", w.pxCellH, w.cellH*scale)
	require.True(t, math.Abs(float64(cols)*w.pxCellW-float64(devW)) <= 1.0,
		"сетка не покрывает растр по ширине: %v против %d",
		float64(cols)*w.pxCellW, devW)
	require.True(t, math.Abs(float64(rows)*w.pxCellH-float64(devH)) <= 1.0,
		"сетка не покрывает растр по высоте: %v против %d",
		float64(rows)*w.pxCellH, devH)
}

// Test_Terminal_SnapNoDrift - регресс бага 0007 (вторая часть): при дробной
// логической клетке (HiDPI) подгонка окна под целое число клеток не должна
// «съезжать»: окно, выставленное по ExactSize(cols, rows), обязано давать
// ровно те же cols x rows, а не на клетку меньше.
func Test_Terminal_SnapNoDrift(t *testing.T) {
	w, _ := newTestTerminal(t, 80, 25, DefaultConfig())
	old := canvasScaleOf
	canvasScaleOf = func(*Terminal) float64 { return 1.4 }
	t.Cleanup(func() { canvasScaleOf = old })
	w.drawFrame(1, 1) // применяем масштаб 1.4 (клетка 9.29x19.29 логических)

	const cols, rows = 77, 25
	want := w.ExactSize(cols, rows)
	// Fyne округляет размер полотна до целых единиц.
	logW := int(want.Width)
	logH := int(want.Height)
	w.resizeToPixels(logW, logH)
	gotCols, gotRows := w.GridSize()
	require.Equal(t, cols, gotCols, "сетка съехала по ширине: %v", w.cellW)
	require.Equal(t, rows, gotRows, "сетка съехала по высоте: %v", w.cellH)

	// Повторный проход (окно уже подогнано) ничего не меняет - цикла нет.
	for i := 0; i < 5; i++ {
		want = w.ExactSize(gotCols, gotRows)
		w.resizeToPixels(int(want.Width), int(want.Height))
		c, r := w.GridSize()
		require.Equal(t, cols, c, "шаг %d: ширина уехала", i)
		require.Equal(t, rows, r, "шаг %d: высота уехала", i)
	}
}

// Test_Terminal_LogicalCellScaleInvariant - регресс бага 0007: логический
// размер клетки не должен зависеть от масштаба экрана. Иначе окно,
// выставленное под целое число клеток, «съезжает» на клетку при HiDPI
// (хинтинг даёт разный шаг глифа: 9 px при масштабе 1 и 13 px при 1.4).
func Test_Terminal_LogicalCellScaleInvariant(t *testing.T) {
	w, _ := newTestTerminal(t, 40, 12, DefaultConfig())
	baseW, baseH := w.CellSize()

	old := canvasScaleOf
	t.Cleanup(func() { canvasScaleOf = old })
	for _, scale := range []float64{1.25, 1.4, 1.5, 2} {
		canvasScaleOf = func(*Terminal) float64 { return scale }
		w.applyScale(1) // сброс
		w.drawFrame(1, 1)
		require.Equal(t, scale, w.scale)
		cw, ch := w.CellSize()
		require.True(t, math.Abs(cw-baseW) < 0.01 && math.Abs(ch-baseH) < 0.01,
			"масштаб %v: логическая клетка %vx%v, ожидалось %vx%v",
			scale, cw, ch, baseW, baseH)
		require.True(t, math.Abs(w.pxCellW-baseW*scale) < 0.01,
			"масштаб %v: пиксельная клетка %v, ожидалось %v",
			scale, w.pxCellW, baseW*scale)
	}
}

// renderBoxRows собирает кадр из клеток с псевдографикой на дробной
// высоте клетки (масштаб 1.15 → cellH≈25.3) при блочном фоне темы:
// helper возвращает кадр, геометрию и цвета темы для проверки швов.
func renderBoxRows(t *testing.T, cols, rows int, line string) (*image.RGBA, frameGeom, color.RGBA, color.RGBA) {
	t.Helper()
	fs, _, cellW, cellH, ascent := newFractionalBoxFontSet(t, 14, 1.15, 96)
	require.True(t, math.Abs(cellH-math.Round(cellH)) > 0.01,
		"фикстура должна давать дробную высоту клетки: %v", cellH)

	term, err := vt.New(cols, rows)
	require.NoError(t, err)
	var sb strings.Builder
	for y := 0; y < rows; y++ {
		if y > 0 {
			sb.WriteString("\r\n")
		}
		sb.WriteString(line)
	}
	_, err = term.Write([]byte(sb.String()))
	require.NoError(t, err)
	cells, extras, gc, gr := term.VisibleCells(0, nil, nil)
	require.Equal(t, cols, gc)
	require.Equal(t, rows, gr)

	fg := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	bg := color.RGBA{A: 0xff}
	th := vt.DefaultTheme()
	th.Foreground = fg
	th.Background = bg
	th.BgDefault = color.RGBA{}
	require.NoError(t, th.Build())

	w := &Terminal{fonts: fs, ascent: ascent, term: term,
		cellW: cellW, cellH: cellH, pxCellW: cellW, pxCellH: cellH,
		scale: 1, cfg: Config{Theme: th, Opacity: 1},
		noScheduledRefresh: true}
	w.frameCells, w.frameExtras = cells, extras

	fw := int(math.Round(float64(cols) * cellW))
	fh := int(math.Round(float64(rows) * cellH))
	g := w.frameGeom(fw, fh, cols, rows)
	img := image.NewRGBA(image.Rect(0, 0, fw, fh))
	draw.Draw(img, img.Bounds(), &image.Uniform{C: bg}, image.Point{}, draw.Src)
	cur := cursorPaint{}
	for y := 0; y < rows; y++ {
		w.paintRow(img, g, y, &w.cfg.Theme, false, -1, -1, cur)
	}
	return img, g, fg, bg
}

// Test_Render_BoxGlyphNoSeamOnFractionalCell - регресс бага 0120: на
// дробной высоте клетки (масштаб 1.15 → cellH≈25.3) высоты пиксельных
// бантов строк чередуются 25/26 px. Глиф псевдографики из кэш-маски в
// банте ceil(cellH) не покрывает последний пиксель (остаётся
// антиалиасный край ~44%) - на стыке строк виден 1-px шов. Отрисовка
// кадра обязана заливать блок по фактическому пиксельному прямоугольнику
// клетки: пиксель внутри █ всегда полный.
// spec: W2
// origin: bugs/0120
func Test_Render_BoxGlyphNoSeamOnFractionalCell(t *testing.T) {
	const cols, rows = 3, 4
	img, _, fg, _ := renderBoxRows(t, cols, rows, "███")
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if got := img.RGBAAt(x, y); got != fg {
				t.Fatalf("шов в блоке █: пиксель (%d,%d) = %v, ожидался %v",
					x, y, got, fg)
			}
		}
	}
}

// Test_Render_BoxLineNoSeamOnFractionalCell - тот же дефект 0120 на
// рамке: вертикальный штрих │ в соседних строках обязан быть сплошным
// (без антиалиасного 1-px шва на границе бантов floor/ceil).
// spec: W2
// origin: bugs/0120
func Test_Render_BoxLineNoSeamOnFractionalCell(t *testing.T) {
	const cols, rows = 3, 5
	img, g, fg, _ := renderBoxRows(t, cols, rows, "│││")
	cx := (g.pxX(0) + g.pxX(1)) / 2
	for y := g.pxY(0); y < g.pxY(rows); y++ {
		if got := img.RGBAAt(cx, y); got != fg {
			t.Fatalf("шов в штрихе │: пиксель (%d,%d) = %v, ожидался %v",
				cx, y, got, fg)
		}
	}
}

// Test_Render_BoxGlyphTilesAtScale - регресс бага 0006 на HiDPI: при
// масштабе 1.4 хинтинг давал штрих псевдографики на 1 px короче клетки и
// рамки рвались. Псевдографика рисуется отдельным начертанием с em-боксом
// по клетке, поэтому щелей нет ни при каком масштабе.
func Test_Render_BoxGlyphTilesAtScale(t *testing.T) {
	for _, scale := range []float64{1, 1.4, 2} {
		w, _ := newTestTerminal(t, 20, 6, DefaultConfig())
		old := canvasScaleOf
		canvasScaleOf = func(*Terminal) float64 { return scale }
		w.drawFrame(1, 1)
		canvasScaleOf = old
		require.Equal(t, scale, w.scale)

		cellW, cellH := w.pxCellW, w.pxCellH
		cols, rows := 10, 4
		wd := int(math.Round(float64(cols) * cellW))
		ht := int(math.Round(float64(rows) * cellH))

		bg := color.RGBA{A: 0xff}
		fg := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
		img := image.NewRGBA(image.Rect(0, 0, wd, ht))
		for y := 0; y < ht; y++ {
			for x := 0; x < wd; x++ {
				img.Set(x, y, bg)
			}
		}
		for r := 0; r < rows; r++ {
			w.drawText(img, "│", 0, int(math.Round(float64(r)*cellH)),
				cellW, cellH, false, false, fg)
		}

		// В колонке штриха не должно быть пикселей фона между строками.
		col := -1
		for x := 0; x < wd; x++ {
			lit := 0
			for y := 0; y < ht; y++ {
				if img.RGBAAt(x, y) != bg {
					lit++
				}
			}
			if lit > ht/2 {
				col = x
				break
			}
		}
		require.True(t, col >= 0, "масштаб %v: штрих не найден", scale)
		gaps := 0
		for y := 0; y < int(math.Round(float64(rows)*cellH)); y++ {
			if img.RGBAAt(col, y) == bg {
				gaps++
			}
		}
		require.Equal(t, 0, gaps, "масштаб %v: щели в вертикальном штрихе: %d px", scale, gaps)
	}
}

// Test_FontStyle_Base - SPEC W2a: базовое начертание шрифта (font.style).
// «bold» делает обычный текст жирным, атрибуты программы применяются
// поверх; метрики берутся с базового начертания. Неизвестное значение
// отвергается (fail-closed).
func Test_FontStyle_Base(t *testing.T) {
	cases := map[string]FontStyle{
		"":            FontRegular,
		"regular":     FontRegular,
		"normal":      FontRegular,
		"bold":        FontBold,
		" semibold ":  FontBold,
		"italic":      FontItalic,
		"oblique":     FontItalic,
		"bold-italic": FontBoldItalic,
		"bolditalic":  FontBoldItalic,
		"bi":          FontBoldItalic,
	}
	for in, want := range cases {
		got, err := ParseFontStyle(in)
		require.NoError(t, err, in)
		require.Equal(t, want, got, in)
	}
	_, err := ParseFontStyle("heavy")
	require.ErrorIs(t, err, ErrBadConfig)
	require.Equal(t, "bold", FontBold.String())
	require.True(t, FontBoldItalic.Bold())
	require.True(t, FontBoldItalic.Italic())
	require.False(t, FontRegular.Bold())

	// fontSet: базовое начертание применяется к атрибутам и метрикам.
	fs, err := loadFontSet(FontConfig{Size: 14, Style: "bold"}, 1)
	require.NoError(t, err)
	require.True(t, fs.boldBase, "жирное базовое начертание загружено")
	bold, italic := fs.attrib(false, false)
	require.True(t, bold, "обычный текст - жирный")
	require.False(t, italic)
	require.Equal(t, faceBold, fs.baseIndex())

	// Обычный стиль: атрибуты программы не меняются.
	fs, err = loadFontSet(FontConfig{Size: 14}, 1)
	require.NoError(t, err)
	bold, italic = fs.attrib(false, false)
	require.False(t, bold)
	require.False(t, italic)
	require.Equal(t, faceRegular, fs.baseIndex())
}

// Test_FontStyle_SyntheticBold - регресс «строчная в выглядит прописной»:
// в системе Terminus (TTF) установлен только Medium, и «жирный» грузился
// тем же файлом - текст выглядел обычным. Теперь синтетическое жирное
// начертание утолщает глиф (двойная отрисовка, как Pango/VTE).
func Test_FontStyle_SyntheticBold(t *testing.T) {
	regular := syntheticBoldPixels(t, "regular")
	bold := syntheticBoldPixels(t, "bold")
	require.True(t, bold > regular,
		"жирный глиф плотнее обычного: %d против %d", bold, regular)
}

// syntheticBoldPixels рисует «в» с базовым начертанием style (без атрибута
// программы) и считает закрашенные пиксели.
func syntheticBoldPixels(t *testing.T, style string) int {
	t.Helper()
	cfg := DefaultConfig()
	cfg.Theme, _ = vt.BuiltinTheme("dark")
	cfg.Font = FontConfig{Family: "Terminus (TTF)", Size: 14, Style: style}
	w, _ := newTestTerminal(t, 20, 5, cfg)
	if style == "bold" && !w.fonts.syntheticBold {
		t.Skip("в системе есть настоящий Bold-файл Terminus")
	}
	cw, ch := w.CellSize()
	img := image.NewRGBA(image.Rect(0, 0, int(cw)*2, int(ch)*2))
	bg := w.cfg.Theme.BackgroundColor()
	draw.Draw(img, img.Bounds(), &image.Uniform{bg}, image.Point{}, draw.Src)
	w.drawText(img, "в", 0, 0, cw, ch, false, false,
		w.cfg.Theme.ForegroundColor())
	n := 0
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			if img.RGBAAt(x, y) != bg {
				n++
			}
		}
	}
	return n
}

// Test_SyntheticBold_Modes - режим font.synthetic-bold (SPEC W2a):
// auto (по умолчанию), on (всегда утолщать), off (никогда); неизвестное
// значение отвергается.
func Test_SyntheticBold_Modes(t *testing.T) {
	cases := map[string]string{
		"":       SyntheticBoldAuto,
		"auto":   SyntheticBoldAuto,
		"on":     SyntheticBoldOn,
		"always": SyntheticBoldOn,
		"off":    SyntheticBoldOff,
		"never":  SyntheticBoldOff,
		" TRUE ": SyntheticBoldOn,
	}
	for in, want := range cases {
		got, err := ParseSyntheticBold(in)
		require.NoError(t, err, in)
		require.Equal(t, want, got, in)
	}
	_, err := ParseSyntheticBold("maybe")
	require.ErrorIs(t, err, ErrBadConfig)

	// on - синтетика включается даже при наличии Bold-файла;
	// off - выключается.
	fs, err := loadFontSet(FontConfig{Size: 14,
		SyntheticBold: "on"}, 1)
	require.NoError(t, err)
	require.True(t, fs.syntheticBold, "режим on")
	fs, err = loadFontSet(FontConfig{Size: 14,
		SyntheticBold: "off"}, 1)
	require.NoError(t, err)
	require.False(t, fs.syntheticBold, "режим off")
}

// EOF: "fonts_test.go"
