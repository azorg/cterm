// File: "display.go"

//go:build gui

/*
Проверка доступности графической платформы ДО создания окна (баг 0006).

Fyne инициализирует GLFW при создании приложения и, если платформу найти
не удалось, только пишет "Fyne error: failed to initialise GLFW" в журнал.
Первое же обращение к окну после этого - glfw.WindowHint - паникует
("NotInitialized: The GLFW library is not initialized") уже из чужого
кода, и cterm умирает с трассировкой и осиротевшим сеансом.

Поэтому run проверяет окружение сам и возвращает обычную ошибку: без
дисплея программа завершается с кодом 1 и понятным сообщением, а не
паникой. Проверка стоит ПОСЛЕ cterm.Setup: --help, --version и прочие
режимы без окна должны работать в headless-окружении, как и раньше.
*/

package main

import (
	"errors"
	"fmt"
)

// ErrNoDisplay - графической платформы нет: ни X11, ни Wayland.
var ErrNoDisplay = errors.New("no display available " +
	"(set DISPLAY or WAYLAND_DISPLAY)")

// checkDisplay возвращает ErrNoDisplay, если окно создать не из чего.
// displayAvailable - платформенная часть (display_unix.go/display_other.go).
func checkDisplay() error {
	if displayAvailable() {
		return nil
	}
	return ErrNoDisplay
}

// showAndRun показывает окно и запускает цикл Fyne, превращая панику
// драйвера в ошибку. Драйвер паникует, если платформа объявлена, но
// непригодна (битый сокет X, нет EGL/поверхности): трассировка вместо
// сообщения Автору не помогает, а паника - не наш инвариант.
func showAndRun(w interface{ ShowAndRun() }) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%w: %v", ErrDisplayFailed, r)
		}
	}()
	w.ShowAndRun()
	return nil
}

// ErrDisplayFailed - драйвер Fyne не смог открыть окно (отказ платформы,
// графической поверхности или отрисовки). Причина - в тексте ошибки.
var ErrDisplayFailed = errors.New("cannot open window")

// EOF: "display.go"
