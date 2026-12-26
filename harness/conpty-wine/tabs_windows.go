// File: "tabs_windows.go"

//go:build ignore

// Автономный родитель двух сеансов Wine. Сборка по имени файла в check.py.
package main

import (
	"bytes"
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
	job, pc, process windows.Handle
	input, output    *os.File
	mu               sync.Mutex
	done             chan error
	log              bytes.Buffer
}

var update = windows.NewLazySystemDLL("kernel32.dll").NewProc("UpdateProcThreadAttribute")
var vt = regexp.MustCompile(`\x1b\[[?0-9;]*[A-Za-z]`)

func (t *tab) start(size windows.Coord) error {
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
	path, err := filepath.Abs("probe.exe")
	if err != nil {
		return err
	}
	exe, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	cmd, err := windows.UTF16PtrFromString("probe.exe --child")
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

func (t *tab) close() error {
	if t.job != 0 {
		windows.CloseHandle(t.job)
		t.job = 0
	}
	if t.input != nil {
		t.input.Close()
	}
	if t.pc != 0 {
		windows.ClosePseudoConsole(t.pc)
	}
	if t.process != 0 {
		windows.CloseHandle(t.process)
	}
	if t.output != nil {
		defer t.output.Close()
	}
	if t.done != nil {
		select {
		case err := <-t.done:
			if err != io.EOF {
				return fmt.Errorf("drain: %w", err)
			}
		case <-time.After(deadline):
			return fmt.Errorf("missing EOF")
		}
	}
	return nil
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

func run() error {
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
	if err := a.start(windows.Coord{X: 80, Y: 25}); err != nil {
		return err
	}
	if err := b.start(windows.Coord{X: 112, Y: 31}); err != nil {
		return err
	}
	if err := a.command("probe.exe --size", "GRID=80x25"); err != nil {
		return err
	}
	if err := b.command("probe.exe --size", "GRID=112x31"); err != nil {
		return err
	}
	if err := a.command("probe.exe --hold", "FOREGROUND_READY"); err != nil {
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
	if err := b.command("probe.exe --size", "GRID=112x31"); err != nil {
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
		if err := run(); err != nil {
			fmt.Fprintln(os.Stderr, "cycle", i, err)
			os.Exit(1)
		}
	}
	fmt.Println("PASS:", cycles, "cycles, 2 tabs, 3 forced processes, 0 remaining")
}

// EOF: "tabs_windows.go"
