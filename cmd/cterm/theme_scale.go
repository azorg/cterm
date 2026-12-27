// File: "theme_scale.go"

//go:build gui

/*
Масштаб всего UI (SPEC W2a).

Ctrl+= (или Ctrl+plus), Ctrl+- и Ctrl+0 меняют НЕ только кегль терминала,
а масштаб всего интерфейса: кнопки, вкладки, меню, подписи, диалоги,
экранная клавиатура и терминальный шрифт. Масштаб — логарифмический:
20 шагов на декаду (10^(1/20) ≈ 1.122), диапазон 0.1..10, умолчание 1.

Размер окна при этом НЕ меняется (SPEC W11b): сетка терминала
пересчитывается и центрируется.
*/
package main

import (
	"image/color"
	"math"

	"fyne.io/fyne/v2"
)

// Масштаб UI: пределы и шаг (20 шагов на декаду).
const (
	uiScaleMin  = 0.1
	uiScaleMax  = 10.0
	uiScaleStep = 20.0 // шагов на декаду
)

// clampUIScale приводит масштаб к пределам 0.1..10. Некорректное
// значение (NaN, 0, отрицательное) даёт умолчание 1 (fail-closed).
func clampUIScale(s float64) float64 {
	if math.IsNaN(s) || s <= 0 {
		return 1
	}
	if s < uiScaleMin {
		return uiScaleMin
	}
	if s > uiScaleMax {
		return uiScaleMax
	}
	return s
}

// uiScaleNext возвращает масштаб после одного шага: dir>0 — увеличить,
// dir<0 — уменьшить, 0 — сброс к 1.0. Шаг логарифмический.
func uiScaleNext(cur float64, dir int) float64 {
	cur = clampUIScale(cur)
	if dir == 0 {
		return 1
	}
	f := math.Pow(10, 1/uiScaleStep)
	if dir < 0 {
		return clampUIScale(cur / f)
	}
	return clampUIScale(cur * f)
}

// scaledTheme масштабирует ВСЕ размеры темы Fyne (текст, отступы,
// иконки), сохраняя цвета и ресурсы шрифтов. Его использует приложение,
// чтобы Ctrl+plus/minus меняли масштаб меню/кнопок/диалогов.
type scaledTheme struct {
	base  fyne.Theme
	scale float32
}

func (t *scaledTheme) Color(name fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	return t.base.Color(name, v)
}

func (t *scaledTheme) Font(style fyne.TextStyle) fyne.Resource {
	return t.base.Font(style)
}

func (t *scaledTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return t.base.Icon(name)
}

func (t *scaledTheme) Size(name fyne.ThemeSizeName) float32 {
	if t.scale <= 0 || t.scale == 1 {
		return t.base.Size(name)
	}
	return t.base.Size(name) * t.scale
}

// newScaledTheme оборачивает тему масштабом (scale<=0 или 1 — как есть).
func newScaledTheme(base fyne.Theme, scale float32) fyne.Theme {
	if base == nil || scale <= 0 || scale == 1 {
		return base
	}
	return &scaledTheme{base: base, scale: scale}
}

// EOF: "theme_scale.go"
