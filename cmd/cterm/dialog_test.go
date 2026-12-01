// File: "dialog_test.go"

//go:build gui

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Test_AppDialog_FitsCanvas - регресс бага 0139: диалог не больше доступной
// площади канвы (минус поля), строка кнопок всегда внутри диалога, тело
// прокручивается. Канвы: планшет 810x1297 (логическая при U-57), 480x800,
// 1024x600.
func Test_AppDialog_FitsCanvas(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	for _, canvasSize := range []fyne.Size{{Width: 810, Height: 1297},
		{Width: 480, Height: 800}, {Width: 1024, Height: 600}} {
		win := app.NewWindow("dlg")
		win.Resize(canvasSize)
		okBtn := widget.NewButton("OK", nil)
		cancelBtn := widget.NewButton("Cancel", nil)
		body := container.NewVBox()
		for i := 0; i < 40; i++ {
			body.Add(widget.NewLabel("строка формы"))
		}
		d := showAppDialog(win, dialogOpts{
			Title:   "Заголовок",
			Buttons: []fyne.CanvasObject{cancelBtn, okBtn},
			Width:   560,
			MinBody: 200,
		}, body)
		require.NotNil(t, d)
		size := d.pop.Size()
		require.True(t, size.Width <= canvasSize.Width,
			"канва %v: ширина диалога %v", canvasSize, size.Width)
		require.True(t, size.Height <= canvasSize.Height,
			"канва %v: высота диалога %v", canvasSize, size.Height)
		require.NotNil(t, d.scroll, "тело диалога прокручивается")
		require.True(t, d.scroll.Size().Height > 0,
			"область прокрутки не нулевая")
		// Кнопки внутри диалога (низ строки кнопок не ниже низа диалога).
		btnBottom := d.buttons.Position().Y + d.buttons.Size().Height
		require.True(t, btnBottom <= size.Height+1,
			"кнопки внутри диалога: низ %v, высота %v", btnBottom, size.Height)
		d.Hide()
		win.Close()
	}
}

// Test_AppDialog_ButtonsWrap - регресс бага 0005: на планшете строка из
// пяти кнопок диалога unsafe paste не влезала в ширину диалога, и крайние
// кнопки («Отмена», «Вставить») обрезались. Кнопки должны переноситься.
func Test_AppDialog_ButtonsWrap(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	touchMenu.Store(true)
	t.Cleanup(func() { touchMenu.Store(false) })

	win := app.NewWindow("dlg")
	win.Resize(fyne.NewSize(810, 1297))
	labels := []string{"Отмена", "Не спрашивать 5 минут",
		"Не спрашивать 15 минут", "Не спрашивать до перезапуска", "Вставить"}
	var btns []fyne.CanvasObject
	maxBtnH := float32(0)
	for _, l := range labels {
		b := widget.NewButton(l, nil)
		if h := b.MinSize().Height; h > maxBtnH {
			maxBtnH = h
		}
		btns = append(btns, b)
	}
	d := showAppDialog(win, dialogOpts{
		Title:   "Unsafe paste",
		Compact: true,
		Width:   520,
		Buttons: btns,
	}, widget.NewLabel("текст"))
	require.NotNil(t, d)
	size := d.pop.Size()
	require.True(t, d.buttons.MinSize().Width <= size.Width+1,
		"кнопки шире диалога: кнопки %v, диалог %v",
		d.buttons.MinSize().Width, size.Width)
	require.True(t, d.buttons.MinSize().Height > maxBtnH+1,
		"кнопки не перенесены: высота %v, одна кнопка %v",
		d.buttons.MinSize().Height, maxBtnH)
	d.Hide()
}

// Test_AppDialog_AboveOSK - при показанной экранной клавиатуре диалог
// центрируется по доступной области и не заезжает под неё.
func Test_AppDialog_AboveOSK(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("dlg")
	win.Resize(fyne.NewSize(810, 1297))

	old := oskExtraHeight
	oskExtraHeight = 268
	t.Cleanup(func() { oskExtraHeight = old })

	body := container.NewVBox(widget.NewLabel("тело"))
	d := showAppDialog(win, dialogOpts{
		Buttons: []fyne.CanvasObject{widget.NewButton("OK", nil)},
		Width:   400,
	}, body)
	require.NotNil(t, d)
	bottom := d.pop.Position().Y + d.pop.Size().Height
	require.True(t, bottom <= 1297-268+1,
		"диалог выше клавиатуры: низ %v, доступно %v", bottom, 1297-268)
	d.Hide()
	win.Close()
}

// Test_AppDialog_AllPopupsUseHelper - структурный страж: все модальные окна
// создаются ТОЛЬКО общим конструктором (dialog.go). Иначе очередной диалог
// снова окажется с зашитым размером и будет обрезан на планшете.
func Test_AppDialog_AllPopupsUseHelper(t *testing.T) {
	files, err := filepath.Glob("*.go")
	require.NoError(t, err)
	var bad []string
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") || f == "dialog.go" {
			continue
		}
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		if strings.Contains(string(data), "widget.NewModalPopUp(") {
			bad = append(bad, f)
		}
	}
	require.Len(t, bad, 0,
		"модальные окна вне dialog.go: %v (используйте showAppDialog)", bad)
}

// Test_FontDialog_UsesScreen - регресс бага 0141: диалог шрифта на планшете
// занимал малую часть экрана (зашитые 560x420, распорки 480x165/480x78), а
// образец рисовался в размере кегля без масштаба UI и выглядел мельче
// реального текста. Теперь диалог растягивается на площадь канвы (Grow),
// список семейств показывает много строк, образец — не мельче 22 логических
// px, кнопки внутри диалога.
func Test_FontDialog_UsesScreen(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	t.Setenv("XDG_STATE_HOME", dir)
	st, w, _ := testSettingsApp(t)
	win := app.NewWindow("settings")
	t.Cleanup(win.Close)
	win.Resize(fyne.NewSize(810, 1297))
	sw := newSettingsWindow(st, w, nil)
	sw.win = win
	win.SetContent(sw.build())

	oldScale := currentUIScale
	currentUIScale = 1.48
	t.Cleanup(func() { currentUIScale = oldScale })

	sw.showFontDialog()
	d := openFontDialog
	require.NotNil(t, d)
	require.NotNil(t, d.dlg, "диалог создан общим конструктором")
	t.Cleanup(d.dlg.Hide)

	size := d.dlg.size
	require.True(t, size.Width >= 810*0.85,
		"диалог занимает ширину экрана: %v", size.Width)
	require.True(t, size.Height >= 1297*0.6,
		"диалог занимает высоту экрана: %v", size.Height)

	// Список семейств: область не меньше половины тела диалога.
	require.NotNil(t, d.listSpacer)
	require.True(t, d.listSpacer.MinSize().Height >= 300,
		"список семейств высокий: %v", d.listSpacer.MinSize().Height)

	// Образец: эффективный кегль с учётом масштаба UI и не мельче 22.
	require.True(t, d.sample.TextSize >= 22,
		"образец не мельче 22 логических px: %v", d.sample.TextSize)
	require.True(t, d.sample.TextSize >= float32(12)*1.48*0.99,
		"образец учитывает масштаб UI: %v", d.sample.TextSize)
}

// Test_FilePicker_UsesScreen - регресс бага 0142: диалог выбора файла на
// планшете занимал малую часть экрана (распорка 560x320), список — 3-4
// строки. Теперь диалог растягивается (в мобильном режиме — почти весь
// экран), список получает 70% тела.
func Test_FilePicker_UsesScreen(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("XDG_STATE_HOME", dir)
	touchMenu.Store(true)
	t.Cleanup(func() { touchMenu.Store(false) })

	win := app.NewWindow("picker")
	t.Cleanup(win.Close)
	win.Resize(fyne.NewSize(810, 1297))

	showFilePicker(win, "Файл темы", dir, nil, func(string) {}, nil)
	p := openFilePicker
	require.NotNil(t, p)
	require.NotNil(t, p.pop)
	t.Cleanup(p.pop.Hide)

	size := p.pop.Size()
	require.True(t, size.Width >= 810*0.85,
		"диалог занимает ширину экрана: %v", size.Width)
	require.True(t, size.Height >= 1297*0.6,
		"диалог занимает высоту экрана: %v", size.Height)
	require.NotNil(t, p.listSpacer)
	require.True(t, p.listSpacer.MinSize().Height >= 400,
		"список высокий: %v", p.listSpacer.MinSize().Height)
}

// Test_MenuTouchTextSize - регресс бага 0142: в мобильном режиме кегль
// текста темы не меньше mobileTextSize (иначе диалоги/списки «мелкие»),
// на десктопе — штатный.
func Test_MenuTouchTextSize(t *testing.T) {
	th := newTerminalTheme(vt.DefaultTheme())
	t.Cleanup(func() { touchMenu.Store(false) })

	touchMenu.Store(false)
	desktop := th.Size(theme.SizeNameText)
	touchMenu.Store(true)
	mobile := th.Size(theme.SizeNameText)
	require.True(t, mobile >= mobileTextSize,
		"мобильный кегль не меньше %v: %v", mobileTextSize, mobile)
	require.True(t, mobile > desktop,
		"мобильный кегль крупнее десктопного: %v vs %v", mobile, desktop)
}

// EOF: "dialog_test.go"
