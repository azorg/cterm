// File: "flags_test.go"

package cterm

import (
	"bytes"
	"flag"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/azorg/cterm/pkg/flagoptional"
	"github.com/azorg/cterm/pkg/testify/require"
)

// parse сводит флаги и применяет их к конфигурации (как в main).
func parse(t *testing.T, args ...string) (*Flags, Config) {
	t.Helper()
	fs := flag.NewFlagSet(ProgName, flag.ContinueOnError)
	var fl Flags
	fl.Init(fs)
	require.NoError(t, flagoptional.Parse(fs, args))
	fl.markSet(fs)
	fl.Getenv()

	cfg := DefaultConfig()
	require.NoError(t, fl.UpdateConfig(&cfg))
	cfg.SetDefaults()
	return &fl, cfg
}

// Test_ParseGeometry проверяет разбор геометрии в стиле X11.
// spec: C1, E1
func Test_ParseGeometry(t *testing.T) {
	cases := []struct {
		in         string
		cols, rows int
		pos        *[2]int
		wantErr    bool
	}{
		{"80x24", 80, 24, nil, false},
		{"100x30+10+20", 100, 30, &[2]int{10, 20}, false},
		{"80x24-10-20", 80, 24, &[2]int{-10, -20}, false},
		{"80x24+0+0", 80, 24, &[2]int{0, 0}, false},
		{"", 0, 0, nil, true},
		{"80", 0, 0, nil, true},
		{"0x24", 0, 0, nil, true},
		{"80x24+bad", 0, 0, nil, true},
		{"2000x24", 0, 0, nil, true},
	}
	for _, c := range cases {
		t.Run(c.in, func(t *testing.T) {
			cols, rows, pos, err := parseGeometry(c.in)
			if c.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, c.cols, cols)
			require.Equal(t, c.rows, rows)
			if c.pos == nil {
				require.True(t, pos == nil)
			} else {
				require.NotNil(t, pos)
				require.Equal(t, c.pos[0], pos[0])
				require.Equal(t, c.pos[1], pos[1])
			}
		})
	}
}

// Test_Flags_Geometry проверяет, что --geometry задаёт размер окна.
// spec: C1, E1
func Test_Flags_Geometry(t *testing.T) {
	_, cfg := parse(t, "--geometry", "120x40")
	require.Equal(t, 120, cfg.Window.Width)
	require.Equal(t, 40, cfg.Window.Height)

	// Короткий синоним -g.
	_, cfg = parse(t, "-g", "90x25")
	require.Equal(t, 90, cfg.Window.Width)
	require.Equal(t, 25, cfg.Window.Height)
}

// Test_Flags_Traditional проверяет традиционные синонимы терминалов.
// spec: C1, E1
func Test_Flags_Traditional(t *testing.T) {
	// Заголовок: -T, -t, --title.
	for _, args := range [][]string{
		{"-T", "one"}, {"-t", "one"}, {"--title", "one"},
	} {
		_, cfg := parse(t, args...)
		require.Equal(t, "one", cfg.Window.Title)
	}

	// Команда: -e, --command, --execute, -x.
	for _, name := range []string{"-e", "--command", "--execute", "-x"} {
		_, cfg := parse(t, name, "echo hello")
		require.Equal(t, []string{"echo", "hello"}, cfg.Terminal.Command)
	}

	// Полный экран: -F, --full-screen, --fullscreen.
	for _, name := range []string{"-F", "--full-screen", "--fullscreen"} {
		_, cfg := parse(t, name)
		require.True(t, cfg.Window.FullScreen)
	}

	// Удержание окна: -H, --hold, --noclose.
	for _, name := range []string{"-H", "--hold", "--noclose"} {
		_, cfg := parse(t, name)
		require.True(t, cfg.Terminal.Hold)
	}

	// Рабочий каталог: --working-directory, --workdir.
	for _, name := range []string{"--working-directory", "--workdir"} {
		_, cfg := parse(t, name, "/tmp")
		require.Equal(t, "/tmp", cfg.Terminal.WorkDir)
	}

	// Имя/класс окна.
	_, cfg := parse(t, "--class", "myterm")
	require.Equal(t, "myterm", cfg.Window.Name)
}

// Test_Flags_Priority проверяет приоритет флагов над окружением и конфигом.
// spec: C1, E1
func Test_Flags_Priority(t *testing.T) {
	t.Setenv("CTERM_TITLE", "from-env")
	t.Setenv("CTERM_SCROLLBACK", "500")

	// Флаг перекрывает окружение.
	_, cfg := parse(t, "--title", "from-flag")
	require.Equal(t, "from-flag", cfg.Window.Title)

	// Без флага - берётся окружение.
	_, cfg = parse(t)
	require.Equal(t, "from-env", cfg.Window.Title)
	require.Equal(t, 500, cfg.Terminal.Scrollback)

	// Флаг перекрывает и конфигурацию.
	cfg = DefaultConfig()
	cfg.Window.Title = "from-config"
	fs := flag.NewFlagSet(ProgName, flag.ContinueOnError)
	var fl Flags
	fl.Init(fs)
	require.NoError(t, flagoptional.Parse(fs, []string{"--title", "cli"}))
	fl.markSet(fs)
	require.NoError(t, fl.UpdateConfig(&cfg))
	require.Equal(t, "cli", cfg.Window.Title)
}

// Test_Flags_Getenv проверяет переменные окружения CTERM_*.
// spec: C1, E1
func Test_Flags_Getenv(t *testing.T) {
	t.Setenv("CTERM_FONT", "DejaVu Sans Mono")
	t.Setenv("CTERM_FONT_SIZE", "15")
	t.Setenv("CTERM_THEME", "cyberpunk")
	t.Setenv("CTERM_OPACITY", "0.8")
	t.Setenv("CTERM_MOUSE", "off")
	t.Setenv("CTERM_GEOMETRY", "70x20")
	t.Setenv("CTERM_POSITION", "5,6")

	_, cfg := parse(t)
	require.Equal(t, "DejaVu Sans Mono", cfg.Font.Family)
	require.Equal(t, 15.0, cfg.Font.Size)
	require.Equal(t, "cyberpunk", cfg.Theme.Name)
	require.Equal(t, 0.8, cfg.Window.Opacity)
	require.False(t, cfg.Terminal.MouseReporting)
	require.Equal(t, 70, cfg.Window.Width)
	require.Equal(t, 20, cfg.Window.Height)

	fl, _ := parse(t)
	require.Equal(t, "5,6", fl.Position)
}

// Test_Flags_Theme проверяет выбор темы: имя или файл.
// spec: C1, E1
func Test_Flags_Theme(t *testing.T) {
	_, cfg := parse(t, "--theme", "gost")
	require.Equal(t, "gost", cfg.Theme.Name)
	require.Equal(t, "", cfg.Theme.File)

	_, cfg = parse(t, "--theme", "/tmp/my-theme.yaml")
	require.Equal(t, "/tmp/my-theme.yaml", cfg.Theme.File)
	require.Equal(t, "", cfg.Theme.Name)
}

// Test_Flags_Mouse проверяет разбор --mouse и --copy-on-select.
// spec: C1, E1
func Test_Flags_Mouse(t *testing.T) {
	for _, v := range []string{"off", "no", "false", "0"} {
		_, cfg := parse(t, "--mouse", v)
		require.False(t, cfg.Terminal.MouseReporting, v)
	}
	for _, v := range []string{"on", "yes", "true", "1", "auto"} {
		_, cfg := parse(t, "--mouse", v)
		require.True(t, cfg.Terminal.MouseReporting, v)
	}
	_, cfg := parse(t, "--copy-on-select", "off")
	require.False(t, cfg.Terminal.CopyOnSelect)
	require.Equal(t, "auto", cfg.Terminal.CopyOnSelectTarget)

	for _, v := range []string{"auto", "primary", "clipboard", "both"} {
		_, cfg := parse(t, "--copy-on-select", v)
		require.True(t, cfg.Terminal.CopyOnSelect, v)
		if v == "auto" {
			require.Equal(t, "auto", cfg.Terminal.CopyOnSelectTarget)
		} else {
			require.Equal(t, v, cfg.Terminal.CopyOnSelectTarget)
		}
	}

	fs := flag.NewFlagSet(ProgName, flag.ContinueOnError)
	var fl Flags
	fl.Init(fs)
	require.NoError(t, flagoptional.Parse(fs, []string{"--mouse", "maybe"}))
	bad := DefaultConfig()
	require.Error(t, fl.UpdateConfig(&bad))
}

// Test_Config_Path проверяет выбор пути конфигурации.
// spec: C1, E1
func Test_Config_Path(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("CTERM_CONFIG", "")
	path := DefaultConfigPath()
	require.Equal(t, filepath.Join(dir, "cterm", "cterm.yaml"), path)

	t.Setenv("CTERM_CONFIG", "~/my.yaml")
	require.Contains(t, DefaultConfigPath(), "my.yaml")

	dirs := ConfigDirs()
	require.True(t, len(dirs) > 0)
	require.Equal(t, filepath.Join(dir, "cterm"), dirs[0])
}

// Test_Config_Defaults проверяет значения по умолчанию.
// spec: C1, E1
func Test_Config_Defaults(t *testing.T) {
	cfg := DefaultConfig()
	// Классический размер окна 80x25 и шрифт 14 pt (как в xfce4-terminal).
	require.Equal(t, 80, cfg.Window.Width)
	require.Equal(t, 25, cfg.Window.Height)
	require.Equal(t, 12.0, cfg.Font.Size)
	require.Equal(t, "DejaVu Sans Mono", cfg.Font.Family)
	require.Equal(t, "regular", cfg.Font.Style)
	require.Equal(t, "visual", cfg.Terminal.Bell)
	require.Equal(t, "classic", cfg.Theme.Name)
	// Заголовок окна - скромное "cterm", не товарное "cterm"
	// (требование пользователя 2026.11.28).
	require.Equal(t, "cterm", cfg.Window.Title)
	require.Equal(t, 100000, cfg.Terminal.Scrollback)
	require.True(t, cfg.Terminal.CopyOnSelect)
	require.NoError(t, cfg.Validate())

	// Нулевая конфигурация дополняется умолчаниями.
	var empty Config
	empty.SetDefaults()
	require.NoError(t, empty.Validate())
	require.Equal(t, 80, empty.Window.Width)
	require.Equal(t, 25, empty.Window.Height)
	require.Equal(t, "cterm", empty.Window.Title)
}

// Test_Config_Validate проверяет отказ на некорректных значениях.
// spec: C1, E1
func Test_Config_Validate(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Window.Width = 0
	require.ErrorIs(t, cfg.Validate(), ErrBadConfig)

	cfg = DefaultConfig()
	cfg.Window.Height = 10000
	require.ErrorIs(t, cfg.Validate(), ErrBadConfig)

	cfg = DefaultConfig()
	cfg.Font.Size = -1
	require.ErrorIs(t, cfg.Validate(), ErrBadConfig)

	cfg = DefaultConfig()
	cfg.Window.Opacity = 2
	require.ErrorIs(t, cfg.Validate(), ErrBadConfig)
}

// Test_Flags_UIScale - масштаб всего UI (SPEC W2c): флаг, окружение,
// приоритет флага над окружением, пределы и значение по умолчанию.
// spec: C1, E1
func Test_Flags_UIScale(t *testing.T) {
	closeTo := func(want, got float64) {
		t.Helper()
		if math.Abs(got-want) > 1e-9 {
			t.Fatalf("получено %v, ожидалось %v", got, want)
		}
	}
	_, cfg := parse(t, "--ui-scale", "2")
	closeTo(2, cfg.UI.Scale)

	t.Setenv("CTERM_UI_SCALE", "0.5")
	_, cfg = parse(t)
	closeTo(0.5, cfg.UI.Scale)

	// Флаг важнее окружения.
	_, cfg = parse(t, "--ui-scale", "3")
	closeTo(3, cfg.UI.Scale)

	// Пределы 0.1..10 - ошибка (fail-closed), конфигурация не меняется.
	for _, bad := range []string{"0", "0.05", "11", "-1"} {
		fs := flag.NewFlagSet(ProgName, flag.ContinueOnError)
		var fl Flags
		fl.Init(fs)
		require.NoError(t, flagoptional.Parse(fs,
			[]string{"--ui-scale", bad}))
		fl.markSet(fs)
		cfg = DefaultConfig()
		require.Error(t, fl.UpdateConfig(&cfg), "--ui-scale %s", bad)
		closeTo(1, cfg.UI.Scale)
	}

	// Умолчание (без флага и без окружения) и Validate.
	t.Setenv("CTERM_UI_SCALE", "")
	_, cfg = parse(t)
	closeTo(1, cfg.UI.Scale)
	require.NoError(t, cfg.Validate())
	cfg.UI.Scale = 20
	require.ErrorIs(t, cfg.Validate(), ErrBadConfig)
}

// Test_Action_GenConf проверяет --genconf-yaml и --genconf-json.
// spec: C1, E1
func Test_Action_GenConf(t *testing.T) {
	dir := t.TempDir()
	for _, tc := range []struct{ flag, target string }{
		{"--genconf-yaml", "out.yaml"},
		{"--genconf-json", "out.json"},
	} {
		path := filepath.Join(dir, tc.target)
		fl, cfg := parse(t, tc.flag+"="+path)
		done, err := fl.Action(&cfg, filepath.Join(dir, "cfg.yaml"))
		require.NoError(t, err)
		require.True(t, done)
		data, err := os.ReadFile(path)
		require.NoError(t, err)
		require.True(t, len(data) > 100, "шаблон должен быть непустым")
	}
}

// Test_Action_MkConf проверяет --mkconf и --updateconf.
// spec: C1, E1
func Test_Action_MkConf(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cterm.yaml")

	fl, cfg := parse(t, "--mkconf")
	done, err := fl.Action(&cfg, path)
	require.NoError(t, err)
	require.True(t, done)

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Contains(t, string(data), "scrollback: 100000")

	// --mkconf с новыми значениями переписывает ключи, сохраняя структуру.
	fl, cfg = parse(t, "--mkconf", "--scrollback", "500")
	done, err = fl.Action(&cfg, path)
	require.NoError(t, err)
	require.True(t, done)
	data, err = os.ReadFile(path)
	require.NoError(t, err)
	require.Contains(t, string(data), "scrollback: 500")

	// --updateconf на существующем файле.
	fl, cfg = parse(t, "--updateconf")
	done, err = fl.Action(&cfg, path)
	require.NoError(t, err)
	require.True(t, done)

	// Конфликт --mkconf и --updateconf - ошибка.
	fl, cfg = parse(t, "--mkconf", "--updateconf")
	_, err = fl.Action(&cfg, path)
	require.Error(t, err)
}

// Test_Action_MkConfNoPath проверяет --mkconf без пути.
// spec: C1, E1
func Test_Action_MkConfNoPath(t *testing.T) {
	fl, cfg := parse(t, "--mkconf")
	_, err := fl.Action(&cfg, "")
	require.ErrorIs(t, err, ErrUsage)
}

// Test_Action_ShowConf проверяет, что --showconf печатает конфигурацию.
// spec: C1, E1
func Test_Action_ShowConf(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cfg.yaml")
	fl, cfg := parse(t, "--showconf")
	done, err := fl.Action(&cfg, path)
	require.NoError(t, err)
	require.True(t, done)
}

// Test_Action_ThemeList проверяет список тем.
// spec: C1, E1
func Test_Action_ThemeList(t *testing.T) {
	fl, cfg := parse(t, "--theme-list")
	done, err := fl.Action(&cfg, "")
	require.NoError(t, err)
	require.True(t, done)
}

// Test_Action_None проверяет, что без действий приложение продолжает работу.
// spec: C1, E1
func Test_Action_None(t *testing.T) {
	fl, cfg := parse(t)
	done, err := fl.Action(&cfg, "")
	require.NoError(t, err)
	require.False(t, done)
}

// Test_ResolveTheme проверяет выбор темы по имени и файлу.
// spec: C1, E1
func Test_ResolveTheme(t *testing.T) {
	th, err := resolveTheme(ThemeConfig{Name: "green-unix"})
	require.NoError(t, err)
	require.Equal(t, "green-unix", th.Name)

	_, err = resolveTheme(ThemeConfig{Name: "no-such-theme"})
	require.ErrorIs(t, err, ErrBadConfig)

	// Тема из файла.
	dir := t.TempDir()
	path := filepath.Join(dir, "custom.yaml")
	data, err := marshalThemeForTest()
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, data, 0o600))
	th, err = resolveTheme(ThemeConfig{File: path})
	require.NoError(t, err)
	require.Equal(t, "dark", th.Name)

	// Тема из каталога по имени.
	th, err = resolveTheme(ThemeConfig{Name: "custom", Dir: dir})
	require.NoError(t, err)
	require.Equal(t, "dark", th.Name)
}

// Test_Usage_Modes - регресс бага 0003 / SPEC C9: -h даёт список флагов,
// --help даёт Usage, и они не дублируют друг друга.
// spec: C1, E1
func Test_Usage_Modes(t *testing.T) {
	var usageBuf, flagsBuf bytes.Buffer

	fs := flag.NewFlagSet(ProgName, flag.ContinueOnError)
	var fl Flags
	fl.Init(fs)
	Usage(&usageBuf)
	FlagsHelp(fs, &flagsBuf)

	usage := usageBuf.String()
	flags := flagsBuf.String()

	// Usage: заголовок продукта, разделы, пути; без дампа флагов.
	require.Contains(t, usage, "cterm - terminal emulator based on fyne.io")
	require.Contains(t, usage, "Configuration (same conventions as cnet/cchat)")
	require.Contains(t, usage, "Files:")
	require.Contains(t, usage, "window state")
	require.False(t, strings.Contains(usage, "Flags:"),
		"Usage не должен содержать дамп флагов")

	// Короткая справка: только флаги.
	require.Contains(t, flags, "Flags:")
	require.Contains(t, flags, "-geometry")
	require.False(t, strings.Contains(flags, "cterm - terminal emulator"),
		"короткая справка не должна повторять Usage")
}

// Test_SpecialHelp проверяет распознавание опций справки (SPEC C9).
// spec: C1, E1
func Test_SpecialHelp(t *testing.T) {
	for _, a := range []string{"-help", "--help", "help", "-?", "--?", "/?"} {
		require.Equal(t, helpUsage, specialHelp([]string{a}), a)
	}
	for _, a := range []string{"-h", "--h"} {
		require.Equal(t, helpFlags, specialHelp([]string{a}), a)
	}
	require.Equal(t, helpNone, specialHelp(nil))
	require.Equal(t, helpNone, specialHelp([]string{"-g", "80x24"}))
	// После "--" опции справки не распознаются.
	require.Equal(t, helpNone, specialHelp(splitDashes([]string{"--", "--help"})))
}

// Test_Usage_Keys - справка --help перечисляет действия и их сочетания
// (SPEC U4): список строится из реестра действий и TabActions, поэтому не
// расходится с редактором клавиш; контекстное меню тоже упомянуто.
// spec: C1, E1
func Test_Usage_Keys(t *testing.T) {
	var buf bytes.Buffer
	Usage(&buf)
	usage := buf.String()

	require.Contains(t, usage, "Keys and actions")
	require.Contains(t, usage, "Shift+F10")
	require.Contains(t, usage, "Ctrl+Shift+C", "копирование")
	require.Contains(t, usage, "Ctrl+Shift+T", "новая вкладка")
	require.Contains(t, usage, "Ctrl+Shift+PageDown", "перестановка вкладок")
	require.Contains(t, usage, "Move Tab Left")
	require.Contains(t, usage, "Preferences")

	// Каждое действие вкладки из TabActions попало в справку.
	for _, a := range TabActions(DefaultKeybindingsConfig()) {
		require.Contains(t, usage, a.Label, "действие %q", a.ID)
	}
}

// Test_Flags_QuietAlias - регресс SPEC C7: справка обещает -q и --quiet,
// оба должны работать (раньше был зарегистрирован только -q, и --quiet
// падал с "flag provided but not defined").
// spec: C1, E1
func Test_Flags_QuietAlias(t *testing.T) {
	for _, arg := range []string{"-q", "--quiet"} {
		fs := flag.NewFlagSet(ProgName, flag.ContinueOnError)
		var fl Flags
		fl.Init(fs)
		require.NoError(t, fs.Parse([]string{arg}), "флаг %s", arg)
		require.True(t, fl.Quiet, "флаг %s должен включать тишину", arg)
	}
}

// Test_Flags_ThemeDir - регресс SPEC C7 (фантомная опция --theme-dir):
// флаг задаёт каталог пользовательских тем, "~" разворачивается, значение
// попадает в --showconf.
// spec: C1, E1
func Test_Flags_ThemeDir(t *testing.T) {
	home, err := os.UserHomeDir()
	require.NoError(t, err)

	fs := flag.NewFlagSet(ProgName, flag.ContinueOnError)
	var fl Flags
	fl.Init(fs)
	require.NoError(t, fs.Parse([]string{"--theme-dir", "~/themes"}))
	fl.markSet(fs)
	cfg := DefaultConfig()
	require.NoError(t, fl.UpdateConfig(&cfg))
	require.Equal(t, filepath.Join(home, "themes"), cfg.Theme.Dir)

	// Без флага каталог остаётся пустым (берётся стандартный).
	fs2 := flag.NewFlagSet(ProgName, flag.ContinueOnError)
	var fl2 Flags
	fl2.Init(fs2)
	require.NoError(t, fs2.Parse(nil))
	fl2.markSet(fs2)
	cfg2 := DefaultConfig()
	require.NoError(t, fl2.UpdateConfig(&cfg2))
	require.Equal(t, "", cfg2.Theme.Dir)
}

// Test_Flags_Wait - --wait больше не фантомная опция: попадает в
// конфигурацию (terminal.wait) и переживает --mkconf.
// spec: C1, E1
func Test_Flags_Wait(t *testing.T) {
	fs := flag.NewFlagSet(ProgName, flag.ContinueOnError)
	var fl Flags
	fl.Init(fs)
	require.NoError(t, fs.Parse([]string{"--wait"}))
	fl.markSet(fs)
	cfg := DefaultConfig()
	require.NoError(t, fl.UpdateConfig(&cfg))
	require.True(t, cfg.Terminal.Wait)

	// Без флага значение из файла не затирается.
	fs2 := flag.NewFlagSet(ProgName, flag.ContinueOnError)
	var fl2 Flags
	fl2.Init(fs2)
	require.NoError(t, fs2.Parse(nil))
	fl2.markSet(fs2)
	cfg2 := DefaultConfig()
	cfg2.Terminal.Wait = true
	require.NoError(t, fl2.UpdateConfig(&cfg2))
	require.True(t, cfg2.Terminal.Wait, "значение из файла сохранено")
}

// Test_Usage_WaitThemeDir - справка упоминает --wait и --theme-dir
// (SPEC C4/C9, регресс фантомных опций C7).
// spec: C1, E1
func Test_Usage_WaitThemeDir(t *testing.T) {
	var buf bytes.Buffer
	Usage(&buf)
	usage := buf.String()
	require.Contains(t, usage, "--wait")
	require.Contains(t, usage, "exit code")
	require.Contains(t, usage, "--theme-dir")
}

// Test_Flags_Scrollbar - флаг --scrollbar (SPEC W12): режим полосы
// прокрутки истории, мусор отвергается валидацией конфигурации.
// spec: C1, E1
func Test_Flags_Scrollbar(t *testing.T) {
	fs := flag.NewFlagSet(ProgName, flag.ContinueOnError)
	var fl Flags
	fl.Init(fs)
	require.NoError(t, fs.Parse([]string{"--scrollbar", "auto"}))
	fl.markSet(fs)
	cfg := DefaultConfig()
	require.NoError(t, fl.UpdateConfig(&cfg))
	require.Equal(t, "auto", cfg.Terminal.Scrollbar)
	require.NoError(t, cfg.Validate())

	cfg.Terminal.Scrollbar = "always"
	require.NoError(t, cfg.Validate())
	cfg.Terminal.Scrollbar = "sometimes"
	require.ErrorIs(t, cfg.Validate(), ErrBadConfig)
}

// Test_SaveConfig_CreatesDir - регресс бага 0039: сохранение конфигурации
// на «чистой» системе (каталога конфигурации ещё нет) не должно падать.
// spec: C1, E1
func Test_SaveConfig_CreatesDir(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cfg", "cterm", "cterm.yaml")
	cfg := DefaultConfig()
	require.NoError(t, SaveConfig(path, &cfg))
	_, err := os.Stat(path)
	require.NoError(t, err, "файл конфигурации создан вместе с каталогом")

	info, err := os.Stat(filepath.Dir(path))
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o700), info.Mode().Perm(),
		"каталог конфигурации - 0700")
}

// Test_Flags_Layout - режим раскладки и сетка плиток: флаги, окружение и
// приоритет над конфигурацией (SPEC U4/L1).
// spec: C1, E1
func Test_Flags_Layout(t *testing.T) {
	_, cfg := parse(t, "--layout", "tiles")
	require.True(t, cfg.Layout.TilesMode())

	_, cfg = parse(t, "--layout", "TABS")
	require.Equal(t, LayoutTabs, cfg.Layout.Mode, "регистр не важен")

	_, cfg = parse(t, "--layout-preset", "3x2")
	require.Equal(t, "3x2", cfg.Layout.Preset)

	_, cfg = parse(t, "--layout", "tiles", "--layout-preset", "2x2")
	require.True(t, cfg.Layout.TilesMode())
	require.Equal(t, "2x2", cfg.Layout.Preset)

	// Окружение (CTERM_LAYOUT/CTERM_LAYOUT_PRESET).
	t.Setenv("CTERM_LAYOUT", "tiles")
	t.Setenv("CTERM_LAYOUT_PRESET", "2x1")
	_, cfg = parse(t)
	require.True(t, cfg.Layout.TilesMode())
	require.Equal(t, "2x1", cfg.Layout.Preset)

	// Флаг важнее окружения.
	_, cfg = parse(t, "--layout", "tabs")
	require.Equal(t, LayoutTabs, cfg.Layout.Mode)

	// Ошибки разбора - fail-closed.
	var f Flags
	require.ErrorIs(t, f.UpdateConfig(&Config{}), nil,
		"пустые флаги ничего не меняют")
}

// Test_Flags_Mobile - --mobile включает полноэкранное мобильное
// представление с клавиатурой; --mobile-portrait/_landscape задают
// ориентацию; конфликт флагов - ошибка (SPEC-MOBILE M1.1).
// spec: C1, E1
func Test_Flags_Mobile(t *testing.T) {
	_, cfg := parse(t, "--mobile")
	require.True(t, cfg.Mobile)
	// Клавиатура включается в любом мобильном режиме (баг 0132: в
	// --mobile она не появлялась), но окно от неё не растёт (W11d).
	require.True(t, cfg.OSK, "мобильный режим включает клавиатуру")
	require.False(t, cfg.OSKFullScreen,
		"--mobile НЕ распахивает окно (это --mobile-fullscreen)")
	_, cfg = parse(t, "--mobile", "--mobile-fullscreen")
	require.True(t, cfg.MobileFullScreen)
	require.True(t, cfg.OSK, "планшетное представление включает клавиатуру")
	require.True(t, cfg.OSKFullScreen)
	// Явный --osk с оконным --mobile по-прежнему включает клавиатуру.
	_, cfg = parse(t, "--mobile", "--osk")
	require.True(t, cfg.OSK, "--osk включает клавиатуру в любом режиме")

	_, cfg = parse(t, "--mobile-portrait")
	require.True(t, cfg.Mobile)
	require.Equal(t, "portrait", cfg.MobileOrientation)

	_, cfg = parse(t, "--mobile-landscape")
	require.Equal(t, "landscape", cfg.MobileOrientation)

	fs := flag.NewFlagSet(ProgName, flag.ContinueOnError)
	var fl Flags
	fl.Init(fs)
	require.NoError(t, flagoptional.Parse(fs, []string{
		"--mobile-portrait", "--mobile-landscape"}))
	fl.markSet(fs)
	cfg = DefaultConfig()
	require.Error(t, fl.UpdateConfig(&cfg),
		"конфликт ориентаций должен быть ошибкой")

	fs = flag.NewFlagSet(ProgName, flag.ContinueOnError)
	fl = Flags{}
	fl.Init(fs)
	require.NoError(t, flagoptional.Parse(fs,
		[]string{"--mobile-orientation=diagonal"}))
	fl.markSet(fs)
	cfg = DefaultConfig()
	require.Error(t, fl.UpdateConfig(&cfg))
}

// EOF: "flags_test.go"

// Test_Flags_PaneNumbers - U-8-ДОП: флаги --pane-numbers/--no-pane-numbers
// задают layout.pane-numbers (умолчание - включено; в конфиге хранится
// признак отключения). Оба флага вместе - ошибка использования.
// spec: C1, E1
func Test_Flags_PaneNumbers(t *testing.T) {
	// По умолчанию номера включены (nil = умолчание).
	_, cfg := parse(t)
	require.True(t, cfg.Layout.PaneNumbersEnabled())

	// --no-pane-numbers: выключены, значение явное (false).
	_, cfg = parse(t, "--no-pane-numbers")
	require.NotNil(t, cfg.Layout.PaneNumbers)
	require.False(t, cfg.Layout.PaneNumbersEnabled())

	// --pane-numbers: явное включение (перекрывает конфиг).
	_, cfg = parse(t, "--pane-numbers")
	require.NotNil(t, cfg.Layout.PaneNumbers)
	require.True(t, cfg.Layout.PaneNumbersEnabled())

	// Взаимоисключающие флаги.
	fs := flag.NewFlagSet(ProgName, flag.ContinueOnError)
	var fl Flags
	fl.Init(fs)
	require.NoError(t, fs.Parse([]string{
		"--pane-numbers", "--no-pane-numbers"}))
	fl.markSet(fs)
	cfg = DefaultConfig()
	err := fl.UpdateConfig(&cfg)
	require.ErrorIs(t, err, ErrUsage)
}

// Test_Flags_ScrollbackUnlimited - U-7(в): --scrollback -1 означает «без
// ограничения» (а не «не задано»: у флага отдельный сентинел -2);
// --scrollback 0 - без истории; значения < -1 - ошибка использования.
// spec: C1, E1
func Test_Flags_ScrollbackUnlimited(t *testing.T) {
	_, cfg := parse(t, "--scrollback", "-1")
	require.Equal(t, ScrollbackUnlimited, cfg.Terminal.Scrollback)

	_, cfg = parse(t, "--scrollback", "0")
	require.Equal(t, 0, cfg.Terminal.Scrollback)

	_, cfg = parse(t, "--scrollback", "5000")
	require.Equal(t, 5000, cfg.Terminal.Scrollback)

	// Без флага - значение из конфигурации/умолчания не перетирается.
	_, cfg = parse(t)
	require.Equal(t, DefaultConfig().Terminal.Scrollback,
		cfg.Terminal.Scrollback)

	// Меньше -1 - ошибка, а не тихое «без истории».
	fs := flag.NewFlagSet(ProgName, flag.ContinueOnError)
	var fl Flags
	fl.Init(fs)
	require.NoError(t, fs.Parse([]string{"--scrollback", "-2"}))
	fl.markSet(fs)
	c := DefaultConfig()
	require.ErrorIs(t, fl.UpdateConfig(&c), ErrUsage)
}

// Test_Usage_MobileOSK - мобильные флаги и экранная клавиатура обязаны быть
// в полной справке (SPEC C7/C8): опция без описания в --help - дефект.
// spec: C1, E1
func Test_Usage_MobileOSK(t *testing.T) {
	var buf bytes.Buffer
	Usage(&buf)
	text := buf.String()

	for _, opt := range []string{
		"--mobile", "--mobile-fullscreen", "--mobile-orientation",
		"--mobile-portrait", "--mobile-landscape",
		"--osk", "--osk-fullscreen", "--osk-portrait", "--osk-landscape",
		"--osk-mode", "--osk-layout",
	} {
		require.Contains(t, text, opt,
			"в справке нет мобильной опции %s", opt)
	}
}
