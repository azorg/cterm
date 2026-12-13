// File: "tiles.go"

//go:build gui

/*
Раскладка окон: вкладки <-> плитки (SPEC U4/L1-L10, план 0057 P5).

Здесь: действия раскладки в реестре (общие для хоткеев, меню и редактора
клавиш), блокировка действий вкладок в режиме плиток и перенос терминалов
между контейнерами без пересоздания сеансов.

Перенос выполняет Tabs.DetachAll/Tiles.AttachAll - у каждого листа
остаются свой движок vt.Terminal, pty и виджет (SPEC U4/L1).
*/
package main

import (
	"github.com/azorg/cterm"
	"github.com/azorg/cterm/pkg/fynelayout"
	"github.com/azorg/cterm/pkg/fyneterm"

	"fyne.io/fyne/v2"
)

// addTileActions добавляет действия раскладки в реестр вкладки.
//
// getTiles - текущий контейнер плиток; mode - действующий режим;
// toggle - переключить режим; ensureTiles - переключить в плитки (если
// нужно) и вернуть контейнер (для «разбить» из режима вкладок).
func addTileActions(reg *fyneterm.Registry, getTiles func() *fyneterm.Tiles,
	mode func() string, toggle func() error,
	ensureTiles func() *fyneterm.Tiles,
	onLayout func(string),
	resizeWindow func(dx, dy int) bool,
	kb cterm.KeybindingsConfig) {

	if reg == nil {
		return
	}
	for _, a := range cterm.LayoutActions(kb) {
		id := fyneterm.ActionID(a.ID)
		bindings, err := fyneterm.ParseBindings(a.Defaults)
		if err != nil {
			bindings = nil
		}
		handler := tileHandler(id, getTiles, mode, toggle, ensureTiles,
			onLayout, resizeWindow)
		reg.Add(&fyneterm.Action{
			ID:       id,
			Label:    a.Label,
			Category: fyneterm.CategoryLayout,
			Defaults: bindings,
			Bindings: bindings,
			Handler:  handler,
			Enabled: func() bool {
				return tileActionEnabled(id, getTiles(), mode())
			},
		})
	}
}

// tileHandler возвращает обработчик действия раскладки по идентификатору.
func tileHandler(id fyneterm.ActionID, getTiles func() *fyneterm.Tiles,
	mode func() string, toggle func() error,
	ensureTiles func() *fyneterm.Tiles, onLayout func(string),
	resizeWindow func(dx, dy int) bool) func() {

	return fynelayout.TileHandler(id, fynelayout.TileCallbacks{
		GetTiles:     getTiles,
		Mode:         mode,
		Toggle:       toggle,
		EnsureTiles:  ensureTiles,
		OnLayout:     onLayout,
		ResizeWindow: resizeWindow,
	})
}

// selectPaneWidget делает плитку с виджетом w активной (если она есть в
// контейнере). Нужно контекстному меню: правая кнопка на неактивной плите
// должна действовать на неё, а не на активную (баг 2026.11.20).
func selectPaneWidget(tiles *fyneterm.Tiles, w *fyneterm.Terminal) {
	if tiles == nil || w == nil {
		return
	}
	ids := tiles.IDs()
	panes := tiles.Panes()
	for i, id := range ids {
		if i < len(panes) && panes[i] == w {
			_ = tiles.Select(id)
			return
		}
	}
}

// newPaneOrTab - «новый лист» (Ctrl+Shift+T, SPEC U4/L12): в режиме
// вкладок - новая ВКЛАДКА в конец, в режиме плиток - новая ПЛИТКА В КОНЦЕ
// раскладки, а не сплит активной (для сплита есть Ctrl+Shift+E/O).
func newPaneOrTab(tabs *fyneterm.Tabs, tiles *fyneterm.Tiles,
	inTiles func() bool, variant func(n int) string,
	onLayout func(string)) error {
	return fynelayout.NewPaneOrTab(tabs, tiles, inTiles, variant, onLayout)
}

// layoutParamsForSave возвращает ПАРАМЕТРЫ раскладки для файла
// состояния (window.yaml): режим и пресет.
//
// Дерево плиток, состав вкладок и сеансы НЕ сохраняются (требование
// пользователя 2026.11.20): при следующем запуске окно открывается с
// одной сессией, вкладки/плитки пользователь открывает сам. Так
// исключены и «фантомные» процессы, и неожиданное восстановление
// чужой раскладки; параметры (tabs/tiles, сетка, минимумы, любимые
// варианты) остаются в состоянии и в cterm.yaml.
func layoutParamsForSave(mode, preset string) cterm.LayoutState {
	// Сохраняются ПАРАМЕТРЫ раскладки: режим (tabs|tiles - как работал
	// пользователь) и пресет (сетка). Дерево плиток и состав вкладок НЕ
	// пишутся: на старте одна сессия (SPEC U4/L14).
	return cterm.LayoutState{Mode: mode, Preset: preset}
}

// windowResizeAllowed сообщает, можно ли менять размер ОКНА действием
// «размер плитки» (LayoutResize*). Запрещено, когда окно и так занимает
// экран: --mobile / --mobile-fullscreen, полный экран приложения (F11)
// или состояние WM (fullscreen/maximized). Иначе на планшете окно
// «уезжало» за пределы экрана (баг 0130).
func windowResizeAllowed(mobile, mobileFullscreen, appFullscreen,
	wmFullscreen, wmMaximized bool) bool {

	return !(mobile || mobileFullscreen || appFullscreen ||
		wmFullscreen || wmMaximized)
}

// resizeWindowByCells меняет размер окна на dx/dy КЛЕТОК активной
// плитки (в режиме вкладок - окно, SPEC U4/L12). Минимум - одна клетка.
func resizeWindowByCells(win fyne.Window, w *fyneterm.Terminal,
	dx, dy int, limit fyne.Size) bool {

	if win == nil || w == nil {
		return false
	}
	cw, ch := w.CellSize()
	if cw <= 0 || ch <= 0 {
		return false
	}
	size := win.Canvas().Size()
	nw := size.Width + float32(dx)*float32(cw)
	nh := size.Height + float32(dy)*float32(ch)
	if nw < float32(cw) {
		nw = float32(cw)
	}
	if nh < float32(ch) {
		nh = float32(ch)
	}
	// Потолок — экран (limit): окно не должно «уезжать» за его край
	// (баг 0130). limit нулевой — без ограничения (экран неизвестен).
	if limit.Width > 0 && nw > limit.Width {
		nw = limit.Width
	}
	if limit.Height > 0 && nh > limit.Height {
		nh = limit.Height
	}
	if nw == size.Width && nh == size.Height {
		return false
	}
	win.Resize(fyne.NewSize(nw, nh))
	return true
}

// applyOpacityToWidgets выставляет ОДНУ прозрачность всем листам (вкладки
// или плитки): горячие клавиши прозрачности должны менять фон всего окна,
// а не только активной плитки (иначе плитки выглядят по-разному, баг
// 2026.11.20).
func applyOpacityToWidgets(widgets []*fyneterm.Terminal, v float64) {
	if v < fyneterm.MinOpacity {
		v = fyneterm.MinOpacity
	}
	if v > fyneterm.MaxOpacity {
		v = fyneterm.MaxOpacity
	}
	for _, w := range widgets {
		if w != nil {
			w.SetOpacity(v)
		}
	}
}

// tileMoveEnabled - общий паритет перемещения плиток.
func tileMoveEnabled(t *fyneterm.Tiles, id fyneterm.ActionID) bool {
	return fynelayout.TileMoveEnabled(t, id)
}

// tabMovePos - общий разбор tab-move-to-N.
func tabMovePos(id fyneterm.ActionID) (int, bool) {
	return fynelayout.TabMovePos(id)
}

// tileMove - общее перемещение активной плитки.
func tileMove(t *fyneterm.Tiles, id fyneterm.ActionID) {
	fynelayout.TileMove(t, id)
}

// tileActionEnabled сообщает, доступно ли действие раскладки сейчас.
func tileActionEnabled(id fyneterm.ActionID, t *fyneterm.Tiles,
	mode string) bool {
	return fynelayout.TileEnabled(id, t, mode)
}

// bindLayoutFocusToTabs - общий контекст Super+стрелок (вкладки/плитки).
func bindLayoutFocusToTabs(reg *fyneterm.Registry, mode func() string,
	tabs func() *fyneterm.Tabs) {
	fynelayout.BindFocusToTabs(reg, mode, tabs)
}

// lockTabActionsToTabsMode - общая блокировка действий вкладок в плитках.
func lockTabActionsToTabsMode(reg *fyneterm.Registry, mode func() string) {
	fynelayout.LockTabActions(reg, mode)
}

// switchLayoutMode - общий перенос терминалов tabs<->tiles.
func switchLayoutMode(target, preset string, tabs *fyneterm.Tabs,
	tiles *fyneterm.Tiles, minCols, minRows int,
	allowSingle bool) (string, error) {
	return fynelayout.SwitchMode(target, preset, tabs, tiles,
		minCols, minRows, allowSingle)
}

// EOF: "tiles.go"
