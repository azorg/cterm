// File: "fonts.go"

package cterm

import (
	"context"
	"os/exec"
	"sort"
	"strings"
	"sync"
	"time"
)

// fontListTimeout - предел ожидания fc-list: внешняя утилита не должна
// подвешивать окно настроек (как и xwd/wallpaper, SPEC W7).
const fontListTimeout = 2 * time.Second

// runFontList выполняет системный перечислитель шрифтов (Linux:
// fc-list); подменяется в тестах.
var runFontList = listFontsFS

// fontsCache кэширует список моноширинных семейств: окно настроек
// вызывает FontFamilies на каждую сборку формы.
var (
	fontsMu     sync.Mutex
	fontsLoaded bool
	fontsCache  []string
)

// FontFamilies возвращает список моноширинных семейств шрифтов системы
// (для выпадающего списка в окне настроек, SPEC U2 п.6).
//
// Список кэшируется на время работы процесса; на платформах без
// перечислителя возвращается nil - тогда окно настроек оставляет поле
// ввода семейства свободным.
func FontFamilies() []string {
	fontsMu.Lock()
	defer fontsMu.Unlock()
	if !fontsLoaded {
		fontsCache = runFontList()
		fontsLoaded = true
	}
	return fontsCache
}

// runFontMatch находит файл шрифта для семейства (Linux: fc-match);
// подменяется в тестах.
var runFontMatch = matchFontFileFS

// fontFiles кэширует путь к файлу шрифта по семейству: диалог шрифта
// спрашивает его на каждую строку списка семейств.
var (
	fontFilesMu sync.Mutex
	fontFiles   = make(map[string]string)
)

// FontFileFor возвращает путь к файлу шрифта для семейства через
// fontconfig (`fc-match -f %{file}`); пустая строка - семейство
// неизвестно или fontconfig недоступен.
//
// Нужен, чтобы предпросмотр в диалоге рисовался ВЫБРАННЫМ шрифтом
// (canvas.Text.FontSource) и каждое семейство в списке выводилось своим
// начертанием (SPEC W2a, замечание пользователя 2026.11.21).
func FontFileFor(family string) string {
	family = strings.TrimSpace(family)
	if family == "" {
		return ""
	}
	fontFilesMu.Lock()
	defer fontFilesMu.Unlock()
	if path, ok := fontFiles[family]; ok {
		return path
	}
	path := runFontMatch(family)
	fontFiles[family] = path
	return path
}

// FontFileForStyle возвращает файл шрифта семейства с начертанием
// (regular|bold|italic|bold-italic) - образец в диалоге должен быть
// жирным/курсивом, как выбранный стиль, а не всегда regular.
func FontFileForStyle(family, style string) string {
	family = strings.TrimSpace(family)
	if family == "" {
		return ""
	}
	pattern := family
	switch style {
	case "bold":
		pattern += ":style=Bold"
	case "italic":
		pattern += ":style=Italic"
	case "bold-italic":
		pattern += ":style=Bold Italic"
	}
	if pattern == family {
		return FontFileFor(family)
	}
	fontFilesMu.Lock()
	defer fontFilesMu.Unlock()
	if path, ok := fontFiles[pattern]; ok {
		return path
	}
	path := runFontMatch(pattern)
	fontFiles[pattern] = path
	return path
}

// matchFontFileFS спрашивает fontconfig о файле шрифта.
func matchFontFileFS(family string) string {
	path, err := exec.LookPath("fc-match")
	if err != nil {
		return ""
	}
	// fontconfig принимает "--" как конец опций: имя с ведущим дефисом
	// не станет флагом (аудит AUD-2-36). CommandContext снимает гонку
	// Process.Kill при раннем таймауте.
	ctx, cancel := context.WithTimeout(context.Background(), fontListTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "--", "-f", "%{file}", family)
	cmd.WaitDelay = time.Second
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// FontFileExtensions возвращает расширения файлов шрифта, которые
// понимает загрузчик pkg/fyneterm (font.file, SPEC W2a): по ним
// фильтруется диалог выбора файла шрифта.
func FontFileExtensions() []string {
	return []string{".ttf", ".otf", ".ttc"}
}

// resetFontsCache сбрасывает кэш списка шрифтов (используется тестами).
func resetFontsCache() {
	fontsMu.Lock()
	fontsLoaded = false
	fontsCache = nil
	fontsMu.Unlock()
	fontFilesMu.Lock()
	fontFiles = make(map[string]string)
	fontFilesMu.Unlock()
}

// parseFontFamilies разбирает вывод `fc-list :spacing=mono family`.
//
// Каждая строка - список семейств через запятую (у шрифта бывают
// локализованные имена); дубликаты убираются, регистр сохраняется,
// результат сортируется без учёта регистра.
func parseFontFamilies(out string) []string {
	seen := make(map[string]bool)
	var list []string
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		for _, name := range strings.Split(line, ",") {
			name = strings.TrimSpace(name)
			if name == "" || seen[name] {
				continue
			}
			seen[name] = true
			list = append(list, name)
		}
	}
	sort.Slice(list, func(i, j int) bool {
		return strings.ToLower(list[i]) < strings.ToLower(list[j])
	})
	return list
}

// listFontsFS перечисляет моноширинные семейства через fontconfig.
func listFontsFS() []string {
	path, err := exec.LookPath("fc-list")
	if err != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), fontListTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, ":spacing=mono", "family")
	cmd.WaitDelay = time.Second
	out, err := cmd.Output()
	if err != nil {
		return nil
	}
	return parseFontFamilies(string(out))
}

// EOF: "fonts.go"
