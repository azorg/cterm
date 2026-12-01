// File: "cursor_test.go"

package fyneterm

import (
	"image"
	"image/color"
	"image/draw"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_Cursor_BlinkOffByDefault - регресс SPEC W4: мигание курсора по
// умолчанию ВЫКЛЮЧЕНО, курсор рисуется постоянно.
func Test_Cursor_BlinkOffByDefault(t *testing.T) {
	w, _ := newTestTerminal(t, 20, 5, DefaultConfig())
	require.False(t, w.CursorBlinkEnabled(), "мигание должно быть выключено по умолчанию")
	require.False(t, DefaultConfig().CursorBlink)

	w.FocusGained()
	// Даже если внутренний флаг мигания «погас», кадр рисует курсор.
	w.mu.Lock()
	w.blinkOn = false
	w.mu.Unlock()
	require.True(t, w.cursorVisible(), "без мигания курсор виден всегда")
}

// Test_Cursor_SetBlink - включение/выключение мигания на ходу (SPEC W4).
func Test_Cursor_SetBlink(t *testing.T) {
	w, _ := newTestTerminal(t, 20, 5, DefaultConfig())
	w.FocusGained()

	w.SetCursorBlink(true)
	require.True(t, w.CursorBlinkEnabled())
	w.mu.Lock()
	w.blinkOn = false
	w.mu.Unlock()
	require.False(t, w.cursorVisible(), "при включённом мигании курсор гаснет")

	w.SetCursorBlink(false)
	require.False(t, w.CursorBlinkEnabled())
	require.True(t, w.cursorVisible(), "после выключения курсор виден постоянно")
}

// Test_Cursor_BlinkWithoutFocus - без фокуса курсор рисуется «полым»,
// независимо от мигания.
func Test_Cursor_BlinkWithoutFocus(t *testing.T) {
	w, _ := newTestTerminal(t, 20, 5, DefaultConfig())
	w.SetCursorBlink(true)
	w.mu.Lock()
	w.focused = false
	w.blinkOn = false
	w.mu.Unlock()
	require.True(t, w.cursorVisible())
}

// Test_Cursor_ConfigBlink - мигание включается через конфигурацию.
func Test_Cursor_ConfigBlink(t *testing.T) {
	cfg := DefaultConfig()
	cfg.CursorBlink = true
	w, _ := newTestTerminal(t, 20, 5, cfg)
	require.True(t, w.CursorBlinkEnabled())
	w.FocusGained()
	w.mu.Lock()
	w.blinkOn = false
	w.mu.Unlock()
	require.False(t, w.cursorVisible())
}

// Test_CursorStyle_Parse - формы курсора: "" (умолчание negative),
// auto/block/negative/underline/bar и псевдонимы; неизвестное - ошибка
// (SPEC W4).
func Test_CursorStyle_Parse(t *testing.T) {
	cases := map[string]CursorStyle{
		"":          CursorNegative,
		"auto":      CursorAuto,
		"program":   CursorAuto,
		" block ":   CursorBlock,
		"rectangle": CursorBlock,
		"negative":  CursorNegative,
		"inverse":   CursorNegative,
		"underline": CursorUnderline,
		"bar":       CursorBar,
		"i-beam":    CursorBar,
	}
	for in, want := range cases {
		got, err := ParseCursorStyle(in)
		require.NoError(t, err, in)
		require.Equal(t, want, got, in)
	}
	_, err := ParseCursorStyle("blink")
	require.ErrorIs(t, err, ErrBadConfig)
	require.Equal(t, "negative", CursorNegative.String())
}

// frameWithStyle рисует кадр с заданной формой курсора и возвращает
// картинку и метрики клетки.
func frameWithStyle(t *testing.T, style CursorStyle, feed string) (*image.RGBA,
	float64, float64, *Terminal) {

	t.Helper()
	cfg := DefaultConfig()
	cfg.CursorStyle = style
	w, _ := newTestTerminal(t, 20, 5, cfg)
	if feed != "" {
		sess := w.sess.(*recSession)
		sess.Feed([]byte(feed))
		waitOutput(t, w, "")
	}
	cw, ch := w.CellSize()
	img := w.drawFrame(int(cw*20), int(ch*5)).(*image.RGBA)
	return img, cw, ch, w
}

// Test_CursorStyle_Negative - негативный курсор (как в xfce4-terminal):
// клетка инвертируется (фон = цвет текста темы), а не рамка.
func Test_CursorStyle_Negative(t *testing.T) {
	img, cw, ch, w := frameWithStyle(t, CursorNegative, "")
	th := w.cfg.Theme
	center := img.RGBAAt(int(cw/2), int(ch/2))
	require.Equal(t, th.ForegroundColor(), center,
		"центр клетки залит цветом текста (инверсия)")
	// Рамка блока (старое поведение) центр не заливает.
	img2, cw2, ch2, w2 := frameWithStyle(t, CursorBlock, "")
	center2 := img2.RGBAAt(int(cw2/2), int(ch2/2))
	require.Equal(t, w2.cfg.Theme.BackgroundColor(), center2,
		"блок-рамка центр не заливает")
}

// Test_CursorStyle_Shapes - underline и bar: линия у нижней/левой кромки
// клетки, центр остаётся фоном (SPEC W4).
func Test_CursorStyle_Shapes(t *testing.T) {
	img, cw, ch, w := frameWithStyle(t, CursorUnderline, "")
	cursor := w.cfg.Theme.Cursor
	require.Equal(t, cursor, img.RGBAAt(int(cw/2), int(ch)-1),
		"подчёркивание внизу клетки")
	require.Equal(t, w.cfg.Theme.BackgroundColor(),
		img.RGBAAt(int(cw/2), int(ch/2)), "центр не залит")

	img, cw, ch, w = frameWithStyle(t, CursorBar, "")
	require.Equal(t, w.cfg.Theme.Cursor, img.RGBAAt(0, int(ch/2)),
		"черта слева клетки")
}

// Test_CursorStyle_AutoHonoursDECSCUSR - auto уважает форму от программы
// (DECSCUSR 4 = подчёркивание), а явная настройка её перекрывает.
func Test_CursorStyle_AutoHonoursDECSCUSR(t *testing.T) {
	img, cw, ch, w := frameWithStyle(t, CursorAuto, "\x1b[4 q")
	require.Equal(t, w.cfg.Theme.Cursor, img.RGBAAt(int(cw/2), int(ch)-1),
		"DECSCUSR 4: подчёркивание")

	img, cw, ch, w = frameWithStyle(t, CursorBar, "\x1b[4 q")
	require.Equal(t, w.cfg.Theme.Cursor, img.RGBAAt(0, int(ch/2)),
		"настройка bar перекрывает DECSCUSR")

	// SetCursorStyle на ходу (окно настроек).
	w2, _ := newTestTerminal(t, 20, 5, DefaultConfig())
	w2.SetCursorStyle(CursorNegative)
	require.Equal(t, CursorNegative, w2.CursorStyleSetting())
}

// Test_Terminal_OpacityZeroNoTint - регресс 2026.11.20: при 100%
// прозрачности (opacity 0) подложка остаётся БЕЗ примеси цвета темы:
// premul(A=0) не должен оставлять ненулевые RGB (иначе draw.Over
// подмешивал фон темы и цвета искажались).
func Test_Terminal_OpacityZeroNoTint(t *testing.T) {
	// premul: полностью прозрачный - ровно нулевой RGBA.
	require.Equal(t, color.RGBA{}, premul(color.RGBA{R: 10, G: 20, B: 30}))
	require.Equal(t, color.RGBA{R: 1, G: 2, B: 3, A: 0xff},
		premul(color.RGBA{R: 1, G: 2, B: 3, A: 0xff}))

	wall := image.NewRGBA(image.Rect(0, 0, 32, 32))
	draw.Draw(wall, wall.Bounds(), image.NewUniform(
		color.RGBA{R: 0, G: 200, B: 0, A: 0xff}), image.Point{}, draw.Src)
	cfg := DefaultConfig()
	cfg.Opacity = 0
	cfg.OpacitySet = true
	cfg.Wallpaper = wall
	cfg.WallpaperDarken = 0
	cfg.WallpaperBlur = 0
	w, _ := newTestTerminal(t, 20, 5, cfg)
	img := w.drawFrame(80, 40).(*image.RGBA)
	// Клетка (1,0) - не курсор: фон = подложка ровно, без цвета темы.
	got := img.RGBAAt(20, 10)
	require.Equal(t, color.RGBA{R: 0, G: 200, B: 0, A: 0xff}, got,
		"при opacity 0 подложка не должна подкрашиваться фоном темы")
}

// EOF: "cursor_test.go"
