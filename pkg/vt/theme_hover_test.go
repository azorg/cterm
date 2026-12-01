// File: "theme_hover_test.go"

// Видимость заливки наведения (баг 0236): tab-hover должен быть ЗАМЕТЕН
// на любой встроенной палитре и ярче tab-active.
package vt

import (
	"image/color"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_Theme_TabHoverVisible - TabHover контрастен фону и ярче TabActive.
func Test_Theme_TabHoverVisible(t *testing.T) {
	names := append([]string(nil), StandardThemeNames...)
	require.True(t, len(names) >= 10)
	for _, name := range names {
		th, ok := BuiltinTheme(name)
		require.True(t, ok, name)
		_ = th.Build()
		require.Equal(t, uint8(0xff), th.TabHover.A,
			"%s: заливка наведения должна быть непрозрачной", name)
		require.NotEqual(t, th.Background, th.TabHover,
			"%s: наведение не должно совпадать с фоном", name)
		// Заметность: контраст к фону не ниже HoverMinContrast (WCAG
		// 1.4.11, 3:1) - Build доводит бледные значения (баг 0236,
		// четвёртая итерация: тема товарища автора задавала tab-hover
		// почти равным фону).
		c := ContrastRatio(th.TabHover, th.Background)
		require.True(t, c >= HoverMinContrast,
			"%s: контраст tab-hover к фону %.2f < %.1f",
			name, c, HoverMinContrast)
		// Hover ярче активной: наведение на активную вкладку видно.
		ca := ContrastRatio(th.TabActive, th.Background)
		require.True(t, c > ca,
			"%s: hover %.2f должен быть ярче active %.2f", name, c, ca)
		// Подпись на заливке остаётся читаемой (не «белым по белому»).
		ct := ContrastRatio(th.TabActiveFg, th.TabHover)
		require.True(t, ct >= 2.1,
			"%s: контраст текста к заливке наведения %.2f < 2.3",
			name, ct)
	}
}

// Test_Theme_TabHoverMix - доля смеси зафиксирована (SPEC U3).
func Test_Theme_TabHoverMix(t *testing.T) {
	require.Equal(t, 0.50, TabHoverMix)
}

// Test_Theme_HoverContrastEnforced - значение tab-hover, заданное в теме
// почти равным фону, доводится до HoverMinContrast (баг 0236, четвёртая
// итерация: в теме товарища автора tab-hover {27,32,36} при фоне
// {7,11,15} давал контраст 1.15 - подсветка [X]/[+] была невидима).
func Test_Theme_HoverContrastEnforced(t *testing.T) {
	th, _ := BuiltinTheme("dark")
	th.TabHover = th.Background // «невидимая» подсветка из темы
	th.TabActiveFg = color.RGBA{R: 214, G: 226, B: 234, A: 0xff}
	require.NoError(t, th.Build())
	c := ContrastRatio(th.TabHover, th.Background)
	require.True(t, c >= HoverMinContrast,
		"Build должен довести tab-hover до %.1f (получено %.2f)",
		HoverMinContrast, c)
	require.NotEqual(t, th.Background, th.TabHover)

	// Идемпотентность: повторный Build значение не меняет.
	before := th.TabHover
	require.NoError(t, th.Build())
	require.Equal(t, before, th.TabHover)

	// HoverFill работает и без Build (тема собрана вручную).
	raw := Theme{Background: color.RGBA{R: 7, G: 11, B: 15, A: 0xff},
		Foreground:  color.RGBA{R: 214, G: 226, B: 234, A: 0xff},
		TabActiveFg: color.RGBA{R: 214, G: 226, B: 234, A: 0xff},
		TabHover:    color.RGBA{R: 27, G: 32, B: 36, A: 0xff}}
	hf := raw.HoverFill()
	require.True(t, ContrastRatio(hf, raw.Background) >= HoverMinContrast,
		"HoverFill обязан давать видимую заливку")
}

// EOF: "theme_hover_test.go"
