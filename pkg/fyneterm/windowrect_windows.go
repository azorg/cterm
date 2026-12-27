// File: "windowrect_windows.go"

//go:build windows

package fyneterm

import (
	"fmt"
	"image"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	smXVirtualScreen  = 76
	smYVirtualScreen  = 77
	smCXVirtualScreen = 78
	smCYVirtualScreen = 79

	// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE — псевдодескриптор -3.
	perMonitorContext = ^uintptr(2)
)

var (
	rectUser32    = windows.NewLazySystemDLL("user32.dll")
	rectIsIconic  = rectUser32.NewProc("IsIconic")
	rectGetClient = rectUser32.NewProc("GetClientRect")
	rectToScreen  = rectUser32.NewProc("ClientToScreen")
	rectMetric    = rectUser32.NewProc("GetSystemMetrics")
	rectSetDPI    = rectUser32.NewProc("SetThreadDpiAwarenessContext")
)

// clientPoint соответствует Win32 POINT, в том числе на Win64.
type clientPoint struct{ x, y int32 }

// WindowScreenRectForHWND возвращает виртуальный экран с началом (0,0)
// и клиентскую область окна текущего процесса относительно этого начала.
// Единица — физический пиксель рабочего стола Windows (в Wine — гостевого
// рабочего стола, до возможного масштабирования композитором хоста).
func WindowScreenRectForHWND(hwnd uintptr) (screen, win image.Rectangle, err error) {
	if hwnd == 0 {
		return screen, win, ErrNoWindow
	}
	var pid uint32
	if _, err = windows.GetWindowThreadProcessId(windows.HWND(hwnd), &pid); err != nil {
		return screen, win, fmt.Errorf("%w: GetWindowThreadProcessId: %w", ErrNoWindow, err)
	}
	if pid != windows.GetCurrentProcessId() {
		return screen, win, fmt.Errorf("%w: foreign window", ErrNoWindow)
	}
	if iconic, _, _ := rectIsIconic.Call(hwnd); iconic != 0 {
		return screen, win, fmt.Errorf("%w: minimized window", ErrNoWindow)
	}

	// GLFW при инициализации запрашивает per-monitor v2, per-monitor
	// или системную DPI-awareness на старых системах. Где доступно,
	// явно отключаем DPI-виртуализацию на время ВСЕХ замеров одного
	// потока. В старых Windows/Wine без этого API остаётся режим GLFW.
	// Применять ещё и Canvas.Scale() или DPI/96 к пикселям Win32 нельзя.
	if rectSetDPI.Find() == nil {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		previous, _, callErr := rectSetDPI.Call(perMonitorContext)
		if previous != 0 {
			defer rectSetDPI.Call(previous)
		} else if callErr != windows.ERROR_CALL_NOT_IMPLEMENTED {
			return screen, win, fmt.Errorf("SetThreadDpiAwarenessContext: %w", callErr)
		}
	}

	var client windows.Rect
	if ok, _, callErr := rectGetClient.Call(hwnd, uintptr(unsafe.Pointer(&client))); ok == 0 {
		return screen, win, fmt.Errorf("GetClientRect: %w", callErr)
	}
	if client.Right <= client.Left || client.Bottom <= client.Top {
		return screen, win, fmt.Errorf("%w: empty client area", ErrNoWindow)
	}
	minPt := clientPoint{client.Left, client.Top}
	maxPt := clientPoint{client.Right, client.Bottom}
	for _, p := range []*clientPoint{&minPt, &maxPt} {
		if ok, _, callErr := rectToScreen.Call(hwnd, uintptr(unsafe.Pointer(p))); ok == 0 {
			return screen, win, fmt.Errorf("ClientToScreen: %w", callErr)
		}
	}
	origin := image.Pt(virtualMetric(smXVirtualScreen), virtualMetric(smYVirtualScreen))
	size := image.Pt(virtualMetric(smCXVirtualScreen), virtualMetric(smCYVirtualScreen))
	return normalizeWindowRect(origin, size, minPt, maxPt)
}

// virtualMetric сохраняет знак 32-битного результата и на Win64.
func virtualMetric(index uintptr) int {
	value, _, _ := rectMetric.Call(index)
	return int(int32(value))
}

// normalizeWindowRect не обрезает часть окна за пределами экрана.
func normalizeWindowRect(origin, size image.Point, a, b clientPoint) (image.Rectangle, image.Rectangle, error) {
	screen := image.Rectangle{Max: size}
	win := image.Rect(int(a.x), int(a.y), int(b.x), int(b.y)).Sub(origin)
	if screen.Empty() || win.Empty() {
		return image.Rectangle{}, image.Rectangle{}, fmt.Errorf("%w: invalid window or screen geometry", ErrNoWindow)
	}
	return screen, win, nil
}

// EOF: "windowrect_windows.go"
