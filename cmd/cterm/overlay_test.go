// File: "overlay_test.go"

//go:build gui

package main

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_OverlayHost_ShowHide - слой встроенных окон: показ/скрытие,
// подмена базового слоя и возврат обработчика клавиш (SPEC-MOBILE P3).
func Test_OverlayHost_ShowHide(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("overlay")
	t.Cleanup(win.Close)
	base := container.NewVBox(widget.NewLabel("terminal"))
	win.SetContent(base)

	o := newOverlayHost(win, base)
	win.SetContent(o.Root())
	win.Resize(fyne.NewSize(600, 400))
	require.False(t, o.Visible())

	body := widget.NewLabel("settings")
	o.Show("Preferences", body, nil)
	require.True(t, o.Visible())
	inner, ok := o.Root().(*fyne.Container).Objects[0].(*fyne.Container)
	require.True(t, ok, "корень overlay: вложенный слой")
	require.Len(t, inner.Objects, 3,
		"базовый слой + панель + плавающий слой")
	// Плавающий слой (панель выделения пальцем) — ПОВЕРХ панели overlay,
	// пуст и скрыт без выделения.
	fl, ok := inner.Objects[2].(*fyne.Container)
	require.True(t, ok, "плавающий слой")
	require.False(t, fl.Visible(), "плавающий слой скрыт без выделения")
	// Фокус перехвачен overlay: Esc закрывает его, а не уходит в PTY.
	require.True(t, win.Canvas().Focused() == o.focus,
		"фокус должен быть у перехватчика overlay")
	o.focus.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	require.False(t, o.Visible(), "Esc закрывает overlay")

	o.Hide()
	require.False(t, o.Visible())

	// Новый базовый слой (например, добавлена клавиатура) не мешает
	// overlay и не теряется.
	o.SetBase(container.NewVBox(widget.NewLabel("terminal + keyboard")))
	o.Show("User Manual", widget.NewLabel("manual"), nil)
	require.True(t, o.Visible())
	o.Hide()
}

// Test_ShowEmbedded_SettingsAndHelp - в мобильном режиме настройки и
// справка открываются ВНУТРИ главного окна (SPEC-MOBILE P3): overlay
// виден, отдельных окон не создаётся.
func Test_ShowEmbedded_SettingsAndHelp(t *testing.T) {
	st, w, _ := testSettingsApp(t)
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("mobile")
	t.Cleanup(func() {
		win.Close()
		openHelp = nil
		openSettings = nil
	})
	base := widget.NewLabel("terminal")
	host := newOverlayHost(win, base)
	win.SetContent(host.Root())
	win.Resize(fyne.NewSize(800, 600))

	showHelpEmbedded(st, host)
	require.True(t, host.Visible(), "справка должна открыться overlay")
	require.NotNil(t, openHelp)
	host.Hide()
	require.False(t, host.Visible())
	require.Nil(t, openHelp)

	showSettingsEmbedded(st, w, nil, host)
	require.True(t, host.Visible(), "настройки должны открыться overlay")
	require.NotNil(t, openSettings)
	host.Hide()
	require.Nil(t, openSettings)
}

// widthMinBottom - нижний слой, у которого MinSize зависит от ТЕКУЩЕЙ
// ширины (как экранная клавиатура при заданном key-scale: высота клавиши
// = ширина/число_клавиш*key-scale).
type widthMinBottom struct {
	widget.BaseWidget
	ratio float32
}

// MinSize - доля текущей ширины: пока ширина не задана, высота нулевая.
func (w *widthMinBottom) MinSize() fyne.Size {
	return fyne.NewSize(0, w.Size().Width*w.ratio)
}

// Test_OverlayLayout_WidthDependentBottom - регресс баг 0079 /
// E-0004: высота нижнего слоя (экранной клавиатуры) должна считаться с
// учётом ШИРИНЫ окна. Однопроходная раскладка спрашивала MinSize до того,
// как панель получила ширину, получала нулевую высоту и клавиатура не
// показывалась вовсе (а с ней нельзя было найти настройки).
func Test_OverlayLayout_WidthDependentBottom(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("overlay")
	t.Cleanup(win.Close)
	base := widget.NewLabel("terminal")
	host := newOverlayHost(win, base)
	win.SetContent(host.Root())

	bottom := &widthMinBottom{ratio: 0.6}
	host.SetBottom(bottom)
	win.Resize(fyne.NewSize(500, 400))
	// Раскладка слоя идёт по площади содержимого окна (без рамки).
	root := host.Root().Size()

	require.Equal(t, root.Width, bottom.Size().Width,
		"нижний слой занимает всю ширину окна")
	require.True(t, bottom.Size().Height > root.Height/2,
		"высота слоя посчитана по ширине (а не по нулевой): %v",
		bottom.Size())
	require.Equal(t, root.Height-bottom.Size().Height, bottom.Position().Y,
		"нижний слой прижат к низу окна")
	inner := host.Root().(*fyne.Container).Objects[0]
	require.Equal(t, root.Height-bottom.Size().Height, inner.Size().Height,
		"верхний слой занимает остаток высоты")

	// Повторная раскладка не «съезжает» (расчёт устойчив).
	host.Relayout()
	require.Equal(t, root.Width, bottom.Size().Width)
	require.True(t, bottom.Size().Height > root.Height/2)
}

// Test_OverlayHost_ActionKey - регресс баг 0089: при
// фокусе ВНУТРИ встроенного окна одиночная клавиша (F1/F11) сначала
// отдаётся действиям приложения, и только потом Esc закрывает overlay.
func Test_OverlayHost_ActionKey(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("overlay")
	t.Cleanup(win.Close)
	host := newOverlayHost(win, widget.NewLabel("terminal"))
	win.SetContent(host.Root())

	var got []fyne.KeyName
	host.actionKey = func(ev *fyne.KeyEvent) bool {
		got = append(got, ev.Name)
		return ev.Name == fyne.KeyF11
	}
	host.Show("Preferences", widget.NewLabel("body"), nil)

	// F11 — обработано действием приложения, overlay остаётся открытым.
	host.focus.TypedKey(&fyne.KeyEvent{Name: fyne.KeyF11})
	require.True(t, host.Visible(), "F11 не должен закрывать overlay")
	// F5 — не действие приложения и не Esc: остаётся необработанным.
	host.focus.TypedKey(&fyne.KeyEvent{Name: fyne.KeyF5})
	require.True(t, host.Visible())
	require.Equal(t, []fyne.KeyName{fyne.KeyF11, fyne.KeyF5}, got,
		"одиночные клавиши доходят до действий приложения")
	// Esc по-прежнему закрывает overlay.
	host.focus.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	require.False(t, host.Visible(), "Esc закрывает overlay")
}

// Test_OverlayHost_BottomAboveKeyboard - регресс баг 0097:
// панель встроенного окна занимает площадь НАД нижним слоем (экранной
// клавиатурой), а клавиатура остаётся видимой и во всю ширину.
func Test_OverlayHost_BottomAboveKeyboard(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("overlay")
	t.Cleanup(win.Close)
	host := newOverlayHost(win, widget.NewLabel("terminal"))
	win.SetContent(host.Root())
	win.Resize(fyne.NewSize(600, 500))

	keyboard := canvas.NewRectangle(color.Transparent)
	keyboard.SetMinSize(fyne.NewSize(0, 180))
	host.SetBottom(keyboard)
	host.Show("Preferences", widget.NewLabel("body"), nil)

	root := host.Root().Size()
	require.Equal(t, root.Width, keyboard.Size().Width,
		"клавиатура занимает всю ширину окна")
	require.Equal(t, float32(180), keyboard.Size().Height,
		"клавиатура получает свою высоту")
	require.Equal(t, root.Height-180, keyboard.Position().Y,
		"клавиатура прижата к низу окна")
	// Панель overlay (то, что видит пользователь) — строго выше клавиатуры.
	panel := host.panel.Size()
	require.Equal(t, root.Width, panel.Width, "панель на всю ширину")
	require.Equal(t, root.Height-180, panel.Height,
		"панель занимает площадь над клавиатурой")
}

// Test_OverlayHost_HandleKeyFocus - регресс баг 0124 (BUGS.txt: «Esc при
// открытой экранной клавиатуре не закрывает справку, после этого и
// физический Esc не реагирует»): клавиша с экранной клавиатуры доставляется
// ТЕКУЩЕМУ встроенному окну, а фокус после тапа возвращается перехватчику
// overlay (а не терминалу под ним).
func Test_OverlayHost_HandleKeyFocus(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("overlay")
	t.Cleanup(win.Close)
	host := newOverlayHost(win, widget.NewLabel("terminal"))
	win.SetContent(host.Root())
	win.Resize(fyne.NewSize(600, 400))

	// До открытия overlay HandleKey ничего не делает.
	require.False(t, host.HandleKey(&fyne.KeyEvent{Name: fyne.KeyEscape}))

	host.Show("User Manual", widget.NewLabel("manual"), nil)
	require.True(t, host.Visible())

	// Эмулируем тап по экранной клавиатуре: фокус ушёл с overlay
	// (в приложении — терминалу под окном).
	win.Canvas().Unfocus()
	require.True(t, win.Canvas().Focused() == nil)

	// Возврат фокуса overlay: физический Esc снова закрывает окно.
	host.Focus()
	require.True(t, win.Canvas().Focused() == host.focus,
		"фокус вернулся перехватчику overlay")

	// Esc «с экранной клавиатуры» закрывает встроенное окно.
	require.True(t, host.HandleKey(&fyne.KeyEvent{Name: fyne.KeyEscape}))
	require.False(t, host.Visible(), "Esc закрывает overlay")
}

// Test_OverlayLayout_BottomOverflowCallback - если нижний слой (OSK)
// выше окна, overlay обязан сообщить приложению предел, чтобы оно
// уменьшило клавиатуру: иначе нижние ряды рисуются за краем окна.
func Test_OverlayLayout_BottomOverflowCallback(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("overlay")
	t.Cleanup(win.Close)
	base := widget.NewLabel("terminal")
	host := newOverlayHost(win, base)
	win.SetContent(host.Root())

	bottom := canvas.NewRectangle(color.Transparent)
	bottom.SetMinSize(fyne.NewSize(100, 500))
	host.SetBottom(bottom)
	var got float32
	host.onBottomOverflow = func(maxH float32) { got = maxH }
	win.Resize(fyne.NewSize(500, 300))
	require.True(t, got > 0 && got <= 300+1,
		"ожидали предел высоты окна, получили %v", got)
}

// Test_OverlayHost_RelayoutSameSize - регресс 2026.11.25: после изменения
// MinSize клавиатуры Relayout обязан пересчитать нижний слой, даже если
// размер корня не изменился (иначе клавиатура отрывалась/вылезала).
func Test_OverlayHost_RelayoutSameSize(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("overlay")
	t.Cleanup(win.Close)
	base := widget.NewLabel("terminal")
	host := newOverlayHost(win, base)
	win.SetContent(host.Root())
	bottom := canvas.NewRectangle(color.Transparent)
	bottom.SetMinSize(fyne.NewSize(100, 100))
	host.SetBottom(bottom)
	win.Resize(fyne.NewSize(500, 400))
	rootH := host.Root().Size().Height
	require.Equal(t, rootH-100, bottom.Position().Y)

	bottom.SetMinSize(fyne.NewSize(100, 160))
	host.Relayout()
	require.Equal(t, float32(160), bottom.Size().Height,
		"нижний слой должен получить новую высоту")
	require.Equal(t, rootH-160, bottom.Position().Y,
		"нижний слой должен остаться прижатым к низу")
}

// EOF: "overlay_test.go"
