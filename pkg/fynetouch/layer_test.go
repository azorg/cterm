// File: "layer_test.go"

package fynetouch

import (
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_Layer_StealsDrag - слой ЗАБИРАЕТ перетаскивание у содержимого:
// протяжка по выделяемому тексту (или другому Draggable) листает, а не
// выделяет. Внутренний объект при этом не получает ни одного Dragged.
func Test_Layer_StealsDrag(t *testing.T) {
	in := newDragRecorder()
	scroll := container.NewVScroll(container.NewVBox(in, tallContent(30)))
	layer := NewLayer(scroll)
	// Слой лежит ПОВЕРХ блока (последний в Stack - верхний).
	block := container.NewStack(container.NewVBox(in), layer)
	content := container.NewVBox(block, tallContent(20))
	scroll.Content = content
	scroll.Refresh()

	pane := New(scroll)
	c := paneCanvas(t, pane, fyne.NewSize(200, 200))

	test.Drag(c, fyne.NewPos(20, 20), 0, -50)
	require.Equal(t, 0, in.drags, "слой забрал жест у содержимого")
	require.Equal(t, 0, in.dragEnds)
	require.True(t, scroll.Offset.Y > 0, "жест пролистал содержимое: %v",
		scroll.Offset.Y)
}

// Test_Layer_KeepsTaps - тап и двойной тап доходят до содержимого под
// слоем: слой не реализует Tappable, поэтому выделение слова/строки в
// справке продолжает работать.
func Test_Layer_KeepsTaps(t *testing.T) {
	in := newDragRecorder()
	layer := NewLayer(container.NewVScroll(tallContent(10)))
	block := container.NewStack(container.NewVBox(in), layer)
	pane := NewVScroll(container.NewVBox(block, tallContent(10)))
	c := paneCanvas(t, pane, fyne.NewSize(200, 200))

	test.TapCanvas(c, fyne.NewPos(20, 20))
	require.Equal(t, 1, in.taps, "тап дошёл до объекта под слоем")
	require.Equal(t, 0, in.drags)
}

// Test_Layer_RealSelectableLabel - реальный выделяемый Label под слоем:
// протяжка драйвера листает содержимое, а текст НЕ выделяется (выделение
// на планшете остаётся за двойным/тройным тапом, как в Termux).
//
// Проверяем именно через драйвер: у widget.Label выделение живёт в
// отдельном объекте-рендерере (focusSelectable), который сам является
// fyne.Draggable, поэтому без слоя жест уходил бы ему.
func Test_Layer_RealSelectableLabel(t *testing.T) {
	lbl := widget.NewLabel("selectable text")
	lbl.Selectable = true
	scroll := container.NewVScroll(container.NewVBox())
	layer := NewLayer(scroll)
	block := container.NewStack(lbl, layer)
	scroll.Content = container.NewVBox(block, tallContent(20))
	pane := New(scroll)
	c := paneCanvas(t, pane, fyne.NewSize(300, 200))
	require.NotNil(t, c)

	test.Drag(c, fyne.NewPos(30, 20), 0, -30)
	require.Equal(t, "", lbl.SelectedText(), "протяжка не выделяет текст")
	require.True(t, scroll.Offset.Y > 0, "протяжка листает содержимое")
}

// Test_Layer_WithoutLayerLabelSelects - контроль: БЕЗ слоя протяжка по
// выделяемому тексту выделяет его (поведение Fyne, от которого мы
// уходим на планшете).
func Test_Layer_WithoutLayerLabelSelects(t *testing.T) {
	lbl := widget.NewLabel("selectable text")
	lbl.Selectable = true
	scroll := container.NewVScroll(container.NewVBox(lbl))
	pane := NewVScroll(container.NewVBox(container.NewStack(lbl), tallContent(20)))
	c := paneCanvas(t, pane, fyne.NewSize(300, 200))

	test.Drag(c, fyne.NewPos(30, 20), 40, 0)
	require.NotEqual(t, "", lbl.SelectedText(), "без слоя текст выделяется")
	require.Equal(t, float32(0), scroll.Offset.Y)
}

// Test_Layer_LongPress - SPEC-TOUCH T4.1 для текста справки: длинное
// нажатие по слою вызывает обработчик (приложение включает режим
// выделения), а движение сверх порога и отпускание его отменяют.
func Test_Layer_LongPress(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	scroll := container.NewVScroll(tallContent(10))
	layer := NewLayer(scroll)
	// got пополняется в горутине таймера (через fyne.Do), а читается
	// тестовой горутиной - нужен замок, иначе `go test -race` ругается
	// на сам тест.
	var mu sync.Mutex
	var got []fyne.Position
	taken := func() int {
		mu.Lock()
		defer mu.Unlock()
		return len(got)
	}
	layer.SetLongPress(func(p fyne.Position) {
		mu.Lock()
		got = append(got, p)
		mu.Unlock()
	})

	// Удержание: таймер срабатывает (в тесте ждём штатные 500 мс).
	layer.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(30, 40)}})
	time.Sleep(LongPressDelay + 100*time.Millisecond)
	require.Equal(t, 1, taken(), "удержание сработало")
	mu.Lock()
	require.Equal(t, float32(30), got[0].X)
	mu.Unlock()

	// Быстрое отпускание удержание отменяет.
	layer.MouseUp(&desktop.MouseEvent{})
	layer.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(10, 10)}})
	layer.MouseUp(&desktop.MouseEvent{})
	time.Sleep(LongPressDelay + 100*time.Millisecond)
	require.Equal(t, 1, taken(), "отпускание отменило удержание")

	// Движение сверх порога (протяжка-прокрутка) тоже отменяет.
	layer.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(10, 10)}})
	layer.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{
		Position: fyne.NewPos(10, 40)}, Dragged: fyne.NewDelta(0, 30)})
	layer.DragEnd()
	time.Sleep(LongPressDelay + 100*time.Millisecond)
	require.Equal(t, 1, taken(), "протяжка отменила удержание")
}

// Test_Layer_LongPressSynthetic - срабатывание без ожидания таймера:
// fireLongPress вызывается напрямую (как в тестах терминала).
func Test_Layer_LongPressSynthetic(t *testing.T) {
	layer := NewLayer(container.NewVScroll(tallContent(5)))
	var pos fyne.Position
	layer.SetLongPress(func(p fyne.Position) { pos = p })
	layer.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(5, 6)}})
	layer.cancelLongPress()
	layer.fireLongPress(fyne.NewPos(5, 6))
	require.Equal(t, float32(5), pos.X)
	require.Equal(t, float32(6), pos.Y)
}

// EOF: "layer_test.go"
