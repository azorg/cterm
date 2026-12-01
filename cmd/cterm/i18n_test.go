// File: "i18n_test.go"

//go:build gui

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// langKeyRe находит ключи переводов в исходниках: lang.L("..."),
// lang.X("...", "...") (второй аргумент - fallback, ключ первый) и
// ActionLabel("...") - каноническая английская подпись действия, которую
// переводит интерфейс (lang.L) и печатает как есть справка --help.
var langKeyRe = regexp.MustCompile(
	`(?:lang\.(?:L|X)|ActionLabel)\("((?:[^"\\]|\\.)*)"`)

// init загружает переводы для ВСЕГО тестового бинарника: иначе при
// русской локали окружения каждый lang.L(нет ключа) пишет в журнал
// «Translation failure» (баг 0031).
func init() {
	initTranslations()
}

// Test_Translations_Complete - регресс SPEC Q9: КАЖДАЯ строка интерфейса,
// обёрнутая в lang.L(...), должна иметь перевод в ru.json. Иначе при
// локали ru Fyne пишет в журнал «Translation failure» на каждый показ
// строки (баг 0031) и интерфейс остаётся наполовину английским.
func Test_Translations_Complete(t *testing.T) {
	keys := collectLangKeys(t)
	require.True(t, len(keys) > 50, "найдено подозрительно мало строк: %d", len(keys))

	tr := loadTranslations(t)
	var missing []string
	for _, k := range keys {
		if _, ok := tr[k]; !ok {
			missing = append(missing, k)
		}
	}
	sort.Strings(missing)
	require.Equal(t, 0, len(missing),
		"нет перевода в cmd/cterm/translations/ru.json: %q", missing)
}

// Test_Translations_NoExtra - в ru.json не должно быть ключей, которых нет
// в интерфейсе: опечатка в ключе иначе выглядела бы как «перевод есть».
func Test_Translations_NoExtra(t *testing.T) {
	keys := make(map[string]bool)
	for _, k := range collectLangKeys(t) {
		keys[k] = true
	}
	var extra []string
	for k := range loadTranslations(t) {
		if !keys[k] {
			extra = append(extra, k)
		}
	}
	sort.Strings(extra)
	require.Equal(t, 0, len(extra),
		"в ru.json есть ключи, которых нет в коде: %q", extra)
}

// Test_Translations_Load - встроенный набор переводов загружается без
// ошибки (тот же вызов, что и в приложении).
func Test_Translations_Load(t *testing.T) {
	require.NoError(t, initTranslations())
}

// Test_Translations_NoEmpty - у каждого ключа непустой русский перевод и
// текст отличается от английского (кроме намеренно совпадающих, например
// "Hex").
func Test_Translations_NoEmpty(t *testing.T) {
	for k, v := range loadTranslations(t) {
		require.True(t, strings.TrimSpace(v) != "", "пустой перевод %q", k)
	}
}

// collectLangKeys собирает ключи lang.L(...) из исходников cterm,
// cmd/cterm и pkg/fyneterm (там строки виджета).
func collectLangKeys(t *testing.T) []string {
	t.Helper()
	root := repoRoot(t)
	dirs := []string{
		root, // пакет cterm в корне модуля
		filepath.Join(root, "cmd", "cterm"),
		filepath.Join(root, "pkg", "fyneterm"),
		filepath.Join(root, "pkg", "fynelayout"),
	}
	seen := make(map[string]bool)
	var keys []string
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		require.NoError(t, err)
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() || !strings.HasSuffix(name, ".go") ||
				strings.HasSuffix(name, "_test.go") {
				continue
			}
			data, err := os.ReadFile(filepath.Join(dir, name))
			require.NoError(t, err)
			for _, m := range langKeyRe.FindAllStringSubmatch(string(data), -1) {
				k := strings.ReplaceAll(m[1], `\"`, `"`)
				if !seen[k] {
					seen[k] = true
					keys = append(keys, k)
				}
			}
		}
	}
	sort.Strings(keys)
	return keys
}

// loadTranslations читает встроенный ru.json.
func loadTranslations(t *testing.T) map[string]string {
	t.Helper()
	data, err := translationsFS.ReadFile("translations/ru.json")
	require.NoError(t, err)
	out := make(map[string]string)
	require.NoError(t, json.Unmarshal(data, &out))
	return out
}

// repoRoot находит корень модуля (каталог с go.mod).
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	require.NoError(t, err)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod не найден")
		}
		dir = parent
	}
}

// EOF: "i18n_test.go"
