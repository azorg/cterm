// File: "find.go"

package vt

import "strings"

// FindResult - найденное вхождение текста в историю/экран (TERM-02:
// поиск по прокрутке).
type FindResult struct {
	// Line - абсолютная строка: 0..ScrollbackLen()-1 - история,
	// ScrollbackLen().. - видимый экран.
	Line int
	// Col - колонка начала вхождения (в символах экрана).
	Col int
	// Len - длина вхождения в символах экрана.
	Len int
}

// Find ищет text (без учёта регистра) начиная с абсолютной строки from и
// колонки fromCol. backwards=true - в обратную сторону, до начала.
//
// Поиск идёт построчно: совпадение не переносится через границу строк
// (в терминале перенос - свойство вывода, а не текст программы). Пустой
// запрос и отсутствие вхождений дают (FindResult{}, false).
func (t *Terminal) Find(text string, from, fromCol int, backward bool) (
	FindResult, bool) {
	query := strings.ToLower(text)
	if query == "" {
		return FindResult{}, false
	}
	t.mu.Lock()
	defer t.mu.Unlock()

	cols := t.cur.cols
	rows := t.cur.rows
	total := t.hist.Len() + rows
	if total <= 0 {
		return FindResult{}, false
	}
	// Начало поиска в допустимом диапазоне строк.
	if from < 0 {
		from = 0
		if backward {
			from = total - 1
		}
	}
	if from >= total {
		if !backward {
			return FindResult{}, false
		}
		from = total - 1
	}
	if fromCol < 0 {
		fromCol = 0
	}
	textAt := func(line int) string { return t.lineTextLocked(line, cols) }
	qlen := len([]rune(query))

	if backward {
		for line := from; line >= 0; line-- {
			l := textAt(line)
			end := len(l)
			if line == from {
				// Включая позицию курсора поиска (fromCol).
				end = minInt(fromCol+1, len(l))
			}
			if idx := lastIndexIn(l[:end], query); idx >= 0 {
				return FindResult{Line: line, Col: idx, Len: qlen}, true
			}
		}
		return FindResult{}, false
	}
	for line := from; line < total; line++ {
		l := textAt(line)
		start := 0
		if line == from {
			start = minInt(fromCol, len(l))
		}
		// Индекс байтовый; колонка - в клетках экрана (широкие символы
		// занимают две).
		if idx := strings.Index(strings.ToLower(l[start:]), query); idx >= 0 {
			return FindResult{Line: line,
				Col: start + cellWidth(l[start:start+idx]),
				Len: qlen}, true
		}
	}
	return FindResult{}, false
}

// lineTextLocked возвращает текст абсолютной строки (история или экран)
// без хвостовых пробелов. Вызывается под t.mu.
func (t *Terminal) lineTextLocked(line, cols int) string {
	histLen := t.hist.Len()
	var cells []Cell
	if line < histLen {
		cells = t.hist.Line(line)
	} else {
		l := t.cur.lineAt(line - histLen)
		if l == nil {
			return ""
		}
		cells = l.cells
	}
	var b strings.Builder
	b.Grow(len(cells))
	for x := 0; x < len(cells) && x < cols; x++ {
		r := cells[x].R
		if r == 0 {
			r = ' '
		}
		b.WriteRune(r)
	}
	return strings.TrimRight(b.String(), " ")
}

// lastIndexIn ищет последнее вхождение query в l (оба в нижнем регистре);
// возвращает индекс в СИМВОЛАХ строки.
func lastIndexIn(l, query string) int {
	idx := strings.LastIndex(strings.ToLower(l), query)
	if idx < 0 {
		return -1
	}
	return cellWidth(l[:idx])
}

// cellWidth - ширина строки в КЛЕТКАХ экрана: широкие символы (CJK,
// эмодзи) занимают две клетки, как и при отрисовке.
func cellWidth(s string) int {
	w := 0
	for _, r := range s {
		w += RuneWidth(r)
	}
	return w
}

// minInt - минимум двух чисел.
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// EOF: "find.go"
