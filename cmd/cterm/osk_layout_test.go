// File: "osk_layout_test.go"

//go:build gui

package main

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_OSKToggle_WindowSizeUnchanged - регресс 2026.11.21 (SPEC-MOBILE
// M10/Д-M12): включение/выключение экранной клавиатуры НЕ меняет внешний
// размер окна — ни в обычном режиме, ни в fullscreen. Меняется только
// площадь терминала (меньше строк).
func Test_OSKToggle_WindowSizeUnchanged(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	for _, full := range []bool{false, true} {
		name := "windowed"
		if full {
			name = "fullscreen"
		}
		t.Run(name, func(t *testing.T) {
			win := app.NewWindow("osk-layout")
			t.Cleanup(win.Close)
			win.Resize(fyne.NewSize(800, 600))
			if full {
				win.SetFullScreen(true)
			}

			deck := container.NewVBox(widget.NewLabel("terminal"))
			panel := container.NewVBox(widget.NewLabel("keyboard"))
			win.SetContent(deck)
			win.Canvas().Refresh(win.Content())
			before := win.Canvas().Size()
			var shownHeight float32

			// Включили клавиатуру: размер окна тот же, терминал ниже.
			applyOSKView(win, deck, panel, true)
			win.Canvas().Refresh(win.Content())
			require.Equal(t, before, win.Canvas().Size(),
				"включение OSK изменило размер окна")
			shownHeight = deck.Size().Height
			require.True(t, shownHeight < before.Height,
				"терминал должен стать ниже: %.0f из %.0f",
				shownHeight, before.Height)

			// Выключили: окно по-прежнему того же размера.
			applyOSKView(win, deck, panel, false)
			win.Canvas().Refresh(win.Content())
			require.Equal(t, before, win.Canvas().Size(),
				"выключение OSK изменило размер окна")
			require.True(t, deck.Size().Height > shownHeight,
				"терминал должен вернуть высоту: %.0f > %.0f",
				deck.Size().Height, shownHeight)
		})
	}
}

// Test_ApplyOSKView_NilSafe - без окна/дек просто ничего не делает.
func Test_ApplyOSKView_NilSafe(t *testing.T) {
	applyOSKView(nil, nil, nil, true)
	applyOSKView(nil, nil, nil, false)
}

// Test_OskAtCeiling - регресс баг 0086: клавиатура не должна занимать
// всё окно (терминалу остаётся резерв), но и не блокируется раньше времени.
func Test_OskAtCeiling(t *testing.T) {
	// Панель 700 px при окне 800: терминалу остаётся 100 px - можно.
	require.False(t, oskAtCeiling(800, 100, 700))
	// Панель 760 px: терминалу меньше резерва (64) - потолок.
	require.True(t, oskAtCeiling(800, 0, 760))
	// Большой MinSize листа учитывается как резерв.
	require.True(t, oskAtCeiling(800, 300, 550))
	require.False(t, oskAtCeiling(800, 300, 480))
	// Неизвестная высота окна - не блокируем (fail-open: окно ещё не создано).
	require.False(t, oskAtCeiling(0, 0, 1000))
}

// EOF: "osk_layout_test.go"
