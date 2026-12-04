// File: "desktop_other.go"

//go:build !linux && !windows && !darwin

package fyneterm

import "fmt"

// DesktopWallpaper на прочих платформах (FreeBSD и подобные) не
// поддержан: рабочее окружение задаётся явным --wallpaper FILE.
func DesktopWallpaper() (string, error) {
	return "", fmt.Errorf("%w: desktop wallpaper", ErrNoDesktopWallpaper)
}

// DesktopWallpaperStyle на прочих платформах неизвестен.
func DesktopWallpaperStyle() (DesktopStyle, error) {
	return DesktopZoomed, fmt.Errorf("%w: desktop wallpaper style",
		ErrNoDesktopWallpaper)
}

// EOF: "desktop_other.go"
