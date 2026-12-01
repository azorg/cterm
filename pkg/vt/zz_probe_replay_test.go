// File: "zz_probe_replay_test.go"

package vt

import (
	"fmt"
	"os"
	"testing"
)

func dump(t *Terminal, w, h int) string {
	out := ""
	for y := 0; y < h; y++ {
		row := ""
		for x := 0; x < w; x++ {
			c := t.Cell(x, y)
			if c.R == 0 {
				row += " "
			} else {
				row += string(c.R)
			}
		}
		out += fmt.Sprintf("%02d |%s|\n", y, row)
	}
	return out
}

func Test_ZZProbeReplayMC(t *testing.T) {
	raw, err := os.ReadFile("/tmp/mc.raw")
	if err != nil {
		t.Skip(err)
	}
	term := MustNew(100, 30)
	// первичный экран: несколько строк оболочки
	term.Write([]byte("bash-5.2$ echo BEFORE; pwd\r\nBEFORE\r\n/home/user/work/legacy-project\r\nbash-5.2$ mc\r\n"))
	term.Write(raw)
	fmt.Printf("alt=%v\n%s", term.Modes().AltScreen, dump(term, 100, 30))
}

// EOF: "zz_probe_replay_test.go"
