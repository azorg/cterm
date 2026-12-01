// File: "rewrite_yaml_test.go"

package yconf

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Test_RewriteYAML: значения приводятся к cfg, комментарии/порядок/
// чужие ключи сохраняются, отсутствующие ключи (включая списки)
// добавляются.
func Test_RewriteYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	old := `# HEAD: файл
profile: epc                 # INLINE: профиль
net:
  # HEAD: режим
  mode: remote               # INLINE: режим
  timeout: 30
old-unknown-key: 1
list:
  - keep-me                  # INLINE: элемент
`
	if err := os.WriteFile(path, []byte(old), 0o640); err != nil {
		t.Fatal(err)
	}
	conf := migDefaults()
	conf.Profile = "alice"   // значение меняется
	conf.Net.Mode = "none"   // вложенное меняется
	conf.Net.TLS.Cert = "/x" // новое вложенное
	if err := Rewrite(conf, path, false); err != nil {
		t.Fatalf("Rewrite: %v", err)
	}
	got := string(readMig(t, path))

	// 1. Комментарии сохранились, inline - на своих строках.
	for _, want := range []string{
		"# HEAD: файл", "# HEAD: режим",
		"# INLINE: профиль", "# INLINE: режим",
		"# INLINE: элемент",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("comment lost: %q\n%s", want, got)
		}
	}
	inline := func(value, comment string) {
		t.Helper()
		for _, line := range strings.Split(got, "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), value) {
				if !strings.Contains(line, comment) {
					t.Fatalf("inline comment moved from %q: %q",
						value, line)
				}
				return
			}
		}
		t.Fatalf("value %q not found:\n%s", value, got)
	}
	inline("profile: alice", "# INLINE: профиль")
	inline("mode: none", "# INLINE: режим")
	// 2. Значения из cfg.
	m := yamlMap(t, []byte(got))
	if m["profile"] != "alice" {
		t.Fatalf("profile = %v, want alice", m["profile"])
	}
	net, _ := m["net"].(map[string]any)
	if net["mode"] != "none" || asInt(net["timeout"]) != 10 {
		t.Fatalf("net values = %v", net)
	}
	tls, _ := net["tls"].(map[string]any)
	if tls["cert"] != "/x" || tls["enabled"] != false {
		t.Fatalf("nested rewrite: %v", tls)
	}
	// 3. Неизвестные ключи и старые списки остались как были.
	if asInt(m["old-unknown-key"]) != 1 {
		t.Fatalf("unknown key lost: %v", m["old-unknown-key"])
	}
	list, _ := m["list"].([]any)
	if len(list) != 1 || list[0] != "keep-me" {
		t.Fatalf("existing list changed: %v", list)
	}
	// 4. Отсутствующие ключи добавлены, включая непустой список
	// (в отличие от Migrate).
	rules, _ := m["rules"].([]any)
	if len(rules) != 2 {
		t.Fatalf("default list not added: %v", m["rules"])
	}
	if _, ok := m["events"]; !ok {
		t.Fatalf("missing section not added: %v", m)
	}
	// 5. Права сохранены, повторный прогон - no-op.
	if fi, err := os.Stat(path); err != nil {
		t.Fatal(err)
	} else if fi.Mode().Perm() != 0o640 {
		t.Fatalf("mode = %04o, want 0640", fi.Mode().Perm())
	}
	before := readMig(t, path)
	if err := Rewrite(conf, path, false); err != nil {
		t.Fatalf("second Rewrite: %v", err)
	}
	if again := readMig(t, path); string(again) != string(before) {
		t.Fatalf("second Rewrite changed the file")
	}
}

// EOF: "rewrite_yaml_test.go"
