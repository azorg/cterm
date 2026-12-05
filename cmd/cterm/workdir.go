// File: "workdir.go"

//go:build gui

/*
Рабочий каталог нового листа (SPEC U3, баг 0220).

Классические эмуляторы (xfce4-terminal/VTE, gnome-terminal, konsole) при
открытии НОВОЙ вкладки не возвращаются в домашний каталог: вкладка
стартует там, где сейчас находится пользователь, то есть в рабочем
каталоге foreground-процесса активной вкладки. Тот же каталог получает и
новая плитка (SPEC U4) - для пользователя это одно действие «новый лист».
*/
package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/azorg/cterm"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/proc"
)

// procInfoer - источник сведений о foreground-процессе листа.
//
// Отдельный интерфейс (а не конкретный тип) для тестов: поведение выбора
// каталога проверяется без pty и без графики.
type procInfoer interface {
	ProcInfo() (proc.Info, error)
}

// extraSheetOptions собирает параметры запуска НОВОГО листа (вкладки или
// плитки) по конфигурации и активному листу.
//
// Явно заданный каталог (--working-directory/--workdir, terminal.workdir,
// CTERM_WORKDIR) главнее: он описывает намерение пользователя и действует
// для всех листов. Без него каталог наследуется от активного листа -
// как в xfce4-terminal (баг 0220).
//
// Команда (--command/-e или terminal.command) НЕ наследуется: она задаёт
// программу ПЕРВОГО листа, а новый лист - это новая оболочка (как в
// xfce4-terminal и xterm; SPEC U3/U4). Иначе Ctrl+Shift+T в окне
// `cterm -e pi` запускал вторую сессию pi вместо оболочки (баг 0024).
func extraSheetOptions(cfg *cterm.Config, active procInfoer) fyneterm.PTYOptions {
	opts := ptyOptions(cfg)
	opts.Command = ""
	opts.Args = nil
	if opts.Dir == "" {
		opts.Dir = inheritWorkDir(active)
	}
	return opts
}

// inheritWorkDir возвращает рабочий каталог, в котором должен стартовать
// новый лист: каталог foreground-процесса активного листа.
//
// Пустая строка означает «решает вызывающая сторона» (лист наследует
// каталог процесса cterm, как раньше). Это НЕ ошибка, а fail-open: новый
// лист обязан открыться в любом случае, поэтому недоступные сведения о
// процессе, пустой каталог и уже удалённый каталог просто игнорируются.
func inheritWorkDir(active procInfoer) string {
	if active == nil {
		return ""
	}
	info, err := active.ProcInfo()
	if err != nil {
		return ""
	}
	// Каталог процесса может быть прочитан вместе с суффиксом " (deleted)"
	// (удалённый каталог) - такой путь не запустит pty.
	dir := strings.TrimSpace(info.Dir)
	if dir == "" || !filepath.IsAbs(dir) {
		return ""
	}
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return ""
	}
	return dir
}

// EOF: "workdir.go"
