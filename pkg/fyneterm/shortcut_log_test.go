// File: "shortcut_log_test.go"

package fyneterm

import (
	"bytes"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/xlog"
)

// fakeShortcut - неизвестный терминалу тип fyne.Shortcut (как будто Fyne
// добавил новое стандартное сочетание в очередной версии).
type fakeShortcut struct{}

func (fakeShortcut) ShortcutName() string { return "FakeFuture" }

// Test_Terminal_UnknownShortcutLogged - U-104: неизвестный shortcut не
// теряется молча - в debug-журнал пишется тип и имя (баг 0232: так
// бесшумно пропали Ctrl+Z/Ctrl+Y). В PTY при этом ничего не уходит.
func Test_Terminal_UnknownShortcutLogged(t *testing.T) {
	var buf bytes.Buffer
	log := xlog.NewWithWriter(xlog.Config{Level: "debug",
		Format: "text"}, &buf)
	cfg := selectionConfig()
	cfg.Log = log
	w, sess := newTestTerminal(t, 20, 4, cfg)
	sess.reset()

	w.TypedShortcut(fakeShortcut{})
	require.Equal(t, 0, len(sess.Written()),
		"неизвестный shortcut не должен уходить программе")
	out := buf.String()
	require.Contains(t, out, "unhandled fyne shortcut",
		"должен быть debug-лог: %q", out)
	require.Contains(t, out, "FakeFuture", "в логе - имя сочетания: %q", out)
}

// EOF: "shortcut_log_test.go"
