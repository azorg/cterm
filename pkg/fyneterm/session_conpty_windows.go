// File: "session_conpty_windows.go"

//go:build windows

package fyneterm

import (
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

var conPTYKernel = windows.NewLazySystemDLL("kernel32.dll")
var conPTYUpdate = conPTYKernel.NewProc("UpdateProcThreadAttribute")

// checkConPTY проверяет необязательные точки входа до вызова обёрток
// x/sys: LazyProc.Addr паникует, если функция отсутствует.
func checkConPTY() error {
	for _, proc := range []*windows.LazyProc{
		conPTYKernel.NewProc("CreatePseudoConsole"),
		conPTYKernel.NewProc("ResizePseudoConsole"),
		conPTYKernel.NewProc("ClosePseudoConsole"),
		conPTYKernel.NewProc("InitializeProcThreadAttributeList"),
		conPTYKernel.NewProc("DeleteProcThreadAttributeList"),
		conPTYUpdate,
	} {
		if err := proc.Find(); err != nil {
			return fmt.Errorf("%w: %w", ErrUnsupportedPlatform, err)
		}
	}
	return nil
}

// openConsole создаёт синхронные каналы без наследования дескрипторов
// другими вкладками. Консоль получает собственные копии in и out.
func (s *ptySession) openConsole(size windows.Coord) error {
	var in, writer, reader, out windows.Handle
	if err := windows.CreatePipe(&in, &writer, nil, 0); err != nil {
		return err
	}
	defer windows.CloseHandle(in)
	s.input = os.NewFile(uintptr(writer), "ConPTY input")
	if err := windows.CreatePipe(&reader, &out, nil, 0); err != nil {
		return err
	}
	defer windows.CloseHandle(out)
	var pc windows.Handle
	if err := windows.CreatePseudoConsole(size, in, out, 0, &pc); err != nil {
		windows.CloseHandle(reader)
		return fmt.Errorf("CreatePseudoConsole: %w", err)
	}
	s.pc = pc
	r, w := io.Pipe()
	s.output = r
	s.drained = make(chan struct{})
	go s.drain(os.NewFile(uintptr(reader), "ConPTY output"), w)
	return nil
}

// start не даёт дочернему процессу запустить потомков до включения в Job.
func (s *ptySession) start(exe, command, dir string, env []uint16, size windows.Coord) error {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return err
	}
	s.job = job
	var limits windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits))); err != nil {
		return fmt.Errorf("SetInformationJobObject: %w", err)
	}
	if err := s.openConsole(size); err != nil {
		return err
	}
	pi, err := s.createSuspended(exe, command, dir, env)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(pi.Process)
	defer windows.CloseHandle(pi.Thread)
	if err := windows.AssignProcessToJobObject(job, pi.Process); err != nil {
		// Только здесь закрытие Job ещё не завершает процесс.
		return errors.Join(fmt.Errorf("AssignProcessToJobObject: %w", err), windows.TerminateProcess(pi.Process, 1))
	}
	// Открываем до ResumeThread, пока PID гарантированно принадлежит
	// нашему процессу. Process.Wait даёт штатный ProcessState для --wait.
	p, err := os.FindProcess(int(pi.ProcessId))
	if err != nil {
		return err
	}
	if _, err := windows.ResumeThread(pi.Thread); err != nil {
		p.Release()
		return fmt.Errorf("ResumeThread: %w", err)
	}
	if s.bridge != nil {
		if err := s.bridge.started(pi.Process); err != nil {
			p.Release()
			return err
		}
	}
	go s.watch(p)
	return nil
}

func (s *ptySession) createSuspended(exe, command, dir string, env []uint16) (*windows.ProcessInformation, error) {
	path, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		return nil, err
	}
	cmd, err := windows.UTF16PtrFromString(command)
	if err != nil {
		return nil, err
	}
	var cwd *uint16
	if dir != "" {
		cwd, err = windows.UTF16PtrFromString(dir)
		if err != nil {
			return nil, err
		}
	}
	attrs, err := windows.NewProcThreadAttributeList(1)
	if err != nil {
		return nil, err
	}
	defer attrs.Delete()
	// Атрибут принимает само значение HPCON, а не адрес переменной.
	ok, _, err := conPTYUpdate.Call(uintptr(unsafe.Pointer(attrs.List())), 0,
		windows.PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE, uintptr(s.pc), unsafe.Sizeof(s.pc), 0, 0)
	if ok == 0 {
		return nil, fmt.Errorf("UpdateProcThreadAttribute: %w", err)
	}
	var si windows.StartupInfoEx
	si.Cb = uint32(unsafe.Sizeof(si))
	si.ProcThreadAttributeList = attrs.List()
	var pi windows.ProcessInformation
	const flags = windows.EXTENDED_STARTUPINFO_PRESENT | windows.CREATE_SUSPENDED | windows.CREATE_UNICODE_ENVIRONMENT
	err = windows.CreateProcess(path, cmd, nil, nil, false, flags, unsafe.SliceData(env), cwd, &si.StartupInfo, &pi)
	runtime.KeepAlive(attrs)
	if err != nil {
		return nil, fmt.Errorf("CreateProcess: %w", err)
	}
	return &pi, nil
}

// EOF: "session_conpty_windows.go"
