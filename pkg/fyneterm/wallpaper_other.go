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

// DesktopWallpaper на не-Linux платформах пока не реализован: обои
// рабочего стола задаются файлом (--wallpaper FILE).
//
// TODO(cterm): Windows - SystemParametersInfo(SPI_GETDESKWALLPAPER),
// macOS - NSWorkspace desktopImageURL.
func DesktopWallpaper() (string, error) {
	return "", fmt.Errorf("%w: desktop wallpaper", ErrNoDesktopWallpaper)
}

// DesktopWallpaperStyle на не-Linux платформах неизвестен: подложка
// раскладывается как DesktopZoomed.
//
// TODO(cterm): Windows - реестр (HKCU\Control Panel\Desktop,
// WallpaperStyle/TileWallpaper), macOS - NSWorkspace.
func DesktopWallpaperStyle() (DesktopStyle, error) {
	return DesktopZoomed, fmt.Errorf("%w: desktop wallpaper style",
		ErrNoDesktopWallpaper)
}

// EOF: "wallpaper_other.go"
