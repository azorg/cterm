// File: "primary_other.go"

//go:build !linux

package fyneterm

// setPrimary на не-Linux платформах ничего не делает: PRIMARY - это
// соглашение X11. На macOS/Windows буфер обмена один (CLIPBOARD).
func setPrimary(string) {}

// getPrimary на не-Linux платформах пуст.
func getPrimary() string { return "" }

// EOF: "primary_other.go"
