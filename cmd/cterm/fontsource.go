// File: "fontsource.go"

//go:build gui

/*
Ресурс шрифта для предпросмотра (SPEC W2a).

canvas.Text умеет рисовать ЛЮБЫМ шрифтом через поле FontSource, но ему
нужен fyne.Resource с содержимым файла. Пакет fyneterm отдаёт только
fyne.Resource из bytes; здесь - поиск файла по семейству (cterm.
FontFileFor, fontconfig) и кэш прочитанных файлов: диалог шрифта
спрашивает ресурс на образец и на каждое видимое семейство в списке.

Пустая/нечитаемая запись - nil: вызывающий оставляет шрифт темы (текст
всё равно виден, просто другим начертанием).
*/
package main

import (
	"path/filepath"
	"strings"
	"sync"

	"github.com/azorg/cterm"

	"fyne.io/fyne/v2"
)

// fontSourceCache кэширует ресурсы шрифтов по семейству: чтение файла
// TerminusTTF (несколько сотен КБ) на каждую отрисовку строки списка
// было бы заметным.
var fontSourceCache struct {
	sync.Mutex
	byFamily map[string]fyne.Resource
}

// fontSourceFor возвращает ресурс шрифта семейства (nil - шрифт не
// найден: тогда canvas.Text рисует шрифтом темы).
func fontSourceFor(family string) fyne.Resource {
	return fontSourceKeyed(family, "", cterm.FontFileFor(family))
}

// fontSourceForStyle - ресурс семейства с начертанием: образец рисуется
// тем же весом, что выбран в «Font style» (жирный берётся из
// bold-файла, если он есть).
func fontSourceForStyle(family, style string) fyne.Resource {
	return fontSourceKeyed(family+"/"+style, family,
		cterm.FontFileForStyle(family, style))
}

// fontSourceKeyed возвращает (и кэширует) ресурс по ключу.
func fontSourceKeyed(key, _ string, path string) fyne.Resource {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil
	}
	fontSourceCache.Lock()
	defer fontSourceCache.Unlock()
	if res, ok := fontSourceCache.byFamily[key]; ok {
		return res
	}
	res := loadFontSource(path)
	if fontSourceCache.byFamily == nil {
		fontSourceCache.byFamily = make(map[string]fyne.Resource)
	}
	fontSourceCache.byFamily[key] = res
	return res
}

// loadFontSource читает файл шрифта в fyne.Resource (nil - не вышло).
func loadFontSource(path string) fyne.Resource {
	if path == "" {
		return nil
	}
	data, err := cterm.ReadRegularLimited(path, 64<<20)
	if err != nil || len(data) == 0 {
		return nil
	}
	return fyne.NewStaticResource(filepath.Base(path), data)
}

// resetFontSources сбрасывает кэш ресурсов (тесты).
func resetFontSources() {
	fontSourceCache.Lock()
	fontSourceCache.byFamily = nil
	fontSourceCache.Unlock()
}

// EOF: "fontsource.go"
