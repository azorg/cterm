// File: "title_chain_test.go"

package fyneterm

import (
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// Test_NewTerminal_PreservesTitleCallback - регресс бага 0242: обработчик
// Title, поставленный приложением до создания виджета (заголовок окна),
// не теряется: OSC 0/2 доходит и до виджета, и до прежнего обработчика.
func Test_NewTerminal_PreservesTitleCallback(t *testing.T) {
	term, err := vt.New(20, 5)
	require.NoError(t, err)
	var got string
	term.SetCallbacks(vt.Callbacks{Title: func(s string) { got = s }})
	w, err := NewTerminal(Config{Terminal: term})
	require.NoError(t, err)
	_, err = term.Write([]byte("\x1b]0;HELLO\x07"))
	require.NoError(t, err)
	require.Equal(t, "HELLO", w.LastOSCTitle())
	require.Equal(t, "HELLO", got, "прежний обработчик заголовка потерян")
}

// EOF: "title_chain_test.go"
