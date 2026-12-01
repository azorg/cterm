// File: "interrupt_test.go"

//go:build gui

package main

import (
	"io"
	"testing"

	"fyne.io/fyne/v2"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// intrSession - минимальный сеанс для проверки Ctrl+C.
type intrSession struct{ written []byte }

func (s *intrSession) Read([]byte) (int, error) { return 0, io.EOF }
func (s *intrSession) Write(p []byte) (int, error) {
	s.written = append(s.written, p...)
	return len(p), nil
}
func (s *intrSession) Close() error          { return nil }
func (s *intrSession) Resize(int, int) error { return nil }
func (s *intrSession) Wait() error           { return nil }

// Test_GlobalInterruptHandler - регресс бага 0180: при фокусе на OSK /
// кнопке (не Shortcutable) Ctrl+C через canvas должен отправлять 0x03
// активному терминалу; при открытых настройках/справке - не трогать.
func Test_GlobalInterruptHandler(t *testing.T) {
	term, err := vt.New(20, 5)
	require.NoError(t, err)
	tw, err := fyneterm.NewTerminal(fyneterm.Config{Terminal: term})
	require.NoError(t, err)
	sess := &intrSession{}
	tw.SetSession(sess)

	// Это делает fyne для focused OSK (не Shortcutable): ShortcutCopy
	// уходит canvas, а не терминалу.
	h := globalInterruptHandler(func() *fyneterm.Terminal { return tw },
		func() bool { return false })
	h(&fyne.ShortcutCopy{})
	require.Equal(t, "\x03", string(sess.written),
		"Ctrl+C вне терминала - SIGINT")

	// Настройки/справка открыты: Ctrl+C не должен уходить под overlay.
	sess.written = nil
	hOverlay := globalInterruptHandler(func() *fyneterm.Terminal { return tw },
		func() bool { return true })
	hOverlay(&fyne.ShortcutCopy{})
	require.Equal(t, "", string(sess.written),
		"под overlay Ctrl+C принадлежит его полям")
}

// EOF: "interrupt_test.go"
