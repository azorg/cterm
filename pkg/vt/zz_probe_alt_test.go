// File: "zz_probe_alt_test.go"

package vt

import (
	"fmt"
	"testing"
)

func Test_ZZProbeAltRestore(t *testing.T) {
	term := MustNew(20, 6)
	term.Write([]byte("line1\r\nline2\r\nprompt$ "))
	// alt screen
	term.Write([]byte("\x1b[?1049h"))
	for i := 0; i < 5; i++ {
		term.Write([]byte(fmt.Sprintf("MC-%d abcdef\r\n", i)))
	}
	// exit alt screen
	term.Write([]byte("\x1b[?1049l"))
	term.Write([]byte("next$ "))
	for y := 0; y < 6; y++ {
		row := ""
		for x := 0; x < 20; x++ {
			c := term.Cell(x, y)
			if c.R == 0 {
				row += " "
			} else {
				row += string(c.R)
			}
		}
		fmt.Printf("%d: |%s|\n", y, row)
	}
	fmt.Printf("alt=%v\n", term.Modes().AltScreen)
}

// EOF: "zz_probe_alt_test.go"
