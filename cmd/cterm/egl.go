// File: "egl.go"

//go:build gui

/*
Страховка окружения EGL для Aurora/Wayland (баг 0115).

На Aurora OS приложение запускается из меню ОС (lipstick -> .desktop ->
исполняемый файл). В этом окружении нет `EGL_PLATFORM=wayland`, и
libhybris выбирает Android-EGL: `eglCreateWindowSurface` падает с
assertion `ANativeWindow.magic`, процесс получает SIGABRT и «не
запускается» (при ручном запуске через скрипт с нужными переменными всё
работало — поэтому дефект не воспроизводился по SSH).

Основной путь — launcher `/usr/bin/cterm-launcher`, который выставляет
переменные. Эта страховка нужна, если запуск всё же минует launcher
(старый .desktop, ярлык, прямой вызов): переменная ставится В ПРОЦЕССЕ до
инициализации GLFW/Fyne, когда libhybris её ещё не прочитал.

Правило намеренно узкое: `EGL_PLATFORM` выставляется только если
`WAYLAND_DISPLAY` задан ПУТЁМ (содержит `/`). Так выглядит lipstick на
Aurora (`../../display/wayland-0`); на обычных Wayland-столкновениях
значение — короткое имя сокета (`wayland-0`), и переменную трогать нельзя,
иначе можно сломать X11/EGL-путь десктопной сборки.
*/
package main

import (
	"os"
	"strings"
)

// waylandDisplayIsPath сообщает, что WAYLAND_DISPLAY задан путём (содержит
// «/»), а не коротким именем сокета относительно XDG_RUNTIME_DIR.
func waylandDisplayIsPath(display string) bool {
	return strings.Contains(display, "/")
}

// ensureWaylandEGL выставляет EGL_PLATFORM=wayland, если приложение
// запущено в path-режиме Wayland (Aurora), а переменная ещё не задана.
// Возвращает true, если переменная выставлена этим вызовом.
//
// getenv/setenv передаются параметрами: правило проверяется тестом без
// изменения окружения всего тестового процесса.
func ensureWaylandEGL(getenv func(string) string,
	setenv func(string, string) error) bool {

	if getenv == nil || setenv == nil {
		return false
	}
	if getenv("EGL_PLATFORM") != "" {
		return false
	}
	if !waylandDisplayIsPath(getenv("WAYLAND_DISPLAY")) {
		return false
	}
	return setenv("EGL_PLATFORM", "wayland") == nil
}

// ensureEGLPlatform применяет правило к окружению процесса. Вызывается из
// main ДО создания приложения Fyne (любая инициализация GL идёт позже).
func ensureEGLPlatform() {
	_ = ensureWaylandEGL(os.Getenv, os.Setenv)
}

// EOF: "egl.go"
