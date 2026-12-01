// File: "state_scale_test.go"

//go:build gui

package main

import (
	"path/filepath"
	"testing"

	"github.com/azorg/cterm"
	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_State_UIScaleAutoRoundTrip - регресс бага 0143: признак «масштаб
// подобран автоматически» сохраняется, чтобы ручной масштаб (Ctrl+plus/
// minus) на планшете не пересчитывался заново при следующем старте.
func Test_State_UIScaleAutoRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "window.yaml")

	st := cterm.WindowState{Width: 80, Height: 25}
	st.SetUIScale(1.37)
	st.SetUIScaleAuto(false)
	st.SetFontSize(14)
	require.NoError(t, cterm.SaveState(path, st))

	got, found, err := cterm.LoadState(path)
	require.NoError(t, err)
	require.True(t, found)
	v, ok := got.UIScaleValue()
	require.True(t, ok, "масштаб прочитан")
	require.Equal(t, 1.37, v)
	f, ok := got.FontSizeValue()
	require.True(t, ok, "кегль прочитан")
	require.Equal(t, 14.0, f)
	auto, known := got.UIScaleAutoValue()
	require.True(t, known, "признак «авто» сохранён")
	require.False(t, auto, "масштаб выбран пользователем")

	// Старый файл без поля: признак неизвестен (трактуем как авто).
	require.NoError(t, cterm.SaveState(path,
		cterm.WindowState{Width: 80, Height: 25}))
	old, _, err := cterm.LoadState(path)
	require.NoError(t, err)
	_, known = old.UIScaleAutoValue()
	require.False(t, known, "старый файл не знает про авто")
}

// EOF: "state_scale_test.go"
