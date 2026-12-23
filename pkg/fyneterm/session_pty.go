// File: "session_pty.go"

//go:build !windows

package fyneterm

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/azorg/cterm/pkg/proc"
	"github.com/creack/pty"
)

// PTYOptions - параметры запуска процесса в псевдотерминале.
type PTYOptions struct {
	// Command - путь к программе; пустая строка - использовать Shell.
	Command string

	// Args - аргументы программы.
	Args []string

	// Env - окружение; nil - унаследовать текущее (с добавлением TERM).
	Env []string

	// Dir - рабочий каталог; пустая строка - текущий.
	Dir string

	// Cols, Rows - начальный размер псевдотерминала в знаках.
	Cols, Rows int

	// Login - запустить как login-shell (argv[0] с префиксом "-").
	Login bool

	// Term - значение переменной TERM (по умолчанию xterm-256color).
	Term string
}

// ptyKillGrace - сколько ждать самостоятельного выхода процесса после
// SIGHUP, прежде чем добить группу SIGKILL (баг 0021). Прежние 500 мс
// обрывали программы, которым нужно время на сохранение состояния
// (pi/TUI, редакторы); 2 с покрывают штатное завершение.
const ptyKillGrace = 2 * time.Second

// bashOSC7Hook - PROMPT_COMMAND для оболочки bash: перед каждым
// приглашением сообщает терминалу ЛОГИЧЕСКИЙ рабочий каталог ($PWD, с
// учётом симлинков и ~) по OSC 7 (file://host/path).
//
// Зачем: /proc/<pid>/cwd отдаёт физический путь (симлинки раскрыты),
// поэтому новая вкладка/плитка после cd в ~/work открывалась в
// /mnt/.../work и теряла ~/work. Свой путь (не ASCII-печатаемый) и
// управляющие символы кодируются %XX: имя каталога не может вставить
// ESC/BEL в поток терминала. Код возврата предыдущей команды сохраняется
// для $? в приглашении. Если у пользователя уже есть PROMPT_COMMAND (в
// окружении), хук не ставится: его значение не перезаписываем.
const bashOSC7Hook = `__cterm_rc=$?; __cterm_osc7(){ local LC_ALL=C s=$PWD o= c i; for ((i=0;i<${#s};i++)); do c=${s:i:1}; case "$c" in [\ -~]) o+=$c;; *) printf -v c '%%%02X' "'$c"; o+=$c;; esac; done; printf '\033]7;file://%s%s\033\' "${HOSTNAME:-localhost}" "$o"; }; __cterm_osc7; (exit $__cterm_rc)`

// withBashOSC7 добавляет bash-оболочке хук OSC 7 (bashOSC7Hook).
//
// Только bash и только если PROMPT_COMMAND ещё не задан: чужие оболочки
// переменную не читают, а существующий PROMPT_COMMAND пользователя не
// перезаписывается (fail-open: без хука каталог берётся из /proc, как
// раньше). Возвращается новый срез; входной env не меняется.
func withBashOSC7(command string, env []string) []string {
	if baseName(command) != "bash" {
		return env
	}
	for _, kv := range env {
		if strings.HasPrefix(kv, "PROMPT_COMMAND=") {
			return env
		}
	}
	out := make([]string, 0, len(env)+1)
	out = append(out, env...)
	return append(out, "PROMPT_COMMAND="+bashOSC7Hook)
}

// ptySession - сеанс процесса в псевдотерминале (Linux/macOS/BSD).
type ptySession struct {
	f    *os.File
	cmd  *exec.Cmd
	once sync.Once
	mu   sync.Mutex
	done bool

	// exited закрывается, когда процесс завершился (wait вернул
	// управление). Нужен Close: SIGKILL группе посылается только тем,
	// кто не вышел по SIGHUP (баг 0021).
	exited chan struct{}

	// waitOnce/waitErr кэшируют результат ожидания: Wait вызывают и
	// приложение (--wait, SPEC C4), и контейнер вкладок (watch). Повторный
	// cmd.Wait() вернул бы «waitid: no child processes».
	waitOnce sync.Once
	waitErr  error
}

// StartPTY запускает программу в псевдотерминале.
//
// Возвращает ErrUnsupportedPlatform на платформах без pty (Windows -
// см. session_windows.go).
func StartPTY(opts PTYOptions) (Session, error) {
	if opts.Cols <= 0 || opts.Rows <= 0 {
		return nil, fmt.Errorf("%w: %dx%d", ErrBadSize, opts.Cols, opts.Rows)
	}
	command := opts.Command
	if command == "" {
		command = os.Getenv("SHELL")
	}
	if command == "" {
		command = "/bin/sh"
	}
	args := opts.Args
	name := command
	if opts.Login {
		// login-shell: argv[0] начинается с "-" (так делает bash/zsh).
		name = "-" + baseName(command)
	}
	cmd := exec.Command(command, args...)
	cmd.Args[0] = name
	cmd.Dir = opts.Dir

	term := opts.Term
	if term == "" {
		term = "xterm-256color"
	}
	env := opts.Env
	if env == nil {
		env = os.Environ()
	}
	cmd.Env = append(append([]string{}, env...),
		"TERM="+term,
		"COLORTERM=truecolor",
	)
	cmd.Env = withBashOSC7(command, cmd.Env)

	f, err := pty.StartWithSize(cmd, &pty.Winsize{
		Cols: uint16(opts.Cols),
		Rows: uint16(opts.Rows),
	})
	if err != nil {
		return nil, fmt.Errorf("fyneterm: start pty: %w", err)
	}
	return &ptySession{f: f, cmd: cmd, exited: make(chan struct{})}, nil
}

// baseName возвращает имя файла без каталога.
func baseName(p string) string {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '/' {
			return p[i+1:]
		}
	}
	return p
}

// ProcInfo реализует ProcessSession: сведения о foreground-процессе
// терминала (SPEC U3 п.7). Платформенный слой - pkg/proc.
func (s *ptySession) ProcInfo() (proc.Info, error) {
	var info proc.Info
	err := s.withFile(func(f *os.File) error {
		var err error
		info, err = proc.OfTerminal(f.Fd())
		return err
	})
	if errors.Is(err, ErrSessionClosed) {
		return proc.Info{}, proc.ErrNoProcess
	}
	return info, err
}

// Read читает вывод программы.
func (s *ptySession) Read(p []byte) (int, error) { return s.f.Read(p) }

// Write отправляет ввод программе.
func (s *ptySession) Write(p []byte) (int, error) { return s.f.Write(p) }

// withFile выполняет операцию с файлом pty под мьютексом сеанса.
//
// Нужно потому, что os.File.Fd() (его вызывают ioctl-функции pty) нельзя
// использовать одновременно с Close: гонка «ресайз во время закрытия
// вкладки» найдена стресс-тестом (Test_Stress_ResizeWhileOutput, -race).
// Закрытие и все операции с дескриптором сериализуются одним мьютексом.
func (s *ptySession) withFile(fn func(f *os.File) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.done || s.f == nil {
		return ErrSessionClosed
	}
	return fn(s.f)
}

// Resize меняет размер псевдотерминала (программа получает SIGWINCH).
func (s *ptySession) Resize(cols, rows int) error {
	if cols <= 0 || rows <= 0 {
		return fmt.Errorf("%w: %dx%d", ErrBadSize, cols, rows)
	}
	return s.withFile(func(f *os.File) error {
		return pty.Setsize(f, &pty.Winsize{
			Cols: uint16(cols),
			Rows: uint16(rows),
		})
	})
}

// Wait ожидает завершения программы.
//
// Идемпотентен: результат запоминается, поэтому повторный вызов (watch
// вкладок и приложение с --wait) возвращает ту же ошибку, а не
// «waitid: no child processes».
func (s *ptySession) Wait() error {
	s.waitOnce.Do(func() { s.waitErr = s.wait() })
	return s.waitErr
}

// wait выполняет собственно ожидание процесса (один раз).
func (s *ptySession) wait() error {
	err := s.cmd.Wait()
	if s.exited != nil {
		close(s.exited)
	}
	if err == nil {
		return nil
	}
	var exitErr *exec.ExitError
	if ok := asExitError(err, &exitErr); ok {
		if ws, ok := exitErr.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
			return fmt.Errorf("fyneterm: process terminated by signal %s",
				ws.Signal().String())
		}
	}
	return err
}

// Close закрывает псевдотерминал (процесс получает SIGHUP).
//
// Файл закрывается под тем же мьютексом, что и Resize/ProcInfo: иначе
// ioctl мог обратиться к уже освобождённому дескриптору.
func (s *ptySession) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.done {
		return nil
	}
	s.done = true

	var err error
	s.once.Do(func() {
		if s.f != nil {
			err = s.f.Close()
		}
	})
	// Закрытие мастера само по себе НЕ гарантирует завершение программы:
	// на практике интерактивный bash оставался жить сиротой (найдено
	// e2e 2026.11.19), хотя закрытие вкладки обязано завершать процесс
	// (SPEC U3 п.4). Поэтому явно сигналим группе процессов сеанса
	// (Setsid: pgid == pid). SIGHUP отправляется СРАЗУ и синхронно:
	// за Close может последовать немедленный выход приложения (закрытие
	// окна), и сигнал обязан уйти до него.
	//
	// SIGKILL по SIGHUP-выходу НЕ посылается (баг 0021): программа,
	// которая вышла сама, сохранила состояние; добивать её группу
	// значит обрывать потомка, который ещё дописывал файл. Окно ожидания
	// - ptyKillGrace, затем SIGKILL только тем, кто не вышел.
	if s.cmd != nil && s.cmd.Process != nil {
		pid := s.cmd.Process.Pid
		_ = syscall.Kill(-pid, syscall.SIGHUP)
		go func() {
			select {
			case <-s.exited:
				// Процесс вышел сам (обычно по SIGHUP) - не трогаем.
				return
			case <-time.After(ptyKillGrace):
			}
			_ = syscall.Kill(-pid, syscall.SIGKILL)
		}()
	}
	return err
}

// asExitError приводит ошибку к *exec.ExitError без пакета errors.
func asExitError(err error, dst **exec.ExitError) bool {
	if e, ok := err.(*exec.ExitError); ok {
		*dst = e
		return true
	}
	return false
}

// EOF: "session_pty.go"
