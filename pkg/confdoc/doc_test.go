// File: "doc_test.go"

package confdoc_test

import (
	"testing"

	"github.com/azorg/cterm/pkg/confdoc"
)

// Test_Docs_NotEmpty - таблица документации ключей YAML не пуста, и у
// каждой записи есть текст (тип или поля): иначе --genconf молча выдаст
// ключи без комментариев.
func Test_Docs_NotEmpty(t *testing.T) {
	if len(confdoc.Docs) == 0 {
		t.Fatal("confdoc.Docs пуст")
	}
	for key, td := range confdoc.Docs {
		if len(td.Doc) == 0 && len(td.Fields) == 0 {
			t.Errorf("%s: нет ни Doc, ни Fields", key)
		}
	}
}
