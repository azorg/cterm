// File: "icon_other.go"

//go:build !linux

package fyneterm

import "fmt"

// SetWindowIconByTitle - заглушка: иконка вспомогательного окна по
// заголовку доступна только в Linux/X11.
func SetWindowIconByTitle(string, []byte) error { return ErrUnsupportedPlatform }

// SetWindowIcon - иконка окна на платформах, где её ставит сам Fyne
// (Windows, macOS, BSD): Window.SetIcon доходит до оконной системы,
// поэтому отдельная реализация не нужна.
func SetWindowIcon(data []byte) error {
	return fmt.Errorf("%w: window icon", ErrUnsupportedPlatform)
}

// EOF: "icon_other.go"
