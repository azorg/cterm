// File: "manual_test.go"

package manual

import (
	"os"
	"strings"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_Manual_Locale - выбор языка руководства (SPEC U11): ru* - русский,
// всё остальное (и отсутствие локали) - АНГЛИЙСКИЙ по умолчанию.
func Test_Manual_Locale(t *testing.T) {
	ru := ForLocale("ru_RU.UTF-8")
	require.Contains(t, ru, "Руководство пользователя")
	require.Contains(t, string(Russian()), "Руководство пользователя")

	for _, loc := range []string{"en_US.UTF-8", "C", "de_DE.UTF-8", ""} {
		got := ForLocale(loc)
		require.Contains(t, got, "cterm User Manual",
			"локаль %q: ожидался английский", loc)
	}
	require.Equal(t, string(English()), ForLocale("en_US.UTF-8"))

	// Оба руководства содержат таблицу паритета сочетаний (SPEC U9b).
	for _, text := range []string{English(), Russian()} {
		require.Contains(t, text, "Ctrl+Shift+T")
		require.Contains(t, text, "Ctrl+Shift+W")
		require.Contains(t, text, "Ctrl+PageDown")
		require.Contains(t, text, "Ctrl+Shift+PgDown")
	}

	// Способы выделения и паритет с классическими эмуляторами Linux
	// описаны в ОБОИХ руководствах (замечание пользователя 2026.11.24).
	require.Contains(t, Russian(), "### Выделение текста")
	require.Contains(t, English(), "### Text selection")
	for _, text := range []string{English(), Russian()} {
		require.Contains(t, text, "PRIMARY", "выделение/буфер: %q", text[:40])
		require.Contains(t, text, "copy-on-select")
		require.Contains(t, text, "xterm")
	}
	require.Contains(t, Russian(), "блочное")
	require.Contains(t, English(), "block selection")
}

// Test_Manual_ForEnv - локаль берётся из окружения (LC_ALL/LANG), без
// локали - английский (без ошибок).
func Test_Manual_ForEnv(t *testing.T) {
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		t.Setenv(name, "")
	}
	require.Contains(t, ForEnv(), "cterm User Manual",
		"без локали - английский по умолчанию")

	t.Setenv("LC_ALL", "ru_RU.UTF-8")
	require.Contains(t, ForEnv(), "Руководство пользователя")

	t.Setenv("LC_ALL", "en_GB.UTF-8")
	os.Unsetenv("LC_ALL")
	t.Setenv("LANG", "en_GB.UTF-8")
	require.Contains(t, ForEnv(), "cterm User Manual")
}

// Test_Manual_WithBuildLine - строка о сборке вставляется сразу ПОСЛЕ
// заголовка руководства, а не в конец и не внутрь абзаца (баг 0217):
// именно её видит пользователь, открыв справку по F1, и именно она идёт в
// скопированный текст. Исходные md-файлы номера версии НЕ содержат.
func Test_Manual_WithBuildLine(t *testing.T) {
	const line = "cterm (cterm) 9.9.9+testhash (build 2026.11.26-00:00)"

	for _, md := range []string{English(), Russian()} {
		got := WithBuildLine(md, line)
		require.Contains(t, got, line)

		lines := strings.Split(got, "\n")
		require.True(t, strings.HasPrefix(lines[0], "# "),
			"заголовок остаётся первым: %q", lines[0])
		require.Equal(t, line, lines[1], "строка сборки сразу после заголовка")
		// Разделитель один: двойного отступа не появилось.
		require.Equal(t, "", lines[2],
			"пустая строка после вставки: %q", strings.Join(lines[1:4], "|"))

		// Остальной текст не потерян и не переставлен.
		require.Equal(t, md, strings.Replace(got, lines[1]+"\n", "", 1),
			"вставка не меняет остальное руководство")
	}

	// Пустая строка (нет данных о сборке) оставляет текст без изменений:
	// справка без версии лучше пустой строки в тексте.
	require.Equal(t, English(), WithBuildLine(English(), ""))
	require.Equal(t, "", WithBuildLine("", line))
	// Текст без заголовка не портим.
	require.Equal(t, "просто текст", WithBuildLine("просто текст", line))

	// Встроенные исходники (они же для ODT/PDF) версии не содержат -
	// устаревший номер в справке невозможен по построению.
	for _, md := range []string{English(), Russian()} {
		require.NotContains(t, md, "9.9.9")
	}
}

// EOF: "manual_test.go"
