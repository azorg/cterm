// File: "setup_test.go"

package cterm

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
	"github.com/azorg/cterm/version"
)

// setupEnv изолирует файлы конфигурации и состояния для тестов Setup.
func setupEnv(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("CTERM_STATE", filepath.Join(dir, "window.yaml"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "cfg"))
	t.Setenv("CTERM_CONFIG", "")
}

// Test_Setup_ConfigFilePriority — регресс 0251: имя из CLI важнее
// полного пути из окружения. Не вызываем Reset на системных каталогах.
func Test_Setup_ConfigFilePriority(t *testing.T) {
	setupEnv(t)
	dir := t.TempDir()
	other := filepath.Join(dir, "env.yaml")
	chosen := filepath.Join(dir, "cli.yaml")
	t.Setenv("CTERM_CONFIG", other)
	t.Setenv("CTERM_CONFIG_FILE", "other.yaml")
	t.Setenv("CTERM_CONFIG_DIRS", dir)
	const original = "window: {width: 91}\n"
	require.NoError(t, os.WriteFile(other, []byte(original), 0600))
	for _, args := range [][]string{{"--config-file", "cli.yaml"}, {"--config-file", "cli.yaml", "--config-dir", dir}, {"-c", chosen}} {
		app, err := Setup(args)
		require.NoError(t, err)
		require.Equal(t, chosen, app.ConfigPath)
		_, err = Setup(append(args, "--mkconf"))
		require.NoError(t, err)
		data, err := os.ReadFile(other)
		require.NoError(t, err)
		require.Equal(t, original, string(data))
		_, err = os.Stat(chosen)
		require.NoError(t, err)
	}
	app, err := Setup(nil)
	require.NoError(t, err)
	require.Equal(t, other, app.ConfigPath)
}

// stubDesktop подменяет снимок экрана (--wallpaper screen).
func stubDesktop(t *testing.T, img image.Image, err error) {
	t.Helper()
	old := captureDesktop
	captureDesktop = func() (image.Image, error) { return img, err }
	t.Cleanup(func() { captureDesktop = old })
}

// stubDesktopStyle подменяет определение стиля раскладки обоев.
func stubDesktopStyle(t *testing.T, style fyneterm.DesktopStyle) {
	t.Helper()
	old := desktopStyle
	desktopStyle = func() (fyneterm.DesktopStyle, error) { return style, nil }
	t.Cleanup(func() { desktopStyle = old })
}

// stubDesktopWallpaper создаёт файл обоев и подменяет его поиск
// (режим auto). Снимок экрана при этом ЗАПРЕЩЁН: регресс бага 0013 -
// подложкой должны быть только обои, а не снимок с чужими окнами.
func stubDesktopWallpaper(t *testing.T, img image.Image) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "wall.png")
	f, err := os.Create(path)
	require.NoError(t, err)
	require.NoError(t, png.Encode(f, img))
	require.NoError(t, f.Close())

	oldFind := desktopWallpaper
	desktopWallpaper = func() (string, error) { return path, nil }
	t.Cleanup(func() { desktopWallpaper = oldFind })

	oldCapture := captureDesktop
	captureDesktop = func() (image.Image, error) {
		t.Errorf("режим auto не должен снимать экран: в снимок попадают чужие окна")
		return nil, fyneterm.ErrUnsupportedPlatform
	}
	t.Cleanup(func() { captureDesktop = oldCapture })
	return path
}

// stubNoDesktopWallpaper - обои рабочего стола не найдены.
func stubNoDesktopWallpaper(t *testing.T, err error) {
	t.Helper()
	old := desktopWallpaper
	desktopWallpaper = func() (string, error) { return "", err }
	t.Cleanup(func() { desktopWallpaper = old })
}

// Test_Setup_OpacityImpliesWallpaper - SPEC W7: подложка - ОБОИ рабочего
// стола по умолчанию (window.wallpaper: desktop), и при прозрачности она
// загружается (--opacity без подложки раньше молча ничего не делал, баг
// 0008). При непрозрачном фоне картинка не грузится - фон рисуется цветом
// темы (требование пользователя 2026.11.20).
func Test_Setup_OpacityImpliesWallpaper(t *testing.T) {
	setupEnv(t)
	stubDesktopWallpaper(t, image.NewRGBA(image.Rect(0, 0, 8, 8)))

	app, err := Setup([]string{"--opacity", "0.9"})
	require.NoError(t, err)
	require.Equal(t, 0.9, app.Config.Window.Opacity)
	require.Equal(t, "desktop", app.Config.Window.Wallpaper,
		"умолчание - обои рабочего стола")
	// CT-0037: подложку грузит фоновый preload в runGUI (раньше Setup
	// тратил на поиск и декодирование ~0.3 с до появления окна).
	require.Nil(t, app.Wallpaper, "Setup подложку не декодирует")
	require.Equal(t, "desktop", app.WallpaperSetting)
	require.Len(t, app.Warnings, 0)

	// Тот же путь, которым пользуется preload: подложка загружается.
	img, mode, _, src, err := ResolveWallpaper(app.WallpaperSetting)
	require.NoError(t, err)
	require.NotNil(t, img, "preload загружает обои")
	require.Equal(t, fyneterm.WallpaperDesktop, mode)
	require.True(t, src != "", "источник подложки заполнен")
}

// Test_Setup_OpacityWallpaperOffWarns - если подложку отключили явно,
// прозрачность не работает и об этом надо сказать.
func Test_Setup_OpacityWallpaperOffWarns(t *testing.T) {
	setupEnv(t)
	stubDesktopWallpaper(t, image.NewRGBA(image.Rect(0, 0, 8, 8)))

	app, err := Setup([]string{"--opacity", "0.9", "--wallpaper", "none"})
	require.NoError(t, err)
	require.Equal(t, "none", app.Config.Window.Wallpaper)
	require.Nil(t, app.Wallpaper)
	require.True(t, len(app.Warnings) > 0, "должно быть предупреждение о прозрачности")
}

// Test_Setup_OpacityNoWallpaperWarns - регресс бага 0013: если обои
// рабочего стола не найдены, снимок экрана НЕ делается (в него попадают
// чужие окна), а пользователь получает предупреждение.
func Test_Setup_OpacityNoWallpaperWarns(t *testing.T) {
	setupEnv(t)
	stubNoDesktopWallpaper(t, fyneterm.ErrNoDesktopWallpaper)
	captured := false
	old := captureDesktop
	captureDesktop = func() (image.Image, error) {
		captured = true
		return image.NewRGBA(image.Rect(0, 0, 8, 8)), nil
	}
	t.Cleanup(func() { captureDesktop = old })

	app, err := Setup([]string{"--opacity", "0.8"})
	require.NoError(t, err)
	require.False(t, captured, "снимок экрана не должен подменять обои")
	require.Nil(t, app.Wallpaper)
	// CT-0037: поиск обоев и предупреждение о недоступной подложке -
	// в фоновом preload; текст предупреждения сохранён.
	require.Len(t, app.Warnings, 0, "Setup обои не ищет")
	msg := WallpaperWarnMessage(fyneterm.ErrNoDesktopWallpaper, 0.8)
	require.Contains(t, msg, "desktop wallpaper not found")
	require.Contains(t, msg, "--wallpaper screen")
}

// Test_Setup_ScreenWallpaperWarns - снимок экрана остаётся явным
// выбором (--wallpaper screen), но программа предупреждает, что в
// подложку попадут чужие окна (fail-visible, баг 0013).
func Test_Setup_ScreenWallpaperWarns(t *testing.T) {
	setupEnv(t)
	stubDesktop(t, image.NewRGBA(image.Rect(0, 0, 64, 48)), nil)

	app, err := Setup([]string{"--wallpaper", "screen", "--opacity", "0.5"})
	require.NoError(t, err)
	// CT-0037: снимок экрана (синхронный запрос к X-серверу) делает
	// фоновый preload; Setup только предупреждает о чужих окнах.
	require.Nil(t, app.Wallpaper, "Setup снимок не делает")
	warned := false
	for _, w := range app.Warnings {
		if strings.Contains(w, "snapshot") {
			warned = true
		}
	}
	require.True(t, warned, "должно быть предупреждение о чужих окнах в снимке")
}

// Test_Setup_OpacityZero - явный ноль из флага или окружения не равен
// отсутствию настройки и не должен отключать подложку (баг 0249).
func Test_Setup_OpacityZero(t *testing.T) {
	for _, tc := range []struct {
		name, env string
		args      []string
	}{
		{"CLI", "1", []string{"--opacity", "0", "--wallpaper", "desktop"}},
		{"env", "0", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setupEnv(t)
			t.Setenv("CTERM_OPACITY", tc.env)
			t.Setenv("CTERM_WALLPAPER", "desktop")
			app, err := Setup(tc.args)
			require.NoError(t, err)
			require.Equal(t, 0.0, app.Config.Window.Opacity)
			require.Equal(t, "desktop", app.Config.Window.Wallpaper)
		})
	}
}

// Test_Setup_OpacityDefaultOpaque - без --opacity подложка не грузится,
// поведение прежнее (ни снимков экрана, ни поиска обоев).
func Test_Setup_OpacityDefaultOpaque(t *testing.T) {
	setupEnv(t)
	captured, found := false, false
	oldCapture := captureDesktop
	captureDesktop = func() (image.Image, error) {
		captured = true
		return nil, nil
	}
	t.Cleanup(func() { captureDesktop = oldCapture })
	oldFind := desktopWallpaper
	desktopWallpaper = func() (string, error) {
		found = true
		return "", fyneterm.ErrNoDesktopWallpaper
	}
	t.Cleanup(func() { desktopWallpaper = oldFind })

	app, err := Setup(nil)
	require.NoError(t, err)
	require.Equal(t, 1.0, app.Config.Window.Opacity)
	require.False(t, captured, "без прозрачности снимок рабочего стола не нужен")
	require.False(t, found, "без прозрачности обои не ищутся")
	require.Nil(t, app.Wallpaper)
	require.Equal(t, "none", app.Config.Window.Wallpaper)
}

// Test_Setup_WallpaperNoneLegacy - значение "none" (старое «без
// подложки») остаётся совместимым: при прозрачности картинка не грузится,
// фон рисуется цветом темы. Это ЯВНЫЙ выбор пользователя, а не умолчание
// (умолчание теперь "desktop", требование пользователя 2026.11.20).
func Test_Setup_WallpaperNoneLegacy(t *testing.T) {
	setupEnv(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "cterm.yaml")
	require.NoError(t, os.WriteFile(path, []byte(
		"window:\n  opacity: 0.5\n  wallpaper: none\n"), 0o600))
	stubDesktopWallpaper(t, image.NewRGBA(image.Rect(0, 0, 8, 8)))

	app, err := Setup([]string{"--config", path})
	require.NoError(t, err)
	require.Equal(t, 0.5, app.Config.Window.Opacity)
	require.Equal(t, "none", app.Config.Window.Wallpaper)
	require.Nil(t, app.Wallpaper, "none - без подложки: фон цветом темы")

	// Подложка из конфига (файл) по-прежнему используется как есть.
	img := filepath.Join(dir, "wall.png")
	f, err := os.Create(img)
	require.NoError(t, err)
	require.NoError(t, png.Encode(f, image.NewRGBA(image.Rect(0, 0, 4, 4))))
	require.NoError(t, f.Close())
	require.NoError(t, os.WriteFile(path, []byte(fmt.Sprintf(
		"window:\n  opacity: 0.5\n  wallpaper: %q\n", img)), 0o600))
	app, err = Setup([]string{"--config", path})
	require.NoError(t, err)
	require.Equal(t, img, app.Config.Window.Wallpaper)
	require.Equal(t, fyneterm.WallpaperFill, app.WallpaperMode,
		"файл подложки заполняет окно")
}

// Test_Setup_CommandAfterE - регресс бага 0011: всё после -e является
// командой, а не опциями терминала (-c после -e раньше разбирался как
// --config, и вместо "sh -c ..." запускался просто sh).
func Test_Setup_CommandAfterE(t *testing.T) {
	setupEnv(t)
	app, err := Setup([]string{"-e", "sh", "-c", "echo hi"})
	require.NoError(t, err)
	require.Equal(t, []string{"sh", "-c", "echo hi"}, app.Config.Terminal.Command)

	// Формы --command/--execute/-x.
	for _, args := range [][]string{
		{"--command", "sh", "-c", "echo hi"},
		{"--execute", "sh", "-c", "echo hi"},
		{"-x", "sh", "-c", "echo hi"},
	} {
		app, err := Setup(args)
		require.NoError(t, err, args)
		require.Equal(t, []string{"sh", "-c", "echo hi"},
			app.Config.Terminal.Command, args)
	}

	// Форма с '=' разбивается по словам (кавычки не поддерживаются).
	app, err = Setup([]string{"--command=sh -c echo hi"})
	require.NoError(t, err)
	require.Equal(t, []string{"sh", "-c", "echo", "hi"}, app.Config.Terminal.Command)

	// Совместимость с документацией: одна строка с пробелами.
	app, err = Setup([]string{"-e", "vim /etc/services"})
	require.NoError(t, err)
	require.Equal(t, []string{"vim", "/etc/services"}, app.Config.Terminal.Command)

	// Опции терминала ДО -e по-прежнему работают.
	app, err = Setup([]string{"-g", "100x30", "-e", "mc", "-u"})
	require.NoError(t, err)
	require.Equal(t, 100, app.Config.Window.Width)
	require.Equal(t, []string{"mc", "-u"}, app.Config.Terminal.Command)

	// Без команды - ошибка использования.
	_, err = Setup([]string{"-e"})
	require.ErrorIs(t, err, ErrUsage)
}

// Test_Setup_ThemeAppliedToWidget - регресс бага 0009: тема доезжала до
// движка (App.Theme), но терялась в Config.WidgetConfig, и виджет всегда
// рисовался темой по умолчанию ("dark") - смена --theme/theme.name не
// давала видимого эффекта.
func Test_Setup_ThemeAppliedToWidget(t *testing.T) {
	setupEnv(t)

	app, err := Setup([]string{"--theme", "light"})
	require.NoError(t, err)
	require.Equal(t, "light", app.Theme.Name)

	// Цепочка как в cmd/cterm/main.go: движок -> SetTheme -> WidgetConfig.
	term, err := vt.New(app.Config.Window.Width, app.Config.Window.Height)
	require.NoError(t, err)
	term.SetTheme(app.Theme)

	wcfg := app.Config.WidgetConfig(term)
	require.Equal(t, "light", wcfg.Theme.Name,
		"виджет должен получить выбранную тему, а не тему по умолчанию")
	require.Equal(t, app.Theme.Background, wcfg.Theme.Background)
	require.NotEqual(t, vt.DefaultTheme().Background, wcfg.Theme.Background)
}

// Test_Setup_OpacityWallpaperFromEnvWarns - подложка, отключённая через
// CTERM_WALLPAPER=none, тоже считается явным выбором: снимок экрана не
// делается, но пользователь получает предупреждение (баг 0008).
func Test_Setup_OpacityWallpaperFromEnvWarns(t *testing.T) {
	setupEnv(t)
	called := false
	old := captureDesktop
	captureDesktop = func() (image.Image, error) {
		called = true
		return nil, nil
	}
	t.Cleanup(func() { captureDesktop = old })
	t.Setenv("CTERM_WALLPAPER", "none")

	app, err := Setup([]string{"--opacity", "0.7"})
	require.NoError(t, err)
	require.False(t, called, "явный none из окружения отменяет снимок")
	require.Equal(t, "none", app.Config.Window.Wallpaper)
	require.Nil(t, app.Wallpaper)
	require.True(t, len(app.Warnings) > 0)
}

// Test_Setup_AutoWallpaperAligned - регресс багов 0010/0013/0015:
// подложкой служат обои рабочего стола, они раскладываются по экрану
// тем же стилем, что и в окружении, а окно показывает свой участок
// фона (а не весь wallpaper, ужатый в окно); снимок экрана не делается.
func Test_Setup_AutoWallpaperAligned(t *testing.T) {
	setupEnv(t)
	stubDesktopWallpaper(t, image.NewRGBA(image.Rect(0, 0, 64, 48)))
	stubDesktopStyle(t, fyneterm.DesktopScaled)

	app, err := Setup([]string{"--opacity", "0.5"})
	require.NoError(t, err)
	// CT-0037: поиск обоев и декодирование - в фоновом preload.
	require.Nil(t, app.Wallpaper)
	require.Equal(t, "desktop", app.WallpaperSetting)

	img, mode, style, src, err := ResolveWallpaper(app.WallpaperSetting)
	require.NoError(t, err)
	require.NotNil(t, img)
	require.Equal(t, fyneterm.WallpaperDesktop, mode,
		"обои рабочего стола выравниваются по экрану")
	require.Equal(t, fyneterm.DesktopScaled, style,
		"стиль раскладки берётся из настроек окружения")
	require.True(t, src != "")

	term, err := vt.New(80, 25)
	require.NoError(t, err)
	wcfg := app.Config.WidgetConfig(term)
	// Так же, как preload в cmd/cterm/main.go.
	wcfg.Wallpaper = img
	wcfg.WallpaperMode = mode
	wcfg.WallpaperStyle = style
	require.Equal(t, fyneterm.WallpaperDesktop, wcfg.WallpaperMode)
	require.Equal(t, fyneterm.DesktopScaled, wcfg.WallpaperStyle)
}

// Test_Setup_AutoWallpaperStyleFallback - неизвестный стиль раскладки
// обоев не мешает запуску: подложка раскладывается «заполнить экран».
func Test_Setup_AutoWallpaperStyleFallback(t *testing.T) {
	setupEnv(t)
	stubDesktopWallpaper(t, image.NewRGBA(image.Rect(0, 0, 64, 48)))
	stubDesktopStyle(t, fyneterm.DesktopZoomed)

	app, err := Setup([]string{"--opacity", "0.5"})
	require.NoError(t, err)
	// CT-0037: стиль определяется при фоновой загрузке подложки.
	_, _, style, _, err := ResolveWallpaper(app.WallpaperSetting)
	require.NoError(t, err)
	require.Equal(t, fyneterm.DesktopZoomed, style)
}

// Test_Setup_FileWallpaperFill - подложка из файла масштабируется
// (заполняет окно), а не вырезается: файл не связан с фоном рабочего
// стола и может быть любого размера.
func Test_Setup_FileWallpaperFill(t *testing.T) {
	setupEnv(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "wall.png")
	f, err := os.Create(path)
	require.NoError(t, err)
	img := image.NewRGBA(image.Rect(0, 0, 32, 24))
	require.NoError(t, png.Encode(f, img))
	require.NoError(t, f.Close())
	t.Setenv("XDG_CONFIG_HOME", dir)

	app, err := Setup([]string{"--wallpaper", path, "--opacity", "0.5"})
	require.NoError(t, err)
	require.NotNil(t, app.Wallpaper)
	require.Equal(t, fyneterm.WallpaperFill, app.WallpaperMode,
		"подложка из файла масштабируется, а не вырезается")

	// Явный режим screen даёт снимок экрана: он уже в пикселях экрана
	// и вырезается по положению окна.
	// Режим screen: снимок делает фоновый preload (CT-0037), поэтому
	// проверяем тот же путь, которым он пользуется.
	stubDesktop(t, image.NewRGBA(image.Rect(0, 0, 8, 8)), nil)
	app, err = Setup([]string{"--wallpaper", "screen", "--opacity", "0.5"})
	require.NoError(t, err)
	require.Nil(t, app.Wallpaper)
	_, mode, _, _, err := ResolveWallpaper("screen")
	require.NoError(t, err)
	require.Equal(t, fyneterm.WallpaperPixels, mode)
}

// Test_Setup_FileConfigWithoutCLI - регресс: окно настроек редактирует
// конфигурацию ИЗ ФАЙЛА, поэтому значения командной строки (-e, -g)
// не должны попадать в файл при нажатии Apply (SPEC U2).
func Test_Setup_FileConfigWithoutCLI(t *testing.T) {
	setupEnv(t)
	app, err := Setup([]string{"-g", "90x30", "-e", "sh", "-c", "sleep 1"})
	require.NoError(t, err)

	require.Equal(t, 90, app.Config.Window.Width,
		"действующая конфигурация учитывает -g")
	require.Equal(t, 80, app.FileConfig.Window.Width,
		"файловая конфигурация - без -g: иначе Apply сохранит размер в файл")
	require.Equal(t, 0, len(app.FileConfig.Terminal.Command),
		"команда из -e не должна попасть в файл конфигурации")
	require.True(t, len(app.Config.Terminal.Command) > 0,
		"действующая конфигурация помнит команду из -e")
}

// Test_Setup_LogSection - регресс SPEC Q8/C2: секция log: из файла
// конфигурации задаёт журнал, а приоритет остаётся прежним -
// флаги -log-* > CTERM_LOG_* > файл > умолчания.
func Test_Setup_LogSection(t *testing.T) {
	setupEnv(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "cterm.yaml")
	require.NoError(t, os.WriteFile(path, []byte(
		"log:\n  level: debug\n  pipe: null\n"), 0o600))

	// Файл: уровень debug из секции log.
	app, err := Setup([]string{"-c", path})
	require.NoError(t, err)
	require.Equal(t, slog.LevelDebug, app.Log.GetLevel(),
		"уровень из секции log")

	// Окружение важнее файла.
	t.Setenv("CTERM_LOG_LEVEL", "warn")
	app, err = Setup([]string{"-c", path})
	require.NoError(t, err)
	require.Equal(t, slog.LevelWarn, app.Log.GetLevel(),
		"CTERM_LOG_LEVEL важнее файла")

	// Флаг важнее окружения и файла.
	app, err = Setup([]string{"-c", path, "-log-level", "error"})
	require.NoError(t, err)
	require.Equal(t, slog.LevelError, app.Log.GetLevel(),
		"-log-level важнее всего")
	// Пустая переменная - это «как задано» для xlog, поэтому снимаем её.
	require.NoError(t, os.Unsetenv("CTERM_LOG_LEVEL"))

	// -q/-v по-прежнему работают, но флаг -log-level важнее.
	app, err = Setup([]string{"-c", path, "--quiet"})
	require.NoError(t, err)
	require.Equal(t, slog.LevelError, app.Log.GetLevel(), "--quiet")
}

// Test_Setup_LogInvalid - битая секция log: ошибка конфигурации с
// указанием пути, а не тихий откат к умолчаниям (SPEC Q8, fail-closed).
func Test_Setup_LogInvalid(t *testing.T) {
	setupEnv(t)
	path := filepath.Join(t.TempDir(), "cterm.yaml")
	require.NoError(t, os.WriteFile(path, []byte(
		"log:\n  level: loud\n"), 0o600))

	_, err := Setup([]string{"-c", path})
	require.ErrorIs(t, err, ErrBadConfig)
	require.Contains(t, err.Error(), "log.level")
}

// Test_Setup_ThemeDir - тема из каталога --theme-dir разрешается (SPEC W6,
// C4): без каталога - ошибка «unknown theme», с каталогом - тема
// загружается и применяется к движку.
func Test_Setup_ThemeDir(t *testing.T) {
	setupEnv(t)
	dir := t.TempDir()
	themes := filepath.Join(dir, "themes")
	require.NoError(t, os.MkdirAll(themes, 0o700))
	themePath := filepath.Join(themes, "custom.yaml")
	// Тема должна быть полной: 8 normal + 8 bright (так её пишет
	// vt.MarshalTheme); цвета - структуры RGBA.
	th, ok := vt.BuiltinTheme("dark")
	require.True(t, ok)
	th.Name = "custom"
	th.Background = color.RGBA{R: 1, G: 2, B: 3, A: 0xff}
	th.Foreground = color.RGBA{R: 0xaa, G: 0xbb, B: 0xcc, A: 0xff}
	data, err := vt.MarshalTheme(th)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(themePath, data, 0o600))

	// Без --theme-dir тема не найдена: ошибка, а не тихий откат.
	_, err = Setup([]string{"--theme", "custom"})
	require.ErrorIs(t, err, ErrBadConfig)

	// С --theme-dir тема загружается.
	app, err := Setup([]string{"--theme", "custom", "--theme-dir", themes})
	require.NoError(t, err, "ошибка Setup: %v", err)
	require.Equal(t, themes, app.Config.Theme.Dir)
	require.Equal(t, uint8(0x01), app.Theme.Background.R)
	require.Equal(t, uint8(0xaa), app.Theme.Foreground.R)

	// Файл темы важнее каталога (--theme FILE).
	app, err = Setup([]string{"--theme", themePath})
	require.NoError(t, err)
	require.Equal(t, uint8(0x02), app.Theme.Background.G)
}

// Test_WallpaperPath - путь к обоине живёт в самом ключе window.wallpaper
// (баг 0056): WallpaperPath отдаёт его для режимов-слов пустую строку, а
// WallpaperExtensions перечисляет форматы, которые понимает загрузчик.
func Test_WallpaperPath(t *testing.T) {
	home, err := os.UserHomeDir()
	require.NoError(t, err)
	require.Equal(t, filepath.Join(home, "wall.png"),
		WallpaperPath("~/wall.png"), "«~» раскрывается")
	require.Equal(t, "/tmp/wall.JPG", WallpaperPath("/tmp/wall.JPG"))
	require.Equal(t, filepath.Join(home, "w.png"),
		WallpaperPath("  ~/w.png  "), "пробелы вокруг пути обрезаются")

	for _, mode := range []string{"", "none", "auto", "desktop", "screen",
		"snapshot", "file"} {
		require.Equal(t, "", WallpaperPath(mode),
			"режим %q - не путь к файлу", mode)
	}

	exts := WallpaperExtensions()
	for _, want := range []string{".png", ".jpg", ".jpeg", ".gif"} {
		require.Contains(t, exts, want, "расширение %q в списке", want)
	}
}

// Test_Setup_FontSizePriority - SPEC I10: действующий размер шрифта -
// состояние всех вкладок/плиток. Приоритет: --font-size/CTERM_FONT_SIZE >
// файл состояния > cterm.yaml font.size > умолчание.
func Test_Setup_FontSizePriority(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CTERM_STATE", filepath.Join(dir, "window.yaml"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "cfg"))
	t.Setenv("CTERM_CONFIG", "")
	t.Setenv("CTERM_FONT_SIZE", "")

	st := WindowState{Width: 80, Height: 25}
	st.SetFontSize(20)
	require.NoError(t, SaveState(filepath.Join(dir, "window.yaml"), st))

	// Состояние важнее конфигурации.
	app, err := Setup([]string{})
	require.NoError(t, err)
	require.Equal(t, 20.0, app.Config.Font.Size,
		"размер шрифта берётся из файла состояния")

	// Флаг --font-size важнее состояния.
	app, err = Setup([]string{"--font-size", "15"})
	require.NoError(t, err)
	require.Equal(t, 15.0, app.Config.Font.Size,
		"флаг --font-size важнее состояния")

	// Переменная окружения тоже важнее состояния.
	t.Setenv("CTERM_FONT_SIZE", "17")
	app, err = Setup([]string{})
	require.NoError(t, err)
	require.Equal(t, 17.0, app.Config.Font.Size,
		"CTERM_FONT_SIZE важнее состояния")
}

// Test_Setup_KeepsWallpaperSettingAtOpaque - при opacity=1 подложка НЕ
// загружается (фон - цвет темы), но исходное значение window.wallpaper
// сохраняется в App.WallpaperSetting: приложение заранее готовит фон в
// фоне, чтобы включение прозрачности не ждало масштаба/размытия обоев
// (0162 §5.5).
func Test_Setup_KeepsWallpaperSettingAtOpaque(t *testing.T) {
	setupEnv(t)
	path := stubDesktopWallpaper(t, image.NewRGBA(image.Rect(0, 0, 8, 8)))

	app, err := Setup([]string{"--opacity", "1", "--wallpaper", path})
	require.NoError(t, err)
	require.Equal(t, "none", app.Config.Window.Wallpaper,
		"при opacity=1 подложка не грузится")
	require.Nil(t, app.Wallpaper)
	require.Equal(t, path, app.WallpaperSetting,
		"исходное значение должно сохраниться для фоновой подготовки")
}

// captureStdout перехватывает вывод функции f в stdout.
func captureStdout(t *testing.T, f func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w
	f()
	require.NoError(t, w.Close())
	os.Stdout = old
	data, err := io.ReadAll(r)
	require.NoError(t, r.Close())
	require.NoError(t, err)
	return string(data)
}

// Test_PrintVersionEnglish - SPEC Q7: сведения о версии (--version),
// как и остальные тексты CLI, - английские (ASCII).
func Test_PrintVersionEnglish(t *testing.T) {
	out := captureStdout(t, PrintVersion)
	require.True(t, strings.HasPrefix(out, ProgName+" "+version.Version+"\n"),
		"первая строка должна быть \"%s %s\": %q", ProgName, version.Version, out)
	require.NotContains(t, out, "("+ProgName+")",
		"лишнее имя в скобках: %q", out)
	require.True(t, strings.Contains(out, "engine: pkg/vt"),
		"в выводе нет строки engine: %q", out)
	require.True(t, strings.Contains(out, "gui:"),
		"в выводе нет строки gui: %q", out)
	for _, r := range out {
		require.True(t, r < 128,
			"вывод --version содержит не-ASCII %q: %q", r, out)
	}
}

// EOF: "setup_test.go"
