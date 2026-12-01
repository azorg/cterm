// File: "paste_test.go"

//go:build gui

package main

import (
	"testing"
	"time"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_PasteActionFor - режимы terminal.unsafe-paste (SPEC U8): allow
// вставляет сразу, block не вставляет, warn спрашивает (кроме
// подавления); неизвестный режим - как warn (fail-closed).
func Test_PasteActionFor(t *testing.T) {
	require.Equal(t, pasteAllow, pasteActionFor("allow", false))
	require.Equal(t, pasteAllow, pasteActionFor("allow", true))
	require.Equal(t, pasteBlock, pasteActionFor("block", false))
	require.Equal(t, pasteBlock, pasteActionFor("block", true))
	require.Equal(t, pasteAsk, pasteActionFor("warn", false))
	require.Equal(t, pasteAllow, pasteActionFor("warn", true))
	require.Equal(t, pasteAsk, pasteActionFor("bogus", false),
		"неизвестный режим - спрашивать (fail-closed)")
}

// Test_UnsafePasteGuard - «Не спрашивать 5/15 минут» и «до перезапуска»
// (SPEC U8): подавление действует до времени/перезапуска, затем диалог
// возвращается.
func Test_UnsafePasteGuard(t *testing.T) {
	var g unsafePasteState
	require.False(t, g.suppressed(), "изначально спрашиваем")

	g.suppressFor(5 * time.Minute)
	require.True(t, g.suppressed())

	// Истёкшее подавление больше не действует и очищается.
	g.mu.Lock()
	g.until = time.Now().Add(-time.Second)
	g.mu.Unlock()
	require.False(t, g.suppressed())

	g.suppressUntilRestart()
	require.True(t, g.suppressed())
	require.True(t, g.suppressed(), "до перезапуска не истекает")

	g.reset()
	require.False(t, g.suppressed())
}
