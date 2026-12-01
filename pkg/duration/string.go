// File: "string.go"

package duration

import (
	"strconv"
	"strings"
	"time"
)

// String преобразует Duration к строке
func (d Duration) String() string {
	return time.Duration(d).String()
}

// Parse парсит строку с задержкой.
// Поддерживаются форматы:
//   - 1ms, 10us, 3s, 1000ns, ...
//   - 1000, 1000_0000, ... [ns]
func Parse(s string) (Duration, error) {
	s = strings.ReplaceAll(s, "_", "")
	d, err := time.ParseDuration(s)
	if err != nil { // пробовать как float64 [ns]
		if ns, err := strconv.ParseFloat(s, 64); err == nil {
			return Duration(time.Duration(ns) * time.Nanosecond), nil
		}
	}
	return Duration(d), err
}

// ParseOr парсит строку с задержкой, возвращая fallback при ошибке
func ParseOr(s string, fallback time.Duration) Duration {
	if d, err := Parse(s); err == nil {
		return d
	}
	return Duration(fallback)
}

// EOF: "string.go"
