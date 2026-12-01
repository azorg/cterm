// File: "strips_test.go"

package fyneterm

import (
	"image"
	"image/color"
	"image/draw"
	"testing"

	"fyne.io/fyne/v2"
	"github.com/azorg/cterm/pkg/testify/require"
)

/*
Тесты полос кадра (баг 0162 §8.7).

Полосы - способ уменьшить заливку текстур: Fyne создаёт текстуру на каждый
canvas.Raster, поэтому обновление одной полосы перезаливает только её.
Главные свойства, которые здесь проверяются:

  - полосы точно покрывают кадр (без щелей и наложений) на всю ширину;
  - представление полосы разделяет память с кадром и имеет Min=(0,0)
    (иначе GL/software-отрисовщики Fyne не возьмут его напрямую);
  - пиксели полосы равны соответствующей части кадра;
  - после изменения строки обновляются только полосы с изменениями,
    и объём заливки текстур резко меньше полного кадра.
*/

// newStripRenderer создаёт рендерер виджета и раскладывает полосы под
// текущий размер кадра (масштаб в тестовом драйвере Fyne - 1).
func newStripRenderer(t *testing.T, w *Terminal) (*renderer, int, int) {
	t.Helper()
	fw, fh := frameSize(t, w)
	r, ok := w.CreateRenderer().(*renderer)
	require.True(t, ok, "CreateRenderer должен вернуть *renderer")
	r.Layout(fyne.NewSize(float32(fw), float32(fh)))
	require.Equal(t, fw, r.pw)
	require.Equal(t, fh, r.ph)
	return r, fw, fh
}

// Test_Strips_Partition - полосы покрывают кадр целиком, без щелей и
// наложений, каждая - на всю ширину.
func Test_Strips_Partition(t *testing.T) {
	w, _ := newTestTerminal(t, 40, 12, DefaultConfig())
	r, fw, fh := newStripRenderer(t, w)

	require.True(t, len(r.strips) > 0, "полосы должны быть созданы")
	require.True(t, len(r.strips) <= stripMaxCount,
		"полос не больше предела: %d", len(r.strips))
	require.Equal(t, len(r.strips), len(r.objects),
		"объектов Fyne столько же, сколько полос")
	y := 0
	for i, s := range r.strips {
		require.Equal(t, 0, s.band.Min.X, "полоса %d: левый край", i)
		require.Equal(t, fw, s.band.Max.X, "полоса %d: правый край", i)
		require.Equal(t, y, s.band.Min.Y, "полоса %d: стык без щелей", i)
		require.True(t, s.band.Dy() > 0, "полоса %d пуста", i)
		y = s.band.Max.Y
	}
	require.Equal(t, fh, y, "полосы должны закрыть кадр до низа")

	// Fyne получил тот же пиксельный размер (обратное деление на масштаб).
	for i, s := range r.strips {
		require.Equal(t, float32(s.band.Dy()),
			s.raster.Size().Height*r.rasterScale(), "полоса %d: высота", i)
	}
}

// rasterScale - масштаб, под который строились полосы (для обратной
// проверки размеров в единицах Fyne).
func (r *renderer) rasterScale() float32 { return float32(r.scale) }

// Test_Strips_ViewSharesFrame - представление полосы разделяет память с
// буфером кадра и имеет Bounds().Min=(0,0) на всю ширину кадра: именно
// этого ждут отрисовщики Fyne.
func Test_Strips_ViewSharesFrame(t *testing.T) {
	w, _ := newTestTerminal(t, 20, 6, DefaultConfig())
	renderFrame(t, w) // кадр и буфер
	r, fw, _ := newStripRenderer(t, w)
	img := w.buf.img
	require.NotNil(t, img)

	for i, s := range r.strips {
		view, ok := w.stripView(s.band, fw, s.band.Dy()).(*image.RGBA)
		require.True(t, ok, "полоса %d: представление *image.RGBA", i)
		require.Equal(t, image.Point{}, view.Bounds().Min,
			"полоса %d: Min должен быть (0,0)", i)
		require.Equal(t, fw, view.Bounds().Dx(), "полоса %d: ширина кадра", i)
		require.Equal(t, s.band.Dy(), view.Bounds().Dy(), "полоса %d: высота", i)
		require.Equal(t, img.Stride, view.Stride, "полоса %d: общий шаг строки", i)

		// Пишем в кадр - видно в представлении (память общая, копий нет).
		want := color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff}
		img.SetRGBA(3, s.band.Min.Y+1, want)
		require.Equal(t, want, view.RGBAAt(3, 1), "полоса %d: общая память", i)

		// GL-отрисовщик Fyne передаёт в TexImage2D Rect.Size() и Pix
		// как один непрерывный кусок: строки полосы обязаны лежать
		// подряд, ровно ширина кадра на пиксель.
		n := view.Rect.Dx() * view.Rect.Dy() * 4
		require.True(t, len(view.Pix) >= n,
			"полоса %d: Pix короче текстуры (%d < %d)", i, len(view.Pix), n)
		for y := 0; y < view.Rect.Dy(); y++ {
			for x := 0; x < view.Rect.Dx(); x++ {
				o := view.PixOffset(x, y)
				rowOff := img.PixOffset(x, s.band.Min.Y+y)
				if !equalBytes(view.Pix[o:o+4], img.Pix[rowOff:rowOff+4]) {
					t.Fatalf("полоса %d: пиксель (%d,%d) не совпадает с кадром", i, x, y)
				}
			}
		}

		// Software-отрисовщик Fyne рисует draw.Draw(dst, ..., view, (0,0)):
		// источник с Min=(0,0) обязан скопироваться без сдвига.
		soft := image.NewRGBA(image.Rect(0, 0, view.Rect.Dx(), view.Rect.Dy()))
		draw.Draw(soft, soft.Bounds(), view, image.Point{}, draw.Src)
		for y := 0; y < view.Rect.Dy(); y++ {
			for x := 0; x < view.Rect.Dx(); x++ {
				want := img.RGBAAt(x, s.band.Min.Y+y)
				if got := soft.RGBAAt(x, y); got != want {
					t.Fatalf("полоса %d: software-копия (%d,%d) = %v, в кадре %v",
						i, x, y, got, want)
				}
			}
		}
	}
}

// equalBytes сравнивает два среза байт.
func equalBytes(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Test_Strips_ViewsMatchFrame - пиксели полосы в точности равны
// соответствующей части собранного кадра (без сдвигов и растяжений).
func Test_Strips_ViewsMatchFrame(t *testing.T) {
	w, _ := newTestTerminal(t, 30, 10, DefaultConfig())
	_, err := w.term.Write([]byte("строка вывода\r\n┌──┐\r\n│  │\r\n└──┘\r\n\x1b[1mbold\x1b[0m"))
	require.NoError(t, err)
	full := renderFrame(t, w)
	r, fw, _ := newStripRenderer(t, w)
	r.refreshStrips()

	for i, s := range r.strips {
		got := s.raster.Generator(fw, s.band.Dy())
		for y := 0; y < s.band.Dy(); y++ {
			for x := 0; x < fw; x++ {
				want := full.RGBAAt(x, s.band.Min.Y+y)
				gotC := color.RGBAModel.Convert(got.At(got.Bounds().Min.X+x,
					got.Bounds().Min.Y+y)).(color.RGBA)
				if gotC != want {
					t.Fatalf("полоса %d: пиксель (%d,%d) = %v, в кадре %v",
						i, x, s.band.Min.Y+y, gotC, want)
				}
			}
		}
	}
}

// Test_Strips_OnlyDirtyRefreshed - после изменения одной строки (курсор)
// обновляется только полоса с ней, а не весь кадр: ради этого полосы и
// делались.
func Test_Strips_OnlyDirtyRefreshed(t *testing.T) {
	w, _ := newTestTerminal(t, 30, 10, DefaultConfig())
	_, err := w.term.Write([]byte("\x1b[5;5H"))
	require.NoError(t, err)
	renderFrame(t, w) // первый кадр - полный
	r, _, _ := newStripRenderer(t, w)
	r.refreshStrips() // полный кадр после смены размера буфера

	// Ничего не меняем: перерисовывается только строка курсора (4).
	_, err = w.term.Write([]byte("\x1b[5;5H"))
	require.NoError(t, err)
	rects, full := r.compose(r.seq + 1)
	require.False(t, full, "кадр не должен быть полным")
	require.Equal(t, []image.Rectangle{w.frameGeom(r.pw, r.ph, 30, 10).rowBand(4)},
		rects, "изменена только полоса строки курсора")

	hit := 0
	var bytes int
	for _, s := range r.strips {
		if !rectsHit(rects, s.band) {
			continue
		}
		hit++
		bytes += s.band.Dx() * s.band.Dy() * 4
	}
	require.True(t, hit > 0, "полоса строки курсора должна обновиться")
	frameBytes := r.pw * r.ph * 4
	require.True(t, bytes*4 < frameBytes,
		"заливка текстур %d байт должна быть заметно меньше кадра %d",
		bytes, frameBytes)
}

// Test_Strips_NoChangesNoUpload - если изменившихся прямоугольников нет,
// ни одна полоса не запрашивается (Fyne сохраняет старые текстуры).
func Test_Strips_NoChangesNoUpload(t *testing.T) {
	w, _ := newTestTerminal(t, 20, 6, DefaultConfig())
	renderFrame(t, w)
	r, _, _ := newStripRenderer(t, w)
	require.False(t, rectsHit(nil, r.strips[0].band),
		"пустой список изменений не задевает полосы")
}

// Test_Strips_BuildOnResize - смена размера окна пересобирает полосы под
// новый пиксельный размер и сохраняет покрытие кадра.
func Test_Strips_BuildOnResize(t *testing.T) {
	w, _ := newTestTerminal(t, 20, 6, DefaultConfig())
	r, fw, fh := newStripRenderer(t, w)

	r.Layout(fyne.NewSize(float32(fw+17), float32(fh+23)))
	require.Equal(t, fw+17, r.pw)
	require.Equal(t, fh+23, r.ph)
	y := 0
	for i, s := range r.strips {
		require.Equal(t, y, s.band.Min.Y, "полоса %d: стык после resize", i)
		y = s.band.Max.Y
	}
	require.Equal(t, r.ph, y, "после resize полосы закрывают кадр")
}

// Test_Strips_OverlaysDirty - старые и новые области накладок попадают в
// список изменений: иначе полоса с исчезнувшей накладкой осталась бы с
// её пикселями (Fyne не узнал бы об изменении).
func Test_Strips_OverlaysDirty(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Scrollbar = ScrollbarAlways
	w, _ := newTestTerminal(t, 20, 8, cfg)
	_, err := w.term.Write([]byte("hello\r\n"))
	require.NoError(t, err)
	renderFrame(t, w)
	r, _, _ := newStripRenderer(t, w)
	r.refreshStrips()

	// Курсор двигаем в другую строку: меняются две строки и (возможно)
	// полоса прокрутки. Проверяем, что прямоугольники покрывают обе
	// области накладки (старую и новую), если полоса есть.
	_, err = w.term.Write([]byte("\x1b[6;1H"))
	require.NoError(t, err)
	rects, _ := r.compose(r.seq + 1)
	require.True(t, len(rects) > 0, "изменённые прямоугольники должны быть")
	if bar, ok := w.scrollbarRect(w.frameGeom(r.pw, r.ph, 20, 8)); ok {
		// Полоса прокрутки перекрывает ВСЕ строки: любая полоса кадра,
		// которую она задевает, обязана попасть в обновление.
		for i, s := range r.strips {
			if s.band.Overlaps(bar) && !rectsHit(rects, s.band) {
				t.Fatalf("полоса %d (%v) перекрывает полосу прокрутки %v, "+
					"но не обновляется", i, s.band, bar)
			}
		}
	}
}

// Benchmark_Strips_Incremental - кадр в полосах (1800x855, 180x45): CPU
// сборки кадра и объём заливки текстур, который Fyne делает на кадр.
// Метрика upload_B - сумма байт перерисованных полос; для кадра без
// изменений (мигание курсора) она должна быть в разы меньше полного кадра
// (1800*855*4 = 6156000 байт).
//
//	go test -run XXX -bench 'Benchmark_Strips_Incremental' ./pkg/fyneterm/
func Benchmark_Strips_Incremental(b *testing.B) {
	w := newBenchFrame(b)
	const pw, ph = 1800, 855
	w.noScheduledRefresh = true
	w.drawFrame(pw, ph) // первый кадр и кэши

	r, ok := w.CreateRenderer().(*renderer)
	if !ok {
		b.Fatal("renderer")
	}
	r.Layout(fyne.NewSize(pw, ph))
	r.refreshStrips()

	b.ResetTimer()
	upload := 0
	for i := 0; i < b.N; i++ {
		r.seq++
		rects, full := r.compose(r.seq)
		upload = 0
		if full {
			upload = r.pw * r.ph * 4
			continue
		}
		for _, s := range r.strips {
			if rectsHit(rects, s.band) {
				upload += s.band.Dx() * s.band.Dy() * 4
			}
		}
	}
	b.StopTimer()
	b.ReportMetric(float64(upload), "upload_B")
	b.ReportMetric(float64(r.pw*r.ph*4), "full_B")
}

// EOF: "strips_test.go"
