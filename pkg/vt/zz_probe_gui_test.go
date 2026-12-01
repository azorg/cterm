// File: "zz_probe_gui_test.go"

package vt

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"
)

func Test_ZZProbeGUITypescript(t *testing.T) {
	raw, err := os.ReadFile("/tmp/gui.typescript")
	if err != nil {
		t.Skip(err)
	}
	// убираем служебные строки script(1)
	var b bytes.Buffer
	for _, line := range bytes.SplitAfter(raw, []byte("\n")) {
		if bytes.HasPrefix(line, []byte("Script started on ")) ||
			bytes.HasPrefix(line, []byte("Script done on ")) {
			continue
		}
		b.Write(line)
	}
	data := b.Bytes()
	fmt.Printf("stream %d bytes\n", len(data))
	term := MustNew(100, 30)
	term.Write(data)
	fmt.Printf("alt=%v scrollback=%d\n", term.Modes().AltScreen, term.ScrollbackLen())
	for y := 0; y < 30; y++ {
		var row strings.Builder
		for x := 0; x < 100; x++ {
			c := term.Cell(x, y)
			if c.R == 0 {
				row.WriteByte(' ')
			} else {
				row.WriteRune(c.R)
			}
		}
		fmt.Printf("%02d |%s|\n", y, strings.TrimRight(row.String(), " "))
	}
	tail := data
	if len(tail) > 300 {
		tail = tail[len(tail)-300:]
	}
	fmt.Printf("TAIL %q\n", tail)
}

// EOF: "zz_probe_gui_test.go"
