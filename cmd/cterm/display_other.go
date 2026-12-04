// File: "display_other.go"

//go:build gui && !((linux || freebsd || openbsd || netbsd) && !android)

/*
Заглушка проверки дисплея для платформ, где окно создаёт сама ОС
(Windows, macOS, Android, iOS) - баг 0006.

Там нет ни DISPLAY, ни WAYLAND_DISPLAY, и отсутствие переменной ничего
не значит: окно либо есть, либо драйвер вернёт ошибку, которую ловит
showAndRun.
*/

package main

// displayAvailable на платформах с собственным оконным менеджером всегда
// истинна: отдельной "сессии" для GUI не требуется.
func displayAvailable() bool { return true }

// EOF: "display_other.go"
