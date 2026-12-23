// File: "debt_process_test.go"
// Process checks for tech debt management (SPEC-T, REQ-DEBT-001..008).

package cterm

import (
	"os"
	"strings"
	"testing"
)

func readDebtFile(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(b)
}

// spec: REQ-DEBT-001, REQ-DEBT-003, REQ-DEBT-005, REQ-DEBT-006, AC-DEBT-01, AC-DEBT-02
func Test_Process_DebtRegistry(t *testing.T) {
	reg := readDebtFile(t, "doc/ai/debt/TECH-DEBT.md")
	for _, tok := range []string{"DEBT-SUMMARY:BEGIN", "DEBT-INDEX:BEGIN", "[0001](0001.debt.md)"} {
		if !strings.Contains(reg, tok) {
			t.Errorf("registry missing %q", tok)
		}
	}
	entry := readDebtFile(t, "doc/ai/debt/0001.debt.md")
	for _, tok := range []string{"TD-001", "- Статус:", "- Приоритет:"} {
		if !strings.Contains(entry, tok) {
			t.Errorf("debt entry missing %q", tok)
		}
	}
	for _, name := range []string{"doc/SPEC/SPEC-T-debt.md", "templates/debt.md", "tests/debt-gate.sh"} {
		if _, err := os.Stat(name); err != nil {
			t.Errorf("missing %s: %v", name, err)
		}
	}
}

// spec: REQ-DEBT-002, REQ-DEBT-004, REQ-DEBT-007, REQ-DEBT-008
func Test_Process_DebtRules(t *testing.T) {
	text := readDebtFile(t, "doc/SPEC/SPEC-T-debt.md")
	for _, tok := range []string{"FIFO", "Красный флаг", "ПЕРЕДАНО", "Подтверждение"} {
		if !strings.Contains(text, tok) {
			t.Errorf("SPEC-T missing %q", tok)
		}
	}
}

// EOF: "debt_process_test.go"
