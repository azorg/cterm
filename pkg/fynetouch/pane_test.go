// File: "pane_test.go"

package fynetouch

import (
	"math"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/azorg/cterm/pkg/testify/require"
)

// tallContent — содержимое выше окна: n строк по 20 px.
func tallContent(n int) fyne.CanvasObject {
	rows := make([]fyne.CanvasObject, 0, n)
	for i := 0; i < n; i++ {
		rows = append(rows, widget.NewLabel("row"))
	}
	return container.NewVBox(rows...)
}

// paneCanvas собирает Pane в окне test-драйвера и возвращает канву.
func paneCanvas(t *testing.T, pane *Pane, size fyne.Size) fyne.Canvas {
	t.Helper()
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("")
	win.SetContent(pane)
	win.Resize(size)
	// Раскладка в test-драйвере ленивая: без Refresh Scroll видит нулевую
	// высоту содержимого и не двигается.
	win.Canvas().Refresh(pane)
	return win.Canvas()
}

// Test_Pane_DragScrolls - протяжка двигает содержимое (контент следует за
// пальцем): вниз - к началу (Offset.Y уменьшается), вверх - дальше.
func Test_Pane_DragScrolls(t *testing.T) {
	pane := NewVScroll(tallContent(40))
	c := paneCanvas(t, pane, fyne.NewSize(200, 200))
	scroll := pane.Scroll()
	require.NotNil(t, scroll)
	require.Equal(t, float32(0), scroll.Offset.Y, "сначала начало списка")

	// Палец вверх (dy < 0) - к концу содержимого.
	test.Drag(c, fyne.NewPos(100, 100), 0, -60)
	moved := scroll.Offset.Y
	require.True(t, moved > 0, "протяжка вверх прокручивает вперёд: %v", moved)

	// Палец вниз - обратно к началу.
	test.Drag(c, fyne.NewPos(100, 100), 0, 30)
	require.True(t, scroll.Offset.Y < moved,
		"протяжка вниз возвращает к началу: %v < %v", scroll.Offset.Y, moved)
}

// Test_Pane_ClampsAtEdges - за края содержимого прокрутка не выходит, а
// жест не «залипает»: после возврата к началу дальнейшее движение вниз
// оставляет смещение нулевым.
func Test_Pane_ClampsAtEdges(t *testing.T) {
	pane := NewVScroll(tallContent(40))
	c := paneCanvas(t, pane, fyne.NewSize(200, 200))
	scroll := pane.Scroll()

	test.Drag(c, fyne.NewPos(100, 100), 0, 500)
	require.Equal(t, float32(0), scroll.Offset.Y, "выше начала не уходит")

	test.Drag(c, fyne.NewPos(100, 100), 0, -100000)
	max := scroll.Content.MinSize().Height - scroll.Size().Height
	require.True(t, max > 0)
	require.Equal(t, max, scroll.Offset.Y, "ниже конца не уходит")
}

// Test_Pane_Direction - вертикальный Pane игнорирует горизонтальную
// составляющую жеста (и наоборот).
func Test_Pane_Direction(t *testing.T) {
	pane := NewVScroll(tallContent(40))
	c := paneCanvas(t, pane, fyne.NewSize(200, 200))
	scroll := pane.Scroll()

	test.Drag(c, fyne.NewPos(100, 100), -80, 0)
	require.Equal(t, float32(0), scroll.Offset.X)
	require.Equal(t, float32(0), scroll.Offset.Y, "горизонталь не листает")

	// Оба направления: работают обе оси.
	both := NewScroll(tallContent(40))
	c2 := paneCanvas(t, both, fyne.NewSize(200, 200))
	test.Drag(c2, fyne.NewPos(100, 100), 0, -40)
	require.True(t, both.Scroll().Offset.Y > 0)
}

// Test_Pane_ShortContentNoDrag - содержимое короче окна не двигается
// (пределы нулевые), смещение остаётся нулевым.
func Test_Pane_ShortContentNoDrag(t *testing.T) {
	pane := NewVScroll(widget.NewLabel("one"))
	c := paneCanvas(t, pane, fyne.NewSize(200, 200))
	test.Drag(c, fyne.NewPos(10, 10), 0, -100)
	require.Equal(t, float32(0), pane.Scroll().Offset.Y)
}

// dragRecorder — объект, который сам умеет и тап, и перетаскивание:
// изображает выделяемый текст/ползунок внутри прокрутки.
type dragRecorder struct {
	widget.BaseWidget

	taps     int
	drags    int
	dragDX   float32
	dragDY   float32
	dragEnds int
}

func newDragRecorder() *dragRecorder {
	r := &dragRecorder{}
	r.ExtendBaseWidget(r)
	return r
}

// CreateRenderer реализует fyne.Widget.
func (r *dragRecorder) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(widget.NewLabel("inner"))
}

// Tapped реализует fyne.Tappable.
func (r *dragRecorder) Tapped(*fyne.PointEvent) { r.taps++ }

// Dragged реализует fyne.Draggable.
func (r *dragRecorder) Dragged(ev *fyne.DragEvent) {
	r.drags++
	r.dragDX += ev.Dragged.DX
	r.dragDY += ev.Dragged.DY
}

// DragEnd реализует fyne.Draggable.
func (r *dragRecorder) DragEnd() { r.dragEnds++ }

// Test_Pane_InnerDraggableWins - элемент управления внутри (ползунок, поле
// ввода, выделяемый текст) получает перетаскивание раньше Pane: прокрутка
// при этом НЕ двигается. Это правило Fyne «самый глубокий Draggable»,
// на нём держится совместимость с обычными настройками.
func Test_Pane_InnerDraggableWins(t *testing.T) {
	rec := newDragRecorder()
	content := container.NewVBox(rec, tallContent(30))
	pane := NewVScroll(content)
	c := paneCanvas(t, pane, fyne.NewSize(200, 200))

	test.Drag(c, fyne.NewPos(20, 20), 0, -50)
	require.Equal(t, 1, rec.drags, "перетаскивание получил внутренний объект")
	require.Equal(t, float32(-50), rec.dragDY)
	require.Equal(t, float32(0), pane.Scroll().Offset.Y, "Pane не мешает")

	// Тап по-прежнему доходит до элемента.
	test.TapCanvas(c, fyne.NewPos(20, 20))
	require.Equal(t, 1, rec.taps)
}

// Test_ScrollOf - приложение находит контейнер прокрутки и в обычном
// Scroll, и в Pane, и через слой.
func Test_ScrollOf(t *testing.T) {
	scroll := container.NewVScroll(widget.NewLabel("x"))
	pane := New(scroll)
	layer := NewLayer(scroll)

	require.Equal(t, scroll, ScrollOf(scroll))
	require.Equal(t, scroll, ScrollOf(pane))
	require.Equal(t, scroll, ScrollOf(layer))
	require.Nil(t, ScrollOf(widget.NewLabel("no scroll")))
}

// Test_ClampOffset - пределы прокрутки: отрицательные и NaN значения не
// проходят.
func Test_ClampOffset(t *testing.T) {
	require.Equal(t, float32(0), clampOffset(-5, 100))
	require.Equal(t, float32(0), clampOffset(5, -1))
	require.Equal(t, float32(50), clampOffset(50, 100))
	require.Equal(t, float32(100), clampOffset(150, 100))
	require.Equal(t, float32(0), clampOffset(float32(math.NaN()), 100))
}

// EOF: "pane_test.go"
