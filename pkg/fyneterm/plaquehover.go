// File: "plaquehover.go"

package fyneterm

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

// plaqueHover - прозрачный слой наведения ПОВЕРХ содержимого плашки.
//
// Зачем: плашка вкладки - это фон + кнопка заголовка + кнопка «×». Между
// подписью и крестиком остаётся промежуток (отступ контейнера), а по
// краям - внутренние отступы плашки; наведение в этих точках раньше не
// срабатывало, и казалось, что «кнопки не подсвечиваются» (замечание
// пользователя 2026.11.28, баг 0236). Слой закрывает ВСЮ плашку, поэтому
// подсветка включается в любой её точке.
//
// Клики слой НЕ перехватывает: он не реализует fyne.Tappable и
// desktop.Mouseable, поэтому нажатие по-прежнему доходит до кнопки
// (Fyne ищет нажимаемый объект отдельно от наводимого). Перетаскивание
// вкладки тоже работает: слой не реализует fyne.Draggable.
type plaqueHover struct {
	widget.BaseWidget

	onIn  func()
	onOut func()
}

// newPlaqueHover создаёт слой наведения с callback'ами входа и выхода.
func newPlaqueHover(onIn, onOut func()) *plaqueHover {
	h := &plaqueHover{onIn: onIn, onOut: onOut}
	h.ExtendBaseWidget(h)
	return h
}

// CreateRenderer создаёт отрисовщик слоя (прозрачный прямоугольник).
func (h *plaqueHover) CreateRenderer() fyne.WidgetRenderer {
	return &plaqueHoverRenderer{rect: canvas.NewRectangle(color.Transparent)}
}

// plaqueHoverRenderer растягивает прозрачный прямоугольник на всю плашку.
type plaqueHoverRenderer struct {
	rect *canvas.Rectangle
}

// MinSize - ноль: размер задаёт Stack (по плашке).
func (r *plaqueHoverRenderer) MinSize() fyne.Size { return fyne.Size{} }

// Layout растягивает прямоугольник на размер слоя.
func (r *plaqueHoverRenderer) Layout(size fyne.Size) { r.rect.Resize(size) }

// Refresh ничего не перерисовывает: слой прозрачен.
func (r *plaqueHoverRenderer) Refresh() {}

// Objects - прозрачный прямоугольник.
func (r *plaqueHoverRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.rect}
}

// Destroy освобождает ресурсы (нечего освобождать).
func (r *plaqueHoverRenderer) Destroy() {}

// MouseIn включает подсветку плашки.
func (h *plaqueHover) MouseIn(*desktop.MouseEvent) {
	if h != nil && h.onIn != nil {
		h.onIn()
	}
}

// MouseOut снимает подсветку плашки.
func (h *plaqueHover) MouseOut() {
	if h != nil && h.onOut != nil {
		h.onOut()
	}
}

// MouseMoved требуется интерфейсом desktop.Hoverable.
func (h *plaqueHover) MouseMoved(*desktop.MouseEvent) {}

// EOF: "plaquehover.go"
