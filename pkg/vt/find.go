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
	query := []rune(strings.ToLower(text))
	if len(query) == 0 {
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
	qlen := len(query)

	if backward {
		for line := from; line >= 0; line-- {
			l := textAt(line)
			flat, cellAt, cellOfRune := foldWithCells(l)
			end := len(flat)
			if line == from {
				end = 0
				for i, c := range cellOfRune {
					if c <= fromCol {
						end = flatStart(l, i+1)
					}
				}
			}
			if end > len(flat) {
				end = len(flat)
			}
			if idx := lastIndexRunes(flat[:end], query); idx >= 0 {
				return FindResult{Line: line, Col: cellAt[idx],
					Len: qlen}, true
			}
		}
		return FindResult{}, false
	}
	for line := from; line < total; line++ {
		l := textAt(line)
		flat, cellAt, cellOfRune := foldWithCells(l)
		start := 0
		if line == from {
			start = len(flat)
			for i, c := range cellOfRune {
				if c >= fromCol {
					start = flatStart(l, i)
					break
				}
			}
		}
		if idx := indexRunes(flat[start:], query); idx >= 0 {
			return FindResult{Line: line, Col: cellAt[start+idx],
				Len: qlen}, true
		}
	}
	return FindResult{}, false
}

// foldWithCells строит строку в нижнем регистре по рунам и таблицу
// соответствия каждой руны результата её исходной колонке в клетках.
// Регистронезависимое преобразование может менять число рун/байт
// (например, İ -> i + combining). Возвращает также cellOfRune - колонку
// исходной руны (по индексу исходной руны).
func foldWithCells(s string) (flat []rune, cellAt []int, cellOfRune []int) {
	col := 0
	for _, r := range s {
		cellOfRune = append(cellOfRune, col)
		for _, lr := range strings.ToLower(string(r)) {
			flat = append(flat, lr)
			cellAt = append(cellAt, col)
		}
		col += RuneWidth(r)
	}
	return flat, cellAt, cellOfRune
}

// flatStart возвращает индекс в flat для исходной руны с номером n
// (начало её вклада в flat).
func flatStart(s string, n int) int {
	pos := 0
	i := 0
	for _, r := range s {
		if i == n {
			return pos
		}
		pos += len([]rune(strings.ToLower(string(r))))
		i++
	}
	return pos
}

func indexRunes(hay, needle []rune) int {
	if len(needle) == 0 || len(needle) > len(hay) {
		return -1
	}
	for i := 0; i+len(needle) <= len(hay); i++ {
		ok := true
		for j := range needle {
			if hay[i+j] != needle[j] {
				ok = false
				break
			}
		}
		if ok {
			return i
		}
	}
	return -1
}

func lastIndexRunes(hay, needle []rune) int {
	if len(needle) == 0 || len(needle) > len(hay) {
		return -1
	}
	for i := len(hay) - len(needle); i >= 0; i-- {
		ok := true
		for j := range needle {
			if hay[i+j] != needle[j] {
				ok = false
				break
			}
		}
		if ok {
			return i
		}
	}
	return -1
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
