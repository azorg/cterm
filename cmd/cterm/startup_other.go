// File: "startup_other.go"

//go:build gui && (!linux || !cgo || wayland)

package main

// sendStartupInfo - заглушка: протокол startup notification через
// X11/libsn есть только в Linux-сборке с X11 (startup_x11.go). Wayland
// (Aurora) использует другой протокол (xdg_activation) - он пока не
// реализован, и курсор "занято" там не гасится (SPEC X9).
func sendStartupInfo(chunks []startupChunk) {
}

// setX11WindowClass - заглушка: WM_CLASS есть только в X11 (Linux).
func setX11WindowClass(name string) {
}

// EOF: "startup_other.go"
