// File: "zoom_test.go"

//go:build gui

package main

import (
	"math"
	"testing"

	"fyne.io/fyne/v2/test"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// inDelta проверяет |got-want| <= delta (в локальном testify нет InDelta).
func inDelta(t *testing.T, want, got, delta float64, msg ...any) {
	t.Helper()
	if math.Abs(got-want) > delta {
		t.Fatalf("получено %v, ожидалось %v (±%v) %v", got, want, delta, msg)
	}
}

// newZoomTerminal создаёт виджет терминала с размером шрифта size.
func newZoomTerminal(t *testing.T, size float64) *fyneterm.Terminal {
	t.Helper()
	term, err := vt.New(20, 5)
	require.NoError(t, err)
	w, err := fyneterm.NewTerminal(fyneterm.Config{
		Terminal: term,
		Font:     fyneterm.FontConfig{Size: size, Zoom: 1},
	})
	require.NoError(t, err)
	return w
}

// Test_NeedWallpaper - регресс: после `cterm --reset` в конфигурации нет
// window.wallpaper, и без подхвата обоев изменение прозрачности было
// невидимо до входа в настройки (баг 2026.11.20). Подложка нужна, когда
// прозрачность < 1 и её ещё нет.
func Test_NeedWallpaper(t *testing.T) {
	require.True(t, needWallpaper(0.9, false), "прозрачность без подложки")
	require.False(t, needWallpaper(1, false), "непрозрачный фон")
	require.False(t, needWallpaper(0.9, true), "подложка уже есть")
	require.False(t, needWallpaper(0, true))
	require.True(t, needWallpaper(0, false), "полностью прозрачный фон")
}

// Test_SheetTargets - глобальные параметры раздаются плиткам в режиме
// плиток, иначе вкладкам, иначе единственному виджету.
func Test_SheetTargets(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	first := newZoomTerminal(t, 14)
	require.Equal(t, []*fyneterm.Terminal{first},
		sheetTargets(false, nil, nil, first),
		"до создания контейнеров - первый виджет")
	require.Equal(t, 0, len(sheetTargets(false, nil, nil, nil)))

	tiles := newTestTilesContainer(t)
	require.NoError(t, tiles.Attach(newTestTileTerminal(t), "p-1"))
	require.NoError(t, tiles.Attach(newTestTileTerminal(t), "p-2"))
	require.Equal(t, 2, len(sheetTargets(true, tiles, nil, first)),
		"в плитках - все плитки")
}

// EOF: "zoom_test.go"
