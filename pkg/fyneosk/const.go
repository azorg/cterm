// File: "const.go"

package fyneosk

// Фундаментальные константы пакета (CODING-STANDARD: без магических чисел).
const (
	// minKeyScale/maxKeyScale - пределы высоты клавиши как доли ширины
	// (соотношение сторон 0.2..3.0; уточнение 2026-11-25).
	minKeyScale = 0.2
	maxKeyScale = 3.0

	// landscapeRatio - порог авто-ориентации: альбом только при w > h*ratio.
	landscapeRatio = 1.2

	// minContrast - минимальный контраст надписи к фону (WCAG AA, крупный).
	minContrast = 3.0

	// fillAlpha - прозрачность LOCK-заливки (0xAA), чтобы видеть фон.
	fillAlpha = 0xAA
)

// EOF: "const.go"
