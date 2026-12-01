// File: "overlayicon.go"

package fyneterm

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"

	"github.com/azorg/cterm/pkg/vt"
)

/*
Общая геометрия и оформление «накладок-иконок» поверх рабочей области
терминала: ручки плиток (иконка 2x2, режим плиток) и плавающей кнопки
«⋯» (режим вкладок с одной вкладкой, панель скрыта).

Требование пользователя 2026.11.28: эти кнопки должны выглядеть и вести
себя ОДИНАКОВО при наведении - один размер, одна прозрачность иконки и
одна подсветка (заливка HoverFill + рамка tab-active-fg). Поэтому оба
виджета используют один отрисовщик (overlayIconRenderer) и одни
функции раскладки/оформления, а не копии кода.
*/

// overlayMinSize - минимальный размер накладки: иконка темы + отступы.
func overlayMinSize(parent fyne.Widget) fyne.Size {
	icon := theme.SizeForWidget(theme.SizeNameInlineIcon, parent)
	pad := theme.SizeForWidget(theme.SizeNameInnerPadding, parent)
	if icon <= 0 || pad <= 0 {
		return fyne.NewSquareSize(GripSize)
	}
	return fyne.NewSquareSize(icon + 2*pad)
}

// overlayLayout растягивает фон на всю накладку и центрирует иконку.
func overlayLayout(bg *canvas.Rectangle, icon *canvas.Image,
	size fyne.Size, parent fyne.Widget) {
	if bg == nil || icon == nil {
		return
	}
	bg.Resize(size)
	pad := theme.SizeForWidget(theme.SizeNameInnerPadding, parent)
	icon.Move(fyne.NewPos(pad, pad))
	icon.Resize(fyne.NewSize(size.Width-2*pad, size.Height-2*pad))
}

// overlayApply применяет состояние наведения: в покое фон прозрачен и
// иконка полупрозрачна (не заслоняет вывод), при наведении - непрозрачная
// заливка HoverFill с рамкой цвета подписи и полностью непрозрачная
// иконка (в Fyne Translucency 0 - непрозрачно, 1 - прозрачно).
func overlayApply(bg *canvas.Rectangle, icon *canvas.Image,
	th vt.Theme, hover bool) {
	if bg == nil || icon == nil {
		return
	}
	if hover {
		bg.FillColor = th.HoverFill()
		bg.StrokeColor = tabFrameColor(th)
		bg.StrokeWidth = TabFrameStroke
		icon.Translucency = gripHoverTranslucency
	} else {
		bg.FillColor = color.Transparent
		bg.StrokeWidth = 0
		icon.Translucency = GripTranslucency
	}
	bg.Refresh()
	icon.Refresh()
}

// overlayIconRenderer - общий отрисовщик накладки-иконки (фон + иконка).
// Родитель обязан реализовать applyHover().
type overlayIconRenderer struct {
	parent fyne.Widget
	bg     *canvas.Rectangle
	icon   *canvas.Image
}

// MinSize - размер иконки с отступами темы.
func (r *overlayIconRenderer) MinSize() fyne.Size {
	return overlayMinSize(r.parent)
}

// Layout растягивает фон и центрирует иконку.
func (r *overlayIconRenderer) Layout(size fyne.Size) {
	overlayLayout(r.bg, r.icon, size, r.parent)
}

// Refresh применяет состояние наведения родителя.
func (r *overlayIconRenderer) Refresh() {
	if a, ok := r.parent.(interface{ applyHover() }); ok {
		a.applyHover()
	}
}

// Objects - фон и иконка.
func (r *overlayIconRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.icon}
}

// Destroy освобождает ресурсы (нечего освобождать).
func (r *overlayIconRenderer) Destroy() {}

// EOF: "overlayicon.go"
