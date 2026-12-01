// File: "widget_rect_test.go"

package fyneterm

import (
	"image"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_WidgetScreenRect - регресс 2026.11.20: каждая плитка должна
// показывать СВОЮ часть фона рабочего стола. Прямоугольник виджета на
// экране = положение окна + смещение виджета ВНУТРИ окна (с учётом
// масштаба канвы), поэтому у плиток фон разный.
func Test_WidgetScreenRect(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	a, _ := newTestTerminal(t, 20, 5, DefaultConfig())
	b, _ := newTestTerminal(t, 20, 5, DefaultConfig())
	a.Resize(fyne.NewSize(200, 150))
	b.Resize(fyne.NewSize(200, 150))
	win := test.NewWindow(fyne.NewContainerWithLayout(
		&twoPanesLayout{}, a, b))
	t.Cleanup(win.Close)
	win.Resize(fyne.NewSize(400, 150))

	winRect := image.Rect(1000, 500, 1400, 650) // окно на экране
	ra := a.widgetScreenRect(winRect)
	rb := b.widgetScreenRect(winRect)

	// Окно Fyne добавляет внутренний отступ, поэтому точные координаты
	// зависят от темы; важна СУТЬ: вторая плитка смещена вправо на ширину
	// первой и обе лежат внутри окна.
	require.True(t, ra.Min.X >= winRect.Min.X, "первая - внутри окна")
	require.True(t, rb.Min.X >= ra.Max.X-2, "вторая - правее первой")
	require.True(t, rb.Max.X <= winRect.Max.X+2, "вторая - внутри окна")
	diff := ra.Dx() - rb.Dx()
	if diff < 0 {
		diff = -diff
	}
	require.True(t, diff <= 4, "ширины плиток равны: %d и %d",
		ra.Dx(), rb.Dx())
	require.NotEqual(t, ra.Min.X, rb.Min.X,
		"плитки видят РАЗНЫЕ части фона")
}

// twoPanesLayout ставит два объекта рядом (как две плитки в окне).
type twoPanesLayout struct{}

func (l *twoPanesLayout) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, 0)
}

func (l *twoPanesLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	w := size.Width / 2
	for i, o := range objs {
		o.Move(fyne.NewPos(float32(i)*w, 0))
		o.Resize(fyne.NewSize(w, size.Height))
	}
}

// EOF: "widget_rect_test.go"
