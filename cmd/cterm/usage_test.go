// File: "usage_test.go"

//go:build gui

package main

import (
	"bytes"
	"flag"
	"testing"

	"fyne.io/fyne/v2/lang"
	"github.com/azorg/cterm"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_Usage_English - регресс: справка `cterm --help` и список флагов
// (`cterm -h`) печатаются ПО-АНГЛИЙСКИ независимо от локали пользователя
// (doc/CODING-STANDARD.md: справки CLI английские; переводятся только
// строки интерфейса).
//
// Раньше подписи действий строились через lang.L при сборке реестра, и при
// локали ru_RU `cterm --help` выдавал «Увеличить шрифт», «Вкладки / плитки»
// и т.п. Тест воспроизводит условие: переводы уже загружены (init
// i18n_test.go), локаль окружения может быть русской.
func Test_Usage_English(t *testing.T) {
	// Переводы действительно загружены: иначе регресс не воспроизводится.
	require.NoError(t, initTranslations())

	var buf bytes.Buffer
	cterm.Usage(&buf)
	out := buf.String()

	require.Contains(t, out, "Increase Font Size",
		"подпись действия должна быть канонической английской")
	require.Contains(t, out, "New Tab")
	requireContainsNoCyrillic(t, out)

	// Краткая справка (стиль flag) - тоже английская.
	var flags bytes.Buffer
	fs := flag.NewFlagSet(cterm.ProgName, flag.ContinueOnError)
	var fl cterm.Flags
	fl.Init(fs)
	cterm.FlagsHelp(fs, &flags)
	requireContainsNoCyrillic(t, flags.String())
	require.Contains(t, flags.String(), "font size in points")
}

// requireContainsNoCyrillic проверяет, что в тексте нет кириллицы.
func requireContainsNoCyrillic(t *testing.T, text string) {
	t.Helper()
	for i, r := range text {
		if r >= 0x0400 && r <= 0x04ff {
			start := i - 40
			if start < 0 {
				start = 0
			}
			end := i + 40
			if end > len(text) {
				end = len(text)
			}
			require.Equal(t, "", text[start:end],
				"кириллица в справке: символ %q в позиции %d", r, i)
		}
	}
}

// Test_ActionLabels_Canonical - регресс: подписи в реестре действий
// хранятся по-английски (ключи перевода), а не переводятся при сборке.
// Иначе от локали зависели бы и справка, и меню.
func Test_ActionLabels_Canonical(t *testing.T) {
	cfg := cterm.DefaultConfig()
	for _, a := range cfg.Actions().All() {
		if a == nil {
			continue
		}
		require.Equal(t, fyneterm.ActionLabel(a.Label), a.Label,
			"подпись %q должна быть канонической английской", a.Label)
	}
}

// Test_MenuLabel_Translated - интерфейс по-прежнему переводится: подпись
// действия переводится при ПОКАЗЕ (lang.L), а не при сборке реестра.
func Test_MenuLabel_Translated(t *testing.T) {
	if lang.L("Copy") == "Copy" {
		t.Skip("переводы для текущей локали не активны")
	}
	label, _ := menuLabel(&fyneterm.Action{Label: "Copy"})
	require.Equal(t, lang.L("Copy"), label,
		"меню должно переводить подпись при показе")
	require.NotEqual(t, "Copy", label)
}

// Test_Usage_NoRemovedOSKFlags - регресс 2026.11.21: флаги
// --osk-compact и --osk-landscape-compact УДАЛЕНЫ (режим клавиатуры
// переключается Fn+«Пробел»); в справке их быть не должно.
func Test_Usage_NoRemovedOSKFlags(t *testing.T) {
	var buf bytes.Buffer
	fs := flag.NewFlagSet("cterm", flag.ContinueOnError)
	fs.SetOutput(&buf)
	var fl cterm.Flags
	fl.Init(fs)
	require.NotContains(t, buf.String(), "osk-compact")
	require.NotContains(t, buf.String(), "osk-landscape-compact")
}

// EOF: "usage_test.go"
