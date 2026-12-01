// File: "model.go"

package fynemd

// BlockKind - вид блока документа (см. SPEC.txt, раздел 3).
type BlockKind int

// Виды блоков.
const (
	// Paragraph - обычный абзац (Runs).
	Paragraph BlockKind = iota
	// Heading - заголовок ATX (#..######), уровень в Level.
	Heading
	// List - маркированный или нумерованный список (Items).
	List
	// Code - блок кода: fenced (```/~~~) или с отступом 4 пробела.
	Code
	// Quote - цитата (>) уровня 1; вложенные цитаты уплощаются.
	Quote
	// Table - GFM-таблица (Table).
	Table
	// Rule - горизонтальная линейка (---, ***, ___).
	Rule
)

// String возвращает имя вида блока (для тестов и диагностики).
func (k BlockKind) String() string {
	switch k {
	case Paragraph:
		return "paragraph"
	case Heading:
		return "heading"
	case List:
		return "list"
	case Code:
		return "code"
	case Quote:
		return "quote"
	case Table:
		return "table"
	case Rule:
		return "rule"
	}
	return "unknown"
}

// Document - разобранный markdown: последовательность блоков верхнего
// уровня. Документ неизменяем после Parse; рендер (Render) его не меняет,
// поэтому один Document можно раскладывать под разные ширины.
type Document struct {
	// Blocks - блоки в порядке следования.
	Blocks []Block
}

// Block - блок документа. Заполнены только поля, соответствующие Kind.
type Block struct {
	// Kind - вид блока.
	Kind BlockKind
	// Level - уровень заголовка (1..6) для Heading; 0 для прочих.
	Level int
	// Runs - инлайн-содержимое абзаца/заголовка/цитаты (одна «строка»).
	Runs []Run
	// Items - пункты списка (List).
	Items []Item
	// Text - текст блока кода как есть (переводы строк сохранены).
	Text string
	// Language - язык из ```lang (для подсветки в будущем; рендер его
	// игнорирует).
	Language string
	// Table - данные таблицы (TableData).
	Table *TableData
}

// Run - фрагмент инлайн-текста с начертанием.
type Run struct {
	// Text - текст фрагмента (уже без markdown-разметки).
	Text string
	// Bold - **жирный** или __жирный__.
	Bold bool
	// Italic - *курсив* или _курсив_.
	Italic bool
	// Code - `моноширинный`.
	Code bool
	// Strike - ~~зачёркнутый~~ (GFM).
	Strike bool
	// Link - адрес ссылки [текст](url); пусто - не ссылка.
	Link string
}

// Item - пункт списка.
type Item struct {
	// Depth - уровень вложенности: 0 - верхний список, 1.. - вложенные.
	Depth int
	// Ordered - список нумерованный (маркер "1."), иначе "•".
	Ordered bool
	// Number - номер пункта для нумерованного списка (с учётом Start).
	Number int
	// Task - пункт task-list (GFM): 0 - нет, 1 - "[ ]", 2 - "[x]".
	Task int
	// Runs - текст пункта (первый абзац; сложное содержимое пункта
	// упрощается, см. SPEC.txt §5).
	Runs []Run
}

// TableData - GFM-таблица (данные блока Table).
type TableData struct {
	// Header - ячейки шапки; nil - таблица без шапки (не GFM).
	Header []Cell
	// Rows - строки данных (каждая - ровно len(Aligns) ячеек).
	Rows [][]Cell
	// Aligns - выравнивание столбцов.
	Aligns []Align
}

// Cell - ячейка таблицы.
type Cell struct {
	// Runs - инлайн-содержимое ячейки.
	Runs []Run
}

// Align - выравнивание столбца таблицы (по :---/---:/:---:).
type Align int

// Выравнивания столбцов.
const (
	// AlignLeft - по левому краю (по умолчанию).
	AlignLeft Align = iota
	// AlignRight - по правому краю (---:).
	AlignRight
	// AlignCenter - по центру (:---:).
	AlignCenter
)

// String возвращает имя выравнивания.
func (a Align) String() string {
	switch a {
	case AlignRight:
		return "right"
	case AlignCenter:
		return "center"
	}
	return "left"
}

// LineKind - вид готовой строки после Render; по нему приложение выбирает
// кегль и начертание (пакет fynemd не зависит от Fyne и не знает пикселей).
type LineKind int

// Виды строк.
const (
	// LineText - обычный текст (абзац, пункт списка, цитата).
	LineText LineKind = iota
	// LineHeading - заголовок; уровень в Line.Level.
	LineHeading
	// LineCode - строка кода (моноширинная).
	LineCode
	// LineTableHeader - строка шапки таблицы (обычно полужирная).
	LineTableHeader
	// LineTableRow - строка данных таблицы.
	LineTableRow
	// LineTableRule - разделитель шапки и данных (───┼───).
	LineTableRule
	// LineRule - горизонтальная линейка.
	LineRule
)

// String возвращает имя вида строки.
func (k LineKind) String() string {
	switch k {
	case LineHeading:
		return "heading"
	case LineCode:
		return "code"
	case LineTableHeader:
		return "table-header"
	case LineTableRow:
		return "table-row"
	case LineTableRule:
		return "table-rule"
	case LineRule:
		return "rule"
	}
	return "text"
}

// Line - готовая строка раскладки: текст без markdown-разметки и вид
// строки. Длина Line.Text в знаках не превышает ширину, переданную в
// Render (кроме случая, описанного в SPEC.txt §4.6: таблица, которая не
// влезает даже с минимальными колонками).
type Line struct {
	// Text - текст строки (знаки, не байты).
	Text string
	// Kind - вид строки.
	Kind LineKind
	// Level - уровень заголовка (1..6) для LineHeading; 0 для прочих.
	Level int
}

// EOF: "model.go"
