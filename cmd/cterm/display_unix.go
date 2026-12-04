// File: "display_unix.go"

//go:build gui && (linux || freebsd || openbsd || netbsd) && !android

/*
Признак доступности графической платформы для X11/Wayland-хостов
(баг 0006).

GLFW ищет платформу по окружению: DISPLAY (X11) и WAYLAND_DISPLAY
(Wayland). Переменная FYNE_PLATFORM ("x11"/"wayland") перекрывает
автоопределение - Fyne форсирует её значение, поэтому она тоже считается
признаком явно выбранной платформы.
*/

package main

import "os"

// Имена окружения и значения FYNE_PLATFORM, которые понимает Fyne.
const (
	envDisplay        = "DISPLAY"
	envWaylandDisplay = "WAYLAND_DISPLAY"
	envFynePlatform   = "FYNE_PLATFORM"
	platformX11       = "x11"
	platformWayland   = "wayland"
)

// displayAvailable сообщает, есть ли платформа для окна.
//
// Битый DISPLAY (:99 без сервера, недоступный XAUTHORITY) здесь не
// отличается от пустого: соединение устанавливает GLFW, а его отказ
// ловит showAndRun. Цель проверки - не пускать процесс в pty и в панику
// при типичном запуске без графической сессии (ssh, cron, `su -` без
// DISPLAY).
func displayAvailable() bool {
	switch os.Getenv(envFynePlatform) {
	case platformX11, platformWayland:
		return true
	}
	if os.Getenv(envDisplay) != "" {
		return true
	}
	return os.Getenv(envWaylandDisplay) != ""
}

// EOF: "display_unix.go"
