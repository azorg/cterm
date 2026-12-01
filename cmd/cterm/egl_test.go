// File: "egl_test.go"

//go:build gui

package main

import (
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// envOf - поддельное окружение процесса: getenv/setenv поверх map.
type envOf map[string]string

func (e envOf) get(k string) string { return e[k] }

func (e envOf) set(k, v string) error {
	e[k] = v
	return nil
}

// Test_EnsureWaylandEGL - регресс бага 0115: на Aurora
// (WAYLAND_DISPLAY задан ПУТЁМ) приложение обязано выставить
// EGL_PLATFORM=wayland ДО инициализации GL, иначе libhybris выбирает
// Android-EGL и старт из меню ОС падает с assertion ANativeWindow.
func Test_EnsureWaylandEGL(t *testing.T) {
	cases := []struct {
		name    string
		env     envOf
		wantSet bool
	}{
		{"aurora-relative-path",
			envOf{"WAYLAND_DISPLAY": "../../display/wayland-0"}, true},
		{"aurora-absolute-path",
			envOf{"WAYLAND_DISPLAY": "/run/display/wayland-0"}, true},
		// Обычный Wayland-десктоп: короткое имя сокета — не трогаем.
		{"desktop-wayland", envOf{"WAYLAND_DISPLAY": "wayland-0"}, false},
		// X11/SSH: Wayland-переменной нет вовсе.
		{"x11", envOf{}, false},
		// Уже задано (launcher) — не перебиваем, даже если значение иное.
		{"already-set", envOf{"WAYLAND_DISPLAY": "/run/display/wayland-0",
			"EGL_PLATFORM": "device"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			changed := ensureWaylandEGL(c.env.get, c.env.set)
			require.Equal(t, c.wantSet, changed,
				"EGL_PLATFORM выставлен: %v", c.wantSet)
			if c.wantSet {
				require.Equal(t, "wayland", c.env["EGL_PLATFORM"])
			}
		})
	}

	// nil-функции не паникуют (fail-closed).
	require.False(t, ensureWaylandEGL(nil, nil))
}

// EOF: "egl_test.go"
