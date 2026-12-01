// File: "floatbutton.go"

package fyneterm

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/azorg/cterm/pkg/vt"
)

// floatMenuButton - плавающая кнопка «⋯» поверх рабочей области
// терминала, когда панель вкладок скрыта (одна вкладка): открывает меню
// вкладок и не занимает место терминала (SPEC U3).
//
// Полный паритет с ручкой плиток (tileGrip): та же геометрия
// (overlayicon.go), та же полупрозрачность иконки в покое (0.55) и та же
// подсветка при наведении (HoverFill + рамка tab-active-fg, иконка
// непрозрачна). Требование пользователя 2026.11.28: режимы «вкладки» и
// «плитки» должны выглядеть при наведении ОДИНАКОВО.
//
// Раньше это была штатная widget.Button (LowImportance) с подсветкой
// Fyne: другая заливка, другая прозрачность иконки и другая реакция на
// наведение - отсюда видимая разница с «четырьмя плитками».
type floatMenuButton struct {
	widget.BaseWidget

	tabs *Tabs

	// bg - подсветка при наведении; в покое прозрачна.
	bg *canvas.Rectangle
	// icon - иконка «⋯»; Translucency меняется при наведении.
	icon *canvas.Image
	// hover - курсор над кнопкой.
	hover bool
}

// newFloatMenuButton создаёт плавающую кнопку меню вкладок.
func newFloatMenuButton(tabs *Tabs) *floatMenuButton {
	b := &floatMenuButton{tabs: tabs}
	b.ExtendBaseWidget(b)
	return b
}

// CreateRenderer создаёт отрисовщик кнопки (фон + иконка) - тот же, что у
// ручки плиток (overlayicon.go).
func (b *floatMenuButton) CreateRenderer() fyne.WidgetRenderer {
	b.bg = canvas.NewRectangle(color.Transparent)
	b.icon = canvas.NewImageFromResource(theme.MoreHorizontalIcon())
	b.icon.FillMode = canvas.ImageFillContain
	b.icon.Translucency = GripTranslucency
	return &overlayIconRenderer{parent: b, bg: b.bg, icon: b.icon}
}

// MinSize возвращает минимальный размер кнопки (иконка + отступы темы).
func (b *floatMenuButton) MinSize() fyne.Size { return overlayMinSize(b) }

// overlaySide возвращает сторону кнопки для раскладки корня: РОВНО по
// формуле ручки плиток (Tabs.floatSide). Считается в момент Layout, а не
// кэшируется: после смены кегля/масштаба размер не должен отставать
// (иначе «⋯» и ручка плиток отличаются на пару пикселей).
func (b *floatMenuButton) overlaySide() fyne.Size {
	if b == nil || b.tabs == nil {
		return overlayMinSize(b)
	}
	return b.tabs.floatSide()
}

// applyHover применяет состояние наведения (общее оформление накладок).
func (b *floatMenuButton) applyHover() {
	overlayApply(b.bg, b.icon, b.theme(), b.hover)
}

// theme возвращает тему ТЕРМИНАЛА активной вкладки - тот же источник, что
// у ручки плиток (смена темы на ходу видна сразу).
func (b *floatMenuButton) theme() vt.Theme {
	if b != nil && b.tabs != nil {
		if w := b.tabs.Active(); w != nil {
			th := w.Config().Theme
			if th.TabHover.A == 0 {
				_ = th.Build()
			}
			if th.TabHover.A != 0 {
				return th
			}
		}
	}
	th, _ := vt.BuiltinTheme("dark")
	_ = th.Build()
	return th
}

// MouseIn включает подсветку кнопки.
func (b *floatMenuButton) MouseIn(*desktop.MouseEvent) {
	b.hover = true
	b.applyHover()
}

// MouseMoved требуется интерфейсом desktop.Hoverable.
func (b *floatMenuButton) MouseMoved(*desktop.MouseEvent) {}

// MouseOut снимает подсветку.
func (b *floatMenuButton) MouseOut() {
	b.hover = false
	b.applyHover()
}

// Tapped открывает меню вкладок у кнопки (SPEC U3).
func (b *floatMenuButton) Tapped(*fyne.PointEvent) {
	if b != nil && b.tabs != nil {
		b.tabs.openBarMenu(b)
	}
}

// Cursor - курсор-указатель (как у ручки плиток и кнопок панели).
func (b *floatMenuButton) Cursor() desktop.Cursor {
	return desktop.PointerCursor
}

// EOF: "floatbutton.go"
