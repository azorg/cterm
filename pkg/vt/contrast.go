// File: "contrast.go"

package vt

import (
	"image/color"
	"math"
)

/*
Измеримый контраст выделения (WCAG 2.1).

Выделение в терминале - это ФОН под текстом, поэтому «бледность» - не
вкусовщина, а измеримая величина:

  - WCAG 2.1 SC 1.4.11 (Non-text Contrast): фон выделения должен
    отличаться от обычного фона не менее чем в 3:1 - иначе пользователь
    не видит, что текст выделен;
  - WCAG 2.1 SC 1.4.3 (Contrast Minimum, AA): текст на фоне выделения -
    не менее 4.5:1 (обычный текст).

Требование введено по замечанию пользователя 2026.11.20 («выделение
СЛИШКОМ бледное») именно как МЕТРИКА, а не экспертная оценка: значения
проверяются тестом Test_Theme_SelectionContrast, а Theme.Build() доводит
фон выделения темы до порога, если автор темы задал слишком прозрачный
selection (fail-visible, а не fail-silent: выделение обязано быть видно).
*/

// Пороги контраста выделения (WCAG 2.1).
const (
	// SelectionMinContrast - фон выделения к обычному фону (SC 1.4.11).
	SelectionMinContrast = 3.0
	// SelectionTextMinContrast - текст на фоне выделения (SC 1.4.3 AA).
	SelectionTextMinContrast = 4.5
)

// relativeLuminance возвращает относительную яркость цвета (WCAG 2.1).
func relativeLuminance(c color.RGBA) float64 {
	lin := func(v uint8) float64 {
		f := float64(v) / 255
		if f <= 0.03928 {
			return f / 12.92
		}
		return math.Pow((f+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}

// ContrastRatio возвращает отношение контраста двух цветов по WCAG 2.1
// (от 1 до 21). Альфа-канал игнорируется: цвета должны быть уже
// наложенными на фон (см. SelectionBackground).
func ContrastRatio(a, b color.RGBA) float64 {
	la, lb := relativeLuminance(a), relativeLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// SelectionBackground возвращает ФАКТИЧЕСКИЙ цвет фона выделения: цвет
// Selection темы (с альфой) поверх обычного фона. Именно он сравнивается
// с фоном по контрасту, поэтому метрика не зависит от значения альфы.
func (t *Theme) SelectionBackground() color.RGBA {
	if t == nil {
		return color.RGBA{A: 0xff}
	}
	bg := t.Background
	bg.A = 0xff
	sel := t.Selection
	if sel.A == 0 {
		// Selection не задан: Build выведет его, но на всякий случай
		// считаем как «фона нет» - текущий фон.
		return bg
	}
	if sel.A == 0xff {
		return color.RGBA{R: sel.R, G: sel.G, B: sel.B, A: 0xff}
	}
	k := float64(sel.A) / 255
	mix := func(f, b uint8) uint8 {
		return uint8(float64(f)*k + float64(b)*(1-k) + 0.5)
	}
	return color.RGBA{R: mix(sel.R, bg.R), G: mix(sel.G, bg.G),
		B: mix(sel.B, bg.B), A: 0xff}
}

// SelectionVisible возвращает фон выделения, ДОВЕДЁННЫЙ до порогов
// контраста (SelectionMinContrast к фону, SelectionTextMinContrast к
// тексту темы): оттенок темы сохраняется (смешивание с белым на тёмном
// фоне и с чёрным на светлом), но бледное выделение не рисуется -
// пользователь должен видеть, что текст выделен (замечание пользователя
// 2026.11.20, метрика WCAG вместо «на глаз»).
func (t *Theme) SelectionVisible() color.RGBA {
	if t == nil {
		return color.RGBA{A: 0xff}
	}
	cp := *t
	cp.EnsureSelectionContrast()
	return cp.SelectionBackground()
}

// SelectionText возвращает цвет ТЕКСТА на фоне выделения: из обычного
// цвета текста и цвета фона выбирается тот, что даёт больший контраст с
// фоном выделения (WCAG 2.1 SC 1.4.3, порог SelectionTextMinContrast).
//
// Нужен потому, что фон выделения ради видимости (3:1) на тёмной теме
// становится светлым: светлый текст на нём нечитаем, и выбранный текст
// рисуется цветом фона темы (инверсия), как в xterm.
func (t *Theme) SelectionText(fg color.RGBA) color.RGBA {
	if t == nil {
		return fg
	}
	bg := t.SelectionVisible()
	if ContrastRatio(fg, bg) >= SelectionTextMinContrast {
		return fg
	}
	alt := t.Background
	alt.A = 0xff
	if ContrastRatio(alt, bg) > ContrastRatio(fg, bg) {
		return alt
	}
	return fg
}

// EnsureSelectionContrast доводит фон выделения до порогов
// SelectionMinContrast/SelectionTextMinContrast (WCAG 2.1), сохраняя
// оттенок темы: цвет выделения смешивается с белым (тёмный фон) или с
// чёрным (светлый фон) до достижения порога.
//
// Вызывается из Build: тема со «слишком прозрачным» selection получает
// заметное выделение, а не бледный фон. Если порог недостижим (крайние
// цвета), берётся направление, максимизирующее контраст.
func (t *Theme) EnsureSelectionContrast() {
	if t == nil {
		return
	}
	bg := t.Background
	bg.A = 0xff
	sel := t.Selection
	// Направление смешивания: тёмный фон - светлое выделение, светлый -
	// тёмное.
	target := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	if relativeLuminance(bg) >= 0.5 {
		target = color.RGBA{A: 0xff}
	}
	// Сохраняем оттенок: основа - цвет выделения темы (если он задан),
	// иначе сам фон.
	base := color.RGBA{R: sel.R, G: sel.G, B: sel.B, A: 0xff}
	if sel.A == 0 {
		base = bg
	}
	candidate := func(k float64) color.RGBA {
		return color.RGBA{
			R: uint8(float64(base.R)*(1-k) + float64(target.R)*k + 0.5),
			G: uint8(float64(base.G)*(1-k) + float64(target.G)*k + 0.5),
			B: uint8(float64(base.B)*(1-k) + float64(target.B)*k + 0.5),
			A: 0xff,
		}
	}
	// Наименьшее k, при котором выполняются ОБА порога (метрика, а не
	// вкус): шаг 1/20, проверка с запасом 0.01.
	for i := 0; i <= 40; i++ {
		k := float64(i) / 40
		c := candidate(k)
		if ContrastRatio(c, bg) >= SelectionMinContrast+0.01 &&
			ContrastRatio(t.Foreground, c) >= SelectionTextMinContrast+0.01 {
			// Оставляем альфу: сам цвет уже непрозрачный, отрисовка
			// выделения просто закрасит фон.
			t.Selection = c
			return
		}
	}
	// Порог недостижим: берём направление с максимальным контрастом.
	best, bestRatio := candidate(1), 0.0
	for i := 0; i <= 40; i++ {
		c := candidate(float64(i) / 40)
		if r := ContrastRatio(c, bg); r > bestRatio {
			best, bestRatio = c, r
		}
	}
	t.Selection = best
}

// HoverMinContrast - минимальный контраст заливки НАВЕДЕНИЯ к фону
// (WCAG 2.1 SC 1.4.11, Non-text Contrast): подсветка кнопки/плашки
// обязана быть видна, иначе «наведение не работает» (жалобы
// пользователя 2026.11.28, баг 0236).
const HoverMinContrast = 3.0

// EnsureHoverContrast доводит TabHover до видимого контраста с фоном.
//
// Причина: автор темы (или экспорт темы) мог задать tab-hover почти
// равным фону - тогда наведение у кнопок «+»/«×»/«⋯» и ручки плиток не
// видно вовсе (реальный случай: tab-hover {27,32,36} при фоне {7,11,15},
// контраст ~1.15). Смешиваем с TabActiveFg (цвет подписи плашки) - это
// нейтральный оттенок темы, поэтому палитра не «портится»; на тёмной
// теме заливка светлеет, на светлой - темнеет. Идемпотентно: если
// контраст уже достаточен, значение не меняется (Build можно звать
// многократно).
func (t *Theme) EnsureHoverContrast() {
	if t == nil {
		return
	}
	bg := t.Background
	bg.A = 0xff
	h := t.TabHover
	h.A = 0xff
	if ContrastRatio(h, bg) >= HoverMinContrast {
		t.TabHover = h
		return
	}
	target := t.TabActiveFg
	target.A = 0xff
	if target.A == 0 || ContrastRatio(target, bg) <= 1.2 {
		target = t.Foreground
		target.A = 0xff
	}
	// 20 шагов по 5%: ближайший к исходному оттенку, дающий порог.
	for i := 1; i <= 20; i++ {
		c := blendRGB(h, target, float64(i)/20)
		if ContrastRatio(c, bg) >= HoverMinContrast {
			t.TabHover = c
			return
		}
	}
	t.TabHover = target
}

// HoverFill возвращает заливку наведения, пригодную для отрисовки:
// TabHover темы, доведённый до HoverMinContrast (см. EnsureHoverContrast).
// Работает и для темы, не прошедшей Build (значение tab-hover не задано -
// выводится из фона/текста, как в Build).
func (t *Theme) HoverFill() color.RGBA {
	if t == nil {
		return color.RGBA{A: 0xff}
	}
	cp := *t
	if cp.TabHover.A == 0 {
		cp.TabHover = blendRGB(cp.Background, cp.Foreground, TabHoverMix)
	}
	cp.EnsureHoverContrast()
	return cp.TabHover
}

// EOF: "contrast.go"
