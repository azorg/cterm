// File: "fonts_test.go"

package cterm

import (
	"strings"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_ParseFontFamilies - разбор вывода fc-list: семейства через
// запятую, дубликаты и пустые строки отбрасываются, сортировка без учёта
// регистра (SPEC U2 п.6).
// spec: U5
func Test_ParseFontFamilies(t *testing.T) {
	out := "DejaVu Sans Mono,DejaVu Sans Mono Book\n" +
		"\n" +
		"Terminus (TTF)\n" +
		"JetBrains Mono\n" +
		"DejaVu Sans Mono\n" +
		"  \n"
	got := parseFontFamilies(out)
	require.Equal(t, []string{
		"DejaVu Sans Mono",
		"DejaVu Sans Mono Book",
		"JetBrains Mono",
		"Terminus (TTF)",
	}, got)

	require.Equal(t, 0, len(parseFontFamilies("")))
	require.Equal(t, 0, len(parseFontFamilies("\n\n   \n\t\n")))
}

// Test_FontFamilies_CalledOnce - системный перечислитель вызывается один
// раз на процесс (окно настроек пересобирает форму многократно).
// spec: U5
func Test_FontFamilies_CalledOnce(t *testing.T) {
	calls := 0
	oldRun := runFontList
	runFontList = func() []string {
		calls++
		return []string{"B Mono", "A Mono"}
	}
	resetFontsCache()
	t.Cleanup(func() {
		runFontList = oldRun
		resetFontsCache()
	})

	first := FontFamilies()
	second := FontFamilies()
	require.Equal(t, 1, calls, "перечислитель должен вызываться один раз")
	require.Equal(t, first, second)
	require.Equal(t, []string{"B Mono", "A Mono"}, first,
		"порядок задаёт перечислитель (parse сортирует только свой ввод)")
}

// Test_FontFileFor - путь к файлу шрифта по семейству: запрос к
// fontconfig, кэш (на список семейств в диалоге) и пустое семейство.
// spec: U5
func Test_FontFileFor(t *testing.T) {
	old := runFontMatch
	t.Cleanup(func() { runFontMatch = old; resetFontsCache() })
	resetFontsCache()

	var calls int
	runFontMatch = func(family string) string {
		calls++
		if family == "Known" {
			return "/usr/share/fonts/Known.ttf"
		}
		return ""
	}

	require.Equal(t, "/usr/share/fonts/Known.ttf", FontFileFor("Known"))
	require.Equal(t, "/usr/share/fonts/Known.ttf", FontFileFor("Known"))
	require.Equal(t, 1, calls, "путь кэшируется по семейству")
	require.Equal(t, "", FontFileFor(""))
	require.Equal(t, "", FontFileFor("  "))
	require.Equal(t, 1, calls, "пустое семейство не спрашивает fontconfig")
	require.Equal(t, "", FontFileFor("Unknown"))
	require.Equal(t, 2, calls)
}

// Test_FontFileForStyle - файл шрифта с начертанием: образец в диалоге
// должен быть жирным/курсивом, а не всегда regular.
// spec: U5
func Test_FontFileForStyle(t *testing.T) {
	old := runFontMatch
	t.Cleanup(func() { runFontMatch = old; resetFontsCache() })
	resetFontsCache()

	var patterns []string
	runFontMatch = func(pattern string) string {
		patterns = append(patterns, pattern)
		return "/fonts/" + pattern + ".ttf"
	}

	require.Equal(t, "/fonts/DejaVu Sans Mono.ttf",
		FontFileForStyle("DejaVu Sans Mono", "regular"))
	require.Equal(t, "/fonts/DejaVu Sans Mono:style=Bold.ttf",
		FontFileForStyle("DejaVu Sans Mono", "bold"))
	require.Equal(t, "/fonts/DejaVu Sans Mono:style=Italic.ttf",
		FontFileForStyle("DejaVu Sans Mono", "italic"))
	require.Equal(t, "/fonts/DejaVu Sans Mono:style=Bold Italic.ttf",
		FontFileForStyle("DejaVu Sans Mono", "bold-italic"))
	// Пустое начертание - как обычный шрифт семейства.
	require.Equal(t, "/fonts/DejaVu Sans Mono.ttf",
		FontFileForStyle("DejaVu Sans Mono", ""))
	require.Equal(t, "", FontFileForStyle("", "bold"))

	// Повторный запрос берётся из кэша.
	before := len(patterns)
	require.Equal(t, "/fonts/DejaVu Sans Mono:style=Bold.ttf",
		FontFileForStyle("DejaVu Sans Mono", "bold"))
	require.Equal(t, before, len(patterns), "шаблон кэшируется")
}

// Test_FontFileExtensions - диалог выбора файла шрифта фильтрует
// ровно те форматы, которые разбирает загрузчик pkg/fyneterm
// (sfnt: TTF/OTF + коллекции TTC).
// spec: U5
func Test_FontFileExtensions(t *testing.T) {
	require.Equal(t, []string{".ttf", ".otf", ".ttc"}, FontFileExtensions())
}

// Test_FontFamilies_Empty - без перечислителя (не-Linux/нет fc-list)
// список пуст: окно настроек оставляет свободный ввод семейства.
// spec: U5
func Test_FontFamilies_Empty(t *testing.T) {
	oldRun := runFontList
	runFontList = func() []string { return nil }
	resetFontsCache()
	t.Cleanup(func() {
		runFontList = oldRun
		resetFontsCache()
	})

	require.Equal(t, 0, len(FontFamilies()))
	require.Equal(t, SettingString, fontFamilyKind(),
		"без списка семейство вводится текстом")
}

// Test_FontFamilies_ListKind - при наличии списка поле становится
// выпадающим списком.
// spec: U5
func Test_FontFamilies_ListKind(t *testing.T) {
	oldRun := runFontList
	runFontList = func() []string { return []string{"Mono A", "Mono B"} }
	resetFontsCache()
	t.Cleanup(func() {
		runFontList = oldRun
		resetFontsCache()
	})

	require.True(t, len(FontFamilies()) == 2)
	require.Equal(t, SettingEnum, fontFamilyKind())

	for _, s := range Settings() {
		if s.Key == "font.family" {
			require.Equal(t, SettingEnum, s.Kind)
			require.True(t, strings.Join(s.Options, "") != "",
				"в списке должны быть семейства")
			return
		}
	}
	t.Fatal("настройка font.family не найдена")
}

// EOF: "fonts_test.go"
