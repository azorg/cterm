// File: "index_test.go"

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// writeFile создаёт файл с содержимым (помощник тестов).
func writeFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

// Test_BuildIndex - обход дерева: объявления Go и документы; служебные
// каталоги (bin, .git) пропускаются.
func Test_BuildIndex(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a.go"), `package sample
// Run - запуск.
func Run() {}
`)
	writeFile(t, filepath.Join(root, "doc", "d.md"), "# Заголовок\n\nтекст\n")
	writeFile(t, filepath.Join(root, "bin", "b.go"), "package bin\nfunc Hidden() {}\n")

	idx, err := buildIndex(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(idx.Decls) != 1 || idx.Decls[0].Name != "Run" {
		t.Fatalf("decls = %+v", idx.Decls)
	}
	if idx.Decls[0].Doc != "Run - запуск." {
		t.Errorf("doc = %q", idx.Decls[0].Doc)
	}
	if len(idx.Docs) != 1 || idx.Docs[0].Title != "Заголовок" {
		t.Fatalf("docs = %+v", idx.Docs)
	}
}

// Test_SaveLoadIndex - индекс переживает запись/чтение через кэш.
func Test_SaveLoadIndex(t *testing.T) {
	t.Setenv("CTERMIDX_CACHE", t.TempDir())
	idx := &Index{Commit: "abc", Decls: []Decl{{Name: "X", Kind: "func", File: "x.go", Line: 1}}}
	if _, err := saveIndex(idx); err != nil {
		t.Fatal(err)
	}
	got, err := loadIndex()
	if err != nil {
		t.Fatal(err)
	}
	if got.Commit != "abc" || len(got.Decls) != 1 || got.Decls[0].Name != "X" {
		t.Fatalf("loaded = %+v", got)
	}
}

// Test_CmdSearch_Refs - поиск по объявлениям и документам, упоминания в
// файлах (refs).
func Test_CmdSearch_Refs(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a.go"), `package sample
// Run - запуск.
func Run() {}
var Use = Run
`)
	writeFile(t, filepath.Join(root, "n.txt"), "про Run и запуск\n")

	idx, err := buildIndex(root)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if n := cmdSearch(&buf, idx, "run"); n < 1 ||
		!bytes.Contains(buf.Bytes(), []byte("a.go:3")) {
		t.Errorf("search: n=%d out=%q", n, buf.String())
	}
	buf.Reset()
	if n := cmdRefs(&buf, root, idx, "Run"); n < 3 {
		t.Errorf("refs: n=%d out=%q", n, buf.String())
	}
}

// Test_Skip - служебные каталоги/файлы не индексируются.
func Test_Skip(t *testing.T) {
	for _, d := range []string{".git", "bin", "vendor", "node_modules", "logs"} {
		if !skipDir(d) {
			t.Errorf("skipDir(%q) = false", d)
		}
	}
	if skipDir("pkg") {
		t.Error("skipDir(pkg) = true")
	}
	if !skipFile("x.out") {
		t.Error("skipFile(x.out) = false")
	}
}
