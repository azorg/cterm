// File: "preview_test.go"

package yconf

// P2.7: предпросмотр миграции (--dry-run) и unified diff (--check).

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestPreviewMigrateYAML - файл не меняется, недостающие ключи видны,
// повторный просмотр даёт 0 добавлений.
func TestPreviewMigrateYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cchat.yaml")
	orig := "sound:\n  enabled: true   # мой комментарий\n"
	if err := os.WriteFile(path, []byte(orig), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	cfg := map[string]any{
		"sound": map[string]any{"enabled": false, "volume": 80},
		"theme": map[string]any{"name": "dark"},
	}
	out, changed, missing, err := PreviewMigrate(cfg, path)
	if err != nil {
		t.Fatalf("PreviewMigrate: %v", err)
	}
	if missing || changed == 0 {
		t.Fatalf("changed=%d missing=%v", changed, missing)
	}
	text := string(out)
	for _, want := range []string{"# мой комментарий",
		"enabled: true", "volume: 80", "name: dark"} {
		if !strings.Contains(text, want) {
			t.Fatalf("preview misses %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "enabled: false") {
		t.Fatalf("preview overrides user value:\n%s", text)
	}
	// Файл на диске не тронут.
	if data, _ := os.ReadFile(path); string(data) != orig {
		t.Fatalf("file changed by preview: %q", data)
	}
	// Повторный просмотр уже полного файла (записываем preview в
	// другой файл, не трогая исходный): 0 добавлений.
	merged := filepath.Join(dir, "merged.yaml")
	if err = os.WriteFile(merged, out, 0o600); err != nil {
		t.Fatalf("write merged: %v", err)
	}
	if _, again, _, perr := PreviewMigrate(cfg, merged); perr != nil ||
		again != 0 {
		t.Fatalf("repeat preview = %d, %v", again, perr)
	}
}

// TestPreviewMigrateMissing - файла нет: preview отдаёт полную
// конфигурацию и признак missing, ничего не создавая.
func TestPreviewMigrateMissing(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cchat.yaml")
	cfg := map[string]any{"log": map[string]any{"level": "info"}}
	out, changed, missing, err := PreviewMigrate(cfg, path)
	if err != nil || !missing || changed == 0 ||
		!strings.Contains(string(out), "level: info") {
		t.Fatalf("preview = %q %d %v %v", out, changed, missing, err)
	}
	if _, err = os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("preview created the file: %v", err)
	}
}

// TestPreviewMigrateJSON - JSON-конфигурация: значения сохраняются.
func TestPreviewMigrateJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cchat.json")
	orig := `{"sound":{"enabled":true}}`
	if err := os.WriteFile(path, []byte(orig), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	cfg := map[string]any{
		"sound": map[string]any{"enabled": false, "volume": 80},
	}
	out, changed, _, err := PreviewMigrate(cfg, path)
	if err != nil || changed == 0 {
		t.Fatalf("preview json = %d, %v", changed, err)
	}
	// JSON переписывается с отступами и алфавитным порядком ключей
	// (порядок в JSON не семантичен): проверяем пары ключ/значение.
	var parsed map[string]any
	if err = json.Unmarshal(out, &parsed); err != nil {
		t.Fatalf("preview json parse: %v\n%s", err, out)
	}
	sound, _ := parsed["sound"].(map[string]any)
	if sound["enabled"] != true || sound["volume"] != float64(80) {
		t.Fatalf("json preview = %s", out)
	}
}

// TestUnifiedDiff - заголовки, добавленные строки, контекст; равные
// файлы - пустой diff.
func TestUnifiedDiff(t *testing.T) {
	old := []byte("a: 1\nb: 2\nc: 3\n")
	next := []byte("a: 1\nb: 2\nc: 3\nd: 4\n")
	diff := UnifiedDiff("cchat.yaml", old, next)
	for _, want := range []string{"--- a/cchat.yaml",
		"+++ b/cchat.yaml", "@@", "+d: 4", " c: 3"} {
		if !strings.Contains(diff, want) {
			t.Fatalf("diff misses %q:\n%s", want, diff)
		}
	}
	if got := UnifiedDiff("x", old, old); got != "" {
		t.Fatalf("equal files diff = %q", got)
	}
	// Удалённая строка.
	diff = UnifiedDiff("x", []byte("a\nb\n"), []byte("a\n"))
	if !strings.Contains(diff, "-b") {
		t.Fatalf("delete diff = %s", diff)
	}
}

// EOF: "preview_test.go"
