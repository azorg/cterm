// File: "contrast_test.go"

package vt

import (
	"image/color"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_SelectionContrast_Builtins - ИЗМЕРИМОЕ требование к выделению
// (WCAG 2.1, SPEC W5): у всех встроенных тем фон выделения отличается от
// обычного фона не менее чем в 3:1 (SC 1.4.11), а текст на выделении - не
// менее 4.5:1 (SC 1.4.3 AA). Метрика введена по замечанию пользователя
// «выделение слишком бледное» (2026.11.20) вместо экспертной оценки.
func Test_SelectionContrast_Builtins(t *testing.T) {
	for _, name := range StandardThemeNames {
		th, ok := BuiltinTheme(name)
		require.True(t, ok, name)
		bg := th.BackgroundColor()
		sel := th.SelectionVisible()
		ratio := ContrastRatio(sel, bg)
		require.True(t, ratio >= SelectionMinContrast,
			"%s: фон выделения/фон = %.2f < %.1f", name, ratio,
			SelectionMinContrast)

		text := th.SelectionText(th.ForegroundColor())
		textRatio := ContrastRatio(text, sel)
		require.True(t, textRatio >= SelectionTextMinContrast,
			"%s: текст/выделение = %.2f < %.1f", name, textRatio,
			SelectionTextMinContrast)
		require.NotEqual(t, th.BackgroundColor(), sel,
			"%s: выделение не должно сливаться с фоном", name)
	}
}

// Test_SelectionContrast_Colors - текст ПРОГРАММЫ (ANSI-цвета) на фоне
// выделения тоже должен читаться: SelectionText выбирает между цветом
// программы и цветом фона (инверсия), и это не хуже 3:1 для любого из 16
// цветов палитры (для насыщенных цветов 4.5:1 недостижимо физически).
func Test_SelectionContrast_Colors(t *testing.T) {
	for _, name := range StandardThemeNames {
		th, ok := BuiltinTheme(name)
		require.True(t, ok, name)
		sel := th.SelectionVisible()
		for i, c := range th.Palette {
			got := th.SelectionText(c)
			ratio := ContrastRatio(got, sel)
			require.True(t, ratio >= 3.0,
				"%s: цвет %d на выделении = %.2f", name, i, ratio)
		}
	}
}

// Test_SelectionContrast_Ensure - бледная пользовательская тема доводится
// до порога: EnsureSelectionContrast сохраняет оттенок, но делает
// выделение видимым (тёмный фон - светлее, светлый - темнее).
func Test_SelectionContrast_Ensure(t *testing.T) {
	for _, dark := range []bool{true, false} {
		bg := color.RGBA{R: 0x10, G: 0x10, B: 0x10, A: 0xff}
		fg := color.RGBA{R: 0xEE, G: 0xEE, B: 0xEE, A: 0xff}
		if !dark {
			bg = color.RGBA{R: 0xF2, G: 0xEC, B: 0xE0, A: 0xff}
			fg = color.RGBA{R: 0x20, G: 0x18, B: 0x14, A: 0xff}
		}
		th := Theme{Name: "custom", Background: bg, Foreground: fg,
			Selection: color.RGBA{R: 0x12, G: 0x12, B: 0x12, A: 0x22},
			Normal:    make([]color.RGBA, 8), Bright: make([]color.RGBA, 8)}
		require.NoError(t, th.Build())
		sel := th.SelectionVisible()
		require.True(t, ContrastRatio(sel, bg) >= SelectionMinContrast,
			"тёмный фон=%v: контраст выделения %.2f", dark,
			ContrastRatio(sel, bg))
		got := th.SelectionText(fg)
		require.True(t, ContrastRatio(got, sel) >= SelectionTextMinContrast,
			"тёмный фон=%v: контраст текста %.2f", dark,
			ContrastRatio(got, sel))
	}
}

// EOF: "contrast_test.go"
