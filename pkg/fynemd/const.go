// File: "const.go"

package fynemd

// Параметры сетки Markdown (SPEC.md §4).
const (
	// TableMinCol — минимальная ширина столбца в клетках.
	TableMinCol = 3
	// TablePad — поле с каждой стороны ячейки в обычной таблице.
	TablePad = 1
	// ListIndent — отступ на уровень вложенности списка.
	ListIndent = 2
	// RuleMinWidth — минимальная длина линейки.
	RuleMinWidth = 8

	minColumns  = 16
	minListText = 8
	codeIndent  = "  "
	codeTab     = "    "
	quotePrefix = "│ "
	checkedTask = 2
	sides       = 2
)

// EOF: "const.go"
