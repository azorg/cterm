// File: "session_windows.go"

//go:build windows

package fyneterm

import (
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"sync"

	"golang.org/x/sys/windows"
)

// PTYOptions - параметры запуска процесса (Windows).
type PTYOptions struct {
	// Command - путь к программе; пустая строка - comspec (cmd.exe).
	Command string

	// Args - аргументы программы.
	Args []string

	// Env - окружение; nil - унаследовать текущее.
	Env []string

	// Dir - рабочий каталог.
	Dir string

	// Cols, Rows - начальный размер в знаках.
	Cols, Rows int

	// Login - не используется на Windows (оставлен для совместимости).
	Login bool

	// Term - значение TERM (по умолчанию xterm-256color).
	Term string
}

// ptySession владеет одной псевдоконсолью и деревом её процессов.
type ptySession struct {
	job, pc windows.Handle
	bridge  *wineBridge
	input   *os.File
	output  *io.PipeReader
	drained chan struct{}

	mu       sync.Mutex // исключает Resize во время освобождения pc и bridge
	closed   bool
	once     sync.Once
	closeErr error
	exited   chan struct{}
	waitErr  error
}

// StartPTY запускает программу в отдельной ConPTY (Windows 10 1809+).
// Вызывающий читает до EOF или вызывает Close, в том числе после Wait.
func StartPTY(opts PTYOptions) (Session, error) {
	exe, command, dir, env, size, err := prepareWindowsPTY(opts)
	if err != nil {
		return nil, err
	}
	if err := checkConPTY(); err != nil {
		return nil, err
	}
	bridge, exe, command, err := newWineBridge(exe, command)
	if err != nil {
		return nil, err
	}
	s := &ptySession{bridge: bridge, exited: make(chan struct{})}
	if err := s.start(exe, command, dir, env, size); err != nil {
		return nil, fmt.Errorf("fyneterm: start ConPTY: %w", errors.Join(err, s.Close()))
	}
	return s, nil
}

// drain читает параллельно ClosePseudoConsole: до Windows 11 24H2 этот
// вызов может ждать записи последнего кадра. При явном Close читателя
// уже нет, но системный канал всё равно нужно опустошить до EOF.
func (s *ptySession) drain(src *os.File, dst *io.PipeWriter) {
	defer close(s.drained)
	defer src.Close()
	_, err := io.Copy(dst, src)
	if errors.Is(err, io.ErrClosedPipe) {
		_, err = io.Copy(io.Discard, src)
	}
	dst.CloseWithError(err)
}

func (s *ptySession) Read(p []byte) (int, error) { return s.output.Read(p) }
func (s *ptySession) Write(p []byte) (int, error) {
	// В Wine 10 передача отдельного ETX через tty_input может завершить
	// conhost. В обработанном режиме посылаем консольное событие.
	const etx = 0x03
	if s.bridge != nil && len(p) == 1 && p[0] == etx {
		s.mu.Lock()
		if s.closed {
			s.mu.Unlock()
			return 0, ErrSessionClosed
		}
		err := s.bridge.send(windows.Coord{})
		s.mu.Unlock()
		if err == nil {
			return 1, nil
		}
		if !errors.Is(err, windows.ERROR_NOT_SUPPORTED) {
			return 0, err
		}
	}
	return s.input.Write(p)
}

// Resize проверяет границы до преобразования к знаковым полям COORD.
func (s *ptySession) Resize(cols, rows int) error {
	if cols <= 0 || rows <= 0 || cols > math.MaxInt16 || rows > math.MaxInt16 {
		return fmt.Errorf("%w: %dx%d", ErrBadSize, cols, rows)
	}
	size := windows.Coord{X: int16(cols), Y: int16(rows)}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrSessionClosed
	}
	select {
	case <-s.exited:
		return ErrSessionClosed
	default:
	}
	if s.bridge != nil {
		return s.bridge.send(size)
	}
	return windows.ResizePseudoConsole(s.pc, size)
}

// watch публикует результат до закрытия консоли: Wait не зависит от Read.
func (s *ptySession) watch(p *os.Process) {
	state, err := p.Wait()
	if err != nil {
		p.Release()
	} else if !state.Success() {
		err = &exec.ExitError{ProcessState: state}
	}
	s.waitErr = err
	close(s.exited)
	s.shutdown()
}

func (s *ptySession) Wait() error {
	<-s.exited
	return s.waitErr
}

// Close в отличие от естественного выхода отменяет выдачу остатка вывода.
func (s *ptySession) Close() error {
	if s.output != nil {
		s.output.Close()
	}
	s.shutdown()
	return s.closeErr
}

// shutdown освобождает и частично созданный сеанс. Читатель может
// разблокировать drain через Close, даже если watch уже вошёл в once.
func (s *ptySession) shutdown() {
	s.once.Do(func() {
		if s.bridge != nil {
			windows.SetEvent(s.bridge.cancel)
		}
		s.mu.Lock()
		s.closed = true
		s.mu.Unlock()
		if s.job != 0 {
			s.closeErr = windows.CloseHandle(s.job)
		}
		if s.input != nil {
			s.closeErr = errors.Join(s.closeErr, s.input.Close())
		}
		if s.pc != 0 {
			windows.ClosePseudoConsole(s.pc)
		}
		if s.bridge != nil {
			s.bridge.close()
		}
		if s.drained != nil {
			<-s.drained
		}
	})
}

// EOF: "session_windows.go"
