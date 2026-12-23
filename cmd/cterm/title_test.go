// File: "title_test.go"

//go:build gui

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/azorg/cterm"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/proc"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// Test_ComposeTitle - заголовок окна (SPEC U9d): режимы app+program
// (умолчание), app, program; пустая программа не оставляет окно без имени,
// дубль префикса не появляется.
func Test_ComposeTitle(t *testing.T) {
	base := "cterm"
	prog := "user@epc:~/work"
	require.Equal(t, "cterm - user@epc:~/work",
		composeTitle(base, prog, cterm.TitleModeAppProgram))
	require.Equal(t, "cterm", composeTitle(base, prog, cterm.TitleModeApp))
	require.Equal(t, "user@epc:~/work",
		composeTitle(base, prog, cterm.TitleModeProgram))

	// Паритет с xfce4-terminal (U-7a): before/replace/after/off.
	require.Equal(t, "user@epc:~/work - cterm",
		composeTitle(base, prog, cterm.TitleModeBefore))
	require.Equal(t, "user@epc:~/work - cterm",
		composeTitle(base, prog, "before"))
	require.Equal(t, "user@epc:~/work", composeTitle(base, prog, "replace"))
	require.Equal(t, "cterm - user@epc:~/work",
		composeTitle(base, prog, "after"))
	require.Equal(t, "cterm", composeTitle(base, prog, "off"))
	// Составной заголовок не дублируется и в режиме before.
	require.Equal(t, "user@epc - cterm",
		composeTitle(base, "user@epc - cterm", cterm.TitleModeBefore))

	// Программа молчит - базовый заголовок в любом режиме.
	for _, mode := range []string{cterm.TitleModeAppProgram, cterm.TitleModeApp,
		cterm.TitleModeProgram, cterm.TitleModeBefore, "before", "off"} {
		require.Equal(t, "cterm", composeTitle(base, "", mode))
	}
	// Программа уже прислала составной заголовок - не дублируем.
	require.Equal(t, "cterm - vim main.go",
		composeTitle(base, "cterm - vim main.go",
			cterm.TitleModeAppProgram))
	// Нет базы - всё равно осмысленно.
	require.Equal(t, "cterm", composeTitle("", "", cterm.TitleModeAppProgram))
}

// Test_ShortenHome - «~» в заголовке вместо домашнего каталога.
func Test_ShortenHome(t *testing.T) {
	home, err := os.UserHomeDir()
	require.NoError(t, err)
	require.Equal(t, "~", shortenHome(home))
	require.Equal(t, "~/work", shortenHome(filepath.Join(home, "work")))
	require.Equal(t, "/tmp", shortenHome("/tmp"))
	require.Equal(t, "", shortenHome(""))
}

// Test_ProgramTitleFallback - программа не прислала OSC 0/2: «программная»
// часть заголовка собирается как «user@host: dir» (как xfce4-terminal).
func Test_ProgramTitleFallback(t *testing.T) {
	term, err := vt.New(20, 5)
	require.NoError(t, err)
	w, err := fyneterm.NewTerminal(fyneterm.Config{Terminal: term})
	require.NoError(t, err)
	// Без сеанса ProcInfo может быть недоступен - проверяем, что функция
	// не паникует и даёт строку без мусора.
	got := programTitle(w)
	require.False(t, strings.Contains(got, "%!"), "нет мусора: %q", got)
	require.Equal(t, "", programTitle(nil))
}

// titleProcSession - заглушка ProcessSession для заголовка (без pty).
type titleProcSession struct {
	fyneterm.Session
	info proc.Info
}

// ProcInfo отдаёт заготовленные сведения о foreground-процессе.
func (s titleProcSession) ProcInfo() (proc.Info, error) { return s.info, nil }

// Test_ProcTitleFallback_LogicalDir - регресс бага 0242: запасной
// заголовок «user@host: dir» показывает логический каталог из OSC 7
// (симлинк), сверенный с физическим cwd процесса, а не /proc-путь.
func Test_ProcTitleFallback_LogicalDir(t *testing.T) {
	real := t.TempDir()
	link := filepath.Join(t.TempDir(), "work")
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("symlink: %v", err)
	}
	term, err := vt.New(40, 5)
	require.NoError(t, err)
	w, err := fyneterm.NewTerminal(fyneterm.Config{Terminal: term})
	require.NoError(t, err)
	sess := titleProcSession{
		Session: fyneterm.NewPipeSession(40, 5),
		info:    proc.Info{Name: "bash", Dir: real},
	}
	t.Cleanup(func() { _ = sess.Close() })
	w.SetSession(sess)
	_, err = w.Terminal().Write([]byte("\x1b]7;file://host" + link + "\x1b\\"))
	require.NoError(t, err)
	got := procTitleFallback(w)
	require.True(t, strings.HasSuffix(got, ": "+link),
		"в заголовке логический каталог: %q", got)

	// OSC 7 расходится с физическим cwd - берётся физический (fail-safe).
	other := t.TempDir()
	_, err = w.Terminal().Write([]byte("\x1b]7;file://host" + other + "\x1b\\"))
	require.NoError(t, err)
	got = procTitleFallback(w)
	require.True(t, strings.HasSuffix(got, ": "+real),
		"чужой OSC 7 не попадает в заголовок: %q", got)
}

// EOF: "title_test.go"
