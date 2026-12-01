// File: "mouse.go"

package fyneterm

import (
	"strconv"

	"github.com/azorg/cterm/pkg/vt"
)

// MouseEvent - событие мыши для передачи программе.
type MouseEvent struct {
	// X, Y - координаты в клетках (0-based).
	X, Y int

	// Button - кнопка: 0 - левая, 1 - средняя, 2 - правая,
	// 64 - колесо вверх, 65 - колесо вниз (значения xterm).
	Button int

	// Release - событие отпускания кнопки.
	Release bool

	// Motion - событие движения (при drag/any-режимах).
	Motion bool

	// Alt, Ctrl, Shift - модификаторы.
	Mod Modifiers
}

// EncodeMouse кодирует событие мыши в escape-последовательность.
//
// Поддерживаются: SGR (1006) - современный формат, и классический X10
// (CSI M Cb Cx Cy). Возвращает nil, если режим мыши выключен или
// событие не требуется для текущего режима.
func EncodeMouse(ev MouseEvent, modes vt.Modes) []byte {
	if modes.MouseMode == vt.MouseOff {
		return nil
	}

	// Что именно сообщать - зависит от режима.
	switch modes.MouseMode {
	case vt.MouseX10:
		if ev.Release || ev.Motion {
			return nil
		}
	case vt.MouseButton:
		if ev.Motion {
			return nil
		}
	case vt.MouseDrag:
		if ev.Motion && !ev.Release {
			// В 1002 движение сообщается только с нажатой кнопкой:
			// это отмечено битом 32 в коде кнопки.
			ev.Button |= 32
		}
	case vt.MouseAny:
		if ev.Motion {
			ev.Button |= 32
		}
	}

	cb := ev.Button
	if ev.Release {
		// X10: отпускание кодируется как button 3.
		if !modes.MouseSGR {
			cb = 3
		} else {
			cb = ev.Button
		}
	}
	if ev.Mod.Shift {
		cb |= 4
	}
	if ev.Mod.Alt {
		cb |= 8
	}
	if ev.Mod.Ctrl {
		cb |= 16
	}

	if modes.MouseSGR {
		final := 'M'
		if ev.Release {
			final = 'm'
		}
		return []byte("\x1b[<" + strconv.Itoa(cb) + ";" +
			strconv.Itoa(ev.X+1) + ";" + strconv.Itoa(ev.Y+1) + string(final))
	}
	if modes.MouseURXVT {
		// urxvt: CSI Cb ; Cx ; Cy M, координаты 1-based, +32 к коду.
		return []byte("\x1b[" + strconv.Itoa(cb+32) + ";" +
			strconv.Itoa(ev.X+1) + ";" + strconv.Itoa(ev.Y+1) + "M")
	}
	// Классический X10: ESC [ M Cb Cx Cy, каждый байт +32.
	x := ev.X + 1 + 32
	y := ev.Y + 1 + 32
	if x > 255 {
		x = 255
	}
	if y > 255 {
		y = 255
	}
	return []byte{0x1b, '[', 'M', byte(cb + 32), byte(x), byte(y)}
}

// EOF: "mouse.go"
