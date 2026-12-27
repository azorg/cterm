// File: "resize_windows.go"

//go:build ignore

package main

import (
	"errors"
	"fmt"
	"sync/atomic"
	"unsafe"

	"golang.org/x/sys/windows"
)

// control — родительская сторона канала channel из probe.c.
type control struct {
	id               uint32
	mapping, request windows.Handle
	view             uintptr
}

// В Wine PID кратны четырём. Нечётный ID не совпадёт с PID
// посредника, иначе channel выберет создание вместо открытия.
const (
	controlPIDShift = 8
	controlIDStep   = 2
)

var (
	controlSerial = windows.GetCurrentProcessId()<<controlPIDShift | 1
	rtlMoveMemory = windows.NewLazySystemDLL("kernel32.dll").NewProc("RtlMoveMemory")
)

func (c *control) open() (err error) {
	if c.mapping != 0 {
		return fmt.Errorf("resize channel already open")
	}
	c.id = atomic.AddUint32(&controlSerial, controlIDStep)
	name := fmt.Sprintf("cterm-size-%d", c.id)
	defer func() {
		// При ERROR_ALREADY_EXISTS Windows тоже возвращает дескриптор.
		if err != nil {
			c.close()
		}
	}()
	mapping, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	request, err := windows.UTF16PtrFromString(name + "-request")
	if err != nil {
		return err
	}
	const size = unsafe.Sizeof(windows.Coord{})
	c.mapping, err = windows.CreateFileMapping(windows.InvalidHandle, nil, windows.PAGE_READWRITE, 0, uint32(size), mapping)
	if err != nil {
		return fmt.Errorf("create mapping %s: %w", name, err)
	}
	c.request, err = windows.CreateEvent(nil, 0, 0, request)
	if err != nil {
		return fmt.Errorf("create event %s-request: %w", name, err)
	}
	c.view, err = windows.MapViewOfFile(c.mapping, windows.FILE_MAP_WRITE, 0, 0, size)
	if err != nil {
		return fmt.Errorf("map %s: %w", name, err)
	}
	return nil
}

func (c *control) command() string {
	return fmt.Sprintf("probe.exe --worker %d", c.id)
}

// Следующий запрос допустим только после подтверждения предыдущего наблюдателем.
func (c *control) resize(size windows.Coord) error {
	if c.view == 0 {
		return fmt.Errorf("resize channel not open")
	}
	if size.X <= 0 || size.Y <= 0 {
		return fmt.Errorf("invalid grid %dx%d", size.X, size.Y)
	}
	rtlMoveMemory.Call(c.view, uintptr(unsafe.Pointer(&size)), unsafe.Sizeof(size))
	if err := windows.SetEvent(c.request); err != nil {
		return fmt.Errorf("signal resize %d: %w", c.id, err)
	}
	return nil
}

func (c *control) close() (err error) {
	if c.view != 0 {
		err = errors.Join(err, windows.UnmapViewOfFile(c.view))
	}
	if c.request != 0 {
		err = errors.Join(err, windows.CloseHandle(c.request))
	}
	if c.mapping != 0 {
		err = errors.Join(err, windows.CloseHandle(c.mapping))
	}
	*c = control{}
	return err
}

// EOF: "resize_windows.go"
