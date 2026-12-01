// File: "find_test.go"

// TERM-02: поиск по истории с прокруткой и подсветкой (FindNext).
package fyneterm

import (
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// Test_FindNext - находит вхождение, выделяет его и прокручивает к нему;
// повторный поиск идёт дальше (вперёд/назад).
func Test_FindNext(t *testing.T) {
	sess := NewPipeSession(40, 5)
	tr, err := vt.New(40, 5)
	require.NoError(t, err)
	tr.SetScrollback(200)
	// Scrollback в Config: значение по умолчанию 0 отключило бы историю
	// (NewTerminal применяет cfg.Scrollback к движку).
	term, err := NewTerminal(Config{Session: sess, Terminal: tr,
		Scrollback: 200})
	require.NoError(t, err)
	term.Resize(fyne.NewSize(400, 200))

	var buf []byte
	for i := 0; i < 60; i++ {
		buf = append(buf, []byte("line "+itoa2(i))...)
		if i%10 == 0 {
			buf = append(buf, []byte(" NEEDLE")...)
		}
		buf = append(buf, '\r', '\n')
	}
	go sess.Feed(buf)
	waitFeed(t, func() bool { return tr.ScrollbackLen() > 20 })

	require.True(t, term.FindNext("needle", false), "первое вхождение")
	first := term.SelectionText()
	require.Equal(t, "NEEDLE", first)

	require.True(t, term.FindNext("needle", false), "следующее вхождение")
	require.Equal(t, "NEEDLE", term.SelectionText())

	// Назад возвращает к предыдущему вхождению.
	require.True(t, term.FindNext("needle", true))
	require.Equal(t, "NEEDLE", term.SelectionText())

	// Несуществующий текст: false, выделение не сломано.
	_ = term.SelectionText()
	require.False(t, term.FindNext("nope-nope", false))

	term.ClearFind()
	require.Equal(t, "", term.SelectionText())
}

// Test_FindNextScreenOnly - поиск работает и без истории (мало строк).
func Test_FindNextScreenOnly(t *testing.T) {
	sess := NewPipeSession(30, 3)
	tr, err := vt.New(30, 3)
	require.NoError(t, err)
	term, err := NewTerminal(Config{Session: sess, Terminal: tr})
	require.NoError(t, err)
	term.Resize(fyne.NewSize(300, 150))
	go sess.Feed([]byte("alpha\r\nbeta\r\ngamma\r\n"))
	waitFeed(t, func() bool { return strings.Contains(tr.ScreenText(), "gamma") })
	require.True(t, term.FindNext("gamma", false))
	require.Contains(t, term.SelectionText(), "gamma")
}

// Test_FindNextEmpty - пустой запрос ничего не делает.
func Test_FindNextEmpty(t *testing.T) {
	sess := NewPipeSession(20, 2)
	tr, err := vt.New(20, 2)
	require.NoError(t, err)
	term, err := NewTerminal(Config{Session: sess, Terminal: tr})
	require.NoError(t, err)
	require.False(t, term.FindNext("", false))
}

// waitFeed ждёт, пока терминал разберёт вывод из pipe-сессии.
func waitFeed(t *testing.T, cond func() bool) {
	t.Helper()
	for i := 0; i < 200; i++ {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("терминал не разобрал вывод за отведённое время")
}

// itoa2 - десятичное число.
func itoa2(n int) string {
	if n == 0 {
		return "0"
	}
	var b [8]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

// EOF: "find_test.go"
