// File: "keylayout_linux.go"

//go:build linux

package fyneterm

import "os"

// xkbUseCoreKbd - основное устройство XKB (аргумент XkbGetState).
const xkbUseCoreKbd = 0x0100

// platformKeyRune возвращает символ клавиши (X11 keycode) по ТЕКУЩЕЙ
// раскладке X-сервера - так же, как это делает xterm через XLookupString.
//
// Нужно для Meta-сочетаний (баг 0227): Fyne отдаёт клавишу по
// аппаратному коду (fyne.Key7 = "7" и на русской раскладке, где Shift+7
// даёт "?"), а буквы не-латинских раскладок вообще теряет (fyne.KeyUnknown).
// Символ знает только сервер: XkbKeycodeToKeysym(keycode, группа, уровень).
func platformKeyRune(keycode int, shift bool) (rune, bool) {
	// X11 keycode - это unsigned char; мусор/0 (нет события) отсекаем.
	if keycode < 8 || keycode > 255 {
		return 0, false
	}
	// Wayland: X-сервер (XWayland) может держать ДРУГУЮ раскладку, чем
	// композитор, а GLFW в этом режиме отдаёт keycode libinput (численно
	// тот же, но группа другая) - символ был бы неверным. Не рискуем:
	// остаётся запасная таблица US.
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		return 0, false
	}
	if err := x11.connect(); err != nil {
		return 0, false
	}
	x11.mu.Lock()
	defer x11.mu.Unlock()

	// Первый байт XkbStateRec - текущая ГРУППА (раскладка), остальные поля
	// не нужны: берём буфер, а не структуру (ABI XkbStateRec длиннее, но
	// группа в нём всегда смещение 0).
	var state [32]byte
	if x11.xkbGetState(x11.dpy, xkbUseCoreKbd, &state[0]) != 0 {
		return 0, false // XkbGetState: 0 - Success
	}
	level := int32(0) // базовый уровень
	if shift {
		level = 1 // Shift: второй уровень раскладки
	}
	ks := x11.xkbKeycodeToKeysym(x11.dpy, uint32(keycode), int32(state[0]), level)
	if ks == 0 {
		return 0, false
	}
	return keysymRune(uint64(ks))
}

// EOF: "keylayout_linux.go"
