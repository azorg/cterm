// File: "hint_test.go"

package fyneterm

import (
	"testing"
	"time"

	"fyne.io/fyne/v2/test"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// Test_Terminal_FontHint - регресс SPEC W10: при смене размера шрифта
// показывается плашка с размером шрифта и гаснет через заданную паузу.
func Test_Terminal_FontHint(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	term, err := vt.New(40, 12)
	require.NoError(t, err)
	w, err := NewTerminal(Config{
		Terminal:        term,
		Scrollback:      100,
		ResizeIndicator: true,
		FontHintDelay:   60 * time.Millisecond,
	})
	require.NoError(t, err)
	w.Resize(w.MinSize())

	require.False(t, w.hintActive())

	// Увеличение шрифта: плашка с "…pt" и размером сетки.
	require.True(t, w.ZoomIn())
	require.True(t, w.hintActive(), "плашка должна появиться при zoom")
	w.mu.Lock()
	line1, line2 := w.hint.line1, w.hint.line2
	w.mu.Unlock()
	require.Contains(t, line1, "pt")
	require.Contains(t, line2, "x")

	// Через паузу плашка гаснет.
	time.Sleep(120 * time.Millisecond)
	require.False(t, w.hintActive())

	// Сброс размера шрифта тоже показывает плашку.
	require.True(t, w.ZoomReset())
	require.True(t, w.hintActive())
}

// Test_FormatHints проверяет форматирование строк плашки.
func Test_FormatHints(t *testing.T) {
	require.Equal(t, "80x25", formatGrid(80, 25))
	require.Equal(t, "720x525 px", formatPixels(720, 525))
	require.Equal(t, "14 pt", formatFontSize(14))
	require.Equal(t, "13.5 pt", formatFontSize(13.5))
}

// Test_Terminal_MinGrid - регресс бага 0004: после SetMinGrid(1,1) окно
// можно уменьшать до одной клетки.
func Test_Terminal_MinGrid(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	term, err := vt.New(80, 25)
	require.NoError(t, err)
	w, err := NewTerminal(Config{Terminal: term, Scrollback: 10})
	require.NoError(t, err)

	// До явного разрешения минимум - стартовая сетка.
	cw, ch := w.CellSize()
	min := w.MinSize()
	require.True(t, min.Width >= float32(80*cw)-1)
	require.True(t, min.Height >= float32(25*ch)-1)

	// Разрешаем 1x1 и проверяем, что минимум уменьшился до одной клетки.
	w.SetMinGrid(1, 1)
	min = w.MinSize()
	if min.Width > float32(cw)+1 || min.Height > float32(ch)+1 {
		t.Fatalf("MinSize после SetMinGrid(1,1) = %vx%v, want ~%vx%v",
			min.Width, min.Height, cw, ch)
	}
}

// Test_TransparencyHint - регресс 2026.11.20: при глобальной смене
// прозрачности (обработчик приложения) плашка с процентами в центре
// пропала. ShowTransparencyHint взводит её так же, как OpacityIncrease/
// Decrease (SPEC W10).
func Test_TransparencyHint(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ResizeIndicator = true
	w, _ := newTestTerminal(t, 20, 5, cfg)

	w.SetOpacity(0.5)
	w.ShowTransparencyHint(0.5)
	w.mu.Lock()
	got := w.hint
	w.mu.Unlock()
	require.False(t, got.until.IsZero(), "плашка взведена")
	require.Contains(t, got.line1, "50",
		"в плашке проценты прозрачности: %q", got.line1)
	require.True(t, got.line2 != "", "вторая строка - сетка")

	// Без индикатора (ResizeIndicator=false) плашки нет.
	cfg2 := DefaultConfig()
	cfg2.ResizeIndicator = false
	w2, _ := newTestTerminal(t, 20, 5, cfg2)
	w2.SetOpacity(0.5)
	w2.ShowTransparencyHint(0.5)
	w2.mu.Lock()
	empty := w2.hint.until.IsZero()
	w2.mu.Unlock()
	require.True(t, empty, "индикатор выключен - плашки нет")
}

// EOF: "hint_test.go"
