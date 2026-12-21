// File: "export.go"

package fynelog

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// Format - формат экспорта.
type Format int

const (
	// FormatText - по строке на запись (Entry.String).
	FormatText Format = iota

	// FormatCSV - CSV с колонками time, level, source, message, fields.
	FormatCSV

	// FormatJSON - массив объектов JSON.
	FormatJSON
)

// String реализует fmt.Stringer для удобной диагностики.
func (f Format) String() string {
	switch f {
	case FormatCSV:
		return "csv"
	case FormatJSON:
		return "json"
	default:
		return "text"
	}
}

// Export записывает записи в w в заданном формате.
func Export(w io.Writer, entries []Entry, format Format) error {
	switch format {
	case FormatCSV:
		return exportCSV(w, entries)
	case FormatJSON:
		return exportJSON(w, entries)
	default:
		return exportText(w, entries)
	}
}

// exportText пишет по строке на запись.
func exportText(w io.Writer, entries []Entry) error {
	bw := bufio.NewWriter(w)
	for _, e := range entries {
		if _, err := fmt.Fprintln(bw, e.String()); err != nil {
			return err
		}
	}
	return bw.Flush()
}

// exportCSV пишет CSV с заголовком.
func exportCSV(w io.Writer, entries []Entry) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{
		"time", "level", "source", "message", "fields",
	}); err != nil {
		return err
	}
	for _, e := range entries {
		timeStr := ""
		if !e.Time.IsZero() {
			timeStr = e.Time.Format("2006-01-02T15:04:05.000Z07:00")
		}
		if err := cw.Write([]string{
			timeStr,
			LevelLabel(e.Level),
			csvCell(e.Source),
			csvCell(e.Message),
			csvCell(fieldsString(e.Fields)),
		}); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// csvCell обезвреживает поле CSV: удаляет управляющие/Bidi/Cf и
// экранирует формульные префиксы (аудит AUD-2-14, CWE-1236).
func csvCell(s string) string {
	s = escapeLogString(s)
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

// fieldsString склеивает поля "key=value" через пробел (с очисткой).
func fieldsString(fields []Field) string {
	out := ""
	for i, f := range fields {
		if i > 0 {
			out += " "
		}
		out += escapeLogString(f.Key) + "=" + escapeLogString(f.Value)
	}
	return out
}

// exportJSON пишет массив объектов (по одному на запись).
type jsonEntry struct {
	Time    string            `json:"time,omitempty"`
	Level   string            `json:"level"`
	Source  string            `json:"source,omitempty"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func exportJSON(w io.Writer, entries []Entry) error {
	out := make([]jsonEntry, 0, len(entries))
	for _, e := range entries {
		je := jsonEntry{
			Level:   LevelLabel(e.Level),
			Source:  escapeLogString(e.Source),
			Message: escapeLogString(e.Message),
		}
		if !e.Time.IsZero() {
			je.Time = e.Time.Format("2006-01-02T15:04:05.000Z07:00")
		}
		if len(e.Fields) > 0 {
			je.Fields = make(map[string]string, len(e.Fields))
			for _, f := range e.Fields {
				je.Fields[escapeLogString(f.Key)] = escapeLogString(f.Value)
			}
		}
		out = append(out, je)
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

// EOF: "export.go"
