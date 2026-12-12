// File: "nocomments_test.go"

package cterm

// Проверки --no-comments: шаблон (--genconf*), действующая
// конфигурация (--showconf) и действия над файлом (--mkconf,
// --updateconf) без комментариев ключей из документации полей;
// комментарии пользователя в существующем файле сохраняются.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_Action_NoComments - --genconf-yaml/--mkconf/--updateconf с
// --no-comments дают YAML без комментариев.
// spec: Q2
func Test_Action_NoComments(t *testing.T) {
	dir := t.TempDir()

	yamlPath := filepath.Join(dir, "out.yaml")
	fl, cfg := parse(t, "--genconf-yaml="+yamlPath, "--no-comments")
	done, err := fl.Action(&cfg, filepath.Join(dir, "cfg.yaml"))
	require.NoError(t, err)
	require.True(t, done)
	data, err := os.ReadFile(yamlPath)
	require.NoError(t, err)
	require.Contains(t, string(data), "scrollback:")
	require.False(t, strings.Contains(string(data), "#"),
		"--genconf-yaml --no-comments produced comments")

	// --mkconf: новый файл без комментариев.
	mkPath := filepath.Join(dir, "make.yaml")
	fl, cfg = parse(t, "--mkconf", "--no-comments")
	done, err = fl.Action(&cfg, mkPath)
	require.NoError(t, err)
	require.True(t, done)
	data, err = os.ReadFile(mkPath)
	require.NoError(t, err)
	require.False(t, strings.Contains(string(data), "#"),
		"--mkconf --no-comments produced comments")

	// --updateconf: комментарий пользователя сохранён, новых нет.
	upPath := filepath.Join(dir, "update.yaml")
	require.NoError(t, os.WriteFile(upPath,
		[]byte("# мой комментарий\nscrollback: 500\n"), 0o600))
	fl, cfg = parse(t, "--updateconf", "--no-comments")
	done, err = fl.Action(&cfg, upPath)
	require.NoError(t, err)
	require.True(t, done)
	data, err = os.ReadFile(upPath)
	require.NoError(t, err)
	require.Contains(t, string(data), "# мой комментарий")
	var heads int
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "#") {
			heads++
		}
	}
	require.Equal(t, 1, heads, "only the user comment must remain")
}

// Test_Action_NoCommentsDefaultOn - без флага комментарии есть (не
// сломано поведение по умолчанию).
// spec: Q2
func Test_Action_NoCommentsDefaultOn(t *testing.T) {
	dir := t.TempDir()
	yamlPath := filepath.Join(dir, "out.yaml")
	fl, cfg := parse(t, "--genconf-yaml="+yamlPath)
	done, err := fl.Action(&cfg, filepath.Join(dir, "cfg.yaml"))
	require.NoError(t, err)
	require.True(t, done)
	data, err := os.ReadFile(yamlPath)
	require.NoError(t, err)
	require.True(t, strings.Contains(string(data), "#"),
		"default --genconf-yaml has no comments")
}

// EOF: "nocomments_test.go"
