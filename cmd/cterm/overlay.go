// File: "overlay.go"

//go:build gui

/*
Встроенные окна (overlay) главного окна — SPEC-MOBILE P3.

В мобильном режиме настройки и справка НЕ открываются отдельными окнами
ОС: они рисуются поверх терминала в том же окне. Overlay состоит из
заголовка («Назад» + название) и содержимого; базовый слой (терминал с
клавиатурой или без) остаётся под ним и не теряет состояние/seансы.

В обычном режиме overlay не используется — поведение прежнее (отдельные
окна), поэтому код ничего не меняет на десктопе.
*/
package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// overlayHost — слой поверх базового содержимого главного окна.
type overlayHost struct {
	win  fyne.Window
	base fyne.CanvasObject

	panel *fyne.Container
	// float - плавающий слой ПОВЕРХ базового (панель выделения пальцем).
	// Это НЕ overlay Fyne: оверлей перехватывает ВСЕ события (драйвер
	// ищет объекты только в нём), и ручки выделения нельзя было тянуть,
	// пока показана панель (баг 2026.11.25). Слой лежит в обычном дереве
	// содержимого, поэтому вне его прямоугольника события доходят до
	// терминала.
	float *fyne.Container
	title *widget.Label
	body  *fyne.Container
	root  *fyne.Container
	inner *fyne.Container // Stack(base, panel) - без нижнего слоя
	// bottom - нижний слой ПОД панелью overlay (экранная клавиатура):
	// панель встроенного окна занимает только площадь над ним, поэтому
	// клавиатура остаётся видимой и рабочей (баг 0097).
	bottom  fyne.CanvasObject
	visible bool
	// onBottomOverflow вызывается, если нижний слой (OSK) выше окна:
	// приложение должно уменьшить клавиатуру, иначе нижние ряды уйдут
	// за край (баг 2026.11.25).
	onBottomOverflow func(maxH float32)

	// focus — невидимый перехватчик фокуса: Esc приходит ему, даже если
	// до открытия фокус был у терминала (иначе Esc уходил в PTY, а
	// overlay не закрывался — замечание 2026.11.21).
	focus *overlayFocus
	// prevFocus — что было в фокусе до открытия overlay.
	prevFocus fyne.Focusable
	// onHide — вызывается при закрытии overlay (Esc/«Назад»/X): окно
	// настроек/справки освобождает ресурсы и возвращает фокус.
	onHide func()
	// keys — необязательный обработчик клавиш содержимого (справка:
	// стрелки/PgUp/PgDn листают текст). true — клавиша обработана.
	keys func(*fyne.KeyEvent) bool
	// actionKey — действия приложения по одиночным клавишам (F1, F11):
	// Fyne не считает их сочетаниями (нет модификатора), поэтому при
	// фокусе внутри overlay они иначе теряются (баг 0089).
	actionKey func(*fyne.KeyEvent) bool
	// prevKeys — обработчик клавиш канвы до открытия overlay (Esc/Enter
	// главного окна), возвращается при закрытии.
	prevKeys func(*fyne.KeyEvent)
}

// newOverlayHost создаёт слой поверх base.
func newOverlayHost(win fyne.Window, base fyne.CanvasObject) *overlayHost {
	o := &overlayHost{win: win, base: base}
	o.title = widget.NewLabel("")
	back := widget.NewButtonWithIcon(lang.L("Back"), theme.NavigateBackIcon(),
		func() { o.Hide() })
	back.Importance = widget.LowImportance
	closeBtn := widget.NewButtonWithIcon("", theme.CancelIcon(),
		func() { o.Hide() })
	closeBtn.Importance = widget.LowImportance
	header := container.NewBorder(nil, nil, back, closeBtn, o.title)
	// Непрозрачный фон: overlay полностью закрывает терминал/клавиатуру,
	// иначе текст руководства смешивался с содержимым под ним.
	bg := canvas.NewRectangle(theme.Color(theme.ColorNameBackground))
	o.body = container.NewMax()
	content := container.NewBorder(header, nil, nil, nil, o.body)
	o.focus = &overlayFocus{}
	o.focus.onKey = func(ev *fyne.KeyEvent) {
		if ev == nil {
			return
		}
		// Сначала содержимое (справка: стрелки/PgUp/PgDn - баг 0091):
		// canvas.OnTypedKey при установленном фокусе Fyne не вызывает,
		// поэтому без этого клавиши терялись во встроенном окне.
		if o.keys != nil && o.keys(ev) {
			return
		}
		// F1/F11 и прочие действия приложения - до Esc: иначе при фокусе
		// внутри встроенного окна они не доходили (баг 0089).
		if o.actionKey != nil && o.actionKey(ev) {
			return
		}
		if ev.Name == fyne.KeyEscape {
			o.Hide()
		}
	}
	o.panel = container.NewStack(bg, o.focus, content)
	o.panel.Hide()
	o.float = container.NewWithoutLayout()
	o.float.Hide()
	// Порядок: базовый слой, панель overlay (настройки/справка), ПЛАВАЮЩИЙ
	// слой. Плавающая панель выделения должна быть ВЫШЕ панели overlay,
	// иначе в справке/настройках её закрывает непрозрачный фон overlay.
	o.inner = container.NewStack(o.base, o.panel, o.float)
	o.root = container.New(&overlayLayout{host: o}, o.inner)
	return o
}

// Root возвращает объект для win.SetContent.
func (o *overlayHost) Root() fyne.CanvasObject { return o.root }

// SetBase заменяет базовый слой (терминал ± клавиатура), не трогая overlay.
func (o *overlayHost) SetBase(base fyne.CanvasObject) {
	if o == nil || base == nil {
		return
	}
	o.base = base
	o.inner.Objects[0] = base
	o.inner.Refresh()
}

// ShowFloating показывает плавающий объект (панель выделения пальцем) в
// точке pos канвы. Объект НЕ перехватывает события вне своих границ:
// ручки выделения остаются доступными, пока панель открыта.
func (o *overlayHost) ShowFloating(obj fyne.CanvasObject, pos fyne.Position) {
	if o == nil || obj == nil || o.float == nil {
		return
	}
	obj.Resize(obj.MinSize())
	obj.Move(pos)
	o.float.Objects = []fyne.CanvasObject{obj}
	o.float.Resize(o.inner.Size())
	o.float.Show()
	o.float.Refresh()
}

// HideFloating убирает плавающий объект (панель выделения).
func (o *overlayHost) HideFloating() {
	if o == nil || o.float == nil {
		return
	}
	o.float.Objects = nil
	o.float.Hide()
}

// FloatingVisible сообщает, показан ли плавающий объект (для тестов).
func (o *overlayHost) FloatingVisible() bool {
	return o != nil && o.float != nil && o.float.Visible() &&
		len(o.float.Objects) > 0
}

// SetBottom задаёт нижний слой (экранную клавиатуру): панель overlay
// сжимается до площади НАД ним (баг 0097). nil - убрать.
func (o *overlayHost) SetBottom(bottom fyne.CanvasObject) {
	if o == nil {
		return
	}
	if o.bottom != nil {
		o.root.Remove(o.bottom)
	}
	o.bottom = bottom
	if bottom != nil {
		o.root.Add(bottom)
	}
	o.root.Refresh()
}

// overlayLayout раскладывает панель overlay над нижним слоем (экранной
// клавиатурой): панель занимает всю ширину и высоту МИНУС клавиатура, а
// клавиатура прижата к низу (баг 0097).
type overlayLayout struct{ host *overlayHost }

// MinSize — размер по базовому слою; нижний слой учитывается отдельно.
func (l *overlayLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	if l == nil || l.host == nil {
		return fyne.Size{}
	}
	return l.host.inner.MinSize()
}

// Layout ставит inner над нижним слоем.
//
// Высота нижнего слоя считается в ДВА прохода: сначала панель получает
// итоговую ШИРИНУ, затем у неё заново спрашивается MinSize. Причина:
// MinSize экранной клавиатуры зависит от её ширины (высота клавиши =
// ширина/число_клавиш*key-scale), а до первого Resize ширина ещё не
// известна. Однопроходный расчёт брал MinSize по вырожденной ширине,
// получал доли пикселя и оставлял клавиатуру невидимой до пересоздания
// (баг 0079: сохранённый key-scale в osk.json - «клавиатура
// пропала, настройки не найти»).
func (l *overlayLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	if l == nil || l.host == nil {
		return
	}
	h := l.host
	var bottomH float32
	if h.bottom != nil && h.bottom.Visible() {
		bottomH = h.bottom.MinSize().Height
		if bottomH > size.Height {
			if h.onBottomOverflow != nil {
				h.onBottomOverflow(size.Height)
			}
			bottomH = size.Height
		}
		// Первый проход: сообщить нижнему слою ШИРИНУ окна.
		h.bottom.Resize(fyne.NewSize(size.Width, bottomH))
		// Второй проход: MinSize при известной ширине.
		if want := h.bottom.MinSize().Height; want != bottomH {
			bottomH = want
			if bottomH > size.Height {
				bottomH = size.Height
			}
		}
		h.bottom.Move(fyne.NewPos(0, size.Height-bottomH))
		h.bottom.Resize(fyne.NewSize(size.Width, bottomH))
	}
	h.inner.Move(fyne.NewPos(0, 0))
	h.inner.Resize(fyne.NewSize(size.Width, size.Height-bottomH))
}

// Relayout пересчитывает раскладку корня при изменении размера нижнего
// слоя (например, клавиатура свернулась в один ряд).
func (o *overlayHost) Relayout() {
	if o == nil || o.root == nil {
		return
	}
	// Resize тем же размером Fyne считает no-op и НЕ вызывает Layout:
	// после изменения MinSize клавиатуры нижний слой оставался в старой
	// полосе (пустая полоса снизу) или вылезал за окно. Поэтому явно
	// прогоняем раскладку, не меняя размер корня.
	if o.root.Layout != nil {
		o.root.Layout.Layout(o.root.Objects, o.root.Size())
	}
	o.root.Refresh()
}

// SetBody заменяет тело overlay, не трогая заголовок и видимость: так
// пересобирается содержимое справки после смены масштаба/темы (SPEC W2c).
func (o *overlayHost) SetBody(body fyne.CanvasObject) {
	if o == nil || body == nil {
		return
	}
	o.body.Objects = []fyne.CanvasObject{body}
	o.body.Refresh()
}

// Show показывает overlay с заголовком title и содержимым body.
func (o *overlayHost) Show(title string, body fyne.CanvasObject, onHide func()) {
	if o == nil {
		return
	}
	o.title.SetText(title)
	o.body.Objects = []fyne.CanvasObject{body}
	o.body.Refresh()
	o.panel.Show()
	o.visible = true
	o.onHide = onHide
	if o.win != nil && o.win.Canvas() != nil {
		o.prevFocus = o.win.Canvas().Focused()
		o.win.Canvas().Focus(o.focus)
		o.prevKeys = o.win.Canvas().OnTypedKey()
		o.win.Canvas().SetOnTypedKey(func(ev *fyne.KeyEvent) {
			if o.keys != nil && o.keys(ev) {
				return
			}
			if ev.Name == fyne.KeyEscape {
				o.Hide()
				return
			}
			if o.prevKeys != nil {
				o.prevKeys(ev)
			}
		})
	}
	o.root.Refresh()
}

// Hide закрывает overlay и возвращает фокус/обработчики.
func (o *overlayHost) Hide() {
	if o == nil || !o.visible {
		return
	}
	o.visible = false
	o.keys = nil
	o.panel.Hide()
	if o.win != nil && o.win.Canvas() != nil {
		o.win.Canvas().SetOnTypedKey(o.prevKeys)
		if o.prevFocus != nil {
			o.win.Canvas().Focus(o.prevFocus)
		}
		o.prevFocus = nil
	}
	if o.onHide != nil {
		fn := o.onHide
		o.onHide = nil
		fn()
	}
	o.root.Refresh()
}

// overlayFocus — невидимый виджет, забирающий фокус на время overlay:
// Esc закрывает встроенное окно независимо от прежнего фокуса.
type overlayFocus struct {
	widget.BaseWidget
	onKey func(*fyne.KeyEvent)
}

// TypedKey обрабатывает Esc.
func (o *overlayFocus) TypedKey(ev *fyne.KeyEvent) {
	if o.onKey != nil {
		o.onKey(ev)
	}
}

// TypedRune — символы overlay не вводит.
func (o *overlayFocus) TypedRune(rune) {}

// FocusGained/FocusLost — фокус нужен только для клавиш.
func (o *overlayFocus) FocusGained() {}
func (o *overlayFocus) FocusLost()   {}

// CreateRenderer — пустой рендерер: перехватчик невидим.
func (o *overlayFocus) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewWithoutLayout())
}

// Visible сообщает, открыт ли overlay.
func (o *overlayHost) Visible() bool { return o != nil && o.visible }

// HandleKey отдаёт клавишу текущему встроенному окну так же, как это делает
// физическая клавиатура (перехватчик фокуса overlay): сначала содержимому
// (справка: стрелки/PgUp/PgDn), затем действиям приложения, затем Esc.
// Нужен экранной клавиатуре: раньше её Esc уходил в терминал ПОД overlay, и
// справка/настройки не закрывались, а фокус после тапа возвращался
// терминалу — после этого и физический Esc не срабатывал (баг 0124).
func (o *overlayHost) HandleKey(ev *fyne.KeyEvent) bool {
	if o == nil || !o.visible || ev == nil {
		return false
	}
	o.focus.TypedKey(ev)
	return true
}

// Focus возвращает фокус перехватчику overlay (например, после тапа по
// экранной клавиатуре, чтобы физический Esc продолжал закрывать окно).
func (o *overlayHost) Focus() {
	if o == nil || !o.visible || o.win == nil || o.win.Canvas() == nil {
		return
	}
	o.win.Canvas().Focus(o.focus)
}

// EOF: "overlay.go"
