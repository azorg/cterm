// File: "settings_test.go"

//go:build gui

package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/azorg/cterm"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
	"github.com/azorg/cterm/pkg/yconf"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// testSettingsApp создаёт окружение для окна настроек: приложение cterm с
// файлом конфигурации, терминал и виджет.
func testSettingsApp(t *testing.T) (*cterm.App, *fyneterm.Terminal, string) {
	t.Helper()
	app := test.NewApp()
	t.Cleanup(app.Quit)

	dir := t.TempDir()
	// Изоляция: окно настроек при «Применить»/«ОК» пишет правки цветов в
	// ФАЙЛ ТЕМЫ (persistThemeDraft), а каталог тем по умолчанию -
	// пользовательский. Без этого тесты загрязняли реальный
	// ~/.config/cterm/themes/dark.yaml и ломали друг друга (баг 0137).
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, ".config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, ".state"))
	cfgPath := filepath.Join(dir, "cterm.yaml")
	require.NoError(t, os.WriteFile(cfgPath, []byte(
		"window:\n  width: 80\n  height: 25\nfont:\n  size: 14.0\n"+
			"  family: Terminus (TTF)\n"), 0o600))

	cfg := cterm.DefaultConfig()
	term, err := vt.New(80, 25)
	require.NoError(t, err)
	w, err := fyneterm.NewTerminal(fyneterm.Config{Terminal: term})
	require.NoError(t, err)

	st := &cterm.App{
		Config:     cfg,
		FileConfig: cfg,
		ConfigPath: cfgPath,
		StatePath:  filepath.Join(dir, "window.yaml"),
	}
	return st, w, cfgPath
}

// Test_SettingsWindow_Tabs - окно строится из описаний настроек: вкладки
// соответствуют группам с настройками + всегда есть «Цвета» (редактор
// темы); повторное открытие поднимает то же окно (SPEC U2).
func Test_SettingsWindow_Tabs(t *testing.T) {
	st, w, _ := testSettingsApp(t)
	win := showSettingsWindow(st, w, nil)
	t.Cleanup(func() {
		if openSettings != nil {
			win.Close()
		}
		openSettings = nil
	})

	sw := openSettings
	require.NotNil(t, sw)
	require.True(t, len(sw.tabNames) >= 3,
		"ожидались вкладки, получено %v", sw.tabNames)

	have := make(map[string]bool)
	for _, name := range sw.tabNames {
		have[name] = true
	}
	for _, want := range []string{string(cterm.GroupGeneral),
		string(cterm.GroupAppearance), string(cterm.GroupColors),
		string(cterm.GroupKeyboard), string(cterm.GroupTabs),
		string(cterm.GroupState), string(cterm.GroupCompatibility)} {
		require.True(t, have[want], "нет вкладки %q (есть %v)", want, sw.tabNames)
	}
	// Вкладок без элементов быть не должно (SPEC C7): каждая построенная
	// вкладка либо из Settings, либо редактор темы.
	for _, name := range sw.tabNames {
		if name == string(cterm.GroupColors) {
			continue
		}
		require.True(t, len(cterm.SettingsByGroup(cterm.SettingsGroup(name))) > 0,
			"вкладка %q пуста", name)
	}

	// Повторный вызов возвращает то же окно (одно на приложение).
	again := showSettingsWindow(st, w, nil)
	require.Equal(t, win, again)
}

// Test_SettingsWindow_ApplyAndCancel - Apply пишет cterm.yaml (через
// yconf.Rewrite, сохраняя комментарии), Cancel откатывает изменения и не
// трогает файл (SPEC U2 п.9).
func Test_SettingsWindow_ApplyAndCancel(t *testing.T) {
	st, w, cfgPath := testSettingsApp(t)
	win := showSettingsWindow(st, w, nil)
	t.Cleanup(func() {
		if openSettings != nil {
			win.Close()
		}
		openSettings = nil
	})
	sw := openSettings

	// Правка «в форме»: размер шрифта 14 -> 16.
	sw.setValue("font.size", "16")
	require.Equal(t, float64(16), sw.cfg.Font.Size)
	sw.save(false)
	data, err := os.ReadFile(cfgPath)
	require.NoError(t, err)
	require.Contains(t, string(data), "size: 16",
		"Apply должен записать новое значение: %s", data)
	require.Contains(t, string(data), "width: 80",
		"остальные ключи сохраняются")

	// Cancel после правки: файл не меняется, значение откатывается.
	sw.setValue("font.size", "22")
	require.Equal(t, float64(22), sw.cfg.Font.Size)
	sw.cfg = settingsBase(sw.state)
	sw.refresh()
	require.Equal(t, float64(16), sw.cfg.Font.Size,
		"Cancel возвращает сохранённое значение")
	data, err = os.ReadFile(cfgPath)
	require.NoError(t, err)
	require.NotContains(t, string(data), "size: 22")
}

// Test_SettingsWindow_InvalidValue - невалидное значение не применяется и
// не пишется в файл (fail-closed, SPEC U2 п.9).
func Test_SettingsWindow_InvalidValue(t *testing.T) {
	st, w, cfgPath := testSettingsApp(t)
	win := showSettingsWindow(st, w, nil)
	t.Cleanup(func() {
		if openSettings != nil {
			win.Close()
		}
		openSettings = nil
	})
	sw := openSettings
	before, err := os.ReadFile(cfgPath)
	require.NoError(t, err)

	sw.setValue("font.size", "999")
	sw.save(false)
	require.True(t, len(sw.status.Text) > 0, "ожидалось сообщение об ошибке")
	after, err := os.ReadFile(cfgPath)
	require.NoError(t, err)
	require.Equal(t, string(before), string(after),
		"невалидное значение не должно попасть в файл")
}

// Test_SettingsWindow_ThemeSave - «Save theme» пишет файл темы и выбирает
// её в конфигурации (SPEC U2 п.5).
func Test_SettingsWindow_ThemeSave(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	st, w, _ := testSettingsApp(t)
	// testSettingsApp задаёт свой XDG_CONFIG_HOME (изоляция тестов), поэтому
	// путь темы берём у пакета, а не собираем из dir.
	dir = cterm.ThemeDir()
	win := showSettingsWindow(st, w, nil)
	t.Cleanup(func() {
		if openSettings != nil {
			win.Close()
		}
		openSettings = nil
	})
	sw := openSettings
	selectGroup(t, sw, cterm.GroupColors)
	sw.themeName.SetText("unit-theme")
	sw.theme.Background = color.RGBA{R: 1, G: 2, B: 3, A: 0xff}
	sw.saveTheme()
	require.Equal(t, "unit-theme", sw.cfg.Theme.Name)

	path := filepath.Join(dir, "unit-theme.yaml")
	_, err := os.Stat(path)
	require.NoError(t, err, "файл темы должен быть создан: %s", path)
}

// Test_SettingsWindow_BackgroundFile - «Background» (window.wallpaper):
// подложка псевдопрозрачности применяется по «Применить»/«ОК», без
// перезапуска (баг 0146); window.wallpaper=none её выключает, а
// недоступный файл - предупреждение, а не ошибка применения настроек.
func Test_SettingsWindow_BackgroundFile(t *testing.T) {
	st, w, _ := testSettingsApp(t)
	win := showSettingsWindow(st, w, testApply(w))
	t.Cleanup(func() {
		if openSettings != nil {
			win.Close()
		}
		openSettings = nil
	})
	sw := openSettings
	require.NotNil(t, sw)

	// Небольшая картинка-обои.
	path := filepath.Join(t.TempDir(), "wall.png")
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.SetRGBA(x, y, color.RGBA{R: uint8(x * 60), A: 255})
		}
	}
	file, err := os.Create(path)
	require.NoError(t, err)
	require.NoError(t, png.Encode(file, img))
	require.NoError(t, file.Close())

	cfg := sw.cfg
	cfg.Window.Wallpaper = path
	cfg.Window.WallpaperBlur = 2
	cfg.Window.WallpaperDarken = 0.4

	require.False(t, w.HasWallpaper(), "до «Применить» подложки нет")
	require.NoError(t, applySettings(w, &cfg, nil))
	require.True(t, w.HasWallpaper(), "подложка из файла применена")
	require.Equal(t, 2, w.Config().WallpaperBlur)
	require.Equal(t, 0.4, w.Config().WallpaperDarken)

	// window.wallpaper: none - подложка снимается на ходу.
	cfg.Window.Wallpaper = "none"
	require.NoError(t, applySettings(w, &cfg, nil))
	require.False(t, w.HasWallpaper(), "none выключает подложку")

	// Недоступный файл: предупреждение в журнал, настройки применяются.
	cfg.Window.Wallpaper = filepath.Join(t.TempDir(), "no-such.png")
	require.NoError(t, applySettings(w, &cfg, nil))
	require.False(t, w.HasWallpaper())
}

// Test_FilePicker_Entries - диалог выбора подложки показывает каталоги и
// файлы картинок: скрытые имена и посторонние файлы в список не попадают,
// каталоги идут первыми, каждый список по алфавиту (баг 0056).
func Test_FilePicker_Entries(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "Pictures"), 0o700))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".hidden"), 0o700))
	for _, name := range []string{"b.png", "a.PNG", "c.jpeg", "note.txt",
		".secret.png"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name),
			[]byte("x"), 0o600))
	}

	items, err := pickerEntries(dir, cterm.WallpaperExtensions())
	require.NoError(t, err)
	names := make([]string, 0, len(items))
	for _, it := range items {
		names = append(names, it.name)
		if it.name == "Pictures" {
			require.True(t, it.dir, "каталог помечен как каталог")
		}
	}
	require.Equal(t, []string{"Pictures", "a.PNG", "b.png", "c.jpeg"},
		names, "подкаталоги первыми, файлы по расширению, скрытые - нет")

	// Нечитаемый каталог - ошибка, а не пустой список.
	_, err = pickerEntries(filepath.Join(dir, "no-such"), nil)
	require.Error(t, err)

	require.True(t, pickerMatchExt("wall.JPG", cterm.WallpaperExtensions()),
		"расширение сравнивается без учёта регистра")
	require.False(t, pickerMatchExt("wall.txt", cterm.WallpaperExtensions()))
	require.False(t, pickerMatchExt("noext", cterm.WallpaperExtensions()))
}

// Test_FilePicker_Dialog - диалог выбора файла: стартовый каталог берётся
// из текущей подложки, «OK» с каталогом переходит в него, «OK» с файлом
// возвращает путь, с несуществующим путём - сообщение (баг 0056).
func Test_FilePicker_Dialog(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("picker")
	t.Cleanup(win.Close)

	dir := t.TempDir()
	img := filepath.Join(dir, "wall.png")
	require.NoError(t, os.WriteFile(img, []byte("x"), 0o600))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "sub"), 0o700))

	require.Nil(t, showFilePicker(nil, "x", dir, nil, nil, nil),
		"без окна диалог не создаётся")

	// Стартовый каталог - каталог текущего файла подложки.
	require.Equal(t, dir, pickerStartDir(img))
	require.Equal(t, img, cterm.WallpaperPath(img))

	var chosen string
	cancelled := false
	pop := showFilePicker(win, "Choose a background image", dir,
		cterm.WallpaperExtensions(), func(p string) { chosen = p }, func() {
			cancelled = true
		})
	require.NotNil(t, pop)
	t.Cleanup(func() { openFilePicker = nil })
	p := openFilePicker
	require.NotNil(t, p, "диалог зарегистрирован")
	require.Equal(t, dir, p.dir, "список показывает стартовый каталог")
	require.Equal(t, dir, p.path.Text)

	// «OK» с каталогом - переход в каталог, файл не выбран.
	p.path.SetText(filepath.Join(dir, "sub"))
	p.accept()
	require.Equal(t, filepath.Join(dir, "sub"), p.dir)
	require.Equal(t, "", chosen, "каталог файлом не считается")
	require.Equal(t, filepath.Join(dir, "sub"), p.path.Text)

	// Несуществующий путь - сообщение в диалоге, файл не выбран.
	p.path.SetText(filepath.Join(dir, "no-such.png"))
	p.accept()
	require.Equal(t, "", chosen)
	require.Equal(t, lang.L("No such file"), p.status.Text)

	// Файл: «OK» отдаёт путь вызывающему.
	p.path.SetText(img)
	p.accept()
	require.Equal(t, img, chosen)
	require.False(t, cancelled)
}

// Test_SettingsWindow_WallpaperChooseFile - регресс бага 0056: подложку из
// файла выбирают диалогом, а не правкой YAML руками. Кнопка «Choose…» и
// выбор «file» без пути открывают диалог, выбранный путь попадает в
// рабочую конфигурацию, «Apply» пишет его в cterm.yaml, а отказ в диалоге
// оставляет прежний режим.
func Test_SettingsWindow_WallpaperChooseFile(t *testing.T) {
	st, w, cfgPath := testSettingsApp(t)
	win := showSettingsWindow(st, w, testApply(w))
	t.Cleanup(func() {
		win.Close()
		openSettings = nil
		openFilePicker = nil
	})
	sw := openSettings
	require.NotNil(t, sw)
	selectGroup(t, sw, cterm.GroupAppearance)

	row, ok := sw.rows["window.wallpaper"]
	require.True(t, ok)
	sel, ok := row.obj.(*widget.Select)
	require.True(t, ok, "ожидался выпадающий список режимов")
	require.True(t, row.sync != nil, "у строки «Фон» есть поле пути")
	require.NotNil(t, sw.wallpaper, "состояние строки «Фон»")
	require.Equal(t, "desktop", sel.Selected,
		"по умолчанию - обои рабочего стола (desktop)")

	// Выбор «file» без пути открывает диалог: без файла режим не
	// включается, и раньше приходилось править cterm.yaml руками.
	sel.SetSelected("file")
	p := openFilePicker
	require.NotNil(t, p, "выбор «file» без пути открывает диалог выбора")
	require.Equal(t, pickerStartDir("desktop"), p.dir, "стартовый каталог")

	// Отказ: список режимов возвращается к сохранённому значению.
	p.refuse()
	require.Nil(t, openFilePicker)
	require.Equal(t, "desktop", sel.Selected, "отказ не меняет режим")
	require.Equal(t, "desktop", sw.cfg.Window.Wallpaper)
	require.Equal(t, "", sw.wallpaper.path.Text, "путь не записан")

	// Кнопка «Choose…» открывает диалог при любом режиме.
	require.NotNil(t, sw.wallpaper.chooseFile())
	p = openFilePicker
	require.NotNil(t, p)

	// Выбор файла: путь в конфигурации, список показывает «file».
	dir := t.TempDir()
	img := filepath.Join(dir, "wall.png")
	writePNG(t, img)
	p.path.SetText(img)
	p.accept()
	require.Nil(t, openFilePicker, "диалог закрыт после выбора")
	require.Equal(t, img, sw.cfg.Window.Wallpaper,
		"путь выбранного файла попал в конфигурацию")
	require.Equal(t, img, sw.wallpaper.path.Text,
		"поле пути показывает выбранный файл")
	require.Equal(t, "file", sel.Selected)
	require.Equal(t, "", sw.errors["window.wallpaper"],
		"ошибки применения нет: %v", sw.errors)

	// «Применить» пишет путь в cterm.yaml и применяет подложку.
	sw.save(false)
	data, err := os.ReadFile(cfgPath)
	require.NoError(t, err)
	require.Contains(t, string(data), "wallpaper: "+img,
		"путь к подложке сохранён в cterm.yaml: %s", data)
	require.True(t, w.HasWallpaper(), "подложка из файла применена")

	// Смена режима сбрасывает путь в поле.
	sel.SetSelected("desktop")
	require.Equal(t, "desktop", sw.cfg.Window.Wallpaper)
	require.Equal(t, "", sw.wallpaper.path.Text)

	// Путь можно набрать и руками: поле пути - тот же ключ.
	sw.wallpaper.path.SetText(img)
	require.Equal(t, img, sw.cfg.Window.Wallpaper)
	require.Equal(t, "file", sel.Selected, "ручной путь включает «file»")
}

// writePNG создаёт маленькую картинку-подложку.
func writePNG(t *testing.T, path string) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.SetRGBA(x, y, color.RGBA{R: uint8(x * 60), A: 255})
		}
	}
	file, err := os.Create(path)
	require.NoError(t, err)
	require.NoError(t, png.Encode(file, img))
	require.NoError(t, file.Close())
}

// buttonProbe - строка МАТРИЦЫ ПРОВЕРОК КНОПОК окна настроек (SPEC U2
// «КОНТРАКТ КНОПОК».
//
// Одна проба на вкладку: ключ этой вкладки, новое значение (вводится в
// форму), ожидаемое наблюдаемое значение после применения и способ его
// прочитать. Проверки гоняются по всем четырём кнопкам: «Применить»,
// «ОК», «Отмена», «Сброс».
type buttonProbe struct {
	group cterm.SettingsGroup
	// key - ключ настройки этой вкладки.
	key string
	// value - значение, которое вводится в форму (не умолчание).
	value string
	// want - наблюдаемое значение после применения ("Применить"/"ОК").
	want string
	// applied читает наблюдаемое значение: виджет терминала там, где
	// настройка применяется к нему, иначе действующую конфигурацию.
	applied func(*cterm.App, *fyneterm.Terminal) string
	// state - настройка живёт в файле состояния окна (window.yaml), в
	// cterm.yaml её нет: запись в файл конфигурации не проверяется.
	state bool
}

// buttonProbes возвращает строки матрицы (по одной на вкладку со
// настройками). Новая вкладка без строки - падающий тест
// Test_SettingsWindow_ButtonsMatrix_CoversTabs.
func buttonProbes() []buttonProbe {
	return []buttonProbe{
		{
			// «Общие»: звонок - режим BEL, применяется к виджету.
			group: cterm.GroupGeneral, key: "terminal.bell",
			value: "audible", want: "audible",
			applied: func(_ *cterm.App, w *fyneterm.Terminal) string {
				return w.Config().BellMode.String()
			},
		},
		{
			// «Общие»: форма курсора применяется к виджету (SPEC W4).
			group: cterm.GroupGeneral, key: "terminal.cursor-style",
			value: "negative", want: "negative",
			applied: func(_ *cterm.App, w *fyneterm.Terminal) string {
				return w.CursorStyleSetting().String()
			},
		},
		{
			// «Внешний вид»: размер шрифта виден в конфигурации виджета.
			group: cterm.GroupAppearance, key: "font.size",
			value: "20", want: "20",
			applied: func(_ *cterm.App, w *fyneterm.Terminal) string {
				return strconv.FormatFloat(w.Config().Font.Size, 'f', -1, 64)
			},
		},
		{
			// «Раскладка»: режим плиток виден в конфигурации приложения.
			group: cterm.GroupLayout, key: "layout.mode",
			value: "tiles", want: "tiles",
			applied: func(st *cterm.App, _ *fyneterm.Terminal) string {
				return st.Config.Layout.Mode
			},
		},
		{
			// «Клавиатура»: привязка попадает в действующую конфигурацию
			// (в реестр действий её ставит приложение, SPEC U2 п.7).
			group: cterm.GroupKeyboard, key: "keybindings.copy",
			value: "Ctrl+Shift+Y", want: "Ctrl+Shift+Y",
			applied: func(st *cterm.App, _ *fyneterm.Terminal) string {
				return strings.Join(st.Config.Keybindings.Copy, " ")
			},
		},
		{
			// «Вкладки»: компактный режим (панель настраивает приложение).
			group: cterm.GroupTabs, key: "tabs.compact",
			value: "true", want: "true",
			applied: func(st *cterm.App, _ *fyneterm.Terminal) string {
				return strconv.FormatBool(st.Config.Tabs.CompactMode())
			},
		},
		{
			// «Состояние»: прозрачность живёт в window.yaml, но в
			// интерфейсе применяется сразу (в cterm.yaml её нет).
			group: cterm.GroupState, key: "state.transparency",
			value: "30", want: "0.7", state: true,
			applied: func(_ *cterm.App, w *fyneterm.Terminal) string {
				return strconv.FormatFloat(w.Opacity(), 'f', -1, 64)
			},
		},
		{
			// «Совместимость»: OSC 52 - политика deny|ask|allow.
			group: cterm.GroupCompatibility, key: "terminal.osc52",
			value: "ask", want: "ask",
			applied: func(_ *cterm.App, w *fyneterm.Terminal) string {
				return w.Config().OSC52Policy
			},
		},
		{
			// «Дополнительно»: уровень журнала применяется на ходу.
			group: cterm.GroupAdvanced, key: "log.level",
			value: "debug", want: "debug",
			applied: func(st *cterm.App, _ *fyneterm.Terminal) string {
				return st.Config.Log.Level
			},
		},
	}
}

// buttonCase открывает окно настроек для одной проверки матрицы.
func buttonCase(t *testing.T) (*cterm.App, *fyneterm.Terminal, string,
	*settingsWindow) {

	t.Helper()
	st, w, cfgPath := testSettingsApp(t)
	showSettingsWindow(st, w, testApply(w))
	// «ОК» и «Отмена» закрывают окно сами: закрывать повторно нельзя
	// (драйвер fyne test паникует на повторном Close окна).
	t.Cleanup(func() {
		if openSettings != nil {
			openSettings.win.Close()
			openSettings = nil
		}
		openFilePicker = nil
	})
	sw := openSettings
	require.NotNil(t, sw)
	return st, w, cfgPath, sw
}

// settingByKey возвращает описание настройки по ключу.
func settingByKey(t *testing.T, key string) cterm.Setting {
	t.Helper()
	for _, s := range cterm.Settings() {
		if s.Key == key {
			return s
		}
	}
	t.Fatalf("настройка %q не найдена", key)
	return cterm.Setting{}
}

// draft прочитана из формы: значение настройки в рабочей копии.
func draft(t *testing.T, sw *settingsWindow, key string) string {
	t.Helper()
	s := settingByKey(t, key)
	return s.Value(&sw.cfg)
}

// defaultDraft - значение настройки по умолчанию (как после «Сброса»).
func defaultDraft(t *testing.T, key string) string {
	t.Helper()
	def := cterm.DefaultConfig()
	s := settingByKey(t, key)
	return s.Value(&def)
}

// observed - наблюдаемое значение после применения.
func observed(p buttonProbe, st *cterm.App,
	w *fyneterm.Terminal) string {

	return p.applied(st, w)
}

// Test_SettingsWindow_ButtonsMatrix - МАТРИЦА ПРОВЕРОК КНОПОК (SPEC U2
// «КОНТРАКТ КНОПОК», UI-TESTING.txt п.7): для КАЖДОЙ вкладки окна
// настроек проверяются все четыре кнопки.
//
//	«Применить» - применить (файл + интерфейс), окно оставить открытым;
//	«ОК»        - применить (файл + интерфейс) и закрыть окно;
//	«Отмена»    - закрыть, НЕ применяя: файл и интерфейс не меняются;
//	«Сброс»     - умолчания ТОЛЬКО текущей вкладки, без записи.
func Test_SettingsWindow_ButtonsMatrix(t *testing.T) {
	probes := buttonProbes()
	for i := range probes {
		p := probes[i]
		t.Run("Apply/"+p.key, func(t *testing.T) {
			st, w, cfgPath, sw := buttonCase(t)
			before := observed(p, st, w)
			beforeFile := readFile(t, cfgPath)
			require.NoError(t, setSetting(t, sw, p.key, p.value))
			require.Equal(t, p.value, draft(t, sw, p.key),
				"правка формы попала в рабочую конфигурацию")
			require.Equal(t, before, observed(p, st, w),
				"до «Применить» интерфейс не меняется")

			sw.save(false)
			require.Equal(t, p.want, observed(p, st, w),
				"«Применить» обновил интерфейс")
			require.NotNil(t, openSettings, "«Применить» окно не закрывает")
			if p.state {
				// window.opacity в cterm.yaml не сериализуется
				// (yaml:"-"): прозрачность живёт в файле состояния.
				require.NotContains(t, readFile(t, cfgPath),
					"opacity: "+p.want,
					"настройки состояния в cterm.yaml не пишутся")
			} else {
				text := readFile(t, cfgPath)
				require.NotEqual(t, beforeFile, text,
					"«Применить» записал конфигурацию")
				require.Contains(t, text, p.value,
					"в конфигурации ожидалось %q: %s", p.value, text)
			}
		})

		t.Run("OK/"+p.key, func(t *testing.T) {
			st, w, cfgPath, sw := buttonCase(t)
			require.NoError(t, setSetting(t, sw, p.key, p.value))
			require.NotEqual(t, p.want, observed(p, st, w),
				"до «ОК» интерфейс не меняется")

			sw.save(true)
			require.Equal(t, p.want, observed(p, st, w),
				"«ОК» применил настройки")
			require.Nil(t, openSettings, "«ОК» закрыл окно")
			if !p.state {
				require.Contains(t, readFile(t, cfgPath), p.value,
					"«ОК» записал конфигурацию")
			} else {
				require.NotContains(t, readFile(t, cfgPath),
					"opacity: "+p.want,
					"настройки состояния в cterm.yaml не пишутся")
			}
		})

		t.Run("Cancel/"+p.key, func(t *testing.T) {
			st, w, cfgPath, sw := buttonCase(t)
			before := observed(p, st, w)
			beforeFile := readFile(t, cfgPath)
			require.NoError(t, setSetting(t, sw, p.key, p.value))

			sw.cancel()
			require.Nil(t, openSettings, "«Отмена» закрыла окно")
			require.Equal(t, before, observed(p, st, w),
				"«Отмена» не применяет настройки к интерфейсу")
			require.Equal(t, beforeFile, readFile(t, cfgPath),
				"«Отмена» не пишет конфигурацию")

			// Следующее открытие показывает состояние до отказа.
			win := showSettingsWindow(st, w, testApply(w))
			t.Cleanup(func() {
				// Окно могло закрыться само (Esc/Enter): повторный
				// Close в тестовом драйвере Fyne паникует.
				if openSettings != nil {
					win.Close()
				}
				openSettings = nil
			})
			sw2 := openSettings
			require.NotNil(t, sw2)
			require.Equal(t, defaultDraft(t, p.key), draft(t, sw2, p.key),
				"отменённая правка не осталась в форме")
		})

		t.Run("Reset/"+p.key, func(t *testing.T) {
			st, w, cfgPath, sw := buttonCase(t)
			// Вторая вкладка для проверки «чужих» настроек: состояние
			// в cterm.yaml не пишется, поэтому берём обычную настройку.
			other := probes[0]
			for _, q := range probes {
				if q.group != p.group && !q.state {
					other = q
					break
				}
			}
			require.NotEqual(t, p.group, other.group,
				"для проверки «Сброса» нужна вкладка того же окна")

			before := observed(p, st, w)
			beforeOther := observed(other, st, w)
			beforeFile := readFile(t, cfgPath)

			require.NoError(t, setSetting(t, sw, p.key, p.value))
			require.NoError(t, setSetting(t, sw, other.key, other.value))
			selectGroup(t, sw, p.group)
			sw.reset()

			require.Equal(t, defaultDraft(t, p.key), draft(t, sw, p.key),
				"«Сброс» вернул умолчания этой вкладки")
			require.Equal(t, other.value, draft(t, sw, other.key),
				"«Сброс» не трогает другие вкладки")
			require.Equal(t, before, observed(p, st, w),
				"«Сброс» не применяет умолчания к интерфейсу")
			require.Equal(t, beforeOther, observed(other, st, w),
				"«Сброс» не применяет настройки к интерфейсу")
			require.Equal(t, beforeFile, readFile(t, cfgPath),
				"«Сброс» не пишет конфигурацию")

			// Дальше - обычное применение: в файл уходят значения
			// всех вкладок (умолчания текущей и правка чужой).
			sw.save(false)
			text := readFile(t, cfgPath)
			require.Contains(t, text, other.value,
				"«Применить» записал и другие вкладки")
			if !p.state {
				require.Contains(t, text, defaultDraft(t, p.key),
					"«Применить» записал умолчания вкладки")
			}
		})
	}
}

// Test_SettingsWindow_ButtonsMatrix_CoversTabs - каждая вкладка со
// настройками обязана быть в матрице: новая вкладка без строки - падение,
// иначе её кнопки остаются непроверенными (SPEC U2).
func Test_SettingsWindow_ButtonsMatrix_CoversTabs(t *testing.T) {
	probes := buttonProbes()
	covered := make(map[cterm.SettingsGroup]bool)
	for _, p := range probes {
		covered[p.group] = true
		// Ключ пробы обязан принадлежать своей вкладке.
		var found bool
		for _, s := range cterm.SettingsByGroup(p.group) {
			if s.Key == p.key {
				found = true
				require.False(t, s.State != p.state,
					"проба %q: state=%v, у настройки %v",
					p.key, p.state, s.State)
			}
		}
		require.True(t, found, "проба %q: нет такой настройки на вкладке %q",
			p.key, p.group)
	}
	for _, g := range cterm.SettingsGroups() {
		if len(cterm.SettingsByGroup(g)) == 0 {
			continue // «Цвета» - редактор темы, проверяется отдельно
		}
		require.True(t, covered[g],
			"в матрице кнопок нет вкладки %q (SPEC U2)", g)
	}
}

// Test_SettingsWindow_ResetColorsTab - «Сброс» на вкладке «Цвета» (у неё
// нет ключей cterm.yaml) возвращает черновик темы к последней применённой
// и не пишет ни файл темы, ни cterm.yaml (SPEC U2 п.1 контракта).
func Test_SettingsWindow_ResetColorsTab(t *testing.T) {
	_, w, cfgPath, sw := buttonCase(t)
	selectGroup(t, sw, cterm.GroupColors)
	beforeFile := readFile(t, cfgPath)
	base := sw.themeBase.Background

	sw.theme.Background = color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff}
	sw.refreshTheme()
	require.NotEqual(t, base, sw.theme.Background, "черновик изменён")

	sw.reset()
	require.Equal(t, base, sw.theme.Background,
		"«Сброс» вернул цвет к последней применённой теме")
	require.Equal(t, beforeFile, readFile(t, cfgPath),
		"«Сброс» не пишет конфигурацию")
	require.Equal(t, base, w.Terminal().Theme().Background,
		"«Сброс» не применяет тему к интерфейсу")
}

// readFile читает файл или возвращает "" для отсутствующего: тесты
// сравнивают содержимое до и после нажатия кнопки.
func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(data)
}

// Test_Settings_FontRows_NoDuplicates - замечание пользователя
// 2026.11.21: на вкладке «Внешний вид» НЕТ отдельных строк font.size и
// font.style - они помечены Hidden и редактируются только в диалоге
// шрифта; выпадающего списка семейств в строке тоже нет (сводка +
// кнопка «Choose…»). Иначе поля дублировались на форме и в диалоге.
func Test_Settings_FontRows_NoDuplicates(t *testing.T) {
	st, w, _ := testSettingsApp(t)
	win := showSettingsWindow(st, w, nil)
	t.Cleanup(func() {
		if openSettings != nil {
			win.Close()
		}
		openSettings = nil
	})
	sw := openSettings

	// Строки создаются при построении вкладки.
	page := sw.page(cterm.GroupAppearance)
	var visible int
	for _, s := range cterm.SettingsByGroup(cterm.GroupAppearance) {
		switch s.Key {
		case "font.size", "font.style":
			require.True(t, s.Hidden,
				"%s: строка должна быть скрыта (редактируется в диалоге)",
				s.Key)
			// Ключ остаётся в Settings (YAML, --help), и строка
			// регистрируется, чтобы refresh/тесты работали.
			_, ok := sw.rows[s.Key]
			require.True(t, ok, "%s: строка не зарегистрирована", s.Key)
		default:
			require.False(t, s.Hidden, "%s: скрыта без причины", s.Key)
			visible++
		}
	}

	form, ok := page.(*widget.Form)
	require.True(t, ok, "вкладка «Внешний вид» - форма: %T", page)
	// В форме нет строк размера и начертания (их подписи не встречаются);
	// лишняя строка - «Файл фона» (поле пути подложки, SPEC W7).
	for _, it := range form.Items {
		require.NotEqual(t, lang.L("Font size (pt)"), it.Text,
			"дублирующая строка размера на форме")
		require.NotEqual(t, lang.L("Font style"), it.Text,
			"дублирующая строка начертания на форме")
	}
	require.Equal(t, visible+1, len(form.Items),
		"видимые строки + «Файл фона»")

	// Строка семейства - сводка и кнопка, без выпадающего списка.
	row, ok := sw.rows["font.family"]
	require.True(t, ok)
	if _, isSelect := row.obj.(*widget.Select); isSelect {
		t.Fatal("в строке семейства не должно быть выпадающего списка")
	}
	label, ok := row.obj.(*widget.Label)
	require.True(t, ok, "сводка шрифта - метка: %T", row.obj)
	require.Contains(t, label.Text, st.Config.Font.Family)
	require.Contains(t, label.Text, "pt")
}

// Test_Settings_FontDialog_SizeSample - регресс SPEC W2a: образец в
// диалоге шрифта меняет РАЗМЕР вместе с полем «Font size (pt)», а кнопки
// [+] [-] меняют размер на 1 pt в пределах ключа font.size (6..72).
// Раньше образец был Label: размер задавался темой, и 14/28 выглядели
// одинаково (замечание пользователя 2026.11.21).
func Test_Settings_FontDialog_SizeSample(t *testing.T) {
	st, w, _ := testSettingsApp(t)
	win := showSettingsWindow(st, w, nil)
	t.Cleanup(func() {
		if openSettings != nil {
			win.Close()
		}
		openSettings = nil
		openFontDialog = nil
	})
	sw := openSettings

	sw.showFontDialog()
	d := openFontDialog
	require.NotNil(t, d, "диалог шрифта открыт")
	require.NotNil(t, d.sample, "у диалога есть образец")
	require.Equal(t, sampleTextSize(sw.cfg.Font.Size), d.sample.TextSize,
		"образец нарисован текущим размером (с учётом масштаба UI)")

	// Образец - canvas.Text: только у него размер не зависит от темы.
	if _, ok := fyne.CanvasObject(d.sample).(*canvas.Text); !ok {
		t.Fatalf("образец должен быть canvas.Text, получено %T", d.sample)
	}

	// Ввод размера сразу меняет образец (до «ОК»).
	d.size.SetText("28")
	require.Equal(t, sampleTextSize(28), d.sample.TextSize,
		"размер образца следует за полем ввода")
	d.size.SetText("9.5")
	require.Equal(t, sampleTextSize(9.5), d.sample.TextSize)

	// Недописанное число образец не трогает.
	d.size.SetText("1e")
	require.Equal(t, sampleTextSize(9.5), d.sample.TextSize,
		"недописанный размер не ломает образец")

	// [+] и [-] - шаг 1 pt, значение видно и в поле, и в образце.
	d.size.SetText("20")
	d.step(1)
	require.Equal(t, "21", d.size.Text)
	require.Equal(t, sampleTextSize(21), d.sample.TextSize)
	d.step(-1)
	d.step(-1)
	require.Equal(t, "19", d.size.Text)
	// Кнопки [+]/[-] нажимаются так же, как шаг (регресс: кнопки были
	// узкими полосками и не попадали под мышь).
	require.NotNil(t, d.plus, "кнопка [+] есть")
	require.NotNil(t, d.minus, "кнопка [-] есть")
	test.Tap(d.plus)
	require.Equal(t, "20", d.size.Text)
	require.Equal(t, sampleTextSize(20), d.sample.TextSize)

	// Границы те же, что у ключа font.size: 6..72.
	d.size.SetText("72")
	d.step(1)
	require.Equal(t, "72", d.size.Text, "выше 72 не поднимается")
	require.Equal(t, float32(72), d.sample.TextSize)
	d.size.SetText("6")
	d.step(-1)
	require.Equal(t, "6", d.size.Text, "ниже 6 не опускается")

	// «ОК» пишет размер в рабочую конфигурацию и закрывает диалог.
	d.size.SetText("18")
	d.accept()
	require.Nil(t, openFontDialog, "диалог закрыт по «ОК»")
	require.Equal(t, 18.0, sw.cfg.Font.Size)
	require.Equal(t, "regular", sw.cfg.Font.Style)

	// «Отмена» ничего не меняет.
	sw.showFontDialog()
	d = openFontDialog
	require.NotNil(t, d)
	d.size.SetText("30")
	d.cancel()
	require.Nil(t, openFontDialog)
	require.Equal(t, 18.0, sw.cfg.Font.Size, "«Отмена» не меняет размер")
}

// Test_Settings_FontDialog_FamilySample - замечание пользователя
// 2026.11.21: при смене СЕМЕЙСТВА образец рисуется выбранным шрифтом
// (canvas.Text.FontSource), а не шрифтом темы; каждое имя в списке
// семейств тоже выводится своим начертанием.
func Test_Settings_FontDialog_FamilySample(t *testing.T) {
	st, w, _ := testSettingsApp(t)
	win := showSettingsWindow(st, w, nil)
	t.Cleanup(func() {
		if openSettings != nil {
			win.Close()
		}
		openSettings = nil
		openFontDialog = nil
		resetFontSources()
	})
	sw := openSettings
	require.NotNil(t, sw)

	// Нужен реальный шрифт второго семейства; без fontconfig тест
	// бессмысленен (в системе без fc-match образец останется темой).
	const family = "DejaVu Sans Mono"
	res := fontSourceFor(family)
	if res == nil {
		t.Skip("нет файла шрифта для", family)
	}

	sw.showFontDialog()
	d := openFontDialog
	require.NotNil(t, d)
	require.Contains(t, d.families, family)

	// Образец следует за семейством: свой ресурс шрифта.
	d.selectFamily(family)
	require.Equal(t, family, d.familyName)
	require.NotNil(t, d.sample.FontSource,
		"образец должен рисоваться выбранным шрифтом")
	require.Equal(t, fontSourceForStyle(family, d.style.Selected),
		d.sample.FontSource, "образец - выбранный шрифт и начертание")

	// Строка списка выводит имя СВОИМ шрифтом и подсвечена как выбранная.
	row := newFontFamilyRow()
	d.updateFamilyRow(row, family)
	text := fontFamilyRowText(t, row)
	require.Equal(t, family, text.Text)
	require.Equal(t, res, text.FontSource,
		"имя семейства в списке нарисовано своим шрифтом")
	bg := fontFamilyRowBG(t, row)
	require.NotEqual(t, color.Transparent, bg.FillColor,
		"выбранная строка подсвечена")

	// Смена семейства меняет шрифт образца.
	d.selectFamily("Terminus (TTF)")
	require.Equal(t, fontSourceForStyle("Terminus (TTF)", d.style.Selected),
		d.sample.FontSource,
		"смена семейства меняет шрифт образца")

	// «ОК» пишет выбранное семейство.
	d.selectFamily(family)
	d.accept()
	require.Equal(t, family, sw.cfg.Font.Family)
}

// fontFamilyRowText достаёт canvas.Text из строки списка семейств.
func fontFamilyRowText(t *testing.T, row fyne.CanvasObject) *canvas.Text {
	t.Helper()
	padded := row.(*fyne.Container).Objects[1].(*fyne.Container)
	return padded.Objects[0].(*canvas.Text)
}

// fontFamilyRowBG достаёт подложку строки списка семейств.
func fontFamilyRowBG(t *testing.T, row fyne.CanvasObject) *canvas.Rectangle {
	t.Helper()
	return row.(*fyne.Container).Objects[0].(*canvas.Rectangle)
}

// Test_Settings_FontStartDir проверяет приоритет каталогов шрифтов (баг 0250).
func Test_Settings_FontStartDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("LOCALAPPDATA", home)
	t.Setenv("WINDIR", home)
	linux := filepath.Join(home, ".fonts")
	system := filepath.Join(home, "Fonts")
	user := filepath.Join(home, "Microsoft", "Windows", "Fonts")
	for _, dir := range []string{linux, system, user} {
		require.NoError(t, os.MkdirAll(dir, 0o700))
	}
	require.Equal(t, linux, fontStartDir("", "linux"))
	require.Equal(t, user, fontStartDir("", "windows"))
	require.NoError(t, os.Remove(user))
	require.Equal(t, system, fontStartDir("", "windows"))
	require.Equal(t, home, fontStartDir(filepath.Join(home, "file.ttf"), "windows"))
}

// Test_Settings_FontFileRow - новая функция SPEC W2a: путь к файлу шрифта
// можно набрать руками И выбрать файловым диалогом (кнопка «Choose…»),
// путь фильтруется по расширениям cterm.FontFileExtensions.
func Test_Settings_FontFileRow(t *testing.T) {
	st, w, _ := testSettingsApp(t)
	win := showSettingsWindow(st, w, nil)
	t.Cleanup(func() {
		if openSettings != nil {
			win.Close()
		}
		openSettings = nil
		openFilePicker = nil
	})
	sw := openSettings
	selectGroup(t, sw, cterm.GroupAppearance)

	row, ok := sw.rows["font.file"]
	require.True(t, ok, "нет строки font.file")
	entry, ok := row.obj.(*widget.Entry)
	require.True(t, ok, "поле пути к файлу шрифта - ввод")
	require.NotNil(t, row.form, "у строки есть кнопка файлового диалога")
	require.NotEqual(t, fyne.CanvasObject(entry), row.form,
		"поле обёрнуто в строку с кнопкой")

	// Кнопка открывает диалог с расширениями шрифтов.
	sw.chooseFontFile()
	p := openFilePicker
	require.NotNil(t, p, "диалог выбора файла шрифта открыт")
	require.Equal(t, lang.L("Choose a font file"), p.title)
	require.Equal(t, cterm.FontFileExtensions(), p.exts)

	// Выбор файла: путь в поле и в рабочей конфигурации.
	dir := t.TempDir()
	fontPath := filepath.Join(dir, "MyFont.ttf")
	require.NoError(t, os.WriteFile(fontPath, []byte("not a real font"), 0o600))
	p.path.SetText(fontPath)
	p.accept()
	require.Nil(t, openFilePicker, "диалог закрыт после выбора")
	require.Equal(t, fontPath, entry.Text, "поле показывает выбранный файл")
	require.Equal(t, fontPath, sw.cfg.Font.File,
		"путь попал в рабочую конфигурацию")
	require.Equal(t, "", sw.errors["font.file"])

	// Набранный руками путь работает так же (без диалога).
	require.NoError(t, setSetting(t, sw, "font.file", "/tmp/typed.otf"))
	require.Equal(t, "/tmp/typed.otf", sw.cfg.Font.File)
}

// Test_FallbackState - регресс бага 0022: если окно уже уничтожено,
// сохраняется геометрия из трекера, а не прежняя из файла состояния.
func Test_FallbackState(t *testing.T) {
	prev := cterm.WindowState{Width: 70, Height: 20, X: 30, Y: 40,
		PositionKnown: true, Opacity: cterm.FloatPtr(0.7), FullScreen: true}
	got := fallbackState(prev, 100, 30, [2]int{300, 200}, true, 0.5)
	require.Equal(t, 100, got.Width, "размер берётся у трекера")
	require.Equal(t, 30, got.Height)
	require.Equal(t, 300, got.X)
	require.Equal(t, 200, got.Y)
	op, ok := got.OpacityValue()
	require.True(t, ok)
	require.Equal(t, 0.5, op)
	require.True(t, got.FullScreen, "остальное - из прежнего состояния")

	// Трекер без данных: размер/позиция из прежнего состояния.
	got = fallbackState(prev, 0, 0, [2]int{}, false, 0.7)
	require.Equal(t, prev.Width, got.Width)
	require.Equal(t, prev.X, got.X)
}

// Test_SettingsWindow_ThemeApply - регресс бага 0030: выбор темы в окне
// настроек должен немедленно менять оформление терминала (и в файл
// попадает имя темы, а не что-то ещё).
func Test_SettingsWindow_ThemeApply(t *testing.T) {
	st, w, _ := testSettingsApp(t)
	var applied cterm.Config
	win := showSettingsWindow(st, w, func(c *cterm.Config, over *vt.Theme) error {
		applied = *c
		th, err := cterm.ResolveTheme(c.Theme)
		if err != nil {
			return err
		}
		if over != nil {
			th = *over
		}
		w.SetTheme(th)
		return nil
	})
	t.Cleanup(func() {
		if openSettings != nil {
			win.Close()
		}
		openSettings = nil
	})

	sw := openSettings
	require.NotNil(t, sw)
	selectGroup(t, sw, cterm.GroupAppearance)

	// Тема выбирается из ВЫПАДАЮЩЕГО СПИСКА (не текстом): так нельзя
	// опечататься, и выбор сразу виден.
	row, ok := sw.rows["theme.name"]
	require.True(t, ok)
	sel, ok := row.obj.(*widget.Select)
	require.True(t, ok, "ожидался выпадающий список тем")
	require.Contains(t, sel.Options, "light", "встроенные темы в списке")

	base := w.Terminal().Theme().Name
	sel.SetSelected("light")
	require.Equal(t, base, w.Terminal().Theme().Name,
		"до «Применить» тема терминала не меняется (баг 0051)")
	require.Equal(t, "light", sw.cfg.Theme.Name,
		"выбор записан в черновик конфигурации")
	require.Equal(t, "", sw.cfg.Theme.File,
		"выбор темы снимает theme.file (иначе файл важнее имени)")
	sw.save(false)
	require.Equal(t, "light", applied.Theme.Name, "тема применена кнопкой")
	require.Equal(t, "light", w.Terminal().Theme().Name,
		"движок терминала переключился на новую тему")

	// В списке есть все встроенные темы (выбор без опечаток).
	for _, name := range []string{"dark", "light", "cyberpunk", "gost"} {
		require.Contains(t, sel.Options, name, "тема %q в списке", name)
	}
}

// selectGroup открывает вкладку окна настроек: страницы строятся лениво
// (баг 0031), поэтому перед обращением к строкам вкладку нужно выбрать.
func selectGroup(t *testing.T, sw *settingsWindow, group cterm.SettingsGroup) {
	t.Helper()
	for _, item := range sw.tabs.Items {
		if item.Text == settingsGroupTitle(group) {
			sw.tabs.Select(item)
			return
		}
	}
	t.Fatalf("нет вкладки %q", group)
}

// Test_SettingsWindow_Geometry - регресс запроса «сохранять размер и
// позицию окна настроек»: сохранённый размер применяется при открытии, а
// при закрытии окна его текущий размер запоминается (SPEC U2/C8).
func Test_SettingsWindow_Geometry(t *testing.T) {
	st, w, _ := testSettingsApp(t)
	st.SettingsGeometry = cterm.SettingsGeometry{Width: 640, Height: 480}
	win := showSettingsWindow(st, w, nil)
	sw := openSettings
	require.NotNil(t, sw)
	require.Equal(t, float32(640), win.Canvas().Size().Width,
		"размер окна настроек восстановлен")
	require.Equal(t, float32(480), win.Canvas().Size().Height)

	// Меняем размер и закрываем: геометрия запоминается в App (в файл
	// состояния её пишет приложение при закрытии терминала).
	win.Resize(fyne.NewSize(700, 520))
	win.Close()
	require.Equal(t, 700, st.SettingsGeometry.Width)
	require.Equal(t, 520, st.SettingsGeometry.Height)
	openSettings = nil
}

// Test_SettingsWindow_ScrollbarApplies - полоса прокрутки (баг 0044):
// режим из формы вступает в силу ТОЛЬКО по «Применить»/«ОК», без
// перезапуска (баг 0051 - до нажатия кнопки ничего не меняется).
func Test_SettingsWindow_ScrollbarApplies(t *testing.T) {
	st, w, _ := testSettingsApp(t)
	win := showSettingsWindow(st, w, func(c *cterm.Config, over *vt.Theme) error {
		return applySettings(w, c, nil)
	})
	t.Cleanup(func() {
		if openSettings != nil {
			win.Close()
		}
		openSettings = nil
	})
	sw := openSettings
	require.NotNil(t, sw)
	require.Equal(t, fyneterm.ScrollbarOff, w.Scrollbar())

	row, ok := sw.rows["terminal.scrollbar"]
	require.True(t, ok)
	sel, ok := row.obj.(*widget.Select)
	require.True(t, ok, "ожидался выпадающий список")
	sel.SetSelected("always")
	require.Equal(t, fyneterm.ScrollbarOff, w.Scrollbar(),
		"до «Применить» режим не меняется")
	sw.save(false)
	require.Equal(t, fyneterm.ScrollbarAlways, w.Scrollbar(),
		"после «Применить» режим сменился без перезапуска")
	sel.SetSelected("auto")
	require.Equal(t, fyneterm.ScrollbarAlways, w.Scrollbar(),
		"следующая правка снова только черновик")
	sw.save(false)
	require.Equal(t, fyneterm.ScrollbarAuto, w.Scrollbar())
}

// Test_SettingsWindow_Cancel - регресс багов 0049/0051: правки в окне -
// только черновик (шрифт, тема, цвета применяются по кнопке), «Отмена»
// закрывает окно, ничего не применяя и не записывая.
func Test_SettingsWindow_Cancel(t *testing.T) {
	st, w, cfgPath := testSettingsApp(t)
	showSettingsWindow(st, w, func(c *cterm.Config, over *vt.Theme) error {
		th, err := cterm.ResolveTheme(c.Theme)
		if err != nil {
			return err
		}
		w.SetTheme(th)
		return applySettings(w, c, nil)
	})
	sw := openSettings
	require.NotNil(t, sw)

	baseFont := w.Config().Font.Size
	baseTheme := sw.themeBase

	// Правки - черновик: до кнопки терминал не меняется (баг 0051).
	selectGroup(t, sw, cterm.GroupAppearance)
	sw.rows["font.size"].obj.(*widget.Entry).SetText("20")
	require.Equal(t, baseFont, w.Config().Font.Size,
		"до «Применить» шрифт не меняется")
	selectGroup(t, sw, cterm.GroupColors)
	sw.themeSelect.SetSelected("light")
	require.NotEqual(t, baseTheme.Background, sw.theme.Background,
		"образец показывает выбранную тему")
	require.Equal(t, baseTheme.Background,
		w.Terminal().Theme().Background,
		"терминал до «Применить» не перекрашивается")

	// Отмена: черновик отброшен, окно закрыто, файл не тронут.
	sw.cancel()
	require.Equal(t, baseFont, w.Config().Font.Size, "шрифт не менялся")
	require.Equal(t, baseTheme.Background, sw.theme.Background,
		"черновик цветов отброшен")
	require.Equal(t, baseTheme.Background,
		w.Terminal().Theme().Background, "тема терминала не менялась")
	require.Nil(t, openSettings, "окно закрыто")
	_, err := os.Stat(cfgPath)
	if err == nil {
		data, rerr := os.ReadFile(cfgPath)
		require.NoError(t, rerr)
		require.NotContains(t, string(data), "size: 20",
			"отменённые изменения не должны попасть в файл")
	}
}

// Test_SettingsWindow_ApplyStays - «Применить» пишет файл и оставляет окно
// открытым (в отличие от «ОК»).
func Test_SettingsWindow_ApplyStays(t *testing.T) {
	st, w, cfgPath := testSettingsApp(t)
	win := showSettingsWindow(st, w, func(c *cterm.Config, over *vt.Theme) error {
		return applySettings(w, c, nil)
	})
	t.Cleanup(func() {
		if openSettings != nil {
			win.Close()
		}
		openSettings = nil
	})
	sw := openSettings
	require.NotNil(t, sw)

	selectGroup(t, sw, cterm.GroupAppearance)
	sw.rows["font.size"].obj.(*widget.Entry).SetText("18")
	sw.save(false)
	data, err := os.ReadFile(cfgPath)
	require.NoError(t, err)
	require.Contains(t, string(data), "size: 18", "применённое сохранено")
	require.NotNil(t, openSettings, "окно осталось открытым")
	require.Equal(t, float64(18), st.FileConfig.Font.Size)
}

// testApply - применение настроек как в приложении: тема (с учётом
// переопределения из редактора «Цветов») и параметры терминала.
func testApply(w *fyneterm.Terminal) func(*cterm.Config, *vt.Theme) error {
	return func(cfg *cterm.Config, over *vt.Theme) error {
		th, err := cterm.ResolveTheme(cfg.Theme)
		if err != nil {
			return err
		}
		if over != nil {
			th = *over
		}
		w.SetTheme(th)
		return applySettings(w, cfg, nil)
	}
}

// Test_SettingsWindow_NoLiveApply - регресс бага 0051: НИ ОДНА настройка не
// вступает в силу до нажатия «Применить»/«ОК». Пользователь менял режим
// полосы прокрутки и цветовую схему, и они применялись без кнопки - окно
// настроек вело себя не как диалог с Apply/OK/Cancel.
//
// Для каждой настройки: правка в форме не меняет наблюдаемое поведение,
// после sw.save(false) - меняет.
func Test_SettingsWindow_NoLiveApply(t *testing.T) {
	cases := []struct {
		key  string
		set  string
		read func(w *fyneterm.Terminal) any
	}{
		{"font.size", "20", func(w *fyneterm.Terminal) any {
			return w.Config().Font.Size
		}},
		{"terminal.scrollbar", "always", func(w *fyneterm.Terminal) any {
			return w.Scrollbar()
		}},
		{"terminal.bell", "audible", func(w *fyneterm.Terminal) any {
			return w.Config().BellMode
		}},
		{"terminal.backspace", "0x08", func(w *fyneterm.Terminal) any {
			return w.Config().Backspace
		}},
		{"terminal.osc52", "allow", func(w *fyneterm.Terminal) any {
			return w.Config().OSC52Policy
		}},
		// Курсор по умолчанию НЕ мигает: включаем и проверяем возврат.
		{"terminal.cursor-blink", "true", func(w *fyneterm.Terminal) any {
			return w.CursorBlinkEnabled()
		}},
		{"terminal.resize-indicator", "true", func(w *fyneterm.Terminal) any {
			return w.Config().ResizeIndicator
		}},
		{"terminal.bracketed-paste", "false", func(w *fyneterm.Terminal) any {
			return w.Config().BracketedPasteOff
		}},
		{"state.transparency", "15", func(w *fyneterm.Terminal) any {
			return w.Opacity()
		}},
		// «Background» (window.wallpaper*) раньше применялся только после
		// перезапуска: applySettings не пересобирал подложку (баг 0146).
		{"window.wallpaper-darken", "0.5", func(w *fyneterm.Terminal) any {
			return w.Config().WallpaperDarken
		}},
		{"window.wallpaper-blur", "4", func(w *fyneterm.Terminal) any {
			return w.Config().WallpaperBlur
		}},
	}
	for _, c := range cases {
		t.Run(c.key, func(t *testing.T) {
			st, w, _ := testSettingsApp(t)
			win := showSettingsWindow(st, w, testApply(w))
			t.Cleanup(func() {
				// Окно могло закрыться само (Esc/Enter): повторный
				// Close в тестовом драйвере Fyne паникует.
				if openSettings != nil {
					win.Close()
				}
				openSettings = nil
			})
			sw := openSettings
			require.NotNil(t, sw)
			before := c.read(w)
			require.NoError(t, setSetting(t, sw, c.key, c.set))
			require.Equal(t, before, c.read(w),
				"настройка %q применилась без «Применить»", c.key)
			sw.save(false)
			require.NotEqual(t, before, c.read(w),
				"настройка %q не применилась по «Применить»", c.key)
		})
	}
}

// Test_SettingsWindow_ThemeNoLiveApply - цветовая схема (тема) тоже
// применяется только по кнопке: выбор в списке меняет редактор и образец,
// но не терминал (баг 0051).
func Test_SettingsWindow_ThemeNoLiveApply(t *testing.T) {
	st, w, _ := testSettingsApp(t)
	win := showSettingsWindow(st, w, testApply(w))
	t.Cleanup(func() {
		if openSettings != nil {
			win.Close()
		}
		openSettings = nil
	})
	sw := openSettings
	require.NotNil(t, sw)
	base := w.Terminal().Theme().Background
	selectGroup(t, sw, cterm.GroupAppearance)
	sw.rows["theme.name"].obj.(*widget.Select).SetSelected("light")
	require.Equal(t, base, w.Terminal().Theme().Background,
		"тема применилась без «Применить»")
	sw.save(false)
	require.NotEqual(t, base, w.Terminal().Theme().Background,
		"тема не применилась по «Применить»")
}

// setSetting записывает значение настройки так же, как это делает форма:
// через элемент управления (Entry/Select/Check) или через setValue.
func setSetting(t *testing.T, sw *settingsWindow, key, value string) error {
	t.Helper()
	for _, g := range cterm.SettingsGroups() {
		for _, s := range cterm.SettingsByGroup(g) {
			if s.Key == key {
				selectGroup(t, sw, g)
			}
		}
	}
	row, ok := sw.rows[key]
	if !ok {
		sw.setValue(key, value)
	} else {
		switch o := row.obj.(type) {
		case *widget.Entry:
			o.SetText(value)
		case *widget.Select:
			o.SetSelected(value)
		case *widget.Check:
			o.SetChecked(value == "true")
		default:
			sw.setValue(key, value)
		}
	}
	if msg, bad := sw.errors[key]; bad {
		return fmt.Errorf("setting %q: %s", key, msg)
	}
	return nil
}

// Test_SettingsAction_AllTabs - регресс бага 0056: действие «настройки»
// должно работать из реестра КАЖДОЙ вкладки. Меню и горячие клавиши
// вызывают реестр АКТИВНОЙ вкладки, а обработчик раньше получала только
// первая: во второй вкладке пункт «Настройки» молча ничего не делал.
func Test_SettingsAction_AllTabs(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	kb := cterm.DefaultKeybindingsConfig()
	base := cterm.DefaultConfig()
	var tabs *fyneterm.Tabs
	opened := 0

	// Как в приложении (runGUI/setupWidget): у каждой вкладки свой реестр
	// из Config.Actions(), действия вкладок и обработчик настроек.
	widgetConfig := func(term *vt.Terminal) fyneterm.Config {
		wc := base.WidgetConfig(term)
		addTabActions(wc.Actions, func() *fyneterm.Tabs { return tabs }, kb)
		installSettingsAction(wc.Actions, func() { opened++ })
		return wc
	}
	tabs, err := fyneterm.NewTabs(fyneterm.TabsConfig{
		WidgetConfig: widgetConfig,
		StartSession: func(cols, rows int) (fyneterm.Session, error) {
			return &blockSession{PipeSession: fyneterm.NewPipeSession(cols, rows),
				done: make(chan struct{})}, nil
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = tabs.CloseActive() })

	for i := 0; i < 3; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	for i, w := range tabs.Widgets() {
		tabs.Select(i)
		require.True(t, w.Actions().Enabled(cterm.ActionSettings),
			"вкладка %d: действие настроек доступно", i)
		require.True(t, w.Actions().Invoke(cterm.ActionSettings),
			"вкладка %d: действие настроек выполняется", i)
	}
	require.Equal(t, 3, opened,
		"окно настроек открывается из любой вкладки")
}

// Test_ApplyBindingsToAllTabs - регресс бага 0056: правка горячих
// клавиш в окне настроек должна применять привязки ко ВСЕМ вкладкам, а
// не только к первой (в остальных оставались старые сочетания).
func Test_ApplyBindingsToAllTabs(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	kb := cterm.DefaultKeybindingsConfig()
	base := cterm.DefaultConfig()
	var tabs *fyneterm.Tabs
	widgetConfig := func(term *vt.Terminal) fyneterm.Config {
		wc := base.WidgetConfig(term)
		addTabActions(wc.Actions, func() *fyneterm.Tabs { return tabs }, kb)
		return wc
	}
	tabs, err := fyneterm.NewTabs(fyneterm.TabsConfig{
		WidgetConfig: widgetConfig,
		StartSession: func(cols, rows int) (fyneterm.Session, error) {
			return &blockSession{PipeSession: fyneterm.NewPipeSession(cols, rows),
				done: make(chan struct{})}, nil
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = tabs.CloseActive() })

	for i := 0; i < 2; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	cfg := cterm.DefaultConfig()
	cfg.Keybindings.Copy = []string{"Ctrl+Shift+Y"}
	require.NoError(t, applyBindingsToAllTabs(&cfg, tabs, tabs.Widgets()[0]))

	for i, w := range tabs.Widgets() {
		bindings := w.Actions().Get(fyneterm.ActionCopy).Bindings
		require.True(t, len(bindings) > 0, "вкладка %d: привязка copy", i)
		require.Equal(t, "Ctrl+Shift+Y", bindings[0].String(),
			"вкладка %d: новая привязка применена", i)
	}
}

// Test_SettingsWindow_EscCancels - регресс SPEC U2: Esc в окне настроек -
// это «Отмена»: правки не пишутся в файл, окно закрывается. Клавиша
// приходит в элемент формы (Fyne отдаёт клавиши только фокусу), поэтому
// проверяются все три вида элементов: поле ввода, флажок и список.
func Test_SettingsWindow_EscCancels(t *testing.T) {
	kinds := []cterm.SettingKind{cterm.SettingString, cterm.SettingBool,
		cterm.SettingEnum}
	for _, kind := range kinds {
		t.Run(fmt.Sprint(kind), func(t *testing.T) {
			st, w, cfgPath := testSettingsApp(t)
			old, err := os.ReadFile(cfgPath)
			require.NoError(t, err)

			win := showSettingsWindow(st, w, nil)
			t.Cleanup(func() {
				// Окно могло закрыться само (Esc/Enter): повторный
				// Close в тестовом драйвере Fyne паникует.
				if openSettings != nil {
					win.Close()
				}
				openSettings = nil
			})
			sw := openSettings
			for _, group := range cterm.SettingsGroups() {
				selectGroup(t, sw, group)
			}

			var keyed fyne.Focusable
			for _, setting := range cterm.Settings() {
				if setting.Kind != kind {
					continue
				}
				row, ok := sw.rows[setting.Key]
				if !ok {
					continue
				}
				if f, ok := row.keyed.(fyne.Focusable); ok {
					keyed = f
					break
				}
			}
			require.NotNil(t, keyed, "нет элемента вида %v", kind)
			if e, ok := keyed.(*keyedEntry); ok {
				e.SetText("changed-value")
			}

			keyed.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
			require.Nil(t, openSettings, "Esc закрывает окно (Отмена)")
			data, rerr := os.ReadFile(cfgPath)
			require.NoError(t, rerr)
			require.Equal(t, string(old), string(data),
				"отменённые правки не попали в файл")
		})
	}
}

// Test_SettingsWindow_EnterOK - регресс SPEC U2: Enter в поле ввода -
// это «ОК»: настройки сохраняются в файл, окно закрывается.
func Test_SettingsWindow_EnterOK(t *testing.T) {
	st, w, cfgPath := testSettingsApp(t)
	win := showSettingsWindow(st, w, nil)
	t.Cleanup(func() {
		if openSettings != nil {
			win.Close()
		}
		openSettings = nil
	})
	sw := openSettings
	selectGroup(t, sw, cterm.GroupAppearance)

	row := sw.rows["font.size"]
	entry, ok := row.keyed.(*keyedEntry)
	require.True(t, ok, "font.size - поле ввода")
	entry.SetText("18")
	entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})

	require.Nil(t, openSettings, "Enter закрывает окно (ОК)")
	data, err := os.ReadFile(cfgPath)
	require.NoError(t, err)
	require.Contains(t, string(data), "size: 18", "значение сохранено")
}

// Test_SettingsWindow_KeyWhileDialogOpen - Esc/Enter не перехватываются,
// пока над окном открыт диалог (выбор цвета/файла, запись сочетания):
// иначе «Отмена» закрыла бы окно вместе с несохранёнными правками.
func Test_SettingsWindow_KeyWhileDialogOpen(t *testing.T) {
	st, w, _ := testSettingsApp(t)
	win := showSettingsWindow(st, w, nil)
	t.Cleanup(func() {
		if openSettings != nil {
			win.Close()
		}
		openSettings = nil
	})
	sw := openSettings
	selectGroup(t, sw, cterm.GroupAppearance)

	pop := showColorPicker(sw.win, "test", color.RGBA{R: 1, A: 0xff}, nil)
	require.NotNil(t, pop)
	entry := sw.rows["font.size"].keyed.(*keyedEntry)

	entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	require.NotNil(t, openSettings, "Esc не закрывает окно поверх диалога")
	entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	require.NotNil(t, openSettings, "Enter не сохраняет окно поверх диалога")
	pop.Hide()

	// После закрытия диалога клавиши снова работают.
	entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	require.Nil(t, openSettings)
}

// Test_SettingsWindow_TabNavigation - регресс SPEC U2: обёртки с перехватом
// Esc/Enter не мешают штатной навигации TAB/Shift+TAB (Fyne фокусирует
// следующий/предыдущий элемент).
func Test_SettingsWindow_TabNavigation(t *testing.T) {
	st, w, _ := testSettingsApp(t)
	win := showSettingsWindow(st, w, nil)
	t.Cleanup(func() {
		if openSettings != nil {
			win.Close()
		}
		openSettings = nil
	})
	sw := openSettings
	c := sw.win.Canvas()

	c.FocusNext()
	first := c.Focused()
	require.NotNil(t, first, "первый элемент получил фокус")
	c.FocusNext()
	second := c.Focused()
	require.NotNil(t, second)
	require.NotEqual(t, first, second, "TAB переводит фокус вперёд")
	c.FocusPrevious()
	require.Equal(t, first, c.Focused(), "Shift+TAB возвращает фокус назад")

	// Поле ввода остаётся в цепочке фокуса: обёртка реализует
	// fyne.Focusable/Tabbable, поэтому TAB по-прежнему обходит форму.
	_, ok := first.(fyne.Focusable)
	require.True(t, ok, "первый элемент - фокусируемый объект")
}

// Test_SettingsWindow_EscEnterWithoutFocus - регресс 2026.11.20: Esc/Enter
// «не работали» в только что открытом окне настроек, пока пользователь не
// кликнет по полю. Когда фокуса нет, Fyne отдаёт клавиши КАНВЕ - окно
// должно обрабатывать их и в этом случае.
func Test_SettingsWindow_EscEnterWithoutFocus(t *testing.T) {
	st, w, cfgPath := testSettingsApp(t)
	win := showSettingsWindow(st, w, nil)
	t.Cleanup(func() {
		if openSettings != nil {
			win.Close()
		}
		openSettings = nil
	})
	sw := openSettings
	c := sw.win.Canvas()
	c.Unfocus()
	require.Nil(t, c.Focused(), "фокуса нет")

	onKey := c.OnTypedKey()
	require.NotNil(t, onKey, "канва должна обрабатывать клавиши окна")
	onKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	require.Nil(t, openSettings, "Esc без фокуса закрывает окно (Отмена)")

	// Второе окно: Enter без фокуса сохраняет и закрывает (ОК).
	showSettingsWindow(st, w, nil)
	sw2 := openSettings
	selectGroup(t, sw2, cterm.GroupAppearance)
	sw2.rows["font.size"].obj.(*widget.Entry).SetText("19")
	sw2.win.Canvas().Unfocus()
	sw2.win.Canvas().OnTypedKey()(&fyne.KeyEvent{Name: fyne.KeyReturn})
	require.Nil(t, openSettings, "Enter без фокуса сохраняет (ОК)")
	data, err := os.ReadFile(cfgPath)
	require.NoError(t, err)
	require.Contains(t, string(data), "size: 19")
}

// Test_CachedScreenWallpaper - регресс 2026.11.20: в режиме "screen" фон
// переснимался при «Применить», и в него попадало ОТКРЫТОЕ окно настроек.
// Снимок кэшируется на сеанс: повторное применение берёт ту же картинку.
func Test_CachedScreenWallpaper(t *testing.T) {
	old := screenWallpaper
	t.Cleanup(func() { screenWallpaper = old })
	screenWallpaper = nil

	if _, ok := cachedScreenWallpaper("screen"); ok {
		t.Fatal("пустой кэш не должен давать попадание")
	}
	res := &wallpaperResolved{img: image.NewRGBA(image.Rect(0, 0, 2, 2)),
		mode: fyneterm.WallpaperPixels}
	rememberScreenWallpaper("screen", res)
	got, ok := cachedScreenWallpaper("screen")
	require.True(t, ok, "снимок экрана кэшируется")
	require.Equal(t, res.img, got.img)

	// Другие режимы кэш не используют.
	if _, ok := cachedScreenWallpaper("desktop"); ok {
		t.Fatal("desktop не должен брать снимок экрана")
	}
	if _, ok := cachedScreenWallpaper("/tmp/wall.png"); ok {
		t.Fatal("файл не должен брать снимок экрана")
	}
}

// Test_SettingsBase_LayoutMode - регресс 2026.11.20: в режиме плиток окно
// настроек показывало режим «вкладки» (из файла конфигурации), и «ОК» без
// изменений переключал пользователя обратно на вкладки. Режим раскладки -
// состояние (window.yaml), поэтому форма показывает ДЕЙСТВУЮЩИЙ режим.
func Test_SettingsBase_LayoutMode(t *testing.T) {
	st, _, _ := testSettingsApp(t)
	st.Config.Layout.Mode = cterm.LayoutTiles
	st.Config.Layout.Preset = "2x2"
	// В файле конфигурации режима нет (умолчание - вкладки).
	base := settingsBase(st)
	require.Equal(t, cterm.LayoutTiles, base.Layout.Mode,
		"форма показывает действующий режим, а не умолчание")
	require.Equal(t, "2x2", base.Layout.Preset)

	// Вкладки отображаются как вкладки.
	st.Config.Layout.Mode = cterm.LayoutTabs
	require.Equal(t, cterm.LayoutTabs, settingsBase(st).Layout.Mode)
}

// Test_Settings_WallpaperSeparateFileRow - регресс 2026.11.20: путь к файлу
// подложки показывался в ОДНОЙ строке с выпадающим списком режимов.
// Теперь это отдельная строка формы «Файл фона» (поле пути + кнопка
// выбора), а «Фон» - только список режимов.
func Test_Settings_WallpaperSeparateFileRow(t *testing.T) {
	st, w, _ := testSettingsApp(t)
	win := showSettingsWindow(st, w, nil)
	t.Cleanup(func() {
		if openSettings != nil {
			win.Close()
		}
		openSettings = nil
	})
	sw := openSettings
	selectGroup(t, sw, cterm.GroupAppearance)

	row, ok := sw.rows["window.wallpaper"]
	require.True(t, ok)
	require.NotNil(t, row.fileForm, "отдельная строка «Файл фона»")
	require.NotEqual(t, row.form, row.fileForm,
		"список режимов и файл - РАЗНЫЕ строки формы")
	require.NotNil(t, sw.wallpaper.path, "поле пути создано")
	require.NotNil(t, sw.wallpaper.sel, "список режимов создан")

	// Поле пути работает как раньше: путь в ключе, список показывает «file».
	img := filepath.Join(t.TempDir(), "wall.png")
	writePNG(t, img)
	sw.wallpaper.path.SetText(img)
	require.Equal(t, img, sw.cfg.Window.Wallpaper)
	require.Equal(t, "file", sw.wallpaper.sel.Selected)
}

// Test_SettingsWindow_TabHotkeys - регресс 2026.11.20: вкладки окна
// настроек переключаются ТЕМИ ЖЕ сочетаниями, что вкладки терминала
// (SPEC U9b): Ctrl+PageDown/PageUp по кругу и Super+1..9 по номеру, в том
// числе когда фокус в поле ввода (через scHook) и когда фокуса нет (канва).
func Test_SettingsWindow_TabHotkeys(t *testing.T) {
	st, w, _ := testSettingsApp(t)
	win := showSettingsWindow(st, w, nil)
	t.Cleanup(func() {
		if openSettings != nil {
			win.Close()
		}
		openSettings = nil
	})
	sw := openSettings
	require.NotNil(t, sw.tabs)
	n := len(sw.tabs.Items)
	require.True(t, n >= 3)

	// Ctrl+PageDown - следующая вкладка, Ctrl+PageUp - предыдущая.
	require.True(t, sw.shortcut(&desktop.CustomShortcut{
		KeyName: fyne.KeyPageDown, Modifier: fyne.KeyModifierControl}))
	require.Equal(t, 1, sw.currentTab())
	require.True(t, sw.shortcut(&desktop.CustomShortcut{
		KeyName: fyne.KeyPageUp, Modifier: fyne.KeyModifierControl}))
	require.Equal(t, 0, sw.currentTab())

	// Super+3 - третья вкладка (по номеру, как Super+3 в терминале).
	require.True(t, sw.shortcut(&desktop.CustomShortcut{
		KeyName: fyne.Key3, Modifier: fyne.KeyModifierSuper}))
	require.Equal(t, 2, sw.currentTab())
	// Alt+3 окном настроек больше не перехватывается (решение 16.21).
	require.False(t, sw.shortcut(&desktop.CustomShortcut{
		KeyName: fyne.Key3, Modifier: fyne.KeyModifierAlt}))
	require.Equal(t, 2, sw.currentTab())

	// Из поля ввода сочетание тоже работает (обёртка вызывает scHook).
	selectGroup(t, sw, cterm.GroupGeneral)
	row := sw.rows["window.title"]
	if row != nil {
		if e, ok := row.keyed.(*keyedEntry); ok {
			require.NotNil(t, e.sc, "у обёртки поля есть обработчик сочетаний")
			e.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyPageDown,
				Modifier: fyne.KeyModifierControl})
			require.NotEqual(t, 2, sw.currentTab(),
				"Ctrl+PageDown из поля ввода переключает вкладку")
		}
	}

	// По кругу: с последней - на первую.
	sw.selectTab(n - 1)
	require.True(t, sw.shortcut(&desktop.CustomShortcut{
		KeyName: fyne.KeyPageDown, Modifier: fyne.KeyModifierControl}))
	require.Equal(t, 0, sw.currentTab())
}

// Test_SettingsWindow_TabTitlesTranslated - регресс 2026.11.20: вкладка
// «Layout» в окне настроек не переводилась (подпись группы возвращалась
// как есть - «Layout» на русском интерфейсе). Каждая группа имеет
// переведённую подпись; для ru это «Раскладка».
func Test_SettingsWindow_TabTitlesTranslated(t *testing.T) {
	seen := make(map[string]bool)
	for _, g := range cterm.SettingsGroups() {
		title := settingsGroupTitle(g)
		require.True(t, title != "", "пустая подпись группы %q", g)
		require.False(t, seen[title], "дубль подписи %q", title)
		seen[title] = true
	}
	// Подписи перечислены литералами в settingsGroupTitle - проверяем,
	// что каждая группа попадает в явный case, а не в «string(group)».
	require.Equal(t, lang.L("Layout"), settingsGroupTitle(cterm.GroupLayout),
		"подпись вкладки «Раскладка» переводится")
	require.Equal(t, lang.L("Tabs"), settingsGroupTitle(cterm.GroupTabs))
}

// Test_SettingsWindow_ScrollbarGutter - регресс 2026.11.20: полоса
// прокрутки окна настроек перекрывала кнопки записи сочетаний на вкладке
// «Клавиатура». Внутри прокручиваемого содержимого резервируется поле
// справа (scrollbarGutter), поэтому элементы формы не уходят под полосу.
func Test_SettingsWindow_ScrollbarGutter(t *testing.T) {
	need := fyne.NewSize(scrollbarGutter, 0)
	gutter := canvas.NewRectangle(color.Transparent)
	gutter.SetMinSize(need)
	wrapped := withScrollbarGutter(widget.NewLabel("field"))
	border, ok := wrapped.(*fyne.Container)
	require.True(t, ok, "обёртка - контейнер Border")
	// Border: последний объект в Objects при NewBorder(nil,nil,nil,gutter,...)
	// - правое поле; его минимальная ширина >= scrollbarGutter.
	right := border.Objects[len(border.Objects)-2] // gutter и center
	require.True(t, right.MinSize().Width >= scrollbarGutter,
		"справа зарезервировано поле под полосу прокрутки: %v",
		right.MinSize())
	require.True(t, scrollbarGutter >= 12,
		"поле должно быть не меньше ширины полосы прокрутки")

	// Все страницы окна строятся с этим полем (включая «Клавиатуру»).
	st, w, _ := testSettingsApp(t)
	win := showSettingsWindow(st, w, nil)
	t.Cleanup(func() {
		if openSettings != nil {
			win.Close()
		}
		openSettings = nil
	})
	sw := openSettings
	selectGroup(t, sw, cterm.GroupKeyboard)
	for _, it := range sw.tabs.Items {
		if it.Content == nil {
			continue
		}
		// Непостроенные страницы - заглушки (ленивое построение).
		outer, ok := it.Content.(*fyne.Container)
		if !ok {
			continue
		}
		require.True(t, len(outer.Objects) >= 1)
		_, isScroll := outer.Objects[0].(*container.Scroll)
		require.True(t, isScroll, "внутри - прокрутка: %T",
			outer.Objects[0])
	}
}

// Test_SettingsWindow_EnterOnThemeSelect - регресс 2026.11.20: выбрав тему
// в окне настроек (вкладка «Цвета», выпадающий список), пользователь жмёт
// Enter и ничего не происходит. Enter на ЗАКРЫТОМ списке = «ОК» (список,
// раскрытый как overlay, забирает клавиши сам - см. overlayOpen).
func Test_SettingsWindow_EnterOnThemeSelect(t *testing.T) {
	st, w, cfgPath := testSettingsApp(t)
	win := showSettingsWindow(st, w, nil)
	t.Cleanup(func() {
		if openSettings != nil {
			win.Close()
		}
		openSettings = nil
	})
	sw := openSettings
	selectGroup(t, sw, cterm.GroupColors)
	require.NotNil(t, sw.themeSelect)

	// Выбираем тему (как мышью в списке), фокус - на списке.
	sw.themeSelect.SetSelected("light")
	require.Equal(t, "light", sw.cfg.Theme.Name)
	sw.win.Canvas().Focus(sw.themeSelect)

	// Enter на закрытом списке = «ОК»: окно закрыто, тема сохранена.
	sw.themeSelect.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	require.Nil(t, openSettings, "Enter = ОК (окно закрыто)")
	data, err := os.ReadFile(cfgPath)
	require.NoError(t, err)
	require.Contains(t, string(data), "light",
		"выбранная тема записана в конфигурацию")
}

// Test_Settings_FontDialog - регресс/новая функция (SPEC W2a): диалог
// выбора шрифта - семейство, размер, НАЧЕРТАНИЕ (regular/bold/italic/
// bold-italic). «ОК» пишет значения в рабочую конфигурацию, «Отмена»
// ничего не меняет; «bold» доходит до конфигурации и до виджета.
func Test_Settings_FontDialog(t *testing.T) {
	st, w, _ := testSettingsApp(t)
	win := showSettingsWindow(st, w, nil)
	t.Cleanup(func() {
		if openSettings != nil {
			win.Close()
		}
		openSettings = nil
	})
	sw := openSettings
	selectGroup(t, sw, cterm.GroupAppearance)

	// Строка семейства имеет кнопку выбора шрифта (диалог).
	row, ok := sw.rows["font.family"]
	require.True(t, ok)
	require.NotNil(t, row.form, "строка семейства с кнопкой выбора")

	// Стиль - отдельная настройка, значение проверяется.
	var styleRow cterm.Setting
	for _, s := range cterm.Settings() {
		if s.Key == "font.style" {
			styleRow = s
		}
	}
	require.True(t, styleRow.Key == "font.style", "нет настройки font.style")
	cfg := cterm.DefaultConfig()
	// Умолчание - regular: после `cterm --reset` шрифт как у типовых
	// эмуляторов Debian 13 (Monospace/DejaVu Sans Mono, SPEC W2a).
	require.Equal(t, "regular", styleRow.Value(&cfg))
	require.Equal(t, "DejaVu Sans Mono", cfg.Font.Family)
	require.Equal(t, 12.0, cfg.Font.Size)
	require.NoError(t, styleRow.Apply(&cfg, "bold"))
	require.Equal(t, "bold", cfg.Font.Style)
	require.Error(t, styleRow.Apply(&cfg, "heavy"))

	// «bold» применяется к терминалу: базовый шрифт становится жирным.
	require.NoError(t, applySettings(w, &cfg, nil))
	require.Equal(t, "bold", w.Config().Font.Style,
		"начертание доехало до виджета")
}

// Test_SettingsEmbedded_Opens - регресс баг 0094: в мобильном режиме
// «Настройки» открываются ВСТРОЕННЫМ окном поверх терминала (без окна ОС),
// и это действительно происходит (раньше обработчик молча возвращался).
func Test_SettingsEmbedded_Opens(t *testing.T) {
	st, w, _ := testSettingsApp(t)
	mobileMenu = true
	t.Cleanup(func() { mobileMenu = false; openSettings = nil })

	win := test.NewWindow(nil)
	t.Cleanup(win.Close)
	host := newOverlayHost(win, container.NewMax(w))
	win.SetContent(host.Root())

	called := 0
	showSettingsEmbedded(st, w, func(*cterm.Config, *vt.Theme) error {
		called++
		return nil
	}, host)

	require.True(t, host.Visible(), "встроенные настройки открыты")
	require.NotNil(t, openSettings, "состояние окна настроек создано")
	require.NotNil(t, openSettings.win, "popup-диалогам нужна канва")
	// Применение из встроенного окна вызывает тот же обработчик.
	require.NoError(t, openSettings.apply(&st.Config, nil))
	require.Equal(t, 1, called)
}

// Test_SettingsEmbedded_MobileList - регресс SPEC-MOBILE 6A/M13: во
// встроенных (мобильных) настройках ОДИН список секций вместо вкладок:
// есть поиск и переключатель «Расширенные», базовые секции видны, полный
// набор — по переключателю; Esc/Enter/PgDn работают.
func Test_SettingsEmbedded_MobileList(t *testing.T) {
	st, w, _ := testSettingsApp(t)
	mobileMenu = true
	t.Cleanup(func() { mobileMenu = false; openSettings = nil })

	win := test.NewWindow(nil)
	t.Cleanup(win.Close)
	host := newOverlayHost(win, container.NewMax(w))
	win.SetContent(host.Root())

	showSettingsEmbedded(st, w, func(*cterm.Config, *vt.Theme) error {
		return nil
	}, host)
	require.NotNil(t, openSettings)
	keys := host.keys
	require.NotNil(t, keys, "клавиши встроенных настроек подключены")

	sw := openSettings
	require.NotNil(t, sw.mobileSearch, "поиск по настройкам есть")
	require.NotNil(t, sw.mobileAdvanced, "переключатель «Расширенные» есть")
	require.True(t, len(sw.mobileSections) >= 5,
		"секции построены: %d", len(sw.mobileSections))
	require.Nil(t, sw.tabs, "вкладок в мобильном списке НЕТ")

	// Порядок: базовые секции -> переключатель «Расширенные» -> секции
	// полного набора (замечание 2026.11.24, баг 0169). При включении
	// переключателя дополнительные настройки обязаны появиться НИЖЕ него,
	// а не выше (раньше «Цвета» вклинивались между «Оформлением» и
	// «Клавиатурой» до чекбокса).
	lastBase, advIdx, firstAdv := -1, -1, -1
	for i, o := range sw.mobileBox.Objects {
		if o == sw.mobileSections[cterm.GroupKeyboard] {
			lastBase = i
		}
		if o == sw.mobileSections[cterm.GroupColors] {
			firstAdv = i
		}
		if c, ok := o.(*fyne.Container); ok {
			for _, co := range c.Objects {
				if co == sw.mobileAdvanced {
					advIdx = i
				}
			}
		}
	}
	require.True(t, lastBase >= 0, "секция «Клавиатура» в списке")
	require.True(t, advIdx >= 0, "переключатель в списке")
	require.True(t, firstAdv >= 0, "расширенная секция «Цвета» в списке")
	require.True(t, lastBase < advIdx,
		"переключатель после базовых секций: base=%d adv=%d", lastBase, advIdx)
	require.True(t, advIdx < firstAdv,
		"расширенные секции после переключателя: adv=%d advSec=%d", advIdx, firstAdv)

	// Базовый режим: секции вне базового набора скрыты.
	require.False(t, sw.mobileSections[cterm.GroupAdvanced].Visible(),
		"«Дополнительно» скрыта в базовом режиме")
	require.True(t, sw.mobileSections[cterm.GroupAppearance].Visible(),
		"«Внешний вид» видна в базовом режиме")

	// «Расширенные» показывает полный список.
	sw.mobileAdvanced.SetChecked(true)
	require.True(t, sw.mobileSections[cterm.GroupAdvanced].Visible(),
		"«Дополнительно» видна в расширенном режиме")

	// Поиск по названию настройки показывает её секцию и прячет прочие.
	sw.mobileAdvanced.SetChecked(false)
	// Поиск ищет и в РАСШИРЕННЫХ секциях: «transparency» живёт в State.
	sw.mobileSearch.SetText("transparency")
	require.True(t, sw.mobileSections[cterm.GroupState].Visible(),
		"поиск «transparency» показывает секцию «Состояние»")
	require.False(t, sw.mobileSections[cterm.GroupLayout].Visible(),
		"поиск «transparency» прячет «Раскладку»")
	sw.mobileSearch.SetText("")

	// PgUp/PgDn листают, Esc закрывает.
	require.NotNil(t, sw.body, "список в прокрутке")
	require.True(t, keys(&fyne.KeyEvent{Name: fyne.KeyPageDown}))
	require.True(t, keys(&fyne.KeyEvent{Name: fyne.KeyEscape}))
	require.False(t, host.Visible(), "Esc закрыл настройки")
}

// Test_SettingsEmbedded_TabShortcuts - регресс баг 0096:
// во ВСТРОЕННЫХ (мобильных) настройках Super+1..9 и Ctrl+PageUp/PageDown
// переключают секции — раньше сочетания висели только на канве отдельного
// окна настроек. Здесь проверяется сама регистрация и обработчики: в
// тестовом драйвере Fyne сочетание «нажать» нельзя.
func Test_SettingsEmbedded_TabShortcuts(t *testing.T) {
	type reg struct {
		shortcut fyne.Shortcut
		handler  func(fyne.Shortcut)
	}
	var regs []reg
	rec := &recorderAdder{add: func(sc fyne.Shortcut, fn func(fyne.Shortcut)) {
		regs = append(regs, reg{sc, fn})
	}}

	st, w, _ := testSettingsApp(t)
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("mobile")
	t.Cleanup(func() {
		win.Close()
		openSettings = nil
	})
	host := newOverlayHost(win, widget.NewLabel("terminal"))
	win.SetContent(host.Root())
	win.Resize(fyne.NewSize(600, 500))

	// До открытия настроек обработчики no-op (не паникуют).
	installEmbeddedSettingsTabShortcuts(rec)
	require.Len(t, regs, 11, "Super+1..9 + Ctrl+PageUp/PageDown")
	for i, r := range regs[:9] {
		sc, ok := r.shortcut.(*desktop.CustomShortcut)
		require.True(t, ok, "секция %d: не CustomShortcut", i+1)
		require.Equal(t, fyne.KeyModifierSuper, sc.Modifier,
			"секция %d должна быть Super+%d", i+1, i+1)
	}
	for _, r := range regs {
		r.handler(r.shortcut)
	}

	showSettingsEmbedded(st, w, nil, host)
	require.NotNil(t, openSettings)
	require.Nil(t, openSettings.tabs,
		"в мобильном режиме вкладок нет — секции одного списка")

	// Super+3 (третий зарегистрированный) — переход к третьей секции.
	regs[2].handler(regs[2].shortcut)
	require.True(t, openSettings.body.Offset.Y > 0,
		"Super+3 прокручивает список к секции: %v",
		openSettings.body.Offset)

	// Ctrl+PageUp возвращает выше.
	before := openSettings.body.Offset.Y
	regs[10].handler(regs[10].shortcut)
	require.True(t, openSettings.body.Offset.Y < before,
		"Ctrl+PageUp прокручивает назад: %v -> %v", before,
		openSettings.body.Offset.Y)
}

// recorderAdder - подмена канвы для проверки регистрации сочетаний.
type recorderAdder struct {
	add func(fyne.Shortcut, func(fyne.Shortcut))
}

func (r *recorderAdder) AddShortcut(sc fyne.Shortcut, fn func(fyne.Shortcut)) {
	r.add(sc, fn)
}

// Test_SettingsStatus_HiddenWhenEmpty - регресс баг 0100:
// строка состояния и разделитель скрыты, пока сообщения нет, иначе они
// занимают над кнопками полосу высотой с ещё один ряд (E-0019/баг 0098).
func Test_SettingsStatus_HiddenWhenEmpty(t *testing.T) {
	st, w, _ := testSettingsApp(t)
	win := showSettingsWindow(st, w, nil)
	t.Cleanup(func() {
		win.Close()
		openSettings = nil
	})
	sw := openSettings
	require.NotNil(t, sw.status)
	require.True(t, sw.status.Hidden,
		"пока сообщения нет, строка состояния скрыта")
	if sw.statusSep != nil {
		require.True(t, sw.statusSep.Hidden,
			"разделитель над кнопками тоже скрыт")
	}

	// Сообщение показывается вместе с разделителем...
	sw.setStatus("status text")
	require.False(t, sw.status.Hidden)
	if sw.statusSep != nil {
		require.False(t, sw.statusSep.Hidden)
	}
	// ...и снова прячется при очистке.
	sw.setStatus("")
	require.True(t, sw.status.Hidden)
	if sw.statusSep != nil {
		require.True(t, sw.statusSep.Hidden)
	}
}

// Test_Settings_ArrowScroll - регресс баг 0119 (BUGS.txt): стрелки Up/Down
// прокручивают форму настроек (встроенные/мобильные настройки и отдельное
// окно, когда фокус не на элементе формы), PgUp/PgDn — на экран.
func Test_Settings_ArrowScroll(t *testing.T) {
	st, w, _ := testSettingsApp(t)
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("mobile")
	t.Cleanup(func() {
		win.Close()
		openSettings = nil
	})
	host := newOverlayHost(win, widget.NewLabel("terminal"))
	win.SetContent(host.Root())
	win.Resize(fyne.NewSize(600, 300))

	showSettingsEmbedded(st, w, nil, host)
	sw := openSettings
	require.NotNil(t, sw)
	require.NotNil(t, sw.body)
	require.True(t, sw.body.Content.MinSize().Height > sw.body.Size().Height,
		"форма выше окна — есть что прокручивать")

	require.True(t, sw.handleEmbeddedKey(&fyne.KeyEvent{Name: fyne.KeyDown}),
		"Down обработан настройками")
	require.Equal(t, float32(settingsScrollStep), sw.body.Offset.Y,
		"Down прокручивает форму на строку")
	require.True(t, sw.handleEmbeddedKey(&fyne.KeyEvent{Name: fyne.KeyUp}))
	require.Equal(t, float32(0), sw.body.Offset.Y, "Up возвращает к началу")

	require.True(t, sw.handleEmbeddedKey(&fyne.KeyEvent{Name: fyne.KeyPageDown}))
	require.True(t, sw.body.Offset.Y > settingsScrollStep,
		"PgDn прокручивает больше, чем на строку")
	require.True(t, sw.handleEmbeddedKey(&fyne.KeyEvent{Name: fyne.KeyPageUp}))
	require.Equal(t, float32(0), sw.body.Offset.Y)
}

// Test_Settings_TabsCompactHelp - регресс баг 0121: справка опции
// «Компактная панель вкладок» не должна обещать отсутствие крестиков
// (они остаются — требование пользователя), иначе UI и поведение
// расходятся.
func Test_Settings_TabsCompactHelp(t *testing.T) {
	var help string
	for _, st := range cterm.Settings() {
		if st.Key == "tabs.compact" {
			help = st.Help
			break
		}
	}
	require.NotEqual(t, "", help, "описание опции tabs.compact")
	low := strings.ToLower(help)
	require.NotContains(t, low, "no close",
		"справка не должна обещать «без крестиков»: %q", help)
	require.NotContains(t, low, "без крестик",
		"справка не должна обещать «без крестиков»: %q", help)
	require.True(t, strings.Contains(low, "close") ||
		strings.Contains(low, "крестик"),
		"справка говорит, что крестики остаются: %q", help)
}

// Test_Settings_ThemeAutosaveOnOK - замечание пользователя 2026.11.23:
// правки цветов сохраняются в ТЕМУ при «Применить»/«ОК», без отдельного
// нажатия «Сохранить тему» (раньше правки жили только в сеансе и терялись
// после перезапуска). Встроенная тема не затеняется: имя получает
// суффикс -custom.
func Test_Settings_ThemeAutosaveOnOK(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, ".config"))
	app := test.NewApp()
	t.Cleanup(app.Quit)

	cfgPath := filepath.Join(dir, ".config", "cterm", "cterm.yaml")
	st := &cterm.App{Config: cterm.DefaultConfig(), ConfigPath: cfgPath}
	st.FileConfig = st.Config
	sw := newSettingsWindow(st, nil, nil)
	sw.win = app.NewWindow("settings")
	t.Cleanup(sw.win.Close)

	slot := cterm.ThemeSlots()[0]
	want := color.RGBA{0x11, 0x22, 0x33, 0xff}
	slot.Set(&sw.theme, want)
	require.NoError(t, sw.theme.Build())

	sw.save(false)

	// Файл темы создан, конфигурация ссылается на него. Имя совпадает с
	// текущей темой (даже встроенной): пользовательский файл перекрывает
	// встроенную и применяется при следующем старте (баг 0137).
	require.Equal(t, "classic", sw.cfg.Theme.Name,
		"имя файла темы = имя темы по умолчанию")
	require.Equal(t, "", sw.cfg.Theme.File)
	path := filepath.Join(dir, ".config", "cterm", "themes",
		sw.cfg.Theme.Name+".yaml")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("файл темы не создан: %v", err)
	}

	// После перезапуска разрешается сохранённая тема с правкой.
	var loaded cterm.Config
	require.NoError(t, yconf.Read(&loaded, cfgPath))
	require.Equal(t, sw.cfg.Theme.Name, loaded.Theme.Name)
	th, err := cterm.ResolveTheme(loaded.Theme)
	require.NoError(t, err)
	require.Equal(t, want, slot.Get(&th), "цвет сохранился в теме")

	// Явное «Сохранить тему» под именем встроенной темы: файл создан и
	// применяется после перезапуска (сценарий из бага 0137). Поле имени
	// создаётся при построении вкладки «Цвета».
	sw.page(cterm.GroupColors)
	require.NotNil(t, sw.themeName, "поле имени темы")
	sw.themeName.SetText("dark")
	slot.Set(&sw.theme, color.RGBA{0x44, 0x55, 0x66, 0xff})
	require.NoError(t, sw.theme.Build())
	sw.saveTheme()
	sw.save(false)
	var again cterm.Config
	require.NoError(t, yconf.Read(&again, cfgPath))
	th2, err := cterm.ResolveTheme(again.Theme)
	require.NoError(t, err)
	require.Equal(t, color.RGBA{0x44, 0x55, 0x66, 0xff}, slot.Get(&th2),
		"сохранение под именем встроенной темы применяется")

	// Правок нет - новый файл темы не создаётся.
	before, _ := filepath.Glob(filepath.Join(dir, ".config", "cterm",
		"themes", "*"))
	sw.save(false)
	after, _ := filepath.Glob(filepath.Join(dir, ".config", "cterm",
		"themes", "*"))
	require.Len(t, after, len(before), "без правок тема не перезаписывается")
}

// Test_Settings_PreviewPerWordColors - образец темы в окне настроек красит
// каждое слово СВОИМ цветом палитры (замечание пользователя 2026.11.27:
// строка «red green blue yellow» выводилась одним красным, и это читалось
// как ошибка вывода цветов). Тест падает на прежней версии: все слова
// строки брали один слот Normal[1].
func Test_Settings_PreviewPerWordColors(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, ".config"))
	app := test.NewApp()
	t.Cleanup(app.Quit)

	st := &cterm.App{Config: cterm.DefaultConfig()}
	sw := newSettingsWindow(st, nil, nil)
	sw.win = app.NewWindow("settings")
	t.Cleanup(sw.win.Close)

	// Образец строится вместе с вкладкой «Цвета».
	sw.page(cterm.GroupColors)
	if !require.True(t, len(sw.previewWords) > 0, "образец темы пуст") {
		return
	}

	// Цвета слов сверяются с ОПИСАНИЕМ полей редактора цветов, а не с
	// жёстко прописанной таблицей: источник истины один.
	slotColor := func(key string) color.RGBA {
		for _, s := range cterm.ThemeSlots() {
			if s.Key == key {
				return s.Get(&sw.theme)
			}
		}
		t.Fatalf("слота %q нет в ThemeSlots", key)
		return color.RGBA{}
	}
	wordColor := func(text string) color.RGBA {
		for _, w := range sw.previewWords {
			if w.text.Text == text {
				c, _ := w.text.Color.(color.RGBA)
				return c
			}
		}
		t.Fatalf("слова %q нет в образце", text)
		return color.RGBA{}
	}

	for _, c := range []struct{ word, key string }{
		{"red", "normal.1"},
		{"green", "normal.2"},
		{"yellow", "normal.3"},
		{"blue", "normal.4"},
		{"magenta", "bright.5"},
		{"cyan", "bright.6"},
		{"white", "bright.7"},
	} {
		want := slotColor(c.key)
		require.Equal(t, want, wordColor(c.word),
			"слово %q должно брать цвет слота %s", c.word, c.key)
	}

	// Разные слова - разные цвета: именно этого не хватало (вся строка
	// была одного цвета).
	require.NotEqual(t, wordColor("red"), wordColor("green"))
	require.NotEqual(t, wordColor("green"), wordColor("blue"))

	// Живой предпросмотр: правка слота в редакторе меняет СВОЁ слово и не
	// трогает соседние.
	greenBefore := wordColor("green")
	want := color.RGBA{0x11, 0x22, 0x33, 0xff}
	for _, s := range cterm.ThemeSlots() {
		if s.Key == "normal.1" {
			s.Set(&sw.theme, want)
		}
	}
	require.NoError(t, sw.theme.Build())
	sw.refreshPreview()
	require.Equal(t, want, wordColor("red"), "правка Normal 1 видна в образце")
	require.Equal(t, greenBefore, wordColor("green"),
		"правка Normal 1 не должна менять слово green")
}

// EOF: "settings_test.go"

// Test_SettingsWindow_KeepsUIScale - регресс: масштаб UI, изменённый
// Ctrl+колесом/клавишами, живёт в состоянии окна (window.yaml), а окно
// настроек показывало значение из cterm.yaml (1.0). «Применить» после
// любой правки (например, смены типа звонка) «сбрасывал» масштаб к 1.0,
// и кегль терминала менялся (жалоба Автора 2026.12.03).
func Test_SettingsWindow_KeepsUIScale(t *testing.T) {
	st, w, _ := testSettingsApp(t)
	// Действующий масштаб - из состояния; в файле конфигурации 1.0.
	st.Config.UI.Scale = 1.25
	baseFont := st.FileConfig.Font.Size
	st.Config.Font.Size = baseFont * 1.25

	var applied *cterm.Config
	apply := func(c *cterm.Config, _ *vt.Theme) error {
		cc := *c
		cc.Font.Size = c.Font.Size * c.UI.Scale
		applied = &cc
		return applySettings(w, &cc, nil)
	}
	win := showSettingsWindow(st, w, apply)
	t.Cleanup(func() {
		if openSettings != nil {
			win.Close()
		}
		openSettings = nil
	})
	sw := openSettings
	require.NotNil(t, sw)

	// Ровно сценарий Автора: меняем только тип звонка.
	selectGroup(t, sw, cterm.GroupGeneral)
	sw.rows["terminal.bell"].obj.(*widget.Select).SetSelected("audible")
	sw.save(false)

	require.NotNil(t, applied)
	// applied - копия, которую приложение применяет к листам:
	// базовый кегль * действующий масштаб.
	require.Equal(t, 1.25, applied.UI.Scale,
		"окно настроек не должно сбрасывать действующий масштаб")
	require.Equal(t, baseFont*1.25, applied.Font.Size,
		"кегль листа = базовый * действующий масштаб")
	require.Equal(t, baseFont*1.25, w.Config().Font.Size,
		"кегль терминала не изменился после смены звонка")
	require.Equal(t, fyneterm.BellAudible, w.Config().BellMode)
}
