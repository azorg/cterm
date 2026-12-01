// File: "mobile.go"

//go:build gui

/*
Мобильное («планшетное») представление cterm (SPEC-MOBILE).

Что делает этот файл:
  - выбирает размеры окна под ориентацию: portrait = (min, max) экрана,
    landscape = (max, min);
  - «поворот на 90°» — смена ориентации представления (размеры окна местами
  - ориентация клавиатуры), без пересоздания сеансов (SPEC-MOBILE M2.2);
  - auto: ориентация по форме экрана (выше — портрет, иначе альбом).

Физический поворот экрана на Linux выполняет ОС/композитор, на Aurora —
композитор (P7). Fyne не трансформирует канву, поэтому «поворот» — это
раскладка, а не поворот пикселей.
*/
package main

import (
	"math"

	"fyne.io/fyne/v2"
)

// Цели автоподбора масштаба в мобильном режиме (U-57).
const (
	// mobileTargetCols - желаемое число колонок в портретной ориентации:
	// 80 или чуть больше (запрос пользователя 2026.11.22). Целимся в
	// target+1, чтобы округление вниз при расчёте сетки не дало 79.
	mobileTargetCols = 80
	// mobileMinRows - минимум строк при открытой клавиатуре: если
	// подобранный по ширине кегль оставляет меньше, кегль уменьшается.
	mobileMinRows = 24
)

// mobileFitScale подбирает масштаб UI так, чтобы в ПОРТРЕТЕ (узкая
// сторона экрана по ширине) помещалось не меньше mobileTargetCols
// колонок, а строк оставалось не меньше minRows (U-57).
//
// cell - размер клетки терминала при масштабе 1 (кегль из конфигурации,
// без масштаба). cur - текущий масштаб: возвращается, если подобрать
// нельзя (экран/клетка неизвестны, нулевые размеры).
//
// Ограничения: масштаб клампится к 0.1..10; «строк» считаем по ПОЛНОЙ
// высоте экрана (клавиатура занимает часть окна, но её высота зависит от
// масштаба и учитывается отдельно - U-59).
func mobileFitScale(screen, cell fyne.Size, target, minRows int,
	cur float64) float64 {

	if screen.Width <= 0 || screen.Height <= 0 || cell.Width <= 0 ||
		cell.Height <= 0 || target <= 0 {
		return clampUIScale(cur)
	}
	// Портрет: ширина - короткая сторона экрана.
	width := screen.Width
	if screen.Height < width {
		width = screen.Height
	}
	// target+1: с округлением вниз получим target..target+1 колонку.
	cols := float64(target) + 1
	s := float64(width) / (float64(cell.Width) * cols)
	if minRows > 0 {
		// Потолок по строкам: кегль не должен «съесть» вертикаль.
		maxByRows := float64(screen.Height) /
			(float64(cell.Height) * float64(minRows))
		if maxByRows > 0 && s > maxByRows {
			s = maxByRows
		}
	}
	if math.IsNaN(s) || s <= 0 {
		return clampUIScale(cur)
	}
	return clampUIScale(s)
}

// mobileOrient возвращает действующую ориентацию: для "auto" - по форме
// экрана (портрет, если экран выше, чем шире).
func mobileOrient(screen fyne.Size, want string) string {
	switch want {
	case "portrait", "landscape":
		return want
	}
	if screen.Height > screen.Width {
		return "portrait"
	}
	return "landscape"
}

// mobileDims возвращает размер окна под ориентацию: портрет — узкая
// сторона по ширине, альбом — наоборот.
func mobileDims(screen fyne.Size, orient string) fyne.Size {
	if screen.Width <= 0 || screen.Height <= 0 {
		return fyne.Size{}
	}
	short, long := screen.Width, screen.Height
	if short > long {
		short, long = long, short
	}
	if orient == "portrait" {
		return fyne.NewSize(short, long)
	}
	return fyne.NewSize(long, short)
}

// toggleMobileOrient возвращает противоположную ориентацию.
func toggleMobileOrient(orient string) string {
	if orient == "portrait" {
		return "landscape"
	}
	return "portrait"
}

// EOF: "mobile.go"
