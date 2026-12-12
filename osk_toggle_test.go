// File: "osk_toggle_test.go"

package cterm

import (
	"testing"

	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/testify/require"

	"fyne.io/fyne/v2"
)

// Test_Actions_OSKToggle - действие «Экранная клавиатура» есть в реестре,
// по умолчанию Ctrl+Alt+K (аналог Win+Ctrl+O в Windows; Super на Linux
// часто занят оконным менеджером), и перенастраивается через
// keybindings.osk-toggle.
// spec: U4
func Test_Actions_OSKToggle(t *testing.T) {
	cfg := DefaultConfig()
	reg := cfg.Actions()
	a := reg.Get(ActionToggleOSK)
	require.NotNil(t, a, "нет действия osk-toggle")
	require.Equal(t, fyneterm.CategoryView, a.Category)
	require.True(t, len(a.Bindings) > 0, "нет привязки по умолчанию")
	require.Equal(t, "Ctrl+Alt+K", a.Bindings[0].String())

	// Явная настройка главнее умолчания.
	cfg.Keybindings.OSKToggle = []string{"F9"}
	reg2 := cfg.Actions()
	b := reg2.Get(ActionToggleOSK)
	require.NotNil(t, b)
	require.Equal(t, "F9", b.Bindings[0].String())
}

// Test_Config_OSKToggleDefault - умолчание записано в конфигурации
// (--genconf показывает keybindings.osk-toggle).
// spec: U4
func Test_Config_OSKToggleDefault(t *testing.T) {
	cfg := DefaultConfig()
	require.Equal(t, []string{"Ctrl+Alt+K"}, cfg.Keybindings.OSKToggle)
}

// Test_Config_OSKKeysDefaults - высота клавиш: Ctrl+Alt+plus/minus/0,
// одна группа с osk-toggle; reset отменяет ручной размер.
// spec: U4
func Test_Config_OSKKeysDefaults(t *testing.T) {
	cfg := DefaultConfig()
	require.Equal(t, []string{"Ctrl+Alt+plus"}, cfg.Keybindings.OSKKeysUp)
	require.Equal(t, []string{"Ctrl+Alt+minus"}, cfg.Keybindings.OSKKeysDown)
	require.Equal(t, []string{"Ctrl+Alt+0"}, cfg.Keybindings.OSKKeysReset)
	require.Equal(t, []string{"Ctrl+Shift+0"}, cfg.Keybindings.LayoutEqualize)
	reg := cfg.Actions()
	for id, want := range map[fyneterm.ActionID]string{
		ActionOSKKeysUp:    "Ctrl+Alt+Equal",
		ActionOSKKeysDown:  "Ctrl+Alt+-",
		ActionOSKKeysReset: "Ctrl+Alt+0",
	} {
		a := reg.Get(id)
		require.NotNil(t, a, "no action %s", id)
		require.Equal(t, want, a.Bindings[0].String())
	}
	require.Equal(t, 0, len(reg.Conflicts()), "OSK keys must not conflict")
}

// Test_Config_OSKKeysDispatch - Ctrl+Alt+=/-/0 dispatch to OSK height,
// not to layout-equalize (same KeyEqual must not steal the shortcut).
// spec: U4
func Test_Config_OSKKeysDispatch(t *testing.T) {
	cfg := DefaultConfig()
	reg := cfg.Actions()
	var up, down, reset int
	set := func(id fyneterm.ActionID, fn func()) {
		a := reg.Get(id)
		require.NotNil(t, a, "no action %s", id)
		a.Handler = fn
		a.Enabled = func() bool { return true }
	}
	set(ActionOSKKeysUp, func() { up++ })
	set(ActionOSKKeysDown, func() { down++ })
	set(ActionOSKKeysReset, func() { reset++ })
	// Equalize must NOT be invoked for Ctrl+Alt+=.
	if eq := reg.Get(ActionLayoutEqualize); eq != nil {
		eq.Handler = func() { t.Error("layout-equalize stole Ctrl+Alt+=") }
		eq.Enabled = func() bool { return true }
	}
	cases := []struct {
		key  fyne.KeyName
		mods fyneterm.Modifiers
		want *int
	}{
		{fyne.KeyEqual, fyneterm.Modifiers{Ctrl: true, Alt: true}, &up},
		{fyne.KeyMinus, fyneterm.Modifiers{Ctrl: true, Alt: true}, &down},
		{fyne.Key0, fyneterm.Modifiers{Ctrl: true, Alt: true}, &reset},
	}
	for _, c := range cases {
		before := *c.want
		if !reg.Dispatch(c.key, c.mods) {
			t.Fatalf("%v+%v not dispatched", c.mods, c.key)
		}
		if *c.want != before+1 {
			t.Fatalf("%v+%v did not invoke OSK action", c.mods, c.key)
		}
	}
}

// EOF: "osk_toggle_test.go"
