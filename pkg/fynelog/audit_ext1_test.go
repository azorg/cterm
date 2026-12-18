// File: "audit_ext1_test.go"

package fynelog

import (
	"strings"
	"testing"
)

// Test_Audit_EntryStringEscapesControl - управляющие символы/Bidi
// экранируются в текстовом выводе (AUD-1-21).
func Test_Audit_EntryStringEscapesControl(t *testing.T) {
	e := Entry{Source: "src\x1b[31m", Message: "line\nnext",
		Fields: []Field{{Key: "k", Value: "v\r\u202e"}}}
	s := e.String()
	if strings.ContainsAny(s, "\x1b\r") || strings.Contains(s, "\u202e") {
		t.Fatalf("неэкранированные символы в строке: %q", s)
	}
}
