// File: "parse_test.go"

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writePkg создаёт временный модуль с одним пакетом.
func writePkg(t *testing.T, src string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"),
		[]byte("module example.com/mod\n\ngo 1.27\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	pkgDir := filepath.Join(dir, "conf")
	if err := os.MkdirAll(pkgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkgDir, "conf.go"),
		[]byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return pkgDir
}

// TestParseComments - doc-комментарии полей и типа попадают в
// документацию, префикс "<Имя> - " снят, неэкспортированные и "-"
// пропущены, inline-поле - отдельной записью.
func TestParseComments(t *testing.T) {
	dir := writePkg(t, `package conf

// Config - конфигурация узла:
// вторая строка.
type Config struct {
	// Dial - перечень подключений.
	// Пример: tls://node:8888.
	Dial []string `+"`json:\"dial\" yaml:\"dial\"`"+`

	// Listen — перечень входящих подключений.
	Listen []string `+"`yaml:\"listen\"`"+`

	Hidden string `+"`yaml:\"hidden\"`"+` // комментарий в конце строки

	internal string `+"`yaml:\"internal\"`"+`

	Skip string `+"`yaml:\"-\"`"+`

	// Core - общая часть.
	Core `+"`yaml:\",inline\"`"+`
}

// Core - общая часть конфигурации.
type Core struct {
	// Name - имя узла
	Name string `+"`yaml:\"name\"`"+`
}
`)
	docs, module, err := parseDirs([]string{dir})
	if err != nil {
		t.Fatalf("parseDirs: %v", err)
	}
	if module != "example.com/mod" {
		t.Fatalf("module = %q", module)
	}
	cfg, ok := docs["example.com/mod/conf.Config"]
	if !ok {
		t.Fatalf("no docs for Config: %v", sortedKeys(docs))
	}
	wantDoc := "Конфигурация узла:\nвторая строка."
	if got := strings.Join(cfg.doc, "\n"); got != wantDoc {
		t.Fatalf("type doc = %q, want %q", got, wantDoc)
	}
	checks := map[string]string{
		"Dial":   "Перечень подключений.\nПример: tls://node:8888.",
		"Listen": "Перечень входящих подключений.",
		"Hidden": "Комментарий в конце строки",
		"Core":   "Общая часть.",
	}
	for field, want := range checks {
		got := strings.Join(cfg.fields[field], "\n")
		if got != want {
			t.Fatalf("%s = %q, want %q", field, got, want)
		}
	}
	for _, field := range []string{"internal", "Skip"} {
		if _, ok := cfg.fields[field]; ok {
			t.Fatalf("field %q must be skipped", field)
		}
	}
	core, ok := docs["example.com/mod/conf.Core"]
	if !ok || strings.Join(core.fields["Name"], " ") != "Имя узла" {
		t.Fatalf("Core docs: %v", core)
	}
}

// TestSentenceCase - регистр: заглавная только у предложения
// (последняя строка с . ! ? :), латинские значения/имена не трогаются.
func TestSentenceCase(t *testing.T) {
	cases := []struct {
		name string
		in   []string
		want []string
	}{
		{
			name: "предложение",
			in:   []string{"файлы authorized-keys;", "допускается несколько."},
			want: []string{"Файлы authorized-keys;", "допускается несколько."},
		},
		{
			name: "двоеточие",
			in:   []string{"откуда проверять пароль:", "auto | pam | shadow."},
			want: []string{"Откуда проверять пароль:", "auto | pam | shadow."},
		},
		{
			name: "фрагмент без точки",
			in:   []string{"файлы authorized-keys;", "допускается несколько"},
			want: []string{"Файлы authorized-keys;", "допускается несколько"},
		},
		{
			name: "например",
			in:   []string{"например \"1h\" или \"default\""},
			want: []string{"Например \"1h\" или \"default\""},
		},
		{
			name: "значение, а не текст",
			in:   []string{"auto | pam | shadow.", "Default: auto."},
			want: []string{"auto | pam | shadow.", "Default: auto."},
		},
		{
			name: "уже с заглавной",
			in:   []string{"Файлы authorized-keys."},
			want: []string{"Файлы authorized-keys."},
		},
	}
	for _, c := range cases {
		got := sentenceCase(c.in)
		if strings.Join(got, "\n") != strings.Join(c.want, "\n") {
			t.Fatalf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

// TestRender - генерируемый файл: пакет, импорт yconf, ключи типов,
// детерминированный порядок и поля.
func TestRender(t *testing.T) {
	pkgDir := writePkg(t, `package conf

// Config - конфигурация.
type Config struct {
	// Mode - режим работы
	Mode string `+"`yaml:\"mode\"`"+`
}
`)
	docs, module, err := parseDirs([]string{pkgDir})
	if err != nil {
		t.Fatal(err)
	}
	src, err := render(renderParams{
		out:     filepath.Join(pkgDir, "confdoc_gen.go"),
		pkg:     "conf",
		varName: "confDocs",
		module:  module,
		docs:    docs,
	})
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	text := string(src)
	for _, want := range []string{
		`package conf`,
		`import "example.com/mod/pkg/yconf"`,
		`var confDocs = yconf.DocComments{`,
		`"example.com/mod/conf.Config": {`,
		`"Mode": {`,
		`"Режим работы",`,
		`// EOF: "confdoc_gen.go"`,
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("generated file has no %q:\n%s", want, text)
		}
	}
}

// TestCheckFile - режим -check: свежий файл проходит, устаревший и
// отсутствующий дают ошибку; файл не меняется.
func TestCheckFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "gen.go")
	if err := checkFile(path, []byte("package x\n")); err == nil ||
		!strings.Contains(err.Error(), "missing") {
		t.Fatalf("check of missing file: %v", err)
	}
	if err := os.WriteFile(path, []byte("package x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := checkFile(path, []byte("package x\n")); err != nil {
		t.Fatalf("check of fresh file: %v", err)
	}
	err := checkFile(path, []byte("package y\n"))
	if err == nil || !strings.Contains(err.Error(), "stale") {
		t.Fatalf("check of stale file: %v", err)
	}
	data, _ := os.ReadFile(path)
	if string(data) != "package x\n" {
		t.Fatalf("check mode must not write: %q", data)
	}
}

// TestParseDirsErrors - пустой список, отсутствующий каталог и чужой
// модуль - ошибки, а не пустая таблица.
func TestParseDirsErrors(t *testing.T) {
	if _, _, err := parseDirs(nil); err == nil {
		t.Fatal("parseDirs(nil) succeeded")
	}
	if _, _, err := parseDirs([]string{
		filepath.Join(t.TempDir(), "nope")}); err == nil {
		t.Fatal("parseDirs(missing) succeeded")
	}
	dir := writePkg(t, "package conf\n\ntype T struct{ A string }\n")
	other := t.TempDir()
	if err := os.WriteFile(filepath.Join(other, "go.mod"),
		[]byte("module example.com/other\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, "o.go"),
		[]byte("package other\n\ntype T struct{ A string }\n"),
		0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := parseDirs([]string{dir, other}); err == nil {
		t.Fatal("parseDirs(two modules) succeeded")
	}
}

// TestModuleName - путь модуля из go.mod.
func TestModuleName(t *testing.T) {
	mod, err := moduleName([]byte("// comment\nmodule cnet\n\ngo 1.27\n"))
	if err != nil || mod != "cnet" {
		t.Fatalf("moduleName = %q, %v", mod, err)
	}
	if _, err = moduleName([]byte("go 1.27\n")); err == nil {
		t.Fatal("moduleName without module directive succeeded")
	}
}

// EOF: "parse_test.go"
