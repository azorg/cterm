// File: "export_test.go"

package fynelog

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/azorg/cterm/pkg/testify/require"
)

// sampleEntries - набор записей для экспорта.
func sampleEntries() []Entry {
	return []Entry{
		{
			Time:    time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC),
			Level:   slog.LevelInfo,
			Source:  "app",
			Message: "started",
		},
		{
			Time:    time.Date(2026, 12, 1, 10, 0, 1, 0, time.UTC),
			Level:   slog.LevelError,
			Source:  "ssh",
			Message: "auth failed",
			Fields:  []Field{{Key: "user", Value: "bob"}},
		},
	}
}

// Test_Export_Text - по строке на запись.
func Test_Export_Text(t *testing.T) {
	var b bytes.Buffer
	require.NoError(t, Export(&b, sampleEntries(), FormatText))

	lines := strings.Split(strings.TrimRight(b.String(), "\n"), "\n")
	require.Equal(t, 2, len(lines))
	require.Contains(t, lines[0], "INFO")
	require.Contains(t, lines[0], "started")
	require.Contains(t, lines[1], "ERROR")
	require.Contains(t, lines[1], "user=bob")
}

// Test_Export_CSV - заголовок и значения полей.
func Test_Export_CSV(t *testing.T) {
	var b bytes.Buffer
	require.NoError(t, Export(&b, sampleEntries(), FormatCSV))

	recs, err := csv.NewReader(&b).ReadAll()
	require.NoError(t, err)
	require.Equal(t, 3, len(recs)) // заголовок + 2 записи
	require.Equal(t, []string{"time", "level", "source", "message", "fields"}, recs[0])
	require.Equal(t, "ERROR", recs[2][1])
	require.Equal(t, "user=bob", recs[2][4])
}

// Test_Export_JSON - валидный JSON-массив с полями.
func Test_Export_JSON(t *testing.T) {
	var b bytes.Buffer
	require.NoError(t, Export(&b, sampleEntries(), FormatJSON))

	var got []map[string]any
	require.NoError(t, json.Unmarshal(b.Bytes(), &got))
	require.Equal(t, 2, len(got))
	require.Equal(t, "ERROR", got[1]["level"])
	fields, ok := got[1]["fields"].(map[string]any)
	require.True(t, ok, "fields нет: %v", got[1])
	require.Equal(t, "bob", fields["user"])
}

// Test_Format_String - имена форматов.
func Test_Format_String(t *testing.T) {
	require.Equal(t, "text", FormatText.String())
	require.Equal(t, "csv", FormatCSV.String())
	require.Equal(t, "json", FormatJSON.String())
}

// EOF: "export_test.go"
