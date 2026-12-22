// File: "help_geometry_test.go"

//go:build gui

package main

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// spec: U6, REQ-MD-001
// origin: 0121
func Test_HelpBody_UnicodeSelection(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	h := newHelpBody("✅é🇯🇵X", nil)
	for _, width := range []float32{420, 220, 420} {
		h.Resize(fyne.NewSize(width, 180))
		l := h.lines[0]
		r := helpBodyRenderer{body: h}
		for _, tc := range []struct {
			col, span int
			want      string
		}{{0, 2, "✅"}, {2, 1, "é"}, {3, 2, "🇯🇵"}, {5, 1, "X"}} {
			at := func(col int) int { return h.indexAt(fyne.NewPos(helpPad+(float32(col)+0.5)*l.cellW, l.y+l.lineH/2)) }
			h.sel = helpSel{active: true, start: at(tc.col), end: at(tc.col + tc.span - 1)}
			if got := h.SelectedText(); got != tc.want {
				t.Errorf("cell %d: got %q, want %q", tc.col, got, tc.want)
			}
			x, w := r.lineSpan(0)
			if x != helpPad+float32(tc.col)*l.cellW || w != float32(tc.span)*l.cellW {
				t.Errorf("bad span at %d: x=%g w=%g", tc.col, x, w)
			}
		}
	}
}

// spec: U6, REQ-MD-001
func Test_HelpBody_TableReflow(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	body := newHelpBody("ID|Value\n---|---\n✅|"+strings.Repeat("слово ", 12)+"\n界|ok", nil)
	for _, width := range []float32{300, 1000, 300} {
		body.Resize(fyne.NewSize(width, 400))
		renderer := test.WidgetRenderer(body).(*helpBodyRenderer)
		renderer.Layout(body.Size())
		count := 0
		for _, l := range body.lines {
			if strings.Contains(l.text, "слово") {
				count++
			}
			if float32(l.grid[l.cols].cell)*l.cellW > width-2*helpPad+1 {
				t.Errorf("overflow %.1f: %q", width, l.text)
			}
		}
		if (width == 1000) != (count == 1) {
			t.Errorf("unexpected row count %d at %.0f", count, width)
		}
		found := false
		for i, part := range renderer.texts {
			if part.Text == "✅" && i+1 < len(renderer.texts) {
				found = true
				if got, want := renderer.texts[i+1].Position().X, float32(helpPad)+3*body.lines[0].cellW; got != want {
					t.Errorf("text after wide glyph starts at %g, want %g", got, want)
				}
			}
		}
		if !found {
			t.Fatal("wide cell not rendered")
		}
	}
}

// EOF: "help_geometry_test.go"
