// File: "audit_ext1_linux_test.go"

//go:build linux

package fyneterm

import (
	"testing"
	"unsafe"
)

// Test_Audit_XEventLayout - размер буфера события соответствует XEvent
// на текущей архитектуре (AUD-1-04).
func Test_Audit_XEventLayout(t *testing.T) {
	var ev xEventBuffer
	if n := int(unsafe.Sizeof(ev)); n != 24*int(unsafe.Sizeof(uintptr(0))) {
		t.Fatalf("xEventBuffer=%d, ожидалось 24 слова", n)
	}
	if int(unsafe.Sizeof(uintptr(0))) == 4 && unsafe.Sizeof(ev) != 96 {
		t.Fatalf("32-bit XEvent buffer=%d, ожидалось 96", unsafe.Sizeof(ev))
	}
}
