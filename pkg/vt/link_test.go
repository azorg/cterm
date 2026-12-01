// File: "link_test.go"

// TERM-03: гиперссылки OSC 8 - клетки несут URL для Ctrl+клика.
package vt

import (
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_VT_LinkAt - ссылка ставится на клетки, снимается и не остаётся на
// перезаписанных клетках.
func Test_VT_LinkAt(t *testing.T) {
	term, err := New(20, 3)
	require.NoError(t, err)
	require.Equal(t, "", term.LinkAt(0, 0))

	// OSC 8: начало ссылки, текст, конец.
	_, err = term.Write([]byte("\x1b]8;;https://example.com\x07link" +
		"\x1b]8;;\x07 plain"))
	require.NoError(t, err)
	require.Equal(t, "https://example.com", term.LinkAt(0, 0))
	require.Equal(t, "https://example.com", term.LinkAt(3, 0))
	require.Equal(t, "", term.LinkAt(5, 0), "после конца ссылки - пусто")

	// Перезапись клетки стирает ссылку.
	_, err = term.Write([]byte("\r\x1b[K"))
	require.NoError(t, err)
	require.Equal(t, "", term.LinkAt(0, 0))

	// Пустые координаты и неверные значения не паникуют.
	require.Equal(t, "", term.LinkAt(-1, 0))
	require.Equal(t, "", term.LinkAt(0, -1))
	require.Equal(t, "", term.LinkAt(1000, 1000))
}

// Test_VT_LinkOSC8_ST - закрывающая последовательность двумя способами
// (BEL и ST) снимает ссылку.
func Test_VT_LinkOSC8ST(t *testing.T) {
	term, err := New(20, 2)
	require.NoError(t, err)
	_, err = term.Write([]byte("\x1b]8;;https://a.example\x1b\\AB" +
		"\x1b]8;;\x1b\\C"))
	require.NoError(t, err)
	require.Equal(t, "https://a.example", term.LinkAt(0, 0))
	require.Equal(t, "https://a.example", term.LinkAt(1, 0))
	require.Equal(t, "", term.LinkAt(2, 0))
}

// EOF: "link_test.go"
