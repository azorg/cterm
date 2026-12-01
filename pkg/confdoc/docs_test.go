// File: "docs_test.go"

package confdoc_test

// Проверки таблицы комментариев ключей YAML (docs_gen.go, генерируется
// tools/confdocs в проекте-предшественнике). В этом репозитории таблица
// содержит документацию конфигурации cterm (и исторические записи
// проекта-предшественника, которые не используются при поиске).

import (
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/azorg/cterm"
	"github.com/azorg/cterm/pkg/confdoc"
)

// moduleRoot/modulePrefix - корень и префикс пакетов этого модуля:
// документируются только типы конфигурации, объявленные в нём.
const (
	moduleRoot   = "github.com/azorg/cterm"
	modulePrefix = moduleRoot + "/"
)

// reachable собирает имена типов конфигурации модуля, достижимых из
// значений (тех, для которых в Docs должна быть документация).
func reachable(vals ...any) []string {
	seen := make(map[string]bool)

	var walk func(t reflect.Type)
	walk = func(t reflect.Type) {
		for t != nil && (t.Kind() == reflect.Ptr ||
			t.Kind() == reflect.Slice || t.Kind() == reflect.Array) {
			t = t.Elem()
		}
		if t == nil {
			return
		}
		if t.Kind() == reflect.Map {
			walk(t.Elem())
			return
		}
		if t.Kind() != reflect.Struct || t.PkgPath() == "" ||
			(t.PkgPath() != moduleRoot &&
				!strings.HasPrefix(t.PkgPath(), modulePrefix)) {
			return
		}
		key := t.PkgPath() + "." + t.Name()
		if seen[key] {
			return
		}
		seen[key] = true
		for i := 0; i < t.NumField(); i++ {
			walk(t.Field(i).Type)
		}
	}

	for _, v := range vals {
		rv := reflect.ValueOf(v)
		if rv.Kind() == reflect.Ptr {
			rv = rv.Elem()
		}
		walk(rv.Type())
	}

	keys := make([]string, 0, len(seen))
	for k := range seen {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// TestDocsComplete - у каждого типа конфигурации, достижимого от
// умолчаний cterm, есть документация: иначе его ключи останутся без
// комментариев в --genconf молча.
func TestDocsComplete(t *testing.T) {
	keys := reachable(cterm.DefaultConfig())
	if len(keys) == 0 {
		t.Fatal("no reachable config types")
	}

	var missing []string
	for _, key := range keys {
		td, ok := confdoc.Docs[key]
		if !ok || (len(td.Doc) == 0 && len(td.Fields) == 0) {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		t.Fatalf("types without doc comments:\n%s",
			strings.Join(missing, "\n"))
	}
}

// TestDocsContent - таблица содержит ключи основной конфигурации cterm и
// подконфигураций, у которых есть поля.
func TestDocsContent(t *testing.T) {
	for _, key := range []string{
		"github.com/azorg/cterm.Config",
		"github.com/azorg/cterm.TerminalConfig",
		"github.com/azorg/cterm.LayoutConfig",
	} {
		td, ok := confdoc.Docs[key]
		if !ok || len(td.Fields) == 0 {
			t.Fatalf("no field docs for %s", key)
		}
	}
}
