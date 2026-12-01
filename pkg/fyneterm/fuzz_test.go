// File: "fuzz_test.go"

package fyneterm

// Fuzz-тесты эвристики безопасной вставки (SPEC S8/S1): произвольный
// текст не должен приводить к панике или зависанию; причины риска -
// только из известного набора.

import "testing"

// FuzzPasteRisks - PasteRisks на произвольном вводе.
func FuzzPasteRisks(f *testing.F) {
	seeds := []string{
		"",
		"ls -la",
		"sudo reboot\n",
		"echo \x1b[31mred\x1b[0m",
		"multi\nline\ntext",
		"rm -rf /\x00",
	}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, text string) {
		reasons := PasteRisks(text)
		for _, r := range reasons {
			switch r {
			case PasteRiskMultiline, PasteRiskTrailingNewline,
				PasteRiskPrivileged, PasteRiskControlChars:
			default:
				t.Fatalf("unknown risk reason: %v", r)
			}
		}
	})
}
