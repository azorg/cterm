// File: "geometry_test.go"

package fynemd

import (
	"strings"
	"testing"
)

// spec: U6, REQ-MD-001
// origin: 0121
func Test_Render_UnicodeCells(t *testing.T) {
	doc := Parse("| ID | Value |\n| --- | --- |\n| ✅ | one |\n| é | two |\n| 界 | three |\n")
	for _, cols := range []int{16, 80, 16} {
		lines := texts(Render(doc, cols))
		for i, prefix := range []string{" ID  │", "─────┼", " ✅  │", " é   │", " 界  │"} {
			if len(lines) <= i || !strings.HasPrefix(lines[i], prefix) {
				t.Fatalf("width %d: want prefix %q at %d, got %q", cols, prefix, i, lines)
			}
		}
	}
}

// spec: U6, REQ-MD-001
func Test_Render_GraphemeWrap(t *testing.T) {
	for _, cluster := range []string{"界", "✅", "👩‍💻", "🇯🇵", "👍🏽", "1️⃣"} {
		text := strings.Repeat(cluster, 9)
		for _, kind := range []BlockKind{Paragraph, Code} {
			block := Block{Kind: kind, Text: text, Runs: []Run{{Text: text}}}
			got := renderBlock(block, 16)
			if len(got) != 2 || got[0].Text != strings.Repeat(cluster, 8) || strings.TrimSpace(got[1].Text) != cluster {
				t.Errorf("wrapped %q: %q", text, texts(got))
			}
		}
	}
	if got := wrapCell("中文。测试", 4); strings.Join(got, "|") != "中|文。|测试" {
		t.Errorf("punctuation: %q", got)
	}
	if got := wrapCell("x y  z", 3); strings.Join(got, "|") != "x y|z" {
		t.Errorf("nonbreaking space: %q", got)
	}
	if got := wrapCell("ééé", 2); strings.Join(got, "|") != "éé|é" {
		t.Errorf("combining: %q", got)
	}
}

// spec: U6, REQ-MD-001
func Test_Render_ColumnGroups(t *testing.T) {
	doc := Parse("a|b|c|d|e|f\n---|---|---|---|---|---\n1|2|3|4|5|6\n")
	for _, cols := range []int{16, 60, 16} {
		var data strings.Builder
		for _, l := range Render(doc, cols) {
			if len([]rune(l.Text)) > cols {
				t.Errorf("overflow %d: %q", cols, l.Text)
			}
			if l.Kind == LineTableRow {
				data.WriteString(l.Text)
			}
		}
		if got := strings.NewReplacer(" ", "", "│", "").Replace(data.String()); got != "123456" {
			t.Errorf("lost or reordered cells: %q", got)
		}
	}
}

// spec: U6, REQ-MD-001
func Test_Render_WordBudget(t *testing.T) {
	doc := Parse("Name|Note\n---|---\nabcdefghij|one two three four five six\n")
	lines := texts(Render(doc, 20))
	if !strings.Contains(strings.Join(lines, "\n"), "abcdefghij") {
		t.Errorf("split a word that fits: %q", lines)
	}
}

// spec: U6, REQ-MD-001
func Test_Render_LiteralSeparator(t *testing.T) {
	lines := Render(Parse("ID|Mark\n---|---\n1|end│\n"), 20)
	if !strings.HasSuffix(lines[len(lines)-1].Text, "end│") {
		t.Fatal("literal separator lost")
	}
}

func Benchmark_Wrap_LongToken(b *testing.B) {
	s := strings.Repeat("x", 128<<10)
	b.SetBytes(int64(len(s)))
	for b.Loop() {
		wrapCell(s, 78)
	}
}

// EOF: "geometry_test.go"
