//go:build windows

// File: "owner_windows.go"

package atomicwrite

import "os"

func preserveOwner(_ *os.File, _ string) {}

func syncDir(_ string) {}
