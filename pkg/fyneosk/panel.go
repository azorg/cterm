// File: "panel.go"

/*
Экранная клавиатура на Fyne (пакет fyneosk).

См. OSK-SPEC.txt - требования и обоснование; doc.go - как использовать
виджет автономно, вне cterm.

Кратко: Android-подобный основной блок + терминальный ряд сверху;
Ctrl/Alt/Shift/Fn/?123 - ТРИ состояния по нажатиям (OFF → ONE-SHOT →
LOCK), модификаторы применяются к следующей клавише; спецклавиши с
модификаторами дают xterm-последовательности.
*/
package fyneosk

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"strings"
	"sync"
	"time"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

// ---------------------------------------------------------------- клавиша

// Высоты клавиш (в единицах Fyne; при FYNE_SCALE=1.0 — пиксели).
var (
	// Высоты рядов: компактные по умолчанию (десктоп, мышь). Планшетный
	// режим (крупные клавиши) включается снаружи:
	//   FYNEOSK_ROW=110 FYNEOSK_TOP=110
	// Автоопределение по touch-устройствам ненадёжно: у тачпадов ноутбуков
	// тоже есть ABS/MT-возможности.
	rowH = envF("ROW", 56) // обычный ряд
	topH = envF("TOP", 44) // верхний «терминальный» ряд

	// gapPx — зазор между клавишами, px (0 — автоматически: ~6 % ширины
	// клавиши, 3…10). Клавиши без зазора выглядят монолитом, особенно на
	// планшете (баг 0072: правку зазора затёрло слияние с параллельной
	// веткой, код Layout остался прежним).
	gapPx = envF("GAP", 0)

	// keyScale — высота клавиши как доля её ширины (утверждено 2026.11.21:
	// горизонтальный размер клавиш фиксирован, вертикальный регулируется
	// в пределах 0.2..3.0 ширины). 0 — авто (текущие rowH/topH).
	keyScale float32

	// Масштаб UI (SPEC cterm W2c): базовые высоты рядов и множитель.
	baseRowH float32
	baseTopH float32
	uiScale  float32 = 1
)

// KeyScale возвращает действующий масштаб высоты клавиш (0 — авто).
func KeyScale() float32 { return keyScale }

// ScaleWidth возвращает ширину панели, к которой привязан key-scale.
// Нужна приложению, чтобы сохранить/восстановить ВЫСОТУ клавиш в пикселях
// при смене ширины окна/fullscreen (0177/0183).
func (p *Panel) ScaleWidth() float32 {
	if p == nil {
		return 0
	}
	return p.scaleWidth
}

// SetScaleWidth восстанавливает ширину, при которой был выбран key-scale.
// Вызывать после SetKeyScale/SetState; сохраняет высоту клавиш в пикселях
// при старте в окне другой ширины.
func (p *Panel) SetScaleWidth(w float32) {
	if p == nil || w <= 1 {
		return
	}
	p.scaleWidth = w
	p.rebuild()
}

// SetKeyScale задаёт высоту клавиш (доля ширины, 0.2..3.0) как StepKeyScale
// с абсолютным значением; 0 — авто.
func (p *Panel) SetKeyScale(v float32) {
	if w := p.Size().Width; w > 1 {
		p.scaleWidth = w
	}
	if v <= 0 {
		keyScale = 0
		p.rebuild()
		return
	}
	if v < minKeyScale {
		v = minKeyScale
	}
	if v > maxKeyScale {
		v = maxKeyScale
	}
	keyScale = v
	// baseWidth мог измениться вместе с шириной окна; stackLayout хранит
	// ширину, при которой создан. Без пересборки MinSize (новая ширина)
	// и фактические ряды (старая ширина) расходятся — клавиатура
	// отрывается от низа/уходит за край.
	p.rebuild()
}

// StepKeyScale меняет высоту клавиш на delta (доля ширины). При первом
// шаге из авто-режима (keyScale=0) за базу берётся ТЕКУЩАЯ высота ряда
// относительно ширины: иначе первый «уменьшить» делал клавиши больше
// (было 0.9 от ширины против авто 56 px — баг 2026.11.21).
func (p *Panel) StepKeyScale(delta float32) float32 {
	if w := p.Size().Width; w > 1 {
		p.scaleWidth = w
	}
	cur := keyScale
	if cur == 0 {
		if w := p.Size().Width; w > 0 {
			cur = rowH / (w / 11)
		} else {
			cur = 1
		}
	}
	cur += delta
	if cur < minKeyScale {
		cur = minKeyScale
	}
	if cur > maxKeyScale {
		cur = maxKeyScale
	}
	keyScale = cur
	p.rebuild()
	return cur
}

// baseWidth возвращает ширину, к которой привязан keyScale. Если масштаб
// задан до первой раскладки (ширина 0), запоминаем фактическую ширину при
// первом расчёте и дальше не меняем её при resize окна: высота клавиш
// остаётся постоянной в пикселях.
func (p *Panel) baseWidth() float32 {
	if p.scaleWidth <= 1 {
		if w := p.Size().Width; w > 1 {
			p.scaleWidth = w
		}
	}
	return p.scaleWidth
}

// MinSize учитывает масштаб высоты клавиш: родитель должен отдать панели
// больше/меньше места, иначе при увеличении клавиш они вылезали/не
// прилипали к низу (баг 2026.11.21).
//
// Высота зависит от ТЕКУЩЕЙ ширины панели, но до первой раскладки ширина
// ещё не известна (0 или 1 px). Такая вырожденная ширина даёт доли
// пикселя — родитель отвёл бы клавиатуре «нулевую» высоту, и она бы
// пропала (баг 0079). Поэтому для неинформативной ширины отдаём
// базовый MinSize (авто-высоты рядов), а точная высота появится на
// следующем проходе раскладки — когда ширина уже известна.
func (p *Panel) MinSize() fyne.Size {
	base := p.BaseWidget.MinSize()
	if keyScale > 0 && p.rowCount > 0 {
		if w := p.baseWidth(); w > 0 {
			unit := w / 11 * keyScale
			if h := unit * float32(p.rowCount); h >= 1 {
				return fyne.NewSize(base.Width, h)
			}
		}
	}
	return base
}

// SetKeyScale задаёт высоту клавиш как долю их ширины: 0 — авто,
// иначе значение ограничивается 0.2..3.0 (утверждённое правило
// 2026.11.21: ширина клавиш фиксирована, высота регулируется в этих
// пределах). Действует на все ряды.
func SetKeyScale(f float32) {
	if f <= 0 {
		keyScale = 0
		return
	}
	if f < minKeyScale {
		f = minKeyScale
	}
	if f > maxKeyScale {
		f = maxKeyScale
	}
	keyScale = f
}

// SetRowHeights задаёт высоты рядов клавиатуры (px): обычного и верхнего
// «терминального». 0/отрицательное значение — оставить как есть.
// Вызывать до New (панель читает высоты при построении); используется
// мобильным режимом cterm для планшетных (крупных) клавиш.
func SetRowHeights(row, top float32) {
	if row > 0 {
		baseRowH = row
		rowH = row * uiScale
	}
	if top > 0 {
		baseTopH = top
		topH = top * uiScale
	}
}

// RowHeights возвращает действующие высоты рядов (обычный, верхний) в
// единицах Fyne: нужно тестам и диагностике (U-59).
func RowHeights() (row, top float32) { return rowH, topH }

// SetUIScale задаёт масштаб интерфейса для клавиатуры: высоты рядов
// (и, соответственно, клавиши) умножаются на f (SPEC cterm W2c).
// Значение ограничивается 0.1..10.
func SetUIScale(f float32) {
	if f < 0.1 {
		f = 0.1
	}
	if f > 10 {
		f = 10
	}
	uiScale = f
	if baseRowH > 0 {
		rowH = baseRowH * f
	}
	if baseTopH > 0 {
		topH = baseTopH * f
	}
}

// envF читает числовой параметр оформления: FYNEOSK_<name>, затем
// историческое имя CTERM_OSK_<name> (совместимость с cterm).
func envF(name string, def float32) float32 {
	if v := envString(name); v != "" {
		var f float64
		if _, err := fmt.Sscanf(v, "%g", &f); err == nil && f > 10 {
			return float32(f)
		}
	}
	return def
}

// envString возвращает значение переменной окружения: сначала
// FYNEOSK_<name>, затем CTERM_OSK_<name>.
func envString(name string) string {
	if v := os.Getenv("FYNEOSK_" + name); v != "" {
		return v
	}
	return os.Getenv("CTERM_OSK_" + name)
}

// Автоповтор при удержании: пауза до первого повтора и период (как у
// типовых экранных клавиатур Android; аппаратная обычно 500/30 мс).
const (
	repeatDelay  = 400 * time.Millisecond
	repeatPeriod = 80 * time.Millisecond
)

// ModifierState — состояние залипающего модификатора (ModOff → ModOneShot
// → ModLock). Экспортируется для демонстраций/скриншотов и тестов.
type ModifierState = modState

// Состояния модификатора (для SetModifiers).
const (
	ModOff     = modOff
	ModOneShot = modOnce
	ModLock    = modLock
)

// modState — состояние залипающего модификатора.
type modState int

const (
	modOff  modState = 0
	modOnce modState = 1
	modLock modState = 2
)

// longPressDelay — порог долгого нажатия (альтернативный символ, R8).
const longPressDelay = 380 * time.Millisecond

// tapSeq — счётчик нажатий для диагностики (FYNEOSK_DEBUG=1).
var tapSeq int

// key — кнопка клавиатуры с частичной заливкой (0 / 50% / 100%).
type key struct {
	widget.BaseWidget
	label      string
	pal        Palette // палитра панели (см. Panel.palette)
	fill       float32 // 0..1
	onTap      func()
	onAlt      func()      // альтернативное действие (цифра в compact-режиме)
	hint       string      // мелкая подсказка в углу (¹…⁰, R8)
	icon       string      // имя векторной иконки вместо текста ("backspace")
	wide       float32     // множитель ширины (если hasWeight)
	hasWeight  bool        // вес задан явно (иначе равна базовой/доле)
	stretch    bool        // растягивается на остаток ряда (обычно Space)
	labelScale float32     // доля высоты клавиши под надпись (0 - обычная)
	acc        bool        // акцентная клавиша (Enter, Esc…)
	col        color.Color // цвет группы (CMYK-палитра, R13)
	tint       float32     // сила тонировки фона (0 => 0.22)
	r          *keyRenderer
	anim       *fyne.Animation // не используется (оставлено для совместимости)
	flashTimer *time.Timer
	longTimer  *time.Timer
	longFired  bool

	// Автоповтор при удержании (как у аппаратной клавиатуры): ввод идёт по
	// НАЖАТИЮ (эхо без ожидания отпускания), затем через repeatDelay
	// начинают идти повторы с периодом repeatPeriod.
	repeatable  bool
	holding     bool
	lastFire    time.Time
	repeatTimer *time.Timer
	suppressTap bool

	// mu защищает поля жеста/автоповтора: таймеры выполняют обработчики в
	// своей горутине (в тестах fyne.Do запускает код на месте), а события
	// мыши приходят из другой - без блокировки получается гонка данных.
	mu     sync.Mutex
	flashA float32 // 0..1 — яркость вспышки после тапа (R12)
}

func newKey(label string, onTap func()) *key {
	k := &key{label: label, onTap: onTap, wide: 1, repeatable: true}
	k.ExtendBaseWidget(k)
	return k
}

// KeepFocusOnTap реализует опт-аут патча Fyne (проект): тап по клавише
// НЕ снимает фокус с поля ввода - каретка и выделение сохраняются, сама
// клавиатура фокус не получает (баг 0103).
func (k *key) KeepFocusOnTap() bool { return true }

func (k *key) Tapped(*fyne.PointEvent) {
	// Отпускание всегда снимает автоповтор: при быстрых тапах Fyne может
	// не прислать MouseUp, и без этого повтор «убегал» лишними символами.
	k.setHolding(false)
	k.stopTimers()
	// Нажатие уже обработано в MouseDown (ввод по нажатию): отпускание
	// не вводит символ второй раз. Флаг suppressTap (а не окно времени)
	// важен для ДОЛГОГО удержания: Tapped приходит через секунды после
	// MouseDown, и по времени его было не отличить - отсюда лишний символ
	// в конце (баг 0073).
	// suppressTap снимается ТОЛЬКО следующим MouseDown: Fyne после
	// долгого удержания присылает и Tapped, и DoubleTapped, и сброс флага
	// на первом из них давал лишний символ в конце (баг 0073).
	k.mu.Lock()
	suppress, longFired := k.suppressTap, k.longFired
	k.longFired = false
	k.mu.Unlock()
	if suppress || longFired {
		return
	}
	k.fire()
}

// fire отправляет нажатие: СНАЧАЛА ввод, потом вспышка - иначе подсветка
// (перерисовка) встаёт перед отправкой символа и даёт заметную задержку.
func (k *key) fire() {
	t0 := time.Now()
	k.mu.Lock()
	k.lastFire = t0
	k.mu.Unlock()
	if envString("DEBUG") == "1" {
		tapSeq++
		fmt.Fprintf(os.Stderr, "osk-tapped #%d %q at %s\n", tapSeq, k.label,
			t0.Format("15:04:05.000"))
	}
	if k.onTap != nil {
		k.onTap()
	}
	t1 := time.Now()
	k.flash()
	if envString("DEBUG") == "1" {
		fmt.Fprintf(os.Stderr, "osk-tap %q handler=%v flash=%v\n", k.label,
			t1.Sub(t0), time.Since(t1))
	}
}

// DoubleTapped — ВТОРОЙ быстрый тап. Fyne присылает его вместо Tapped, если
// два нажатия попали в окно двойного тапа. Игнорировать нельзя: при быстрой
// печати терялась бы каждая вторая клавиша (реальная жалоба). Поэтому это
// обычное нажатие; дополнительное действие (цифра/ъ/э) — на ДОЛГОМ нажатии.
func (k *key) DoubleTapped(*fyne.PointEvent) {
	k.setHolding(false)
	k.stopTimers()
	k.mu.Lock()
	suppress, longFired := k.suppressTap, k.longFired
	k.longFired = false
	k.mu.Unlock()
	if suppress || longFired {
		return
	}
	k.fire()
}

// MouseIn/MouseMoved/MouseOut - курсор ушёл с клавиши: автоповтор
// прекращается (палец/мышь «проехали» мимо).
func (k *key) MouseIn(*desktop.MouseEvent)    {}
func (k *key) MouseMoved(*desktop.MouseEvent) {}

func (k *key) MouseOut() {
	k.setHolding(false)
	k.stopTimers()
}

// MouseDown: ввод сразу по нажатию (без ожидания отпускания) и запуск
// автоповтора. У клавиш с альтернативным символом (onAlt) долгое нажатие
// даёт этот символ, а не повтор.
func (k *key) MouseDown(*desktop.MouseEvent) {
	k.mu.Lock()
	k.suppressTap = true
	k.holding = true
	k.mu.Unlock()
	if envString("DEBUG") == "1" {
		fmt.Fprintf(os.Stderr, "osk-down %q\n", k.label)
	}
	k.stopTimers()
	k.fire()
	// Действие приложения могло снять удержание (StopRepeats): тогда
	// автоповтор не запускаем (баг 0099).
	if !k.holdingNow() {
		return
	}
	if k.onAlt != nil {
		k.stopTimers()
		k.mu.Lock()
		k.longTimer = time.AfterFunc(longPressDelay, func() {
			fyne.Do(func() {
				k.mu.Lock()
				holding := k.holding
				if holding {
					k.longFired = true
				}
				k.mu.Unlock()
				if !holding {
					return
				}
				k.onAlt()
				k.flash()
			})
		})
		k.mu.Unlock()
		return
	}
	if k.repeatable {
		k.stopTimers()
		k.mu.Lock()
		k.repeatTimer = time.AfterFunc(repeatDelay, func() {
			fyne.Do(func() { k.repeatTick() })
		})
		k.mu.Unlock()
	}
}

// repeatTick — очередной автоповтор, пока клавиша удерживается.
func (k *key) repeatTick() {
	k.mu.Lock()
	holding := k.holding
	k.mu.Unlock()
	if !holding {
		return
	}
	k.fire()
	k.mu.Lock()
	k.repeatTimer = time.AfterFunc(repeatPeriod, func() {
		fyne.Do(func() { k.repeatTick() })
	})
	k.mu.Unlock()
}

// MouseUp останавливает автоповтор и таймер долгого нажатия.
func (k *key) MouseUp(*desktop.MouseEvent) {
	k.setHolding(false)
	k.stopTimers()
}

// holdingNow сообщает, удерживается ли клавиша (под блокировкой).
func (k *key) holdingNow() bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.holding
}

// setHolding выставляет признак «клавиша удерживается» под блокировкой.
func (k *key) setHolding(v bool) {
	k.mu.Lock()
	k.holding = v
	k.mu.Unlock()
}

// stopTimers снимает оба таймера (повтор и долгое нажатие).
func (k *key) stopTimers() {
	k.mu.Lock()
	repeat, long := k.repeatTimer, k.longTimer
	k.repeatTimer, k.longTimer = nil, nil
	k.mu.Unlock()
	if repeat != nil {
		repeat.Stop()
	}
	if long != nil {
		long.Stop()
	}
}

// flashAlpha возвращает текущую яркость вспышки (поле пишут таймеры).
func (k *key) flashAlpha() float32 {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.flashA
}

// flash — короткая вспышка клавиши после тапа (R12): фон на миг светлеет
// и плавно возвращается к обычному. Меняем именно фон (он гарантированно
// перерисовывается), а не отдельный слой-оверлей.
func (k *key) flash() {
	if !animOn || k.r == nil {
		return
	}
	// Два кадра вместо анимационного цикла: подсветка не должна отнимать
	// кадры у терминала (на llvmpipe/X11 это давало заметную задержку).
	k.mu.Lock()
	k.flashA = 1
	prev := k.flashTimer
	k.flashTimer = time.AfterFunc(animDur, func() {
		fyne.Do(func() {
			k.mu.Lock()
			k.flashA = 0
			k.mu.Unlock()
			k.Refresh()
		})
	})
	k.mu.Unlock()
	if prev != nil {
		prev.Stop()
	}
	k.Refresh()
}

type keyRenderer struct {
	k     *key
	sz    fyne.Size
	bg    *canvas.Rectangle
	fl    *canvas.Rectangle
	flash *canvas.Rectangle
	icon  *canvas.Raster
	txt   *canvas.Text
	hint  *canvas.Text
	objs  []fyne.CanvasObject
}

// hintTextSize - размер подсказки в углу клавиши: растёт вместе с масштабом
// UI (SPEC W2c), иначе при крупных клавишах подсказка нечитаема (пункт 5
// Приложения B OSK-SPEC). Пределы 9..18 px.
func hintTextSize() float32 {
	s := 9 * uiScale
	if s < 9 {
		return 9
	}
	if s > 18 {
		return 18
	}
	return s
}

// labelScaleOr - доля высоты под надпись (0 - обычная, 0.42).
func (k *key) labelScaleOr() float32 {
	if k.labelScale > 0 {
		return k.labelScale
	}
	return 0.42
}

func (k *key) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(k.colorKB())
	bg.CornerRadius = 5
	fl := canvas.NewRectangle(color.Transparent)
	fl.CornerRadius = 5
	flash := canvas.NewRectangle(color.Transparent)
	flash.CornerRadius = 5
	txt := canvas.NewText(k.label, k.colorFG())
	txt.Alignment = fyne.TextAlignCenter
	txt.TextSize = keyLabelSize(k.label, 0, rowH)
	iconR := canvas.NewRaster(func(w, h int) image.Image {
		if k.icon == "backspace" {
			return drawBackspaceIcon(w, h, k.colorFG())
		}
		return drawFoldIcon(w, h, k.colorFG(), k.label == "▴")
	})
	iconR.Hidden = k.icon == "" && k.label != "▴"
	iconR.ScaleMode = canvas.ImageScaleFastest
	hint := canvas.NewText("", k.colorFG())
	hint.TextSize = hintTextSize()
	hint.Alignment = fyne.TextAlignLeading
	r := &keyRenderer{k: k, bg: bg, fl: fl, flash: flash, txt: txt, hint: hint, icon: iconR,
		objs: []fyne.CanvasObject{bg, fl, flash, iconR, hint, txt}}
	k.r = r
	r.Refresh()
	return r
}

func (r *keyRenderer) Layout(size fyne.Size) {
	r.sz = size
	// Скругление растёт с клавишей (на планшете клавиши крупные - радиус
	// заметнее): доля меньшей стороны, 6..16.
	rad := size.Width
	if size.Height < rad {
		rad = size.Height
	}
	rad *= 0.16
	if rad < 6 {
		rad = 6
	}
	if rad > 16 {
		rad = 16
	}
	r.bg.CornerRadius = rad
	r.fl.CornerRadius = rad
	r.flash.CornerRadius = rad
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	// «стакан пива»: заливка растёт СНИЗУ ВВЕРХ
	fh := size.Height * r.k.fill
	r.fl.Resize(fyne.NewSize(size.Width, fh))
	r.fl.Move(fyne.NewPos(0, size.Height-fh))
	if envString("DEBUG") == "1" && r.k.label == "Ctrl" {
		fmt.Fprintf(os.Stderr, "osk-debug: key Ctrl size=%.1fx%.1f\n", size.Width, size.Height)
	}
	// горизонтальное центрирование: ширина клавиши + Alignment=Center
	// вертикальное: натуральная высота текста (MinSize), по центру клавиши
	// Надпись - крупная (палец на планшете), но подгоняется под ширину
	// клавиши: иначе «Скрыть»/«Enter» на узких клавишах обрезаются.
	r.txt.TextSize = keyLabelScale(r.k.label, size.Width, size.Height,
		r.k.labelScaleOr())
	// При предельном кегле слово всё ещё может быть шире клавиши
	// (0254). Меняем только отображение, не подпись действия/раскладки.
	label := r.k.label
	fold := label == "▴" || ((label == "Скрыть" || label == "Hide") && size.Width > 0 &&
		fyne.MeasureText(label, r.txt.TextSize, fyne.TextStyle{}).Width > size.Width-8)
	r.icon.Hidden = !fold && r.k.icon == ""
	r.txt.Hidden = fold
	th := r.txt.MinSize().Height
	r.flash.Resize(size)
	r.flash.Move(fyne.NewPos(0, 0))
	r.txt.Resize(fyne.NewSize(size.Width, th))
	r.txt.Move(fyne.NewPos(0, (size.Height-th)/2))
	r.hint.Resize(fyne.NewSize(size.Width/2, r.hint.TextSize+4))
	r.hint.Move(fyne.NewPos(5, 2))
	if !r.icon.Hidden {
		ih := size.Height * 0.55
		iw := ih * 1.6
		if iw > size.Width*0.8 {
			iw = size.Width * 0.8
			ih = iw / 1.6
		}
		r.icon.Resize(fyne.NewSize(iw, ih))
		r.icon.Move(fyne.NewPos((size.Width-iw)/2, (size.Height-ih)/2))
	}
}

// hintColor — цвет подсказки: светлый, но приглушённый.
func (k *key) hintColor() color.Color {
	c := color.NRGBAModel.Convert(k.colorFG()).(color.NRGBA)
	c.A = 0xB0
	return c
}

// baseColor — обычный фон клавиши: графит + тонировка группы (R13).
func (r *keyRenderer) baseColor() color.Color {
	bg := r.k.colorKB()
	if r.k.col != nil {
		k := 0.30
		if r.k.tint > 0 {
			k = float64(r.k.tint)
		}
		bg = blendColor(bg, r.k.col, k)
	}
	return bg
}

func (r *keyRenderer) MinSize() fyne.Size {
	size := keyLabelSize(r.k.label, 0, rowH)
	m := fyne.MeasureText(r.k.label, size, fyne.TextStyle{})
	return fyne.NewSize(m.Width+16*r.k.wide, size+16)
}

// keyLabelSize - размер надписи клавиши: крупный (палец на планшете),
// но такой, чтобы текст влез в клавишу по ширине (иначе «Скрыть»,
// «Enter», «Ctrl+C» обрезаются). w/h <= 0 - ширина неизвестна, берём
// пропорцию от высоты ряда без подгонки.
func keyLabelSize(label string, w, h float32) float32 {
	return keyLabelScale(label, w, h, 0.42)
}

// keyLabelScale - то же с явной долей высоты (верхний ряд мельче).
func keyLabelScale(label string, w, h, scale float32) float32 {
	if h <= 0 {
		h = rowH
	}
	size := h * scale
	if size < 16 {
		size = 16
	}
	if size > 72 {
		size = 72
	}
	if w <= 0 {
		return size
	}
	for i := 0; i < 12 && size > 12; i++ {
		m := fyne.MeasureText(label, size, fyne.TextStyle{})
		if m.Width <= w-8 {
			break
		}
		size *= 0.88
	}
	return size
}

func (r *keyRenderer) Refresh() {
	r.hint.Text = r.k.hint
	if r.k.hint == "" {
		r.hint.Hidden = true
	} else {
		r.hint.Hidden = false
		r.hint.Color = r.k.hintColor()
		r.hint.TextSize = hintTextSize()
		r.hint.Alignment = fyne.TextAlignLeading
	}
	r.txt.Text = r.k.label
	r.txt.Color = r.k.colorFG()
	r.txt.TextSize = keyLabelScale(r.k.label, r.sz.Width, r.sz.Height,
		r.k.labelScaleOr())
	// цвет группы — ЛЁГКАЯ тонировка ФОНА клавиши (не надписи, R13)
	bgCol := r.baseColor()
	if a := r.k.flashAlpha(); a > 0 {
		bgCol = blendColor(bgCol, color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xff},
			float64(0.45*a))
	}
	r.bg.FillColor = bgCol
	// состояние модификатора: заливка акцентом, полупрозрачная (надпись читается)
	if r.k.fill > 0 && r.k.col == nil {
		// Модификатор без группы: заливка цветом палитры Fill.
		fc := paletteOr(r.k.pal).Fill
		r.fl.FillColor = fc
		r.fl.Hidden = false
	} else if r.k.fill > 0 && r.k.col != nil {
		c := color.NRGBAModel.Convert(r.k.col).(color.NRGBA)
		c.A = fillAlpha
		r.fl.FillColor = c
		r.fl.Hidden = false
	} else {
		r.fl.Hidden = true
	}
	// Надпись должна читаться и на фоне клавиши, и на LOCK-заливке (R13):
	// белый текст на жёлтом/циане даёт < 3:1, поэтому выбираем цвет по
	// фактическому фону под текстом.
	bgForText := bgCol
	if r.k.fill > 0 && !r.fl.Hidden {
		a := float64(color.NRGBAModel.Convert(r.fl.FillColor).(color.NRGBA).A) / 255
		bgForText = blendColor(bgCol, r.fl.FillColor, a)
	}
	r.txt.Color = readableFG(bgForText, r.k.colorFG())
	r.hint.Color = readableFG(bgForText, r.k.hintColor())
	r.Layout(r.sz)
	r.bg.Refresh()
	r.fl.Refresh()
	r.txt.Refresh()
}

func (r *keyRenderer) Objects() []fyne.CanvasObject { return r.objs }
func (r *keyRenderer) Destroy()                     {}

// stackLayout — вертикальный стек с заданными высотами рядов (высота OSK
// не зависит от MinSize дочерних элементов).
type stackLayout struct {
	heights []float32
	// keys — число клавиш в ряду (для height = width/keys*scale).
	keys int
	// baseW — ширина, при которой выбран keyScale; фиксирует высоту.
	baseW float32
	panel *Panel
}

func (l *stackLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	var h float32
	for _, v := range l.heights {
		h += v
	}
	return fyne.NewSize(0, h)
}

func (l *stackLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	if envString("DEBUG") == "1" {
		fmt.Fprintf(os.Stderr, "stack: size=%.1fx%.1f heights=%v n=%d\n", size.Width, size.Height, l.heights, len(objs))
	}
	// Масштаб высоты клавиш: h = ширина/число_клавиш * keyScale
	// (0 — авто: фиксированные rowH/topH).
	var scaled float32
	baseW := l.baseW
	if baseW <= 1 {
		baseW = size.Width
		l.baseW = baseW
		if l.panel != nil && l.panel.scaleWidth <= 1 {
			l.panel.scaleWidth = baseW
		}
	}
	if keyScale > 0 && l.keys > 0 && baseW > 0 {
		scaled = baseW / float32(l.keys) * keyScale
	}
	var y float32
	for i, o := range objs {
		h := rowH
		if i < len(l.heights) {
			h = l.heights[i]
		}
		if scaled > 0 {
			h = scaled
		}
		o.Move(fyne.NewPos(0, y))
		o.Resize(fyne.NewSize(size.Width, h))
		y += h
	}
}

// rowLayout раскладывает клавиши ряда по весам, игнорируя их MinSize по
// ширине: иначе ряд «распирает» окно и клавиши обрезаются справа.
type rowLayout struct {
	weights  []float32
	h        float32 // высота ряда; 0 => rowH
	baseCols int     // базовая ширина: size.Width/baseCols (макс. клавиш раскладки)
}

func (l *rowLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	h := l.h
	if h <= 0 {
		h = rowH
	}
	return fyne.NewSize(0, h)
}

func (l *rowLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	if len(objs) == 0 {
		return
	}
	if envString("DEBUG") == "1" {
		fmt.Fprintf(os.Stderr, "row: size=%.1fx%.1f weights=%v baseCols=%d\n",
			size.Width, size.Height, l.weights, l.baseCols)
	}
	baseCols := l.baseCols
	if baseCols <= 0 {
		baseCols = len(objs)
	}
	base := size.Width / float32(baseCols)
	gap := rowGap(size.Width, baseCols)
	widths := make([]float32, len(objs))
	stretch := -1
	specified := 0
	unspecified := 0
	var specifiedUnits float32
	for i, o := range objs {
		k, _ := o.(*key)
		if k != nil && k.stretch && stretch < 0 {
			stretch = i
			continue
		}
		if k != nil && k.hasWeight {
			specified++
			specifiedUnits += k.wide
			continue
		}
		unspecified++
	}
	if stretch >= 0 {
		// Если сумма единиц (включая минимальную stretch=1) больше
		// baseCols, базовая ширина должна уменьшиться. Иначе последняя
		// клавиша (обычно Enter:1.5) вылезает за правый край — именно
		// это обрезало Enter в свёрнутом ряду EN.
		units := float32(unspecified) + specifiedUnits + 1
		if units > float32(baseCols) {
			base = size.Width / units
		}
		for i, o := range objs {
			k, _ := o.(*key)
			if i == stretch || (k != nil && k.hasWeight) {
				continue
			}
			widths[i] = base
		}
		// Заданные веса — в единицах base, а не в пикселях.
		for i, o := range objs {
			k, _ := o.(*key)
			if k != nil && k.hasWeight {
				widths[i] = base * k.wide
			}
		}
		used := float32(0)
		for i := range widths {
			if i != stretch {
				used += widths[i]
			}
		}
		widths[stretch] = size.Width - used
		if widths[stretch] < base {
			widths[stretch] = base
		}
	} else if specified == 0 {
		// Ничего не задано: все клавиши делят ряд ПОРОВНУ.
		each := size.Width / float32(len(objs))
		for i := range widths {
			widths[i] = each
		}
	} else if unspecified > 0 {
		// Заданные — base*weight, остальные делят остаток поровну.
		for i, o := range objs {
			k, _ := o.(*key)
			if k != nil && k.hasWeight {
				widths[i] = base * k.wide
			}
		}
		rest := size.Width
		for _, w := range widths {
			rest -= w
		}
		each := rest / float32(unspecified)
		if each < 1 {
			each = 1
		}
		for i, o := range objs {
			k, _ := o.(*key)
			if k == nil || !k.hasWeight {
				widths[i] = each
			}
		}
	} else if specified > 0 {
		// Все размеры заданы: масштабируем, чтобы ряд занял всю ширину.
		var sum float32
		for i, o := range objs {
			k, _ := o.(*key)
			if k != nil {
				widths[i] = base * k.wide
				sum += widths[i]
			}
		}
		if sum > 0 {
			k := size.Width / sum
			for i := range widths {
				widths[i] *= k
			}
		}
	}
	var x float32
	for i, o := range objs {
		cw := widths[i]
		o.Move(fyne.NewPos(x+gap/2, gap/2))
		o.Resize(fyne.NewSize(cw-gap, size.Height-gap))
		x += cw
	}
}

// rowGap — зазор между клавишами ряда (px): FYNEOSK_GAP, иначе ~6 %
// БАЗОВОЙ ширины (width/baseCols) с пределами 3…10. От числа клавиш в
// конкретном ряду не зависит: Hide/▴ в разных рядах остаются равными.
func rowGap(width float32, keys int) float32 {
	if gapPx > 0 {
		return gapPx
	}
	if keys <= 0 || width <= 0 {
		return 3
	}
	gap := width / float32(keys) * 0.06
	if gap < 3 {
		gap = 3
	}
	if gap > 10 {
		gap = 10
	}
	return gap
}

// ---------------------------------------------------------------- панель

// letterKey — клавиша-символ и её базовый символ (для Shift-перемаркировки).
type letterKey struct {
	k *key
	r rune
	// s - явная надпись/символ при Shift (0 - автоматически по shiftMap).
	s rune
	// fixed - клавиша страницы символов (?123) или Fn: её подпись и
	// вводимый символ НЕ зависят от Shift (R7). Иначе цифры
	// перерисовывались в символы, совпадая с соседним рядом, а «-» с
	// Shift отправлял «_» (баг 0083).
	fixed bool
}

// modEntry — модификатор и указатель на его состояние.
type modEntry struct {
	k  *key
	st *modState
}

// Sink принимает нажатия панели: символ, именованную клавишу или готовую
// последовательность байт (xterm).
type Sink struct {
	Rune func(r rune)
	Key  func(name fyne.KeyName)
	Raw  func(b []byte)
	// Special спрашивает приложение о СПЕЦклавише (стрелки, Home/End,
	// PgUp/PgDn, Tab, Enter, Backspace) ДО преобразования в
	// xterm-последовательность: true - клавиша обработана приложением
	// (например, полем ввода в настройках), иначе она уходит в PTY
	// (баг 0101/E-0023). mods - активные модификаторы клавиатуры:
	// Shift+Tab переводит фокус назад.
	Special func(name fyne.KeyName, mods fyne.KeyModifier) bool
	// KeyMods отдаёт НАЗВАННУЮ клавишу с модификаторами приложению для
	// штатного кодирования (как физическую): терминал знает про режим
	// прикладных стрелок DECCKM, код Backspace и т.п. Без этого ЭКРАННАЯ
	// клавиатура всегда слала CSI-последовательности (\x1b[A), и в mc
	// стрелки не работали — он ждёт SS3 (\x1bOA) после \x1b[?1h
	// (баг 0145). true - клавиша обработана (писать в сеанс не нужно).
	KeyMods func(name fyne.KeyName, ctrl, alt, shift bool) bool
}

// sendRune/sendKey/sendRaw вызывают заполненные обработчики: любое поле
// Sink может быть nil (панель тогда просто не отдаёт этот вид ввода).
func (s Sink) sendRune(r rune) {
	if s.Rune != nil {
		s.Rune(r)
	}
}

func (s Sink) sendKey(n fyne.KeyName) {
	if s.Key != nil {
		s.Key(n)
	}
}

// sendKeyMods отдаёт клавишу с модификаторами приложению (если обработчик
// есть). true - обработана.
func (s Sink) sendKeyMods(n fyne.KeyName, ctrl, alt, shift bool) bool {
	if s.KeyMods == nil {
		return false
	}
	return s.KeyMods(n, ctrl, alt, shift)
}

func (s Sink) sendRaw(b []byte) {
	if s.Raw != nil {
		s.Raw(b)
	}
}

// Language - раскладка панели.
type Language int

const (
	// English - латинская раскладка (умолчание).
	English Language = iota

	// Russian - русская раскладка (ЙЦУКЕН).
	Russian
)

// Mode - ГЕОМЕТРИЯ клавиатуры (R34). Язык (EN/RU) — ортогональное измерение,
// поэтому состояний 8: 4 режима × 2 языка. Свёрнутый вид — отдельное
// состояние, не режим.
type Mode int

const (
	// ModePortraitFull - портрет, полный (ряд цифр + 3 буквенных).
	ModePortraitFull Mode = iota
	// ModePortraitCompact - портрет, без ряда цифр (цифры на q…p).
	ModePortraitCompact
	// ModeLandscapeFull - альбом, полный.
	ModeLandscapeFull
	// ModeLandscapeCompact - альбом, без ряда цифр.
	ModeLandscapeCompact
)

// String возвращает короткий код режима: P-F, P-C, L-F, L-C.
func (m Mode) String() string {
	switch m {
	case ModePortraitCompact:
		return "P-C"
	case ModeLandscapeFull:
		return "L-F"
	case ModeLandscapeCompact:
		return "L-C"
	}
	return "P-F"
}

// ModeByName разбирает имя режима (portrait-full, p-c, landscape-compact …).
func ModeByName(name string) (Mode, bool) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "portrait-full", "p-f", "portrait":
		return ModePortraitFull, true
	case "portrait-compact", "p-c":
		return ModePortraitCompact, true
	case "landscape-full", "l-f", "landscape":
		return ModeLandscapeFull, true
	case "landscape-compact", "l-c":
		return ModeLandscapeCompact, true
	}
	return ModePortraitFull, false
}

// Layer - СЛОЙ содержимого (R35). Вторая ось матрицы: 4 геометрии × 4 слоя =
// 16 состояний. Слой задаёт, что показывают буквенные места клавиатуры.
type Layer int

const (
	// LayerEN - латинские буквы (английская раскладка, «как POSIX»).
	LayerEN Layer = iota
	// LayerRU - русские буквы (ЙЦУКЕН).
	LayerRU
	// LayerSymbols - страница ?123 (цифры и пунктуация).
	LayerSymbols
	// LayerFn - страница Fn (F1…F12, навигация).
	LayerFn
)

// String возвращает код слоя: EN, RU, ?123, Fn.
func (l Layer) String() string {
	switch l {
	case LayerRU:
		return "RU"
	case LayerSymbols:
		return "?123"
	case LayerFn:
		return "Fn"
	}
	return "EN"
}

// Orientation - как выбирать раскладку: автоматически по окну (альбомная —
// когда окно шире, чем выше) или принудительно.
type Orientation int

const (
	// OrientAuto - по размеру канвы (умолчание).
	OrientAuto Orientation = iota
	// OrientPortrait - всегда портретная (10/11 колонок).
	OrientPortrait
	// OrientLandscape - всегда альбомная (11 колонок, пунктуация в рядах).
	OrientLandscape
)

// State - сохраняемое состояние панели (раскладка и свёрнутость).
// Файл состояния пишет вызывающее приложение: у пакета нет своего
// каталога конфигурации.
type State struct {
	Language  Language
	Collapsed bool
	// Compact — компактная клавиатура (5 рядов) или расширенная (6).
	Compact bool
	// KeyScale — высота клавиш (доля ширины, 0.2..3.0; 0 - авто).
	KeyScale float32
}

// Palette - цвета клавиш. Нулевое значение заменяется DefaultPalette
// (см. New): акценты дают лёгкую тонировку фона, а не цвет надписи.
type Palette struct {
	KeyBG                             color.Color // фон клавиши
	KeyFG                             color.Color // надпись
	Fill                              color.Color // заливка модификатора (ONE-SHOT/LOCK)
	Cyan, Magenta, Yellow, Red, Green color.Color
	Blue                              color.Color // Del — отдельно от блока стрелок
}

// DefaultPalette - палитра по умолчанию («Varmilo VPM87 CMYK», R13).
func DefaultPalette() Palette {
	return Palette{
		KeyBG:   color.NRGBA{R: 0x2A, G: 0x2F, B: 0x37, A: 0xff},
		KeyFG:   color.NRGBA{R: 0xE8, G: 0xEC, B: 0xF0, A: 0xff},
		Fill:    color.NRGBA{R: 0x2f, G: 0x6f, B: 0x9f, A: 0xcc},
		Cyan:    color.NRGBA{R: 0x00, G: 0xAE, B: 0xEF, A: 0xff},
		Magenta: color.NRGBA{R: 0xEC, G: 0x00, B: 0x8C, A: 0xff},
		Yellow:  color.NRGBA{R: 0xFF, G: 0xF2, B: 0x00, A: 0xff},
		Red:     color.NRGBA{R: 0xD7, G: 0x26, B: 0x3D, A: 0xff},
		Green:   color.NRGBA{R: 0x2F, G: 0xA8, B: 0x4F, A: 0xff},
		Blue:    color.NRGBA{R: 0x3D, G: 0x7E, B: 0xBF, A: 0xff},
	}
}

// paletteOr возвращает палитру (нулевую заменяет DefaultPalette).
func paletteOr(p Palette) Palette {
	if p.KeyBG == nil { // нулевая палитра
		return DefaultPalette()
	}
	return p
}

type Panel struct {
	widget.BaseWidget
	sink      Sink
	palette   Palette
	ru        bool
	sym       modState // страница ?123: OFF / ONE-SHOT / LOCK (как модификаторы)
	ctrl      modState
	alt       modState
	shift     modState
	fn        modState
	compact   bool
	collapsed bool
	landscape bool        // фактическая ориентация раскладки (R1)
	orient    Orientation // как её выбирать: авто/принудительно (R30)
	mode      Mode        // геометрия (R34)
	layouts   []Layout    // раскладки из данных (R27); пусто — встроенные EN/RU
	cur       int         // индекс активной раскладки

	keys *fyne.Container
	root *fyne.Container
	// rowCount — число рядов текущей сборки (для MinSize при keyScale).
	rowCount int
	// scaleWidth — ширина панели, при которой выбран keyScale. Высота
	// клавиш фиксируется в ПИКСЕЛЯХ: изменение ширины окна больше не
	// меняет вертикальный размер клавиатуры (решение 2026.11.25).
	scaleWidth float32
	status     *widget.Label

	// реестр для обновления без пересборки (иначе вспышка нажатия теряется)
	// shortcutHook — обработчик «горячих» сочетаний, набранных на
	// экранной клавиатуре (Ctrl/Alt + клавиша): приложение проверяет свои
	// действия (например, Ctrl+Shift+T — новая вкладка). true — сочетание
	// обработано, символ в PTY не отправляем.
	shortcutHook func(fyne.KeyName, fyne.KeyModifier) bool

	// onDone — вызывается после любой перестройки панели (возврат фокуса
	// терминалу: тап/сворачивание не должны «отбирать» клавиатуру).
	onDone func()

	letters []letterKey
	modKeys []modEntry

	// liveKeys — все клавиши текущей сборки: перед перестройкой их
	// таймеры (автоповтор/долгое нажатие) останавливаются. Иначе таймер
	// уничтоженной клавиши продолжает вызывать её действие (баг 0071:
	// «мигание»/самовозбуждение после EN/RU).
	liveKeys []*key
	symKey   *key
	spaceKey *key
	page     int // 0=буквы 1=символы 2=Fn
}

func New(s Sink) *Panel {
	p := &Panel{sink: s, palette: DefaultPalette(),
		status: widget.NewLabel(""), compact: true}
	// Умолчание - КОМПАКТНАЯ клавиатура (5 рядов); расширенная
	// включается Fn+пробел. Переменная FYNEOSK_COMPACT оставлена для
	// отладки (явное значение важнее умолчания).
	if v := envString("COMPACT"); v != "" {
		p.compact = v == "1" || v == "true" || v == "yes" || v == "on"
	}
	switch envString("ORIENTATION") {
	case "portrait":
		p.orient = OrientPortrait
	case "landscape":
		p.orient = OrientLandscape
	}
	p.keys = container.NewVBox()
	p.root = container.NewVBox(p.keys)
	// отладка внешнего вида: OSK_DEBUG_MODS=once|lock — предустановить состояния
	switch envString("DEBUG_MODS") {
	case "once":
		p.ctrl, p.alt, p.shift = modOnce, modOnce, modOnce
	case "lock":
		p.ctrl, p.alt, p.shift = modLock, modLock, modLock
	}
	p.ExtendBaseWidget(p)
	p.rebuild()
	return p
}

func (p *Panel) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(p.root)
}

func fillOf(s modState) float32 {
	switch s {
	case modOnce:
		return 0.5
	case modLock:
		return 1.0
	}
	return 0
}

func nextState(s modState) modState {
	switch s {
	case modOff:
		return modOnce
	case modOnce:
		return modLock
	}
	return modOff
}

// SetKeyMods задаёт обработчик НАЗВАННЫХ клавиш с модификаторами: их
// кодирует приложение/терминал (режимы DECCKM, код Backspace), а не панель.
// true - клавиша обработана.
func (p *Panel) SetKeyMods(h func(n fyne.KeyName, ctrl, alt, shift bool) bool) {
	if p == nil {
		return
	}
	p.sink.KeyMods = h
}

// SetShortcutHook задаёт обработчик сочетаний, набранных на клавиатуре
// (Ctrl/Alt + клавиша): true — обработано приложением.
func (p *Panel) SetShortcutHook(h func(fyne.KeyName, fyne.KeyModifier) bool) {
	p.shortcutHook = h
}

// SetOnDone задаёт обработчик после любой перестройки панели: типовое
// применение - вернуть фокус целевому виджету (тап по клавише не должен
// отбирать клавиатуру у терминала/поля ввода).
func (p *Panel) SetOnDone(fn func()) { p.onDone = fn }

// SetCompact включает/выключает compact-режим (R8): цифровой ряд убран,
// цифры — подсказкой в углу клавиш q…p (ввод — двойным тапом).
func (p *Panel) SetCompact(v bool) {
	if p.compact == v {
		return
	}
	p.compact = v
	p.rebuild()
}

// Compact сообщает, включён ли compact-режим.
func (p *Panel) Compact() bool { return p.compact }

// SetLayouts задаёт раскладки из данных (R27): первый элемент — активный.
// Пустой список возвращает встроенные EN/RU.
func (p *Panel) SetLayouts(ls []Layout) {
	p.layouts = ls
	// На старте активна АНГЛИЙСКАЯ раскладка (аналог локали POSIX, R26):
	// список из локали задаёт только порядок и состав, но не стартовый слой.
	p.cur = 0
	for i, l := range ls {
		if l.ID == "en" {
			p.cur = i
			break
		}
	}
	p.ru = p.currentIsRU()
	p.rebuild()
}

// Layouts возвращает активные раскладки.
func (p *Panel) Layouts() []Layout { return p.layouts }

// selectLayoutByLang выбирает раскладку по языку (en/ru) из данных (R39):
// без этого слой RU показывал латиницу, т.к. cur оставался на первой.
func (p *Panel) selectLayoutByLang(ru bool) {
	if len(p.layouts) == 0 {
		return
	}
	want := "en"
	if ru {
		want = "ru"
	}
	for i, l := range p.layouts {
		if l.ID == want {
			p.cur = i
			return
		}
	}
	p.cur = 0
}

// currentIsRU — для совместимости со старым полем ru (язык для логики).
func (p *Panel) currentIsRU() bool {
	if len(p.layouts) == 0 {
		return p.ru
	}
	return p.layouts[p.cur].ID == "ru"
}

// Layer возвращает текущий слой содержимого (R35).
func (p *Panel) Layer() Layer {
	switch {
	case p.sym != modOff:
		return LayerSymbols
	case p.fn != modOff:
		return LayerFn
	case p.ru:
		return LayerRU
	}
	return LayerEN
}

// SetLayer переключает слой содержимого (R35), сохраняя геометрию.
func (p *Panel) SetLayer(l Layer) {
	p.sym, p.fn = modOff, modOff
	switch l {
	case LayerRU:
		p.ru = true
		p.selectLayoutByLang(true)
	case LayerSymbols:
		p.sym = modLock
	case LayerFn:
		p.fn = modLock
	default:
		p.ru = false
		p.selectLayoutByLang(false)
	}
	p.rebuild()
}

// StateName возвращает системное имя состояния: "P-F/EN", "L-C/Fn" и т.п.
// Свёрнутый вид кодируется отдельно (R34/R35).
func (p *Panel) StateName() string {
	if p.collapsed {
		return p.mode.String() + "/collapsed"
	}
	// Слой берём из фактической страницы: one-shot ?123/Fn тоже считается.
	layer := p.Layer()
	switch {
	case p.page == 1:
		layer = LayerSymbols
	case p.page == 2:
		layer = LayerFn
	}
	return p.mode.String() + "/" + layer.String()
}

// SetMode задаёт геометрию клавиатуры (R34): ориентацию и полноту.
func (p *Panel) SetMode(m Mode) {
	p.mode = m
	p.landscape = m == ModeLandscapeFull || m == ModeLandscapeCompact
	p.compact = m == ModePortraitCompact || m == ModeLandscapeCompact
	p.orient = OrientAuto
	if p.landscape {
		p.orient = OrientLandscape
	} else {
		p.orient = OrientPortrait
	}
	p.rebuild()
}

// Mode возвращает текущую геометрию.
func (p *Panel) Mode() Mode { return p.mode }

// SetOrientation задаёт способ выбора раскладки (R30): авто по окну или
// принудительно портрет/ландшафт.
func (p *Panel) SetOrientation(o Orientation) {
	if p.orient == o {
		return
	}
	p.orient = o
	switch o {
	case OrientPortrait:
		if p.landscape {
			p.landscape = false
			p.rebuild()
		}
	case OrientLandscape:
		if !p.landscape {
			p.landscape = true
			p.rebuild()
		}
	}
}

// Orientation возвращает текущий режим выбора раскладки.
func (p *Panel) Orientation() Orientation { return p.orient }

// Resize перестраивает панель при смене ориентации (R1). Ориентацию берём
// у КАНВЫ (окна), а не у самой панели: панель всегда шире, чем выше, и по
// ней ландшафт определялся бы всегда.
func (p *Panel) Resize(size fyne.Size) {
	p.BaseWidget.Resize(size)
	orient := size
	if c := fyne.CurrentApp().Driver().CanvasForObject(p); c != nil {
		if cs := c.Size(); cs.Width > 0 && cs.Height > 0 {
			orient = cs
		}
	}
	want := autoLandscape(orient.Width, orient.Height)
	switch p.orient {
	case OrientPortrait:
		want = false
	case OrientLandscape:
		want = true
	}
	if want != p.landscape {
		p.landscape = want
		p.rebuild()
	}
}

// autoLandscape — порог автоматической ориентации (R1): альбом, только
// если окно заметно шире (1.2), иначе при квадратном/чуть широком окне
// остаётся портрет и раскладка не «дёргается» при resize.
func autoLandscape(w, h float32) bool { return w > h*landscapeRatio }

// SetModifiers задаёт состояния Shift/Ctrl/Alt/Fn и пересобирает панель
// (демонстрации, скриншоты, тесты).
func (p *Panel) SetModifiers(shift, ctrl, alt, fn ModifierState) {
	p.shift, p.ctrl, p.alt, p.fn = shift, ctrl, alt, fn
	p.rebuild()
}

// SetLanguage переключает раскладку (English/Russian) и перестраивает панель.
func (p *Panel) SetLanguage(l Language) {
	want := l == Russian
	changed := p.ru != want
	p.ru = want
	p.selectLayoutByLang(want)
	// Перестраиваем при СМЕНЕ языка. Раньше при первом вызове
	// SetLanguage(Russian) на свежей панели rebuild не выполнялся, и
	// клавиатура оставалась английской (баг найден на скриншотах 2026.11.22).
	if changed {
		p.rebuild()
	}
}

// Language возвращает текущую раскладку.
func (p *Panel) Language() Language {
	if p.ru {
		return Russian
	}
	return English
}

// SetPalette задаёт цвета клавиш; нулевая палитра - DefaultPalette.
func (p *Panel) SetPalette(pal Palette) {
	p.palette = paletteOr(pal)
	p.rebuild()
}

// Palette возвращает действующую палитру.
func (p *Panel) Palette() Palette { return paletteOr(p.palette) }

// Collapsed сообщает, свёрнута ли панель в один ряд.
func (p *Panel) Collapsed() bool { return p.collapsed }

// SetCollapsed сворачивает/разворачивает панель.
func (p *Panel) SetCollapsed(v bool) {
	if p.collapsed == v {
		return
	}
	p.collapsed = v
	p.rebuild()
}

// State возвращает сохраняемое состояние панели (раскладка, свёрнутость).
// Файл пишет приложение: пакет не знает про его каталоги.
func (p *Panel) State() State {
	return State{Language: p.Language(), Collapsed: p.collapsed,
		Compact: p.compact, KeyScale: keyScale}
}

// SetState восстанавливает состояние (без перестройки, если совпадает).
func (p *Panel) SetState(st State) {
	changed := p.collapsed != st.Collapsed || p.ru != (st.Language == Russian) ||
		p.compact != st.Compact
	scaleChanged := st.KeyScale > 0 && st.KeyScale != keyScale
	p.collapsed = st.Collapsed
	p.ru = st.Language == Russian
	p.compact = st.Compact
	p.selectLayoutByLang(p.ru)
	if changed {
		p.rebuild()
	}
	if scaleChanged {
		p.SetKeyScale(st.KeyScale)
	}
}

// afterKey — после отправки клавиши: страница сменилась (ONE-SHOT ?123/Fn) →
// пересборка, иначе только обновляем заливки и надписи на месте.
func (p *Panel) afterKey() {
	want := 0
	if p.sym != modOff {
		want = 1
	} else if p.fn != modOff {
		want = 2
	}
	if want != p.page {
		p.rebuild()
		return
	}
	p.syncAll()
}

func (p *Panel) refresh() {
	st := "EN"
	if p.ru {
		st = "RU"
	}
	if p.sym != modOff {
		st += " ·123"
	}
	add := func(name string, s modState) {
		if s == modOnce {
			st += " ·" + name + "(1)"
		} else if s == modLock {
			st += " ·" + name + "🔒"
		}
	}
	add("Ctrl", p.ctrl)
	add("Alt", p.alt)
	add("Shift", p.shift)
	if p.status != nil {
		p.status.SetText(st)
	}
}

// mods — битовая маска для xterm-последовательностей (1=shift,2=alt,4=ctrl).
func (p *Panel) mods() int {
	m := 0
	if p.shift != modOff {
		m |= 1
	}
	if p.alt != modOff {
		m |= 2
	}
	if p.ctrl != modOff {
		m |= 4
	}
	return m
}

// consume — применить модификаторы к одному нажатию: ONE-SHOT гаснет.
func (p *Panel) consume() {
	if p.fn == modOnce {
		p.fn = modOff
	}
	if p.sym == modOnce {
		p.sym = modOff
	}
	if p.ctrl == modOnce {
		p.ctrl = modOff
	}
	if p.alt == modOnce {
		p.alt = modOff
	}
	if p.shift == modOnce {
		p.shift = modOff
	}
}

// ctrlCode — управляющий код для Ctrl+символ (таблица xterm).
func ctrlCode(r rune) (byte, bool) {
	switch {
	case r >= 'a' && r <= 'z':
		return byte(r-'a') + 1, true
	case r >= 'A' && r <= 'Z':
		return byte(r-'A') + 1, true
	}
	switch r {
	case '@', ' ', '2', '`':
		return 0x00, true
	case '[', '3':
		return 0x1b, true
	case '\\', '4':
		return 0x1c, true
	case ']', '5':
		return 0x1d, true
	case '^', '6':
		return 0x1e, true
	case '_', '7', '/', '-':
		return 0x1f, true
	case '8', '?':
		return 0x7f, true
	}
	return 0, false
}

// sendFn отправляет F1…F12 (xterm: F1–F4 = SS3, F5–F12 = CSI с пропуском 16).
func (p *Panel) sendFn(n int) {
	// F1…F12 с экранной клавиатуры - СНАЧАЛА приложению (F1 = справка,
	// F11 = полный экран): иначе клавиша уходила в PTY сырой
	// последовательностью, и действия приложения были недоступны
	// (баг 0085).
	if p.shortcutHook != nil {
		if name := fyne.KeyName(fmt.Sprintf("F%d", n)); p.shortcutHook(
			name, p.fyneMods()) {
			p.consume()
			p.afterKey()
			return
		}
	}
	table := map[int]string{
		1: "\x1bOP", 2: "\x1bOQ", 3: "\x1bOR", 4: "\x1bOS",
		5: "\x1b[15~", 6: "\x1b[17~", 7: "\x1b[18~", 8: "\x1b[19~",
		9: "\x1b[20~", 10: "\x1b[21~", 11: "\x1b[23~", 12: "\x1b[24~",
	}
	if seq, ok := table[n]; ok {
		p.sink.sendRaw([]byte(seq))
	}
	p.consume()
	p.afterKey()
}

// ruShortcutLatin сопоставляет буквы ЙЦУКЕН их позициям на QWERTY:
// сочетания приложения заданы латиницей, и на русской раскладке
// Ctrl+Shift+T должен срабатывать по позиции клавиши.
var ruShortcutLatin = map[rune]rune{
	'й': 'q', 'ц': 'w', 'у': 'e', 'к': 'r', 'е': 't', 'н': 'y',
	'г': 'u', 'ш': 'i', 'щ': 'o', 'з': 'p', 'х': '[', 'ъ': ']',
	'ф': 'a', 'ы': 's', 'в': 'd', 'а': 'f', 'п': 'g', 'р': 'h',
	'о': 'j', 'л': 'k', 'д': 'l', 'ж': ';', 'э': '\'',
	'я': 'z', 'ч': 'x', 'с': 'c', 'м': 'v', 'и': 'b', 'т': 'n',
	'ь': 'm', 'б': ',', 'ю': '.',
}

// shiftRune — что введётся при нажатии клавиши r с зажатым Shift.
// R7: на клавише одна надпись, и она равна вводимому символу.
func shiftRune(r rune) rune {
	if m, ok := shiftMap[r]; ok {
		return m
	}
	return unicode.ToUpper(r)
}

var shiftMap = map[rune]rune{
	'1': '!', '2': '@', '3': '#', '4': '$', '5': '%',
	'6': '^', '7': '&', '8': '*', '9': '(', '0': ')',
	'-': '_', '=': '+', '[': '{', ']': '}', '\\': '|',
	';': ':', '\'': '"', ',': '<', '.': '>', '/': '?', '`': '~',
}

// translate — подпись клавиши из блока translations текущей раскладки.
// В YAML всегда канонические английские имена (Space/Hide/Enter), а здесь
// они превращаются в язык раскладки (Пробел/Скрыть/Ввод).
func (p *Panel) translate(label string) string {
	if label == "" || len(p.layouts) == 0 || p.cur < 0 || p.cur >= len(p.layouts) {
		return label
	}
	if v := p.layouts[p.cur].Translations[label]; v != "" {
		return v
	}
	return label
}

// spaceLabel — подпись клавиши «Пробел». При активном Fn она показывает
// ЦЕЛЕВОЙ режим клавиатуры явно («6 строк» / «5 строк»), чтобы было
// понятно, что нажатие переключит режим (просьба пользователя 2026.11.21:
// надпись «Fn» на пробеле путала).
//
// Без Fn надпись берётся из translations текущей раскладки (RU — «Пробел»,
// EN — «Space»). С Fn показывается целевой режим («5 строк»/«5 lines»).
func (p *Panel) spaceLabel() string {
	if p.fn == modOff {
		return p.translate("Space")
	}
	ru := p.ru
	switch {
	case !p.compact && ru:
		return "5 строк"
	case !p.compact:
		return "5 lines"
	case ru:
		return "6 строк"
	default:
		return "6 lines"
	}
}

// spacePressed — нажатие «Пробел»: с Fn переключает РЕЖИМ клавиатуры
// (компактная 5 рядов ↔ расширенная 6 рядов, запрос пользователя
// 2026.11.21), иначе отправляет пробел. Fn снимается: одно нажатие —
// одно действие, без «залипания» режима.
func (p *Panel) spacePressed() {
	if p.fn != modOff {
		p.fn = modOff
		p.compact = !p.compact
		p.rebuild()
		return
	}
	p.sendRune(' ')
}

// sendRune - ввод с буквенной/цифровой клавиши: Shift меняет символ
// (1 -> !, a -> A), как на аппаратной клавиатуре.
func (p *Panel) sendRune(r rune) { p.sendRuneMode(r, true) }

// sendFixedRune - ввод с символьной клавиши (?123/Fn): Shift символ НЕ
// меняет (баг 0083).
func (p *Panel) sendFixedRune(r rune) { p.sendRuneMode(r, false) }

// sendRuneMode реализует оба случая; shiftAware=false - подпись и символ
// фиксированы (страница символов).
// fyneMods возвращает активные модификаторы в виде Fyne (для обработчика
// сочетаний приложения).
func (p *Panel) fyneMods() fyne.KeyModifier {
	var mods fyne.KeyModifier
	if p.ctrl != modOff {
		mods |= fyne.KeyModifierControl
	}
	if p.alt != modOff {
		mods |= fyne.KeyModifierAlt
	}
	if p.shift != modOff {
		mods |= fyne.KeyModifierShift
	}
	return mods
}

func (p *Panel) sendRuneMode(r rune, shiftAware bool) {
	ctrl := p.ctrl != modOff
	alt := p.alt != modOff
	shift := p.shift != modOff
	// Сочетание «модификатор + клавиша», набранное НА экранной клавиатуре,
	// сначала предлагаем приложению (Ctrl+Shift+T и т.п.). Иначе такие
	// действия были недоступны с клавиатуры (баг 2026.11.21). Только
	// Ctrl/Alt — Shift+буква остаётся обычным вводом.
	if p.shortcutHook != nil && (ctrl || alt) {
		mods := p.fyneMods()
		// Сочетания заданы ЛАТИНСКИМИ клавишами (Ctrl+Shift+T), а на
		// русской раскладке клавиша даёт «т»: переводим позицию ЙЦУКЕН в
		// латиницу, иначе сочетания не работали в RU (баг 2026.11.21).
		// Регистр: реестр хранит "T", клавиша даёт "t" — пробуем оба.
		candidates := []rune{r}
		if lat, ok := ruShortcutLatin[r]; ok {
			candidates = append([]rune{lat}, candidates...)
		}
		if r >= 'A' && r <= 'Z' || r >= 'А' && r <= 'Я' {
			// Верхний регистр уже учтён ToLower ниже.
		}
		handled := false
		for _, cr := range candidates {
			lower := strings.ToLower(string(cr))
			if p.shortcutHook(fyne.KeyName(lower), mods) {
				handled = true
				break
			}
			if up := strings.ToUpper(lower); up != lower &&
				p.shortcutHook(fyne.KeyName(up), mods) {
				handled = true
				break
			}
		}
		if handled {
			// Действие - ОДНО нажатие: удержание не должно продолжать
			// печатать символ (баг 0099).
			p.StopRepeats()
			p.consume()
			if p.sym == modOnce {
				p.sym = modOff
			}
			p.afterKey()
			return
		}
	}
	if shift && shiftAware {
		r = shiftRune(r)
	}
	p.consume()

	switch {
	case ctrl:
		if b, ok := ctrlCode(r); ok {
			p.sink.sendRaw([]byte{b})
		} else {
			p.sink.sendRune(r)
		}
	case alt:
		p.sink.sendRaw(append([]byte{0x1b}, []byte(string(r))...)) // Alt+X = ESC x
	default:
		p.sink.sendRune(r)
	}
	p.afterKey()
}

// keySeq — xterm-последовательность для спецклавиши с модификаторами.
func keySeq(n fyne.KeyName, m int) []byte {
	if m == 0 {
		switch n {
		case fyne.KeyEscape:
			return []byte{0x1b}
		case fyne.KeyTab:
			return []byte{0x09}
		case fyne.KeyReturn:
			return []byte{0x0d}
		case fyne.KeyBackspace:
			return []byte{0x7f}
		case fyne.KeyDelete:
			return []byte("\x1b[3~")
		case fyne.KeyHome:
			return []byte("\x1b[H")
		case fyne.KeyEnd:
			return []byte("\x1b[F")
		case fyne.KeyPageUp:
			return []byte("\x1b[5~")
		case fyne.KeyPageDown:
			return []byte("\x1b[6~")
		case fyne.KeyInsert:
			return []byte("\x1b[2~")
		case fyne.KeyUp:
			return []byte("\x1b[A")
		case fyne.KeyDown:
			return []byte("\x1b[B")
		case fyne.KeyRight:
			return []byte("\x1b[C")
		case fyne.KeyLeft:
			return []byte("\x1b[D")
		}
		return nil
	}
	mm := m + 1 // xterm: 1 + shift(1) + alt(2) + ctrl(4)
	switch n {
	case fyne.KeyUp:
		return []byte(fmt.Sprintf("\x1b[1;%dA", mm))
	case fyne.KeyDown:
		return []byte(fmt.Sprintf("\x1b[1;%dB", mm))
	case fyne.KeyRight:
		return []byte(fmt.Sprintf("\x1b[1;%dC", mm))
	case fyne.KeyLeft:
		return []byte(fmt.Sprintf("\x1b[1;%dD", mm))
	case fyne.KeyHome:
		return []byte(fmt.Sprintf("\x1b[1;%dH", mm))
	case fyne.KeyEnd:
		return []byte(fmt.Sprintf("\x1b[1;%dF", mm))
	case fyne.KeyPageUp:
		return []byte(fmt.Sprintf("\x1b[5;%d~", mm))
	case fyne.KeyPageDown:
		return []byte(fmt.Sprintf("\x1b[6;%d~", mm))
	case fyne.KeyDelete:
		return []byte(fmt.Sprintf("\x1b[3;%d~", mm))
	case fyne.KeyInsert:
		return []byte(fmt.Sprintf("\x1b[2;%d~", mm))
	case fyne.KeyTab:
		if m&1 != 0 { // Shift+Tab
			return []byte("\x1b[Z")
		}
	}
	return nil
}

// StopRepeats снимает автоповтор всех клавиш: нужен, когда нажатие
// превратилось в действие приложения (Ctrl+, = настройки) - иначе
// удержание клавиши продолжало бы печатать символ в терминал уже без
// модификатора (баг 0099).
func (p *Panel) StopRepeats() {
	if p == nil {
		return
	}
	for _, k := range p.liveKeys {
		k.setHolding(false)
		k.stopTimers()
	}
}

// sendRawInput отправляет готовую последовательность в PTY как ОБЫЧНОЕ
// нажатие: снимает ONE-SHOT модификаторы и пересобирает страницу. Без
// этого Fn/Ctrl «залипали» после Ctrl+Z/Ctrl+D (баг 0092).
func (p *Panel) sendRawInput(b []byte) {
	if len(b) > 0 {
		p.sink.sendRaw(b)
	}
	p.consume()
	p.afterKey()
}

func (p *Panel) sendKey(n fyne.KeyName) {
	m := p.mods()
	// Сначала приложение (поле ввода в настройках): стрелки/Backspace/
	// Enter должны попасть В ПОЛЕ, а не в PTY (баг 0101).
	if p.sink.Special != nil && p.sink.Special(n, p.fyneMods()) {
		p.consume()
		p.afterKey()
		return
	}
	// Спецклавиша с ЛЮБЫМ модификатором — сначала приложению: Shift+Up/
	// Down и Shift+PgUp/PgDn листают историю терминала (SPEC W11c),
	// Ctrl+PgUp/PgDn переключают вкладки/плитки и т.п. Без этого с
	// экранной клавиатуры уходила xterm-последовательность в PTY, и
	// горячие сочетания не работали (баг 0134: «Ctrl+PgUp/PgDn с
	// экранной клавиатуры не переключает вкладки/плитки»). Раньше здесь
	// проверялся ТОЛЬКО Shift (m&1), поэтому Ctrl/Alt-сочетания до
	// приложения не доходили.
	if p.shortcutHook != nil && m != 0 && p.shortcutHook(n, p.fyneMods()) {
		p.consume()
		p.afterKey()
		return
	}
	// Названные клавиши (стрелки/Home/End/PgUp/PgDn/Backspace/...) отдаём
	// приложению с модификаторами: он кодирует их с учётом режимов
	// терминала (DECCKM, код Backspace). Раньше панель слала жёстко
	// зашитые CSI-последовательности, и в mc стрелки не работали (баг 0145).
	if p.sink.sendKeyMods(n, m&4 != 0, m&2 != 0, m&1 != 0) {
		p.consume()
		p.afterKey()
		return
	}
	p.consume()
	if seq := keySeq(n, m); seq != nil {
		p.sink.sendRaw(seq)
	} else {
		p.sink.sendKey(n)
	}
	p.afterKey()
}

// rawCtl создаёт клавишу готового управляющего кода (Ctrl+X и т.п.).
func (p *Panel) rawCtl(label string, code byte) *key {
	k := p.key(label, func() { p.sendRawInput([]byte{code}) })
	k.col = p.palette.Cyan
	return k
}

// ---------------------------------------------------------------- вёрстка

// key2 - как key, но для обратного вызова, который создаётся в modKey
// (отдельное имя, чтобы не плодить замыкания в горячем пути).
func (p *Panel) key2(label string, onTap func()) *key { return p.key(label, onTap) }

func (p *Panel) key(label string, onTap func()) *key {
	k := newKey(label, onTap)
	k.pal = p.palette
	p.liveKeys = append(p.liveKeys, k)
	return k
}

func (p *Panel) modKey(name string, st *modState) *key {
	k := p.key2(name, func() {
		*st = nextState(*st)
		p.rebuild()
	})
	k.fill = fillOf(*st)
	k.acc = true
	// Модификаторы не повторяются: иначе удержание Ctrl/Alt/Fn
	// переключало состояние каждые repeatPeriod и панель «мигала».
	k.repeatable = false
	p.modKeys = append(p.modKeys, modEntry{k: k, st: st})
	return k
}

func (p *Panel) row(keys ...fyne.CanvasObject) fyne.CanvasObject {
	return p.weightedRow(keys, nil)
}

// weightedRow — ряд с весами (nil => все по 1). Клавиши «Пробел», «⏎» и т.п.
// получают больший вес.
func weightOf(keys []fyne.CanvasObject) []float32 {
	w := make([]float32, len(keys))
	for i, k := range keys {
		w[i] = 1
		if kk, ok := k.(*key); ok && kk.wide > 1 {
			w[i] = kk.wide
		}
	}
	return w
}

func (p *Panel) weightedRow(keys []fyne.CanvasObject, weights []float32) fyne.CanvasObject {
	if weights == nil {
		weights = make([]float32, len(keys))
		for i := range weights {
			weights[i] = 1
		}
	}
	// вес по подписи: спецклавиши и пробел шире
	for i, k := range keys {
		if kk, ok := k.(*key); ok && kk.wide > 1 {
			weights[i] = kk.wide
		}
	}
	return container.New(&rowLayout{weights: weights, baseCols: p.baseCols()}, keys...)
}

// labelOf — надпись клавиши с учётом Shift/раскладки (R7).
// setAlt вешает на клавишу альтернативный символ (двойной тап) и подсказку
// в углу: так «ъ»/«э» живут на «х»/«ж», не раздувая ряд (R21: максимум 11).
func (p *Panel) setAlt(k *key, r rune) {
	k.hint = string(r)
	k.onAlt = func() { p.sendRune(r) }
}

// attachHints вешает на клавиши подсказки-цифры (compact-режим, R8):
// подпись в углу + двойной тап вводит цифру.
func (p *Panel) attachHints(keys []fyne.CanvasObject, digits []rune) {
	for i, obj := range keys {
		if i >= len(digits) {
			return
		}
		k, ok := obj.(*key)
		if !ok {
			continue
		}
		d := digits[i]
		k.hint = string(d)
		k.onAlt = func() { p.sendRune(d) }
	}
}

// keyFromSpec строит клавишу из описания раскладки (R27).
// Простые символы (Act=="") вводят O/T; действия (Act) — Esc/Tab/Enter,
// модификаторы, Ctrl-коды, F-клавиши и т.п. Fixed=true — символ не зависит
// от Shift (страницы ?123 и Fn).
func (p *Panel) keyFromSpec(sp KeySpec) *key {
	sp.T = p.translate(sp.T)
	if sp.Act != "" {
		k := p.actionKey(sp)
		if k != nil {
			p.applyKeyStyle(k, sp)
			return k
		}
	}
	label := sp.T
	out := sp.O
	if out == "" {
		out = label
	}
	rs := []rune(out)
	k := p.key(label, nil)
	var sRune rune
	if sp.S != "" {
		sr := []rune(sp.S)
		if len(sr) == 1 {
			sRune = sr[0]
		}
	}
	switch {
	case len(rs) == 1:
		ch := rs[0]
		label = string(ch)
		if sp.Fixed {
			label = sp.T
			if label == "" {
				label = string(ch)
			}
			k.onTap = func() { p.sendFixedRune(ch) }
		} else {
			if p.shift != modOff {
				if sRune != 0 {
					label = string(sRune)
				} else {
					label = string(shiftRune(ch))
				}
			}
			if sRune != 0 {
				k.onTap = func() {
					if p.shift != modOff {
						p.sendFixedRune(sRune)
						return
					}
					p.sendRune(ch)
				}
			} else {
				k.onTap = func() { p.sendRune(ch) }
			}
			p.letters = append(p.letters, letterKey{k: k, r: ch, s: sRune})
		}
	case out != "":
		txt := out
		k.onTap = func() { p.sendRawInput([]byte(txt)) }
	default:
		k.onTap = func() {}
	}
	k.label = label
	if sp.Alt != nil {
		hint := sp.Alt.T
		if hint == "" {
			hint = sp.Alt.O
		}
		alt := sp.Alt.O
		k.hint = hint
		k.onAlt = func() {
			for _, c := range alt {
				p.sendRune(c)
			}
		}
	}
	if sp.W > 0 {
		k.wide = sp.W
	}
	k.hasWeight = sp.HasWeight
	k.stretch = sp.Stretch
	return k
}

// actionKey создаёт клавишу-действие (Act). nil — действие неизвестно.
func (p *Panel) actionKey(sp KeySpec) *key {
	switch sp.Act {
	case "ctrl":
		return p.modKey(sp.T, &p.ctrl)
	case "alt":
		return p.modKey(sp.T, &p.alt)
	case "shift":
		return p.modKey(sp.T, &p.shift)
	case "fn":
		return p.modKey(sp.T, &p.fn)
	case "symbols":
		label := sp.T
		if label == "" {
			label = "?123"
		}
		if p.sym != modOff {
			label = "ABC"
		}
		k := p.key(label, func() { p.sym = nextState(p.sym); p.rebuild() })
		k.repeatable = false
		k.fill = fillOf(p.sym)
		p.symKey = k
		return k
	case "space":
		k := p.key(p.spaceLabel(), p.spacePressed)
		p.spaceKey = k
		return k
	case "lang":
		label := sp.T
		if label == "" && len(p.layouts) > 0 {
			label = strings.ToUpper(p.layouts[p.cur].ID)
		}
		if label == "" {
			label = strings.ToUpper(p.Mode().String()[:0]) // пусто
		}
		k := p.key(label, func() { p.nextLayout() })
		k.repeatable = false
		return k
	case "hide":
		label := sp.T
		if label == "" {
			label = p.translate("Hide")
		}
		k := p.key(label, func() { p.collapsed = true; p.rebuild() })
		k.repeatable = false
		return k
	case "expand":
		label := sp.T
		if label == "" {
			label = "▴"
		}
		k := p.key(label, func() { p.collapsed = false; p.rebuild() })
		k.repeatable = false
		return k
	case "enter":
		label := sp.T
		if label == "" {
			label = p.translate("Enter")
		}
		return p.key(label, func() { p.sendKey(fyne.KeyReturn) })
	case "backspace":
		k := p.key("", func() { p.sendKey(fyne.KeyBackspace) })
		k.icon = "backspace"
		return k
	case "escape":
		return p.key(p.translate("Esc"), func() { p.sendKey(fyne.KeyEscape) })
	case "tab":
		return p.key(p.translate("Tab"), func() { p.sendKey(fyne.KeyTab) })
	case "delete":
		return p.key(sp.T, func() { p.sendKey(fyne.KeyDelete) })
	case "insert":
		return p.key(sp.T, func() { p.sendKey(fyne.KeyInsert) })
	case "home":
		return p.key(sp.T, func() { p.sendKey(fyne.KeyHome) })
	case "end":
		return p.key(sp.T, func() { p.sendKey(fyne.KeyEnd) })
	case "pageup":
		return p.key(sp.T, func() { p.sendKey(fyne.KeyPageUp) })
	case "pagedown":
		return p.key(sp.T, func() { p.sendKey(fyne.KeyPageDown) })
	case "left":
		return p.key(sp.T, func() { p.sendKey(fyne.KeyLeft) })
	case "right":
		return p.key(sp.T, func() { p.sendKey(fyne.KeyRight) })
	case "up":
		return p.key(sp.T, func() { p.sendKey(fyne.KeyUp) })
	case "down":
		return p.key(sp.T, func() { p.sendKey(fyne.KeyDown) })
	case "fkey":
		n := sp.N
		label := sp.T
		if label == "" {
			label = fmt.Sprintf("F%d", n)
		}
		return p.key(label, func() { p.sendFn(n) })
	case "raw":
		code := byte(sp.Code)
		return p.key(sp.T, func() { p.sendRawInput([]byte{code}) })
	}
	return nil
}

// applyKeyStyle — цвет группы и ширина по действию (R13).
func (p *Panel) applyKeyStyle(k *key, sp KeySpec) {
	if sp.W > 0 {
		k.wide = sp.W
	}
	k.hasWeight = sp.HasWeight
	k.stretch = sp.Stretch
	switch sp.Act {
	case "escape":
		k.col, k.tint = p.palette.Red, 0.55
	case "tab", "enter", "backspace", "hide", "home", "end":
		k.col = p.palette.Magenta
	case "ctrl", "alt", "shift", "fn", "symbols", "fkey", "raw":
		k.col = p.palette.Cyan
	case "delete", "insert":
		k.col = p.palette.Blue
	case "left", "right", "up", "down", "pageup", "pagedown":
		k.col = p.palette.Yellow
	case "lang":
		k.col, k.tint = p.palette.Green, 0.46
	case "expand":
		k.col, k.tint = p.palette.Magenta, 0.5
	}
}

// buildLayoutPage собирает страницу из view: общий верхний ряд + все
// содержательные ряды view (последний ряд — нижний, он принадлежит
// раскладке). Высота верхнего ряда topH, остальных rowH (R33).
func (p *Panel) buildLayoutPage(l Layout) {
	view, ok := l.Views[p.viewName()]
	if !ok {
		return
	}
	rows := make([]fyne.CanvasObject, 0, 1+len(view.Letters))
	top := p.specKeys(l.Top)
	rows = append(rows, container.New(&rowLayout{weights: weightOf(top), h: topH,
		baseCols: p.baseCols()}, top...))
	var content [][]KeySpec
	switch p.page {
	case 1:
		content = view.Symbols
	case 2:
		content = view.Fn
	default:
		content = view.Letters
	}
	for _, rowSpecs := range content {
		rows = append(rows, p.row(p.specKeys(rowSpecs)...))
	}
	heights := make([]float32, len(rows))
	for i := range heights {
		if i == 0 {
			heights[i] = topH
		} else {
			heights[i] = rowH
		}
	}
	p.setRows(rows, heights)
	p.done()
}

// viewName — ключ полной клавиатуры для текущей геометрии.
func (p *Panel) viewName() string {
	switch {
	case p.landscape && p.compact:
		return "landscape-compact"
	case p.landscape:
		return "landscape-full"
	case p.compact:
		return "portrait-compact"
	default:
		return "portrait-full"
	}
}

// specKeys превращает описания клавиш в объекты.
func (p *Panel) specKeys(specs []KeySpec) []fyne.CanvasObject {
	out := make([]fyne.CanvasObject, 0, len(specs))
	for _, sp := range specs {
		out = append(out, p.keyFromSpec(sp))
	}
	return out
}

// languageKey создаёт клавишу переключения раскладки (RU/EN). Она ВСЕГДА
// стоит в начале ряда букв второго ряда (место CapsLock, R11) - одинаково в
// портрете и альбоме (требование пользователя 2026.11.22).
func (p *Panel) languageKey(label string) *key {
	k := p.key(strings.ToUpper(label), func() { p.nextLayout() })
	k.repeatable = false
	k.col, k.tint = p.palette.Green, 0.46
	return k
}

// baseCols — базовая ширина ряда: максимум клавиш в БУКВЕННЫХ рядах
// активной раскладки для текущей ориентации (EN портрет 10, RU 11,
// альбом 12). Именно на это число делится ширина окна (R49).
func (p *Panel) baseCols() int {
	max := 0
	if len(p.layouts) > 0 && p.cur >= 0 && p.cur < len(p.layouts) {
		name := "portrait-full"
		if p.landscape {
			name = "landscape-full"
		}
		for _, row := range p.layouts[p.cur].Views[name].Letters {
			if len(row) > max {
				max = len(row)
			}
		}
	}
	if max == 0 {
		if p.landscape {
			return 12
		}
		return 11
	}
	return max
}

// currentLayoutID — код активной раскладки (для клавиши языка).
func (p *Panel) currentLayoutID() string {
	if len(p.layouts) > 0 && p.cur >= 0 && p.cur < len(p.layouts) {
		return p.layouts[p.cur].ID
	}
	if p.ru {
		return "ru"
	}
	return "en"
}

// nextLayout переключает раскладку (RU/EN и т.п.).
func (p *Panel) nextLayout() {
	if len(p.layouts) == 0 {
		p.ru = !p.ru
	} else {
		p.cur = (p.cur + 1) % len(p.layouts)
		p.ru = p.currentIsRU()
	}
	p.rebuild()
}

func (p *Panel) labelOf(r rune) string {
	if p.shift != modOff {
		return string(shiftRune(r))
	}
	return string(r)
}

func (p *Panel) letterKeys(rs []rune) []fyne.CanvasObject {
	out := make([]fyne.CanvasObject, 0, len(rs))
	for _, r := range rs {
		r := r
		k := p.key(p.labelOf(r), func() { p.sendRune(r) })
		p.letters = append(p.letters, letterKey{k: k, r: r})
		out = append(out, k)
	}
	return out
}

// symbolKeys - клавиши с ГОТОВЫМИ символами (страница ?123, символьные ряды
// Fn): подпись и ввод не зависят от Shift (R7, баг 0083). Благодаря
// этому сочетания Ctrl+Alt+minus/plus (высота клавиш OSK) срабатывают:
// обработчик получает фактический символ «-»/«=», а не сдвинутый «_»/«+».
func (p *Panel) symbolKeys(rs []rune) []fyne.CanvasObject {
	out := make([]fyne.CanvasObject, 0, len(rs))
	for _, r := range rs {
		r := r
		k := p.key(string(r), func() { p.sendFixedRune(r) })
		p.letters = append(p.letters, letterKey{k: k, r: r, fixed: true})
		out = append(out, k)
	}
	return out
}

// labelOfKey - подпись клавиши с учётом «фиксированных» символов.
func (p *Panel) labelOfKey(lk letterKey) string {
	if lk.fixed {
		return string(lk.r)
	}
	if lk.s != 0 && p.shift != modOff {
		return string(lk.s)
	}
	return p.labelOf(lk.r)
}

// stopLiveKeys снимает таймеры автоповтора/долгого нажатия у клавиш
// прошлой сборки: панель перестраивается, а таймеры не должны продолжать
// «нажимать» уже не существующие клавиши (баг 0071).
func (p *Panel) stopLiveKeys() {
	for _, k := range p.liveKeys {
		k.setHolding(false)
		k.stopTimers()
	}
	p.liveKeys = p.liveKeys[:0]
}

func (p *Panel) rebuild() {
	// Инвариант: флаг языка ДОЛЖЕН совпадать с текущей раскладкой из
	// данных (l.ID), иначе подписи hide/space/Enter и нижний ряд
	// расходятся с буквами (баг найден на реальном --osk 2026.11.22).
	if len(p.layouts) > 0 {
		p.ru = p.currentIsRU()
	}
	p.stopLiveKeys()
	if p.collapsed {
		p.buildCollapsed()
		return
	}
	p.letters = p.letters[:0]
	p.modKeys = p.modKeys[:0]
	p.symKey, p.spaceKey = nil, nil

	// страница: 0 буквы, 1 символы, 2 Fn
	switch {
	case p.sym != modOff:
		p.page = 1
	case p.fn != modOff:
		p.page = 2
	default:
		p.page = 0
	}

	// Раскладки из YAML — полный источник истины: top + views (последний
	// ряд — нижний) из активного языка (R27). Fallback ниже используется
	// только когда layouts не заданы (тесты/аварийный режим).
	if len(p.layouts) > 0 {
		p.buildLayoutPage(p.layouts[p.cur])
		return
	}

	lang := func(ru, en string) string {
		if p.ru {
			return ru
		}
		return en
	}
	accent := func(k *key, c color.Color) *key { k.col = c; return k }

	var rows []fyne.CanvasObject

	// ── R0: терминальный ряд ────────────────────────────────────────────────
	// Верхний ряд присутствует ВСЕГДА: высота клавиатуры фиксирована во всех
	// режимах и на всех страницах (R33), меняется только в свёрнутом виде.
	{
		kesc := accent(p.key("Esc", func() { p.sendKey(fyne.KeyEscape) }), p.palette.Red)
		kesc.tint = 0.55
		top := []fyne.CanvasObject{
			kesc,
			accent(p.key("Tab", func() { p.sendKey(fyne.KeyTab) }), p.palette.Magenta),
			accent(p.modKey("Ctrl", &p.ctrl), p.palette.Cyan),
			accent(p.modKey("Alt", &p.alt), p.palette.Cyan),
			accent(p.key("Del", func() { p.sendKey(fyne.KeyDelete) }), p.palette.Blue),
		}
		for _, a := range []struct {
			l string
			k fyne.KeyName
		}{{"←", fyne.KeyLeft}, {"↑", fyne.KeyUp}, {"↓", fyne.KeyDown}, {"→", fyne.KeyRight}} {
			kk := a.k
			top = append(top, accent(p.key(a.l, func() { p.sendKey(kk) }), p.palette.Yellow))
		}
		bk := accent(p.key("", func() { p.sendKey(fyne.KeyBackspace) }), p.palette.Magenta)
		bk.icon = "backspace" // иконка как в Android (векторно, без зависимости от шрифта)
		top = append(top, bk)
		rows = append(rows, container.New(&rowLayout{weights: weightOf(top), h: topH, baseCols: p.baseCols()}, top...))
	}

	switch p.page {
	case 1: // ?123 — символы
		rows = append(rows, p.row(p.symbolKeys([]rune("1234567890"))...))
		rows = append(rows, p.row(p.symbolKeys([]rune("!@#$%^&*()"))...))
		punct := []rune{'~', '-', '_', '=', '+', '/', '\\', '|', '`', '"'}
		extra := []rune{'[', ']', '{', '}', '<', '>', ';', ':', '\'', '?'}
		rows = append(rows, p.row(p.symbolKeys(punct)...))
		if !p.compact {
			// полный режим: 4-й ряд символов
			rows = append(rows, p.row(p.symbolKeys(extra)...))
		} // compact: эти символы живут на слое Fn (R36)
	case 2: // Fn — F-клавиши, навигация, Ctrl-коды, символы оболочки
		fn := struct {
			Nav              []string
			SymbolsPortrait  []string
			SymbolsLandscape []string
			SymbolsCompact   []string
		}{
			Nav:              []string{"[", "]", "{", "}"},
			SymbolsPortrait:  []string{"~", "-", "_", "/", "\\", "|", "<", ">", "(", ")"},
			SymbolsLandscape: []string{"~", "-", "_", "=", "/", "\\", "|", "<", ">", "(", ")"},
			SymbolsCompact:   []string{"~", "/", "\\", "<", ">", ";", ":", "'", "?"},
		}
		fcount := 11
		if p.landscape {
			fcount = 12
		}
		// Ряд 1: F1…F11 (портрет) / F1…F12 (альбом, 12 колонок).
		row1 := make([]fyne.CanvasObject, 0, fcount)
		for i := 1; i <= fcount; i++ {
			n := i
			k := p.key(fmt.Sprintf("F%d", n), func() { p.sendFn(n) })
			k.col = p.palette.Cyan
			row1 = append(row1, k)
		}
		rows = append(rows, p.row(row1...))

		// Ряд 2: скобки СЛЕВА (как в ?123), затем навигация и Ctrl+\.
		// F12 в портрете — в конце ряда (в альбоме он уже в ряду F1…F12);
		// в альбоме свободные 11-12 места — Ctrl+X/Ctrl+Y.
		nav := p.symbolKeys([]rune(strings.Join(fn.Nav, "")))
		nav = append(nav,
			accent(p.key("Ins", func() { p.sendKey(fyne.KeyInsert) }), p.palette.Blue),
			accent(p.key("Home", func() { p.sendKey(fyne.KeyHome) }), p.palette.Magenta),
			accent(p.key("End", func() { p.sendKey(fyne.KeyEnd) }), p.palette.Magenta),
			accent(p.key("PgUp", func() { p.sendKey(fyne.KeyPageUp) }), p.palette.Yellow),
			accent(p.key("PgDn", func() { p.sendKey(fyne.KeyPageDown) }), p.palette.Yellow),
			p.ctrlBackslash(),
		)
		if p.landscape {
			nav = append(nav, p.rawCtl("Ctrl+X", 0x18), p.rawCtl("Ctrl+Y", 0x19))
		} else {
			f12 := p.key("F12", func() { p.sendFn(12) })
			f12.col = p.palette.Cyan
			nav = append(nav, f12)
		}
		rows = append(rows, p.row(nav...))

		if p.compact {
			// Compact: Ctrl+C — первая функциональная после Shift;
			// остальные Ctrl-коды — через модификатор Ctrl+буква.
			row := []fyne.CanvasObject{
				accent(p.modKey("Shift", &p.shift), p.palette.Cyan),
				p.rawCtl("Ctrl+C", 0x03),
			}
			row = append(row, p.symbolKeys([]rune(strings.Join(fn.SymbolsCompact, "")))...)
			rows = append(rows, p.row(row...))
		} else {
			// Ряд 3: Ctrl-комбинации, которых нет на экране (readline/оболочка).
			ctrls := []struct {
				label string
				code  byte
			}{{"Ctrl+C", 0x03}, {"Ctrl+D", 0x04}, {"Ctrl+Z", 0x1a}, {"Ctrl+L", 0x0c},
				{"Ctrl+U", 0x15}, {"Ctrl+W", 0x17}, {"Ctrl+A", 0x01}, {"Ctrl+E", 0x05},
				{"Ctrl+K", 0x0b}, {"Ctrl+R", 0x12}, {"Ctrl+O", 0x0f}}
			ctrlRow := make([]fyne.CanvasObject, 0, len(ctrls))
			for _, cn := range ctrls {
				ctrlRow = append(ctrlRow, p.rawCtl(cn.label, cn.code))
			}
			rows = append(rows, p.row(ctrlRow...))

			// Ряд 4: символы оболочки; ~ слева, < > и / \ парами, ( ) справа.
			symsList := fn.SymbolsPortrait
			if p.landscape {
				symsList = fn.SymbolsLandscape
			}
			syms := p.symbolKeys([]rune(strings.Join(symsList, "")))
			rows = append(rows, p.row(append([]fyne.CanvasObject{
				accent(p.modKey("Shift", &p.shift), p.palette.Cyan)},
				syms...)...))
		}
	default: // буквы
		low := []rune(`qwertyuiop`)
		mid := []rune(`asdfghjkl`)
		bot := []rune(`zxcvbnm`)
		digits := []rune("1234567890")
		if p.ru {
			low = []rune(`йцукенгшщзх`) // 11
			mid = []rune(`фывапролдж`)  // 10
			bot = []rune(`ячсмитьбю`)
			// «ё» перед «1» (R15)
			digits = []rune("ё1234567890")
		}
		if p.landscape {
			// АЛЬБОМ (R1, до 12 клавиш в ряду; восстановлено 2026.11.21,
			// баг 0088). Пунктуация живёт в рядах, «ъ»/«э» - там же
			// (кириллица), поэтому отдельные нижние клавиши им не нужны.
			// Инвариант R33: content-рядов ровно 3 (compact) или 4 (full).
			var row1, row2, row3, row4 []rune
			if p.ru {
				row1 = []rune("йцукенгшщзхъ") // 12
				row2 = []rune("фывапролджэ")  // 11
				row3 = []rune("ячсмитьбю,.")  // 11
				row4 = []rune("ё1234567890-") // 12 (full)
			} else {
				row1 = []rune("qwertyuiop[]") // 12
				row2 = []rune("asdfghjkl;'")  // 11
				row3 = []rune("zxcvbnm,./")   // 10
				row4 = []rune("1234567890-=") // 12 (full)
			}
			sh := accent(p.modKey("Shift", &p.shift), p.palette.Cyan)
			// EN/RU - на месте CapsLock (начало второго ряда): в альбоме
			// иначе сменить язык было нечем (баг 0104).
			row2Keys := append([]fyne.CanvasObject{
				p.languageKey(lang("RU", "EN"))},
				p.letterKeys(row2)...)
			if p.compact {
				// 3 content-ряда: буквы ×2 + Shift/буквы
				ks := p.letterKeys(row1)
				p.attachHints(ks, digits)
				rows = append(rows, p.row(ks...), p.row(row2Keys...))
				rows = append(rows, p.row(append([]fyne.CanvasObject{sh},
					p.letterKeys(row3)...)...))
			} else {
				// 4 content-ряда: цифры, буквы ×2, Shift/буквы
				rows = append(rows, p.row(p.letterKeys(row4)...))
				rows = append(rows, p.row(p.letterKeys(row1)...),
					p.row(row2Keys...))
				rows = append(rows, p.row(append([]fyne.CanvasObject{sh},
					p.letterKeys(row3)...)...))
			}
		} else {
			// портрет: 10/11 колонок, RU/EN на месте CapsLock (R11)
			if !p.compact {
				rows = append(rows, p.row(p.letterKeys(digits)...))
			}
			lowKeys := p.letterKeys(low)
			if p.compact {
				p.attachHints(lowKeys, digits)
			}
			rows = append(rows, p.row(lowKeys...))
			// Смена языка — НЕ автоповтор: удержание/потерянный MouseUp
			// вызывали самовозбуждение (перестройка панели каждые 80 мс,
			// «мигание» клавиатуры; баг 2026.11.21).
			kl := p.languageKey(lang("RU", "EN"))
			midKeys := p.letterKeys(mid)
			rows = append(rows, p.row(append([]fyne.CanvasObject{kl},
				midKeys...)...))
			sh := accent(p.modKey("Shift", &p.shift), p.palette.Cyan)
			rows = append(rows, p.row(append([]fyne.CanvasObject{sh}, p.letterKeys(bot)...)...))
		}
	}

	// ── нижний ряд: Hide ?123 Fn Space , . ⏎ (R18/R20/R22) ──────────────────
	kh := accent(p.key(lang("Скрыть", "Hide"), func() { p.collapsed = true; p.rebuild() }), p.palette.Magenta)
	kh.repeatable = false
	// «Скрыть» и «▴» — обычная ширина (weight=1, как Shift): одинаковая
	// в любом ряду, без магической ширины в пикселях (R10/R49).
	kh.wide = 1
	symLabel := "?123"
	if p.sym != modOff {
		symLabel = "ABC"
	}
	kp := accent(p.key(symLabel, func() { p.sym = nextState(p.sym); p.rebuild() }), p.palette.Cyan)
	kp.repeatable = false
	kp.fill = fillOf(p.sym)
	p.symKey = kp
	kf := accent(p.modKey("Fn", &p.fn), p.palette.Cyan)
	ks := p.key(p.spaceLabel(), p.spacePressed)
	p.spaceKey = ks
	ks.stretch = true
	// «,», «.» (и «ъ»/«э» в портрете) — через letterKeys: подпись должна
	// меняться при Shift (R7), иначе Shift+LOCK показывал «,», а вводил «<»
	// (замечание по скриншотам 2026.11.22).
	// «ъ» и «э» - ОТДЕЛЬНЫЕ клавиши справа от пробела (портрет), как «,» и
	// «.»: долгий тап по «х»/«ж» успевал отправить основную букву и давал
	// две (баг 0093). В альбомной раскладке они уже в рядах.
	midRow := []fyne.CanvasObject{kh, kp, kf, ks}
	if p.ru && !p.landscape {
		midRow = append(midRow, p.letterKeys([]rune("ъэ"))...)
	}
	// Enter повторяется при удержании, как аппаратная клавиша (жалоба
	// пользователя 2026.11.21). Layout-клавиши и модификаторы - нет.
	kr := accent(p.key(lang("Ввод", "Enter"), func() { p.sendKey(fyne.KeyReturn) }), p.palette.Magenta)
	// Enter заметно крупнее — примерно в полтора раза (запрос
	// пользователя 2026.11.22).
	kr.wide = 1.5
	// В альбоме «,» и «.» уже есть в буквенных рядах - не дублируем
	// (баг 0104). В портрете они живут только здесь.
	if !p.landscape {
		midRow = append(midRow, p.letterKeys([]rune(",."))...)
	}
	midRow = append(midRow, kr)
	rows = append(rows, p.row(midRow...))

	// R33: высота клавиатуры постоянна — число рядов на всех страницах одно
	// и то же (top + view-ряды). Недостающие ряды добираем пустыми.
	target := 4 // цифровой ряд + 3 буквенных
	if p.compact {
		target = 3
	}
	want := 2 + target // верхний ряд + content + нижний ряд
	for p.page != 0 && len(rows) < want {
		rows = append(rows, blankRow())
	}
	for p.page != 0 && len(rows) > want {
		// лишние ряды убираем ПОСЛЕДНИМИ содержательными (перед нижним)
		rows = append(rows[:len(rows)-1], rows[len(rows):]...)
		rows = rows[:len(rows)-1]
	}
	heights := make([]float32, len(rows))
	for i := range heights {
		if i == 0 {
			heights[i] = topH
		} else {
			heights[i] = rowH
		}
	}
	p.setRows(rows, heights)
	p.done()
}

// done сообщает наружу, что панель перестроена (нужно вернуть фокус терминалу).
// Вызывается и при первичной сборке (SetLanguage/rebuild), когда цель
// фокуса может ещё не быть в канве: вызывающий обязан это учитывать
// (в cterm - гвард termAttached, баг 0168).
func (p *Panel) done() {
	if p.onDone != nil {
		p.onDone()
	}
}

// ctrlBackslash — клавиша Ctrl+\ (0x1C): «выход» из многих программ,
// quit в emacs/readline. Del сюда не дублируем — он в верхнем ряду (R38).
func (p *Panel) ctrlBackslash() *key {
	k := p.key(`Ctrl+\`, func() { p.sendRawInput([]byte{0x1c}) })
	k.col = p.palette.Cyan
	return k
}

// blankRow — пустой ряд той же высоты (выравнивание высоты страниц, R33).
func blankRow() fyne.CanvasObject {
	c := canvas.NewRectangle(color.Transparent)
	c.SetMinSize(fyne.NewSize(0, rowH))
	return container.New(&rowLayout{h: rowH}, c)
}

// setRows заменяет содержимое панели (root — фиксированный контейнер,
// чтобы рендерер не пересоздавался).
func (p *Panel) setRows(rows []fyne.CanvasObject, heights []float32) {
	p.rowCount = len(rows)
	p.root.RemoveAll()
	// keys=11 — типичное число клавиш в ряду: при keyScale высота ряда
	// = ширина/11*scale (клавиша почти квадратная при 1.0).
	p.root.Add(container.New(&stackLayout{heights: heights, keys: 11,
		baseW: p.baseWidth(), panel: p}, rows...))
	p.root.Refresh()
}

// syncAll обновляет надписи и заливки НА МЕСТЕ (без пересборки панели):
// иначе тап по клавише уничтожал бы её же вместе с вспышкой нажатия.
func (p *Panel) syncAll() {
	for _, lk := range p.letters {
		want := p.labelOfKey(lk)
		if lk.k.label != want {
			lk.k.label = want
			lk.k.Refresh()
		}
	}
	for _, m := range p.modKeys {
		f := fillOf(*m.st)
		if m.k.fill != f {
			m.k.fill = f
			m.k.Refresh()
		}
	}
	if p.symKey != nil {
		f := fillOf(p.sym)
		if p.symKey.fill != f {
			p.symKey.fill = f
			p.symKey.Refresh()
		}
	}
}

// limitKeys обрезает список клавиш до n (место под Shift на слое Fn).
func limitKeys(keys []fyne.CanvasObject, n int) []fyne.CanvasObject {
	if n < 0 {
		n = 0
	}
	if len(keys) > n {
		return keys[:n]
	}
	return keys
}

// buildCollapsed — свёрнутая клавиатура в один ряд (R9). Ряд задаётся
// данными конкретного языка (rows.collapsed); fallback — если layouts нет.
func (p *Panel) buildCollapsed() {
	p.letters = p.letters[:0]
	p.modKeys = p.modKeys[:0]
	p.symKey, p.spaceKey = nil, nil

	var row []fyne.CanvasObject
	if len(p.layouts) > 0 && p.cur >= 0 && p.cur < len(p.layouts) &&
		len(p.layouts[p.cur].Collapsed) > 0 {
		row = p.specKeys(p.layouts[p.cur].Collapsed)
	} else {
		text := "▴ Esc Tab Space:stretch ← ↑ ↓ → ^C Enter:1.5"
		if p.ru {
			text = "▴ Esc Tab Space:stretch ← ↑ ↓ → ^C Ввод:1.5"
		}
		if specs, err := parseRows(text, true); err == nil {
			row = p.specKeys(specs)
		}
	}
	p.setRows([]fyne.CanvasObject{
		container.New(&rowLayout{weights: weightOf(row), h: rowH, baseCols: p.baseCols()}, row...),
	}, []float32{rowH})
	p.done()
}

// ---------------------------------------------------------------- состояние

// blendColor — смешать фон клавиши с акцентом группы (лёгкая тонировка, R13).
// relativeLuminance — относительная яркость sRGB (WCAG).
func relativeLuminance(c color.Color) float64 {
	n := color.NRGBAModel.Convert(c).(color.NRGBA)
	lin := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(n.R) + 0.7152*lin(n.G) + 0.0722*lin(n.B)
}

// contrastRatio — контраст двух цветов по WCAG (1..21).
func contrastRatio(a, b color.Color) float64 {
	la, lb := relativeLuminance(a), relativeLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// readableFG выбирает надпись, читаемую на фоне: сначала preferred, если
// контраст >= 3:1 (WCAG AA для крупного текста), иначе чёрный/белый.
func readableFG(bg, preferred color.Color) color.Color {
	if contrastRatio(preferred, bg) >= minContrast {
		return preferred
	}
	white := color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}
	black := color.NRGBA{R: 0, G: 0, B: 0, A: 0xFF}
	if contrastRatio(white, bg) >= contrastRatio(black, bg) {
		return white
	}
	return black
}

func blendColor(base, accent color.Color, k float64) color.Color {
	b := color.NRGBAModel.Convert(base).(color.NRGBA)
	a := color.NRGBAModel.Convert(accent).(color.NRGBA)
	mix := func(x, y uint8) uint8 { return uint8(float64(x)*(1-k) + float64(y)*k) }
	return color.NRGBA{R: mix(b.R, a.R), G: mix(b.G, a.G), B: mix(b.B, a.B), A: 0xff}
}

// Параметры вспышки при нажатии (R12). FYNEOSK_ANIM=0 (историческое
// CTERM_ANIM=0) выключает анимацию, FYNEOSK_ANIM_MS - длительность.
var (
	animOn  = envBool("ANIM", true)
	animDur = time.Duration(envF("ANIM_MS", 90)) * time.Millisecond
)

// envBool читает булеву переменную: FYNEOSK_<name>, затем CTERM_<name>.
func envBool(name string, def bool) bool {
	for _, key := range []string{"FYNEOSK_" + name, "CTERM_" + name} {
		switch os.Getenv(key) {
		case "0", "false", "no":
			return false
		case "1", "true", "yes":
			return true
		}
	}
	return def
}

// colorKB/colorFG - цвета клавиши с учётом палитры панели.
func (k *key) colorKB() color.Color { return paletteOr(k.pal).KeyBG }
func (k *key) colorFG() color.Color { return paletteOr(k.pal).KeyFG }

// drawFoldIcon не зависит от наличия треугольников в шрифте Wine.
func drawFoldIcon(w, h int, fg color.Color, up bool) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	const divisor = 3
	half := min(w/divisor, h/2)
	for i := 0; i < half; i++ {
		y := (h-half)/2 + i
		if !up {
			y = h - 1 - y
		}
		for x := w/2 - i; x <= w/2+i; x++ {
			img.Set(x, y, fg)
		}
	}
	return img
}

// drawBackspaceIcon рисует иконку backspace (как в Android): пятиугольник
// со стрелкой влево и крестиком внутри. Векторно — чтобы не зависеть от
// наличия глифа ⌫ (U+232B) в шрифте темы.
func drawBackspaceIcon(w, h int, fg color.Color) image.Image {
	if w < 8 || h < 6 {
		w, h = 8, 6
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	c := color.NRGBAModel.Convert(fg).(color.NRGBA)
	px := func(x, y int) {
		if x >= 0 && y >= 0 && x < w && y < h {
			img.SetRGBA(x, y, color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A})
		}
	}
	line := func(x0, y0, x1, y1, th int) {
		dx, dy := absi(x1-x0), absi(y1-y0)
		sx, sy := 1, 1
		if x0 > x1 {
			sx = -1
		}
		if y0 > y1 {
			sy = -1
		}
		err := dx - dy
		for {
			for ox := -th / 2; ox <= th/2; ox++ {
				for oy := -th / 2; oy <= th/2; oy++ {
					px(x0+ox, y0+oy)
				}
			}
			if x0 == x1 && y0 == y1 {
				return
			}
			e2 := 2 * err
			if e2 > -dy {
				err -= dy
				x0 += sx
			}
			if e2 < dx {
				err += dx
				y0 += sy
			}
		}
	}
	th := 2
	if h >= 24 {
		th = 3
	}
	x0, y0 := 1+th/2, 1+th/2
	x1, y1 := w-2-th/2, h-2-th/2
	yc := (y0 + y1) / 2
	ah := (x1 - x0) / 3 // выступ стрелки
	// Пятиугольник: острие слева, прямоугольный корпус справа.
	line(x0, yc, x0+ah, y0, th)
	line(x0+ah, y0, x1, y0, th)
	line(x1, y0, x1, y1, th)
	line(x1, y1, x0+ah, y1, th)
	line(x0+ah, y1, x0, yc, th)
	// Крестик в корпусе.
	cx := (x0 + ah + x1) / 2
	cr := (y1 - y0) / 3
	line(cx-cr, yc-cr, cx+cr, yc+cr, th)
	line(cx+cr, yc-cr, cx-cr, yc+cr, th)
	return img
}

func absi(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// EOF: "panel.go"
