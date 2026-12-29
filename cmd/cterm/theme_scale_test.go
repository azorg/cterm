// File: "theme_scale_test.go"

//go:build gui

package main

import (
	"math"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

// Test_ClampUIScale - пределы 0.1..10 и fail-closed на некорректное
// значение (SPEC W2c).
func Test_ClampUIScale(t *testing.T) {
	inDelta(t, uiScaleMin, clampUIScale(0.01), 1e-9)
	inDelta(t, uiScaleMin, clampUIScale(0.1), 1e-9)
	inDelta(t, 2.5, clampUIScale(2.5), 1e-9)
	inDelta(t, uiScaleMax, clampUIScale(100), 1e-9)
	inDelta(t, 1, clampUIScale(0), 1e-9)
	inDelta(t, 1, clampUIScale(-3), 1e-9)
	inDelta(t, 1, clampUIScale(math.NaN()), 1e-9)
}

// Test_UIScaleNext проверяет шаг в 1/20 декады, сброс и пределы (SPEC W2a).
func Test_UIScaleNext(t *testing.T) {
	const stepsPerDecade = 20
	step := math.Pow(10, 1.0/stepsPerDecade)
	inDelta(t, step, uiScaleNext(1, +1), 1e-9)
	inDelta(t, 1/step, uiScaleNext(1, -1), 1e-9)
	inDelta(t, 1, uiScaleNext(2.5, 0), 1e-9)
	inDelta(t, 2.5, uiScaleNext(uiScaleNext(2.5, +1), -1), 1e-9)

	// Двадцать шагов от 1 в каждом направлении достигают границы.
	up, down := 1.0, 1.0
	for i := 0; i < stepsPerDecade; i++ {
		up = uiScaleNext(up, +1)
		down = uiScaleNext(down, -1)
	}
	inDelta(t, 10, up, 1e-6)
	inDelta(t, 0.1, down, 1e-6)

	// Дальше пределов не уходим; ноль/мусор - от умолчания.
	inDelta(t, uiScaleMax, uiScaleNext(uiScaleMax, +1), 1e-9)
	inDelta(t, uiScaleMin, uiScaleNext(uiScaleMin, -1), 1e-9)
	inDelta(t, step, uiScaleNext(0, +1), 1e-9)
}

// Test_ScaledTheme - масштабирующая тема умножает ВСЕ размеры (текст,
// отступы, иконки), а цвета/шрифты/иконки не меняет (SPEC W2c).
func Test_ScaledTheme(t *testing.T) {
	base := theme.DefaultTheme()
	scaled := newScaledTheme(base, 2)
	require.NotNil(t, scaled)

	for _, name := range []fyne.ThemeSizeName{
		theme.SizeNameText,
		theme.SizeNamePadding,
		theme.SizeNameInnerPadding,
		theme.SizeNameInlineIcon,
	} {
		inDelta(t, float64(base.Size(name)*2), float64(scaled.Size(name)),
			1e-6, string(name))
	}
	// Цвета, шрифты и иконки берутся у базовой темы без изменений.
	require.Equal(t,
		base.Color(theme.ColorNameBackground, theme.VariantDark),
		scaled.Color(theme.ColorNameBackground, theme.VariantDark))
	require.True(t, base.Font(fyne.TextStyle{Bold: true}) ==
		scaled.Font(fyne.TextStyle{Bold: true}))
	require.True(t, base.Icon(theme.IconNameHome) ==
		scaled.Icon(theme.IconNameHome))
}

// Test_NewScaledTheme - масштаб 1 (и некорректный) не оборачивает тему:
// иначе все размеры проходили бы через лишний слой.
func Test_NewScaledTheme(t *testing.T) {
	base := theme.DefaultTheme()
	require.True(t, newScaledTheme(base, 1) == base)
	require.True(t, newScaledTheme(base, 0) == base)
	require.True(t, newScaledTheme(base, -2) == base)
	require.True(t, newScaledTheme(nil, 2) == nil)
}

// Test_WindowBackgroundFollowsTheme - регресс жалобы пользователя
// 2026.11.28 (баг 0233): «цвет фона заголовков вкладок НЕ меняется на
// лету после смены цветовой темы», «у неактивных вкладок цвет фона
// совпадает с цветом шрифта» (тема GOST). Фон окна - прямоугольник под
// прозрачной панелью вкладок; он задавался один раз при старте и после
// смены темы оставался прежним, поэтому подписи неактивных вкладок
// (цвет текста НОВОЙ темы) сливались с фоном СТАРОЙ.
func Test_WindowBackgroundFollowsTheme(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	dark, ok := vt.BuiltinTheme("dark")
	require.True(t, ok)
	gost, ok := vt.BuiltinTheme("gost")
	require.True(t, ok)
	require.NotEqual(t, dark.BackgroundColor(), gost.BackgroundColor(),
		"темы различаются фоном")

	old := windowBg
	t.Cleanup(func() { windowBg = old })
	windowBg = canvas.NewRectangle(dark.BackgroundColor())
	setWindowBackground(gost)
	require.Equal(t, gost.BackgroundColor(), windowBg.FillColor,
		"фон окна следует за темой (иначе панель вкладок остаётся в "+
			"цвете прежней темы)")
	setWindowBackground(dark)
	require.Equal(t, dark.BackgroundColor(), windowBg.FillColor)
}

// EOF: "theme_scale_test.go"
