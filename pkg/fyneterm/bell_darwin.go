// File: "bell_darwin.go"

//go:build darwin

package fyneterm

/*
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>

static void cterm_ns_beep(void) { NSBeep(); }
*/
import "C"

// audibleBell на macOS вызывает NSBeep().
func (t *Terminal) audibleBell() bool {
	C.cterm_ns_beep()
	return true
}

// EOF: "bell_darwin.go"
