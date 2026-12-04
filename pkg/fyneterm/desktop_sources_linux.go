// File: "desktop_sources_linux.go"

//go:build linux

package fyneterm

import (
	"os"
	"strings"
)

// wallpaperSource - источник обоев рабочего стола.
//
// Одна запись описывает рабочий стол (или семейство): имена сеанса из
// XDG_CURRENT_DESKTOP/XDG_SESSION_DESKTOP, поиск файла обоев и способ
// его раскладки. Порядок в wallpaperSources - порядок проверки, когда
// сеанс не распознан; источник текущего сеанса проверяется первым (см.
// orderedWallpaperSources).
type wallpaperSource struct {
	// names - имена сеанса, где этот источник главный (пусто - общий:
	// проверяется только после источников сеанса).
	names []string
	// find возвращает путь к файлу обоев ("" - не найдено).
	find func() string
	// style возвращает раскладку обоев; nil - раскладка источником не
	// задаётся.
	style func() (DesktopStyle, bool)
}

// wallpaperSources - поддерживаемые рабочие столы.
//
// Делятся на две группы: файлы настроек (без запуска утилит - fly,
// KDE, icewm, LXDE/LXQt, общие команды WM) и запросы к настройкам через
// утилиты окружения (XFCE - xfconf-query, GNOME/MATE/Cinnamon - gsettings).
// Снимок экрана сюда не входит: он берётся только явным --wallpaper screen.
var wallpaperSources = []wallpaperSource{
	{names: []string{"fly"}, find: flyWallpaper, style: flyWallpaperStyle},
	{names: []string{"kde", "plasma"}, find: kdeWallpaper, style: kdeWallpaperStyle},
	{names: []string{"xfce"}, find: xfceWallpaper, style: xfceWallpaperStyle},
	{
		names: []string{"gnome", "unity", "budgie", "pantheon", "deepin", "pop"},
		find:  gsettingsWallpaper,
		style: gsettingsWallpaperStyle,
	},
	{names: []string{"mate"}, find: gsettingsWallpaper, style: gsettingsWallpaperStyle},
	{names: []string{"cinnamon"}, find: gsettingsWallpaper, style: gsettingsWallpaperStyle},
	{names: []string{"lxde"}, find: pcmanfmWallpaper},
	{names: []string{"lxqt"}, find: pcmanfmWallpaper},
	{names: []string{"icewm"}, find: icewmWallpaper, style: icewmWallpaperStyle},
	{names: []string{"fluxbox"}, find: fluxboxWallpaper, style: wmCommandStyle},
	{names: []string{"blackbox"}, find: blackboxWallpaper},
	{names: []string{"fvwm", "openbox", "i3", "bspwm", "dwm"}, find: wmCommandWallpaper, style: wmCommandStyle},
	{find: pcmanfmWallpaper},
	{find: icewmWallpaper, style: icewmWallpaperStyle},
	{find: fluxboxWallpaper, style: wmCommandStyle},
	{find: blackboxWallpaper},
	{find: wmCommandWallpaper, style: wmCommandStyle},
	{find: fehWallpaper},
	{find: nitrogenWallpaper},
}

// sessionNames возвращает имена рабочего стола из переменных окружения
// сеанса (XDG_CURRENT_DESKTOP может быть списком через ":" -
// "ubuntu:GNOME", "kde-plasma").
//
// Переменные читаются по старшинству и берётся ПЕРВАЯ непустая:
// XDG_CURRENT_DESKTOP, затем XDG_SESSION_DESKTOP, затем DESKTOP_SESSION.
// Смешивать их нельзя: у части окружений DESKTOP_SESSION остаётся от
// прежнего рабочего стола, и тогда один источник перебивал бы другой
// (Astra: XDG_CURRENT_DESKTOP=xfce при DESKTOP_SESSION=fly).
func sessionNames() []string {
	for _, env := range []string{"XDG_CURRENT_DESKTOP", "XDG_SESSION_DESKTOP", "DESKTOP_SESSION"} {
		var names []string
		for _, part := range strings.Split(os.Getenv(env), ":") {
			part = strings.ToLower(strings.TrimSpace(part))
			if part != "" {
				names = append(names, part)
			}
		}
		if len(names) > 0 {
			return names
		}
	}
	return nil
}

// sessionMatches сообщает, что сеанс соответствует имени источника.
//
// Совпадение нестрогое: "xfce4" для источника "xfce", "kde-plasma" для
// "kde", "gnome-classic" для "gnome".
func sessionMatches(sessions []string, name string) bool {
	for _, s := range sessions {
		if strings.Contains(s, name) {
			return true
		}
	}
	return false
}

// orderedWallpaperSources возвращает источники в порядке проверки:
// сначала те, что относятся к текущему сеансу, затем остальные в
// объявленном порядке.
func orderedWallpaperSources() []wallpaperSource {
	sessions := sessionNames()
	var first, rest []wallpaperSource
	for _, src := range wallpaperSources {
		matched := false
		for _, name := range src.names {
			if sessionMatches(sessions, name) {
				matched = true
				break
			}
		}
		if matched {
			first = append(first, src)
			continue
		}
		rest = append(rest, src)
	}
	return append(first, rest...)
}

// EOF: "desktop_sources_linux.go"
