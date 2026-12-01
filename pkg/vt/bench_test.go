// File: "bench_test.go"

package vt

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"
	"testing"
)

// benchLine - строка вывода шириной 120 колонок (P1).
func benchLine(marker string) []byte {
	s := fmt.Sprintf("%s %s\r\n", marker, strings.Repeat("x", 100))
	if len(s) < 120 {
		s = s[:len(s)-2] + strings.Repeat("y", 120-len(s)) + "\r\n"
	}
	return []byte(s)
}

// Benchmark_Terminal_WriteLines - пропускная способность разбора потока
// (SPEC P1: не менее 300 000 строк/с на 120 колонках).
func Benchmark_Terminal_WriteLines(b *testing.B) {
	term, err := New(120, 40)
	if err != nil {
		b.Fatal(err)
	}
	line := benchLine("bench")

	b.SetBytes(int64(len(line)))
	b.ResetTimer()

	lines := 0
	for i := 0; i < b.N; i++ {
		if _, err := term.Write(line); err != nil {
			b.Fatal(err)
		}
		lines++
	}
	b.StopTimer()
	b.ReportMetric(float64(lines)/b.Elapsed().Seconds(), "lines/s")
}

// Benchmark_Terminal_HistoryAccess - доступ к строке истории 100 000
// строк (SPEC P3: O(1), без деградации прокрутки).
func Benchmark_Terminal_HistoryAccess(b *testing.B) {
	const history = 100000

	term, err := New(120, 40)
	if err != nil {
		b.Fatal(err)
	}
	for i := 0; i < history; i++ {
		if _, err := term.Write(benchLine(fmt.Sprintf("row %d", i))); err != nil {
			b.Fatal(err)
		}
	}

	cells := make([]Cell, 0, 120*40)
	extras := make([]string, 0, 120*40)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cells, extras, _, _ = term.VisibleCells(0, cells, extras)
	}
	_ = cells
	_ = extras
}

// Benchmark_Terminal_HistoryLine - доступ к произвольной строке истории
// (прокрутка на 100 000 строк: O(1), SPEC P3).
func Benchmark_Terminal_HistoryLine(b *testing.B) {
	const history = 100000

	term, err := New(120, 40)
	if err != nil {
		b.Fatal(err)
	}
	for i := 0; i < history; i++ {
		if _, err := term.Write(benchLine("row")); err != nil {
			b.Fatal(err)
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		line := i % 100000
		_, _ = term.HistoryCell(line%120, line)
	}
}

// Test_Memory_PerLine - память истории не более 2.1 КБ на строку при
// 120 колонках (SPEC P2; измерено 2026.12.01: ~2.07 КБ, клетка 16 Б).
func Test_Memory_PerLine(t *testing.T) {
	const (
		lines    = 100000
		maxBytes = 2150 // SPEC P2: <= 2.1 КБ/строка (120 колонок)
	)

	term, err := New(120, 40)
	if err != nil {
		t.Fatal(err)
	}
	term.SetScrollback(lines) // история должна удерживать все строки
	line := benchLine("mem")

	// Отключить GC на время замера: иначе собранный мусор даёт
	// отрицательную дельту и шум.
	oldGC := debug.SetGCPercent(-1)
	t.Cleanup(func() { debug.SetGCPercent(oldGC) })

	runtime.GC()
	var before runtime.MemStats
	runtime.ReadMemStats(&before)

	for i := 0; i < lines; i++ {
		if _, err := term.Write(line); err != nil {
			t.Fatal(err)
		}
	}

	runtime.GC()
	var after runtime.MemStats
	runtime.ReadMemStats(&after)

	// Без этого GC вправе считать term мёртвым (last use - в цикле),
	// собрать историю и обнулить замер.
	runtime.KeepAlive(term)

	// Учитываем только рост кучи (строки истории + служебные структуры).
	// Дельта знаковая: при отключённом GC она не может быть отрицательной,
	// но подстрахуемся от переполнения.
	used := int64(after.HeapAlloc) - int64(before.HeapAlloc)
	if used < 0 {
		used = 0
	}
	perLine := float64(used) / lines

	if perLine > maxBytes {
		t.Errorf("память истории %.0f Б/строка > %d Б/строка (SPEC P2)",
			perLine, maxBytes)
	}
	t.Logf("история: %d строк, %.1f МБ, %.0f Б/строка",
		lines, float64(used)/(1<<20), perLine)
}

// EOF: "bench_test.go"
