// File: "tabbar_theme.go"

package fyneterm

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
)

/*
Тема панели вкладок (SPEC U3): тонкая и полупрозрачная полоса
горизонтальной прокрутки.

Стандартная полоса прокрутки Fyne занимает 8 px по высоте панели вкладок и
рисуется поверх кнопок: заголовок вкладки и крестик закрытия оказывались
частично закрыты, а сама полоса выглядела тяжёлой (замечание пользователя
2026.11.20). Здесь она вдвое тоньше и полупрозрачная, фон полосы не
рисуется.

Остальные размеры/цвета/шрифты/иконки берутся из темы приложения, поэтому
переключение темы терминала по-прежнему меняет вид панели.
*/

// Параметры полосы прокрутки и оформления панели вкладок (SPEC U3 п.2).
const (
	// TabBarScrollbarSize - тонкая полоса (мало вкладок, панель не
	// прокручивается): не закрывает низ кнопок вкладок (замечание
	// пользователя 2026.11.20).
	TabBarScrollbarSize = 4
	// TabBarScrollbarWide - толстая полоса, когда вкладок много и панель
	// прокручивается: за неё можно взяться мышью/пальцем (замечание
	// пользователя 2026.11.22, баг 0121). В компактном режиме полоса НЕ
	// утолщается: иначе её высота съедала экономию от компактной панели.
	TabBarScrollbarWide = 8
	// TabBarScrollbarAlpha - непрозрачность тонкой полосы (0..255).
	TabBarScrollbarAlpha = 0x88
	// TabBarScrollbarAlphaWide - непрозрачность толстой полосы.
	TabBarScrollbarAlphaWide = 0xC0
	// TabBarScrollbarAfter - число вкладок, после которого полоса
	// считается «широкой» (панель с большой вероятностью прокручивается).
	TabBarScrollbarAfter = 6
	// CompactPadScale - внутренние отступы вкладок в компактном режиме
	// (доля от темы: 0.34 от 2 px у cterm - доли пикселя, панель ниже без
	// ущерба для читаемости подписи).
	//
	// Кегль подписи компактный режим НЕ уменьшает: подпись вкладки должна
	// быть примерно равна шрифту терминала (требование пользователя
	// 2026.11.22, баг 0122) - иначе заголовки вкладок читаются хуже
	// текста в терминале. Панель становится ниже за счёт отступов,
	// иконок и высоты кнопок.
	CompactPadScale = 0.34
	// CompactIconScale - размер иконок (крестик, «+», «⋯») в компактном.
	CompactIconScale = 0.6
)

// tabBarStyle - параметры оформления панели вкладок. Нулевое значение -
// обычный режим с тонкой полосой (как было до бага 0121).
type tabBarStyle struct {
	// Scrollbar - толщина полосы прокрутки (0 - TabBarScrollbarSize).
	Scrollbar float32
	// ScrollbarAlpha - непрозрачность полосы (0 - TabBarScrollbarAlpha).
	ScrollbarAlpha uint8
	// LabelSize - кегль подписи вкладки в единицах Fyne (px), уже с
	// учётом масштаба UI. 0 - взять из темы приложения (так панель
	// выглядит в тестах и в приложениях, которые кегль не задают).
	LabelSize float32
	// PadScale/IconScale - множители размеров темы (0 - 1).
	PadScale, IconScale float32
}

// scaleOr возвращает множитель или 1, если он не задан.
func scaleOr(v float32) float32 {
	if v <= 0 {
		return 1
	}
	return v
}

// scrollbarSize возвращает толщину полосы прокрутки стиля.
func (st tabBarStyle) scrollbarSize() float32 {
	if st.Scrollbar > 0 {
		return st.Scrollbar
	}
	return TabBarScrollbarSize
}

// alpha возвращает непрозрачность полосы стиля.
func (st tabBarStyle) alpha() uint8 {
	if st.ScrollbarAlpha != 0 {
		return st.ScrollbarAlpha
	}
	return TabBarScrollbarAlpha
}

// tabBarStyleFor выбирает стиль панели: компактный режим (меньше панель и
// отступы; кегль подписи и кнопки остаются) и толстую полосу прокрутки,
// когда вкладок много. Порог по числу вкладок (а не по фактическому
// переполнению) выбран осознанно: не мигает при изменении ширины окна
// (баг 0121, §6.1).
func tabBarStyleFor(compact bool, tabs int) tabBarStyle {
	st := tabBarStyle{}
	if compact {
		st.PadScale = CompactPadScale
		st.IconScale = CompactIconScale
	}
	if tabs > TabBarScrollbarAfter {
		st.Scrollbar = TabBarScrollbarWide
		st.ScrollbarAlpha = TabBarScrollbarAlphaWide
	}
	return st
}

// tabBarTheme - тема ТОЛЬКО панели вкладок (container.NewThemeOverride):
// прочие элементы панели оформляются обычной темой приложения. Стиль
// задаётся конструктором newTabBarTheme; нулевая тема - обычный режим.
type tabBarTheme struct{ style tabBarStyle }

// newTabBarTheme возвращает тему панели вкладок с заданным стилем.
func newTabBarTheme(st tabBarStyle) fyne.Theme { return tabBarTheme{style: st} }

// tabBarThemeValue - тема панели по умолчанию (обычный режим).
var tabBarThemeValue fyne.Theme = tabBarTheme{}

// Color возвращает цвет полосы прокрутки: полупрозрачный, без фона.
func (th tabBarTheme) Color(name fyne.ThemeColorName,
	v fyne.ThemeVariant) color.Color {

	base := currentTheme()
	switch name {
	case theme.ColorNameScrollBar:
		return withAlpha(base.Color(name, v), th.style.alpha())
	case theme.ColorNameScrollBarBackground:
		return color.Transparent
	}
	return base.Color(name, v)
}

// Font возвращает шрифт темы приложения.
func (th tabBarTheme) Font(style fyne.TextStyle) fyne.Resource {
	return currentTheme().Font(style)
}

// Icon возвращает иконку темы приложения.
func (th tabBarTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return currentTheme().Icon(name)
}

// Size возвращает размеры с учётом стиля панели: полоса прокрутки, кегль
// подписи, отступы и иконки (компактный режим — меньше отступы и иконки).
func (th tabBarTheme) Size(name fyne.ThemeSizeName) float32 {
	base := currentTheme()
	switch name {
	case theme.SizeNameScrollBar, theme.SizeNameScrollBarSmall:
		return th.style.scrollbarSize()
	case theme.SizeNameText:
		// Кегль подписи задаёт приложение (обычно - шрифт терминала в
		// пересчёте pt -> px): подпись вкладки должна быть примерно
		// равна тексту терминала (требование пользователя 2026.11.22,
		// баг 0122). Не задан - тема приложения.
		if th.style.LabelSize > 0 {
			return th.style.LabelSize
		}
		return base.Size(name)
	case theme.SizeNameInnerPadding, theme.SizeNamePadding:
		return base.Size(name) * scaleOr(th.style.PadScale)
	case theme.SizeNameInlineIcon:
		return base.Size(name) * scaleOr(th.style.IconScale)
	}
	return base.Size(name)
}

// currentTheme - действующая тема приложения (без приложения - тёмная, как
// в theme.Current: в тестах и пакетных проверках окна нет).
func currentTheme() fyne.Theme {
	if app := fyne.CurrentApp(); app != nil && app.Settings() != nil {
		if th := app.Settings().Theme(); th != nil {
			return th
		}
	}
	return theme.DarkTheme()
}

// withAlpha возвращает цвет c с непрозрачностью a.
func withAlpha(c color.Color, a uint8) color.Color {
	r, g, b, _ := c.RGBA()
	return color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8),
		A: a}
}

// tabBarScroll - горизонтальная прокрутка панели вкладок.
//
// Зачем отдельный тип: стандартный widget.Scroll держит минимальную высоту
// scrollContainerMinSize (32 px), поэтому панель не могла стать НИЖЕ 32 px
// даже при уменьшенных кнопках — компактный режим был не виден (баг 0121).
// Здесь минимум = высота ряда вкладок + толщина полосы прокрутки.
type tabBarScroll struct {
	*container.Scroll

	// pad - раскладка содержимого с резервом под полосу прокрутки
	// (меняется вместе со стилем панели).
	pad *tabBarPad
}

// tabBarPad - раскладка содержимого панели вкладок: ряд вкладок сверху и
// пустая полоса резерва под полосу прокрутки снизу.
//
// Зачем: Fyne рисует горизонтальную полосу прокрутки ПОВЕРХ содержимого
// (overlay). Без резерва полупрозрачная полоса накрывает нижнюю 1 px рамку
// плашек - линия обводки заголовков пропадает, а у кнопки «⋯» (она вне
// прокрутки) остаётся: панель выглядит несимметричной, и отсутствие линии
// особенно заметно рядом с кнопками панели (баг 0027).
//
// Резерв равен ТОЛЩИНЕ действующей полосы (4 px, у широкой - 8 px):
// меньшее значение снова накрывало бы рамку.
type tabBarPad struct {
	pad float32
}

// MinSize возвращает высоту ряда плюс резерв под полосу.
func (l *tabBarPad) MinSize(objs []fyne.CanvasObject) fyne.Size {
	var size fyne.Size
	for _, o := range objs {
		m := o.MinSize()
		if m.Width > size.Width {
			size.Width = m.Width
		}
		if m.Height > size.Height {
			size.Height = m.Height
		}
	}
	size.Height += l.pad
	return size
}

// Layout ставит ряд сверху, оставляя снизу полосу резерва.
func (l *tabBarPad) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	h := size.Height - l.pad
	if h < 0 {
		h = 0
	}
	for _, o := range objs {
		o.Move(fyne.NewPos(0, 0))
		o.Resize(fyne.NewSize(size.Width, h))
	}
}

// newTabBarScroll создаёт прокрутку панели вкладок.
func newTabBarScroll(content fyne.CanvasObject) *tabBarScroll {
	pad := &tabBarPad{pad: TabBarScrollbarSize}
	return &tabBarScroll{
		Scroll: container.NewHScroll(container.New(pad, content)),
		pad:    pad,
	}
}

// setPad задаёт толщину резерва под полосу прокрутки (стиль панели).
func (s *tabBarScroll) setPad(p float32) {
	if s == nil || s.pad == nil || s.pad.pad == p {
		return
	}
	s.pad.pad = p
	s.Refresh()
}

// MinSize возвращает высоту ряда + полосу прокрутки (без минимума Fyne).
//
// ШИРИНА не зависит от содержимого — как у widget.Scroll: горизонтальная
// прокрутка существует именно для того, чтобы панель НЕ распирала окно.
// Возврат ширины контента (c.Width) ломал инвариант «размер окна меняет
// только пользователь»: при нескольких вкладках с длинными заголовками
// минимальная ширина панели росла, Border тянул за собой окно, и оно
// расширялось вместо прокрутки заголовков (регресс, баг 0129).
func (s *tabBarScroll) MinSize() fyne.Size {
	if s == nil || s.Content == nil {
		return fyne.Size{}
	}
	c := s.Content.MinSize()
	// Высота содержимого уже включает резерв под полосу (tabBarPad):
	// полоса рисуется поверх содержимого, поэтому резерв должен быть
	// ровно её толщиной, иначе она накрывает нижнюю рамку плашек
	// (баг 0027). Минимальная толщина панели - ряд + полоса; в компактном
	// режиме полоса НЕ утолщается (баг 0121).
	w := s.Scroll.MinSize().Width
	if w <= 0 {
		w = 1
	}
	return fyne.NewSize(w, c.Height)
}

// SetBarTheme перекрашивает полосу прокрутки (тема панели).
func (s *tabBarScroll) SetBarTheme(th fyne.Theme) {
	if s == nil {
		return
	}
	container.NewThemeOverride(s.Scroll, th)
	s.Refresh()
}

// EOF: "tabbar_theme.go"
