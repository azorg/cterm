// File: "image_test.go"

package fyneterm

import (
	"image"
	"image/color"
	"math/rand"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

/*
Тесты быстрых реализаций подготовки подложки (баг 0162 §5.5).

Масштабирование и размытие обоев - ОДНОРАЗОВАЯ работа при включении
прозрачности/смене обоев, но на ARMv7 она стоила сотни миллисекунд (641 мс
масштаб 1920x1080 -> 1800x855, 1197 мс box-blur r=8). Оптимизация заменила
src.At/dst.Set и замыкания на прямую работу с Pix. Тесты сравнивают
быстрый путь с прежней («наивной») реализацией ПОПИКСЕЛЬНО: поведение не
должно измениться, ускоряется только код.
*/

// naiveScaleCover - прежняя реализация scaleCover (эталон).
func naiveScaleCover(src image.Image, w, h int) *image.RGBA {
	if w <= 0 || h <= 0 {
		return image.NewRGBA(image.Rect(0, 0, 1, 1))
	}
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	if sw <= 0 || sh <= 0 {
		return dst
	}
	scaleX := float64(w) / float64(sw)
	scaleY := float64(h) / float64(sh)
	scale := scaleX
	if scaleY > scaleX {
		scale = scaleY
	}
	offX := (float64(sw)*scale - float64(w)) / 2
	offY := (float64(sh)*scale - float64(h)) / 2
	for y := 0; y < h; y++ {
		sy := int((float64(y)+offY)/scale) + sb.Min.Y
		if sy < sb.Min.Y {
			sy = sb.Min.Y
		}
		if sy >= sb.Max.Y {
			sy = sb.Max.Y - 1
		}
		for x := 0; x < w; x++ {
			sx := int((float64(x)+offX)/scale) + sb.Min.X
			if sx < sb.Min.X {
				sx = sb.Min.X
			}
			if sx >= sb.Max.X {
				sx = sb.Max.X - 1
			}
			dst.Set(x, y, src.At(sx, sy))
		}
	}
	return dst
}

// naiveDrawScaled - прежняя реализация drawScaled (эталон).
func naiveDrawScaled(dst *image.RGBA, src image.Image, box image.Rectangle) {
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	if sw <= 0 || sh <= 0 || box.Empty() {
		return
	}
	clip := box.Intersect(dst.Bounds())
	if clip.Empty() {
		return
	}
	for y := clip.Min.Y; y < clip.Max.Y; y++ {
		sy := sb.Min.Y + (y-box.Min.Y)*sh/box.Dy()
		if sy >= sb.Max.Y {
			sy = sb.Max.Y - 1
		}
		for x := clip.Min.X; x < clip.Max.X; x++ {
			sx := sb.Min.X + (x-box.Min.X)*sw/box.Dx()
			if sx >= sb.Max.X {
				sx = sb.Max.X - 1
			}
			dst.Set(x, y, src.At(sx, sy))
		}
	}
}

// naiveBoxBlur - прежняя реализация boxBlur (эталон).
func naiveBoxBlur(src *image.RGBA, radius int) *image.RGBA {
	if radius < 1 {
		return src
	}
	w := src.Bounds().Dx()
	h := src.Bounds().Dy()
	tmp := image.NewRGBA(src.Bounds())
	dst := image.NewRGBA(src.Bounds())
	blurLine := func(get func(i int) (r, g, b uint32), set func(i int, r, g, b uint32), n int) {
		var sr, sg, sb uint32
		count := uint32(0)
		for i := -radius; i <= radius; i++ {
			if i >= 0 && i < n {
				r, g, b := get(i)
				sr += r
				sg += g
				sb += b
				count++
			}
		}
		for i := 0; i < n; i++ {
			if count > 0 {
				set(i, sr/count, sg/count, sb/count)
			}
			if out := i - radius; out >= 0 && out < n {
				r, g, b := get(out)
				sr -= r
				sg -= g
				sb -= b
				count--
			}
			if in := i + radius + 1; in >= 0 && in < n {
				r, g, b := get(in)
				sr += r
				sg += g
				sb += b
				count++
			}
		}
	}
	for y := 0; y < h; y++ {
		yy := y
		base := src.PixOffset(0, yy)
		blurLine(
			func(i int) (uint32, uint32, uint32) {
				p := base + i*4
				return uint32(src.Pix[p]), uint32(src.Pix[p+1]), uint32(src.Pix[p+2])
			},
			func(i int, r, g, b uint32) {
				p := tmp.PixOffset(i, yy)
				tmp.Pix[p], tmp.Pix[p+1], tmp.Pix[p+2], tmp.Pix[p+3] = uint8(r), uint8(g), uint8(b), 0xff
			}, w)
	}
	for x := 0; x < w; x++ {
		xx := x
		blurLine(
			func(i int) (uint32, uint32, uint32) {
				p := tmp.PixOffset(xx, i)
				return uint32(tmp.Pix[p]), uint32(tmp.Pix[p+1]), uint32(tmp.Pix[p+2])
			},
			func(i int, r, g, b uint32) {
				p := dst.PixOffset(xx, i)
				dst.Pix[p], dst.Pix[p+1], dst.Pix[p+2], dst.Pix[p+3] = uint8(r), uint8(g), uint8(b), 0xff
			}, h)
	}
	return dst
}

// randomImage - RGBA с псевдослучайными пикселями (без alpha=0 сюрпризов).
func randomImage(w, h int, seed int64) *image.RGBA {
	rng := rand.New(rand.NewSource(seed))
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(rng.Intn(256)), G: uint8(rng.Intn(256)),
				B: uint8(rng.Intn(256)), A: 0xff,
			})
		}
	}
	return img
}

// Test_ScaleCover_MatchesNaive - быстрый масштаб обязан совпадать с
// прежним попиксельно для RGBA и NRGBA (с альфой) и нецелых коэффициентов.
func Test_ScaleCover_MatchesNaive(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  image.Image
		w, h int
	}{
		{"rgba-cover", randomImage(37, 23, 1), 20, 13},
		{"rgba-tall", randomImage(37, 23, 2), 17, 29},
		{"rgba-equal", randomImage(20, 20, 3), 20, 20},
		{"nrgba", func() image.Image {
			n := image.NewNRGBA(image.Rect(0, 0, 33, 21))
			for y := 0; y < 21; y++ {
				for x := 0; x < 33; x++ {
					n.SetNRGBA(x, y, color.NRGBA{R: uint8(x * 7), G: uint8(y * 11), B: 90, A: uint8(128 + x)})
				}
			}
			return n
		}(), 19, 11},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := naiveScaleCover(tc.src, tc.w, tc.h)
			got := scaleCover(tc.src, tc.w, tc.h)
			require.Equal(t, want.Bounds(), got.Bounds())
			require.Equal(t, want.Pix, got.Pix, "пиксели не совпали")
		})
	}
}

// Test_DrawScaled_MatchesNaive - быстрый drawScaled (центрирование,
// обрезка по границам) совпадает с прежним.
func Test_DrawScaled_MatchesNaive(t *testing.T) {
	src := randomImage(37, 23, 4)
	dstSize := image.Rect(0, 0, 21, 17)
	for _, box := range []image.Rectangle{
		image.Rect(0, 0, 21, 17),                        // растянуть
		centeredRect(image.Rect(0, 0, 31, 19), dstSize), // больше приёмника
		centeredRect(image.Rect(0, 0, 11, 9), dstSize),  // меньше приёмника
		image.Rect(-3, -2, 14, 15),                      // сдвинут/обрезан
	} {
		want := image.NewRGBA(dstSize)
		naiveDrawScaled(want, src, box)
		got := image.NewRGBA(dstSize)
		drawScaled(got, src, box)
		require.Equal(t, want.Pix, got.Pix, "box=%v", box)
	}
}

// Test_BoxBlur_MatchesNaive - быстрый box-blur совпадает с прежним для
// разных радиусов (включая крайние пиксели: окно там неполное).
func Test_BoxBlur_MatchesNaive(t *testing.T) {
	src := randomImage(17, 11, 5)
	for _, r := range []int{1, 2, 5} {
		want := naiveBoxBlur(src, r)
		got := boxBlur(src, r)
		require.Equal(t, want.Pix, got.Pix, "radius=%d", r)
	}
}

// EOF: "image_test.go"
