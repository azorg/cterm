// File: "icon.go"

//go:build gui

package main

import (
	_ "embed"
	"time"

	"fyne.io/fyne/v2"

	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/xlog"
)

// defaultIconSVG - встроенная иконка приложения (SPEC W13).
//
//go:embed icon.svg
var defaultIconSVG []byte

// defaultIconPNG - та же иконка в PNG: для _NET_WM_ICON (Linux/X11),
// куда Fyne иконку не доносит (SPEC W13).
//
//go:embed icon.png
var defaultIconPNG []byte

// defaultIcon возвращает встроенную иконку cterm: чёрный квадрат с
// приглашением "$_" (та же геометрия знака и палитра, что у иконки
// Android-клиента legacyproject).
func defaultIcon() fyne.Resource {
	return fyne.NewStaticResource("cterm.svg", defaultIconSVG)
}

// iconFor возвращает иконку окна: файл из window.icon, если он задан и
// читается, иначе встроенную (SPEC W13). Пустой window.icon - не ошибка:
// терминал всегда имеет свою иконку, а не иконку оконного менеджера.
func iconFor(path string) fyne.Resource {
	if ic := loadIcon(path); ic != nil {
		return ic
	}
	return defaultIcon()
}

// windowIconWrites - моменты (от старта), в которые иконка окна пишется в
// _NET_WM_ICON.
//
// Одной удачной записи НЕДОСТАТОЧНО: Fyne ставит свою иконку окна в
// _NET_WM_ICON отложенно (internal/driver/glfw: runOnMainWhenCreated) и на
// X11 пишет ПУСТОЕ значение - свойство создаётся, данных нет (баг 0161,
// проверено: голое Fyne-окно с SetIcon даёт «_NET_WM_ICON = » без
// элементов). Если наша запись успевает раньше этой отложенной, иконку
// стирает, и панель задач показывает заглушку. Поэтому пишем несколько раз
// в течение ~2.5 с: последняя запись должна остаться за нами. Записи
// идемпотентны и дёшевы (набор из пяти размеров, ~96 КБ).
var windowIconWrites = []time.Duration{
	0, 60 * time.Millisecond, 150 * time.Millisecond, 300 * time.Millisecond,
	600 * time.Millisecond, 1000 * time.Millisecond, 1600 * time.Millisecond,
	2400 * time.Millisecond,
}

// applyWindowIcon ставит иконку окна средствами ОС.
//
// На Linux/X11 Fyne 2.8 не доносит иконку до _NET_WM_ICON, поэтому
// главное окно получает её напрямую. Окно создаётся при Show, а не при
// NewWindow, поэтому первые попытки могут не найти окно - это не повод
// прекращать: расписание записей проходит целиком (см. windowIconWrites).
func applyWindowIcon() {
	go func() {
		set := func() error { return fyneterm.SetWindowIcon(defaultIconPNG) }
		ok, lastErr := runIconWrites(windowIconWrites, set, time.Sleep, time.Now)
		if lastErr != nil {
			xlog.Debugf("window icon: %d/%d writes, last error: %v",
				ok, len(windowIconWrites), lastErr)
			return
		}
		xlog.Debugf("window icon set (%d writes)", ok)
	}()
}

// runIconWrites выполняет записи иконки по расписанию sched (моменты от
// старта) и возвращает число удачных записей и последнюю ошибку.
//
// now и sleep вынесены параметрами, чтобы тест проверял расписание без
// реальных задержек. Ошибка отдельной записи не прерывает расписание: окно
// могло ещё не создаться, а последующие записи нужны, чтобы перекрыть
// отложенную запись Fyne.
func runIconWrites(sched []time.Duration, set func() error,
	sleep func(time.Duration), now func() time.Time) (int, error) {

	start := now()
	ok := 0
	var lastErr error
	for _, at := range sched {
		if wait := at - now().Sub(start); wait > 0 {
			sleep(wait)
		}
		if err := set(); err != nil {
			lastErr = err
			continue
		}
		lastErr = nil
		ok++
	}
	return ok, lastErr
}

// applyIconToAux ставит иконку приложения ВСПОМОГАТЕЛЬНОМУ окну (настройки,
// справка): Fyne доносит иконку не на всех платформах, а на панели задач
// окна без _NET_WM_ICON показывались с заглушкой или без знака «$_»
// (баг 2026.11.20).
//
// Вызывать ПОСЛЕ Show: окно появляется на X-сервере только тогда. Несколько
// попыток с короткой паузой, как у главного окна (окно создаётся
// асинхронно).
func applyIconToAux(w fyne.Window) {
	if w == nil {
		return
	}
	title := w.Title()
	go func() {
		for i := 0; i < 30; i++ {
			if err := fyneterm.SetWindowIconByTitle(title,
				defaultIconPNG); err == nil {
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
		if log := xlog.Current(); log != nil {
			log.Debug("aux window icon not set", "title", title)
		}
	}()
}

// EOF: "icon.go"
