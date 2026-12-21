// File: "input.go"

package fyneterm

import (
	"fmt"
	"math"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"github.com/azorg/cterm/pkg/fynetouch"
	"github.com/azorg/cterm/pkg/vt"
)

// selection - выделение текста в абсолютных координатах:
// pos = (строка от начала истории)*cols + колонка.
type selection struct {
	active   bool
	start    int
	end      int
	dragging bool

	// grain - зерно выделения (баг 0146): одиночный клик и протяжка -
	// посимвольно, двойной - по словам, тройной - по строкам.
	grain selectionGrain
	// anchor - клетка, на которой начато выделение слова/строки:
	// протяжка расширяет диапазон ЦЕЛЫМИ словами/строками от неё.
	anchor int
}

// selectionGrain - зерно (единица) выделения.
type selectionGrain int

const (
	// grainChar - посимвольное выделение (протяжка мышью).
	grainChar selectionGrain = iota
	// grainWord - по словам (двойной клик и протяжка после него).
	grainWord
	// grainLine - по строкам (тройной клик и протяжка после него).
	grainLine
	// grainBlock - прямоугольное выделение (Ctrl/Alt+протяжка).
	grainBlock
)

// selectionRange возвращает нормализованные границы выделения
// либо (-1, -1), если выделения нет.
func (t *Terminal) selectionRange() (int, int) {
	if !t.sel.active {
		return -1, -1
	}
	if t.sel.start <= t.sel.end {
		return t.sel.start, t.sel.end
	}
	return t.sel.end, t.sel.start
}

// inSelection сообщает, попадает ли клетка (x, y) видимого экрана в
// выделение.
func (t *Terminal) inSelection(x, y, start, end int) bool {
	if start < 0 {
		return false
	}
	cols, _ := t.term.Size()
	line := t.term.ScrollbackLen() - t.scrollOff + y
	if t.sel.grain == grainBlock {
		r0, c0, r1, c1 := t.blockBounds()
		return line >= r0 && line <= r1 && x >= c0 && x <= c1
	}
	pos := line*cols + x
	return pos >= start && pos <= end
}

// blockBounds возвращает нормализованные границы блочного выделения:
// строки (r0..r1) и колонки (c0..c1) в абсолютных координатах.
func (t *Terminal) blockBounds() (r0, c0, r1, c1 int) {
	cols, _ := t.term.Size()
	if cols <= 0 {
		return 0, 0, 0, 0
	}
	sr, sc := t.sel.start/cols, t.sel.start%cols
	er, ec := t.sel.end/cols, t.sel.end%cols
	if sr > er {
		sr, er = er, sr
	}
	if sc > ec {
		sc, ec = ec, sc
	}
	return sr, sc, er, ec
}

// blockSelectionText собирает прямоугольник по колонкам. Хвостовые
// пробелы каждой строки отбрасываются (как trimBlockSelection=true в
// Windows Terminal), пустые строки в конце не добавляются.
func (t *Terminal) blockSelectionText() string {
	r0, c0, r1, c1 := t.blockBounds()
	total := t.term.ScrollbackLen() + t.rows
	cols, _ := t.term.Size()
	if cols <= 0 {
		return ""
	}
	if r1 >= total {
		r1 = total - 1
	}
	var lines []string
	for row := r0; row <= r1; row++ {
		var b strings.Builder
		for col := c0; col <= c1; col++ {
			cell, ok := t.cellByAbsolute(row*cols + col)
			if !ok || cell.R == 0 {
				b.WriteByte(' ')
				continue
			}
			b.WriteRune(cell.R)
		}
		lines = append(lines, strings.TrimRight(b.String(), " "))
	}
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return strings.Join(lines, "\n")
}

// posAt переводит точку виджета в абсолютную позицию текста.
func (t *Terminal) posAt(p fyne.Position) int {
	cols, _ := t.term.Size()
	padX, padY := t.gridPadding()
	x := clampInt(int((float64(p.X)-padX)/t.cellW), 0, cols-1)
	y := clampInt(int((float64(p.Y)-padY)/t.cellH), 0, t.rows-1)
	line := t.term.ScrollbackLen() - t.scrollOff + y
	if line < 0 {
		line = 0
	}
	return line*cols + x
}

// AcceptsTab реализует fyne.Tabbable.
//
// Без этого метода Fyne забирает Tab себе (переход фокуса между
// виджетами) и в программу он не попадает: в шелле и редакторах
// автодополнение/отступ по Tab не работали.
func (t *Terminal) AcceptsTab() bool { return true }

// FocusGained реализует fyne.Focusable.
func (t *Terminal) FocusGained() {
	if os.Getenv("CTERM_DBG_KEYS") == "1" {
		fmt.Fprintf(os.Stderr, "DBG term FocusGained\n")
	}
	t.mu.Lock()
	t.focused = true
	t.mu.Unlock()
	// Плитка стала активной в контейнере (SPEC U4/L3). Обработчик
	// дешёвый и не меняет фокус повторно (Tiles.Select сверяет
	// Canvas.Focused), иначе была бы рекурсия.
	if fn := t.onFocus.Load(); fn != nil {
		(*fn)()
	}
	t.refresh()
}

// FocusLost реализует fyne.Focusable.
func (t *Terminal) FocusLost() {
	if os.Getenv("CTERM_DBG_KEYS") == "1" {
		fmt.Fprintf(os.Stderr, "DBG term FocusLost\n")
	}
	t.mu.Lock()
	t.focused = false
	t.mods = Modifiers{}
	t.mu.Unlock()
	t.refresh()
}

// superHeld - физическая клавиша Super (Win/Command) нажата: состояние
// общепроцессное, потому что при переключении вкладки/плитки фокус
// переезжает на другой терминал, а модификатор остаётся зажат.
//
// superAction - обработан Super-shortcut; следующий TypedRune от GLFW для
// той же печатной клавиши не должен уйти программе (GLFW шлёт char даже
// при зажатом Super).
var (
	superHeld   atomic.Bool
	superAction atomic.Bool
)

// KeyDown реализует desktop.Keyable: отслеживание модификаторов.
//
// Fyne присылает нажатия самих клавиш-модификаторов отдельными
// событиями, поэтому состояние Ctrl/Alt/Shift хранит виджет. Здесь же
// запоминается keyCode последней НЕ модификаторной клавиши: по нему
// Terminal.TypedShortcut берёт символ из раскладки (баг 0227).
func (t *Terminal) KeyDown(ev *fyne.KeyEvent) {
	superAction.Store(false)
	switch ev.Name {
	case desktop.KeyControlLeft, desktop.KeyControlRight:
		t.mods.Ctrl = true
	case desktop.KeyAltLeft, desktop.KeyAltRight:
		t.mods.Alt = true
	case desktop.KeyShiftLeft, desktop.KeyShiftRight:
		t.mods.Shift = true
	case desktop.KeySuperLeft, desktop.KeySuperRight:
		t.mods.Super = true
		superHeld.Store(true)
	default:
		if ev.Physical.ScanCode > 0 {
			t.keyCode = ev.Physical.ScanCode
		}
	}
}

// KeyUp реализует desktop.Keyable.
func (t *Terminal) KeyUp(ev *fyne.KeyEvent) {
	switch ev.Name {
	case desktop.KeyControlLeft, desktop.KeyControlRight:
		t.mods.Ctrl = false
	case desktop.KeyAltLeft, desktop.KeyAltRight:
		t.mods.Alt = false
	case desktop.KeyShiftLeft, desktop.KeyShiftRight:
		t.mods.Shift = false
	case desktop.KeySuperLeft, desktop.KeySuperRight:
		t.mods.Super = false
		superHeld.Store(false)
		superAction.Store(false)
	}
}

// clearSelectionOnInput снимает выделение перед отправкой ввода программе.
//
// Так делают VTE/GNOME Terminal: нажатие ЛЮБОЙ клавиши гасит выделение, а
// сама клавиша всё равно уходит программе (не теряется). Без этого после
// Shift+протяжки в программе, захватившей мышь (vim/mc, mouse=a),
// выделение оставалось на экране и погасить его было НЕЧЕМ: обычный клик
// уходил программе, Shift+клик только расширял диапазон, а отдельной
// клавиши «снять выделение» не было вовсе - `ClearSelection` вызывался
// лишь из тестов (баг 0214).
func (t *Terminal) clearSelectionOnInput() {
	if t.selMode {
		// Режим выделения пальцем: выход целиком (ручки/меню прячутся,
		// приложение получает уведомление), как при наборе на Android.
		t.exitSelection()
		return
	}
	if t.sel.active {
		t.ClearSelection()
	}
}

// SendKey отправляет НАЗВАННУЮ клавишу с модификаторами так же, как
// физическую: сначала привязки из конфигурации, затем кодирование с учётом
// режимов терминала (DECCKM/прикладные стрелки, код Backspace). true -
// клавиша обработана (действие выполнено, в программу писать не нужно).
//
// Нужен экранной клавиатуре: она не знает режимов программы, а mc ждёт SS3
// (\x1bOA) после \x1b[?1h — жёсткие CSI-последовательности он игнорирует
// (баг 0145).
func (t *Terminal) SendKey(name fyne.KeyName, mods Modifiers) bool {
	if t.sess == nil {
		return false
	}
	if t.runKeyBinding(name, mods) {
		return true
	}
	modes := t.term.Modes()
	b := EncodeKey(KeyEvent{
		Name:      name,
		Mod:       mods,
		AppCursor: modes.AppCursor,
		Backspace: t.backspaceCode(),
	})
	if len(b) == 0 {
		return false
	}
	t.clearSelectionOnInput()
	t.inputScroll()
	_, _ = t.sess.Write(b)
	return true
}

// TypedRune реализует fyne.Focusable: печатный символ.
func (t *Terminal) TypedRune(r rune) {
	if os.Getenv("CTERM_DBG_KEYS") == "1" {
		fmt.Fprintf(os.Stderr, "DBG term rune %q sess=%v\n", r, t.sess != nil)
	}
	if t.sess == nil {
		return
	}
	// Super-сочетания локальные (вкладки, фокус, WM): GLFW присылает
	// TypedRune для печатной клавиши даже при зажатом Super, и без этой
	// проверки Super+1 переключала бы вкладку И печатала «1» программе.
	if superHeld.Load() || superAction.Load() {
		superAction.Store(false)
		return
	}
	t.clearSelectionOnInput()
	t.inputScroll()
	t.mu.Lock()
	t.lastInput = time.Now()
	t.mu.Unlock()
	// Shift в кодировщик НЕ передаётся: символ уже пришёл от раскладки
	// (TypedRune даёт "/" без Shift и "?" с ним), а перевод знаков по
	// Shift (shiftedSymbols) нужен только там, где rune собран из ИМЕНИ
	// клавиши (Alt+Shift+/ = ESC "/"). Иначе, например, «Shift+цифра»
	// с цифрового блока превращалась бы в знак (баг 0224).
	mods := Modifiers{Ctrl: t.mods.Ctrl, Alt: t.mods.Alt}
	_, _ = t.sess.Write(EncodeKey(KeyEvent{Rune: r, Mod: mods}))
	t.scheduleRefreshNow()
}

// isModifierKey сообщает, что клавиша - САМ модификатор (Shift/Ctrl/Alt/
// Super). Fyne присылает её и в KeyDown (мы запоминаем состояние), и в
// TypedKey; во втором случае её нельзя обрабатывать как обычную клавишу:
// иначе сбрасывался t.mods, и Shift+Up/Down, Shift+PgUp/PgDn (прокрутка
// истории) не срабатывали — к моменту Up Shift уже был «отпущен»
// (баг 0117/0120: замечание пользователя «с физической клавиатурой не
// листает»).
func isModifierKey(name fyne.KeyName) bool {
	switch name {
	case desktop.KeyShiftLeft, desktop.KeyShiftRight,
		desktop.KeyControlLeft, desktop.KeyControlRight,
		desktop.KeyAltLeft, desktop.KeyAltRight,
		desktop.KeySuperLeft, desktop.KeySuperRight:
		return true
	}
	return false
}

// TypedKey реализует fyne.Focusable: служебная клавиша.
func (t *Terminal) TypedKey(ev *fyne.KeyEvent) {
	if isModifierKey(ev.Name) {
		// Состояние модификатора уже учтено в KeyDown/KeyUp; здесь
		// ничего не делаем и НЕ сбрасываем t.mods.
		return
	}
	// Клавиатурный доступ к контекстному меню: Shift+F10 (SPEC U1).
	// Отдельной клавиши Menu в Fyne нет, поэтому меню открывается так же,
	// как в GTK/Qt - Shift+F10.
	if t.cfg.ContextMenu != nil && ev.Name == fyne.KeyF10 && t.mods.Shift {
		t.cfg.ContextMenu(t, fyne.PointEvent{Position: t.cursorPoint()})
		return
	}
	if t.sess == nil {
		return
	}
	t.clearSelectionOnInput()
	// В режиме просмотра истории навигационные клавиши листают историю
	// (как Shift+PgUp в терминалах), а не уходят в программу.
	//
	// С Ctrl/Alt - НЕ листают: Ctrl+PageUp/PageDown переключают вкладки
	// (SPEC U3), Ctrl+Home/End - действия программы. Раньше перехват не
	// проверял модификаторы, и при прокрученной истории переключение
	// вкладок «не работало» (баг 0029).
	if t.scrollOff > 0 && !t.mods.Ctrl && !t.mods.Alt {
		switch ev.Name {
		case fyne.KeyPageUp:
			t.ScrollBy(t.rows - 1)
			return
		case fyne.KeyPageDown:
			t.ScrollBy(-(t.rows - 1))
			return
		case fyne.KeyHome:
			t.ScrollBy(t.term.ScrollbackLen())
			return
		case fyne.KeyEnd:
			t.ScrollTo(0)
			return
		}
	}
	// Привязки из конфигурации (в т.ч. без модификаторов, например F11).
	if t.runKeyBinding(ev.Name, t.mods) {
		if t.mods.Super && superHeld.Load() {
			superAction.Store(true)
		}
		return
	}
	// Пробел без Ctrl/Alt приходит ДВАЖДЫ: сначала нажатие клавиши
	// (этот путь), потом печатный символ в TypedRune (glfw char callback -
	// Fyne отдаёт текст именно им). Без пропуска пробел уходил программе
	// дважды: «cd ¦ x» превращалось в «cd ¦¦ x» (баг 0231).
	//
	// Ctrl/Alt-формы остаются здесь: с модификаторами GLFW не присылает
	// char-событие (plain=false, см. баг 0227), поэтому единственный
	// источник байтов - этот путь (Ctrl/Alt+Space приходят как
	// TypedShortcut, а если платформа даст TypedKey - тоже сюда).
	if ev.Name == fyne.KeySpace && !t.mods.Ctrl && !t.mods.Alt {
		return
	}
	modes := t.term.Modes()
	b := EncodeKey(KeyEvent{
		Name:      ev.Name,
		Mod:       t.mods,
		AppCursor: modes.AppCursor,
		// Код Backspace из настройки terminal.backspace (SPEC U2): без
		// этого настройка ни на что не влияла - «фантомная опция»
		// (баг 0041).
		Backspace: t.backspaceCode(),
	})
	if len(b) > 0 {
		t.inputScroll()
		_, _ = t.sess.Write(b)
	}
}

// TypedShortcut реализует fyne.Shortcutable: сочетания клавиш.
//
// Терминал забирает себе только «свои» сочетания; остальные, которые
// Fyne считает стандартными (Ctrl+C и т.п.), передаются программе как
// управляющие символы - иначе нельзя было бы прервать процесс по Ctrl+C.
func (t *Terminal) TypedShortcut(s fyne.Shortcut) {
	if t.sess == nil {
		return
	}
	switch sc := s.(type) {
	case *desktop.CustomShortcut:
		// Сначала - действия из конфигурации (SPEC I9).
		if t.runShortcutBinding(sc) {
			if sc.Modifier&fyne.KeyModifierSuper != 0 && superHeld.Load() {
				superAction.Store(true)
			}
			return
		}
		// Всё остальное с Ctrl/Alt (в т.ч. Ctrl+буква, Alt+Backspace)
		// уходит программе: Fyne присылает такие сочетания как shortcut,
		// а не как TypedKey, поэтому терминал должен сам их раскодировать.
		if sc.Modifier&(fyne.KeyModifierControl|fyne.KeyModifierAlt) != 0 {
			if b := t.metaShortcutBytes(sc); len(b) > 0 {
				t.clearSelectionOnInput()
				t.inputScroll()
				_, _ = t.sess.Write(b)
			} else if t.log != nil {
				// U-104: неизвестное сочетание не должно теряться
				// МОЛЧА - хотя бы след в debug-журнале (Fyne
				// добавляет стандартные shortcut'ы от версии к версии).
				t.log.Debug("shortcut not encodable",
					"key", string(sc.KeyName),
					"modifier", int(sc.Modifier))
			}
		}
		return
	case *fyne.ShortcutCopy:
		// Fyne присылает Ctrl+C как ShortcutCopy. Раньше при ЛЮБОМ
		// выделении он копировал и НЕ отправлял 0x03: на планшете
		// оставшееся от касания выделение перехватывало Ctrl+C, и
		// `find /` нельзя было остановить (баг 0172). Как и с Ctrl+A
		// (0144), стандартное сочетание Fyne не должно отбирать
		// управляющий код у программы: Ctrl+C - это SIGINT, копирование -
		// Ctrl+Shift+C. Исключение - пользователь ЯВНО привязал copy к
		// Ctrl+C в keybindings.
		ctrlC := &desktop.CustomShortcut{KeyName: fyne.KeyName("C"),
			Modifier: fyne.KeyModifierControl}
		if t.runShortcutBinding(ctrlC) {
			return
		}
		t.inputScroll()
		_, _ = t.sess.Write([]byte{0x03}) // Ctrl+C в программу
		return
	case *fyne.ShortcutUndo:
		// Ctrl+Z Fyne отдаёт как ShortcutUndo (Ctrl+Shift+Z приходит
		// обычным сочетанием). Ветки не было, и сочетание МОЛЧА терялось:
		// в оболочке не работал suspend, в vim - undo (баг 0232). По
		// SPEC I2 Ctrl+буква обязана уходить программе управляющим кодом;
		// исключение - пользователь ЯВНО привязал действие к Ctrl+Z.
		if b := t.namedControlBytes("Z"); len(b) > 0 {
			t.inputScroll()
			_, _ = t.sess.Write(b)
		}
		return
	case *fyne.ShortcutRedo:
		// Ctrl+Y (redo в vim/readline) - та же дыра, что и Ctrl+Z
		// (баг 0232): до исправления в программу не уходило ничего.
		if b := t.namedControlBytes("Y"); len(b) > 0 {
			t.inputScroll()
			_, _ = t.sess.Write(b)
		}
		return
	case *fyne.ShortcutPaste:
		// Различаем пустой буфер и отложенную/заблокированную вставку
		// (аудит AUD-2-07): Ctrl+V шлём только при пустом буфере.
		if t.PasteOutcome() != PasteEmpty {
			return
		}
		// Вставлять нечего (буфер пуст): Ctrl+V уходит программе как 0x16,
		// иначе сочетание терялось бы молча (баг 0232). Shift+Insert
		// (Secondary) управляющего кода не имеет - там просто ничего.
		if !sc.Secondary {
			_, _ = t.sess.Write([]byte{0x16}) // Ctrl+V
		}
		return
	case *fyne.ShortcutCut:
		if t.CopySelection() {
			return
		}
		_, _ = t.sess.Write([]byte{0x18}) // Ctrl+X
		return
	case *fyne.ShortcutSelectAll:
		// Fyne отдаёт Ctrl+A как ShortcutSelectAll. Раньше терминал
		// выделял ВСЁ на Ctrl+A, и программа его не получала — в bash это
		// «в начало строки», в emacs/readline тоже (баг 0144). Теперь
		// Ctrl+A — обычное сочетание из реестра: по умолчанию «выделить
		// всё» висит на Ctrl+Shift+A, а если на Ctrl+A ничего не
		// привязано — уходит программе как управляющий символ.
		ctrlA := &desktop.CustomShortcut{KeyName: fyne.KeyName("A"),
			Modifier: fyne.KeyModifierControl}
		if t.runShortcutBinding(ctrlA) {
			return
		}
		if b := shortcutBytes(ctrlA); len(b) > 0 {
			t.inputScroll()
			_, _ = t.sess.Write(b)
		}
		return
	default:
		// U-104: неизвестный тип fyne.Shortcut (новые стандартные
		// сочетания будущих версий Fyne) раньше терялся бесшумно
		// (баг 0232: так пропали Ctrl+Z/Ctrl+Y). Клавишу из
		// произвольного Shortcut не достать, поэтому фиксируем тип и
		// имя в debug-журнале - диагностика вместо тишины.
		if t.log != nil {
			t.log.Debug("unhandled fyne shortcut",
				"type", fmt.Sprintf("%T", s),
				"name", s.ShortcutName())
		}
		return
	}
}

// namedControlBytes возвращает байты Ctrl+<буква> для сочетаний, которые
// Fyne доставляет не нажатием клавиши, а готовым shortcut'ом
// (ShorcutUndo/Redo и т.п.).
//
// Сначала проверяется привязка пользователя: явное действие на Ctrl+Z
// должно выполняться (как у copy на Ctrl+C, баг 0172). Затем код берётся
// из общего кодировщика, чтобы не дублировать правило Ctrl+буква (SPEC I2).
func (t *Terminal) namedControlBytes(letter string) []byte {
	sc := &desktop.CustomShortcut{KeyName: fyne.KeyName(letter),
		Modifier: fyne.KeyModifierControl}
	if t.runShortcutBinding(sc) {
		return nil
	}
	return shortcutBytes(sc)
}

// shortcutBytes превращает сочетание Fyne в байты для программы.
func shortcutBytes(sc *desktop.CustomShortcut) []byte {
	mod := Modifiers{
		Ctrl:  sc.Modifier&fyne.KeyModifierControl != 0,
		Alt:   sc.Modifier&fyne.KeyModifierAlt != 0,
		Shift: sc.Modifier&fyne.KeyModifierShift != 0,
	}
	// Односимвольное имя клавиши - это печатная клавиша (буква, цифра).
	if name := string(sc.KeyName); len(name) == 1 && name[0] < 0x80 {
		return EncodeKey(KeyEvent{Rune: rune(name[0]), Mod: mod})
	}
	return EncodeKey(KeyEvent{Name: sc.KeyName, Mod: mod})
}

// metaShortcutBytes - байты Meta-сочетания с учётом РАСКЛАДКИ.
//
// Fyne даёт клавишу по аппаратному коду (fyne.Key7 = "7" и на русской
// раскладке, где Shift+7 даёт "?"), а буквы не-латинских раскладок
// теряет совсем (fyne.KeyUnknown и пустое имя). Поэтому для Alt+<знак>
// символ берётся из раскладки (keyRuneLayout), как в xterm; не вышло -
// прежний путь (таблица US shiftedSymbols).
//
// Ctrl главнее: Ctrl+Alt+/ остаётся ESC 0x1f (Ctrl+/ свёртывает знак,
// как в xterm), складка туда не вмешивается.
func (t *Terminal) metaShortcutBytes(sc *desktop.CustomShortcut) []byte {
	alt := sc.Modifier&fyne.KeyModifierAlt != 0
	ctrl := sc.Modifier&fyne.KeyModifierControl != 0
	if alt && !ctrl && t.keyCode > 0 {
		shift := sc.Modifier&fyne.KeyModifierShift != 0
		if r, ok := keyRuneLayout(t.keyCode, shift); ok {
			// Shift не передаём: символ раскладки его уже учитывает.
			return EncodeKey(KeyEvent{Rune: r, Mod: Modifiers{Alt: true}})
		}
	}
	return shortcutBytes(sc)
}

// Scrolled реализует fyne.Scrollable.
//
// Если программа запросила mouse reporting, колесо уходит ей как кнопки
// 64/65 (так ведут себя xterm и xfce4-terminal); иначе прокручивается
// история.
//
// Дельта колеса приходит в «пиксельных» единицах Fyne (щелчок = WheelNotch),
// а не в строках, поэтому она переводится в строки функцией WheelLines:
// один щелчок - WheelScrollLines строк, как в VTE. До бага 0215 дельта
// трактовалась как строки и ещё умножалась на 3 - одно деление колеса
// улетало на 75 строк истории.
func (t *Terminal) Scrolled(ev *fyne.ScrollEvent) {
	dy := float64(ev.Scrolled.DY)
	if dy == 0 {
		// Нулевая дельта тоже означает «щелчок»: считаем его
		// прокруткой вверх, как раньше.
		dy = -WheelNotch
	}
	if debugOn() {
		debugf("wheel dy=%.1f ctrl=%v alt=%v shift=%v", dy,
			t.mods.Ctrl, t.mods.Alt, t.mods.Shift)
	}
	// Ctrl+колесо меняет масштаб (как в xfce4-terminal и konsole): Fyne не
	// передаёт модификаторы в событии колеса, поэтому смотрим
	// отслеживаемое состояние (см. KeyDown/KeyUp).
	//
	// ВАЖНО (баг 0210): идём через РЕЕСТР ДЕЙСТВИЙ, а не напрямую
	// t.ZoomIn/ZoomOut. Приложение переопределяет zoom-in/zoom-out на
	// ГЛОБАЛЬНЫЙ масштаб UI (ui.scale), который сохраняется в состоянии
	// окна — иначе Ctrl+колесо менял только кегль одного виджета, а
	// горячие клавиши — масштаб всего интерфейса, и результат не
	// сохранялся при выходе. Без переопределения (чистый виджет) реестр
	// делает то же, что раньше: ZoomIn/ZoomOut.
	if t.mods.Ctrl {
		id := ActionZoomOut
		if dy > 0 {
			id = ActionZoomIn
		}
		if t.actions != nil && t.actions.Invoke(id) {
			return
		}
		if dy > 0 {
			t.ZoomIn()
		} else {
			t.ZoomOut()
		}
		return
	}
	// Shift+колесо - «перекрытие» отчёта мыши, как Shift при нажатиях
	// (баг 0146): локальная прокрутка истории, программа колеса не
	// получает (xterm/VTE, SPEC I7; U-11 остаток).
	//
	// Фокус ставится до ветвлений прокрутки (SPEC U4,
	// Config.FocusOnPointer): колесо над неактивной плиткой делает её
	// активной. Ctrl+колесо сюда не доходит - это масштаб всего UI,
	// а не действие над плиткой.
	if t.cfg.FocusOnPointer {
		t.requestFocus()
	}
	if t.mods.Shift {
		t.ScrollBy(WheelLines(dy, &t.wheelAcc))
		return
	}
	if modes := t.term.Modes(); modes.MouseMode != vt.MouseOff && t.cfg.MouseReporting {
		button := 65 // вниз
		if dy > 0 {
			button = 64 // вверх
		}
		x, y := t.pointToCell(ev.Position)
		t.sendMouse(MouseEvent{X: x, Y: y, Button: button})
		return
	}
	lines := WheelLines(dy, &t.wheelAcc)
	// Alternate scroll (SPEC I7): в alternate screen истории нет, и без
	// отчёта мыши колесо раньше уходило «в никуда» (less/man/vim). Шлём
	// стрелки ↑/↓, как VTE/GNOME Terminal (не больше altScrollStepsMax
	// шагов за событие), по одному на строку шага.
	if !t.cfg.AlternateScrollOff && t.term.Modes().AltScreen && t.sess != nil {
		steps := lines
		if steps < 0 {
			steps = -steps
		}
		if steps > altScrollStepsMax {
			steps = altScrollStepsMax
		}
		if steps == 0 {
			return
		}
		seq := []byte("\x1b[A")
		if lines < 0 {
			seq = []byte("\x1b[B")
		}
		if debugOn() {
			debugf("wheel alt lines=%d steps=%d", lines, steps)
		}
		for i := 0; i < steps; i++ {
			_, _ = t.sess.Write(seq)
		}
		return
	}
	if lines != 0 {
		t.ScrollBy(lines)
		if debugOn() {
			debugf("wheel lines=%d off=%d", lines, t.scrollOff)
		}
	}
}

// backspaceCode возвращает действующий код Backspace (0 - 0x7f).
func (t *Terminal) backspaceCode() byte {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.cfg.Backspace
}

// cursorPoint возвращает позицию курсора терминала в координатах виджета
// (для меню, открытого с клавиатуры, Shift+F10).
func (t *Terminal) cursorPoint() fyne.Position {
	x, y, _ := t.term.Cursor()
	return fyne.NewPos(float32(float64(x)*t.cellW), float32(float64(y)*t.cellH))
}

// pointToCell переводит точку виджета в координаты клетки.
func (t *Terminal) pointToCell(p fyne.Position) (int, int) {
	cols, _ := t.term.Size()
	padX, padY := t.gridPadding()
	x := clampInt(int((float64(p.X)-padX)/t.cellW), 0, cols-1)
	y := clampInt(int((float64(p.Y)-padY)/t.cellH), 0, t.rows-1)
	return x, y
}

// gridPadding возвращает отступ центрированной сетки внутри виджета
// (в единицах Fyne): (size - cols*cell)/2 по каждой оси, не меньше нуля.
// Сетка центрируется всегда (правило 2026.11.21), поэтому остаток от
// деления площади на клетку делится поровну.
func (t *Terminal) gridPadding() (float64, float64) {
	cols, rows := t.term.Size()
	size := t.Size()
	padX := (float64(size.Width) - float64(cols)*t.cellW) / 2
	padY := (float64(size.Height) - float64(rows)*t.cellH) / 2
	if padX < 0 {
		padX = 0
	}
	if padY < 0 {
		padY = 0
	}
	return padX, padY
}

// shiftDown сообщает, удерживается ли Shift при событии мыши.
//
// Событие мыши несёт модификаторы само; клики (Tapped) приходят БЕЗ них,
// поэтому там берётся отслеженное состояние (см. KeyDown/KeyUp).
func (t *Terminal) shiftDown(ev *desktop.MouseEvent) bool {
	if ev != nil && ev.Modifier&fyne.KeyModifierShift != 0 {
		return true
	}
	return t.mods.Shift
}

// reportsMouse сообщает, нужно ли отправлять событие мыши ПРОГРАММЕ.
//
// Отчёт включён только когда его включила программа и выключен Shift -
// точно как в xterm/vte (SPEC I5/I7): удержанный Shift «перекрывает»
// отчёт, и событие остаётся терминалу (локальное выделение, вставка
// PRIMARY, контекстное меню). Без этого из vim/mc (mouse=a) нельзя было
// скопировать фрагмент - программа получала все события (баг 0146).
func (t *Terminal) reportsMouse(ev *desktop.MouseEvent) bool {
	if !t.cfg.MouseReporting {
		return false
	}
	if t.term.Modes().MouseMode == vt.MouseOff {
		return false
	}
	return !t.shiftDown(ev)
}

// sendMouse отправляет событие мыши в программу.
func (t *Terminal) sendMouse(ev MouseEvent) {
	if t.sess == nil {
		return
	}
	ev.Mod = t.mods
	b := EncodeMouse(ev, t.term.Modes())
	if len(b) > 0 {
		_, _ = t.sess.Write(b)
	}
}

// reportsMouseDrag сообщает, что протяжку нужно отправлять ПРОГРАММЕ
// (SPEC I7: движение с битом 32) — отчёт включён, программа его
// запросила именно для движения и Shift не «перекрывает» мышь.
func (t *Terminal) reportsMouseDrag() bool {
	if !t.cfg.MouseReporting || t.mods.Shift {
		return false
	}
	switch t.term.Modes().MouseMode {
	case vt.MouseDrag, vt.MouseAny:
		return true
	}
	return false
}

// resetProgramDrag сбрасывает состояние протяжки для программы (новое
// нажатие/отпускание): прореживание по клетке и выбор оси — на каждый жест.
func (t *Terminal) resetProgramDrag() {
	t.dragCellValid = false
	t.dragAxis = 0
	t.dragAccX, t.dragAccY = 0, 0
	t.dragWheelPx = 0
}

// programDragged отправляет протяжку программе: движение (бит 32) с
// прореживанием по клетке или, при DragToWheel и преимущественно
// вертикальном жесте, — КОЛЕСО 64/65 (SPEC I14, SPEC-TOUCH T3).
func (t *Terminal) programDragged(ev *fyne.DragEvent) {
	dx, dy := float64(ev.Dragged.DX), float64(ev.Dragged.DY)
	if t.cfg.DragToWheel {
		t.dragAccX += dx
		t.dragAccY += dy
		if t.dragAxis == 0 {
			if math.Hypot(t.dragAccX, t.dragAccY) < dragToWheelSlop {
				return
			}
			if math.Abs(t.dragAccY) >= math.Abs(t.dragAccX) {
				t.dragAxis = 1
			} else {
				t.dragAxis = 2
			}
		}
		if t.dragAxis == 1 {
			t.dragWheelPx += dy
			h := t.cellH
			if h <= 0 {
				h = 1
			}
			steps := int(t.dragWheelPx / h)
			if steps == 0 {
				return
			}
			t.dragWheelPx -= float64(steps) * h
			button := 64 // вверх: палец вниз показывает ранние строки
			if steps < 0 {
				button, steps = 65, -steps
			}
			x, y := t.pointToCell(ev.Position)
			for i := 0; i < steps; i++ {
				t.sendMouse(MouseEvent{X: x, Y: y, Button: button})
			}
			return
		}
	}
	x, y := t.pointToCell(ev.Position)
	if t.dragCellValid && t.dragCellX == x && t.dragCellY == y {
		return // прореживание: не чаще одного события на клетку
	}
	t.dragCellX, t.dragCellY, t.dragCellValid = x, y, true
	t.sendMouse(MouseEvent{X: x, Y: y,
		Button: buttonCode(desktop.MouseButtonPrimary), Motion: true})
}

// wantsContextMenu сообщает, что правая кнопка должна открыть меню, а не
// уйти программе (SPEC U1).
//
// Shift - «перекрытие» отчёта мыши, как в xterm/vte: меню доступно даже
// программе, которая захватила мышь (mc, vim). Обычная правая кнопка
// открывает меню только тогда, когда программа отчёт мыши не включает:
// иначе она нужна самой программе.
func (t *Terminal) wantsContextMenu(ev *desktop.MouseEvent) bool {
	if ev.Button != desktop.MouseButtonSecondary || t.cfg.ContextMenu == nil {
		return false
	}
	if ev.Modifier&fyne.KeyModifierShift != 0 {
		return true
	}
	modes := t.term.Modes()
	return modes.MouseMode == vt.MouseOff || !t.cfg.MouseReporting
}

// MouseDown реализует desktop.Mouseable.
func (t *Terminal) MouseDown(ev *desktop.MouseEvent) {
	// Фокус от нажатия ЛКМ (SPEC U4, Config.FocusOnPointer): плитка
	// становится активной сразу, даже если жест станет выделением
	// протяжкой - так работают GNOME Terminal и Windows Terminal. Для
	// бегунка полосы прокрутки это тоже верно: жест относится к плите.
	if ev.Button == desktop.MouseButtonPrimary && t.cfg.FocusOnPointer {
		t.requestFocus()
	}
	// Полоса прокрутки (SPEC W12): нажатие на неё начинает перетаскивание
	// бегунка, а не выделение и не событие программе.
	if ev.Button == desktop.MouseButtonPrimary && t.scrollbarHit(ev.Position) {
		t.barDrag = true
		t.scrollbarDragTo(float32(ev.Position.Y))
		return
	}
	if t.wantsContextMenu(ev) {
		t.cfg.ContextMenu(t, fyne.PointEvent{Position: ev.Position})
		return
	}
	// Ctrl+клик: гиперссылка/путь (TERM-03, SPEC U1). Клик по ссылке
	// имеет приоритет над выделением; обработчик решает, открывать ли
	// URL (ctty спрашивает подтверждение, SEC-08).
	if ev.Button == desktop.MouseButtonPrimary && t.cfg.LinkClick != nil &&
		ev.Modifier&fyne.KeyModifierControl != 0 {
		x, y := t.pointToCell(ev.Position)
		if t.cfg.LinkClick(x, y) {
			return
		}
	}
	if t.reportsMouse(ev) {
		// Баг 0240: одиночный клик без Shift снимает выделение, как в
		// xterm/VTE, даже если мышь захвачена программой (vim/mc):
		// иначе старое выделение «не гасло» и его нельзя было сбросить.
		if ev.Button == desktop.MouseButtonPrimary && t.sel.active &&
			ev.Modifier&fyne.KeyModifierShift == 0 {
			t.ClearSelection()
		}
		t.resetProgramDrag()
		x, y := t.pointToCell(ev.Position)
		button := buttonCode(ev.Button)
		t.sendMouse(MouseEvent{X: x, Y: y, Button: button})
		return
	}
	// Shift+click расширяет УЖЕ начатое выделение до клика (как в
	// xterm/VTE); Shift также перекрывает mouse reporting выше.
	if ev.Button == desktop.MouseButtonPrimary && t.shiftDown(ev) &&
		t.sel.active {
		t.sel.grain = grainChar
		t.sel.end = t.posAt(ev.Position)
		t.sel.dragging = true
		t.refresh()
		return
	}
	// Прямоугольное выделение: Ctrl+drag (VTE/GNOME) и Alt+drag
	// (Windows Terminal). При захвате мыши программой без Shift событие
	// уже ушло ей выше - локальное выделение требует Shift (как xterm).
	if ev.Button == desktop.MouseButtonPrimary &&
		ev.Modifier&(fyne.KeyModifierControl|fyne.KeyModifierAlt) != 0 {
		pos := t.posAt(ev.Position)
		t.sel = selection{active: true, start: pos, end: pos,
			dragging: true, grain: grainBlock, anchor: pos}
		t.refresh()
		return
	}
	// Средняя кнопка вставляет PRIMARY - как в xterm/vte (SPEC I6).
	if ev.Button == desktop.MouseButtonTertiary {
		t.pastePrimary()
		return
	}
	if ev.Button != desktop.MouseButtonPrimary {
		return
	}
	// Мобильное представление: протяжка ЛКМ/пальцем ЛИСТАЕТ ИСТОРИЮ, а
	// не выделяет текст (как в Termux, SPEC-MOBILE M11a). Стоит после
	// отчёта мыши (программа получает жест, как и колесо), полосы
	// прокрутки, Shift+клика и Ctrl/Alt-блока: физическая клавиатура и
	// бегунок продолжают работать как раньше.
	if t.cfg.TouchScroll {
		// Режим выделения (SPEC-TOUCH §5): нажатие на ручку тянет
		// ТОЛЬКО её границу, остальное - обычный жест.
		if k := t.touchSelectionHit(ev.Position); k != handleNone {
			t.stopTouchFling()
			t.cancelLongPress()
			t.selHandle = k
			t.pressPos = ev.Position
			t.pressMoved = false
			t.selExtend = false
			t.longPressDone = true
			return
		}
		// Новое касание «ловит» содержимое: инерция останавливается
		// (SPEC-TOUCH T3.5). Одновременно взводится ожидание длинного
		// нажатия (выделение слова, SPEC-TOUCH T4.1).
		t.stopTouchFling()
		t.touchDrag = true
		t.touchAcc = 0
		t.touchPos = ev.Position
		t.touchVel.Reset()
		t.selExtend = false
		t.armLongPress(ev.Position)
		return
	}
	// Нажатие сразу после двойного клика в той же точке - начало
	// ПРОТЯЖКИ, расширяющей выделение по словам (баг 0146): выделение
	// слова сохраняется, дальше движется целыми словами.
	if t.continuesTap(ev.Position) && t.sel.active &&
		t.sel.grain != grainChar {
		t.sel.dragging = true
		t.sel.start, t.sel.end = t.grainSpan(t.sel.anchor,
			t.posAt(ev.Position), t.sel.grain)
		t.refresh()
		return
	}
	pos := t.posAt(ev.Position)
	t.sel = selection{active: true, start: pos, end: pos,
		dragging: true, grain: grainChar, anchor: pos}
	t.refresh()
}

// MouseUp реализует desktop.Mouseable.
func (t *Terminal) MouseUp(ev *desktop.MouseEvent) {
	if t.barDrag {
		t.barDrag = false
		t.showScrollbar()
		t.refresh()
		return
	}
	// Режим выделения пальцем (SPEC-TOUCH §5): отпускание ручки или
	// удержания показывает меню действий.
	if t.selHandle != handleNone {
		t.selHandle = handleNone
		t.cancelLongPress()
		t.showTouchSelectionMenu()
		return
	}
	// Жест пальцем (TouchScroll): короткое касание - тап/меню, длинное -
	// выделение; протяжка завершается в DragEnd (инерция).
	if t.touchDrag {
		wasMoved := t.pressMoved
		t.cancelLongPress()
		if !wasMoved {
			t.touchDrag = false
			t.touchAcc = 0
			t.touchVel.Reset()
			if t.longPressDone && t.selMode {
				t.showTouchSelectionMenu()
			}
		}
		return
	}
	if ev.Button == desktop.MouseButtonSecondary && t.cfg.ContextMenu != nil {
		// Правая кнопка уже обработана в MouseDown (меню или событие
		// программе): отпускание ей не нужно.
		return
	}
	t.resetProgramDrag()
	if t.reportsMouse(ev) {
		x, y := t.pointToCell(ev.Position)
		t.sendMouse(MouseEvent{X: x, Y: y, Button: buttonCode(ev.Button), Release: true})
		return
	}
	if ev.Button != desktop.MouseButtonPrimary || !t.sel.dragging {
		return
	}
	t.sel.dragging = false
	if t.sel.start == t.sel.end {
		t.sel.active = false
	}
	t.copyOnSelectNow()
	t.refresh()
}

// MouseMoved реализует desktop.Hoverable: движение мыши без нажатия.
func (t *Terminal) MouseMoved(ev *desktop.MouseEvent) {
	// Наведение на правый край показывает полосу в режиме auto: иначе
	// пользователь без колеса не догадается, что она есть (SPEC W12).
	// Проверяем ЗОНУ, а не видимую полосу (баг 0040).
	if t.cfg.Scrollbar == ScrollbarAuto && t.scrollbarZone(ev.Position) {
		t.showScrollbar()
		t.refresh()
	}
	modes := t.term.Modes()
	if modes.MouseMode != vt.MouseAny || !t.reportsMouse(ev) {
		return
	}
	x, y := t.pointToCell(ev.Position)
	t.sendMouse(MouseEvent{X: x, Y: y, Button: 3, Motion: true})
}

// MouseIn реализует desktop.Hoverable.
func (t *Terminal) MouseIn(*desktop.MouseEvent) {}

// MouseOut реализует desktop.Hoverable.
func (t *Terminal) MouseOut() {}

// Dragged реализует fyne.Draggable: перетаскивание бегунка полосы,
// прокрутка истории пальцем (TouchScroll) или выделение мышью с
// автопрокруткой.
func (t *Terminal) Dragged(ev *fyne.DragEvent) {
	if t.barDrag {
		t.scrollbarDragTo(float32(ev.Position.Y))
		return
	}
	// Режим выделения пальцем: ручка или протяжка после удержания.
	if t.selHandle != handleNone {
		t.moveHandle(t.selHandle, ev.Position)
		t.markPressMoved(ev.Position)
		return
	}
	if t.touchDrag {
		t.markPressMoved(ev.Position)
		t.touchPos = ev.Position
		if t.selMode && t.sel.active {
			// Режим выделения: протяжка тянет границу, а не листает
			// (SPEC-TOUCH T4.3/T4.6). Прокрутка — после тапа вне
			// выделения (режим снимается).
			t.selExtend = true
			t.extendSelectionTo(ev.Position)
			return
		}
		t.dragScroll(ev.Dragged.DY, ev.Position)
		return
	}
	// Программа захватила мышь: протяжка уходит ей движением (SPEC I7)
	// или колесом (drag→wheel, SPEC I14).
	if t.reportsMouseDrag() {
		t.programDragged(ev)
		return
	}
	if !t.sel.dragging {
		return
	}
	// Автопрокрутка при выходе за пределы виджета.
	if ev.Position.Y < 0 {
		t.ScrollBy(1)
	} else if ev.Position.Y > t.Size().Height {
		t.ScrollBy(-1)
	}
	pos := t.posAt(ev.Position)
	if t.sel.grain == grainChar || t.sel.grain == grainBlock {
		t.sel.end = pos
	} else {
		// Протяжка после двойного/тройного клика расширяет выделение
		// ЦЕЛЫМИ словами/строками (баг 0146, как в xterm/vte).
		t.sel.start, t.sel.end = t.grainSpan(t.sel.anchor, pos, t.sel.grain)
	}
	t.refresh()
}

// DragEnd реализует fyne.Draggable.
func (t *Terminal) DragEnd() {
	t.resetProgramDrag()
	if t.touchDrag {
		t.touchDrag = false
		t.touchAcc = 0
		t.cancelLongPress()
		extend := t.selExtend
		t.selExtend = false
		if extend || (t.longPressDone && t.selMode) {
			// Выделение пальцем: меню, без инерции.
			t.showTouchSelectionMenu()
			return
		}
		t.startTouchFling()
		return
	}
	if !t.sel.dragging {
		return
	}
	t.sel.dragging = false
	t.copyOnSelectNow()
	t.refresh()
}

// dragScroll превращает движение пальца на dy пикселей в прокрутку
// (Config.TouchScroll, как в Termux/Android).
//
// Знак - «контент следует за пальцем»: палец вниз (dy > 0) показывает
// более ранние строки, то есть история листается ВПЕРЁД (ScrollBy > 0).
// Шаг - высота строки терминала; дробный остаток переносится в
// следующее событие, поэтому медленный жест не теряется (SPEC-MOBILE
// M11.3/M11.9).
func (t *Terminal) dragScroll(dy float32, pos fyne.Position) {
	d := float64(dy)
	if math.IsNaN(d) || math.IsInf(d, 0) {
		return
	}
	h := t.cellH
	if h <= 0 {
		return
	}
	t.touchAcc += d
	t.touchVel.Add(0, dy, time.Now())
	lines := int(t.touchAcc / h)
	if lines == 0 {
		return
	}
	t.touchAcc -= float64(lines) * h
	t.scrollLines(lines, pos)
}

// stopTouchFling останавливает инерцию прокрутки (новое касание, смена
// размера, закрытие листа).
func (t *Terminal) stopTouchFling() {
	if t.touchAnim != nil {
		t.touchAnim.Stop()
		t.touchAnim = nil
	}
}

// startTouchFling продолжает прокрутку после отрыва пальца (SPEC-TOUCH T3).
//
// Скорость берётся из оценки движения пальца (fynetouch.Velocity);
// смещение за время t — fynetouch.FlingOffset (экспонента с tau=250 мс),
// шаг по строкам — как у протяжки. Инерция останавливается новым
// касанием, краем истории и концом анимации; в alt-screen её нет —
// отправляется не больше двух шагов колеса/стрелок, чтобы vim/mc не
// получили лавину событий (SPEC-TOUCH T3.4).
func (t *Terminal) startTouchFling() {
	_, vy := t.touchVel.Vector()
	t.touchVel.Reset()
	if vy == 0 {
		return
	}
	if t.term.Modes().AltScreen {
		steps := 1
		if math.Abs(vy) >= 1 {
			steps = 2
		}
		for i := 0; i < steps; i++ {
			t.scrollLines(signOf(vy), t.touchPos)
		}
		return
	}
	dur := fynetouch.FlingDuration(0, vy)
	if dur <= 0 {
		return
	}
	h := t.cellH
	if h <= 0 {
		return
	}
	t.stopTouchFling()
	var prev float64 // пикселей уже применено
	var anim *fyne.Animation
	anim = fyne.NewAnimation(dur, func(p float32) {
		elapsed := time.Duration(float64(dur) * float64(p))
		total := fynetouch.FlingOffset(vy, elapsed)
		dx := total - prev
		prev = total
		if dx != 0 {
			t.touchAcc += dx
			lines := int(t.touchAcc / h)
			if lines != 0 {
				t.touchAcc -= float64(lines) * h
				t.scrollLines(lines, t.touchPos)
			}
		}
		// Край истории или конец анимации: дальше не двигаемся.
		if p >= 1 || t.scrollOff == 0 ||
			t.scrollOff == t.term.ScrollbackLen() {
			anim.Stop()
			if t.touchAnim == anim {
				t.touchAnim = nil
			}
		}
	})
	anim.Curve = fyne.AnimationLinear
	t.touchAnim = anim
	anim.Start()
}

// signOf возвращает +1/-1 по знаку скорости (0 - +1).
func signOf(v float64) int {
	if v < 0 {
		return -1
	}
	return 1
}

// scrollLines листает на lines строк (положительное - в историю).
//
// На обычном экране это scrollback; в альтернативном его нет, поэтому
// жест уходит программе как колесо (64/65 при включённом отчёте мыши) или
// стрелками вверх/вниз - так делают терминалы xterm (SPEC-MOBILE M11.6).
func (t *Terminal) scrollLines(lines int, pos fyne.Position) {
	if lines == 0 {
		return
	}
	n := lines
	if n < 0 {
		n = -n
	}
	if t.term.Modes().AltScreen {
		if t.cfg.MouseReporting && t.term.Modes().MouseMode != vt.MouseOff {
			button := 65 // вниз (новые строки)
			if lines > 0 {
				button = 64 // вверх (ранние строки)
			}
			x, y := t.pointToCell(pos)
			for i := 0; i < n; i++ {
				t.sendMouse(MouseEvent{X: x, Y: y, Button: button})
			}
			return
		}
		seq := []byte("\x1b[B")
		if lines > 0 {
			seq = []byte("\x1b[A")
		}
		if t.sess == nil {
			return
		}
		for i := 0; i < n; i++ {
			_, _ = t.sess.Write(seq)
		}
		return
	}
	t.ScrollBy(lines)
}

// doubleTapWindow - окно, в котором второй клик считается двойным (как
// у драйвера Fyne по умолчанию).
const doubleTapWindow = 400 * time.Millisecond

// doubleTapSlop - допустимое смещение между кликами двойного щелчка.
const doubleTapSlop = 4.0

// Tapped реализует fyne.Tappable: клик передаёт терминалу фокус, второй
// клик в том же месте выделяет слово, третий - строку (SPEC I5).
//
// Fyne НЕ фокусирует Focusable-виджет по клику автоматически. Без этого
// клик по второй ПЛИТКЕ не делал её активной, и клавиатурный ввод
// продолжал уходить в первую (баг 2026.11.20: «ввод при двух плитках не
// работает»). В Tiles.FocusGained -> SetOnFocus -> Tiles.Select.
//
// Двойной клик распознаётся ЗДЕСЬ, а не через fyne.DoubleTappable:
// драйвер Fyne, увидев DoubleTappable, откладывает одиночный клик до
// истечения окна двойного клика, и выбор плитки кликом запаздывал на
// 300-500 мс (замечание пользователя 2026.11.20). Так фокус ставится
// сразу, а выделение слова/строки - по второму/третьему клику (баг 0146).
func (t *Terminal) Tapped(ev *fyne.PointEvent) {
	// После блочного выделения (Ctrl/Alt+drag) Fyne всё равно присылает
	// Tapped: не заменяем прямоугольник словом/строкой. Фокус плитки при
	// этом всё равно нужен (он ставится ниже) - поэтому не return.
	// Мобильное представление: тап по выделению/ручке показывает меню
	// действий, тап вне - выходит из режима выделения (SPEC-TOUCH T4.6).
	if t.cfg.TouchScroll && t.selMode {
		t.tapTouchSelection(ev.Position)
	} else if !(t.sel.grain == grainBlock && t.sel.active) {
		switch t.nextTap(ev) {
		case 1:
			// Мобильное представление: одиночный тап снимает выделение
			// (как в Termux/Android). В обычном режиме выделение снимает
			// MouseDown - новый жест начинается с нуля.
			if t.cfg.TouchScroll && t.sel.active {
				t.sel.active = false
				t.refresh()
			}
		case 2:
			t.selectWord(ev)
			if t.cfg.TouchScroll {
				t.selMode = true
				t.notifySelection(true)
			}
		case 3:
			t.selectLine(ev)
			if t.cfg.TouchScroll {
				t.selMode = true
				t.notifySelection(true)
			}
		}
	}
	// Фокус ставится и при двойном клике: плитка должна стать активной.
	t.requestFocus()
}

// requestFocus просит у канваса фокус клавиатуры для терминала.
//
// Fyne НЕ фокусирует Focusable-виджет по клику автоматически, поэтому
// фокус запрашивается явно: из Tapped (клик), а при Config.FocusOnPointer -
// ещё из MouseDown и Scrolled (SPEC U4): плитка становится активной от
// нажатия ЛКМ, выделения протяжкой и колеса, как в GNOME/Windows Terminal.
// Для уже сфокусированного терминала вызов ничего не делает.
func (t *Terminal) requestFocus() {
	app := fyne.CurrentApp()
	if app == nil {
		return
	}
	if c := app.Driver().CanvasForObject(t); c != nil &&
		c.Focused() != fyne.Focusable(t) {
		c.Focus(t)
	}
}

// nextTap считает клики подряд в одной точке: 1 - одиночный, 2 - двойной,
// 3 - тройной. После тройного серия завершается (следующий клик снова
// одиночный), как в xterm/vte.
func (t *Terminal) nextTap(ev *fyne.PointEvent) int {
	if ev == nil {
		return 0
	}
	n := 1
	if !t.lastTap.IsZero() && time.Since(t.lastTap) <= doubleTapWindow &&
		t.tapNear(ev.Position) {
		n = t.taps + 1
	}
	t.lastTap, t.lastTapPos = time.Now(), ev.Position
	t.taps = n
	if n >= 3 {
		// Серия кликов завершена: следующий клик - одиночный. Точка и
		// время последнего клика сохраняются: нажатие-протяжка сразу
		// после тройного клика расширяет выделение целыми строками.
		t.taps = 0
	}
	return n
}

// tapNear сообщает, что точка p попадает в допуск последнего клика.
func (t *Terminal) tapNear(p fyne.Position) bool {
	return absF(float64(p.X-t.lastTapPos.X)) <= doubleTapSlop &&
		absF(float64(p.Y-t.lastTapPos.Y)) <= doubleTapSlop
}

// continuesTap сообщает, что нажатие ПРОДОЛЖАЕТ выделение, начатое
// двойным/тройным кликом в той же точке: это начало протяжки по словам
// или строкам (баг 0146).
func (t *Terminal) continuesTap(p fyne.Position) bool {
	return !t.lastTap.IsZero() &&
		time.Since(t.lastTap) <= doubleTapWindow && t.tapNear(p)
}

// selectWord выделяет слово под позицией клика (двойной клик).
func (t *Terminal) selectWord(ev *fyne.PointEvent) {
	if ev == nil {
		return
	}
	if t.reportsMouse(nil) {
		return
	}
	pos := t.posAt(ev.Position)
	start, end := t.wordAt(pos)
	t.applySelection(pos, start, end, grainWord)
}

// selectLine выделяет строку под позицией клика (тройной клик, SPEC I5).
func (t *Terminal) selectLine(ev *fyne.PointEvent) {
	if ev == nil {
		return
	}
	if t.reportsMouse(nil) {
		return
	}
	pos := t.posAt(ev.Position)
	start, end := t.lineAt(pos)
	t.applySelection(pos, start, end, grainLine)
}

// copyOnSelectTarget разбирает режим copy-on-select: (primary, clipboard).
// Явный CopyOnSelectTarget перекрывает устаревший bool; auto/"" оставляет
// решение за bool; неизвестное значение трактуется как off (fail-closed).
func (t *Terminal) copyOnSelectTarget() (primary, clipboard bool) {
	switch strings.ToLower(strings.TrimSpace(t.cfg.CopyOnSelectTarget)) {
	case "off":
		return false, false
	case "primary":
		return true, false
	case "clipboard":
		return false, true
	case "both":
		return true, true
	case "", "auto":
		return t.cfg.CopyOnSelect, false
	}
	return false, false
}

// copyOnSelectNow копирует выделение в выбранные режимом буферы.
func (t *Terminal) copyOnSelectNow() {
	primary, clipboard := t.copyOnSelectTarget()
	if !primary && !clipboard {
		return
	}
	text := t.SelectionText()
	if text == "" {
		return
	}
	if primary {
		setPrimary(text)
	}
	if clipboard {
		setClipboard(text)
	}
}

// applySelection устанавливает выделение заданного зерна и (если включено)
// копирует его в выбранные copy-on-select буферы.
func (t *Terminal) applySelection(anchor, start, end int,
	grain selectionGrain) {
	t.sel = selection{active: true, start: start, end: end,
		grain: grain, anchor: anchor}
	t.copyOnSelectNow()
	t.refresh()
}

// grainSpan возвращает границы выделения от anchor до pos по зерну:
// для слов/строк это ОБЪЕДИНЕНИЕ целых слов/строк (протяжка после
// двойного/тройного клика, баг 0146).
func (t *Terminal) grainSpan(anchor, pos int, grain selectionGrain) (int, int) {
	if grain == grainChar {
		if anchor <= pos {
			return anchor, pos
		}
		return pos, anchor
	}
	as, ae := t.grainRange(anchor, grain)
	ps, pe := t.grainRange(pos, grain)
	if ps <= as {
		return ps, ae
	}
	return as, pe
}

// grainRange расширяет позицию до границ зерна (слово или строка).
func (t *Terminal) grainRange(pos int, grain selectionGrain) (int, int) {
	switch grain {
	case grainWord:
		return t.wordAt(pos)
	case grainLine:
		return t.lineAt(pos)
	}
	return pos, pos
}

// lineAt возвращает границы строки вокруг позиции pos.
func (t *Terminal) lineAt(pos int) (start, end int) {
	cols, _ := t.term.Size()
	line := pos / cols
	return line * cols, (line+1)*cols - 1
}

// absF возвращает абсолютное значение float64.
func absF(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// wordAt возвращает границы слова вокруг позиции pos.
func (t *Terminal) wordAt(pos int) (start, end int) {
	cols, _ := t.term.Size()
	line := pos / cols
	isWord := func(p int) bool {
		if p/cols != line {
			return false
		}
		c, ok := t.cellByAbsolute(p)
		if !ok || c.R == 0 {
			return false
		}
		return !strings.ContainsRune(t.cfg.WordSeparators, c.R)
	}
	start, end = pos, pos
	for start > line*cols && isWord(start-1) {
		start--
	}
	for end < (line+1)*cols-1 && isWord(end+1) {
		end++
	}
	return start, end
}

// cellByAbsolute возвращает клетку по абсолютной позиции.
func (t *Terminal) cellByAbsolute(pos int) (vt.Cell, bool) {
	cols, _ := t.term.Size()
	line := pos / cols
	col := pos % cols
	histLen := t.term.ScrollbackLen()
	if line >= histLen+t.rows {
		return vt.Cell{}, false
	}
	if line < histLen {
		return t.term.HistoryCell(col, line)
	}
	return t.term.Cell(col, line-histLen), true
}

// buttonCode переводит кнопку Fyne в код xterm.
func buttonCode(b desktop.MouseButton) int {
	switch b {
	case desktop.MouseButtonPrimary:
		return 0
	case desktop.MouseButtonSecondary:
		return 2
	case desktop.MouseButtonTertiary:
		return 1
	}
	return 0
}

// EOF: "input.go"
