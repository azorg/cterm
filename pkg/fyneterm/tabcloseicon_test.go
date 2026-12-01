// File: "tabcloseicon_test.go"

package fyneterm

import (
	"bytes"
	"image/color"
	"image/png"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// Test_TabCloseIcon_Color - U-105: иконка «×» рисуется цветом темы
// терминала (vt.Theme.TabClose); кэш возвращает одну и ту же ресурсную
// иконку для одного цвета.
func Test_TabCloseIcon_Color(t *testing.T) {
	red := color.NRGBA{R: 0xff, A: 0xff}
	blue := color.NRGBA{R: 0x20, G: 0x60, B: 0xff, A: 0xff}
	r1 := tabCloseIcon(red)
	r2 := tabCloseIcon(red)
	r3 := tabCloseIcon(blue)
	require.Equal(t, r1.Name(), r2.Name(), "кэш по цвету")
	require.True(t, r1 == r2, "для одного цвета - тот же ресурс")
	require.NotEqual(t, r1.Name(), r3.Name(), "разные цвета - разные иконки")

	img, err := png.Decode(bytes.NewReader(r1.Content()))
	require.NoError(t, err)
	// В иконке есть непрозрачные пиксели нужного цвета (диагонали «×»).
	found := false
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y && !found; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			if c.A > 0 && c.R == 0xff && c.G == 0 && c.B == 0 {
				found = true
				break
			}
		}
	}
	require.True(t, found, "в иконке нет пикселей цвета темы")
}

// Test_TabCloseIcon_ThemeColor - цвет берётся из vt.Theme.TabClose:
// у тёмной и светлой встроенных тем иконки различаются; без заданной
// темы используется цвет текста темы приложения (не паникуем).
func Test_TabCloseIcon_ThemeColor(t *testing.T) {
	dark, ok := vt.BuiltinTheme("dark")
	require.True(t, ok)
	light, ok := vt.BuiltinTheme("light")
	require.True(t, ok)
	require.NotEqual(t, tabCloseIcon(dark.TabClose).Name(),
		tabCloseIcon(light.TabClose).Name(),
		"тема терминала управляет цветом крестика")
	require.NotNil(t, tabCloseIcon(tabCloseColor(nil)),
		"без контейнера вкладок - цвет темы приложения")
}

// EOF: "tabcloseicon_test.go"
