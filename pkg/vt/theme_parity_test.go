// File: "theme_parity_test.go"

package vt

import (
	"image/color"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// androidThemesPath - палитры Android-клиента (источник истины для шести
// «своих» тем: cterm переносил их 1:1).
const androidThemesPath = "../../android/common/src/main/java/org/legacyproject/" +
	"android/common/ui/term/TerminalTheme.kt"

// androidTheme - палитра, разобранная из Kotlin-исходника.
type androidTheme struct {
	bg, fg, cursor, selection uint32
	normal, bright            []uint32
}

// parseAndroidThemes вытаскивает палитры из TerminalTheme.kt.
//
// Разбор намеренно простой (регулярные выражения по тексту блока темы):
// файл - данные, а не код; тест падает, если формат поменялся, и это
// сигнал обновить парсер, а не «молча пропустить проверку».
func parseAndroidThemes(data string) map[string]androidTheme {
	themeRE := regexp.MustCompile(`(?s)id = "([^"]+)",(.*?)\n    \)`)
	fieldRE := regexp.MustCompile(`(?m)^\s*(background|foreground|cursor|selection) = 0x([0-9A-Fa-f]+)`)
	// Список заканчивается строкой с закрывающей скобкой в начале
	// строки: внутри элементов встречается ".toInt()" со скобкой и
	// запятой, поэтому ориентир - "\n" + пробелы + ")", а не просто
	// "),". Перевода строки после закрывающей скобки может не быть
	// (конец блока темы), поэтому завершающий "\n" не требуется.
	listRE := regexp.MustCompile(`(?s)(normal|bright) = listOf\((.*?)\n\s*\)`)
	hexRE := regexp.MustCompile(`0x([0-9A-Fa-f]+)`)

	out := make(map[string]androidTheme)
	for _, m := range themeRE.FindAllStringSubmatch(data, -1) {
		id, body := m[1], m[2]
		var th androidTheme
		for _, f := range fieldRE.FindAllStringSubmatch(body, -1) {
			v, err := strconv.ParseUint(f[2], 16, 32)
			if err != nil {
				continue
			}
			switch f[1] {
			case "background":
				th.bg = uint32(v)
			case "foreground":
				th.fg = uint32(v)
			case "cursor":
				th.cursor = uint32(v)
			case "selection":
				th.selection = uint32(v)
			}
		}
		for _, l := range listRE.FindAllStringSubmatch(body, -1) {
			var colors []uint32
			for _, h := range hexRE.FindAllStringSubmatch(l[2], -1) {
				v, err := strconv.ParseUint(h[1], 16, 32)
				if err != nil {
					continue
				}
				colors = append(colors, uint32(v))
			}
			if l[1] == "normal" {
				th.normal = colors
			} else {
				th.bright = colors
			}
		}
		out[id] = th
	}
	return out
}

// Test_Theme_AndroidParity - паритет шести «своих» тем с Android-клиентом
// (SPEC Q3): значения палитр в pkg/vt обязаны совпадать с
// android/.../TerminalTheme.kt байт в байт. Так расхождение (правка одной
// стороны) ловится тестом, а не глазами.
func Test_Theme_AndroidParity(t *testing.T) {
	path := filepath.FromSlash(androidThemesPath)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("нет исходника Android-тем: %v", err)
	}
	android := parseAndroidThemes(string(data))
	require.True(t, len(android) >= 6, "разобрано тем: %d", len(android))

	// Имена совпадают: Android id = наше имя темы.
	for id, want := range android {
		th, ok := BuiltinTheme(id)
		require.True(t, ok, "тема %q есть в Android, но нет в pkg/vt", id)
		require.Equal(t, want.bg, argb(th.Background), "%s: background", id)
		require.Equal(t, want.fg, argb(th.Foreground), "%s: foreground", id)
		require.Equal(t, want.cursor, argb(th.Cursor), "%s: cursor", id)
		require.Equal(t, want.selection, argb(th.Selection), "%s: selection", id)
		require.Equal(t, len(want.normal), len(th.Normal), "%s: normal", id)
		for i := range want.normal {
			require.Equal(t, want.normal[i], argb(th.Normal[i]),
				"%s: normal[%d]", id, i)
		}
		require.Equal(t, len(want.bright), len(th.Bright), "%s: bright", id)
		for i := range want.bright {
			require.Equal(t, want.bright[i], argb(th.Bright[i]),
				"%s: bright[%d]", id, i)
		}
	}
}

// Test_ParseAndroidThemes - сам парсер паритета тем: каждый список
// содержит ровно 8 цветов. Регресс: регулярное выражение обрезало
// список после первой строки элементов (6 цветов вместо 8), из-за чего
// Test_Theme_AndroidParity падал на всех темах.
func Test_ParseAndroidThemes(t *testing.T) {
	data, err := os.ReadFile(filepath.FromSlash(androidThemesPath))
	if err != nil {
		t.Skipf("нет исходника Android-тем: %v", err)
	}
	themes := parseAndroidThemes(string(data))
	require.True(t, len(themes) >= 6, "разобрано тем: %d", len(themes))
	for id, th := range themes {
		require.Equal(t, 8, len(th.normal), "%s: normal", id)
		require.Equal(t, 8, len(th.bright), "%s: bright", id)
	}
}

// argb упаковывает цвет в 0xAARRGGBB (как в Android).
func argb(c color.RGBA) uint32 {
	return uint32(c.A)<<24 | uint32(c.R)<<16 | uint32(c.G)<<8 | uint32(c.B)
}

// Test_Theme_OwnInvariants - инварианты для шести «своих» тем, как в
// Android-тесте TerminalThemeTest: читаемый контраст текста и курсора,
// полная палитра, цвета ANSI не совпадают с фоном.
func Test_Theme_OwnInvariants(t *testing.T) {
	for _, name := range []string{"dark", "light", "green-unix", "youth",
		"cyberpunk", "gost"} {
		t.Run(name, func(t *testing.T) {
			th, ok := BuiltinTheme(name)
			require.True(t, ok)
			require.NoError(t, th.Build())
			require.Equal(t, 8, len(th.Normal))
			require.Equal(t, 8, len(th.Bright))

			require.True(t, contrast(th.Foreground, th.Background) >= 4.5,
				"%s: контраст текста %.2f", name, contrast(th.Foreground, th.Background))
			require.True(t, contrast(th.Cursor, th.Background) >= 3.0,
				"%s: курсор не виден на фоне", name)
			for i, c := range append(append([]color.RGBA{}, th.Normal...),
				th.Bright...) {
				require.NotEqual(t, th.Background, c,
					"%s: цвет ANSI %d совпадает с фоном", name, i)
			}
		})
	}
}

// EOF: "theme_parity_test.go"
