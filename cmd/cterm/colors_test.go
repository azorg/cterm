// File: "colors_test.go"

//go:build gui

package main

import (
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2/lang"

	"github.com/azorg/cterm"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// Test_ColorPicker - состояние выбора цвета (SPEC U2 п.5): hex-поле и
// ползунки синхронизированы, неверный ввод игнорируется, прозрачность
// сохраняется.
func Test_ColorPicker(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	initial := color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff}
	p := newColorPicker(initial)
	require.Equal(t, initial, p.Color())
	require.Equal(t, "#112233", p.entry.Text)

	// Ввод hex обновляет ползунки.
	p.SetHex("#ff8000")
	require.Equal(t, uint8(0xff), p.Color().R)
	require.Equal(t, uint8(0x80), p.Color().G)
	require.Equal(t, float64(0xff), p.r.Value)
	require.Equal(t, float64(0x80), p.g.Value)

	// Ползунки обновляют hex-поле.
	p.SetRGB(1, 2, 3)
	require.Equal(t, "#010203", p.entry.Text)
	require.Equal(t, color.RGBA{R: 1, G: 2, B: 3, A: 0xff}, p.Color())

	// Значения вне диапазона зажимаются, мусор в hex игнорируется.
	p.SetRGB(-5, 300, 42)
	require.Equal(t, uint8(0), p.Color().R)
	require.Equal(t, uint8(255), p.Color().G)
	p.SetHex("not-a-color")
	require.Equal(t, uint8(255), p.Color().G, "неверный ввод не применяется")
	p.SetHex("#abc")
	require.Equal(t, color.RGBA{R: 0xaa, G: 0xbb, B: 0xcc, A: 0xff}, p.Color())

	// Прозрачность исходного цвета сохраняется.
	half := newColorPicker(color.RGBA{R: 0x10, G: 0x20, B: 0x30, A: 0x80})
	half.SetHex("#ffffff")
	require.Equal(t, uint8(0x80), half.Color().A, "альфа не теряется")
}

// Test_ShowColorPicker - диалог создаётся и безопасен без окна.
func Test_ShowColorPicker(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("colors")
	t.Cleanup(win.Close)

	initial := color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff}
	pop := showColorPicker(win, "Background color", initial, nil)
	require.NotNil(t, pop)
	pop.Hide()

	require.Nil(t, showColorPicker(nil, "x", initial, nil),
		"без окна диалог не создаётся")
}

// Test_ThemeExportImport - экспорт темы в файл и импорт обратно (SPEC U2
// п.5): файл создаётся, читается, цвета совпадают.
func Test_ThemeExportImport(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "exported.yaml")

	th, ok := vt.BuiltinTheme("dark")
	require.True(t, ok)
	th.Normal[3] = color.RGBA{R: 0xde, G: 0xad, B: 0xbe, A: 0xff}

	require.NoError(t, cterm.SaveThemeFile(path, th))
	info, err := os.Stat(path)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o600), info.Mode().Perm())

	back, err := cterm.LoadThemeFile(path)
	require.NoError(t, err)
	require.Equal(t, th.Normal[3], back.Normal[3])
	require.Equal(t, th.Background, back.Background)
}

// Test_ThemePathDialog - диалог пути для импорта/экспорта: без окна -
// nil, путь по умолчанию для имени темы.
func Test_ThemePathDialog(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("path")
	t.Cleanup(win.Close)

	pop := showThemePath(win, "Export theme to file",
		themeExportPath("cyberpunk"), func(string) {})
	require.NotNil(t, pop)
	entry := win.Canvas().Focused().(*keyedEntry)
	require.Equal(t, filepath.Join(cterm.ThemeDir(), "cyberpunk.yaml"), entry.Text)
	fallback := filepath.Join(cterm.ThemeDir(), "theme.yaml")
	require.Equal(t, fallback, entry.PlaceHolder)
	require.Equal(t, fallback, themeExportPath("  "))
	pop.Hide()
	require.Nil(t, showThemePath(nil, "x", "", nil))
}

// Test_SettingsWindow_ThemeImportExport - вкладка «Цвета» содержит кнопки
// выбора цвета на каждый слот и импорт/экспорт темы (SPEC U2 п.5).
func Test_SettingsWindow_ThemeImportExport(t *testing.T) {
	st, w, _ := testSettingsApp(t)
	win := showSettingsWindow(st, w, nil)
	t.Cleanup(func() {
		win.Close()
		openSettings = nil
	})

	sw := openSettings
	require.NotNil(t, sw)
	selectGroup(t, sw, cterm.GroupColors)
	require.Equal(t, len(cterm.ThemeSlots()), len(sw.themeRows),
		"поле на каждый цветовой слот")

	// Импорт из файла обновляет редактор и тему терминала.
	th, ok := vt.BuiltinTheme("light")
	require.True(t, ok)
	path := filepath.Join(t.TempDir(), "imported.yaml")
	require.NoError(t, cterm.SaveThemeFile(path, th))
	sw.importThemeFrom(path)
	require.Equal(t, th.Background, sw.theme.Background,
		"тема редактора обновлена")
	require.Contains(t, sw.status.Text, lang.L("Theme imported from "))

	// Экспорт пишет файл и сообщает путь; ошибка - в строку состояния.
	out := filepath.Join(t.TempDir(), "out.yaml")
	sw.exportThemeTo(out)
	require.Contains(t, sw.status.Text, lang.L("Theme exported to "))
	_, err := os.Stat(out)
	require.NoError(t, err)

	sw.exportThemeTo(filepath.Join(t.TempDir(), "no", "dir", "x.yaml"))
	require.Contains(t, sw.status.Text, lang.L("Error: "))
}

// Test_ColorPicker_FitsMobile - регресс бага 0135: на планшете диалог
// выбора цвета сжимался до MinSize (232 px), ползунок R/G/B получался ~75 px
// и «обрезался» — выбрать оттенок пальцем было нельзя. Теперь размер
// диалога задаётся от канвы (320..560), ползунки заметно шире, содержимое
// прокручивается.
func Test_ColorPicker_FitsMobile(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("colors")
	t.Cleanup(win.Close)

	// Логическая канва планшета NS220 при автоподборе масштаба.
	win.Resize(fyne.NewSize(810, 1297))
	pop := showColorPicker(win, "Цвет фона", color.RGBA{1, 2, 3, 255}, nil)
	require.NotNil(t, pop)
	t.Cleanup(pop.Hide)

	size := pop.Size()
	require.True(t, size.Width >= 320 && size.Width <= 560,
		"диалог шире MinSize: %v", size)
	require.True(t, size.Width <= win.Canvas().Size().Width,
		"диалог не шире канвы")
	require.True(t, size.Height <= win.Canvas().Size().Height,
		"диалог не выше канвы")

	// Ползунки: видны и достаточно широкие для пальца.
	sliders := colorPickerSliders(pop)
	require.Len(t, sliders, 3, "R/G/B на месте")
	for i, sl := range sliders {
		require.True(t, sl.Size().Width >= 150,
			"ползунок %d шириной %v: должно быть >= 150", i,
			sl.Size().Width)
		require.True(t, sl.Visible(), "ползунок %d виден", i)
	}
}

// Test_ColorPickerSize - размер диалога: доля канвы, но 320..560; на
// узкой/маленькой канве не больше неё.
func Test_ColorPickerSize(t *testing.T) {
	content := fyne.NewSize(232, 234)
	cases := []struct {
		canvas fyne.Size
		wantW  float32
		maxW   float32
	}{
		{fyne.NewSize(810, 1297), 560, 560},
		{fyne.NewSize(480, 800), 432, 432},
		{fyne.NewSize(360, 640), 324, 324},
		{fyne.NewSize(200, 300), 184, 184},
	}
	for _, c := range cases {
		got := colorPickerSize(c.canvas, content)
		require.True(t, got.Width <= c.maxW && got.Width >= c.wantW-1,
			"канва %v -> ширина %v", c.canvas, got.Width)
		require.True(t, got.Width <= c.canvas.Width,
			"не шире канвы: %v", got.Width)
		require.True(t, got.Height <= c.canvas.Height,
			"не выше канвы: %v", got.Height)
	}
}

// colorPickerSliders достаёт ползунки R/G/B из содержимого диалога.
func colorPickerSliders(pop *widget.PopUp) []*widget.Slider {
	var out []*widget.Slider
	var walk func(o fyne.CanvasObject)
	walk = func(o fyne.CanvasObject) {
		switch v := o.(type) {
		case *widget.Slider:
			out = append(out, v)
		case *keyedSlider:
			out = append(out, v.Slider)
		case *fyne.Container:
			for _, c := range v.Objects {
				walk(c)
			}
		case *container.Scroll:
			walk(v.Content)
		}
	}
	if pop != nil && pop.Content != nil {
		walk(pop.Content)
	}
	return out
}

// Test_SettingsWindow_ColorEditNoLive - регресс бага 0051: правка
// отдельного цвета в редакторе «Цветов» меняет только образец; терминал
// перекрашивается по «Применить»/«ОК».
func Test_SettingsWindow_ColorEditNoLive(t *testing.T) {
	st, w, _ := testSettingsApp(t)
	win := showSettingsWindow(st, w, testApply(w))
	t.Cleanup(func() {
		win.Close()
		openSettings = nil
	})
	sw := openSettings
	require.NotNil(t, sw)
	selectGroup(t, sw, cterm.GroupColors)
	base := w.Terminal().Theme().Background

	row := sw.themeRows[cterm.ThemeSlots()[0].Key]
	require.NotNil(t, row, "нет поля первого слота")
	slot := cterm.ThemeSlots()[0]
	before := slot.Get(&sw.theme)
	row.SetText("#123456")
	require.NotEqual(t, before, slot.Get(&sw.theme), "черновик изменён")
	require.Equal(t, base, w.Terminal().Theme().Background,
		"терминал не перекрашивается до «Применить»")
	sw.save(false)
	require.NotEqual(t, base, w.Terminal().Theme().Background,
		"цвет применился по кнопке")
}

// Test_SettingsWindow_ColorsThemeSelect - на вкладке «Цвета» тема
// выбирается из ВЫПАДАЮЩЕГО СПИСКА (как и в «Внешнем виде»), а не
// набором текста: выбор сразу загружает тему в редактор и в терминал.
func Test_SettingsWindow_ColorsThemeSelect(t *testing.T) {
	st, w, _ := testSettingsApp(t)
	win := showSettingsWindow(st, w, nil)
	t.Cleanup(func() {
		win.Close()
		openSettings = nil
	})
	sw := openSettings
	require.NotNil(t, sw)
	selectGroup(t, sw, cterm.GroupColors)

	require.NotNil(t, sw.themeSelect, "нет выпадающего списка тем")
	for _, name := range []string{"dark", "light", "gost", "cyberpunk"} {
		require.Contains(t, sw.themeSelect.Options, name,
			"тема %q в списке", name)
	}

	// Выбор «light»: редактор переключился на неё, терминал - только по
	// «Применить»/«ОК» (баг 0051).
	light, ok := vt.BuiltinTheme("light")
	require.True(t, ok)
	sw.themeSelect.SetSelected("light")
	require.Equal(t, light.Background, sw.theme.Background,
		"тема в редакторе")
	require.Equal(t, "light", sw.themeName.Text, "имя для сохранения")
	require.NotEqual(t, light.Background, w.Terminal().Theme().Background,
		"до «Применить» терминал не перекрашивается")
	require.Contains(t, sw.status.Text, "light")

	// Выбор темы - это настройка: Apply не должен возвращать прежнюю
	// (баг 0043).
	require.Equal(t, "light", sw.cfg.Theme.Name,
		"тема записана в конфигурацию окна настроек")
	require.Equal(t, "", sw.cfg.Theme.File,
		"файл темы снят, иначе имя игнорируется")
}

// EOF: "colors_test.go"
