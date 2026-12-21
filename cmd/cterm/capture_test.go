// File: "capture_test.go"

//go:build gui

package main

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/test"
	"github.com/azorg/cterm"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/testify/require"
)

// mustBinding разбирает сочетание для теста.
func mustBinding(t *testing.T, s string) fyneterm.Binding {
	t.Helper()
	b, err := fyneterm.ParseBinding(s)
	require.NoError(t, err)
	return b
}

// Test_SystemWarning - предупреждения о сочетаниях, занятых WM/окружением
// (SPEC U2 п.7): иначе настройка окажется фантомной (SPEC C7).
func Test_SystemWarning(t *testing.T) {
	for _, s := range []string{"Alt+Tab", "Alt+F4", "Ctrl+Alt+T",
		"Ctrl+Alt+Delete", "Ctrl+Alt+Left"} {
		require.True(t, systemWarning(mustBinding(t, s)) != "",
			"ожидалось предупреждение для %q", s)
	}
	for _, s := range []string{"Super+1", "Super+0", "Win+9"} {
		require.True(t, systemWarning(mustBinding(t, s)) != "",
			"ожидалось предупреждение для %q", s)
	}
	for _, s := range []string{"Ctrl+Shift+C", "Ctrl+PageUp", "F11",
		"Shift+PageUp", "Alt+1"} {
		require.Equal(t, "", systemWarning(mustBinding(t, s)),
			"обычное сочетание %q не должно предупреждать", s)
	}
}

// Test_BindingCapture - запись сочетания нажатием: модификаторы
// отслеживаются, результат совпадает с набором руками, «неименуемые»
// клавиши отвергаются (SPEC U2 п.7).
func Test_BindingCapture(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	var got []fyneterm.Binding
	c := newBindingCapture(func(b fyneterm.Binding) { got = append(got, b) })

	// Ctrl+Shift+C.
	c.KeyDown(&fyne.KeyEvent{Name: desktop.KeyControlLeft})
	c.KeyDown(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	c.TypedKey(&fyne.KeyEvent{Name: fyne.KeyC})
	require.Equal(t, 1, len(got))
	require.Equal(t, "Ctrl+Shift+C", got[0].String())
	require.False(t, c.mods.Ctrl, "модификаторы сбрасываются после записи")

	// Печатный символ: F11 и буква через TypedRune.
	c.TypedKey(&fyne.KeyEvent{Name: fyne.KeyF11})
	require.Equal(t, "F11", got[1].String())
	c.TypedRune('k')
	require.Equal(t, "K", got[2].String())

	// Клавиша-модификатор сама по себе не записывается и НЕ считается
	// ошибкой: Fyne присылает её в TypedKey после KeyDown.
	c.TypedKey(&fyne.KeyEvent{Name: desktop.KeyAltLeft})
	require.Equal(t, 3, len(got), "модификатор не сочетание")
	require.NotContains(t, c.label.Text, lang.L("Cannot use "),
		"модификатор не должен давать ошибку")

	// Ctrl+Shift+: — именно этот сценарий ломался: TypedKey(Shift)
	// показывал «Cannot use LeftShift» и сбрасывал Ctrl/Shift.
	c.KeyDown(&fyne.KeyEvent{Name: desktop.KeyControlLeft})
	c.KeyDown(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	c.TypedKey(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	require.Equal(t, 3, len(got), "модификатор не завершает запись")
	c.TypedRune(':')
	require.Equal(t, 4, len(got))
	require.Equal(t, "Ctrl+Shift+;", got[3].String(),
		"Ctrl+Shift+: должен записаться как Ctrl+Shift+;")

	// Потеря фокуса сбрасывает «залипшие» модификаторы.
	c.KeyDown(&fyne.KeyEvent{Name: desktop.KeyControlLeft})
	c.FocusLost()
	c.TypedKey(&fyne.KeyEvent{Name: fyne.KeyQ})
	require.Equal(t, "Q", got[len(got)-1].String())

	// Super (Win/Command) записывается как модификатор (CT-0061).
	c.KeyDown(&fyne.KeyEvent{Name: desktop.KeySuperLeft})
	c.TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
	require.Equal(t, "Super+Left", got[len(got)-1].String())
	require.False(t, c.mods.Super, "Super сбрасывается после записи")
}

// Test_AddBinding - дописывание сочетания к строке формы без дублей.
func Test_AddBinding(t *testing.T) {
	require.Equal(t, "Ctrl+Shift+C", addBinding("", "Ctrl+Shift+C"))
	require.Equal(t, "Ctrl+Shift+C Ctrl+Insert",
		addBinding("Ctrl+Shift+C", "Ctrl+Insert"))
	require.Equal(t, "Ctrl+Shift+C Ctrl+Insert",
		addBinding("Ctrl+Shift+C Ctrl+Insert", "Ctrl+Insert"),
		"дубль не дописывается")
}

// Test_ShowBindingCapture - диалог записи: создаётся, без окна - nil
// (SPEC U2 п.7).
func Test_ShowBindingCapture(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("capture")
	t.Cleanup(win.Close)

	pop := showBindingCapture(win, "Copy", nil)
	require.NotNil(t, pop)
	pop.Hide()

	require.Nil(t, showBindingCapture(nil, "Copy", nil))
}

// Test_SettingsWindow_KeyboardRecord - вкладка «Клавиатура» содержит
// кнопку записи на каждую строку привязок (SPEC U2 п.7).
func Test_SettingsWindow_KeyboardRecord(t *testing.T) {
	st, w, _ := testSettingsApp(t)
	win := showSettingsWindow(st, w, nil)
	t.Cleanup(func() {
		win.Close()
		openSettings = nil
	})

	sw := openSettings
	require.NotNil(t, sw)
	selectGroup(t, sw, cterm.GroupKeyboard)
	rows := 0
	for _, s := range cterm.SettingsByGroup(cterm.GroupKeyboard) {
		row, ok := sw.rows[s.Key]
		require.True(t, ok, "нет строки %q", s.Key)
		require.True(t, row.form != row.obj,
			"строка %q должна быть обёрнута кнопкой записи", s.Key)
		rows++
	}
	require.True(t, rows >= 16, "ожидались строки всех действий: %d", rows)
}

// EOF: "capture_test.go"
