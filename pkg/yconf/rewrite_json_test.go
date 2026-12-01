// File: "rewrite_json_test.go"

package yconf

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Test_RewriteJSON: значения заменяются/добавляются, неизвестные ключи
// сохраняются, повторный прогон - no-op.
func Test_RewriteJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.json")
	old := []byte(`{"profile":"epc","port":7502,` +
		`"net":{"mode":"remote","timeout":1e+09},` +
		`"old":1}`)
	if err := os.WriteFile(path, old, 0o600); err != nil {
		t.Fatal(err)
	}
	conf := migDefaults()
	conf.Profile = "alice"
	conf.Port = 7400
	conf.Net.Mode = "none"
	if err := Rewrite(conf, path, false); err != nil {
		t.Fatalf("Rewrite: %v", err)
	}
	data := readMig(t, path)
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("JSON: %v\n%s", err, data)
	}
	if m["profile"] != "alice" || asInt(m["port"]) != 7400 {
		t.Fatalf("values not replaced: %v", m)
	}
	net, _ := m["net"].(map[string]any)
	if net["mode"] != "none" {
		t.Fatalf("nested value not replaced: %v", net)
	}
	if asInt(m["old"]) != 1 {
		t.Fatalf("unknown key lost: %v", m["old"])
	}
	rules, _ := m["rules"].([]any)
	if len(rules) != 2 {
		t.Fatalf("new list not added: %v", m["rules"])
	}
	if _, ok := m["events"]; !ok {
		t.Fatalf("new section not added: %v", m)
	}
	// Идемпотентность.
	if err := Rewrite(conf, path, false); err != nil {
		t.Fatalf("second Rewrite: %v", err)
	}
	if again := readMig(t, path); string(again) != string(data) {
		t.Fatalf("second Rewrite changed the file")
	}
}

// EOF: "rewrite_json_test.go"
