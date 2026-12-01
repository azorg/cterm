// File: "filter.go"

package fynelog

import (
	"log/slog"
	"strings"
)

// Filter - условия отбора записей. Нулевое значение пропускает всё:
// MinLevel=0 (INFO и выше), MaxLevel=0 означает "без верхней границы".
type Filter struct {
	// MinLevel - минимальный уровень (записи ниже отбрасываются).
	MinLevel slog.Level

	// MaxLevel - максимальный уровень; 0 - без ограничения.
	MaxLevel slog.Level

	// Source - подстрока источника (без учёта регистра); "" - любой.
	Source string

	// Text - подстрока в тексте записи, источнике или полях
	// (без учёта регистра); "" - любой.
	Text string
}

// Match сообщает, попадает ли запись под фильтр.
func (f Filter) Match(e Entry) bool {
	if e.Level < f.MinLevel {
		return false
	}
	if f.MaxLevel != 0 && e.Level > f.MaxLevel {
		return false
	}
	if f.Source != "" &&
		!strings.Contains(strings.ToLower(e.Source), strings.ToLower(f.Source)) {
		return false
	}
	if f.Text != "" && !f.matchText(e) {
		return false
	}
	return true
}

// matchText ищет подстроку в сообщении, источнике и значениях полей.
func (f Filter) matchText(e Entry) bool {
	needle := strings.ToLower(f.Text)
	if strings.Contains(strings.ToLower(e.Message), needle) ||
		strings.Contains(strings.ToLower(e.Source), needle) {
		return true
	}
	for _, fl := range e.Fields {
		if strings.Contains(strings.ToLower(fl.Key), needle) ||
			strings.Contains(strings.ToLower(fl.Value), needle) {
			return true
		}
	}
	return false
}

// FilterEntries возвращает записи, прошедшие фильтр (порядок сохраняется).
func FilterEntries(entries []Entry, f Filter) []Entry {
	out := make([]Entry, 0, len(entries))
	for _, e := range entries {
		if f.Match(e) {
			out = append(out, e)
		}
	}
	return out
}

// EOF: "filter.go"
