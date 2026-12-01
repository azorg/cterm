// File: "icon_x11_linux_test.go"

package fyneterm

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// pngOf кодирует изображение в PNG (вход для iconCardinals).
func pngOf(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

// Test_IconCardinals - регресс «иконки нет» (SPEC W13): PNG упаковывается
// в _NET_WM_ICON (ARGB по 32 бита, младшие разряды long), и в списке
// оказываются ВСЕ размеры набора - один 256x256 превышает предел запроса
// X11 (262140 байт) и сервер отвечает BadLength, оставляя свойство пустым.
func Test_IconCardinals(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 256, 256))
	for y := 0; y < 256; y++ {
		for x := 0; x < 256; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 0x21, G: 0x1A, B: 0x16, A: 0xFF})
		}
	}
	list, err := iconCardinals(pngOf(t, img))
	require.NoError(t, err)

	want := 0
	for _, size := range iconSizes {
		want += 2 + size*size
	}
	require.Equal(t, want, len(list), "ширина/высота + пиксели на каждый размер")

	// Заголовки размеров идут подряд, в порядке iconSizes.
	pos := 0
	for _, size := range iconSizes {
		require.Equal(t, uint64(size), list[pos])
		require.Equal(t, uint64(size), list[pos+1])
		pos += 2 + size*size
	}
	// Первый пиксель 128x128 - цвет фона иконки в ARGB.
	require.Equal(t, uint64(0xFF211A16), list[2], "ARGB: A<<24|R<<16|G<<8|B")
}

// Test_IconCardinals_Alpha - прозрачность переносится в старший байт
// (иначе WM покажет прозрачные углы чёрным).
func Test_IconCardinals_Alpha(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	img.SetNRGBA(0, 0, color.NRGBA{R: 0xFF, G: 0x00, B: 0x00, A: 0x80})
	list, err := iconCardinals(pngOf(t, img))
	require.NoError(t, err)
	require.Equal(t, 2+16*16, len(list), "только 16x16 для маленького PNG")
	require.Equal(t, uint64(0x80FF0000), list[2])
}

// Test_IconCardinals_Bad - мусор и пустое изображение отвергаются.
func Test_IconCardinals_Bad(t *testing.T) {
	_, err := iconCardinals([]byte("not a png"))
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrBadIcon),
		"ожидалась ErrBadIcon, получено %v", err)

	small := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	_, err = iconCardinals(pngOf(t, small))
	require.Error(t, err, "8x8 меньше минимального размера набора")
}

// Test_Downscale - уменьшение усредняет блоки: однотонное изображение
// остаётся однотонным, полупрозрачность сохраняется.
func Test_Downscale(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i] = 0x10
		img.Pix[i+1] = 0x20
		img.Pix[i+2] = 0x30
		img.Pix[i+3] = 0x40
	}
	got := downscale(img, 2)
	require.Equal(t, image.Point{X: 2, Y: 2}, got.Bounds().Size())
	want := color.NRGBA{R: 0x10, G: 0x20, B: 0x30, A: 0x40}
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			require.Equal(t, want, color.NRGBAModel.Convert(
				got.At(x, y)).(color.NRGBA))
		}
	}
}

// EOF: "icon_x11_linux_test.go"
