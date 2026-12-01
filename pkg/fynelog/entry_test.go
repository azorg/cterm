// File: "entry_test.go"

package fynelog

import (
	"log/slog"
	"testing"
	"time"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_LevelLabel - метки уровней, включая расширенные (FLOOD..FATAL).
func Test_LevelLabel(t *testing.T) {
	cases := map[slog.Level]string{
		slog.Level(-20): "FLOOD",
		slog.Level(-8):  "TRACE",
		slog.Level(-4):  "DEBUG",
		slog.Level(0):   "INFO",
		slog.Level(2):   "INFO",
		slog.Level(4):   "WARN",
		slog.Level(8):   "ERROR",
		slog.Level(10):  "CRIT",
		slog.Level(16):  "FATAL",
	}
	for lvl, want := range cases {
		require.Equal(t, want, LevelLabel(lvl), "уровень %v", lvl)
	}
}

// Test_Entry_String - строка записи: время, уровень, источник, поля;
// значения с пробелами квотируются.
func Test_Entry_String(t *testing.T) {
	e := Entry{
		Time:    time.Date(2026, 12, 1, 10, 2, 3, 500000000, time.UTC),
		Level:   slog.LevelError,
		Source:  "auth",
		Message: "login failed",
		Fields: []Field{
			{Key: "user", Value: "bob"},
			{Key: "reason", Value: "bad password"},
		},
	}

	got := e.String()
	require.Contains(t, got, "10:02:03.500")
	require.Contains(t, got, "ERROR")
	require.Contains(t, got, "auth: login failed")
	require.Contains(t, got, "user=bob")
	require.Contains(t, got, `reason="bad password"`)
}

// Test_Entry_String_NoTimeNoSource - необязательные части опускаются.
func Test_Entry_String_NoTimeNoSource(t *testing.T) {
	e := Entry{Level: slog.LevelInfo, Message: "hello"}
	require.Equal(t, "INFO  hello", e.String())
}

// EOF: "entry_test.go"
