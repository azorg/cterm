// File: "keysym_test.go"

package fyneterm

import (
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_KeysymRune - перевод keysym X11 в символ (баг 0227): по нему
// Meta-сочетание получает символ РАСКЛАДКИ (на русской Shift+7 - "?"),
// а не аппаратный код клавиши.
func Test_KeysymRune(t *testing.T) {
	cases := []struct {
		name string
		ks   uint64
		want rune
		ok   bool
	}{
		{"ASCII 7", '7', '7', true},
		{"ASCII ?", '?', '?', true},
		{"ASCII &", '&', '&', true},
		{"Latin-1 (é)", 0xe9, 'é', true},
		{"Cyrillic_ef (ф)", 0x6c6, 'ф', true},
		{"Cyrillic_a (а)", 0x6c1, 'а', true},
		{"Cyrillic_ya (я)", 0x6d1, 'я', true},
		{"Cyrillic_A (А)", 0x6e1, 'А', true},
		{"Cyrillic_YA (Я)", 0x6f1, 'Я', true},
		{"Cyrillic_io (ё)", 0x6a3, 'ё', true},
		{"Cyrillic_HARDSIGN (Ъ)", 0x6ff, 'Ъ', true},
		{"Unicode-keysym (ф)", 0x1000000 | 0x444, 'ф', true},
		{"стрелка влево", 0xff51, 0, false},
		{"F5", 0xffc2, 0, false},
		{"dead acute", 0xfe51, 0, false},
		{"пусто", 0, 0, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := keysymRune(c.ks)
			require.Equal(t, c.ok, ok)
			if c.ok {
				require.Equal(t, string(c.want), string(got))
			}
		})
	}
}

// EOF: "keysym_test.go"
