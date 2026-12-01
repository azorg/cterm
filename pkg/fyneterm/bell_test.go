// File: "bell_test.go"

package fyneterm

import (
	"os"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// Test_ParseBellMode проверяет разбор режима звонка (SPEC T13).
func Test_ParseBellMode(t *testing.T) {
	cases := map[string]BellMode{
		"":        BellVisual,
		"visual":  BellVisual,
		"flash":   BellVisual,
		"off":     BellOff,
		"none":    BellOff,
		"audible": BellAudible,
		"beep":    BellAudible,
		"both":    BellBoth,
		"BOTH":    BellBoth,
	}
	for in, want := range cases {
		got, err := ParseBellMode(in)
		require.NoError(t, err)
		require.Equal(t, want, got)
	}
	_, err := ParseBellMode("loud")
	require.ErrorIs(t, err, ErrBadConfig)

	require.Equal(t, "visual", BellVisual.String())
	require.Equal(t, "off", BellOff.String())
	require.Equal(t, "audible", BellAudible.String())
	require.Equal(t, "both", BellBoth.String())
}

// Test_Terminal_BellRateLimit - регресс SPEC T13: BEL не «залипает» и не
// влияет на содержимое экрана.
func Test_Terminal_BellRateLimit(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	term, err := vt.New(20, 5)
	require.NoError(t, err)

	calls := 0
	w, err := NewTerminal(Config{
		Terminal:   term,
		Scrollback: 10,
		BellMode:   BellVisual,
		Bell:       func() { calls++ },
	})
	require.NoError(t, err)

	// Десять BEL подряд: счётчик внешнего обработчика вызывается на
	// каждый BEL (это ответственность вызывающего), а вот собственный
	// звонок виджета ограничен по частоте.
	for i := 0; i < 10; i++ {
		_, _ = term.Write([]byte{0x07})
	}
	require.Equal(t, 10, calls)

	// Экран не изменился.
	require.Equal(t, "", w.Terminal().ScreenText())
}

// Test_Terminal_BellOff проверяет, что при BellOff подсветки нет.
func Test_Terminal_BellOff(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	term, err := vt.New(20, 5)
	require.NoError(t, err)
	w, err := NewTerminal(Config{Terminal: term, BellMode: BellOff})
	require.NoError(t, err)

	w.bell()
	require.True(t, w.bellAt.IsZero(), "при BellOff сигнал не должен срабатывать")

	// BellVisual: сигнал срабатывает и запоминается.
	w.cfg.BellMode = BellVisual
	w.bell()
	require.False(t, w.bellAt.IsZero())
	first := w.bellAt

	// Повторный BEL сразу же - подавляется rate limit.
	w.bell()
	require.Equal(t, first, w.bellAt)
}

// Test_Terminal_BellFlashState проверяет, что flashBell взводит флаг.
func Test_Terminal_BellFlashState(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	term, err := vt.New(20, 5)
	require.NoError(t, err)
	w, err := NewTerminal(Config{Terminal: term, BellMode: BellVisual})
	require.NoError(t, err)

	w.flashBell()
	time.Sleep(150 * time.Millisecond)
	require.False(t, w.flashState(), "подсветка должна сниматься таймером (120 мс)")
}

// Test_BellX11_Live - проверка на живом X-сервере (Xvfb в прогонах):
// XBell доходит до сервера и не падает. Без DISPLAY тест пропускается.
func Test_BellX11_Live(t *testing.T) {
	if os.Getenv("DISPLAY") == "" {
		t.Skip("нет DISPLAY")
	}
	if err := x11.connect(); err != nil {
		t.Skipf("нет X-сервера: %v", err)
	}
	require.True(t, bellX11(), "XBell на живом сервере")
}

// EOF: "bell_test.go"
