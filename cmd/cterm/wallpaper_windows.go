// File: "wallpaper_windows.go"

//go:build gui && windows

package main

import (
	"image"
	"sync/atomic"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"
	"github.com/azorg/cterm/pkg/fyneterm"
)

// Один HWND главного окна для всех его вкладок. Не используем активное
// окно: фокус может перейти в настройки, справку или другое приложение.
type wallpaperGeometry struct{ hwnd atomic.Uintptr }

func (g *wallpaperGeometry) bind(w fyne.Window) {
	if native, ok := w.(driver.NativeWindow); ok {
		native.RunNative(func(ctx any) {
			if win, ok := ctx.(driver.WindowsWindowContext); ok {
				g.hwnd.Store(win.HWND)
			}
		})
	}
}

func (g *wallpaperGeometry) rect() (image.Rectangle, image.Rectangle, error) {
	return fyneterm.WindowScreenRectForHWND(g.hwnd.Load())
}

// EOF: "wallpaper_windows.go"
