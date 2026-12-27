// File: "session_wine_windows.go"

//go:build windows

package fyneterm

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"sync/atomic"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Под Wine 10 ConPTY не подключает потоки автоматически, а штатный
// ResizePseudoConsole возвращает E_NOTIMPL. Посредник живёт в той же
// консоли и задании, что и оболочка. Нативная Windows его не запускает.
const (
	wineWorker     = "--cterm-wine-conpty"
	wineTimeoutMS  = 10000
	wineResizeMS   = 1000
	wineArgCount   = 5
	wineExeArg     = 3
	wineCommandArg = 4
	wineNameArg    = 2
	wineFailure    = 1
)

var wineVersion = windows.NewLazySystemDLL("ntdll.dll").NewProc("wine_get_version")
var wineEnabled atomic.Bool
var wineOpenMapping = conPTYKernel.NewProc("OpenFileMappingW")
var wineMove = conPTYKernel.NewProc("RtlMoveMemory")
var wineSetBuffer = conPTYKernel.NewProc("SetConsoleScreenBufferSize")
var wineInput = conPTYKernel.NewProc("WriteConsoleInputW")
var wineInterrupt = conPTYKernel.NewProc("GenerateConsoleCtrlEvent")
var wineSetWindow = conPTYKernel.NewProc("SetConsoleWindowInfo")

type wineMessage struct {
	Size   windows.Coord
	Status uint32
}
type wineBridge struct {
	mapping, request, reply windows.Handle
	view                    uintptr
	child, cancel           windows.Handle
	failed                  bool
}

func (b *wineBridge) close() {
	if b.view != 0 {
		windows.UnmapViewOfFile(b.view)
	}
	for _, h := range []windows.Handle{b.mapping, b.request, b.reply, b.child, b.cancel} {
		if h != 0 {
			windows.CloseHandle(h)
		}
	}
}

// Для каждого сеанса отдельные объекты. В отображении только размер
// и код Win32, без команд и указателей. Следующий запрос — после ответа.
func (b *wineBridge) connect(name string, owner bool) error {
	const size = unsafe.Sizeof(wineMessage{})
	for _, proc := range []*windows.LazyProc{wineOpenMapping, wineMove, wineSetBuffer, wineSetWindow, wineInput, wineInterrupt} {
		if err := proc.Find(); err != nil {
			return err
		}
	}
	key, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	if owner {
		b.cancel, err = windows.CreateEvent(nil, 1, 0, nil)
		if err != nil {
			return err
		}
		b.mapping, err = windows.CreateFileMapping(windows.InvalidHandle, nil, windows.PAGE_READWRITE, 0, uint32(size), key)
	} else {
		h, _, e := wineOpenMapping.Call(windows.FILE_MAP_WRITE, 0, uintptr(unsafe.Pointer(key)))
		if h == 0 {
			return e
		}
		b.mapping = windows.Handle(h)
	}
	if err != nil {
		return err
	}
	b.view, err = windows.MapViewOfFile(b.mapping, windows.FILE_MAP_WRITE, 0, 0, size)
	if err != nil {
		return err
	}
	for suffix, dest := range map[string]*windows.Handle{"-request": &b.request, "-reply": &b.reply} {
		key, err := windows.UTF16PtrFromString(name + suffix)
		if err != nil {
			return err
		}
		if owner {
			*dest, err = windows.CreateEvent(nil, 0, 0, key)
		} else {
			*dest, err = windows.OpenEvent(windows.SYNCHRONIZE|windows.EVENT_MODIFY_STATE, false, key)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func newWineBridge(exe, command string) (*wineBridge, string, string, error) {
	if !wineEnabled.Load() || wineVersion.Find() != nil {
		return nil, exe, command, nil
	}
	self, err := os.Executable()
	if err != nil {
		return nil, "", "", err
	}
	name := "cterm-" + rand.Text()
	b := new(wineBridge)
	if err := b.connect(name, true); err != nil {
		b.close()
		return nil, "", "", fmt.Errorf("Wine control: %w", err)
	}
	return b, self, windows.ComposeCommandLine([]string{self, wineWorker, name, exe, command}), nil
}

func (b *wineBridge) load() (m wineMessage) {
	wineMove.Call(uintptr(unsafe.Pointer(&m)), b.view, unsafe.Sizeof(m))
	return m
}

func (b *wineBridge) store(m wineMessage) {
	wineMove.Call(b.view, uintptr(unsafe.Pointer(&m)), unsafe.Sizeof(m))
}

func (b *wineBridge) ack(timeout uint32) error {
	result, err := windows.WaitForMultipleObjects([]windows.Handle{b.cancel, b.reply, b.child}, false, timeout)
	if err != nil {
		return err
	}
	if result == uint32(windows.WAIT_TIMEOUT) {
		return windows.ERROR_TIMEOUT
	}
	if result != windows.WAIT_OBJECT_0+1 {
		return ErrSessionClosed
	}
	if code := b.load().Status; code != 0 {
		return syscall.Errno(code)
	}
	return nil
}

func (b *wineBridge) started(process windows.Handle) error {
	current := windows.CurrentProcess()
	if err := windows.DuplicateHandle(current, process, current, &b.child, 0, false, windows.DUPLICATE_SAME_ACCESS); err != nil {
		return err
	}
	return b.ack(wineTimeoutMS)
}

// send передаёт размер; нулевая пара зарезервирована для Ctrl+C.
func (b *wineBridge) send(size windows.Coord) error {
	if b.failed {
		return ErrSessionClosed
	}
	b.store(wineMessage{Size: size})
	if err := windows.SetEvent(b.request); err != nil {
		return err
	}
	err := b.ack(wineResizeMS)
	// Не принимаем запоздалое подтверждение за ответ на новый запрос.
	if err != nil && err != windows.ERROR_NOT_SUPPORTED {
		b.failed = true
	}
	return err
}

func (b *wineBridge) respond(err error) error {
	var code syscall.Errno
	if err != nil && !errors.As(err, &code) {
		code = windows.ERROR_GEN_FAILURE
	}
	b.store(wineMessage{Status: uint32(code)})
	return windows.SetEvent(b.reply)
}

// WinePTYMain подключает поддержку Wine для встраивающего приложения.
// Вызвать в начале main. При handled=true завершить процесс с кодом code.
func WinePTYMain() (code int, handled bool) {
	wineEnabled.Store(true)
	if len(os.Args) != wineArgCount || os.Args[1] != wineWorker || wineVersion.Find() != nil {
		return 0, false
	}
	var b wineBridge
	defer b.close()
	if err := b.connect(os.Args[wineNameArg], false); err != nil {
		return wineFailure, true
	}
	// Ctrl+C адресован приложению в консоли, а не посреднику. Собственный
	// обработчик не наследуется, в отличие от установки флага игнорирования.
	handler := windows.NewCallback(func(event uint32) uintptr {
		if event == windows.CTRL_C_EVENT || event == windows.CTRL_BREAK_EVENT {
			return 1
		}
		return 0
	})
	ctrl := conPTYKernel.NewProc("SetConsoleCtrlHandler")
	if ok, _, err := ctrl.Call(handler, 1); ok == 0 {
		b.respond(err)
		return wineFailure, true
	}
	return b.run(os.Args[wineExeArg], os.Args[wineCommandArg]), true
}

func (b *wineBridge) run(exe, command string) int {
	var si windows.StartupInfo
	si.Cb = uint32(unsafe.Sizeof(si))
	si.Flags = windows.STARTF_USESTDHANDLES
	var sa windows.SecurityAttributes
	sa.Length = uint32(unsafe.Sizeof(sa))
	sa.InheritHandle = 1
	open := func(name string) (windows.Handle, error) {
		path, err := windows.UTF16PtrFromString(name)
		if err != nil {
			return 0, err
		}
		return windows.CreateFile(path, windows.GENERIC_READ|windows.GENERIC_WRITE, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, &sa, windows.OPEN_EXISTING, 0, 0)
	}
	var err error
	si.StdInput, err = open("CONIN$")
	if err != nil {
		b.respond(err)
		return wineFailure
	}
	defer windows.CloseHandle(si.StdInput)
	si.StdOutput, err = open("CONOUT$")
	if err != nil {
		b.respond(err)
		return wineFailure
	}
	defer windows.CloseHandle(si.StdOutput)
	si.StdErr = si.StdOutput
	app, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		b.respond(err)
		return wineFailure
	}
	cmd, err := windows.UTF16PtrFromString(command)
	if err != nil {
		b.respond(err)
		return wineFailure
	}
	var pi windows.ProcessInformation
	err = windows.CreateProcess(app, cmd, nil, nil, true, 0, nil, nil, &si, &pi)
	if err != nil {
		b.respond(err)
		return wineFailure
	}
	windows.CloseHandle(pi.Thread)
	defer windows.CloseHandle(pi.Process)
	if b.respond(nil) != nil {
		return wineFailure
	}
	for {
		result, err := windows.WaitForMultipleObjects([]windows.Handle{pi.Process, b.request}, false, windows.INFINITE)
		if err != nil {
			return wineFailure
		}
		if result == windows.WAIT_OBJECT_0 {
			var code uint32
			if windows.GetExitCodeProcess(pi.Process, &code) != nil {
				return wineFailure
			}
			return int(code)
		}
		size := b.load().Size
		if size == (windows.Coord{}) {
			var mode uint32
			err := windows.GetConsoleMode(si.StdInput, &mode)
			if err == nil && mode&windows.ENABLE_PROCESSED_INPUT != 0 {
				// Wine 10 отправляет сигнал, но оставляет редактируемую
				// строку ReadConsole. Удаляем обе части строки.
				if mode&windows.ENABLE_LINE_INPUT != 0 {
					err = wineClearLine(si.StdInput)
				}
				if ok, _, e := wineInterrupt.Call(windows.CTRL_C_EVENT, 0); ok == 0 {
					err = e
				}
			} else if err == nil {
				err = windows.ERROR_NOT_SUPPORTED
			}
			if b.respond(err) != nil {
				return wineFailure
			}
			continue
		}
		if b.respond(wineResize(si.StdOutput, size)) != nil {
			return wineFailure
		}
	}
}

func wineClearLine(input windows.Handle) error {
	// INPUT_RECORD для KEY_EVENT: Ctrl+Home и Ctrl+End в редакторе Wine 10.
	type key struct {
		Kind                    uint16
		Padding                 uint16
		Down                    uint32
		Repeat, Key, Scan, Char uint16
		State                   uint32
	}
	const keyEvent, home, end, leftCtrl = 1, 0x24, 0x23, 0x08
	events := [...]key{
		{Kind: keyEvent, Down: 1, Repeat: 1, Key: home, State: leftCtrl},
		{Kind: keyEvent, Repeat: 1, Key: home, State: leftCtrl},
		{Kind: keyEvent, Down: 1, Repeat: 1, Key: end, State: leftCtrl},
		{Kind: keyEvent, Repeat: 1, Key: end, State: leftCtrl},
	}
	var written uint32
	ok, _, err := wineInput.Call(uintptr(input), uintptr(unsafe.Pointer(&events[0])), uintptr(len(events)), uintptr(unsafe.Pointer(&written)))
	if ok == 0 {
		return err
	}
	if written != uint32(len(events)) {
		return windows.ERROR_WRITE_FAULT
	}
	return nil
}

func wineResize(h windows.Handle, size windows.Coord) error {
	if size.X <= 0 || size.Y <= 0 {
		return ErrBadSize
	}
	var info windows.ConsoleScreenBufferInfo
	if err := windows.GetConsoleScreenBufferInfo(h, &info); err != nil {
		return err
	}
	// При смешанном изменении сначала расширяем буфер, затем сужаем окно.
	expanded := windows.Coord{X: max(info.Size.X, size.X), Y: max(info.Size.Y, size.Y)}
	buffer := func(s windows.Coord) error {
		ok, _, err := wineSetBuffer.Call(uintptr(h), uintptr(*(*uint32)(unsafe.Pointer(&s))))
		if ok == 0 {
			return err
		}
		return nil
	}
	if info.Size != expanded {
		if err := buffer(expanded); err != nil {
			return err
		}
	}
	rect := windows.SmallRect{Right: size.X - 1, Bottom: size.Y - 1}
	ok, _, err := wineSetWindow.Call(uintptr(h), 1, uintptr(unsafe.Pointer(&rect)))
	if ok == 0 {
		return err
	}
	if size != expanded {
		return buffer(size)
	}
	return nil
}

// EOF: "session_wine_windows.go"
