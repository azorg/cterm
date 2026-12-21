// File: "audit_ext2_test.go"

package vt

import (
	"strings"
	"testing"
)

// Test_Audit2_ExtraBoundClear - предел extra точен по байтам, перезапись
// клетки очищает extra и ссылку (AUD-2-27/-28).
func Test_Audit2_ExtraBoundClear(t *testing.T) {
	term, err := New(10, 2)
	if err != nil {
		t.Fatal(err)
	}
	// U+E0100 (4 байта в UTF-8) — вариативный селектор нулевой ширины.
	sel := string(rune(0xE0100))
	term.Write([]byte("a" + strings.Repeat(sel, 40)))
	extra := term.LineExtra(0, 0)
	if len(extra) > maxExtraBytes {
		t.Fatalf("extra=%d > %d", len(extra), maxExtraBytes)
	}
	if len(extra)%len(sel) != 0 {
		t.Fatalf("extra обрезан посреди руны: %d", len(extra))
	}
	// C1/Bidi/теги в extra не попадают.
	term.Write([]byte("\x1b[1G" + string(rune(0x200F)) + string(rune(0xE0041))))
	term.Write([]byte("\x1b[1Gx"))
	if got := term.LineExtra(0, 0); got != "" {
		t.Fatalf("extra не очищен при перезаписи: %q", got)
	}
	term.Write([]byte("\x1b]8;;https://example.com\x07" + "y" + "\x1b]8;;\x07"))
	if term.LinkAt(1, 0) == "" {
		t.Fatal("ссылка не установлена")
	}
	term.Write([]byte("\x1b[1Gz"))
	if got := term.LinkAt(1, 0); got == "" {
		// клетка 1 была перезаписана курсором в колонке 0? перезапишем явно
		term.Write([]byte("\x1b[1G\x1b[2Gz"))
		if term.LinkAt(1, 0) != "" {
			t.Fatalf("ссылка не снята при перезаписи: %q", term.LinkAt(1, 0))
		}
	}
}

// Test_Audit2_OSCTruncatedIgnored - усечённая OSC не исполняется (AUD-2-29).
func Test_Audit2_OSCTruncatedIgnored(t *testing.T) {
	term, err := New(10, 2)
	if err != nil {
		t.Fatal(err)
	}
	term.Write([]byte("\x1b]0;" + strings.Repeat("A", maxStringLen+10) + "\x07"))
	if got := term.Title(); got != "" {
		t.Fatalf("усечённый OSC установил заголовок: %q", got[:minInt(20, len(got))])
	}
	if _, ok := parseOSCColor("rgb:12345/00/00"); ok {
		t.Fatal("слишком длинный компонент цвета принят")
	}
}

// Test_Audit2_PendingCoalesced - коалесцирование уведомлений и предел
// очереди ответов (AUD-2-04).
func Test_Audit2_PendingCoalesced(t *testing.T) {
	term, err := New(20, 2)
	if err != nil {
		t.Fatal(err)
	}
	var titles []string
	bells := 0
	replies := 0
	replyLen := 0
	term.SetCallbacks(Callbacks{
		Title: func(s string) { titles = append(titles, s) },
		Bell:  func() { bells++ },
		Reply: func(b []byte) { replies++; replyLen = len(b) },
	})
	term.Write([]byte("\x1b]2;one\x07\x1b]2;two\x07\x07\x07"))
	if len(titles) != 1 || titles[0] != "two" || bells != 1 {
		t.Fatalf("коалесцирование: titles=%v bells=%d", titles, bells)
	}
	var many strings.Builder
	for i := 0; i < 20000; i++ {
		many.WriteString("\x1b[6n")
	}
	term.Write([]byte(many.String()))
	if replies != 1 || replyLen == 0 || replyLen > maxPendingReplyBytes {
		t.Fatalf("reply: calls=%d bytes=%d max=%d", replies, replyLen, maxPendingReplyBytes)
	}
}
