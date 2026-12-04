// File: "wallpaper_other.go"

//go:build !linux

package fyneterm

import (
	"fmt"
	"image"
)

// CaptureDesktop на не-Linux платформах пока не реализован.
//
// TODO(cterm): Windows - BitBlt с экрана (user32/gdi32 через
// syscall), macOS - CGDisplayCreateImage (CoreGraphics через cgo/purego).
// До этого подложку можно передать файлом (Config.Wallpaper).
func CaptureDesktop() (image.Image, error) {
	return nil, fmt.Errorf("%w: desktop capture", ErrUnsupportedPlatform)
}

// EOF: "wallpaper_other.go"
