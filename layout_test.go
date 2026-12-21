// File: "layout_test.go"

package cterm

import (
	"errors"
	"os"
	"testing"

	"github.com/azorg/cterm/pkg/fynelayout"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
	"github.com/azorg/cterm/pkg/yconf"
)

// Test_Layout_Defaults - умолчания секции layout: вкладки, сетка 1x1,
// минимум 2x1, перетаскивание включено (SPEC U4/L1-L4).
// spec: L1
func Test_Layout_Defaults(t *testing.T) {
	cfg := DefaultConfig()
	require.Equal(t, LayoutTabs, cfg.Layout.Mode)
	require.False(t, cfg.Layout.TilesMode())
	require.Equal(t, "1x1", cfg.Layout.PresetName())
	require.Equal(t, fyneterm.MinTileCols, cfg.Layout.MinCols)
	require.Equal(t, fyneterm.MinTileRows, cfg.Layout.MinRows)
	require.True(t, cfg.Layout.DragEnabled())
	require.True(t, cfg.Layout.FocusOnPointerEnabled(),
		"фокус от указателя включён по умолчанию")

	// SetDefaults заполняет пустую/нулевую секцию.
	var empty Config
	empty.SetDefaults()
	require.Equal(t, LayoutTabs, empty.Layout.Mode)
	require.Equal(t, fyneterm.MinTileCols, empty.Layout.MinCols)
	require.Equal(t, fyneterm.MinTileRows, empty.Layout.MinRows)

	// Явно выключенное перетаскивание сохраняется.
	off := false
	cfg.Layout.Drag = &off
	require.False(t, cfg.Layout.DragEnabled())

	// Явно выключенный фокус от указателя тоже сохраняется; nil - включено.
	cfg.Layout.FocusOnPointer = &off
	require.False(t, cfg.Layout.FocusOnPointerEnabled())
	cfg.Layout.FocusOnPointer = nil
	require.True(t, cfg.Layout.FocusOnPointerEnabled())

	cfg.Layout.Mode = LayoutTiles
	require.True(t, cfg.Layout.TilesMode())
}

// Test_Layout_Validate - режим, пресет и минимумы проверяются
// (fail-closed, SPEC U4).
// spec: L1
func Test_Layout_Validate(t *testing.T) {
	cfg := DefaultConfig()
	require.NoError(t, cfg.Validate())

	for _, mode := range []string{"", "honeycomb", "TILES"} {
		bad := DefaultConfig()
		bad.Layout.Mode = mode
		require.ErrorIs(t, bad.Validate(), ErrBadConfig, "mode=%q", mode)
	}

	for _, preset := range []string{"0x2", "9x9", "abc", "2x2x2"} {
		bad := DefaultConfig()
		bad.Layout.Preset = preset
		require.ErrorIs(t, bad.Validate(), ErrBadConfig, "preset=%q", preset)
	}
	for _, preset := range []string{"", "1x1", "2x1", "2x2", "3x2"} {
		ok := DefaultConfig()
		ok.Layout.Preset = preset
		require.NoError(t, ok.Validate(), "preset=%q", preset)
	}

	for _, size := range [][2]int{{0, 1}, {1, 0}, {-1, 1}, {9, 1}} {
		bad := DefaultConfig()
		bad.Layout.MinCols, bad.Layout.MinRows = size[0], size[1]
		require.ErrorIs(t, bad.Validate(), ErrBadConfig, "min=%v", size)
	}
}

// Test_TabSelect_DefaultsSuper - выбор вкладки/плитки по номеру и
// последняя по умолчанию - Super+1..9/Super+0 (SPEC 16.21, CT-0064):
// Alt+цифры не заняты и уходят программе.
// spec: U3
func Test_TabSelect_DefaultsSuper(t *testing.T) {
	kb := DefaultKeybindingsConfig()
	require.Equal(t, []string{"Super+0"}, kb.TabLast)
	require.Equal(t, []string{"Super+1", "Super+2", "Super+3",
		"Super+4", "Super+5", "Super+6", "Super+7", "Super+8",
		"Super+9"}, kb.TabSelect)

	cfg := DefaultConfig()
	require.NoError(t, cfg.ValidateBindings())
	byID := make(map[string][]string)
	for _, a := range TabActions(cfg.Keybindings) {
		byID[a.ID] = a.Defaults
	}
	require.Equal(t, []string{"Super+1"}, byID["tab-select-1"])
	require.Equal(t, []string{"Super+0"}, byID["tab-last"])

	// Alt+цифры не должны совпадать ни с одним действием по умолчанию.
	defaults := []fynelayout.Action{}
	defaults = append(defaults, TabActions(cfg.Keybindings)...)
	defaults = append(defaults, LayoutActions(cfg.Keybindings)...)
	for _, s := range []string{"Alt+0", "Alt+1", "Alt+9"} {
		b, err := fyneterm.ParseBinding(s)
		require.NoError(t, err, "разбор %q", s)
		for _, a := range defaults {
			for _, ds := range a.Defaults {
				got, err := fyneterm.ParseBinding(ds)
				require.NoError(t, err, "%s: %q", a.ID, ds)
				require.False(t, got.Matches(b.Key, b.Mods),
					"действие %q не должно занимать %q", a.ID, s)
			}
		}
	}
}

// Test_Layout_Actions - действия раскладки объявлены один раз: подписи,
// умолчания из keybindings и регистрация в реестре (SPEC U4/L5).
// spec: L1
func Test_Layout_Actions(t *testing.T) {
	kb := DefaultKeybindingsConfig()
	list := LayoutActions(kb)
	require.Equal(t, 14, len(list))

	seen := make(map[fyneterm.ActionID]bool)
	ids := make(map[string]bool)
	for _, a := range list {
		id := fyneterm.ActionID(a.ID)
		require.False(t, seen[id], "действие %q дважды", a.ID)
		require.False(t, ids[a.ID], "id %q дважды", a.ID)
		seen[id] = true
		ids[a.ID] = true
		require.True(t, a.Label != "", "подпись %q", a.ID)
		for _, s := range a.Defaults {
			_, err := fyneterm.ParseBinding(s)
			require.NoError(t, err, "%s: %q", a.ID, s)
		}
	}
	for _, id := range []string{"layout-tile", "layout-split-h",
		"layout-split-v", "layout-zoom", "layout-equalize",
		"layout-focus-left", "layout-focus-right", "layout-focus-up",
		"layout-focus-down", "layout-cycle", "layout-resize-left",
		"layout-resize-right", "layout-resize-up", "layout-resize-down"} {
		require.True(t, ids[id], "нет действия %q", id)
	}
	require.Equal(t, []string{"Ctrl+Shift+backslash"}, kb.LayoutTile)
	// Сплиты: основные (terminator) и популярные альтернативы (tilix).
	require.Equal(t, []string{"Ctrl+Shift+E", "Ctrl+Alt+Right"},
		kb.LayoutSplitH)
	require.Equal(t, []string{"Ctrl+Shift+O", "Ctrl+Alt+Down"},
		kb.LayoutSplitV)
	// Отдельного действия «уменьшить» нет: туда/обратно - Ctrl+Shift+Z.
	require.Equal(t, []string{"Ctrl+Shift+Z"}, kb.LayoutZoom)
	require.Equal(t, []string{"Ctrl+Shift+L"}, kb.LayoutCycle)
	require.Equal(t, []string{"Ctrl+Shift+Left"}, kb.LayoutResizeLeft)
	require.Equal(t, []string{"Ctrl+Shift+Right"}, kb.LayoutResizeRight)
	// Фокус: Super+стрелки (Win/Command), Alt+стрелки свободны для
	// программы (pi/vim/readline; решение 16.19, CT-0061).
	require.Equal(t, []string{"Super+Left"}, kb.LayoutFocusLeft)
	require.Equal(t, []string{"Super+Right"}, kb.LayoutFocusRight)
	require.Equal(t, []string{"Super+Up"}, kb.LayoutFocusUp)
	require.Equal(t, []string{"Super+Down"}, kb.LayoutFocusDown)

	// Реестр: действия есть, категория Layout, привязки из конфигурации,
	// обработчиков нет (их задаёт приложение).
	cfg := DefaultConfig()
	cfg.Keybindings.LayoutTile = []string{"Ctrl+Alt+T"}
	reg := cfg.Actions()
	for _, a := range list {
		got := reg.Get(fyneterm.ActionID(a.ID))
		require.NotNil(t, got, "нет в реестре %q", a.ID)
		require.Equal(t, fyneterm.CategoryLayout, got.Category)
		require.Nil(t, got.Handler, "обработчик задаёт приложение")
	}
	got := reg.Get(ActionLayoutTile)
	require.Equal(t, 1, len(got.Bindings))
	require.Equal(t, "Ctrl+Alt+T", got.Bindings[0].String())
	require.Equal(t, 0, len(reg.Conflicts()))
}

// Test_Layout_ApplyBindings - правка сочетаний раскладки применяется, а
// конфликт с другим действием отвергается (SPEC U2 п.7).
// spec: L1
func Test_Layout_ApplyBindings(t *testing.T) {
	cfg := DefaultConfig()
	reg := cfg.Actions()

	cfg.Keybindings.LayoutZoom = []string{"Ctrl+Alt+Z"}
	require.NoError(t, cfg.ApplyBindings(reg))
	require.Equal(t, "Ctrl+Alt+Z",
		reg.Get(ActionLayoutZoom).Bindings[0].String())

	// Явно пустой список отключает действие.
	cfg.Keybindings.LayoutEqualize = []string{}
	require.NoError(t, cfg.ApplyBindings(reg))
	require.Equal(t, 0, len(reg.Get(ActionLayoutEqualize).Bindings))

	// Конфликт: то же сочетание у copy и layout-tile.
	cfg.Keybindings.Copy = []string{"Ctrl+Shift+Q"}
	cfg.Keybindings.LayoutTile = []string{"Ctrl+Shift+Q"}
	err := cfg.ApplyBindings(reg)
	require.ErrorIs(t, err, ErrBadConfig)
	require.Contains(t, err.Error(), "Ctrl+Shift+Q")

	// Битая привязка раскладки - ошибка (fail-closed).
	cfg = DefaultConfig()
	cfg.Keybindings.LayoutSplitH = []string{"Ctrl+NoSuchKey"}
	require.Error(t, cfg.Validate())
}

// Test_Layout_Settings - вкладка «Раскладка»: ключи, значения и запись в
// конфигурацию через форму (SPEC U2/U4).
// spec: L1
func Test_Layout_Settings(t *testing.T) {
	rows := SettingsByGroup(GroupLayout)
	require.Equal(t, 7, len(rows))
	keys := make(map[string]Setting)
	for _, s := range rows {
		keys[s.Key] = s
	}
	for _, key := range []string{"layout.mode", "layout.preset",
		"layout.min-cols", "layout.min-rows", "layout.drag",
		"layout.pane-numbers", "layout.focus-on-pointer"} {
		require.True(t, keys[key].Key == key, "нет строки %q", key)
	}

	cfg := DefaultConfig()
	rows2 := keys
	require.Equal(t, LayoutTabs, rows2["layout.mode"].Value(&cfg))
	require.NoError(t, rows2["layout.mode"].Apply(&cfg, LayoutTiles))
	require.True(t, cfg.Layout.TilesMode())

	require.NoError(t, rows2["layout.preset"].Apply(&cfg, "2x2"))
	require.Equal(t, "2x2", cfg.Layout.PresetName())
	require.NoError(t, rows2["layout.preset"].Apply(&cfg, "1x1"))
	require.Equal(t, "1x1", cfg.Layout.PresetName(), "1x1 = без пресета")

	require.NoError(t, rows2["layout.min-cols"].Apply(&cfg, "3"))
	require.Equal(t, 3, cfg.Layout.MinCols)
	require.Error(t, rows2["layout.min-cols"].Apply(&cfg, "9"))

	require.NoError(t, rows2["layout.drag"].Apply(&cfg, "false"))
	require.False(t, cfg.Layout.DragEnabled())
	require.Equal(t, "false", rows2["layout.drag"].Value(&cfg))

	// SPEC U4: фокус плитки от нажатия/колеса; умолчание - включено,
	// выключение возвращает «фокус только по клику».
	require.Equal(t, "true", rows2["layout.focus-on-pointer"].Value(&cfg))
	require.NoError(t, rows2["layout.focus-on-pointer"].Apply(&cfg, "false"))
	require.False(t, cfg.Layout.FocusOnPointerEnabled())
	require.Equal(t, "false", rows2["layout.focus-on-pointer"].Value(&cfg))
	require.Error(t, rows2["layout.focus-on-pointer"].Apply(&cfg, "maybe"))
	require.False(t, cfg.Layout.FocusOnPointerEnabled(), "значение не изменено")

	// Некорректные значения отвергаются без изменения конфигурации.
	require.Error(t, rows2["layout.mode"].Apply(&cfg, "grid"))
	require.True(t, cfg.Layout.TilesMode(), "режим не изменён")
	require.Error(t, rows2["layout.preset"].Apply(&cfg, "9x9"))
	require.Equal(t, "1x1", cfg.Layout.PresetName())
}

// Test_Layout_StateMode - режим раскладки (tabs|tiles) - СОХРАНЯЕМОЕ
// состояние и восстанавливается из window.yaml (замечание пользователя
// 2026.11.20: «не сохраняется режим при выходе»). Состав листов/сеансы
// по-прежнему не восстанавливаются: на старте одна сессия, режим плиток
// применяется к одной плите (SPEC U4/L14).
// spec: L1
func Test_Layout_StateMode(t *testing.T) {
	path := t.TempDir() + "/window.yaml"
	st := WindowState{Width: 80, Height: 25,
		Layout: LayoutState{Mode: LayoutTiles, Preset: "2x2",
			Tree: `{"pane":{"id":"pane-1"}}`}}
	require.NoError(t, SaveState(path, st))
	got, found, err := LoadState(path)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, LayoutTiles, got.Layout.Mode, "старый файл читается")
	require.Equal(t, "2x2", got.Layout.Preset)

	cfg := DefaultConfig() // в конфигурации режим - tabs
	applyState(&cfg, got, true, [6]bool{})
	require.Equal(t, LayoutTiles, cfg.Layout.Mode,
		"режим из состояния ВОССТАНАВЛИВАЕТСЯ (plity)")
	require.Equal(t, "2x2", cfg.Layout.Preset,
		"пресет раскладки восстанавливается")

	// Некорректный пресет старого/битого файла игнорируется.
	cfg = DefaultConfig()
	got.Layout.Mode = "honeycomb"
	got.Layout.Preset = "9x9"
	applyState(&cfg, got, true, [6]bool{})
	require.Equal(t, LayoutTabs, cfg.Layout.Mode)
	require.Equal(t, "1x1", cfg.Layout.PresetName())
}

// Test_Layout_StateModeOmitEmpty - режим tabs не пишется в файл (omitempty):
// старые версии не ломаются, а умолчание и так tabs.
// spec: L1
func Test_Layout_StateModeOmitEmpty(t *testing.T) {
	path := t.TempDir() + "/window.yaml"
	require.NoError(t, SaveState(path, WindowState{Width: 80, Height: 25,
		Layout: LayoutState{Mode: LayoutTabs}}))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.NotContains(t, data, "layout:")
	require.False(t, errors.Is(err, ErrBadState))
}

// Test_Layout_StateFavorites - любимые раскладки по числу плиток
// сохраняются в файле состояния отдельной картой (SPEC U4/L11).
// spec: L1
func Test_Layout_StateFavorites(t *testing.T) {
	path := t.TempDir() + "/window.yaml"
	st := WindowState{Width: 80, Height: 25,
		Layouts: map[string]string{"2": "2x1", "3": "1|2", "7": "2+5"}}
	require.NoError(t, SaveState(path, st))
	got, found, err := LoadState(path)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, map[string]string{"2": "2x1", "3": "1|2",
		"7": "2+5"}, got.Layouts)
}

// EOF: "layout_test.go"

// Test_Layout_FocusOnPointerWidget - SPEC U4, план 0005: ключ
// layout.focus-on-pointer доходит до виджета терминала (умолчание
// включено, false - «фокус только по клику»).
// spec: L1
func Test_Layout_FocusOnPointerWidget(t *testing.T) {
	term, err := vt.New(20, 5)
	require.NoError(t, err)

	cfg := DefaultConfig()
	require.True(t, cfg.WidgetConfig(term).FocusOnPointer,
		"умолчание - фокус от указателя")

	off := false
	cfg.Layout.FocusOnPointer = &off
	require.False(t, cfg.WidgetConfig(term).FocusOnPointer,
		"выключенный ключ доходит до виджета")
}

// Test_Layout_FocusOnPointerYAML - ключ layout.focus-on-pointer читается
// и пишется в cterm.yaml: отсутствие ключа - умолчание (включено),
// false - «фокус только по клику» (SPEC U4, план 0005).
// spec: L1
func Test_Layout_FocusOnPointerYAML(t *testing.T) {
	dir := t.TempDir()

	// Нет ключа: nil -> включено.
	c := DefaultConfig()
	c.Layout.FocusOnPointer = nil
	path := dir + "/no-key.yaml"
	require.NoError(t, yconf.Write(&c, path))
	var got Config
	require.NoError(t, yconf.Read(&got, path))
	require.True(t, got.Layout.FocusOnPointerEnabled(),
		"без ключа - фокус от указателя")

	// Явное false сохраняется и читается.
	off := false
	c.Layout.FocusOnPointer = &off
	path = dir + "/off.yaml"
	require.NoError(t, yconf.Write(&c, path))
	got = Config{}
	require.NoError(t, yconf.Read(&got, path))
	require.False(t, got.Layout.FocusOnPointerEnabled(),
		"false сохранён")
}
