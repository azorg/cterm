// File: "binding_test.go"

package fyneterm

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_ParseBinding проверяет разбор строк сочетаний (SPEC I9).
func Test_ParseBinding(t *testing.T) {
	cases := []struct {
		in   string
		key  fyne.KeyName
		mods Modifiers
	}{
		{"Ctrl+Shift+C", fyne.KeyC, Modifiers{Ctrl: true, Shift: true}},
		{"ctrl+shift+c", fyne.KeyC, Modifiers{Ctrl: true, Shift: true}},
		{"Control+C", fyne.KeyC, Modifiers{Ctrl: true}},
		{"C", fyne.KeyC, Modifiers{}},
		{"Shift+PageUp", fyne.KeyPageUp, Modifiers{Shift: true}},
		{"PgUp", fyne.KeyPageUp, Modifiers{}},
		{"Ctrl+0", fyne.Key0, Modifiers{Ctrl: true}},
		{"Ctrl+plus", fyne.KeyEqual, Modifiers{Ctrl: true}},
		{"Ctrl+equal", fyne.KeyEqual, Modifiers{Ctrl: true}},
		{"Ctrl+minus", fyne.KeyMinus, Modifiers{Ctrl: true}},
		{"Ctrl+Shift+:", fyne.KeySemicolon, Modifiers{Ctrl: true, Shift: true}},
		{"Ctrl+Shift+colon", fyne.KeySemicolon, Modifiers{Ctrl: true, Shift: true}},
		{"Alt+Enter", fyne.KeyReturn, Modifiers{Alt: true}},
		{"Super+Left", fyne.KeyLeft, Modifiers{Super: true}},
		{"Win+Up", fyne.KeyUp, Modifiers{Super: true}},
		{"Cmd+Down", fyne.KeyDown, Modifiers{Super: true}},
		{"Command+Right", fyne.KeyRight, Modifiers{Super: true}},
		{"Super+Ctrl+Left", fyne.KeyLeft, Modifiers{Ctrl: true, Super: true}},
		{"F11", fyne.KeyF11, Modifiers{}},
		{"Meta+1", fyne.Key1, Modifiers{Alt: true}},
	}
	for _, c := range cases {
		t.Run(c.in, func(t *testing.T) {
			b, err := ParseBinding(c.in)
			require.NoError(t, err)
			require.Equal(t, c.key, b.Key)
			require.Equal(t, c.mods, b.Mods)
		})
	}
	// ":" - каноническая запись Shift+";" (устойчива к обратному разбору).
	b, err := ParseBinding("Ctrl+Shift+:")
	require.NoError(t, err)
	require.Equal(t, "Ctrl+Shift+;", b.String())
}

// Test_ParseBinding_Bad проверяет отказ на некорректных сочетаниях.
func Test_ParseBinding_Bad(t *testing.T) {
	for _, in := range []string{"", "Ctrl+", "Ctrl+NoSuchKey", "Shift+Ctrl",
		"Ctrl+C+Shift", "Super", "Win"} {
		t.Run(in, func(t *testing.T) {
			_, err := ParseBinding(in)
			require.ErrorIs(t, err, ErrBadBinding)
		})
	}
}

// Test_Binding_String проверяет каноническую запись.
func Test_Binding_String(t *testing.T) {
	b, _ := ParseBinding("Ctrl+Shift+C")
	require.Equal(t, "Ctrl+Shift+C", b.String())

	b, _ = ParseBinding("Shift+PageUp")
	require.Equal(t, "Shift+PageUp", b.String())

	b, _ = ParseBinding("Ctrl+0")
	require.Equal(t, "Ctrl+0", b.String())

	// Win/Cmd - синонимы Super, каноническая запись - Super+.
	b, _ = ParseBinding("Win+Left")
	require.Equal(t, "Super+Left", b.String())
	b, _ = ParseBinding("Ctrl+Command+Left")
	require.Equal(t, "Ctrl+Super+Left", b.String())
}

// Test_Keybindings_Default проверяет умолчания (SPEC I10): привычные для
// Linux-терминалов Ctrl+plus/Ctrl+minus/Ctrl+0.
func Test_Keybindings_Default(t *testing.T) {
	kb := DefaultKeybindings()

	has := func(list []Binding, key fyne.KeyName, mods Modifiers) bool {
		for _, b := range list {
			if b.Key == key && b.Mods == mods {
				return true
			}
		}
		return false
	}

	require.True(t, has(kb.ZoomIn, fyne.KeyEqual, Modifiers{Ctrl: true}))
	require.True(t, has(kb.ZoomOut, fyne.KeyMinus, Modifiers{Ctrl: true}))
	require.True(t, has(kb.ZoomReset, fyne.Key0, Modifiers{Ctrl: true}))
	require.True(t, has(kb.Copy, fyne.KeyC, Modifiers{Ctrl: true, Shift: true}))
	require.True(t, has(kb.Paste, fyne.KeyV, Modifiers{Ctrl: true, Shift: true}))
	require.True(t, has(kb.ScrollUp, fyne.KeyPageUp, Modifiers{Shift: true}))

	// Строковое представление содержит все действия.
	s := kb.String()
	for _, name := range []string{"zoom-in", "zoom-out", "zoom-reset", "copy",
		"paste", "select-all", "clear", "scroll-up"} {
		require.Contains(t, s, name)
	}
}

// Test_Keybindings_Match проверяет сопоставление нажатий.
func Test_Keybindings_Match(t *testing.T) {
	// "Ctrl++" требует Shift на многих раскладках, поэтому Ctrl+= и
	// Ctrl+Shift+= должны совпадать.
	b, _ := ParseBinding("Ctrl+plus")
	require.True(t, b.Matches(fyne.KeyEqual, Modifiers{Ctrl: true}))
	require.True(t, b.Matches(fyne.KeyEqual, Modifiers{Ctrl: true, Shift: true}))
	require.False(t, b.Matches(fyne.KeyEqual, Modifiers{}))

	// Ctrl+A и Ctrl+Shift+A - разные сочетания.
	c, _ := ParseBinding("Ctrl+Shift+A")
	require.True(t, c.Matches(fyne.KeyA, Modifiers{Ctrl: true, Shift: true}))
	require.False(t, c.Matches(fyne.KeyA, Modifiers{Ctrl: true}))

	// Super+Left не должен совпадать с Left/Alt+Left: Alt+стрелки
	// остаются программе (pi/vim/readline, решение 16.19).
	s, _ := ParseBinding("Super+Left")
	require.True(t, s.Matches(fyne.KeyLeft, Modifiers{Super: true}))
	require.False(t, s.Matches(fyne.KeyLeft, Modifiers{}))
	require.False(t, s.Matches(fyne.KeyLeft, Modifiers{Alt: true}))
}

// Test_ParseBindings проверяет разбор списка (nil и пустые строки).
func Test_ParseBindings(t *testing.T) {
	list, err := ParseBindings([]string{"Ctrl+C", "", "Ctrl+V"})
	require.NoError(t, err)
	require.Equal(t, 2, len(list))

	list, err = ParseBindings(nil)
	require.NoError(t, err)
	require.Equal(t, 0, len(list))

	_, err = ParseBindings([]string{"Ctrl+NoSuchKey"})
	require.ErrorIs(t, err, ErrBadBinding)
}

// Test_NewBinding - сборка сочетания из нажатия (SPEC U2 п.7): результат
// совпадает с разбором строки, модификаторы и «неименуемые» клавиши
// отвергаются.
func Test_NewBinding(t *testing.T) {
	cases := []struct {
		key  fyne.KeyName
		mods Modifiers
		want string
	}{
		{fyne.KeyC, Modifiers{Ctrl: true, Shift: true}, "Ctrl+Shift+C"},
		{fyne.KeyPageUp, Modifiers{Ctrl: true}, "Ctrl+PageUp"},
		{fyne.KeyF11, Modifiers{}, "F11"},
		{fyne.KeyEqual, Modifiers{Ctrl: true}, "Ctrl+Equal"},
		{fyne.KeyTab, Modifiers{Ctrl: true, Shift: true}, "Ctrl+Shift+Tab"},
		{fyne.KeyReturn, Modifiers{Alt: true}, "Alt+Enter"},
		{fyne.KeyLeft, Modifiers{Super: true}, "Super+Left"},
		{fyne.Key0, Modifiers{Ctrl: true}, "Ctrl+0"},
		{fyne.KeySpace, Modifiers{}, "Space"},
		{fyne.KeyName(":"), Modifiers{Ctrl: true}, "Ctrl+Shift+;"},
	}
	for _, c := range cases {
		b, err := NewBinding(c.key, c.mods)
		require.NoError(t, err, "%q", c.want)
		require.Equal(t, c.want, b.String())

		// Обратный разбор даёт то же сочетание (иначе оно не сохранится
		// в cterm.yaml).
		back, err := ParseBinding(b.String())
		require.NoError(t, err)
		require.Equal(t, b, back)
	}

	// Ошибки: пустая клавиша, модификатор, клавиша без имени в
	// конфигурации.
	_, err := NewBinding("", Modifiers{})
	require.ErrorIs(t, err, ErrBadBinding)
	for _, k := range []fyne.KeyName{desktop.KeyControlLeft,
		desktop.KeyAltRight, desktop.KeyShiftLeft,
		desktop.KeySuperLeft} {
		_, err = NewBinding(k, Modifiers{Ctrl: true})
		require.ErrorIs(t, err, ErrBadBinding, "клавиша %q", k)
	}
	_, err = NewBinding(fyne.KeyName("SomeUnnamedKey"), Modifiers{})
	require.ErrorIs(t, err, ErrBadBinding)
}

// EOF: "binding_test.go"
