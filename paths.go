// File: "paths.go"

package cterm

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

/*
Пути конфигурации, состояния и тем для всех платформ (SPEC X4).

Linux/BSD: XDG-каталоги (XDG_CONFIG_HOME, XDG_STATE_HOME, XDG_CONFIG_DIRS).
Windows:   %APPDATA%\cterm (конфигурация и темы),
           %LOCALAPPDATA%\cterm (состояние окна - машинно-локальное).
macOS:     ~/Library/Application Support/cterm (конфигурация, темы и
           состояние).

os.UserConfigDir/os.UserCacheDir дают правильный каталог для текущей ОС;
переменные CTERM_CONFIG/CTERM_STATE и XDG_* (Linux) остаются высшим
приоритетом - скрипты и тесты работают как раньше.
*/

// xdgHome на Windows отбрасывает пути без тома (например, от Linux-хоста)
// и пути относительно текущего каталога диска.
func xdgHome(name string) string {
	dir := os.Getenv(name)
	if runtime.GOOS == "windows" && !filepath.IsAbs(dir) {
		return ""
	}
	return dir
}

// configDir возвращает каталог конфигурации приложения.
func configDir() string {
	if dir := xdgHome("XDG_CONFIG_HOME"); dir != "" {
		return filepath.Join(dir, AppName)
	}
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		return ""
	}
	return filepath.Join(dir, AppName)
}

// stateDir возвращает каталог файла состояния окна.
//
// Linux/BSD: XDG_STATE_HOME или ~/.local/state (состояние не кэш).
// Windows: %LOCALAPPDATA% (os.UserCacheDir) - машинно-локальное состояние.
// macOS: ~/Library/Application Support (os.UserConfigDir).
func stateDir() string {
	if dir := xdgHome("XDG_STATE_HOME"); dir != "" {
		return filepath.Join(dir, AppName)
	}
	if runtime.GOOS == "windows" {
		if dir, err := os.UserCacheDir(); err == nil && dir != "" {
			return filepath.Join(dir, AppName)
		}
		return ""
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "freebsd" &&
		runtime.GOOS != "openbsd" && runtime.GOOS != "netbsd" {
		// macOS: Application Support (как конфигурация).
		if dir, err := os.UserConfigDir(); err == nil && dir != "" {
			return filepath.Join(dir, AppName)
		}
		return ""
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".local", "state", AppName)
}

// OSKStatePath возвращает путь файла состояния экранной клавиатуры:
// <stateDir>/osk.json (XDG_STATE_HOME, LOCALAPPDATA или Application
// Support). CTERM_STATE намеренно не используется: это путь окна, а
// клавиатура живёт в каталоге состояния приложения.
func OSKStatePath() string {
	dir := stateDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "osk.json")
}

// themesDir возвращает каталог пользовательских тем.
func themesDir() string {
	dir := configDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "themes")
}

// configSearchDirs возвращает каталоги поиска конфигурации в порядке
// приоритета.
//
// Linux/BSD: XDG_CONFIG_HOME, ~/.config, XDG_CONFIG_DIRS, /etc.
// Windows/macOS: только каталог пользователя (системных каталогов
// конфигурации в стиле /etc там нет).
func configSearchDirs() []string {
	var dirs []string
	if dir := configDir(); dir != "" {
		dirs = append(dirs, dir)
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "freebsd" &&
		runtime.GOOS != "openbsd" && runtime.GOOS != "netbsd" {
		return dirs
	}
	if xdg := os.Getenv("XDG_CONFIG_DIRS"); xdg != "" {
		for _, d := range strings.Split(xdg, ":") {
			if d != "" {
				dirs = append(dirs, filepath.Join(d, AppName))
			}
		}
	}
	dirs = append(dirs, filepath.Join("/etc", AppName))
	return dirs
}

// EOF: "paths.go"
