// File: "wine_windows.go"

//go:build gui && windows

package main

import (
	"github.com/azorg/cterm/pkg/fyneterm"
	"os"
)

func runWineWorker() {
	if code, ok := fyneterm.WinePTYMain(); ok {
		os.Exit(code)
	}
}

// EOF: "wine_windows.go"
