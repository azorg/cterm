// File: "config_test.go"

package cterm

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/azorg/cterm/pkg/yconf"

	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// Test_ParseDragToWheel - ключ terminal.drag-to-wheel (план 0063 P2):
// auto|on|off, auto = включено только в мобильном режиме; мусор отвергается
// (fail-closed).
// spec: C1
func Test_ParseDragToWheel(t *testing.T) {
	for in, want := range map[string]DragToWheelMode{
		"":     DragToWheelAuto,
		"auto": DragToWheelAuto,
		"AUTO": DragToWheelAuto,
		"on":   DragToWheelOn,
		"true": DragToWheelOn,
		"off":  DragToWheelOff,
		"no":   DragToWheelOff,
	} {
		got, err := ParseDragToWheel(in)
		require.NoError(t, err, "значение %q", in)
		require.Equal(t, want, got, "значение %q", in)
	}
	_, err := ParseDragToWheel("sometimes")
	require.ErrorIs(t, err, ErrBadConfig)

	// auto: вкл в мобильном, выкл на десктопе; on/off - безусловно.
	require.True(t, dragToWheelEnabled("", true))
	require.False(t, dragToWheelEnabled("", false))
	require.True(t, dragToWheelEnabled("on", false))
	require.False(t, dragToWheelEnabled("off", true))
	require.False(t, dragToWheelEnabled("мусор", true), "fail-closed")
}

// Test_Config_DragToWheelAlternateScroll - умолчания и валидация
// (план 0063): drag-to-wheel=auto, alternate-scroll=true (nil), мусор в
// drag-to-wheel - ошибка Validate.
// spec: C1
func Test_Config_DragToWheelAlternateScroll(t *testing.T) {
	c := DefaultConfig()
	require.Equal(t, "auto", c.Terminal.DragToWheel, "умолчание auto")
	require.Nil(t, c.Terminal.AlternateScroll, "alternate-scroll по умолчанию вкл")

	// WidgetConfig: auto -> вкл в --mobile, выкл на десктопе.
	term, err := vt.New(80, 25)
	require.NoError(t, err)
	c.Mobile = true
	require.True(t, c.WidgetConfig(term).DragToWheel, "auto в мобильном")
	c.Mobile = false
	require.False(t, c.WidgetConfig(term).DragToWheel, "auto на десктопе")
	c.Terminal.DragToWheel = "on"
	require.True(t, c.WidgetConfig(term).DragToWheel, "on всегда")
	require.False(t, c.WidgetConfig(term).AlternateScrollOff,
		"alternate-scroll вкл по умолчанию")

	// Явное false выключает alternate-scroll.
	off := false
	c.Terminal.AlternateScroll = &off
	require.True(t, c.WidgetConfig(term).AlternateScrollOff)

	// Мусор в drag-to-wheel - ошибка конфигурации.
	c.Terminal.DragToWheel = "мусор"
	require.ErrorIs(t, c.Validate(), ErrBadConfig)
}

// Test_Config_ErrorMessagesEnglish - SPEC Q7: сообщения об ошибках
// конфигурации (CLI/GUI) - английские (ASCII), без русских слов.
// spec: C1
func Test_Config_ErrorMessagesEnglish(t *testing.T) {
	cases := map[string]func(*Config){
		"window size":        func(c *Config) { c.Window.Width = 0 },
		"mobile-orientation": func(c *Config) { c.MobileOrientation = "diagonal" },
		"title-mode":         func(c *Config) { c.Window.TitleMode = "sideways" },
		"font size":          func(c *Config) { c.Font.Size = 0 },
	}
	for name, breakCfg := range cases {
		c := DefaultConfig()
		breakCfg(&c)
		err := c.Validate()
		require.Error(t, err, "case %s", name)
		for _, r := range err.Error() {
			require.True(t, r < 128,
				"case %s: сообщение %q содержит не-ASCII %q",
				name, err, r)
		}
	}
}

// Test_Config_RejectPrintableBinding - U-103 (остаток бага 0231):
// привязка к печатной клавише без Ctrl/Alt/Super отвергается: символ всё
// равно приходит отдельным TypedRune и уходит программе. Служебные клавиши
// и сочетания с Ctrl/Alt/Super разрешены.
// spec: C1
func Test_Config_RejectPrintableBinding(t *testing.T) {
	// Интеграционно: Validate()/ValidateBindings() отвергают такую
	// привязку в реальной конфигурации.
	c := DefaultConfig()
	c.Keybindings.TabNew = []string{"space"}
	err := c.ValidateBindings()
	require.ErrorIs(t, err, ErrBadConfig,
		"привязка к пробелу должна отвергаться")
	require.Contains(t, err.Error(), "printable",
		"подсказка про печатную клавишу: %v", err)
	c.Keybindings.TabClose = []string{"shift+c"}
	require.ErrorIs(t, c.Validate(), ErrBadConfig,
		"Validate обязан проверять привязки (U-103)")

	// Матрица правил - на отдельном реестре (без конфликтов сочетаний).
	check := func(binding string) error {
		reg := fyneterm.NewRegistry()
		b, perr := fyneterm.ParseBindings([]string{binding})
		require.NoError(t, perr, "разбор %q", binding)
		reg.Add(&fyneterm.Action{ID: "probe", Bindings: b, Defaults: b})
		return rejectPrintableBindings(reg)
	}
	for _, binding := range []string{"space", "c", "Shift+c", "1", ";"} {
		require.ErrorIs(t, check(binding), ErrBadConfig,
			"печатная привязка %q должна отвергаться", binding)
	}
	for _, binding := range []string{
		"Ctrl+space", "Ctrl+c", "Alt+c", "F1", "Enter", "Tab",
		"Shift+Tab", "Shift+PageUp", "Ctrl+Alt+K",
		"Super+0", "Super+1", "Super+Left",
	} {
		require.NoError(t, check(binding),
			"привязка %q должна приниматься", binding)
	}
}

// EOF: "config_test.go"

// Test_Config_WindowConfirmClose - подтверждение закрытия ОКНА (SPEC U3
// п.8, баг 0021): нулевое значение - «спрашивать», чтобы старая
// конфигурация без ключа вела себя безопасно; явный false выключает
// вопрос. Умолчание tabs.confirm-close при этом НЕ меняется.
// spec: C1
func Test_Config_WindowConfirmClose(t *testing.T) {
	c := DefaultConfig()
	require.True(t, c.Window.ConfirmCloseMode(), "умолчание - спрашивать")
	require.False(t, c.Tabs.ConfirmCloseMode(),
		"умолчание закрытия ВКЛАДКИ осталось false")

	// Старый конфиг без нового ключа (обратная совместимость).
	dir := t.TempDir()
	path := filepath.Join(dir, "cterm.yaml")
	require.NoError(t, os.WriteFile(path, []byte(
		"window:\n  width: 90\n  height: 30\n"), 0o600))
	old := DefaultConfig()
	old.Window.ConfirmClose = nil
	require.NoError(t, yconf.Read(&old, path))
	require.True(t, old.Window.ConfirmCloseMode(),
		"без ключа window.confirm-close окно спрашивает")

	// Явное выключение работает и переживает запись/чтение.
	on := false
	old.Window.ConfirmClose = &on
	require.False(t, old.Window.ConfirmCloseMode())
	require.NoError(t, yconf.Write(&old, path))
	back := DefaultConfig()
	require.NoError(t, yconf.Read(&back, path))
	require.False(t, back.Window.ConfirmCloseMode(),
		"явный false сохраняется в файле")
}

// Test_ExampleConfigFile - эталонный пример doc/configs/cterm.yaml (его
// ставит инсталлятор в <docdir>/configs) читается и проходит Validate:
// пример не должен расходиться с умолчаниями и структурой конфигурации
// (U-8-ДОП: в примере есть layout.pane-numbers).
// spec: C1
func Test_ExampleConfigFile(t *testing.T) {
	path := filepath.Join("doc", "configs", "cterm.yaml")
	c := DefaultConfig()
	require.NoError(t, yconf.Read(&c, path), "пример конфигурации читается")
	require.NoError(t, c.Validate(), "пример проходит проверку")
	require.True(t, c.Layout.PaneNumbersEnabled())
}

// Test_Config_ScrollFollow - U-7б: умолчания «Scroll on output» (выкл) и
// «Scroll on keystroke» (вкл); явные значения перекрывают умолчание.
// spec: C1
func Test_Config_ScrollFollow(t *testing.T) {
	c := DefaultConfig()
	require.False(t, c.Terminal.ScrollOnOutputEnabled(),
		"по умолчанию вывод не уводит вид к низу")
	require.True(t, c.Terminal.ScrollOnKeystrokeEnabled(),
		"по умолчанию клавиша возвращает к приглашению")

	on := true
	c.Terminal.ScrollOnOutput = &on
	off := false
	c.Terminal.ScrollOnKeystroke = &off
	require.True(t, c.Terminal.ScrollOnOutputEnabled())
	require.False(t, c.Terminal.ScrollOnKeystrokeEnabled())
}

// Test_Config_ScrollbackUnlimited - U-7(в): terminal.scrollback=-1 означает
// «без ограничения» (как Unlimited в xfce4-terminal): значение проходит
// Validate, а движку передаётся очень большой предел; значения < -1 -
// ошибка (fail-closed).
// spec: C1
func Test_Config_ScrollbackUnlimited(t *testing.T) {
	c := DefaultConfig()
	c.Terminal.Scrollback = ScrollbackUnlimited
	require.NoError(t, c.Validate())
	require.Equal(t, unlimitedScrollbackLines, c.Terminal.ScrollbackLimit())

	c.Terminal.Scrollback = 0
	require.Equal(t, 0, c.Terminal.ScrollbackLimit(), "0 - без истории")
	c.Terminal.Scrollback = 5000
	require.Equal(t, 5000, c.Terminal.ScrollbackLimit())

	c.Terminal.Scrollback = -2
	require.ErrorIs(t, c.Validate(), ErrBadConfig,
		"значения меньше -1 отвергаются")
}

// Test_Config_UnsafePaste - SPEC U8: terminal.unsafe-paste = warn (умолчание)
// | allow | block; неизвестное значение отвергается (fail-closed);
// геттер неизвестное/пустое трактует как warn.
// spec: C1
func Test_Config_UnsafePaste(t *testing.T) {
	c := DefaultConfig()
	require.Equal(t, "warn", c.Terminal.UnsafePasteMode())
	for _, mode := range []string{"warn", "allow", "block"} {
		c.Terminal.UnsafePaste = mode
		require.NoError(t, c.Validate(), "режим %q", mode)
		require.Equal(t, mode, c.Terminal.UnsafePasteMode())
	}
	c.Terminal.UnsafePaste = "bogus"
	require.ErrorIs(t, c.Validate(), ErrBadConfig)
	require.Equal(t, "warn", c.Terminal.UnsafePasteMode(),
		"неизвестный режим трактуется как warn")
}
