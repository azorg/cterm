// File: "lines.go"

package fynemd

import (
	"strings"
)

// Параметры раскладки (SPEC.txt §4).
const (
	// TableMinCol - минимальная ширина столбца таблицы (знаки).
	TableMinCol = 3
	// TablePad - поле вокруг ячейки (знаки с каждой стороны).
	TablePad = 1
	// ListIndent - отступ продолжения пункта списка на уровень вложенности.
	ListIndent = 2
	// RuleMinWidth - минимальная длина горизонтальной линейки.
	RuleMinWidth = 8
)

// Render раскладывает документ в строки шириной не более cols знакомест.
//
// Знакоместо - один моноширинный знак (руна). Перенос по словам, отступы
// списков и ширины столбцов таблицы считаются в знаках, поэтому результат
// не зависит от шрифта и DPI: приложение само выбирает кегль по Line.Kind
// и уровню заголовка. cols < 16 поднимается до 16 (иначе таблицы и списки
// нечитаемы; SPEC.txt §4.1).
//
// Функция чистая: один Document можно раскладывать многократно под разные
// ширины; исходный документ не меняется.
func Render(doc *Document, cols int) []Line {
	if doc == nil {
		return nil
	}
	if cols < 16 {
		cols = 16
	}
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
	inner := cols - 2
	if inner < 8 {
		inner = 8
	}
	lines := textLines(runText(b.Runs), inner, LineText, 0)
	if b.Kind == Quote && len(b.Items) > 0 {
		lines = renderList(b, inner)
	}
	for i := range lines {
		lines[i].Text = "│ " + lines[i].Text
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
		case it.Task == 2:
			marker = "☑ "
		case it.Ordered:
			marker = itoa(it.Number) + ". "
		}
		indent := it.Depth * ListIndent
		pad := strings.Repeat(" ", indent)
		markerWidth := len([]rune(marker))
		width := cols - indent - markerWidth
		if width < 8 {
			width = 8
		}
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
// длинная строка переносится с отступом 2 знака (SPEC.txt §4.4).
func renderCode(b Block, cols int) []Line {
	var out []Line
	for _, s := range strings.Split(b.Text, "\n") {
		runes := []rune(s)
		if len(runes) <= cols {
			out = append(out, Line{Text: s, Kind: LineCode})
			continue
		}
		first := true
		for len(runes) > 0 {
			w := cols
			if !first {
				w = cols - 2
			}
			if w > len(runes) {
				w = len(runes)
			}
			part := string(runes[:w])
			runes = runes[w:]
			if !first {
				part = "  " + part
			}
			out = append(out, Line{Text: part, Kind: LineCode})
			first = false
		}
	}
	return out
}

// textLines переносит текст по словам в строки не длиннее width.
func textLines(text string, width int, kind LineKind, level int) []Line {
	if width < 1 {
		width = 1
	}
	var out []Line
	for _, para := range strings.Split(text, "\n") {
		words := strings.Fields(para)
		if len(words) == 0 {
			out = append(out, Line{Kind: kind, Level: level})
			continue
		}
		cur := ""
		flush := func() {
			if cur != "" {
				out = append(out, Line{Text: cur, Kind: kind, Level: level})
				cur = ""
			}
		}
		for _, w := range words {
			for len([]rune(w)) > width {
				// Слово длиннее строки: режем по знакам.
				if cur != "" {
					flush()
				}
				r := []rune(w)
				out = append(out, Line{Text: string(r[:width]), Kind: kind,
					Level: level})
				w = string(r[width:])
			}
			if cur == "" {
				cur = w
				continue
			}
			if len([]rune(cur))+1+len([]rune(w)) <= width {
				cur += " " + w
				continue
			}
			flush()
			cur = w
		}
		flush()
	}
	return out
}

// runText склеивает инлайны в строку (начертание на уровне блоков;
// инлайн-стили сохраняются в модели и могут быть добавлены в Line позже).
// Ссылки печатаются как текст, если адрес совпадает с текстом — иначе
// "текст (url)" (SPEC.txt §4.5).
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
// (SPEC.txt §4.2-4.6).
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
	n := len(t.Aligns)
	if n == 0 {
		n = len(t.Header)
	}
	for _, row := range t.Rows {
		if len(row) > n {
			n = len(row)
		}
	}
	if n == 0 {
		return nil
	}
	// Тексты ячеек.
	head := make([]string, n)
	for i := 0; i < n && i < len(t.Header); i++ {
		head[i] = runText(t.Header[i].Runs)
	}
	rows := make([][]string, 0, len(t.Rows))
	for _, row := range t.Rows {
		cells := make([]string, n)
		for i := 0; i < n && i < len(row); i++ {
			cells[i] = runText(row[i].Runs)
		}
		rows = append(rows, cells)
	}
	// Естественные ширины столбцов.
	widths := make([]int, n)
	for i := 0; i < n; i++ {
		widths[i] = runeLen(head[i])
		for _, row := range rows {
			if w := runeLen(row[i]); w > widths[i] {
				widths[i] = w
			}
		}
		if widths[i] < TableMinCol {
			widths[i] = TableMinCol
		}
	}
	// Ужимаем широкие столбцы, чтобы таблица влезла в cols (обычный вид).
	for tableWidth(widths) > cols {
		idx := widestColumn(widths)
		if idx < 0 || widths[idx] <= TableMinCol {
			break
		}
		widths[idx]--
	}
	// Не влезает даже минимум — узкий вид без поля (SPEC.txt §4.6).
	narrow := tableWidth(widths) > cols
	var out []Line
	emitRow := func(cells []string, kind LineKind) {
		wrapped := make([][]string, n)
		height := 1
		for i := 0; i < n; i++ {
			wrapped[i] = wrapCell(cells[i], widths[i])
			if len(wrapped[i]) > height {
				height = len(wrapped[i])
			}
		}
		for li := 0; li < height; li++ {
			var b strings.Builder
			if !narrow {
				b.WriteByte(' ')
			}
			for i := 0; i < n; i++ {
				part := ""
				if li < len(wrapped[i]) {
					part = wrapped[i][li]
				}
				b.WriteString(padCell(part, widths[i], alignAt(t.Aligns, i)))
				if i < n-1 {
					if narrow {
						b.WriteString("│")
					} else {
						b.WriteString(" │ ")
					}
				}
			}
			if !narrow {
				b.WriteByte(' ')
			}
			// Пустые ячейки справа не оставляют висящий «│»: строка-
			// продолжение заканчивается текстом последней непустой
			// ячейки (иначе в справке видны «хвосты» разделителей).
			text := strings.TrimRight(b.String(), " ")
			if strings.HasSuffix(text, "│") {
				text = strings.TrimRight(strings.TrimSuffix(text, "│"), " ")
			}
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

// tableWidth возвращает ширину таблицы в ОБЫЧНОМ виде: поле по краям (2) и
// разделители " │ " (3 знака) между колонками.
func tableWidth(widths []int) int {
	total := 2
	for _, w := range widths {
		total += w
	}
	total += 3 * (len(widths) - 1)
	return total
}

// widestColumn возвращает индекс самого широкого (сверх минимума) столбца.
func widestColumn(widths []int) int {
	idx := -1
	for i, w := range widths {
		if w <= TableMinCol {
			continue
		}
		if idx < 0 || w > widths[idx] {
			idx = i
		}
	}
	return idx
}

// wrapCell переносит содержимое ячейки по словам в ширину width.
func wrapCell(text string, width int) []string {
	if width < 1 {
		width = 1
	}
	words := strings.Fields(text)
	if len(words) == 0 {
		return []string{""}
	}
	var out []string
	cur := ""
	for _, w := range words {
		for runeLen(w) > width {
			if cur != "" {
				out = append(out, cur)
				cur = ""
			}
			r := []rune(w)
			out = append(out, string(r[:width]))
			w = string(r[width:])
		}
		if cur == "" {
			cur = w
			continue
		}
		if runeLen(cur)+1+runeLen(w) <= width {
			cur += " " + w
			continue
		}
		out = append(out, cur)
		cur = w
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

// padCell дополняет текст до ширины width с учётом выравнивания.
func padCell(text string, width int, align Align) string {
	n := width - runeLen(text)
	if n < 0 {
		n = 0
	}
	left, right := 0, n
	switch align {
	case AlignRight:
		left, right = n, 0
	case AlignCenter:
		left, right = n/2, n-n/2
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
		seg := w + 2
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
