// File: "colors.go"

//go:build gui

/*
Выбор цвета и импорт/экспорт темы (SPEC U2 п.5).

Fyne не предоставляет системного диалога выбора цвета, а подключать пакет
fyne.io/fyne/v2/dialog нельзя: он тянет зависимость fancyfs (диалоги
файлов), которая терминалу не нужна. Поэтому здесь свои модальные окна:

  - showColorPicker - hex-поле + ползунки R/G/B + образец; оба способа
    ввода синхронизированы, значение проверяется cterm.ParseColor;
  - showThemePath - путь к файлу темы для импорта/экспорта (запись и
    чтение - cterm.SaveThemeFile/LoadThemeFile, атомарно и с проверкой).

Состояние выбора (colorPicker) отделено от виджетов и проверяется
юнит-тестами (colors_test.go): это дешевле и надёжнее, чем искать поля
внутри модального окна.
*/
package main

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"

	"github.com/azorg/cterm"
	"github.com/azorg/cterm/pkg/vt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/widget"
)

// colorPicker - состояние диалога выбора цвета.
//
// Поле entry и ползунки r/g/b - два представления одного значения:
// изменение любого обновляет другое (флаг syncing защищает от рекурсии).
type colorPicker struct {
	entry   *keyedEntry
	r, g, b *keyedSlider
	preview *canvas.Rectangle

	current color.RGBA
	alpha   uint8
	syncing bool
}

// newColorPicker создаёт состояние выбора с начальным цветом.
func newColorPicker(initial color.RGBA) *colorPicker {
	p := &colorPicker{current: initial, alpha: initial.A}
	if p.alpha == 0 {
		p.alpha = 0xff
		p.current.A = p.alpha
	}
	p.entry = newKeyedEntry(nil, false)
	p.entry.SetText(cterm.FormatColor(p.current))
	p.r = newKeyedSlider(nil, 0, 255)
	p.g = newKeyedSlider(nil, 0, 255)
	p.b = newKeyedSlider(nil, 0, 255)
	p.r.SetValue(float64(p.current.R))
	p.g.SetValue(float64(p.current.G))
	p.b.SetValue(float64(p.current.B))
	p.preview = canvas.NewRectangle(p.current)
	p.preview.SetMinSize(fyne.NewSize(120, 48))

	p.entry.OnChanged = func(v string) { p.SetHex(v) }
	fromSliders := func(float64) {
		p.SetRGB(int(p.r.Value), int(p.g.Value), int(p.b.Value))
	}
	p.r.OnChanged = fromSliders
	p.g.OnChanged = fromSliders
	p.b.OnChanged = fromSliders
	return p
}

// setKeyHook ставит обработчик Esc/Enter диалога на все поля цвета.
func (p *colorPicker) setKeyHook(hook keyHook) {
	if p == nil {
		return
	}
	if p.entry != nil {
		p.entry.hook = hook
	}
	for _, sl := range []*keyedSlider{p.r, p.g, p.b} {
		if sl != nil {
			sl.hook = hook
		}
	}
}

// Color возвращает выбранный цвет.
func (p *colorPicker) Color() color.RGBA { return p.current }

// SetHex применяет цвет из hex-строки (как ввод в поле).
//
// Неполный или неверный ввод игнорируется: пользователь ещё печатает.
func (p *colorPicker) SetHex(v string) {
	if p.syncing {
		return
	}
	c, err := cterm.ParseColor(v)
	if err != nil {
		return
	}
	// #rrggbbaa задаёт прозрачность явно; в коротких формах её нет -
	// сохраняем прежнюю (выбор цвета не должен менять альфу).
	if hexAlpha(v) {
		p.alpha = c.A
	} else {
		c.A = p.alpha
	}
	p.apply(c, false)
}

// SetRGB применяет цвет из ползунков (0..255).
func (p *colorPicker) SetRGB(r, g, b int) {
	if p.syncing {
		return
	}
	c := color.RGBA{R: clampByte(r), G: clampByte(g), B: clampByte(b),
		A: p.alpha}
	p.apply(c, true)
}

// apply записывает цвет и синхронизирует второе представление.
func (p *colorPicker) apply(c color.RGBA, fromSliders bool) {
	p.current = c
	p.preview.FillColor = c
	p.preview.Refresh()
	p.syncing = true
	if fromSliders {
		p.entry.SetText(cterm.FormatColor(c))
	} else {
		p.r.SetValue(float64(c.R))
		p.g.SetValue(float64(c.G))
		p.b.SetValue(float64(c.B))
	}
	p.syncing = false
}

// hexAlpha сообщает, задана ли прозрачность в hex-строке (#rrggbbaa).
func hexAlpha(v string) bool {
	v = strings.TrimPrefix(strings.TrimSpace(v), "#")
	return len(v) == 8
}

// clampByte приводит число к диапазону байта.
func clampByte(v int) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}

// showColorPicker показывает диалог выбора цвета (SPEC U2 п.5).
//
// apply вызывается по «OK» с выбранным цветом.
func showColorPicker(win fyne.Window, title string, initial color.RGBA,
	apply func(color.RGBA)) *widget.PopUp {

	if win == nil {
		return nil
	}
	p := newColorPicker(initial)

	channel := func(label string, sl *keyedSlider,
		val func() int) fyne.CanvasObject {
		num := widget.NewLabel(strconv.Itoa(val()))
		num.Alignment = fyne.TextAlignTrailing
		sl.OnChanged = func(v float64) {
			num.SetText(strconv.Itoa(int(v)))
			p.SetRGB(int(p.r.Value), int(p.g.Value), int(p.b.Value))
		}
		return container.NewBorder(nil, nil, widget.NewLabel(label),
			num, sl)
	}

	var pop *widget.PopUp
	hide := func() {
		if pop != nil {
			pop.Hide()
		}
	}
	okAction := func() {
		hide()
		if apply != nil {
			apply(p.Color())
		}
	}
	// Esc = «Отмена», Enter = OK (применить цвет) — SPEC U13.
	keys := newDialogKeys(hide, okAction)
	p.setKeyHook(keys.handle)
	okBtn := newKeyedButton(lang.L("OK"), keys.handle, okAction)
	cancelBtn := newKeyedButton(lang.L("Cancel"), keys.handle, hide)
	cancelBtn.Importance = widget.LowImportance

	body := container.NewBorder(nil, nil, p.preview, nil,
		container.NewVBox(
			widget.NewForm(widget.NewFormItem(lang.L("Hex"), p.entry)),
			channel("R", p.r, func() int { return int(p.r.Value) }),
			channel("G", p.g, func() int { return int(p.g.Value) }),
			channel("B", p.b, func() int { return int(p.b.Value) }),
		))
	// Ползунки R/G/B должны быть ДОСТАТОЧНО широкими: иначе на планшете
	// (узкая логическая канва при большом масштабе) их «обрезало» —
	// попасть в оттенок пальцем было нельзя (баг 0135). Размер даёт общий
	// конструктор диалогов (dialog.go, баг 0139): от канвы, с прокруткой и
	// неизменной строкой кнопок.
	dlg := showAppDialog(win, dialogOpts{
		Title:   title,
		Buttons: []fyne.CanvasObject{cancelBtn, okBtn},
		Width:   420,
		MinBody: 160,
		Keys:    keys,
	}, body)
	if dlg == nil {
		return nil
	}
	pop = dlg.pop
	win.Canvas().Focus(p.entry)
	return pop
}

// colorPickerSize возвращает ЖЕЛАЕМЫЙ размер диалога выбора цвета до
// применения общих правил (dialog.go): доля канвы, 320..560 по ширине.
// Оставлено для тестов диалога: итоговый размер считает dialogSize.
func colorPickerSize(canvasSize, contentMin fyne.Size) fyne.Size {
	w := canvasSize.Width * 0.9
	if w > 560 {
		w = 560
	}
	if w < 320 {
		w = canvasSize.Width - 16
	}
	if w < 120 {
		w = 120
	}
	if canvasSize.Width > 0 && w > canvasSize.Width-8 {
		w = canvasSize.Width - 8
	}
	if w < 100 {
		w = 100
	}
	h := contentMin.Height
	if canvasSize.Height > 0 && h > canvasSize.Height-24 {
		h = canvasSize.Height - 24
	}
	if h < 120 {
		h = 120
	}
	return fyne.NewSize(w, h)
}

// showThemePath показывает диалог пути к файлу темы (импорт/экспорт).
//
// apply вызывается по «OK» с путём; содержимое файла проверяет вызывающий
// (для импорта) или cterm.SaveThemeFile (для экспорта).
func showThemePath(win fyne.Window, title, initialPath string,
	apply func(path string)) *widget.PopUp {

	if win == nil {
		return nil
	}
	entry := newKeyedEntry(nil, false)
	entry.SetText(initialPath)
	entry.SetPlaceHolder("~/.config/cterm/themes/my-theme.yaml")

	var pop *widget.PopUp
	hide := func() {
		if pop != nil {
			pop.Hide()
		}
	}
	okAction := func() {
		path := strings.TrimSpace(entry.Text)
		if path == "" {
			return
		}
		hide()
		if apply != nil {
			apply(path)
		}
	}
	// Esc = «Отмена», Enter = OK (применить путь) — SPEC U13.
	keys := newDialogKeys(hide, okAction)
	entry.hook = keys.handle
	okBtn := newKeyedButton(lang.L("OK"), keys.handle, okAction)
	cancelBtn := newKeyedButton(lang.L("Cancel"), keys.handle, hide)
	cancelBtn.Importance = widget.LowImportance
	entry.OnSubmitted = func(string) { okAction() }

	body := container.NewVBox(entry)
	// Общий конструктор диалогов (dialog.go, баг 0139).
	dlg := showAppDialog(win, dialogOpts{
		Title:   title,
		Buttons: []fyne.CanvasObject{cancelBtn, okBtn},
		Width:   520,
		Keys:    keys,
	}, body)
	if dlg == nil {
		return nil
	}
	pop = dlg.pop
	win.Canvas().Focus(entry)
	return pop
}

// themeExportPath предлагает путь для экспорта темы по её имени.
func themeExportPath(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "theme"
	}
	return fmt.Sprintf("~/.config/cterm/themes/%s.yaml", name)
}

// sameTheme сравнивает темы по всем цветовым слотам.
func sameTheme(a, b vt.Theme) bool {
	for _, slot := range cterm.ThemeSlots() {
		if slot.Get(&a) != slot.Get(&b) {
			return false
		}
	}
	return true
}

// EOF: "colors.go"
