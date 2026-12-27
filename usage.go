// File: "usage.go"

package cterm

import (
	"fmt"
	"io"
	"strings"

	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/vt"
)

// Usage печатает справку по опциям cterm.
//
// Язык справки - английский (doc/CODING-STANDARD.md: тексты ошибок и
// справок CLI английские; man-страницы при этом русские - см.
// doc/man/cterm.1).
//
// В конце печатаются пути, которые использует приложение (SPEC C8):
// файл конфигурации, каталоги поиска, файл состояния окна и каталог тем -
// чтобы пользователь знал, где это хранится.
func Usage(w io.Writer) {
	var fl Flags
	fl.usage(w)
}

// usage показывает пути без чтения содержимого конфигурации.
func (fl *Flags) usage(w io.Writer) {
	fl.Getenv()
	themeDir := defaultThemeDir()
	fmt.Fprint(w, `cterm - terminal emulator based on fyne.io

Usage:
  cterm [options] [-- command args...]

Configuration (same conventions as cnet/cchat):
  -c, --config <path>      - config file path (YAML/JSON)
  --config-file <name>     - config file name, searched in --config-dir
  --config-dir <dirs>      - config search directories (CSV)
  --genconf                - print the default config (YAML/JSON by -c) and exit
  --genconf-yaml[=FILE]    - print the default YAML config to stdout or FILE
  --genconf-json[=FILE]    - print the default JSON config to stdout or FILE
  --showconf               - print the effective configuration and exit
  --mkconf                 - write the config to the file, keeping comments
  --updateconf             - add keys new in this version to the config file
  --backup                 - with --mkconf/--updateconf: keep <file>.bak
  --no-comments            - with --genconf*, --showconf, --mkconf,
                             --updateconf: do not add YAML key comments
                             (existing comments are kept)
  --theme-list             - list available color themes and exit
  --reset                  - remove config, window and OSK state files
                             (themes are kept) and exit: next start uses defaults

Window:
  -g, --geometry <WxH[+X+Y]> - size in characters and (optionally) position
  --position <X,Y>           - window position (flag only; not in config).
                               Fyne v2.8 cannot move windows: the value is
                               accepted with a warning on stderr
  --maximize                 - maximize the window
  -F, --full-screen          - full screen window (--fullscreen is an alias)

Layout (SPEC U4; also layout.* in the config):
  --layout <tabs|tiles>      - start in classic tabs (default) or tiled panes
  --layout-preset <CxR>      - grid for tiles: 1x1, 2x1, 1x2, 2x2, 3x2, ...
  --pane-numbers             - show pane numbers (layout.pane-numbers=true)
  --no-pane-numbers          - hide pane numbers (layout.pane-numbers=false)
                               (Ctrl+Shift+\\ toggles tabs/tiles at runtime)
  --role <role>              - window role for the window manager (X11)
  --name <name>              - window name/class (--class is an alias)
  -I, --icon <file>          - window icon file (png/svg)
  --opacity <0.0..1.0>       - pseudo-transparency of the background
  --wallpaper <mode>         - background source (opacity < 1):
                               desktop - desktop wallpaper under the
                                         window (default),
                               screen  - screen snapshot (includes
                                         other windows),
                               FILE    - picture file
                               (wallpaper is cropped 1:1, file is scaled)
  --wallpaper-blur <px>      - blur radius for the background
  --wallpaper-darken <0..1>  - darken the background

Terminal:
  -T, -t, --title <text>    - window title
  --font <family>           - monospace font family
  --font-size <pt>          - font size in points
  --font-style <style>      - base style: regular|bold|italic|bold-italic
  --font-file <path>        - font file (ttf/otf)
  --ui-scale <factor>       - scale of the WHOLE UI (0.1..10, default 1.0):
                              menus, tabs, dialogs, on-screen keyboard and
                              the terminal font grow together; Ctrl+plus/
                              minus/0 change it on the fly
  --zoom <factor>           - font zoom (1.0 = as configured)
  --theme <name|FILE>       - color theme (built-in name or YAML file)
  --theme-dir <dir>         - theme directory for --theme <name>
                              (default `, themeDir, `)
  --scrollback <N>          - scrollback lines (0 - no history)
  --mouse <auto|on|off>     - mouse reporting for programs
  --scrollbar <off|auto|always> - history scrollbar (auto hides itself)
  --copy-on-select <on|off|auto|primary|clipboard|both> - copy selection
  --cursor-blink <on|off>   - blink the cursor (default: off)

Startup:
  -e, --command <cmd...>    - command instead of the shell; everything after -e
                              is the command (--execute, -x aliases). The
                              command runs in the FIRST pane only: new tabs
                              and panes always start a shell
  --working-directory <dir> - working directory; default: new tabs/panes start
                              where the current tab is (--workdir is an alias)
  -l, --login               - run a login shell
  -H, --hold                - keep the window open after the command exits
  --wait                    - exit with the command's exit code (scripts)
  -- <cmd...>               - everything after "--" is the command

Mobile and on-screen keyboard (tablet/kiosk):
  --mobile                         - mobile presentation: full screen, OSK
  --mobile-fullscreen              - open the mobile window full screen
  --mobile-orientation <mode>      - auto|portrait|landscape (implies --mobile)
  --mobile-portrait                - start in portrait (implies --mobile)
  --mobile-landscape               - start in landscape (implies --mobile)
  --osk                            - show the on-screen keyboard
  --osk-fullscreen                 - window full screen, keyboard at the bottom
  --osk-portrait|--osk-landscape   - force OSK layout orientation
  --osk-mode <mode>                - portrait-full|portrait-compact|
                                     landscape-full|landscape-compact
  --osk-layout <ids>               - OSK layouts by id (CSV; default: locale)

Misc:
  -h, --help          - this help
  -v, -V, --version   - version and build information
  --verbose           - verbose diagnostics
  -q, --quiet         - no informational output
  --log-level <level> - flood|trace|debug|info|notice|warn|error|crit|silent
  --log-file <path>   - log file path

Priority: flags > CTERM_* > config file > window state > defaults.

Keys and actions (config section keybindings; the same list is edited in
Preferences, Ctrl+comma; context menu: Shift+right click always, right
click when the program does not use the mouse, or Shift+F10):
`)
	keysUsage(w)
	fmt.Fprint(w, `
Themes: `)
	names := BuiltinThemeNames()
	for i, n := range names {
		if i > 0 {
			fmt.Fprint(w, ", ")
		}
		fmt.Fprint(w, n)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Files:")
	fmt.Fprintf(w, "  config        %s\n", fl.ResolveConfigPath())
	seen := make(map[string]bool)
	for _, dir := range fl.configSearchDirs() {
		dir = expandHome(dir)
		if seen[dir] {
			continue
		}
		seen[dir] = true
		fmt.Fprintf(w, "  config dirs   %s\n", dir)
	}
	fmt.Fprintf(w, "  window state  %s\n", StatePath())
	fmt.Fprintf(w, "  osk state     %s\n", OSKStatePath())
	if fl.ThemeDir != "" {
		themeDir = expandHome(fl.ThemeDir)
	}
	fmt.Fprintf(w, "  themes        %s\n", themeDir)
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  -h|--h                - short help: list of flags (Go style)")
	fmt.Fprintln(w, "  -help|--help|help|-?  - this help")
}

// flagPrinter - минимальный интерфейс набора флагов для справки.
type flagPrinter interface {
	PrintDefaults()
	SetOutput(io.Writer)
}

// FlagsHelp печатает краткую справку по флагам (стиль пакета flag) -
// это то, что выводится по -h/--h, как в классических CLI проекта.
func FlagsHelp(fs flagPrinter, w io.Writer) {
	fmt.Fprintln(w, "Flags:")
	fs.SetOutput(w)
	fs.PrintDefaults()
}

// keysUsage печатает действия и их сочетания по умолчанию.
//
// Источник - единый реестр действий (cterm.Config.Actions), поэтому
// справка не расходится с редактором клавиш: новое действие появляется
// здесь само.
func keysUsage(w io.Writer) {
	cfg := DefaultConfig()
	reg := cfg.Actions()
	for _, a := range reg.All() {
		if a == nil || len(a.Defaults) == 0 {
			continue
		}
		keysLine(w, a.Defaults, a.Label)
	}
	// Действия вкладок объявлены в TabActions (обработчики - в
	// приложении: им нужен контейнер).
	for _, a := range TabActions(cfg.Keybindings) {
		if len(a.Defaults) == 0 {
			continue
		}
		keysLine(w, parseOrDefaults(a.Defaults), a.Label)
	}
	fmt.Fprint(w, "  (actions without a binding are available in the menu)\n")
}

// keysLine печатает одну строку «сочетания - действие».
func keysLine(w io.Writer, list []fyneterm.Binding, label string) {
	names := make([]string, 0, len(list))
	seen := make(map[string]bool)
	for _, b := range list {
		name := b.String()
		if seen[name] {
			continue
		}
		seen[name] = true
		names = append(names, name)
	}
	fmt.Fprintf(w, "  %-26s %s\n", strings.Join(names, ", "), label)
}

// parseOrDefaults разбирает сочетания из конфигурации, пропуская битые
// (справка не должна падать из-за опечатки в файле).
func parseOrDefaults(list []string) []fyneterm.Binding {
	out := make([]fyneterm.Binding, 0, len(list))
	for _, s := range list {
		if b, err := fyneterm.ParseBinding(s); err == nil {
			out = append(out, b)
		}
	}
	return out
}

// EnvUsage возвращает строки справки по переменным окружения.
//
// Тексты английские (doc/CODING-STANDARD.md, см. Usage).
func EnvUsage() []string {
	return []string{
		"  CTERM_CONFIG      - config file path",
		"  CTERM_CONFIG_FILE - config file name",
		"  CTERM_CONFIG_DIRS - config search directories",
		"  CTERM_STATE       - window state file path",
		"  CTERM_TITLE       - window title",
		"  CTERM_FONT        - font family",
		"  CTERM_FONT_SIZE   - font size in points",
		"  CTERM_FONT_FILE   - font file",
		"  CTERM_THEME       - color theme",
		"  CTERM_SCROLLBACK  - scrollback lines",
		"  CTERM_OPACITY     - background pseudo-transparency",
		"  CTERM_WALLPAPER   - background (auto|none|file)",
		"  CTERM_MOUSE       - mouse reporting (auto|on|off)",
		"  CTERM_WORKDIR     - working directory",
		"  CTERM_HOLD        - keep the window open (1/0)",
		"  CTERM_GEOMETRY    - window geometry",
		"  CTERM_POSITION    - window position",
	}
}

// BuiltinThemeNames возвращает имена встроенных тем (для справки).
func BuiltinThemeNames() []string {
	return vt.BuiltinThemeNames()
}

// EOF: "usage.go"
