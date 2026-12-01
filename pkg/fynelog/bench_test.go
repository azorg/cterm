// File: "bench_test.go"

package fynelog

import (
	"fmt"
	"log/slog"
	"testing"
	"time"
)

// Benchmark_Store_Append - стоимость добавления записи в кольцевой буфер.
func Benchmark_Store_Append(b *testing.B) {
	s := NewStore(100000)
	e := Entry{
		Time:    time.Now(),
		Level:   slog.LevelInfo,
		Source:  "bench",
		Message: "message",
		Fields:  []Field{{Key: "k", Value: "v"}},
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Append(e)
	}
}

// Benchmark_Filter_Match - стоимость проверки записи фильтром.
func Benchmark_Filter_Match(b *testing.B) {
	e := Entry{
		Level:   slog.LevelWarn,
		Source:  "auth-service",
		Message: "login failed for user bob",
		Fields:  []Field{{Key: "user", Value: "bob"}},
	}
	f := Filter{MinLevel: slog.LevelInfo, Text: "bob"}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if !f.Match(e) {
			b.Fatal("no match")
		}
	}
}

// Benchmark_Export_CSV - стоимость выгрузки 10 000 записей в CSV.
func Benchmark_Export_CSV(b *testing.B) {
	entries := make([]Entry, 10000)
	for i := range entries {
		entries[i] = Entry{
			Time:    time.Now(),
			Level:   slog.LevelInfo,
			Source:  "bench",
			Message: fmt.Sprintf("event %d", i),
		}
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := Export(&nullWriter{}, entries, FormatCSV); err != nil {
			b.Fatal(err)
		}
	}
}

// nullWriter - приёмник в никуда для бенчмарков экспорта.
type nullWriter struct{}

func (nullWriter) Write(p []byte) (int, error) { return len(p), nil }

// EOF: "bench_test.go"
