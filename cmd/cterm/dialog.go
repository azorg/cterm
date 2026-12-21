// File: "dialog.go"

//go:build gui

/*
Общий конструктор модальных диалогов cterm (баг 0139).

Зачем: каждый диалог (шрифт, цвет, путь к теме, файл, подтверждения)
раньше строился сам через `widget.NewModalPopUp` и сам выбирал размер:
где-то он был зашит (560x420 у шрифта), где-то Fyne сжимал окно до MinSize
содержимого (232 px у цвета). На планшете (узкая логическая канва при
большом масштабе UI, снизу — экранная клавиатура) это давало обрезанные
списки, нерабочие ползунки и уезжающие за экран кнопки.

Правила (обязательны для ВСЕХ диалогов):
  - размер ограничен канвой: не шире канвы минус поля и не выше
    ДОСТУПНОЙ высоты (канва минус экранная клавиатура, если она показана);
  - тело — в прокрутке (длинные списки/формы листаются пальцем);
  - строка кнопок НЕ прокручивается и всегда видна (внизу);
  - диалог центрируется по доступной области, а не по всей канве: на
    планшете не заезжает под клавиатуру;
  - размеры элементов берутся из темы, поэтому «крупные строки» мобильного
    режима (U-58) действуют и в диалогах;
  - клавиатура (SPEC U13): Esc = «Отмена», Enter = «ОК» (основное
    действие) — из любого элемента диалога; обработчик клавиш приходит
    через Key (dialog_keys.go) и страховочный canvas.OnTypedKey на случай
    снятого фокуса.

Тесты: dialog_test.go (размеры на канве планшета/узкой канве, видимость
кнопок, прокрутка, учёт клавиатуры), dialog_keys_test.go (Esc/Enter во
всех диалогах) и структурная проверка «все модальные окна создаются
только здесь».
*/
package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// dialogMargin - минимальное поле от края канвы (логические единицы).
const dialogMargin = 12

// dialogMinWidth/dialogMinHeight - разумные минимумы, чтобы диалог не
// превращался в полоску на очень маленькой канве.
const (
	dialogMinWidth  float32 = 240
	dialogMinHeight float32 = 160
)

// dialogOpts описывает диалог.
type dialogOpts struct {
	// Title - заголовок сверху (пусто - без заголовка).
	Title string
	// Buttons - кнопки нижней строки (обычно «Отмена», «ОК»).
	Buttons []fyne.CanvasObject
	// Width/Height - желаемые размеры (0 - по содержимому).
	Width, Height float32
	// MinBody - минимальная высота прокручиваемой области.
	MinBody float32
	// NoScroll - тело без прокрутки (совсем короткие диалоги).
	NoScroll bool
	// Grow - растянуть диалог на большую часть доступной площади (крупные
	// редакторы: шрифт, выбор файла). В мобильном режиме включён ВСЕГДА
	// (как диалоги Android: почти весь экран), на десктопе — по запросу.
	Grow bool
	// Compact - оставить диалог компактным даже в мобильном режиме
	// (подтверждения, переименование): короткий вопрос не должен
	// разворачиваться на весь экран.
	Compact bool
	// Keys - обработчик Esc/Enter диалога (SPEC U13). Его же получают
	// ключевые элементы диалога (кнопки/поля/списки); nil допустим только
	// для служебных тестовых диалогов без действий.
	Keys *dialogKeys
}

// appDialog - результат showAppDialog: окно, прокручиваемое тело и строка
// кнопок (нужны вызывающему для фокуса/обновления).
type appDialog struct {
	pop     *widget.PopUp
	body    fyne.CanvasObject
	scroll  *container.Scroll
	buttons *fyne.Container
	size    fyne.Size
}

// Hide закрывает диалог.
func (d *appDialog) Hide() {
	if d != nil && d.pop != nil {
		d.pop.Hide()
	}
}

// dialogAvailable возвращает доступную для диалога площадь: канва минус
// поля и минус экранная клавиатура (если она занимает низ окна).
func dialogAvailable(canvas fyne.Size, oskH float32) fyne.Size {
	w := canvas.Width - 2*dialogMargin
	h := canvas.Height - 2*dialogMargin - oskH
	if w < dialogMinWidth {
		w = canvas.Width - 4
	}
	if h < dialogMinHeight {
		h = canvas.Height - 4
	}
	return fyne.NewSize(w, h)
}

// dialogSize вычисляет размер диалога: желаемый (want) ограничивается
// содержимым и доступной площадью. Возвращает и высоту прокручиваемой
// области (остаток после заголовка и кнопок).
func dialogSize(avail, content fyne.Size, o dialogOpts,
	headH, buttonsH float32) (fyne.Size, float32) {

	// В мобильном режиме диалоги занимают почти весь экран (как в
	// Android): мелкие окна на планшете и не читаются, и не попадают
	// пальцем (баг 0141/0142). Подтверждения остаются компактными.
	grow := o.Grow || (touchMenu.Load() && !o.Compact)
	w := o.Width
	if grow {
		// Крупный редактор: используем площадь экрана (баг 0141: диалог
		// шрифта занимал малую часть планшета).
		if wf := avail.Width * 0.95; wf > w {
			w = wf
		}
	}
	if w <= 0 {
		w = content.Width
	}
	if w < content.Width {
		w = content.Width
	}
	if w > avail.Width {
		w = avail.Width
	}
	if w < dialogMinWidth && avail.Width >= dialogMinWidth {
		w = dialogMinWidth
	}
	h := o.Height
	if grow {
		if hf := avail.Height * 0.85; hf > h {
			h = hf
		}
	}
	if h <= 0 {
		h = content.Height + headH + buttonsH
	}
	if o.MinBody > 0 && h < o.MinBody+headH+buttonsH {
		h = o.MinBody + headH + buttonsH
	}
	if h > avail.Height {
		h = avail.Height
	}
	if h < dialogMinHeight && avail.Height >= dialogMinHeight {
		h = dialogMinHeight
	}
	bodyH := h - headH - buttonsH
	if bodyH < 0 {
		bodyH = 0
	}
	return fyne.NewSize(w, h), bodyH
}

// dialogButtons раскладывает кнопки в строки не шире maxW, прижимая
// каждую строку вправо. Одна строка из пяти кнопок на планшете не влезала
// в диалог и обрезалась (баг 0005): «Отмена» и «Вставить» уходили за края.
func dialogButtons(maxW float32, buttons []fyne.CanvasObject) (*fyne.Container, float32) {
	pad := theme.Padding()
	row := func(list []fyne.CanvasObject) fyne.CanvasObject {
		return container.NewHBox(append([]fyne.CanvasObject{
			layout.NewSpacer()}, list...)...)
	}
	var rows []fyne.CanvasObject
	var cur []fyne.CanvasObject
	var w float32
	for _, b := range buttons {
		bw := b.MinSize().Width
		if len(cur) > 0 && w+pad+bw > maxW {
			rows = append(rows, row(cur))
			cur, w = nil, 0
		}
		if len(cur) > 0 {
			w += pad
		}
		w += bw
		cur = append(cur, b)
	}
	if len(cur) > 0 {
		rows = append(rows, row(cur))
	}
	c := container.NewVBox(rows...)
	return c, c.MinSize().Height
}

// showAppDialog показывает модальный диалог по общим правилам (см.
// комментарий к файлу). parent используется только для канвы.
func showAppDialog(win fyne.Window, o dialogOpts,
	body fyne.CanvasObject) *appDialog {

	if win == nil || win.Canvas() == nil || body == nil {
		return nil
	}
	canvasSize := win.Canvas().Size()
	avail := dialogAvailable(canvasSize, oskExtraHeight)

	// Нижняя строка: кнопки прижаты вправо и переносятся по строкам, если
	// не влезают в желаемую ширину диалога (иначе на планшете обрезались).
	btnW := avail.Width
	if o.Width > 0 && o.Width < btnW {
		btnW = o.Width
	}
	btns, buttonsH := dialogButtons(btnW, o.Buttons)
	bottom := container.NewVBox(widget.NewSeparator(), btns)

	// Заголовок (если есть) - тоже вне прокрутки.
	var head fyne.CanvasObject
	var headH float32
	if o.Title != "" {
		lbl := widget.NewLabel(o.Title)
		lbl.TextStyle = fyne.TextStyle{Bold: true}
		head = lbl
		headH = lbl.MinSize().Height
	}

	size, bodyH := dialogSize(avail, body.MinSize(), o, headH, buttonsH)

	var content fyne.CanvasObject = body
	d := &appDialog{size: size, buttons: btns}
	if !o.NoScroll {
		d.scroll = container.NewVScroll(body)
		d.scroll.SetMinSize(fyne.NewSize(0, bodyH))
		content = d.scroll
	}
	d.body = body

	root := container.NewBorder(head, bottom, nil, nil, content)
	d.pop = widget.NewModalPopUp(container.NewPadded(root), win.Canvas())
	d.pop.Resize(size)
	d.pop.Show()
	// Страховка, когда фокус снят (например, после нажатия кнопки Fyne
	// вызывает Focus(nil)): canvas.OnTypedKey доставляет Esc/Enter
	// диалогу, а не окну под ним. При скрытии диалога прежний обработчик
	// возвращается.
	if o.Keys != nil {
		canvas := win.Canvas()
		prev := canvas.OnTypedKey()
		pop := d.pop
		canvas.SetOnTypedKey(func(ev *fyne.KeyEvent) {
			if pop.Visible() {
				o.Keys.handle(ev)
				return
			}
			canvas.SetOnTypedKey(prev)
			if prev != nil {
				prev(ev)
			}
		})
	}

	// Центрирование по ДОСТУПНОЙ области: на планшете диалог не заезжает
	// под экранную клавиатуру (она занимает низ окна).
	y := (canvasSize.Height - oskExtraHeight - size.Height) / 2
	if y < dialogMargin {
		y = dialogMargin
	}
	x := (canvasSize.Width - size.Width) / 2
	if x < dialogMargin {
		x = dialogMargin
	}
	d.pop.Move(fyne.NewPos(x, y))
	return d
}

// EOF: "dialog.go"
