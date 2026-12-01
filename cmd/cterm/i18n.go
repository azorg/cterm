// File: "i18n.go"

//go:build gui

/*
Локализация интерфейса cterm (SPEC Q9).

Строки интерфейса пишутся по-английски и оборачиваются в lang.L(...);
переводы лежат в cmd/cterm/translations/<локаль>.json и встроены в бинарь
(go:embed). Локаль берётся из окружения (LANG/LC_ALL, например
ru_RU.UTF-8); если перевода нет - показывается английский текст.

Переводятся ТОЛЬКО строки интерфейса: справка --help, тексты ошибок
командной строки и man-страницы остаются как в SPEC Q7 (английский и
русский соответственно).
*/
package main

import (
	"embed"

	"fyne.io/fyne/v2/lang"
)

// translationsFS - встроенные файлы переводов (translations/ru.json).
//
//go:embed translations
var translationsFS embed.FS

// initTranslations загружает переводы интерфейса.
//
// Вызывается один раз при старте приложения до создания виджетов.
// Ошибка не фатальна: без переводов интерфейс остаётся английским.
func initTranslations() error {
	return lang.AddTranslationsFS(translationsFS, "translations")
}

// EOF: "i18n.go"
