// File: "harness_test.go"

package cterm

// Проверки самих e2e-стендов (harness/*.sh) - без X-сервера и без
// графики: синтаксис скриптов, вычисление корня модуля и отсутствие
// маркеров файлов (стандарт: у скриптов маркеров нет).
//
// Причина появления (баг 0025): стенды перенесены из проекта-
// предшественника, где лежали в <корень>/cterm/harness, и вычисляли корень
// как "$here/../.." - в модуле это КАТАЛОГ ВЫШЕ корня. Все стенды молча
// уходили в "skip: нет …/bin/cterm" и годами ничего не проверяли.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// harnessScripts возвращает пути всех стендов harness/*.sh.
func harnessScripts(t *testing.T) []string {
	t.Helper()
	dir := "harness"
	entries, err := os.ReadDir(dir)
	require.NoError(t, err, "каталог harness читается")
	var out []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sh") {
			continue
		}
		out = append(out, filepath.Join(dir, e.Name()))
	}
	require.NotNil(t, out, "в harness есть стенды")
	require.True(t, len(out) > 0, "в harness есть стенды")
	return out
}

// Test_Harness_Syntax - каждый стенд разбирается bash без ошибок: иначе
// полный прогон падает на середине, а не на проверке.
// spec: Q1
func Test_Harness_Syntax(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash недоступен")
	}
	for _, path := range harnessScripts(t) {
		cmd := exec.Command("bash", "-n", path)
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, "%s: %s", path, strings.TrimSpace(string(out)))
	}
}

// Test_Harness_Root - корень модуля в стендах вычисляется от каталога
// harness (родитель), а не от раскладки предшественника ("../..").
//
// Проверяется вычислением: строка объявления корня выполняется в bash, и
// результат обязан совпасть с каталогом модуля.
// spec: Q1
func Test_Harness_Root(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash недоступен")
	}
	want, err := filepath.Abs(".")
	require.NoError(t, err)

	for _, path := range harnessScripts(t) {
		data, err := os.ReadFile(path)
		require.NoError(t, err)
		text := string(data)

		// Раскладка предшественника: корень модуля на уровень выше.
		require.NotContains(t, text, `"$here/../.."`,
			"%s: корень вычисляется как каталог выше модуля", path)
		require.NotContains(t, text, `"$(dirname "$0")/../.."`,
			"%s: корень вычисляется как каталог выше модуля", path)

		// Строка объявления корня: root="$(cd "$here/.." && pwd)" или
		// ROOT=$(cd "$(dirname "$0")/.." && pwd).
		var decl string
		for _, line := range strings.Split(text, "\n") {
			if strings.HasPrefix(line, "root=") ||
				strings.HasPrefix(line, "ROOT=") {
				decl = line
				break
			}
		}
		require.NotEqual(t, "", decl, "%s: нет объявления корня", path)

		// Объявление выполняется из каталога модуля с подменой
		// переменных каталога скрипта: так проверяется именно формула.
		expr := strings.TrimPrefix(decl, "root=")
		expr = strings.TrimPrefix(expr, "ROOT=")
		expr = strings.ReplaceAll(expr, "$here", filepath.Dir(path))
		expr = strings.ReplaceAll(expr, "$(dirname \"$0\")",
			filepath.Dir(path))
		cmd := exec.Command("bash", "-c", "printf '%s' "+expr)
		cmd.Dir = want
		out, err := cmd.Output()
		require.NoError(t, err, "%s: корень не вычисляется", path)
		require.Equal(t, want, strings.TrimSpace(string(out)),
			"%s: корень стенда должен быть каталогом модуля", path)
	}
}

// Test_Harness_NoFileMarkers - у скриптов маркеров файлов нет
// (CODING-STANDARD: маркеры только в исходных текстах).
// spec: Q1
func Test_Harness_NoFileMarkers(t *testing.T) {
	for _, path := range harnessScripts(t) {
		data, err := os.ReadFile(path)
		require.NoError(t, err)
		text := string(data)
		require.NotContains(t, text, `# File: "`,
			"%s: маркер файла в скрипте", path)
		require.NotContains(t, text, `# EOF: "`,
			"%s: маркер конца файла в скрипте", path)
	}
}

// Test_Harness_FreeDisplayBeforeStart - дисплей выбирается из свободных ДО
// запуска Xvfb (AGENTS.md, правило изоляции; harness/README.txt п.2.1).
//
// Причина (баг 0028): стенд запускал Xvfb на первом номере из диапазона и
// пробовал дисплей ПОСЛЕ запуска. Если номер уже занят чужим Xvfb
// (параллельная сессия), проба отвечала ЧУЖИМ сервером, стенд продолжал
// работу на чужом дисплее: поднимал там свой WM и cterm, мешая чужой
// работе. Проверка: каждой строке запуска Xvfb предшествует проба
// xdpyinfo с continue.
// spec: Q1
func Test_Harness_FreeDisplayBeforeStart(t *testing.T) {
	for _, path := range harnessScripts(t) {
		data, err := os.ReadFile(path)
		require.NoError(t, err)
		lines := strings.Split(string(data), "\n")
		for i, line := range lines {
			if !strings.HasPrefix(strings.TrimSpace(line), `Xvfb ":$d"`) {
				continue
			}
			from := i - 6
			if from < 0 {
				from = 0
			}
			before := strings.Join(lines[from:i], "\n")
			require.Contains(t, before, "xdpyinfo",
				"%s:%d: нет пробы свободного дисплея перед Xvfb",
				path, i+1)
			require.Contains(t, before, "continue",
				"%s:%d: занятый дисплей не пропускается", path, i+1)
		}
	}
}
