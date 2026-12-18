// File: "entry.go"

package fynelog

import (
	"fmt"
	"log/slog"
	"strings"
	"time"
)

// Field - дополнительное поле записи (ключ/значение).
type Field struct {
	Key string

	Value string
}

// Entry - одна запись журнала.
type Entry struct {
	// Time - время записи (нулевое допустимо).
	Time time.Time

	// Level - уровень записи.
	Level slog.Level

	// Source - источник (имя сервиса, файл, модуль).
	Source string

	// Message - текст записи.
	Message string

	// Fields - дополнительные поля (порядок сохраняется).
	Fields []Field
}

// LevelLabel возвращает метку уровня без выравнивания (ERROR, WARN, ...).
func LevelLabel(l slog.Level) string {
	switch {
	case l <= slog.LevelDebug-8:
		return "FLOOD"
	case l < slog.LevelDebug:
		return "TRACE"
	case l < slog.LevelInfo:
		return "DEBUG"
	case l < slog.LevelWarn:
		return "INFO"
	case l < slog.LevelError:
		return "WARN"
	case l < slog.LevelError+2:
		return "ERROR"
	case l < slog.LevelError+4:
		return "CRIT"
	default:
		return "FATAL"
	}
}

// String возвращает запись одной строкой в текстовом формате:
//
//	15:04:05.000 INFO  service: сообщение key=value
func (e Entry) String() string {
	var b strings.Builder

	if !e.Time.IsZero() {
		b.WriteString(e.Time.Format("15:04:05.000"))
		b.WriteByte(' ')
	}
	b.WriteString(fmt.Sprintf("%-5s ", LevelLabel(e.Level)))
	if e.Source != "" {
		b.WriteString(escapeLogString(e.Source))
		b.WriteString(": ")
	}
	b.WriteString(escapeLogString(e.Message))
	for _, f := range e.Fields {
		b.WriteByte(' ')
		b.WriteString(escapeLogString(f.Key))
		b.WriteByte('=')
		if strings.ContainsAny(f.Value, " \t\n\"") {
			b.WriteString(fmt.Sprintf("%q", f.Value))
		} else {
			b.WriteString(escapeLogString(f.Value))
		}
	}
	return b.String()
}

// escapeLogString экранирует управляющие символы и разделители строк,
// чтобы значения полей не подменяли строки/подписи в текстовом экспорте.
func escapeLogString(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) ||
			r == 0x2028 || r == 0x2029 ||
			(r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069) {
			b.WriteString(fmt.Sprintf("\\u%04x", r))
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// EOF: "entry.go"
