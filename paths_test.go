// File: "paths_test.go"

package cterm

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_Paths_Platform - пути конфигурации, состояния и тем зависят от
// платформы (SPEC X4): на Linux/BSD - XDG, на Windows - %APPDATA%/
// %LOCALAPPDATA%, на macOS - Application Support.
// spec: C1
func Test_Paths_Platform(t *testing.T) {
	// Явные переменные важнее платформы: скрипты и тесты работают всюду.
	t.Setenv("CTERM_CONFIG", "/tmp/explicit/cterm.yaml")
	require.Equal(t, filepath.FromSlash("/tmp/explicit/cterm.yaml"),
		DefaultConfigPath())
	t.Setenv("CTERM_CONFIG", "")
	t.Setenv("CTERM_STATE", "/tmp/explicit/window.yaml")
	require.Equal(t, filepath.FromSlash("/tmp/explicit/window.yaml"), StatePath())
	t.Setenv("CTERM_STATE", "")

	cfg := configDir()
	require.True(t, cfg != "", "каталог конфигурации определён")
	require.True(t, strings.HasSuffix(cfg, AppName),
		"каталог конфигурации заканчивается именем приложения: %q", cfg)
	require.Equal(t, filepath.Join(cfg, AppName+".yaml"), DefaultConfigPath())
	require.Equal(t, filepath.Join(cfg, "themes"), ThemeDir())

	st := stateDir()
	require.True(t, st != "", "каталог состояния определён")
	require.Equal(t, filepath.Join(st, "window.yaml"), StatePath())

	dirs := ConfigDirs()
	require.True(t, len(dirs) > 0)
	require.Equal(t, cfg, dirs[0], "первый каталог поиска - пользовательский")

	switch runtime.GOOS {
	case "windows":
		// %APPDATA%\cterm, состояние - %LOCALAPPDATA%\cterm.
		require.True(t, strings.HasSuffix(strings.ToLower(cfg),
			strings.ToLower(filepath.Join("AppData", "Roaming", AppName))) ||
			strings.Contains(strings.ToLower(cfg), "appdata"),
			"конфигурация в AppData: %q", cfg)
		require.False(t, strings.Contains(st, "/etc"),
			"состояние не в /etc: %q", st)
	case "darwin":
		require.Contains(t, cfg, "Application Support",
			"конфигурация в Application Support: %q", cfg)
		require.Contains(t, st, "Application Support",
			"состояние в Application Support: %q", st)
	default:
		// Linux/BSD: XDG (или ~/.config, ~/.local/state) и /etc/cterm.
		require.Contains(t, dirs, filepath.Join("/etc", AppName),
			"системный каталог конфигурации")
		if dir := os.Getenv("XDG_STATE_HOME"); dir != "" {
			require.Equal(t, filepath.Join(dir, AppName), st)
		} else {
			require.Contains(t, st, filepath.Join(".local", "state"))
		}
	}
}

// EOF: "paths_test.go"
