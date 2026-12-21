// File: "audit_ext2_test.go"

package fynelog

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

// Test_Audit2_ExportEscapesCSVAndJSON - формульная инъекция CSV, Cf/Bidi
// в CSV/JSON/GUI (AUD-2-14).
func Test_Audit2_ExportEscapesCSVAndJSON(t *testing.T) {
	e := Entry{Level: slog.LevelInfo, Source: "=cmd",
		Message: "ok\u202e\U000E0041", Fields: []Field{{Key: "+k", Value: "v\u2066"}}}
	var csvBuf bytes.Buffer
	if err := Export(&csvBuf, []Entry{e}, FormatCSV); err != nil {
		t.Fatal(err)
	}
	csv := csvBuf.String()
	if !strings.Contains(csv, "'=cmd") {
		t.Fatalf("CSV формула не обезврежена: %q", csv)
	}
	if strings.ContainsAny(csv, "\u202e\u2066\U000E0041") {
		t.Fatalf("CSV содержит невидимые символы: %q", csv)
	}
	var jsonBuf bytes.Buffer
	if err := Export(&jsonBuf, []Entry{e}, FormatJSON); err != nil {
		t.Fatal(err)
	}
	js := jsonBuf.String()
	if strings.ContainsAny(js, "\u202e\u2066\U000E0041") {
		t.Fatalf("JSON содержит невидимые символы: %q", js)
	}
	s := e.String()
	if strings.ContainsAny(s, "\u202e\U000E0041") {
		t.Fatalf("Entry.String содержит невидимые: %q", s)
	}
	if strings.Contains(fieldsText(e.Fields), "\u2066") {
		t.Fatalf("GUI fieldsText содержит Cf: %q", fieldsText(e.Fields))
	}
}
