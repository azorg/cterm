// File: "main_test.go"

package main

// Тесты разбора и вывода индекса (без запуска go list/git).

import (
	"bytes"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Test_ParseGoFile_Decls - объявления func/method/type/const/var с
// получателем и первой строкой doc-комментария.
func Test_ParseGoFile_Decls(t *testing.T) {
	src := `package sample

// Item - элемент.
type Item struct{ N int }

// Do - метод.
func (i *Item) Do() {}

// Make - функция.
func Make() *Item { return &Item{} }

const Answer = 42
var Global = "x"
`
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.go")
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	decls, err := parseGoFile(token.NewFileSet(), path, "sample.go")
	if err != nil {
		t.Fatal(err)
	}
	got := make(map[string]Decl)
	for _, d := range decls {
		got[d.Kind+":"+d.Name] = d
	}
	for _, key := range []string{"type:Item", "method:Do", "func:Make",
		"const:Answer", "var:Global"} {
		if _, ok := got[key]; !ok {
			t.Fatalf("нет объявления %s: %+v", key, decls)
		}
	}
	if got["method:Do"].Recv != "Item" {
		t.Errorf("получатель Do = %q", got["method:Do"].Recv)
	}
	if got["type:Item"].Doc != "Item - элемент." {
		t.Errorf("doc Item = %q", got["type:Item"].Doc)
	}
}

// Test_DocEntry - заголовок и число строк документа.
func Test_DocEntry(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "doc.md")
	if err := os.WriteFile(path, []byte("# Заголовок\n\nтекст\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	d, ok := docEntry(path, "doc.md")
	if !ok {
		t.Fatal("docEntry failed")
	}
	if d.Title != "Заголовок" || d.Lines != 4 {
		t.Errorf("docEntry = %+v", d)
	}
}

// Test_CmdSym - точное имя выводит объявления, неизвестное ничего.
func Test_CmdSym(t *testing.T) {
	idx := &Index{Decls: []Decl{
		{Name: "Run", Kind: "func", File: "a.go", Line: 3},
		{Name: "Runner", Kind: "type", File: "b.go", Line: 5},
	}}
	var buf bytes.Buffer
	if n := cmdSym(&buf, idx, "Run"); n != 1 {
		t.Errorf("sym Run: n=%d, out=%q", n, buf.String())
	}
	if !strings.Contains(buf.String(), "a.go:3") {
		t.Errorf("sym output = %q", buf.String())
	}
	buf.Reset()
	if n := cmdSym(&buf, idx, "Absent"); n != 0 {
		t.Errorf("sym Absent: n=%d", n)
	}
}

// Test_CmdMap_Docs - фильтрация карты пакетов и документов.
func Test_CmdMap_Docs(t *testing.T) {
	idx := &Index{
		Pkgs: []Package{
			{Path: modulePath + "/pkg/vt", Files: 10, Tests: 5, Lines: 1000},
			{Path: modulePath + "/pkg/yconf", Files: 5, Tests: 2, Lines: 500},
		},
		Docs: []Doc{{Path: "doc/a.txt", Lines: 10, Title: "A"},
			{Path: "doc/ai/b.txt", Lines: 20, Title: "B"}},
	}
	var buf bytes.Buffer
	if n := cmdMap(&buf, idx, "pkg/vt"); n != 1 {
		t.Errorf("map filter: n=%d, out=%q", n, buf.String())
	}
	buf.Reset()
	if n := cmdDocs(&buf, idx, "doc/ai"); n != 1 {
		t.Errorf("docs filter: n=%d, out=%q", n, buf.String())
	}
}

// Test_CachePath_Env - переопределение каталога кэша.
func Test_CachePath_Env(t *testing.T) {
	t.Setenv("CTERMIDX_CACHE", "/tmp/ctermidx-test")
	path, err := cachePath()
	if err != nil {
		t.Fatal(err)
	}
	if path != "/tmp/ctermidx-test/index.json" {
		t.Errorf("cachePath = %q", path)
	}
}
