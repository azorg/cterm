// File: "session_options_windows_test.go"

//go:build windows

package fyneterm

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"

	"golang.org/x/sys/windows"
)

func Test_PrepareWindowsPTY_Command(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Рабочая папка")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "test shell.exe")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("COMSPEC", path)
	t.Setenv("PATH", dir)
	args := []string{"", "Привет мир", `a"b`, `two words\`, "&"}
	for _, name := range []string{"", path, `.\test shell.exe`, "test shell.exe"} {
		opts := PTYOptions{Command: name, Dir: dir, Args: args, Rows: math.MaxInt16}
		exe, command, cwd, env, size, err := prepareWindowsPTY(opts)
		if err != nil {
			t.Fatalf("command %q: %v", name, err)
		}
		if exe != path || !filepath.IsAbs(exe) || cwd != dir || env != nil || size.X != 80 || size.Y != math.MaxInt16 {
			t.Fatalf("command %q: exe=%q dir=%q inherited=%t size=%v", name, exe, cwd, env == nil, size)
		}
		argv, err := windows.DecomposeCommandLine(command)
		if err != nil || !slices.Equal(argv, append([]string{path}, args...)) {
			t.Fatalf("command %q: argv=%q err=%v", name, argv, err)
		}
	}
}

func Test_PrepareWindowsPTY_Defaults(t *testing.T) {
	t.Setenv("COMSPEC", "")
	system, err := windows.GetSystemDirectory()
	if err != nil {
		t.Fatal(err)
	}
	exe, _, dir, env, size, err := prepareWindowsPTY(PTYOptions{})
	if err != nil || exe != filepath.Join(system, "cmd.exe") || dir != "" || env != nil || size.X != 80 || size.Y != 24 {
		t.Fatalf("exe=%q dir=%q inherited=%t size=%v err=%v", exe, dir, env == nil, size, err)
	}
}

func Test_PrepareWindowsPTY_Environment(t *testing.T) {
	t.Setenv("CTERM_INHERITED", "yes")
	input := []string{"z=🍀=я", "term=old", "Colorterm=old", "a=old", "A=", `=C:=C:\tmp`}
	original := slices.Clone(input)
	block, err := windowsPTYEnvironment(input, "")
	want := original[len(original)-1] + "\x00A=\x00COLORTERM=truecolor\x00TERM=xterm-256color\x00z=🍀=я\x00\x00"
	if err != nil || !slices.Equal(block, utf16.Encode([]rune(want))) || !slices.Equal(input, original) {
		t.Fatalf("unexpected explicit block: %q err=%v", utf16.Decode(block), err)
	}
	block, err = windowsPTYEnvironment([]string{}, "vt100")
	if err != nil || string(utf16.Decode(block)) != "COLORTERM=truecolor\x00TERM=vt100\x00\x00" {
		t.Fatalf("unexpected empty environment: %q err=%v", utf16.Decode(block), err)
	}
	block, err = windowsPTYEnvironment(nil, "vt100")
	got := "\x00" + string(utf16.Decode(block))
	if err != nil || !strings.Contains(got, "\x00CTERM_INHERITED=yes\x00") || !strings.Contains(got, "\x00TERM=vt100\x00") {
		t.Fatalf("missing inherited variable or TERM: %v", err)
	}
}

func Test_PrepareWindowsPTY_Invalid(t *testing.T) {
	path, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("COMSPEC", path)
	missing := filepath.Join(t.TempDir(), "missing.exe")
	for _, opts := range []PTYOptions{
		{Command: missing}, {Command: "bad\x00.exe"}, {Dir: missing}, {Dir: path},
		{Args: []string{"bad\x00arg"}}, {Term: "x\x00y"},
		{Env: []string{"NO_VALUE"}}, {Env: []string{"A=x\x00B=y"}},
	} {
		if _, _, _, _, _, err := prepareWindowsPTY(opts); err == nil {
			t.Errorf("accepted invalid options: %+v", opts)
		}
	}
	for _, opts := range []PTYOptions{{Cols: -1}, {Rows: -1}, {Cols: math.MaxInt16 + 1}, {Rows: math.MaxInt16 + 1}} {
		if _, _, _, _, _, err := prepareWindowsPTY(opts); !errors.Is(err, ErrBadSize) {
			t.Errorf("size %dx%d: got %v, want ErrBadSize", opts.Cols, opts.Rows, err)
		}
	}
}

// EOF: "session_options_windows_test.go"
