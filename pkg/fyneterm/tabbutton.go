// File: "tabbutton.go"

package fyneterm

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/azorg/cterm/pkg/vt"
)

// tabButton - заголовок вкладки на панели (SPEC U3 п.2, п.4, п.6).
//
// Вкладка собирается как ОДНА плашка (см. Tabs.updateBar):
// фон-прямоугольник + прозрачная кнопка заголовка + прозрачная кнопка
// закрытия «×». Обе кнопки - штатные widget.Button с подсветкой при
// наведении; общий фон задаёт принадлежность (крестик на плашке своей
// вкладки), а цвета фона берутся из темы ТЕРМИНАЛА (vt.Theme.TabActive/
// TabHover), поэтому на любой палитре (в т.ч. GOST) вкладка не сливается
// с фоном.
type tabButton struct {
	*widget.Button

	tabs *Tabs
	item *tab
}

// newTabButton создаёт кнопку-заголовок вкладки.
func newTabButton(tabs *Tabs, item *tab, label string) *tabButton {
	// Кнопка собирается СТРУКТУРОЙ с ExtendBaseWidget(tabButton), а не
	// widget.NewButton: конструктор Fyne уже вызвал ExtendBaseWidget на
	// самом Button, и тогда рендерер кнопки берёт тему у Button, а не у
	// обёртки — ThemeOverride панели (компактный режим, баг 0121) до
	// подписи не доходил (как и в keyedEntry, см. cmd/cterm/settings_keys.go).
	btn := &tabButton{
		Button: &widget.Button{
			Text: label,
			OnTapped: func() {
				if tabs != nil && item != nil {
					tabs.selectItem(item)
				}
			},
		},
		tabs: tabs,
		item: item,
	}
	// Фон рисует общая плашка вкладки (Stack) - кнопка прозрачна, чтобы
	// заголовок и крестик лежали на ОДНОМ фоне.
	btn.Importance = widget.LowImportance
	btn.ExtendBaseWidget(btn)
	return btn
}

// tabButtonTheme возвращает тему терминала вкладки для цветов плашки.
func tabButtonTheme(item *tab) vt.Theme {
	// Тема контейнера (ставится Tabs.SetTheme при смене темы) важнее
	// конфигурации виджета: иначе после «Применить» в настройках плашки
	// оставались прежними до перезапуска (баг 2026.11.20).
	if item != nil && item.tabs != nil {
		item.tabs.mu.Lock()
		th, set := item.tabs.theme, item.tabs.themeSet
		item.tabs.mu.Unlock()
		if set && th.TabActive.A != 0 {
			return th
		}
	}
	if item != nil && item.widget != nil {
		th := item.widget.Config().Theme
		if th.TabActive.A == 0 {
			_ = th.Build()
		}
		if th.TabActive.A != 0 {
			return th
		}
	}
	th, _ := vt.BuiltinTheme("dark")
	_ = th.Build()
	return th
}

// MouseDown обрабатывает среднюю и правую кнопки мыши.
//
// Средняя закрывает вкладку (SPEC U3 п.4), правая открывает меню заголовка
// (SPEC U1 п.5); левая - выбор вкладки (штатный Tapped).
func (b *tabButton) MouseDown(ev *desktop.MouseEvent) {
	switch ev.Button {
	case desktop.MouseButtonTertiary:
		b.tabs.closeItem(b.item)
	case desktop.MouseButtonSecondary:
		b.tabs.tabMenu(b.item, ev)
	}
}

// tabCloseButton - крестик закрытия вкладки. Отдельный тип (а не голый
// widget.Button) нужен ради наведения: у «×» СВОЙ фон, и при наведении
// подсвечивается именно кнопка, а не вся плашка вкладки (требование
// пользователя 2026.11.28; раньше «×» был отдельной кнопкой Fyne и вёл
// себя так же).
type tabCloseButton struct {
	*widget.Button

	tabs *Tabs
	item *tab
	// bg - собственный фон кнопки «×» (внутри плашки вкладки): при
	// наведении заливается HoverFill, в покое прозрачен.
	bg *canvas.Rectangle
}

// tabCloseIconCache - кэш PNG-иконки «×» по цвету: тема меняется редко,
// а иконка пересобирается при каждой перестройке панели вкладок.
var tabCloseIconCache sync.Map // color.NRGBA -> fyne.Resource

// tabCloseIcon рисует «×» цветом темы терминала (vt.Theme.TabClose).
//
// Раньше крестик брал theme.CancelIcon() и красился темой ПРИЛОЖЕНИЯ, из-за
// чего ключ темы терминала tab-close фактически не использовался
// (фантомная опция, U-105). Своя ресурсная иконка с зашитым цветом
// оставляет вид крестика под контролем темы терминала: при смене темы
// панель пересобирается (Tabs.SetTheme) и иконка создаётся заново.
func tabCloseIcon(c color.Color) fyne.Resource {
	n := color.NRGBAModel.Convert(c).(color.NRGBA)
	if n.A == 0 {
		n.A = 0xff
	}
	if v, ok := tabCloseIconCache.Load(n); ok {
		return v.(fyne.Resource)
	}
	const size = 32
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	// Две диагонали с простым сглаживанием: те же пропорции, что у
	// theme.CancelIcon, но цвет - из темы терминала.
	seg := func(x0, y0, x1, y1 float64) {
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				d := distToSegment(float64(x)+0.5, float64(y)+0.5,
					x0, y0, x1, y1)
				if d > 1.9 {
					continue
				}
				a := uint8(255)
				if d > 0.9 {
					a = uint8(255 * (1.9 - d) / 1.0)
				}
				if a > n.A {
					a = n.A
				}
				img.SetRGBA(x, y, color.RGBA{
					R: n.R, G: n.G, B: n.B, A: a})
			}
		}
	}
	seg(8, 8, 24, 24)
	seg(24, 8, 8, 24)
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	name := fmt.Sprintf("tab-close-%02x%02x%02x.png", n.R, n.G, n.B)
	res := fyne.NewStaticResource(name, buf.Bytes())
	actual, _ := tabCloseIconCache.LoadOrStore(n, res)
	return actual.(fyne.Resource)
}

// distToSegment - расстояние от точки до отрезка (для рисования «×»).
func distToSegment(px, py, x0, y0, x1, y1 float64) float64 {
	dx, dy := x1-x0, y1-y0
	l2 := dx*dx + dy*dy
	if l2 == 0 {
		return math.Hypot(px-x0, py-y0)
	}
	t := ((px-x0)*dx + (py-y0)*dy) / l2
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	return math.Hypot(px-(x0+t*dx), py-(y0+t*dy))
}

// tabCloseColor возвращает цвет крестика: vt.Theme.TabClose темы панели
// (та же, что у плашек: Tabs.SetTheme важнее конфигурации виджета), иначе -
// обычный цвет текста темы приложения.
func tabCloseColor(item *tab) color.Color {
	th := tabButtonTheme(item)
	if th.TabClose.A != 0 {
		return th.TabClose
	}
	return currentTheme().Color(theme.ColorNameForeground,
		theme.VariantDark)
}

// newTabCloseButton создаёт крестик закрытия вкладки.
func newTabCloseButton(tabs *Tabs, item *tab) *tabCloseButton {
	btn := &tabCloseButton{
		Button: &widget.Button{
			Icon: tabCloseIcon(tabCloseColor(item)),
			OnTapped: func() {
				if tabs != nil && item != nil {
					tabs.closeItem(item)
				}
			},
		},
		tabs: tabs,
		item: item,
	}
	// Крестик прозрачен: фон (с рамкой) рисует общая плашка вкладки - так
	// заголовок и «×» визуально одна кнопка (SPEC U3 п.2).
	btn.Importance = widget.LowImportance
	btn.ExtendBaseWidget(btn)
	return btn
}

// MouseIn включает наведение на плашку своей вкладки.
//
// Штатная подсветка widget.Button не вызывается намеренно: она рисовала
// бы ВТОРУЮ рамку внутри плашки вокруг заголовка (и вокруг крестика).
// Обратная связь остаётся одна - подсветка всей плашки.
func (b *tabButton) MouseIn(*desktop.MouseEvent) {
	if b.tabs != nil {
		b.tabs.setHover(b.item, true)
	}
}

// MouseOut снимает наведение с плашки вкладки.
func (b *tabButton) MouseOut() {
	if b.tabs != nil {
		b.tabs.setHover(b.item, false)
	}
}

// MouseIn включает ЛОКАЛЬНУЮ подсветку крестика.
//
// Плашку вкладки при этом не трогаем: пользователь ждёт, что при
// наведении на «×» выделяется именно кнопка (2026.11.28). Наведение на
// заголовок по-прежнему подсвечивает всю плашку.
func (b *tabCloseButton) MouseIn(*desktop.MouseEvent) { b.setHover(true) }

// MouseOut снимает локальную подсветку крестика.
func (b *tabCloseButton) MouseOut() { b.setHover(false) }

// setHover включает/выключает собственный фон кнопки «×»: заливка
// HoverFill (контраст к фону гарантирован, баг 0236) и тонкая рамка,
// чтобы кнопка читалась внутри плашки вкладки.
func (b *tabCloseButton) setHover(on bool) {
	if b == nil || b.bg == nil {
		return
	}
	th := tabButtonTheme(b.item)
	if on {
		b.bg.FillColor = th.HoverFill()
		b.bg.StrokeColor = tabFrameColor(th)
		b.bg.StrokeWidth = TabFrameStroke
	} else {
		b.bg.FillColor = color.Transparent
		b.bg.StrokeWidth = 0
	}
	b.bg.Refresh()
}

// plaqueButton - кнопка панели вкладок на ОБЩЕЙ плашке с рамкой
// (кнопки «+» и «⋯»).
type plaqueButton struct {
	*widget.Button

	// th - тема ТЕРМИНАЛА для цветов плашки; обновляется вместе с темой
	// панели (Tabs.updateBarNow), иначе после смены темы рамка и
	// подсветка оставались прежними.
	th vt.Theme

	// bg - фон-плашка; создаётся в newBarPlaque.
	bg *canvas.Rectangle
}

// newPlaqueButton создаёт кнопку-иконку панели на плашке.
//
// Наведение подсвечивает ВСЮ плашку, а не только иконку (как у вкладок):
// штатная подсветка widget.Button не вызывается намеренно, чтобы внутри
// рамки не появлялась вторая.
func newPlaqueButton(th vt.Theme, icon fyne.Resource, tapped func(),
) *plaqueButton {
	btn := &plaqueButton{
		Button: &widget.Button{Icon: icon, OnTapped: tapped},
		th:     th,
	}
	btn.Importance = widget.LowImportance
	btn.ExtendBaseWidget(btn)
	return btn
}

// newBarPlaque собирает кнопку панели на плашке с рамкой (вид как у
// вкладок) и оборачивает её в тему панели.
func newBarPlaque(btn *plaqueButton, style tabBarStyle) fyne.CanvasObject {
	bg := newPlaqueBg(btn.th)
	btn.bg = bg
	// Наведение на ВСЮ плашку (включая отступы/рамку): слой поверх
	// кнопки, клики он не перехватывает (plaquehover.go).
	hover := newPlaqueHover(
		func() { btn.setHover(true) },
		func() { btn.setHover(false) })
	return container.NewThemeOverride(
		container.NewStack(bg, btn, hover), newTabBarTheme(style))
}

// setTheme применяет тему терминала к плашке кнопки.
func (b *plaqueButton) setTheme(th vt.Theme) {
	if b == nil {
		return
	}
	b.th = th
	if b.bg == nil {
		return
	}
	b.bg.StrokeColor = tabFrameColor(th)
	b.bg.FillColor = color.Transparent
	b.bg.Refresh()
}

// MouseIn подсвечивает плашку кнопки.
func (b *plaqueButton) MouseIn(*desktop.MouseEvent) { b.setHover(true) }

// MouseOut снимает подсветку плашки кнопки.
func (b *plaqueButton) MouseOut() { b.setHover(false) }

// setHover включает/выключает подсветку плашки кнопки.
//
// Подсветка двойная: непрозрачная заливка TabHover и усиленная рамка
// (TabFrameHoverStroke) - как у вкладок, чтобы на любой палитре
// наведение было видно (баг 0236, третья итерация).
func (b *plaqueButton) setHover(on bool) {
	if b == nil || b.bg == nil {
		return
	}
	if on {
		// HoverFill, а не «сырой» TabHover: заливка обязана отличаться
		// от фона (баг 0236, четвёртая итерация - тема товарища автора
		// задавала tab-hover почти равным фону).
		b.bg.FillColor = b.th.HoverFill()
		b.bg.StrokeWidth = TabFrameHoverStroke
	} else {
		b.bg.FillColor = color.Transparent
		b.bg.StrokeWidth = TabFrameStroke
	}
	b.bg.StrokeColor = tabFrameColor(b.th)
	b.bg.Refresh()
}

// MouseUp требуется интерфейсом desktop.Mouseable.
func (b *tabButton) MouseUp(*desktop.MouseEvent) {}

// Dragged переставляет вкладку при перетаскивании (SPEC U3 п.6).
func (b *tabButton) Dragged(ev *fyne.DragEvent) {
	b.tabs.dragBy(b.item, ev.Dragged.DX)
}

// DragEnd завершает перетаскивание.
func (b *tabButton) DragEnd() { b.tabs.endDrag(b.item) }

// EOF: "tabbutton.go"
