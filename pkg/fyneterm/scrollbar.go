// File: "scrollbar.go"

package fyneterm

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"time"

	"fyne.io/fyne/v2"
)

// ScrollbarMode - показывать ли полосу прокрутки истории (SPEC W12).
//
// Полоса нужна, когда у мыши нет колеса: историю можно тянуть бегунком.
type ScrollbarMode int

// Режимы полосы прокрутки.
const (
	// ScrollbarOff - не показывать (по умолчанию: вид терминала не
	// меняется без явного включения).
	ScrollbarOff ScrollbarMode = iota

	// ScrollbarAuto - появляется при прокрутке/наведении и гаснет через
	// ScrollbarHideDelay, когда история не прокручена.
	ScrollbarAuto

	// ScrollbarAlways - видна всегда, пока есть история.
	ScrollbarAlways
)

// Параметры полосы прокрутки (единицы Fyne).
const (
	// ScrollbarWidth - ширина полосы у правого края.
	ScrollbarWidth = 8.0

	// ScrollbarMinThumb - минимальная высота бегунка.
	ScrollbarMinThumb = 16.0

	// ScrollbarHideDelay - через сколько гаснет полоса в режиме auto.
	ScrollbarHideDelay = 1200 * time.Millisecond
)

// String возвращает имя режима (для конфигурации и журнала).
func (m ScrollbarMode) String() string {
	switch m {
	case ScrollbarAuto:
		return "auto"
	case ScrollbarAlways:
		return "always"
	default:
		return "off"
	}
}

// ParseScrollbarMode разбирает режим полосы прокрутки ("off", "auto",
// "always"; пустая строка - off).
func ParseScrollbarMode(s string) (ScrollbarMode, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "off", "none", "no":
		return ScrollbarOff, nil
	case "auto", "on", "yes":
		return ScrollbarAuto, nil
	case "always", "true":
		return ScrollbarAlways, nil
	}
	return ScrollbarOff, fmt.Errorf("%w: scrollbar %q: want off, auto or always",
		ErrBadConfig, s)
}

// scrollbarThumb возвращает положение и высоту бегунка (единицы Fyne).
//
// height - высота области терминала, rows - видимых строк, total - всего
// строк (видимые + история), off - прокрутка вверх от «живого» экрана.
func scrollbarThumb(height float32, rows, total, off int) (y, h float32) {
	if height <= 0 {
		return 0, 0
	}
	if total <= rows || rows <= 0 {
		return 0, height
	}
	h = float32(float64(height) * float64(rows) / float64(total))
	if h < ScrollbarMinThumb {
		h = ScrollbarMinThumb
	}
	if h > height {
		h = height
	}
	ratio := float64(off) / float64(total-rows) // 1 - начало истории
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	return float32((1 - ratio) * float64(height-h)), h
}

// scrollbarOffset возвращает смещение истории для положения бегунка y.
func scrollbarOffset(y, height float32, rows, total int) int {
	_, h := scrollbarThumb(height, rows, total, 0)
	span := float64(height - h)
	if span <= 0 || total <= rows {
		return 0
	}
	ratio := 1 - float64(y)/span
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	return int(math.Round(ratio * float64(total-rows)))
}

// scrollbarVisible сообщает, нужно ли рисовать полосу прокрутки.
//
// Режимы (SPEC W12):
//   - off - никогда;
//   - always - всегда, пока есть история;
//   - auto - при прокрутке, наведении на правый край и перетаскивании
//     бегунка, и ещё ScrollbarHideDelay после последнего действия (то есть
//     «пропадающая»: в покое полосы нет, даже если история прокручена).
func (t *Terminal) scrollbarVisible() bool {
	if t.cfg.Scrollbar == ScrollbarOff {
		return false
	}
	if t.term.ScrollbackLen() <= 0 {
		return false
	}
	if t.cfg.Scrollbar == ScrollbarAlways {
		return true
	}
	if t.barDrag {
		return true
	}
	t.mu.Lock()
	until := t.barUntil
	t.mu.Unlock()
	return time.Now().Before(until)
}

// showScrollbar продлевает показ полосы в режиме auto и взводит таймер
// скрытия (один на виджет, как у плашек-подсказок).
func (t *Terminal) showScrollbar() {
	if t.cfg.Scrollbar != ScrollbarAuto {
		return
	}
	t.mu.Lock()
	delay := t.cfg.ScrollbarHideDelay
	if delay <= 0 {
		delay = ScrollbarHideDelay
	}
	t.barUntil = time.Now().Add(delay)
	run := !t.barTimer
	t.barTimer = true
	t.mu.Unlock()
	if run {
		go func() {
			for {
				t.mu.Lock()
				until := t.barUntil
				t.mu.Unlock()
				if wait := time.Until(until) + 20*time.Millisecond; wait > 0 {
					time.Sleep(wait)
				}
				t.mu.Lock()
				done := time.Now().After(t.barUntil)
				if done {
					t.barTimer = false
				}
				t.mu.Unlock()
				if done {
					t.refresh()
					return
				}
			}
		}()
	}
}

// scrollbarRect возвращает прямоугольник полосы прокрутки у правого края
// (SPEC W12) и признак «полосу надо рисовать». Прямоугольник нужен ДО
// отрисовки: полоса - накладка, и инкрементальный кадр сохраняет пиксели
// под ней, чтобы наложение не повторялось.
func (t *Terminal) scrollbarRect(g frameGeom) (image.Rectangle, bool) {
	if !t.scrollbarVisible() || g.w <= 0 || g.h <= 0 {
		return image.Rectangle{}, false
	}
	scale := t.scale
	if scale <= 0 {
		scale = 1
	}
	barW := int(math.Round(ScrollbarWidth * scale))
	if barW < 3 {
		barW = 3
	}
	return image.Rect(g.w-barW, 0, g.w, g.h), true
}

// drawScrollbar рисует полосу прокрутки в заданном прямоугольнике
// (SPEC W12).
//
// Полоса полупрозрачная и лежит ПОВЕРХ последней колонки: сетка знаков не
// меняется, программа не узнаёт о полосе.
func (t *Terminal) drawScrollbar(img *image.RGBA, r image.Rectangle) {
	if r.Empty() {
		return
	}
	h := r.Dy()
	x0, w := r.Min.X, r.Max.X
	scale := t.scale
	if scale <= 0 {
		scale = 1
	}
	total := t.term.ScrollbackLen() + t.rows
	y, th := scrollbarThumb(float32(float64(h)/scale), t.rows, total,
		t.scrollOff)
	track := color.RGBA{R: 0x80, G: 0x80, B: 0x80, A: 0x50}
	thumb := color.RGBA{R: 0xc8, G: 0xc8, B: 0xc8, A: 0xd8}
	t.fillRect(img, image.Rect(x0, r.Min.Y, w, r.Max.Y), track)
	ty := r.Min.Y + int(math.Round(float64(y)*scale))
	thp := int(math.Round(float64(th) * scale))
	if thp < 3 {
		thp = 3
	}
	if ty+thp > r.Max.Y {
		ty = r.Max.Y - thp
	}
	if ty < r.Min.Y {
		ty = r.Min.Y
	}
	t.fillRect(img, image.Rect(x0, ty, w, ty+thp), thumb)
}

// SetScrollbar включает режим полосы прокрутки (SPEC W12); применяется
// на ходу из окна настроек.
func (t *Terminal) SetScrollbar(mode ScrollbarMode) {
	t.mu.Lock()
	t.cfg.Scrollbar = mode
	t.mu.Unlock()
	t.refresh()
}

// Scrollbar возвращает действующий режим полосы прокрутки.
func (t *Terminal) Scrollbar() ScrollbarMode {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.cfg.Scrollbar
}

// scrollbarZone сообщает, что точка p - в зоне полосы (правый край),
// НЕЗАВИСИМО от того, видна ли полоса сейчас.
//
// Нужно режиму auto: чтобы полоса появилась по наведению, зону надо
// проверять до того, как она стала видимой (иначе «курица и яйцо» - полоса
// не появлялась никогда, баг 0040).
func (t *Terminal) scrollbarZone(p fyne.Position) bool {
	if t.cfg.Scrollbar == ScrollbarOff {
		return false
	}
	// Полоса рисуется у ПРАВОГО КРАЯ ВИДЖЕТА, а сетка центрируется
	// (SPEC W11b/U-13): раньше зона считалась от ширины сетки
	// (cols*cellW), и при центрировании мышь по видимой полосе не
	// попадала (работало только колесо, баг 0111). Берём ширину
	// виджета, с запасным вариантом - ширину сетки (до первого Resize).
	width := float64(t.Size().Width)
	if width <= 0 {
		width = float64(t.cols) * t.cellW
	}
	return float64(p.X) >= width-ScrollbarWidth && float64(p.X) <= width
}

// scrollbarHit сообщает, что точка p попала в ВИДИМУЮ полосу прокрутки.
func (t *Terminal) scrollbarHit(p fyne.Position) bool {
	return t.scrollbarVisible() && t.scrollbarZone(p)
}

// scrollbarDragTo прокручивает историю к позиции бегунка y (единицы Fyne).
func (t *Terminal) scrollbarDragTo(y float32) {
	height := float32(float64(t.rows) * t.cellH)
	total := t.term.ScrollbackLen() + t.rows
	// Тянем за середину бегунка: так курсор не «убегает» от пальца.
	_, th := scrollbarThumb(height, t.rows, total, t.scrollOff)
	t.ScrollTo(scrollbarOffset(y-th/2, height, t.rows, total))
}

// EOF: "scrollbar.go"
