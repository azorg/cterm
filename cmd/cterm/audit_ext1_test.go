// File: "audit_ext1_test.go"

//go:build gui

package main

import (
	"strings"
	"testing"
)

// Test_Audit_LinkSchemes - file:// с сетевым хостом отвергается, а
// shortLink/osc52Preview очищают Bidi/управляющие символы (AUD-1-11/-22).
func Test_Audit_LinkSchemes(t *testing.T) {
	if allowedLinkScheme("file://server/share") {
		t.Fatal("file:// с сетевым хостом должен отвергаться")
	}
	if !allowedLinkScheme("file:///etc/hosts") {
		t.Fatal("локальный file:/// должен разрешаться")
	}
	if s := shortLink("a\u202eb\x1b[31m"); strings.ContainsAny(s, "\u202e\x1b") {
		t.Fatalf("shortLink не очистил: %q", s)
	}
	if s := osc52Preview("x\u202ey\x1b"); strings.ContainsAny(s, "\u202e\x1b") {
		t.Fatalf("osc52Preview не очистил: %q", s)
	}
}
