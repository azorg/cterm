// File: "usage_test.go"

package cterm

import (
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// Test_Usage_Paths сверяет пути справки с выбором файла при запуске (0250).
func Test_Usage_Paths(t *testing.T) {
	dir := t.TempDir()
	other := t.TempDir()
	t.Setenv("CTERM_CONFIG", "")
	t.Setenv("CTERM_CONFIG_FILE", "chosen.yaml")
	t.Setenv("CTERM_CONFIG_DIRS", dir+","+other)
	path := filepath.Join(other, "chosen.yaml")
	require.NoError(t, os.WriteFile(path, nil, os.ModePerm))

	help := func(args ...string) string {
		t.Helper()
		// Полная справка может не поместиться в буфер канала.
		out, err := os.CreateTemp(dir, "help")
		require.NoError(t, err)
		old := os.Stdout
		defer func() { os.Stdout = old }()
		os.Stdout = out
		_, err = Setup(args)
		require.NoError(t, out.Close())
		require.ErrorIs(t, err, flag.ErrHelp)
		data, err := os.ReadFile(out.Name())
		require.NoError(t, err)
		return string(data)
	}
	full := help("--help")
	require.Contains(t, full, "  config        "+path+"\n")
	require.Contains(t, full, "  config dirs   "+dir+"\n  config dirs   "+other+"\n")
	for _, text := range []string{full, help("-h")} {
		require.Contains(t, text, "(default "+defaultThemeDir()+")")
	}
	full = help("--config-file=explicit.yaml", "--help", "--config-dir", dir, "--theme-dir", other)
	require.Contains(t, full, "  config        "+filepath.Join(dir, "explicit.yaml")+"\n")
	require.Contains(t, full, "  themes        "+other+"\n")
	explicit := filepath.Join(dir, "direct.yaml")
	require.Contains(t, help("-c", explicit, "--help", "--", "-c", "ignored"), "  config        "+explicit+"\n")
}

// EOF: "usage_test.go"
