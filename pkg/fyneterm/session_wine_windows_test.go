// File: "session_wine_windows_test.go"

//go:build windows

package fyneterm

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	if code, ok := WinePTYMain(); ok {
		os.Exit(code)
	}
	os.Exit(m.Run())
}

// EOF: "session_wine_windows_test.go"
