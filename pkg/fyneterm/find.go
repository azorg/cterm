// File: "find.go"

package fyneterm

// FindNext ищет text в истории и на экране, начиная от текущего
// выделения (или от верха видимой части), прокручивает к совпадению и
// ВЫДЕЛЯЕТ его (подсветка + «Копировать» работает сразу). backward -
// искать назад.
//
// Возвращает false, если вхождений нет (тогда выделение/прокрутка не
// меняются). Общий код cterm/ctty (TERM-02: поиск по прокрутке).
func (t *Terminal) FindNext(text string, backward bool) bool {
	if t.term == nil {
		return false
	}
	cols, rows := t.term.Size()
	histLen := t.term.ScrollbackLen()

	// Начало поиска: от начала текущего выделения, иначе от верха
	// видимой части (вперёд) или от низа (назад).
	from, fromCol := 0, 0
	if t.sel.active {
		start, _ := t.selectionRange()
		if start >= 0 {
			from, fromCol = start/cols, start%cols
		}
	} else if backward {
		from = histLen + rows - 1
	} else {
		from = histLen - t.scrollOff
		if from < 0 {
			from = 0
		}
	}
	if backward && t.sel.active {
		fromCol-- // не находить то же самое вхождение повторно
		if fromCol < 0 {
			from--
			fromCol = cols - 1
		}
	}

	res, ok := t.term.Find(text, from, fromCol, backward)
	if !ok {
		// Дошли до края - переносимся в начало/конец (как в браузерах и
		// терминалах): поиск по кругу, иначе «дальше» после последнего
		// вхождения молча ничего не делает.
		if backward {
			res, ok = t.term.Find(text, -1, 0, true)
		} else {
			res, ok = t.term.Find(text, 0, 0, false)
		}
		if !ok {
			return false
		}
	}
	// Абсолютные координаты -> позиции выделения (строка*cols + колонка).
	t.sel.active = true
	t.sel.grain = grainChar
	t.sel.dragging = false
	t.sel.start = res.Line*cols + res.Col
	end := res.Line*cols + res.Col + res.Len - 1
	if res.Len <= 0 {
		end = t.sel.start
	}
	t.sel.end = end
	t.sel.anchor = t.sel.start

	// Прокрутка: совпадение должно быть видно (в середине экрана).
	if res.Line < histLen {
		t.scrollOff = histLen - res.Line
		maxOff := histLen
		if t.scrollOff > maxOff {
			t.scrollOff = maxOff
		}
		if t.scrollOff < 0 {
			t.scrollOff = 0
		}
		// Центрируем: половина экрана вверх от совпадения.
		t.scrollOff += rows / 2
		if t.scrollOff > histLen {
			t.scrollOff = histLen
		}
	} else {
		t.scrollOff = 0
	}
	t.refresh()
	return true
}

// ClearFind снимает выделение, поставленное поиском.
func (t *Terminal) ClearFind() {
	if t.sel.active {
		t.ClearSelection()
	}
}

// EOF: "find.go"
