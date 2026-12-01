// File: "selection_test.go"

package fyneterm

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// selectionConfig - конфигурация для тестов выделения мышью: отчёт мыши
// разрешён в конфигурации, копирование в PRIMARY выключено (тесты не
// должны трогать X11-буфер).
func selectionConfig() Config {
	cfg := DefaultConfig()
	cfg.CopyOnSelect = false
	cfg.MouseReporting = true
	return cfg
}

// enableMouseReport включает отчёт мыши так, как это делает программа
// (1000 - нажатия/отпускания, 1006 - формат SGR).
func enableMouseReport(t *testing.T, w *Terminal) {
	t.Helper()
	_, err := w.Terminal().Write([]byte("\x1b[?1000h\x1b[?1006h"))
	require.NoError(t, err)
	w.Terminal().Flush()
	require.NotEqual(t, vt.MouseOff, w.Terminal().Modes().MouseMode,
		"отчёт мыши включён программой")
}

// cellPos - позиция центра клетки (col, row) в координатах виджета.
func cellPos(w *Terminal, col, row int) fyne.Position {
	cw, ch := w.CellSize()
	return fyne.NewPos(float32(float64(col)*cw), float32((float64(row)+0.5)*ch))
}

// Test_Terminal_ShiftOverridesMouseReport - регресс бага 0146: Shift
// перекрывает отчёт мыши, как в xterm/vte. Без Shift события уходят
// программе (vim/mc), с Shift - остаются терминалу и выделяют текст;
// программа не получает НИ ОДНОГО события. Плюс двойной клик с Shift
// выделяет слово и при включённом отчёте.
func Test_Terminal_ShiftOverridesMouseReport(t *testing.T) {
	cfg := selectionConfig()
	w, sess := newTestTerminal(t, 40, 6, cfg)
	sess.Feed([]byte("hello world\r\nsecond line"))
	waitOutput(t, w, "second line")
	enableMouseReport(t, w)

	ev := func(col int, mod fyne.KeyModifier) *desktop.MouseEvent {
		return &desktop.MouseEvent{
			PointEvent: fyne.PointEvent{Position: cellPos(w, col, 0)},
			Button:     desktop.MouseButtonPrimary,
			Modifier:   mod,
		}
	}

	// Без Shift: нажатие уходит программе, локального выделения нет.
	sess.reset()
	w.MouseDown(ev(1, 0))
	require.True(t, len(sess.Written()) > 0,
		"без Shift событие мыши уходит программе")
	require.Equal(t, "", w.SelectionText(),
		"без Shift локального выделения нет")

	// С Shift: нажатие, протяжка и отпускание остаются терминалу -
	// программа не получает ничего, текст выделяется.
	sess.reset()
	w.MouseDown(ev(0, fyne.KeyModifierShift))
	w.Dragged(&fyne.DragEvent{
		PointEvent: fyne.PointEvent{Position: cellPos(w, 5, 0)},
		Dragged:    fyne.Delta{DX: 1},
	})
	w.MouseUp(ev(5, fyne.KeyModifierShift))
	require.Equal(t, 0, len(sess.Written()),
		"Shift перекрывает отчёт мыши: программа не должна получать событий")
	require.Equal(t, "hello", w.SelectionText(),
		"Shift+протяжка выделяет текст локально")

	// Двойной клик с Shift (клики приходят БЕЗ модификаторов) при
	// включённом отчёте тоже выделяет слово.
	w.ClearSelection()
	w.mods.Shift = true
	p := &fyne.PointEvent{Position: cellPos(w, 7, 0)}
	w.Tapped(p)
	w.Tapped(p)
	w.mods.Shift = false
	require.Equal(t, "world", w.SelectionText(),
		"двойной клик с Shift выделяет слово и при отчёте мыши")
	require.Equal(t, 0, len(sess.Written()),
		"клики с Shift программе не уходят")
}

// Test_Terminal_ShiftOverridesMouseMotion - то же правило для движения
// мыши: в режиме 1003 (any-motion) Shift тоже перекрывает отчёт.
func Test_Terminal_ShiftOverridesMouseMotion(t *testing.T) {
	cfg := selectionConfig()
	w, sess := newTestTerminal(t, 40, 6, cfg)
	sess.Feed([]byte("hello world"))
	waitOutput(t, w, "hello world")
	_, err := w.Terminal().Write([]byte("\x1b[?1003h\x1b[?1006h"))
	require.NoError(t, err)
	w.Terminal().Flush()
	require.Equal(t, vt.MouseAny, w.Terminal().Modes().MouseMode)

	sess.reset()
	w.MouseMoved(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: cellPos(w, 3, 0)},
	})
	require.True(t, len(sess.Written()) > 0, "движение уходит программе")

	sess.reset()
	w.MouseMoved(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: cellPos(w, 3, 0)},
		Modifier:   fyne.KeyModifierShift,
	})
	require.Equal(t, 0, len(sess.Written()),
		"Shift+движение остаётся терминалу")
}

// Test_Terminal_TripleClickSelectsLine - регресс бага 0146: тройной клик
// выделяет СТРОКУ (SPEC I5), четвёртый клик серию завершает.
func Test_Terminal_TripleClickSelectsLine(t *testing.T) {
	cfg := selectionConfig()
	w, sess := newTestTerminal(t, 40, 6, cfg)
	sess.Feed([]byte("hello world\r\nsecond line"))
	waitOutput(t, w, "second line")

	p := &fyne.PointEvent{Position: cellPos(w, 7, 0)}
	w.Tapped(p)
	require.Equal(t, "", w.SelectionText(), "одиночный клик не выделяет")

	w.Tapped(p)
	require.Equal(t, "world", w.SelectionText(), "двойной клик - слово")

	w.Tapped(p)
	require.Equal(t, "hello world", w.SelectionText(),
		"тройной клик - вся строка")
	require.Equal(t, grainLine, w.sel.grain, "зерно выделения - строка")

	// Четвёртый клик начинает новую серию: выделение строки не меняется
	// (снятие выделения делает нажатие - MouseDown).
	w.Tapped(p)
	require.Equal(t, grainLine, w.sel.grain,
		"четвёртый клик не считается тройным")
}

// Test_Terminal_DoubleClickDragExtendsByWords - регресс бага 0146:
// протяжка после двойного клика расширяет выделение ЦЕЛЫМИ словами.
func Test_Terminal_DoubleClickDragExtendsByWords(t *testing.T) {
	cfg := selectionConfig()
	cfg.MouseReporting = false
	w, sess := newTestTerminal(t, 40, 6, cfg)
	sess.Feed([]byte("alpha beta gamma delta"))
	waitOutput(t, w, "alpha beta gamma delta")

	// Двойной клик по слову beta (колонки 6..9).
	p := &fyne.PointEvent{Position: cellPos(w, 6, 0)}
	w.Tapped(p)
	w.Tapped(p)
	require.Equal(t, "beta", w.SelectionText())

	// Нажатие в той же точке продолжает выделение, протяжка - по словам.
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: cellPos(w, 6, 0)},
		Button:     desktop.MouseButtonPrimary,
	})
	w.Dragged(&fyne.DragEvent{
		PointEvent: fyne.PointEvent{Position: cellPos(w, 16, 0)},
		Dragged:    fyne.Delta{DX: 1},
	})
	w.MouseUp(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: cellPos(w, 16, 0)},
		Button:     desktop.MouseButtonPrimary,
	})
	require.Equal(t, "beta gamma delta", w.SelectionText(),
		"протяжка расширяет выделение целыми словами")
}

// Test_Terminal_TripleClickDragExtendsByLines - протяжка после тройного
// клика расширяет выделение ЦЕЛЫМИ строками (баг 0146).
func Test_Terminal_TripleClickDragExtendsByLines(t *testing.T) {
	cfg := selectionConfig()
	cfg.MouseReporting = false
	w, sess := newTestTerminal(t, 40, 6, cfg)
	sess.Feed([]byte("hello world\r\nsecond line"))
	waitOutput(t, w, "second line")

	p := &fyne.PointEvent{Position: cellPos(w, 3, 0)}
	w.Tapped(p)
	w.Tapped(p)
	w.Tapped(p)
	require.Equal(t, "hello world", w.SelectionText())

	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: cellPos(w, 3, 0)},
		Button:     desktop.MouseButtonPrimary,
	})
	w.Dragged(&fyne.DragEvent{
		PointEvent: fyne.PointEvent{Position: cellPos(w, 3, 1)},
		Dragged:    fyne.Delta{DY: 1},
	})
	w.MouseUp(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: cellPos(w, 3, 1)},
		Button:     desktop.MouseButtonPrimary,
	})
	require.Equal(t, "hello world\nsecond line", w.SelectionText(),
		"протяжка расширяет выделение целыми строками")
}

// Test_Terminal_LineAt - границы строки по абсолютной позиции.
func Test_Terminal_LineAt(t *testing.T) {
	w, _ := newTestTerminal(t, 20, 4, selectionConfig())
	start, end := w.lineAt(27)
	require.Equal(t, 20, start)
	require.Equal(t, 39, end)
}

// Test_Terminal_ShiftClickExtendsSelection - регресс SPEC I5/паритет с
// xterm/VTE: Shift+click расширяет уже начатое выделение до клика, а не
// начинает новое. Shift также перекрывает mouse reporting (0146).
func Test_Terminal_ShiftClickExtendsSelection(t *testing.T) {
	cfg := selectionConfig()
	w, sess := newTestTerminal(t, 40, 6, cfg)
	sess.Feed([]byte("hello world\r\n"))
	waitOutput(t, w, "hello world")

	ev := func(col int, mods fyne.KeyModifier) *desktop.MouseEvent {
		return &desktop.MouseEvent{
			PointEvent: fyne.PointEvent{Position: cellPos(w, col, 0)},
			Button:     desktop.MouseButtonPrimary,
			Modifier:   mods,
		}
	}
	w.MouseDown(ev(0, 0))
	w.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{
		Position: cellPos(w, 4, 0)}, Dragged: fyne.Delta{DX: 1}})
	w.MouseUp(ev(4, 0))
	require.Equal(t, "hello", w.SelectionText())

	w.MouseDown(ev(10, fyne.KeyModifierShift))
	w.MouseUp(ev(10, fyne.KeyModifierShift))
	require.Equal(t, "hello world", w.SelectionText(),
		"Shift+click расширяет выделение до клика")
}

// Test_Terminal_BlockSelection - регресс SPEC I5: Ctrl+drag (VTE/GNOME)
// выделяет прямоугольник по колонкам; хвостовые пробелы строк
// отбрасываются, как trimBlockSelection в Windows Terminal.
func Test_Terminal_BlockSelection(t *testing.T) {
	cfg := selectionConfig()
	cfg.MouseReporting = false
	w, sess := newTestTerminal(t, 40, 6, cfg)
	sess.Feed([]byte("abc\r\ndef\r\nghi"))
	waitOutput(t, w, "ghi")

	ev := func(col, row int, mods fyne.KeyModifier) *desktop.MouseEvent {
		return &desktop.MouseEvent{
			PointEvent: fyne.PointEvent{Position: cellPos(w, col, row)},
			Button:     desktop.MouseButtonPrimary,
			Modifier:   mods,
		}
	}
	w.MouseDown(ev(0, 0, fyne.KeyModifierControl))
	w.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{
		Position: cellPos(w, 1, 2)}, Dragged: fyne.Delta{DY: 1}})
	w.MouseUp(ev(1, 2, fyne.KeyModifierControl))
	require.Equal(t, "ab\nde\ngh", w.SelectionText(),
		"блок копируется по колонкам")
	require.Equal(t, grainBlock, w.sel.grain)
}

// Test_Terminal_WordSeparators - границы слова настраиваются (SPEC I5):
// запятая/точка и т.п. не входят в слово, как semantic_escape_chars.
func Test_Terminal_WordSeparators(t *testing.T) {
	cfg := selectionConfig()
	w, sess := newTestTerminal(t, 40, 6, cfg)
	sess.Feed([]byte("foo,bar baz\r\n"))
	waitOutput(t, w, "foo,bar baz")

	p := &fyne.PointEvent{Position: cellPos(w, 5, 0)} // внутри bar
	w.Tapped(p)
	w.Tapped(p)
	require.Equal(t, "bar", w.SelectionText(),
		"запятая - разделитель слова; слово не 'foo,bar'")
}

// Test_Terminal_SelectAllAfterBlock - SelectAll сбрасывает блочный режим,
// иначе он скопировал бы только прямоугольник/строку.
func Test_Terminal_SelectAllAfterBlock(t *testing.T) {
	cfg := selectionConfig()
	cfg.MouseReporting = false
	w, sess := newTestTerminal(t, 20, 4, cfg)
	sess.Feed([]byte("abc\r\ndef\r\nghi"))
	waitOutput(t, w, "ghi")
	ev := func(col, row int) *desktop.MouseEvent {
		return &desktop.MouseEvent{PointEvent: fyne.PointEvent{
			Position: cellPos(w, col, row)}, Button: desktop.MouseButtonPrimary,
			Modifier: fyne.KeyModifierControl}
	}
	w.MouseDown(ev(0, 0))
	w.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{
		Position: cellPos(w, 1, 2)}})
	w.MouseUp(ev(1, 2))
	require.Equal(t, grainBlock, w.sel.grain)
	w.SelectAll()
	require.Equal(t, grainChar, w.sel.grain,
		"SelectAll не должен оставаться блочным")
	require.Contains(t, w.SelectionText(), "de")
}

// Test_CopyOnSelectTargetModes - SPEC I5/план 0061 P2: режим
// copy-on-select (off/primary/clipboard/both) главнее устаревшего bool;
// неизвестное значение fail-closed.
func Test_CopyOnSelectTargetModes(t *testing.T) {
	cfg := selectionConfig()
	w, _ := newTestTerminal(t, 20, 4, cfg)
	cases := []struct {
		target        string
		primary, clip bool
	}{
		{"", true, false}, // legacy CopyOnSelect=true -> primary
		{"off", false, false},
		{"primary", true, false},
		{"clipboard", false, true},
		{"both", true, true},
		{"bogus", false, false}, // fail-closed
	}
	for _, c := range cases {
		w.cfg.CopyOnSelect = true
		w.SetCopyOnSelectTarget(c.target)
		p, cl := w.copyOnSelectTarget()
		require.Equal(t, c.primary, p, "target %q primary", c.target)
		require.Equal(t, c.clip, cl, "target %q clipboard", c.target)
	}
}

// Test_CopyOnSelectTargetCopiesToClipboard - выбранный clipboard реально
// получает выделение, а не только PRIMARY.
func Test_CopyOnSelectTargetCopiesToClipboard(t *testing.T) {
	cfg := selectionConfig()
	w, sess := newTestTerminal(t, 20, 4, cfg)
	sess.Feed([]byte("copy me"))
	waitOutput(t, w, "copy me")
	w.SelectAll()
	w.SetCopyOnSelectTarget("clipboard")
	w.copyOnSelectNow()
	require.Contains(t, getClipboard(), "copy me")
}

// Test_Terminal_KeyClearsSelection - регресс бага 0214: нажатие любой
// клавиши снимает выделение, как в VTE/GNOME Terminal, и при этом сама
// клавиша ДОХОДИТ до программы. До фикса `ClearSelection` не был привязан
// ни к клавише, ни к меню: после Shift+протяжки в mc/vim (mouse=a)
// выделение висело на экране, обычный клик уходил программе, а Shift+клик
// только расширял диапазон - погасить было нечем.
func Test_Terminal_KeyClearsSelection(t *testing.T) {
	cfg := selectionConfig()
	w, sess := newTestTerminal(t, 40, 6, cfg)
	sess.Feed([]byte("hello world\r\n"))
	waitOutput(t, w, "hello world")
	enableMouseReport(t, w)

	// Выделение Shift+протяжкой: программа мышь захватила, поэтому обычный
	// клик до терминала не доходит.
	ev := func(col int, mods fyne.KeyModifier) *desktop.MouseEvent {
		return &desktop.MouseEvent{
			PointEvent: fyne.PointEvent{Position: cellPos(w, col, 0)},
			Button:     desktop.MouseButtonPrimary,
			Modifier:   mods,
		}
	}
	w.MouseDown(ev(0, fyne.KeyModifierShift))
	w.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{
		Position: cellPos(w, 4, 0)}, Dragged: fyne.Delta{DX: 1}})
	w.MouseUp(ev(4, fyne.KeyModifierShift))
	require.True(t, w.sel.active, "выделение начато")
	require.Equal(t, "hello", w.SelectionText())

	// Esc: выделение снято, Esc ушёл программе.
	sess.reset()
	w.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	require.False(t, w.sel.active, "Esc снимает выделение")
	require.Equal(t, []byte{0x1b}, sess.Written(),
		"Esc по-прежнему доходит до программы")

	// Печатный символ: выделение снято, символ напечатан.
	w.SelectAll()
	require.True(t, w.sel.active)
	sess.reset()
	w.TypedRune('a')
	require.False(t, w.sel.active, "печатный символ снимает выделение")
	require.Equal(t, []byte("a"), sess.Written())

	// Экранная клавиатура (SendKey): тоже снимает и отправляет.
	w.SelectAll()
	sess.reset()
	require.True(t, w.SendKey(fyne.KeyReturn, Modifiers{}))
	require.False(t, w.sel.active, "клавиша экранной клавиатуры снимает выделение")
	require.Equal(t, []byte("\r"), sess.Written())

	// Управляющее сочетание (Ctrl+буква уходит программе) - тоже.
	w.SelectAll()
	sess.reset()
	w.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyName("K"),
		Modifier: fyne.KeyModifierControl})
	require.False(t, w.sel.active, "Ctrl+буква снимает выделение")
	require.Equal(t, []byte{0x0b}, sess.Written())
}

// Test_Terminal_CopyBindingKeepsSelection - порядок обработки: привязка из
// реестра (Ctrl+Shift+C -> copy) выполняется ДО снятия выделения, иначе
// копировать было бы нечего. Снятие касается только клавиш, уходящих
// программе (баг 0214).
func Test_Terminal_CopyBindingKeepsSelection(t *testing.T) {
	cfg := selectionConfig()
	w, sess := newTestTerminal(t, 40, 6, cfg)
	sess.Feed([]byte("copy me\r\n"))
	waitOutput(t, w, "copy me")

	w.SelectAll()
	require.True(t, w.sel.active)
	sess.reset()
	w.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyName("C"),
		Modifier: fyne.KeyModifierControl | fyne.KeyModifierShift})
	require.True(t, w.sel.active,
		"привязка copy не должна снимать выделение до копирования")
	require.Equal(t, 0, len(sess.Written()), "привязка не шлёт ввод программе")
}

// Test_Terminal_KeyExitsTouchSelection - то же правило для мобильного
// представления: клавиша выходит из режима выделения пальцем (ручки и
// меню прячутся, приложение получает уведомление), как при наборе на
// Android. Регресс бага 0214.
func Test_Terminal_KeyExitsTouchSelection(t *testing.T) {
	cfg := selectionConfig()
	cfg.TouchScroll = true
	var got []bool
	cfg.SelectionChanged = func(on bool) { got = append(got, on) }
	w, sess := newTestTerminal(t, 40, 6, cfg)
	sess.Feed([]byte("hello world\r\n"))
	waitOutput(t, w, "hello world")

	w.sel = selection{active: true, start: 0, end: 5}
	w.selMode = true
	sess.reset()
	w.TypedRune('x')
	require.False(t, w.selMode, "клавиша выходит из режима выделения")
	require.False(t, w.sel.active, "выделение снято")
	require.Equal(t, []bool{false}, got, "приложение уведомлено о выходе")
	require.Equal(t, []byte("x"), sess.Written())
}

// EOF: "selection_test.go"
