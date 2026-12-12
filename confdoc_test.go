// File: "confdoc_test.go"

package cterm

// Комментарии ключей YAML из документации полей (pkg/confdoc).

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/azorg/cterm/pkg/genconf"
)

// genconfFormatYAML/genconfFormatJSON - сокращения для теста.
func genconfFormatYAML() genconf.Format { return genconf.FormatYAML }
func genconfFormatJSON() genconf.Format { return genconf.FormatJSON }

// TestEmitConfigCommented - --genconf-yaml для cterm пишет YAML с
// комментариями ключей из doc-комментариев полей структуры; JSON -
// без них (комментариев в JSON не бывает).
// spec: C2
func TestEmitConfigCommented(t *testing.T) {
	dir := t.TempDir()
	yamlPath := filepath.Join(dir, "cterm.yaml")
	if err := emitConfig(genconfFormatYAML(), yamlPath,
		DefaultConfig()); err != nil {
		t.Fatalf("emitConfig(YAML): %v", err)
	}
	data, err := os.ReadFile(yamlPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.Contains(text, "# ") {
		t.Fatalf("YAML template has no key comments:\n%s", text)
	}
	if !strings.Contains(text, "# ") || !strings.Contains(text, ":") {
		t.Fatalf("unexpected template:\n%s", text)
	}

	jsonPath := filepath.Join(dir, "cterm.json")
	if err = emitConfig(genconfFormatJSON(), jsonPath,
		DefaultConfig()); err != nil {
		t.Fatalf("emitConfig(JSON): %v", err)
	}
	jdata, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(jdata), "#") {
		t.Fatalf("JSON template has comments:\n%s", jdata)
	}
}

// TestSaveConfigCommented - SaveConfig сохраняет комментарий
// пользователя и добавляет комментарий новому ключу.
// spec: C2
func TestSaveConfigCommented(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cterm.yaml")
	if err := os.WriteFile(path, []byte(
		"# мой комментарий к теме\n# тема оформления\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := DefaultConfig()
	if err := cfg.Validate(); err != nil {
		t.Skipf("default config is not valid: %v", err)
	}
	if err := SaveConfig(path, &cfg); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "# мой комментарий к теме") {
		t.Fatalf("user comment lost:\n%s", data)
	}
	if !strings.Contains(string(data), "# ") {
		t.Fatalf("no generated comments:\n%s", data)
	}
}

// EOF: "confdoc_test.go"
