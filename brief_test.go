// File: "brief_test.go"

package cterm

// Проверки «справки» scripts/brief.sh - счёт пунктов TODO.md.
//
// Повод (D-05, ai-rnd §5.14/§5.14a): TODO стал очередью работ, а не
// архивом; открытым считается не только "[ ]" (в планах), но и "[~]"
// (в работе) и "[!]" (заблокировано), а закрытые "[x]"/"[-]" в файле не
// хранятся. До правки справка считала только "[ ]" и показывала "TODO: 0"
// при живых заблокированных пунктах - агент начинал сессию с ложной
// картины "работ нет".
// spec: Q1

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// briefTodo - TODO.md с пятью статусами: три открытых, два закрытых.
const briefTodo = "# TODO\n" +
	"\n" +
	"[ ] CT-0001  в планах;\n" +
	"[~] CT-0002  в работе;\n" +
	"[!] CT-0003  заблокировано;\n" +
	"[x] CT-0004  сделано;\n" +
	"[-] CT-0005  отменено;\n"

// Test_Brief_TodoCount - справка считает открытыми `[ ]`, `[~]` и `[!]`,
// закрытые не считает и отдельно показывает число заблокированных.
func Test_Brief_TodoCount(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash недоступен")
	}
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "TODO.md"),
		[]byte(briefTodo), 0o600))

	cmd := exec.Command("bash", filepath.Join("scripts", "brief.sh"), dir)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "brief.sh: %s", strings.TrimSpace(string(out)))
	text := string(out)

	open := strings.Count(briefTodo, "\n[ ]") +
		strings.Count(briefTodo, "\n[~]") +
		strings.Count(briefTodo, "\n[!]")
	blocked := strings.Count(briefTodo, "\n[!]")
	require.Contains(t, text, "TODO: "+strconv.Itoa(open),
		"открытых: %d, вывод: %s", open, text)
	require.Contains(t, text, "заблокировано: "+strconv.Itoa(blocked),
		"заблокированных: %d, вывод: %s", blocked, text)
	require.NotContains(t, text, "CT-0004", "закрытый пункт не попадает в справку")
	require.NotContains(t, text, "CT-0005", "отменённый пункт не попадает в справку")
}

// Test_Brief_NoTodo - без TODO.md справка не падает и сообщает ноль.
// spec: Q1
func Test_Brief_NoTodo(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash недоступен")
	}
	cmd := exec.Command("bash", filepath.Join("scripts", "brief.sh"), t.TempDir())
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "brief.sh: %s", strings.TrimSpace(string(out)))
	require.Contains(t, string(out), "TODO: 0")
}
