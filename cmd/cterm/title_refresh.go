// File: "title_refresh.go"

//go:build gui

package main

import "time"

/*
Опрос заголовков вкладок и плиток (SPEC U3 п.7).

Заголовок берётся из foreground-процесса и его рабочего каталога, а хука
«программа сменилась» в pty нет - единственный способ узнать, что
пользователь сделал cd или запустил vim, это периодический опрос
(Tabs.RefreshTitles/Tiles.RefreshTitles).

Раньше этот опрос жил ВНУТРИ трекера «обычной» X11-геометрии окна
(cmd/cterm/main.go), а тот пропускает итерации:

  - в полном экране и в --mobile (на планшете это обычный режим);
  - в режиме плиток;
  - когда позиция окна недоступна, - а на Aurora/Wayland (libX11 не
    загружается) она недоступна ВСЕГДА.

В результате на планшете подпись вкладки навсегда оставалась «Tab 2»,
хотя в ней работали htop/mc: «не содержательно» (замечание пользователя
2026.11.23). Поэтому опрос вынесен в самостоятельный тикер, который не
зависит ни от X11, ни от режима окна.
*/

// startTitleRefresh вызывает refresh раз в interval, пока не закрыт stop.
//
// refresh выполняется в ГОРУТИНЕ тикера: вызывающий сам переносит работу
// с виджетами Fyne в главную горутину (fyne.Do), иначе получим гонку с
// отрисовкой. interval <= 0 или refresh == nil - тикер не запускается
// (fail-closed: лучше без обновления, чем паника).
func startTitleRefresh(interval time.Duration, stop <-chan struct{},
	refresh func()) {

	if interval <= 0 || refresh == nil || stop == nil {
		return
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			refresh()
		}
	}
}

// EOF: "title_refresh.go"
