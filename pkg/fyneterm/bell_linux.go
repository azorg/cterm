// File: "bell_linux.go"

//go:build linux

package fyneterm

import "os/exec"

// bellX11 - звуковой сигнал средствами X11 (XBell). Подменяется в тестах.
var bellX11 = func() bool { return x11.bell(bellVolume) }

// bellTool - запуск внешней утилиты звука. Подменяется в тестах.
var bellTool = func(name string, args ...string) bool {
	path, err := exec.LookPath(name)
	if err != nil {
		return false
	}
	return exec.Command(path, args...).Start() == nil
}

// bellVolume - громкость XBell в процентах (стандартная, 100%).
const bellVolume = 100

// audibleBell подаёт звуковой сигнал (SPEC T13).
//
// Порядок: X11 XBell (штатный механизм X-сервера, без внешних программ и
// без cgo) -> утилиты freedesktop (canberra-gtk-play, paplay) для Wayland
// и окружений без X11. Если ничего не сработало - false, и вызывающий
// показывает визуальный звонок (не молчим совсем).
//
// XBell включён первым не случайно: это запрос к X-серверу (громкость и
// наличие сигнала задаёт пользователь в настройках сеанса), он не тянет
// процессы и не зависит от установленных звуковых пакетов; утилиты же
// запускают отдельный процесс и на медленных системах дают задержку.
func (t *Terminal) audibleBell() bool {
	if bellX11() {
		return true
	}
	for _, tool := range [][]string{
		{"canberra-gtk-play", "-i", "bell"},
		{"paplay", "/usr/share/sounds/freedesktop/stereo/bell.oga"},
	} {
		if bellTool(tool[0], tool[1:]...) {
			return true
		}
	}
	return false
}

// EOF: "bell_linux.go"
