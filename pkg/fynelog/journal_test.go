// File: "journal_test.go"

package fynelog

import (
	"bytes"
	"log/slog"
	"testing"

	"fyne.io/fyne/v2/test"
	"github.com/azorg/cterm/pkg/testify/require"
)

// newTestJournal создаёт журнал в тестовом приложении Fyne.
func newTestJournal(t *testing.T, cfg Config) *Journal {
	t.Helper()
	app := test.NewApp()
	t.Cleanup(app.Quit)

	j := NewJournal(cfg)
	w := test.NewWindow(j)
	t.Cleanup(w.Close)
	return j
}

// Test_Journal_Append - записи попадают в вид и буфер.
func Test_Journal_Append(t *testing.T) {
	j := newTestJournal(t, Config{Capacity: 10})

	j.Append(
		Entry{Level: slog.LevelInfo, Message: "one"},
		Entry{Level: slog.LevelError, Message: "two"},
	)

	require.Equal(t, 2, j.Len())
	require.Equal(t, 2, j.ViewLen())
	require.Equal(t, "two", j.Entries()[1].Message)
}

// Test_Journal_Filter - фильтр меняет видимое число, буфер не меняется.
func Test_Journal_Filter(t *testing.T) {
	j := newTestJournal(t, Config{Capacity: 10})
	j.Append(
		Entry{Level: slog.LevelInfo, Message: "i"},
		Entry{Level: slog.LevelWarn, Message: "w"},
		Entry{Level: slog.LevelError, Message: "e"},
	)

	j.SetFilter(Filter{MinLevel: slog.LevelWarn})
	require.Equal(t, 3, j.Len())
	require.Equal(t, 2, j.ViewLen())

	j.SetFilter(Filter{Text: "e"})
	require.Equal(t, 1, j.ViewLen())

	j.SetFilter(Filter{})
	require.Equal(t, 3, j.ViewLen())
}

// Test_Journal_Pause - на паузе вид не меняется, буфер растёт; после
// снятия паузы вид догоняет.
func Test_Journal_Pause(t *testing.T) {
	j := newTestJournal(t, Config{Capacity: 10})
	j.Append(Entry{Message: "before"})

	j.SetPaused(true)
	require.True(t, j.Paused())
	j.Append(Entry{Message: "during"})
	require.Equal(t, 2, j.Len())
	require.Equal(t, 1, j.ViewLen())

	j.SetPaused(false)
	require.False(t, j.Paused())
	require.Equal(t, 2, j.ViewLen())
}

// Test_Journal_Clear - очистка буфера и вида.
func Test_Journal_Clear(t *testing.T) {
	j := newTestJournal(t, Config{Capacity: 10})
	j.Append(Entry{Message: "x"})
	j.Clear()

	require.Equal(t, 0, j.Len())
	require.Equal(t, 0, j.ViewLen())
}

// Test_Journal_Follow - переключение автопрокрутки.
func Test_Journal_Follow(t *testing.T) {
	j := newTestJournal(t, Config{Capacity: 10, Follow: true})
	require.True(t, j.Follow())

	j.SetFollow(false)
	require.False(t, j.Follow())
}

// Test_Journal_Export - экспорт видимых записей из виджета.
func Test_Journal_Export(t *testing.T) {
	j := newTestJournal(t, Config{Capacity: 10})
	j.Append(
		Entry{Level: slog.LevelInfo, Message: "shown"},
		Entry{Level: slog.LevelDebug, Message: "hidden"},
	)
	j.SetFilter(Filter{MinLevel: slog.LevelInfo})

	var b bytes.Buffer
	require.NoError(t, j.Export(&b, FormatText))
	require.Contains(t, b.String(), "shown")
	require.NotContains(t, b.String(), "hidden")
}

// EOF: "journal_test.go"
