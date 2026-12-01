// File: "session_pipe.go"

package fyneterm

import (
	"io"
	"sync"
)

// PipeSession - сеанс без процесса, построенный на каналах.
//
// Предназначен для тестов виджета и для встраивания: приложение само
// пишет «вывод программы» через Feed и читает ввод пользователя через
// Input, поэтому не нужно ни pty, ни дочерний процесс.
type PipeSession struct {
	in  *io.PipeReader // то, что видит приложение как ввод пользователя
	out *io.PipeWriter // то, что видит приложение как вывод программы

	pr *io.PipeReader // читает терминал
	pw *io.PipeWriter // пишет терминал (ввод)

	mu     sync.Mutex
	closed bool
	cols   int
	rows   int
	onSize func(cols, rows int)
}

// NewPipeSession создаёт сеанс с заданным начальным размером экрана.
func NewPipeSession(cols, rows int) *PipeSession {
	pr, pw := io.Pipe()
	in, inW := io.Pipe()
	s := &PipeSession{pr: pr, pw: pw, in: in, out: inW, cols: cols, rows: rows}
	return s
}

// Feed отправляет «вывод программы» в терминал.
func (s *PipeSession) Feed(b []byte) {
	_, _ = s.pw.Write(b)
}

// Input возвращает поток ввода, который записал терминал.
func (s *PipeSession) Input() io.Reader { return s.in }

// SetSizeHandler задаёт обработчик изменения размера (для тестов).
func (s *PipeSession) SetSizeHandler(f func(cols, rows int)) {
	s.mu.Lock()
	s.onSize = f
	s.mu.Unlock()
}

// Read реализует Session.
func (s *PipeSession) Read(p []byte) (int, error) { return s.pr.Read(p) }

// Write реализует Session: ввод пользователя (то, что набрал терминал)
// уходит приложению через Input.
//
// ВНИМАНИЕ: раньше здесь был s.pw (поток ВЫВОДА программы): набранное
// эхо-отображалось терминалом, а в Input() не попадало вообще -
// приложение не получало ввод (баг 0048).
func (s *PipeSession) Write(p []byte) (int, error) { return s.out.Write(p) }

// Resize реализует Session.
func (s *PipeSession) Resize(cols, rows int) error {
	if cols <= 0 || rows <= 0 {
		return ErrBadSize
	}
	s.mu.Lock()
	s.cols, s.rows = cols, rows
	f := s.onSize
	s.mu.Unlock()
	if f != nil {
		f(cols, rows)
	}
	return nil
}

// Wait реализует Session (для сеанса без процесса всегда nil).
func (s *PipeSession) Wait() error { return nil }

// Close реализует Session.
func (s *PipeSession) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	_ = s.pr.Close()
	_ = s.pw.Close()
	_ = s.in.Close()
	return s.out.Close()
}

// Size возвращает последний известный размер.
func (s *PipeSession) Size() (cols, rows int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cols, s.rows
}

// EOF: "session_pipe.go"
