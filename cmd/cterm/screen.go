// File: "screen.go"

//go:build gui

/*
Размер экрана для оконной логики (позиция окна с --osk, «развернуть»).

Fyne не отдаёт размер монитора: у desktop-драйвера glfw нет ScreenSize().
Поэтому спрашиваем GLFW напрямую - он уже инициализирован Fyne, а
GetPrimaryMonitor/GetVideoMode безопасны после инициализации. Без этого
на планшете окно вставало в (0,0), и клавиатура оказывалась в середине
экрана, а не у нижнего края.
*/
package main

import (
	"math"
	"os"
	"strconv"

	"fyne.io/fyne/v2"

	glfw "github.com/go-gl/glfw/v3.4/glfw"
)

// glfwScreenSize возвращает размер основного монитора в пикселях
// (нулевой - монитор неизвестен).
func glfwScreenSize() fyne.Size {
	mon := glfw.GetPrimaryMonitor()
	if mon == nil {
		return fyne.Size{}
	}
	mode := mon.GetVideoMode()
	if mode == nil || mode.Width <= 0 || mode.Height <= 0 {
		return fyne.Size{}
	}
	return fyne.NewSize(float32(mode.Width), float32(mode.Height))
}

// detectedScale вычисляет масштаб экрана по DPI монитора — тот же расчёт,
// что у Fyne (baseline 120 dpi, минимум 1, шаг 0.1): ширина в пикселях /
// физическая ширина в мм. Нужен ДО показа окна: до первого кадра
// Canvas().Scale() ещё 1, и окно успевало появиться «раздутым», а затем
// скачком уменьшалось (гонка/промаргивание при старте после --reset,
// баг 0136).
func detectedScale(widthMm, widthPx int) float64 {
	if widthMm <= 0 || widthPx <= 0 {
		return 1
	}
	dpi := float64(widthPx) / (float64(widthMm) / 25.4)
	if dpi > 1000 || dpi < 10 {
		return 1
	}
	s := dpi / 120
	if s < 1 {
		return 1
	}
	return math.Round(s*10) / 10
}

// preShowScale оценивает масштаб канвы ДО показа окна: FYNE_SCALE (если
// задан), иначе DPI основного монитора (как Fyne), иначе 1.
func preShowScale() float64 {
	if v := os.Getenv("FYNE_SCALE"); v != "" && v != "auto" {
		if f, err := strconv.ParseFloat(v, 64); err == nil && f > 0 {
			return f
		}
	}
	mon := glfw.GetPrimaryMonitor()
	if mon == nil {
		return 1
	}
	mode := mon.GetVideoMode()
	if mode == nil {
		return 1
	}
	wmm, _ := mon.GetPhysicalSize()
	return detectedScale(wmm, mode.Width)
}

// EOF: "screen.go"
