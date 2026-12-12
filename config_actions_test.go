// File: "config_actions_test.go"

package cterm

import (
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// Test_Config_Actions - реестр действий собирается из конфигурации:
// привязки секции keybindings доезжают до реестра, встроенные действия
// описаны, конфликтов нет (SPEC U1-U2).
// spec: C1
func Test_Config_Actions(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Keybindings.Copy = []string{"Ctrl+Insert"}
	cfg.Keybindings.FullScreen = []string{} // отключено явно

	reg := cfg.Actions()
	require.NotNil(t, reg)
	require.Equal(t, "Ctrl+Insert",
		reg.Get(fyneterm.ActionCopy).Bindings[0].String(),
		"привязка из конфигурации должна попасть в реестр")
	require.Equal(t, 0, len(reg.Get(fyneterm.ActionFullScreen).Bindings),
		"пустой список отключает действие")
	require.Equal(t, 0, len(reg.Conflicts()))

	// Каждое встроенное действие присутствует и имеет подпись.
	for _, a := range fyneterm.DefaultActions() {
		got := reg.Get(a.ID)
		require.NotNil(t, got, "действие %q должно быть в реестре", a.ID)
		require.True(t, got.Label != "", "подпись действия %q", a.ID)
	}
}

// Test_Config_Actions_BadBinding - битая привязка в конфигурации: реестр
// собирается на умолчаниях (Setup уже вернул ошибку раньше, fail-closed).
// spec: C1
func Test_Config_Actions_BadBinding(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Keybindings.Copy = []string{"Ctrl+NoSuchKey"}
	reg := cfg.Actions()
	require.NotNil(t, reg)
	require.Equal(t, fyneterm.DefaultKeybindings().Copy,
		reg.Get(fyneterm.ActionCopy).Bindings)
}

// Test_Config_ApplyBindings - правка горячих клавиш из окна настроек:
// привязки применяются к существующему реестру, конфликт отвергается
// (SPEC U2 п.7), пустой список отключает действие.
// spec: C1
func Test_Config_ApplyBindings(t *testing.T) {
	cfg := DefaultConfig()
	reg := cfg.Actions()

	cfg.Keybindings.Copy = []string{"Ctrl+Insert"}
	require.NoError(t, cfg.ApplyBindings(reg))
	require.Equal(t, "Ctrl+Insert",
		reg.Get(fyneterm.ActionCopy).Bindings[0].String())

	cfg.Keybindings.Settings = []string{} // окно настроек без сочетания
	require.NoError(t, cfg.ApplyBindings(reg))
	require.Equal(t, 0, len(reg.Get(ActionSettings).Bindings))

	// Конфликт: одно сочетание на два действия.
	cfg.Keybindings.Copy = []string{"Ctrl+Shift+Y"}
	cfg.Keybindings.Paste = []string{"Ctrl+Shift+Y"}
	err := cfg.ApplyBindings(reg)
	require.ErrorIs(t, err, ErrBadConfig)
	require.Contains(t, err.Error(), "Ctrl+Shift+Y")

	// Ошибка разбора сочетания.
	cfg.Keybindings.Copy = []string{"Ctrl+NoSuchKey"}
	require.Error(t, cfg.ApplyBindings(reg))
}

// Test_Settings_Keyboard - вкладка «Клавиатура»: каждое действие реестра
// (кроме вкладок, которых ещё нет) имеет строку формы, значения
// читаются/пишутся, конфликт виден при применении.
// spec: C1
func Test_Settings_Keyboard(t *testing.T) {
	rows := SettingsByGroup(GroupKeyboard)
	require.True(t, len(rows) >= 16, "вкладка Keyboard должна быть наполнена")
	cfg := DefaultConfig()
	keys := make(map[string]bool)
	for _, s := range rows {
		keys[s.Key] = true
	}
	for _, s := range rows {
		require.True(t, strings.HasPrefix(s.Key, "keybindings."),
			"строка %q должна быть ключом keybindings", s.Key)
		require.True(t, s.Value(&cfg) != "", "привязка по умолчанию не пуста (%q)", s.Key)
	}
	for _, key := range []string{"keybindings.copy", "keybindings.paste",
		"keybindings.settings", "keybindings.fullscreen",
		"keybindings.tab-move-left", "keybindings.tab-move-right"} {
		require.True(t, keys[key], "нет строки для %q", key)
	}

	// Чтение и запись через значение формы.
	var copyRow Setting
	for _, s := range rows {
		if s.Key == "keybindings.copy" {
			copyRow = s
		}
	}
	require.NoError(t, copyRow.Apply(&cfg, "Ctrl+Insert Ctrl+Shift+Insert"))
	require.Equal(t, "Ctrl+Insert Ctrl+Shift+Insert", copyRow.Value(&cfg))

	// Пустое значение - действие отключено (список пуст, но не nil).
	require.NoError(t, copyRow.Apply(&cfg, "  "))
	require.Equal(t, 0, len(cfg.Keybindings.Copy))
}

// Test_Config_ValidateBindings - конфликт привязок в конфигурации
// отвергается валидацией (SPEC U2 п.7, fail-closed): иначе окно настроек
// сохранило бы файл, где одно сочетание делает два разных действия.
// spec: C1
func Test_Config_ValidateBindings(t *testing.T) {
	cfg := DefaultConfig()
	require.NoError(t, cfg.ValidateBindings())

	cfg.Keybindings.Copy = []string{"Ctrl+Shift+Tab"}
	cfg.Keybindings.Paste = []string{"Ctrl+Shift+Tab"}
	err := cfg.ValidateBindings()
	require.ErrorIs(t, err, ErrBadConfig)
	require.Contains(t, err.Error(), "Ctrl+Shift+Tab")
	require.Error(t, cfg.Validate(),
		"Validate тоже должен ловить конфликт привязок")

	// Разные сочетания - снова порядок.
	cfg.Keybindings.Paste = []string{"Ctrl+Shift+V"}
	require.NoError(t, cfg.Validate())
}

// Test_Keybindings_TabMove - умолчания перестановки вкладок и свободные
// Ctrl+Tab/Ctrl+Shift+Tab (SPEC U3 п.5-6): сочетания вкладок по умолчанию
// не конфликтуют между собой, а Ctrl+Tab остаётся незанятым - его
// перехватывают оконные менеджеры и IDE, поэтому в cterm он только
// доступен для назначения в редакторе клавиш.
// spec: C1
func Test_Keybindings_TabMove(t *testing.T) {
	kb := DefaultKeybindingsConfig()
	require.Equal(t, []string{"Ctrl+Shift+PageUp"}, kb.TabMoveLeft)
	require.Equal(t, []string{"Ctrl+Shift+PageDown"}, kb.TabMoveRight)
	require.Equal(t, []string{"Ctrl+Shift+Home"}, kb.TabMoveFirst)
	require.Equal(t, []string{"Ctrl+Shift+End"}, kb.TabMoveLast)
	require.Equal(t, []string{"Ctrl+Shift+1", "Ctrl+Shift+2",
		"Ctrl+Shift+3", "Ctrl+Shift+4", "Ctrl+Shift+5", "Ctrl+Shift+6",
		"Ctrl+Shift+7", "Ctrl+Shift+8", "Ctrl+Shift+9", "Ctrl+Alt+Shift+0"},
		kb.TabMoveTo)
	require.Equal(t, []string{"Ctrl+PageDown"}, kb.TabNext)
	require.Equal(t, []string{"Ctrl+PageUp"}, kb.TabPrev)

	cfg := DefaultConfig()
	require.NoError(t, cfg.ValidateBindings(), "умолчания не конфликтуют")

	// Ни одно действие по умолчанию не занимает Ctrl+Tab/Ctrl+Shift+Tab.
	free := []fyneterm.Binding{}
	for _, s := range []string{"Ctrl+Tab", "Ctrl+Shift+Tab"} {
		b, err := fyneterm.ParseBinding(s)
		require.NoError(t, err)
		free = append(free, b)
	}
	reg := cfg.Actions()
	for _, b := range free {
		for _, a := range reg.All() {
			for _, got := range a.Bindings {
				require.False(t, got.Matches(b.Key, b.Mods),
					"действие %q не должно занимать %q", a.ID, b.String())
			}
		}
	}

	// Назначить Ctrl+Tab вручную можно: это не ошибка конфигурации.
	cfg.Keybindings.TabNext = []string{"Ctrl+Tab"}
	require.NoError(t, cfg.ValidateBindings())
}

// Test_Config_WidgetTheme - регресс бага 0032: виджет новой вкладки
// получает тему из КОНФИГУРАЦИИ, а не тему свежего движка (по умолчанию).
// Иначе выбранная в настройках тема действовала только на первую вкладку.
// spec: C1
func Test_Config_WidgetTheme(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Theme.Name = "light"
	term, err := vt.New(80, 25)
	require.NoError(t, err)
	require.Equal(t, "classic", term.Theme().Name, "у нового движка тема по умолчанию")

	wc := cfg.WidgetConfig(term)
	require.Equal(t, "light", wc.Theme.Name,
		"виджет берёт тему из конфигурации")

	// Тема из файла тоже разрешается.
	dir := t.TempDir()
	th, ok := vt.BuiltinTheme("green-unix")
	require.True(t, ok)
	path := filepath.Join(dir, "custom.yaml")
	require.NoError(t, SaveThemeFile(path, th))
	cfg.Theme = ThemeConfig{File: path}
	wc = cfg.WidgetConfig(term)
	require.Equal(t, th.Background, wc.Theme.Background)

	// Неразрешимая тема: остаётся тема движка (ошибку уже сообщил Setup).
	cfg.Theme = ThemeConfig{Name: "nosuch"}
	wc = cfg.WidgetConfig(term)
	require.Equal(t, "classic", wc.Theme.Name)
}

// Test_Config_WidgetOpacityZero - регресс бага 0042: прозрачность 0 (100%
// прозрачности) должна доходить до виджета как есть, а не превращаться в
// 1.0 («не задано»). Для этого WidgetConfig выставляет OpacitySet.
// spec: C1
func Test_Config_WidgetOpacityZero(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Window.Opacity = 0
	term, err := vt.New(80, 25)
	require.NoError(t, err)
	wc := cfg.WidgetConfig(term)
	require.Equal(t, 0.0, wc.Opacity, "100% прозрачности")
	require.True(t, wc.OpacitySet, "0 - заданное значение, а не «не задано»")
}

// Test_Config_ScrollLineKeys - построчная прокрутка истории (SPEC W11c):
// умолчания Shift+Up/Down и привязка действий в реестре через ApplyBindings.
// spec: C1
func Test_Config_ScrollLineKeys(t *testing.T) {
	kb := DefaultKeybindingsConfig()
	require.Equal(t, []string{"Shift+Up"}, kb.ScrollLineUp)
	require.Equal(t, []string{"Shift+Down"}, kb.ScrollLineDown)

	cfg := DefaultConfig()
	cfg.Keybindings.ScrollLineUp = []string{"Alt+u"}
	reg := cfg.Actions()
	a := reg.Get(fyneterm.ActionScrollLineUp)
	require.NotNil(t, a)
	require.True(t, len(a.Bindings) == 1 && a.Bindings[0].Key == fyne.KeyU)
}

// EOF: "config_actions_test.go"
