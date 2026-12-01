// File: "manual.go"

package manual

/*
Встроенное руководство пользователя cterm (SPEC U11).

Документация лежит в этом же пакете двумя файлами на РУССКОМ и АНГЛИЙСКОМ
(cterm-manual-ru.md, cterm-manual-en.md) и встраивается в бинарь через
go:embed. Эти же исходники используются для сборки ODT/PDF (doc/manual),
поэтому текст существует в ОДНОМ месте - без копий.

Язык выбирается по локали (LANG/LC_ALL): ru* - русский, иначе АНГЛИЙСКИЙ
(он же по умолчанию). Ошибок при отсутствии перевода нет - просто
английский текст (SPEC Q9).
*/

import (
	_ "embed"
	"os"
	"strings"
)

//go:embed cterm-manual-ru.md
var ru string

//go:embed cterm-manual-en.md
var en string

// English - руководство на английском (по умолчанию).
func English() string { return en }

// Russian - руководство на русском.
func Russian() string { return ru }

// ForLocale возвращает руководство для локали (например "ru_RU.UTF-8" или
// "en_US.UTF-8"): русский только для ru*, иначе английский.
func ForLocale(locale string) string {
	if isRussian(locale) {
		return ru
	}
	return en
}

// ForEnv выбирает руководство по переменным окружения LC_ALL/LANG;
// при отсутствии/неизвестной локали - английский (SPEC Q9).
func ForEnv() string {
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(name); v != "" {
			return ForLocale(v)
		}
	}
	return en
}

// isRussian сообщает, что локаль русская.
func isRussian(locale string) bool {
	locale = strings.ToLower(strings.TrimSpace(locale))
	return strings.HasPrefix(locale, "ru") ||
		strings.Contains(locale, "_ru") || strings.Contains(locale, ".ru")
}

// WithBuildLine вставляет строку о сборке (версия, ревизия, время сборки)
// сразу ПОСЛЕ первого заголовка руководства.
//
// Зачем подстановка, а не строка в md-файле: cterm-manual-*.md - исходники
// одновременно для go:embed и для сборки ODT/PDF (make manual), поэтому
// номер, вписанный туда руками, неизбежно устаревает. Строку собирает
// бинарь из version при КАЖДОМ открытии справки - в ней всегда
// актуальная версия сборки, и её видно в том числе в скопированном тексте.
//
// Пустая строка line (или руководство без заголовка) - текст не меняется.
func WithBuildLine(md, line string) string {
	if line == "" || md == "" {
		return md
	}
	lines := strings.Split(md, "\n")
	for i, l := range lines {
		if !strings.HasPrefix(l, "# ") {
			continue
		}
		out := make([]string, 0, len(lines)+2)
		out = append(out, lines[:i+1]...)
		out = append(out, line)
		// Пустая строка-разделитель обычно уже есть после заголовка;
		// добавляем её только если её нет (иначе получился бы двойной
		// вертикальный отступ).
		if i+1 >= len(lines) || strings.TrimSpace(lines[i+1]) != "" {
			out = append(out, "")
		}
		out = append(out, lines[i+1:]...)
		return strings.Join(out, "\n")
	}
	return md
}

// EOF: "manual.go"
