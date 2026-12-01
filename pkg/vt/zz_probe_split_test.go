// File: "zz_probe_split_test.go"

package vt

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func screenText(t *Terminal, w, h int) string {
	var b strings.Builder
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := t.Cell(x, y)
			if c.R == 0 {
				b.WriteByte(' ')
			} else {
				b.WriteRune(c.R)
			}
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func Test_ZZProbeSplitMC(t *testing.T) {
	raw, err := os.ReadFile("/tmp/mc.raw")
	if err != nil {
		t.Skip(err)
	}
	const w, h = 100, 30
	base := MustNew(w, h)
	base.Write([]byte("bash-5.2$ echo BEFORE; pwd\r\nBEFORE\r\n/home/user/work/legacy-project\r\nbash-5.2$ mc\r\n"))
	base.Write(raw)
	want := base.Modes().AltScreen
	t.Logf("whole: alt=%v", want)

	for _, chunk := range []int{1, 2, 3, 5, 7, 11, 64} {
		term := MustNew(w, h)
		term.Write([]byte("bash-5.2$ echo BEFORE; pwd\r\nBEFORE\r\n/home/user/work/legacy-project\r\nbash-5.2$ mc\r\n"))
		prefix := []byte("bash-5.2$ echo BEFORE; pwd\r\nBEFORE\r\n/home/user/work/legacy-project\r\nbash-5.2$ mc\r\n")
		_ = prefix
		all := raw
		for i := 0; i < len(all); i += chunk {
			j := i + chunk
			if j > len(all) {
				j = len(all)
			}
			term.Write(all[i:j])
		}
		alt := term.Modes().AltScreen
		same := screenText(term, w, h) == screenText(base, w, h)
		fmt.Printf("chunk=%d alt=%v same=%v\n", chunk, alt, same)
		if !same {
			a := screenText(term, w, h)
			b := screenText(base, w, h)
			for i := 0; i < len(a) && i < len(b); i++ {
				if a[i] != b[i] {
					fmt.Printf("  first diff at %d: got %q want %q\n", i, a[i], b[i])
					break
				}
			}
		}
	}
}

// EOF: "zz_probe_split_test.go"
