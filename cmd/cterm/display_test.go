// File: "display_test.go"

//go:build gui

package main

import (
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// panicWindow - окно-заглушка: ShowAndRun паникует, как драйвер Fyne при
// неинициализированной GLFW.
type panicWindow struct{}

// ShowAndRun изображает панику драйвера (go-gl: "NotInitialized").
func (panicWindow) ShowAndRun() { panic("NotInitialized: GLFW not initialized") }

// okWindow - окно-заглушка с нормальным запуском цикла.
type okWindow struct{ done bool }

// ShowAndRun отмечает, что цикл дошёл до окна.
func (w *okWindow) ShowAndRun() { w.done = true }

// Test_Display_ShowAndRunPanic - регресс бага 0006: паника драйвера Fyne
// при показе окна должна возвращаться как ошибка (с ErrDisplayFailed и
// текстом причины), а не валить процесс трассировкой.
func Test_Display_ShowAndRunPanic(t *testing.T) {
	err := showAndRun(panicWindow{})
	require.ErrorIs(t, err, ErrDisplayFailed, "паника драйвера - ошибка показа")
	require.Contains(t, err.Error(), "GLFW not initialized",
		"причина драйвера сохраняется в тексте ошибки")

	// Нормальный путь: ошибки нет, цикл выполнен.
	w := &okWindow{}
	require.NoError(t, showAndRun(w))
	require.True(t, w.done, "окно показано")
}

// EOF: "display_test.go"
