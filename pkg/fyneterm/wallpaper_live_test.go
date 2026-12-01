// File: "wallpaper_live_test.go"
// Применение подложки псевдопрозрачности на ходу (баг 0146): настройки
// window.wallpaper/-blur/-darken из окна настроек должны действовать без
// перезапуска.

package fyneterm

import (
	"image"
	"image/color"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// lumSum возвращает сумму каналов пикселя (яркость для сравнения).
func lumSum(c color.RGBA) int { return int(c.R) + int(c.G) + int(c.B) }

// Test_Terminal_SetWallpaperDarken - затемнение подложки применяется к
// уже установленной картинке: кэш подготовленного фона сбрасывается, и
// следующий кадр рисуется темнее. До исправления затемнение читалось
// только при создании виджета, т.е. после перезапуска.
func Test_Terminal_SetWallpaperDarken(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Wallpaper = markImage() // 400x400, квадранты
	cfg.WallpaperMode = WallpaperFill
	cfg.Opacity = 1
	cfg.WallpaperDarken = 0
	w, _ := newTestTerminal(t, 20, 5, cfg)

	before := drawBackdropForTest(t, w, 40, 20).RGBAAt(5, 5)
	require.Equal(t, 0.0, w.Config().WallpaperDarken)

	w.SetWallpaperDarken(0.5)
	require.Equal(t, 0.5, w.Config().WallpaperDarken)

	after := drawBackdropForTest(t, w, 40, 20).RGBAAt(5, 5)
	require.True(t, lumSum(after) < lumSum(before),
		"подложка должна потемнеть: было %v, стало %v", before, after)

	// Значения зажимаются в 0..1.
	w.SetWallpaperDarken(2)
	require.Equal(t, 1.0, w.Config().WallpaperDarken)
	w.SetWallpaperDarken(-1)
	require.Equal(t, 0.0, w.Config().WallpaperDarken)
}

// Test_Terminal_SetWallpaperDarkenNoWallpaper - затемнение без подложки
// безопасно (картинки нет, кэш пуст).
func Test_Terminal_SetWallpaperDarkenNoWallpaper(t *testing.T) {
	w, _ := newTestTerminal(t, 20, 5, DefaultConfig())
	w.SetWallpaperDarken(0.7)
	require.Equal(t, 0.7, w.Config().WallpaperDarken)
	require.False(t, w.HasWallpaper())
}

// Test_Terminal_SetWallpaperNone - снятие подложки (window.wallpaper:
// none) действительно выключает её на ходу.
func Test_Terminal_SetWallpaperNone(t *testing.T) {
	w, _ := newTestTerminal(t, 20, 5, DefaultConfig())
	w.SetWallpaper(markImage(), 0)
	require.True(t, w.HasWallpaper())

	w.SetWallpaperMode(nil, WallpaperNone, DesktopZoomed, 0)
	require.False(t, w.HasWallpaper())

	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	require.False(t, w.drawWallpaper(dst),
		"подложка выключена - рисовать нечего")
}

// EOF: "wallpaper_live_test.go"
