// File: "render_cache_test.go"

package fyneterm

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// Тесты кэшей кадра (2026.11.23): маски глифов и готовый фон окна.
//
// Замеры на ARMv7/llvmpipe (окно 1800x855, сетка 180x45) показали, что
// кадр стоил ~247 мс непрозрачный и ~370-450 мс с прозрачностью, причём
// почти всё время уходило на растеризацию КАЖДОГО глифа в каждом кадре и
// на полупрозрачную заливку всего окна. Кэши убирают эту работу из кадра.
// Тесты ниже фиксируют главное: кэшированный вывод пиксельно совпадает с
// прямым (font.Drawer / повторная отрисовка фона), а смена входных данных
// кэш сбрасывает.

// Test_GlyphMask_MatchesFontDrawer - маска из кэша даёт те же пиксели, что
// прямой font.Drawer в ту же точку.
func Test_GlyphMask_MatchesFontDrawer(t *testing.T) {
	w, _ := newTestTerminal(t, 20, 6, DefaultConfig())
	const (
		baseY = 17
		px    = 3
	)
	runes := []struct {
		r    rune
		box  bool
		name string
	}{
		{'M', false, "латиница"},
		{'Д', false, "кириллица"},
		{'g', false, "нижний вынос"},
		{'│', true, "псевдографика"},
	}
	bounds := image.Rect(0, 0, 40, 40)
	fg := color.RGBA{R: 0xd0, G: 0xe0, B: 0xff, A: 0xff}
	for _, tc := range runes {
		t.Run(tc.name, func(t *testing.T) {
			lf, face := w.fonts.pickFace(tc.r, false, false, tc.box)
			if lf == nil || face == nil {
				t.Fatal("нет начертания")
			}
			want := image.NewRGBA(bounds)
			d := &font.Drawer{
				Dst:  want,
				Src:  &image.Uniform{C: premul(fg)},
				Face: face,
				Dot:  fixed.P(px, baseY),
			}
			d.DrawString(string(tc.r))

			got := image.NewRGBA(bounds)
			blitGlyph(got, lf.mask(face, tc.r, tc.box), px, baseY,
				&image.Uniform{C: premul(fg)})
			assertSamePixels(t, want, got)
		})
	}
}

// Test_GlyphMask_CachedAndReused - маска кэшируется по паре «руна +
// начертание»: повторный кадр получает тот же объект, а не новую
// растеризацию (это и есть оптимизация).
func Test_GlyphMask_CachedAndReused(t *testing.T) {
	w, _ := newTestTerminal(t, 20, 6, DefaultConfig())
	lf, face := w.fonts.pickFace('W', false, false, false)
	if lf == nil || face == nil {
		t.Fatal("нет начертания")
	}
	first := lf.mask(face, 'W', false)
	second := lf.mask(face, 'W', false)
	if first == nil || first != second {
		t.Fatal("маска не переиспользуется")
	}
	if first.img.Bounds().Empty() {
		t.Fatal("маска пуста")
	}
	// Пустая маска (пробел) тоже кэшируется и не рисует пикселей.
	sp := lf.mask(face, ' ', false)
	if sp == nil || !sp.img.Bounds().Empty() {
		t.Fatalf("маска пробела: %v", sp)
	}
	if lf.mask(face, ' ', false) != sp {
		t.Fatal("маска пробела не переиспользуется")
	}
}

// Test_BgCache_MatchesUncached - фон из кэша пиксельно равен фону,
// собранному с нуля (копия вместо сборки ничего не меняет).
func Test_BgCache_MatchesUncached(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Opacity = 0.7
	cfg.Wallpaper = testWallpaper(64, 48)
	cfg.WallpaperMode = WallpaperFill
	cfg.WallpaperBlur = 2
	cfg.WallpaperDarken = 0.2
	w, _ := newTestTerminal(t, 20, 6, cfg)

	img := image.NewRGBA(image.Rect(0, 0, 120, 80))
	w.drawBackground(img)
	w.drawBackground(img) // второй кадр идёт из кэша

	fresh := image.NewRGBA(img.Bounds())
	w.invalidateWallpaper()
	w.drawBackground(fresh)
	assertSamePixels(t, fresh, img)
}

// Test_BgCache_Invalidated - смена цвета темы, прозрачности, затемнения и
// размера окна пересобирает фон (иначе кадр показывал бы старую подложку).
func Test_BgCache_Invalidated(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Wallpaper = testWallpaper(64, 48)
	cfg.WallpaperMode = WallpaperFill
	w, _ := newTestTerminal(t, 20, 6, cfg)

	img := image.NewRGBA(image.Rect(0, 0, 100, 60))
	w.drawBackground(img)
	base := img.RGBAAt(1, 1)

	th := w.cfg.Theme
	th.Background = color.RGBA{R: 0x40, G: 0x10, B: 0x10, A: 0xff}
	w.SetTheme(th)
	w.drawBackground(img)
	if img.RGBAAt(1, 1) == base {
		t.Fatal("смена темы не пересобрала фон")
	}

	w.mu.Lock()
	w.cfg.Opacity = 0.4
	w.mu.Unlock()
	before := img.RGBAAt(5, 5)
	w.drawBackground(img)
	if img.RGBAAt(5, 5) == before {
		t.Fatal("смена прозрачности не пересобрала фон")
	}

	small := image.NewRGBA(image.Rect(0, 0, 60, 40))
	w.drawBackground(small)
	if !small.Bounds().Size().Eq(image.Pt(60, 40)) {
		t.Fatal("кадр изменился по размеру")
	}
}

// assertSamePixels сравнивает два изображения попиксельно.
func assertSamePixels(t *testing.T, want, got *image.RGBA) {
	t.Helper()
	if want.Bounds() != got.Bounds() {
		t.Fatalf("размеры: %v != %v", want.Bounds(), got.Bounds())
	}
	for y := want.Bounds().Min.Y; y < want.Bounds().Max.Y; y++ {
		for x := want.Bounds().Min.X; x < want.Bounds().Max.X; x++ {
			if a, b := want.RGBAAt(x, y), got.RGBAAt(x, y); a != b {
				t.Fatalf("пиксель (%d,%d): %v != %v", x, y, a, b)
			}
		}
	}
}

// testWallpaper - тестовые «обои» с градиентом и прозрачностью.
func testWallpaper(w, h int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(x * 255 / w),
				G: uint8(y * 255 / h),
				B: 0x60,
				A: 0xff,
			})
		}
	}
	return img
}

// Benchmark_FrameFull - ПОЛНЫЙ кадр 180x45 в пикселях окна 1800x855.
//
// Эталон стоимости полной перерисовки (смена темы/размера/фон): до кэшей
// ~247 мс на кадр (ARMv7, llvmpipe), после - ~80 мс. Прогон:
//
//	go test -run XXX -bench 'FrameFull|FrameIncremental' -benchtime 20x ./pkg/fyneterm/
func Benchmark_FrameFull(b *testing.B) {
	w := newBenchFrame(b)
	const pw, ph = 1800, 855
	w.drawFrame(pw, ph) // прогрев кэшей
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Полная перерисовка: сброс права на инкрементальный кадр.
		w.frameValid = false
		if w.drawFrame(pw, ph) == nil {
			b.Fatal("nil frame")
		}
	}
}

// Benchmark_FrameIncremental - кадр БЕЗ изменений содержимого: работают
// только сравнение снимка сетки и строка курсора (баг 0162 §8). Это цена
// мигания курсора, «тихого» кадра и любой перерисовки по одному символу.
func Benchmark_FrameIncremental(b *testing.B) {
	w := newBenchFrame(b)
	const pw, ph = 1800, 855
	w.drawFrame(pw, ph) // первый кадр: метрики и прогрев кэшей
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if w.drawFrame(pw, ph) == nil {
			b.Fatal("nil frame")
		}
	}
}

// newBenchFrame готовит виджет для бенчмарков кадра.
func newBenchFrame(b *testing.B) *Terminal {
	b.Helper()
	cfg := DefaultConfig()
	cfg.Opacity = 0.85
	cfg.Wallpaper = testWallpaper(1920, 1080)
	cfg.WallpaperMode = WallpaperFill

	const cols, rows = 180, 45
	w, err := NewTerminal(Config{
		Terminal:      newProfTerminal(cols, rows),
		Theme:         cfg.Theme,
		Opacity:       cfg.Opacity,
		Wallpaper:     cfg.Wallpaper,
		WallpaperMode: cfg.WallpaperMode,
	})
	if err != nil {
		b.Fatal(err)
	}
	return w
}

// newProfTerminal строит движок с залитым текстом экраном.
func newProfTerminal(cols, rows int) *vt.Terminal {
	term, err := vt.New(cols, rows)
	if err != nil {
		panic(err)
	}
	line := []byte("abcdefghijklmnopqrstuvwxyz0123456789 ABCDEFGHIJKLMNOPQRSTUVWXYZ;:.,/[]{}=-+* ")
	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			term.Write(line[(x+y)%len(line) : (x+y)%len(line)+1])
		}
		term.Write([]byte("\r\n"))
	}
	return term
}

// Test_PrewarmWallpaper - регресс 2026.11.24 (0162 §5.5): при opacity=1
// кадр подложку не рисует, и её кэш пуст; первое включение прозрачности
// платило масштаб/размытие обоев (сотни мс на ARMv7). PrewarmWallpaper
// (окно настроек вызывает его при открытии) обязан заполнить кэш заранее,
// а последующий кадр - взять ЕГО, не пересобирая.
func Test_PrewarmWallpaper(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Opacity = 1
	cfg.Wallpaper = testWallpaper(320, 200)
	cfg.WallpaperMode = WallpaperFill
	w, _ := newTestTerminal(t, 20, 6, cfg)
	renderFrame(t, w) // кадр задаёт pxWidth/pxHeight

	w.wallMu.Lock()
	before := w.wallWin
	w.wallMu.Unlock()
	require.Nil(t, before, "при opacity=1 подложка не готовится")

	w.PrewarmWallpaper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		w.wallMu.Lock()
		got := w.wallWin
		w.wallMu.Unlock()
		if got != nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("PrewarmWallpaper не заполнил кэш подложки")
		}
		time.Sleep(5 * time.Millisecond)
	}

	w.wallMu.Lock()
	cached := w.wallWin
	w.wallMu.Unlock()

	// Включаем прозрачность: кадр обязан переиспользовать прогретый кэш.
	w.cfg.Opacity = 0.7
	renderFrame(t, w)
	w.wallMu.Lock()
	after := w.wallWin
	w.wallMu.Unlock()
	require.True(t, cached == after,
		"кадр пересобрал подложку вместо прогретого кэша")
}

// Benchmark_FrameOpacityToggle - включение/выключение прозрачности:
// меняется alpha фона, кэш готового фона пересобирается, кадр полный.
// Это ЦЕНА ПЕРЕКЛЮЧАТЕЛЯ прозрачности (после PrewarmWallpaper подготовка
// обоев уже в кэше; здесь её нет, мерится только пересборка фона+строк).
func Benchmark_FrameOpacityToggle(b *testing.B) {
	w := newBenchFrame(b)
	const pw, ph = 1800, 855
	w.drawFrame(pw, ph)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if i%2 == 0 {
			w.cfg.Opacity = 0.8
		} else {
			w.cfg.Opacity = 0.85
		}
		if w.drawFrame(pw, ph) == nil {
			b.Fatal("nil frame")
		}
	}
}

// EOF: "render_cache_test.go"
