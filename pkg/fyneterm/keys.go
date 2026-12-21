// File: "keys.go"

package fyneterm

import (
	"strconv"

	"fyne.io/fyne/v2"
)

// Modifiers - состояние модификаторов клавиатуры.
//
// Fyne не передаёт модификаторы в KeyEvent: он присылает отдельные
// события нажатия/отпускания самих клавиш-модификаторов
// (desktop.KeyControlLeft и т.п.), поэтому виджет их отслеживает.
type Modifiers struct {
	// Ctrl - нажат Control (или Command на macOS - см. ShortcutDefault).
	Ctrl bool

	// Alt - нажат Alt (Option).
	Alt bool

	// Shift - нажат Shift.
	Shift bool

	// Super - нажат Super (Windows - Win, macOS - Command).
	// Сочетания с Super не кодируются в терминальные последовательности:
	// это локальные действия приложения/оконного менеджера.
	Super bool
}

// KeyEvent - клавиатурное событие в терминах терминала.
type KeyEvent struct {
	// Name - имя клавиши Fyne (fyne.KeyEnter, fyne.KeyUp, ...).
	Name fyne.KeyName

	// Rune - печатный символ (для TypedRune), 0 - нет.
	Rune rune

	// Mod - модификаторы.
	Mod Modifiers

	// AppCursor - программа включила «прикладной» режим клавиш (DECCKM):
	// стрелки и Home/End кодируются через SS3 (ESC O ...).
	AppCursor bool

	// Backspace - код клавиши Backspace (0 - 0x7f, как в xterm; 0x08 -
	// как в VT100; иное значение игнорируется).
	Backspace byte
}

// backTab - последовательность Shift+Tab (CBT, «обратный переход»).
const backTab = "\x1b[Z"

// shiftedSymbols - знаки, которые Shift заменяет другим символом на
// стандартной (US) раскладке.
//
// Нужно потому, что Fyne присылает клавишу по её ОСНОВНОМУ имени
// (fyne.KeySlash - это "/" и для Ctrl+/, и для Shift+/; сам Shift -
// только модификатор). Без перевода Alt+Shift+/ уходил как ESC "/"
// (alt-slash) вместо ESC "?" (alt-question), и в mc не открывался
// «Поиск файла» (баг 0224). Ctrl снимает действие Shift
// (Ctrl+Shift+/ = Ctrl+/ = 0x1f, как в xterm), поэтому перевод
// применяется только без Ctrl.
var shiftedSymbols = map[rune]rune{
	'`': '~', '1': '!', '2': '@', '3': '#', '4': '$', '5': '%',
	'6': '^', '7': '&', '8': '*', '9': '(', '0': ')', '-': '_',
	'=': '+', '[': '{', ']': '}', '\\': '|', ';': ':', '\'': '"',
	',': '<', '.': '>', '/': '?',
}

// controlAlias - символы, которые в Ctrl-сочетаниях дают другой
// управляющий код, чем «буква & 0x1f».
var controlAlias = map[rune]byte{
	'@': 0x00, ' ': 0x00, '2': 0x00,
	'[': 0x1b, '3': 0x1b,
	'\\': 0x1c, '4': 0x1c,
	']': 0x1d, '5': 0x1d,
	'^': 0x1e, '6': 0x1e,
	'_': 0x1f, '/': 0x1f, '7': 0x1f,
	'?': 0x7f, '8': 0x7f,
	'-': 0x1f,
}

// EncodeKey превращает событие в байты для программы.
//
// Возвращает nil, если событие не нужно передавать (например,
// неизвестная клавиша). Функция чистая: не зависит ни от виджета, ни от
// состояния процесса - это позволяет покрыть её табличными тестами.
func EncodeKey(ev KeyEvent) []byte {
	// Super - локальный модификатор приложения/WM: сочетания с ним не
	// кодируются в терминальные последовательности (иначе Super+1 после
	// действия всё равно отправило бы «1» программе).
	if ev.Mod.Super {
		return nil
	}
	// Печатный символ с модификаторами.
	if ev.Rune != 0 {
		r := ev.Rune
		// Shift для знаков препинания и цифр: Fyne даёт «основное» имя
		// клавиши без учёта Shift (см. shiftedSymbols).
		if ev.Mod.Shift && !ev.Mod.Ctrl {
			if s, ok := shiftedSymbols[r]; ok {
				r = s
			}
		}
		switch {
		case ev.Mod.Ctrl:
			if b, ok := controlAlias[r]; ok {
				if ev.Mod.Alt {
					return []byte{0x1b, b}
				}
				return []byte{b}
			}
			if r >= 'a' && r <= 'z' {
				r -= 'a' - 'A'
			}
			if r >= '@' && r <= '_' {
				b := byte(r) & 0x1f
				if ev.Mod.Alt {
					return []byte{0x1b, b}
				}
				return []byte{b}
			}
			return nil
		case ev.Mod.Alt:
			return append([]byte{0x1b}, []byte(string(r))...)
		default:
			return []byte(string(r))
		}
	}
	if ev.Name == "" {
		return nil
	}

	// Пробел кодируется как печатный символ (' '), а не как служебная
	// клавиша: от этого зависит Ctrl+Space - в xterm это NUL (0x00),
	// readline использует его для set-mark. Через общий путь руны правило
	// одно для имени клавиши и для TypedRune: Ctrl даёт управляющий код,
	// Alt - ESC-префикс (Meta-Space, баг 0227). Раньше пробел искали в
	// plainKeys, и Ctrl+Space уходил пробелом вместо NUL (баг 0231).
	if ev.Name == fyne.KeySpace {
		return EncodeKey(KeyEvent{Rune: ' ', Mod: ev.Mod})
	}

	// Backspace: код зависит от настройки (SPEC U2 «Совместимость»).
	// Alt+Backspace = Meta-Backspace: ESC + код (xterm/vte) — readline
	// трактует это как backward-kill-word. Раньше Alt терялся и уходил
	// обычный 0x7f.
	if ev.Name == fyne.KeyBackspace {
		code := byte(0x7f)
		if ev.Backspace == 0x08 {
			code = 0x08
		}
		if ev.Mod.Alt {
			return []byte{0x1b, code}
		}
		if !ev.Mod.Ctrl {
			return []byte{code}
		}
	}

	// Tab: Fyne не перехватывает его только у виджетов с AcceptsTab
	// (см. Terminal.AcceptsTab), а Shift+Tab в xterm - «обратный
	// переход» CSI Z, а не тот же TAB. С Alt - ESC-префикс (Meta-Tab):
	// без него Alt+Tab уходил программе как обычный TAB (баг 0227).
	if ev.Name == fyne.KeyTab {
		seq := []byte("\t")
		if ev.Mod.Shift {
			seq = []byte(backTab)
		}
		if ev.Mod.Alt {
			return append([]byte{0x1b}, seq...)
		}
		return seq
	}

	// Специальные клавиши: при Ctrl/Alt используется модифицированная
	// форма CSI 1 ; N x (N = 1 + shift + 2*alt + 4*ctrl).
	if mod := modifyParam(ev.Mod); mod > 0 {
		if k, ok := modifiedKeys[ev.Name]; ok {
			return []byte("\x1b[" + k.num + ";" + strconv.Itoa(mod) + k.suffix)
		}
	}

	// Стрелки и Home/End: в прикладном режиме - SS3.
	if ev.AppCursor {
		if seq, ok := appCursorKeys[ev.Name]; ok {
			return []byte(seq)
		}
	}
	if seq, ok := plainKeys[ev.Name]; ok {
		// Meta для клавиш без формы CSI (Enter, Esc, F5..F12):
		// xterm отправляет ESC-префикс. Без этого Alt+Enter уходил как
		// CR, Alt+Esc - как ESC (баг 0227): Meta - это всегда
		// ESC-префикс. Пробел сюда не доходит - он кодируется выше, как
		// печатный символ (баг 0231).
		if ev.Mod.Alt {
			return append([]byte{0x1b}, seq...)
		}
		return seq
	}
	return nil
}

// modifyParam вычисляет параметр модификатора (1 + сумма) либо 0.
func modifyParam(m Modifiers) int {
	n := 0
	if m.Shift {
		n += 1
	}
	if m.Alt {
		n += 2
	}
	if m.Ctrl {
		n += 4
	}
	if n == 0 {
		return 0
	}
	return n + 1
}

// plainKeys - обычные (немодифицированные) последовательности.
var plainKeys = map[fyne.KeyName][]byte{
	fyne.KeyReturn:    []byte("\r"),
	fyne.KeyEnter:     []byte("\r"),
	fyne.KeyBackspace: {0x7f},
	fyne.KeyTab:       []byte("\t"),
	fyne.KeyEscape:    {0x1b},
	fyne.KeyUp:        []byte("\x1b[A"),
	fyne.KeyDown:      []byte("\x1b[B"),
	fyne.KeyRight:     []byte("\x1b[C"),
	fyne.KeyLeft:      []byte("\x1b[D"),
	fyne.KeyHome:      []byte("\x1b[H"),
	fyne.KeyEnd:       []byte("\x1b[F"),
	fyne.KeyPageUp:    []byte("\x1b[5~"),
	fyne.KeyPageDown:  []byte("\x1b[6~"),
	fyne.KeyInsert:    []byte("\x1b[2~"),
	fyne.KeyDelete:    []byte("\x1b[3~"),
	fyne.KeyF1:        []byte("\x1bOP"),
	fyne.KeyF2:        []byte("\x1bOQ"),
	fyne.KeyF3:        []byte("\x1bOR"),
	fyne.KeyF4:        []byte("\x1bOS"),
	fyne.KeyF5:        []byte("\x1b[15~"),
	fyne.KeyF6:        []byte("\x1b[17~"),
	fyne.KeyF7:        []byte("\x1b[18~"),
	fyne.KeyF8:        []byte("\x1b[19~"),
	fyne.KeyF9:        []byte("\x1b[20~"),
	fyne.KeyF10:       []byte("\x1b[21~"),
	fyne.KeyF11:       []byte("\x1b[23~"),
	fyne.KeyF12:       []byte("\x1b[24~"),
}

// appCursorKeys - последовательности в прикладном режиме (DECCKM).
var appCursorKeys = map[fyne.KeyName]string{
	fyne.KeyUp:    "\x1bOA",
	fyne.KeyDown:  "\x1bOB",
	fyne.KeyRight: "\x1bOC",
	fyne.KeyLeft:  "\x1bOD",
	fyne.KeyHome:  "\x1bOH",
	fyne.KeyEnd:   "\x1bOF",
}

// modKey - фрагменты модифицированной последовательности CSI N ; M x.
type modKey struct {
	num    string // номер клавиши
	suffix string // финальный символ
}

// modifiedKeys - клавиши с поддержкой модификаторов (xterm-формат).
var modifiedKeys = map[fyne.KeyName]modKey{
	fyne.KeyUp:       {"1", "A"},
	fyne.KeyDown:     {"1", "B"},
	fyne.KeyRight:    {"1", "C"},
	fyne.KeyLeft:     {"1", "D"},
	fyne.KeyHome:     {"1", "H"},
	fyne.KeyEnd:      {"1", "F"},
	fyne.KeyInsert:   {"2", "~"},
	fyne.KeyDelete:   {"3", "~"},
	fyne.KeyPageUp:   {"5", "~"},
	fyne.KeyPageDown: {"6", "~"},
	fyne.KeyF1:       {"1", "P"},
	fyne.KeyF2:       {"1", "Q"},
	fyne.KeyF3:       {"1", "R"},
	fyne.KeyF4:       {"1", "S"},
}

// EOF: "keys.go"
