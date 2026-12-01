// File: "parse.go"

package fynemd

import (
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	ast2 "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
)

// Parse разбирает markdown (CommonMark 1.0 + GFM) в Document.
//
// Поддерживается: заголовки ATX, абзацы, маркированные/нумерованные
// списки (включая task-list), блоки кода (fenced и с отступом), цитаты,
// горизонтальные линейки, GFM-таблицы (с выравниванием), инлайн-разметка
// (**жирный**, *курсив*, `код`, ~~зачёркнутый~~, ссылки, изображения).
// Не поддерживается (см. SPEC.txt §6): HTML-блоки как разметка (их текст
// сохраняется как обычный текст), сноски, подсветка синтаксиса, ленивые
// переносы внутри таблиц.
//
// Функция не зависит от Fyne; результат можно рендерить в любой ширине
// (Render) многократно.
func Parse(markdown string) *Document {
	src := []byte(markdown)
	md := goldmark.New(goldmark.WithExtensions(extension.GFM))
	root := md.Parser().Parse(text.NewReader(src))
	doc := &Document{}
	parseBlocks(root, src, doc, 0)
	return doc
}

// parseBlocks обходит блоки контейнера (документ/цитата) и наполняет doc.
// quote - находимся ли внутри цитаты (вложенные цитаты уплощаются, но
// сохраняется признак цитаты у блоков).
func parseBlocks(n ast.Node, src []byte, doc *Document, depth int) {
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		switch t := c.(type) {
		case *ast.Heading:
			doc.Blocks = append(doc.Blocks, Block{Kind: Heading,
				Level: t.Level, Runs: inlineRuns(t, src, inlineState{})})
		case *ast.Paragraph:
			doc.Blocks = append(doc.Blocks, Block{Kind: Paragraph,
				Runs: inlineRuns(t, src, inlineState{})})
		case *ast.TextBlock:
			doc.Blocks = append(doc.Blocks, Block{Kind: Paragraph,
				Runs: inlineRuns(t, src, inlineState{})})
		case *ast.List:
			doc.Blocks = append(doc.Blocks, parseList(t, src, depth))
		case *ast.Blockquote:
			// Вложенные блоки цитаты: абзацы и списки становятся
			// отдельными блоками Quote/List; вложенность цитат
			// уплощаем (SPEC.txt §5.4).
			sub := &Document{}
			parseBlocks(t, src, sub, depth)
			for _, b := range sub.Blocks {
				b.Kind = quoteKind(b.Kind)
				doc.Blocks = append(doc.Blocks, b)
			}
		case *ast.FencedCodeBlock:
			doc.Blocks = append(doc.Blocks, Block{Kind: Code,
				Text: codeText(t, src), Language: string(t.Language(src))})
		case *ast.CodeBlock:
			doc.Blocks = append(doc.Blocks, Block{Kind: Code,
				Text: codeText(t, src)})
		case *ast.ThematicBreak:
			doc.Blocks = append(doc.Blocks, Block{Kind: Rule})
		case *ast2.Table:
			doc.Blocks = append(doc.Blocks, Block{Kind: Table,
				Table: parseTable(t, src)})
		case *ast.HTMLBlock, *ast.RawHTML:
			// HTML-разметка не интерпретируется; её текст сохраняем как
			// обычный абзац (SPEC.txt §6.2).
			if txt := strings.TrimSpace(string(nodeText(c, src))); txt != "" {
				doc.Blocks = append(doc.Blocks, Block{Kind: Paragraph,
					Runs: []Run{{Text: txt}}})
			}
		default:
			// Неизвестный блок: рекурсивно обходим его содержимое, чтобы
			// не потерять текст (fail-open по содержимому).
			parseBlocks(c, src, doc, depth)
		}
	}
}

// quoteKind переносит признак цитаты на вид блока.
func quoteKind(k BlockKind) BlockKind {
	switch k {
	case Paragraph, Heading, List, Quote:
		return Quote
	}
	return k
}

// parseList собирает пункты списка (включая вложенные) в один блок Items.
func parseList(l *ast.List, src []byte, depth int) Block {
	b := Block{Kind: List}
	number := l.Start
	if number <= 0 {
		number = 1
	}
	for it := l.FirstChild(); it != nil; it = it.NextSibling() {
		item, ok := it.(*ast.ListItem)
		if !ok {
			continue
		}
		it2 := Item{Depth: depth, Ordered: l.IsOrdered(), Number: number}
		if l.IsOrdered() {
			number++
		}
		it2.Runs, it2.Task = itemFirstRuns(item, src)
		b.Items = append(b.Items, it2)
		// Вложенные списки - следующими пунктами с Depth+1.
		for c := item.FirstChild(); c != nil; c = c.NextSibling() {
			if sub, ok := c.(*ast.List); ok {
				nested := parseList(sub, src, depth+1)
				b.Items = append(b.Items, nested.Items...)
			}
		}
	}
	return b
}

// itemFirstRuns извлекает инлайны первого абзаца пункта и признак
// task-list (0 - нет, 1 - [ ], 2 - [x]). TaskCheckBox в goldmark лежит
// первым дочерним узлом абзаца пункта.
func itemFirstRuns(item *ast.ListItem, src []byte) ([]Run, int) {
	task := 0
	for c := item.FirstChild(); c != nil; c = c.NextSibling() {
		var para ast.Node
		switch c.(type) {
		case *ast.Paragraph, *ast.TextBlock:
			para = c
		default:
			continue
		}
		if cb, ok := para.FirstChild().(*ast2.TaskCheckBox); ok {
			if cb.IsChecked {
				task = 2
			} else {
				task = 1
			}
		}
		return inlineRuns(para, src, inlineState{}), task
	}
	return nil, task
}

// parseTable разбирает GFM-таблицу с шапкой и выравниваниями.
func parseTable(t *ast2.Table, src []byte) *TableData {
	tbl := &TableData{}
	for row := t.FirstChild(); row != nil; row = row.NextSibling() {
		switch r := row.(type) {
		case *ast2.TableHeader:
			tbl.Header = tableCells(r, src)
		case *ast2.TableRow:
			if cells := tableCells(r, src); len(cells) > 0 {
				tbl.Rows = append(tbl.Rows, cells)
			}
		}
	}
	for _, a := range t.Alignments {
		tbl.Aligns = append(tbl.Aligns, alignOf(a))
	}
	n := len(tbl.Aligns)
	if n == 0 {
		n = len(tbl.Header)
	}
	for len(tbl.Aligns) < n {
		tbl.Aligns = append(tbl.Aligns, AlignLeft)
	}
	return tbl
}

// tableCells собирает ячейки строки таблицы.
func tableCells(row ast.Node, src []byte) []Cell {
	var cells []Cell
	for c := row.FirstChild(); c != nil; c = c.NextSibling() {
		cells = append(cells, Cell{Runs: inlineRuns(c, src, inlineState{})})
	}
	return cells
}

// alignOf переводит выравнивание goldmark в наше.
func alignOf(a ast2.Alignment) Align {
	switch a {
	case ast2.AlignRight:
		return AlignRight
	case ast2.AlignCenter:
		return AlignCenter
	}
	return AlignLeft
}

// inlineState - накопленные признаки инлайн-разметки при обходе.
type inlineState struct {
	bold, italic, code, strike bool
	link                       string
}

// inlineRuns собирает текстовые фрагменты узла с начертанием.
func inlineRuns(n ast.Node, src []byte, st inlineState) []Run {
	var out []Run
	var walk func(ast.Node, inlineState)
	walk = func(node ast.Node, cur inlineState) {
		for c := node.FirstChild(); c != nil; c = c.NextSibling() {
			switch t := c.(type) {
			case *ast.Text:
				txt := string(t.Segment.Value(src))
				if t.SoftLineBreak() || t.HardLineBreak() {
					txt += " "
				}
				addRun(&out, txt, cur)
			case *ast.String:
				addRun(&out, string(t.Value), cur)
			case *ast.CodeSpan:
				cur2 := cur
				cur2.code = true
				addRun(&out, string(segmentText(t, src)), cur2)
			case *ast.Emphasis:
				cur2 := cur
				if t.Level >= 2 {
					cur2.bold = true
				} else {
					cur2.italic = true
				}
				walk(c, cur2)
			case *ast2.Strikethrough:
				cur2 := cur
				cur2.strike = true
				walk(c, cur2)
			case *ast.Link:
				cur2 := cur
				cur2.link = string(t.Destination)
				walk(c, cur2)
			case *ast.AutoLink:
				url := string(t.URL(src))
				addRun(&out, url, cur)
			case *ast.Image:
				// Изображение: остаётся alt-текст (SPEC.txt §6.1).
				walk(c, cur)
			case *ast2.TaskCheckBox:
				continue
			default:
				walk(c, cur)
			}
		}
	}
	walk(n, st)
	return mergeRuns(out)
}

// addRun добавляет фрагмент, сохраняя начертание.
func addRun(out *[]Run, text string, st inlineState) {
	if text == "" {
		return
	}
	*out = append(*out, Run{Text: text, Bold: st.bold, Italic: st.italic,
		Code: st.code, Strike: st.strike, Link: st.link})
}

// mergeRuns склеивает соседние фрагменты с одинаковым начертанием: так
// строки короче, а рендер проще.
func mergeRuns(in []Run) []Run {
	out := make([]Run, 0, len(in))
	for _, r := range in {
		if n := len(out); n > 0 {
			p := &out[n-1]
			if p.Bold == r.Bold && p.Italic == r.Italic && p.Code == r.Code &&
				p.Strike == r.Strike && p.Link == r.Link {
				p.Text += r.Text
				continue
			}
		}
		out = append(out, r)
	}
	return out
}

// segmentText возвращает текст узла из его дочерних Text-сегментов.
func segmentText(n ast.Node, src []byte) []byte {
	var out []byte
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		if t, ok := c.(*ast.Text); ok {
			out = append(out, t.Segment.Value(src)...)
			continue
		}
		out = append(out, segmentText(c, src)...)
	}
	return out
}

// codeText собирает строки блока кода.
func codeText(n ast.Node, src []byte) string {
	var b strings.Builder
	for i := 0; i < n.Lines().Len(); i++ {
		seg := n.Lines().At(i)
		b.Write(seg.Value(src))
	}
	return strings.TrimRight(b.String(), "\n")
}

// nodeText возвращает весь текстовый сегмент поддерева (для HTML-блоков).
func nodeText(n ast.Node, src []byte) []byte {
	var out []byte
	switch t := n.(type) {
	case *ast.Text:
		out = append(out, t.Segment.Value(src)...)
	case *ast.RawHTML:
		for i := 0; i < t.Segments.Len(); i++ {
			seg := t.Segments.At(i)
			out = append(out, seg.Value(src)...)
		}
	}
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		out = append(out, nodeText(c, src)...)
	}
	return out
}

// EOF: "parse.go"
