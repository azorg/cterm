// File: "index.go"

package main

// Сбор индекса: обход дерева, разбор Go-файлов через go/ast, сбор
// заголовков документов, карта пакетов.

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/azorg/cterm/pkg/atomicwrite"
)

// Decl - объявление в Go-коде.
type Decl struct {
	Name string `json:"name"`
	Kind string `json:"kind"` // func|method|type|const|var
	Recv string `json:"recv,omitempty"`
	File string `json:"file"`
	Line int    `json:"line"`
	Doc  string `json:"doc,omitempty"` // первая строка doc-комментария
}

// Doc - документ (md/txt/man) с заголовком.
type Doc struct {
	Path  string `json:"path"`
	Lines int    `json:"lines"`
	Title string `json:"title"`
}

// Package - пакет модуля.
type Package struct {
	Path  string   `json:"path"`
	Dir   string   `json:"dir"`
	Files int      `json:"files"`
	Lines int      `json:"lines"`
	Tests int      `json:"tests"`
	Imps  []string `json:"imports,omitempty"`
}

// Index - сохраняемый индекс.
type Index struct {
	Commit string    `json:"commit"`
	Built  time.Time `json:"built"`
	Root   string    `json:"root"`

	Decls []Decl    `json:"decls"`
	Docs  []Doc     `json:"docs"`
	Pkgs  []Package `json:"pkgs"`
}

// skipDir сообщает, что каталог не индексируется.
func skipDir(name string) bool {
	switch name {
	case ".git", "bin", "vendor", "node_modules", "testdata",
		"dist", "logs", "log", ".cache":
		return true
	}
	return false
}

// skipFile сообщает, что файл не индексируется.
func skipFile(name string) bool {
	if strings.HasSuffix(name, ".test-cover.html") ||
		strings.HasSuffix(name, ".out") || strings.HasSuffix(name, ".sum") {
		return true
	}
	return false
}

// buildIndex обходит дерево root и собирает индекс.
func buildIndex(root string) (*Index, error) {
	idx := &Index{Root: root, Built: time.Now()}

	fset := token.NewFileSet()
	// Строки по каталогам - для карты пакетов (Lines).
	lineCounts := make(map[string]int)
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // недоступные файлы пропускаем
		}
		name := info.Name()
		if info.IsDir() {
			if path != root && skipDir(name) {
				return filepath.SkipDir
			}
			return nil
		}
		if skipFile(name) {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)

		switch {
		case strings.HasSuffix(name, ".go"):
			lineCounts[filepath.ToSlash(filepath.Dir(rel))] += countLines(path)
			decls, err := parseGoFile(fset, path, rel)
			if err != nil {
				return nil // битый файл не валит индексацию
			}
			idx.Decls = append(idx.Decls, decls...)
		case isDocFile(name):
			if d, ok := docEntry(path, rel); ok {
				idx.Docs = append(idx.Docs, d)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	idx.Pkgs = packageMap(root)
	for i := range idx.Pkgs {
		dir, err := filepath.Rel(root, idx.Pkgs[i].Dir)
		if err == nil {
			idx.Pkgs[i].Lines = lineCounts[filepath.ToSlash(dir)]
		}
	}
	sort.Slice(idx.Decls, func(i, j int) bool {
		if idx.Decls[i].Name != idx.Decls[j].Name {
			return idx.Decls[i].Name < idx.Decls[j].Name
		}
		return idx.Decls[i].File < idx.Decls[j].File
	})
	sort.Slice(idx.Docs, func(i, j int) bool {
		return idx.Docs[i].Path < idx.Docs[j].Path
	})
	idx.Commit = gitCommit(root)
	return idx, nil
}

// parseGoFile разбирает объявления одного файла.
func parseGoFile(fset *token.FileSet, path, rel string) ([]Decl, error) {
	f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil || f == nil {
		return nil, err
	}
	var out []Decl
	docText := func(d *ast.CommentGroup) string {
		if d == nil {
			return ""
		}
		t := strings.TrimSpace(d.Text())
		if i := strings.IndexByte(t, '\n'); i >= 0 {
			t = t[:i]
		}
		return t
	}
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			kind := "func"
			recv := ""
			if d.Recv != nil && len(d.Recv.List) > 0 {
				kind = "method"
				recv = recvName(d.Recv)
			}
			out = append(out, Decl{
				Name: d.Name.Name, Kind: kind, Recv: recv,
				File: rel, Line: fset.Position(d.Pos()).Line,
				Doc: docText(d.Doc),
			})
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch sp := spec.(type) {
				case *ast.TypeSpec:
					out = append(out, Decl{
						Name: sp.Name.Name, Kind: "type",
						File: rel, Line: fset.Position(sp.Pos()).Line,
						Doc: docText(pickDoc(sp.Doc, d.Doc)),
					})
				case *ast.ValueSpec:
					kind := "var"
					if d.Tok == token.CONST {
						kind = "const"
					}
					for _, n := range sp.Names {
						out = append(out, Decl{
							Name: n.Name, Kind: kind,
							File: rel, Line: fset.Position(sp.Pos()).Line,
							Doc: docText(pickDoc(sp.Doc, d.Doc)),
						})
					}
				}
			}
		}
	}
	return out, nil
}

// pickDoc - комментарий спецификации, если есть, иначе группы.
func pickDoc(spec, group *ast.CommentGroup) *ast.CommentGroup {
	if spec != nil {
		return spec
	}
	return group
}

// recvName возвращает имя получателя метода (T или *T).
func recvName(fl *ast.FieldList) string {
	if fl == nil || len(fl.List) == 0 {
		return ""
	}
	expr := fl.List[0].Type
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}
	if id, ok := expr.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

// isDocFile - документы, попадающие в индекс.
func isDocFile(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".md", ".txt", ".1", ".5", ".8":
		return true
	}
	return false
}

// docEntry читает заголовок документа и число строк.
func docEntry(path, rel string) (Doc, bool) {
	data, err := readRegularLimited(path, 4<<20)
	if err != nil {
		return Doc{}, false
	}
	lines := strings.Count(string(data), "\n") + 1
	title := ""
	for _, l := range strings.Split(string(data), "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "<!--") {
			continue
		}
		l = strings.TrimPrefix(l, "# ")
		l = strings.TrimPrefix(l, "## ")
		title = l
		break
	}
	return Doc{Path: rel, Lines: lines, Title: title}, true
}

// packageMap строит карту пакетов через `go list`.
func packageMap(root string) []Package {
	out, err := runGo(root, "list", "-f",
		"{{.ImportPath}}\t{{.Dir}}\t{{len .GoFiles}}\t{{len .TestGoFiles}}{{range .Imports}}\t{{.}}{{end}}",
		"./...")
	if err != nil {
		return nil
	}
	var pkgs []Package
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if line == "" {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) < 4 {
			continue
		}
		p := Package{Path: f[0], Dir: f[1]}
		fmt.Sscanf(f[2], "%d", &p.Files)
		fmt.Sscanf(f[3], "%d", &p.Tests)
		if len(f) > 4 {
			p.Imps = append([]string(nil), f[4:]...)
		}
		pkgs = append(pkgs, p)
	}
	sort.Slice(pkgs, func(i, j int) bool { return pkgs[i].Path < pkgs[j].Path })
	return pkgs
}

// saveIndex пишет индекс в кэш (0600) и JSON рядом с кэшем.
func saveIndex(idx *Index) (string, error) {
	path, err := cachePath()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", err
	}
	data, err := json.Marshal(idx)
	if err != nil {
		return "", err
	}
	if err := atomicwrite.AtomicWrite(path, data, 0o600); err != nil {
		return "", err
	}
	return path, nil
}

// loadIndex читает индекс из кэша.
func loadIndex() (*Index, error) {
	path, err := cachePath()
	if err != nil {
		return nil, err
	}
	data, err := readRegularLimited(path, 64<<20)
	if err != nil {
		return nil, fmt.Errorf("%w (run: ctermidx index)", err)
	}
	var idx Index
	if err := json.Unmarshal(data, &idx); err != nil {
		return nil, err
	}
	return &idx, nil
}
