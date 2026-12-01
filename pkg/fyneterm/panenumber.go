// File: "panenumber.go"

package fyneterm

import (
	"image"
	"image/color"
	"math"
	"strconv"

	"github.com/azorg/cterm/pkg/vt"
)

/*
Номер плитки в правом нижнем углу (SPEC U9, запрос пользователя 2026.11.20).

Порядковый номер плитки (1..N) рисуется «рукописным» знаком - курсивным
начертанием шрифта терминала, крупнее клетки, поверх содержимого в правом
нижнем углу. Нумерация совпадает с порядком обхода дерева раскладки
(Depth-First): это тот же порядок, в котором работают Ctrl+PageUp/PageDown
и Ctrl+Shift+N, поэтому новичок видит, куда поведёт сочетание.

Номер ВЫКЛЮЧЕН при одном терминале (нумеровать нечего) и в режиме вкладок
(там номера вкладок видны на панели); решение о показе принимает контейнер
плиток (Tiles.refreshNumbers) - виджет только рисует то, что ему задали.

Видимость - измеримая (WCAG 2.1, как у выделения, SPEC W5): контраст знака
к фону не меньше PaneNumberMinContrast (3:1); цвет берётся из акцента темы
(курсор) и при необходимости доводится до порога.
*/

// Параметры знака номера плитки.
const (
	// PaneNumberScale - размер знака относительно клетки: равен шрифту
	// терминала (1.0), а не крупнее - иначе цифры выглядят чужеродно
	// (замечание пользователя 2026.11.20).
	PaneNumberScale = 1.0
	// PaneNumberMarginPx - минимальный отступ знака от правой/нижней
	// границы в пикселях. Должен быть БОЛЬШЕ половины толщины рамки
	// активной плитки (ActivePaneStroke) и запаса на курсив, иначе цифра
	// накладывается на границу и обрезается (баг 2026.11.20).
	PaneNumberMarginPx = 6
	// PaneNumberMinContrast - минимальный контраст знака к фону
	// (WCAG 2.1 SC 1.4.11, как у выделения).
	PaneNumberMinContrast = 3.0
	// PaneNumberAlpha - непрозрачность знака (0..255): знак заметен, но не
	// мешает читать содержимое под ним.
	PaneNumberAlpha = 0xd0
)

// SetPaneNumber задаёт порядковый номер плитки (0 - не рисовать).
func (t *Terminal) SetPaneNumber(n int) {
	if n < 0 {
		n = 0
	}
	t.mu.Lock()
	changed := t.paneNumber != n
	t.paneNumber = n
	t.mu.Unlock()
	if changed {
		t.refresh()
	}
}

// SetResizeSuspended приостанавливает пересчёт сетки и отправку SIGWINCH
// на время переноса листа между контейнерами (вкладки<->плитки). При
// снятии флага применяется ТЕКУЩИЙ размер виджета - один раз, поэтому
// программа не получает промежуточных (0x0/1x1) размеров, а история vt не
// пополняется «ложными» строками (баг 2026.11.20).
func (t *Terminal) SetResizeSuspended(on bool) {
	if t == nil {
		return
	}
	t.sizeHold.Store(on)
	if on {
		return
	}
	size := t.Size()
	t.resizeToPixels(int(size.Width), int(size.Height))
}

// SetResizeHintSuppressed включает/выключает плашку размера. Контейнеры
// плиток вызывают его на время ПРОГРАММНЫХ перестроек раскладки (перенос,
// перестановка, смена раскладки): размер плитки тогда меняется не по
// желанию пользователя, и плашка не нужна (баг 2026.11.20).
func (t *Terminal) SetResizeHintSuppressed(on bool) {
	if t == nil {
		return
	}
	t.hintHold.Store(on)
}

// LastOSCTitle возвращает последний заголовок, присланный программой
// (OSC 0/2); "" - программа его не задавала.
func (t *Terminal) LastOSCTitle() string {
	if t == nil {
		return ""
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.oscTitle
}

// PaneNumber возвращает порядковый номер плитки (0 - не рисуется).
func (t *Terminal) PaneNumber() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.paneNumber
}

// PaneNumberColor возвращает цвет знака номера для темы: акцент (курсор),
// доведённый до контраста PaneNumberMinContrast к фону (метрика WCAG).
func PaneNumberColor(th vt.Theme) color.RGBA {
	bg := th.BackgroundColor()
	acc := th.Cursor
	if acc.A == 0 {
		acc = th.ForegroundColor()
	}
	acc.A = 0xff
	if vt.ContrastRatio(acc, bg) >= PaneNumberMinContrast {
		return acc
	}
	// Смешиваем к белому (тёмный фон) или к чёрному (светлый).
	target := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	if vt.ContrastRatio(target, bg) < vt.ContrastRatio(color.RGBA{A: 0xff}, bg) {
		target = color.RGBA{A: 0xff}
	}
	best := acc
	for i := 1; i <= 20; i++ {
		k := float64(i) / 20
		c := color.RGBA{
			R: uint8(float64(acc.R)*(1-k) + float64(target.R)*k + 0.5),
			G: uint8(float64(acc.G)*(1-k) + float64(target.G)*k + 0.5),
			B: uint8(float64(acc.B)*(1-k) + float64(target.B)*k + 0.5),
			A: 0xff,
		}
		best = c
		if vt.ContrastRatio(c, bg) >= PaneNumberMinContrast {
			break
		}
	}
	return best
}

// paneSign - готовый знак номера плитки: маленькое изображение знака,
// куда и с каким масштабом его класть в кадр.
//
// Знак - накладка с прозрачностью, поэтому инкрементальному кадру нужен
// его прямоугольник ДО отрисовки (сохранение пикселей под знаком).
type paneSign struct {
	small  *image.RGBA
	rect   image.Rectangle
	scale  float64
	number int
}

// draw накладывает знак на кадр.
func (s paneSign) draw(dst *image.RGBA) {
	if s.small == nil || s.rect.Empty() {
		return
	}
	blitScaledAlpha(dst, s.small, s.rect.Min.X, s.rect.Min.Y, s.scale,
		uint8(PaneNumberAlpha))
}

// paneNumberSign готовит «рукописный» номер плитки в правом нижнем углу
// кадра: курсив, крупнее клетки, полупрозрачный (но контрастный) знак.
// Возвращает false, если номер не задан или шрифтов нет.
func (t *Terminal) paneNumberSign(img *image.RGBA) (paneSign, bool) {
	n := t.PaneNumber()
	if n <= 0 || t.fonts == nil || img == nil {
		return paneSign{}, false
	}
	cellW := t.cellW
	cellH := t.cellH
	if cellW <= 0 || cellH <= 0 {
		return paneSign{}, false
	}
	text := strconv.Itoa(n)
	// Поле растра с запасом по краям: у курсива глиф выступает за
	// клеточный бокс, без запаса правый край цифры обрезался.
	const pad = 4
	small := image.NewRGBA(image.Rect(0, 0,
		int(math.Round(cellW))*len(text)+2*pad,
		int(math.Round(cellH))+2*pad))
	col := PaneNumberColor(t.cfg.Theme)
	col.A = 0xff
	t.drawText(small, text, pad, pad, cellW, cellH, false, true, col)

	// Размер: не крупнее шрифта терминала и не больше четверти панели по
	// каждой оси - иначе в узкой плите знак не помещается и вылезает на
	// границу (баг 2026.11.20).
	scale := PaneNumberScale
	bw := float64(img.Bounds().Dx())
	bh := float64(img.Bounds().Dy())
	sw := float64(small.Bounds().Dx())
	sh := float64(small.Bounds().Dy())
	if m := bw * 0.25 / sw; m < scale {
		scale = m
	}
	if m := bh * 0.25 / sh; m < scale {
		scale = m
	}
	if scale < 0.5 {
		scale = 0.5
	}
	dw := int(math.Round(sw * scale))
	dh := int(math.Round(sh * scale))
	// Отступ: больше половины толщины рамки активной плитки + запас.
	margin := int(math.Max(PaneNumberMarginPx,
		float64(ActivePaneStroke)+2))
	x0 := img.Bounds().Max.X - dw - margin
	y0 := img.Bounds().Max.Y - dh - margin
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	return paneSign{
		small:  small,
		rect:   image.Rect(x0, y0, x0+dw, y0+dh),
		scale:  scale,
		number: n,
	}, true
}

// blitScaledAlpha накладывает src в dst с масштабом (ближайший сосед) и
// общей непрозрачностью alpha, смешивая с подложкой.
//
// Идём по ПИКСЕЛЯМ НАЗНАЧЕНИЯ и берём пиксель источника - при дробном
// масштабе (0.5..1.0) обратный обход по источнику оставлял дыры и обрезал
// края (баг 2026.11.20: цифры «накладывались» на границу и обрезались).
func blitScaledAlpha(dst, src *image.RGBA, x0, y0 int, scale float64,
	alpha uint8) {

	sb := src.Bounds()
	dw := int(math.Round(float64(sb.Dx()) * scale))
	dh := int(math.Round(float64(sb.Dy()) * scale))
	if dw <= 0 || dh <= 0 {
		return
	}
	db := dst.Bounds()
	for dy := 0; dy < dh; dy++ {
		sy := sb.Min.Y + int(float64(dy)/scale)
		if sy >= sb.Max.Y {
			sy = sb.Max.Y - 1
		}
		py := y0 + dy
		if py < db.Min.Y || py >= db.Max.Y-1 {
			continue
		}
		for dx := 0; dx < dw; dx++ {
			sx := sb.Min.X + int(float64(dx)/scale)
			if sx >= sb.Max.X {
				sx = sb.Max.X - 1
			}
			px := x0 + dx
			if px < db.Min.X || px >= db.Max.X-1 {
				continue
			}
			c := src.RGBAAt(sx, sy)
			if c.A == 0 {
				continue
			}
			a := float64(c.A) / 255 * float64(alpha) / 255
			old := dst.RGBAAt(px, py)
			dst.SetRGBA(px, py, color.RGBA{
				R: uint8(float64(c.R)*a + float64(old.R)*(1-a) + 0.5),
				G: uint8(float64(c.G)*a + float64(old.G)*(1-a) + 0.5),
				B: uint8(float64(c.B)*a + float64(old.B)*(1-a) + 0.5),
				A: 0xff,
			})
		}
	}
}

// EOF: "panenumber.go"
