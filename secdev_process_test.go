// File: "secdev_process_test.go"
// Process checks for secure development (ai-rnd REGULATION §6.9).

package cterm

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readSecdevFile(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(b)
}

// spec: REQ-SEC-004, REQ-SEC-005
func Test_Process_SecdevArtifacts(t *testing.T) {
	files := map[string][]string{
		"doc/SPEC/SPEC-F-security.md": {
			"Активы", "Модель угроз", "C-01", "C-12", "Внутренний аудит",
		},
		"doc/SPEC/SPEC-J-external-norms.md": {
			"4a.", "SSDF", "ASVS", "4b.", "NOT_APPLICABLE",
		},
		"doc/SPEC/SPEC-U-normative-refs.md": {
			"ISO 9001", "ГОСТ Р 56939",
		},
		"checklists/secure-development.md": {
			"Внутренний аудит", "Повторяющийся класс", "C-01", "C-12",
		},
		"templates/bug.md": {
			"Классификация ошибки", "Класс/CWE",
			"Мера предотвращения класса", "Повтор класса?",
		},
	}
	for name, tokens := range files {
		text := readSecdevFile(t, name)
		for _, tok := range tokens {
			if !strings.Contains(text, tok) {
				t.Errorf("%s: missing %q", name, tok)
			}
		}
	}
}

// spec: REQ-SEC-001, REQ-SEC-002, REQ-SEC-003
func Test_Process_SecdevAuditAndGate(t *testing.T) {
	spec := readSecdevFile(t, "doc/SPEC/SPEC.md")
	for _, tok := range []string{
		"REQ-SEC-001", "REQ-SEC-002", "REQ-SEC-003",
		"REQ-SEC-004", "REQ-SEC-005",
	} {
		if !strings.Contains(spec, tok) {
			t.Errorf("SPEC.md: missing %s", tok)
		}
	}
	mk := readSecdevFile(t, "Makefile")
	if !strings.Contains(mk, "secdev-check") ||
		!strings.Contains(mk, "secdev-check.py") {
		t.Errorf("Makefile: missing secdev-check target")
	}
	if !strings.Contains(mk, "audit-check secdev-check") {
		t.Errorf("Makefile: secdev-check not in process-check")
	}
	reports, err := filepath.Glob("doc/ai/audit/*internal-audit*.md")
	if err != nil || len(reports) == 0 {
		t.Fatalf("missing internal audit report: %v", err)
	}
	text := readSecdevFile(t, reports[0])
	for _, tok := range []string{"Охват", "C-01", "Повтор"} {
		if !strings.Contains(text, tok) {
			t.Errorf("%s: missing %q", reports[0], tok)
		}
	}
}

// EOF: "secdev_process_test.go"
