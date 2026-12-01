// File: "hint.go"

package fyneterm

import (
	"fmt"
	"image"
	"math"
	"time"

	"fyne.io/fyne/v2/lang"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// ResizeHintDelay - сколько держится плашка размера после последнего
// изменения размера (SPEC W9).
const ResizeHintDelay = 800 * time.Millisecond

// FontHintDelay - сколько держится плашка при смене размера шрифта
// (SPEC W10).
const FontHintDelay = 2 * time.Second

// hint - состояние плашки-индикатора: две строки и срок показа.
type hint struct {
	until time.Time
	line1 string
	line2 string
}

// showHint взводит плашку с заданными строками и сроком показа.
func (t *Terminal) showHint(line1, line2 string, d time.Duration) {
	if !t.cfg.ResizeIndicator {
		return
	}
	if d <= 0 {
		d = ResizeHintDelay
	}
	t.mu.Lock()
	t.hint = hint{until: time.Now().Add(d), line1: line1, line2: line2}
	already := t.hintTimer
	t.hintTimer = true
	t.mu.Unlock()
	if already {
		return
	}
	go func() {
		for {
			t.mu.Lock()
			until := t.hint.until
			t.mu.Unlock()
			wait := time.Until(until) + 20*time.Millisecond
			if wait > 0 {
				time.Sleep(wait)
				continue
			}
			t.mu.Lock()
			t.hintTimer = false
			expired := !time.Now().Before(t.hint.until)
			t.mu.Unlock()
			if expired {
				t.refresh()
			}
			return
		}
	}()
}

// showFontHint показывает размер шрифта при его изменении (SPEC W10).
//
// Приоритет у индикатора шрифта: если одновременно изменился и размер
// сетки, показывается одна плашка - с размером шрифта и сеткой.
func (t *Terminal) showFontHint(size float64) {
	cols, rows := t.cols, t.rows
	delay := t.cfg.FontHintDelay
	if delay <= 0 {
		delay = FontHintDelay
	}
	t.showHint(formatFontSize(size), formatGrid(cols, rows), delay)
}

// showResizeHint показывает размер окна в знаках и пикселях (SPEC W9).
func (t *Terminal) showResizeHint() {
	cols, rows := t.cols, t.rows
	t.showHint(formatGrid(cols, rows), formatPixels(t.pxWidth, t.pxHeight),
		t.cfg.ResizeHintDelay)
}

// hintActive сообщает, что плашку нужно рисовать в этом кадре.
func (t *Terminal) hintActive() bool {
	if !t.cfg.ResizeIndicator {
		return false
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	return !t.hint.until.IsZero() && time.Now().Before(t.hint.until)
}

// formatGrid возвращает "КОЛxСТРОК".
func formatGrid(cols, rows int) string {
	return fmt.Sprintf("%dx%d", cols, rows)
}

// formatPixels возвращает "ШxВ px".
func formatPixels(w, h int) string {
	return fmt.Sprintf("%dx%d px", w, h)
}

// formatFontSize возвращает размер шрифта для плашки: "14 pt" или
// "13.5 pt" для дробных значений.
func formatFontSize(size float64) string {
	if size == math.Trunc(size) {
		return fmt.Sprintf("%.0f pt", size)
	}
	return fmt.Sprintf("%.1f pt", size)
}

// formatTransparency возвращает процент ПРОЗРАЧНОСТИ фона для плашки:
// 0% - фон непрозрачный (значение по умолчанию), 100% - полностью
// прозрачный.
//
// Шкала «прозрачность» выбрана потому, что значение по умолчанию (0) при
// этом означает «прозрачность отключена»: обратная шкала (непрозрачность)
// путала - 0% выглядел как «выключено», хотя давал полностью прозрачный
// фон (баг 0033).
func formatTransparency(opacity float64) string {
	if opacity < 0 {
		opacity = 0
	}
	if opacity > MaxOpacity {
		opacity = MaxOpacity
	}
	return lang.L("transparency {{.Value}}%",
		map[string]any{"Value": math.Round((1 - opacity) * 100)})
}

// hintBox вычисляет прямоугольник плашки размера (SPEC W9) и текст,
// который в ней будет нарисован: плашка - накладка, и инкрементальному
// кадру нужен её прямоугольник ДО отрисовки (сохранение пикселей под ней).
func (t *Terminal) hintBox(g frameGeom) (image.Rectangle, hintLines, bool) {
	var hl hintLines
	if !t.hintActive() {
		return image.Rectangle{}, hl, false
	}
	face := t.hintFace()
	if face == nil {
		return image.Rectangle{}, hl, false
	}
	t.mu.Lock()
	hl.line1, hl.line2 = t.hint.line1, t.hint.line2
	t.mu.Unlock()
	if hl.line1 == "" {
		hl.line1, hl.line2 = formatGrid(t.cols, t.rows), formatPixels(g.w, g.h)
	}
	hl.face = face
	measure := func(s string) int {
		return font.MeasureString(face.face, s).Round()
	}
	hl.textW = maxInt(measure(hl.line1), measure(hl.line2))
	hl.lineH = int(t.pxCellH)
	if hl.lineH < 8 {
		hl.lineH = 8
	}
	// Размеры плашки: текст + отступы, не больше окна.
	cellW := int(math.Round(g.cellW))
	hl.padX = cellW
	hl.padY = hl.lineH / 2
	boxW := hl.textW + 2*hl.padX
	boxH := 2*hl.lineH + 2*hl.padY
	if boxW > g.w-2 {
		boxW = maxInt(g.w-2, 1)
	}
	if boxH > g.h-2 {
		boxH = maxInt(g.h-2, 1)
	}
	x0 := (g.w - boxW) / 2
	y0 := (g.h - boxH) / 2
	box := image.Rect(x0, y0, x0+boxW, y0+boxH)
	return box, hl, true
}

// hintLines - содержимое и метрики плашки размера.
type hintLines struct {
	line1, line2 string
	face         *loadedFace
	textW        int
	lineH        int
	padX, padY   int
}

// hintFace возвращает начертание для плашки (жирное, если есть).
func (t *Terminal) hintFace() *loadedFace {
	if t.fonts == nil {
		return nil
	}
	face := t.fonts.main[faceBold]
	if face == nil {
		face = t.fonts.main[faceRegular]
	}
	return face
}

// drawResizeHint рисует плашку с размером терминала в знаках и размером
// окна в пикселях в заданном прямоугольнике (SPEC W9).
func (t *Terminal) drawResizeHint(img *image.RGBA, box image.Rectangle,
	hl hintLines) {
	// Фон плашки: цвет текста темы; рамка - цвет фона темы;
	// текст - цвет фона (инверсия), читаемо на любой теме.
	th := &t.cfg.Theme
	bg := th.ForegroundColor()
	bg.A = 0xf2 // слегка просвечивает содержимое под плашкой
	border := th.BackgroundColor()
	fg := th.BackgroundColor()

	t.fillRect(img, box, bg)
	t.strokeRect(img, box, border)
	// Вторая рамка на 1 px внутрь - плашка заметнее на любом фоне.
	t.strokeRect(img, image.Rect(box.Min.X+1, box.Min.Y+1, box.Max.X-1, box.Max.Y-1), bg)

	measure := func(s string) int {
		return font.MeasureString(hl.face.face, s).Round()
	}
	x0, y0 := box.Min.X, box.Min.Y
	boxW := box.Dx()
	drawLine := func(s string, line int) {
		tw := measure(s)
		x := x0 + (boxW-tw)/2
		y := y0 + hl.padY + line*hl.lineH + int(t.ascent)
		d := &font.Drawer{
			Dst:  img,
			Src:  &image.Uniform{premul(fg)},
			Face: hl.face.face,
			Dot:  fixed.P(x, y),
		}
		d.DrawString(s)
	}
	drawLine(hl.line1, 0)
	drawLine(hl.line2, 1)
}

// EOF: "hint.go"
