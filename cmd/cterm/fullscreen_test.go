// File: "fullscreen_test.go"

//go:build gui

package main

import (
	"errors"
	"fmt"
	"testing"

	"fyne.io/fyne/v2/test"
	"github.com/azorg/cterm"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// Test_WindowSave_UnsupportedWM — баг 0252: на Windows запрос состояния
// WM недоступен даже у живого окна. Ветка трекера теряет размер канвы,
// и при перезапуске окно строится по усечённой сетке и высоте OSK.
func Test_WindowSave_UnsupportedWM(t *testing.T) {
	err := fmt.Errorf("%w: window state", fyneterm.ErrUnsupportedPlatform)
	require.False(t, useFallbackState(err, false), "Windows must save canvas pixels")
	require.True(t, useFallbackState(err, true))
	require.False(t, useFallbackState(nil, false))
	require.True(t, useFallbackState(errors.New("window destroyed"), false))
}

// Test_StateWithNormal_FullScreen - регресс бага 0057: в полноэкранном
// режиме в файл состояния идёт ОТДЕЛЬНЫЙ признак fullscreen, а размер и
// позиция - выбранные ДО разворота (а не размер экрана).
func Test_StateWithNormal_FullScreen(t *testing.T) {
	opacity := 0.8
	st := cterm.WindowState{Width: 177, Height: 50, Opacity: &opacity}
	got := stateWithNormal(st, 80, 25, [2]int{300, 200}, true, true)
	require.Equal(t, 80, got.Width, "ширина - до полного экрана")
	require.Equal(t, 25, got.Height, "высота - до полного экрана")
	require.Equal(t, 300, got.X)
	require.Equal(t, 200, got.Y)
	require.True(t, got.PositionKnown)
	require.True(t, got.FullScreen, "признак fullscreen - отдельным полем")
	require.Equal(t, 0.8, *got.Opacity, "прочие поля не теряются")

	// Выход из полного экрана: признак false, геометрия обычного окна.
	got = stateWithNormal(cterm.WindowState{Width: 80, Height: 25,
		X: 10, Y: 20, PositionKnown: true}, 90, 28, [2]int{500, 300}, true, false)
	require.False(t, got.FullScreen)
	require.Equal(t, 90, got.Width)
	require.Equal(t, 28, got.Height)
	require.Equal(t, 500, got.X)
	require.Equal(t, 300, got.Y)
}

// Test_PlanFullScreenExit_Maximized - регресс бага 0029: выход из F11
// в РАЗВЁРНУТОМ окне не навязывает геометрию обычного окна (WM вернёт
// разворот сам), а только выравнивает канву по факту; для обычного окна -
// прежнее восстановление геометрии.
func Test_PlanFullScreenExit_Maximized(t *testing.T) {
	plan := planFullScreenExit(true)
	require.False(t, plan.restoreNormal,
		"развёрнутое окно: обычную геометрию не навязываем")
	require.True(t, plan.resyncCanvas,
		"развёрнутое окно: канва выравнивается по факту")

	plan = planFullScreenExit(false)
	require.True(t, plan.restoreNormal,
		"обычное окно: геометрия возвращается")
	require.False(t, plan.resyncCanvas)
}

// Test_WindowSizeForGrid_TabBar - размер окна для сетки учитывает высоту
// панели вкладок: иначе после выхода из полного экрана окно оказывалось
// на высоту панели меньше и подгонялось бы заново (SPEC U3/W11).
func Test_WindowSizeForGrid_TabBar(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	term, err := vt.New(80, 25)
	require.NoError(t, err)
	var tabs *fyneterm.Tabs
	tabs, err = fyneterm.NewTabs(fyneterm.TabsConfig{
		WidgetConfig: func(t *vt.Terminal) fyneterm.Config {
			return fyneterm.Config{Terminal: t}
		},
		StartSession: func(cols, rows int) (fyneterm.Session, error) {
			return &blockSession{PipeSession: fyneterm.NewPipeSession(cols, rows),
				done: make(chan struct{})}, nil
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = tabs.CloseActive() })
	w, err := fyneterm.NewTerminal(fyneterm.Config{Terminal: term})
	require.NoError(t, err)

	// Одна вкладка: панель скрыта, размер - ровно сетка.
	_, err = tabs.NewTab()
	require.NoError(t, err)
	plain := windowSizeForGrid(w, tabs, 80, 25)
	require.Equal(t, w.ExactSize(80, 25), plain)

	// Две вкладки: панель видима, её высота входит в размер.
	_, err = tabs.NewTab()
	require.NoError(t, err)
	withBar := windowSizeForGrid(w, tabs, 80, 25)
	require.True(t, withBar.Height > plain.Height,
		"панель вкладок занимает место в окне")
	require.Equal(t, plain.Width, withBar.Width)
}

// Test_NormalGeometry_IgnoresInvalid - трекер обычной геометрии не
// принимает нулевую сетку (экран ещё не разложен).
func Test_NormalGeometry_IgnoresInvalid(t *testing.T) {
	var g normalGeometry
	g.set(0, 0, [2]int{1, 2}, true)
	_, _, _, known := g.get()
	require.False(t, known, "нулевая сетка не запоминается")

	g.set(80, 25, [2]int{}, false)
	cols, rows, _, known := g.get()
	require.Equal(t, 80, cols)
	require.Equal(t, 25, rows)
	require.False(t, known, "неизвестная позиция не выдумывается")
}

// EOF: "fullscreen_test.go"
