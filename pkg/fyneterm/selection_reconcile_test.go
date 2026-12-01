// File: "selection_reconcile_test.go"

package fyneterm

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"github.com/azorg/cterm/pkg/testify/require"
)

// drawTestFrame рисует кадр (как реальный Render), чтобы выполнить
// согласование выделения с содержимым экрана.
func drawTestFrame(t *testing.T, w *Terminal, cols, rows int) {
	t.Helper()
	cw, ch := w.CellSize()
	require.True(t, cw > 0 && ch > 0, "метрики клетки ещё не готовы")
	w.drawFrame(int(cw*float64(cols)), int(ch*float64(rows)))
}

// Test_Selection_AltScreenClearedOnChange - регресс бага 0240: в
// alternate screen (vim/mc) программа перерисовывает те же клетки;
// терминал обязан СНЯТЬ выделение, если текст под ним изменился
// (иначе подсветка «висит» над чужим текстом - как в xterm/VTE).
func Test_Selection_AltScreenClearedOnChange(t *testing.T) {
	w, sess := newTestTerminal(t, 20, 4, selectionConfig())
	sess.Feed([]byte("\x1b[?1049halt screen\r\nsecond line"))
	waitOutput(t, w, "second line")
	require.True(t, w.Terminal().Modes().AltScreen,
		"alternate screen должен быть включён (DECSET 1049)")

	// Выделяем "alt" в первой строке (0:3); абсолютные индексы в
	// alternate screen совпадают со строками экрана.
	w.sel = selection{active: true, start: 0, end: 2}
	drawTestFrame(t, w, 20, 4)
	require.Equal(t, "alt", w.SelectionText())
	require.False(t, w.selSnap == nil || len(w.selSnap) == 0,
		"снимок строк под выделением должен быть снят")

	// Программа перерисовывает эту же строку.
	sess.Feed([]byte("\x1b[H\x1b[2Krewritten"))
	waitOutput(t, w, "rewritten")
	drawTestFrame(t, w, 20, 4)

	require.False(t, w.sel.active,
		"выделение должно быть снято: текст под ним уничтожен")
	require.Equal(t, "", w.SelectionText())
}

// Test_Selection_AltScreenKeptWhenOtherRowChanges - изменение ДРУГОЙ
// строки не снимает выделение (как в VTE): подсветка остаётся на своём
// тексте.
func Test_Selection_AltScreenKeptWhenOtherRowChanges(t *testing.T) {
	w, sess := newTestTerminal(t, 20, 4, selectionConfig())
	sess.Feed([]byte("\x1b[?1049halt screen\r\nsecond line"))
	waitOutput(t, w, "second line")

	w.sel = selection{active: true, start: 0, end: 2}
	drawTestFrame(t, w, 20, 4)

	// Меняем ВТОРУЮ строку.
	sess.Feed([]byte("\x1b[2;1H\x1b[2Kother text"))
	waitOutput(t, w, "other text")
	drawTestFrame(t, w, 20, 4)

	require.True(t, w.sel.active,
		"выделение не должно сниматься из-за другой строки")
	require.Equal(t, "alt", w.SelectionText())
}

// Test_Selection_FollowsScrollback - normal screen: выделение в
// абсолютных строках следует за текстом при выводе/прокрутке истории
// (баг 0240: подсветка не должна оставаться на прежнем месте экрана).
func Test_Selection_FollowsScrollback(t *testing.T) {
	w, sess := newTestTerminal(t, 20, 6, selectionConfig())
	sess.Feed([]byte("line1\r\nline2\r\nline3\r\nline4\r\nline5\r\nline6"))
	waitOutput(t, w, "line6")
	require.Equal(t, 0, w.Terminal().ScrollbackLen())

	// Выделяем "line3" - строку 2 экрана (абсолютный индекс 2).
	w.sel = selection{active: true, start: 2*20 + 0, end: 2*20 + 4}
	drawTestFrame(t, w, 20, 6)
	require.Equal(t, "line3", w.SelectionText())

	// Вывод сдвигает текст вверх: строка уходит в историю, но остаётся
	// видимой на строке 1; выделение должно «переехать» вместе с текстом.
	sess.Feed([]byte("\r\nline7"))
	waitOutput(t, w, "line7")
	drawTestFrame(t, w, 20, 6)

	require.True(t, w.sel.active, "выделение не должно сниматься")
	require.Equal(t, "line3", w.SelectionText(),
		"выделенный текст должен остаться прежним")
	require.True(t, w.inSelection(0, 1, w.sel.start, w.sel.end),
		"подсветка должна следовать за текстом (строка 1)")
	require.False(t, w.inSelection(0, 2, w.sel.start, w.sel.end),
		"на прежнем месте подсветки быть не должно")
}

// Test_Selection_PlainClickClearsUnderMouseReport - одиночный клик без
// Shift снимает выделение даже когда мышь захвачена программой
// (vim/mc): иначе старое выделение нельзя было погасить (баг 0240).
func Test_Selection_PlainClickClearsUnderMouseReport(t *testing.T) {
	w, sess := newTestTerminal(t, 20, 4, selectionConfig())
	sess.Feed([]byte("hello world"))
	waitOutput(t, w, "hello world")
	enableMouseReport(t, w)

	w.sel = selection{active: true, start: 0, end: 4}
	require.Equal(t, "hello", w.SelectionText())
	sess.reset()

	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: cellPos(w, 3, 0)},
		Button:     desktop.MouseButtonPrimary,
	})
	require.True(t, len(sess.Written()) > 0,
		"событие всё равно уходит программе (захват мыши)")
	require.False(t, w.sel.active,
		"клик без Shift должен снимать выделение")
	require.Equal(t, "", w.SelectionText())
}

// Test_Selection_ClearedWhenTextOverwritten - normal screen: если
// программа перезаписала строку под выделением (не прокрутка, а
// изменение тех же клеток), выделение снимается (баг 0240).
func Test_Selection_ClearedWhenTextOverwritten(t *testing.T) {
	w, sess := newTestTerminal(t, 20, 4, selectionConfig())
	sess.Feed([]byte("hello world"))
	waitOutput(t, w, "hello world")

	w.sel = selection{active: true, start: 0, end: 4}
	drawTestFrame(t, w, 20, 4)
	require.Equal(t, "hello", w.SelectionText())

	// Та же строка перезаписывается (не сдвиг, а замена содержимого).
	sess.Feed([]byte("\r\x1b[2Kgoodbye"))
	waitOutput(t, w, "goodbye")
	drawTestFrame(t, w, 20, 4)

	require.False(t, w.sel.active,
		"выделение должно быть снято: текст перезаписан")
}

// Test_Selection_ClearedOnHistoryEviction - normal screen: пока строка
// сохраняется в истории, выделение следует за ней; когда история
// заполнена и старые строки вытесняются, текст под абсолютными
// индексами становится другим - выделение снимается (баг 0240).
func Test_Selection_ClearedOnHistoryEviction(t *testing.T) {
	w, sess := newTestTerminal(t, 20, 3, selectionConfig())
	w.Terminal().SetScrollback(3) // история: ровно 3 строки
	sess.Feed([]byte("a1\r\na2\r\na3"))
	waitOutput(t, w, "a3")

	// Выделяем "a1" (строка 0 экрана, абсолютный индекс 0).
	w.sel = selection{active: true, start: 0, end: 1}
	drawTestFrame(t, w, 20, 3)

	// Один сдвиг: a1 уходит в историю, но индекс 0 не меняется -
	// выделение следует за текстом и НЕ снимается.
	sess.Feed([]byte("\r\nb1"))
	waitOutput(t, w, "b1")
	drawTestFrame(t, w, 20, 3)
	require.True(t, w.sel.active,
		"пока текст в истории, выделение следует за ним")
	require.Equal(t, "a1", w.SelectionText())

	// Переполняем историю (больше 3 строк): a1 вытеснена, под прежним
	// абсолютным индексом уже другой текст - выделение снимается.
	sess.Feed([]byte("\r\nb2\r\nb3\r\nb4\r\nb5"))
	waitOutput(t, w, "b5")
	drawTestFrame(t, w, 20, 3)
	require.False(t, w.sel.active,
		"вытесненный текст не может оставаться выделенным")
}

// Test_Selection_ClearedOnScreenModeSwitch - переключение
// normal<->alternate screen делает координаты несопоставимыми:
// выделение снимается в обе стороны (баг 0240).
func Test_Selection_ClearedOnScreenModeSwitch(t *testing.T) {
	w, sess := newTestTerminal(t, 20, 4, selectionConfig())
	sess.Feed([]byte("shell text"))
	waitOutput(t, w, "shell text")

	w.sel = selection{active: true, start: 0, end: 4}
	drawTestFrame(t, w, 20, 4)
	require.True(t, w.sel.active)

	// Вход в alternate screen (vim/mc).
	sess.Feed([]byte("\x1b[?1049hALT"))
	waitOutput(t, w, "ALT")
	drawTestFrame(t, w, 20, 4)
	require.True(t, w.Terminal().Modes().AltScreen)
	require.False(t, w.sel.active,
		"вход в alternate screen должен снимать выделение")

	// Обратно в normal screen - тоже снимает.
	w.sel = selection{active: true, start: 0, end: 2}
	drawTestFrame(t, w, 20, 4)
	require.True(t, w.sel.active)
	sess.Feed([]byte("\x1b[?1049l"))
	waitOutput(t, w, "shell text")
	drawTestFrame(t, w, 20, 4)
	require.False(t, w.sel.active,
		"выход из alternate screen должен снимать выделение")
}

// Test_Selection_StableFramesKeepSelection - одинаковые кадры (курсор
// мигает, ничего не изменилось) не должны снимать выделение: снимок
// сравнивается с содержимым, а не «сбрасывается каждый кадр».
func Test_Selection_StableFramesKeepSelection(t *testing.T) {
	w, sess := newTestTerminal(t, 20, 4, selectionConfig())
	sess.Feed([]byte("\x1b[?1049hhovering text"))
	waitOutput(t, w, "hovering text")

	w.sel = selection{active: true, start: 0, end: 5}
	for i := 0; i < 3; i++ {
		drawTestFrame(t, w, 20, 4)
		require.True(t, w.sel.active,
			"кадр %d: выделение должно сохраняться", i+1)
		require.Equal(t, "hoveri", w.SelectionText())
	}
}

// Test_Selection_BlockClearedOnChange - прямоугольное выделение
// (Ctrl/Alt+drag) подчиняется тому же правилу: изменение строки под ним
// снимает его (баг 0240).
func Test_Selection_BlockClearedOnChange(t *testing.T) {
	w, sess := newTestTerminal(t, 20, 4, selectionConfig())
	sess.Feed([]byte("\x1b[?1049habcdefgh\r\nijklmnop"))
	waitOutput(t, w, "ijklmnop")

	// Блок: строки 0..1, колонки 0..3.
	w.sel = selection{active: true, start: 0, end: 20 + 3,
		grain: grainBlock}
	drawTestFrame(t, w, 20, 4)
	require.Equal(t, "abcd\nijkl", w.SelectionText())

	sess.Feed([]byte("\x1b[2;1H\x1b[2KZZZZ"))
	waitOutput(t, w, "ZZZZ")
	drawTestFrame(t, w, 20, 4)
	require.False(t, w.sel.active,
		"изменение строки под блоком снимает выделение")
}

// Test_Selection_ShiftClickStillExtends - контроль: Shift+клик по
// контракту бага 0146 РАСШИРЯЕТ выделение, а не снимает его (очистка
// по клику - только без Shift).
func Test_Selection_ShiftClickStillExtends(t *testing.T) {
	w, sess := newTestTerminal(t, 20, 4, selectionConfig())
	sess.Feed([]byte("\x1b[?1049halt screen text"))
	waitOutput(t, w, "alt screen text")
	enableMouseReport(t, w)

	w.sel = selection{active: true, start: 0, end: 2}
	drawTestFrame(t, w, 20, 4)

	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: cellPos(w, 8, 0)},
		Button:     desktop.MouseButtonPrimary,
		Modifier:   fyne.KeyModifierShift,
	})
	require.True(t, w.sel.active,
		"Shift+клик не должен снимать выделение")
	require.True(t, w.sel.end > 2,
		"Shift+клик должен расширять выделение до клика")
}

// Test_Selection_SurvivesViewportScroll - прокрутка истории колесом
// (ScrollBy) не меняет содержимое строк: выделение остаётся и
// по-прежнему указывает на тот же текст (баг 0240).
func Test_Selection_SurvivesViewportScroll(t *testing.T) {
	w, sess := newTestTerminal(t, 20, 6, selectionConfig())
	sess.Feed([]byte("one\r\ntwo\r\nthree\r\nfour\r\nfive\r\nsix"))
	waitOutput(t, w, "six")

	w.sel = selection{active: true, start: 3*20 + 0, end: 3*20 + 3}
	drawTestFrame(t, w, 20, 6)
	require.Equal(t, "four", w.SelectionText())

	sess.Feed([]byte("\r\nseven\r\neight"))
	waitOutput(t, w, "eight")
	drawTestFrame(t, w, 20, 6)
	w.ScrollBy(2) // уходим в историю
	drawTestFrame(t, w, 20, 6)

	require.True(t, w.sel.active,
		"прокрутка вьюпорта не должна снимать выделение")
	require.Equal(t, "four", w.SelectionText(),
		"выделение по-прежнему указывает на тот же текст")
}

// EOF: "selection_reconcile_test.go"
