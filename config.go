// File: "config.go"

package cterm

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"github.com/azorg/cterm/pkg/fynelayout"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/tabtitle"
	"github.com/azorg/cterm/pkg/vt"
	"github.com/azorg/xlog"
)

// AppName - имя приложения (и префикс переменных окружения).
const AppName = ProgName

// Config - конфигурация cterm: окно, шрифт, тема, терминал.
//
// Источники значений (по убыванию приоритета): флаги командной строки,
// переменные окружения CTERM_*, файл конфигурации (YAML/JSON), значения
// по умолчанию (DefaultConfig). Позиция окна в файле конфигурации
// намеренно отсутствует: она задаётся только флагами (--geometry/--position)
// или CTERM_POSITION, потому что конфиг переносим между машинами и
// мониторами, а координаты - нет.
type Config struct {
	Window   WindowConfig   `yaml:"window" json:"window"`
	State    StateConfig    `yaml:"state,omitempty" json:"state,omitempty"`
	Tabs     TabsConfig     `yaml:"tabs,omitempty" json:"tabs,omitempty"`
	Font     FontConfig     `yaml:"font" json:"font"`
	Theme    ThemeConfig    `yaml:"theme" json:"theme"`
	Terminal TerminalConfig `yaml:"terminal" json:"terminal"`

	// Log - журнал приложения (SPEC Q8): уровень, файл, формат, ротация.
	Log LogConfig `yaml:"log,omitempty" json:"log,omitempty"`

	// Keybindings - горячие клавиши (SPEC I9). Не заданная секция
	// означает значения по умолчанию; явно пустой список отключает
	// действие.
	Keybindings KeybindingsConfig `yaml:"keybindings,omitempty" json:"keybindings,omitempty"`

	// Layout - раскладка окон: вкладки (по умолчанию) или плитки
	// (SPEC U4/L1-L10, план 0057).
	Layout LayoutConfig `yaml:"layout,omitempty" json:"layout,omitempty"`

	// UI - масштаб всего интерфейса (SPEC W2c): кнопки, меню, подписи,
	// диалоги и экранная клавиатура растут/уменьшаются вместе с
	// терминальным шрифтом. Диапазон 0.1..10, умолчание 1.
	UI UIConfig `yaml:"ui,omitempty" json:"ui,omitempty"`

	// Mobile - мобильное («планшетное») представление (SPEC-MOBILE):
	// полноэкранное окно, встроенная клавиатура, ориентация портрет/альбом.
	// Флаг --mobile; умолчание - выключено (обычный десктоп).
	Mobile bool `yaml:"mobile,omitempty" json:"mobile,omitempty"`

	// MobileFullScreen - вместе с Mobile открыть окно во весь экран без
	// рамки (планшет/киоск). Отдельно от Mobile: на обычном десктопе
	// --mobile не должен «распахивать» окно (SPEC-MOBILE M2.1a).
	MobileFullScreen bool `yaml:"mobile-fullscreen,omitempty" json:"mobile-fullscreen,omitempty"`

	// MobileOrientation - ориентация мобильного представления:
	// "auto" (умолчание), "portrait" или "landscape".
	MobileOrientation string `yaml:"mobile-orientation,omitempty" json:"mobile-orientation,omitempty"`

	// OSK - экранная клавиатура (для Aurora и киосков, где системной нет).
	// По умолчанию выключена; включается флагом --osk или CTERM_OSK=1.
	OSK bool `yaml:"osk,omitempty" json:"osk,omitempty"`

	// OSKFullScreen - открыть окно на весь экран вместе с --osk:
	// клавиатура оказывается у НИЖНЕГО края экрана (в Wayland клиент не
	// может задать позицию окна, поэтому иначе она «висит» в середине).
	OSKFullScreen bool `yaml:"osk-fullscreen,omitempty" json:"osk-fullscreen,omitempty"`

	// OSKOrientation - ориентация раскладки OSK (R30): "auto" (по окну,
	// умолчание), "portrait" или "landscape". Флаги --osk-portrait /
	// --osk-landscape задают принудительно.
	OSKOrientation string `yaml:"osk-orientation,omitempty" json:"osk-orientation,omitempty"`

	// OSKLayout - список кодов раскладок через запятую ("ru,en"). Пусто -
	// выбирать по локали (LC_ALL/LC_CTYPE/LANG), английская всегда (R25/R27).
	OSKLayout string `yaml:"osk-layout,omitempty" json:"osk-layout,omitempty"`

	// OSKMode - геометрия клавиатуры (R34): portrait-full (умолчание),
	// portrait-compact, landscape-full, landscape-compact.
	OSKMode string `yaml:"osk-mode,omitempty" json:"osk-mode,omitempty"`
}

// UIConfig - масштаб интерфейса (SPEC W2c).
type UIConfig struct {
	// Scale - масштаб всего UI: 0.1..10, умолчание 1.0.
	Scale float64 `yaml:"scale,omitempty" json:"scale,omitempty"`
}

// Режимы раскладки окон (SPEC U4/L1).
const (
	// LayoutTabs - классические вкладки (по умолчанию).
	LayoutTabs = "tabs"
	// LayoutTiles - тайловый режим (плитки).
	LayoutTiles = "tiles"
)

// LayoutConfig - секция layout конфигурации (SPEC U4).
//
// Режим не теряет терминалы при переключении (L1): меняется только
// представление, у каждого leaf остаётся свой движок и pty.
type LayoutConfig struct {
	// Mode - tabs (по умолчанию) или tiles.
	Mode string `yaml:"mode,omitempty" json:"mode,omitempty"`

	// Preset - сетка по умолчанию для режима плиток (1x1, 2x1, 2x2,
	// 3x2, ...; пусто - одна плитка).
	Preset string `yaml:"preset,omitempty" json:"preset,omitempty"`

	// MinCols/MinRows - минимум клеток на плитку (SPEC U4/L4).
	MinCols int `yaml:"min-cols,omitempty" json:"min-cols,omitempty"`
	MinRows int `yaml:"min-rows,omitempty" json:"min-rows,omitempty"`

	// Drag - разрешить перетаскивание плитки за ручку (Q4). nil - да.
	Drag *bool `yaml:"drag,omitempty" json:"drag,omitempty"`

	// PaneNumbers - рисовать порядковые номера плиток в правом нижнем
	// углу («рукописный» знак, SPEC U9). nil - ВКЛЮЧЕНО (умолчание): в
	// конфигурации хранится признак ОТКЛЮЧЕНИЯ (false). При одном
	// терминале номера не рисуются независимо от значения.
	PaneNumbers *bool `yaml:"pane-numbers,omitempty" json:"pane-numbers,omitempty"`

	// FocusOnPointer - плитка становится активной от действия указателя:
	// нажатие ЛКМ (в т.ч. выделение протяжкой) и колесо над ней (SPEC
	// U4). nil - ВКЛЮЧЕНО (умолчание, как GNOME Terminal/Windows
	// Terminal): в конфигурации хранится признак ОТКЛЮЧЕНИЯ (false).
	// false - прежнее поведение: фокус ставит только клик (как tmux
	// mouse=on и Terminator). Ctrl+колесо (масштаб UI) фокус не меняет.
	FocusOnPointer *bool `yaml:"focus-on-pointer,omitempty" json:"focus-on-pointer,omitempty"`
}

// TilesMode сообщает, включён ли режим плиток.
func (l LayoutConfig) TilesMode() bool { return l.Mode == LayoutTiles }

// DragEnabled сообщает, разрешено ли перетаскивание плиток (nil - да).
func (l LayoutConfig) DragEnabled() bool { return l.Drag == nil || *l.Drag }

// OSC52Policy возвращает политику OSC 52: deny|ask|allow (SPEC S3).
// Незаданное значение выводится из устаревшего allow-osc52; всё
// неизвестное трактуется как deny (fail-closed).
func (t TerminalConfig) OSC52Policy() string {
	switch v := strings.ToLower(strings.TrimSpace(t.OSC52)); v {
	case "allow", "ask", "deny":
		return v
	}
	if boolValue(t.AllowOSC52, false) {
		return "allow"
	}
	return "deny"
}

// GraphicsPolicy возвращает нормализованную политику терминальной графики
// (SPEC IMG): all|off|sixel|iterm2|kitty или список через запятую.
// Пустое значение - all; неизвестное - off (fail-closed).
func (t TerminalConfig) GraphicsPolicy() string {
	m, ok := vt.ParseGraphicsMask(t.Graphics)
	if !ok {
		return "off"
	}
	return vt.MaskString(m)
}

// UnsafePasteMode возвращает режим небезопасной вставки (SPEC U8):
// "" и неизвестные значения трактуются как warn; допустимые значения
// проверяет Validate.
func (t TerminalConfig) UnsafePasteMode() string {
	switch v := strings.ToLower(strings.TrimSpace(t.UnsafePaste)); v {
	case "allow", "block":
		return v
	}
	return "warn"
}

// ScrollOnOutputEnabled сообщает, возвращаться ли к низу при выводе
// программы (U-7б): nil - выключено.
func (t TerminalConfig) ScrollOnOutputEnabled() bool {
	return t.ScrollOnOutput != nil && *t.ScrollOnOutput
}

// ScrollOnKeystrokeEnabled сообщает, возвращает ли ввод к приглашению
// (U-7б): nil - включено.
func (t TerminalConfig) ScrollOnKeystrokeEnabled() bool {
	return t.ScrollOnKeystroke == nil || *t.ScrollOnKeystroke
}

// PaneNumbersEnabled сообщает, рисовать ли номера плиток (SPEC U9):
// nil/true - да (умолчание), false - отключено пользователем.
func (l LayoutConfig) PaneNumbersEnabled() bool {
	return l.PaneNumbers == nil || *l.PaneNumbers
}

// FocusOnPointerEnabled сообщает, делает ли действие указателя плитку
// активной (SPEC U4): nil/true - да (умолчание: нажатие ЛКМ и колесо),
// false - только клик (tmux/Terminator).
func (l LayoutConfig) FocusOnPointerEnabled() bool {
	return l.FocusOnPointer == nil || *l.FocusOnPointer
}

// PresetName возвращает пресет для режима плиток ("" - 1x1).
func (l LayoutConfig) PresetName() string {
	if l.Preset != "" {
		return l.Preset
	}
	return "1x1"
}

// KeybindingsConfig - горячие клавиши терминала в конфигурации.
//
// Каждое поле - список строк вида "Ctrl+Shift+C", "Shift+PageUp",
// "Ctrl+plus", "F11" (разбор - fyneterm.ParseBinding). nil (поле не
// задано) означает «как по умолчанию»; пустой список - «не привязывать».
type KeybindingsConfig struct {
	// ZoomIn увеличивает шрифт (по умолчанию Ctrl+plus, Ctrl+equal,
	// Ctrl+Shift+equal).
	ZoomIn []string `yaml:"zoom-in,omitempty" json:"zoom-in,omitempty"`

	// ZoomOut уменьшает шрифт (Ctrl+minus).
	ZoomOut []string `yaml:"zoom-out,omitempty" json:"zoom-out,omitempty"`

	// ZoomReset возвращает размер шрифта из font.size (Ctrl+0).
	ZoomReset []string `yaml:"zoom-reset,omitempty" json:"zoom-reset,omitempty"`

	// FullScreen - переключить полноэкранный режим (F11).
	FullScreen []string `yaml:"fullscreen,omitempty" json:"fullscreen,omitempty"`

	// Settings - открыть окно настроек (Ctrl+comma).
	Settings []string `yaml:"settings,omitempty" json:"settings,omitempty"`

	// Help - открыть встроенное руководство пользователя (SPEC U11).
	Help []string `yaml:"help,omitempty" json:"help,omitempty"`

	// OSKToggle - включить/выключить экранную клавиатуру (SPEC-MOBILE).
	// Умолчание Ctrl+Alt+K: аналог Win+Ctrl+O в Windows; Super-сочетания
	// на Linux часто забирает оконный менеджер, поэтому Ctrl+Alt+K.
	OSKToggle []string `yaml:"osk-toggle,omitempty" json:"osk-toggle,omitempty"`

	// OSKKeysUp/Down/Reset - высота клавиш экранной клавиатуры
	// (Ctrl+Alt+= / Ctrl+Alt+- / Ctrl+Alt+0 по умолчанию).
	OSKKeysUp    []string `yaml:"osk-keys-up,omitempty" json:"osk-keys-up,omitempty"`
	OSKKeysDown  []string `yaml:"osk-keys-down,omitempty" json:"osk-keys-down,omitempty"`
	OSKKeysReset []string `yaml:"osk-keys-reset,omitempty" json:"osk-keys-reset,omitempty"`

	// MobileRotate - поворот мобильного представления (Ctrl+Shift+R).
	MobileRotate []string `yaml:"mobile-rotate,omitempty" json:"mobile-rotate,omitempty"`

	// TabNew - новая вкладка (Ctrl+Shift+T).
	TabNew []string `yaml:"tab-new,omitempty" json:"tab-new,omitempty"`

	// TabClose - закрыть вкладку (Ctrl+Shift+W).
	TabClose []string `yaml:"tab-close,omitempty" json:"tab-close,omitempty"`

	// TabNext - следующая вкладка (Ctrl+PageDown; на последней стоп,
	// переключение НЕ по кругу).
	TabNext []string `yaml:"tab-next,omitempty" json:"tab-next,omitempty"`

	// TabPrev - предыдущая вкладка (Ctrl+PageUp; на первой стоп,
	// переключение НЕ по кругу).
	TabPrev []string `yaml:"tab-prev,omitempty" json:"tab-prev,omitempty"`

	// TabLast - последняя вкладка/плитка (Super+0; Super - Win/Command).
	TabLast []string `yaml:"tab-last,omitempty" json:"tab-last,omitempty"`

	// TabMoveLeft - передвинуть активную вкладку влево на одну позицию
	// (Ctrl+Shift+PageUp; Ctrl+Shift+Left занят размером плиток).
	TabMoveLeft []string `yaml:"tab-move-left,omitempty" json:"tab-move-left,omitempty"`

	// TabMoveRight - передвинуть активную вкладку вправо на одну позицию
	// (Ctrl+Shift+PageDown; Ctrl+Shift+Right занят размером плиток).
	TabMoveRight []string `yaml:"tab-move-right,omitempty" json:"tab-move-right,omitempty"`

	// TabMoveFirst/TabMoveLast - в начало/конец
	// (Ctrl+Shift+Home, Ctrl+Shift+End).
	TabMoveFirst []string `yaml:"tab-move-first,omitempty" json:"tab-move-first,omitempty"`
	TabMoveLast  []string `yaml:"tab-move-last,omitempty" json:"tab-move-last,omitempty"`

	// TabMoveTo - на заданную позицию 1..10: позиция в списке - номер
	// (10-я - Ctrl+Alt+Shift+0: Ctrl+Alt+0 — сброс высоты клавиш,
	// Ctrl+Shift+0 — выравнивание плиток).
	// Одно действие на номер, чтобы каждое сочетание настраивалось в
	// редакторе клавиш (SPEC U3 п.6).
	TabMoveTo []string `yaml:"tab-move-to,omitempty" json:"tab-move-to,omitempty"`

	// LayoutTile - переключить раскладку tabs<->tiles (Ctrl+Shift+\).
	LayoutTile []string `yaml:"layout-tile,omitempty" json:"layout-tile,omitempty"`

	// LayoutSplitH - разбить активную плитку вправо (Ctrl+Shift+E).
	LayoutSplitH []string `yaml:"layout-split-h,omitempty" json:"layout-split-h,omitempty"`

	// LayoutSplitV - разбить активную плитку вниз (Ctrl+Shift+O).
	LayoutSplitV []string `yaml:"layout-split-v,omitempty" json:"layout-split-v,omitempty"`

	// LayoutCycle - переключить раскладку текущего числа плиток (по
	// кругу; любимая запоминается, SPEC U4/L11).
	LayoutCycle []string `yaml:"layout-cycle,omitempty" json:"layout-cycle,omitempty"`

	// LayoutResizeLeft/Right/Up/Down - размер активной плитки на одну
	// клетку (в режиме вкладок - размер ОКНА на одну клетку), SPEC U4/L12.
	LayoutResizeLeft  []string `yaml:"layout-resize-left,omitempty" json:"layout-resize-left,omitempty"`
	LayoutResizeRight []string `yaml:"layout-resize-right,omitempty" json:"layout-resize-right,omitempty"`
	LayoutResizeUp    []string `yaml:"layout-resize-up,omitempty" json:"layout-resize-up,omitempty"`
	LayoutResizeDown  []string `yaml:"layout-resize-down,omitempty" json:"layout-resize-down,omitempty"`

	// LayoutZoom - зум активной плитки (Ctrl+Shift+Z): плитка на всё окно.
	LayoutZoom []string `yaml:"layout-zoom,omitempty" json:"layout-zoom,omitempty"`

	// LayoutFocusLeft/Right/Up/Down - фокус по геометрии (Super+стрелки;
	// Super - Win в Windows, Command в macOS). Alt+стрелки остаются
	// программе: pi/vim/readline получают мета-последовательности.
	LayoutFocusLeft  []string `yaml:"layout-focus-left,omitempty" json:"layout-focus-left,omitempty"`
	LayoutFocusRight []string `yaml:"layout-focus-right,omitempty" json:"layout-focus-right,omitempty"`
	LayoutFocusUp    []string `yaml:"layout-focus-up,omitempty" json:"layout-focus-up,omitempty"`
	LayoutFocusDown  []string `yaml:"layout-focus-down,omitempty" json:"layout-focus-down,omitempty"`

	// LayoutEqualize - выровнять доли плиток (Ctrl+Shift+0).
	LayoutEqualize []string `yaml:"layout-equalize,omitempty" json:"layout-equalize,omitempty"`

	// TabSelect - сочетания выбора вкладки/плитки по номеру: позиция в
	// списке - номер (Super+1..Super+9; Alt+цифры уходят программе).
	TabSelect []string `yaml:"tab-select,omitempty" json:"tab-select,omitempty"`

	// OpacityUp - сделать фон менее прозрачным (Ctrl+Shift+period).
	OpacityUp []string `yaml:"opacity-up,omitempty" json:"opacity-up,omitempty"`

	// OpacityDown - сделать фон прозрачнее (Ctrl+Shift+comma).
	OpacityDown []string `yaml:"opacity-down,omitempty" json:"opacity-down,omitempty"`

	// OpacityReset - вернуть прозрачность, с которой терминал запущен
	// (Ctrl+Shift+; — рядом с Ctrl+Shift+,/.).
	OpacityReset []string `yaml:"opacity-reset,omitempty" json:"opacity-reset,omitempty"`

	// Copy - копировать выделение (Ctrl+Shift+C).
	Copy []string `yaml:"copy,omitempty" json:"copy,omitempty"`

	// Paste - вставить из CLIPBOARD (Ctrl+Shift+V).
	Paste []string `yaml:"paste,omitempty" json:"paste,omitempty"`

	// SelectAll - выделить всё (Ctrl+Shift+A).
	SelectAll []string `yaml:"select-all,omitempty" json:"select-all,omitempty"`

	// Clear - очистить экран и историю (Ctrl+Shift+K).
	Clear []string `yaml:"clear,omitempty" json:"clear,omitempty"`

	// ScrollLineUp - история вверх на ОДНУ СТРОКУ (Shift+Up), как в
	// стандартных эмуляторах терминала.
	ScrollLineUp []string `yaml:"scroll-line-up,omitempty" json:"scroll-line-up,omitempty"`

	// ScrollLineDown - история вниз на ОДНУ СТРОКУ (Shift+Down).
	ScrollLineDown []string `yaml:"scroll-line-down,omitempty" json:"scroll-line-down,omitempty"`

	// ScrollUp - история вверх СТРАНИЦЕЙ (Shift+PageUp).
	ScrollUp []string `yaml:"scroll-up,omitempty" json:"scroll-up,omitempty"`

	// ScrollDown - история вниз (Shift+PageDown).
	ScrollDown []string `yaml:"scroll-down,omitempty" json:"scroll-down,omitempty"`

	// ScrollTop - начало истории (Shift+Home).
	ScrollTop []string `yaml:"scroll-top,omitempty" json:"scroll-top,omitempty"`

	// ScrollBottom - к «живому» экрану (Shift+End).
	ScrollBottom []string `yaml:"scroll-bottom,omitempty" json:"scroll-bottom,omitempty"`
}

// DefaultKeybindingsConfig возвращает привязки по умолчанию (в виде
// строк конфигурации) - те же, что в привычных Linux-терминалах.
func DefaultKeybindingsConfig() KeybindingsConfig {
	def := fyneterm.DefaultKeybindings()
	fb := fynelayout.DefaultBindings()
	conv := func(list []fyneterm.Binding) []string {
		out := make([]string, 0, len(list))
		for _, b := range list {
			out = append(out, b.String())
		}
		return out
	}
	return KeybindingsConfig{
		ZoomIn:       conv(def.ZoomIn),
		ZoomOut:      conv(def.ZoomOut),
		ZoomReset:    conv(def.ZoomReset),
		FullScreen:   conv(def.FullScreen),
		Settings:     []string{"Ctrl+comma"},
		Help:         []string{"F1"},
		OSKToggle:    []string{"Ctrl+Alt+K"},
		OSKKeysUp:    []string{"Ctrl+Alt+plus"},
		OSKKeysDown:  []string{"Ctrl+Alt+minus"},
		OSKKeysReset: []string{"Ctrl+Alt+0"},
		MobileRotate: []string{"Ctrl+Shift+R"},
		TabNew:       fb.TabNew,
		TabClose:     fb.TabClose,
		TabNext:      fb.TabNext,
		TabPrev:      fb.TabPrev,
		TabLast:      fb.TabLast,
		TabMoveLeft:  fb.TabMoveLeft,
		TabMoveRight: fb.TabMoveRight,
		TabMoveFirst: fb.TabMoveFirst,
		TabMoveLast:  fb.TabMoveLast,
		TabMoveTo:    fb.TabMoveTo,
		LayoutTile:   fb.LayoutTile,
		// Сплиты: основные сочетания - как в terminator (Ctrl+Shift+E -
		// вправо, Ctrl+Shift+O - вниз); альтернативные - как в tilix
		// (Ctrl+Alt+стрелки). Оба варианта настраиваются и сохраняются в
		// cterm.yaml (keybindings.layout-split-h/-v).
		LayoutSplitH:      fb.LayoutSplitH,
		LayoutSplitV:      fb.LayoutSplitV,
		LayoutCycle:       fb.LayoutCycle,
		LayoutResizeLeft:  fb.LayoutResizeLeft,
		LayoutResizeRight: fb.LayoutResizeRight,
		LayoutResizeUp:    fb.LayoutResizeUp,
		LayoutResizeDown:  fb.LayoutResizeDown,
		LayoutZoom:        fb.LayoutZoom,
		LayoutFocusLeft:   fb.LayoutFocusLeft,
		LayoutFocusRight:  fb.LayoutFocusRight,
		LayoutFocusUp:     fb.LayoutFocusUp,
		LayoutFocusDown:   fb.LayoutFocusDown,
		LayoutEqualize:    fb.LayoutEqualize,
		ScrollLineUp:      []string{"Shift+Up"},
		ScrollLineDown:    []string{"Shift+Down"},
		TabSelect:         fb.TabSelect,
		OpacityUp:         conv(def.OpacityUp),
		OpacityDown:       conv(def.OpacityDown),
		OpacityReset:      conv(def.OpacityReset),
		Copy:              conv(def.Copy),
		Paste:             conv(def.Paste),
		SelectAll:         conv(def.SelectAll),
		Clear:             conv(def.Clear),
		ScrollUp:          conv(def.ScrollUp),
		ScrollDown:        conv(def.ScrollDown),
		ScrollTop:         conv(def.ScrollTop),
		ScrollBottom:      conv(def.ScrollBottom),
	}
}

// merge возвращает действующие привязки: заданные поля заменяют
// умолчания, незаданные (nil) остаются по умолчанию.
func (k KeybindingsConfig) merge() (fyneterm.Keybindings, error) {
	def := fyneterm.DefaultKeybindings()
	lb := fynelayout.DefaultBindings()
	parse := func(list []string) []fyneterm.Binding {
		b, _ := fyneterm.ParseBindings(list)
		return b
	}
	out := def
	items := []struct {
		dst *[]fyneterm.Binding
		src []string
		def []fyneterm.Binding
	}{
		{&out.ZoomIn, k.ZoomIn, def.ZoomIn},
		{&out.ZoomOut, k.ZoomOut, def.ZoomOut},
		{&out.ZoomReset, k.ZoomReset, def.ZoomReset},
		{&out.FullScreen, k.FullScreen, def.FullScreen},
		{&out.OpacityUp, k.OpacityUp, def.OpacityUp},
		{&out.OpacityDown, k.OpacityDown, def.OpacityDown},
		{&out.OpacityReset, k.OpacityReset, def.OpacityReset},
		{&out.Copy, k.Copy, def.Copy},
		{&out.Paste, k.Paste, def.Paste},
		{&out.SelectAll, k.SelectAll, def.SelectAll},
		{&out.Clear, k.Clear, def.Clear},
		{&out.ScrollLineUp, k.ScrollLineUp, def.ScrollLineUp},
		{&out.ScrollLineDown, k.ScrollLineDown, def.ScrollLineDown},
		{&out.ScrollUp, k.ScrollUp, def.ScrollUp},
		{&out.ScrollDown, k.ScrollDown, def.ScrollDown},
		{&out.ScrollTop, k.ScrollTop, def.ScrollTop},
		{&out.ScrollBottom, k.ScrollBottom, def.ScrollBottom},
		{&out.LayoutTile, k.LayoutTile, parse(lb.LayoutTile)},
		{&out.LayoutSplitH, k.LayoutSplitH, parse(lb.LayoutSplitH)},
		{&out.LayoutSplitV, k.LayoutSplitV, parse(lb.LayoutSplitV)},
		{&out.LayoutCycle, k.LayoutCycle, parse(lb.LayoutCycle)},
		{&out.LayoutResizeLeft, k.LayoutResizeLeft, parse(lb.LayoutResizeLeft)},
		{&out.LayoutResizeRight, k.LayoutResizeRight, parse(lb.LayoutResizeRight)},
		{&out.LayoutResizeUp, k.LayoutResizeUp, parse(lb.LayoutResizeUp)},
		{&out.LayoutResizeDown, k.LayoutResizeDown, parse(lb.LayoutResizeDown)},
		{&out.LayoutZoom, k.LayoutZoom, parse(lb.LayoutZoom)},
		{&out.LayoutFocusLeft, k.LayoutFocusLeft, parse(lb.LayoutFocusLeft)},
		{&out.LayoutFocusRight, k.LayoutFocusRight, parse(lb.LayoutFocusRight)},
		{&out.LayoutFocusUp, k.LayoutFocusUp, parse(lb.LayoutFocusUp)},
		{&out.LayoutFocusDown, k.LayoutFocusDown, parse(lb.LayoutFocusDown)},
		{&out.LayoutEqualize, k.LayoutEqualize, parse(lb.LayoutEqualize)},
	}
	for _, it := range items {
		if it.src == nil {
			*it.dst = it.def
			continue
		}
		list, err := fyneterm.ParseBindings(it.src)
		if err != nil {
			return fyneterm.Keybindings{}, err
		}
		*it.dst = list
	}
	return out, nil
}

// WindowConfig - параметры окна.
type WindowConfig struct {
	// Width, Height - размер окна в знаках (не в пикселях).
	Width  int `yaml:"width" json:"width"`
	Height int `yaml:"height" json:"height"`

	// Title - базовый заголовок окна (имя приложения). По умолчанию -
	// скромное "cterm" (требование пользователя 2026.11.28: «в заголовке
	// окна cterm сократить до скромного cterm»).
	Title string `yaml:"title" json:"title"`

	// TitleMode - как формируется заголовок окна (SPEC U9d):
	//   "app+program" (УМОЛЧАНИЕ) - «cterm - user@host: dir»:
	//      базовый заголовок + то, что сообщает программа (OSC 0/2) или
	//      foreground-процесс/каталог;
	//   "app"     - только базовый заголовок;
	//   "program" - только то, что сообщает программа.
	TitleMode string `yaml:"title-mode,omitempty" json:"title-mode,omitempty"`

	// Maximize - открыть окно развёрнутым.
	Maximize bool `yaml:"maximize" json:"maximize"`

	// FullScreen - открыть во весь экран.
	FullScreen bool `yaml:"fullscreen" json:"fullscreen"`

	// Role - роль окна для WM (X11); пустая - не задавать.
	Role string `yaml:"role,omitempty" json:"role,omitempty"`

	// Name - WM_CLASS/имя окна (по умолчанию "cterm").
	Name string `yaml:"name,omitempty" json:"name,omitempty"`

	// Icon - путь к иконке окна (png/svg); пустая - иконка по умолчанию.
	Icon string `yaml:"icon,omitempty" json:"icon,omitempty"`

	// Opacity - псевдопрозрачность фона: 1.0 - непрозрачный.
	//
	// В ФАЙЛЕ КОНФИГУРАЦИИ не хранится (SPEC W7): прозрачность - это
	// состояние рабочего места, как размер и позиция окна, и живёт в
	// файле состояния (~/.local/state/cterm/window.yaml). Старые
	// конфигурации с ключом window.opacity читаются как запасной
	// источник (legacyOpacity), чтобы настройка не потерялась.
	Opacity float64 `yaml:"-" json:"-"`

	// Wallpaper - источник подложки псевдопрозрачности (SPEC W7):
	//   "desktop" (УМОЛЧАНИЕ) - обои рабочего стола: в окне видна та
	//      часть фона, которая ПОД окном (без чужих окон);
	//   "file" / путь к файлу - заданная картинка, заполняет окно;
	//   "screen" - снимок экрана (в него попадают все видимые окна).
	// Псевдопрозрачность показывается только при window.opacity < 1: при
	// непрозрачном фоне рисуется цвет фона темы, картинка не грузится и
	// не рисуется. Старые значения совместимы: "" и "auto" - desktop,
	// "none" - без подложки, "snapshot" - screen.
	Wallpaper string `yaml:"wallpaper" json:"wallpaper"`

	// WallpaperBlur - радиус размытия подложки в пикселях (0 - без).
	WallpaperBlur int `yaml:"wallpaper-blur,omitempty" json:"wallpaper-blur,omitempty"`

	// WallpaperDarken - затемнение подложки: 0 - без, 1 - чёрный фон.
	WallpaperDarken float64 `yaml:"wallpaper-darken,omitempty" json:"wallpaper-darken,omitempty"`

	// SnapToCells - подгонять размер окна до целых клеток, чтобы справа
	// и снизу не оставалось полос фона (SPEC W11). Указатель, чтобы
	// отличить «не задано» (nil - включено) от явного false.
	SnapToCells *bool `yaml:"snap-to-cells,omitempty" json:"snap-to-cells,omitempty"`

	// ResizeIndicator - показывать плашку с размером при изменении
	// размера окна (SPEC W9). Указатель, чтобы отличить «не задано»
	// (nil - включено) от явного false.
	ResizeIndicator *bool `yaml:"resize-indicator,omitempty" json:"resize-indicator,omitempty"`

	// ConfirmClose - спрашивать подтверждение, если при закрытии ОКНА в
	// какой-нибудь вкладке/плитке ещё работает процесс (SPEC U3 п.8).
	// Указатель: nil - спрашивать (безопасное нулевое значение, баг 0021),
	// явный false - закрывать окно без вопроса (тогда работает только
	// tabs.confirm-close - подтверждение одиночной вкладки).
	ConfirmClose *bool `yaml:"confirm-close,omitempty" json:"confirm-close,omitempty"`
}

// StateConfig - что сохраняется между запусками в файле состояния окна
// (SPEC C8).
//
// Указатели: nil - умолчание (сохранять), явный false - не сохранять.
// При выключенном признаке соответствующее значение не только не пишется,
// но и НЕ читается (иначе в файле осталось бы старое значение и
// «отключённая» настройка продолжала бы действовать).
type StateConfig struct {
	// SaveSize - сохранять размер окна в знаках.
	SaveSize *bool `yaml:"save-size,omitempty" json:"save-size,omitempty"`

	// SavePosition - сохранять позицию окна (Linux/X11).
	SavePosition *bool `yaml:"save-position,omitempty" json:"save-position,omitempty"`

	// SaveOpacity - сохранять псевдопрозрачность фона.
	SaveOpacity *bool `yaml:"save-opacity,omitempty" json:"save-opacity,omitempty"`

	// SaveFullScreen - сохранять признак полноэкранного режима.
	SaveFullScreen *bool `yaml:"save-fullscreen,omitempty" json:"save-fullscreen,omitempty"`

	// SaveFontSize - сохранять действующий размер шрифта, изменённый
	// горячими клавишами (Ctrl+plus/minus/0, SPEC I10): он общий для всех
	// вкладок и плиток и живёт в файле состояния, а не в cterm.yaml
	// (cterm.yaml font.size - базовый размер, с которого начинается работа).
	SaveFontSize *bool `yaml:"save-font-size,omitempty" json:"save-font-size,omitempty"`
}

// Enabled сообщает, разрешено ли сохранение признака (nil - да).
func Enabled(p *bool) bool {
	if p == nil {
		return true
	}
	return *p
}

// SaveSize сообщает, сохранять ли размер окна.
func (s StateConfig) SaveSizeEnabled() bool { return Enabled(s.SaveSize) }

// SavePositionEnabled сообщает, сохранять ли позицию окна.
func (s StateConfig) SavePositionEnabled() bool { return Enabled(s.SavePosition) }

// SaveOpacityEnabled сообщает, сохранять ли прозрачность.
func (s StateConfig) SaveOpacityEnabled() bool { return Enabled(s.SaveOpacity) }

// SaveFullScreenEnabled сообщает, сохранять ли полноэкранный режим.
func (s StateConfig) SaveFullScreenEnabled() bool {
	return Enabled(s.SaveFullScreen)
}

// SaveFontSizeEnabled сообщает, сохранять ли действующий размер шрифта.
func (s StateConfig) SaveFontSizeEnabled() bool {
	return Enabled(s.SaveFontSize)
}

// LogConfig - секция log: журнал приложения (SPEC Q8).
//
// Это подмножество github.com/azorg/xlog.Config: остальные параметры логгера
// (goid, sum, tint, rate-limit ...) настраиваются штатными флагами
// -log-* и переменными CTERM_LOG_*, если понадобятся - в конфигурацию
// добавляются отдельными ключами, а не «на всякий случай».
//
// Приоритет источников прежний (C2): флаги -log-* > CTERM_LOG_* >
// секция log: > умолчания xlog.
type LogConfig struct {
	// Level - уровень журнала: flood|trace|debug|info|notice|warn|error|
	// crit|silent (пусто - info). Меняется на ходу из окна настроек.
	Level string `yaml:"level,omitempty" json:"level,omitempty"`

	// File - файл журнала (пусто - только поток).
	File string `yaml:"file,omitempty" json:"file,omitempty"`

	// FileMode - права файла журнала в восьмеричной нотации (0640).
	FileMode string `yaml:"file-mode,omitempty" json:"file-mode,omitempty"`

	// Pipe - поток: stdout|stderr|null (по умолчанию stderr).
	//
	// null вместе с пустым File полностью отключает журнал.
	Pipe string `yaml:"pipe,omitempty" json:"pipe,omitempty"`

	// Format - формат: default|std|json|prod|logfmt|text|slog|tint|
	// tinted|human (пусто - tint).
	Format string `yaml:"format,omitempty" json:"format,omitempty"`

	// Rotate - ротация файла журнала (указатель: nil - выключена).
	Rotate *bool `yaml:"rotate,omitempty" json:"rotate,omitempty"`

	// RotateMaxSize - максимальный размер файла до ротации, МБ.
	RotateMaxSize int `yaml:"rotate-max-size,omitempty" json:"rotate-max-size,omitempty"`

	// RotateMaxBackups - сколько старых файлов хранить (0 - все).
	RotateMaxBackups int `yaml:"rotate-max-backups,omitempty" json:"rotate-max-backups,omitempty"`

	// RotateMaxAge - сколько дней хранить старые файлы (0 - не удалять).
	RotateMaxAge int `yaml:"rotate-max-age,omitempty" json:"rotate-max-age,omitempty"`
}

// Умолчания ротации журнала (SPEC Q8): те же числа, что у xlog, но
// заданные явно - в --mkconf и в окне настроек не должно быть нулей,
// которые ничего не значат.
const (
	// DefaultRotateMaxSize - размер файла журнала до ротации, МБ.
	DefaultRotateMaxSize = 10
	// DefaultRotateMaxBackups - сколько старых файлов хранить.
	DefaultRotateMaxBackups = 100
	// DefaultRotateMaxAge - сколько дней хранить старые файлы.
	DefaultRotateMaxAge = 10
)

// LogLevels - допустимые значения log.level (порядок - от самого
// подробного к молчанию).
func LogLevels() []string {
	return []string{"flood", "trace", "debug", "info", "notice", "warn",
		"error", "crit", "silent"}
}

// LogFormats - допустимые значения log.format.
func LogFormats() []string {
	return []string{"default", "std", "json", "prod", "logfmt", "text",
		"slog", "tint", "tinted", "human"}
}

// LogPipes - допустимые значения log.pipe.
func LogPipes() []string { return []string{"stdout", "stderr", "null"} }

// containsValue сообщает, есть ли строка в списке.
func containsValue(list []string, v string) bool {
	for _, item := range list {
		if item == v {
			return true
		}
	}
	return false
}

// RotateMaxSizeValue возвращает действующий размер файла до ротации
// (0 - умолчание DefaultRotateMaxSize).
func (l LogConfig) RotateMaxSizeValue() int {
	if l.RotateMaxSize > 0 {
		return l.RotateMaxSize
	}
	return DefaultRotateMaxSize
}

// RotateMaxBackupsValue возвращает действующее число старых файлов
// (0 - умолчание DefaultRotateMaxBackups).
func (l LogConfig) RotateMaxBackupsValue() int {
	if l.RotateMaxBackups > 0 {
		return l.RotateMaxBackups
	}
	return DefaultRotateMaxBackups
}

// RotateMaxAgeValue возвращает действующий срок хранения в днях
// (0 - умолчание DefaultRotateMaxAge).
func (l LogConfig) RotateMaxAgeValue() int {
	if l.RotateMaxAge > 0 {
		return l.RotateMaxAge
	}
	return DefaultRotateMaxAge
}

// RotateEnabled сообщает, включена ли ротация файла журнала.
//
// nil - как в xlog по умолчанию (включена): ротация нужна только при
// заданном log.file, и выключать её «по умолчанию» значило бы копить
// один растущий файл.
func (l LogConfig) RotateEnabled() bool { return boolValue(l.Rotate, true) }

// Apply записывает секцию в конфигурацию логгера xlog.
//
// Пустые значения не трогают умолчания xlog (уровень info, поток stderr,
// формат tint): так частично заданная секция работает предсказуемо.
func (l LogConfig) Apply(dst *xlog.Config) {
	if dst == nil {
		return
	}
	if l.Level != "" {
		dst.Level = l.Level
	}
	if l.Pipe != "" {
		dst.Pipe = l.Pipe
	}
	if l.File != "" {
		dst.File = expandHome(l.File)
	}
	if l.FileMode != "" {
		dst.FileMode = l.FileMode
	}
	if l.Format != "" {
		dst.Format = l.Format
	}
	if l.Rotate != nil {
		dst.Rotate.Enable = *l.Rotate
	}
	// Ротация задаётся явно: 0 в конфигурации означает умолчание
	// (10 МБ / 100 файлов / 10 дней), а не «выключено».
	dst.Rotate.MaxSize = l.RotateMaxSizeValue()
	dst.Rotate.MaxBackups = l.RotateMaxBackupsValue()
	dst.Rotate.MaxAge = l.RotateMaxAgeValue()
}

// Validate проверяет секцию log (fail-closed: опечатка в уровне или
// формате - ошибка конфигурации, а не тихое «как получится»).
func (l LogConfig) Validate() error {
	if l.Level != "" {
		if _, err := xlog.ParseLevel(l.Level); err != nil {
			return fmt.Errorf("%w: log.level %q: %v", ErrBadConfig, l.Level, err)
		}
	}
	if l.Pipe != "" && !containsValue(LogPipes(), strings.ToLower(l.Pipe)) {
		return fmt.Errorf("%w: log.pipe %q: want stdout, stderr or null",
			ErrBadConfig, l.Pipe)
	}
	if l.Format != "" && !containsValue(LogFormats(), strings.ToLower(l.Format)) {
		return fmt.Errorf("%w: log.format %q: want one of %s",
			ErrBadConfig, l.Format, strings.Join(LogFormats(), ", "))
	}
	if l.FileMode != "" {
		if _, err := strconv.ParseUint(l.FileMode, 8, 32); err != nil {
			return fmt.Errorf("%w: log.file-mode %q: want octal like 0640",
				ErrBadConfig, l.FileMode)
		}
	}
	for _, v := range []struct {
		name string
		val  int
	}{
		{"log.rotate-max-size", l.RotateMaxSize},
		{"log.rotate-max-backups", l.RotateMaxBackups},
		{"log.rotate-max-age", l.RotateMaxAge},
	} {
		if v.val < 0 {
			return fmt.Errorf("%w: %s must not be negative",
				ErrBadConfig, v.name)
		}
	}
	return nil
}

// DefaultTabsMin - со скольких вкладок панель вкладок занимает место
// в окне (SPEC U3 п.2).
const DefaultTabsMin = 2

// Положения панели вкладок в конфигурации (tabs.position).
const (
	// TabsTop - панель над терминалом (умолчание).
	TabsTop = "top"

	// TabsBottom - панель под терминалом.
	TabsBottom = "bottom"
)

// TabsConfig - поведение панели вкладок (SPEC U3 п.2).
//
// Сами вкладки (создание, закрытие, переключение) настраиваются
// привязками клавиш (секция keybindings), а здесь - только вид панели:
// когда она появляется, где стоит и насколько компактна.
type TabsConfig struct {
	// Min - со скольких вкладок показывать панель (1 - показывать
	// всегда, 2 - умолчание, пока сеанс один, панель не занимает
	// место).
	Min int `yaml:"min,omitempty" json:"min,omitempty"`

	// Position - положение панели: "top" (по умолчанию) или "bottom".
	Position string `yaml:"position,omitempty" json:"position,omitempty"`

	// Compact - компактная панель вкладок: меньше отступы, иконки и высота
	// панели; заголовок обрезан до 12 знаков, в ширину влезает больше
	// вкладок. КЕГЛЬ подписи тот же, что у шрифта терминала (баг 0122), и
	// кнопки закрытия/«+»/«⋯» остаются (баг 0121).
	Compact *bool `yaml:"compact,omitempty" json:"compact,omitempty"`

	// ConfirmClose - спрашивать подтверждение, если во вкладке ещё
	// работает процесс (SPEC U3 п.4). Указатель: nil - НЕ спрашивать
	// (умолчание изменено 2026.11.21: лишний вопрос при закрытии), явный
	// true - спрашивать.
	ConfirmClose *bool `yaml:"confirm-close,omitempty" json:"confirm-close,omitempty"`

	// TitleMode - что писать на вкладке/плитке (SPEC U3 п.7):
	//   "auto"    - по умолчанию: OSC 0/2 > имя foreground-процесса >
	//               имя рабочего каталога > «Tab N»;
	//   "osc"     - только заголовок программы (OSC 0/2);
	//   "program" - только имя foreground-процесса (htop, mc, bash);
	//   "cwd"     - только имя рабочего каталога (legacy-project, ~);
	//   "number"  - только номер вкладки («Tab N»).
	// Фиксированные режимы нужны планшету: в auto подпись меняется при
	// каждом cd и запуске программы, а вместе с ней ширина панели.
	// Переименование вкладки вручную (контекстное меню) важнее режима.
	// Пустое значение - auto (ключ появился в 2026.11.23).
	TitleMode string `yaml:"title-mode,omitempty" json:"title-mode,omitempty"`

	// TitleNumber - показывать номер вкладки в подписи («2 · htop»):
	// подсказка к навигации Super+1..9 и Ctrl+PageUp/Down. Указатель:
	// nil - ПОКАЗЫВАТЬ (умолчание с 2026.12.11, SPEC U3, решение 16.18:
	// номер - постоянная часть подписи, как в ctty); false - скрыть
	// (узкая панель, планшет); true - показать.
	TitleNumber *bool `yaml:"title-number,omitempty" json:"title-number,omitempty"`
}

// MinTabs возвращает порог показа панели вкладок (0 и меньше -
// умолчание DefaultTabsMin).
func (t TabsConfig) MinTabs() int {
	if t.Min <= 0 {
		return DefaultTabsMin
	}
	return t.Min
}

// BarPosition возвращает положение панели ("top" или "bottom").
//
// Неизвестное значение считается умолчанием: конфигурация с опечаткой
// отвергается Validate, а частично прочитанная не должна менять вид
// окна на неопределённый.
func (t TabsConfig) BarPosition() string {
	if t.Position == TabsBottom {
		return TabsBottom
	}
	return TabsTop
}

// CompactMode сообщает, включён ли компактный режим панели.
func (t TabsConfig) CompactMode() bool { return boolValue(t.Compact, false) }

// TitleModeValue возвращает разобранный режим подписи вкладок (SPEC U3
// п.7). Пустое и неизвестное значение - auto: конфигурацию с опечаткой
// отвергает Validate, а частично прочитанная не должна менять вид панели.
func (t TabsConfig) TitleModeValue() tabtitle.Mode {
	m, err := tabtitle.Parse(t.TitleMode)
	if err != nil {
		return tabtitle.Auto
	}
	return m
}

// TitleNumberEnabled сообщает, показывать ли номер вкладки в подписи
// (nil - показывать: умолчание с 2026.12.11, решение 16.18).
func (t TabsConfig) TitleNumberEnabled() bool {
	return boolValue(t.TitleNumber, true)
}

// ConfirmCloseMode сообщает, спрашивать ли подтверждение при закрытии
// вкладки с работающим процессом (nil - НЕ спрашивать, SPEC U3 п.4;
// умолчание изменено 2026.11.21).
func (t TabsConfig) ConfirmCloseMode() bool {
	return boolValue(t.ConfirmClose, false)
}

// ConfirmCloseMode сообщает, спрашивать ли подтверждение при закрытии
// ОКНА, в котором работают сессии (SPEC U3 п.8, баг 0021).
//
// Нулевое значение - СПРАШИВАТЬ: ключ появился после инцидента
// 2026.12.04 (закрытие окна убивало сессии без вопроса), а старая
// конфигурация без ключа обязана вести себя по-новому, безопасно.
// Подтверждение одиночной вкладки (tabs.confirm-close) не меняется.
func (w WindowConfig) ConfirmCloseMode() bool {
	return boolValue(w.ConfirmClose, true)
}

// FontConfig - параметры шрифта (см. fyneterm.FontConfig).
type FontConfig struct {
	Family string  `yaml:"family,omitempty" json:"family,omitempty"`
	File   string  `yaml:"file,omitempty" json:"file,omitempty"`
	Size   float64 `yaml:"size" json:"size"`
	// SyntheticBold - синтетическое жирное начертание (SPEC W2a):
	// auto (умолчание; только если нет настоящего Bold-файла) | on | off.
	SyntheticBold string `yaml:"synthetic-bold,omitempty" json:"synthetic-bold,omitempty"`

	// Style - базовое начертание обычного текста (SPEC W2a):
	// regular (умолчание) | bold | italic | bold-italic. Атрибуты
	// программы (SGR bold/italic) применяются поверх.
	Style       string  `yaml:"style,omitempty" json:"style,omitempty"`
	Zoom        float64 `yaml:"zoom" json:"zoom"`
	LineSpacing float64 `yaml:"line-spacing,omitempty" json:"line-spacing,omitempty"`
}

// ThemeConfig - выбор цветовой темы.
type ThemeConfig struct {
	// Name - имя встроенной темы (classic, dark, light, green-unix,
	// youth, cyberpunk, dracula, gruvbox, nord, catppuccin,
	// tokyo-night, one-dark, one-half, gost) или тема из каталога тем
	// по имени файла. Умолчание - classic: палитра классических
	// терминалов (xfce4-terminal, консоль Linux), привычная mc, vim,
	// htop (SPEC W6, баг 0020).
	Name string `yaml:"name" json:"name"`

	// File - явный путь к YAML-файлу темы (перекрывает Name).
	File string `yaml:"file,omitempty" json:"file,omitempty"`

	// Dir - дополнительный каталог с темами (*.yaml).
	Dir string `yaml:"dir,omitempty" json:"dir,omitempty"`
}

// TerminalConfig - поведение терминала.
type TerminalConfig struct {
	// Scrollback - глубина истории в строках: 0 - без истории,
	// ScrollbackUnlimited (-1) - без ограничения (растёт до памяти),
	// иначе - предел.
	Scrollback int `yaml:"scrollback" json:"scrollback"`

	// CopyOnSelect - копировать выделение в X11 PRIMARY (устаревший bool;
	// при CopyOnSelectTarget != auto он не используется).
	CopyOnSelect bool `yaml:"copy-on-select" json:"copy-on-select"`

	// CopyOnSelectTarget - куда копировать выделение при отпускании:
	// auto (по умолчанию; CopyOnSelect=true -> PRIMARY), off, primary,
	// clipboard, both. План 0061 P2.
	CopyOnSelectTarget string `yaml:"copy-on-select-target,omitempty" json:"copy-on-select-target,omitempty"`

	// MouseReporting - разрешить программам включать mouse reporting.
	MouseReporting bool `yaml:"mouse-reporting" json:"mouse-reporting"`

	// UnsafePaste - что делать с «небезопасной» вставкой (SPEC U8,
	// S3): warn (умолчание - спросить), allow (вставлять без вопросов),
	// block (не вставлять). Неизвестное значение - ошибка конфигурации
	// (fail-closed).
	UnsafePaste string `yaml:"unsafe-paste,omitempty" json:"unsafe-paste,omitempty"`

	// ScrollOnOutput - при новом выводе программы возвращаться к низу
	// («Scroll on output» xfce4-terminal, U-7б). nil - ВЫКЛЮЧЕНО:
	// прокрученная история не убегает при фоновом выводе.
	ScrollOnOutput *bool `yaml:"scroll-on-output,omitempty" json:"scroll-on-output,omitempty"`

	// ScrollOnKeystroke - любая клавиша возвращает к приглашению
	// («Scroll on keystroke» xfce4-terminal, U-7б). nil - ВКЛЮЧЕНО.
	ScrollOnKeystroke *bool `yaml:"scroll-on-keystroke,omitempty" json:"scroll-on-keystroke,omitempty"`

	// DragToWheel - вертикальная протяжка при захваченной программой
	// мыши превращается в КОЛЕСО 64/65 (SPEC I14, план 0063 P2):
	// fullscreen-TUI (pi, vim, mc, htop) листают содержимое колесом, а
	// drag используют для выделения; так ведут себя Android-терминалы
	// (Termux). Значения: auto (по умолчанию; включено в --mobile),
	// on, off. Неизвестное значение - ошибка конфигурации (fail-closed).
	DragToWheel string `yaml:"drag-to-wheel,omitempty" json:"drag-to-wheel,omitempty"`

	// AlternateScroll - колесо в alternate screen БЕЗ отчёта мыши
	// отправляет программе стрелки ↑/↓ (alternate scroll, как VTE/GNOME
	// Terminal; SPEC I7, план 0063 P3). nil/true - включено (умолчание:
	// в less/man/vim колесо должно листать), false - выключено (строгий
	// xterm: только DECSET 1007).
	AlternateScroll *bool `yaml:"alternate-scroll,omitempty" json:"alternate-scroll,omitempty"`

	// Scrollbar - полоса прокрутки истории: "auto" (по умолчанию: видна
	// при наведении/прокрутке), "off"
	// (появляется при прокрутке и гаснет) или "always" (SPEC W12). Нужна,
	// когда у мыши нет колеса: историю тянут бегунком.
	Scrollbar string `yaml:"scrollbar,omitempty" json:"scrollbar,omitempty"`

	// CursorBlink - мигать курсором. По умолчанию ВЫКЛЮЧЕНО (курсор
	// постоянный, SPEC W4); включается --cursor-blink on или
	// terminal.cursor-blink: true.
	CursorBlink bool `yaml:"cursor-blink" json:"cursor-blink"`

	// CursorStyle - форма курсора (SPEC W4): negative (инверсия клетки; по
	// умолчанию, решение пользователя 2026.11.20), block (прямоугольник;
	// умолчанию), negative
	// (инверсия клетки, как в xfce4-terminal), underline, bar,
	// program (уважать DECSCUSR программы; псевдоним auto).
	CursorStyle string `yaml:"cursor-style,omitempty" json:"cursor-style,omitempty"`

	// WorkDir - рабочий каталог; пустая строка - текущий.
	WorkDir string `yaml:"workdir,omitempty" json:"workdir,omitempty"`

	// Command - команда вместо shell (массив аргументов).
	//
	// Относится к ПЕРВОМУ листу окна: новый лист (Ctrl+Shift+T, новая
	// плитка) всегда запускает оболочку (SPEC U3, баг 0024) - иначе команда
	// первого листа повторялась бы в каждой вкладке.
	Command []string `yaml:"command,omitempty" json:"command,omitempty"`

	// Hold - не закрывать окно после выхода команды.
	Hold bool `yaml:"hold" json:"hold"`

	// Wait - дождаться выхода команды и вернуть её код возврата как код
	// завершения cterm (для скриптов: `cterm --wait -e make && ...`).
	// Окно всё равно закрывается по выходу команды (если не задан hold).
	Wait bool `yaml:"wait" json:"wait"`

	// Login - запустить login-shell (argv[0] с "-").
	Login bool `yaml:"login" json:"login"`

	// Term - значение TERM для программы.
	Term string `yaml:"term" json:"term"`

	// Bell - поведение при BEL: off|visual|audible|both (SPEC T13).
	Bell string `yaml:"bell" json:"bell"`

	// Backspace - код клавиши Backspace: "0x7f" (xterm, умолчание) или
	// "0x08" (VT100) (SPEC U2 «Совместимость»).
	Backspace string `yaml:"backspace,omitempty" json:"backspace,omitempty"`

	// BracketedPaste - оборачивать вставку в ESC[200~..201~, если
	// программа включила режим 2004 (указатель: nil - включено).
	// Выключают для программ, которые bracketed paste не понимают.
	BracketedPaste *bool `yaml:"bracketed-paste,omitempty" json:"bracketed-paste,omitempty"`

	// OSC52 - политика записи в буфер обмена по запросу программы
	// (OSC 52, SPEC S3): "deny" (по умолчанию), "ask" (спросить
	// пользователя) или "allow" (разрешить без вопроса).
	// Канал утечки данных, поэтому по умолчанию запрещён.
	OSC52 string `yaml:"osc52,omitempty" json:"osc52,omitempty"`

	// AllowOSC52 - устаревший синоним OSC52="allow" (оставлен для чтения
	// старых файлов конфигурации; новое значение - terminal.osc52).
	//
	// Deprecated: используйте OSC52.
	AllowOSC52 *bool `yaml:"allow-osc52,omitempty" json:"allow-osc52,omitempty"`

	// Graphics - политика терминальной графики (SPEC IMG): "all"
	// (по умолчанию: sixel, kitty graphics и iTerm2 inline images),
	// "off" или список протоколов через запятую: sixel, kitty, iterm2.
	// Отключённые протоколы не разбираются и на запросы не отвечают.
	Graphics string `yaml:"graphics,omitempty" json:"graphics,omitempty"`
}

// DefaultConfig возвращает конфигурацию по умолчанию.
func DefaultConfig() Config {
	saveOn := boolPtr(true)
	return Config{
		State: StateConfig{
			SaveSize:       saveOn,
			SavePosition:   saveOn,
			SaveOpacity:    saveOn,
			SaveFullScreen: saveOn,
		},
		Log: LogConfig{
			// Умолчания Q8: уровень info, поток stderr (в GUI журнал
			// не попадает на экран терминала никогда), формат tint;
			// ротация - как в xlog (включена, нужна при log.file).
			Level:    "info",
			Pipe:     "stderr",
			FileMode: "0640",
			Format:   "tint",
			Rotate:   boolPtr(true),
			// Ротация: значения по умолчанию заданы явно (SPEC Q8), чтобы
			// --mkconf и окно настроек не показывали нули.
			RotateMaxSize:    DefaultRotateMaxSize,
			RotateMaxBackups: DefaultRotateMaxBackups,
			RotateMaxAge:     DefaultRotateMaxAge,
		},
		Tabs: TabsConfig{
			Min:          DefaultTabsMin,
			Position:     TabsTop,
			Compact:      boolPtr(false),
			ConfirmClose: boolPtr(false),
			TitleMode:    string(tabtitle.Auto),
			TitleNumber:  boolPtr(true),
		},
		Layout: LayoutConfig{
			Mode:           LayoutTabs,
			Preset:         "1x1",
			MinCols:        fyneterm.MinTileCols,
			MinRows:        fyneterm.MinTileRows,
			Drag:           boolPtr(true),
			PaneNumbers:    boolPtr(true),
			FocusOnPointer: boolPtr(true),
		},
		Window: WindowConfig{
			// Размер по умолчанию - 80x25 (классический терминал);
			// сохранённый размер в файле состояния важнее (SPEC C8).
			Width:     80,
			Height:    25,
			Title:     "cterm",
			TitleMode: TitleModeAppProgram,
			Name:      AppName,
			Opacity:   1,
			Wallpaper: "desktop",
			// Подтверждение при закрытии окна с работающими сессиями
			// (SPEC U3 п.8, баг 0021): умолчание «спрашивать».
			ConfirmClose: boolPtr(true),
		},
		// Шрифт по умолчанию - как у известных эмуляторов терминала в
		// Debian 13 (SPEC W2a): xfce4-terminal 1.1.4 - «Monospace 12»,
		// gnome-terminal 3.56 и terminator - «Monospace 11» (файл
		// gsettings-desktop-schemas), konsole - «Hack 10». Системный
		// «Monospace» в Debian 13 - это DejaVu Sans Mono, поэтому
		// умолчание записано ЯВНЫМ семейством: оно есть в списке
		// fc-list (диалог шрифта), а «Monospace» как generic-имя там
		// отсутствует. Клетка DejaVu Sans Mono 12 pt - 10x22 px.
		Font: FontConfig{
			Family:        "DejaVu Sans Mono",
			Size:          12,
			Style:         "regular",
			SyntheticBold: "auto",
			Zoom:          1,
		},
		MobileOrientation: "auto",
		UI:                UIConfig{Scale: 1},
		Theme: ThemeConfig{
			// classic - палитра классических терминалов: цвета
			// совпадают с xfce4-terminal/консолью Linux (SPEC W6).
			Name: "classic",
		},
		Terminal: TerminalConfig{
			Scrollback: 100000,
			Backspace:  "0x7f",
			// OSC 52 запрещён по умолчанию (SPEC S3) и записан явно,
			// чтобы ключ был виден в --mkconf.
			AllowOSC52:         boolPtr(false),
			Graphics:           "all",
			CopyOnSelect:       true,
			CopyOnSelectTarget: "auto",
			MouseReporting:     true,
			UnsafePaste:        "warn",
			ScrollOnOutput:     boolPtr(false),
			ScrollOnKeystroke:  boolPtr(true),
			DragToWheel:        "auto",
			CursorBlink:        false, // курсор постоянный (SPEC W4)
			CursorStyle:        "negative",
			Term:               "xterm-256color",
			Bell:               "visual",
			Scrollbar:          "auto",
		},
		Keybindings: DefaultKeybindingsConfig(),
	}
}

// SetDefaults заполняет нулевые поля значениями по умолчанию.
func (c *Config) SetDefaults() {
	c.setDefaults(false)
}

// setDefaults отличает явный ноль из CLI или окружения от пустого поля.
func (c *Config) setDefaults(opacitySet bool) {
	def := DefaultConfig()
	if c.Window.Width <= 0 {
		c.Window.Width = def.Window.Width
	}
	if c.Window.Height <= 0 {
		c.Window.Height = def.Window.Height
	}
	if c.Window.Title == "" {
		c.Window.Title = def.Window.Title
	}
	if c.Window.Name == "" {
		c.Window.Name = def.Window.Name
	}
	if c.Window.TitleMode == "" {
		c.Window.TitleMode = def.Window.TitleMode
	}
	if c.Window.Opacity < 0 || c.Window.Opacity > 1 || (!opacitySet && c.Window.Opacity == 0) {
		c.Window.Opacity = def.Window.Opacity
	}
	if c.Log.Level == "" {
		c.Log.Level = def.Log.Level
	}
	if c.Log.Pipe == "" {
		c.Log.Pipe = def.Log.Pipe
	}
	if c.Log.FileMode == "" {
		c.Log.FileMode = def.Log.FileMode
	}
	if c.Log.Format == "" {
		c.Log.Format = def.Log.Format
	}
	if c.Tabs.Min <= 0 {
		c.Tabs.Min = def.Tabs.Min
	}
	if c.Layout.Mode == "" {
		c.Layout.Mode = def.Layout.Mode
	}
	if c.Layout.MinCols <= 0 {
		c.Layout.MinCols = def.Layout.MinCols
	}
	if c.Layout.MinRows <= 0 {
		c.Layout.MinRows = def.Layout.MinRows
	}
	if c.Tabs.Position == "" {
		c.Tabs.Position = def.Tabs.Position
	}
	if c.Tabs.TitleMode == "" {
		c.Tabs.TitleMode = def.Tabs.TitleMode
	}
	if c.Window.Wallpaper == "" {
		c.Window.Wallpaper = def.Window.Wallpaper
	}
	if c.Font.Size <= 0 {
		c.Font.Size = def.Font.Size
	}
	if c.Font.Style == "" {
		c.Font.Style = def.Font.Style
	}
	if c.Font.SyntheticBold == "" {
		c.Font.SyntheticBold = def.Font.SyntheticBold
	}
	if c.Font.Zoom <= 0 {
		c.Font.Zoom = def.Font.Zoom
	}
	if c.UI.Scale == 0 {
		c.UI.Scale = 1
	}
	if c.Theme.Name == "" && c.Theme.File == "" {
		c.Theme.Name = def.Theme.Name
	}

	if c.Terminal.Term == "" {
		c.Terminal.Term = def.Terminal.Term
	}
	if c.Terminal.Bell == "" {
		c.Terminal.Bell = def.Terminal.Bell
	}
	if c.Terminal.CursorStyle == "" {
		c.Terminal.CursorStyle = def.Terminal.CursorStyle
	}
}

// ErrBadConfig - конфигурация не проходит проверку.
var ErrBadConfig = errors.New("cterm: bad config")

// Validate проверяет конфигурацию.
// ScrollbackUnlimited - значение terminal.scrollback «без ограничения»:
// история растёт, пока хватает памяти (как «Unlimited» в xfce4-terminal).
const ScrollbackUnlimited = -1

// unlimitedScrollbackLines - практический предел для vt.History при
// ScrollbackUnlimited: «бесконечность» без переполнения int (реально
// ограничена памятью).
const unlimitedScrollbackLines = 1 << 30

// ScrollbackLimit переводит настройку terminal.scrollback в предел
// истории для движка терминала: -1 (без ограничения) -> очень большой
// предел; 0 - истории нет; иначе - значение.
func (t TerminalConfig) ScrollbackLimit() int {
	if t.Scrollback == ScrollbackUnlimited {
		return unlimitedScrollbackLines
	}
	if t.Scrollback < 0 {
		return 0
	}
	return t.Scrollback
}

func (c *Config) Validate() error {
	if c.Window.Width <= 0 || c.Window.Height <= 0 {
		return fmt.Errorf("%w: window size must be positive", ErrBadConfig)
	}
	if c.Window.Width > 1000 || c.Window.Height > 500 {
		return fmt.Errorf("%w: window size %dx%d is too large",
			ErrBadConfig, c.Window.Width, c.Window.Height)
	}
	if c.UI.Scale != 0 && (c.UI.Scale < 0.1 || c.UI.Scale > 10) {
		return fmt.Errorf("%w: ui.scale %v out of range 0.1..10",
			ErrBadConfig, c.UI.Scale)
	}
	switch c.MobileOrientation {
	case "", "auto", "portrait", "landscape":
	default:
		return fmt.Errorf("%w: mobile-orientation: %q "+
			"(use auto|portrait|landscape)", ErrBadConfig, c.MobileOrientation)
	}
	if c.Font.Size <= 0 || c.Font.Size > 200 {
		return fmt.Errorf("%w: font size %v out of range", ErrBadConfig, c.Font.Size)
	}
	switch NormalizeTitleMode(c.Window.TitleMode) {
	case TitleModeApp, TitleModeAppProgram, TitleModeProgram, TitleModeBefore:
	default:
		return fmt.Errorf("%w: window.title-mode: %q "+
			"(use app+program|program+app|app|program or "+
			"after|before|replace|off)", ErrBadConfig,
			c.Window.TitleMode)
	}
	if c.Window.Opacity < 0 || c.Window.Opacity > 1 {
		return fmt.Errorf("%w: opacity %v out of range", ErrBadConfig, c.Window.Opacity)
	}
	switch strings.ToLower(strings.TrimSpace(c.Terminal.OSC52)) {
	case "", "deny", "ask", "allow":
	default:
		return fmt.Errorf("%w: terminal.osc52: %q "+
			"(use deny|ask|allow)", ErrBadConfig, c.Terminal.OSC52)
	}
	if _, ok := vt.ParseGraphicsMask(c.Terminal.Graphics); !ok {
		return fmt.Errorf("%w: terminal.graphics: %q "+
			"(use all|off|sixel|iterm2|kitty or comma list)",
			ErrBadConfig, c.Terminal.Graphics)
	}
	switch strings.ToLower(strings.TrimSpace(c.Terminal.UnsafePaste)) {
	case "", "warn", "allow", "block":
	default:
		return fmt.Errorf("%w: terminal.unsafe-paste: %q "+
			"(use warn|allow|block)", ErrBadConfig,
			c.Terminal.UnsafePaste)
	}
	if c.Terminal.Scrollback < ScrollbackUnlimited {
		return fmt.Errorf("%w: scrollback must be >= %d "+
			"(%d - unlimited)", ErrBadConfig, ScrollbackUnlimited,
			ScrollbackUnlimited)
	}
	switch strings.ToLower(strings.TrimSpace(c.Terminal.CopyOnSelectTarget)) {
	case "", "auto", "off", "primary", "clipboard", "both":
	default:
		return fmt.Errorf("%w: copy-on-select-target: %q "+
			"(use auto|off|primary|clipboard|both)", ErrBadConfig,
			c.Terminal.CopyOnSelectTarget)
	}
	if c.Tabs.Min < 0 || c.Tabs.Min > 100 {
		return fmt.Errorf("%w: tabs.min %d out of range 0..100",
			ErrBadConfig, c.Tabs.Min)
	}
	if p := c.Tabs.Position; p != "" && p != TabsTop && p != TabsBottom {
		return fmt.Errorf("%w: tabs.position %q: want %q or %q",
			ErrBadConfig, p, TabsTop, TabsBottom)
	}
	if _, err := tabtitle.Parse(c.Tabs.TitleMode); err != nil {
		return fmt.Errorf("%w: tabs.title-mode: %v", ErrBadConfig, err)
	}
	if _, err := fyneterm.ParseBellMode(c.Terminal.Bell); err != nil {
		return fmt.Errorf("%w: terminal.bell: %v", ErrBadConfig, err)
	}
	if _, err := fyneterm.ParseSyntheticBold(c.Font.SyntheticBold); err != nil {
		return fmt.Errorf("%w: font.synthetic-bold: %v", ErrBadConfig, err)
	}
	if _, err := fyneterm.ParseFontStyle(c.Font.Style); err != nil {
		return fmt.Errorf("%w: font.style: %v", ErrBadConfig, err)
	}
	if _, err := fyneterm.ParseCursorStyle(c.Terminal.CursorStyle); err != nil {
		return fmt.Errorf("%w: terminal.cursor-style: %v", ErrBadConfig, err)
	}
	if _, err := fyneterm.ParseScrollbarMode(c.Terminal.Scrollbar); err != nil {
		return fmt.Errorf("%w: terminal.scrollbar: %v", ErrBadConfig, err)
	}
	// Прокрутка жестом/колесом (план 0063): drag-to-wheel - auto|on|off,
	// мусор отвергается (fail-closed); alternate-scroll - bool/nil.
	if _, err := ParseDragToWheel(c.Terminal.DragToWheel); err != nil {
		return fmt.Errorf("%w: terminal.drag-to-wheel: %v", ErrBadConfig, err)
	}
	// Раскладка (SPEC U4): режим, пресет сетки и минимумы клеток.
	if c.Layout.Mode != LayoutTabs && c.Layout.Mode != LayoutTiles {
		return fmt.Errorf("%w: layout.mode %q: want %q or %q",
			ErrBadConfig, c.Layout.Mode, LayoutTabs, LayoutTiles)
	}
	if c.Layout.Preset != "" {
		if _, _, err := fyneterm.ParsePreset(c.Layout.Preset); err != nil {
			return fmt.Errorf("%w: layout.preset: %v", ErrBadConfig, err)
		}
	}
	if c.Layout.MinCols < 1 || c.Layout.MinCols > 8 ||
		c.Layout.MinRows < 1 || c.Layout.MinRows > 8 {
		return fmt.Errorf("%w: layout.min-cols/min-rows must be 1..8",
			ErrBadConfig)
	}
	if _, err := c.Keybindings.merge(); err != nil {
		return fmt.Errorf("%w: keybindings: %v", ErrBadConfig, err)
	}
	// Конфликт привязок (одно сочетание на два действия) - ошибка
	// конфигурации: иначе непонятно, какое действие сработает
	// (fail-closed, SPEC U2 п.7). Окно настроек не даёт такое сохранить.
	if err := c.ValidateBindings(); err != nil {
		return err
	}
	if err := c.Log.Validate(); err != nil {
		return err
	}
	return nil
}

// ValidateBindings проверяет привязки: разбор сочетаний и отсутствие
// конфликтов (одно сочетание на два действия).
//
// Проверка идёт на ВРЕМЕННОМ реестре действий, поэтому рабочее состояние
// терминала не меняется.
func (c *Config) ValidateBindings() error {
	reg := fyneterm.NewRegistry()
	for _, a := range fyneterm.DefaultActions() {
		reg.Add(a)
	}
	settingsDefaults, _ := fyneterm.ParseBindings([]string{"Ctrl+comma"})
	reg.Add(&fyneterm.Action{
		ID:       ActionSettings,
		Label:    fyneterm.ActionLabel("Preferences…"),
		Category: fyneterm.CategoryApp,
		Defaults: settingsDefaults,
		Bindings: settingsDefaults,
	})

	helpDefaults, _ := fyneterm.ParseBindings([]string{"F1"})
	reg.Add(&fyneterm.Action{
		ID:       ActionHelp,
		Label:    fyneterm.ActionLabel("User Manual"),
		Category: fyneterm.CategoryApp,
		Defaults: helpDefaults,
		Bindings: helpDefaults,
	})
	for _, a := range TabActions(c.Keybindings) {
		bindings, err := fyneterm.ParseBindings(a.Defaults)
		if err != nil {
			bindings = nil
		}
		reg.Add(&fyneterm.Action{
			ID:       fyneterm.ActionID(a.ID),
			Label:    a.Label,
			Category: fyneterm.CategoryLayout,
			Defaults: bindings,
			Bindings: bindings,
		})
	}
	for _, a := range LayoutActions(c.Keybindings) {
		bindings, err := fyneterm.ParseBindings(a.Defaults)
		if err != nil {
			bindings = nil
		}
		reg.Add(&fyneterm.Action{
			ID:       fyneterm.ActionID(a.ID),
			Label:    a.Label,
			Category: fyneterm.CategoryLayout,
			Defaults: bindings,
			Bindings: bindings,
		})
	}
	// Экранная клавиатура: то же действие, что и в Actions (иначе
	// ApplyBindings найдёт в настройках неизвестный ключ).
	oskDefaults, _ := fyneterm.ParseBindings(c.Keybindings.OSKToggle)
	if len(oskDefaults) == 0 {
		oskDefaults, _ = fyneterm.ParseBindings([]string{"Ctrl+Alt+K"})
	}
	reg.Add(&fyneterm.Action{
		ID:       ActionToggleOSK,
		Label:    fyneterm.ActionLabel("On-Screen Keyboard"),
		Category: fyneterm.CategoryView,
		Defaults: oskDefaults,
		Bindings: oskDefaults,
	})
	rotateDefaults, _ := fyneterm.ParseBindings(c.Keybindings.MobileRotate)
	if len(rotateDefaults) == 0 {
		rotateDefaults, _ = fyneterm.ParseBindings([]string{"Ctrl+Shift+R"})
	}
	reg.Add(&fyneterm.Action{
		ID:       ActionMobileRotate,
		Label:    fyneterm.ActionLabel("Rotate Screen"),
		Category: fyneterm.CategoryView,
		Defaults: rotateDefaults,
		Bindings: rotateDefaults,
		Enabled:  func() bool { return c.Mobile },
	})
	addOSKKeysActions(reg, c.Keybindings)
	if err := c.ApplyBindings(reg); err != nil {
		return err
	}
	// U-103: привязка на ПЕЧАТНУЮ клавишу без Ctrl/Alt/Super не может
	// работать надёжно: Fyne присылает и привязку, и отдельный TypedRune,
	// поэтому символ всё равно уходит программе (баг 0231). Fail-closed на
	// этапе проверки конфигурации - с подсказкой добавить модификатор.
	return rejectPrintableBindings(reg)
}

// rejectPrintableBindings отвергает привязки к печатным клавишам без
// Ctrl/Alt/Super (буквы, цифры, знаки, пробел, в том числе с Shift): такое
// сочетание не «съедает» символ, и программа получает его дважды
// (U-103, баг 0231). Служебные клавиши (Enter/Tab/Esc/стрелки/F-keys)
// разрешены - они не приходят через TypedRune.
func rejectPrintableBindings(reg *fyneterm.Registry) error {
	for _, a := range reg.All() {
		for _, b := range a.Bindings {
			if b.Mods.Ctrl || b.Mods.Alt || b.Mods.Super {
				continue
			}
			if !printableKey(b.Key) {
				continue
			}
			return fmt.Errorf("%w: action %q: key %q is printable; "+
				"add Ctrl, Alt or Super (e.g. Ctrl+%s)", ErrBadConfig,
				string(a.ID), string(b.Key), string(b.Key))
		}
	}
	return nil
}

// printableKey сообщает, что клавиша вводит печатный символ (и потому
// приходит ещё и через TypedRune).
func printableKey(k fyne.KeyName) bool {
	if k == fyne.KeySpace {
		return true
	}
	s := string(k)
	if len(s) != 1 {
		return false
	}
	r := rune(s[0])
	return r >= 0x20 && r < 0x7f
}

// DefaultConfigPath возвращает путь конфигурации по умолчанию:
// $CTERM_CONFIG, иначе $XDG_CONFIG_HOME/cterm/cterm.yaml,
// иначе ~/.config/cterm/cterm.yaml.
func DefaultConfigPath() string {
	if p := os.Getenv(strings.ToUpper(AppName) + "_CONFIG"); p != "" {
		return expandHome(p)
	}
	// Каталог зависит от платформы (SPEC X4): XDG на Linux/BSD,
	// %APPDATA% на Windows, Application Support на macOS.
	dir := configDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, AppName+".yaml")
}

// ConfigDirs возвращает каталоги поиска конфигурации (в порядке
// приоритета): $XDG_CONFIG_HOME/cterm, ~/.config/cterm, /etc/cterm.
func ConfigDirs() []string { return configSearchDirs() }

// expandHome разворачивает "~/" в домашний каталог.
func expandHome(p string) string {
	if !strings.HasPrefix(p, "~") {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return p
	}
	return filepath.Join(home, strings.TrimPrefix(p, "~"))
}

// resolveTheme выбирает тему: явный файл, встроенная тема или файл из
// каталога тем.
// scrollbarMode переводит настройку terminal.scrollbar в режим виджета
// (неизвестное значение - off: конфигурацию проверяет Validate).
// DragToWheelMode - режим terminal.drag-to-wheel (план 0063 P2).
type DragToWheelMode int

const (
	// DragToWheelAuto - включено в мобильном представлении (--mobile),
	// на десктопе выключено (там паритет с xterm: motion).
	DragToWheelAuto DragToWheelMode = iota
	// DragToWheelOn - всегда включено.
	DragToWheelOn
	// DragToWheelOff - всегда выключено.
	DragToWheelOff
)

// ParseDragToWheel разбирает terminal.drag-to-wheel: пусто/auto, on,
// off. Неизвестное значение - ошибка (fail-closed).
func ParseDragToWheel(v string) (DragToWheelMode, error) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "", "auto":
		return DragToWheelAuto, nil
	case "on", "true", "yes":
		return DragToWheelOn, nil
	case "off", "false", "no":
		return DragToWheelOff, nil
	}
	return DragToWheelAuto, fmt.Errorf("%w: drag-to-wheel %q: "+
		"want auto, on or off", ErrBadConfig, v)
}

// dragToWheelEnabled сообщает, включён ли drag→wheel при данном значении
// ключа и мобильном режиме приложения (auto = вкл в --mobile).
func dragToWheelEnabled(v string, mobile bool) bool {
	mode, err := ParseDragToWheel(v)
	if err != nil {
		return false
	}
	switch mode {
	case DragToWheelOn:
		return true
	case DragToWheelOff:
		return false
	}
	return mobile
}

func scrollbarMode(v string) fyneterm.ScrollbarMode {
	mode, err := fyneterm.ParseScrollbarMode(v)
	if err != nil {
		return fyneterm.ScrollbarOff
	}
	return mode
}

// backspaceCode переводит настройку terminal.backspace ("0x7f"/"0x08") в
// байт для программы; пустое/неизвестное значение - 0x7f (xterm).
func backspaceCode(v string) byte {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "0x08", "08", "bs", "vt100":
		return 0x08
	}
	return 0x7f
}

// ParseBackspace переводит настройку terminal.backspace в код клавиши
// (0x7f - xterm, 0x08 - VT100). Экспортирован для живого применения в окне
// настроек (SPEC U2).
func ParseBackspace(v string) byte { return backspaceCode(v) }

// ResolveTheme разрешает тему по конфигурации (имя, файл, каталог).
//
// Экспортирован для окна настроек: смена темы на ходу должна давать ту же
// тему, что и при запуске (SPEC W6).
func ResolveTheme(cfg ThemeConfig) (vt.Theme, error) { return resolveTheme(cfg) }

// validThemeName проверяет имя темы: запрещены пустое имя, разделители
// пути, ".", ".." и управляющие символы (аудит AUD-2-52).
func ValidThemeName(name string) error { return validThemeName(name) }

func validThemeName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." ||
		strings.ContainsAny(name, "/\\") || strings.ContainsRune(name, 0) {
		return fmt.Errorf("%w: bad theme name %q", ErrBadConfig, name)
	}
	for _, r := range name {
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) {
			return fmt.Errorf("%w: bad theme name %q", ErrBadConfig, name)
		}
	}
	return nil
}

func resolveTheme(cfg ThemeConfig) (vt.Theme, error) {
	if cfg.File != "" {
		// явный файл допустим (путь выбирает пользователь)
	} else if err := validThemeName(cfg.Name); err != nil {
		return vt.Theme{}, err
	}
	if cfg.File != "" {
		data, err := ReadRegularLimited(expandHome(cfg.File), maxConfigReadBytes)
		if err != nil {
			return vt.Theme{}, fmt.Errorf("cterm: read theme: %w", err)
		}
		return vt.LoadTheme(data)
	}
	// Тема из каталога: <dir>/<name>.yaml. Пользовательский файл ВАЖНЕЕ
	// встроенной темы с тем же именем: сохранив правку под именем «dark»,
	// пользователь ожидает, что она и будет использоваться при следующем
	// старте (баг 0137: файл создавался, но игнорировался, т.к. встроенная
	// тема проверялась первой). Удаление файла возвращает встроенную тему.
	dirs := []string{cfg.Dir, defaultThemeDir()}
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		path := filepath.Join(expandHome(dir), cfg.Name+".yaml")
		if data, err := ReadRegularLimited(path, maxConfigReadBytes); err == nil {
			return vt.LoadTheme(data)
		}
	}
	if th, ok := vt.BuiltinTheme(cfg.Name); ok {
		return th, nil
	}
	return vt.Theme{}, fmt.Errorf("%w: unknown theme %q (see --theme-list)",
		ErrBadConfig, cfg.Name)
}

// defaultThemeDir возвращает каталог пользовательских тем.
func defaultThemeDir() string { return themesDir() }

// widgetTheme разрешает тему виджета: по конфигурации, иначе - тема
// движка (у нового движка она по умолчанию).
func widgetTheme(term *vt.Terminal, cfg ThemeConfig) vt.Theme {
	if th, err := resolveTheme(cfg); err == nil {
		return th
	}
	return term.Theme()
}

// TabAction и LayoutAction - общие описания действий вкладок/раскладки
// (pkg/fynelayout). cterm и ctty используют один набор ID, подписей и
// умолчаний; обработчики задаёт приложение.
type TabAction = fynelayout.Action

// LayoutAction - см. TabAction; отдельный псевдоним для читаемости.
type LayoutAction = fynelayout.Action

// Псевдонимы идентификаторов раскладки (обратная совместимость cterm).
const (
	ActionLayoutTile        = fynelayout.ActionLayoutTile
	ActionLayoutSplitH      = fynelayout.ActionLayoutSplitH
	ActionLayoutSplitV      = fynelayout.ActionLayoutSplitV
	ActionLayoutZoom        = fynelayout.ActionLayoutZoom
	ActionLayoutCycle       = fynelayout.ActionLayoutCycle
	ActionLayoutResizeLeft  = fynelayout.ActionLayoutResizeLeft
	ActionLayoutResizeRight = fynelayout.ActionLayoutResizeRight
	ActionLayoutResizeUp    = fynelayout.ActionLayoutResizeUp
	ActionLayoutResizeDown  = fynelayout.ActionLayoutResizeDown
	ActionLayoutEqualize    = fynelayout.ActionLayoutEqualize
	ActionLayoutFocusLeft   = fynelayout.ActionLayoutFocusLeft
	ActionLayoutFocusRight  = fynelayout.ActionLayoutFocusRight
	ActionLayoutFocusUp     = fynelayout.ActionLayoutFocusUp
	ActionLayoutFocusDown   = fynelayout.ActionLayoutFocusDown
)

// layoutBindings переводит конфигурацию cterm в общий Bindings.
func layoutBindings(kb KeybindingsConfig) fynelayout.Bindings {
	return fynelayout.Bindings{
		TabNew: kb.TabNew, TabClose: kb.TabClose, TabNext: kb.TabNext,
		TabPrev: kb.TabPrev, TabLast: kb.TabLast,
		TabMoveLeft: kb.TabMoveLeft, TabMoveRight: kb.TabMoveRight,
		TabMoveFirst: kb.TabMoveFirst, TabMoveLast: kb.TabMoveLast,
		TabMoveTo: kb.TabMoveTo, TabSelect: kb.TabSelect,
		LayoutTile: kb.LayoutTile, LayoutSplitH: kb.LayoutSplitH,
		LayoutSplitV: kb.LayoutSplitV, LayoutCycle: kb.LayoutCycle,
		LayoutResizeLeft:  kb.LayoutResizeLeft,
		LayoutResizeRight: kb.LayoutResizeRight,
		LayoutResizeUp:    kb.LayoutResizeUp, LayoutResizeDown: kb.LayoutResizeDown,
		LayoutZoom: kb.LayoutZoom, LayoutFocusLeft: kb.LayoutFocusLeft,
		LayoutFocusRight: kb.LayoutFocusRight,
		LayoutFocusUp:    kb.LayoutFocusUp, LayoutFocusDown: kb.LayoutFocusDown,
		LayoutEqualize: kb.LayoutEqualize,
	}
}

// TabActions возвращает действия вкладок в порядке справки и меню.
func TabActions(kb KeybindingsConfig) []TabAction {
	return fynelayout.TabActions(layoutBindings(kb))
}

// LayoutActions возвращает действия раскладки в порядке меню и справки.
func LayoutActions(kb KeybindingsConfig) []LayoutAction {
	return fynelayout.LayoutActions(layoutBindings(kb))
}

// WidgetConfig собирает конфигурацию виджета из конфигурации приложения.
// Режимы заголовка окна (window.title-mode, SPEC U9d).
const (
	// TitleModeAppProgram - «cterm - user@host: dir» (умолчание).
	TitleModeAppProgram = "app+program"
	// TitleModeApp - только базовый заголовок (window.title).
	TitleModeApp = "app"
	// TitleModeProgram - только то, что сообщает программа/процесс.
	TitleModeProgram = "program"
	// TitleModeBefore - «user@host: dir - cterm»: то, что сообщает
	// программа, ПЕРЕД базовым заголовком (паритет с xfce4-terminal,
	// U-7a).
	TitleModeBefore = "program+app"
)

// NormalizeTitleMode приводит значение window.title-mode к каноническому
// виду. Принимаются и наши имена, и имена xfce4-terminal (U-7a):
//
//	replace -> program; before -> program+app;
//	after   -> app+program; off/none -> app.
func NormalizeTitleMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "replace":
		return TitleModeProgram
	case "before":
		return TitleModeBefore
	case "after":
		return TitleModeAppProgram
	case "off", "none":
		return TitleModeApp
	}
	return strings.TrimSpace(mode)
}

// ActionSettings - действие «открыть окно настроек» (SPEC U2).
const ActionSettings = fyneterm.ActionID("settings")

// ActionHelp - действие «открыть руководство пользователя» (SPEC U11).
const ActionHelp = fyneterm.ActionID("help")

// ActionMobileRotate - поворот мобильного представления на 90°
// (портрет ↔ альбом, SPEC-MOBILE M2.2). Доступно только в мобильном режиме.
const ActionMobileRotate = fyneterm.ActionID("mobile-rotate")

// ActionOSKKeysUp/Down/Reset - высота клавиш экранной клавиатуры
// (0.2..3.0 ширины; SPEC-MOBILE M5.2/R46). Доступны только при показанной
// клавиатуре: обработчик и доступность ставит приложение.
const (
	ActionOSKKeysUp    = fyneterm.ActionID("osk-keys-up")
	ActionOSKKeysDown  = fyneterm.ActionID("osk-keys-down")
	ActionOSKKeysReset = fyneterm.ActionID("osk-keys-reset")
)

// ActionToggleOSK - включить/выключить экранную клавиатуру (SPEC-MOBILE).
// Доступно во всех режимах; из самой клавиатуры НЕ вызывается, поэтому
// «запереться» без физической клавиатуры/меню невозможно.
const ActionToggleOSK = fyneterm.ActionID("osk-toggle")

// ApplyBindings применяет привязки из конфигурации (секция keybindings) к
// реестру действий и проверяет конфликты.
//
// Используется при сборке реестра (Actions) и окном настроек при правке
// горячих клавиш (SPEC U2 п.7): одно сочетание на два действия - ошибка,
// иначе непонятно, какое действие сработает.
func (c *Config) ApplyBindings(reg *fyneterm.Registry) error {
	if reg == nil {
		return fmt.Errorf("%w: nil action registry", ErrBadConfig)
	}
	kb, err := c.Keybindings.merge()
	if err != nil {
		return err
	}
	spec := map[fyneterm.ActionID][]fyneterm.Binding{
		fyneterm.ActionZoomIn:         kb.ZoomIn,
		fyneterm.ActionZoomOut:        kb.ZoomOut,
		fyneterm.ActionZoomReset:      kb.ZoomReset,
		fyneterm.ActionFullScreen:     kb.FullScreen,
		fyneterm.ActionOpacityUp:      kb.OpacityUp,
		fyneterm.ActionOpacityDown:    kb.OpacityDown,
		fyneterm.ActionOpacityReset:   kb.OpacityReset,
		fyneterm.ActionCopy:           kb.Copy,
		fyneterm.ActionPaste:          kb.Paste,
		fyneterm.ActionSelectAll:      kb.SelectAll,
		fyneterm.ActionClear:          kb.Clear,
		fyneterm.ActionScrollLineUp:   kb.ScrollLineUp,
		fyneterm.ActionScrollLineDown: kb.ScrollLineDown,
		fyneterm.ActionScrollUp:       kb.ScrollUp,
		fyneterm.ActionScrollDown:     kb.ScrollDown,
		fyneterm.ActionScrollTop:      kb.ScrollTop,
		fyneterm.ActionScrollBottom:   kb.ScrollBottom,
		ActionLayoutTile:              kb.LayoutTile,
		ActionLayoutSplitH:            kb.LayoutSplitH,
		ActionLayoutSplitV:            kb.LayoutSplitV,
		ActionLayoutZoom:              kb.LayoutZoom,
		ActionLayoutCycle:             kb.LayoutCycle,
		ActionLayoutResizeLeft:        kb.LayoutResizeLeft,
		ActionLayoutResizeRight:       kb.LayoutResizeRight,
		ActionLayoutResizeUp:          kb.LayoutResizeUp,
		ActionLayoutResizeDown:        kb.LayoutResizeDown,
		ActionLayoutEqualize:          kb.LayoutEqualize,
		ActionLayoutFocusLeft:         kb.LayoutFocusLeft,
		ActionLayoutFocusRight:        kb.LayoutFocusRight,
		ActionLayoutFocusUp:           kb.LayoutFocusUp,
		ActionLayoutFocusDown:         kb.LayoutFocusDown,
	}
	// Окно настроек - действие приложения: пустой список отключает его,
	// nil - умолчание из DefaultConfig (Ctrl+comma).
	if c.Keybindings.Settings != nil {
		list, err := fyneterm.ParseBindings(c.Keybindings.Settings)
		if err != nil {
			return err
		}
		spec[ActionSettings] = list
	}
	if c.Keybindings.Help != nil {
		list, err := fyneterm.ParseBindings(c.Keybindings.Help)
		if err != nil {
			return err
		}
		spec[ActionHelp] = list
	}
	if c.Keybindings.OSKKeysUp != nil {
		list, err := fyneterm.ParseBindings(c.Keybindings.OSKKeysUp)
		if err != nil {
			return err
		}
		spec[ActionOSKKeysUp] = list
	}
	if c.Keybindings.OSKKeysDown != nil {
		list, err := fyneterm.ParseBindings(c.Keybindings.OSKKeysDown)
		if err != nil {
			return err
		}
		spec[ActionOSKKeysDown] = list
	}
	if c.Keybindings.OSKKeysReset != nil {
		list, err := fyneterm.ParseBindings(c.Keybindings.OSKKeysReset)
		if err != nil {
			return err
		}
		spec[ActionOSKKeysReset] = list
	}
	if c.Keybindings.MobileRotate != nil {
		list, err := fyneterm.ParseBindings(c.Keybindings.MobileRotate)
		if err != nil {
			return err
		}
		spec[ActionMobileRotate] = list
	}
	if c.Keybindings.OSKToggle != nil {
		list, err := fyneterm.ParseBindings(c.Keybindings.OSKToggle)
		if err != nil {
			return err
		}
		spec[ActionToggleOSK] = list
	}
	if err := reg.ApplyBindings(spec); err != nil {
		return err
	}
	if conflicts := reg.Conflicts(); len(conflicts) > 0 {
		c0 := conflicts[0]
		return fmt.Errorf("%w: %s assigned to %v", ErrBadConfig,
			c0.Binding.String(), c0.Actions)
	}
	return nil
}

// addOSKKeysActions регистрирует действия высоты клавиш OSK
// (нужны и в рабочем реестре, и в проверочном — иначе ApplyBindings
// ругается «unknown action»).
func addOSKKeysActions(reg *fyneterm.Registry, kb KeybindingsConfig) {
	if reg == nil {
		return
	}
	for id, item := range map[fyneterm.ActionID]struct {
		label string
		keys  []string
	}{
		ActionOSKKeysUp:    {"Increase Keys", kb.OSKKeysUp},
		ActionOSKKeysDown:  {"Decrease Keys", kb.OSKKeysDown},
		ActionOSKKeysReset: {"Reset Keys", kb.OSKKeysReset},
	} {
		b, _ := fyneterm.ParseBindings(item.keys)
		reg.Add(&fyneterm.Action{
			ID:       id,
			Label:    fyneterm.ActionLabel(item.label),
			Category: fyneterm.CategoryView,
			Defaults: b,
			Bindings: b,
			Enabled:  func() bool { return false },
		})
	}
}

// Actions собирает реестр действий для виджета: встроенные действия
// терминала с привязками из конфигурации (секция keybindings).
//
// Приложение (cmd/cterm) добавляет в этот реестр свои действия - вкладки,
// окно настроек (SPEC U1-U3): один источник для горячих клавиш,
// контекстного меню и редактора клавиш.
func (c *Config) Actions() *fyneterm.Registry {
	reg := fyneterm.NewRegistry()
	for _, a := range fyneterm.DefaultActions() {
		reg.Add(a)
	}
	// Действия приложения: окно настроек и встроенное руководство (U11).
	settingsDefaults, _ := fyneterm.ParseBindings([]string{"Ctrl+comma"})
	helpDefaults, _ := fyneterm.ParseBindings([]string{"F1"})
	reg.Add(&fyneterm.Action{
		ID:       ActionHelp,
		Label:    fyneterm.ActionLabel("User Manual"),
		Category: fyneterm.CategoryApp,
		Defaults: helpDefaults,
		Bindings: helpDefaults,
	})
	reg.Add(&fyneterm.Action{
		ID:       ActionSettings,
		Label:    fyneterm.ActionLabel("Preferences…"),
		Category: fyneterm.CategoryApp,
		Defaults: settingsDefaults,
		Bindings: settingsDefaults,
	})
	// Действия раскладки (SPEC U4/L5): окно плиток и переключение режима.
	for _, a := range LayoutActions(c.Keybindings) {
		bindings, err := fyneterm.ParseBindings(a.Defaults)
		if err != nil {
			bindings = nil
		}
		reg.Add(&fyneterm.Action{
			ID:       fyneterm.ActionID(a.ID),
			Label:    a.Label,
			Category: fyneterm.CategoryLayout,
			Defaults: bindings,
			Bindings: bindings,
		})
	}
	// Экранная клавиатура: действие приложения (SPEC-MOBILE M10).
	oskDefaults, _ := fyneterm.ParseBindings(c.Keybindings.OSKToggle)
	if len(oskDefaults) == 0 {
		oskDefaults, _ = fyneterm.ParseBindings([]string{"Ctrl+Alt+K"})
	}
	reg.Add(&fyneterm.Action{
		ID:       ActionToggleOSK,
		Label:    fyneterm.ActionLabel("On-Screen Keyboard"),
		Category: fyneterm.CategoryView,
		Defaults: oskDefaults,
		Bindings: oskDefaults,
	})
	// Высота клавиш OSK: пункты меню и настраиваемые сочетания
	// (Ctrl+Alt+= / Ctrl+Alt+- / Ctrl+Alt+0 по умолчанию), SPEC-MOBILE M5.2.
	addOSKKeysActions(reg, c.Keybindings)
	// Поворот мобильного представления (SPEC-MOBILE M2.2).
	rotateDefaults, _ := fyneterm.ParseBindings(c.Keybindings.MobileRotate)
	if len(rotateDefaults) == 0 {
		rotateDefaults, _ = fyneterm.ParseBindings([]string{"Ctrl+Shift+R"})
	}
	reg.Add(&fyneterm.Action{
		ID:       ActionMobileRotate,
		Label:    fyneterm.ActionLabel("Rotate Screen"),
		Category: fyneterm.CategoryView,
		Defaults: rotateDefaults,
		Bindings: rotateDefaults,
		Enabled:  func() bool { return c.Mobile },
	})
	if err := c.ApplyBindings(reg); err != nil {
		// Ошибку разбора/конфликт уже вернул Validate/Setup; здесь -
		// умолчания, чтобы виджет не остался без управления.
		reg.ResetBindings()
	}
	return reg
}

func (c *Config) WidgetConfig(term *vt.Terminal) fyneterm.Config {
	kb, err := c.Keybindings.merge()
	if err != nil {
		kb = fyneterm.DefaultKeybindings()
	}
	resizeIndicator := true
	if c.Window.ResizeIndicator != nil {
		resizeIndicator = *c.Window.ResizeIndicator
	}
	// snapToCells читается приложением напрямую (cmd/cterm), т.к. требует
	// доступа к окну.
	_ = c.Window.SnapToCells
	bellMode, err := fyneterm.ParseBellMode(c.Terminal.Bell)
	if err != nil {
		bellMode = fyneterm.BellVisual
	}
	return fyneterm.Config{
		Actions:         c.Actions(),
		Keybindings:     kb,
		ResizeIndicator: resizeIndicator,
		BellMode:        bellMode,
		Terminal:        term,
		// Тема разрешается по конфигурации (имя/файл/каталог). Брать её у
		// движка нельзя: у НОВОЙ вкладки движок создан с темой по
		// умолчанию, и выбранная в настройках тема у новых вкладок
		// терялась (баг 0032). Если тему разрешить не удалось (битый
		// файл), остаётся тема движка - Setup уже сообщил об ошибке.
		Theme: widgetTheme(term, c.Theme),
		Font: fyneterm.FontConfig{
			Family:        c.Font.Family,
			File:          c.Font.File,
			Size:          c.Font.Size,
			Style:         c.Font.Style,
			SyntheticBold: c.Font.SyntheticBold,
			Zoom:          c.Font.Zoom,
			LineSpacing:   c.Font.LineSpacing,
		},
		Scrollback:        c.Terminal.ScrollbackLimit(),
		OSC52Policy:       c.Terminal.OSC52Policy(),
		AllowOSC52:        boolValue(c.Terminal.AllowOSC52, false),
		Graphics:          c.Terminal.GraphicsPolicy(),
		BracketedPasteOff: !boolValue(c.Terminal.BracketedPaste, true),
		Scrollbar:         scrollbarMode(c.Terminal.Scrollbar),
		Backspace:         backspaceCode(c.Terminal.Backspace),
		// OpacitySet обязателен: 0 - допустимое значение (100%
		// прозрачности), а нулевая конфигурация без признака означает
		// «не задано» (непрозрачный фон). Без этого сохранённая
		// прозрачность 100% после перезапуска превращалась в 0% (баг 0042).
		Opacity:            c.Window.Opacity,
		OpacitySet:         true,
		WallpaperDarken:    c.Window.WallpaperDarken,
		WallpaperBlur:      c.Window.WallpaperBlur,
		CopyOnSelect:       c.Terminal.CopyOnSelect,
		CopyOnSelectTarget: c.Terminal.CopyOnSelectTarget,
		MouseReporting:     c.Terminal.MouseReporting,
		// SPEC U4: плитка становится активной от нажатия ЛКМ и колеса
		// (умолчание; layout.focus-on-pointer: false - только по клику).
		FocusOnPointer: c.Layout.FocusOnPointerEnabled(),
		ScrollOnOutput: c.Terminal.ScrollOnOutputEnabled(),
		// Инверсия ради умолчания «включено» (как BracketedPasteOff).
		ScrollOnKeystrokeOff: !c.Terminal.ScrollOnKeystrokeEnabled(),
		// План 0063: в мобильном представлении вертикальная протяжка при
		// захваченной мыши листает программу колесом (как Termux).
		DragToWheel: dragToWheelEnabled(c.Terminal.DragToWheel, c.Mobile),
		// Alternate scroll включён по умолчанию (VTE/GNOME); ключ
		// terminal.alternate-scroll: false выключает (строгий xterm).
		AlternateScrollOff: c.Terminal.AlternateScroll != nil &&
			!*c.Terminal.AlternateScroll,
		// Мобильное представление: протяжка пальцем/ЛКМ листает историю,
		// как в Termux (SPEC-MOBILE M11a). На десктопе протяжка остаётся
		// выделением текста.
		TouchScroll: c.Mobile,
		CursorBlink: c.Terminal.CursorBlink,
		CursorStyle: cursorStyle(c.Terminal.CursorStyle),
	}
}

// cursorStyle переводит terminal.cursor-style в форму виджета; неизвестное
// значение - auto (Validate уже сообщил бы об ошибке).
func cursorStyle(v string) fyneterm.CursorStyle {
	style, err := fyneterm.ParseCursorStyle(v)
	if err != nil {
		return fyneterm.CursorNegative
	}
	return style
}

// EOF: "config.go"
