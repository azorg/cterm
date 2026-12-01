// File: "migrate_json_test.go"

package yconf

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Test_MigrateJSON: миграция JSON - заданные значения НЕ заменяются
// значениями из cfg, недостающие ключи добавляются (значения по
// умолчанию), неизвестные ключи и числовые литералы сохраняются.
func Test_MigrateJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.json")
	old := []byte(`{
  "profile": "epc",
  "port": 7502,
  "net": {
    "mode": "remote",
    "timeout": 1e+09
  },
  "old-unknown-key": {"a": 1.50}
}
`)
	if err := os.WriteFile(path, old, 0o600); err != nil {
		t.Fatal(err)
	}
	conf := migDefaults()
	if err := Migrate(conf, path, false); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	got := readMig(t, path)
	text := string(got)

	// 1. Заданные значения на месте, в том числе числа дословно.
	var m map[string]any
	if err := json.Unmarshal(got, &m); err != nil {
		t.Fatalf("merged JSON: %v\n%s", err, got)
	}
	if m["profile"] != "epc" {
		t.Fatalf("existing value replaced: %v", m["profile"])
	}
	if asInt(m["port"]) != 7502 {
		t.Fatalf("existing port replaced: %v", m["port"])
	}
	net, _ := m["net"].(map[string]any)
	if net["mode"] != "remote" {
		t.Fatalf("nested value replaced: %v", net)
	}
	if !strings.Contains(text, "1e+09") {
		t.Fatalf("numeric literal lost:\n%s", text)
	}
	unknown, _ := m["old-unknown-key"].(map[string]any)
	if unknown == nil || unknown["a"] != 1.5 {
		t.Fatalf("unknown key lost: %v", m["old-unknown-key"])
	}
	if !strings.Contains(text, "1.50") {
		t.Fatalf("number literal in unknown key lost:\n%s", text)
	}

	// 2. Недостающие ключи добавлены из cfg.
	tls, _ := net["tls"].(map[string]any)
	if tls == nil || tls["enabled"] != false || tls["cert"] != "" {
		t.Fatalf("nested section not added: %v", net)
	}
	events, _ := m["events"].(map[string]any)
	if events == nil || events["msg"] != "msg" {
		t.Fatalf("map defaults not added: %v", m["events"])
	}
	if _, ok := m["empty"]; !ok {
		t.Fatalf("empty list not added (it changes nothing)")
	}
	if _, ok := m["rules"]; ok {
		t.Fatalf("non-empty list must not be added: %v", m["rules"])
	}

	// 3. Права и идемпотентность.
	if fi, err := os.Stat(path); err != nil {
		t.Fatal(err)
	} else if fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %04o, want 0600", fi.Mode().Perm())
	}
	if err := Migrate(conf, path, false); err != nil {
		t.Fatalf("second Migrate: %v", err)
	}
	if again := readMig(t, path); !bytes.Equal(got, again) {
		t.Fatalf("second Migrate changed the file")
	}
}

// Test_MigrateJSONBad: битый JSON / корень не объект - ошибка, файл
// не меняется.
func Test_MigrateJSONBad(t *testing.T) {
	cases := map[string]string{
		"broken":   `{"a": }`,
		"array":    `[1, 2]`,
		"scalar":   `42`,
		"null":     `null`,
		"empty-[]": `[]`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "conf.json")
			if err := os.WriteFile(path, []byte(body),
				0o600); err != nil {
				t.Fatal(err)
			}
			if err := Migrate(migDefaults(), path, false); err == nil {
				t.Fatalf("want error for %s", name)
			}
			if got := string(readMig(t, path)); got != body {
				t.Fatalf("file changed: %s", got)
			}
		})
	}
}

// Test_MigrateJSONDefaultsMarshalError: дефолты нельзя сериализовать -
// ошибка, файл не меняется.
func Test_MigrateJSONDefaultsMarshalError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.json")
	body := `{"profile":"epc"}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(make(chan int), path, false); err == nil {
		t.Fatalf("channel defaults: want error")
	}
	if got := string(readMig(t, path)); got != body {
		t.Fatalf("file changed: %s", got)
	}
}

// Test_MigrateJSONNullRoot: корень null - это не объект.
func Test_MigrateJSONNullRoot(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.json")
	if err := os.WriteFile(path, []byte("null"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(migDefaults(), path, false); err == nil {
		t.Fatalf("null root: want error")
	}
}

// Test_MigrateJSONInternals: защитные ветки разбора JSON.
func Test_MigrateJSONInternals(t *testing.T) {
	if _, ok := jsonObject(json.RawMessage("{bad")); ok {
		t.Fatalf("jsonObject(bad) = true")
	}
	if isEmptyJSONArray(json.RawMessage("[bad")) {
		t.Fatalf("isEmptyJSONArray(bad) = true")
	}
	// Пропуск непустого массива во вложенной секции и несовпадение
	// типов (в файле скаляр, в дефолтах - секция).
	dst := map[string]json.RawMessage{
		"net":  json.RawMessage(`{"mode":"remote"}`),
		"port": json.RawMessage(`7502`),
	}
	def := map[string]json.RawMessage{
		"net":   json.RawMessage(`{"mode":"none","rules":["a"]}`),
		"port":  json.RawMessage(`{"oops":true}`),
		"rules": json.RawMessage(`["a"]`),
	}
	added, skipped := mergeJSONMaps(dst, def)
	if added != 0 {
		t.Fatalf("added = %d, want 0", added)
	}
	if len(skipped) != 2 {
		t.Fatalf("skipped = %v, want 2 items", skipped)
	}
}

// EOF: "migrate_json_test.go"
