// File: "lines.go"

package fynemd

import (
	"strings"

	"github.com/clipperhouse/displaywidth"
)

// Render раскладывает документ в строки шириной не более cols знакомест.
//
// Ширина измеряется в клетках Unicode, минимум — 16. Длинный текст
// переносится по словам и границам графем. Узкие таблицы разбиваются на
// группы соседних столбцов с сохранением исходного выравнивания.
//
// Функция чистая: один Document можно раскладывать многократно под разные
// ширины; исходный документ не меняется.
func Render(doc *Document, cols int) []Line {
	if doc == nil {
		return nil
	}
	cols = max(cols, minColumns)
	var out []Line
	for i, b := range doc.Blocks {
		if i > 0 {
			out = append(out, Line{})
		}
		out = append(out, renderBlock(b, cols)...)
	}
	return out
}

// renderBlock раскладывает один блок.
func renderBlock(b Block, cols int) []Line {
	switch b.Kind {
	case Heading:
		return renderHeading(b, cols)
	case Paragraph:
		return textLines(runText(b.Runs), cols, LineText, 0)
	case Quote:
		return renderQuote(b, cols)
	case List:
		return renderList(b, cols)
	case Code:
		return renderCode(b, cols)
	case Table:
		return renderTable(b.Table, cols)
	case Rule:
		return []Line{{Text: strings.Repeat("─", cols), Kind: LineRule}}
	}
	return nil
}

// renderHeading раскладывает заголовок (перенос по словам, без отступа).
func renderHeading(b Block, cols int) []Line {
	lines := textLines(runText(b.Runs), cols, LineHeading, 0)
	for i := range lines {
		lines[i].Level = b.Level
	}
	return lines
}

// renderQuote добавляет префикс "│ " к строкам цитаты.
func renderQuote(b Block, cols int) []Line {
	inner := cols - displaywidth.String(quotePrefix)
	lines := textLines(runText(b.Runs), inner, LineText, 0)
	if b.Kind == Quote && len(b.Items) > 0 {
		lines = renderList(b, inner)
	}
	for i := range lines {
		lines[i].Text = quotePrefix + lines[i].Text
	}
	return lines
}

// renderList раскладывает пункты списка с висячим отступом.
func renderList(b Block, cols int) []Line {
	var out []Line
	for _, it := range b.Items {
		marker := "• "
		switch {
		case it.Task == 1:
			marker = "☐ "
		case it.Task == checkedTask:
			marker = "☑ "
		case it.Ordered:
			marker = itoa(it.Number) + ". "
		}
		markerWidth := displaywidth.String(marker)
		if markerWidth >= cols {
			marker = "• "
			markerWidth = displaywidth.String(marker)
		}
		maxIndent := max(0, cols-markerWidth-minListText)
		indent := min(max(it.Depth, 0), maxIndent/ListIndent) * ListIndent
		pad := strings.Repeat(" ", indent)
		width := cols - indent - markerWidth
		lines := textLines(runText(it.Runs), width, LineText, 0)
		for i, l := range lines {
			if i == 0 {
				l.Text = pad + marker + l.Text
			} else {
				l.Text = pad + strings.Repeat(" ", markerWidth) + l.Text
			}
			out = append(out, l)
		}
	}
	return out
}

// renderCode раскладывает блок кода: строки сохраняются как есть; слишком
// длинная строка переносится с отступом 2 знака (SPEC.md §4.4).
func renderCode(b Block, cols int) []Line {
	var out []Line
	for _, s := range strings.Split(b.Text, "\n") {
		s = strings.ReplaceAll(s, "\t", codeTab)
		for i, part := range wrapLine(s, cols, len(codeIndent), true) {
			if i > 0 {
				part = codeIndent + part
			}
			out = append(out, Line{Text: part, Kind: LineCode})
		}
	}
	return out
}

// textLines сохраняет явные переводы строк, в том числе пустые строки.
func textLines(text string, width int, kind LineKind, level int) []Line {
	var out []Line
	for para := range strings.SplitSeq(text, "\n") {
		for _, part := range wrapCell(para, width) {
			out = append(out, Line{Text: part, Kind: kind, Level: level})
		}
	}
	return out
}

// runText склеивает инлайны в строку (начертание на уровне блоков;
// инлайн-стили сохраняются в модели и могут быть добавлены в Line позже).
// Ссылки печатаются как текст, если адрес совпадает с текстом — иначе
// "текст (url)" (SPEC.md §4.5).
func runText(runs []Run) string {
	var b strings.Builder
	for _, r := range runs {
		txt := r.Text
		if r.Link != "" && r.Link != txt && !strings.HasPrefix(txt, r.Link) {
			txt = txt + " (" + r.Link + ")"
		}
		b.WriteString(txt)
	}
	return b.String()
}

// renderTable раскладывает GFM-таблицу в выровненные по колонкам строки
// (SPEC.md §4.2-4.6).
//
// Геометрия (обычный режим): строка = " " + ячейка1 + " │ " + ячейка2 …
// + " ", ячейка дополняется до ширины столбца; разделитель шапки —
// «─»*(w+2) с «┼» точно под «│». В узком режиме (таблица не влезает даже
// с минимальными колонками) поле убирается: ячейки соединяются «│», а
// правило — «─»*w с «┼».
func renderTable(t *TableData, cols int) []Line {
	if t == nil || (len(t.Header) == 0 && len(t.Rows) == 0) {
		return nil
	}
	n := max(len(t.Aligns), len(t.Header))
	for _, row := range t.Rows {
		if len(row) > n {
			n = len(row)
		}
	}
	if n == 0 {
		return nil
	}
	columns := make([]column, n)
	convert := func(row []Cell) []string {
		cells := make([]string, n)
		for i := range cells {
			if i < len(row) {
				cells[i] = prose(runText(row[i].Runs))
			}
			columns[i].measure(cells[i])
		}
		return cells
	}
	head := convert(t.Header)
	rows := make([][]string, len(t.Rows))
	for i, row := range t.Rows {
		rows[i] = convert(row)
	}
	narrow := n*TableMinCol+n-1+sides*TablePad*n > cols
	groupSize := n
	if n*TableMinCol+n-1 > cols {
		groupSize = (cols + 1) / (TableMinCol + 1)
	}
	var out []Line
	for start := 0; start < n; start += groupSize {
		end := min(start+groupSize, n)
		budget := cols - (end - start - 1)
		if !narrow {
			budget -= sides * TablePad * (end - start)
		}
		widths := fitColumns(columns[start:end], budget)
		out = append(out, tableGroup(t, head, rows, start, widths, narrow)...)
	}
	return out
}

// tableGroup формирует самостоятельную группу со своей частью шапки.
func tableGroup(t *TableData, head []string, rows [][]string, start int, widths []int, narrow bool) []Line {
	n := len(widths)
	var out []Line
	emitRow := func(cells []string, kind LineKind) {
		wrapped := make([][]string, n)
		height := 1
		for i := 0; i < n; i++ {
			wrapped[i] = wrapLine(cells[start+i], widths[i], 0, false)
			if len(wrapped[i]) > height {
				height = len(wrapped[i])
			}
		}
		for li := 0; li < height; li++ {
			// Убираем пустые конечные ячейки до сборки: последняя «│»
			// может принадлежать данным, а не разделителю.
			last := n - 1
			for last > 0 && (li >= len(wrapped[last]) || wrapped[last][li] == "") {
				last--
			}
			var b strings.Builder
			if !narrow {
				b.WriteByte(' ')
			}
			for i := 0; i <= last; i++ {
				if i > 0 {
					if narrow {
						b.WriteString("│")
					} else {
						b.WriteString(" │ ")
					}
				}
				part := ""
				if li < len(wrapped[i]) {
					part = wrapped[i][li]
				}
				b.WriteString(padCell(part, widths[i], alignAt(t.Aligns, start+i)))
			}
			text := strings.TrimRight(b.String(), " ")
			out = append(out, Line{Text: text, Kind: kind})
		}
	}
	if len(t.Header) > 0 {
		emitRow(head, LineTableHeader)
		out = append(out, Line{Text: tableRule(widths, narrow),
			Kind: LineTableRule})
	}
	for _, row := range rows {
		emitRow(row, LineTableRow)
	}
	return out
}

// padCell дополняет текст до ширины width с учётом выравнивания.
func padCell(text string, width int, align Align) string {
	n := width - displaywidth.String(text)
	if n < 0 {
		n = 0
	}
	left, right := 0, n
	switch align {
	case AlignRight:
		left, right = n, 0
	case AlignCenter:
		left, right = n/sides, n-n/sides
	}
	return strings.Repeat(" ", left) + text + strings.Repeat(" ", right)
}

// tableRule строит разделитель шапки: «┼» стоит ТОЧНО под «│» строк.
//
// Обычный вид: сегмент «─»*(w+2) (поле+ячейка+поле) и «┼» между ними.
// Узкий вид: «─»*w и «┼».
func tableRule(widths []int, narrow bool) string {
	var b strings.Builder
	for i, w := range widths {
		seg := w + sides*TablePad
		if narrow {
			seg = w
		}
		b.WriteString(strings.Repeat("─", seg))
		if i < len(widths)-1 {
			b.WriteString("┼")
		}
	}
	return b.String()
}

// alignAt возвращает выравнивание столбца i (за пределами - влево).
func alignAt(aligns []Align, i int) Align {
	if i < len(aligns) {
		return aligns[i]
	}
	return AlignLeft
}

// runeLen возвращает число знаков в строке.
func runeLen(s string) int { return len([]rune(s)) }

// itoa переводит число в строку (без пакета strconv: он не нужен, а
// зависимость от него в чистом коде не добавляет ценности).
func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var d []byte
	for v > 0 {
		d = append([]byte{byte('0' + v%10)}, d...)
		v /= 10
	}
	if neg {
		d = append([]byte{'-'}, d...)
	}
	return string(d)
}

// EOF: "lines.go"
