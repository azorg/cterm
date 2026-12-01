// File: "filter_test.go"

package fynelog

import (
	"log/slog"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_Filter_Levels - отбор по уровню (min/max).
func Test_Filter_Levels(t *testing.T) {
	entries := []Entry{
		{Level: slog.LevelDebug, Message: "d"},
		{Level: slog.LevelInfo, Message: "i"},
		{Level: slog.LevelWarn, Message: "w"},
		{Level: slog.LevelError, Message: "e"},
	}

	got := FilterEntries(entries, Filter{MinLevel: slog.LevelWarn})
	require.Equal(t, 2, len(got))
	require.Equal(t, "w", got[0].Message)

	got = FilterEntries(entries, Filter{
		MinLevel: slog.LevelInfo, MaxLevel: slog.LevelWarn,
	})
	require.Equal(t, 2, len(got))
	require.Equal(t, "i", got[0].Message)
	require.Equal(t, "w", got[1].Message)
}

// Test_Filter_SourceAndText - источник и подстрока (регистр не важен,
// включая значения полей).
func Test_Filter_SourceAndText(t *testing.T) {
	entries := []Entry{
		{Source: "auth", Message: "login ok"},
		{Source: "ssh", Message: "AUTH failed", Fields: []Field{
			{Key: "User", Value: "Bob"},
		}},
	}

	got := FilterEntries(entries, Filter{Source: "AU"})
	require.Equal(t, 1, len(got))
	require.Equal(t, "auth", got[0].Source)

	got = FilterEntries(entries, Filter{Text: "bob"})
	require.Equal(t, 1, len(got))
	require.Equal(t, "ssh", got[0].Source)

	got = FilterEntries(entries, Filter{Text: "auth"})
	require.Equal(t, 2, len(got)) // источник auth + текст AUTH
}

// Test_Filter_Empty - нулевой фильтр пропускает всё.
func Test_Filter_Empty(t *testing.T) {
	entries := []Entry{{Level: slog.LevelInfo, Message: "x"}}
	require.True(t, (Filter{}).Match(entries[0]))
	require.Equal(t, 1, len(FilterEntries(entries, Filter{})))
}

// EOF: "filter_test.go"
