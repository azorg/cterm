// File: "terminal.go"

package vt

import (
	"fmt"
	"image/color"
	"sync"

	"github.com/azorg/xlog"
)

// rgbColorT - внутренний псевдоним color.RGBA (для краткости таблиц).
type rgbColorT = color.RGBA

// MouseMode - режим сообщения о мыши, запрошенный программой.
type MouseMode int

// Режимы мыши (DECSET 9/1000/1002/1003).
const (
	// MouseOff - программа не запрашивала события мыши; терминал
	// использует мышь локально (выделение, прокрутка истории).
	MouseOff MouseMode = iota
	// MouseX10 - только нажатия (DECSET 9).
	MouseX10
	// MouseButton - нажатия и отпускания (DECSET 1000).
	MouseButton
	// MouseDrag - то же плюс движение с нажатой кнопкой (DECSET 1002).
	MouseDrag
	// MouseAny - любое движение (DECSET 1003).
	MouseAny
)

// String возвращает имя режима мыши ("off", "1000", ...).
func (m MouseMode) String() string {
	switch m {
	case MouseX10:
		return "x10"
	case MouseButton:
		return "1000"
	case MouseDrag:
		return "1002"
	case MouseAny:
		return "1003"
	}
	return "off"
}

// Modes - состояние режимов терминала (то, что программа включила
// escape-последовательностями).
type Modes struct {
	// CursorVisible - показывать курсор (DECSET 25).
	CursorVisible bool

	// CursorBlink - курсор мигает (DECSET 12).
	CursorBlink bool

	// AppCursor - клавиши курсора в «прикладном» режиме (DECSET 1, DECCKM):
	// стрелки кодируются как ESC O A вместо ESC [ A.
	AppCursor bool

	// BracketedPaste - вставка оборачивается в ESC[200~ .. ESC[201~ (2004).
	BracketedPaste bool

	// MouseMode - режим сообщения о мыши.
	MouseMode MouseMode

	// MouseSGR - расширенное кодирование мыши SGR (1006).
	MouseSGR bool

	// MouseURXVT - кодирование urxvt (1015).
	MouseURXVT bool

	// FocusEvents - сообщать о получении/потере фокуса (1004).
	FocusEvents bool

	// AltScreen - активен alternate screen (47/1047/1049).
	AltScreen bool

	// ReverseVideo - инверсия экрана (DECSCNM, режим 5).
	ReverseVideo bool

	// SyncOutput - синхронный вывод (2026): рендер откладывается до сброса.
	SyncOutput bool

	// InsertMode - режим вставки (IRM, CSI 4 h).
	InsertMode bool
}

// Callbacks - обработчики событий терминала. Все поля необязательны:
// nil-функция просто не вызывается.
//
// ВАЖНО: строковые аргументы Title, IconName, WorkingDirectory, Hyperlink
// и Clipboard передаются СЫРЫМИ (неэкранированными) из потока PTY. Потребитель
// библиотеки обязан сам очищать управляющие символы перед выводом в UI,
// журнал или системный API (аудит AUD-1-19).
type Callbacks struct {
	// Title вызывается при смене заголовка окна (OSC 0/2).
	Title func(string)

	// IconName вызывается при смене имени иконки (OSC 1).
	IconName func(string)

	// WorkingDirectory вызывается при сообщении о рабочем каталоге (OSC 7).
	WorkingDirectory func(string)

	// Bell вызывается при получении BEL.
	Bell func()

	// AltScreen вызывается при переключении alternate screen.
	AltScreen func(on bool)

	// CursorPosition вызывается при перемещении курсора.
	CursorPosition func(x, y int)

	// Hyperlink вызывается при установке/снятии гиперссылки (OSC 8);
	// пустая строка означает снятие.
	Hyperlink func(url string)

	// Clipboard вызывается при OSC 52 (payload - base64 из
	// последовательности; декодирование - на стороне UI).
	Clipboard func(payload string)

	// Reply получает ответы терминала на запросы программы (DSR/DA).
	// Вызывающий должен отправить эти байты в pty.
	Reply func([]byte)

	// Damage вызывается, когда состояние экрана изменилось и нужна
	// перерисовка. Может вызываться очень часто: UI должен объединять
	// вызовы (например, перерисовывать не чаще кадра).
	Damage func()
}

// penState - текущее состояние пера (SGR).
type penState struct {
	fg      PackedColor
	bg      PackedColor
	ulColor PackedColor
	attrs   uint32
	ul      int
}

// reset сбрасывает перо в умолчания темы.
func (p *penState) reset() {
	*p = penState{ul: UnderlineNone}
}

// Terminal - эмулятор терминала: разбирает поток байтов и ведёт модель
// экрана (основной экран, alternate screen, история строк, режимы).
//
// Terminal безопасен для одновременного использования из двух горутин:
// одна пишет вывод (Write), другая читает состояние (Cell, Cursor, ...).
// Внутренняя блокировка - мьютекс; для отрисовки кадра удобнее взять
// Lock()/Unlock() один раз на кадр (см. пример в doc.go пакета
// pkg/fyneterm).
type Terminal struct {
	mu sync.Mutex

	theme *Theme
	log   *xlog.Logger // журнал (nil - молчать)

	// unsupported - счётчики неподдержанных последовательностей (для
	// диагностики). СВОЙ мьютекс: logUnsupported вызывается из parse()
	// ПОД t.mu, и взятие t.mu там давало самодедлок.
	unsupportedMu sync.Mutex
	unsupported   map[string]int

	main *screen
	alt  *screen
	cur  *screen
	hist *history

	p        parser
	pen      penState
	savedPen penState

	charsets      [4]byte // G0..G3: 'B' (ASCII) или '0' (DEC graphics)
	activeCharset int
	cursorShape   int
	lastRune      rune
	link          string

	title    string
	iconName string
	cwd      string

	modes Modes
	cb    Callbacks

	dirty    []uint64 // биты «грязных» строк
	dirtyAll bool

	// Терминальная графика (SPEC IMG): политика, кэш изображений и
	// размеры клетки для авторазмеров. Всё под t.mu.
	graphicsMask GraphicsMask
	images       map[uint32]*graphicImage
	imageOrder   []uint32
	imageBytes   int
	imageSeq     uint32
	placeSeq     uint32
	rev          uint64
	cellW, cellH int
	kitty        kittyPending

	// pending - очередь отложенных обработчиков: они вызываются ПОСЛЕ
	// снятия блокировки, чтобы UI мог безопасно обращаться к Terminal
	// из колбэка (иначе был бы самоблокирующийся вызов).
	pending []func()

	// damageQueued - cb.Damage уже поставлен в очередь с прошлого drain.
	damageQueued bool
	// pendingKeys - индексы коалесцируемых событий в pending.
	pendingKeys map[string]int
	// pendingReply - накопленные ответы терминалу (DSR/DA/OSC) с
	// ограничением размера; отдаются одним cb.Reply после drain.
	pendingReply []byte
	replyQueued  bool

	// noASCIIFast отключает пакетную запись печатных ASCII-символов
	// (putASCIIRun): используется ТОЛЬКО в тестах для сверки быстрого
	// пути с посимвольным.
	noASCIIFast bool
}

// maxPendingReplyBytes - предел накопленных ответов терминала за один
// drain: защита от переполнения очереди на потоке запросов.
const maxPendingReplyBytes = 64 << 10

// clampValue ограничивает значение отрезком [lo, hi].
func clampValue(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// New создаёт терминал заданного размера в знаках (колонки × строки).
//
// Начальные значения: тема по умолчанию "classic" (DefaultTheme),
// история отключена (см. SetScrollback),
// курсор виден, автоперенос включён.
func New(cols, rows int) (*Terminal, error) {
	if cols <= 0 || rows <= 0 {
		return nil, fmt.Errorf("%w: %dx%d", ErrSmallSize, cols, rows)
	}
	th := DefaultTheme()
	t := &Terminal{
		theme:       &th,
		hist:        newHistory(0),
		pen:         penState{ul: UnderlineNone},
		cursorShape: 1,
		// Терминальная графика включена по умолчанию (SPEC IMG);
		// лимиты памяти и размеров действуют всегда.
		graphicsMask: GraphicsAll,
		cellW:        defaultCellW,
		cellH:        defaultCellH,
		modes: Modes{
			CursorVisible: true,
			CursorBlink:   true,
		},
	}
	t.main = newScreen(cols, rows, t.hist)
	t.alt = newScreen(cols, rows, nil)
	t.alt.useAltBuf = true
	t.cur = t.main
	t.dirty = make([]uint64, (rows+63)/64)
	t.dirtyAll = true // новый терминал требует первой отрисовки
	t.p.reset()
	return t, nil
}

// MustNew - как New, но паникует при некорректном размере. Предназначен
// для тестов и инициализации с константами; в рабочем коде используйте New.
func MustNew(cols, rows int) *Terminal {
	t, err := New(cols, rows)
	if err != nil {
		panic(err)
	}
	return t
}

// Lock захватывает блокировку терминала (для отрисовки кадра целиком).
func (t *Terminal) Lock() { t.mu.Lock() }

// Unlock освобождает блокировку.
func (t *Terminal) Unlock() { t.mu.Unlock() }

// Write разбирает порцию вывода программы. Реализует io.Writer, поэтому
// вывод pty можно копировать напрямую: io.Copy(term, ptmx).
func (t *Terminal) Write(b []byte) (int, error) {
	t.mu.Lock()
	t.parse(b)
	t.mu.Unlock()
	t.drain()
	return len(b), nil
}

// emit ставит обработчик в очередь (nil игнорируется).
func (t *Terminal) emit(f func()) {
	if f != nil {
		t.pending = append(t.pending, f)
	}
}

// emitKey ставит обработчик с коалесцированием по ключу: повторное
// событие того же типа заменяет отложенный обработчик (аудит AUD-2-04).
func (t *Terminal) emitKey(key string, f func()) {
	if f == nil {
		return
	}
	if t.pendingKeys == nil {
		t.pendingKeys = make(map[string]int, 8)
	}
	if idx, ok := t.pendingKeys[key]; ok && idx < len(t.pending) {
		t.pending[idx] = f
		return
	}
	t.pendingKeys[key] = len(t.pending)
	t.pending = append(t.pending, f)
}

// queueReply накапливает ответ терминала в ограниченном буфере.
func (t *Terminal) queueReply(b []byte) {
	if len(b) == 0 {
		return
	}
	if len(t.pendingReply)+len(b) > maxPendingReplyBytes {
		return
	}
	t.pendingReply = append(t.pendingReply, b...)
	t.replyQueued = true
}

// drain выполняет накопленные обработчики вне блокировки.
func (t *Terminal) drain() {
	t.mu.Lock()
	ev := t.pending
	t.pending = nil
	clear(t.pendingKeys)
	t.damageQueued = false
	reply := t.pendingReply
	t.pendingReply = nil
	hasReply := t.replyQueued
	t.replyQueued = false
	cb := t.cb.Reply
	t.mu.Unlock()
	for _, f := range ev {
		f()
	}
	if hasReply && cb != nil {
		cb(reply)
	}
}

// Flush завершает разбор (сбрасывает неполную UTF-8 последовательность).
// Вызывается при закрытии потока, чтобы последний символ не потерялся.
func (t *Terminal) Flush() {
	t.mu.Lock()
	t.flushUTF8()
	t.mu.Unlock()
	t.drain()
}

// SetCallbacks устанавливает обработчики событий.
func (t *Terminal) SetCallbacks(cb Callbacks) {
	t.mu.Lock()
	t.cb = cb
	t.mu.Unlock()
}

// Callbacks возвращает текущие обработчики.
func (t *Terminal) Callbacks() Callbacks {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.cb
}

// SetTheme устанавливает цветовую тему.
func (t *Terminal) SetTheme(th Theme) {
	th = th.Clone()
	_ = th.Build()
	t.mu.Lock()
	t.theme = &th
	t.mu.Unlock()
}

// Theme возвращает копию текущей темы.
func (t *Terminal) Theme() Theme {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.theme.Clone()
}

// Reset выполняет полный сброс (RIS): экран, режимы, перо, история.
func (t *Terminal) Reset() {
	t.mu.Lock()
	t.resetLocked()
	t.mu.Unlock()
	t.drain()
}

// resetLocked - реализация Reset (вызывается под блокировкой).
func (t *Terminal) resetLocked() {
	bg := t.bg()
	t.main.reset(bg)
	t.alt.reset(bg)
	t.cur = t.main
	t.hist.Clear()
	t.p.reset()
	t.pen.reset()
	t.savedPen = penState{ul: UnderlineNone}
	t.charsets = [4]byte{}
	t.activeCharset = 0
	t.cursorShape = 1
	t.lastRune = 0
	t.link = ""
	t.modes = Modes{CursorVisible: true, CursorBlink: true}
	t.title, t.iconName, t.cwd = "", "", ""
	t.clearGraphicsLocked()
	t.dirtyAll = true
	t.notify()
}

// softReset выполняет DECSTR (CSI ! p): мягкий сброс без очистки экрана.
func (t *Terminal) softReset() {
	t.pen.reset()
	t.charsets = [4]byte{}
	t.activeCharset = 0
	t.cursorShape = 1
	t.modes.AppCursor = false
	t.modes.CursorVisible = true
	t.modes.InsertMode = false
	t.cur.scrollTop, t.cur.scrollBottom = 0, t.cur.rows-1
	t.cur.origin = false
	t.cur.autoWrap = true
}

// Size возвращает текущий размер экрана в знаках.
func (t *Terminal) Size() (cols, rows int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.cur.cols, t.cur.rows
}

// Resize меняет размер экрана. Содержимое сохраняется, лишние строки
// сверху уходят в историю, строки истории ширину не меняют (reflow не
// выполняется).
func (t *Terminal) Resize(cols, rows int) error {
	if cols <= 0 || rows <= 0 {
		return fmt.Errorf("%w: %dx%d", ErrSmallSize, cols, rows)
	}
	t.mu.Lock()
	bg := t.bg()
	t.main.resize(cols, rows, bg)
	t.alt.resize(cols, rows, bg)
	t.cur = t.main
	if t.modes.AltScreen {
		t.cur = t.alt
	}
	t.dirty = make([]uint64, (rows+63)/64)
	t.dirtyAll = true
	t.logDebug("resize", "cols", cols, "rows", rows)
	t.notify()
	t.mu.Unlock()
	t.drain()
	return nil
}

// Cell возвращает клетку видимого экрана. Для координат вне экрана
// возвращается пустая клетка.
func (t *Terminal) Cell(x, y int) Cell {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.cur.cellAt(x, y)
}

// LinkAt возвращает гиперссылку (OSC 8) клетки экрана (x, y); y - строка
// экрана, x - колонка. Пустая строка - ссылки нет (TERM-03: Ctrl+клик).
// URL СЫРОЙ: очищайте перед показом/открытием (аудит AUD-2-28).
func (t *Terminal) LinkAt(x, y int) string {
	t.mu.Lock()
	defer t.mu.Unlock()
	if x < 0 || y < 0 {
		return ""
	}
	if url, ok := t.cur.lineAt(y).linkAt(x); ok {
		return url
	}
	return ""
}

// VisibleCells отдаёт видимую часть экрана ДЛЯ ОТРИСОВКИ за один захват
// блокировки: cells[y*cols+x] - клетка, extras[y*cols+x] - её
// комбинирующие символы ("" если нет).
//
// off - прокрутка в историю в строках (0 - живой экран). Семантика клеток
// та же, что у Cell/HistoryCell/LineExtra: вне экрана и вне истории -
// пустая клетка. Срезы переиспользуются (рендер зовёт метод на каждый
// кадр): при нехватке длины они пересоздаются, поэтому результат надо
// брать из возвращённых значений.
func (t *Terminal) VisibleCells(off int, cells []Cell, extras []string) (
	[]Cell, []string, int, int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	s := t.cur
	cols, rows := s.cols, s.rows
	n := cols * rows
	if cap(cells) < n {
		cells = make([]Cell, n)
	} else {
		cells = cells[:n]
	}
	if cap(extras) < n {
		extras = make([]string, n)
	} else {
		extras = extras[:n]
		for i := range extras {
			extras[i] = ""
		}
	}
	histLen := t.hist.Len()
	for y := 0; y < rows; y++ {
		row := cells[y*cols : (y+1)*cols]
		line := histLen - off + y
		switch {
		case line < 0:
			// Выше истории - пусто (как в Cell для отрицательной строки).
			for x := range row {
				row[x] = Cell{}
			}
		case line < histLen:
			h := t.hist.Line(line)
			n := copy(row, h)
			for x := n; x < cols; x++ {
				row[x] = Cell{}
			}
		default:
			l := s.lineAt(line - histLen)
			if l == nil {
				for x := range row {
					row[x] = Cell{}
				}
				continue
			}
			// Строка обрезана до последней непустой клетки, а за ней
			// действует фон строки (см. cellAt): хвост обязан быть
			// заполнен, иначе в переиспользованном срезе останутся
			// клетки прошлого кадра (дефект «после mc остались
			// артефакты», баг 0164). Копирование - copy (быстро), хвост -
			// присваивание Cell{BG} без ветвления на каждую клетку.
			n := copy(row, l.cells)
			tail := Cell{BG: l.bg}
			for x := n; x < cols; x++ {
				row[x] = tail
			}
			for x, e := range l.extra {
				if x >= 0 && x < cols {
					extras[y*cols+x] = e
				}
			}
		}
	}
	return cells, extras, cols, rows
}

// LineExtra возвращает комбинирующие символы, накопленные для колонки x
// строки y (пустая строка, если их нет).
func (t *Terminal) LineExtra(x, y int) string {
	t.mu.Lock()
	defer t.mu.Unlock()
	l := t.cur.lineAt(y)
	if l == nil || l.extra == nil {
		return ""
	}
	return l.extra[x]
}

// Cursor возвращает позицию курсора и его видимость.
func (t *Terminal) Cursor() (x, y int, visible bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.cur.cx, t.cur.cy, t.modes.CursorVisible
}

// CursorShape возвращает форму курсора (DECSCUSR: 0..6) и признак мигания.
func (t *Terminal) CursorShape() (shape int, blink bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.cursorShape, t.modes.CursorBlink
}

// Modes возвращает текущие режимы терминала.
func (t *Terminal) Modes() Modes {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.modes
}

// Title возвращает заголовок окна, установленный программой (OSC 0/2).
// Строка СЫРАЯ (управляющие символы не удалены): потребитель обязан
// очистить её перед показом/журналом (аудит AUD-2-28).
func (t *Terminal) Title() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.title
}

// WorkingDirectory возвращает рабочий каталог из OSC 7 (если программа
// его сообщила). Строка СЫРАЯ: очищайте перед показом (аудит AUD-2-28).
func (t *Terminal) WorkingDirectory() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.cwd
}

// ScrollbackLen возвращает число строк в истории.
func (t *Terminal) ScrollbackLen() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.hist.Len()
}

// ScrollbackMax возвращает предельную глубину истории (0 - отключена).
func (t *Terminal) ScrollbackMax() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.hist.MaxLines()
}

// SetScrollback задаёт предельную глубину истории в строках (0 -
// отключить историю, отрицательное значение игнорируется).
func (t *Terminal) SetScrollback(lines int) {
	t.mu.Lock()
	t.hist.SetMaxLines(lines)
	t.mu.Unlock()
}

// RowCells возвращает клетки строки в АБСОЛЮТНЫХ координатах
// (0..ScrollbackLen()-1 - история, ScrollbackLen().. - видимый экран) и
// её комбинирующие символы. ok=false - строка вне буфера (например,
// вытеснена из истории). Нужно сверке выделения (баг 0240): текст под
// выделением проверяется и когда строка прокручена из вида.
//
// Возвращаемые срезы - копии (можно хранить после снятия блокировки).
func (t *Terminal) RowCells(line int) (cells []Cell, extras []string, ok bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	s := t.cur
	histLen := t.hist.Len()
	if line < 0 || line >= histLen+s.rows {
		return nil, nil, false
	}
	cells = make([]Cell, s.cols)
	if line < histLen {
		copy(cells, t.hist.Line(line))
		return cells, nil, true
	}
	if l := s.lineAt(line - histLen); l != nil {
		copy(cells, l.cells)
		if len(l.extra) > 0 {
			extras = make([]string, s.cols)
			for x, e := range l.extra {
				if x >= 0 && x < s.cols {
					extras[x] = e
				}
			}
		}
	}
	return cells, extras, true
}

// HistoryCell возвращает клетку истории: 0 - самая старая строка.
// Для координат вне истории возвращается пустая клетка и false.
func (t *Terminal) HistoryCell(x, line int) (Cell, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	cells := t.hist.Line(line)
	if cells == nil || x < 0 || x >= len(cells) {
		if cells == nil {
			return Cell{}, false
		}
		return Cell{}, true
	}
	return cells[x], true
}

// ClearScrollback очищает историю.
func (t *Terminal) ClearScrollback() {
	t.mu.Lock()
	t.hist.Clear()
	t.mu.Unlock()
}

// ScreenText возвращает текст видимого экрана (строки через "\n",
// хвостовые пробелы обрезаны). Предназначено для тестов и отладки.
func (t *Terminal) ScreenText() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.cur.String()
}

// HistoryText возвращает текст истории (0 - самая старая строка).
func (t *Terminal) HistoryText() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	cols := t.main.cols
	var out []rune
	for i := 0; i < t.hist.Len(); i++ {
		cells := t.hist.Line(i)
		for x := 0; x < len(cells) && x < cols; x++ {
			r := cells[x].R
			if r == 0 {
				r = ' '
			}
			out = append(out, r)
		}
		out = append(out, '\n')
	}
	return trimRightSpaces(out)
}

// Damage сообщает, что-то изменилось с прошлого вызова, и сбрасывает
// признак. Используется рендером для решения «рисовать ли кадр».
func (t *Terminal) Damage() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	d := t.dirtyAll
	if !d {
		d = t.dirtyCountLocked() > 0
	}
	t.dirtyAll = false
	for i := range t.dirty {
		t.dirty[i] = 0
	}
	return d
}

// dirtyCountLocked считает число «грязных» строк.
func (t *Terminal) dirtyCountLocked() int {
	n := 0
	for _, v := range t.dirty {
		for v != 0 {
			v &= v - 1
			n++
		}
	}
	return n
}

// touch отмечает экран как изменённый.
func (t *Terminal) touch() {
	t.dirtyAll = true
	if !t.damageQueued {
		t.damageQueued = true
		t.emit(t.cb.Damage)
	}
}

// notify ставит в очередь обработчик Damage.
func (t *Terminal) notify() {
	if !t.damageQueued {
		t.damageQueued = true
		t.emit(t.cb.Damage)
	}
}

// bg возвращает текущий цвет фона для стирания (BCE - background
// color erase: стирание использует цвет фона пера).
func (t *Terminal) bg() PackedColor { return t.pen.bg }

// putRune записывает руну на экран с учётом текущего пера, набора
// символов и ширины.
func (t *Terminal) putRune(r rune) {
	r = t.translateCharset(r)
	w := RuneWidth(r)
	cell := Cell{FG: t.pen.fg, BG: t.pen.bg, A: t.pen.attrs | uint32(t.pen.ul&0x7)<<underlineShift}
	if w == 0 {
		t.cur.putRune(r, cell, 0)
		t.touch()
		return
	}
	t.lastRune = r
	t.cur.putRune(r, cell, w)
	t.touch()
}

// putASCII - быстрый путь разбора серии печатных ASCII-символов
// (PERF-02: поток вывода 10 МБ/с). Пишет клетки пачкой по текущей
// строке, без вызова putRune на каждый байт. Возвращает число
// обработанных байт; 0 - писать обычным путём.
func (t *Terminal) putASCII(in []byte, i int) int {
	if t.noASCIIFast || t.charsets[t.activeCharset] == '0' {
		// DEC graphics: символы заменяются на псевдографику.
		return 0
	}
	j := i
	for j < len(in) && in[j] >= 0x20 && in[j] < 0x7f {
		j++
	}
	cell := Cell{FG: t.pen.fg, BG: t.pen.bg,
		A: t.pen.attrs | uint32(t.pen.ul&0x7)<<underlineShift}
	cell.setWidth(1)
	n := t.cur.putASCIIRun(in[i:j], cell)
	if n <= 0 {
		return 0
	}
	t.lastRune = rune(in[i+n-1])
	t.touch()
	return n
}

// translateCharset применяет активный набор символов (DEC graphics).
func (t *Terminal) translateCharset(r rune) rune {
	cs := t.charsets[t.activeCharset]
	if cs != '0' || r < 0x20 || r > 0x7e {
		return r
	}
	if mapped, ok := decSpecialGraphics[r]; ok {
		return mapped
	}
	return r
}

// decSpecialGraphics - таблица DEC Special Graphics (ESC ( 0).
var decSpecialGraphics = map[rune]rune{
	'`': '◆', 'a': '▒', 'b': '␉', 'c': '␌', 'd': '␍', 'e': '␊',
	'f': '°', 'g': '±', 'h': '␤', 'i': '␋', 'j': '┘', 'k': '┐',
	'l': '┌', 'm': '└', 'n': '┼', 'o': '⎺', 'p': '⎻', 'q': '─',
	'r': '⎼', 's': '⎽', 't': '├', 'u': '┤', 'v': '┴', 'w': '┬',
	'x': '│', 'y': '≤', 'z': '≥', '{': 'π', '|': '≠', '}': '£',
	'~': '·',
}

// setPrivateMode включает/выключает приватный режим (DECSET/DECRST).
func (t *Terminal) setPrivateMode(mode int, on bool) {
	switch mode {
	case 1: // DECCKM
		t.modes.AppCursor = on
	case 3: // DECCOLM: 80/132 колонки - игнорируем (меняет размер окна)
	case 5: // DECSCNM
		t.modes.ReverseVideo = on
	case 6: // DECOM (origin mode)
		t.cur.origin = on
		t.cur.cx, t.cur.cy = 0, t.cur.scrollTop
	case 7: // DECAWM (автоперенос)
		t.cur.autoWrap = on
	case 12: // курсор мигает
		t.modes.CursorBlink = on
	case 25: // показ курсора
		t.modes.CursorVisible = on
	case 47, 1047, 1049:
		t.setAltScreen(on, mode == 1049)
	case 1000:
		t.setMouseMode(MouseButton, on, MouseButton)
	case 1002:
		t.setMouseMode(MouseDrag, on, MouseDrag)
	case 1003:
		t.setMouseMode(MouseAny, on, MouseAny)
	case 1004:
		t.modes.FocusEvents = on
	case 1006:
		t.modes.MouseSGR = on
	case 1015:
		t.modes.MouseURXVT = on
	case 2004:
		t.modes.BracketedPaste = on
	case 2026:
		t.modes.SyncOutput = on
	case 9:
		t.setMouseMode(MouseX10, on, MouseX10)
	}
}

// setMouseMode включает режим мыши (или сбрасывает).
func (t *Terminal) setMouseMode(m MouseMode, on bool, which MouseMode) {
	if on {
		t.modes.MouseMode = m
		return
	}
	if t.modes.MouseMode == which {
		t.modes.MouseMode = MouseOff
	}
}

// setAltScreen переключает alternate screen.
func (t *Terminal) setAltScreen(on, saveCursor bool) {
	if on == t.modes.AltScreen {
		return
	}
	t.modes.AltScreen = on
	if on {
		if saveCursor {
			t.main.sx, t.main.sy = t.main.cx, t.main.cy
		}
		t.cur = t.alt
		t.alt.eraseAll(t.bg())
	} else {
		t.cur = t.main
		if saveCursor {
			t.main.cx, t.main.cy = t.main.sx, t.main.sy
		}
	}
	if cb := t.cb.AltScreen; cb != nil {
		v := on
		t.emitKey("altscreen", func() { cb(v) })
	}
	t.touch()
}

// eraseAll очищает весь экран.
func (s *screen) eraseAll(bg PackedColor) {
	for y := 0; y < s.rows; y++ {
		s.eraseLine(y, bg)
	}
	s.cx, s.cy = 0, 0
	s.clearImages()
}

// EOF: "terminal.go"
