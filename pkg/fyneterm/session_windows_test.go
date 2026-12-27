// File: "session_windows_test.go"

//go:build windows

package fyneterm

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

const (
	winPTYTimeout = 20 * time.Second
	winPTYCols    = 80
	winPTYRows    = 25
	winPTYNewCols = 105
	winPTYNewRows = 31
	winPTYProbe   = "-test.run=^Test_WindowsPTY_GridChild$"
)

// Убираем CSI и OSC (в том числе заголовок окна), сохраняя границы строк.
var winPTYANSI = regexp.MustCompile(`\x1b(?:\[[0-?]*[ -/]*[@-~]|\][^\x07\x1b]*(?:\x07|\x1b\x5c))`)

func winPTYPlain(raw string) string {
	return strings.ReplaceAll(winPTYANSI.ReplaceAllString(raw, ""), "\r", "")
}

func winPTYAwait[T any](t *testing.T, op string, done <-chan T) T {
	t.Helper()
	select {
	case result := <-done:
		return result
	case <-time.After(winPTYTimeout):
		t.Fatalf("%s timed out after %s", op, winPTYTimeout)
		var zero T
		return zero
	}
}

func winPTYCall(t *testing.T, op string, fn func() error) {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- fn() }()
	if err := winPTYAwait(t, op, done); err != nil {
		t.Fatalf("%s: %v", op, err)
	}
}

func winPTYStart(t *testing.T, command string, args ...string) (Session, error) {
	t.Helper()
	type result struct {
		s   Session
		err error
	}
	done := make(chan result, 1)
	go func() {
		s, err := StartPTY(PTYOptions{Command: command, Args: args, Cols: winPTYCols, Rows: winPTYRows})
		done <- result{s, err}
	}()
	r := winPTYAwait(t, "StartPTY "+command, done)
	if r.s != nil {
		t.Cleanup(func() { winPTYCall(t, "Close", r.s.Close) })
	}
	return r.s, r.err
}

type winPTYRun struct {
	Session
	wait    chan error
	output  chan string
	readErr chan error
	ready   chan struct{}
}

// Читаем одновременно с Wait: заполненный канал ConPTY может блокировать
// завершение. Close из Cleanup не должен быть нужен для получения EOF.
func winPTYOpen(t *testing.T, command string, args ...string) *winPTYRun {
	t.Helper()
	s, err := winPTYStart(t, command, args...)
	if err != nil || s == nil {
		t.Fatalf("StartPTY %q: session=%v, err=%v", command, s, err)
	}
	p := &winPTYRun{Session: s, wait: make(chan error, 1), output: make(chan string, 1),
		readErr: make(chan error, 1), ready: make(chan struct{})}
	go func() { p.wait <- s.Wait() }()
	go func() {
		var raw strings.Builder
		buf := make([]byte, 4096)
		initial := fmt.Sprintf("GRID=%dx%d;", winPTYCols, winPTYRows)
		ready := p.ready
		for {
			n, err := s.Read(buf)
			raw.Write(buf[:n])
			if ready != nil && strings.Contains(winPTYPlain(raw.String()), initial) {
				close(ready)
				ready = nil
			}
			if err != nil {
				p.output <- winPTYPlain(raw.String())
				p.readErr <- err
				return
			}
		}
	}()
	return p
}

func (p *winPTYRun) send(t *testing.T, text string) {
	t.Helper()
	winPTYCall(t, "Write", func() error {
		n, err := io.WriteString(p.Session, text)
		if err == nil && n != len(text) {
			return io.ErrShortWrite
		}
		return err
	})
}

func (p *winPTYRun) finish(t *testing.T, wantExit int) string {
	t.Helper()
	err := winPTYAwait(t, "Wait", p.wait)
	out := winPTYAwait(t, "Read until EOF", p.output)
	if readErr := <-p.readErr; readErr != io.EOF {
		t.Fatalf("Read: got %v, want EOF; output=%q", readErr, out)
	}
	var exitErr *exec.ExitError
	if wantExit == 0 && err != nil || wantExit != 0 && (!errors.As(err, &exitErr) || exitErr.ExitCode() != wantExit) {
		t.Fatalf("Wait: got %T (%v), want exit code %d; output=%q", err, err, wantExit, out)
	}
	return out
}

func Test_WindowsPTY_Cmd(t *testing.T) {
	p := winPTYOpen(t, "cmd.exe", "/d", "/q", "/k")
	p.send(t, "set /a 19+23\rexit 0\r")
	out := p.finish(t, 0)
	// set /a не обязан печатать перевод строки перед следующим приглашением.
	if !regexp.MustCompile(`(?m)^[ \t]*42([^0-9]|$)`).MatchString(out) {
		t.Fatalf("missing arithmetic result on its own line: %q", out)
	}
	winPTYCall(t, "Close after exit", p.Close) // Cleanup вызовет Close повторно.
}

func Test_WindowsPTY_ControlC(t *testing.T) {
	const settle = 500 * time.Millisecond
	p := winPTYOpen(t, "cmd.exe", "/d", "/q")
	// Не прерываем загрузку cmd до того, как он установил обработчик.
	p.send(t, "echo READY\r")
	time.Sleep(settle)
	p.send(t, "echo unfinished")
	p.send(t, "\x03")
	// Обработчик Ctrl+C может очистить очередь ввода вместе со следующей командой.
	time.Sleep(settle)
	p.send(t, "set /a 61+24\rexit 0\r")
	out := p.finish(t, 0)
	if !regexp.MustCompile(`(?m)^[ \t]*85([^0-9]|$)`).MatchString(out) {
		t.Fatalf("missing arithmetic result after Ctrl+C: %q", out)
	}
}

func Test_WindowsPTY_CloseWithoutReader(t *testing.T) {
	const fillTime = 500 * time.Millisecond
	// Нулевой шаг поддерживает непрерывный вывод. Намеренно не вызываем Read.
	s, err := winPTYStart(t, "cmd.exe", "/d", "/q", "/c", "for /l %i in (1,0,2) do echo continuous output")
	if err != nil || s == nil {
		t.Fatalf("StartPTY cmd.exe: session=%v, err=%v", s, err)
	}
	wait := make(chan error, 1)
	go func() { wait <- s.Wait() }()
	select {
	case err := <-wait:
		t.Fatalf("cmd.exe exited before Close: %v", err)
	case <-time.After(fillTime):
	}
	winPTYCall(t, "Close without reader", s.Close)
	winPTYAwait(t, "Wait after Close", wait)
}

func Test_WindowsPTY_Independent(t *testing.T) {
	a := winPTYOpen(t, "cmd.exe", "/d", "/q", "/k")
	b := winPTYOpen(t, "cmd.exe", "/d", "/q", "/k")
	a.send(t, "set /a 11+12\rexit 0\r")
	first := a.finish(t, 0)
	winPTYCall(t, "Close first session", a.Close)
	b.send(t, "set /a 31+36\rexit 0\r")
	second := b.finish(t, 0)
	one := regexp.MustCompile(`(?m)^[ \t]*23([^0-9]|$)`)
	two := regexp.MustCompile(`(?m)^[ \t]*67([^0-9]|$)`)
	if !one.MatchString(first) || two.MatchString(first) || !two.MatchString(second) || one.MatchString(second) {
		t.Fatalf("unexpected session outputs: first=%q second=%q", first, second)
	}
}

func Test_WindowsPTY_MissingCommand(t *testing.T) {
	s, err := winPTYStart(t, filepath.Join(t.TempDir(), "missing.exe"))
	if err == nil || s != nil {
		t.Fatalf("missing executable: session=%v, err=%v", s, err)
	}
}

func Test_WindowsPTY_NonzeroExit(t *testing.T) {
	p := winPTYOpen(t, "cmd.exe", "/d", "/c", "exit 23")
	const wantExit = 23
	p.finish(t, wantExit)
}

func Test_WindowsPTY_Resize(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	p := winPTYOpen(t, exe, winPTYProbe, "-test.v")
	select {
	case <-p.ready:
	case out := <-p.output:
		t.Fatalf("child exited before reporting initial grid: %q", out)
	case <-time.After(winPTYTimeout):
		t.Fatal("initial grid timed out")
	}
	winPTYCall(t, "Resize", func() error { return p.Resize(winPTYNewCols, winPTYNewRows) })
	out := p.finish(t, 0)
	want := fmt.Sprintf("GRID=%dx%d;", winPTYNewCols, winPTYNewRows)
	if !strings.Contains(out, want) {
		t.Fatalf("missing resized grid %q: %q", want, out)
	}
}

// Дочерний процесс измеряет видимое окно консоли, а не параметры StartPTY.
func Test_WindowsPTY_GridChild(t *testing.T) {
	if !slices.Contains(os.Args, winPTYProbe) {
		return
	}
	const poll = 25 * time.Millisecond
	deadline := time.Now().Add(winPTYTimeout)
	var last windows.SmallRect
	for time.Now().Before(deadline) {
		var info windows.ConsoleScreenBufferInfo
		if err := windows.GetConsoleScreenBufferInfo(windows.Handle(os.Stdout.Fd()), &info); err != nil {
			t.Fatal(err)
		}
		w := info.Window
		if w != last {
			last = w
			cols, rows := w.Right-w.Left+1, w.Bottom-w.Top+1
			fmt.Printf("GRID=%dx%d;\n", cols, rows)
			if cols == winPTYNewCols && rows == winPTYNewRows {
				return
			}
		}
		time.Sleep(poll)
	}
	t.Fatalf("resize timed out: last window=%+v", last)
}

// EOF: "session_windows_test.go"
