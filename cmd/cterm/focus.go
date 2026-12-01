//go:build gui

// File: "focus.go"
// Передача клавиатурного фокуса активной вкладке.

package main

import (
	"fyne.io/fyne/v2"

	"github.com/azorg/cterm/pkg/fyneterm"
)

// focusTab фокусирует терминал активной вкладки.
//
// Фокус ставится только когда виджет уже в канве: OnActiveChange
// вызывается и во время сборки контейнера вкладок (до win.SetContent),
// и тогда canvas.Focus для виджета вне дерева писал в журнал
// "Failed to focus object which is not part of the canvas' content, menu
// or overlays" (баг 0054). Возвращает true, если фокус поставлен.
func focusTab(win fyne.Window, w *fyneterm.Terminal) bool {
	if win == nil || w == nil {
		return false
	}
	c := win.Canvas()
	if c == nil || c.Content() == nil {
		// Контейнер ещё не помещён в канву - фокус поставит
		// вызывающий после SetContent.
		return false
	}
	// Виджет может быть ещё не РАЗЛОЖЕН (нулевой размер) или не входить в
	// дерево канвы (сборка контейнера вкладок/плиток): Fyne пишет
	// "Failed to focus object which is not part of the canvas' content,
	// menu or overlays" и фокус не ставит. Размер - публичный признак
	// того, что виджет уже в дереве и разложен (баг 0165).
	if w.Size().Width <= 0 || w.Size().Height <= 0 {
		return false
	}
	c.Focus(w)
	return true
}

// EOF: "focus.go"
