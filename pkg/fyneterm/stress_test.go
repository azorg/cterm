// File: "stress_test.go"

package fyneterm

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/azorg/cterm/pkg/proc"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
	"github.com/creack/pty"
)

/*
Стресс-сценарии: реальные программы с большим объёмом вывода (SPEC Q3, T8).

Зачем: «find / иногда падает» - это либо паника в разборе/отрисовке, либо
переполнение истории, либо гонка между чтением pty, ресайзом и кадром.
Юнит-тесты с PipeSession такое не ловят: там нет настоящего pty, реальных
SIGWINCH и мегабайтов вывода.

Прогон долгий (десятки секунд) и зависит от машины, поэтому по умолчанию
тесты пропускаются: включаются переменной окружения

	CTERM_STRESS=1 go test -race -run Test_Stress -timeout 40m ./pkg/fyneterm/

Падение паники в горутине чтения роняет весь процесс теста - это и есть
проверка «не падает».
*/

// stressEnabled пропускает сценарий, если стресс не запрошен явно.
func stressEnabled(t *testing.T) {
	t.Helper()
	if os.Getenv("CTERM_STRESS") == "" {
		t.Skip("stress test: set CTERM_STRESS=1 to run")
	}
	if runtime.GOOS == "windows" {
		t.Skip("pty недоступен: ConPTY не реализован (SPEC X3)")
	}
}

// stressBudget - сколько ждать вывода find / (дальше - просто закрываем).
const stressBudget = 60 * time.Second

// stressCommand возвращает тяжёлую команду: по умолчанию find / (как у
// пользователя), можно переопределить для отладки.
func stressCommand() (string, []string) {
	if cmd := os.Getenv("CTERM_STRESS_CMD"); cmd != "" {
		return "sh", []string{"-c", cmd}
	}
	return "find", []string{"/"}
}

// Test_Stress_FindRoot_Engine - движок без GUI: мегабайты вывода find /
// разбираются без паник, история не превышает заданную глубину (SPEC T8).
func Test_Stress_FindRoot_Engine(t *testing.T) {
	stressEnabled(t)

	const (
		cols, rows = 120, 40
		scrollback = 100000
	)
	cmd, args := stressCommand()
	sess, err := StartPTY(PTYOptions{Command: cmd, Args: args,
		Cols: cols, Rows: rows, Term: "xterm-256color"})
	require.NoError(t, err)
	defer func() { _ = sess.Close() }()

	term, err := vt.New(cols, rows)
	require.NoError(t, err)
	term.SetScrollback(scrollback)

	var total int64
	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 64*1024)
		for {
			n, err := sess.Read(buf)
			if n > 0 {
				total += int64(n)
				if _, werr := term.Write(buf[:n]); werr != nil {
					t.Errorf("terminal write: %v", werr)
					return
				}
			}
			if err != nil {
				return
			}
		}
	}()

	select {
	case <-done:
	case <-time.After(stressBudget):
		// find / может идти дольше: не ошибка, закрываем и проверяем,
		// что накопленное состояние цело.
		_ = sess.Close()
		<-done
	}
	term.Flush()

	require.True(t, total > 0, "вывод программы получен")
	require.True(t, term.ScrollbackLen() <= scrollback,
		"история не превышает глубину: %d", term.ScrollbackLen())
	gotCols, gotRows := term.Size()
	require.Equal(t, cols, gotCols)
	require.Equal(t, rows, gotRows)
	if total > 0 {
		t.Logf("прочитано %d байт, история %d строк", total, term.ScrollbackLen())
	}
}

// Test_Stress_FindRoot_Widget - полный путь виджета: чтение pty, разбор,
// кадр. Проверяется, что виджет жив после мегабайтов вывода (SPEC Q3).
func Test_Stress_FindRoot_Widget(t *testing.T) {
	stressEnabled(t)

	app := test.NewApp()
	t.Cleanup(app.Quit)

	const cols, rows = 120, 40
	term, err := vt.New(cols, rows)
	require.NoError(t, err)
	cmd, args := stressCommand()
	sess, err := StartPTY(PTYOptions{Command: cmd, Args: args,
		Cols: cols, Rows: rows, Term: "xterm-256color"})
	require.NoError(t, err)
	t.Cleanup(func() { _ = sess.Close() })

	w, err := NewTerminal(Config{Terminal: term, Session: sess,
		Scrollback: 100000})
	require.NoError(t, err)
	w.Resize(fyne.NewSize(float32(cols)*float32(w.cellW),
		float32(rows)*float32(w.cellH)))

	// Ждём завершения процесса (или бюджет) и убеждаемся, что виджет
	// продолжает работать: размер сетки на месте, кадр рисуется.
	waitDone := make(chan error, 1)
	go func() { waitDone <- sess.Wait() }()
	select {
	case <-waitDone:
	case <-time.After(stressBudget):
		_ = sess.Close()
	}
	w.refresh()

	gotCols, gotRows := w.GridSize()
	require.True(t, gotCols > 0 && gotRows > 0, "сетка жива: %dx%d",
		gotCols, gotRows)
	require.True(t, term.ScrollbackLen() <= 100000,
		"история не превышает глубину: %d", term.ScrollbackLen())
	t.Logf("история %d строк, сетка %dx%d", term.ScrollbackLen(),
		gotCols, gotRows)
}

// Test_Stress_ResizeWhileOutput - ресайз во время флуда: SIGWINCH,
// пересчёт сетки и кадры не должны давать гонок и паник (SPEC T11, Q3).
func Test_Stress_ResizeWhileOutput(t *testing.T) {
	stressEnabled(t)

	app := test.NewApp()
	t.Cleanup(app.Quit)

	term, err := vt.New(100, 30)
	require.NoError(t, err)
	cmd, args := stressCommand()
	sess, err := StartPTY(PTYOptions{Command: cmd, Args: args,
		Cols: 100, Rows: 30, Term: "xterm-256color"})
	require.NoError(t, err)
	t.Cleanup(func() { _ = sess.Close() })

	w, err := NewTerminal(Config{Terminal: term, Session: sess,
		Scrollback: 10000})
	require.NoError(t, err)

	// Метрики клетки берём один раз: в горутине их читать нельзя
	// (шрифт может смениться - это гонка).
	cw, ch := w.CellSize()
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		sizes := [][2]int{{100, 30}, {40, 10}, {132, 43}, {20, 5}, {1, 1}}
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			case <-time.After(15 * time.Millisecond):
			}
			size := sizes[i%len(sizes)]
			fyne.Do(func() {
				w.Resize(fyne.NewSize(
					float32(float64(size[0])*cw),
					float32(float64(size[1])*ch)))
			})
		}
	}()

	done := make(chan error, 1)
	go func() { done <- sess.Wait() }()
	select {
	case <-done:
	case <-time.After(stressBudget):
		_ = sess.Close()
	}
	close(stop)
	wg.Wait()

	cols, rows := w.GridSize()
	require.True(t, cols > 0 && rows > 0, "сетка жива: %dx%d", cols, rows)
}

// startPTY запускает команду в псевдотерминале (для тестов сеанса).
func startPTY(cmd *exec.Cmd) (*os.File, error) { return pty.Start(cmd) }

// Test_PTY_CloseDuringResize - регресс гонки, найденной стресс-прогоном
// (баг 0023): Resize (ioctl по дескриптору pty) и Close шли без общей
// блокировки, и os.File.Fd() обращался к уже закрытому файлу. Тест не
// требует CTERM_STRESS: он быстрый и проверяется обычным `-race`.
func Test_PTY_CloseDuringResize(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("pty недоступен: ConPTY не реализован (SPEC X3)")
	}
	cmd := exec.Command("sleep", "30")
	f, err := startPTY(cmd)
	if err != nil {
		t.Skipf("pty недоступен: %v", err)
	}
	sess := &ptySession{f: f, cmd: cmd}
	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()

	// Пока одна горутина ресайзит, другая закрывает сеанс: до исправления
	// -race ловил гонку в os.File, после - Resize получает ErrSessionClosed.
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 2000; i++ {
			err := sess.Resize(80+i%40, 24+i%10)
			if err != nil && !errors.Is(err, ErrSessionClosed) {
				t.Errorf("resize: %v", err)
				return
			}
		}
	}()
	go func() {
		defer wg.Done()
		_ = sess.Close()
	}()
	wg.Wait()

	// После закрытия операции с дескриптором отвергаются, а не паникуют.
	require.ErrorIs(t, sess.Resize(80, 24), ErrSessionClosed)
	_, err = sess.ProcInfo()
	require.ErrorIs(t, err, proc.ErrNoProcess)
	require.NoError(t, sess.Close(), "повторное закрытие - без ошибки")
}

// Test_PTY_WaitIdempotent - регресс: Wait вызывают и приложение (--wait),
// и контейнер вкладок (watch). Повторный cmd.Wait() давал
// «waitid: no child processes» и ломал код возврата (SPEC C4).
func Test_PTY_WaitIdempotent(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("pty недоступен: ConPTY не реализован (SPEC X3)")
	}
	cmd := exec.Command("true")
	f, err := startPTY(cmd)
	if err != nil {
		t.Skipf("pty недоступен: %v", err)
	}
	defer f.Close()
	sess := &ptySession{f: f, cmd: cmd}

	require.NoError(t, sess.Wait(), "код возврата true - 0")
	require.NoError(t, sess.Wait(), "повторный Wait возвращает тот же результат")

	cmd2 := exec.Command("sh", "-c", "exit 3")
	f2, err := startPTY(cmd2)
	require.NoError(t, err)
	defer f2.Close()
	sess2 := &ptySession{f: f2, cmd: cmd2}
	err = sess2.Wait()
	require.Error(t, err)
	require.Equal(t, err.Error(), sess2.Wait().Error(),
		"повторный Wait отдаёт ту же ошибку")
}

// EOF: "stress_test.go"
