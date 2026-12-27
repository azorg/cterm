// File: "flags.go"

package cterm

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/azorg/cterm/pkg/flagoptional"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/genconf"
	"github.com/azorg/xlog"
)

// Flags - опции командной строки cterm.
//
// Имена и буквенные сокращения выбраны так же, как у традиционных
// терминалов (gnome-terminal, xfce4-terminal, konsole, lxterminal,
// qterminal), а группа управления конфигурацией - как в cnet/cchat
// (--genconf-*, --mkconf, --updateconf, --backup).
type Flags struct {
	// Конфигурация.
	Config     string             // -c, --config <path>
	ConfigFile string             // --config-file <name>
	ConfigDirs string             // --config-dir <dirs>
	GenConf    bool               // --genconf
	GenConfYML flagoptional.Flag  // --genconf-yaml[=FILE]
	GenConfJSN flagoptional.Flag  // --genconf-json[=FILE]
	ShowConf   bool               // --showconf
	ConfAction genconf.FileAction // --mkconf/--updateconf/--backup/--no-comments
	ThemeList  bool               // --theme-list
	Reset      bool               // --reset (сброс настроек к умолчаниям)

	// Окно.
	Geometry   string // -g, --geometry КОЛxСТРОК[+X+Y]
	Position   string // --position X,Y
	Maximize   bool   // --maximize
	FullScreen bool   // -F, --full-screen, --fullscreen

	// Layout/LayoutPreset - режим раскладки окон и сетка плиток
	// (SPEC U4/L1); дублируют секцию layout конфигурации.
	Layout        string  // --layout tabs|tiles
	LayoutPreset  string  // --layout-preset КолxСтр
	PaneNumbers   bool    // --pane-numbers: показывать номера плиток
	NoPaneNumbers bool    // --no-pane-numbers: скрыть номера плиток
	Role          string  // --role
	Name          string  // --name, --class
	Icon          string  // -I, --icon
	Opacity       float64 // --opacity
	Wallpaper     string  // --wallpaper desktop|screen|FILE
	WBlur         int     // --wallpaper-blur
	WDarken       float64 // --wallpaper-darken

	// Терминал.
	Title             string  // -T, -t, --title
	FontFamily        string  // --font
	FontSize          float64 // --font-size
	FontStyle         string  // --font-style regular|bold|italic|bold-italic
	FontFile          string  // --font-file
	Zoom              float64 // --zoom
	UIScale           float64 // --ui-scale: масштаб всего интерфейса (0.1..10)
	Mobile            bool    // --mobile: мобильное (планшетное) представление
	MobileFullScreen  bool    // --mobile-fullscreen: вместе с --mobile на весь экран
	MobilePortrait    bool    // --mobile-portrait: старт в портретной ориентации
	MobileLandscape   bool    // --mobile-landscape: старт в альбомной ориентации
	MobileOrientation string  // --mobile-orientation=auto|portrait|landscape
	OSK               bool    // --osk: экранная клавиатура (Aurora/киоск)
	OSKFullScreen     bool    // --osk-fullscreen: окно на весь экран (клавиатура у нижнего края)
	OSKLandscape      bool    // --osk-landscape: всегда альбомная раскладка (R30)
	OSKPortrait       bool    // --osk-portrait: всегда портретная раскладка (R30)
	OSKLayout         string  // --osk-layout=ru,en: раскладки вручную (R27/R25)
	OSKMode           string  // --osk-mode=portrait-full|portrait-compact|landscape-full|landscape-compact (R34)
	Theme             string  // --theme
	ThemeDir          string  // --theme-dir
	Scrollback        int     // --scrollback (0 - none, -1 - unlimited)
	scrollbackSet     bool    // --scrollback задан в env SCROLLBACK
	Mouse             string  // --mouse auto|on|off
	CopyOnSel         string  // --copy-on-select [on|off]
	CursorBlink       string  // --cursor-blink [on|off]
	Bell              string  // --bell off|visual|audible|both
	Scrollbar         string  // --scrollbar
	SnapCells         string  // --snap-to-cells on|off

	// Запуск.
	Commands listFlag // -e/--command/--execute, -x, -- <cmd>
	WorkDir  string   // --working-directory, --workdir
	Login    bool     // -l, --login
	Hold     bool     // -H, --hold, --noclose
	Wait     bool     // --wait

	// Служебное.
	Version bool // -v, -V, --version
	Verbose bool // --verbose (включает уровень debug)
	Quiet   bool // -q, --quiet

	// LogFlags - штатные опции логгера проекта (xlog.FlagSet):
	// -log-level, -log-file, -log-pipe, -log-format, -log-rotate* ...
	LogFlags *xlog.Flags

	// set - какие опции были заданы в командной строке (для приоритета).
	set map[string]bool
}

// listFlag - флаг, который накапливает значения (для -e и «-- cmd»).
type listFlag struct {
	values []string
	set    bool
}

// String реализует flag.Value.
func (l *listFlag) String() string { return strings.Join(l.values, " ") }

// Set реализует flag.Value: каждое значение заменяет предыдущие
// (как у терминалов: -e задаёт одну команду).
func (l *listFlag) Set(v string) error {
	l.values = splitCommand(v)
	l.set = true
	return nil
}

// splitCommand разбивает строку команды на аргументы по пробелам
// (кавычки не поддерживаются - для сложных случаев используйте
// несколько аргументов после "--").
func splitCommand(s string) []string {
	var out []string
	for _, f := range strings.Fields(s) {
		out = append(out, f)
	}
	return out
}

// Init регистрирует флаги в наборе.
func (f *Flags) Init(fs *flag.FlagSet) {
	f.set = make(map[string]bool)

	// Конфигурация.
	fs.StringVar(&f.Config, "c", "", "config file path")
	fs.StringVar(&f.Config, "config", "", "config file path")
	fs.StringVar(&f.ConfigFile, "config-file", "", "config file name")
	fs.StringVar(&f.ConfigDirs, "config-dir", "", "config directories (CSV)")
	fs.BoolVar(&f.GenConf, "genconf", false,
		"print the default config (YAML/JSON by -c extension) and exit")
	fs.Var(&f.GenConfYML, "genconf-yaml",
		"print the default YAML config to stdout or FILE")
	fs.Var(&f.GenConfJSN, "genconf-json",
		"print the default JSON config to stdout or FILE")
	fs.BoolVar(&f.ShowConf, "showconf", false,
		"print the effective configuration and exit")
	fs.BoolVar(&f.ConfAction.Make, "mkconf", false,
		"write the configuration to the config file, keeping comments")
	fs.BoolVar(&f.ConfAction.Update, "updateconf", false,
		"add keys new in this version to the config file, keeping values")
	fs.BoolVar(&f.ConfAction.Backup, "backup", false,
		"with --mkconf/--updateconf: keep the previous file as <file>.bak")
	fs.BoolVar(&f.ConfAction.NoComments, "no-comments", false,
		"do not add YAML key comments (--genconf*, --showconf, "+
			"--mkconf, --updateconf)")
	fs.BoolVar(&f.ThemeList, "theme-list", false,
		"list available color themes and exit")
	fs.BoolVar(&f.Reset, "reset", false,
		"remove config and window state files (settings back to defaults; "+
			"themes are kept) and exit")

	// Окно.
	fs.StringVar(&f.Geometry, "g", "", "window geometry COLSxROWS[+X+Y]")
	fs.StringVar(&f.Geometry, "geometry", "", "window geometry COLSxROWS[+X+Y]")
	fs.StringVar(&f.Position, "position", "", "window position X,Y")
	fs.BoolVar(&f.Maximize, "maximize", false, "maximize the window")
	fs.BoolVar(&f.FullScreen, "F", false, "full screen window")
	fs.BoolVar(&f.FullScreen, "full-screen", false, "full screen window")
	fs.BoolVar(&f.FullScreen, "fullscreen", false, "full screen window")
	fs.StringVar(&f.Layout, "layout", "",
		"layout mode: tabs (default) or tiles")
	fs.StringVar(&f.LayoutPreset, "layout-preset", "",
		"tiles grid preset (1x1, 2x1, 2x2, 3x2, ...)")
	fs.BoolVar(&f.PaneNumbers, "pane-numbers", false,
		"show pane numbers (layout.pane-numbers)")
	fs.BoolVar(&f.NoPaneNumbers, "no-pane-numbers", false,
		"hide pane numbers (layout.pane-numbers=false)")
	fs.StringVar(&f.Role, "role", "", "window role (X11)")
	fs.StringVar(&f.Name, "name", "", "window name/class")
	fs.StringVar(&f.Name, "class", "", "window name/class")
	fs.StringVar(&f.Icon, "I", "", "window icon file (png/svg)")
	fs.StringVar(&f.Icon, "icon", "", "window icon file (png/svg)")
	fs.Float64Var(&f.Opacity, "opacity", 0,
		"pseudo-transparency of the background (0.0..1.0)")
	fs.StringVar(&f.Wallpaper, "wallpaper", "",
		"background source: desktop (default), screen (snapshot), or a file")
	fs.IntVar(&f.WBlur, "wallpaper-blur", 0, "background blur radius (px)")
	fs.Float64Var(&f.WDarken, "wallpaper-darken", 0,
		"background darkening (0.0..1.0)")

	// Терминал.
	fs.StringVar(&f.Title, "T", "", "window title")
	fs.StringVar(&f.Title, "t", "", "window title")
	fs.StringVar(&f.Title, "title", "", "window title")
	fs.StringVar(&f.FontFamily, "font", "", "monospace font family")
	fs.Float64Var(&f.FontSize, "font-size", 0, "font size in points")
	fs.StringVar(&f.FontStyle, "font-style", "",
		"base font style: regular|bold|italic|bold-italic")
	fs.StringVar(&f.FontFile, "font-file", "", "font file (ttf/otf)")
	fs.Float64Var(&f.Zoom, "zoom", 0, "font zoom factor (1.0 = as is)")
	fs.BoolVar(&f.OSK, "osk", false, "on-screen keyboard (Aurora/kiosk; off by default)")
	fs.BoolVar(&f.OSKFullScreen, "osk-fullscreen", false,
		"on-screen keyboard: open the window full screen (keyboard at the screen bottom)")
	fs.Float64Var(&f.UIScale, "ui-scale", 0,
		"UI scale (0.1..10): buttons, menus, labels and terminal font; 1 = as is")
	fs.BoolVar(&f.Mobile, "mobile", false,
		"mobile (tablet) presentation: full screen, orientation, on-screen keyboard")
	fs.BoolVar(&f.MobileFullScreen, "mobile-fullscreen", false,
		"mobile: open the window full screen without decorations (tablet/kiosk)")
	fs.BoolVar(&f.MobilePortrait, "mobile-portrait", false,
		"mobile: start in portrait orientation (implies --mobile)")
	fs.BoolVar(&f.MobileLandscape, "mobile-landscape", false,
		"mobile: start in landscape orientation (implies --mobile)")
	fs.StringVar(&f.MobileOrientation, "mobile-orientation", "",
		"mobile orientation: auto|portrait|landscape (implies --mobile)")
	fs.BoolVar(&f.OSKLandscape, "osk-landscape", false,
		"force landscape OSK layout (11 columns) regardless of window shape")
	fs.BoolVar(&f.OSKPortrait, "osk-portrait", false,
		"force portrait OSK layout (10/11 columns) regardless of window shape")
	fs.StringVar(&f.OSKMode, "osk-mode", "",
		"OSK geometry: portrait-full|portrait-compact|landscape-full|landscape-compact")
	fs.StringVar(&f.OSKLayout, "osk-layout", "",
		"OSK layouts by id, comma-separated (default: from locale, English always)")
	fs.StringVar(&f.Theme, "theme", "", "color theme name or YAML file")
	fs.StringVar(&f.ThemeDir, "theme-dir", "",
		"theme directory for --theme <name> (default ~/.config/cterm/themes)")
	fs.IntVar(&f.Scrollback, "scrollback", -1,
		"scrollback lines (0 - none, -1 - unlimited)")
	fs.StringVar(&f.Mouse, "mouse", "", "mouse reporting: auto|on|off")
	fs.StringVar(&f.CursorBlink, "cursor-blink", "",
		"blink the cursor (on|off)")
	fs.StringVar(&f.CopyOnSel, "copy-on-select", "",
		"copy selection target: on|off|auto|primary|clipboard|both")
	fs.StringVar(&f.Bell, "bell", "",
		"bell on BEL: off|visual|audible|both")
	fs.StringVar(&f.Scrollbar, "scrollbar", "",
		"history scrollbar: off|auto|always")
	fs.StringVar(&f.SnapCells, "snap-to-cells", "",
		"snap window size to whole character cells: on|off")

	// Запуск.
	fs.Var(&f.Commands, "e", "command to run (instead of the shell)")
	fs.Var(&f.Commands, "command", "command to run (instead of the shell)")
	fs.Var(&f.Commands, "execute", "command to run (instead of the shell)")
	fs.Var(&f.Commands, "x", "command to run (instead of the shell)")
	fs.StringVar(&f.WorkDir, "working-directory", "", "working directory")
	fs.StringVar(&f.WorkDir, "workdir", "", "working directory")
	fs.BoolVar(&f.Login, "l", false, "run a login shell")
	fs.BoolVar(&f.Login, "login", false, "run a login shell")
	fs.BoolVar(&f.Hold, "H", false, "keep the window open after the command exits")
	fs.BoolVar(&f.Hold, "hold", false, "keep the window open after the command exits")
	fs.BoolVar(&f.Hold, "noclose", false, "keep the window open after the command exits")
	fs.BoolVar(&f.Wait, "wait", false, "wait for the child process to exit")

	// Служебное.
	fs.BoolVar(&f.Version, "v", false, "print version and exit")
	fs.BoolVar(&f.Version, "V", false, "print version and exit")
	fs.BoolVar(&f.Version, "version", false, "print version and exit")
	fs.BoolVar(&f.Verbose, "verbose", false, "verbose diagnostics")
	fs.BoolVar(&f.Quiet, "q", false, "quiet: no informational output")
	// --quiet - тот же флаг (так написано в справке и man): без этой
	// регистрации опция была фантомной (SPEC C7).
	fs.BoolVar(&f.Quiet, "quiet", false, "quiet: no informational output")

	// Штатные флаги логгера проекта (-log-level, -log-file, -log-pipe,
	// -log-format, -log-rotate*, ...). Свои дубликаты не вводим (SPEC Q8).
	f.LogFlags = xlog.FlagSet(fs)

	// Отметить заданные флаги после разбора.
	fs.Visit(func(fl *flag.Flag) { f.set[fl.Name] = true })
}

// markSet запоминает, что опция задана (вызывается после Parse).
func (f *Flags) markSet(fs *flag.FlagSet) {
	fs.Visit(func(fl *flag.Flag) { f.set[fl.Name] = true })
}

// given сообщает, задана ли опция в командной строке (любое из имён).
// Given сообщает, задан ли параметр (по имени) в командной строке или
// окружении. Нужен приложению для решений вида «пользователь выбрал
// масштаб явно - автоподбор не применяем» (U-57).
func (f *Flags) Given(names ...string) bool { return f.given(names...) }

func (f *Flags) given(names ...string) bool {
	for _, n := range names {
		if f.set[n] {
			return true
		}
	}
	return false
}

// Getenv дополняет флаги переменными окружения CTERM_*.
// Переменные применяются только к тем опциям, которые не заданы в
// командной строке (флаги приоритетнее окружения).
func (f *Flags) Getenv() {
	get := func(name string) (string, bool) {
		v, ok := os.LookupEnv("CTERM_" + name)
		return v, ok && v != ""
	}
	// --config-file тоже выбирает файл: CTERM_CONFIG не должен подменить
	// цель чтения, записи или сброса (0251).
	if v, ok := get("CONFIG"); ok && !f.given("c", "config", "config-file") {
		f.Config = v
	}
	if v, ok := get("CONFIG_FILE"); ok && !f.given("config-file") {
		f.ConfigFile = v
	}
	if v, ok := get("CONFIG_DIRS"); ok && !f.given("config-dir") {
		f.ConfigDirs = v
	}
	if v, ok := get("TITLE"); ok && !f.given("T", "t", "title") {
		f.Title = v
	}
	if v, ok := get("FONT"); ok && !f.given("font") {
		f.FontFamily = v
	}
	if v, ok := get("FONT_SIZE"); ok && !f.given("font-size") {
		if n, err := strconv.ParseFloat(v, 64); err == nil {
			f.FontSize = n
		}
	}
	if v, ok := get("FONT_FILE"); ok && !f.given("font-file") {
		f.FontFile = v
	}
	if v, ok := get("UI_SCALE"); ok && !f.given("ui-scale") {
		if n, err := strconv.ParseFloat(v, 64); err == nil {
			f.UIScale = n
		}
	}
	if v, ok := get("MOBILE"); ok && !f.given("mobile") {
		f.Mobile = v == "1" || v == "true" || v == "yes" || v == "on"
	}
	if v, ok := get("MOBILE_FULLSCREEN"); ok && !f.given("mobile-fullscreen") {
		f.MobileFullScreen = v == "1" || v == "true" || v == "yes" || v == "on"
	}
	if v, ok := get("MOBILE_ORIENTATION"); ok && !f.given("mobile-orientation") {
		f.MobileOrientation = v
	}
	if v, ok := get("OSK_FULLSCREEN"); ok && !f.given("osk-fullscreen") {
		f.OSKFullScreen = v == "1" || v == "true" || v == "yes" || v == "on"
	}
	if v, ok := get("OSK"); ok && !f.given("osk") {
		f.OSK = v == "1" || v == "true" || v == "yes" || v == "on"
	}
	if v, ok := get("OSK_MODE"); ok && !f.given("osk-mode") {
		f.OSKMode = v
	}
	if v, ok := get("OSK_LAYOUT"); ok && !f.given("osk-layout") {
		f.OSKLayout = v
	}
	if v, ok := get("OSK_LANDSCAPE"); ok && !f.given("osk-landscape") {
		f.OSKLandscape = v == "1" || v == "true" || v == "yes" || v == "on"
	}
	if v, ok := get("OSK_PORTRAIT"); ok && !f.given("osk-portrait") {
		f.OSKPortrait = v == "1" || v == "true" || v == "yes" || v == "on"
	}
	if v, ok := get("THEME"); ok && !f.given("theme") {
		f.Theme = v
	}
	if v, ok := get("SCROLLBACK"); ok && !f.given("scrollback") {
		if n, err := strconv.Atoi(v); err == nil {
			f.Scrollback = n
			f.scrollbackSet = true
		}
	}
	if v, ok := get("OPACITY"); ok && !f.given("opacity") {
		if n, err := strconv.ParseFloat(v, 64); err == nil {
			f.Opacity = n
			// Отмечаем как заданную: 0 - допустимое значение.
			f.set["opacity"] = true
		}
	}
	if v, ok := get("WALLPAPER"); ok && !f.given("wallpaper") {
		f.Wallpaper = v
	}
	if v, ok := get("MOUSE"); ok && !f.given("mouse") {
		f.Mouse = v
	}
	if v, ok := get("WORKDIR"); ok && !f.given("working-directory", "workdir") {
		f.WorkDir = v
	}
	if v, ok := get("HOLD"); ok && !f.given("H", "hold", "noclose") {
		f.Hold = v == "1" || strings.EqualFold(v, "on") || strings.EqualFold(v, "true")
	}
	if v, ok := get("POSITION"); ok && !f.given("position") {
		f.Position = v
	}
	if v, ok := get("GEOMETRY"); ok && !f.given("g", "geometry") {
		f.Geometry = v
	}
	if v, ok := get("LAYOUT"); ok && !f.given("layout") {
		f.Layout = v
	}
	if v, ok := get("LAYOUT_PRESET"); ok && !f.given("layout-preset") {
		f.LayoutPreset = v
	}
}

// UpdateConfig применяет заданные флаги поверх конфигурации.
// Вызывать ПОСЛЕ разбора флагов: флаги имеют высший приоритет.
func (f *Flags) UpdateConfig(cfg *Config) error {
	if f.Title != "" {
		cfg.Window.Title = f.Title
	}
	if f.Geometry != "" {
		w, h, _, err := parseGeometry(f.Geometry)
		if err != nil {
			return err
		}
		cfg.Window.Width, cfg.Window.Height = w, h
	}
	if f.given("maximize") {
		cfg.Window.Maximize = f.Maximize
	}
	if f.given("F", "full-screen", "fullscreen") {
		cfg.Window.FullScreen = f.FullScreen
	}
	if f.Layout != "" {
		mode := strings.ToLower(strings.TrimSpace(f.Layout))
		if mode != LayoutTabs && mode != LayoutTiles {
			return fmt.Errorf("%w: --layout %q: want %q or %q",
				ErrUsage, f.Layout, LayoutTabs, LayoutTiles)
		}
		cfg.Layout.Mode = mode
	}
	if f.LayoutPreset != "" {
		if _, _, err := fyneterm.ParsePreset(f.LayoutPreset); err != nil {
			return fmt.Errorf("%w: --layout-preset: %v", ErrUsage, err)
		}
		cfg.Layout.Preset = f.LayoutPreset
	}
	if f.given("pane-numbers") && f.given("no-pane-numbers") {
		return fmt.Errorf("%w: --pane-numbers and --no-pane-numbers "+
			"are mutually exclusive", ErrUsage)
	}
	if f.given("pane-numbers") {
		v := true
		cfg.Layout.PaneNumbers = &v
	}
	if f.given("no-pane-numbers") {
		v := false
		cfg.Layout.PaneNumbers = &v
	}
	if f.Role != "" {
		cfg.Window.Role = f.Role
	}
	if f.Name != "" {
		cfg.Window.Name = f.Name
	}
	if f.Icon != "" {
		cfg.Window.Icon = f.Icon
	}
	// given, а не «> 0»: 0 - допустимая прозрачность (фон полностью
	// прозрачный), см. шкалу 0..100% (баг 0027).
	if f.given("opacity") {
		cfg.Window.Opacity = f.Opacity
	}
	if f.Wallpaper != "" {
		cfg.Window.Wallpaper = f.Wallpaper
	}
	if f.WBlur > 0 {
		cfg.Window.WallpaperBlur = f.WBlur
	}
	if f.WDarken > 0 {
		cfg.Window.WallpaperDarken = f.WDarken
	}
	if f.FontFamily != "" {
		cfg.Font.Family = f.FontFamily
	}
	if f.FontFile != "" {
		cfg.Font.File = f.FontFile
	}
	if f.FontSize > 0 {
		cfg.Font.Size = f.FontSize
	}
	if f.FontStyle != "" {
		if _, err := fyneterm.ParseFontStyle(f.FontStyle); err != nil {
			return fmt.Errorf("--font-style: %w", err)
		}
		cfg.Font.Style = f.FontStyle
	}
	if f.Zoom > 0 {
		cfg.Font.Zoom = f.Zoom
	}
	if f.OSKLayout != "" {
		cfg.OSK = true
		cfg.OSKLayout = f.OSKLayout
	}
	if f.OSKMode != "" {
		cfg.OSK = true
		cfg.OSKMode = f.OSKMode
	}
	if f.OSKLandscape || f.OSKPortrait {
		cfg.OSK = true
		switch {
		case f.OSKLandscape:
			cfg.OSKOrientation = "landscape"
		case f.OSKPortrait:
			cfg.OSKOrientation = "portrait"
		}
	}
	if f.MobilePortrait && f.MobileLandscape {
		return fmt.Errorf("--mobile-portrait and --mobile-landscape " +
			"are mutually exclusive")
	}
	orient := strings.TrimSpace(f.MobileOrientation)
	switch orient {
	case "", "auto", "portrait", "landscape":
	default:
		return fmt.Errorf("--mobile-orientation: %q (use auto|portrait|landscape)",
			orient)
	}
	switch {
	case f.MobilePortrait:
		cfg.Mobile, cfg.MobileOrientation = true, "portrait"
	case f.MobileLandscape:
		cfg.Mobile, cfg.MobileOrientation = true, "landscape"
	case orient != "":
		cfg.Mobile, cfg.MobileOrientation = true, orient
	case f.Mobile:
		cfg.Mobile = true
	}
	// Явно заданный 0 - тоже ошибка (пределы 0.1..10), иначе
	// «--ui-scale 0» молча означал бы «не задан» (fail-closed).
	if f.UIScale != 0 || f.given("ui-scale") {
		if f.UIScale < 0.1 || f.UIScale > 10 {
			return fmt.Errorf("--ui-scale: %v out of range 0.1..10", f.UIScale)
		}
		cfg.UI.Scale = f.UIScale
	}
	if f.MobileFullScreen {
		cfg.Mobile = true
		cfg.MobileFullScreen = true
	}
	if cfg.Mobile {
		// Мобильное представление включает встроенную клавиатуру, но НЕ
		// распахивает окно: полноэкранность — отдельный
		// --mobile-fullscreen (на десктопе иначе остаётся рамка окна,
		// SPEC-MOBILE M2.1a).
		// Клавиатура включается в ЛЮБОМ мобильном режиме (баг 0132: в
		// --mobile она не появлялась). Размер окна от неё НЕ меняется:
		// окно 800x600 (W11d), сетка пересчитывается под оставшуюся
		// площадь (snap, SPEC W11b/M10).
		cfg.OSK = true
		cfg.OSKFullScreen = cfg.MobileFullScreen
		if cfg.MobileOrientation == "portrait" {
			cfg.OSKOrientation = "portrait"
		} else if cfg.MobileOrientation == "landscape" {
			cfg.OSKOrientation = "landscape"
		}
	}
	if f.OSKFullScreen {
		cfg.OSK = true // полноэкранный режим - только вместе с клавиатурой
		cfg.OSKFullScreen = true
	}
	if f.OSK {
		cfg.OSK = true
	}
	if f.Theme != "" {
		// Файл темы или имя - разберём при загрузке.
		if strings.HasSuffix(f.Theme, ".yaml") || strings.HasSuffix(f.Theme, ".yml") ||
			strings.ContainsRune(f.Theme, '/') {
			cfg.Theme.File = f.Theme
			cfg.Theme.Name = ""
		} else {
			cfg.Theme.Name = f.Theme
		}
	}
	if f.given("scrollback") || f.scrollbackSet {
		if f.Scrollback < ScrollbackUnlimited {
			return fmt.Errorf("%w: --scrollback %d: use >= %d "+
				"(%d - unlimited)", ErrUsage, f.Scrollback,
				ScrollbackUnlimited, ScrollbackUnlimited)
		}
		cfg.Terminal.Scrollback = f.Scrollback
	}
	if f.Mouse != "" {
		on, err := parseOnOff(f.Mouse, true)
		if err != nil {
			return fmt.Errorf("--mouse: %w", err)
		}
		cfg.Terminal.MouseReporting = on
	}
	if f.CursorBlink != "" {
		on, err := parseOnOff(f.CursorBlink, false)
		if err != nil {
			return fmt.Errorf("--cursor-blink: %w", err)
		}
		cfg.Terminal.CursorBlink = on
	}
	if f.CopyOnSel != "" {
		on, target, err := parseCopyOnSelect(f.CopyOnSel)
		if err != nil {
			return fmt.Errorf("--copy-on-select: %w", err)
		}
		cfg.Terminal.CopyOnSelect = on
		cfg.Terminal.CopyOnSelectTarget = target
	}
	if f.Bell != "" {
		if _, err := fyneterm.ParseBellMode(f.Bell); err != nil {
			return fmt.Errorf("--bell: %w", err)
		}
		cfg.Terminal.Bell = f.Bell
	}
	if f.given("scrollbar") {
		mode, err := fyneterm.ParseScrollbarMode(f.Scrollbar)
		if err != nil {
			return fmt.Errorf("--scrollbar: %w", err)
		}
		cfg.Terminal.Scrollbar = mode.String()
	}
	if f.SnapCells != "" {
		on, err := parseOnOff(f.SnapCells, true)
		if err != nil {
			return fmt.Errorf("--snap-to-cells: %w", err)
		}
		cfg.Window.SnapToCells = &on
	}
	if f.WorkDir != "" {
		cfg.Terminal.WorkDir = f.WorkDir
	}
	if len(f.Commands.values) > 0 {
		cfg.Terminal.Command = f.Commands.values
	}
	if f.given("l", "login") {
		cfg.Terminal.Login = f.Login
	}
	if f.given("H", "hold", "noclose") {
		cfg.Terminal.Hold = f.Hold
	}
	if f.given("wait") {
		cfg.Terminal.Wait = f.Wait
	}
	if f.ThemeDir != "" {
		cfg.Theme.Dir = expandHome(f.ThemeDir)
	}
	return nil
}

// parseOnOff разбирает значения on/off/auto/yes/no/true/false/1/0.
func parseOnOff(s string, autoDefault bool) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "on", "yes", "true", "1", "enable", "enabled":
		return true, nil
	case "off", "no", "false", "0", "disable", "disabled":
		return false, nil
	case "auto", "":
		return autoDefault, nil
	}
	return false, fmt.Errorf("%q: use on|off", s)
}

// parseCopyOnSelect разбирает --copy-on-select: on/off (legacy) и
// auto|primary|clipboard|both (план 0061 P2). Возвращает legacy bool и
// target; target auto означает «решает CopyOnSelect».
func parseCopyOnSelect(s string) (on bool, target string, err error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "on", "yes", "true", "1", "enable", "enabled":
		return true, "auto", nil
	case "off", "no", "false", "0", "disable", "disabled":
		return false, "auto", nil
	case "auto", "":
		return true, "auto", nil
	case "primary", "clipboard", "both":
		return true, strings.ToLower(strings.TrimSpace(s)), nil
	}
	return false, "", fmt.Errorf("%q: use on|off|auto|primary|clipboard|both", s)
}

// WindowPosition возвращает позицию окна, заданную флагами или
// окружением: --position X,Y или часть геометрии -g КОЛxСТРОК+X+Y.
// nil - позиция не задана (тогда действует файл состояния, SPEC C8).
func (f *Flags) WindowPosition() (*[2]int, error) {
	if f.Position != "" {
		x, y, ok := parsePosition(f.Position)
		if !ok {
			return nil, fmt.Errorf("%w: position %q: want X,Y",
				ErrBadConfig, f.Position)
		}
		return &[2]int{x, y}, nil
	}
	if f.Geometry != "" {
		_, _, pos, err := parseGeometry(f.Geometry)
		if err != nil {
			return nil, err
		}
		return pos, nil
	}
	return nil, nil
}

// parsePosition разбирает "X,Y" (допускаются пробелы).
func parsePosition(s string) (x, y int, ok bool) {
	parts := strings.Split(strings.TrimSpace(s), ",")
	if len(parts) != 2 {
		return 0, 0, false
	}
	xi, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return 0, 0, false
	}
	yi, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return 0, 0, false
	}
	return xi, yi, true
}

// parseGeometry разбирает геометрию в стиле X11: "80x24", "80x24+100+50",
// "80x24-10-10" (отрицательные координаты - от правого/нижнего края).
// Возвращает размер в знаках и позицию (если задана).
func parseGeometry(s string) (cols, rows int, pos *[2]int, err error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, 0, nil, fmt.Errorf("%w: empty geometry", ErrBadConfig)
	}
	// Отделяем размер от позиции.
	sizePart := s
	rest := ""
	for i, r := range s {
		if r == '+' || r == '-' {
			sizePart, rest = s[:i], s[i:]
			break
		}
	}
	var w, h int
	if n, scanErr := fmt.Sscanf(sizePart, "%dx%d", &w, &h); n != 2 || scanErr != nil {
		return 0, 0, nil, fmt.Errorf("%w: geometry %q: want COLSxROWS[+X+Y]",
			ErrBadConfig, s)
	}
	if w <= 0 || h <= 0 || w > 1000 || h > 500 {
		return 0, 0, nil, fmt.Errorf("%w: geometry %q: size out of range",
			ErrBadConfig, s)
	}
	if rest == "" {
		return w, h, nil, nil
	}
	if len(rest) < 2 {
		return 0, 0, nil, fmt.Errorf("%w: geometry %q: bad position",
			ErrBadConfig, s)
	}
	var x, y int
	// Поддерживаем формы +X+Y, -X-Y, +X-Y, -X+Y.
	negX := rest[0] == '-'
	negY := rest[strings.IndexAny(rest[1:], "+-")+1] == '-'
	n, scanErr := fmt.Sscanf(rest, "%c%d%c%d", new(byte), &x, new(byte), &y)
	if n != 4 || scanErr != nil {
		return 0, 0, nil, fmt.Errorf("%w: geometry %q: bad position",
			ErrBadConfig, s)
	}
	if negX {
		x = -x
	}
	if negY {
		y = -y
	}
	return w, h, &[2]int{x, y}, nil
}

// EOF: "flags.go"
