// File: "display_unix_test.go"

//go:build gui && (linux || freebsd || openbsd || netbsd) && !android

package main

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_Display_Available - окружение определяет доступность платформы:
// пустые DISPLAY/WAYLAND_DISPLAY и нет FYNE_PLATFORM - окна не будет.
func Test_Display_Available(t *testing.T) {
	t.Setenv(envDisplay, "")
	t.Setenv(envWaylandDisplay, "")
	t.Setenv(envFynePlatform, "")
	require.False(t, displayAvailable(), "пустое окружение - платформы нет")
	require.ErrorIs(t, checkDisplay(), ErrNoDisplay, "проверка даёт ErrNoDisplay")

	t.Setenv(envDisplay, ":0")
	require.True(t, displayAvailable(), "X11 по DISPLAY")

	t.Setenv(envDisplay, "")
	t.Setenv(envWaylandDisplay, "wayland-0")
	require.True(t, displayAvailable(), "Wayland по WAYLAND_DISPLAY")

	// FYNE_PLATFORM перекрывает автоопределение в Fyne - это тоже признак
	// явно выбранной платформы.
	t.Setenv(envWaylandDisplay, "")
	t.Setenv(envFynePlatform, platformWayland)
	require.True(t, displayAvailable(), "FYNE_PLATFORM=wayland")
	t.Setenv(envFynePlatform, platformX11)
	require.True(t, displayAvailable(), "FYNE_PLATFORM=x11")
	t.Setenv(envFynePlatform, "auto")
	require.False(t, displayAvailable(), "иное значение FYNE_PLATFORM не в счёт")
}

// Test_Display_RunWithoutDisplay - регресс бага 0006: запуск cterm без
// дисплея возвращает ErrNoDisplay ДО создания окна и сеанса pty, а не
// падает паникой из GLFW.
func Test_Display_RunWithoutDisplay(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CTERM_STATE", filepath.Join(dir, "window.yaml"))
	t.Setenv("CTERM_CONFIG", "")
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "cfg"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
	t.Setenv(envDisplay, "")
	t.Setenv(envWaylandDisplay, "")
	t.Setenv(envFynePlatform, "")

	err := run(nil)
	require.True(t, errors.Is(err, ErrNoDisplay),
		"без дисплея - ErrNoDisplay, получено: %v", err)
}

// EOF: "display_unix_test.go"
