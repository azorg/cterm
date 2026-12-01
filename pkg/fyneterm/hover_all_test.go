// File: "hover_all_test.go"

// Все кнопки панели вкладок и ручка плиток подсвечиваются при наведении
// ОДИНАКОВО (требование пользователя 2026.11.28): заголовок вкладки, «×»,
// «+», «⋯» и ручка 2x2 плиток.
package fyneterm

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// hoverables собирает все элементы панели, у которых есть наведение.
func Test_HoverAll_TabBarButtons(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	tabs := newCompactTabs(t)
	win := test.NewWindow(tabs.Container())
	t.Cleanup(win.Close)
	win.Resize(fyne.NewSize(700, 300))
	win.Canvas().Refresh(win.Content())

	// Две вкладки: у каждой есть заголовок и «×».
	second, err := tabs.NewTab()
	require.NoError(t, err)
	_ = second
	tabs.RefreshBar()
	win.Canvas().Refresh(win.Content())

	tabs.mu.Lock()
	items := make([]*tab, len(tabs.tabs))
	copy(items, tabs.tabs)
	plus, menu := tabs.plus, tabs.menuBtn
	tabs.mu.Unlock()
	require.True(t, len(items) >= 2)

	type hoverCase struct {
		name string
		obj  desktop.Hoverable
		bg   *canvas.Rectangle
		// stroke - ожидаемая толщина рамки при наведении: плашка
		// вкладки/«+»/«⋯» усиливает рамку, у «×» она своя, 1 px.
		stroke float32
	}
	var cases []hoverCase
	for i, it := range items {
		require.NotNil(t, it.button, "заголовок вкладки %d", i)
		require.NotNil(t, it.close, "крестик вкладки %d", i)
		require.NotNil(t, it.closeBg, "у «×» свой фон (вкладка %d)", i)
		cases = append(cases,
			hoverCase{"title", it.button, it.bg, TabFrameHoverStroke},
			// «×» подсвечивает ТОЛЬКО себя (2026.11.28).
			hoverCase{"close", it.close, it.closeBg, TabFrameStroke})
	}
	if plus != nil {
		cases = append(cases, hoverCase{"plus", plus, plus.bg, TabFrameHoverStroke})
	}
	if menu != nil {
		cases = append(cases, hoverCase{"menu", menu, menu.bg, TabFrameHoverStroke})
	}
	require.True(t, len(cases) >= 6, "заголовки, ×, + и ⋯")

	for _, c := range cases {
		if c.obj == nil || c.bg == nil {
			t.Fatalf("%s: элемент или фон nil", c.name)
		}
		before := c.bg.FillColor
		beforeStroke := c.bg.StrokeWidth
		c.obj.MouseIn(&desktop.MouseEvent{})
		after := c.bg.FillColor
		require.NotEqual(t, before, after,
			"%s: наведение должно менять заливку", c.name)
		require.Equal(t, c.stroke, c.bg.StrokeWidth,
			"%s: толщина рамки при наведении", c.name)
		require.NotEqual(t, color.Transparent, after,
			"%s: подсветка видима", c.name)
		// Подсветка должна ВЫДЕЛЯТЬ кнопку: непрозрачная заливка
		// (не «прозрачная кнопка»), заметная на фоне.
		fill, ok := after.(color.RGBA)
		require.True(t, ok, "%s: заливка RGBA", c.name)
		require.Equal(t, uint8(0xff), fill.A,
			"%s: заливка непрозрачна", c.name)
		c.obj.MouseOut()
		require.Equal(t, before, c.bg.FillColor,
			"%s: снятие наведения возвращает фон", c.name)
		require.Equal(t, beforeStroke, c.bg.StrokeWidth,
			"%s: толщина рамки восстанавливается", c.name)
	}
}

// Test_HoverAll_CloseButtonLocal - регресс требования 2026.11.28:
// наведение на «×» подсвечивает ТОЛЬКО крестик, плашка вкладки
// (заголовок) остаётся в покое; наведение на заголовок по-прежнему
// подсвечивает плашку.
func Test_HoverAll_CloseButtonLocal(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	tabs := newCompactTabs(t)
	win := test.NewWindow(tabs.Container())
	t.Cleanup(win.Close)
	win.Resize(fyne.NewSize(700, 300))
	win.Canvas().Refresh(win.Content())
	_, err := tabs.NewTab()
	require.NoError(t, err)
	tabs.RefreshBar()
	win.Canvas().Refresh(win.Content())

	tabs.mu.Lock()
	item := tabs.tabs[0]
	bg, closeBg := item.bg, item.closeBg
	closeBtn, titleBtn := item.close, item.button
	plaqueBefore := bg.FillColor
	tabs.mu.Unlock()
	require.NotNil(t, closeBg)
	require.Equal(t, color.Transparent, closeBg.FillColor)

	closeBtn.MouseIn(&desktop.MouseEvent{})
	require.NotEqual(t, color.Transparent, closeBg.FillColor,
		"«×» подсвечивается")
	require.Equal(t, plaqueBefore, bg.FillColor,
		"плашка вкладки при наведении на «×» НЕ меняется")
	closeBtn.MouseOut()
	require.Equal(t, color.Transparent, closeBg.FillColor)

	titleBtn.MouseIn(&desktop.MouseEvent{})
	require.NotEqual(t, plaqueBefore, bg.FillColor,
		"заголовок по-прежнему подсвечивает всю плашку")
	require.Equal(t, color.Transparent, closeBg.FillColor,
		"фон «×» при наведении на заголовок не включается")
	titleBtn.MouseOut()
}

// Test_HoverAll_GripHighlight - ручка 2x2 тоже подсвечивается (проверка
// «одинаково со всеми»): фон меняется и иконка становится непрозрачной.
func Test_HoverAll_GripHighlight(t *testing.T) {
	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-1"))
	container := tiles.Container()
	container.Resize(fyne.NewSize(400, 240))
	container.Refresh()
	g := tiles.grip
	require.NotNil(t, g)
	require.Equal(t, color.Transparent, g.bg.FillColor)
	g.MouseIn(&desktop.MouseEvent{})
	require.NotEqual(t, color.Transparent, g.bg.FillColor)
	require.Equal(t, float64(gripHoverTranslucency), g.icon.Translucency)
	g.MouseOut()
	require.Equal(t, GripTranslucency, g.icon.Translucency)
}

// Test_HoverAll_LowContrastTheme - даже если тема задала tab-hover почти
// равным фону (как тема товарища автора: {27,32,36} при фоне {7,11,15}),
// заливка наведения ВИДИМА: HoverFill доводит контраст до
// vt.HoverMinContrast (баг 0236, четвёртая итерация).
func Test_HoverAll_LowContrastTheme(t *testing.T) {
	th, _ := vt.BuiltinTheme("dark")
	th.TabHover = th.Background
	require.NoError(t, th.Build())
	fill, ok := tabFillColor(th, false, true).(color.RGBA)
	require.True(t, ok)
	require.True(t, vt.ContrastRatio(fill, th.Background) >= vt.HoverMinContrast,
		"контраст заливки %.2f", vt.ContrastRatio(fill, th.Background))
	require.NotEqual(t, th.Background, fill)
}

// Test_PlaqueHover_Callbacks - прозрачный слой наведения плашки (закрывает
// промежуток между подписью и «×» и внутренние отступы) вызывает
// подсветку на вход/выход и не мешает интерфейсам нажатия/перетаскивания.
func Test_PlaqueHover_Callbacks(t *testing.T) {
	in, out := 0, 0
	h := newPlaqueHover(func() { in++ }, func() { out++ })
	var _ desktop.Hoverable = h
	h.MouseIn(&desktop.MouseEvent{})
	h.MouseMoved(&desktop.MouseEvent{})
	h.MouseOut()
	require.Equal(t, 1, in)
	require.Equal(t, 1, out)
	// Слой не перехватывает клики/перетаскивание: кнопка под ним
	// остаётся нажимаемой и перетаскиваемой для Fyne.
	_, tappable := interface{}(h).(fyne.Tappable)
	_, draggable := interface{}(h).(fyne.Draggable)
	require.False(t, tappable, "слой не должен быть Tappable")
	require.False(t, draggable, "слой не должен быть Draggable")
}

// EOF: "hover_all_test.go"
