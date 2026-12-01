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
		b.WriteString(e.Source)
		b.WriteString(": ")
	}
	b.WriteString(e.Message)
	for _, f := range e.Fields {
		b.WriteByte(' ')
		b.WriteString(f.Key)
		b.WriteByte('=')
		if strings.ContainsAny(f.Value, " \t\n\"") {
			b.WriteString(fmt.Sprintf("%q", f.Value))
		} else {
			b.WriteString(f.Value)
		}
	}
	return b.String()
}

// EOF: "entry.go"
