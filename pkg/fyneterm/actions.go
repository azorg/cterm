// File: "actions.go"

package fyneterm

import (
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
)

// DefaultFontSize - размер шрифта по умолчанию, пункты.
const DefaultFontSize = 14

// Пределы и шаг масштаба шрифта (SPEC I10).
const (
	// ZoomStep - шаг изменения размера шрифта (≈10%).
	ZoomStep = 1.1
	// MinFontSize - минимальный размер шрифта в пунктах.
	MinFontSize = 6.0
	// MaxFontSize - максимальный размер шрифта в пунктах.
	MaxFontSize = 72.0
)

// Пределы масштаба всего интерфейса (SPEC W2c).
const (
	// MinUIScale - минимальный масштаб UI (0.1).
	MinUIScale = 0.1
	// MaxUIScale - максимальный масштаб UI (10).
	MaxUIScale = 10.0
)

// Пределы и шаг псевдопрозрачности (SPEC W7).
const (
	// OpacityStep - шаг изменения прозрачности горячими клавишами (5%).
	OpacityStep = 0.05
	// MinOpacity - минимальная непрозрачность фона: 0 - фон полностью
	// прозрачный (видна только подложка/обои), 1 - непрозрачный.
	//
	// Шкала в интерфейсе - проценты непрозрачности 0..100% с шагом 5%.
	MinOpacity = 0.0
	// MaxOpacity - непрозрачный фон.
	MaxOpacity = 1.0
)

// OpacityIncrease делает фон менее прозрачным на один шаг (SPEC W7).
// Возвращает false, если уже непрозрачный.
func (t *Terminal) OpacityIncrease() bool { return t.opacityTo(t.Opacity() + OpacityStep) }

// OpacityDecrease делает фон прозрачнее на один шаг.
func (t *Terminal) OpacityDecrease() bool { return t.opacityTo(t.Opacity() - OpacityStep) }

// OpacityReset возвращает прозрачность, с которой терминал запущен
// (значение из флагов или файла состояния окна).
func (t *Terminal) OpacityReset() bool { return t.opacityTo(t.baseOpacity) }

// Opacity возвращает действующую псевдопрозрачность фона (1.0 -
// непрозрачный).
func (t *Terminal) Opacity() float64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	// 0 - допустимое значение (полностью прозрачный фон), если задано
	// явно; «не задано» (нулевая конфигурация) - непрозрачный фон.
	if t.cfg.Opacity <= 0 && !t.cfg.OpacitySet {
		return 1
	}
	return clampOpacity(t.cfg.Opacity)
}

// clampOpacity приводит прозрачность к диапазону 0..1.
func clampOpacity(v float64) float64 {
	if v < MinOpacity {
		return MinOpacity
	}
	if v > MaxOpacity {
		return MaxOpacity
	}
	return v
}

// opacityTo устанавливает прозрачность v с ограничениями и показывает
// плашку с новым значением (как при смене размера шрифта, SPEC W10).
func (t *Terminal) opacityTo(v float64) bool {
	if v < MinOpacity {
		v = MinOpacity
	}
	if v > MaxOpacity {
		v = MaxOpacity
	}
	// Округляем до 0.01: иначе серия нажатий даёт 0.7999999 и т.п.
	v = math.Round(v*100) / 100
	if math.Abs(v-t.Opacity()) < 0.001 {
		return false
	}
	t.SetOpacity(v)
	t.showHint(formatTransparency(v), formatGrid(t.cols, t.rows),
		t.cfg.FontHintDelay)
	if cb := t.cfg.OnOpacityChange; cb != nil {
		cb(v)
	}
	if t.log != nil {
		t.log.Debug("terminal opacity changed", "opacity", v)
	}
	return true
}

// ShowTransparencyHint показывает плашку с действующей прозрачностью
// (SPEC W10).
//
// Приложение меняет псевдопрозрачность сразу у ВСЕХ листов (фон окна
// общий), поэтому плашку показывает только активный лист - так же, как у
// глобального размера шрифта. Без этого вызова плашка прозрачности исчезла
// при переходе на общий обработчик (регресс 2026.11.20).
func (t *Terminal) ShowTransparencyHint(v float64) {
	t.showHint(formatTransparency(v), formatGrid(t.cols, t.rows),
		t.cfg.FontHintDelay)
}

// ZoomIn увеличивает шрифт на один шаг. Возвращает false, если достигнут
// предел (или шрифт не удалось перезагрузить).
func (t *Terminal) ZoomIn() bool { return t.zoomTo(t.currentFontSize() * ZoomStep) }

// ZoomOut уменьшает шрифт на один шаг.
func (t *Terminal) ZoomOut() bool { return t.zoomTo(t.currentFontSize() / ZoomStep) }

// ZoomReset возвращает размер шрифта из конфигурации (font.size).
//
// Базовый размер запоминается при создании виджета и при явном вызове
// SetFont, поэтому серия ZoomIn/ZoomOut всегда сбрасывается к исходному.
func (t *Terminal) ZoomReset() bool {
	want := t.baseFont.Size
	if want <= 0 {
		want = 14
	}
	return t.zoomTo(want)
}

// currentFontSize возвращает действующий размер шрифта в пунктах.
func (t *Terminal) currentFontSize() float64 {
	size := t.cfg.Font.Size
	if size <= 0 {
		size = 14
	}
	return size
}

// zoomTo устанавливает размер шрифта size пунктов с ограничениями.
//
// Изменение метрик клетки меняет число колонок и строк, поэтому сетка
// пересчитывается, а программе уходит новый размер (SIGWINCH) - так
// ведут себя и традиционные терминалы.
func (t *Terminal) zoomTo(size float64) bool {
	if size < MinFontSize {
		size = MinFontSize
	}
	if size > MaxFontSize {
		size = MaxFontSize
	}
	if math.Abs(size-t.currentFontSize()) < 0.01 {
		return false
	}
	cfg := t.baseFont
	cfg.Size = size
	cfg.Zoom = 1
	if err := t.applyFont(cfg); err != nil {
		return false
	}
	return true
}

// modsFromFyne переводит модификаторы Fyne в Modifiers.
func modsFromFyne(m fyne.KeyModifier) Modifiers {
	return Modifiers{
		Ctrl:  m&fyne.KeyModifierControl != 0,
		Alt:   m&fyne.KeyModifierAlt != 0,
		Shift: m&fyne.KeyModifierShift != 0,
		Super: m&fyne.KeyModifierSuper != 0,
	}
}

// runShortcutBinding выполняет действие, привязанное к сочетанию Fyne.
// Возвращает true, если сочетание поглощено терминалом (SPEC U1-U2:
// реестр действий - единый источник хоткеев, меню и настроек).
func (t *Terminal) runShortcutBinding(sc *desktop.CustomShortcut) bool {
	if t.actions == nil {
		return false
	}
	return t.actions.DispatchShortcut(sc)
}

// runKeyBinding выполняет действие для нажатия без модификаторов или с
// теми, которые Fyne передаёт как TypedKey (например, Shift+PageUp).
func (t *Terminal) runKeyBinding(key fyne.KeyName, mods Modifiers) bool {
	if t.actions == nil {
		return false
	}
	return t.actions.Dispatch(key, mods)
}

// Actions возвращает реестр действий терминала: в нём встроенные действия
// (с обработчиками этого виджета) и добавленные приложением (вкладки,
// настройки). Меню и окно настроек работают с ним (SPEC U1-U2).
func (t *Terminal) Actions() *Registry {
	if t.actions == nil {
		t.actions = defaultRegistry(t)
	}
	return t.actions
}

// EOF: "actions.go"
