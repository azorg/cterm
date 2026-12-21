// File: "keys_test.go"

package fyneterm

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_EncodeKey_Printable проверяет печатные символы и модификаторы.
func Test_EncodeKey_Printable(t *testing.T) {
	cases := []struct {
		name string
		ev   KeyEvent
		want string
	}{
		{"простой символ", KeyEvent{Rune: 'a'}, "a"},
		{"кириллица", KeyEvent{Rune: 'Я'}, "Я"},
		{"Ctrl+C", KeyEvent{Rune: 'c', Mod: Modifiers{Ctrl: true}}, "\x03"},
		{"Ctrl+A", KeyEvent{Rune: 'a', Mod: Modifiers{Ctrl: true}}, "\x01"},
		{"Ctrl+Z", KeyEvent{Rune: 'z', Mod: Modifiers{Ctrl: true}}, "\x1a"},
		{"Ctrl+[", KeyEvent{Rune: '[', Mod: Modifiers{Ctrl: true}}, "\x1b"},
		{"Ctrl+@", KeyEvent{Rune: '@', Mod: Modifiers{Ctrl: true}}, "\x00"},
		{"Ctrl+2", KeyEvent{Rune: '2', Mod: Modifiers{Ctrl: true}}, "\x00"},
		{"Ctrl+?", KeyEvent{Rune: '?', Mod: Modifiers{Ctrl: true}}, "\x7f"},
		{"Alt+a", KeyEvent{Rune: 'a', Mod: Modifiers{Alt: true}}, "\x1ba"},
		{"Alt+Ctrl+a", KeyEvent{Rune: 'a', Mod: Modifiers{Alt: true, Ctrl: true}}, "\x1b\x01"},
		{"Shift+a", KeyEvent{Rune: 'a', Mod: Modifiers{Shift: true}}, "a"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.want, string(EncodeKey(c.ev)))
		})
	}
}

// Test_EncodeKey_Special проверяет служебные клавиши.
func Test_EncodeKey_Special(t *testing.T) {
	cases := []struct {
		name string
		ev   KeyEvent
		want string
	}{
		{"Enter", KeyEvent{Name: fyne.KeyReturn}, "\r"},
		{"Backspace", KeyEvent{Name: fyne.KeyBackspace}, "\x7f"},
		{"Tab", KeyEvent{Name: fyne.KeyTab}, "\t"},
		// Shift+Tab - обратный переход (CBT), а не тот же TAB: Fyne
		// отдаёт Tab терминалу (AcceptsTab), поэтому программе нужен
		// правильный код (баг 0016).
		{"Shift+Tab", KeyEvent{Name: fyne.KeyTab, Mod: Modifiers{Shift: true}}, "\x1b[Z"},
		{"Esc", KeyEvent{Name: fyne.KeyEscape}, "\x1b"},
		{"Up", KeyEvent{Name: fyne.KeyUp}, "\x1b[A"},
		{"Down", KeyEvent{Name: fyne.KeyDown}, "\x1b[B"},
		{"Right", KeyEvent{Name: fyne.KeyRight}, "\x1b[C"},
		{"Left", KeyEvent{Name: fyne.KeyLeft}, "\x1b[D"},
		{"Home", KeyEvent{Name: fyne.KeyHome}, "\x1b[H"},
		{"End", KeyEvent{Name: fyne.KeyEnd}, "\x1b[F"},
		{"PgUp", KeyEvent{Name: fyne.KeyPageUp}, "\x1b[5~"},
		{"PgDn", KeyEvent{Name: fyne.KeyPageDown}, "\x1b[6~"},
		{"Ins", KeyEvent{Name: fyne.KeyInsert}, "\x1b[2~"},
		{"Del", KeyEvent{Name: fyne.KeyDelete}, "\x1b[3~"},
		{"F1", KeyEvent{Name: fyne.KeyF1}, "\x1bOP"},
		{"F5", KeyEvent{Name: fyne.KeyF5}, "\x1b[15~"},
		{"F12", KeyEvent{Name: fyne.KeyF12}, "\x1b[24~"},
		// Прикладной режим (DECCKM).
		{"Up app", KeyEvent{Name: fyne.KeyUp, AppCursor: true}, "\x1bOA"},
		{"Home app", KeyEvent{Name: fyne.KeyHome, AppCursor: true}, "\x1bOH"},
		// Модифицированные последовательности.
		{"Ctrl+Up", KeyEvent{Name: fyne.KeyUp, Mod: Modifiers{Ctrl: true}}, "\x1b[1;5A"},
		{"Shift+Up", KeyEvent{Name: fyne.KeyUp, Mod: Modifiers{Shift: true}}, "\x1b[1;2A"},
		{"Alt+Left", KeyEvent{Name: fyne.KeyLeft, Mod: Modifiers{Alt: true}}, "\x1b[1;3D"},
		{"Del mod", KeyEvent{Name: fyne.KeyDelete, Mod: Modifiers{Ctrl: true}}, "\x1b[3;5~"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.want, string(EncodeKey(c.ev)))
		})
	}

	// Неизвестная клавиша - пустой результат.
	require.Equal(t, 0, len(EncodeKey(KeyEvent{Name: "no-such-key"})))
	require.Equal(t, 0, len(EncodeKey(KeyEvent{})))
}

// Test_ModifyParam проверяет вычисление параметра модификаторов.
func Test_ModifyParam(t *testing.T) {
	require.Equal(t, 0, modifyParam(Modifiers{}))
	require.Equal(t, 2, modifyParam(Modifiers{Shift: true}))
	require.Equal(t, 3, modifyParam(Modifiers{Alt: true}))
	require.Equal(t, 5, modifyParam(Modifiers{Ctrl: true}))
	require.Equal(t, 8, modifyParam(Modifiers{Ctrl: true, Alt: true, Shift: true}))
}

// Test_EncodeKey_ShiftedSymbols проверяет перевод знаков по Shift
// (баг 0224): Fyne присылает Alt+Shift+/ как KeySlash ("/") + Shift, и
// без перевода в mc уходил ESC "/" (alt-slash) вместо ESC "?"
// (alt-question - «Поиск файла»).
func Test_EncodeKey_ShiftedSymbols(t *testing.T) {
	cases := []struct {
		name string
		ev   KeyEvent
		want string
	}{
		{"Alt+Shift+/ = ESC ? (alt-question в mc)",
			KeyEvent{Rune: '/', Mod: Modifiers{Alt: true, Shift: true}}, "\x1b?"},
		{"Alt+/ без Shift (alt-slash)",
			KeyEvent{Rune: '/', Mod: Modifiers{Alt: true}}, "\x1b/"},
		{"Ctrl+Alt+/ = ESC + Ctrl+/ (xterm)",
			KeyEvent{Rune: '/', Mod: Modifiers{Alt: true, Ctrl: true}}, "\x1b\x1f"},
		{"Ctrl+Shift+/ = Ctrl+/ (Shift снят)",
			KeyEvent{Rune: '/', Mod: Modifiers{Ctrl: true, Shift: true}}, "\x1f"},
		{"Alt+Shift+1 = ESC !",
			KeyEvent{Rune: '1', Mod: Modifiers{Alt: true, Shift: true}}, "\x1b!"},
		{"Alt+Shift+- = ESC _",
			KeyEvent{Rune: '-', Mod: Modifiers{Alt: true, Shift: true}}, "\x1b_"},
		{"Alt+Shift+= = ESC +",
			KeyEvent{Rune: '=', Mod: Modifiers{Alt: true, Shift: true}}, "\x1b+"},
		{"Alt+Shift+[ = ESC {",
			KeyEvent{Rune: '[', Mod: Modifiers{Alt: true, Shift: true}}, "\x1b{"},
		{"Alt+Shift+; = ESC :",
			KeyEvent{Rune: ';', Mod: Modifiers{Alt: true, Shift: true}}, "\x1b:"},
		{"Alt+Shift+\\ = ESC |",
			KeyEvent{Rune: '\\', Mod: Modifiers{Alt: true, Shift: true}}, "\x1b|"},
		{"Shift+знак, уже шифрованный раскладкой",
			KeyEvent{Rune: '?', Mod: Modifiers{Alt: true, Shift: true}}, "\x1b?"},
		{"Shift+буква не меняется",
			KeyEvent{Rune: 'a', Mod: Modifiers{Shift: true}}, "a"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.want, string(EncodeKey(c.ev)))
		})
	}
}

// Test_ShortcutBytes_ShiftedSymbol проверяет ПУТЬ FYNE: Alt+Shift+/
// приходит как desktop.CustomShortcut с KeyName = KeySlash ("/") и
// модификаторами Alt|Shift, а не как TypedRune.
func Test_ShortcutBytes_ShiftedSymbol(t *testing.T) {
	b := shortcutBytes(&desktop.CustomShortcut{KeyName: fyne.KeySlash,
		Modifier: fyne.KeyModifierAlt | fyne.KeyModifierShift})
	require.Equal(t, "\x1b?", string(b))

	// Без Shift - обычный alt-slash.
	b = shortcutBytes(&desktop.CustomShortcut{KeyName: fyne.KeySlash,
		Modifier: fyne.KeyModifierAlt})
	require.Equal(t, "\x1b/", string(b))
}

// Test_Terminal_RuneKeepsShiftIrrelevant проверяет, что TypedRune
// передаёт символ БЕЗ пересчёта по Shift: символ уже пришёл от раскладки,
// иначе «Shift+цифра» с цифрового блока становилась бы знаком (баг 0224).
func Test_Terminal_RuneKeepsShiftIrrelevant(t *testing.T) {
	w, sess := newTestTerminal(t, 40, 6, DefaultConfig())
	w.mods = Modifiers{Shift: true}
	w.TypedRune('1')
	require.Equal(t, "1", string(sess.Written()))

	sess.reset()
	w.TypedRune('?')
	require.Equal(t, "?", string(sess.Written()))
}

// Test_EncodeKey_Backspace - код Backspace настраивается (0x7f xterm /
// 0x08 VT100), модификаторы его не меняют (SPEC U2 «Совместимость»).
func Test_EncodeKey_Backspace(t *testing.T) {
	require.Equal(t, "\x7f", string(EncodeKey(KeyEvent{Name: fyne.KeyBackspace})))
	require.Equal(t, "\x08", string(EncodeKey(KeyEvent{
		Name: fyne.KeyBackspace, Backspace: 0x08})))
	// Неизвестное значение - умолчание 0x7f.
	require.Equal(t, "\x7f", string(EncodeKey(KeyEvent{
		Name: fyne.KeyBackspace, Backspace: 0x55})))

	// Alt+Backspace = Meta-Backspace: ESC + код (xterm/readline).
	require.Equal(t, "\x1b\x7f", string(EncodeKey(KeyEvent{
		Name: fyne.KeyBackspace, Mod: Modifiers{Alt: true}})))
	require.Equal(t, "\x1b\x08", string(EncodeKey(KeyEvent{
		Name: fyne.KeyBackspace, Mod: Modifiers{Alt: true}, Backspace: 0x08})))
}

// Test_EncodeKey_Space - пробел равен печатному символу при любой
// комбинации модификаторов (как в xterm): Ctrl+Space = NUL 0x00,
// Alt+Space = ESC + пробел, Shift+Space = пробел (баг 0231).
//
// До исправления пробел искали в plainKeys, и модификаторы у имени
// клавиши терялись: Ctrl+Space уходил пробелом, а не NUL (readline:
// set-mark).
func Test_EncodeKey_Space(t *testing.T) {
	cases := []struct {
		name string
		mod  Modifiers
		want string
	}{
		{"пробел", Modifiers{}, " "},
		{"Shift+пробел", Modifiers{Shift: true}, " "},
		{"Ctrl+пробел = NUL", Modifiers{Ctrl: true}, "\x00"},
		{"Alt+пробел = ESC + пробел", Modifiers{Alt: true}, "\x1b "},
		{"Ctrl+Alt+пробел = ESC NUL",
			Modifiers{Ctrl: true, Alt: true}, "\x1b\x00"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.want,
				string(EncodeKey(KeyEvent{Name: fyne.KeySpace, Mod: c.mod})))
			// Имя клавиши и символ кодируются одинаково - правило одно.
			require.Equal(t, c.want,
				string(EncodeKey(KeyEvent{Rune: ' ', Mod: c.mod})))
		})
	}
}

// Test_EncodeKey_MetaNamedKeys - Meta (Alt) для клавиш без формы CSI
// даёт ESC-префикс, как в xterm (баг 0227): без него Alt+Tab уходил
// обычным TAB, Alt+Enter - CR, Alt+Esc - ESC, Alt+Space - ничего, а в mc
// это рабочие сочетания (Complete = alt-tab, Find = alt-enter).
func Test_EncodeKey_MetaNamedKeys(t *testing.T) {
	cases := []struct {
		name string
		ev   KeyEvent
		want string
	}{
		{"Alt+Tab", KeyEvent{Name: fyne.KeyTab, Mod: Modifiers{Alt: true}}, "\x1b\t"},
		{"Alt+Shift+Tab", KeyEvent{Name: fyne.KeyTab,
			Mod: Modifiers{Alt: true, Shift: true}}, "\x1b\x1b[Z"},
		{"Alt+Enter", KeyEvent{Name: fyne.KeyEnter, Mod: Modifiers{Alt: true}}, "\x1b\r"},
		{"Alt+Esc", KeyEvent{Name: fyne.KeyEscape, Mod: Modifiers{Alt: true}}, "\x1b\x1b"},
		{"Alt+Space", KeyEvent{Name: fyne.KeySpace, Mod: Modifiers{Alt: true}}, "\x1b "},
		{"Alt+F5", KeyEvent{Name: fyne.KeyF5, Mod: Modifiers{Alt: true}}, "\x1b\x1b[15~"},
		{"Alt+Up (CSI-форма, без двойного ESC)", KeyEvent{Name: fyne.KeyUp,
			Mod: Modifiers{Alt: true}}, "\x1b[1;3A"},
		{"Tab без модификаторов", KeyEvent{Name: fyne.KeyTab}, "\t"},
		{"Shift+Tab", KeyEvent{Name: fyne.KeyTab, Mod: Modifiers{Shift: true}}, "\x1b[Z"},
		{"Ctrl+Tab (не Meta)", KeyEvent{Name: fyne.KeyTab,
			Mod: Modifiers{Ctrl: true}}, "\t"},
		{"Space без модификаторов", KeyEvent{Name: fyne.KeySpace}, " "},
		{"Alt+Space", KeyEvent{Name: fyne.KeySpace, Mod: Modifiers{Alt: true}}, "\x1b "},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.want, string(EncodeKey(c.ev)))
		})
	}
}

// Test_Terminal_MetaUsesLayout - символ Meta-сочетания берётся из
// РАСКЛАДКИ (баг 0227): Fyne даёт только аппаратный код (keyCode), а
// на русской раскладке Shift+7 - это "?"; если раскладку спросить
// нельзя, остаётся таблица US. Ctrl главнее раскладки.
func Test_Terminal_MetaUsesLayout(t *testing.T) {
	w, sess := newTestTerminal(t, 40, 6, DefaultConfig())

	// Тест подменяет источник символа раскладки (как x11WindowRect).
	old := keyRuneLayout
	t.Cleanup(func() { keyRuneLayout = old })
	keyRuneLayout = func(keycode int, shift bool) (rune, bool) {
		if keycode == 61 && shift { // Shift+7 на русской раскладке
			return '?', true
		}
		if keycode == 38 { // Alt+ф (не-US буква: имя клавиши пустое)
			return 'ф', true
		}
		return 0, false
	}

	// Нажатие клавиши запоминает keyCode (его даёт KeyDown).
	w.KeyDown(&fyne.KeyEvent{Name: fyne.KeyName("7"),
		Physical: fyne.HardwareKey{ScanCode: 61}})
	w.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyName("7"),
		Modifier: fyne.KeyModifierAlt | fyne.KeyModifierShift})
	require.Equal(t, "\x1b?", string(sess.Written()))

	// Не-US буква: имя клавиши Fyne не знает (KeyUnknown), символ даёт раскладка.
	sess.reset()
	w.KeyDown(&fyne.KeyEvent{Name: fyne.KeyUnknown,
		Physical: fyne.HardwareKey{ScanCode: 38}})
	w.TypedShortcut(&desktop.CustomShortcut{Modifier: fyne.KeyModifierAlt})
	require.Equal(t, "\x1b\xd1\x84", string(sess.Written())) // ESC + UTF-8 "ф"

	// Раскладка недоступна - прежний путь (таблица US).
	sess.reset()
	w.KeyDown(&fyne.KeyEvent{Name: fyne.KeySlash,
		Physical: fyne.HardwareKey{ScanCode: 10}})
	w.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeySlash,
		Modifier: fyne.KeyModifierAlt | fyne.KeyModifierShift})
	require.Equal(t, "\x1b?", string(sess.Written()))

	// Ctrl главнее раскладки: Ctrl+Alt+/ = ESC 0x1f (как в xterm).
	sess.reset()
	w.KeyDown(&fyne.KeyEvent{Name: fyne.KeySlash,
		Physical: fyne.HardwareKey{ScanCode: 61}})
	w.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeySlash,
		Modifier: fyne.KeyModifierAlt | fyne.KeyModifierControl})
	require.Equal(t, "\x1b\x1f", string(sess.Written()))
}

// Test_EncodeKey_SuperIsLocal - Super-сочетания (Win/Command) - локальные
// действия приложения/WM и не кодируются в терминальные последовательности
// (SPEC 16.21): иначе Super+1 после действия печатал бы «1» программе.
func Test_EncodeKey_SuperIsLocal(t *testing.T) {
	for _, ev := range []KeyEvent{
		{Rune: '1', Mod: Modifiers{Super: true}},
		{Name: fyne.KeyLeft, Mod: Modifiers{Super: true}},
		{Name: fyne.KeySpace, Mod: Modifiers{Super: true}},
		{Rune: '1', Mod: Modifiers{Super: true, Shift: true}},
	} {
		require.Equal(t, 0, len(EncodeKey(ev)),
			"Super-событие %+v не должно давать байтов программе", ev)
	}
}

// EOF: "keys_test.go"
