// File: "mouse_test.go"

package fyneterm

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// Test_EncodeMouse_Off проверяет, что при выключенном режиме событий нет.
func Test_EncodeMouse_Off(t *testing.T) {
	b := EncodeMouse(MouseEvent{X: 1, Y: 2, Button: 0}, vt.Modes{})
	require.Equal(t, 0, len(b))
}

// Test_EncodeMouse_SGR проверяет кодирование SGR (1006).
func Test_EncodeMouse_SGR(t *testing.T) {
	modes := vt.Modes{MouseMode: vt.MouseButton, MouseSGR: true}

	// Нажатие левой кнопки в (0,0).
	require.Equal(t, "\x1b[<0;1;1M",
		string(EncodeMouse(MouseEvent{X: 0, Y: 0, Button: 0}, modes)))

	// Отпускание - финальный символ 'm'.
	require.Equal(t, "\x1b[<0;5;3m",
		string(EncodeMouse(MouseEvent{X: 4, Y: 2, Button: 0, Release: true}, modes)))

	// Колесо вверх/вниз.
	require.Equal(t, "\x1b[<64;1;1M",
		string(EncodeMouse(MouseEvent{X: 0, Y: 0, Button: 64}, modes)))
	require.Equal(t, "\x1b[<65;1;1M",
		string(EncodeMouse(MouseEvent{X: 0, Y: 0, Button: 65}, modes)))

	// Модификаторы: shift +4, alt +8, ctrl +16.
	b := EncodeMouse(MouseEvent{X: 1, Y: 1, Button: 0,
		Mod: Modifiers{Shift: true, Alt: true, Ctrl: true}}, modes)
	require.Equal(t, "\x1b[<28;2;2M", string(b))
}

// Test_EncodeMouse_X10 проверяет классическое кодирование.
func Test_EncodeMouse_X10(t *testing.T) {
	modes := vt.Modes{MouseMode: vt.MouseButton}
	b := EncodeMouse(MouseEvent{X: 0, Y: 0, Button: 0}, modes)
	require.Equal(t, 6, len(b))
	require.Equal(t, byte(0x1b), b[0])
	require.Equal(t, byte('['), b[1])
	require.Equal(t, byte('M'), b[2])
	require.Equal(t, byte(32), b[3], "кнопка 0 -> 32")
	require.Equal(t, byte(33), b[4], "колонка 0 -> 33")
	require.Equal(t, byte(33), b[5], "строка 0 -> 33")

	// Отпускание кодируется кнопкой 3 (32+3=35).
	b = EncodeMouse(MouseEvent{X: 0, Y: 0, Button: 0, Release: true}, modes)
	require.Equal(t, byte(35), b[3])
}

// Test_EncodeMouse_URXVT проверяет кодирование urxvt (1015).
func Test_EncodeMouse_URXVT(t *testing.T) {
	modes := vt.Modes{MouseMode: vt.MouseButton, MouseURXVT: true}
	b := EncodeMouse(MouseEvent{X: 0, Y: 0, Button: 0}, modes)
	require.Equal(t, "\x1b[32;1;1M", string(b))
}

// Test_EncodeMouse_Modes проверяет фильтрацию событий по режиму.
func Test_EncodeMouse_Modes(t *testing.T) {
	// X10: только нажатия.
	x10 := vt.Modes{MouseMode: vt.MouseX10, MouseSGR: true}
	require.Equal(t, 0, len(EncodeMouse(MouseEvent{Button: 0, Release: true}, x10)))
	require.True(t, len(EncodeMouse(MouseEvent{Button: 0}, x10)) > 0)

	// 1000: нажатия и отпускания, но не движение.
	btn := vt.Modes{MouseMode: vt.MouseButton, MouseSGR: true}
	require.Equal(t, 0, len(EncodeMouse(MouseEvent{Button: 0, Motion: true}, btn)))

	// 1002: движение с нажатой кнопкой (бит 32).
	b := EncodeMouse(MouseEvent{Button: 0, Motion: true},
		vt.Modes{MouseMode: vt.MouseDrag, MouseSGR: true})
	require.Equal(t, "\x1b[<32;1;1M", string(b))

	// 1003: любое движение.
	b = EncodeMouse(MouseEvent{Button: 0, Motion: true},
		vt.Modes{MouseMode: vt.MouseAny, MouseSGR: true})
	require.Equal(t, "\x1b[<32;1;1M", string(b))
}

// Test_EncodeMouse_Coords проверяет 1-based координаты и ограничение X10.
func Test_EncodeMouse_Coords(t *testing.T) {
	modes := vt.Modes{MouseMode: vt.MouseButton, MouseSGR: true}
	require.Equal(t, "\x1b[<0;80;25M",
		string(EncodeMouse(MouseEvent{X: 79, Y: 24}, modes)))

	// Классический формат ограничен байтом.
	b := EncodeMouse(MouseEvent{X: 500, Y: 500}, vt.Modes{MouseMode: vt.MouseButton})
	require.Equal(t, byte(255), b[4])
	require.Equal(t, byte(255), b[5])
}

// Test_Terminal_ContextMenu - правая кнопка мыши открывает контекстное
// меню: Shift+правая - всегда (перекрытие отчёта мыши), обычная - только
// когда программа не захватила мышь (SPEC U1).
func Test_Terminal_ContextMenu(t *testing.T) {
	var got []fyne.PointEvent
	cfg := Config{MouseReporting: true, ContextMenu: func(_ *Terminal, ev fyne.PointEvent) {
		got = append(got, ev)
	}}
	w, sess := newTestTerminal(t, 20, 5, cfg)

	// Программа включает отчёт мыши.
	_, err := w.Terminal().Write([]byte("\x1b[?1000h"))
	require.NoError(t, err)
	w.Terminal().Flush()

	// Обычная правая кнопка уходит программе, меню не появляется.
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(10, 10)},
		Button:     desktop.MouseButtonSecondary,
	})
	require.Equal(t, 0, len(got), "без Shift меню не открывается")
	require.True(t, len(sess.Written()) > 0, "событие ушло программе")

	// Shift+правая - меню всегда, программа события не получает.
	sess.writ = nil
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(12, 8)},
		Button:     desktop.MouseButtonSecondary,
		Modifier:   fyne.KeyModifierShift,
	})
	require.Equal(t, 1, len(got))
	require.Equal(t, float32(12), got[0].Position.X)
	require.Equal(t, 0, len(sess.Written()),
		"при открытии меню событие программе не уходит")

	// Отчёт мыши выключен в конфигурации: меню и без Shift.
	got = nil
	cfg.MouseReporting = false
	w2, sess2 := newTestTerminal(t, 20, 5, cfg)
	_, err = w2.Terminal().Write([]byte("\x1b[?1000h"))
	require.NoError(t, err)
	w2.Terminal().Flush()
	w2.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(4, 4)},
		Button:     desktop.MouseButtonSecondary,
	})
	require.Equal(t, 1, len(got))
	require.Equal(t, 0, len(sess2.Written()))

	// Без обработчика меню Shift+правая НЕ уходит программе: Shift -
	// «перекрытие» отчёта мыши (баг 0146, как в xterm/vte), меню просто
	// не открывается - обработчика нет.
	got = nil
	w3, sess3 := newTestTerminal(t, 20, 5, Config{MouseReporting: true})
	_, err = w3.Terminal().Write([]byte("\x1b[?1000h"))
	require.NoError(t, err)
	w3.Terminal().Flush()
	w3.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(1, 1)},
		Button:     desktop.MouseButtonSecondary,
		Modifier:   fyne.KeyModifierShift,
	})
	require.Equal(t, 0, len(sess3.Written()),
		"Shift перекрывает отчёт мыши: событие программе не уходит")
}

// Test_Terminal_ContextMenuWidget - регресс бага 2026.11.20: колбэк
// контекстного меню получает ВИДЖЕТ, на котором нажали (в режиме плиток
// приложение открывало меню у активной плитки, а не под курсором).
func Test_Terminal_ContextMenuWidget(t *testing.T) {
	var got *Terminal
	cfg := Config{ContextMenu: func(w *Terminal, _ fyne.PointEvent) { got = w }}
	w, _ := newTestTerminal(t, 20, 5, cfg)
	ev := &desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(4, 4)},
		Button: desktop.MouseButtonSecondary}
	w.MouseDown(ev)
	require.Equal(t, w, got, "меню получило виджет под курсором")
}

// Test_Terminal_ContextMenuKeyboard - клавиатурный доступ к меню:
// Shift+F10 открывает его у курсора терминала (SPEC U1).
func Test_Terminal_ContextMenuKeyboard(t *testing.T) {
	var got []fyne.PointEvent
	w, sess := newTestTerminal(t, 20, 5, Config{
		MouseReporting: true,
		ContextMenu: func(_ *Terminal, ev fyne.PointEvent) {
			got = append(got, ev)
		},
	})
	_, err := w.Terminal().Write([]byte("\x1b[3;4H"))
	require.NoError(t, err)
	w.Terminal().Flush()

	// Без Shift F10 уходит программе как обычная клавиша.
	w.TypedKey(&fyne.KeyEvent{Name: fyne.KeyF10})
	require.Equal(t, 0, len(got))
	require.True(t, len(sess.Written()) > 0)

	// Shift+F10 - меню у курсора (колонка 3, строка 2 - 0-based).
	sess.writ = nil
	w.KeyDown(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	w.TypedKey(&fyne.KeyEvent{Name: fyne.KeyF10})
	require.Equal(t, 1, len(got))
	cw, ch := w.CellSize()
	require.Equal(t, float32(3*cw), got[0].Position.X)
	require.Equal(t, float32(2*ch), got[0].Position.Y)
	require.Equal(t, 0, len(sess.Written()),
		"Shift+F10 не уходит программе")
	// Состояние модификатора живёт до KeyUp (нужно для автоповтора:
	// Fyne не присылает KeyDown на повторах клавиши). После отпускания
	// Shift состояние сбрасывается.
	require.True(t, w.mods.Shift, "Shift ещё удерживается")
	w.KeyUp(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	require.False(t, w.mods.Shift, "после KeyUp(Shift) — сброшен")
}

// EOF: "mouse_test.go"
