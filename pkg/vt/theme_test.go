// File: "theme_test.go"

package vt

import (
	"image/color"
	"math"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_Theme_Builtin проверяет встроенные темы и палитру 256 цветов.
func Test_Theme_Builtin(t *testing.T) {
	names := BuiltinThemeNames()
	// Список показа и карта тем - одно и то же множество: иначе тема
	// есть в --theme-list, но не выбирается (или наоборот).
	require.Equal(t, len(StandardThemeNames), len(names),
		"builtinThemes и StandardThemeNames расходятся")
	for _, n := range StandardThemeNames {
		require.Contains(t, names, n, "тема %q из списка показа", n)
	}
	for _, n := range names {
		th, ok := BuiltinTheme(n)
		require.True(t, ok, n)
		require.Equal(t, n, th.Name)
		require.NoError(t, th.Build())

		// 16 базовых цветов взяты из темы.
		require.Equal(t, th.Normal[0], th.Palette[0])
		require.Equal(t, th.Bright[7], th.Palette[15])

		// Куб 6x6x6: 16 -> чёрный, 231 -> белый.
		require.Equal(t, color.RGBA{R: 0, G: 0, B: 0, A: 0xff}, th.Palette[16])
		require.Equal(t, color.RGBA{R: 255, G: 255, B: 255, A: 0xff}, th.Palette[231])
		// Серая шкала: 232 -> 8, 255 -> 238.
		require.Equal(t, uint8(8), th.Palette[232].R)
		require.Equal(t, uint8(238), th.Palette[255].R)
	}

	// Тема по умолчанию - classic (палитра классических
	// эмуляторов, SPEC W6, баг 0020).
	def := DefaultTheme()
	require.Equal(t, "classic", def.Name)
}

// Test_Theme_GreenUnixName проверяет переименование "green_unix" ->
// "green-unix": актуальное имя в списке тем, старое работает как
// совместимый псевдоним и в списках не показывается.
func Test_Theme_GreenUnixName(t *testing.T) {
	require.Contains(t, StandardThemeNames, "green-unix")
	require.NotContains(t, BuiltinThemeNames(), "green_unix")
	for _, n := range BuiltinThemeNames() {
		require.NotContains(t, n, "_", "имена тем пишутся через дефис: %q", n)
	}

	th, ok := BuiltinTheme("green-unix")
	require.True(t, ok)
	require.Equal(t, "green-unix", th.Name)

	// Псевдоним: конфигурации и файлы состояния со старым именем
	// продолжают работать и дают ту же тему.
	old, ok := BuiltinTheme("green_unix")
	require.True(t, ok, "старое имя должно остаться совместимым")
	require.Equal(t, th.Name, old.Name)
	require.Equal(t, th.Background, old.Background)
	require.Equal(t, th.Foreground, old.Foreground)

	_, ok = BuiltinTheme("green unix")
	require.False(t, ok, "произвольные варианты имени не принимаются")
}

// Test_Theme_Unknown проверяет запрос несуществующей темы.
func Test_Theme_Unknown(t *testing.T) {
	_, ok := BuiltinTheme("no-such-theme")
	require.False(t, ok)
}

// Test_Theme_BadPalette проверяет отказ на неполной палитре.
func Test_Theme_BadPalette(t *testing.T) {
	th := Theme{Name: "broken", Normal: make([]color.RGBA, 4), Bright: make([]color.RGBA, 8)}
	require.ErrorIs(t, th.Build(), ErrBadTheme)
}

// Test_Theme_YAML проверяет сериализацию и чтение темы.
func Test_Theme_YAML(t *testing.T) {
	th, ok := BuiltinTheme("cyberpunk")
	require.True(t, ok)

	data, err := MarshalTheme(th)
	require.NoError(t, err)
	require.Contains(t, string(data), "name: cyberpunk")

	back, err := LoadTheme(data)
	require.NoError(t, err)
	require.Equal(t, th.Name, back.Name)
	require.Equal(t, th.Background, back.Background)
	require.Equal(t, th.Normal[3], back.Normal[3])
	require.Equal(t, th.Palette[200], back.Palette[200])
}

// Test_Theme_LoadBadYAML проверяет ошибку на мусоре.
func Test_Theme_LoadBadYAML(t *testing.T) {
	_, err := LoadTheme([]byte("::: not yaml :::"))
	require.ErrorIs(t, err, ErrBadTheme)
}

// Test_Theme_Opacity проверяет псевдопрозрачность фона.
func Test_Theme_Opacity(t *testing.T) {
	th, _ := BuiltinTheme("dark")
	th.Opacity = 0.5
	require.NoError(t, th.Build())
	bg := th.BackgroundColor()
	require.True(t, bg.A > 0 && bg.A < 0xff, "альфа фона должна быть промежуточной")

	th.Opacity = 1
	require.NoError(t, th.Build())
	require.Equal(t, uint8(0xff), th.BackgroundColor().A)
}

// Test_Theme_Color проверяет разбор упакованных цветов с палитрой.
func Test_Theme_Color(t *testing.T) {
	th, _ := BuiltinTheme("light")
	def := color.RGBA{R: 1, G: 2, B: 3, A: 0xff}

	got := th.Color(colorNone, def)
	require.Equal(t, def, got)

	got = th.Color(PaletteColor(2), def)
	require.Equal(t, th.Normal[2], got)

	got = th.Color(RGBColor(9, 8, 7), def)
	require.Equal(t, color.RGBA{R: 9, G: 8, B: 7, A: 0xff}, got)
}

// Test_Theme_Clone проверяет независимость копий.
func Test_Theme_Clone(t *testing.T) {
	th := DefaultTheme()
	c := th.Clone()
	c.Normal[0] = color.RGBA{R: 1, A: 0xff}
	require.NotEqual(t, th.Normal[0], c.Normal[0])
}

// Test_Theme_Popular - популярные палитры из коробки (SPEC W6):
// Dracula, Gruvbox, Nord, Catppuccin, Tokyo Night, One Dark, One Half.
//
// Проверяются не «красивость», а инварианты: полный набор 16 цветов ANSI,
// читаемый контраст текста и курсора (WCAG: 4.5:1 и 3:1), различимый
// яркий чёрный (иначе приглушённый текст сливается с обычным),
// полупрозрачное выделение и сохранение темы в файл без потерь.
func Test_Theme_Popular(t *testing.T) {
	want := map[string]string{
		"dracula":     "Dracula",
		"gruvbox":     "Gruvbox",
		"nord":        "Nord",
		"catppuccin":  "Catppuccin",
		"tokyo-night": "Tokyo Night",
		"one-dark":    "One Dark",
		"one-half":    "One Half",
	}
	names := BuiltinThemeNames()
	for name, title := range want {
		t.Run(name, func(t *testing.T) {
			require.Contains(t, names, name, "%s должна быть встроенной", title)
			th, ok := BuiltinTheme(name)
			require.True(t, ok, "%s: тема не найдена", title)
			require.Equal(t, name, th.Name)
			require.True(t, th.Description != "", "нужно описание для --theme-list")

			require.Equal(t, 8, len(th.Normal), "8 нормальных цветов ANSI")
			require.Equal(t, 8, len(th.Bright), "8 ярких цветов ANSI")
			require.NoError(t, th.Build())

			// Контраст: текст читается на фоне (WCAG AA).
			ratio := contrast(th.Foreground, th.Background)
			require.True(t, ratio >= 4.5,
				"%s: контраст текста %.2f < 4.5", title, ratio)
			// Курсор заметен на фоне.
			require.True(t, contrast(th.Cursor, th.Background) >= 3.0,
				"%s: курсор не виден на фоне", title)
			// Выделение полупрозрачное, но заметное.
			require.True(t, th.Selection.A > 0x20 && th.Selection.A < 0xff,
				"%s: альфа выделения %#x", title, th.Selection.A)
			// Яркий чёрный отличается от обычного: иначе «приглушённый»
			// текст не отличить от обычного.
			require.NotEqual(t, th.Normal[0], th.Bright[0],
				"%s: яркий чёрный совпадает с обычным", title)
			// Восемь нормальных цветов различимы между собой.
			for i := 0; i < 8; i++ {
				for j := i + 1; j < 8; j++ {
					require.NotEqual(t, th.Normal[i], th.Normal[j],
						"%s: цвета %d и %d совпадают", title, i, j)
				}
			}

			// Палитра 256 цветов строится из 16 базовых.
			require.Equal(t, th.Normal[0], th.Palette[0])
			require.Equal(t, th.Bright[7], th.Palette[15])

			// Сохранение/чтение файла темы без потерь.
			data, err := MarshalTheme(th)
			require.NoError(t, err)
			back, err := LoadTheme(data)
			require.NoError(t, err)
			require.Equal(t, th.Background, back.Background)
			require.Equal(t, th.Foreground, back.Foreground)
			require.Equal(t, th.Normal[4], back.Normal[4])
			require.Equal(t, th.Bright[2], back.Bright[2])
		})
	}
}

// relLuminance - относительная яркость цвета (WCAG 2.1).
func relLuminance(c color.RGBA) float64 {
	lin := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.03928 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}

// contrast - отношение контраста двух цветов (1..21).
func contrast(a, b color.RGBA) float64 {
	la, lb := relLuminance(a), relLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// Test_Theme_TabColors - у каждой встроенной темы есть цвета панели
// вкладок: активная плашка контрастна фону, крестик читается; старые/
// пользовательские темы без tab-* получают их из background/foreground
// (баг 2026.11.20: на GOST вкладка сливалась с фоном).
func Test_Theme_TabColors(t *testing.T) {
	lum := func(c color.RGBA) float64 {
		return 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
	}
	dist := func(a, b color.RGBA) float64 {
		dr := float64(a.R) - float64(b.R)
		dg := float64(a.G) - float64(b.G)
		db := float64(a.B) - float64(b.B)
		return dr*dr + dg*dg + db*db
	}
	for _, name := range StandardThemeNames {
		th, ok := BuiltinTheme(name)
		require.True(t, ok, name)
		require.Equal(t, uint8(0xff), th.TabActive.A, "%s: TabActive", name)
		require.Equal(t, uint8(0xff), th.TabActiveFg.A, "%s: TabActiveFg", name)
		require.True(t, dist(th.TabActive, th.Background) > 400,
			"%s: активная плашка должна отличаться от фона", name)
		require.True(t, dist(th.TabClose, th.Background) > 400,
			"%s: крестик должен отличаться от фона", name)
		// Текст на плашке читается: разница яркостей заметная.
		require.True(t, math.Abs(lum(th.TabActive)-lum(th.TabActiveFg)) > 60,
			"%s: контраст текста на активной вкладке", name)
	}

	// Старая тема без tab-*: Build выводит цвета, LoadTheme тоже.
	old := Theme{Name: "old", Background: rgb(0x101010),
		Foreground: rgb(0xEEEEEE),
		Normal:     make([]color.RGBA, 8), Bright: make([]color.RGBA, 8)}
	require.NoError(t, old.Build())
	require.NotEqual(t, color.RGBA{}, old.TabActive)
	require.NotEqual(t, old.Background, old.TabActive)
	require.NotEqual(t, old.Background, old.TabClose)

	// Пользовательские tab-* сохраняются при Marshal/Load.
	custom := rgb(0x123456)
	old.TabActive = custom
	data, err := MarshalTheme(old)
	require.NoError(t, err)
	got, err := LoadTheme(data)
	require.NoError(t, err)
	require.Equal(t, custom, got.TabActive)
}

// Test_Theme_GOST_TabColors - регресс на тему GOST: фон документа
// светлый, поэтому активная вкладка и крестик должны быть ТЁМНЫМИ
// (контраст), а не совпадать с фоном.
func Test_Theme_GOST_TabColors(t *testing.T) {
	th, ok := BuiltinTheme("gost")
	require.True(t, ok)
	require.NotEqual(t, th.Background, th.TabActive)
	require.NotEqual(t, th.Background, th.TabClose)
	// Светлый фон - тёмная плашка/крестик.
	require.True(t, th.TabActive.R < th.Background.R ||
		th.TabActive.G < th.Background.G ||
		th.TabActive.B < th.Background.B,
		"активная вкладка темнее фона GOST")
	require.True(t, th.TabClose.R < th.Background.R ||
		th.TabClose.G < th.Background.G ||
		th.TabClose.B < th.Background.B,
		"крестик темнее фона GOST")
}

// EOF: "theme_test.go"
