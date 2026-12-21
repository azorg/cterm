// File: "x11threads_other.go"

//go:build !linux

package fyneterm

// InitX11Threads на не-Linux платформах ничего не делает.
func InitX11Threads() error { return nil }
