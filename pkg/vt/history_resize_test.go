// File: "history_resize_test.go"

package vt

import "testing"

// TestHistory_SetMaxLines_Order проверяет сохранение порядка строк и
// кольцевого буфера при изменении max (аудит AUD-CT-05).
func TestHistory_SetMaxLines_Order(t *testing.T) {
	h := newHistory(10)
	for i := 0; i < 10; i++ {
		h.push([]Cell{{R: rune('0' + i)}})
	}
	if got := h.Len(); got != 10 {
		t.Fatalf("len=%d, want 10", got)
	}
	h.SetMaxLines(5)
	if got := h.Len(); got != 5 {
		t.Fatalf("len after shrink=%d, want 5", got)
	}
	for i := 0; i < 5; i++ {
		line := h.Line(i)
		if len(line) != 1 || line[0].R != rune('5'+i) {
			t.Fatalf("line %d = %v, want %c", i, line, '5'+i)
		}
	}
	h.push([]Cell{{R: 'X'}})
	if got := h.Len(); got != 5 {
		t.Fatalf("len after push=%d, want 5", got)
	}
	for i := 0; i < 4; i++ {
		line := h.Line(i)
		if len(line) != 1 || line[0].R != rune('6'+i) {
			t.Fatalf("after push line %d = %v, want %c", i, line, '6'+i)
		}
	}
	if line := h.Line(4); len(line) != 1 || line[0].R != 'X' {
		t.Fatalf("newest line = %v, want X", line)
	}
}
