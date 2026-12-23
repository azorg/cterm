// File: "title.go"

//go:build gui

/*
Заголовок окна терминала (SPEC U9d).

Классические терминалы пишут в заголовке ИМЯ ПРИЛОЖЕНИЯ и то, что сообщает
программа: «cterm - user@epc:~/work/cterm». Режим задаётся ключом
window.title-mode:

  - app+program / after (умолчание) - «<window.title> - <program>»;
  - program+app / before - «<program> - <window.title>»;
  - app / off - только window.title;
  - program / replace - только то, что сообщает программа.

«Программа» - последний OSC 0/2 активного листа (Terminal.LastOSCTitle); если
программа заголовок не задавала, берётся fallback «user@host: dir» из
foreground-процесса и его каталога (как xfce4-terminal). Заголовок окна
меняет ТОЛЬКО активный лист: OSC из фоновой вкладки игнорируется.
*/
package main

import (
	"os"
	"os/user"
	"strings"

	"github.com/azorg/cterm"
	"github.com/azorg/cterm/pkg/fyneterm"
)

// composeTitle собирает заголовок окна по режиму (SPEC U9d).
//
// Пустой program (программа не сообщила заголовок) даёт базовый заголовок в
// любом режиме; в режиме program без program - тоже базовый (окно не должно
// остаться безымянным).
func composeTitle(base, program, mode string) string {
	base = strings.TrimSpace(cterm.CleanText(base))
	program = strings.TrimSpace(cterm.CleanText(program))
	if base == "" {
		base = "cterm"
	}
	mode = cterm.NormalizeTitleMode(mode)
	switch mode {
	case cterm.TitleModeBefore:
		if program == "" {
			return base
		}
		// Программа уже прислала составной заголовок - не дублируем суффикс.
		if strings.HasSuffix(program, " - "+base) ||
			strings.HasSuffix(program, " — "+base) {
			return program
		}
		return program + " - " + base
	case cterm.TitleModeApp:
		return base
	case cterm.TitleModeProgram:
		if program == "" {
			return base
		}
		return program
	}
	// app+program (умолчание).
	if program == "" || program == base {
		return base
	}
	// Программа уже прислала составной заголовок - не дублируем префикс.
	if strings.HasPrefix(program, base+" - ") ||
		strings.HasPrefix(program, base+" — ") {
		return program
	}
	return base + " - " + program
}

// programTitle возвращает «программную» часть заголовка для листа: OSC 0/2,
// иначе fallback «user@host: dir» (как xfce4-terminal), иначе "".
func programTitle(w *fyneterm.Terminal) string {
	if w == nil {
		return ""
	}
	if t := strings.TrimSpace(w.LastOSCTitle()); t != "" {
		return t
	}
	return procTitleFallback(w)
}

// procTitleFallback собирает «user@host: dir» по foreground-процессу листа.
//
// Каталог - логический (OSC 7, с симлинками и ~), если он сверен с
// физическим cwd процесса; иначе физический путь из /proc (баг 0242:
// заголовок показывал /mnt/.../work вместо ~/work).
func procTitleFallback(w *fyneterm.Terminal) string {
	if w == nil {
		return ""
	}
	dir, procName, ok := activeWorkDir(w)
	if !ok {
		return ""
	}
	name := cterm.CleanText(currentUser() + "@" + currentHost())
	if d := shortenHome(dir); d != "" {
		return name + ": " + d
	}
	if n := strings.TrimSpace(cterm.CleanText(procName)); n != "" {
		return n
	}
	return name
}

// currentUser возвращает имя пользователя ("" - неизвестно).
func currentUser() string {
	if u, err := user.Current(); err == nil && u.Username != "" {
		return u.Username
	}
	return os.Getenv("USER")
}

// currentHost возвращает имя хоста без домена ("" - неизвестно).
func currentHost() string {
	h, err := os.Hostname()
	if err != nil {
		return ""
	}
	if i := strings.IndexByte(h, '.'); i > 0 {
		h = h[:i]
	}
	return h
}

// shortenHome заменяет домашний каталог на «~» (как в заголовках шелла).
func shortenHome(dir string) string {
	if dir == "" {
		return ""
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return dir
	}
	if dir == home {
		return "~"
	}
	if strings.HasPrefix(dir, home+string(os.PathSeparator)) {
		return "~" + strings.TrimPrefix(dir, home)
	}
	return dir
}

// EOF: "title.go"
