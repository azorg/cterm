// File: "parser.go"

package vt

import (
	"image/color"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Состояния парсера (ECMA-48 / DEC ANSI parser).
type pstate uint8

const (
	stGround    pstate = iota // обычный текст
	stEscape                  // после ESC
	stEscInterm               // ESC + промежуточные байты
	stCSIEntry                // после CSI
	stCSIParam                // параметры CSI
	stCSIInterm               // промежуточные байты CSI
	stCSIIgnore               // CSI, который нужно игнорировать до финального байта
	stOSC                     // OSC: строка до BEL или ST
	stOSCEsc                  // OSC + ESC (ожидание "\")
	stDCS                     // DCS: строка до ST
	stDCSEsc                  // DCS + ESC
	stAPC                     // APC: строка до ST (kitty graphics)
	stAPCEsc                  // APC + ESC
	stIgnore                  // прочие строки (PM/SOS и прочее) до ST
)

// Максимальное число параметров CSI, которые мы разбираем. Всё, что
// дальше, отбрасывается: так защищаемся от «злых» последовательностей
// вида CSI 999999999999m.
const maxCSIParams = 32

// Максимальный размер буфера OSC/DCS. Строки длиннее обрезаются:
// это защита от неограниченного роста памяти на мусорном вводе.
const maxStringLen = 8192

// Предел комбинируемых символов на одну клетку экрана: защищает от
// квадратичного роста памяти и времени на потоке нулевой ширины.
const maxExtraBytes = 64

// parser - состояние разбора входного потока. Живёт внутри Terminal.
type parser struct {
	state    pstate
	params   [maxCSIParams]int
	sub      [maxCSIParams]bool // параметр задан через ':' (подпараметр)
	subNext  bool
	nparams  int
	cur      int    // текущий накапливаемый параметр
	hasCur   bool   // был ли хотя бы один символ параметра
	prefix   byte   // приватный префикс CSI ("?" ">" "!" "=")
	intermed byte   // промежуточный байт CSI (0x20..0x2f)
	strBuf   []byte // накопитель OSC/DCS/APC
	truncStr bool   // строка превысила maxStringLen
	utf8buf  []byte // неполная последовательность UTF-8
}

// reset сбрасывает состояние парсера (RIS).
func (p *parser) reset() {
	p.state = stGround
	p.nparams = 0
	p.cur = 0
	p.hasCur = false
	p.subNext = false
	p.prefix = 0
	p.intermed = 0
	p.strBuf = p.strBuf[:0]
	p.truncStr = false
	p.utf8buf = p.utf8buf[:0]
}

// pushParam добавляет параметр в список.
func (p *parser) pushParam(v int) {
	if p.nparams < maxCSIParams {
		p.params[p.nparams] = v
		p.sub[p.nparams] = p.subNext
		p.nparams++
	}
	p.subNext = false
}

// param возвращает параметр i или def, если он не задан/равен нулю.
func (p *parser) param(i, def int) int {
	if i >= p.nparams {
		return def
	}
	v := p.params[i]
	if v == 0 {
		return def
	}
	return v
}

// paramRaw возвращает параметр i как есть (0, если не задан).
func (p *parser) paramRaw(i int) int {
	if i >= p.nparams {
		return 0
	}
	return p.params[i]
}

// parse разбирает очередную порцию байтов.
func (t *Terminal) parse(in []byte) {
	p := &t.p
	for i := 0; i < len(in); i++ {
		b := in[i]
		switch p.state {
		case stGround:
			if len(p.utf8buf) > 0 && (b < 0x80 || b >= 0xc0) {
				// Накопленный хвост продолжать нечем (пришёл ASCII,
				// управляющий байт или начало новой последовательности):
				// сбрасываем его ДО обработки байта, иначе хвост «прилип»
				// бы к следующему символу из другой порции.
				t.flushUTF8Bytes()
			}
			switch {
			case b == 0x1b:
				p.state = stEscape
				continue
			case b < 0x20:
				t.executeC0(b)
				continue
			case b < 0x7f:
				if n := t.putASCII(in, i); n > 0 {
					i += n - 1
					continue
				}
				t.putRune(rune(b))
				continue
			case b == 0x7f:
				continue
			default:
				// UTF-8: собираем многобайтовую последовательность.
				//
				// Хвост мог остаться с прошлой порции: вывод из pty
				// приходит кусками произвольного размера, и граница порции
				// попадает внутрь символа. Тогда дописываем байт в ТОТ ЖЕ
				// буфер: `utf8buf[:0]` здесь терял накопленное начало, а
				// байты продолжения давали по U+FFFD («?») на каждый - для
				// кириллицы один «?» вместо буквы, для псевдографики и
				// эмодзи «??» (баг 0008).
				p.utf8buf = append(p.utf8buf, b)
				for len(p.utf8buf) < utf8.UTFMax && !utf8.FullRune(p.utf8buf) {
					if i+1 >= len(in) {
						// Неполная последовательность: сохраняем и ждём
						// следующую порцию (см. utf8buf, flushUTF8).
						return
					}
					if nb := in[i+1]; nb < 0x80 || nb >= 0xc0 {
						// Продолжение не пришло (ASCII, ESC, управляющий
						// байт или начало новой последовательности):
						// разбираем хвост, а этот байт оставляем
						// основному циклу - иначе ESC «съедался» буфером.
						t.flushUTF8Bytes()
						break
					}
					i++
					p.utf8buf = append(p.utf8buf, in[i])
				}
				if len(p.utf8buf) > 0 {
					r, size := utf8.DecodeRune(p.utf8buf)
					if r == utf8.RuneError && size <= 1 {
						// Битый байт: рисуем символ замены, чтобы поток
						// не рвался.
						t.putRune(utf8.RuneError)
					} else {
						t.putRune(r)
					}
					p.utf8buf = p.utf8buf[:0]
				}
				continue
			}

		case stEscape:
			switch b {
			case '[':
				p.state = stCSIEntry
				p.nparams = 0
				p.cur = 0
				p.hasCur = false
				p.prefix = 0
				p.intermed = 0
				p.subNext = false
			case ']':
				p.state = stOSC
				p.strBuf = p.strBuf[:0]
				p.truncStr = false
			case 'P':
				// DCS: sixel (q) или неподдерживаемая строка.
				p.state = stDCS
				p.strBuf = p.strBuf[:0]
				p.truncStr = false
			case '_':
				// APC: kitty graphics (G) или неподдерживаемая строка.
				p.state = stAPC
				p.strBuf = p.strBuf[:0]
				p.truncStr = false
			case '^', 'X':
				// PM, SOS: содержимое не поддерживается, но должно быть
				// съедено до ST, чтобы не попасть на экран.
				t.logUnsupported("dcs/apc/pm/sos", b)
				p.state = stIgnore
			case '(':
				p.state = stEscInterm
				p.intermed = '('
			case ')', '*', '+':
				p.state = stEscInterm
				p.intermed = b
			case '#':
				p.state = stEscInterm
				p.intermed = '#'
			case '%':
				p.state = stEscInterm
				p.intermed = '%'
			default:
				p.state = stGround
				t.executeEscape(b)
			}

		case stEscInterm:
			p.state = stGround
			t.executeEscInterm(p.intermed, b)

		case stCSIEntry:
			switch {
			case b >= '0' && b <= '9':
				p.state = stCSIParam
				p.cur = int(b - '0')
				p.hasCur = true
			case b == ';':
				p.pushParam(0)
				p.state = stCSIParam
			case b == '?' || b == '>' || b == '=':
				p.prefix = b
				p.state = stCSIParam
			case b >= 0x40 && b <= 0x7e:
				p.state = stGround
				t.executeCSI(b)
			case b >= 0x20 && b <= 0x2f:
				p.intermed = b
				p.state = stCSIInterm
			case b == 0x1b:
				p.state = stEscape
			default:
				p.state = stCSIIgnore
			}

		case stCSIParam:
			switch {
			case b >= '0' && b <= '9':
				if p.cur < 1<<20 {
					p.cur = p.cur*10 + int(b-'0')
					p.hasCur = true
				}
			case b == ';' || b == ':':
				p.pushParam(p.cur)
				p.cur = 0
				p.hasCur = false
				if b == ':' {
					p.subNext = true
				}
			case b >= 0x40 && b <= 0x7e:
				if p.hasCur || p.nparams > 0 {
					p.pushParam(p.cur)
				}
				p.state = stGround
				t.executeCSI(b)
			case b >= 0x20 && b <= 0x2f:
				if p.hasCur {
					p.pushParam(p.cur)
					p.cur = 0
					p.hasCur = false
				}
				p.intermed = b
				p.state = stCSIInterm
			case b == 0x1b:
				p.state = stEscape
			default:
				p.state = stCSIIgnore
			}

		case stCSIInterm:
			switch {
			case b >= 0x40 && b <= 0x7e:
				p.state = stGround
				t.executeCSI(b)
			case b >= 0x20 && b <= 0x2f:
				p.intermed = b
			case b == 0x1b:
				p.state = stEscape
			default:
				p.state = stCSIIgnore
			}

		case stCSIIgnore:
			if b >= 0x40 && b <= 0x7e {
				p.state = stGround
			} else if b == 0x1b {
				p.state = stEscape
			}

		case stOSC, stDCS, stAPC:
			switch b {
			case 0x07: // BEL завершает OSC; DCS/APC отбрасываются
				wasOSC := p.state == stOSC
				p.state = stGround
				if wasOSC {
					t.finishString(stOSC, p.strBuf, p.truncStr)
				}
			case 0x1b:
				switch p.state {
				case stOSC:
					p.state = stOSCEsc
				case stDCS:
					p.state = stDCSEsc
				default:
					p.state = stAPCEsc
				}
			case 0x18, 0x1a: // CAN, SUB: отмена строки
				if p.state == stAPC {
					t.kitty = kittyPending{}
				}
				p.state = stGround
			default:
				if !p.truncStr {
					limit := p.strLimit()
					if len(p.strBuf) < limit {
						p.strBuf = append(p.strBuf, b)
					} else {
						p.truncStr = true
						t.logWarn("osc/dcs string truncated", "limit", limit)
					}
				}
			}

		case stOSCEsc, stDCSEsc, stAPCEsc:
			prev := p.state
			p.state = stGround
			if b == '\\' {
				t.finishString(prev, p.strBuf, p.truncStr)
				continue
			}
			// ESC не завершился ST: обрабатываем как новую команду.
			t.finishString(prev, p.strBuf, p.truncStr)
			switch b {
			case '[':
				p.state = stCSIEntry
				p.nparams = 0
				p.cur = 0
				p.hasCur = false
			case ']':
				p.state = stOSC
				p.strBuf = p.strBuf[:0]
				p.truncStr = false
			case 'P':
				p.state = stDCS
				p.strBuf = p.strBuf[:0]
				p.truncStr = false
			case '_':
				p.state = stAPC
				p.strBuf = p.strBuf[:0]
				p.truncStr = false
			default:
				t.executeEscape(b)
			}

		case stIgnore:
			if b == 0x1b {
				p.state = stEscape
			} else if b == 0x07 {
				p.state = stGround
			}
		}
	}
}

// strLimit возвращает допустимую длину накопителя строки для текущего
// состояния: графические строки (iTerm2 OSC 1337, sixel DCS, kitty APC)
// крупнее обычных OSC, поэтому для них действует maxGraphicsString.
func (p *parser) strLimit() int {
	switch p.state {
	case stDCS, stDCSEsc, stAPC, stAPCEsc:
		return maxGraphicsString
	case stOSC, stOSCEsc:
		if len(p.strBuf) >= len(oscItermPrefix) &&
			p.strBuf[0] == '1' && p.strBuf[1] == '3' &&
			p.strBuf[2] == '3' && p.strBuf[3] == '7' &&
			p.strBuf[4] == ';' {
			return maxGraphicsString
		}
	}
	return maxStringLen
}

// finishString отдаёт накопленную строку нужному обработчику (если не
// обрезана).
func (t *Terminal) finishString(state pstate, buf []byte, trunc bool) {
	if trunc {
		return
	}
	switch state {
	case stOSC, stOSCEsc:
		t.executeOSC(buf)
	case stDCS, stDCSEsc:
		t.executeDCS(buf)
	case stAPC, stAPCEsc:
		t.executeAPC(buf)
	}
}

// flushUTF8 сбрасывает неполную UTF-8 последовательность (вызывается,
// когда поток закончился, а байты остались - чтобы не «залипнуть»).
func (t *Terminal) flushUTF8() {
	if len(t.p.utf8buf) == 0 {
		return
	}
	t.flushUTF8Bytes()
}

// flushUTF8Bytes разбирает накопленный хвост UTF-8 последовательности.
//
// Каждый недопустимый байт даёт свой U+FFFD (как и в основном цикле):
// хвост - это всегда незавершённое начало последовательности, а её
// ведущие и служебные байты по отдельности недопустимы.
func (t *Terminal) flushUTF8Bytes() {
	p := &t.p
	buf := p.utf8buf
	for len(buf) > 0 {
		r, size := utf8.DecodeRune(buf)
		if r == utf8.RuneError && size <= 1 {
			t.putRune(utf8.RuneError)
			buf = buf[1:]
			continue
		}
		t.putRune(r)
		buf = buf[size:]
	}
	// Срез сдвигался - длину сбрасываем у исходного, чтобы не терять
	// ёмкость буфера (иначе append снова аллоцировал бы).
	p.utf8buf = p.utf8buf[:0]
}

// executeC0 выполняет управляющий символ C0.
func (t *Terminal) executeC0(b byte) {
	s := t.cur
	switch b {
	case 0x07: // BEL
		if t.cb.Bell != nil {
			t.emitKey("bell", t.cb.Bell)
		}
	case 0x08: // BS
		if s.cx > 0 {
			s.cx--
		}
		s.wrapNext = false
	case 0x09: // HT
		t.tabForward(1)
	case 0x0a, 0x0b, 0x0c: // LF, VT, FF
		s.newline(t.bg())
		s.wrapNext = false
	case 0x0d: // CR
		s.cx = 0
		s.wrapNext = false
	case 0x0e: // SO: G1 на время
		t.activeCharset = 1
	case 0x0f: // SI: G0
		t.activeCharset = 0
	}
	t.touch()
}

// executeEscape выполняет ESC-команду.
func (t *Terminal) executeEscape(b byte) {
	s := t.cur
	switch b {
	case '7': // DECSC
		s.sx, s.sy = s.cx, s.cy
		t.savedPen = t.pen
	case '8': // DECRC
		s.cx, s.cy = s.sx, s.sy
		t.pen = t.savedPen
	case 'D': // IND
		s.newline(t.bg())
	case 'E': // NEL
		s.cx = 0
		s.newline(t.bg())
	case 'H': // HTS
		if s.cx < len(s.tabs) {
			s.tabs[s.cx] = true
		}
	case 'M': // RI
		s.reverseIndex(t.bg())
	case 'Z': // DECID
		t.queueReply([]byte("\x1b[?1;2c"))
	case 'c': // RIS
		t.resetLocked()
	case '=': // DECKPAM
	case '>': // DECKPNM
	}
	t.touch()
}

// executeEscInterm выполняет ESC с промежуточным байтом (наборы символов).
func (t *Terminal) executeEscInterm(intermed, final byte) {
	var idx int
	switch intermed {
	case '(':
		idx = 0
	case ')':
		idx = 1
	case '*':
		idx = 2
	case '+':
		idx = 3
	case '#':
		// DECALN (ESC # 8): залить экран буквами E.
		if final == '8' {
			t.decaln()
		}
		return
	case '%':
		// Выбор кодировки (UTF-8/8-bit), не влияет: мы всегда UTF-8.
		return
	default:
		return
	}
	switch final {
	case '0': // DEC special graphics (псевдографика)
		t.charsets[idx] = '0'
	case 'B': // US-ASCII
		t.charsets[idx] = 'B'
	case 'A': // UK
		t.charsets[idx] = 'A'
	}
}

// decaln заполняет экран буквами 'E' (ESC # 8).
func (t *Terminal) decaln() {
	s := t.cur
	for y := 0; y < s.rows; y++ {
		s.eraseLine(y, t.bg())
		for x := 0; x < s.cols; x++ {
			s.setCell(x, y, Cell{R: 'E', FG: t.pen.fg, BG: t.pen.bg})
		}
	}
	t.touch()
}

// tabForward перемещает курсор к следующей табуляционной остановке.
func (t *Terminal) tabForward(n int) {
	s := t.cur
	for i := 0; i < n; i++ {
		x := s.cx + 1
		for x < s.cols && !s.tabs[x] {
			x++
		}
		if x >= s.cols {
			s.cx = s.cols - 1
			return
		}
		s.cx = x
	}
}

// tabBackward перемещает курсор к предыдущей табуляционной остановке.
func (t *Terminal) tabBackward(n int) {
	s := t.cur
	for i := 0; i < n; i++ {
		if s.cx <= 0 {
			s.cx = 0
			return
		}
		x := s.cx - 1
		for x > 0 && !s.tabs[x] {
			x--
		}
		s.cx = max(0, x)
	}
}

// executeCSI выполняет CSI-последовательность с финальным байтом final.
func (t *Terminal) executeCSI(final byte) {
	p := &t.p
	// Промежуточные байты обрабатываются отдельно (DECSCUSR и т.п.).
	if p.intermed != 0 {
		t.executeCSIInterm(final)
		return
	}
	// Приватные режимы: CSI ? ... h/l.
	if p.prefix == '?' && (final == 'h' || final == 'l') {
		for i := 0; i < p.nparams; i++ {
			t.setPrivateMode(p.params[i], final == 'h')
		}
		t.touch()
		return
	}
	if p.prefix != 0 && p.prefix != '?' {
		// ">" (вторичные DA), "!" и "=" не поддерживаются.
		t.executePrimaryExtras(final)
		return
	}
	s := t.cur
	switch final {
	case 'A': // CUU
		n := p.param(0, 1)
		s.cy = clampValue(s.cy-n, s.scrollTop, s.rows-1)
		if s.cy < s.scrollTop {
			s.cy = s.scrollTop
		}
		s.wrapNext = false
	case 'B', 'e': // CUD, VPR
		n := p.param(0, 1)
		s.cy = min(s.cy+n, s.rows-1)
		s.wrapNext = false
	case 'C', 'a': // CUF, HPR
		n := p.param(0, 1)
		s.cx = min(s.cx+n, s.cols-1)
		s.wrapNext = false
	case 'D': // CUB
		n := p.param(0, 1)
		s.cx = max(s.cx-n, 0)
		s.wrapNext = false
	case 'E': // CNL
		n := p.param(0, 1)
		s.cx = 0
		s.cy = min(s.cy+n, s.rows-1)
	case 'F': // CPL
		n := p.param(0, 1)
		s.cx = 0
		s.cy = max(s.cy-n, s.scrollTop)
	case 'G', '`': // CHA, HPA
		s.cx = clampValue(p.param(0, 1)-1, 0, s.cols-1)
		s.wrapNext = false
	case 'H', 'f': // CUP, HVP
		row := p.param(0, 1)
		col := p.param(1, 1)
		if s.origin {
			row = clampValue(row-1+s.scrollTop, s.scrollTop, s.scrollBottom)
			s.cy = row
		} else {
			s.cy = clampValue(row-1, 0, s.rows-1)
		}
		s.cx = clampValue(col-1, 0, s.cols-1)
		s.wrapNext = false
	case 'd': // VPA
		s.cy = clampValue(p.param(0, 1)-1, 0, s.rows-1)
		s.wrapNext = false
	case 'I': // CHT
		t.tabForward(p.param(0, 1))
	case 'Z': // CBT
		t.tabBackward(p.param(0, 1))
	case 'J': // ED
		s.eraseInDisplay(p.paramRaw(0), t.bg())
	case 'K': // EL
		s.eraseInLine(p.paramRaw(0), t.bg())
	case 'L': // IL
		s.insertLines(p.param(0, 1), t.bg())
	case 'M': // DL
		s.deleteLines(p.param(0, 1), t.bg())
	case 'P': // DCH
		s.deleteChars(p.param(0, 1), t.bg())
	case 'X': // ECH
		s.eraseChars(p.param(0, 1), t.bg())
	case '@': // ICH
		s.insertChars(p.param(0, 1), t.bg())
	case 'S': // SU
		s.scrollUp(p.param(0, 1), t.bg())
	case 'T': // SD
		s.scrollDown(p.param(0, 1), t.bg())
	case 'b': // REP: повторить последний символ
		if t.lastRune != 0 {
			n := p.param(0, 1)
			if maxN := s.cols * s.rows; n > maxN {
				n = maxN
			}
			for i := 0; i < n; i++ {
				t.putRune(t.lastRune)
			}
		}
	case 'g': // TBC
		switch p.paramRaw(0) {
		case 0:
			if s.cx < len(s.tabs) {
				s.tabs[s.cx] = false
			}
		case 3:
			for i := range s.tabs {
				s.tabs[i] = false
			}
		}
	case 'h', 'l': // SM/RM (не приватные)
		enable := final == 'h'
		for i := 0; i < p.nparams; i++ {
			switch p.params[i] {
			case 4: // IRM: режим вставки
				s.insert = enable
			case 20: // LNM
			}
		}
	case 'm': // SGR
		t.executeSGR()
	case 'n': // DSR
		t.executeDSR()
	case 'r': // DECSTBM
		top := p.param(0, 1) - 1
		bot := p.param(1, s.rows) - 1
		if top < 0 {
			top = 0
		}
		if bot >= s.rows {
			bot = s.rows - 1
		}
		if top < bot {
			s.scrollTop, s.scrollBottom = top, bot
			s.cx, s.cy = 0, top
		}
	case 's': // SCOSC
		s.sx, s.sy = s.cx, s.cy
		t.savedPen = t.pen
	case 'u': // SCORC
		s.cx, s.cy = s.sx, s.sy
		t.pen = t.savedPen
	case 't': // XTWINOPS: запрос геометрии клетки (CSI 16 t)
		if p.paramRaw(0) == 16 {
			cw, ch := t.cellW, t.cellH
			if cw <= 0 {
				cw = defaultCellW
			}
			if ch <= 0 {
				ch = defaultCellH
			}
			t.queueReply([]byte("\x1b[6;" + strconv.Itoa(ch) + ";" + strconv.Itoa(cw) + "t"))
		}
	case 'c': // DA
		t.queueReply([]byte("\x1b[?62;22c"))
	case 'q': // DECSCUSR (форма курсора) - промежуточный байт ' '
	}
	t.touch()
}

// executeCSIInterm обрабатывает CSI с промежуточным байтом
// (например, CSI 2 SP q - форма курсора).
func (t *Terminal) executeCSIInterm(final byte) {
	p := &t.p
	switch {
	case p.intermed == ' ' && final == 'q': // DECSCUSR
		t.cursorShape = clampValue(p.param(0, 1), 0, 6)
	case p.intermed == '!' && final == 'p': // DECSTR - мягкий сброс
		t.softReset()
	}
	t.touch()
}

// executePrimaryExtras обрабатывает CSI с префиксом, отличным от "?"
// (например, CSI > c - вторичный DA).
func (t *Terminal) executePrimaryExtras(final byte) {
	if final == 'c' {
		t.queueReply([]byte("\x1b[>0;276;0c"))
	}
	t.touch()
}

// executeDSR отвечает на запрос состояния (CSI n).
func (t *Terminal) executeDSR() {
	p := &t.p
	switch p.paramRaw(0) {
	case 5: // статус: всё хорошо
		t.queueReply([]byte("\x1b[0n"))
	case 6: // позиция курсора
		s := t.cur
		pos := []byte("\x1b[" + strconv.Itoa(s.cy+1) + ";" +
			strconv.Itoa(s.cx+1) + "R")
		t.queueReply(pos)
	}
}

// executeSGR разбирает параметры SGR (CSI ... m).
//
// Поддерживаются две формы расширенного цвета: через ';' (38;5;N,
// 38;2;R;G;B) и через ':' (38:5:N, 38:2::R:G:B - подпараметры).
func (t *Terminal) executeSGR() {
	p := &t.p
	if p.nparams == 0 {
		t.pen.reset()
		return
	}
	for i := 0; i < p.nparams; i++ {
		if p.sub[i] {
			continue // подпараметры разбираются вместе с базовым
		}
		v := p.params[i]
		switch {
		case v == 0:
			t.pen.reset()
		case v == 1:
			t.pen.attrs |= AttrBold
		case v == 2:
			t.pen.attrs |= AttrFaint
		case v == 3:
			t.pen.attrs |= AttrItalic
		case v == 4:
			t.pen.attrs |= AttrUnderline
			t.pen.ul = UnderlineSingle
			for j := i + 1; j < p.nparams && p.sub[j]; j++ {
				switch p.params[j] {
				case 2:
					t.pen.ul = UnderlineDouble
				case 3:
					t.pen.ul = UnderlineCurly
				case 4:
					t.pen.ul = UnderlineDotted
				case 5:
					t.pen.ul = UnderlineDashed
				}
			}
		case v == 5 || v == 6:
			t.pen.attrs |= AttrBlink
		case v == 7:
			t.pen.attrs |= AttrReverse
		case v == 8:
			t.pen.attrs |= AttrConceal
		case v == 9:
			t.pen.attrs |= AttrStrike
		case v == 21:
			t.pen.attrs |= AttrUnderline
			t.pen.ul = UnderlineDouble
		case v == 22:
			t.pen.attrs &^= AttrBold | AttrFaint
		case v == 23:
			t.pen.attrs &^= AttrItalic
		case v == 24:
			t.pen.attrs &^= AttrUnderline
			t.pen.ul = UnderlineNone
		case v == 25:
			t.pen.attrs &^= AttrBlink
		case v == 27:
			t.pen.attrs &^= AttrReverse
		case v == 28:
			t.pen.attrs &^= AttrConceal
		case v == 29:
			t.pen.attrs &^= AttrStrike
		case v >= 30 && v <= 37:
			t.pen.fg = PaletteColor(v - 30)
		case v == 38:
			i = t.extendedColor(i, &t.pen.fg)
		case v == 39:
			t.pen.fg = colorNone
		case v >= 40 && v <= 47:
			t.pen.bg = PaletteColor(v - 40)
		case v == 48:
			i = t.extendedColor(i, &t.pen.bg)
		case v == 49:
			t.pen.bg = colorNone
		case v == 58:
			i = t.extendedColor(i, &t.pen.ulColor)
		case v == 59:
			t.pen.ulColor = colorNone
		case v >= 90 && v <= 97:
			t.pen.fg = PaletteColor(v - 90 + 8)
		case v >= 100 && v <= 107:
			t.pen.bg = PaletteColor(v - 100 + 8)
		}
	}
}

// extendedColor разбирает 38/48/58 с последующими параметрами (любая из
// форм записи). Возвращает индекс последнего использованного параметра.
func (t *Terminal) extendedColor(i int, dst *PackedColor) int {
	p := &t.p
	if i+1 >= p.nparams {
		return i
	}
	mode := p.params[i+1]
	switch mode {
	case 5: // 256 цветов
		if i+2 < p.nparams {
			*dst = PaletteColor(clampValue(p.params[i+2], 0, 255))
			return i + 2
		}
		return i + 1
	case 2: // truecolor: цветовых компонент может быть 3 или 4
		// (во второй форме присутствует пустой параметр цветового пространства)
		vals := make([]int, 0, 4)
		for j := i + 2; j < p.nparams && len(vals) < 4; j++ {
			vals = append(vals, p.params[j])
		}
		if len(vals) >= 4 {
			vals = vals[len(vals)-3:]
		}
		if len(vals) == 3 {
			*dst = RGBColor(uint8(clampValue(vals[0], 0, 255)),
				uint8(clampValue(vals[1], 0, 255)),
				uint8(clampValue(vals[2], 0, 255)))
			return i + 1 + len(vals)
		}
		return i + 1
	}
	return i + 1
}

// executeOSC разбирает строку OSC: "N;data".
func (t *Terminal) executeOSC(buf []byte) {
	if len(buf) == 0 {
		return
	}
	s := string(buf)
	numStr, data, found := strings.Cut(s, ";")
	if !found {
		numStr, data = s, ""
	}
	num, err := strconv.Atoi(strings.TrimSpace(numStr))
	if err != nil {
		return
	}
	switch num {
	case 0, 2:
		if t.title != data {
			t.title = data
			if cb := t.cb.Title; cb != nil {
				val := data
				t.emitKey("title", func() { cb(val) })
			}
		}
	case 1:
		if t.iconName != data {
			t.iconName = data
			if cb := t.cb.IconName; cb != nil {
				val := data
				t.emitKey("icon", func() { cb(val) })
			}
		}
	case 7:
		// file://host/path
		p := data
		if strings.HasPrefix(p, "file://") {
			p = strings.TrimPrefix(p, "file://")
			if idx := strings.IndexByte(p, '/'); idx >= 0 {
				p = p[idx:]
			}
		}
		if t.cwd != p {
			t.cwd = p
			if cb := t.cb.WorkingDirectory; cb != nil {
				val := p
				t.emitKey("cwd", func() { cb(val) })
			}
		}
	case 8:
		// OSC 8 ; params ; url - гиперссылка для последующих клеток.
		params, url, ok := strings.Cut(data, ";")
		if !ok {
			return
		}
		_ = params
		// Ссылка хранится и в терминале (для новых клеток), и в экране:
		// так Ctrl+клик находит URL, даже если вывод уже продолжился.
		t.link = url
		t.cur.link = url
		if cb := t.cb.Hyperlink; cb != nil {
			val := url
			t.emitKey("link", func() { cb(val) })
		}
	case 52:
		// OSC 52 ; clipboard ; base64
		if _, payload, ok := strings.Cut(data, ";"); ok && payload != "" {
			if cb := t.cb.Clipboard; cb != nil {
				val := payload
				t.emitKey("clipboard", func() { cb(val) })
			}
		}
	case 1337:
		// iTerm2 inline images (SPEC IMG).
		t.executeOSC1337(data)
	case 10, 11, 12:
		// Запрос цвета (OSC 10;? / 11;? / 12;?): программы (nvim, vim)
		// спрашивают фон/текст, чтобы выбрать светлую/тёмную схему. Без
		// ответа nvim падает с E1568 «Terminal did not respond to DSR
		// request for 'background' color» (баг 2026.11.21).
		if strings.TrimSpace(data) == "?" {
			var c color.RGBA
			switch num {
			case 10:
				c = t.theme.Foreground
			case 11:
				c = t.theme.Background
			case 12:
				c = t.theme.Cursor
			}
			reply := []byte("\x1b]" + strconv.Itoa(num) + ";rgb:" +
				hex4(c.R) + "/" + hex4(c.G) + "/" + hex4(c.B) +
				"\x1b\\")
			t.queueReply(reply)
			break
		}
		// Установка цветов текста/фона/курсора: принимаем "rgb:R/G/B".
		if c, ok := parseOSCColor(data); ok {
			switch num {
			case 10:
				t.theme.Foreground = c
			case 11:
				t.theme.Background = c
			case 12:
				t.theme.Cursor = c
			}
			_ = t.theme.Build()
		}
	}
	t.touch()
}

// hex4 форматирует компоненту цвета xterm как 4 hex-цифры (rgb:rrrr).
func hex4(v uint8) string {
	const digits = "0123456789abcdef"
	n := uint16(v) * 257 // 8-bit -> 16-bit (xterm)
	return string([]byte{
		digits[(n>>12)&0xf], digits[(n>>8)&0xf],
		digits[(n>>4)&0xf], digits[n&0xf],
	})
}

// parseOSCColor разбирает цвет в формате xterm ("rgb:12/34/56").
func parseOSCColor(s string) (col rgbColorT, ok bool) {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "rgb:") {
		return col, false
	}
	parts := strings.Split(strings.TrimPrefix(s, "rgb:"), "/")
	if len(parts) != 3 {
		return col, false
	}
	var out [3]uint8
	for i, p := range parts {
		v, err := strconv.ParseUint(p, 16, 32)
		if err != nil {
			return col, false
		}
		switch len(p) {
		case 1:
			out[i] = uint8(v * 0x11)
		case 2:
			out[i] = uint8(v)
		case 3:
			out[i] = uint8(v >> 4)
		case 4:
			out[i] = uint8(v >> 8)
		default:
			return col, false
		}
	}
	return rgbColorT{R: out[0], G: out[1], B: out[2], A: 0xff}, true
}

// EOF: "parser.go"
