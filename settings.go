// File: "settings.go"

package cterm

import (
	"fmt"
	"math"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/tabtitle"
	"github.com/azorg/cterm/pkg/vt"

	"fyne.io/fyne/v2/lang"
)

// SettingsGroup - вкладка окна настроек (SPEC U2).
type SettingsGroup string

// Вкладки окна настроек (порядок - порядок вкладок в окне).
const (
	// GroupGeneral - оболочка, мышь, звонок, история.
	GroupGeneral SettingsGroup = "General"
	// GroupAppearance - шрифт, тема, прозрачность, подложка.
	GroupAppearance SettingsGroup = "Appearance"
	// GroupColors - редактор палитры темы (SPEC U2).
	GroupColors SettingsGroup = "Colors"
	// GroupKeyboard - редактор горячих клавиш (SPEC U2).
	GroupKeyboard SettingsGroup = "Keyboard"
	// GroupTabs - поведение вкладок (SPEC U3).
	GroupTabs SettingsGroup = "Tabs"
	// GroupLayout - раскладка: вкладки/плитки, пресеты, минимумы, жесты
	// (SPEC U4/L1-L10).
	GroupLayout SettingsGroup = "Layout"
	// GroupState - что сохраняется между запусками (SPEC C8/W7).
	GroupState SettingsGroup = "State"
	// GroupCompatibility - совместимость эмуляции.
	GroupCompatibility SettingsGroup = "Compatibility"
	// GroupAdvanced - пути, журнал, сброс.
	GroupAdvanced SettingsGroup = "Advanced"
)

// SettingsGroups - порядок вкладок окна настроек.
func SettingsGroups() []SettingsGroup {
	return []SettingsGroup{
		GroupGeneral, GroupAppearance, GroupColors, GroupKeyboard,
		GroupTabs, GroupLayout, GroupState, GroupCompatibility, GroupAdvanced,
	}
}

// SettingKind - тип значения настройки (определяет элемент управления).
type SettingKind int

// Типы настроек.
const (
	// SettingString - строка (Entry).
	SettingString SettingKind = iota
	// SettingBool - переключатель (Check).
	SettingBool
	// SettingInt - целое в диапазоне (Entry/Spinner).
	SettingInt
	// SettingFloat - дробное в диапазоне (Entry/Slider).
	SettingFloat
	// SettingEnum - одно из Options (Select).
	SettingEnum
	// SettingStrings - список строк через пробел (Entry, многострочный).
	SettingStrings
)

// Setting - описание одной настройки: связь ключа cterm.yaml с элементом
// окна настроек.
//
// Значение передаётся строкой: окно настроек - универсальная форма, а
// Get/Set переводят строку в поле конфигурации и обратно. Это позволяет
// проверить полноту покрытия ключей автоматически (SPEC U2 п.4).
type Setting struct {
	// Key - ключ конфигурации в точечной нотации ("terminal.scrollback").
	Key string

	// Group - вкладка окна настроек.
	Group SettingsGroup

	// Label - подпись элемента (английский, SPEC Q7).
	Label string

	// Help - пояснение (пустая строка - без пояснения).
	Help string

	// Kind - тип элемента управления.
	Kind SettingKind

	// Options - допустимые значения для SettingEnum.
	Options []string

	// Min, Max - пределы для SettingInt/SettingFloat (Max=0 - без предела).
	Min, Max float64

	// Get возвращает текущее значение из конфигурации.
	Get func(cfg *Config) string

	// Set записывает значение в конфигурацию (с проверкой диапазона).
	Set func(cfg *Config, value string) error

	// State сообщает, что значение живёт в файле состояния окна
	// (window.yaml), а не в cterm.yaml (SPEC C8/W7).
	State bool

	// Hidden - ключ НЕ выводится отдельной строкой формы: его значение
	// редактируется в другом месте (например, размер и начертание шрифта -
	// в диалоге «Выбрать…» строки font.family). Ключ остаётся в Settings
	// (YAML, --help, проверка полноты покрытия), но без дублирования
	// элемента управления на форме (замечание пользователя 2026.11.21).
	Hidden bool
}

// Value возвращает значение настройки для конфигурации.
func (s Setting) Value(cfg *Config) string {
	if s.Get == nil {
		return ""
	}
	return s.Get(cfg)
}

// Apply записывает строковое значение в конфигурацию.
func (s Setting) Apply(cfg *Config, value string) error {
	if s.Set == nil {
		return fmt.Errorf("%w: setting %q is read-only", ErrBadConfig, s.Key)
	}
	return s.Set(cfg, value)
}

// boolPtr возвращает указатель на bool (для полей «не задано/задано»).
func boolPtr(v bool) *bool { return &v }

// boolValue разворачивает указатель с умолчанием def.
func boolValue(p *bool, def bool) bool {
	if p == nil {
		return def
	}
	return *p
}

// keyboardSettings - вкладка «Клавиатура»: привязки действий терминала
// (SPEC U2 п.7).
//
// Одна строка формы = одно действие: подпись - что делает, значение -
// список сочетаний через пробел (пусто - действие отключено). Применение
// проверяет конфликты (одно сочетание на два действия - ошибка) через
// реестр действий (fyneterm.Registry.Conflicts).
func keyboardSettings() []Setting {
	type item struct {
		key   string
		label string
		get   func(*Config) []string
		set   func(*Config, []string)
	}
	items := []item{
		{"zoom-in", "Increase font size",
			func(c *Config) []string { return c.Keybindings.ZoomIn },
			func(c *Config, v []string) { c.Keybindings.ZoomIn = v }},
		{"zoom-out", "Decrease font size",
			func(c *Config) []string { return c.Keybindings.ZoomOut },
			func(c *Config, v []string) { c.Keybindings.ZoomOut = v }},
		{"zoom-reset", "Reset font size",
			func(c *Config) []string { return c.Keybindings.ZoomReset },
			func(c *Config, v []string) { c.Keybindings.ZoomReset = v }},
		{"opacity-up", "Increase opacity",
			func(c *Config) []string { return c.Keybindings.OpacityUp },
			func(c *Config, v []string) { c.Keybindings.OpacityUp = v }},
		{"opacity-down", "Decrease opacity",
			func(c *Config) []string { return c.Keybindings.OpacityDown },
			func(c *Config, v []string) { c.Keybindings.OpacityDown = v }},
		{"opacity-reset", "Reset opacity",
			func(c *Config) []string { return c.Keybindings.OpacityReset },
			func(c *Config, v []string) { c.Keybindings.OpacityReset = v }},
		{"fullscreen", "Toggle fullscreen",
			func(c *Config) []string { return c.Keybindings.FullScreen },
			func(c *Config, v []string) { c.Keybindings.FullScreen = v }},
		{"tab-new", "New tab",
			func(c *Config) []string { return c.Keybindings.TabNew },
			func(c *Config, v []string) { c.Keybindings.TabNew = v }},
		{"tab-close", "Close tab",
			func(c *Config) []string { return c.Keybindings.TabClose },
			func(c *Config, v []string) { c.Keybindings.TabClose = v }},
		{"tab-next", "Next tab",
			func(c *Config) []string { return c.Keybindings.TabNext },
			func(c *Config, v []string) { c.Keybindings.TabNext = v }},
		{"tab-prev", "Previous tab",
			func(c *Config) []string { return c.Keybindings.TabPrev },
			func(c *Config, v []string) { c.Keybindings.TabPrev = v }},
		{"tab-last", "Last tab",
			func(c *Config) []string { return c.Keybindings.TabLast },
			func(c *Config, v []string) { c.Keybindings.TabLast = v }},
		{"tab-select", "Select tab by number",
			func(c *Config) []string { return c.Keybindings.TabSelect },
			func(c *Config, v []string) { c.Keybindings.TabSelect = v }},
		{"tab-move-left", "Move tab left",
			func(c *Config) []string { return c.Keybindings.TabMoveLeft },
			func(c *Config, v []string) { c.Keybindings.TabMoveLeft = v }},
		{"tab-move-right", "Move tab right",
			func(c *Config) []string { return c.Keybindings.TabMoveRight },
			func(c *Config, v []string) { c.Keybindings.TabMoveRight = v }},
		{"tab-move-first", "Move tab to first",
			func(c *Config) []string { return c.Keybindings.TabMoveFirst },
			func(c *Config, v []string) { c.Keybindings.TabMoveFirst = v }},
		{"tab-move-last", "Move tab to last",
			func(c *Config) []string { return c.Keybindings.TabMoveLast },
			func(c *Config, v []string) { c.Keybindings.TabMoveLast = v }},
		{"tab-move-to", "Move tab to position N (1..10)",
			func(c *Config) []string { return c.Keybindings.TabMoveTo },
			func(c *Config, v []string) { c.Keybindings.TabMoveTo = v }},
		{"layout-tile", "Tabs / Tiles",
			func(c *Config) []string { return c.Keybindings.LayoutTile },
			func(c *Config, v []string) { c.Keybindings.LayoutTile = v }},
		{"layout-split-h", "Split right",
			func(c *Config) []string { return c.Keybindings.LayoutSplitH },
			func(c *Config, v []string) { c.Keybindings.LayoutSplitH = v }},
		{"layout-split-v", "Split down",
			func(c *Config) []string { return c.Keybindings.LayoutSplitV },
			func(c *Config, v []string) { c.Keybindings.LayoutSplitV = v }},
		{"layout-cycle", "Next layout",
			func(c *Config) []string { return c.Keybindings.LayoutCycle },
			func(c *Config, v []string) { c.Keybindings.LayoutCycle = v }},
		{"layout-resize-left", "Resize pane left",
			func(c *Config) []string { return c.Keybindings.LayoutResizeLeft },
			func(c *Config, v []string) { c.Keybindings.LayoutResizeLeft = v }},
		{"layout-resize-right", "Resize pane right",
			func(c *Config) []string { return c.Keybindings.LayoutResizeRight },
			func(c *Config, v []string) { c.Keybindings.LayoutResizeRight = v }},
		{"layout-resize-up", "Resize pane up",
			func(c *Config) []string { return c.Keybindings.LayoutResizeUp },
			func(c *Config, v []string) { c.Keybindings.LayoutResizeUp = v }},
		{"layout-resize-down", "Resize pane down",
			func(c *Config) []string { return c.Keybindings.LayoutResizeDown },
			func(c *Config, v []string) { c.Keybindings.LayoutResizeDown = v }},
		{"layout-zoom", "Zoom pane",
			func(c *Config) []string { return c.Keybindings.LayoutZoom },
			func(c *Config, v []string) { c.Keybindings.LayoutZoom = v }},
		{"layout-equalize", "Equalize panes",
			func(c *Config) []string { return c.Keybindings.LayoutEqualize },
			func(c *Config, v []string) { c.Keybindings.LayoutEqualize = v }},
		{"layout-focus-left", "Focus pane left",
			func(c *Config) []string { return c.Keybindings.LayoutFocusLeft },
			func(c *Config, v []string) { c.Keybindings.LayoutFocusLeft = v }},
		{"layout-focus-right", "Focus pane right",
			func(c *Config) []string { return c.Keybindings.LayoutFocusRight },
			func(c *Config, v []string) { c.Keybindings.LayoutFocusRight = v }},
		{"layout-focus-up", "Focus pane up",
			func(c *Config) []string { return c.Keybindings.LayoutFocusUp },
			func(c *Config, v []string) { c.Keybindings.LayoutFocusUp = v }},
		{"layout-focus-down", "Focus pane down",
			func(c *Config) []string { return c.Keybindings.LayoutFocusDown },
			func(c *Config, v []string) { c.Keybindings.LayoutFocusDown = v }},
		{"help", "User manual",
			func(c *Config) []string { return c.Keybindings.Help },
			func(c *Config, v []string) { c.Keybindings.Help = v }},
		{"settings", "Preferences",
			func(c *Config) []string { return c.Keybindings.Settings },
			func(c *Config, v []string) { c.Keybindings.Settings = v }},
		{"osk-toggle", "On-screen keyboard",
			func(c *Config) []string { return c.Keybindings.OSKToggle },
			func(c *Config, v []string) { c.Keybindings.OSKToggle = v }},
		{"osk-keys-up", "Increase keys (on-screen keyboard)",
			func(c *Config) []string { return c.Keybindings.OSKKeysUp },
			func(c *Config, v []string) { c.Keybindings.OSKKeysUp = v }},
		{"osk-keys-down", "Decrease keys (on-screen keyboard)",
			func(c *Config) []string { return c.Keybindings.OSKKeysDown },
			func(c *Config, v []string) { c.Keybindings.OSKKeysDown = v }},
		{"osk-keys-reset", "Reset keys (on-screen keyboard)",
			func(c *Config) []string { return c.Keybindings.OSKKeysReset },
			func(c *Config, v []string) { c.Keybindings.OSKKeysReset = v }},
		{"mobile-rotate", "Rotate screen (mobile)",
			func(c *Config) []string { return c.Keybindings.MobileRotate },
			func(c *Config, v []string) { c.Keybindings.MobileRotate = v }},
		{"copy", "Copy",
			func(c *Config) []string { return c.Keybindings.Copy },
			func(c *Config, v []string) { c.Keybindings.Copy = v }},
		{"paste", "Paste",
			func(c *Config) []string { return c.Keybindings.Paste },
			func(c *Config, v []string) { c.Keybindings.Paste = v }},
		{"select-all", "Select all",
			func(c *Config) []string { return c.Keybindings.SelectAll },
			func(c *Config, v []string) { c.Keybindings.SelectAll = v }},
		{"clear", "Clear",
			func(c *Config) []string { return c.Keybindings.Clear },
			func(c *Config, v []string) { c.Keybindings.Clear = v }},
		{"scroll-line-up", "Scroll up one line",
			func(c *Config) []string { return c.Keybindings.ScrollLineUp },
			func(c *Config, v []string) { c.Keybindings.ScrollLineUp = v }},
		{"scroll-line-down", "Scroll down one line",
			func(c *Config) []string { return c.Keybindings.ScrollLineDown },
			func(c *Config, v []string) { c.Keybindings.ScrollLineDown = v }},
		{"scroll-up", "Scroll up one page",
			func(c *Config) []string { return c.Keybindings.ScrollUp },
			func(c *Config, v []string) { c.Keybindings.ScrollUp = v }},
		{"scroll-down", "Scroll down one page",
			func(c *Config) []string { return c.Keybindings.ScrollDown },
			func(c *Config, v []string) { c.Keybindings.ScrollDown = v }},
		{"scroll-top", "Scroll to top",
			func(c *Config) []string { return c.Keybindings.ScrollTop },
			func(c *Config, v []string) { c.Keybindings.ScrollTop = v }},
		{"scroll-bottom", "Scroll to bottom",
			func(c *Config) []string { return c.Keybindings.ScrollBottom },
			func(c *Config, v []string) { c.Keybindings.ScrollBottom = v }},
	}
	out := make([]Setting, 0, len(items))
	for _, it := range items {
		it := it
		out = append(out, Setting{
			Key:   "keybindings." + it.key,
			Group: GroupKeyboard,
			Label: it.label,
			Kind:  SettingStrings,
			Help:  lang.L("Empty disables the action"), Get: func(cfg *Config) string {
				return strings.Join(it.get(cfg), " ")
			},
			Set: func(cfg *Config, v string) error {
				list := strings.Fields(v)
				if len(list) == 0 {
					it.set(cfg, []string{})
					return nil
				}
				if _, err := fyneterm.ParseBindings(list); err != nil {
					return err
				}
				it.set(cfg, list)
				return nil
			},
		})
	}
	return out
}

// Settings возвращает описания настроек, доступных в окне (SPEC U2).
//
// Состав пополняется по мере реализации вкладок; ключи, которых здесь
// ещё нет, перечислены в SettingsPending и проверяются тестом
// (Test_Settings_AllKeysCovered): новый ключ конфигурации не должен
// появляться в cterm.yaml без элемента в окне настроек.
func Settings() []Setting {
	out := append(generalSettings(), appearanceSettings()...)
	out = append(out, keyboardSettings()...)
	out = append(out, tabsSettings()...)
	out = append(out, layoutSettings()...)
	out = append(out, logSettings()...)
	out = append(out, compatibilitySettings()...)
	return append(out, stateSettings()...)
}

// layoutSettings - вкладка «Раскладка» (SPEC U4): режим, пресет сетки,
// минимумы клеток и перетаскивание плиток.
func layoutSettings() []Setting {
	parseInt := func(key, v string, lo, hi int) (int, error) {
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil || n < lo || n > hi {
			return 0, fmt.Errorf("%w: %s: %q (want %d..%d)",
				ErrBadConfig, key, v, lo, hi)
		}
		return n, nil
	}
	return []Setting{
		{
			Key: "layout.mode", Group: GroupLayout,
			Label: lang.L("Layout mode"), Kind: SettingEnum,
			Options: []string{LayoutTabs, LayoutTiles},
			Help:    lang.L("tabs - classic; tiles - split panes"),
			Get:     func(cfg *Config) string { return cfg.Layout.Mode },
			Set: func(cfg *Config, v string) error {
				v = strings.TrimSpace(v)
				if v != LayoutTabs && v != LayoutTiles {
					return fmt.Errorf("%w: layout.mode: %q", ErrBadConfig, v)
				}
				cfg.Layout.Mode = v
				return nil
			},
		},
		{
			Key: "layout.preset", Group: GroupLayout,
			Label: lang.L("Grid preset"), Kind: SettingEnum,
			Options: []string{"1x1", "2x1", "1x2", "2x2", "3x2", "4x2"},
			Help:    lang.L("grid used when switching to tiles"),
			Get:     func(cfg *Config) string { return cfg.Layout.PresetName() },
			Set: func(cfg *Config, v string) error {
				v = strings.TrimSpace(v)
				if _, _, err := fyneterm.ParsePreset(v); err != nil {
					return err
				}
				if v == "1x1" {
					v = ""
				}
				cfg.Layout.Preset = v
				return nil
			},
		},
		{
			Key: "layout.min-cols", Group: GroupLayout,
			Label: lang.L("Minimum pane columns"), Kind: SettingInt,
			Min: 1, Max: 8,
			Get: func(cfg *Config) string {
				return strconv.Itoa(cfg.Layout.MinCols)
			},
			Set: func(cfg *Config, v string) error {
				n, err := parseInt("layout.min-cols", v, 1, 8)
				if err != nil {
					return err
				}
				cfg.Layout.MinCols = n
				return nil
			},
		},
		{
			Key: "layout.min-rows", Group: GroupLayout,
			Label: lang.L("Minimum pane rows"), Kind: SettingInt,
			Min: 1, Max: 8,
			Get: func(cfg *Config) string {
				return strconv.Itoa(cfg.Layout.MinRows)
			},
			Set: func(cfg *Config, v string) error {
				n, err := parseInt("layout.min-rows", v, 1, 8)
				if err != nil {
					return err
				}
				cfg.Layout.MinRows = n
				return nil
			},
		},
		{
			Key: "layout.drag", Group: GroupLayout,
			Label: lang.L("Drag panes by grip"), Kind: SettingBool,
			Help: lang.L("off - panes can only be moved by menu/keys"),
			Get: func(cfg *Config) string {
				return strconv.FormatBool(cfg.Layout.DragEnabled())
			},
			Set: func(cfg *Config, v string) error {
				b, err := strconv.ParseBool(v)
				if err != nil {
					return fmt.Errorf("%w: layout.drag: %v", ErrBadConfig, err)
				}
				cfg.Layout.Drag = &b
				return nil
			},
		},
		{
			Key: "layout.focus-on-pointer", Group: GroupLayout,
			Label: lang.L("Focus panes on press and scroll"), Kind: SettingBool,
			Help: lang.L("on - mouse press, selection and wheel activate the pane; off - only a click"),
			Get: func(cfg *Config) string {
				return strconv.FormatBool(cfg.Layout.FocusOnPointerEnabled())
			},
			Set: func(cfg *Config, v string) error {
				b, err := strconv.ParseBool(v)
				if err != nil {
					return fmt.Errorf("%w: layout.focus-on-pointer: %v",
						ErrBadConfig, err)
				}
				cfg.Layout.FocusOnPointer = &b
				return nil
			},
		},
		{
			Key: "layout.pane-numbers", Group: GroupLayout,
			Label: lang.L("Pane numbers"), Kind: SettingBool,
			Help: lang.L("Ordinal in the bottom-right corner (hidden for one pane)"),
			Get: func(cfg *Config) string {
				return strconv.FormatBool(cfg.Layout.PaneNumbersEnabled())
			},
			Set: func(cfg *Config, v string) error {
				b, err := strconv.ParseBool(v)
				if err != nil {
					return fmt.Errorf("%w: layout.pane-numbers: %v",
						ErrBadConfig, err)
				}
				cfg.Layout.PaneNumbers = &b
				return nil
			},
		},
	}
}

// logSettings - вкладка «Дополнительно»: журнал приложения (SPEC Q8).
//
// Все параметры журнала применяются по кнопке «Применить»/«ОК» окна
// настроек. Уровень можно сменить без перезапуска; файл, поток, формат и
// ротация вступают в силу при следующем запуске - перенастроить уже
// открытый журнал без потери записей нельзя, о чём предупреждает Help.
func logSettings() []Setting {
	parseBool := func(key, v string) (bool, error) {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return false, fmt.Errorf("%w: %s: %v", ErrBadConfig, key, err)
		}
		return b, nil
	}
	parseNum := func(key, v string) (int, error) {
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			return 0, fmt.Errorf("%w: %s: %v", ErrBadConfig, key, err)
		}
		if n < 0 {
			return 0, fmt.Errorf("%w: %s must not be negative",
				ErrBadConfig, key)
		}
		return n, nil
	}
	return []Setting{
		{
			// Каталог пользовательских тем (SPEC W6, U2 п.10): тот же,
			// что задаёт флаг --theme-dir. Применяется при следующем
			// запуске: тема разрешается на старте (ResolveTheme).
			Key: "theme.dir", Group: GroupAdvanced,
			Label: lang.L("Themes directory"), Kind: SettingString,
			Help: lang.L("Used by --theme <name>; applies on restart"),
			Get:  func(cfg *Config) string { return cfg.Theme.Dir },
			Set: func(cfg *Config, v string) error {
				cfg.Theme.Dir = strings.TrimSpace(v)
				return nil
			},
		},
		{
			Key: "log.level", Group: GroupAdvanced,
			Label: lang.L("Log level"), Kind: SettingEnum,
			Options: LogLevels(),
			Get:     func(cfg *Config) string { return cfg.Log.Level },
			Set: func(cfg *Config, v string) error {
				v = strings.ToLower(strings.TrimSpace(v))
				if !containsValue(LogLevels(), v) {
					return fmt.Errorf("%w: log.level %q: want one of %s",
						ErrBadConfig, v, strings.Join(LogLevels(), ", "))
				}
				cfg.Log.Level = v
				return nil
			},
		},
		{
			Key: "log.file", Group: GroupAdvanced,
			Label: lang.L("Log file"), Help: lang.L("Empty - stream only (applies on restart)"),
			Kind: SettingString,
			Get:  func(cfg *Config) string { return cfg.Log.File },
			Set: func(cfg *Config, v string) error {
				cfg.Log.File = strings.TrimSpace(v)
				return nil
			},
		},
		{
			Key: "log.file-mode", Group: GroupAdvanced,
			Label: lang.L("Log file mode"), Kind: SettingEnum,
			Options: []string{"0600", "0640", "0644"},
			Help:    lang.L("Octal permissions (applies on restart)"),
			Get:     func(cfg *Config) string { return cfg.Log.FileMode },
			Set: func(cfg *Config, v string) error {
				v = strings.TrimSpace(v)
				if _, err := strconv.ParseUint(v, 8, 32); err != nil {
					return fmt.Errorf("%w: log.file-mode %q: want octal like 0640",
						ErrBadConfig, v)
				}
				cfg.Log.FileMode = v
				return nil
			},
		},
		{
			Key: "log.pipe", Group: GroupAdvanced,
			Label: lang.L("Log stream"), Kind: SettingEnum,
			Options: LogPipes(), Help: lang.L("Applies on restart"),
			Get: func(cfg *Config) string { return cfg.Log.Pipe },
			Set: func(cfg *Config, v string) error {
				v = strings.ToLower(strings.TrimSpace(v))
				if !containsValue(LogPipes(), v) {
					return fmt.Errorf("%w: log.pipe %q: want stdout, stderr or null",
						ErrBadConfig, v)
				}
				cfg.Log.Pipe = v
				return nil
			},
		},
		{
			Key: "log.format", Group: GroupAdvanced,
			Label: lang.L("Log format"), Kind: SettingEnum,
			Options: LogFormats(), Help: lang.L("Applies on restart"),
			Get: func(cfg *Config) string { return cfg.Log.Format },
			Set: func(cfg *Config, v string) error {
				v = strings.ToLower(strings.TrimSpace(v))
				if !containsValue(LogFormats(), v) {
					return fmt.Errorf("%w: log.format %q: want one of %s",
						ErrBadConfig, v, strings.Join(LogFormats(), ", "))
				}
				cfg.Log.Format = v
				return nil
			},
		},
		{
			Key: "log.rotate", Group: GroupAdvanced,
			Label: lang.L("Rotate log file"), Kind: SettingBool,
			Help: lang.L("Applies on restart"),
			Get: func(cfg *Config) string {
				return strconv.FormatBool(cfg.Log.RotateEnabled())
			},
			Set: func(cfg *Config, v string) error {
				b, err := parseBool("log.rotate", v)
				if err != nil {
					return err
				}
				cfg.Log.Rotate = boolPtr(b)
				return nil
			},
		},
		{
			Key: "log.rotate-max-size", Group: GroupAdvanced,
			Label: lang.L("Rotate: max size, MB"), Kind: SettingInt,
			Min: 0, Max: 100000,
			Help: lang.L("0 - default 10 MB (applies on restart)"),
			Get: func(cfg *Config) string {
				return strconv.Itoa(cfg.Log.RotateMaxSizeValue())
			},
			Set: func(cfg *Config, v string) error {
				n, err := parseNum("log.rotate-max-size", v)
				if err != nil {
					return err
				}
				cfg.Log.RotateMaxSize = n
				return nil
			},
		},
		{
			Key: "log.rotate-max-backups", Group: GroupAdvanced,
			Label: lang.L("Rotate: max backups"), Kind: SettingInt,
			Min: 0, Max: 100000,
			Help: lang.L("0 - default 100 files (applies on restart)"),
			Get: func(cfg *Config) string {
				return strconv.Itoa(cfg.Log.RotateMaxBackupsValue())
			},
			Set: func(cfg *Config, v string) error {
				n, err := parseNum("log.rotate-max-backups", v)
				if err != nil {
					return err
				}
				cfg.Log.RotateMaxBackups = n
				return nil
			},
		},
		{
			Key: "log.rotate-max-age", Group: GroupAdvanced,
			Label: lang.L("Rotate: max age, days"), Kind: SettingInt,
			Min: 0, Max: 100000,
			Help: lang.L("0 - default 10 days (applies on restart)"),
			Get: func(cfg *Config) string {
				return strconv.Itoa(cfg.Log.RotateMaxAgeValue())
			},
			Set: func(cfg *Config, v string) error {
				n, err := parseNum("log.rotate-max-age", v)
				if err != nil {
					return err
				}
				cfg.Log.RotateMaxAge = n
				return nil
			},
		},
	}
}

// tabsSettings - вкладка «Вкладки»: вид панели вкладок (SPEC U3 п.2).
//
// Сами вкладки (создать/закрыть/переключить) - это действия реестра,
// их привязки редактируются на вкладке «Клавиатура». Здесь - порог
// показа панели, её положение и компактный режим; всё применяется к
// уже открытой панели (по кнопке «Применить»/«ОК»).
func tabsSettings() []Setting {
	return []Setting{
		{
			Key: "tabs.min", Group: GroupTabs,
			Label: lang.L("Show tab bar from"),
			Help:  lang.L("1 - always, 2 - from two tabs"),
			Kind:  SettingInt, Min: 1, Max: 100,
			Get: func(cfg *Config) string {
				return strconv.Itoa(cfg.Tabs.MinTabs())
			},
			Set: func(cfg *Config, v string) error {
				n, err := strconv.Atoi(strings.TrimSpace(v))
				if err != nil {
					return fmt.Errorf("%w: tabs.min: %v", ErrBadConfig, err)
				}
				if n < 1 || n > 100 {
					return fmt.Errorf("%w: tabs.min %d out of range 1..100",
						ErrBadConfig, n)
				}
				cfg.Tabs.Min = n
				return nil
			},
		},
		{
			Key: "tabs.position", Group: GroupTabs,
			Label: lang.L("Tab bar position"), Kind: SettingEnum,
			Options: []string{TabsTop, TabsBottom},
			Get:     func(cfg *Config) string { return cfg.Tabs.BarPosition() },
			Set: func(cfg *Config, v string) error {
				switch strings.ToLower(strings.TrimSpace(v)) {
				case TabsTop:
					cfg.Tabs.Position = TabsTop
				case TabsBottom:
					cfg.Tabs.Position = TabsBottom
				default:
					return fmt.Errorf("%w: tabs.position %q: want %q or %q",
						ErrBadConfig, v, TabsTop, TabsBottom)
				}
				return nil
			},
		},
		{
			Key: "tabs.confirm-close", Group: GroupTabs,
			Label: lang.L("Confirm closing a running tab"),
			Help:  lang.L("Ask before a tab with a running process is closed"),
			Kind:  SettingBool,
			Get: func(cfg *Config) string {
				return strconv.FormatBool(cfg.Tabs.ConfirmCloseMode())
			},
			Set: func(cfg *Config, v string) error {
				b, err := strconv.ParseBool(v)
				if err != nil {
					return fmt.Errorf("%w: tabs.confirm-close: %v",
						ErrBadConfig, err)
				}
				cfg.Tabs.ConfirmClose = boolPtr(b)
				return nil
			},
		},
		{
			Key: "window.confirm-close", Group: GroupTabs,
			Label: lang.L("Confirm closing the window"),
			Help:  lang.L("Ask before the window with running sessions is closed"),
			Kind:  SettingBool,
			Get: func(cfg *Config) string {
				return strconv.FormatBool(cfg.Window.ConfirmCloseMode())
			},
			Set: func(cfg *Config, v string) error {
				b, err := strconv.ParseBool(v)
				if err != nil {
					return fmt.Errorf("%w: window.confirm-close: %v",
						ErrBadConfig, err)
				}
				cfg.Window.ConfirmClose = boolPtr(b)
				return nil
			},
		},
		{
			Key: "tabs.compact", Group: GroupTabs,
			Label: lang.L("Compact tab bar"),
			Help:  lang.L("Tighter bar: less padding, smaller icons, same font; close buttons stay"), Kind: SettingBool,
			Get: func(cfg *Config) string {
				return strconv.FormatBool(cfg.Tabs.CompactMode())
			},
			Set: func(cfg *Config, v string) error {
				b, err := strconv.ParseBool(v)
				if err != nil {
					return fmt.Errorf("%w: tabs.compact: %v", ErrBadConfig, err)
				}
				cfg.Tabs.Compact = boolPtr(b)
				return nil
			},
		},
		{
			// Что писать на вкладке (SPEC U3 п.7): в auto подпись меняется
			// при каждом cd и запуске программы, а вместе с ней - ширина
			// панели. На планшете удобнее фиксированный источник
			// (program/cwd), чтобы кнопки не «прыгали» под пальцем.
			Key: "tabs.title-mode", Group: GroupTabs,
			Label: lang.L("Tab title"), Kind: SettingEnum,
			Options: []string{string(tabtitle.Auto), string(tabtitle.OSC),
				string(tabtitle.Program), string(tabtitle.Cwd),
				string(tabtitle.Number)},
			Help: lang.L("auto - program title (OSC), then process name, then directory; osc|program|cwd|number - one source only"),
			Get: func(cfg *Config) string {
				return string(cfg.Tabs.TitleModeValue())
			},
			Set: func(cfg *Config, v string) error {
				m, err := tabtitle.Parse(v)
				if err != nil {
					return fmt.Errorf("%w: tabs.title-mode: %v", ErrBadConfig, err)
				}
				cfg.Tabs.TitleMode = string(m)
				return nil
			},
		},
		{
			Key: "tabs.title-number", Group: GroupTabs,
			Label: lang.L("Tab number in the title"),
			Help:  lang.L("Prefix like «2 · htop», on by default: a hint for Super+1..9 and Ctrl+PageUp/Down"),
			Kind:  SettingBool,
			Get: func(cfg *Config) string {
				return strconv.FormatBool(cfg.Tabs.TitleNumberEnabled())
			},
			Set: func(cfg *Config, v string) error {
				b, err := strconv.ParseBool(v)
				if err != nil {
					return fmt.Errorf("%w: tabs.title-number: %v", ErrBadConfig, err)
				}
				cfg.Tabs.TitleNumber = boolPtr(b)
				return nil
			},
		},
	}
}

// generalSettings - вкладка «Общие».
func generalSettings() []Setting {
	return []Setting{
		{
			Key: "terminal.command", Group: GroupGeneral,
			Label: lang.L("Command"), Help: lang.L("Command instead of the shell"),
			Kind: SettingStrings,
			Get: func(cfg *Config) string {
				return strings.Join(cfg.Terminal.Command, " ")
			},
			Set: func(cfg *Config, v string) error {
				cfg.Terminal.Command = splitFields(v)
				return nil
			},
		},
		{
			Key: "terminal.workdir", Group: GroupGeneral,
			Label: lang.L("Working directory"), Kind: SettingString,
			Get: func(cfg *Config) string { return cfg.Terminal.WorkDir },
			Set: func(cfg *Config, v string) error {
				cfg.Terminal.WorkDir = strings.TrimSpace(v)
				return nil
			},
		},
		{
			Key: "terminal.login", Group: GroupGeneral,
			Label: lang.L("Login shell"), Kind: SettingBool,
			Get: func(cfg *Config) string { return fmt.Sprint(cfg.Terminal.Login) },
			Set: func(cfg *Config, v string) error {
				b, err := strconv.ParseBool(v)
				if err != nil {
					return fmt.Errorf("%w: login: %v", ErrBadConfig, err)
				}
				cfg.Terminal.Login = b
				return nil
			},
		},
		{
			// --wait: cterm завершается с кодом возврата программы (для
			// скриптов, SPEC C4).
			Key: "terminal.wait", Group: GroupGeneral,
			Label: lang.L("Return the command exit code"), Kind: SettingBool,
			Help: lang.L("With --wait cterm exits with the command's status"),
			Get:  func(cfg *Config) string { return fmt.Sprint(cfg.Terminal.Wait) },
			Set: func(cfg *Config, v string) error {
				b, err := strconv.ParseBool(v)
				if err != nil {
					return fmt.Errorf("%w: terminal.wait: %v", ErrBadConfig, err)
				}
				cfg.Terminal.Wait = b
				return nil
			},
		},
		{
			Key: "terminal.hold", Group: GroupGeneral,
			Label: lang.L("Keep window open on exit"), Kind: SettingBool,
			Get: func(cfg *Config) string { return fmt.Sprint(cfg.Terminal.Hold) },
			Set: func(cfg *Config, v string) error {
				b, err := strconv.ParseBool(v)
				if err != nil {
					return fmt.Errorf("%w: hold: %v", ErrBadConfig, err)
				}
				cfg.Terminal.Hold = b
				return nil
			},
		},
		{
			Key: "terminal.term", Group: GroupGeneral,
			Label: lang.L("TERM value"), Kind: SettingString,
			Get: func(cfg *Config) string { return cfg.Terminal.Term },
			Set: func(cfg *Config, v string) error {
				v = strings.TrimSpace(v)
				if v == "" {
					return fmt.Errorf("%w: TERM must not be empty", ErrBadConfig)
				}
				cfg.Terminal.Term = v
				return nil
			},
		},
		{
			Key: "terminal.scrollback", Group: GroupGeneral,
			Label: lang.L("Scrollback lines"), Kind: SettingInt,
			Min: ScrollbackUnlimited, Max: 10000000,
			Help: lang.L("-1: unlimited (limited by memory), 0: no history"),
			Get: func(cfg *Config) string {
				return strconv.Itoa(cfg.Terminal.Scrollback)
			},
			Set: func(cfg *Config, v string) error {
				n, err := strconv.Atoi(strings.TrimSpace(v))
				if err != nil || n < ScrollbackUnlimited {
					return fmt.Errorf("%w: scrollback: %q", ErrBadConfig, v)
				}
				cfg.Terminal.Scrollback = n
				return nil
			},
		},
		{
			// SPEC U8/S3: что делать с «небезопасной» вставкой.
			Key: "terminal.unsafe-paste", Group: GroupGeneral,
			Label: lang.L("Unsafe paste"), Kind: SettingEnum,
			Options: []string{"warn", "allow", "block"},
			Help:    lang.L("warn: ask before pasting commands; allow: always paste; block: never paste"),
			Get: func(cfg *Config) string {
				return cfg.Terminal.UnsafePasteMode()
			},
			Set: func(cfg *Config, v string) error {
				m := strings.ToLower(strings.TrimSpace(v))
				if m != "warn" && m != "allow" && m != "block" {
					return fmt.Errorf("%w: unsafe-paste: %q",
						ErrBadConfig, v)
				}
				cfg.Terminal.UnsafePaste = m
				return nil
			},
		},
		{
			// U-7б: «Scroll on output» - возвращаться к низу при выводе.
			Key: "terminal.scroll-on-output", Group: GroupGeneral,
			Label: lang.L("Scroll on output"), Kind: SettingBool,
			Get: func(cfg *Config) string {
				return strconv.FormatBool(
					cfg.Terminal.ScrollOnOutputEnabled())
			},
			Set: func(cfg *Config, v string) error {
				b, err := strconv.ParseBool(strings.TrimSpace(v))
				if err != nil {
					return fmt.Errorf("%w: scroll-on-output: %v",
						ErrBadConfig, err)
				}
				cfg.Terminal.ScrollOnOutput = &b
				return nil
			},
		},
		{
			// U-7б: «Scroll on keystroke» - ввод возвращает к приглашению.
			Key: "terminal.scroll-on-keystroke", Group: GroupGeneral,
			Label: lang.L("Scroll on keystroke"), Kind: SettingBool,
			Get: func(cfg *Config) string {
				return strconv.FormatBool(
					cfg.Terminal.ScrollOnKeystrokeEnabled())
			},
			Set: func(cfg *Config, v string) error {
				b, err := strconv.ParseBool(strings.TrimSpace(v))
				if err != nil {
					return fmt.Errorf("%w: scroll-on-keystroke: %v",
						ErrBadConfig, err)
				}
				cfg.Terminal.ScrollOnKeystroke = &b
				return nil
			},
		},
		{
			Key: "terminal.copy-on-select", Group: GroupGeneral,
			Label: lang.L("Copy on select"), Kind: SettingBool,
			Get: func(cfg *Config) string {
				return fmt.Sprint(cfg.Terminal.CopyOnSelect)
			},
			Set: func(cfg *Config, v string) error {
				b, err := strconv.ParseBool(v)
				if err != nil {
					return fmt.Errorf("%w: copy-on-select: %v", ErrBadConfig, err)
				}
				cfg.Terminal.CopyOnSelect = b
				return nil
			},
		},
		{
			Key: "terminal.copy-on-select-target", Group: GroupGeneral,
			Label: lang.L("Copy on select target"), Kind: SettingEnum,
			Options: []string{"auto", "primary", "clipboard", "both", "off"},
			Help:    lang.L("auto: primary when Copy on select is on"),
			Get: func(cfg *Config) string {
				v := strings.ToLower(strings.TrimSpace(
					cfg.Terminal.CopyOnSelectTarget))
				if v == "" {
					return "auto"
				}
				return v
			},
			Set: func(cfg *Config, v string) error {
				v = strings.ToLower(strings.TrimSpace(v))
				switch v {
				case "auto", "primary", "clipboard", "both", "off":
				default:
					return fmt.Errorf("%w: copy-on-select-target: %q",
						ErrBadConfig, v)
				}
				cfg.Terminal.CopyOnSelectTarget = v
				return nil
			},
		},
		{
			Key: "terminal.mouse-reporting", Group: GroupGeneral,
			Label: lang.L("Mouse reporting"), Kind: SettingBool,
			Get: func(cfg *Config) string {
				return fmt.Sprint(cfg.Terminal.MouseReporting)
			},
			Set: func(cfg *Config, v string) error {
				b, err := strconv.ParseBool(v)
				if err != nil {
					return fmt.Errorf("%w: mouse-reporting: %v",
						ErrBadConfig, err)
				}
				cfg.Terminal.MouseReporting = b
				return nil
			},
		},
		{
			// Прокрутка при захваченной программой мыши (план 0063 P2):
			// в мобильном режиме вертикальная протяжка листает программу
			// колесом, как в Termux/Android.
			Key: "terminal.drag-to-wheel", Group: GroupGeneral,
			Label: lang.L("Drag scroll to wheel"), Kind: SettingEnum,
			Options: []string{"auto", "on", "off"},
			Help:    lang.L("auto: on in mobile mode (drag scrolls fullscreen apps)"),
			Get: func(cfg *Config) string {
				v := strings.ToLower(strings.TrimSpace(cfg.Terminal.DragToWheel))
				if v == "" {
					return "auto"
				}
				return v
			},
			Set: func(cfg *Config, v string) error {
				v = strings.ToLower(strings.TrimSpace(v))
				switch v {
				case "auto", "on", "off":
				default:
					return fmt.Errorf("%w: drag-to-wheel: %q",
						ErrBadConfig, v)
				}
				cfg.Terminal.DragToWheel = v
				return nil
			},
		},
		{
			// Alternate scroll (план 0063 P3): колесо в fullscreen-программе
			// без захвата мыши отправляет стрелки, как VTE/GNOME Terminal.
			Key: "terminal.alternate-scroll", Group: GroupGeneral,
			Label: lang.L("Alternate scroll"), Kind: SettingBool,
			Help: lang.L("wheel in fullscreen without mouse sends arrow keys"),
			Get: func(cfg *Config) string {
				return fmt.Sprint(cfg.Terminal.AlternateScroll == nil ||
					*cfg.Terminal.AlternateScroll)
			},
			Set: func(cfg *Config, v string) error {
				b, err := strconv.ParseBool(v)
				if err != nil {
					return fmt.Errorf("%w: alternate-scroll: %v",
						ErrBadConfig, err)
				}
				cfg.Terminal.AlternateScroll = &b
				return nil
			},
		},
		{
			Key: "terminal.cursor-blink", Group: GroupGeneral,
			Label: lang.L("Blinking cursor"), Kind: SettingBool,
			Get: func(cfg *Config) string {
				return fmt.Sprint(cfg.Terminal.CursorBlink)
			},
			Set: func(cfg *Config, v string) error {
				b, err := strconv.ParseBool(v)
				if err != nil {
					return fmt.Errorf("%w: cursor-blink: %v", ErrBadConfig, err)
				}
				cfg.Terminal.CursorBlink = b
				return nil
			},
		},
		{
			// Форма курсора (SPEC W4): negative - инверсия клетки, как в
			// xfce4-terminal; auto - уважать DECSCUSR программы.
			Key: "terminal.cursor-style", Group: GroupGeneral,
			Label: lang.L("Cursor shape"), Kind: SettingEnum,
			Options: []string{"block", "negative", "underline", "bar", "program"},
			Help:    lang.L("negative inverts the cell; program honours DECSCUSR (CSI Ps SP q)"),
			Get:     func(cfg *Config) string { return cfg.Terminal.CursorStyle },
			Set: func(cfg *Config, v string) error {
				style, err := fyneterm.ParseCursorStyle(v)
				if err != nil {
					return err
				}
				cfg.Terminal.CursorStyle = style.String()
				return nil
			},
		},
		{
			// Полоса прокрутки истории (SPEC W12): нужна, когда у мыши
			// нет колеса - историю тянут бегунком.
			Key: "terminal.scrollbar", Group: GroupGeneral,
			Label: lang.L("History scrollbar"), Kind: SettingEnum,
			Options: []string{"off", "auto", "always"},
			Help:    lang.L("auto - appears while scrolling, drag the thumb"),
			Get:     func(cfg *Config) string { return cfg.Terminal.Scrollbar },
			Set: func(cfg *Config, v string) error {
				mode, err := fyneterm.ParseScrollbarMode(v)
				if err != nil {
					return err
				}
				cfg.Terminal.Scrollbar = mode.String()
				return nil
			},
		},
		{
			Key: "terminal.bell", Group: GroupGeneral,
			Label: lang.L("Bell"), Kind: SettingEnum,
			Options: []string{"off", "visual", "audible", "both"}, Get: func(cfg *Config) string { return cfg.Terminal.Bell },
			Set: func(cfg *Config, v string) error {
				v = strings.TrimSpace(v)
				switch v {
				case "off", "visual", "audible", "both":
					cfg.Terminal.Bell = v
					return nil
				}
				return fmt.Errorf("%w: bell: %q", ErrBadConfig, v)
			},
		},
	}
}

// appearanceSettings - вкладка «Внешний вид».
func appearanceSettings() []Setting {
	return []Setting{
		{
			Key: "font.family", Group: GroupAppearance,
			Label: lang.L("Font family"), Kind: fontFamilyKind(),
			Options: FontFamilies(),
			Help:    lang.L("Monospace families installed on this system"),
			Get:     func(cfg *Config) string { return cfg.Font.Family },
			Set: func(cfg *Config, v string) error {
				cfg.Font.Family = strings.TrimSpace(v)
				return nil
			},
		},
		{
			Key: "font.file", Group: GroupAppearance,
			Label: lang.L("Font file"), Kind: SettingString,
			Get: func(cfg *Config) string { return cfg.Font.File },
			Set: func(cfg *Config, v string) error {
				cfg.Font.File = strings.TrimSpace(v)
				return nil
			},
		},
		{
			Key: "font.synthetic-bold", Group: GroupAppearance,
			Label: lang.L("Synthetic bold"), Kind: SettingEnum,
			Options: []string{"auto", "on", "off"},
			Help:    lang.L("auto - synthesize only without a real Bold font file"),
			Get: func(cfg *Config) string {
				return cfg.Font.SyntheticBold
			},
			Set: func(cfg *Config, v string) error {
				mode, err := fyneterm.ParseSyntheticBold(v)
				if err != nil {
					return err
				}
				cfg.Font.SyntheticBold = mode
				return nil
			},
		},
		{
			// Начертание выбирается в диалоге строки font.family (SPEC
			// W2a): отдельной строки на форме нет - это было дублирование.
			Key: "font.style", Group: GroupAppearance,
			Label: lang.L("Font style"), Kind: SettingEnum, Hidden: true,
			Options: []string{"regular", "bold", "italic", "bold-italic"},
			Help:    lang.L("Base weight of normal text (SGR bold adds on top)"),
			Get: func(cfg *Config) string {
				return cfg.Font.Style
			},
			Set: func(cfg *Config, v string) error {
				if _, err := fyneterm.ParseFontStyle(v); err != nil {
					return err
				}
				cfg.Font.Style = v
				return nil
			},
		},
		{
			// Размер - в диалоге строки font.family (SPEC W2a); отдельная
			// строка формы дублировала бы поле диалога.
			Key: "font.size", Group: GroupAppearance,
			Label: lang.L("Font size (pt)"), Kind: SettingFloat,
			Hidden: true,
			Min:    6, Max: 72,
			Get: func(cfg *Config) string {
				return strconv.FormatFloat(cfg.Font.Size, 'f', -1, 64)
			},
			Set: func(cfg *Config, v string) error {
				f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
				if err != nil || f < 6 || f > 72 {
					return fmt.Errorf("%w: font.size: %q", ErrBadConfig, v)
				}
				cfg.Font.Size = f
				return nil
			},
		},
		{
			// Масштаб ВСЕГО интерфейса (SPEC W2c): те же горячие
			// клавиши, что и раньше меняли кегль, а также значение
			// в форме. Кегль терминала = font.size * ui.scale.
			Key: "ui.scale", Group: GroupAppearance,
			Label: lang.L("UI scale (whole interface)"),
			Kind:  SettingFloat, Min: 0.1, Max: 10,
			Get: func(cfg *Config) string {
				s := cfg.UI.Scale
				if s <= 0 {
					s = 1
				}
				return strconv.FormatFloat(s, 'f', -1, 64)
			},
			Set: func(cfg *Config, v string) error {
				f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
				if err != nil || f < 0.1 || f > 10 {
					return fmt.Errorf("%w: ui.scale: %q", ErrBadConfig, v)
				}
				cfg.UI.Scale = f
				return nil
			},
		},
		{
			Key: "font.zoom", Group: GroupAppearance,
			Label: lang.L("Font zoom (text only)"),
			Kind:  SettingFloat, Min: 0.5, Max: 5, Get: func(cfg *Config) string {
				return strconv.FormatFloat(cfg.Font.Zoom, 'f', -1, 64)
			},
			Set: func(cfg *Config, v string) error {
				f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
				if err != nil || f < 0.5 || f > 5 {
					return fmt.Errorf("%w: font.zoom: %q", ErrBadConfig, v)
				}
				cfg.Font.Zoom = f
				return nil
			},
		},
		{
			Key: "font.line-spacing", Group: GroupAppearance,
			Label: lang.L("Line spacing (px)"), Kind: SettingFloat, Min: 0, Max: 32, Get: func(cfg *Config) string {
				return strconv.FormatFloat(cfg.Font.LineSpacing, 'f', -1, 64)
			},
			Set: func(cfg *Config, v string) error {
				f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
				if err != nil || f < 0 || f > 32 {
					return fmt.Errorf("%w: font.line-spacing: %q",
						ErrBadConfig, v)
				}
				cfg.Font.LineSpacing = f
				return nil
			},
		},
		{
			// Выпадающий список (SPEC U2 п.5): встроенные темы + файлы из
			// каталога тем. Ввод имени руками давал опечатки, и тема
			// «не применялась» (баг 0030).
			Key: "theme.name", Group: GroupAppearance,
			Label: lang.L("Theme"), Kind: SettingEnum,
			Options: ThemeNames(),
			Help:    lang.L("Built-in theme or a file in the theme directory"),
			Get:     func(cfg *Config) string { return cfg.Theme.Name },
			Set: func(cfg *Config, v string) error {
				v = strings.TrimSpace(v)
				if v == "" {
					return fmt.Errorf("%w: theme name must not be empty",
						ErrBadConfig)
				}
				cfg.Theme.Name = v
				// Имя темы важнее файла: иначе выбранная в списке тема
				// игнорировалась бы, пока в конфигурации остаётся
				// theme.file (ResolveTheme предпочитает файл).
				cfg.Theme.File = ""
				return nil
			},
		},
		{
			Key: "theme.file", Group: GroupAppearance,
			Label: lang.L("Theme file (overrides the name)"), Kind: SettingString, Get: func(cfg *Config) string { return cfg.Theme.File },
			Set: func(cfg *Config, v string) error {
				cfg.Theme.File = strings.TrimSpace(v)
				return nil
			},
		},
		{
			// Путь к файлу подложки живёт в самом ключе (как у флага
			// --wallpaper FILE): в списке он показывается как "file", а
			// окно настроек пишет сюда выбранный диалогом путь (баг 0056).
			Key: "window.wallpaper", Group: GroupAppearance,
			Label: lang.L("Background"), Kind: SettingEnum,
			Options: []string{"desktop", "file", "screen"},
			Help:    lang.L("desktop - wallpaper under the window, file - chosen image, screen - screen snapshot"),
			Get: func(cfg *Config) string {
				switch strings.ToLower(strings.TrimSpace(cfg.Window.Wallpaper)) {
				case "screen", "snapshot":
					return "screen"
				case "", "auto", "desktop", "none":
					// "none" - старое «без подложки»; в интерфейсе это
					// просто фон рабочего стола (умолчание).
					return "desktop"
				}
				return "file"
			},
			Set: func(cfg *Config, v string) error {
				// Режимы сравниваем без учёта регистра, а ПУТЬ сохраняем
				// как есть: в Linux пути регистрозависимы (баг 2026.11.20).
				raw := strings.TrimSpace(v)
				switch strings.ToLower(raw) {
				case "desktop", "auto":
					cfg.Window.Wallpaper = "desktop"
					return nil
				case "screen", "snapshot":
					cfg.Window.Wallpaper = "screen"
					return nil
				case "file":
					// Режим «file» без пути включить нечем: путь
					// выбирается файлом (кнопка «Choose…» в окне
					// настроек) или в самом cterm.yaml.
					if !wallpaperFile(cfg.Window.Wallpaper) {
						return fmt.Errorf(
							"%w: wallpaper: choose a background image file",
							ErrBadConfig)
					}
					return nil
				case "":
					return fmt.Errorf("%w: wallpaper: empty value",
						ErrBadConfig)
				}
				// Путь к картинке: его записывает диалог выбора файла
				// (window.wallpaper: /home/user/wall.png, баг 0056).
				if strings.ContainsAny(raw, "\x00\n\r") {
					return fmt.Errorf("%w: wallpaper: bad path %q",
						ErrBadConfig, raw)
				}
				cfg.Window.Wallpaper = raw
				return nil
			},
		},
		{
			Key: "window.wallpaper-blur", Group: GroupAppearance,
			Label: lang.L("Background blur (px)"), Kind: SettingInt, Min: 0, Max: 64, Get: func(cfg *Config) string {
				return strconv.Itoa(cfg.Window.WallpaperBlur)
			},
			Set: func(cfg *Config, v string) error {
				n, err := strconv.Atoi(strings.TrimSpace(v))
				if err != nil || n < 0 || n > 64 {
					return fmt.Errorf("%w: wallpaper-blur: %q",
						ErrBadConfig, v)
				}
				cfg.Window.WallpaperBlur = n
				return nil
			},
		},
		{
			Key: "window.wallpaper-darken", Group: GroupAppearance,
			Label: lang.L("Background darken"), Kind: SettingFloat, Min: 0, Max: 1, Get: func(cfg *Config) string {
				return strconv.FormatFloat(cfg.Window.WallpaperDarken,
					'f', -1, 64)
			},
			Set: func(cfg *Config, v string) error {
				f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
				if err != nil || f < 0 || f > 1 {
					return fmt.Errorf("%w: wallpaper-darken: %q",
						ErrBadConfig, v)
				}
				cfg.Window.WallpaperDarken = f
				return nil
			},
		},
		{
			Key: "window.resize-indicator", Group: GroupAppearance,
			Label: lang.L("Resize indicator"), Kind: SettingBool,
			Get: func(cfg *Config) string {
				return fmt.Sprint(boolValue(cfg.Window.ResizeIndicator, true))
			},
			Set: func(cfg *Config, v string) error {
				b, err := strconv.ParseBool(v)
				if err != nil {
					return fmt.Errorf("%w: resize-indicator: %v",
						ErrBadConfig, err)
				}
				cfg.Window.ResizeIndicator = boolPtr(b)
				return nil
			},
		},
		{
			Key: "window.snap-to-cells", Group: GroupAppearance,
			Label: lang.L("Snap window to cells"), Kind: SettingBool,
			Get: func(cfg *Config) string {
				return fmt.Sprint(boolValue(cfg.Window.SnapToCells, true))
			},
			Set: func(cfg *Config, v string) error {
				b, err := strconv.ParseBool(v)
				if err != nil {
					return fmt.Errorf("%w: snap-to-cells: %v",
						ErrBadConfig, err)
				}
				cfg.Window.SnapToCells = boolPtr(b)
				return nil
			},
		},
	}
}

// compatibilitySettings - вкладка «Совместимость» (SPEC U2).
func compatibilitySettings() []Setting {
	return []Setting{
		{
			Key: "terminal.backspace", Group: GroupCompatibility,
			Label: lang.L("Backspace sends"), Kind: SettingEnum,
			Options: []string{"0x7f", "0x08"},
			Help:    lang.L("0x7f - xterm, 0x08 - VT100"),
			Get: func(cfg *Config) string {
				if backspaceCode(cfg.Terminal.Backspace) == 0x08 {
					return "0x08"
				}
				return "0x7f"
			},
			Set: func(cfg *Config, v string) error {
				switch strings.ToLower(strings.TrimSpace(v)) {
				case "0x7f", "0x08":
					cfg.Terminal.Backspace = strings.ToLower(strings.TrimSpace(v))
					return nil
				}
				return fmt.Errorf("%w: backspace: %q", ErrBadConfig, v)
			},
		},
		{
			Key: "terminal.bracketed-paste", Group: GroupCompatibility,
			Label: lang.L("Bracketed paste"),
			Help:  lang.L("Wrap paste in ESC[200~..201~ when the program asks"),
			Kind:  SettingBool,
			Get: func(cfg *Config) string {
				return strconv.FormatBool(boolValue(cfg.Terminal.BracketedPaste, true))
			},
			Set: func(cfg *Config, v string) error {
				b, err := strconv.ParseBool(v)
				if err != nil {
					return fmt.Errorf("%w: bracketed-paste: %v", ErrBadConfig, err)
				}
				cfg.Terminal.BracketedPaste = boolPtr(b)
				return nil
			},
		},
		{
			// Устаревший ключ (совместимость чтения старых файлов):
			// в форме не показывается, перенаправляется в terminal.osc52.
			Key: "terminal.allow-osc52", Group: GroupCompatibility,
			Label: lang.L("Allow OSC 52 clipboard writes"), Hidden: true,
			Help: lang.L("Deprecated: use terminal.osc52"),
			Kind: SettingBool,
			Get: func(cfg *Config) string {
				return strconv.FormatBool(boolValue(cfg.Terminal.AllowOSC52, false))
			},
			Set: func(cfg *Config, v string) error {
				b, err := strconv.ParseBool(v)
				if err != nil {
					return fmt.Errorf("%w: allow-osc52: %v", ErrBadConfig, err)
				}
				// Только включение: выключение - это terminal.osc52=deny
				// (иначе этот скрытый ключ затирал бы явную политику при
				// сохранении формы: он идёт в списке раньше).
				if b {
					cfg.Terminal.OSC52 = "allow"
				}
				cfg.Terminal.AllowOSC52 = nil
				return nil
			},
		},
		{
			// SPEC S3: политика OSC 52 - deny|ask|allow.
			Key: "terminal.osc52", Group: GroupCompatibility,
			Label: lang.L("OSC 52 clipboard"), Kind: SettingEnum,
			Options: []string{"deny", "ask", "allow"},
			Help:    lang.L("deny: ignore; ask: confirm; allow: always copy"),
			Get: func(cfg *Config) string {
				return cfg.Terminal.OSC52Policy()
			},
			Set: func(cfg *Config, v string) error {
				m := strings.ToLower(strings.TrimSpace(v))
				if m != "deny" && m != "ask" && m != "allow" {
					return fmt.Errorf("%w: terminal.osc52: %q",
						ErrBadConfig, v)
				}
				cfg.Terminal.OSC52 = m
				cfg.Terminal.AllowOSC52 = nil
				return nil
			},
		},
		{
			// SPEC IMG: политика терминальной графики - all|off|список.
			Key: "terminal.graphics", Group: GroupCompatibility,
			Label: lang.L("Terminal graphics"), Kind: SettingEnum,
			Options: []string{"all", "off", "sixel", "iterm2", "kitty"},
			Help: lang.L("Image protocols: all, off or comma list " +
				"(sixel, iterm2, kitty)"),
			Get: func(cfg *Config) string {
				return cfg.Terminal.GraphicsPolicy()
			},
			Set: func(cfg *Config, v string) error {
				m, ok := vt.ParseGraphicsMask(v)
				if !ok {
					return fmt.Errorf("%w: terminal.graphics: %q",
						ErrBadConfig, v)
				}
				cfg.Terminal.Graphics = vt.MaskString(m)
				return nil
			},
		},
	}
}

// окна (window.yaml), а не в cterm.yaml (SPEC C8/W7).
func stateSettings() []Setting {
	saveBool := func(key, label, help string,
		get func(*Config) *bool, set func(*Config, *bool)) Setting {
		return Setting{
			Key: key, Group: GroupState, Label: label, Help: help,
			Kind: SettingBool,
			Get: func(cfg *Config) string {
				return fmt.Sprint(Enabled(get(cfg)))
			},
			Set: func(cfg *Config, v string) error {
				b, err := strconv.ParseBool(v)
				if err != nil {
					return fmt.Errorf("%w: %s: %v", ErrBadConfig, key, err)
				}
				set(cfg, boolPtr(b))
				return nil
			},
		}
	}
	return []Setting{
		saveBool("state.save-size", "Remember window size",
			"Restored on next start (window state file)",
			func(c *Config) *bool { return c.State.SaveSize },
			func(c *Config, p *bool) { c.State.SaveSize = p }),
		saveBool("state.save-position", "Remember window position",
			"Restored on next start (Linux/X11)",
			func(c *Config) *bool { return c.State.SavePosition },
			func(c *Config, p *bool) { c.State.SavePosition = p }),
		saveBool("state.save-opacity", "Remember opacity",
			"Opacity is stored in the window state file, not in cterm.yaml",
			func(c *Config) *bool { return c.State.SaveOpacity },
			func(c *Config, p *bool) { c.State.SaveOpacity = p }),
		saveBool("state.save-fullscreen", "Remember fullscreen mode",
			"Restored on next start",
			func(c *Config) *bool { return c.State.SaveFullScreen },
			func(c *Config, p *bool) { c.State.SaveFullScreen = p }),
		saveBool("state.save-font-size", "Remember font size",
			"Font size changed by Ctrl+plus/minus is common to all tabs "+
				"and panes (window state file)",
			func(c *Config) *bool { return c.State.SaveFontSize },
			func(c *Config, p *bool) { c.State.SaveFontSize = p }),
		{
			Key: "window.title-mode", Group: GroupAppearance,
			Label: lang.L("Window title"), Kind: SettingEnum,
			Options: []string{TitleModeAppProgram, TitleModeApp,
				TitleModeProgram},
			Help: lang.L("app+program - cterm - user@host: dir"),
			Get: func(cfg *Config) string {
				return cfg.Window.TitleMode
			},
			Set: func(cfg *Config, v string) error {
				switch v {
				case TitleModeApp, TitleModeAppProgram, TitleModeProgram:
					cfg.Window.TitleMode = v
					return nil
				}
				return fmt.Errorf("%w: window.title-mode: %q",
					ErrBadConfig, v)
			},
		},
		{
			// Прозрачность в окне настроек - в ПРОЦЕНТАХ (20..100), как и
			// плашка при изменении горячими клавишами: раньше поле
			// требовало долю (0.2..1), и ввод «90» отвергался - «ошибка с
			// процентами» (баг 0025). В конфигурации и файле состояния
			// по-прежнему доля: --opacity 0.9 и window.yaml: opacity: 0.9.
			// Шкала «ПРОЗРАЧНОСТЬ»: 0% - фон непрозрачный (значение по
			// умолчанию, «прозрачность отключена»), 100% - полностью
			// прозрачный. В конфигурации и файле состояния по-прежнему
			// доля непрозрачности (1.0 = непрозрачный): --opacity 0.9 и
			// window.yaml: opacity: 0.9 (баг 0033).
			Key: "state.transparency", Group: GroupState, State: true,
			Label: lang.L("Background transparency, %"), Kind: SettingInt,
			Min: 0, Max: 100,
			Help: lang.L("Percent, 0..100 (0 = opaque); stored in the window state file"),
			Get: func(cfg *Config) string {
				return strconv.FormatFloat(
					math.Round((1-cfg.Window.Opacity)*100), 'f', -1, 64)
			},
			Set: func(cfg *Config, v string) error {
				// Целые проценты: «0.9» пользователь может понять как
				// 90%, а это 0.9% - путаница. Доля задаётся только через
				// --opacity и файл состояния.
				n, err := strconv.Atoi(strings.TrimSpace(v))
				if err != nil || n < 0 || n > 100 {
					return fmt.Errorf("%w: transparency percent %q: want 0..100",
						ErrBadConfig, v)
				}
				cfg.Window.Opacity = 1 - float64(n)/100
				return nil
			},
		},
	}
}

// SettingsByGroup возвращает настройки вкладки (пустой список - вкладку
// не показывать).
func SettingsByGroup(group SettingsGroup) []Setting {
	var out []Setting
	for _, s := range Settings() {
		if s.Group == group {
			out = append(out, s)
		}
	}
	return out
}

// SettingKeys возвращает ключи, покрытые окном настроек.
func SettingKeys() []string {
	var out []string
	for _, s := range Settings() {
		out = append(out, s.Key)
	}
	return out
}

// SettingsPending - ключи cterm.yaml, для которых элемент в окне настроек
// ещё не сделан.
//
// Список обязан таять: тест Test_Settings_AllKeysCovered падает, если в
// конфигурации появился ключ, которого нет ни в Settings(), ни здесь
// (SPEC U2 п.4: нельзя оставить ключ без элемента в UI незамеченным).
var SettingsPending = []string{
	"font.file",         // есть в Settings (оставлено для примера)
	"window.width",      // размеры окна - состояние (C8), не настройка
	"window.height",     //
	"window.title",      // заголовок задаётся флагом -T
	"window.maximize",   // режим запуска, не настройка сеанса
	"window.fullscreen", //
	"window.role",       // X11-специфичное
	"window.name",
	"window.icon",
	"mobile",             // мобильный режим: стартовый флаг --mobile (SPEC-MOBILE)
	"mobile-orientation", // ориентация мобильного режима (--mobile-*)
	"mobile-fullscreen",  // полноэкранный мобильный режим (--mobile-fullscreen)
	"osk",                // экранная клавиатура: стартовый флаг --osk (Aurora/киоск)
	"osk-fullscreen",     // --osk-fullscreen: окно на весь экран (планшет)
	"osk-orientation",
	"osk-layout",
	"osk-mode",
	"terminal.cursor-blink", // есть в Settings
}

// ConfigKeys возвращает все ключи конфигурации в точечной нотации по
// структуре Config (источник - теги yaml).
func ConfigKeys() []string {
	var out []string
	collectKeys(reflect.TypeOf(Config{}), "", &out)
	sort.Strings(out)
	return out
}

// collectKeys обходит структуру и собирает ключи по тегам yaml.
func collectKeys(t reflect.Type, prefix string, out *[]string) {
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return
	}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		tag := f.Tag.Get("yaml")
		name := strings.Split(tag, ",")[0]
		if name == "-" {
			// Не сериализуется (например, window.opacity - состояние).
			continue
		}
		if name == "" {
			name = strings.ToLower(f.Name)
		}
		key := name
		if prefix != "" {
			key = prefix + "." + name
		}
		ft := f.Type
		for ft.Kind() == reflect.Ptr {
			ft = ft.Elem()
		}
		if ft.Kind() == reflect.Struct && ft != reflect.TypeOf(struct{}{}) {
			collectKeys(ft, key, out)
			continue
		}
		if ft.Kind() == reflect.Slice && ft.Elem().Kind() == reflect.Struct {
			continue
		}
		*out = append(*out, key)
	}
}

// UncoveredKeys возвращает ключи конфигурации, которых нет ни в окне
// настроек (Settings), ни в списке запланированных (SettingsPending).
//
// Пустой результат означает полноту покрытия (SPEC U2 п.4).
func UncoveredKeys() []string {
	covered := make(map[string]bool)
	for _, k := range SettingKeys() {
		covered[k] = true
	}
	for _, k := range SettingsPending {
		covered[k] = true
	}
	// Секция keybindings описывается полями-списками: в окне настроек её
	// представляет редактор клавиш (U-1, вкладка Keyboard), поэтому все
	// ключи keybindings.* считаются покрытыми этим пунктом.
	for _, k := range ConfigKeys() {
		if strings.HasPrefix(k, "keybindings.") {
			covered[k] = true
		}
	}
	var out []string
	for _, k := range ConfigKeys() {
		if !covered[k] {
			out = append(out, k)
		}
	}
	return out
}

// fontFamilyKind выбирает элемент управления для семейства шрифта:
// выпадающий список, если система сообщает установленные моноширинные
// семейства, иначе - свободный ввод (SPEC U2 п.6).
func fontFamilyKind() SettingKind {
	if len(FontFamilies()) > 0 {
		return SettingEnum
	}
	return SettingString
}

// splitFields разбивает строку команды по пробелам (кавычки не
// поддерживаются - как в -e).
func splitFields(s string) []string {
	return strings.Fields(s)
}

// EOF: "settings.go"
