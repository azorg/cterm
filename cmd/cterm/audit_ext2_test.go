// File: "audit_ext2_test.go"

//go:build gui

package main

import (
	"strings"
	"testing"

	"github.com/azorg/cterm"
)

// Test_Audit2_LinkOpaqueBackslash - обход через u.Opaque, обратные слеши
// и //-пути отвергаются; полный URL показывается (AUD-2-11/-34).
func Test_Audit2_LinkOpaqueBackslash(t *testing.T) {
	deny := []string{
		"file:opaque",
		`file:\\attacker\share\x`,
		`https://example.com\\@evil`,
		"https://example.com//path",
		"file:////attacker/share/x",
	}
	for _, s := range deny {
		if allowedLinkScheme(s) {
			t.Fatalf("должна отвергаться: %q", s)
		}
	}
	for _, s := range []string{"https://example.com/a?b=1#f", "file:///etc/hosts"} {
		if !allowedLinkScheme(s) {
			t.Fatalf("должна разрешаться: %q", s)
		}
	}
	if s := cleanDisplay("a\u2066\U000E0041\x1b[31m"); strings.ContainsAny(s, "\u2066\U000E0041\x1b") {
		t.Fatalf("cleanDisplay: %q", s)
	}
	if s := cterm.CleanText("x\u202ey\x07\U000E0041"); strings.ContainsAny(s, "\u202e\U000E0041\x07") {
		t.Fatalf("CleanText: %q", s)
	}
}
