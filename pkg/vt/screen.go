// File: "screen.go"

package vt

import (
	"fmt"
	"math"
	"unicode/utf8"
)

// line - строка экрана: срез клеток, обрезанный до последней непустой,
// цвет фона пустой части и признаки переноса/комбинирующих символов.
type line struct {
	// cells - клетки строки; длина обрезана до последней непустой клетки.
	cells []Cell

	// bg - цвет фона «хвоста» строки (после len(cells)).
	bg PackedColor

	// wrapped - строка продолжается на следующей (автоперенос).
	wrapped bool

	// extra - комбинирующие символы по номеру колонки; создаётся редко.
	extra map[int]string

	// links - гиперссылки OSC 8 по номеру колонки (TERM-03): хранятся
	// отдельно от Cell, чтобы не увеличивать клетку в горячем пути
	// отрисовки. Создаётся только при реальном использовании ссылок.
	links map[int]string
}

// reset очищает строку, сохраняя ёмкость среза клеток.
// setLink записывает/снимает ссылку колонки x (пустая строка - снять).
func (l *line) setLink(x int, url string) {
	if l == nil || x < 0 {
		return
	}
	if url == "" {
		if l.links != nil {
			delete(l.links, x)
		}
		return
	}
	if l.links == nil {
		l.links = make(map[int]string, 4)
	}
	l.links[x] = url
}

// linkAt возвращает ссылку колонки x.
func (l *line) linkAt(x int) (string, bool) {
	if l == nil || l.links == nil {
		return "", false
	}
	url, ok := l.links[x]
	return url, ok
}

func (l *line) reset(bg PackedColor) {
	l.cells = l.cells[:0]
	l.bg = bg
	l.wrapped = false
	l.extra = nil
	l.links = nil
}

// shiftExtraLinks сдвигает карты extra/links при вставке/удалении клеток.
func (l *line) shiftExtraLinks(at, delta, cols int, insert bool) {
	shift := func(m map[int]string) {
		if m == nil {
			return
		}
		out := make(map[int]string, len(m))
		for x, v := range m {
			nx := x
			if insert {
				if x >= at {
					nx = x + delta
				}
			} else if x >= at+(-delta) {
				nx = x + delta
			}
			if nx >= 0 && nx < cols {
				out[nx] = v
			}
		}
		if len(out) == 0 {
			clear(m)
			return
		}
		for k := range m {
			delete(m, k)
		}
		for k, v := range out {
			m[k] = v
		}
	}
	shift(l.extra)
	shift(l.links)
}

// width возвращает число занятых колонок строки (для копирования).
func (l *line) width(cols int) int {
	if len(l.cells) > cols {
		return cols
	}
	return len(l.cells)
}

// lineBlank сообщает, что в строке нет видимых символов (только фон).
func lineBlank(cells []Cell) bool {
	for _, c := range cells {
		if c.R != 0 {
			return false
		}
	}
	return true
}

// padCells дополняет строку клетками фона до ширины cols. Обрезать нельзя:
// хвост длинной строки возвращается при расширении (см. resize).
func padCells(cells []Cell, cols int, bg PackedColor) []Cell {
	if len(cells) >= cols {
		return cells
	}
	out := make([]Cell, cols)
	copy(out, cells)
	for i := len(cells); i < cols; i++ {
		out[i] = Cell{BG: uint32(bg)}
	}
	return out
}

// history - кольцевой буфер истории строк.
//
// Хранит срезы клеток многоразового использования: при прокрутке клетки
// копируются в уже существующий буфер, поэтому в установившемся режиме
// аллокаций нет (важно при флуде вывода).
type history struct {
	buf   [][]Cell
	head  int
	count int
	max   int
}

// newHistory создаёт историю на maxLines строк (0 - история отключена).
func newHistory(maxLines int) *history {
	if maxLines <= 0 {
		return &history{}
	}
	return &history{max: maxLines}
}

// push добавляет строку в историю.
func (h *history) push(cells []Cell) {
	if h == nil || h.max <= 0 {
		return
	}
	if len(h.buf) < h.max {
		h.buf = append(h.buf, nil)
	}
	idx := h.head
	h.head = (h.head + 1) % h.max
	h.buf[idx] = append(h.buf[idx][:0], cells...)
	if h.count < h.max {
		h.count++
	}
}

// pop снимает ПОСЛЕДНЮЮ строку истории и возвращает копию клеток (nil -
// история пуста). Нужен при УВЕЛИЧЕНИИ высоты экрана: строки, вытолкнутые
// при временном сужении (перестройка раскладки, Ctrl+Shift+L), возвращаются
// на экран, и содержимое не «пропадает» (баг 2026.11.20).
func (h *history) pop() []Cell {
	if h == nil || h.count == 0 || h.max <= 0 {
		return nil
	}
	idx := (h.head - 1 + h.max) % h.max
	cells := append([]Cell(nil), h.buf[idx]...)
	h.buf[idx] = h.buf[idx][:0]
	h.head = idx
	h.count--
	return cells
}

// Len возвращает число строк в истории.
func (h *history) Len() int {
	if h == nil {
		return 0
	}
	return h.count
}

// MaxLines возвращает предельную глубину истории (0 - отключена).
func (h *history) MaxLines() int {
	if h == nil {
		return 0
	}
	return h.max
}

// SetMaxLines меняет предельную глубину истории.
func (h *history) SetMaxLines(n int) {
	if h == nil {
		return
	}
	if n < 0 {
		n = 0
	}
	if n == h.max {
		return
	}
	// Сохраняем строки в порядке от старейшей к новейшей и перестраиваем
	// кольцо под новую глубину (аудит AUD-CT-05): при простом обрезании
	// buf/head/count порядок строк нарушался.
	lines := make([][]Cell, 0, h.count)
	for i := 0; i < h.count; i++ {
		line := h.Line(i)
		lines = append(lines, append([]Cell(nil), line...))
	}
	if len(lines) > n {
		lines = lines[len(lines)-n:] // оставляем самые новые
	}
	h.max = n
	h.buf = nil
	h.head = 0
	h.count = 0
	if n == 0 {
		return
	}
	h.buf = make([][]Cell, len(lines))
	copy(h.buf, lines)
	h.count = len(lines)
	h.head = len(lines) % n
}

// Line возвращает строку истории по индексу: 0 - самая старая.
func (h *history) Line(i int) []Cell {
	if h == nil || i < 0 || i >= h.count {
		return nil
	}
	start := h.head - h.count
	if start < 0 {
		start += len(h.buf)
	}
	return h.buf[(start+i)%len(h.buf)]
}

// Clear очищает историю, сохраняя выделенные буферы под повторное
// использование (они нужны как ёмкости).
func (h *history) Clear() {
	if h == nil {
		return
	}
	for i := range h.buf {
		h.buf[i] = h.buf[i][:0]
	}
	h.head = 0
	h.count = 0
}

// screen - один экран (основной или alternate) с кольцом строк.
type screen struct {
	cols, rows int
	lines      []line // кольцо длиной rows
	top        int    // индекс первой видимой строки

	// link - текущая гиперссылка OSC 8 (пусто - нет): записывается в
	// клетки при выводе (TERM-03).
	link string

	cx, cy   int  // курсор
	wrapNext bool // текущая позиция ждёт переноса
	sx, sy   int  // сохранённый курсор

	scrollTop, scrollBottom int // область прокрутки (включительно)

	tabs      []bool
	autoWrap  bool
	origin    bool
	insert    bool
	hist      *history
	noHist    bool               // не пополнять историю (вставка/удаление строк)
	scratch   []line             // буфер для сдвига части области прокрутки
	useAltBuf bool               // true для alternate-экрана (история не ведётся)
	images    []graphicPlacement // размещения изображений на экране (SPEC IMG)
}

// newScreen создаёт экран заданного размера. hist может быть nil
// (alternate screen: история не ведётся).
func newScreen(cols, rows int, hist *history) *screen {
	if cols < 1 {
		cols = 1
	}
	if rows < 1 {
		rows = 1
	}
	s := &screen{
		cols:         cols,
		rows:         rows,
		hist:         hist,
		lines:        make([]line, rows),
		tabs:         make([]bool, cols),
		autoWrap:     true,
		scrollBottom: rows - 1,
	}
	for i := range s.tabs {
		s.tabs[i] = i%8 == 0
	}
	return s
}

// lineAt возвращает строку по координате экрана (0 - верхняя видимая).
func (s *screen) lineAt(y int) *line {
	if y < 0 || y >= s.rows || len(s.lines) == 0 {
		return nil
	}
	return &s.lines[(s.top+y)%len(s.lines)]
}

// cellAt возвращает клетку; вне строки - пустая клетка с фоном строки.
func (s *screen) cellAt(x, y int) Cell {
	if x < 0 || x >= s.cols || y < 0 || y >= s.rows {
		return Cell{}
	}
	l := s.lineAt(y)
	if l == nil {
		return Cell{}
	}
	if x < len(l.cells) {
		return l.cells[x]
	}
	return Cell{BG: l.bg}
}

// ensure растит строку так, чтобы колонка x существовала.
func (s *screen) ensure(l *line, x int) {
	if x < len(l.cells) {
		return
	}
	bg := l.bg
	for len(l.cells) <= x {
		l.cells = append(l.cells, Cell{BG: bg})
	}
}

// clearWideLine - то же, но по уже найденной строке: hot-path записи
// клетки не должен дважды разрешать строку через lineAt.
func (s *screen) clearWideLine(l *line, x int) {
	if l == nil {
		return
	}
	delExtra := func(c int) {
		if l.extra != nil {
			delete(l.extra, c)
		}
	}
	if x >= 0 && x < len(l.cells) && l.cells[x].Width() == 2 {
		if x+1 < len(l.cells) {
			l.cells[x+1] = Cell{BG: l.bg}
			delExtra(x + 1)
		}
		delExtra(x)
	}
	if x > 0 && x-1 < len(l.cells) && l.cells[x-1].Width() == 2 {
		l.cells[x-1] = Cell{BG: l.bg}
		delExtra(x - 1)
	}
}

// setCell записывает клетку в позицию (x, y), разбираясь с широкими
// символами и расширяя строку при необходимости.
func (s *screen) setCell(x, y int, c Cell) {
	l := s.lineAt(y)
	if l == nil || x < 0 || x >= s.cols {
		return
	}
	s.clearWideLine(l, x)
	s.ensure(l, x)
	if l.extra != nil {
		delete(l.extra, x)
	}
	l.cells[x] = c
	// Перезапись клетки без ссылки снимает старую: иначе Ctrl+клик
	// открывал бы URL там, где его уже нет.
	if c.R == 0 || s.link == "" {
		l.setLink(x, "")
	} else {
		l.setLink(x, s.link)
	}
}

// putASCIIRun пишет серию печатных ASCII-символов в текущую строку
// пачкой (PERF-02: поток вывода). Семантика та же, что у посимвольного
// putRune с шириной 1, но без вызова функций на каждый байт и с ОДНИМ
// разрешением строки.
//
// Быстрый путь сознательно НЕ берётся на границах: если включён режим
// вставки или уже отложен перенос, либо курсор ушёл в последнюю
// колонку (там включается wrapNext), возвращается 0 и остаток пишет
// медленный путь. Возвращает число записанных байт.
func (s *screen) putASCIIRun(b []byte, cell Cell) int {
	if s.insert || (s.wrapNext && s.autoWrap) || s.cx >= s.cols-1 {
		return 0
	}
	l := s.lineAt(s.cy)
	if l == nil {
		return 0
	}
	room := s.cols - 1 - s.cx
	if room <= 0 {
		return 0
	}
	if room > len(b) {
		room = len(b)
	}
	s.ensure(l, s.cx+room-1)
	for k := 0; k < room; k++ {
		x := s.cx + k
		if l.cells[x].Width() == 2 ||
			(x > 0 && l.cells[x-1].Width() == 2) {
			s.clearWideLine(l, x)
		}
		cell.R = rune(b[k])
		if l.extra != nil {
			delete(l.extra, x)
		}
		l.cells[x] = cell
		// Гиперссылка OSC 8 распространяется и на быстрый путь вывода
		// ASCII (иначе Ctrl+клик не работал бы для обычного текста).
		if s.link == "" {
			l.setLink(x, "")
		} else {
			l.setLink(x, s.link)
		}
	}
	s.cx += room
	return room
}

// eraseLine заполняет строку фоном bg (с сохранением длины).
func (s *screen) eraseLine(y int, bg PackedColor) {
	l := s.lineAt(y)
	if l == nil {
		return
	}
	l.reset(bg)
}

// scrollUp прокручивает область вверх на n строк. Если область
// занимает весь экран и задана история, ушедшие строки попадают в неё.
func (s *screen) scrollUp(n int, bg PackedColor) {
	if n <= 0 {
		return
	}
	h := s.scrollBottom - s.scrollTop + 1
	if n > h {
		n = h
	}
	if s.isFullRegion() {
		// Полный экран: достаточно сдвинуть начало кольца (O(1)).
		for i := 0; i < n; i++ {
			l := s.lineAt(0)
			if l == nil {
				return
			}
			if s.hist != nil && !s.noHist {
				s.hist.push(l.cells)
			}
			l.reset(bg)
			s.top = (s.top + 1) % len(s.lines)
			if bottom := s.lineAt(s.rows - 1); bottom != nil {
				bottom.reset(bg)
			}
		}
		s.shiftImagesUp(n)
		return
	}
	// Часть экрана: снимаем копию значений строк области, чтобы не
	// «портить» их при сдвиге (строки ссылаются на срезы клеток).
	region := s.snapshot(h)
	for i := 0; i < h-n; i++ {
		*s.lineAt(s.scrollTop + i) = region[i+n]
	}
	for i := h - n; i < h; i++ {
		*s.lineAt(s.scrollTop + i) = line{bg: bg}
	}
	s.shiftImagesUpRegion(n)
}

// scrollDown прокручивает область вниз на n строк (история не ведётся).
func (s *screen) scrollDown(n int, bg PackedColor) {
	if n <= 0 {
		return
	}
	h := s.scrollBottom - s.scrollTop + 1
	if n > h {
		n = h
	}
	if s.isFullRegion() {
		for i := 0; i < n; i++ {
			s.top = (s.top - 1 + len(s.lines)) % len(s.lines)
			if l := s.lineAt(0); l != nil {
				l.reset(bg)
			}
		}
		s.shiftImagesDown(n)
		return
	}
	region := s.snapshot(h)
	for i := 0; i < n; i++ {
		*s.lineAt(s.scrollTop + i) = line{bg: bg}
	}
	for i := n; i < h; i++ {
		*s.lineAt(s.scrollTop + i) = region[i-n]
	}
	s.shiftImagesDownRegion(n)
}

// snapshot возвращает копию значений строк области прокрутки.
func (s *screen) snapshot(h int) []line {
	if cap(s.scratch) < h {
		s.scratch = make([]line, h)
	}
	region := s.scratch[:h]
	for i := 0; i < h; i++ {
		if l := s.lineAt(s.scrollTop + i); l != nil {
			region[i] = *l
		} else {
			region[i] = line{}
		}
	}
	return region
}

// isFullRegion сообщает, что область прокрутки занимает весь экран.
func (s *screen) isFullRegion() bool {
	return s.scrollTop == 0 && s.scrollBottom == s.rows-1
}

// shiftImagesUp сдвигает размещения изображений вверх на n строк при
// прокрутке всего экрана (SPEC IMG). Полностью ушедшие удаляются.
func (s *screen) shiftImagesUp(n int) {
	if n <= 0 || len(s.images) == 0 {
		return
	}
	keep := s.images[:0]
	for _, pl := range s.images {
		pl.row -= n
		if pl.row+int(math.Ceil(pl.rows)) <= 0 {
			continue
		}
		keep = append(keep, pl)
	}
	s.images = keep
}

// shiftImagesUpRegion сдвигает размещения в области прокрутки (IL/DL).
func (s *screen) shiftImagesUpRegion(n int) {
	if n <= 0 || len(s.images) == 0 {
		return
	}
	keep := s.images[:0]
	for _, pl := range s.images {
		if pl.row >= s.scrollTop && pl.row <= s.scrollBottom {
			pl.row -= n
			if pl.row+int(math.Ceil(pl.rows)) <= s.scrollTop {
				continue
			}
		}
		keep = append(keep, pl)
	}
	s.images = keep
}

// shiftImagesDown сдвигает размещения вниз на n строк (прокрутка вниз).
func (s *screen) shiftImagesDown(n int) {
	if n <= 0 || len(s.images) == 0 {
		return
	}
	keep := s.images[:0]
	for _, pl := range s.images {
		pl.row += n
		if pl.row >= s.rows {
			continue
		}
		keep = append(keep, pl)
	}
	s.images = keep
}

// shiftImagesDownRegion сдвигает размещения внутри области прокрутки.
func (s *screen) shiftImagesDownRegion(n int) {
	if n <= 0 || len(s.images) == 0 {
		return
	}
	keep := s.images[:0]
	for _, pl := range s.images {
		if pl.row >= s.scrollTop && pl.row <= s.scrollBottom {
			pl.row += n
			if pl.row > s.scrollBottom {
				continue
			}
		}
		keep = append(keep, pl)
	}
	s.images = keep
}

// newline переводит курсор на строку вниз с прокруткой при необходимости.
func (s *screen) newline(bg PackedColor) {
	if s.cy == s.scrollBottom {
		s.scrollUp(1, bg)
		return
	}
	if s.cy < s.rows-1 {
		s.cy++
	}
}

// reverseIndex переводит курсор вверх с прокруткой области вниз.
func (s *screen) reverseIndex(bg PackedColor) {
	if s.cy == s.scrollTop {
		s.scrollDown(1, bg)
		return
	}
	if s.cy > 0 {
		s.cy--
	}
}

// putRune записывает руну в текущую позицию с учётом ширины символа
// и автопереноса.
func (s *screen) putRune(r rune, c Cell, w int) {
	if w <= 0 {
		// Комбинирующий символ: дописываем к предыдущей клетке.
		x := s.cx - 1
		if x < 0 {
			return
		}
		l := s.lineAt(s.cy)
		if l == nil {
			return
		}
		if l.extra == nil {
			l.extra = make(map[int]string, 1)
		}
		if invisibleExtra(r) {
			return
		}
		if len(l.extra[x])+utf8.RuneLen(r) <= maxExtraBytes {
			l.extra[x] += string(r)
		}
		return
	}
	if s.wrapNext && s.autoWrap {
		s.wrapNext = false
		s.cx = 0
		s.newline(c.BG)
	}
	if s.cx+w > s.cols {
		// Широкий символ не помещается в последнюю колонку: переносим.
		if s.autoWrap {
			s.cx = 0
			s.newline(c.BG)
		} else {
			s.cx = s.cols - w
			if s.cx < 0 {
				s.cx = 0
			}
		}
	}
	if s.insert {
		s.insertChars(w, c.BG)
	}
	c.R = r
	c.setWidth(w)
	s.setCell(s.cx, s.cy, c)
	if w == 2 && s.cx+1 < s.cols {
		// Вторая половина широкого символа: помечаем пустой клеткой,
		// чтобы перезапись половины корректно её очищала.
		l := s.lineAt(s.cy)
		if l != nil {
			s.ensure(l, s.cx+1)
			l.cells[s.cx+1] = Cell{BG: c.BG}
		}
	}
	if s.cx+w >= s.cols {
		if s.autoWrap {
			s.wrapNext = true
			s.cx = s.cols - 1
		}
	} else {
		s.cx += w
	}
}

// insertChars вставляет n пустых клеток в позицию курсора (ICH).
func (s *screen) insertChars(n int, bg PackedColor) {
	l := s.lineAt(s.cy)
	if l == nil || n <= 0 {
		return
	}
	if s.cx >= s.cols {
		return
	}
	right := s.cols - s.cx
	if n > right {
		n = right
	}
	s.ensure(l, s.cols-1)
	if len(l.cells) < s.cols {
		for len(l.cells) < s.cols {
			l.cells = append(l.cells, Cell{BG: l.bg})
		}
	}
	copy(l.cells[s.cx+n:s.cols], l.cells[s.cx:s.cols-n])
	for i := 0; i < n; i++ {
		l.cells[s.cx+i] = Cell{BG: bg}
	}
	l.shiftExtraLinks(s.cx, n, s.cols, true)
}

// deleteChars удаляет n клеток в позиции курсора (DCH).
func (s *screen) deleteChars(n int, bg PackedColor) {
	l := s.lineAt(s.cy)
	if l == nil || n <= 0 || s.cx >= s.cols {
		return
	}
	if s.cx >= len(l.cells) {
		return
	}
	if n > s.cols-s.cx {
		n = s.cols - s.cx
	}
	s.ensure(l, s.cols-1)
	copy(l.cells[s.cx:], l.cells[s.cx+n:])
	for i := s.cols - n; i < s.cols; i++ {
		l.cells[i] = Cell{BG: bg}
	}
	l.shiftExtraLinks(s.cx, -n, s.cols, false)
}

// eraseChars стирает n клеток с текущей позиции (ECH).
func (s *screen) eraseChars(n int, bg PackedColor) {
	l := s.lineAt(s.cy)
	if l == nil || n <= 0 {
		return
	}
	for i := 0; i < n && s.cx+i < s.cols; i++ {
		s.setCell(s.cx+i, s.cy, Cell{BG: bg})
	}
	_ = l
}

// insertLines вставляет n строк в области прокрутки (IL).
func (s *screen) insertLines(n int, bg PackedColor) {
	if s.cy < s.scrollTop || s.cy > s.scrollBottom {
		return
	}
	if n > s.scrollBottom-s.cy+1 {
		n = s.scrollBottom - s.cy + 1
	}
	s.scrollDownRegion(n, bg)
}

// deleteLines удаляет n строк в области прокрутки (DL).
func (s *screen) deleteLines(n int, bg PackedColor) {
	if s.cy < s.scrollTop || s.cy > s.scrollBottom {
		return
	}
	if n > s.scrollBottom-s.cy+1 {
		n = s.scrollBottom - s.cy + 1
	}
	s.scrollUpRegion(n, bg)
}

// scrollDownRegion прокручивает вниз только часть области от курсора.
func (s *screen) scrollDownRegion(n int, bg PackedColor) {
	saved := s.scrollTop
	s.noHist = true
	s.scrollTop = s.cy
	s.scrollDown(n, bg)
	s.scrollTop = saved
	s.noHist = false
}

// scrollUpRegion прокручивает вверх только часть области от курсора.
func (s *screen) scrollUpRegion(n int, bg PackedColor) {
	saved := s.scrollTop
	s.noHist = true
	s.scrollTop = s.cy
	s.scrollUp(n, bg)
	s.scrollTop = saved
	s.noHist = false
}

// eraseInDisplay выполняет ED (J).
func (s *screen) eraseInDisplay(mode int, bg PackedColor) {
	switch mode {
	case 0: // от курсора до конца
		s.eraseInLine(0, bg)
		for y := s.cy + 1; y < s.rows; y++ {
			s.eraseLine(y, bg)
		}
	case 1: // от начала до курсора
		for y := 0; y < s.cy; y++ {
			s.eraseLine(y, bg)
		}
		s.eraseInLine(1, bg)
	case 2, 3: // весь экран (3 - ещё и история)
		for y := 0; y < s.rows; y++ {
			s.eraseLine(y, bg)
		}
		s.clearImages()
		if mode == 3 && s.hist != nil {
			s.hist.Clear()
		}
	}
}

// eraseInLine выполняет EL (K).
func (s *screen) eraseInLine(mode int, bg PackedColor) {
	l := s.lineAt(s.cy)
	if l == nil {
		return
	}
	switch mode {
	case 0: // от курсора до конца
		if s.cx < len(l.cells) {
			l.cells = l.cells[:s.cx]
		}
		// Стирание убирает и ссылки: иначе Ctrl+клик открывал бы URL
		// на пустом месте.
		for x := range l.links {
			if x >= s.cx {
				delete(l.links, x)
			}
		}
		for x := range l.extra {
			if x >= s.cx {
				delete(l.extra, x)
			}
		}
		l.bg = bg
	case 1: // от начала до курсора
		for x := 0; x <= s.cx && x < s.cols; x++ {
			s.setCell(x, s.cy, Cell{BG: bg})
		}
	case 2: // вся строка
		l.reset(bg)
	}
}

// resize меняет размер экрана, стараясь сохранить видимое содержимое.
// Строки истории ширину не меняют (reflow не выполняется - см. doc.go).
func (s *screen) resize(cols, rows int, bg PackedColor) {
	if cols < 1 {
		cols = 1
	}
	if rows < 1 {
		rows = 1
	}
	if cols == s.cols && rows == s.rows {
		return
	}
	// Собираем видимые строки в порядке сверху вниз.
	old := make([]line, 0, s.rows)
	for y := 0; y < s.rows; y++ {
		if l := s.lineAt(y); l != nil {
			old = append(old, *l)
		}
	}
	// При уменьшении высоты сначала убираем ПУСТЫЕ строки снизу (ниже
	// курсора): они не несут содержимого, и отправлять их в историю нельзя
	// - иначе приглашение программы (python/оболочки), стоящее в начале
	// экрана, «уезжало» в прокрутку, и его приходилось искать (баг
	// 2026.11.20). Остаток сужения - верхние строки в историю (как в xterm).
	if rows < len(old) && s.hist == nil {
		// Alternate screen (vim/mc, DECSET 1049): истории нет, содержимое
		// привязано к ВЕРХНЕМУ левому углу - при сужении отбрасываем
		// нижние строки, а не верхние. Иначе экран «съезжал» вверх, и
		// после Ctrl+O в mc оставался «грязный» экран (баг 2026.11.21:
		// resize + Ctrl+O).
		old = old[:rows]
	} else if rows < len(old) {
		drop := len(old) - rows
		trim := 0
		for trim < drop && trim < len(old)-1-s.cy {
			l := old[len(old)-1-trim]
			if !lineBlank(l.cells) {
				break
			}
			trim++
		}
		if trim > 0 {
			old = old[:len(old)-trim]
			drop -= trim
		}
		if drop > 0 {
			if s.hist != nil {
				for i := 0; i < drop; i++ {
					s.hist.push(old[i].cells)
				}
			}
			old = old[drop:]
		}
	}
	// Увеличение высоты: содержимое остаётся на местах, пустые строки
	// добавляются СНИЗУ; строки из истории НЕ подтягиваются (SPEC W11a).
	// Подтягивание истории сдвигало содержимое вниз и ломало полноэкранные
	// программы (mc: resize + Ctrl+O оставлял «грязный» экран, 2026.11.21).
	newLines := make([]line, rows)
	const off = 0
	for i := 0; i < len(old) && off+i < rows; i++ {
		l := old[i]
		// Строку НЕ обрезаем по новой ширине: при временном сужении
		// (переход плитки<->вкладки делит окно, панель меньше) хвост
		// длинной строки терялся НАВСЕГДА, и содержимое/история «менялись
		// сами собой» (баг 2026.11.20). Отрисовка и Cell(x,y) и так
		// ограничены текущими cols, а при возврате ширины текст снова
		// виден целиком (reflow не делаем - SPEC 1.3).
		if len(l.cells) < cols {
			// Дополняем до ширины экрана ФОНОМ САМОЙ СТРОКИ, а не текущим
			// пером (bg). Иначе resize во время работы mc (перо = цвет
			// панели) красил хвост ОСНОВНОГО экрана цветом панели: после
			// Ctrl+O на месте панелей оставались цветные полосы (баг 0075).
			pad := make([]Cell, cols-len(l.cells))
			for j := range pad {
				pad[j] = Cell{BG: l.bg}
			}
			l.cells = append(l.cells, pad...)
		}
		newLines[off+i] = l
	}
	for i := 0; i < off; i++ {
		newLines[i] = line{bg: bg}
	}
	s.lines = newLines
	s.top = 0
	s.cols, s.rows = cols, rows
	s.scrollTop, s.scrollBottom = 0, rows-1
	s.tabs = make([]bool, cols)
	for i := range s.tabs {
		s.tabs[i] = i%8 == 0
	}
	if s.cx >= cols {
		s.cx = cols - 1
	}
	if s.cy >= rows {
		s.cy = rows - 1
	}
	s.wrapNext = false
	if s.sx >= cols {
		s.sx = cols - 1
	}
	if s.sy >= rows {
		s.sy = rows - 1
	}
	keep := s.images[:0]
	for _, pl := range s.images {
		if pl.row >= 0 && pl.row < rows && pl.col >= 0 && pl.col < cols {
			keep = append(keep, pl)
		}
	}
	s.images = keep
}

// reset сбрасывает экран в исходное состояние (RIS).
func (s *screen) reset(bg PackedColor) {
	for i := range s.lines {
		s.lines[i].reset(bg)
	}
	s.top = 0
	s.cx, s.cy = 0, 0
	s.sx, s.sy = 0, 0
	s.wrapNext = false
	s.scrollTop, s.scrollBottom = 0, s.rows-1
	s.autoWrap = true
	s.origin = false
	s.insert = false
	s.clearImages()
	for i := range s.tabs {
		s.tabs[i] = i%8 == 0
	}
}

// String возвращает текстовое представление экрана (для тестов и
// отладки): строки без атрибутов, с обрезкой хвостовых пробелов.
func (s *screen) String() string {
	out := make([]rune, 0, (s.cols+1)*s.rows)
	for y := 0; y < s.rows; y++ {
		l := s.lineAt(y)
		if l != nil {
			for x := 0; x < len(l.cells); x++ {
				r := l.cells[x].R
				if r == 0 {
					r = ' '
				}
				out = append(out, r)
			}
		}
		if y != s.rows-1 {
			out = append(out, '\n')
		}
	}
	return fmt.Sprintf("%s", trimRightSpaces(out))
}

// trimRightSpaces убирает хвостовые пробелы в конце каждой строки, а
// также пустые строки в конце.
func trimRightSpaces(in []rune) string {
	lines := make([]rune, 0, len(in))
	start := 0
	for i, r := range in {
		if r == '\n' {
			end := i
			for end > start && in[end-1] == ' ' {
				end--
			}
			lines = append(lines, in[start:end]...)
			lines = append(lines, '\n')
			start = i + 1
		}
	}
	end := len(in)
	for end > start && in[end-1] == ' ' {
		end--
	}
	lines = append(lines, in[start:end]...)
	// удаляем хвостовые пустые строки
	res := string(lines)
	for len(res) > 0 && res[len(res)-1] == '\n' {
		res = res[:len(res)-1]
	}
	return res
}

// EOF: "screen.go"
