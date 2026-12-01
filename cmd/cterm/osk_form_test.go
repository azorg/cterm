// File: "osk_form_test.go"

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

// Test_OSKFormRouter - стенд баг 0101/E-0023: ввод с экранной
// клавиатуры в поле Fyne не теряет фокус; стрелки и Backspace действуют в
// поле; Tab/Shift+Tab с клавиатуры ПЕРЕВОДЯТ фокус между полями.
func Test_OSKFormRouter(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	first := widget.NewEntry()
	second := widget.NewEntry()
	win := test.NewWindow(container.NewVBox(first, second))
	t.Cleanup(win.Close)
	win.Resize(fyne.NewSize(400, 200))

	r := &oskFormRouter{win: win, settingsShown: func() bool { return true }}
	win.Canvas().Focus(first)

	// Символы идут в поле, фокус остаётся у него.
	require.True(t, r.rune('a'))
	require.True(t, r.rune('b'))
	require.Equal(t, "ab", first.Text)
	require.True(t, win.Canvas().Focused() == fyne.Focusable(first),
		"фокус не ушёл с поля")

	// Backspace удаляет символ.
	require.True(t, r.special(fyne.KeyBackspace, 0))
	require.Equal(t, "a", first.Text)

	// Стрелка влево и вставка - курсор двигается.
	require.True(t, r.rune('b'))
	require.True(t, r.special(fyne.KeyLeft, 0))
	require.True(t, r.rune('X'))
	require.Equal(t, "aXb", first.Text)

	// Tab переводит фокус на следующее поле (с экранной клавиатуры).
	require.True(t, r.special(fyne.KeyTab, 0))
	require.True(t, win.Canvas().Focused() == fyne.Focusable(second),
		"Tab с клавиатуры переводит фокус на следующее поле")

	// Shift+Tab возвращает назад.
	require.True(t, r.special(fyne.KeyTab, fyne.KeyModifierShift))
	require.True(t, win.Canvas().Focused() == fyne.Focusable(first),
		"Shift+Tab с клавиатуры возвращает фокус")

	// Когда настройки закрыты, маршрутизатор не вмешивается.
	r.settingsShown = func() bool { return false }
	require.False(t, r.rune('z'))
	require.False(t, r.special(fyne.KeyLeft, 0))
	require.Equal(t, "aXb", first.Text)
}

// EOF: "osk_form_test.go"
