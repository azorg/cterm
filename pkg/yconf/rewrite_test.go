// File: "rewrite_test.go"

package yconf

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/goccy/go-yaml"
	yamlv3 "go.yaml.in/yaml/v3"
)

// Test_RewriteCreatesMissingFile: файла нет - поведение Write.
func Test_RewriteCreatesMissingFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	conf := migDefaults()
	if err := Rewrite(conf, path, false); err != nil {
		t.Fatalf("Rewrite: %v", err)
	}
	want := filepath.Join(dir, "want.yaml")
	if err := Write(conf, want); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(readMig(t, path), readMig(t, want)) {
		t.Fatalf("Rewrite without file differs from Write")
	}
	if fi, err := os.Stat(path); err != nil {
		t.Fatal(err)
	} else if fi.Mode().Perm() != FILE_MODE {
		t.Fatalf("mode = %04o, want %04o", fi.Mode().Perm(),
			FILE_MODE)
	}
}

// Test_RewriteEmptyFile: пустой файл - как отсутствующий.
func Test_RewriteEmptyFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	if err := os.WriteFile(path, []byte("\n\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	conf := migDefaults()
	if err := Rewrite(conf, path, false); err != nil {
		t.Fatalf("Rewrite: %v", err)
	}
	want := filepath.Join(dir, "want.yaml")
	if err := Write(conf, want); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(readMig(t, path), readMig(t, want)) {
		t.Fatalf("empty file must be written like Write")
	}
}

// Test_RewriteBackup: бэкап только по явной опции и = прежний файл.
func Test_RewriteBackup(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	old := "profile: epc\n"
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	conf := migDefaults()
	conf.Profile = "alice"
	if err := Rewrite(conf, path, false); err != nil {
		t.Fatalf("Rewrite: %v", err)
	}
	if _, err := os.Stat(path + ".bak"); err == nil {
		t.Fatalf("backup created without asking")
	}
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Rewrite(conf, path, true); err != nil {
		t.Fatalf("Rewrite(backup): %v", err)
	}
	if got := string(readMig(t, path+".bak")); got != old {
		t.Fatalf("backup = %q, want %q", got, old)
	}
}

// Test_RewriteErrors: битый файл/каталог/пустое имя - ошибка, файл
// не меняется.
func Test_RewriteErrors(t *testing.T) {
	if err := Rewrite(migDefaults(), "", false); !errors.Is(
		err, ErrEmptyFileName) {
		t.Fatalf("empty name: %v", err)
	}
	dir := t.TempDir()
	if err := Rewrite(migDefaults(), dir, false); err == nil {
		t.Fatalf("directory: want error")
	}
	for name, body := range map[string]string{
		"yaml": "a: [\n",
		"json": `{"a":}`,
	} {
		path := filepath.Join(dir, name+"."+name)
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := Rewrite(migDefaults(), path, false); err == nil {
			t.Fatalf("%s: want error", name)
		}
		if got := string(readMig(t, path)); got != body {
			t.Fatalf("%s: file changed: %s", name, got)
		}
	}
}

// Test_RewriteInternals: защитные ветки разбора/сравнения.
func Test_RewriteInternals(t *testing.T) {
	// Несериализуемая конфигурация.
	dir := t.TempDir()
	path := filepath.Join(dir, "c.yaml")
	if err := os.WriteFile(path, []byte("a: 1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Rewrite(make(chan int), path, false); err == nil {
		t.Fatalf("channel config: want error")
	}
	if err := os.WriteFile(filepath.Join(dir, "c.json"),
		[]byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Rewrite(make(chan int), filepath.Join(dir, "c.json"),
		false); err == nil {
		t.Fatalf("channel config (JSON): want error")
	}
	// JSON: корень null.
	if err := os.WriteFile(filepath.Join(dir, "n.json"),
		[]byte("null"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Rewrite(migDefaults(), filepath.Join(dir, "n.json"),
		false); err == nil {
		t.Fatalf("null root: want error")
	}
	// Дефолты не отображение.
	if _, _, err := rewriteYAML([]byte("a: 1\n"),
		[]byte("42\n")); err == nil {
		t.Fatalf("scalar defaults: want error")
	}
	// sameJSON: невалидный JSON с обеих сторон.
	if sameJSON([]byte("{bad"), []byte("{}")) {
		t.Fatalf("sameJSON(bad a) = true")
	}
	if sameJSON([]byte("{}"), []byte("{bad")) {
		t.Fatalf("sameJSON(bad b) = true")
	}
	// sameNode: nil-узлы.
	if !sameNode(nil, nil) || sameNode(nil, &yamlv3.Node{}) {
		t.Fatalf("sameNode(nil) wrong")
	}
	// applyNodes: не-отображения - ничего не делают.
	if n := applyNodes(&yamlv3.Node{Kind: yamlv3.ScalarNode},
		&yamlv3.Node{Kind: yamlv3.MappingNode}); n != 0 {
		t.Fatalf("applyNodes(scalar) = %d", n)
	}
	// applyValue: смена типа и смена тега скаляра.
	curMap := &yamlv3.Node{Kind: yamlv3.MappingNode,
		Content: []*yamlv3.Node{
			{Kind: yamlv3.ScalarNode, Value: "a"},
			{Kind: yamlv3.ScalarNode, Value: "1"},
		}}
	// скаляр -> секция
	if n := applyValue(&yamlv3.Node{Kind: yamlv3.ScalarNode,
		Value: "x"}, curMap); n != 1 {
		t.Fatalf("applyValue(scalar->map) = %d", n)
	}
	// секция -> скаляр (замена поддерева)
	if n := applyValue(curMap, &yamlv3.Node{
		Kind: yamlv3.ScalarNode, Tag: "!!int", Value: "1"}); n != 1 {
		t.Fatalf("applyValue(map->scalar) = %d", n)
	}
	// скаляр, тег меняется (строка -> число): стиль из def.
	cur := &yamlv3.Node{Kind: yamlv3.ScalarNode, Tag: "!!str",
		Value: "1", Style: yamlv3.DoubleQuotedStyle}
	def := &yamlv3.Node{Kind: yamlv3.ScalarNode, Tag: "!!int",
		Value: "1", Style: 0}
	if n := applyValue(cur, def); n != 1 || cur.Value != "1" ||
		cur.Tag != "!!int" || cur.Style != 0 {
		t.Fatalf("applyValue(tag change): n=%d %+v", n, cur)
	}
}

// Test_RewriteNoChanges: файл уже соответствует конфигурации - apply
// возвращает исходные байты без перезаписи (YAML и JSON).
func Test_RewriteNoChanges(t *testing.T) {
	y, err := yaml.Marshal(migDefaults())
	if err != nil {
		t.Fatal(err)
	}
	if out, n, err := rewriteYAML(y, y); err != nil || n != 0 ||
		string(out) != string(y) {
		t.Fatalf("rewriteYAML(no change): n=%d err=%v", n, err)
	}
	j, err := json.Marshal(migDefaults())
	if err != nil {
		t.Fatal(err)
	}
	if out, n, err := rewriteJSON(migDefaults(), j); err != nil ||
		n != 0 || string(out) != string(j) {
		t.Fatalf("rewriteJSON(no change): n=%d err=%v", n, err)
	}
	// sameNode: одинаковая структура, но разные дочерние значения.
	a := &yamlv3.Node{Kind: yamlv3.MappingNode, Content: []*yamlv3.Node{
		{Kind: yamlv3.ScalarNode, Value: "a"},
		{Kind: yamlv3.ScalarNode, Value: "1"},
	}}
	b := &yamlv3.Node{Kind: yamlv3.MappingNode, Content: []*yamlv3.Node{
		{Kind: yamlv3.ScalarNode, Value: "a"},
		{Kind: yamlv3.ScalarNode, Value: "2"},
	}}
	if sameNode(a, b) {
		t.Fatalf("sameNode(different children) = true")
	}
}

// EOF: "rewrite_test.go"
