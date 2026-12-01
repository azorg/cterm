// File: "parse.go"

package main

// Разбор doc-комментариев Go-структур: для каждого структурного типа
// пакета - документация типа и документация полей (по имени Go-поля).
//
// Что считается комментарием ключа:
//   - doc-комментарий поля (`// Dial - перечень подключений ...`);
//   - при его отсутствии - комментарий в конце строки поля;
//   - при отсутствии у поля - doc-комментарий его типа (тогда описание
//     секции берётся из типа, см. yconf.fieldDoc).
//
// Первая строка вида "<Имя поля> - текст" (или "—", "–") очищается от
// префикса: в YAML имя ключа стоит рядом с комментарием и в тексте
// дублируется. После очистки первая строчная кириллическая буква
// становится заглавной; латинские значения/имена не меняются.

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

// typeDoc - документация одного Go-типа.
type typeDoc struct {
	key    string // полное имя типа: "cnet/proxy.Config"
	doc    []string
	fields map[string][]string
	order  []string // порядок полей в исходнике
}

// parseDirs разбирает каталоги пакетов и возвращает документацию по
// ключу "путь-пакета.ИмяТипа" (ключ, который использует yconf) и
// путь модуля (для импорта в генерируемом файле).
func parseDirs(dirs []string) (map[string]*typeDoc, string,
	error) {

	if len(dirs) == 0 {
		return nil, "", fmt.Errorf("no package directories")
	}
	out := make(map[string]*typeDoc)
	var module string
	for _, dir := range dirs {
		importPath, mod, err := importPath(dir)
		if err != nil {
			return nil, "", err
		}
		if module == "" {
			module = mod
		}
		if mod != module {
			return nil, "", fmt.Errorf(
				"%s: package belongs to another module %q", dir, mod)
		}
		docs, err := parseDir(dir, importPath)
		if err != nil {
			return nil, "", err
		}
		for k, d := range docs {
			if _, dup := out[k]; dup {
				return nil, "", fmt.Errorf(
					"%s: type %q is declared twice", dir, k)
			}
			out[k] = d
		}
	}
	return out, module, nil
}

// parseDir разбирает .go-файлы каталога (кроме тестов).
func parseDir(dir, importPath string) (map[string]*typeDoc,
	error) {

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	docs := make(map[string]*typeDoc)
	parsed := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") ||
			strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		f, err := parser.ParseFile(fset, path, nil,
			parser.ParseComments)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		parsed++
		collectTypes(f, importPath, docs)
	}
	if parsed == 0 {
		return nil, fmt.Errorf("%s: no Go files", dir)
	}
	return docs, nil
}

// collectTypes добавляет в docs структуры файла f.
func collectTypes(f *ast.File, importPath string,
	docs map[string]*typeDoc) {

	for _, decl := range f.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok || st.Fields == nil {
				continue
			}
			doc := ts.Doc
			if doc == nil && len(gen.Specs) == 1 {
				doc = gen.Doc
			}
			d := &typeDoc{
				key:    importPath + "." + ts.Name.Name,
				doc:    commentLines(doc, ts.Name.Name),
				fields: make(map[string][]string),
			}
			for _, field := range st.Fields.List {
				addField(d, field)
			}
			if len(d.doc) == 0 && len(d.fields) == 0 {
				continue // документировать нечего
			}
			docs[d.key] = d
		}
	}
}

// addField добавляет документацию полей структуры.
func addField(d *typeDoc, field *ast.Field) {
	cg := field.Doc
	if cg == nil {
		cg = field.Comment
	}
	if field.Names == nil {
		// Встроенное поле: имя типа (сама документация полей
		// inline-структуры живёт в её собственном типе).
		name := embeddedName(field.Type)
		if name == "" || !isExported(name) {
			return
		}
		if lines := commentLines(cg, name); len(lines) > 0 {
			d.fields[name] = lines
			d.order = append(d.order, name)
		}
		return
	}
	for _, n := range field.Names {
		if !isExported(n.Name) {
			continue
		}
		lines := commentLines(cg, n.Name)
		if len(lines) == 0 {
			continue
		}
		d.fields[n.Name] = lines
		d.order = append(d.order, n.Name)
	}
}

// embeddedName - имя встроенного типа ("Core", "T" для *T).
func embeddedName(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.StarExpr:
		return embeddedName(e.X)
	case *ast.SelectorExpr:
		return e.Sel.Name
	case *ast.IndexExpr:
		return embeddedName(e.X)
	}
	return ""
}

// isExported - имя экспортировано (первая буква заглавная).
func isExported(name string) bool {
	if name == "" {
		return false
	}
	r := []rune(name)[0]
	return strings.ToUpper(string(r)) == string(r) && r != '_'
}

// commentLines превращает doc-комментарий в строки для YAML:
// маркеры // и /* */ убраны, директивы (go:build) отброшены, пустые
// строки по краям и повторяющиеся подряд сжаты, префикс
// "<имя> - " удалён.
func commentLines(cg *ast.CommentGroup, name string) []string {
	if cg == nil {
		return nil
	}
	var lines []string
	for _, c := range cg.List {
		for _, line := range commentText(c.Text) {
			lines = append(lines, line)
		}
	}
	lines = trimBlank(lines)
	lines = stripNamePrefix(lines, name)
	return sentenceCase(lines)
}

// commentText - строки одного комментария без маркеров.
func commentText(text string) []string {
	switch {
	case strings.HasPrefix(text, "//"):
		line := strings.TrimPrefix(text, "//")
		line = strings.TrimPrefix(line, " ")
		if isDirective(line) {
			return nil
		}
		return []string{line}
	case strings.HasPrefix(text, "/*"):
		body := strings.TrimSuffix(strings.TrimPrefix(text, "/*"),
			"*/")
		var out []string
		for _, line := range strings.Split(body, "\n") {
			line = strings.TrimRight(line, " \t")
			line = strings.TrimPrefix(line, " ")
			line = strings.TrimPrefix(line, "*")
			line = strings.TrimPrefix(line, " ")
			if isDirective(line) {
				continue
			}
			out = append(out, line)
		}
		return out
	}
	return nil
}

// isDirective - служебная строка комментария (//go:build, //line и
// т.п.), в документацию ключа она не попадает.
func isDirective(line string) bool {
	for _, d := range []string{"go:", "line ", "+build", "export "} {
		if strings.HasPrefix(line, d) {
			return true
		}
	}
	return false
}

// trimBlank убирает пустые строки по краям и сжимает повторяющиеся
// подряд пустые строки в одну (YAML не любит «пустые» комментарии).
func trimBlank(lines []string) []string {
	var out []string
	prevBlank := false
	for _, line := range lines {
		line = strings.TrimRight(line, " \t")
		blank := line == ""
		if blank && prevBlank {
			continue
		}
		out = append(out, line)
		prevBlank = blank
	}
	for len(out) > 0 && out[0] == "" {
		out = out[1:]
	}
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return out
}

// stripNamePrefix убирает из первой строки повтор имени поля
// ("Dial - перечень ..." -> "перечень ...").
func stripNamePrefix(lines []string, name string) []string {
	if len(lines) == 0 || name == "" {
		return lines
	}
	first := lines[0]
	for _, sep := range []string{" - ", " — ", " – ", "  "} {
		if rest, ok := cutPrefix(first, name+sep); ok {
			out := append([]string{rest}, lines[1:]...)
			return trimBlank(out)
		}
	}
	return lines
}

// sentenceCase делает первую букву кириллического текста заглавной.
//
// Латинские начала ("auto", "nil", "ssh_config", "key=value") не
// трогаются: это, как правило, значения, имена и код, а не текст.
// Первая строка может быть частью многострочного предложения, поэтому
// остальные строки не меняются.
func sentenceCase(lines []string) []string {
	if len(lines) == 0 {
		return lines
	}
	first := []rune(lines[0])
	if len(first) == 0 || !unicode.IsLower(first[0]) ||
		!unicode.Is(unicode.Cyrillic, first[0]) {
		return lines
	}
	first[0] = unicode.ToUpper(first[0])
	out := append([]string(nil), lines...)
	out[0] = string(first)
	return out
}

// cutPrefix - strings.CutPrefix без зависимости от версии Go.
func cutPrefix(s, prefix string) (string, bool) {
	if len(s) >= len(prefix) && s[:len(prefix)] == prefix {
		return s[len(prefix):], true
	}
	return s, false
}

// sortedKeys - ключи карты по алфавиту (детерминированный вывод).
func sortedKeys[T any](m map[string]T) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// EOF: "parse.go"
