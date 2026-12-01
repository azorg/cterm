// File: "selection_reconcile.go"

package fyneterm

import "github.com/azorg/cterm/pkg/vt"

// selSignature - параметры выделения, изменение которых требует заново
// снять снимок содержимого (пользователь тянет мышь/меняется зерно).
type selSignature struct {
	start, end int
	grain      selectionGrain
}

// rowSnap - снимок строки видимой сетки (клетки и комбинирующие
// символы) на момент выделения.
type rowSnap struct {
	cells  []vt.Cell
	extras []string
}

// reconcileSelection приводит выделение в соответствие с содержимым
// экрана (баг 0240):
//
//   - normal screen: выделение хранится в АБСОЛЮТНЫХ индексах строк
//     (история + экран), поэтому при выводе и прокрутке истории оно
//     СЛЕДУЕТ за текстом; сохраняется, пока текст под ним не изменился;
//   - alternate screen (vim/mc): истории нет, программа перерисовывает
//     те же клетки - выделение на «старом месте» показывало бы другой
//     текст. Как в xterm/VTE, оно СНИМАЕТСЯ, если изменилась строка под
//     выделением; изменения других строк его не трогают;
//   - переключение normal/alternate screen также снимает выделение
//     (координаты становятся несопоставимыми).
//
// Вызывается из render() после снимка сетки: сравнение идёт по строкам,
// которые были видны при выделении, поэтому стоимость - O(выделение).
func (t *Terminal) reconcileSelection(cells []vt.Cell, extras []string,
	cols, rows int) {
	if !t.sel.active || cols <= 0 || rows <= 0 {
		t.selSnap = nil
		t.selSnapValid = false
		return
	}
	hist := t.term.ScrollbackLen()
	off := t.scrollOff
	alt := t.term.Modes().AltScreen
	sig := selSignature{start: t.sel.start, end: t.sel.end,
		grain: t.sel.grain}

	// Переключение normal<->alternate screen: абсолютные координаты
	// становятся несопоставимыми - выделение снимается.
	if t.selSnapValid && alt != t.selSnapAlt {
		t.dropStaleSelection()
		return
	}
	// Новое или изменённое выделение: снять снимок и НЕ сравнивать
	// (пользователь ещё ведёт мышь; содержимое под курсором меняется).
	if !t.selSnapValid || sig != t.selSnapSig {
		t.captureSelSnap(cells, extras, cols, rows, hist, off, alt, sig)
		return
	}

	// Снимок содержит только строки, видимые при выделении (<= экрана),
	// поэтому сверка остаётся дешёвой и после ухода строк в историю.
	for absRow, snap := range t.selSnap {
		y := absRow - (hist - off)
		if y >= 0 && y < rows {
			if !sameCells(cells[y*cols:(y+1)*cols], snap.cells) ||
				!sameExtras(extras[y*cols:(y+1)*cols],
					snap.extras) {
				t.dropStaleSelection()
				return
			}
			continue
		}
		// Строка прокручена из вида: читаем её по абсолютному индексу
		// (история или экран), чтобы вытеснение/перезапись текста не
		// остались незамеченными.
		rowCells, rowExtras, ok := t.term.RowCells(absRow)
		if !ok || !sameCells(rowCells, snap.cells) ||
			!sameExtras(rowExtras, snap.extras) {
			t.dropStaleSelection()
			return
		}
	}
}

// dropStaleSelection снимает выделение, текст под которым изменился.
// Вызывается из render() (без дополнительной перерисовки: кадр уже
// строится).
func (t *Terminal) dropStaleSelection() {
	t.sel = selection{}
	t.selSnap = nil
	t.selSnapValid = false
}

// captureSelSnap запоминает строки, попадающие в выделение и видимые
// сейчас (в абсолютных индексах). Строки вне экрана не запоминаются:
// при последующем показе сравнивать их не с чем, но и подсветка там не
// рисуется.
func (t *Terminal) captureSelSnap(cells []vt.Cell, extras []string,
	cols, rows, hist, off int, alt bool, sig selSignature) {
	t.selSnapSig = sig
	t.selSnapAlt = alt
	t.selSnapValid = true
	t.selSnap = make(map[int]rowSnap)

	startRow, endRow := sig.start/cols, sig.end/cols
	if startRow > endRow {
		startRow, endRow = endRow, startRow
	}
	for absRow := startRow; absRow <= endRow; absRow++ {
		y := absRow - (hist - off)
		if y < 0 || y >= rows {
			continue
		}
		rowCells := cells[y*cols : (y+1)*cols]
		rowExtras := extras[y*cols : (y+1)*cols]
		snap := rowSnap{
			cells:  append([]vt.Cell(nil), rowCells...),
			extras: append([]string(nil), rowExtras...),
		}
		t.selSnap[absRow] = snap
	}
}

// sameCells сравнивает клетки двух строк.
func sameCells(a []vt.Cell, b []vt.Cell) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// sameExtras сравнивает комбинирующие символы двух строк. Отсутствие
// среза (история) и пустые строки считаются эквивалентными: символ
// учитывается только когда он где-то есть.
func sameExtras(a []string, b []string) bool {
	n := len(a)
	if len(b) > n {
		n = len(b)
	}
	for i := 0; i < n; i++ {
		var ea, eb string
		if i < len(a) {
			ea = a[i]
		}
		if i < len(b) {
			eb = b[i]
		}
		if ea != eb {
			return false
		}
	}
	return true
}

// EOF: "selection_reconcile.go"
