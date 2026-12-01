// File: "scroll_follow_test.go"

package fyneterm

import (
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_ScrollOnKeystroke - U-7б, «Scroll on keystroke»: по умолчанию любая
// клавиша возвращает к низу; при выключенном ключе прокрутка остаётся
// там, где её оставил пользователь (ввод при этом уходит программе).
func Test_ScrollOnKeystroke(t *testing.T) {
	cfg := DefaultConfig()
	w, sess := newTestTerminal(t, 20, 5, cfg)
	feedHistory(t, w, sess, 50)

	w.ScrollBy(10)
	require.True(t, w.ScrollOffset() > 0, "прокрутились в историю")
	sess.reset()
	w.TypedRune('x')
	require.Equal(t, "x", string(sess.Written()))
	require.Equal(t, 0, w.ScrollOffset(),
		"по умолчанию клавиша возвращает к низу")

	// Выключено: ввод не двигает вид.
	cfg2 := DefaultConfig()
	cfg2.ScrollOnKeystrokeOff = true
	w2, sess2 := newTestTerminal(t, 20, 5, cfg2)
	feedHistory(t, w2, sess2, 50)
	w2.ScrollBy(10)
	before := w2.ScrollOffset()
	require.True(t, before > 0)
	sess2.reset()
	w2.TypedRune('y')
	require.Equal(t, "y", string(sess2.Written()))
	require.Equal(t, before, w2.ScrollOffset(),
		"ScrollOnKeystrokeOff: вид не двигается")
}

// Test_ScrollOnOutput - U-7б, «Scroll on output»: при включённом ключе
// новый вывод программы возвращает вид к низу; по умолчанию (выключено)
// прокрученная история не «убегает».
func Test_ScrollOnOutput(t *testing.T) {
	// По умолчанию: вывод не меняет позицию истории.
	w, sess := newTestTerminal(t, 20, 5, DefaultConfig())
	feedHistory(t, w, sess, 50)
	w.ScrollBy(10)
	pos := w.ScrollOffset()
	require.True(t, pos > 0)
	sess.Feed([]byte("more output\r\n"))
	waitOutput(t, w, "more output")
	require.Equal(t, pos, w.ScrollOffset(),
		"по умолчанию вывод не прокручивает историю")

	// Включено: вывод возвращает к низу.
	cfg := DefaultConfig()
	cfg.ScrollOnOutput = true
	w2, sess2 := newTestTerminal(t, 20, 5, cfg)
	feedHistory(t, w2, sess2, 50)
	w2.ScrollBy(10)
	require.True(t, w2.ScrollOffset() > 0)
	sess2.Feed([]byte("follow me\r\n"))
	waitOutput(t, w2, "follow me")
	// Заявка применяется в кадре (UI-поток) - рисуем кадр.
	drawTestFrame(t, w2, 20, 5)
	require.Equal(t, 0, w2.ScrollOffset(),
		"ScrollOnOutput: вывод возвращает к низу")
}

// EOF: "scroll_follow_test.go"
