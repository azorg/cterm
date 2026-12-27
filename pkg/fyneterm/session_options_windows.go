// File: "session_options_windows.go"

//go:build windows

package fyneterm

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/sys/windows"
)

// prepareWindowsPTY готовит параметры CreateProcess без промежуточной оболочки.
func prepareWindowsPTY(opts PTYOptions) (exe, command, dir string, env []uint16, size windows.Coord, err error) {
	const defaultCols, defaultRows = 80, 24
	if opts.Cols == 0 {
		opts.Cols = defaultCols
	}
	if opts.Rows == 0 {
		opts.Rows = defaultRows
	}
	if opts.Cols < 0 || opts.Rows < 0 || opts.Cols > math.MaxInt16 || opts.Rows > math.MaxInt16 {
		err = fmt.Errorf("%w: %dx%d", ErrBadSize, opts.Cols, opts.Rows)
		return
	}
	size = windows.Coord{X: int16(opts.Cols), Y: int16(opts.Rows)}
	if opts.Dir != "" {
		dir, err = filepath.Abs(opts.Dir)
		if err != nil {
			return
		}
		var info os.FileInfo
		info, err = os.Stat(dir)
		if err != nil {
			return
		}
		if !info.IsDir() {
			err = fmt.Errorf("fyneterm: working directory: %w", windows.ERROR_DIRECTORY)
			return
		}
	}
	exe, err = windowsPTYExecutable(opts.Command, dir)
	if err != nil {
		return
	}
	command = windows.ComposeCommandLine(append([]string{exe}, opts.Args...))
	if strings.ContainsRune(command, 0) {
		err = fmt.Errorf("fyneterm: command line: %w", os.ErrInvalid)
		return
	}
	env, err = windowsPTYEnvironment(opts.Env, opts.Term)
	return
}

// windowsPTYExecutable разрешает явный относительный путь от каталога
// процесса, а простое имя ищет в PATH, не обходя защиту exec.ErrDot.
func windowsPTYExecutable(name, dir string) (string, error) {
	if name == "" {
		name = os.Getenv("COMSPEC")
		if name == "" {
			system, err := windows.GetSystemDirectory()
			if err != nil {
				return "", err
			}
			name = filepath.Join(system, "cmd.exe")
		}
	}
	if strings.ContainsAny(name, `\/:`) {
		if dir != "" && !filepath.IsAbs(name) && filepath.VolumeName(name) == "" && !os.IsPathSeparator(name[0]) {
			name = filepath.Join(dir, name)
		}
		path, err := filepath.Abs(name)
		if err != nil {
			return "", err
		}
		name = path
	}
	path, err := exec.LookPath(name)
	if err != nil {
		return "", err
	}
	return filepath.Abs(path)
}

// windowsPTYEnvironment оставляет наследование системе, если нет переопределений.
// В явном блоке имена нечувствительны к регистру, последнее значение побеждает.
func windowsPTYEnvironment(env []string, term string) ([]uint16, error) {
	if env == nil {
		if term == "" {
			return nil, nil
		}
		env = os.Environ()
	}
	if term == "" {
		term = "xterm-256color"
	}
	entries := make(map[string]string, len(env))
	for _, entry := range env {
		// Служебные имена каталогов дисков начинаются с '=' (например, =C:).
		rest, special := strings.CutPrefix(entry, "=")
		name, _, ok := strings.Cut(rest, "=")
		if !ok || name == "" || strings.ContainsRune(entry, 0) {
			return nil, fmt.Errorf("fyneterm: environment entry: %w", os.ErrInvalid)
		}
		if special {
			name = "=" + name
		}
		entries[strings.ToUpper(name)] = entry
	}
	entries["TERM"] = "TERM=" + term
	entries["COLORTERM"] = "COLORTERM=truecolor"
	keys := make([]string, 0, len(entries))
	for key := range entries {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	var block []uint16
	for _, key := range keys {
		value, err := windows.UTF16FromString(entries[key])
		if err != nil {
			return nil, fmt.Errorf("fyneterm: environment: %w", err)
		}
		block = append(block, value...)
	}
	return append(block, 0), nil
}

// EOF: "session_options_windows.go"
