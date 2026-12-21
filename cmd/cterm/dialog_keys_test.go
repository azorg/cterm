// File: "dialog_keys_test.go"

//go:build gui

// Регресс-тесты SPEC U13: все модальные диалоги поддерживают Esc
// («Отмена») и Enter («ОК»), в том числе диалог небезопасной вставки
// (Enter = «Вставить»; вариант «Не спрашивать 15 минут» остаётся кнопкой).
package main

import (
	"image/color"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/azorg/cterm"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// dialogSendKey имитирует нажатие клавиши в открытом диалоге: Fyne отдаёт
// клавишу объекту в фокусе, а при снятом фокусе — canvas.OnTypedKey.
func dialogSendKey(win fyne.Window, name fyne.KeyName) {
	if win == nil || win.Canvas() == nil {
		return
	}
	ev := &fyne.KeyEvent{Name: name}
	if f := win.Canvas().Focused(); f != nil {
		f.TypedKey(ev)
		return
	}
	if fn := win.Canvas().OnTypedKey(); fn != nil {
		fn(ev)
	}
}

// dialogVisible сообщает, что на канве окна открыт модальный диалог.
func dialogVisible(win fyne.Window) bool {
	if win == nil || win.Canvas() == nil {
		return false
	}
	stack := win.Canvas().Overlays()
	return stack != nil && len(stack.List()) > 0
}

// closeDialogs убирает оставшиеся overlay (изоляция тестов).
func closeDialogs(t *testing.T, win fyne.Window) {
	t.Helper()
	if win == nil || win.Canvas() == nil {
		return
	}
	if stack := win.Canvas().Overlays(); stack != nil {
		for len(stack.List()) > 0 {
			stack.Remove(stack.Top())
		}
	}
}

// Test_DialogKeys_Handler - базовая семантика обработчика: Esc -> cancel,
// Return/KP_Enter -> ok, остальные клавиши не перехватываются.
// spec: U13
func Test_DialogKeys_Handler(t *testing.T) {
	cancel, ok := 0, 0
	keys := newDialogKeys(func() { cancel++ }, func() { ok++ })

	require.True(t, keys.handle(&fyne.KeyEvent{Name: fyne.KeyEscape}))
	require.Equal(t, 1, cancel)
	require.Equal(t, 0, ok)

	require.True(t, keys.handle(&fyne.KeyEvent{Name: fyne.KeyReturn}))
	require.Equal(t, 1, ok)
	require.True(t, keys.handle(&fyne.KeyEvent{Name: fyne.KeyEnter}))
	require.Equal(t, 2, ok)
	require.Equal(t, 1, cancel, "Enter не вызывает отмену")

	require.False(t, keys.handle(&fyne.KeyEvent{Name: fyne.KeyA}))
	require.False(t, keys.handle(nil))
	require.False(t, (*dialogKeys)(nil).handle(
		&fyne.KeyEvent{Name: fyne.KeyEscape}))
	require.False(t, newDialogKeys(nil, nil).handle(
		&fyne.KeyEvent{Name: fyne.KeyReturn}))
}

// Test_DialogKeyedWidgets_EscEnter - все виды элементов диалога
// перехватывают Esc/Enter до вложенного виджета.
// spec: U13
func Test_DialogKeyedWidgets_EscEnter(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	for _, name := range []string{"entry", "button", "check", "select",
		"list", "slider"} {
		t.Run(name, func(t *testing.T) {
			cancel, ok := 0, 0
			keys := newDialogKeys(func() { cancel++ }, func() { ok++ })
			var obj fyne.Focusable
			switch name {
			case "entry":
				obj = newKeyedEntry(keys.handle, false)
			case "button":
				obj = newKeyedButton("OK", keys.handle, nil)
			case "check":
				obj = newKeyedCheck("x", keys.handle, nil)
			case "select":
				obj = newKeyedSelect(&widget.Select{
					Options: []string{"a", "b"}}, keys.handle)
			case "list":
				obj = newKeyedList(keys.handle,
					func() int { return 0 },
					func() fyne.CanvasObject { return widget.NewLabel("") },
					func(widget.ListItemID, fyne.CanvasObject) {})
			case "slider":
				obj = newKeyedSlider(keys.handle, 0, 10)
			}
			obj.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
			require.Equal(t, 1, cancel, "%s: Esc - отмена", name)
			obj.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
			require.Equal(t, 1, ok, "%s: Enter - ОК", name)
		})
	}
}

// Test_UnsafePasteDialog_Keys - SPEC U13/U7: Esc отменяет вставку,
// Enter вставляет (OK); вариант «Не спрашивать 15 минут» остаётся
// отдельной кнопкой и Enter его не включает.
// spec: U13
func Test_UnsafePasteDialog_Keys(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("paste")
	t.Cleanup(win.Close)
	win.Resize(fyne.NewSize(810, 1297))
	t.Cleanup(func() {
		closeDialogs(t, win)
		unsafePasteGuard.reset()
	})
	unsafePasteGuard.reset()

	cfg := cterm.DefaultConfig()
	reasons := []fyneterm.PasteRiskReason{
		fyneterm.PasteRiskTrailingNewline,
	}

	inserted := 0
	insert := func() { inserted++ }

	// Esc = отмена: текст не вставлен, диалог закрыт.
	require.False(t, confirmUnsafePaste(win, &cfg, "rm -rf /\n",
		reasons, insert))
	require.True(t, dialogVisible(win), "диалог показан")
	dialogSendKey(win, fyne.KeyEscape)
	require.Equal(t, 0, inserted, "Esc не вставляет")
	require.False(t, dialogVisible(win), "Esc закрывает диалог")

	// Enter = OK (вставка); подавление на 15 минут не включается.
	require.False(t, confirmUnsafePaste(win, &cfg, "rm -rf /\n",
		reasons, insert))
	dialogSendKey(win, fyne.KeyReturn)
	require.Equal(t, 1, inserted, "Enter вставляет")
	require.False(t, dialogVisible(win), "Enter закрывает диалог")
	require.False(t, unsafePasteGuard.suppressed(),
		"Enter не включает «Не спрашивать 15 минут»")

	// KP_Enter — то же «ОК».
	require.False(t, confirmUnsafePaste(win, &cfg, "rm -rf /\n",
		reasons, insert))
	dialogSendKey(win, fyne.KeyEnter)
	require.Equal(t, 2, inserted, "KP_Enter вставляет")

	// Страховка без фокуса: canvas.OnTypedKey тоже закрывает диалог.
	require.False(t, confirmUnsafePaste(win, &cfg, "rm -rf /\n",
		reasons, insert))
	win.Canvas().Unfocus()
	dialogSendKey(win, fyne.KeyEscape)
	require.Equal(t, 2, inserted, "Esc без фокуса не вставляет")
	require.False(t, dialogVisible(win), "Esc без фокуса закрывает диалог")

	// block: единственная кнопка OK, Esc/Enter закрывают.
	cfg.Terminal.UnsafePaste = "block"
	require.False(t, confirmUnsafePaste(win, &cfg, "x",
		reasons, insert))
	require.True(t, dialogVisible(win))
	dialogSendKey(win, fyne.KeyEscape)
	require.False(t, dialogVisible(win), "block: Esc закрывает")
	require.False(t, confirmUnsafePaste(win, &cfg, "x", reasons, insert))
	dialogSendKey(win, fyne.KeyReturn)
	require.False(t, dialogVisible(win), "block: Enter закрывает")
	require.Equal(t, 2, inserted, "block не вставляет")
}

// Test_CloseTabDialog_Keys - подтверждение закрытия вкладки: Esc -
// отмена, Enter - закрыть.
// spec: U13
func Test_CloseTabDialog_Keys(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("tab")
	t.Cleanup(win.Close)
	t.Cleanup(func() { closeDialogs(t, win) })

	closed := 0
	showCloseTabConfirm(win, func() { closed++ })
	require.True(t, dialogVisible(win))
	dialogSendKey(win, fyne.KeyEscape)
	require.Equal(t, 0, closed)
	require.False(t, dialogVisible(win))

	showCloseTabConfirm(win, func() { closed++ })
	dialogSendKey(win, fyne.KeyReturn)
	require.Equal(t, 1, closed)
	require.False(t, dialogVisible(win))
}

// Test_CloseWindowDialog_Keys - подтверждение закрытия окна: Esc -
// отмена (onCancel), Enter - закрыть (onClose).
// spec: U13
func Test_CloseWindowDialog_Keys(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("window")
	t.Cleanup(win.Close)
	t.Cleanup(func() { closeDialogs(t, win) })

	yes, no := 0, 0
	d := showCloseWindowConfirm(win, 2, func() { yes++ }, func() { no++ })
	require.NotNil(t, d)
	dialogSendKey(win, fyne.KeyEscape)
	require.Equal(t, 1, no)
	require.Equal(t, 0, yes)
	require.False(t, dialogVisible(win))

	d = showCloseWindowConfirm(win, 2, func() { yes++ }, func() { no++ })
	require.NotNil(t, d)
	dialogSendKey(win, fyne.KeyReturn)
	require.Equal(t, 1, yes)
	require.Equal(t, 1, no)
	require.False(t, dialogVisible(win))
}

// Test_ColorPickerDialog_Keys - выбор цвета: Esc отменяет (apply не
// вызван), Enter - OK (применяет цвет).
// spec: U13
func Test_ColorPickerDialog_Keys(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("color")
	t.Cleanup(win.Close)
	t.Cleanup(func() { closeDialogs(t, win) })

	initial := color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff}
	applied := 0
	var got color.RGBA
	apply := func(c color.RGBA) { applied++; got = c }

	pop := showColorPicker(win, "Color", initial, apply)
	require.NotNil(t, pop)
	dialogSendKey(win, fyne.KeyEscape)
	require.Equal(t, 0, applied, "Esc отменяет выбор цвета")
	require.False(t, dialogVisible(win))

	pop = showColorPicker(win, "Color", initial, apply)
	require.NotNil(t, pop)
	dialogSendKey(win, fyne.KeyReturn)
	require.Equal(t, 1, applied, "Enter применяет цвет")
	require.Equal(t, initial, got)
	require.False(t, dialogVisible(win))
}

// Test_ThemePathDialog_Keys - путь темы: Esc отменяет, Enter применяет.
// spec: U13
func Test_ThemePathDialog_Keys(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("path")
	t.Cleanup(win.Close)
	t.Cleanup(func() { closeDialogs(t, win) })

	path := filepath.Join(t.TempDir(), "theme.yaml")
	got := ""
	apply := func(p string) { got = p }

	pop := showThemePath(win, "Export", path, apply)
	require.NotNil(t, pop)
	dialogSendKey(win, fyne.KeyEscape)
	require.Equal(t, "", got, "Esc не применяет путь")
	require.False(t, dialogVisible(win))

	pop = showThemePath(win, "Export", path, apply)
	require.NotNil(t, pop)
	dialogSendKey(win, fyne.KeyReturn)
	require.Equal(t, path, got, "Enter применяет путь")
	require.False(t, dialogVisible(win))
}

// Test_FilePickerDialog_Keys - выбор файла: Esc - отказ (cancel),
// Enter - OK (apply с путём файла).
// spec: U13
func Test_FilePickerDialog_Keys(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("picker")
	t.Cleanup(win.Close)
	t.Cleanup(func() {
		closeDialogs(t, win)
		openFilePicker = nil
	})

	dir := t.TempDir()
	img := filepath.Join(dir, "wall.png")
	require.NoError(t, os.WriteFile(img, []byte("x"), 0o600))

	chosen, cancelled := "", 0
	showFilePicker(win, "Pick", dir, cterm.WallpaperExtensions(),
		func(p string) { chosen = p }, func() { cancelled++ })
	require.True(t, dialogVisible(win))
	dialogSendKey(win, fyne.KeyEscape)
	require.Equal(t, "", chosen, "Esc не выбирает файл")
	require.Equal(t, 1, cancelled, "Esc вызывает отказ")
	require.False(t, dialogVisible(win))

	showFilePicker(win, "Pick", dir, cterm.WallpaperExtensions(),
		func(p string) { chosen = p }, func() { cancelled++ })
	require.NotNil(t, openFilePicker)
	openFilePicker.path.SetText(img)
	dialogSendKey(win, fyne.KeyReturn)
	require.Equal(t, img, chosen, "Enter принимает путь")
	require.False(t, dialogVisible(win))
}

// Test_RenameTabDialog_Keys - переименование вкладки: Esc закрывает без
// переименования, Enter применяет введённый заголовок.
// spec: U13
func Test_RenameTabDialog_Keys(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("rename")
	t.Cleanup(win.Close)
	t.Cleanup(func() { closeDialogs(t, win) })

	tabs, err := fyneterm.NewTabs(fyneterm.TabsConfig{
		WidgetConfig: func(term *vt.Terminal) fyneterm.Config {
			return fyneterm.Config{Terminal: term}
		},
		StartSession: func(cols, rows int) (fyneterm.Session, error) {
			return &blockSession{PipeSession: fyneterm.NewPipeSession(cols, rows),
				done: make(chan struct{})}, nil
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		for tabs.Count() > 0 {
			_ = tabs.CloseTab(0)
		}
	})
	_, err = tabs.NewTab()
	require.NoError(t, err)
	w := tabs.Active()
	before := tabs.Titles()

	pop := showRenameTab(win, tabs, w)
	require.NotNil(t, pop)
	entry, ok := win.Canvas().Focused().(*keyedEntry)
	require.True(t, ok, "поле заголовка в фокусе")
	entry.SetText("cancelled")
	dialogSendKey(win, fyne.KeyEscape)
	require.Equal(t, before, tabs.Titles(), "Esc не переименовывает")
	require.False(t, dialogVisible(win))

	pop = showRenameTab(win, tabs, w)
	require.NotNil(t, pop)
	entry, ok = win.Canvas().Focused().(*keyedEntry)
	require.True(t, ok)
	entry.SetText("renamed")
	dialogSendKey(win, fyne.KeyReturn)
	require.Contains(t, tabs.Titles(), "renamed", "Enter применяет заголовок")
	require.False(t, dialogVisible(win))
}

// Test_BindingCaptureDialog_Keys - запись сочетания: Esc отменяет без
// применения, Enter (после записи клавиши) применяет сочетание.
// spec: U13
func Test_BindingCaptureDialog_Keys(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("capture")
	t.Cleanup(win.Close)
	t.Cleanup(func() { closeDialogs(t, win) })

	applied := 0
	var got fyneterm.Binding
	apply := func(b fyneterm.Binding) { applied++; got = b }

	pop := showBindingCapture(win, "Copy", apply)
	require.NotNil(t, pop)
	dialogSendKey(win, fyne.KeyEscape)
	require.Equal(t, 0, applied, "Esc отменяет запись")
	require.False(t, dialogVisible(win))

	pop = showBindingCapture(win, "Copy", apply)
	require.NotNil(t, pop)
	dialogSendKey(win, fyne.KeyC)
	dialogSendKey(win, fyne.KeyReturn)
	require.Equal(t, 1, applied, "Enter применяет записанное сочетание")
	require.Equal(t, "C", got.String())
	require.False(t, dialogVisible(win))
}

// Test_OSC52Dialog_Keys - OSC 52: Esc = отказ (буфер не меняется),
// Enter = OK (текст копируется в буфер).
// spec: U13
func Test_OSC52Dialog_Keys(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("osc52")
	t.Cleanup(win.Close)
	t.Cleanup(func() { closeDialogs(t, win) })
	if app.Clipboard() != nil {
		app.Clipboard().SetContent("")
	}

	showOSC52Confirm(win, "from-osc52", nil)
	require.True(t, dialogVisible(win))
	dialogSendKey(win, fyne.KeyEscape)
	require.False(t, dialogVisible(win))
	if app.Clipboard() != nil {
		require.Equal(t, "", app.Clipboard().Content(),
			"Esc не записывает буфер")
	}

	showOSC52Confirm(win, "from-osc52", nil)
	require.True(t, dialogVisible(win))
	dialogSendKey(win, fyne.KeyReturn)
	require.False(t, dialogVisible(win))
	if app.Clipboard() != nil {
		require.Equal(t, "from-osc52", app.Clipboard().Content(),
			"Enter копирует текст")
	}
}

// Test_LinkDialog_Keys - подтверждение ссылки: Esc/Enter закрывают диалог.
// spec: U13
func Test_LinkDialog_Keys(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("link")
	t.Cleanup(win.Close)
	t.Cleanup(func() { closeDialogs(t, win) })

	showLinkConfirm(win, "https://example.com/path", nil)
	require.True(t, dialogVisible(win))
	dialogSendKey(win, fyne.KeyEscape)
	require.False(t, dialogVisible(win), "Esc закрывает диалог ссылки")

	showLinkConfirm(win, "https://example.com/path", nil)
	require.True(t, dialogVisible(win))
	dialogSendKey(win, fyne.KeyReturn)
	require.False(t, dialogVisible(win), "Enter закрывает диалог ссылки")
}

// Test_FontDialog_Keys - диалог шрифта: Esc закрывает без изменения
// конфигурации, Enter применяет размер/семейство.
// spec: U13
func Test_FontDialog_Keys(t *testing.T) {
	st, w, _ := testSettingsApp(t)
	win := showSettingsWindow(st, w, nil)
	t.Cleanup(func() {
		if openSettings != nil {
			win.Close()
		}
		openSettings = nil
		openFontDialog = nil
	})
	sw := openSettings
	initial := sw.cfg.Font.Size

	sw.showFontDialog()
	d := openFontDialog
	require.NotNil(t, d)
	require.NotNil(t, d.dlg)
	t.Cleanup(func() { d.dlg.Hide() })
	d.size.SetText("30")
	require.True(t, d.dlg.pop.Visible())
	dialogSendKey(sw.win, fyne.KeyEscape)
	require.Nil(t, openFontDialog, "Esc закрывает диалог шрифта")
	require.Equal(t, initial, sw.cfg.Font.Size, "Esc не меняет шрифт")

	sw.showFontDialog()
	d = openFontDialog
	require.NotNil(t, d)
	d.size.SetText("30")
	dialogSendKey(sw.win, fyne.KeyReturn)
	require.Nil(t, openFontDialog, "Enter закрывает диалог шрифта")
	require.Equal(t, 30.0, sw.cfg.Font.Size, "Enter применяет шрифт")
}

// Test_AppDialog_AllDialogsSetKeys - структурный страж SPEC U13: каждый
// вызов showAppDialog передаёт обработчик клавиш Keys.
// spec: U13
func Test_AppDialog_AllDialogsSetKeys(t *testing.T) {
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
		parts := strings.Split(string(data), "showAppDialog(")
		for i, part := range parts[1:] {
			// До следующего вызова или закрытия опций в этом фрагменте.
			if !strings.Contains(part, "Keys:") {
				bad = append(bad, f+": вызов #"+strconv.Itoa(i+1)+" без Keys")
			}
		}
	}
	require.Len(t, bad, 0,
		"диалоги без обработчика Esc/Enter (SPEC U13): %v", bad)
}

// EOF: "dialog_keys_test.go"
