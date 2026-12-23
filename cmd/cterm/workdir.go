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
	"net/url"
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
// Наследуется ЛОГИЧЕСКИЙ каталог (симлинки и ~ не раскрываются): если
// активная вкладка сообщила OSC 7 (bashOSC7Hook или интеграция оболочки),
// берётся он, а /proc/<pid>/cwd (физический путь) - запасной вариант.
// PWD в окружении нового листа выставляется в тот же логический путь:
// оболочка при старте сверяет PWD с каталогом и сохраняет ~/work, а не
// getcwd() = /mnt/.../work (баг 0242).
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
	opts.Env = withPWD(opts.Env, opts.Dir)
	return opts
}

// inheritWorkDir возвращает рабочий каталог, в котором должен стартовать
// новый лист: логический каталог foreground-процесса активного листа.
//
// Источники: OSC 7 (WorkingDirectory) - логический путь с симлинками и ~;
// /proc/<pid>/cwd (ProcInfo) - физический путь, запасной вариант. OSC 7
// принимается, только если он указывает на тот же каталог, что и
// физический cwd (или /proc недоступен): устаревшее/чужое сообщение
// программы не уводит новый лист в другое место.
//
// Пустая строка означает «решает вызывающая сторона» (лист наследует
// каталог процесса cterm, как раньше). Это НЕ ошибка, а fail-open: новый
// лист обязан открыться в любом случае, поэтому недоступные сведения о
// процессе, пустой каталог и уже удалённый каталог просто игнорируются.
func inheritWorkDir(active procInfoer) string {
	dir, _, _ := activeWorkDir(active)
	return dir
}

// activeWorkDir возвращает проверенный рабочий каталог листа (логический
// из OSC 7 или физический из ProcInfo), имя foreground-процесса и признак
// наличия сведений (ProcInfo или проверенного OSC 7). Нужен и наследованию
// (inheritWorkDir), и заголовку окна (procTitleFallback).
func activeWorkDir(active procInfoer) (dir, name string, ok bool) {
	if active == nil {
		return "", "", false
	}
	var phys string
	var physInfo os.FileInfo
	// Каталог процесса может быть прочитан вместе с суффиксом " (deleted)"
	// (удалённый каталог) - такой путь не запустит pty.
	if info, err := active.ProcInfo(); err == nil {
		ok = true
		name = strings.TrimSpace(info.Name)
		if d, fi := validWorkDir(strings.TrimSpace(info.Dir)); d != "" {
			phys, physInfo = d, fi
		}
	}
	if rep, has := active.(workDirReporter); has {
		if d := logicalWorkDir(rep.WorkingDirectory(),
			physInfo); d != "" {
			return d, name, true
		}
	}
	return phys, name, ok
}

// workDirReporter - лист, сообщающий логический рабочий каталог (OSC 7).
//
// Отдельный необязательный интерфейс: заглушки в тестах и платформы без
// OSC 7 могут его не реализовывать - тогда остаётся ProcInfo.
type workDirReporter interface {
	WorkingDirectory() string
}

// validWorkDir проверяет, что путь пригоден как рабочий каталог: непустой,
// абсолютный, без управляющих символов, существует и является каталогом.
// Возвращает путь и его FileInfo (для сверки os.SameFile).
func validWorkDir(dir string) (string, os.FileInfo) {
	if dir == "" || !filepath.IsAbs(dir) || cterm.CleanText(dir) != dir {
		return "", nil
	}
	fi, err := os.Stat(dir)
	if err != nil || !fi.IsDir() {
		return "", nil
	}
	return dir, fi
}

// logicalWorkDir выбирает логический каталог из OSC 7.
//
// OSC 7 - URI file://host/path; оболочки (VTE и совместимые) кодируют
// спецсимволы процентами. Сначала пробуется путь как есть (каталог с
// буквальным «%20» в имени), затем percent-decoded. Принимается только
// существующий абсолютный каталог; если известен физический каталог
// процесса (phys), кандидат обязан указывать на тот же inode
// (os.SameFile) - иначе это устаревший или подложный OSC 7.
func logicalWorkDir(raw string, phys os.FileInfo) string {
	if raw == "" || cterm.CleanText(raw) != raw {
		return ""
	}
	for _, cand := range osc7Candidates(raw) {
		dir, fi := validWorkDir(cand)
		if dir == "" {
			continue
		}
		if phys != nil && !os.SameFile(fi, phys) {
			continue
		}
		return dir
	}
	return ""
}

// osc7Candidates возвращает варианты пути из OSC 7: без «file://host» и
// percent-decoded (если отличается).
func osc7Candidates(raw string) []string {
	p := raw
	if strings.HasPrefix(p, "file://") {
		p = strings.TrimPrefix(p, "file://")
		if idx := strings.IndexByte(p, '/'); idx >= 0 {
			p = p[idx:]
		}
	}
	out := []string{p}
	if dec, err := url.PathUnescape(p); err == nil && dec != p {
		out = append(out, dec)
	}
	return out
}

// withPWD возвращает окружение с PWD=dir (остальные переменные не
// меняются; дубликат PWD сворачивается в один).
//
// Нужно новому листу: оболочка при старте проверяет, что PWD указывает на
// текущий каталог, и сохраняет его как логический путь (симлинк,
// «~/work»); без корректного PWD bash берёт getcwd() - физический путь
// /mnt/.../work. Относительный/некорректный dir не ставится (fail-open:
// оболочка сама вычислит каталог).
func withPWD(env []string, dir string) []string {
	if dir == "" || !filepath.IsAbs(dir) || cterm.CleanText(dir) != dir {
		return env
	}
	base := env
	if base == nil {
		base = os.Environ()
	}
	out := make([]string, 0, len(base)+1)
	replaced := false
	for _, kv := range base {
		if strings.HasPrefix(kv, "PWD=") {
			if !replaced {
				out = append(out, "PWD="+dir)
				replaced = true
			}
			continue
		}
		out = append(out, kv)
	}
	if !replaced {
		out = append(out, "PWD="+dir)
	}
	return out
}

// EOF: "workdir.go"
