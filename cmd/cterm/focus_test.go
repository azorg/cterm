//go:build gui

// File: "focus_test.go"

package main

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// Test_FocusTab_OnlyWhenInCanvas - регресс на баг 0054: фокус активной
// вкладки ставится только когда канва уже содержит контейнер вкладок.
//
// Иначе Fyne сообщает "Failed to focus object which is not part of the
// canvas' content, menu or overlays": OnActiveChange срабатывает во время
// сборки контейнера вкладок, то есть до win.SetContent.
func Test_FocusTab_OnlyWhenInCanvas(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	w := test.NewWindow(nil)
	t.Cleanup(w.Close)
	eng, err := vt.New(80, 25)
	require.NoError(t, err)
	term, err := fyneterm.NewTerminal(fyneterm.Config{Terminal: eng})
	require.NoError(t, err)

	// Канва пуста: фокус не ставится (и ошибки в журнале нет).
	require.False(t, focusTab(w, term), "фокус до SetContent не ставится")

	// После установки содержимого фокус ставится.
	w.SetContent(container.NewMax(widget.NewLabel("x"), term))
	require.True(t, focusTab(w, term), "фокус после SetContent")
	require.Equal(t, fyne.Focusable(term), w.Canvas().Focused())

	// nil-аргументы не паникуют.
	require.False(t, focusTab(nil, term))
	require.False(t, focusTab(w, nil))
}

// Test_FocusTab_NotInContent - регресс 2026.11.24 (баг 0165): содержимое
// канвы уже установлено, но терминал ещё НЕ В НЁМ (стартовая сборка
// вкладок/плиток, виджет не разложен). Фокус ставить нельзя: Fyne пишет
// «Failed to focus object which is not part of the canvas' content, menu
// or overlays» прямо при старте приложения.
func Test_FocusTab_NotInContent(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	w := test.NewWindow(nil)
	t.Cleanup(w.Close)
	eng, err := vt.New(80, 25)
	require.NoError(t, err)
	term, err := fyneterm.NewTerminal(fyneterm.Config{Terminal: eng})
	require.NoError(t, err)

	// В канве есть содержимое, но это НЕ терминал (и он не разложен).
	w.SetContent(widget.NewLabel("other"))
	require.False(t, focusTab(w, term),
		"фокус виджета вне дерева канвы не ставится")
	require.Nil(t, w.Canvas().Focused())
}

// EOF: "focus_test.go"
