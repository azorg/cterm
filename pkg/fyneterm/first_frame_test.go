// File: "first_frame_test.go"

package fyneterm

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// Тесты «вывод пришёл во время сборки первого кадра» (баг 0026).
//
// Новый виджет терминала (новая вкладка) рисуется первый раз, когда Fyne
// запросит пиксели полос кадра: кадр собирается из снимка экрана, и только
// после этого виджет считается отрисованным. Вывод программы (приглашение
// оболочки), пришедший в это окно, заказать перерисовкой нельзя (кадр
// заказать ещё некуда), и он пропадал навсегда: в новой вкладке оставалась
// пустая строка, виден был только курсор. Тесты фиксируют: такой кадр
// повторяется, а кадр, собранный ПОСЛЕ вывода, не повторяется зря.

// stubPlanRepaint подменяет заказ кадра счётчиком: тестовому драйверу
// фоновый кадр не нужен (он выполнил бы fyne.Do в чужой горутине, см.
// noScheduledRefresh), а проверить нужно сам факт заявки. Подменяется только
// planRepaint: он вызывается из отрисовки (одна горутина), тогда как
// canvasScaleOf читают и горутины вывода - подмена общего указателя давала
// бы гонку между тестами.
func stubPlanRepaint(t *testing.T) *int {
	t.Helper()
	planned := 0
	old := planRepaint
	planRepaint = func(*Terminal) { planned++ }
	t.Cleanup(func() { planRepaint = old })
	return &planned
}

// firstFrameWidget готовит виджет новой вкладки: кадра ещё не было, кадр
// рисует драйвер Fyne (отложенный кадр разрешён), полосы нарезаны под
// размер виджета.
//
// Виджет вне полотна - как настоящая новая вкладка до первого кадра, поэтому
// canvasScaleOf возвращает 0 и запрос перерисовки ставится «в отложенные».
// Сеанс закрывается по завершении теста: иначе горутина чтения живёт дальше и
// обращается к общим переменным пакета (см. stubPlanRepaint).
func firstFrameWidget(t *testing.T) (*Terminal, *renderer) {
	t.Helper()
	w, sess := newTestTerminal(t, 20, 5, DefaultConfig())
	t.Cleanup(func() { _ = sess.Close() })
	w.noScheduledRefresh = false
	w.mu.Lock()
	w.painted = false
	w.mu.Unlock()
	r, ok := w.CreateRenderer().(*renderer)
	require.True(t, ok)
	r.Layout(fyne.NewSize(200, 95))
	require.True(t, len(r.strips) > 0)
	return w, r
}

// deferred возвращает текущее число отложенных запросов: раскладка виджета
// сама меняет сетку и просит кадр, поэтому сравнивать нужно прирост.
func deferred(w *Terminal) uint64 { return w.deferredReq.Load() }

// Test_FirstFrame_OutputDuringComposeRepaints: приглашение оболочки пришло,
// пока кадр собирался, - кадр повторяется, иначе строки приглашения не
// видно (баг 0026).
func Test_FirstFrame_OutputDuringComposeRepaints(t *testing.T) {
	planned := stubPlanRepaint(t)
	w, r := firstFrameWidget(t)

	// Кадр собран (снимок экрана сделан) - Fyne ещё не забрал пиксели.
	r.compose(r.seq)
	// Оболочка напечатала приглашение: заказать кадр нельзя, первого кадра
	// ещё не было.
	base := deferred(w)
	// Запись в движок вызывает cb.Damage -> scheduleRefresh (как вывод pty).
	_, _ = w.term.Write([]byte("user@host:~$ "))
	require.True(t, deferred(w) > base, "запрос отложен")
	require.False(t, w.pending.Load(),
		"до первого кадра кадр не ставится в очередь")

	// Fyne запросил пиксели полосы - кадр отдан, но вывода в нём нет.
	r.drawStrip(r.strips[0])
	require.Equal(t, 1, *planned, "кадр без вывода повторяется")
	require.True(t, w.painted, "кадр отмечен как отрисованный")

	// Следующий цикл отрисовки покрывает вывод - лишних заявок нет.
	r.seq++
	r.drawStrip(r.strips[1])
	require.Equal(t, 1, *planned)
}

// Test_FirstFrame_OutputBeforeComposeNoExtraRepaint: вывод, пришедший ДО
// сборки кадра, уже в нём есть - повторять кадр не нужно.
func Test_FirstFrame_OutputBeforeComposeNoExtraRepaint(t *testing.T) {
	planned := stubPlanRepaint(t)
	w, r := firstFrameWidget(t)

	base := deferred(w)
	_, _ = w.term.Write([]byte("user@host:~$ "))
	require.True(t, deferred(w) > base)

	r.drawStrip(r.strips[0])
	require.Equal(t, 0, *planned, "вывод попал в первый же кадр")
	require.True(t, w.painted)
}

// Test_FirstFrame_NoOutputNoRepaint: без вывода первый кадр не повторяется.
func Test_FirstFrame_NoOutputNoRepaint(t *testing.T) {
	planned := stubPlanRepaint(t)
	w, r := firstFrameWidget(t)

	base := deferred(w)
	r.drawStrip(r.strips[0])
	require.Equal(t, 0, *planned)
	require.Equal(t, base, deferred(w), "лишних отложенных запросов нет")
	require.True(t, w.painted, "кадр отмечен как отрисованный")
}

// Test_FirstFrame_OutputAfterFrameNotDeferred: после первого кадра запрос
// перерисовки не считается потерянным (обычный путь - очередь кадров).
func Test_FirstFrame_OutputAfterFrameNotDeferred(t *testing.T) {
	planned := stubPlanRepaint(t)
	w, r := firstFrameWidget(t)

	r.drawStrip(r.strips[0])
	require.Equal(t, 0, *planned)
	require.True(t, w.painted)

	// Тестовый режим: отложенный кадр не заказывается, но и «потерянным»
	// запрос не считается - в приложении он ставится в очередь.
	base := deferred(w)
	w.noScheduledRefresh = true
	_, _ = w.term.Write([]byte("ls"))
	require.Equal(t, base, deferred(w), "запрос не считается потерянным")
	require.Equal(t, 0, *planned)
}

// Test_FirstFrame_NoSessionNoRequest: без сеанса (виджет до StartPTY)
// перерисовка не заказывается и не считается.
func Test_FirstFrame_NoSessionNoRequest(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	planned := stubPlanRepaint(t)

	term, err := vt.New(20, 5)
	require.NoError(t, err)
	cfg := DefaultConfig()
	cfg.Terminal = term
	w, err := NewTerminal(cfg)
	require.NoError(t, err)
	w.noScheduledRefresh = false

	w.scheduleRefresh()
	require.Equal(t, uint64(0), w.deferredReq.Load())
	require.False(t, w.pending.Load())
	require.Equal(t, 0, *planned)
}
