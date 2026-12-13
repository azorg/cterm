// File: "binding.go"

package fyneterm

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
)

// Binding - одно сочетание клавиш: клавиша и модификаторы.
//
// Сочетания задаются строками в конфигурации ("Ctrl+Shift+C",
// "Shift+PageUp", "Ctrl+plus", "F11") и разбираются ParseBinding.
type Binding struct {
	// Key - клавиша Fyne (fyne.KeyC, fyne.KeyPageUp, ...).
	Key fyne.KeyName

	// Mods - модификаторы (Ctrl/Alt/Shift).
	Mods Modifiers
}

// ErrBadBinding - строка сочетания не разбирается.
var ErrBadBinding = fmt.Errorf("fyneterm: bad key binding")

// keyAliases - имена клавиш, которые принимаются в конфигурации.
//
// Для букв и цифр имена совпадают с Fyne ("c", "1"), но в конфигурации
// удобнее писать "C" - регистр нормализуется.
var keyAliases = map[string]fyne.KeyName{
	"enter":        fyne.KeyReturn,
	"return":       fyne.KeyReturn,
	"tab":          fyne.KeyTab,
	"esc":          fyne.KeyEscape,
	"escape":       fyne.KeyEscape,
	"space":        fyne.KeySpace,
	"backspace":    fyne.KeyBackspace,
	"delete":       fyne.KeyDelete,
	"del":          fyne.KeyDelete,
	"insert":       fyne.KeyInsert,
	"ins":          fyne.KeyInsert,
	"home":         fyne.KeyHome,
	"end":          fyne.KeyEnd,
	"pageup":       fyne.KeyPageUp,
	"pgup":         fyne.KeyPageUp,
	"pagedown":     fyne.KeyPageDown,
	"pgdown":       fyne.KeyPageDown,
	"pgdn":         fyne.KeyPageDown,
	"up":           fyne.KeyUp,
	"down":         fyne.KeyDown,
	"left":         fyne.KeyLeft,
	"right":        fyne.KeyRight,
	"plus":         fyne.KeyEqual, // "+" на большинстве раскладок = Shift+'='
	"equal":        fyne.KeyEqual,
	"minus":        fyne.KeyMinus,
	"comma":        fyne.KeyComma,
	"period":       fyne.KeyPeriod,
	"slash":        fyne.KeySlash,
	"backslash":    fyne.KeyBackslash,
	"semicolon":    fyne.KeySemicolon,
	"colon":        fyne.KeySemicolon,
	"apostrophe":   fyne.KeyApostrophe,
	"leftbracket":  fyne.KeyLeftBracket,
	"rightbracket": fyne.KeyRightBracket,
	"grave":        fyne.KeyBackTick,
	"backtick":     fyne.KeyBackTick,
}

// init добавляет в таблицу алиасов F1..F12 и цифры.
func init() {
	fkeys := []fyne.KeyName{
		fyne.KeyF1, fyne.KeyF2, fyne.KeyF3, fyne.KeyF4, fyne.KeyF5,
		fyne.KeyF6, fyne.KeyF7, fyne.KeyF8, fyne.KeyF9, fyne.KeyF10,
		fyne.KeyF11, fyne.KeyF12,
	}
	for i, k := range fkeys {
		keyAliases[fmt.Sprintf("f%d", i+1)] = k
	}
	digits := []fyne.KeyName{
		fyne.Key0, fyne.Key1, fyne.Key2, fyne.Key3, fyne.Key4,
		fyne.Key5, fyne.Key6, fyne.Key7, fyne.Key8, fyne.Key9,
	}
	for i, k := range digits {
		keyAliases[fmt.Sprintf("%d", i)] = k
	}
}

// ParseBinding разбирает строку сочетания: "Ctrl+Shift+C", "Shift+PageUp",
// "Ctrl+plus", "Ctrl+=", "F11".
//
// Регистр имён модификаторов не важен; допускаются синонимы Control/Ctrl,
// Meta/Alt, Option/Alt, Super/Win/Cmd/Command.
func ParseBinding(s string) (Binding, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return Binding{}, fmt.Errorf("%w: empty", ErrBadBinding)
	}
	parts := strings.Split(s, "+")
	var mods Modifiers
	keyName := ""
	for i, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		switch strings.ToLower(p) {
		case "ctrl", "control", "ctl":
			mods.Ctrl = true
			continue
		case "alt", "meta", "option", "opt":
			mods.Alt = true
			continue
		case "shift":
			mods.Shift = true
			continue
		case "super", "win", "cmd", "command":
			// Win - имя клавиши на PC, Command - на macOS; в Fyne и
			// конфигурации каноническое имя - Super.
			mods.Super = true
			continue
		}
		// Последний непустой элемент - клавиша.
		keyName = p
		if i != len(parts)-1 && i < len(parts)-1 {
			// Клавиша в середине: значит, запись вида "Ctrl+C+Shift",
			// что мы не поддерживаем (только модификаторы впереди).
			return Binding{}, fmt.Errorf("%w: %q: key must be last", ErrBadBinding, s)
		}
	}
	if keyName == "" {
		return Binding{}, fmt.Errorf("%w: %q: no key", ErrBadBinding, s)
	}
	key, ok := resolveKeyName(keyName)
	if !ok {
		return Binding{}, fmt.Errorf("%w: %q: unknown key %q", ErrBadBinding, s, keyName)
	}
	// ":" - это Shift+";": в конфигурации пишут и "Ctrl+Shift+;", и
	// "Ctrl+Shift+colon"; физически клавиша всегда с Shift.
	if keyName == ":" || strings.EqualFold(keyName, "colon") {
		mods.Shift = true
	}
	// "plus" требует Shift на большинстве раскладок, но мы принимаем и
	// Ctrl+= (без Shift): обе формы дают один и тот же KeyEqual.
	return Binding{Key: key, Mods: mods}, nil
}

// NewBinding собирает сочетание из клавиши и модификаторов.
//
// Нужно записи сочетания НАЖАТИЕМ (окно настроек, SPEC U2 п.7): виджет
// ловит клавишу и модификаторы, а в конфигурации сочетание должно выглядеть
// так же, как набранное руками. Поэтому результат проверяется обратным
// разбором: если строка не разбирается (клавиши нет в таблице имён), это
// не привязка, а ошибка.
//
// Отвергаются: пустая клавиша, сами модификаторы (Ctrl/Alt/Shift) и
// служебные клавиши без имени в конфигурации.
func NewBinding(key fyne.KeyName, mods Modifiers) (Binding, error) {
	if key == "" {
		return Binding{}, fmt.Errorf("%w: empty key", ErrBadBinding)
	}
	switch key {
	case desktop.KeyControlLeft, desktop.KeyControlRight,
		desktop.KeyAltLeft, desktop.KeyAltRight,
		desktop.KeyShiftLeft, desktop.KeyShiftRight,
		desktop.KeySuperLeft, desktop.KeySuperRight:
		return Binding{}, fmt.Errorf("%w: %q is a modifier", ErrBadBinding, key)
	}
	// Fyne может прислать ":" как отдельный rune; физически это
	// Shift+";". Канонический вид - KeySemicolon + Shift.
	if key == fyne.KeyName(":") {
		key, mods.Shift = fyne.KeySemicolon, true
	}
	b := Binding{Key: key, Mods: mods}
	if _, err := ParseBinding(b.String()); err != nil {
		return Binding{}, err
	}
	return b, nil
}

// resolveKeyName переводит имя клавиши в fyne.KeyName.
func resolveKeyName(name string) (fyne.KeyName, bool) {
	if name == ":" {
		return fyne.KeySemicolon, true
	}
	lower := strings.ToLower(name)
	if k, ok := keyAliases[lower]; ok {
		return k, true
	}
	// Одиночный ASCII-символ: буква или знак. Fyne использует для букв
	// ИМЯ В ВЕРХНЕМ РЕГИСТРЕ (fyne.KeyA == "A"), поэтому нормализуем.
	if len(name) == 1 && name[0] < 0x80 {
		c := name[0]
		if c >= 'a' && c <= 'z' {
			c = c - 'a' + 'A'
		}
		return fyne.KeyName(string(rune(c))), true
	}
	return "", false
}

// String возвращает каноническое представление сочетания.
func (b Binding) String() string {
	var parts []string
	if b.Mods.Ctrl {
		parts = append(parts, "Ctrl")
	}
	if b.Mods.Alt {
		parts = append(parts, "Alt")
	}
	if b.Mods.Shift {
		parts = append(parts, "Shift")
	}
	if b.Mods.Super {
		parts = append(parts, "Super")
	}
	parts = append(parts, keyDisplayName(b.Key))
	return strings.Join(parts, "+")
}

// keyDisplayName возвращает человекочитаемое имя клавиши.
func keyDisplayName(k fyne.KeyName) string {
	name := string(k)
	switch k {
	case fyne.KeyReturn:
		return "Enter"
	case fyne.KeyEscape:
		return "Esc"
	case fyne.KeyPageUp:
		return "PageUp"
	case fyne.KeyPageDown:
		return "PageDown"
	case fyne.KeyEqual:
		return "Equal"
	}
	if len(name) == 1 {
		return strings.ToUpper(name)
	}
	return name
}

// shortcut превращает сочетание в shortcut Fyne (для ShortcutHandler).
//
// "plus" (KeyEqual) регистрируется в двух формах - с Shift и без, потому
// что в конфигурации пишут и "Ctrl+plus", и "Ctrl+=".
func (b Binding) shortcut() *desktop.CustomShortcut {
	mod := fyne.KeyModifier(0)
	if b.Mods.Ctrl {
		mod |= fyne.KeyModifierControl
	}
	if b.Mods.Alt {
		mod |= fyne.KeyModifierAlt
	}
	if b.Mods.Shift {
		mod |= fyne.KeyModifierShift
	}
	if b.Mods.Super {
		mod |= fyne.KeyModifierSuper
	}
	return &desktop.CustomShortcut{KeyName: b.Key, Modifier: mod}
}

// Matches сообщает, что событие клавиши соответствует сочетанию.
func (b Binding) Matches(key fyne.KeyName, mods Modifiers) bool {
	if b.Key != key {
		return false
	}
	if b.Mods.Ctrl != mods.Ctrl || b.Mods.Alt != mods.Alt ||
		b.Mods.Super != mods.Super {
		return false
	}
	// Для "+" (KeyEqual) Shift не обязателен: Ctrl++ и Ctrl+= - одно и то же.
	if b.Key == fyne.KeyEqual {
		return true
	}
	return b.Mods.Shift == mods.Shift
}

type Keybindings struct {
	// ZoomIn - увеличить шрифт (по умолчанию Ctrl+plus, Ctrl+equal,
	// Ctrl+Shift+equal).
	ZoomIn []Binding

	// ZoomOut - уменьшить шрифт (Ctrl+minus).
	ZoomOut []Binding

	// ZoomReset - вернуть размер шрифта из конфигурации (Ctrl+0).
	ZoomReset []Binding

	// FullScreen - переключить полноэкранный режим (F11).
	FullScreen []Binding

	// OpacityUp - сделать фон менее прозрачным (Ctrl+Shift+period).
	OpacityUp []Binding

	// OpacityDown - сделать фон прозрачнее (Ctrl+Shift+comma).
	OpacityDown []Binding

	// OpacityReset - вернуть прозрачность, с которой терминал запущен
	// (Ctrl+Shift+;).
	OpacityReset []Binding

	// Copy - скопировать выделение в CLIPBOARD и PRIMARY (Ctrl+Shift+C).
	Copy []Binding

	// Paste - вставить из CLIPBOARD (Ctrl+Shift+V).
	Paste []Binding

	// SelectAll - выделить экран и историю (Ctrl+Shift+A).
	SelectAll []Binding

	// Clear - очистить экран и историю (Ctrl+Shift+K).
	Clear []Binding

	// ScrollLineUp - история вверх на одну СТРОКУ (Shift+Up).
	ScrollLineUp []Binding
	// ScrollLineDown - история вниз на одну СТРОКУ (Shift+Down).
	ScrollLineDown []Binding
	// ScrollUp - прокрутить историю вверх на страницу (Shift+PageUp).
	ScrollUp []Binding

	// ScrollDown - прокрутить историю вниз на страницу (Shift+PageDown).
	ScrollDown []Binding

	// ScrollTop - перейти к началу истории (Shift+Home).
	ScrollTop []Binding

	// ScrollBottom - вернуться к «живому» экрану (Shift+End).
	ScrollBottom []Binding

	// Layout-действия (SPEC U4/L5): раскладка tabs<->tiles, сплиты,
	// зум и перемещение фокуса. Применяет приложение (Tiles), поэтому
	// виджет их сам не обрабатывает.
	LayoutTile        []Binding
	LayoutSplitH      []Binding
	LayoutSplitV      []Binding
	LayoutZoom        []Binding
	LayoutCycle       []Binding
	LayoutResizeLeft  []Binding
	LayoutResizeRight []Binding
	LayoutResizeUp    []Binding
	LayoutResizeDown  []Binding
	LayoutFocusLeft   []Binding
	LayoutFocusRight  []Binding
	LayoutFocusUp     []Binding
	LayoutFocusDown   []Binding
	LayoutEqualize    []Binding
}

// isZero сообщает, что ни одно действие не привязано.
func (k Keybindings) isZero() bool {
	return len(k.ZoomIn) == 0 && len(k.ZoomOut) == 0 && len(k.ZoomReset) == 0 &&
		len(k.FullScreen) == 0 && len(k.OpacityUp) == 0 &&
		len(k.OpacityDown) == 0 && len(k.OpacityReset) == 0 &&
		len(k.Copy) == 0 && len(k.Paste) == 0 && len(k.SelectAll) == 0 &&
		len(k.Clear) == 0 && len(k.ScrollUp) == 0 && len(k.ScrollDown) == 0 &&
		len(k.ScrollLineUp) == 0 && len(k.ScrollLineDown) == 0 &&
		len(k.ScrollTop) == 0 && len(k.ScrollBottom) == 0 &&
		len(k.LayoutTile) == 0 && len(k.LayoutSplitH) == 0 &&
		len(k.LayoutSplitV) == 0 && len(k.LayoutZoom) == 0 &&
		len(k.LayoutFocusLeft) == 0 && len(k.LayoutFocusRight) == 0 &&
		len(k.LayoutCycle) == 0 &&
		len(k.LayoutResizeLeft) == 0 && len(k.LayoutResizeRight) == 0 &&
		len(k.LayoutResizeUp) == 0 && len(k.LayoutResizeDown) == 0 &&
		len(k.LayoutFocusUp) == 0 && len(k.LayoutFocusDown) == 0 &&
		len(k.LayoutEqualize) == 0
}

// ParseBindings разбирает список строк сочетаний (для конфигурации).
// Пустые строки пропускаются; ошибка содержит исходную строку.
func ParseBindings(list []string) ([]Binding, error) {
	out := make([]Binding, 0, len(list))
	for _, s := range list {
		if s == "" {
			continue
		}
		b, err := ParseBinding(s)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, nil
}

// DefaultKeybindings возвращает сочетания по умолчанию - такие же, как в
// привычных Linux-терминалах.
//
// Источник умолчаний - DefaultActions (registry.go): одно описание действия
// на всех потребителей (горячие клавиши, контекстное меню, окно настроек -
// SPEC U1-U2).
func DefaultKeybindings() Keybindings {
	defaults := make(map[ActionID][]Binding)
	for _, a := range DefaultActions() {
		defaults[a.ID] = a.Defaults
	}
	return Keybindings{
		ZoomIn:         defaults[ActionZoomIn],
		ZoomOut:        defaults[ActionZoomOut],
		ZoomReset:      defaults[ActionZoomReset],
		FullScreen:     defaults[ActionFullScreen],
		OpacityUp:      defaults[ActionOpacityUp],
		OpacityDown:    defaults[ActionOpacityDown],
		OpacityReset:   defaults[ActionOpacityReset],
		Copy:           defaults[ActionCopy],
		Paste:          defaults[ActionPaste],
		SelectAll:      defaults[ActionSelectAll],
		Clear:          defaults[ActionClear],
		ScrollLineUp:   defaults[ActionScrollLineUp],
		ScrollLineDown: defaults[ActionScrollLineDown],
		ScrollUp:       defaults[ActionScrollUp],
		ScrollDown:     defaults[ActionScrollDown],
		ScrollTop:      defaults[ActionScrollTop],
		ScrollBottom:   defaults[ActionScrollBottom],
	}
}

// String возвращает сочетания через запятую (для --showconf и логов).
func (k Keybindings) String() string {
	names := []string{"zoom-in", "zoom-out", "zoom-reset", "fullscreen",
		"opacity-up", "opacity-down", "opacity-reset", "copy", "paste",
		"select-all", "clear", "scroll-up", "scroll-down", "scroll-line-up",
		"scroll-line-down", "scroll-top",
		"scroll-bottom"}
	lists := [][]Binding{k.ZoomIn, k.ZoomOut, k.ZoomReset, k.FullScreen,
		k.OpacityUp, k.OpacityDown, k.OpacityReset, k.Copy, k.Paste,
		k.SelectAll, k.Clear, k.ScrollUp, k.ScrollDown,
		k.ScrollLineUp, k.ScrollLineDown, k.ScrollTop,
		k.ScrollBottom}
	var out []string
	for i, name := range names {
		if len(lists[i]) == 0 {
			continue
		}
		var items []string
		for _, b := range lists[i] {
			items = append(items, b.String())
		}
		out = append(out, name+"="+strings.Join(items, ","))
	}
	return strings.Join(out, " ")
}

// EOF: "binding.go"
