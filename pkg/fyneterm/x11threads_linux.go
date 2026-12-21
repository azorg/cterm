// File: "x11threads_linux.go"

//go:build linux

package fyneterm

import (
	"errors"
	"fmt"
	"sync"

	"github.com/ebitengine/purego"
)

var (
	xinitOnce sync.Once
	xinitErr  error
)

// InitX11Threads вызывает XInitThreads один раз ДО создания подключений
// Xlib (Fyne/GLFW или нашего слоя) и проверяет ненулевой возврат
// (аудит AUD-2-06). Без libX11 возвращает ErrUnsupportedPlatform.
func InitX11Threads() error {
	xinitOnce.Do(func() {
		var lib uintptr
		for _, name := range []string{"libX11.so.6", "libX11.so"} {
			l, err := purego.Dlopen(name, purego.RTLD_NOW)
			if err == nil {
				lib = l
				break
			}
		}
		if lib == 0 {
			xinitErr = ErrUnsupportedPlatform
			return
		}
		var initThreads func() int32
		purego.RegisterLibFunc(&initThreads, lib, "XInitThreads")
		if initThreads() == 0 {
			xinitErr = errors.New("fyneterm: XInitThreads failed")
		}
	})
	return xinitErr
}

// ensureXThreads - внутренняя проверка для connect().
func ensureXThreads() error {
	if err := InitX11Threads(); err != nil && !errors.Is(err, ErrUnsupportedPlatform) {
		return fmt.Errorf("fyneterm: XInitThreads: %w", err)
	}
	return nil
}
