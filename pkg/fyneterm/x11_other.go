// File: "x11_other.go"

//go:build !linux

package fyneterm

import (
	"fmt"
	"image"
)

// WindowPositionByTitle - заглушка: позиция вспомогательных окон (настроек,
// справки) по заголовку доступна только в Linux/X11.
func WindowPositionByTitle(string) (int, int, error) {
	return 0, 0, ErrUnsupportedPlatform
}

// WindowPositionOfOther - заглушка: позиция второго окна (настроек)
// доступна только в Linux/X11.
func WindowPositionOfOther() (int, int, error) {
	return 0, 0, ErrUnsupportedPlatform
}

// WindowScreenRect возвращает положение окна на экране.
//
// За пределами Linux/X11 положение окна недоступно: подложка
// псевдопрозрачности вырезается по центру экрана (см. widget.go).
func WindowScreenRect() (image.Rectangle, image.Rectangle, error) {
	return image.Rectangle{}, image.Rectangle{}, fmt.Errorf(
		"%w: window position is available on Linux/X11 only",
		ErrUnsupportedPlatform)
}

// WindowPosition возвращает позицию окна на экране.
//
// За пределами Linux/X11 позиция окна недоступна: она не сохраняется в
// файле состояния (SPEC C8).
func WindowPosition() (int, int, error) {
	return 0, 0, fmt.Errorf(
		"%w: window position is available on Linux/X11 only",
		ErrUnsupportedPlatform)
}

// WindowStateOf возвращает состояние окна (развёрнуто/полный экран).
//
// Вне Linux/X11 состояние окна недоступно: подгонка размера под клетки
// работает как раньше.
func WindowStateOf() (WindowState, error) {
	return WindowState{}, fmt.Errorf(
		"%w: window state is available on Linux/X11 only",
		ErrUnsupportedPlatform)
}

// EOF: "x11_other.go"
