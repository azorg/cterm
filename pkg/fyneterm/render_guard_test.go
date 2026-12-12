// File: "render_guard_test.go"

package fyneterm

import (
	"image"
	"testing"

	"github.com/azorg/cterm/pkg/vt"
)

// Test_Render_IndexGuard - регресс бага 0030: при нарушении инварианта
// кадра (длина снимка сетки меньше геометрии) отрисовка НЕ падает с
// "index out of range", а сообщает о нарушении и пропускает строку.
//
// Инвариант: len(frameCells) == g.cols*g.rows (оба значения приходят из
// одного снимка сетки). Паника наблюдалась в ctty 2026.12.10
// ("index out of range [140] with length 140"); воспроизвести не удалось,
// поэтому страж проверяется искусственным нарушением инварианта.
// spec: U3
// origin: bugs/0030
func Test_Render_IndexGuard(t *testing.T) {
	term, _ := newTestTerminal(t, 14, 10, Config{})
	// Геометрия на 12 строк (полоса строки существует), а снимок - на 10:
	// именно такое расхождение и давало панику.
	g := term.frameGeom(14*int(term.cellW), 12*int(term.cellH), 14, 12)

	// Снимок короче геометрии: 140 клеток на сетку 14x12 (168).
	term.frameCells = make([]vt.Cell, 14*10)
	term.frameExtras = make([]string, 14*10)

	img := image.NewRGBA(image.Rect(0, 0, g.w, g.h))
	// Строки 10 и 11 вне снимка: раньше здесь был бы index out of range.
	term.paintRow(img, g, 10, &term.cfg.Theme, false, -1, -1, cursorPaint{})
	term.paintRow(img, g, 11, &term.cfg.Theme, false, -1, -1, cursorPaint{})
	// Строка внутри снимка рисуется как обычно.
	term.paintRow(img, g, 0, &term.cfg.Theme, false, -1, -1, cursorPaint{})

	// Диагностика напечатана ровно один раз (флаг взведён).
	if !term.frameMismatch.Load() {
		t.Fatal("нарушение инварианта не зафиксировано")
	}
}

// Test_RowsDiffer_ShortSnapshot - rowsDiffer при коротком снимке считает
// строку изменившейся (перерисовка), а не падает.
// spec: U3
// origin: bugs/0030
func Test_RowsDiffer_ShortSnapshot(t *testing.T) {
	cur := make([]vt.Cell, 14*10)
	prev := make([]vt.Cell, 14*10)
	curEx := make([]string, 14*10)
	prevEx := make([]string, 14*10)
	// Строка внутри снимка: сравнение работает.
	if rowsDiffer(cur, prev, curEx, prevEx, 14, 0) {
		t.Fatal("пустые строки не должны различаться")
	}
	// Строка вне снимка (12 строк при 10 в снимке): должно быть true.
	if !rowsDiffer(cur, prev, curEx, prevEx, 14, 11) {
		t.Fatal("строка вне снимка должна считаться изменившейся")
	}
}

// EOF: "render_guard_test.go"
