// File: "bell_windows.go"

//go:build windows

package fyneterm

import (
	"syscall"
	"unsafe"
)

// MessageBeep из user32.dll (звук по умолчанию).
var (
	user32      = syscall.NewLazyDLL("user32.dll")
	messageBeep = user32.NewProc("MessageBeep")
)

// audibleBell на Windows вызывает MessageBeep(MB_OK).
func (t *Terminal) audibleBell() bool {
	// MB_OK == 0
	r, _, _ := messageBeep.Call(uintptr(0))
	_ = unsafe.Pointer(nil)
	return r != 0
}

// EOF: "bell_windows.go"
