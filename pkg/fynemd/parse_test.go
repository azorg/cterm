// File: "parse_test.go"

package fynemd

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_Parse_Kinds - виды блоков и их порядок (SPEC.txt §7.1).
func Test_Parse_Kinds(t *testing.T) {
	md := "# H1\n\ntext\n\n## H2\n\n- a\n- b\n\n```\nls -l\n```\n\n> q\n\n---\n"
	doc := Parse(md)
	require.NotNil(t, doc)
	var got []string
	for _, b := range doc.Blocks {
		got = append(got, b.Kind.String())
	}
	require.Equal(t, []string{"heading", "paragraph", "heading", "list",
		"code", "quote", "rule"}, got)
	require.Equal(t, 1, doc.Blocks[0].Level)
	require.Equal(t, 2, doc.Blocks[2].Level)
}

// Test_Parse_Inline - инлайн-разметка и ссылки (SPEC.txt §7.1).
func Test_Parse_Inline(t *testing.T) {
	doc := Parse("a **bold** and *it* and `code` and ~~del~~ and [link](https://x)\n")
	require.Equal(t, 1, len(doc.Blocks))
	runs := doc.Blocks[0].Runs
	var b strings.Builder
	for _, r := range runs {
		b.WriteString(r.Text)
	}
	require.Equal(t, "a bold and it and code and del and link", b.String())
	var hasBold, hasIt, hasCode, hasStrike, hasLink bool
	for _, r := range runs {
		hasBold = hasBold || r.Bold
		hasIt = hasIt || r.Italic
		hasCode = hasCode || r.Code
		hasStrike = hasStrike || r.Strike
		hasLink = hasLink || r.Link == "https://x"
	}
	require.True(t, hasBold && hasIt && hasCode && hasStrike && hasLink,
		"начертание сохранено: %+v", runs)
}

// Test_Parse_Lists - вложенность, нумерация, task-list (SPEC.txt §3.3).
func Test_Parse_Lists(t *testing.T) {
	doc := Parse("- a\n- b\n  - b1\n\n1. one\n2. two\n\n- [ ] todo\n- [x] done\n")
	var lists []Block
	for _, b := range doc.Blocks {
		if b.Kind == List {
			lists = append(lists, b)
		}
	}
	require.Equal(t, 3, len(lists), "три списка (bullet/ordered/task)")

	// Вложенность.
	require.Equal(t, 3, len(lists[0].Items))
	require.Equal(t, 0, lists[0].Items[0].Depth)
	require.Equal(t, 1, lists[0].Items[2].Depth, "b1 вложен")

	// Нумерация.
	require.True(t, lists[1].Items[0].Ordered)
	require.Equal(t, 1, lists[1].Items[0].Number)
	require.Equal(t, 2, lists[1].Items[1].Number)

	// task-list.
	require.Equal(t, 1, lists[2].Items[0].Task)
	require.Equal(t, 2, lists[2].Items[1].Task)
}

// Test_Parse_Code - fenced и indented код, язык (SPEC.txt §3.1).
func Test_Parse_Code(t *testing.T) {
	doc := Parse("```bash\necho hi\nprintf x\n```\n\n    indented\n")
	var codes []Block
	for _, b := range doc.Blocks {
		if b.Kind == Code {
			codes = append(codes, b)
		}
	}
	require.Equal(t, 2, len(codes))
	require.Equal(t, "bash", codes[0].Language)
	require.Equal(t, "echo hi\nprintf x", codes[0].Text)
	require.Equal(t, "indented", codes[1].Text)
}

// Test_Parse_Table - шапка, строки, выравнивания (SPEC.txt §7.1).
func Test_Parse_Table(t *testing.T) {
	doc := Parse("| a | b | c |\n|:--|--:|:-:|\n| 1 | 2 | 3 |\n| 4 | 5 | 6 |\n")
	require.Equal(t, 1, len(doc.Blocks))
	tb := doc.Blocks[0].Table
	require.NotNil(t, tb)
	require.Equal(t, 3, len(tb.Header))
	require.Equal(t, 2, len(tb.Rows))
	require.Equal(t, []Align{AlignLeft, AlignRight, AlignCenter}, tb.Aligns)
	require.Equal(t, "a", runText(tb.Header[0].Runs))
	require.Equal(t, "5", runText(tb.Rows[1][1].Runs))
}

// Test_Parse_NoErrors - мусор не паникует, Parse(nil) пуст (SPEC.txt §2.2).
func Test_Parse_NoErrors(t *testing.T) {
	require.Equal(t, 0, len(Parse("").Blocks))
	// Незакрытый «забор» и «мусорные» символы не паникуют: goldmark
	// разбирает их как текст/код (SPEC.txt §2.2).
	require.NotNil(t, Parse("<<<>>>|||\n```\n"))
	doc := Parse("# h\n\n<table><tr><td>x</td></tr></table>\n")
	require.NotNil(t, doc)
}

// Test_Package_NoFyneImport - пакет не зависит от Fyne (SPEC.txt §1.3).
func Test_Package_NoFyneImport(t *testing.T) {
	files, err := filepath.Glob("*.go")
	require.NoError(t, err)
	fset := token.NewFileSet()
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		af, err := parser.ParseFile(fset, f, nil, parser.ImportsOnly)
		require.NoError(t, err)
		for _, imp := range af.Imports {
			path := strings.Trim(imp.Path.Value, `"`)
			require.False(t, strings.HasPrefix(path, "fyne.io"),
				"%s импортирует Fyne (%s): пакет должен быть независим",
				f, path)
		}
	}
}

// EOF: "parse_test.go"
