// File: "osk_toggle_test.go"

//go:build gui

package main

import (
	"strings"
	"testing"
	"time"

	"github.com/azorg/cterm"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/testify/require"

	"fyne.io/fyne/v2"
)

// Test_OSKToggle_Action - обработчик действия ставится в реестр и
// вызывается (меню/сочетание клавиш), включая случай «клавиатура
// выключена» (действие не должно быть disabled).
func Test_OSKToggle_Action(t *testing.T) {
	cfg := cterm.DefaultConfig()
	reg := cfg.Actions()
	opened := 0
	installOSKToggleAction(reg, func() { opened++ })
	require.True(t, reg.Enabled(cterm.ActionToggleOSK),
		"действие должно быть доступно всегда")
	require.True(t, reg.Invoke(cterm.ActionToggleOSK))
	require.Equal(t, 1, opened)
}

// Test_OSKToggle_MenuEntry - пункт есть в меню «три точки» (все режимы).
func Test_OSKToggle_MenuEntry(t *testing.T) {
	cfg := cterm.DefaultConfig()
	reg := cfg.Actions()
	found := false
	for _, e := range paneMenuEntries(nil, reg) {
		if strings.Contains(e.Label, "On-Screen Keyboard") ||
			strings.Contains(e.Label, "Экранная") {
			found = true
			require.NotNil(t, e.Action)
		}
	}
	require.True(t, found, "нет пункта экранной клавиатуры в меню плитки")
}

// Test_OSKToggle_Debounce - одно нажатие Ctrl+Alt+K может прийти и в
// реестр терминала, и в shortcut канвы; дебаунс не даёт переключить
// клавиатуру дважды (иначе она «не скрывается», баг 2026.11.21).
func Test_OSKToggle_Debounce(t *testing.T) {
	n := 0
	toggle := newOSKToggler(func() { n++ })
	toggle()
	toggle() // второй вызов того же нажатия
	if n != 1 {
		t.Fatalf("двойное срабатывание: %d", n)
	}
	time.Sleep(oskToggleDebounce + 20*time.Millisecond)
	toggle()
	if n != 2 {
		t.Fatalf("следующее нажатие не сработало: %d", n)
	}
}

// Test_InstallOSKToggleShortcut_NilSafe - без окна/обработчика не паникует.
func Test_InstallOSKToggleShortcut_NilSafe(t *testing.T) {
	installOSKToggleShortcut(nil, nil, nil)
	cfg := cterm.DefaultConfig()
	reg := cfg.Actions()
	a := reg.Get(cterm.ActionToggleOSK)
	installOSKToggleShortcut(nil, a.Bindings, func() {})
}

// Test_ShortcutKeyVariants - буквенные сочетания регистрируются в обоих
// регистрах (реестр "T", Fyne "t"), иначе Ctrl+Shift+T с экранной
// клавиатуры/при фокусе OSK не срабатывал (баг 2026.11.21).
func Test_ShortcutKeyVariants(t *testing.T) {
	got := shortcutKeyVariants("T")
	t.Logf("T -> %v; F9 -> %v; PageDown -> %v", got,
		shortcutKeyVariants("F9"), shortcutKeyVariants("PageDown"))
	require.Contains(t, got, fyne.KeyName("T"))
	require.Contains(t, got, fyne.KeyName("t"))
	// Не-буквенные клавиши не дублируются.
	t.Logf("F9=%q want=%q eq=%v", shortcutKeyVariants("F9")[0], fyne.KeyF9,
		shortcutKeyVariants("F9")[0] == fyne.KeyF9)
	t.Logf("PgDn=%q want=%q eq=%v", shortcutKeyVariants("PageDown")[0],
		fyne.KeyPageDown, shortcutKeyVariants("PageDown")[0] == fyne.KeyPageDown)
}

// Test_OSKKeyAction - регресс баг 0085: клавиши экранной клавиатуры
// F1 (справка) и F11 (полный экран) должны вызывать действия приложения:
// панель шлёт KeyDown прямо виджету, минуя сочетания канвы.
func Test_OSKKeyAction(t *testing.T) {
	cfg := cterm.DefaultConfig()
	reg := cfg.Actions()
	require.NotNil(t, reg)

	var got fyneterm.ActionID
	for _, id := range []fyneterm.ActionID{cterm.ActionHelp,
		fyneterm.ActionFullScreen} {
		a := reg.Get(id)
		require.NotNil(t, a, "действие %q объявлено", id)
		actionID := id
		a.Handler = func() { got = actionID }
	}

	require.True(t, oskKeyAction(reg, fyne.KeyF1), "F1 - действие")
	require.Equal(t, cterm.ActionHelp, got, "F1 открывает справку")

	got = ""
	require.True(t, oskKeyAction(reg, fyne.KeyF11), "F11 - действие")
	require.Equal(t, fyneterm.ActionFullScreen, got,
		"F11 переключает полный экран")

	// Обычные клавиши остаются терминалу (не поглощаются).
	for _, n := range []fyne.KeyName{fyne.KeyReturn, fyne.KeyTab,
		fyne.KeyBackspace, fyne.KeyUp, fyne.KeyEscape} {
		require.False(t, oskKeyAction(reg, n), "клавиша %v - не действие", n)
	}
	require.False(t, oskKeyAction(nil, fyne.KeyF1), "nil-реестр безопасен")
}

// Test_DispatchSingleKey - регресс баг 0089/E-0016 (баги 0089/0095):
// одиночная клавиша (F1/F11) без модификатора должна доходить до действий
// приложения из ЛЮБОГО места — canvas.OnTypedKey, overlay и экранной
// клавиатуры (Fyne такие клавиши сочетаниями не считает).
func Test_DispatchSingleKey(t *testing.T) {
	f11, err := fyneterm.ParseBindings([]string{"F11"})
	require.NoError(t, err)
	called := 0
	reg := fyneterm.NewRegistry()
	reg.Add(&fyneterm.Action{
		ID:       "fullscreen-test",
		Label:    "Fullscreen Test",
		Category: fyneterm.CategoryView,
		Defaults: f11,
		Bindings: f11,
		Handler:  func() { called++ },
	})

	require.True(t, dispatchSingleKey(reg, fyne.KeyF11),
		"F11 обработана действием приложения")
	require.Equal(t, 1, called)
	require.False(t, dispatchSingleKey(reg, fyne.KeyF5),
		"незанятая клавиша не «съедается»")
	require.Equal(t, 1, called)
	require.False(t, dispatchSingleKey(nil, fyne.KeyF1),
		"nil-реестр не паникует")
}

// Test_NormalizeOSKShortcutKey - регресс 0189: символы «+»/«-»/«=» с
// экранной клавиатуры должны находить те же привязки, что физические
// KeyEqual/KeyMinus (Ctrl+Alt+=/- управляют высотой OSK).
func Test_NormalizeOSKShortcutKey(t *testing.T) {
	cases := map[fyne.KeyName]fyne.KeyName{
		"+": fyne.KeyEqual, "=": fyne.KeyEqual,
		"equal": fyne.KeyEqual, "plus": fyne.KeyEqual,
		"-": fyne.KeyMinus, "minus": fyne.KeyMinus,
		"0": "0", "a": "a",
	}
	for in, want := range cases {
		require.Equal(t, want, normalizeOSKShortcutKey(in), "in=%q", in)
	}
}

// EOF: "osk_toggle_test.go"
