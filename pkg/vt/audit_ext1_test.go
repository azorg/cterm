// File: "audit_ext1_test.go"

package vt

import (
	"math"
	"strings"
	"testing"
	"time"
)

// Test_Audit_REP_Bounded - REP не раздувает очередь Damage и ограничен
// размером экрана (AUD-1-01).
func Test_Audit_REP_Bounded(t *testing.T) {
	term, err := New(10, 5)
	if err != nil {
		t.Fatal(err)
	}
	damage := 0
	term.SetCallbacks(Callbacks{Damage: func() { damage++ }})
	if _, err := term.Write([]byte("a\x1b[10485759b")); err != nil {
		t.Fatal(err)
	}
	if damage != 1 {
		t.Fatalf("Damage вызван %d раз, ожидался 1 за Write", damage)
	}
	if term.pending != nil {
		t.Fatalf("очередь pending не пуста после drain: %d", len(term.pending))
	}
}

// Test_Audit_CombiningBounded - число комбинируемых символов на клетку
// ограничено (AUD-1-02).
func Test_Audit_CombiningBounded(t *testing.T) {
	term, err := New(20, 2)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	if _, err := term.Write([]byte("a" + strings.Repeat("\u0301", 5000))); err != nil {
		t.Fatal(err)
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Fatalf("комбинируемые символы обрабатывались слишком долго: %v", d)
	}
	extra := term.LineExtra(0, 0)
	if len(extra) > maxExtraBytes {
		t.Fatalf("extra=%d байт, предел %d", len(extra), maxExtraBytes)
	}
}

// Test_Audit_FindUnicodeExpand - поиск не паникует при расширении UTF-8
// и переполнении fromCol (AUD-1-07).
func Test_Audit_FindUnicodeExpand(t *testing.T) {
	term, err := New(20, 2)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("İX")); err != nil {
		t.Fatal(err)
	}
	if res, ok := term.Find("x", 0, 0, false); !ok || res.Col != 1 {
		t.Fatalf("Find x: ok=%v col=%d", ok, res.Col)
	}
	if _, ok := term.Find("i", 0, math.MaxInt, true); ok {
		// не должно паниковать; результат допустим (İ -> i + combining)
	}
	if _, ok := term.Find("x", 0, math.MaxInt, true); !ok {
		t.Fatal("обратный поиск с MaxInt не нашёл x")
	}
}

// Test_Audit_TabBackward - CSI Z с огромным параметром завершается сразу
// (AUD-1-08).
func Test_Audit_TabBackward(t *testing.T) {
	term, err := New(20, 2)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	if _, err := term.Write([]byte("\x1b[10485759Z")); err != nil {
		t.Fatal(err)
	}
	if d := time.Since(start); d > time.Second {
		t.Fatalf("tabBackward выполнялся %v", d)
	}
	if x, _, _ := term.Cursor(); x != 0 {
		t.Fatalf("курсор x=%d, ожидался 0", x)
	}
}
