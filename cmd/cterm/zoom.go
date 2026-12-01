// File: "zoom.go"

//go:build gui

/*
Глобальные параметры листов cterm.

С SPEC W2c (TODO U-18) горячие клавиши «шрифт +/-» меняют МАСШТАБ ВСЕГО
UI (ui.scale, см. theme_scale.go), а действующий кегль терминала равен
font.size * ui.scale. Поэтому здесь остались только помощники, общие для
раздачи глобальных параметров (шрифт, псевдопрозрачность) всем листам:

  - sheetTargets - какие листы получают изменение (плитки в режиме плиток,
    иначе вкладки, иначе единственный виджет до создания контейнеров);
  - needWallpaper - нужна ли подложка при изменении прозрачности.

Функции вынесены из runGUI, чтобы их можно было проверить без запуска окна.
*/
package main

import (
	"github.com/azorg/cterm/pkg/fyneterm"
)

// sheetTargets возвращает листы, которым приложение раздаёт ГЛОБАЛЬНЫЕ
// параметры (размер шрифта, псевдопрозрачность): плитки в режиме плиток,
// иначе вкладки, иначе единственный виджет до создания контейнеров.
func sheetTargets(inTiles bool, tiles *fyneterm.Tiles, tabs *fyneterm.Tabs,
	first *fyneterm.Terminal) []*fyneterm.Terminal {

	var list []*fyneterm.Terminal
	if inTiles && tiles != nil {
		list = tiles.Panes()
	} else if tabs != nil {
		list = tabs.Widgets()
	}
	if len(list) == 0 && first != nil {
		list = []*fyneterm.Terminal{first}
	}
	return list
}

// needWallpaper сообщает, надо ли подхватить подложку рабочего стола при
// смене псевдопрозрачности: прозрачность < 1, а подложки ещё нет.
//
// После `cterm --reset` в конфигурации нет window.wallpaper, при старте фон
// непрозрачен и обои не загружаются; без этой проверки изменение
// прозрачности горячими клавишами было невидимо до входа в настройки
// (баг 2026.11.20).
func needWallpaper(opacity float64, hasWallpaper bool) bool {
	return opacity < 1 && !hasWallpaper
}

// EOF: "zoom.go"
