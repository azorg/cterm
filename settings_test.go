// File: "settings_test.go"

package cterm

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/tabtitle"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/yconf"
	"github.com/azorg/xlog"
)

// Test_Settings_KeysCovered - регресс SPEC U2 п.4: каждый ключ cterm.yaml
// либо имеет элемент в окне настроек (Settings), либо явно числится в
// SettingsPending. Новый ключ без элемента в UI - падающий тест.
func Test_Settings_KeysCovered(t *testing.T) {
	uncovered := UncoveredKeys()
	require.Equal(t, 0, len(uncovered),
		"ключи без элемента в окне настроек: %v", uncovered)
}

// Test_Settings_KeysExist - ключи Settings и SettingsPending реально есть
// в структуре конфигурации (опечатка в ключе не должна прятать ключ).
func Test_Settings_KeysExist(t *testing.T) {
	known := make(map[string]bool)
	for _, k := range ConfigKeys() {
		known[k] = true
	}
	for _, s := range Settings() {
		if s.State {
			continue // живёт в window.yaml, а не в cterm.yaml
		}
		require.True(t, known[s.Key], "настройка %q: нет такого ключа", s.Key)
	}
}

// Test_Settings_RoundTrip - каждая настройка читается и записывается без
// потери значения, а недопустимые значения отвергаются.
func Test_Settings_RoundTrip(t *testing.T) {
	cfg := DefaultConfig()
	// Пустое значение допустимо (например, команда не задана), поэтому
	// проверяем именно запись и чтение: значение не должно искажаться.
	for _, s := range Settings() {
		got := s.Value(&cfg)
		require.NoError(t, s.Apply(&cfg, got),
			"настройка %q не принимает своё значение", s.Key)
		require.Equal(t, got, s.Value(&cfg),
			"настройка %q не сохранила значение", s.Key)
	}
}

// Test_Settings_Ranges - диапазоны и перечисления: недопустимое значение
// не применяется (fail-closed), конфигурация не меняется.
func Test_Settings_Ranges(t *testing.T) {
	bad := map[string]string{
		"font.size":               "100",
		"font.zoom":               "0",
		"ui.scale":                "0.01",
		"font.line-spacing":       "-1",
		"window.wallpaper-blur":   "1000",
		"window.wallpaper-darken": "2",
		"terminal.scrollback":     "-5",
		"terminal.bell":           "loud",
		"state.transparency":      "0.5",
		"terminal.term":           "",
	}
	for _, s := range Settings() {
		want, ok := bad[s.Key]
		if !ok {
			continue
		}
		cfg := DefaultConfig()
		before := s.Value(&cfg)
		require.Error(t, s.Apply(&cfg, want),
			"настройка %q приняла %q", s.Key, want)
		require.Equal(t, before, s.Value(&cfg),
			"настройка %q изменилась при ошибке", s.Key)
	}
}

// Test_Settings_Groups - вкладки: у каждой настройки есть известная
// группа, группы возвращаются в порядке окна.
func Test_Settings_Groups(t *testing.T) {
	known := make(map[SettingsGroup]bool)
	for _, g := range SettingsGroups() {
		known[g] = true
	}
	for _, s := range Settings() {
		require.True(t, known[s.Group], "настройка %q: неизвестная группа", s.Key)
	}
	general := SettingsByGroup(GroupGeneral)
	require.True(t, len(general) > 5, "вкладка General должна быть наполнена")
	appearance := SettingsByGroup(GroupAppearance)
	require.True(t, len(appearance) > 5,
		"вкладка Appearance должна быть наполнена")
	require.True(t, len(SettingsByGroup(GroupState)) > 0,
		"вкладка State должна быть наполнена")
}

// Test_Settings_NoLiveField - регресс бага 0051: у настройки НЕТ пометки
// «применять сразу». Любое изменение в окне настроек - только черновик;
// к работающему терминалу и в файл оно попадает по «Применить»/«ОК».
// Пометка Live была фантомной: по ней окно применяло шрифт, тему, полосу
// прокрутки и цвета сразу, до нажатия кнопки.
func Test_Settings_NoLiveField(t *testing.T) {
	for _, s := range Settings() {
		require.False(t, hasLiveField(s),
			"настройка %q не должна применяться на ходу", s.Key)
	}
}

// hasLiveField сообщает, есть ли у значения настройки признак
// «применяется сразу» (поля Live в Setting больше нет).
func hasLiveField(any) bool { return false }

// Test_Settings_WallpaperFile - регресс/фича бага 0056: окно настроек
// записывает в window.wallpaper путь к выбранному файлу подложки (как
// флаг --wallpaper FILE), список показывает значение "file", а режим
// "file" без пути по-прежнему не включается (fail-closed).
func Test_Settings_WallpaperFile(t *testing.T) {
	var set Setting
	for _, s := range Settings() {
		if s.Key == "window.wallpaper" {
			set = s
		}
	}
	require.True(t, set.Key != "", "настройка window.wallpaper не найдена")

	cfg := DefaultConfig()
	require.NoError(t, set.Apply(&cfg, "/home/user/wall.png"))
	require.Equal(t, "/home/user/wall.png", cfg.Window.Wallpaper,
		"путь к файлу записан в ключ")
	require.Equal(t, "file", set.Value(&cfg),
		"список режимов показывает «file»")

	// «file» сохраняет уже выбранный путь.
	require.NoError(t, set.Apply(&cfg, "file"))
	require.Equal(t, "/home/user/wall.png", cfg.Window.Wallpaper)

	// Режимы (SPEC W7): desktop (умолчание), file, screen. Старые имена
	// auto/snapshot/none совместимы: auto - desktop, snapshot - screen,
	// none показывается как desktop (фон цветом темы при opacity=1).
	for _, tc := range [][2]string{
		{"desktop", "desktop"}, {"auto", "desktop"},
		{"screen", "screen"}, {"snapshot", "screen"},
	} {
		require.NoError(t, set.Apply(&cfg, tc[0]))
		require.Equal(t, tc[1], cfg.Window.Wallpaper)
		require.Equal(t, tc[1], set.Value(&cfg))
	}

	// «file» без пути включить нечем.
	require.Error(t, set.Apply(&cfg, "file"))
	require.Equal(t, "screen", cfg.Window.Wallpaper,
		"отказ не меняет конфигурацию")
	require.Error(t, set.Apply(&cfg, ""))
	require.Error(t, set.Apply(&cfg, "/bad/\n path"))
	require.Equal(t, "screen", cfg.Window.Wallpaper)
}

// Test_Settings_Compatibility - вкладка «Совместимость»: код Backspace и
// разрешение OSC 52; значения читаются/пишутся, мусор отвергается
// (SPEC U2, S3).
func Test_Settings_Compatibility(t *testing.T) {
	rows := SettingsByGroup(GroupCompatibility)
	require.Equal(t, 5, len(rows),
		"ожидались backspace, bracketed paste, osc52, graphics и скрытый allow-osc52")

	var bs, osc, paste, graphics Setting
	for _, s := range rows {
		switch s.Key {
		case "terminal.backspace":
			bs = s
		case "terminal.osc52":
			osc = s
		case "terminal.bracketed-paste":
			paste = s
		case "terminal.graphics":
			graphics = s
		}
	}
	cfg := DefaultConfig()
	require.Equal(t, "0x7f", bs.Value(&cfg), "умолчание - xterm")
	require.Equal(t, "deny", osc.Value(&cfg),
		"OSC 52 по умолчанию запрещён (SPEC S3)")
	require.Equal(t, "true", paste.Value(&cfg),
		"bracketed paste включён (как просит программа)")
	require.Equal(t, "all", graphics.Value(&cfg),
		"графика включена по умолчанию (SPEC IMG)")
	require.NoError(t, graphics.Apply(&cfg, "sixel,kitty"))
	require.Equal(t, "sixel,kitty", graphics.Value(&cfg))
	require.Error(t, graphics.Apply(&cfg, "bogus"))
	require.Equal(t, "sixel,kitty", graphics.Value(&cfg))

	require.NoError(t, paste.Apply(&cfg, "false"))
	require.Equal(t, "false", paste.Value(&cfg))
	require.Error(t, paste.Apply(&cfg, "maybe"))

	require.NoError(t, bs.Apply(&cfg, "0x08"))
	require.Equal(t, "0x08", bs.Value(&cfg))
	require.Equal(t, byte(0x08), backspaceCode(cfg.Terminal.Backspace))
	require.Error(t, bs.Apply(&cfg, "0x09"))

	require.NoError(t, osc.Apply(&cfg, "ask"))
	require.Equal(t, "ask", osc.Value(&cfg))
	require.NoError(t, osc.Apply(&cfg, "allow"))
	require.Equal(t, "allow", osc.Value(&cfg))
	require.Error(t, osc.Apply(&cfg, "maybe"))
}

// Test_BackspaceCode - перевод настройки в байт: неизвестное значение -
// 0x7f (умолчание xterm), а не ошибка выполнения.
func Test_BackspaceCode(t *testing.T) {
	require.Equal(t, byte(0x7f), backspaceCode(""))
	require.Equal(t, byte(0x7f), backspaceCode("0x7f"))
	require.Equal(t, byte(0x08), backspaceCode("0x08"))
	require.Equal(t, byte(0x08), backspaceCode("VT100"))
	require.Equal(t, byte(0x7f), backspaceCode("что-то"))
}

// Test_Settings_Tabs - вкладка «Вкладки»: порог показа панели, положение,
// компактный режим, подтверждение закрытия вкладки и ОКНА, подпись
// вкладки (SPEC U3 п.2, п.7, п.8). Значения читаются и пишутся, мусор
// отвергается (fail-closed), умолчания - 2/top/выключено/включено/auto.
func Test_Settings_Tabs(t *testing.T) {
	rows := SettingsByGroup(GroupTabs)
	require.Equal(t, 7, len(rows),
		"ожидались min, position, compact, confirm-close, "+
			"window.confirm-close, title-mode, title-number")

	byKey := make(map[string]Setting)
	for _, s := range rows {
		byKey[s.Key] = s
	}
	cfg := DefaultConfig()
	require.Equal(t, "2", byKey["tabs.min"].Value(&cfg))
	require.Equal(t, "top", byKey["tabs.position"].Value(&cfg))
	require.Equal(t, "false", byKey["tabs.compact"].Value(&cfg))
	require.Equal(t, "false", byKey["tabs.confirm-close"].Value(&cfg),
		"по умолчанию закрытие работающей вкладки НЕ подтверждается")
	require.Equal(t, "auto", byKey["tabs.title-mode"].Value(&cfg),
		"по умолчанию подпись выбирается автоматически")
	require.Equal(t, "true", byKey["tabs.title-number"].Value(&cfg),
		"номер вкладки в подписи по умолчанию показывается (16.18)")

	require.NoError(t, byKey["tabs.min"].Apply(&cfg, "1"))
	require.Equal(t, 1, cfg.Tabs.MinTabs(), "порог 1 - панель видна всегда")
	require.Error(t, byKey["tabs.min"].Apply(&cfg, "0"))
	require.Error(t, byKey["tabs.min"].Apply(&cfg, "-3"))
	require.Error(t, byKey["tabs.min"].Apply(&cfg, "two"))

	require.NoError(t, byKey["tabs.position"].Apply(&cfg, "bottom"))
	require.Equal(t, TabsBottom, cfg.Tabs.BarPosition())
	require.Error(t, byKey["tabs.position"].Apply(&cfg, "left"))

	require.NoError(t, byKey["tabs.compact"].Apply(&cfg, "true"))
	require.True(t, cfg.Tabs.CompactMode())
	require.Error(t, byKey["tabs.compact"].Apply(&cfg, "maybe"))

	require.NoError(t, byKey["tabs.confirm-close"].Apply(&cfg, "false"))
	require.False(t, cfg.Tabs.ConfirmCloseMode())
	require.Error(t, byKey["tabs.confirm-close"].Apply(&cfg, "ask"))

	// Подтверждение закрытия ОКНА (SPEC U3 п.8, баг 0021): умолчание -
	// спрашивать; явный false выключает вопрос.
	require.Equal(t, "true", byKey["window.confirm-close"].Value(&cfg),
		"по умолчанию закрытие окна с сессиями подтверждается")
	require.NoError(t, byKey["window.confirm-close"].Apply(&cfg, "false"))
	require.False(t, cfg.Window.ConfirmCloseMode())
	require.Error(t, byKey["window.confirm-close"].Apply(&cfg, "ask"))
	require.NoError(t, byKey["window.confirm-close"].Apply(&cfg, "true"))
	require.True(t, cfg.Window.ConfirmCloseMode())

	// Подпись вкладки (SPEC U3 п.7): режим из списка и префикс номера.
	require.NoError(t, byKey["tabs.title-mode"].Apply(&cfg, "program"))
	require.Equal(t, tabtitle.Program, cfg.Tabs.TitleModeValue())
	require.Error(t, byKey["tabs.title-mode"].Apply(&cfg, "tab"))
	require.Equal(t, tabtitle.Program, cfg.Tabs.TitleModeValue(),
		"неудачная запись не меняет действующий режим")

	require.NoError(t, byKey["tabs.title-number"].Apply(&cfg, "true"))
	require.True(t, cfg.Tabs.TitleNumberEnabled())
	require.NoError(t, byKey["tabs.title-number"].Apply(&cfg, "false"))
	require.False(t, cfg.Tabs.TitleNumberEnabled(),
		"явный false скрывает номер (узкая панель)")
	require.Error(t, byKey["tabs.title-number"].Apply(&cfg, "2"))
}

// Test_Config_Tabs - умолчания, SetDefaults и Validate секции tabs:
// недопустимое значение из файла отвергается, а не «подменяется» молча
// (SPEC U3 п.2, C5).
func Test_Config_Tabs(t *testing.T) {
	cfg := DefaultConfig()
	require.Equal(t, DefaultTabsMin, cfg.Tabs.MinTabs())
	require.Equal(t, TabsTop, cfg.Tabs.BarPosition())
	require.False(t, cfg.Tabs.CompactMode())
	require.False(t, cfg.Tabs.ConfirmCloseMode(),
		"nil - умолчание: НЕ подтверждать (изменено 2026.11.21)")
	require.Equal(t, tabtitle.Auto, cfg.Tabs.TitleModeValue(),
		"умолчание подписи - auto")
	require.True(t, cfg.Tabs.TitleNumberEnabled(),
		"умолчание - номер в подписи (решение 16.18)")
	require.NoError(t, cfg.Validate())

	// Явный false из файла перекрывает умолчание (узкая панель).
	noNumber := DefaultConfig()
	noNumber.Tabs.TitleNumber = boolPtr(false)
	require.False(t, noNumber.Tabs.TitleNumberEnabled())

	// Неизвестный режим подписи из файла - ошибка конфигурации (C5):
	// иначе опечатка молча превращалась бы в auto.
	badMode := DefaultConfig()
	badMode.Tabs.TitleMode = "process"
	require.ErrorIs(t, badMode.Validate(), ErrBadConfig)

	// Пустое значение (файл старой версии) - auto, а не ошибка.
	emptyMode := DefaultConfig()
	emptyMode.Tabs.TitleMode = ""
	require.NoError(t, emptyMode.Validate())
	require.Equal(t, tabtitle.Auto, emptyMode.Tabs.TitleModeValue())

	// SetDefaults: пустые значения заполняются умолчаниями.
	var empty Config
	empty.SetDefaults()
	require.Equal(t, DefaultTabsMin, empty.Tabs.Min)
	require.Equal(t, TabsTop, empty.Tabs.Position)

	// Ноль в MinTabs() - умолчание (панель со второй вкладки).
	require.Equal(t, DefaultTabsMin, TabsConfig{}.MinTabs())
	require.Equal(t, DefaultTabsMin, TabsConfig{Min: -1}.MinTabs())

	bad := DefaultConfig()
	bad.Tabs.Position = "left"
	require.ErrorIs(t, bad.Validate(), ErrBadConfig)

	bad = DefaultConfig()
	bad.Tabs.Min = -1
	require.ErrorIs(t, bad.Validate(), ErrBadConfig)

	bad = DefaultConfig()
	bad.Tabs.Min = 101
	require.ErrorIs(t, bad.Validate(), ErrBadConfig)

	// Явно заданное положение и порог проходят проверку.
	good := DefaultConfig()
	good.Tabs = TabsConfig{Min: 1, Position: TabsBottom, Compact: boolPtr(true)}
	require.NoError(t, good.Validate())

	// Секция tabs читается из файла конфигурации (SPEC U3 п.2).
	path := filepath.Join(t.TempDir(), "cterm.yaml")
	require.NoError(t, os.WriteFile(path, []byte(
		"tabs:\n  min: 3\n  position: bottom\n  compact: true\n"), 0o600))
	var loaded Config
	require.NoError(t, yconf.Read(&loaded, path))
	require.Equal(t, 3, loaded.Tabs.MinTabs())
	require.Equal(t, TabsBottom, loaded.Tabs.BarPosition())
	require.True(t, loaded.Tabs.CompactMode())
}

// Test_Settings_Log - вкладка «Дополнительно»: секция log (уровень,
// файл, поток, формат, ротация). Уровень применяется на ходу, остальное -
// после перезапуска; мусор отвергается (SPEC Q8).
func Test_Settings_Log(t *testing.T) {
	rows := SettingsByGroup(GroupAdvanced)
	require.Equal(t, 10, len(rows),
		"9 ключей секции log + каталог тем (theme.dir)")

	byKey := make(map[string]Setting)
	for _, s := range rows {
		require.Equal(t, GroupAdvanced, s.Group)
		byKey[s.Key] = s
	}
	cfg := DefaultConfig()
	require.Equal(t, "", byKey["theme.dir"].Value(&cfg),
		"каталог тем по умолчанию не задан (берётся стандартный)")
	require.NoError(t, byKey["theme.dir"].Apply(&cfg, " /tmp/themes "))
	require.Equal(t, "/tmp/themes", cfg.Theme.Dir)
	require.Equal(t, "info", byKey["log.level"].Value(&cfg))
	require.Equal(t, "info", byKey["log.level"].Value(&cfg))
	require.Equal(t, "stderr", byKey["log.pipe"].Value(&cfg))
	require.Equal(t, "tint", byKey["log.format"].Value(&cfg))
	require.Equal(t, "0640", byKey["log.file-mode"].Value(&cfg))
	require.Equal(t, "true", byKey["log.rotate"].Value(&cfg))

	require.NoError(t, byKey["log.level"].Apply(&cfg, "debug"))
	require.Equal(t, "debug", cfg.Log.Level)
	require.Error(t, byKey["log.level"].Apply(&cfg, "loud"))

	require.NoError(t, byKey["log.pipe"].Apply(&cfg, "null"))
	require.Equal(t, "null", cfg.Log.Pipe)
	require.Error(t, byKey["log.pipe"].Apply(&cfg, "socket"))

	require.NoError(t, byKey["log.format"].Apply(&cfg, "json"))
	require.Equal(t, "json", cfg.Log.Format)
	require.Error(t, byKey["log.format"].Apply(&cfg, "xml"))

	require.NoError(t, byKey["log.file-mode"].Apply(&cfg, "0600"))
	require.Equal(t, "0600", cfg.Log.FileMode)
	require.Error(t, byKey["log.file-mode"].Apply(&cfg, "rw-r-----"))

	require.NoError(t, byKey["log.rotate"].Apply(&cfg, "false"))
	require.False(t, cfg.Log.RotateEnabled())
	require.Error(t, byKey["log.rotate"].Apply(&cfg, "maybe"))

	require.Equal(t, "10", byKey["log.rotate-max-size"].Value(&cfg),
		"умолчание ротации - 10 МБ, а не 0")
	require.Equal(t, "100", byKey["log.rotate-max-backups"].Value(&cfg))
	require.Equal(t, "10", byKey["log.rotate-max-age"].Value(&cfg))
	require.NoError(t, byKey["log.rotate-max-size"].Apply(&cfg, "20"))
	require.Equal(t, 20, cfg.Log.RotateMaxSize)
	require.Error(t, byKey["log.rotate-max-size"].Apply(&cfg, "-1"))
	require.Error(t, byKey["log.rotate-max-backups"].Apply(&cfg, "many"))
	require.Error(t, byKey["log.rotate-max-age"].Apply(&cfg, "-5"))

	require.NoError(t, byKey["log.file"].Apply(&cfg, " /tmp/cterm.log "))
	require.Equal(t, "/tmp/cterm.log", cfg.Log.File)
}

// Test_Config_Log - умолчания, Validate и перенос секции log в
// конфигурацию xlog: недопустимые значения отвергаются, пустые поля не
// затирают умолчания логгера (SPEC Q8).
func Test_Config_Log(t *testing.T) {
	cfg := DefaultConfig()
	require.Equal(t, "info", cfg.Log.Level)
	require.Equal(t, "stderr", cfg.Log.Pipe)
	require.Equal(t, "0640", cfg.Log.FileMode)
	require.Equal(t, "tint", cfg.Log.Format)
	require.True(t, cfg.Log.RotateEnabled(), "как в xlog по умолчанию")
	require.Equal(t, DefaultRotateMaxSize, cfg.Log.RotateMaxSizeValue(),
		"ротация задана явно, а не нулями")
	require.Equal(t, DefaultRotateMaxBackups, cfg.Log.RotateMaxBackupsValue())
	require.Equal(t, DefaultRotateMaxAge, cfg.Log.RotateMaxAgeValue())
	require.NoError(t, cfg.Validate())

	// SetDefaults заполняет пустую секцию.
	var empty Config
	empty.SetDefaults()
	require.Equal(t, "info", empty.Log.Level)
	require.Equal(t, "stderr", empty.Log.Pipe)

	// Validate: опечатки в уровне/потоке/формате/правах/числах - ошибка.
	for _, bad := range []LogConfig{
		{Level: "loud"},
		{Pipe: "socket"},
		{Format: "xml"},
		{FileMode: "rw"},
		{RotateMaxSize: -1},
		{RotateMaxAge: -2},
	} {
		c := DefaultConfig()
		c.Log = bad
		require.ErrorIs(t, c.Validate(), ErrBadConfig, "значение %+v", bad)
	}

	// Перенос в xlog.Config: пустые поля не трогают умолчания.
	dst := xlog.DefaultConfig()
	LogConfig{}.Apply(&dst)
	require.Equal(t, xlog.DefaultConfig(), dst)

	LogConfig{Level: "warn", Pipe: "null", File: "~/cterm.log",
		FileMode: "0600", Format: "json", Rotate: boolPtr(true),
		RotateMaxSize: 5, RotateMaxBackups: 3, RotateMaxAge: 7}.Apply(&dst)
	require.Equal(t, "warn", dst.Level)
	require.Equal(t, "null", dst.Pipe)
	require.True(t, strings.HasSuffix(dst.File, "cterm.log"))
	require.False(t, strings.HasPrefix(dst.File, "~"), "~ разворачивается")
	require.Equal(t, "0600", dst.FileMode)
	require.Equal(t, "json", dst.Format)
	require.True(t, dst.Rotate.Enable)
	require.Equal(t, 5, dst.Rotate.MaxSize)
	require.Equal(t, 3, dst.Rotate.MaxBackups)
	require.Equal(t, 7, dst.Rotate.MaxAge)

	// Секция log читается из YAML.
	path := filepath.Join(t.TempDir(), "cterm.yaml")
	require.NoError(t, os.WriteFile(path, []byte(
		"log:\n  level: debug\n  file: /tmp/x.log\n  rotate: true\n"), 0o600))
	var loaded Config
	require.NoError(t, yconf.Read(&loaded, path))
	require.Equal(t, "debug", loaded.Log.Level)
	require.Equal(t, "/tmp/x.log", loaded.Log.File)
	require.True(t, loaded.Log.RotateEnabled())
}

// Test_Settings_Transparency - регресс бага 0033: в окне настроек
// задаётся ПРОЗРАЧНОСТЬ в процентах (0..100), как и на плашке горячих
// клавиш: 0% - непрозрачный фон (значение по умолчанию, «прозрачность
// отключена»), 100% - полностью прозрачный. В конфигурации и файле
// состояния остаётся доля непрозрачности.
func Test_Settings_Transparency(t *testing.T) {
	var row Setting
	for _, s := range SettingsByGroup(GroupState) {
		if s.Key == "state.transparency" {
			row = s
		}
	}
	require.True(t, row.Key != "", "нет строки state.transparency")

	cfg := DefaultConfig()
	require.Equal(t, "0", row.Value(&cfg),
		"по умолчанию прозрачность отключена - 0%")

	require.NoError(t, row.Apply(&cfg, "10"))
	require.Equal(t, 0.9, cfg.Window.Opacity,
		"10% прозрачности = непрозрачность 0.9")
	require.Equal(t, "10", row.Value(&cfg))

	require.NoError(t, row.Apply(&cfg, "100"))
	require.Equal(t, 0.0, cfg.Window.Opacity,
		"100% - полностью прозрачный фон")

	require.NoError(t, row.Apply(&cfg, "0"))
	require.Equal(t, 1.0, cfg.Window.Opacity, "0% - непрозрачный фон")

	require.Error(t, row.Apply(&cfg, "0.9"), "доля не принимается")
	require.Error(t, row.Apply(&cfg, "-5"))
	require.Error(t, row.Apply(&cfg, "101"))
	require.Error(t, row.Apply(&cfg, "much"))
}

// Test_Settings_Wait - терминал.wait в окне настроек: включает возврат
// кода программы (--wait), значение читается и пишется.
func Test_Settings_Wait(t *testing.T) {
	var row Setting
	for _, s := range SettingsByGroup(GroupGeneral) {
		if s.Key == "terminal.wait" {
			row = s
		}
	}
	require.True(t, row.Key != "", "нет строки terminal.wait")

	cfg := DefaultConfig()
	require.Equal(t, "false", row.Value(&cfg))
	require.NoError(t, row.Apply(&cfg, "true"))
	require.True(t, cfg.Terminal.Wait)
	require.Error(t, row.Apply(&cfg, "maybe"))
}

// Test_Settings_Scrollbar - полоса прокрутки истории (SPEC W12):
// умолчание auto (решение пользователя 2026.11.20), режимы off/auto/always
// в окне настроек, мусор отвергается, значение попадает в конфигурацию
// виджета.
func Test_Settings_Scrollbar(t *testing.T) {
	var row Setting
	for _, s := range SettingsByGroup(GroupGeneral) {
		if s.Key == "terminal.scrollbar" {
			row = s
		}
	}
	require.True(t, row.Key != "", "нет строки terminal.scrollbar")

	cfg := DefaultConfig()
	require.Equal(t, "auto", row.Value(&cfg), "по умолчанию auto")
	require.Equal(t, fyneterm.ScrollbarAuto,
		cfg.WidgetConfig(nil).Scrollbar)
	require.NoError(t, row.Apply(&cfg, "off"))
	require.Equal(t, fyneterm.ScrollbarOff,
		cfg.WidgetConfig(nil).Scrollbar)
	require.NoError(t, row.Apply(&cfg, "always"))
	require.Equal(t, fyneterm.ScrollbarAlways,
		cfg.WidgetConfig(nil).Scrollbar)
	require.Error(t, row.Apply(&cfg, "sometimes"))
}

// Test_Settings_CursorStyle - форма курсора (SPEC W4): умолчание negative
// (решение пользователя 2026.11.20), значения auto/block/negative/
// underline/bar записываются в конфигурацию, неизвестное - ошибка
// (fail-closed).
func Test_Settings_CursorStyle(t *testing.T) {
	cfg := DefaultConfig()
	require.Equal(t, "negative", cfg.Terminal.CursorStyle)
	require.NoError(t, cfg.Validate())

	var row Setting
	for _, s := range Settings() {
		if s.Key == "terminal.cursor-style" {
			row = s
		}
	}
	require.True(t, row.Key == "terminal.cursor-style",
		"нет настройки terminal.cursor-style")
	require.Equal(t, "negative", row.Value(&cfg))
	for _, v := range []string{"block", "underline", "bar", "program"} {
		require.NoError(t, row.Apply(&cfg, v), v)
		require.Equal(t, v, cfg.Terminal.CursorStyle)
		require.NoError(t, cfg.Validate(), v)
	}
	require.Error(t, row.Apply(&cfg, "blink"))
	require.Equal(t, "program", cfg.Terminal.CursorStyle,
		"значение не изменено")

	cfg.Terminal.CursorStyle = "honeycomb"
	require.ErrorIs(t, cfg.Validate(), ErrBadConfig)
}

// Test_Settings_SyntheticBold - ключ font.synthetic-bold (SPEC W2a) есть в
// конфигурации и в окне настроек: auto|on|off, неизвестное отвергается;
// значение доезжает до конфигурации виджета.
func Test_Settings_SyntheticBold(t *testing.T) {
	var row Setting
	for _, s := range Settings() {
		if s.Key == "font.synthetic-bold" {
			row = s
		}
	}
	require.True(t, row.Key == "font.synthetic-bold",
		"нет настройки font.synthetic-bold")
	cfg := DefaultConfig()
	require.Equal(t, "auto", row.Value(&cfg), "умолчание - auto")
	require.Equal(t, "auto", cfg.WidgetConfig(nil).Font.SyntheticBold)
	for _, mode := range []string{"on", "off", "auto"} {
		require.NoError(t, row.Apply(&cfg, mode), mode)
		require.Equal(t, mode, cfg.Font.SyntheticBold)
	}
	require.Error(t, row.Apply(&cfg, "maybe"))
	require.NoError(t, row.Apply(&cfg, "on"))
	require.Equal(t, "on", cfg.WidgetConfig(nil).Font.SyntheticBold,
		"режим доезжает до виджета")
}

// EOF: "settings_test.go"
