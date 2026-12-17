// File: "audit_ct_test.go"
// Регресс-тесты по аудиту cterm (AUD-CT-01, AUD-CT-04).

package fyneterm

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

func Test_TrimTitle_Sanitizes(t *testing.T) {
	in := "bad\x1b[31m\ntitle\r\x07\x7f\u0085 ok"
	got := trimTitle(in)
	for _, bad := range []string{"\x1b", "\n", "\r", "\x07", "\x7f", "\u0085"} {
		require.False(t, strings.Contains(got, bad),
			"trimTitle left %q in %q", bad, got)
	}
	require.True(t, strings.Contains(got, "ok"))
	// Длина ограничена 64 рунами.
	long := strings.Repeat("я", 100)
	require.Equal(t, 64, len([]rune(trimTitle(long))))
}

func Test_LookTool_NoPATH(t *testing.T) {
	dir := t.TempDir()
	tool := filepath.Join(dir, "mytool")
	require.NoError(t, os.WriteFile(tool, []byte("#!/bin/sh\n"), 0o700))
	stubToolDirs(t, dir)

	got, err := lookTool("mytool")
	require.NoError(t, err)
	require.Equal(t, tool, got)

	// Абсолютный путь проверяется напрямую.
	got, err = lookTool(tool)
	require.NoError(t, err)
	require.Equal(t, tool, got)

	// В PATH есть, в системных каталогах (toolSearchDirs) нет — не найден.
	pathDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(pathDir, "evil"),
		[]byte("#!/bin/sh\n"), 0o700))
	t.Setenv("PATH", pathDir)
	if _, err := lookTool("evil"); err == nil {
		t.Fatal("lookTool used PATH")
	}
}
