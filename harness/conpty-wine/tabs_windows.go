// File: "tabs_windows.go"

//go:build ignore

// Автономный родитель двух сеансов Wine. Сборка по имени файла в check.py.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	cycles         = 5
	shellProcesses = 2

	deadline     = 5 * time.Second
	poll         = 10 * time.Millisecond
	maxProcesses = 16
	forced       = 91
	normal       = 37
)

// У каждой вкладки свой объект задания. В него попадает посредник до
// возобновления главного потока, а затем и запущенная им оболочка.
type tab struct {
	ctl              control
	job, pc, process windows.Handle
	input, output    *os.File
	mu               sync.Mutex
	done             chan error
	log              bytes.Buffer
}

var update = windows.NewLazySystemDLL("kernel32.dll").NewProc("UpdateProcThreadAttribute")
var vt = regexp.MustCompile(`\x1b\[[?0-9;]*[A-Za-z]`)

func (t *tab) start(size windows.Coord, program string) error {
	var err error
	t.job, err = windows.CreateJobObject(nil, nil)
	if err != nil {
		return err
	}
	var limits windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err = windows.SetInformationJobObject(t.job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits))); err != nil {
		return err
	}
	in, writer, err := os.Pipe()
	if err != nil {
		return err
	}
	defer in.Close()
	t.input = writer
	reader, out, err := os.Pipe()
	if err != nil {
		return err
	}
	defer out.Close()
	t.output = reader
	if err = windows.CreatePseudoConsole(size, windows.Handle(in.Fd()), windows.Handle(out.Fd()), 0, &t.pc); err != nil {
		return err
	}
	t.done = make(chan error, 1)
	go func() {
		buf := make([]byte, os.Getpagesize())
		for {
			n, err := reader.Read(buf)
			if n > 0 {
				t.mu.Lock()
				t.log.Write(buf[:n])
				t.mu.Unlock()
			}
			if err != nil {
				t.done <- err
				return
			}
		}
	}()
	attrs, err := windows.NewProcThreadAttributeList(1)
	if err != nil {
		return err
	}
	defer attrs.Delete()
	// API ожидает значение HPCON, а не адрес переменной с ним.
	ok, _, err := update.Call(uintptr(unsafe.Pointer(attrs.List())), 0,
		windows.PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE, uintptr(t.pc), unsafe.Sizeof(t.pc), 0, 0)
	if ok == 0 {
		return fmt.Errorf("update: %w", err)
	}
	var si windows.StartupInfoEx
	si.Cb = uint32(unsafe.Sizeof(si))
	si.ProcThreadAttributeList = attrs.List()
	if err := t.ctl.open(); err != nil {
		return err
	}
	path, err := filepath.Abs(program)
	if err != nil {
		return err
	}
	exe, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	cmd, err := windows.UTF16PtrFromString(t.ctl.command())
	if err != nil {
		return err
	}
	var pi windows.ProcessInformation
	err = windows.CreateProcess(exe, cmd, nil, nil, false, windows.EXTENDED_STARTUPINFO_PRESENT|windows.CREATE_SUSPENDED,
		nil, nil, &si.StartupInfo, &pi)
	runtime.KeepAlive(attrs)
	if err != nil {
		return err
	}
	t.process = pi.Process
	defer windows.CloseHandle(pi.Thread)
	if err = windows.AssignProcessToJobObject(t.job, t.process); err != nil {
		windows.TerminateProcess(t.process, forced)
		return fmt.Errorf("assign: %w", err)
	}
	_, err = windows.ResumeThread(pi.Thread)
	return err
}

func (t *tab) close() (err error) {
	defer func() { err = errors.Join(err, t.ctl.close()) }()
	if t.job != 0 {
		err = errors.Join(err, windows.CloseHandle(t.job))
		t.job = 0
	}
	if t.input != nil {
		err = errors.Join(err, t.input.Close())
	}
	if t.pc != 0 {
		windows.ClosePseudoConsole(t.pc)
	}
	if t.process != 0 {
		err = errors.Join(err, windows.CloseHandle(t.process))
	}
	if t.output != nil {
		defer func() { err = errors.Join(err, t.output.Close()) }()
	}
	if t.done != nil {
		select {
		case readErr := <-t.done:
			if readErr != io.EOF {
				return errors.Join(err, fmt.Errorf("drain: %w", readErr))
			}
		case <-time.After(deadline):
			return errors.Join(err, fmt.Errorf("missing EOF"))
		}
	}
	return err
}

func (t *tab) command(line, answer string) error {
	t.mu.Lock()
	t.log.Reset()
	t.mu.Unlock()
	if _, err := io.WriteString(t.input, line+"\r"); err != nil {
		return err
	}
	end := time.Now().Add(deadline)
	for {
		t.mu.Lock()
		text := vt.ReplaceAllString(t.log.String(), "")
		t.mu.Unlock()
		if bytes.Contains([]byte(text), []byte(answer)) {
			return nil
		}
		if time.Now().After(end) {
			return fmt.Errorf("missing %s: %q", answer, text)
		}
		time.Sleep(poll)
	}
}

func (t *tab) count(want uint32) error {
	// JOBOBJECT_BASIC_PROCESS_ID_LIST с запасом для дочерних процессов.
	var ids struct {
		Assigned, Listed uint32
		PIDs             [maxProcesses]uintptr
	}
	end := time.Now().Add(deadline)
	for {
		err := windows.QueryInformationJobObject(t.job, windows.JobObjectBasicProcessIdList,
			uintptr(unsafe.Pointer(&ids)), uint32(unsafe.Sizeof(ids)), nil)
		if err != nil {
			return fmt.Errorf("query: %w", err)
		}
		if ids.Listed == want {
			return nil
		}
		if time.Now().After(end) {
			return fmt.Errorf("processes: %d, expected %d", ids.Listed, want)
		}
		time.Sleep(poll)
	}
}

func (t *tab) exited(expected uint32) error {
	if err := t.count(0); err != nil {
		return err
	}
	var code uint32
	if err := windows.GetExitCodeProcess(t.process, &code); err != nil {
		return err
	}
	if code != expected {
		return fmt.Errorf("exit %d, expected %d", code, expected)
	}
	return nil
}

// Ожидаем размер, фактически увиденный программой внутри консоли.
func (t *tab) resize(cols, rows int16) error {
	if err := t.ctl.resize(windows.Coord{X: cols, Y: rows}); err != nil {
		return err
	}
	expected := fmt.Sprintf("GRID=%dx%d\r", cols, rows)
	end := time.Now().Add(deadline)
	for {
		if err := t.command("probe.exe --size", "GRID="); err != nil {
			return err
		}
		if err := t.count(shellProcesses); err != nil {
			return err
		}
		t.mu.Lock()
		text := vt.ReplaceAllString(t.log.String(), "")
		t.mu.Unlock()
		if bytes.Contains([]byte(text), []byte(expected)) {
			return nil
		}
		if time.Now().After(end) {
			return fmt.Errorf("resize: expected %s, got %q", expected, text)
		}
		time.Sleep(poll)
	}
}

func missing() error {
	var t tab
	err := t.start(windows.Coord{X: 80, Y: 25}, "missing-probe.exe")
	if !errors.Is(err, windows.ERROR_FILE_NOT_FOUND) || t.done == nil || t.ctl.view == 0 {
		t.close()
		return fmt.Errorf("expected file not found after console creation, got %v", err)
	}
	if err := t.count(0); err != nil {
		t.close()
		return err
	}
	return t.close()
}

func run(flood bool) error {
	var a, b tab
	defer func() {
		if b.job != 0 {
			b.close()
		}
	}()
	defer func() {
		if a.job != 0 {
			a.close()
		}
	}()
	if err := a.start(windows.Coord{X: 80, Y: 25}, "probe.exe"); err != nil {
		return err
	}
	if err := b.start(windows.Coord{X: 112, Y: 31}, "probe.exe"); err != nil {
		return err
	}
	if err := a.command("probe.exe --size", "GRID=80x25\r"); err != nil {
		return err
	}
	if err := b.command("probe.exe --size", "GRID=112x31\r"); err != nil {
		return err
	}
	if a.ctl.id == b.ctl.id {
		return fmt.Errorf("duplicate resize channel")
	}
	if err := a.resize(125, 41); err != nil {
		return err
	}
	if err := b.command("probe.exe --size", "GRID=112x31\r"); err != nil {
		return err
	}
	if err := b.resize(68, 22); err != nil {
		return err
	}
	if err := a.command("probe.exe --size", "GRID=125x41\r"); err != nil {
		return err
	}
	if flood {
		if err := a.command("probe.exe --flood", "FLOOD_READY"); err != nil {
			return err
		}
		// Маркера недостаточно: дождаться данных после него.
		end := time.Now().Add(deadline)
		for {
			a.mu.Lock()
			lines := bytes.Count(a.log.Bytes(), []byte("0123456789abcdef"))
			a.mu.Unlock()
			if lines >= 3*128 {
				break
			}
			if time.Now().After(end) {
				return fmt.Errorf("flood: only %d lines", lines)
			}
			time.Sleep(poll)
		}
	} else if err := a.command("probe.exe --hold", "FOREGROUND_READY"); err != nil {
		return err
	}
	if err := a.count(shellProcesses + 1); err != nil {
		return err
	}
	if err := b.count(shellProcesses); err != nil {
		return err
	}
	if err := windows.TerminateJobObject(a.job, forced); err != nil {
		return err
	}
	if err := a.exited(forced); err != nil {
		return err
	}
	if err := a.close(); err != nil {
		return err
	}
	if err := b.command("probe.exe --size", "GRID=68x22\r"); err != nil {
		return err
	}
	if err := b.resize(95, 19); err != nil {
		return err
	}
	if err := b.command("set /a 31+36", "67"); err != nil {
		return err
	}
	if _, err := io.WriteString(b.input, "exit 37\r"); err != nil {
		return err
	}
	if err := b.exited(normal); err != nil {
		return err
	}
	return b.close()
}

func main() {
	for i := 1; i <= cycles; i++ {
		if err := missing(); err != nil {
			fmt.Fprintln(os.Stderr, "missing", err)
			os.Exit(1)
		}
		if err := run(i%2 == 1); err != nil {
			fmt.Fprintln(os.Stderr, "cycle", i, err)
			os.Exit(1)
		}
	}
	fmt.Println("PASS:", cycles, "cycles: missing executable, independent resize, hold/flood, both jobs empty")
}

// EOF: "tabs_windows.go"
