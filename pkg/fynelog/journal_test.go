// File: "journal_test.go"

package fynelog

import (
	"bytes"
	"log/slog"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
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

// Test_Journal_RowLayout - строки списка не накладываются друг на друга:
// после заполнения переиспользованного шаблона строки раскладка
// пересчитывается, поэтому время, источник и сообщение стоят
// последовательно, а не в одной точке.
func Test_Journal_RowLayout(t *testing.T) {
	j := newTestJournal(t, Config{Capacity: 10})
	j.Append(Entry{
		Time:    time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC),
		Level:   slog.LevelInfo,
		Source:  "demo",
		Message: "событие",
	})

	// Так же, как widget.List: шаблон строки получает размер ДО того,
	// как UpdateItem заполнит его текстом.
	box, ok := j.createItem().(*fyne.Container)
	require.True(t, ok)
	box.Resize(fyne.NewSize(400, 30))
	j.updateItem(0, box)

	const fields = 4 // уровень, время, источник, сообщение

	// Ширина, которую занимает текст поля: canvas.Text сообщает её в
	// MinSize, у widget.Label с Truncation=Clip MinSize - только отступы.
	textWidth := func(o fyne.CanvasObject) float32 {
		if l, ok := o.(*widget.Label); ok {
			return fyne.MeasureText(l.Text,
				theme.Current().Size(theme.SizeNameText),
				fyne.TextStyle{Monospace: true}).Width
		}
		return o.MinSize().Width
	}

	prevRight := float32(0)
	for i, o := range box.Objects {
		left := o.Position().X
		require.True(t, left >= prevRight,
			"field %d starts at %.1f, previous field ends at %.1f",
			i, left, prevRight)
		if i < fields-1 { // сообщение обрезается по остатку строки
			require.True(t, o.Size().Width >= textWidth(o),
				"field %d width %.1f is less than its text width %.1f",
				i, o.Size().Width, textWidth(o))
		}
		prevRight = left + o.Size().Width
	}

	// Колонка времени выровнена: у разных уровней время начинается в
	// одной точке, а не сдвигается вслед за шириной метки уровня.
	j.Append(Entry{
		Time:    time.Date(2026, 12, 2, 12, 0, 1, 0, time.UTC),
		Level:   slog.LevelError,
		Message: "ошибка",
	})
	second, ok := j.createItem().(*fyne.Container)
	require.True(t, ok)
	second.Resize(fyne.NewSize(400, 30))
	j.updateItem(1, second)
	require.Equal(t, box.Objects[1].Position().X, second.Objects[1].Position().X)
}

// EOF: "journal_test.go"
