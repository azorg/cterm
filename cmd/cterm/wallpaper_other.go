// File: "wallpaper_other.go"

//go:build gui && !windows

package main

import (
	"image"

	"fyne.io/fyne/v2"
	"github.com/azorg/cterm/pkg/fyneterm"
)

// В X11 координаты получает сама библиотека по идентификатору процесса.
type wallpaperGeometry struct{}

func (*wallpaperGeometry) bind(fyne.Window) {}

func (*wallpaperGeometry) rect() (image.Rectangle, image.Rectangle, error) {
	return fyneterm.WindowScreenRect()
}

// EOF: "wallpaper_other.go"
