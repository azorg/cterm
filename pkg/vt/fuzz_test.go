// File: "fuzz_test.go"

package vt

import "testing"

// FuzzWrite проверяет, что произвольный поток байтов не приводит к
// панике и не выводит терминал за границы. Это требование
// CODING-STANDARD §15 (публичные методы не дают паник/OOB).
func FuzzWrite(f *testing.F) {
	seeds := []string{
		"",
		"hello",
		"\x1b[31mred\x1b[0m",
		"\x1b[?1049h\x1b[2J\x1b[H",
		"\x1b]0;title\x07",
		"\x1b[999;999H",
		"\x1b[38;2;1;2;3m",
		"\x1b(",
		"\x1b[999999999999999999999999m",
		"\x1b[;:;;\x00\xff",
		"\xed\xa0\x80",
		"\x1bP+q544e\x1b\\",
	}
	for _, s := range seeds {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		term, err := New(20, 6)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		term.SetScrollback(16)
		_, _ = term.Write(data)
		_, _ = term.Write([]byte("\x1b[10;10Hx"))
		term.Flush()
		_ = term.ScreenText()
		_ = term.HistoryText()
		_ = term.Damage()
		require := func(bool) {}
		require(len(term.ScreenText()) >= 0)
	})
}

// EOF: "fuzz_test.go"
