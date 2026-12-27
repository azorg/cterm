// File: "setup.go"

package cterm

import (
	"errors"
	"flag"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/azorg/cterm/pkg/flagoptional"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/vt"
	"github.com/azorg/cterm/pkg/yconf"
	"github.com/azorg/cterm/version"
	"github.com/azorg/xlog"
)

// ProgName - имя программы для сообщений об ошибках.
const ProgName = "cterm"

// App - результат подготовки запуска: действующая конфигурация, флаги,
// тема и подложка. Всё, что нужно графической точке входа (cmd/cterm),
// чтобы создать окно и виджет, не разбирая флаги повторно.
type App struct {
	// Flags - разобранные опции командной строки.
	Flags Flags

	// Config - действующая конфигурация (файл + окружение + флаги).
	Config Config

	// FileConfig - конфигурация, прочитанная ИЗ ФАЙЛА (до флагов и файла
	// состояния). Окно настроек редактирует и сохраняет именно её, чтобы
	// значения из командной строки (-e, -g, --opacity) не попали в
	// cterm.yaml (SPEC U2).
	FileConfig Config

	// ConfigPath - путь файла конфигурации, который был прочитан
	// (или который будет создан действиями --mkconf/--updateconf).
	ConfigPath string

	// Theme - выбранная цветовая тема.
	Theme vt.Theme

	// Wallpaper - подложка псевдопрозрачности (nil - без подложки).
	Wallpaper image.Image

	// WallpaperSetting - исходное значение window.wallpaper (до замены на
	// "none" при opacity>=1). Нужно приложению, чтобы заранее загрузить и
	// подготовить фон в фоне: иначе первое включение прозрачности
	// оплачивает разбор/масштаб/размытие обоев (0162 §5.5).
	WallpaperSetting string

	// WallpaperSource - откуда взята подложка: путь к файлу обоев,
	// "screen" (снимок экрана) или "" (подложки нет). Для журнала и
	// диагностики (SPEC W7/L4).
	WallpaperSource string

	// WallpaperMode - как раскладывается подложка: обои рабочего стола
	// и снимок экрана показываются «как есть» - в окне видна та часть
	// фона, которая под ним (баг 0015); произвольный файл заполняет окно.
	WallpaperMode fyneterm.WallpaperMode

	// HelpGeometry - сохранённая геометрия окна помощи (SPEC U11).
	HelpGeometry SettingsGeometry

	// SettingsGeometry - сохранённая геометрия окна настроек (SPEC U2/C8):
	// применяется при открытии, обновляется при закрытии.
	SettingsGeometry SettingsGeometry

	// WindowState - состояние окна из файла (размер в знаках и позиция):
	// применяется при старте, если размер/позиция не заданы флагами
	// (SPEC C8).
	WindowState WindowState

	// StateFound - файл состояния существует и прочитан.
	StateFound bool

	// Position - позиция окна, заданная флагами (--position X,Y или
	// -g КОЛxСТРОК+X+Y); nil - взять из файла состояния.
	Position *[2]int

	// WallpaperStyle - стиль раскладки обоев рабочего стола (zoom,
	// scaled, stretched, tiled, centered) - из настроек окружения,
	// чтобы подложка совпадала с настоящим фоном (SPEC W7).
	WallpaperStyle fyneterm.DesktopStyle

	// Log - журнал проекта (github.com/azorg/xlog), nil если выключен.
	Log *xlog.Logger

	// Warnings - сообщения, которые надо показать пользователю
	// (например, о неподдерживаемой опции --position).
	Warnings []string

	// StatePath - путь файла состояния окна (SPEC C8).
	StatePath string

	// Done - действие выполнено (--genconf/--showconf/--mkconf/...),
	// запускать графический интерфейс не нужно.
	Done bool
}

// Setup разбирает аргументы, читает конфигурацию, применяет флаги,
// выполняет действия над конфигурацией и готовит тему с подложкой.
//
// Возвращает ErrHelp (обёрнутую), если запрошена справка: вызывающий
// должен завершиться с кодом 0. Если App.Done == true, приложение
// должно выйти, не создавая окно.
func Setup(args []string) (*App, error) {
	fs := flag.NewFlagSet(ProgName, flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	var fl Flags
	fl.Init(fs)
	// Справка двух видов, как в классических CLI проекта:
	//   -help|--help|help|-?  - полная справка (Usage);
	//   -h|--h                - короткий список флагов (стиль flag).
	fs.Usage = func() { FlagsHelp(fs, os.Stdout) }

	// Специальные опции разбираются ДО flag.Parse: пакет flag иначе
	// считает справкой и -h, и --help, и печатает оба вида сразу (баг 0003).
	options := splitDashes(args)
	switch specialHelp(options) {
	case helpUsage:
		// Учитываем распознанные флаги, но ошибка разбора не должна
		// мешать справке или вызывать повторную печать через fs.Usage.
		options, _, _, _ = extractCommand(options)
		var filtered []string
		for _, arg := range options {
			if specialHelp([]string{arg}) == helpNone {
				filtered = append(filtered, arg)
			}
		}
		fs.SetOutput(io.Discard)
		fs.Usage = func() {}
		_ = flagoptional.Parse(fs, filtered)
		fl.markSet(fs)
		fl.usage(os.Stdout)
		return nil, flag.ErrHelp
	case helpFlags:
		FlagsHelp(fs, os.Stdout)
		return nil, flag.ErrHelp
	}

	// "-e"/--command/-x - всё после него является командой (как в xterm:
	// `cterm -e sh -c 'mc -u'`), а не одним аргументом. Иначе `-c` после
	// -e разбирался как --config (баг 0011).
	cmdArgs, cmd, hasCmd, err := extractCommand(options)
	if err != nil {
		return nil, err
	}
	// flagoptional.Parse нормализует опции с необязательным значением
	// (--genconf-yaml), которые пакет flag иначе принял бы за --flag=true.
	if err := flagoptional.Parse(fs, cmdArgs); err != nil {
		// Справку для -h/--help уже напечатал flag через fs.Usage.
		return nil, err
	}
	fl.markSet(fs)
	if hasCmd {
		fl.Commands.values = cmd
		fl.Commands.set = true
	}

	if fl.Version {
		PrintVersion()
		return &App{Done: true}, nil
	}
	if cmd, ok := trailingCommand(fs.Args()); ok {
		fl.Commands.values = cmd
		fl.Commands.set = true
	}

	// Окружение применяется только к незаданным флагам.
	fl.Getenv()

	// Сброс настроек (--reset): файлы конфигурации и состояния удаляются
	// ДО чтения конфигурации, чтобы сброс работал и при повреждённом
	// файле (SPEC C8). Действие завершает работу, GUI не запускается.
	if fl.Reset {
		return resetSettings(&fl)
	}

	// Путь к файлу конфигурации и чтение.
	path := fl.ResolveConfigPath()
	cfg := DefaultConfig()
	if path != "" {
		if _, err := os.Stat(path); err == nil {
			if err := yconf.Read(&cfg, path); err != nil {
				return nil, fmt.Errorf("%s: read config %q: %w", ProgName, path, err)
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%s: stat config %q: %w", ProgName, path, err)
		}
	}

	// Конфигурация ИЗ ФАЙЛА (до флагов и состояния): окно настроек
	// редактирует именно её, чтобы не сохранить в cterm.yaml значения,
	// пришедшие из командной строки (-e, -g, --opacity - баг при
	// сохранении настроек).
	fileCfg := cfg

	// Флаги поверх конфигурации (высший приоритет).
	if err := fl.UpdateConfig(&cfg); err != nil {
		return nil, err
	}
	cfg.setDefaults(fl.given("opacity"))

	// Логгер проекта (SPEC Q8): умолчания xlog, затем секция log: из
	// файла, -q/--verbose, окружение CTERM_LOG_*, и только потом штатные
	// флаги -log-* (приоритет C2: флаги > окружение > файл > умолчания).
	// Поэтому логгер создаётся ПОСЛЕ чтения конфигурации.
	log := setupLogger(cfg.Log, &fl)

	// Файл состояния окна (SPEC C8): размер берётся из него, если он не
	// задан флагами и явно не задан в файле конфигурации.
	statePath := StatePath()
	state, stateFound, stateErr := LoadState(statePath)
	if stateErr != nil {
		// Битый файл не мешает запуску: предупреждение + умолчания.
		stateFound = false
	}
	// Что задано флагами (высший приоритет, SPEC C8/W7):
	//   [0],[1] - размер: только -g/--geometry (--position задаёт лишь
	//             позицию, размер по-прежнему из файла состояния);
	//   [2]     - прозрачность: --opacity или CTERM_OPACITY;
	//   [3]     - полноэкранный режим: -F/--fullscreen;
	//   [4]     - размер шрифта: --font-size или CTERM_FONT_SIZE;
	//   [5]     - масштаб UI: --ui-scale или CTERM_UI_SCALE.
	setByFlags := [6]bool{
		fl.given("g", "geometry"),
		fl.given("g", "geometry"),
		fl.given("opacity") || envSet("CTERM_OPACITY"),
		fl.given("F", "full-screen", "fullscreen"),
		fl.given("font-size") || envSet("CTERM_FONT_SIZE"),
		fl.given("ui-scale") || envSet("CTERM_UI_SCALE"),
	}

	app := &App{
		Flags:      fl,
		Config:     cfg,
		ConfigPath: path,
		StatePath:  statePath,
	}
	if stateErr != nil {
		app.Warnings = append(app.Warnings,
			fmt.Sprintf("window state %q ignored: %v", statePath, stateErr))
	}
	// Что запрещено сохранять (state.save-*) - не ПРИМЕНЯЕМ, но само
	// состояние храним целиком: при записи выключенные признаки берутся
	// из предыдущего файла (Config.StateForSave), а не затираются нулями
	// (SPEC C8).
	applied := cfg.FilterState(state)
	// Геометрия окна настроек (SPEC U2/C8): применяется при открытии,
	// обновляется при закрытии; сохраняется по тем же state.save-*.
	app.SettingsGeometry = applied.Settings
	app.HelpGeometry = applied.Help

	// Прозрачность: флаги > файл состояния > ключ window.opacity в
	// конфигурации (устарел) > умолчание 1.0 (SPEC W7).
	if !setByFlags[2] {
		if v, ok := applied.OpacityValue(); ok && stateFound {
			cfg.Window.Opacity = v
		} else if v, ok := legacyOpacity(path); ok {
			cfg.Window.Opacity = v
		}
	}
	usedState := applyState(&cfg, applied, stateFound, setByFlags)
	if usedState && fl.Verbose {
		app.Warnings = append(app.Warnings, fmt.Sprintf(
			"window size %dx%d taken from state %q",
			cfg.Window.Width, cfg.Window.Height, statePath))
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	// Прозрачности окна Fyne не умеет, поэтому псевдопрозрачность (SPEC W7)
	// изображается подложкой: ОБОИ рабочего стола (или файл) + альфа фона
	// темы. Без подложки --opacity молча ничего не делал (баг 0008).
	//
	// Снимок экрана (xwd) подложкой по умолчанию НЕ берётся: в него
	// попадают все видимые окна, поэтому при перетаскивании терминала
	// фон «замирает» вместе с их изображениями (баг 0013), а сам снимок -
	// синхронный запрос ко всему X-серверу (риск зависания, баг 0014).
	// Снимок остаётся явным выбором: --wallpaper screen.
	//
	// «Отключено явно» - это только флаг --wallpaper none или
	// CTERM_WALLPAPER=none. Значение none в ФАЙЛЕ конфигурации отказом не
	// считается: --mkconf/--updateconf пишут туда ВСЕ ключи с умолчаниями,
	// и такое none - не выбор пользователя. Иначе `--opacity 0.5` при
	// сгенерированном конфиге не давал никакого эффекта (баг 0011).
	app.WallpaperSetting = cfg.Window.Wallpaper
	opacity := cfg.Window.Opacity
	// «Непрозрачный фон - только цвет темы» (требование пользователя
	// 2026.11.20): картинка подложки не грузится и не рисуется, пока
	// прозрачность не уменьшена (горячими клавишами она подхватывается
	// на ходу, см. ensureWallpaperOnOpacity в приложении).
	if opacity >= 1 && !wallpaperScreen(cfg.Window.Wallpaper) {
		cfg.Window.Wallpaper = "none"
	}
	if wallpaperScreen(cfg.Window.Wallpaper) {
		// Fail-visible: снимок экрана содержит чужие окна, и пользователь
		// должен понимать, почему фон не соответствует рабочему столу.
		app.Warnings = append(app.Warnings, fmt.Sprintf(
			"wallpaper %q: the background is a screen snapshot and contains "+
				"other windows; use --wallpaper desktop|FILE for the desktop only",
			cfg.Window.Wallpaper))
	}

	// Действия над конфигурацией (--genconf/--showconf/--mkconf/...).
	done, err := fl.Action(&cfg, path)
	if err != nil || done {
		return &App{Flags: fl, Config: cfg, ConfigPath: path, Done: done}, err
	}

	// Тема.
	theme, err := resolveTheme(cfg.Theme)
	if err != nil {
		return nil, err
	}
	// Подложка псевдопрозрачности (SPEC W7). Поиск обоев (gsettings/xfconf)
	// и декодирование большого файла - ~0.3 с; для auto/desktop/screen их
	// делает фоновый preload в runGUI (CT-0037), иначе окно появлялось
	// заметно позже. Явный файл грузим сразу: ошибка пути/формата должна
	// быть видна при старте.
	var wall image.Image
	var mode fyneterm.WallpaperMode
	var style fyneterm.DesktopStyle
	var src string
	if !deferredWallpaper(cfg.Window.Wallpaper) {
		var loadErr error
		wall, mode, style, src, loadErr = loadWallpaper(&cfg)
		if loadErr != nil && !errors.Is(loadErr, fyneterm.ErrUnsupportedPlatform) &&
			!errors.Is(loadErr, fyneterm.ErrNoDesktopWallpaper) {
			return nil, loadErr
		}
		if wall == nil {
			if msg := WallpaperWarnMessage(loadErr, opacity); msg != "" {
				app.Warnings = append(app.Warnings, msg)
			}
		}
	}

	app.Config = cfg
	app.FileConfig = fileCfg
	app.Theme = theme
	app.Wallpaper = wall
	app.WallpaperMode = mode
	app.WallpaperStyle = style
	app.WallpaperSource = src
	if log != nil {
		log.Info("cterm configuration",
			"config", path, "state", statePath,
			"size", fmt.Sprintf("%dx%d", cfg.Window.Width, cfg.Window.Height),
			"state_used", usedState,
			"theme", theme.Name, "font", cfg.Font.Family,
			"font_size", cfg.Font.Size, "scrollback", cfg.Terminal.Scrollback,
			"opacity", cfg.Window.Opacity, "wallpaper", src)
	}
	app.Log = log
	// Позиция окна: флаги (--position, -g ...+X+Y) важнее файла состояния.
	pos, err := fl.WindowPosition()
	if err != nil {
		return nil, err
	}
	app.Position = pos
	app.WindowState = state
	app.StateFound = stateFound
	if pos != nil && fl.Verbose {
		app.Warnings = append(app.Warnings, fmt.Sprintf(
			"window position %d,%d taken from command line", (*pos)[0], (*pos)[1]))
	}
	if fl.Verbose {
		app.Warnings = append(app.Warnings, fmt.Sprintf(
			"config=%q theme=%q geometry=%dx%d font=%vpt scrollback=%d opacity=%v wallpaper=%q",
			path, theme.Name, cfg.Window.Width, cfg.Window.Height,
			cfg.Font.Size, cfg.Terminal.Scrollback, cfg.Window.Opacity,
			cfg.Window.Wallpaper))
	}
	return app, nil
}

// PrintVersion печатает сведения о сборке (как у xfce4-terminal и kitty:
// имя, версия, GUI-тулкит, движок, ревизия сборки).
func PrintVersion() {
	fmt.Printf("%s %s\n", ProgName, version.Version)
	fmt.Printf("  gui:    fyne.io/fyne/v2\n")
	fmt.Printf("  engine: pkg/vt (ECMA-48, 256 colors, truecolor, SGR/urxvt mouse)\n")
	if version.GitHash != "" || version.BuildTime != "" {
		fmt.Printf("  build:  %s %s\n", version.GitHash, version.BuildTime)
	}
}

// deferredWallpaper сообщает, что подложку грузит ФОНОВЫЙ preload
// (runGUI), а не Setup: поиск обоев и декодирование большого файла -
// сотни миллисекунд до появления окна (CT-0037). Явный файл сюда не
// попадает: его ошибки (путь, формат) видны сразу при старте.
func deferredWallpaper(setting string) bool {
	switch strings.ToLower(strings.TrimSpace(setting)) {
	case "", "auto", "desktop", "screen", "snapshot":
		return true
	}
	return false
}

// WallpaperWarnMessage - предупреждение «прозрачность включена, а
// подложки нет» (SPEC W7); "" - предупреждать не о чем. Тексты те же,
// что были при синхронной загрузке; вызывается и из preload.
func WallpaperWarnMessage(err error, opacity float64) string {
	if opacity >= 1 {
		return ""
	}
	if errors.Is(err, fyneterm.ErrNoDesktopWallpaper) {
		return fmt.Sprintf(
			"opacity %v: desktop wallpaper not found (%v), pseudo-transparency "+
				"is off (set --wallpaper FILE, or --wallpaper screen for a "+
				"screen snapshot)", opacity, err)
	}
	return fmt.Sprintf(
		"opacity %v: wallpaper unavailable (%v), pseudo-transparency "+
			"is off (set --wallpaper FILE)", opacity, err)
}

// loadWallpaper готовит подложку псевдопрозрачности.
//
// Режимы: "none" - без подложки; "auto"/"desktop" - ОБОИ рабочего
// стола (DesktopWallpaper: только фон, без чужих окон); "screen" -
// снимок экрана (CaptureDesktop, содержит все видимые окна); иначе -
// путь к файлу картинки.
//
// Результаты: картинка, способ раскладки (WallpaperMode), стиль обоев
// (WallpaperStyle), источник (путь, "screen" или "").
//
// Обои раскладываются по экрану так же, как их рисует окружение, и в
// окне показывается только та часть, которая под ним: иначе в окне
// видна уменьшенная копия всего wallpaper (баг 0015). Снимок экрана
// уже в его пикселях и вырезается 1:1. Файл, заданный явно, не связан
// с фоном рабочего стола и по-прежнему заполняет окно.
func loadWallpaper(cfg *Config) (image.Image, fyneterm.WallpaperMode,
	fyneterm.DesktopStyle, string, error) {
	switch strings.ToLower(strings.TrimSpace(cfg.Window.Wallpaper)) {
	case "none":
		// Старое значение «без подложки»: фон только цветом темы.
		return nil, fyneterm.WallpaperNone, fyneterm.DesktopZoomed, "", nil
	case "", "auto", "desktop":
		path, err := desktopWallpaper()
		if err != nil {
			return nil, fyneterm.WallpaperNone, fyneterm.DesktopZoomed, "", err
		}
		style := wallpaperStyle()
		img, err := fyneterm.LoadWallpaper(path)
		return img, fyneterm.WallpaperDesktop, style, path, err
	case "screen", "snapshot":
		img, err := captureDesktop()
		return img, fyneterm.WallpaperPixels, fyneterm.DesktopZoomed, "screen", err
	}
	path := expandHome(cfg.Window.Wallpaper)
	img, err := fyneterm.LoadWallpaper(path)
	return img, fyneterm.WallpaperFill, fyneterm.DesktopZoomed, path, err
}

// WallpaperPath возвращает путь к файлу подложки из значения
// window.wallpaper ("" - подложка не из файла: none|auto|screen).
//
// Нужен окну настроек: путь хранится в самом ключе window.wallpaper
// (как у флага --wallpaper FILE), поэтому рядом со списком режимов
// показывается поле с этим путём и кнопка выбора файла (баг 0056).
func WallpaperPath(wallpaper string) string {
	if !wallpaperFile(wallpaper) {
		return ""
	}
	return expandHome(strings.TrimSpace(wallpaper))
}

// WallpaperExtensions возвращает расширения файлов подложки, которые
// понимает fyneterm.LoadWallpaper (PNG/JPEG/GIF): по ним фильтруется
// диалог выбора файла.
func WallpaperExtensions() []string {
	return []string{".png", ".jpg", ".jpeg", ".gif"}
}

// wallpaperFile сообщает, что значение window.wallpaper - путь к картинке,
// а не режим (none|auto|desktop|screen|snapshot) и не метка окна настроек
// "file".
func wallpaperFile(wallpaper string) bool {
	switch strings.TrimSpace(wallpaper) {
	case "", "none", "auto", "desktop", "screen", "snapshot", "file":
		return false
	}
	return true
}

// ResolveWallpaper загружает подложку по значению window.wallpaper
// (none|auto|screen|FILE) - для применения настройки на ходу из окна
// настроек (баг 0146). Возвращает картинку, режим раскладки, стиль обоев
// и источник (путь/"screen" для журнала).
func ResolveWallpaper(wallpaper string) (image.Image, fyneterm.WallpaperMode,
	fyneterm.DesktopStyle, string, error) {
	cfg := Config{}
	cfg.Window.Wallpaper = wallpaper
	return loadWallpaper(&cfg)
}

// AutoWallpaper загружает подложку по умолчанию - обои рабочего стола
// (SPEC W7). Нужна, когда прозрачность включают горячими клавишами уже
// после запуска: без подложки прозрачность не видна.
func AutoWallpaper() (image.Image, fyneterm.DesktopStyle, string, error) {
	path, err := desktopWallpaper()
	if err != nil {
		return nil, fyneterm.DesktopZoomed, "", err
	}
	style := wallpaperStyle()
	img, err := fyneterm.LoadWallpaper(path)
	return img, style, path, err
}

// wallpaperStyle возвращает стиль раскладки обоев рабочего стола
// (zoom по умолчанию, если окружение его не сообщает).
func wallpaperStyle() fyneterm.DesktopStyle {
	style, err := desktopStyle()
	if err != nil {
		return fyneterm.DesktopZoomed
	}
	return style
}

// wallpaperScreen сообщает, что подложка - снимок экрана (содержит окна).
func wallpaperScreen(mode string) bool {
	switch mode {
	case "screen", "snapshot":
		return true
	}
	return false
}

// captureDesktop снимает рабочий стол (подменяется в тестах).
var captureDesktop = fyneterm.CaptureDesktop

// desktopWallpaper ищет файл обоев рабочего стола (подменяется в тестах).
var desktopWallpaper = fyneterm.DesktopWallpaper

// desktopStyle определяет стиль раскладки обоев (подменяется в тестах).
var desktopStyle = fyneterm.DesktopWallpaperStyle

// envSet сообщает, задана ли переменная окружения непустым значением.
func envSet(name string) bool {
	v, ok := os.LookupEnv(name)
	return ok && v != ""
}

// extractCommand выделяет команду из аргументов в традициях терминалов:
// -e/--command/--execute/-x (и их формы -e=CMD/--command=CMD) означают,
// что ВСЁ оставшееся - командная строка программы, а не опции терминала.
//
// Совместимость: `-e "vim /etc/services"` (одна строка с пробелами)
// по-прежнему разделяется по словам - так записано в документации и
// справке.
func extractCommand(args []string) (rest, cmd []string, ok bool, err error) {
	for i, a := range args {
		if a == "--" {
			// Всё после "--" - команда (разбирается вызывающим).
			return args, nil, false, nil
		}
		name, value, hasValue := strings.Cut(a, "=")
		switch name {
		case "-e", "--command", "--execute", "-x":
			if hasValue {
				cmd = splitCommand(value)
			} else {
				cmd = append([]string(nil), args[i+1:]...)
			}
			if len(cmd) == 0 {
				return nil, nil, false, fmt.Errorf(
					"%w: %s requires a command", ErrUsage, name)
			}
			// Единственный аргумент с пробелами - запись вида
			// -e "vim file" (как в справке и man).
			if len(cmd) == 1 && len(strings.Fields(cmd[0])) > 1 {
				cmd = splitCommand(cmd[0])
			}
			return args[:i], cmd, true, nil
		}
	}
	return args, nil, false, nil
}

// Виды справки (SPEC C9).
type helpKind int

const (
	helpNone helpKind = iota
	// helpUsage - полная справка: -help, --help, help, -?, --?, /?.
	helpUsage
	// helpFlags - короткий список флагов: -h, --h.
	helpFlags
)

// specialHelp ищет опцию справки в аргументах (до "--").
func specialHelp(args []string) helpKind {
	for _, a := range args {
		switch a {
		case "-help", "--help", "help", "-?", "--?", "/?":
			return helpUsage
		case "-h", "--h":
			return helpFlags
		}
	}
	return helpNone
}

// splitDashes отрезает всё, что идёт после "--" (это команда программы,
// а не флаги cterm).
func splitDashes(args []string) []string {
	for i, a := range args {
		if a == "--" {
			return args[:i]
		}
	}
	return args
}

// trailingCommand выделяет команду из позиционных аргументов.
func trailingCommand(args []string) ([]string, bool) {
	for i, a := range args {
		if a == "--" {
			args = args[:i]
			break
		}
	}
	if len(args) == 0 {
		return nil, false
	}
	return args, true
}

// configSearchDirs возвращает каталоги в порядке поиска файла по имени.
func (f *Flags) configSearchDirs() []string {
	return append(splitCSV(f.ConfigDirs), ConfigDirs()...)
}

// ResolveConfigPath выбирает путь файла конфигурации по флагам.
func (f *Flags) ResolveConfigPath() string {
	if f.Config != "" {
		return expandHome(f.Config)
	}
	if f.ConfigFile != "" {
		dirs := f.configSearchDirs()
		for _, dir := range dirs {
			p := filepath.Join(expandHome(dir), f.ConfigFile)
			if _, err := os.Stat(p); err == nil {
				return p
			}
		}
		if len(dirs) > 0 {
			return filepath.Join(expandHome(dirs[0]), f.ConfigFile)
		}
	}
	return DefaultConfigPath()
}

// splitCSV разбивает строку по запятым.
func splitCSV(s string) []string {
	var out []string
	start := 0
	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i] == ',' {
			if i > start {
				out = append(out, s[start:i])
			}
			start = i + 1
		}
	}
	return out
}

// setupLogger создаёт журнал проекта (SPEC Q8).
//
// Порядок источников: умолчания xlog -> секция log: файла конфигурации ->
// -q/--verbose -> CTERM_LOG_* -> флаги -log-* (штатный xlog.FlagSet).
// Так флаги командной строки остаются высшим приоритетом, а конфигурация
// задаёт «рабочий» уровень и файл.
func setupLogger(cfg LogConfig, fl *Flags) *xlog.Logger {
	logCfg := xlog.DefaultConfig()
	cfg.Apply(&logCfg)
	if fl != nil {
		if fl.Quiet {
			logCfg.Level = "error"
		}
		if fl.Verbose {
			logCfg.Level = "debug"
		}
	}
	// Префикс "CTERM_LOG": xlog добавляет "_" и имя поля, поэтому
	// переменные называются CTERM_LOG_LEVEL, CTERM_LOG_FILE,
	// CTERM_LOG_PIPE, CTERM_LOG_FORMAT ... (как флаги -log-*).
	xlog.Env(&logCfg, "CTERM_LOG")
	if fl != nil && fl.LogFlags != nil {
		fl.LogFlags.UpdateConfig(&logCfg)
	}
	xlog.Setup(logCfg)
	return xlog.Current()
}

// WindowPixelSize возвращает сохранённый пиксельный размер окна (см.
// WindowState.PxW/PxH). Второе значение - false, если размер неизвестен
// (старый файл состояния).
func (a *App) WindowPixelSize() ([2]int, bool) {
	if a == nil || a.WindowState.PxW == nil || a.WindowState.PxH == nil {
		return [2]int{}, false
	}
	return [2]int{*a.WindowState.PxW, *a.WindowState.PxH}, true
}

// EOF: "setup.go"
