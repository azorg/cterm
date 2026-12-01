// File: "osk_layout.go"

//go:build gui

package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

// oskKeyStep - шаг изменения высоты клавиш экранной клавиатуры за одно
// нажатие (доля ширины клавиши). Прежние 0.1 были слишком грубыми: на
// планшете каждое нажатие «перескакивало» через удобный размер (замечание
// пользователя 2026.11.21, баг 0084). 0.04 - примерно в 2.5 раза
// мельче, диапазон 0.33..3.0 проходится за ~65 шагов.
const oskKeyStep float32 = 0.04

// oskMinDeckReserve - минимальная площадь (px), которую всегда оставляем
// терминалу над клавиатурой: иначе она закрывает всё окно и сетка
// вырождается в 1x1 (баг 0086).
const oskMinDeckReserve float32 = 64

// oskAtCeiling сообщает, что при новой высоте клавиатура не оставит
// терминалу места в окне высотой winH. deckMin - минимальная высота
// активного листа, panelMin - требуемая высота панели клавиатуры.
func oskAtCeiling(winH, deckMin, panelMin float32) bool {
	if winH <= 0 {
		return false
	}
	reserve := deckMin
	if reserve < oskMinDeckReserve {
		reserve = oskMinDeckReserve
	}
	return panelMin > winH-reserve
}

// applyOSKView показывает или скрывает панель экранной клавиатуры ВНУТРИ
// окна, не меняя внешний размер окна (SPEC-MOBILE M10/Д-M12).
//
// Терминал при этом получает меньше/больше строк (Border пересчитывает
// раскладку → виджет меняет размер → PTY получает SIGWINCH). Это
// единственно правильное поведение: окно — «рамка» постоянного размера,
// а клавиатура делит его площадь с терминалом. Растягивание окна на
// высоту клавиатуры давало «прыжок» при каждом включении, а на планшете
// (Wayland, позицию задать нельзя) ещё и уход нижнего края за экран.
func applyOSKView(win fyne.Window, deck, panel fyne.CanvasObject, on bool) {
	if win == nil {
		return
	}
	if on && panel != nil {
		win.SetContent(container.NewBorder(nil, panel, nil, nil, deck))
		return
	}
	if deck != nil {
		win.SetContent(deck)
	}
}

// EOF: "osk_layout.go"
