// File: "wrap.go"

package fynemd

import (
	"sort"
	"strings"
	"unicode"

	"github.com/clipperhouse/displaywidth"
	"github.com/clipperhouse/uax14"
)

// breakSpace отличает разделитель слов от неразрывных пробелов.
func breakSpace(r rune) bool {
	return r != '\u00a0' && r != '\u2007' && r != '\u202f' && unicode.IsSpace(r)
}

// prose сохраняет неразрывные пробелы, остальные пробельные серии сжимает.
func prose(s string) string {
	return strings.Join(strings.FieldsFunc(s, breakSpace), " ")
}

// wrapCell используется также для одной логической строки обычного текста.
func wrapCell(text string, width int) []string {
	return wrapLine(prose(text), max(1, width), 0, false)
}

// wrapLine обходит графемы один раз. Абсолютные смещения позволяют вернуться
// к пробелу без повторного поиска конца длинного слова. Код не теряет пробелы.
func wrapLine(s string, width, indent int, code bool) []string {
	if displaywidth.String(s) <= width {
		return []string{s}
	}
	type position struct{ offset, cells int }
	var start, word, soft, end position
	var rows []string
	emit := func(cut position) {
		part := s[start.offset:cut.offset]
		if !code {
			part = strings.TrimRight(part, " ")
		}
		rows = append(rows, part)
		start = cut
	}
	limit := width
	bound := 0
	g := displaywidth.StringGraphemes(s)
	for g.Next() {
		if bound <= end.offset {
			advance, _ := uax14.NextBreak(s[end.offset:])
			bound = end.offset + advance
		}
		cluster, w := g.Value(), g.Width()
		if !code && cluster == " " && end.cells+w-start.cells > limit {
			end.offset += len(cluster)
			end.cells += w
			emit(end)
			continue
		}
		for end.cells > start.cells && end.cells+w-start.cells > limit {
			cut := end
			if word.offset > start.offset {
				cut = word
			} else if soft.offset > start.offset {
				cut = soft
			}
			emit(cut)
			limit = width - indent
		}
		end.offset += len(cluster)
		end.cells += w
		if cluster == " " {
			word = end
		} else if end.offset == bound {
			soft = end
		}
	}
	if start.offset < len(s) {
		emit(end)
	}
	return rows
}

// column хранит ширины полного текста и самого длинного слова столбца.
type column struct{ natural, word int }

func (c *column) measure(text string) {
	c.natural = max(c.natural, TableMinCol, displaywidth.String(text))
	c.word = max(c.word, TableMinCol)
	for word := range strings.SplitSeq(text, " ") {
		c.word = max(c.word, displaywidth.String(word))
	}
}

// fitColumns ограничивает самые широкие столбцы общим потолком. При
// достаточном бюджете не дробит слова ради более широких соседних ячеек.
func fitColumns(cols []column, budget int) []int {
	words, largest := 0, 0
	for _, c := range cols {
		words += c.word
		largest = max(largest, c.natural)
	}
	widths := make([]int, len(cols))
	fill := func(limit int) int {
		left := budget
		for i, c := range cols {
			floor := TableMinCol
			if words <= budget {
				floor = c.word
			}
			widths[i] = max(floor, min(limit, c.natural))
			left -= widths[i]
		}
		return left
	}
	limit := sort.Search(largest+1, func(n int) bool { return fill(n) < 0 }) - 1
	left := fill(limit)
	for i, c := range cols {
		if left > 0 && widths[i] == limit && limit < c.natural {
			widths[i]++
			left--
		}
	}
	return widths
}

// EOF: "wrap.go"
