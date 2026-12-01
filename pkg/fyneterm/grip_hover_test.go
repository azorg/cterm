// File: "grip_hover_test.go"

// Подсветка при наведении и полупрозрачность ручки плиток (2x2)
// (требование пользователя 2026.11.28; SPEC U4/L6b).
package fyneterm

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"

	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// Test_Grip_HoverHighlight - ручка 2x2 подсвечивается при наведении, как
// кнопки «+»/«⋯» панели вкладок (раньше это была LowImportance-кнопка без
// подсветки).
func Test_Grip_HoverHighlight(t *testing.T) {
	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-1"))
	container := tiles.Container()
	container.Resize(fyne.NewSize(400, 240))
	container.Refresh()

	g := tiles.grip
	require.NotNil(t, g)
	require.NotNil(t, g.bg)
	require.NotNil(t, g.icon)
	require.True(t, g.Visible())

	// В покое фон прозрачный, иконка полупрозрачна.
	require.Equal(t, color.Transparent, g.bg.FillColor)
	require.Equal(t, GripTranslucency, g.icon.Translucency)

	// Наведение: кнопка ПЕРЕСТАЁТ быть прозрачной - непрозрачная заливка
	// TabHover (заметна на фоне терминала) и полностью видимая иконка
	// (замечание пользователя 2026.11.28: «подсветка должна выделять
	// кнопку», баг 0236).
	g.MouseIn(&desktop.MouseEvent{})
	require.True(t, g.hover)
	hoverFill, ok := g.bg.FillColor.(color.RGBA)
	require.True(t, ok)
	require.Equal(t, uint8(0xff), hoverFill.A,
		"заливка наведения непрозрачна: кнопка не просвечивает")
	// Контраст к фону терминала: подсветку видно.
	th := g.theme()
	require.Equal(t, th.HoverFill(), hoverFill)
	require.True(t, vt.ContrastRatio(hoverFill, th.Background) >= vt.HoverMinContrast,
		"контраст подсветки к фону %.2f",
		vt.ContrastRatio(hoverFill, th.Background))
	// В Fyne 0 - непрозрачно: при наведении иконка ПОЛНОСТЬЮ видна
	// (прежнее 1.0 делало её невидимой - «кнопка тускнеет», баг 0236).
	require.Equal(t, float64(gripHoverTranslucency), g.icon.Translucency)
	require.Equal(t, float32(TabFrameStroke), g.bg.StrokeWidth,
		"рамка подсветки видна")

	// Уход: возврат к полупрозрачной иконке без заливки.
	g.MouseOut()
	require.False(t, g.hover)
	require.Equal(t, color.Transparent, g.bg.FillColor)
	require.Equal(t, float32(0), g.bg.StrokeWidth, "рамка снята")
	require.Equal(t, GripTranslucency, g.icon.Translucency)
}

// Test_Grip_HoverInterfaces - ручка реализует наведение/курсор/перетаскивание
// и остаётся кликабельной (меню плитки).
func Test_Grip_HoverInterfaces(t *testing.T) {
	tiles := newTestTiles(t)
	g := tiles.grip
	require.NotNil(t, g)
	var _ desktop.Hoverable = g
	var _ desktop.Cursorable = g
	var _ fyne.Draggable = g
	var _ fyne.Tappable = g
	t.Log("ручка реализует Hoverable/Cursorable/Draggable/Tappable")
	require.Equal(t, desktop.PointerCursor, g.Cursor())
}

// Test_Grip_TranslucencyRange - «чуть прозрачнее»: иконка видна, но не
// глухая (0.4..0.8), чтобы не заслонять текст терминала.
func Test_Grip_TranslucencyRange(t *testing.T) {
	require.True(t, GripTranslucency > 0.3)
	require.True(t, GripTranslucency < 0.8,
		"иконка не должна быть полностью непрозрачной")
	// Иконка — сетка 2x2 (режим плиток отличается от «⋯» вкладок).
	tiles := newTestTiles(t)
	require.NotNil(t, tiles.grip)
	require.NotNil(t, tiles.grip.icon)
	require.Equal(t, theme.GridIcon(), tiles.grip.icon.Resource)
}

// EOF: "grip_hover_test.go"
