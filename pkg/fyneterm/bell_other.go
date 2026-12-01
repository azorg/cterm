// File: "bell_other.go"

//go:build !linux && !windows && !darwin

package fyneterm

// audibleBell на неподдержанных платформах недоступен.
func (t *Terminal) audibleBell() bool { return false }

// EOF: "bell_other.go"
