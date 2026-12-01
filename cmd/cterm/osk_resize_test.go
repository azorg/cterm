// File: "osk_resize_test.go"

//go:build gui

package main

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"github.com/azorg/cterm/pkg/fyneosk"
	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_OSK_ClampToHalfHeight - регресс бага 0173: сброс/рост клавиш не
// должен делать панель выше половины окна. На широком альбомном окне
// мобильное умолчание 0.85 даёт панель выше половины; oskClampScale
// возвращает меньший key-scale, и MinSize укладывается в предел.
func Test_OSK_ClampToHalfHeight(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	oldRow, oldTop := fyneosk.RowHeights()
	oldScale := fyneosk.KeyScale()
	t.Cleanup(func() {
		fyneosk.SetRowHeights(oldRow, oldTop)
		fyneosk.SetKeyScale(oldScale)
	})
	fyneosk.SetRowHeights(110, 110)

	p := fyneosk.New(fyneosk.Sink{})
	p.SetLanguage(fyneosk.Russian)
	p.Resize(fyne.NewSize(1920, 600))
	p.SetKeyScale(mobileOSKKeyScale)
	maxH := float32(300) // половина условного окна 1920x600
	require.True(t, p.MinSize().Height > maxH,
		"исходно 0.85 выше половины: %.0f > %.0f", p.MinSize().Height, maxH)

	lim := oskClampScale(p, fyneosk.KeyScale(), maxH)
	require.True(t, lim > 0 && lim < mobileOSKKeyScale,
		"clamp=%v, ждали меньше %v", lim, mobileOSKKeyScale)
	p.SetKeyScale(lim)
	require.True(t, p.MinSize().Height <= maxH+1,
		"после clamp панель должна уложиться в половину: %v > %v",
		p.MinSize().Height, maxH)
}

// Test_OSK_ResetClampedToHalf - регресс бага 0173: сброс клавиш на
// широком альбомном окне не должен оставлять панель выше половины экрана.
func Test_OSK_ResetClampedToHalf(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	oldRow, oldTop := fyneosk.RowHeights()
	oldScale := fyneosk.KeyScale()
	t.Cleanup(func() {
		fyneosk.SetRowHeights(oldRow, oldTop)
		fyneosk.SetKeyScale(oldScale)
	})
	fyneosk.SetRowHeights(110, 110)
	p := fyneosk.New(fyneosk.Sink{})
	p.SetLanguage(fyneosk.Russian)
	p.Resize(fyne.NewSize(1920, 600))
	maxH := float32(300)
	got := resetOSKKeyScaleClamped(p, true, maxH)
	require.True(t, got > 0 && got < mobileOSKKeyScale,
		"сброс ограничен половиной: %v", got)
	require.True(t, p.MinSize().Height <= maxH+1,
		"панель после сброса: %v > %v", p.MinSize().Height, maxH)
}

// Test_OSK_ResizeHandleDrag - ручка переводит ДВИЖЕНИЕ мыши в key-scale:
// вверх (дельта отрицательная) увеличивает, вниз уменьшает; курсор VResize.
func Test_OSK_ResizeHandleDrag(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	oldScale := fyneosk.KeyScale()
	t.Cleanup(func() { fyneosk.SetKeyScale(oldScale) })

	p := fyneosk.New(fyneosk.Sink{})
	p.SetLanguage(fyneosk.Russian)
	p.Resize(fyne.NewSize(1188, 600))
	p.SetKeyScale(0.85)

	var got float32
	h := newOSKResizeHandle(p, func(v float32) { got = v }, nil, nil)
	require.Equal(t, desktop.VResizeCursor, h.Cursor())

	time.Sleep(20 * time.Millisecond) // throttle ~60 Гц
	h.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(0, -20)})
	require.True(t, got > 0.85,
		"drag вверх должен увеличить key-scale: got=%v", got)

	got = 0
	time.Sleep(20 * time.Millisecond)
	h.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(0, 40)})
	require.True(t, got > 0 && got < 0.85,
		"drag вниз должен уменьшить key-scale: got=%v", got)
	h.DragEnd()
}

// Test_OSK_DragFromAutoKeepsScale - регресс бага 0192: в АВТО-режиме
// (KeyScale()==0) ручка брала стартовый масштаб как 0, и первое же
// движение мышью («уменьшить») отдавало в SetKeyScale отрицательное
// значение — клавиатура скачком схлопывалась в minKeyScale (0.2).
// Старт обязан быть эквивалентом текущей высоты ряда (как в StepKeyScale).
func Test_OSK_DragFromAutoKeepsScale(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	oldRow, oldTop := fyneosk.RowHeights()
	oldScale := fyneosk.KeyScale()
	t.Cleanup(func() {
		fyneosk.SetRowHeights(oldRow, oldTop)
		fyneosk.SetKeyScale(oldScale)
	})
	fyneosk.SetRowHeights(56, 44) // десктопное умолчание; авто ≈ 0.77
	fyneosk.SetKeyScale(0)        // авто

	p := fyneosk.New(fyneosk.Sink{})
	p.SetLanguage(fyneosk.Russian)
	p.Resize(fyne.NewSize(800, 600))
	auto := oskEffectiveScale(p)

	var got float32
	// Колбэк как в приложении: значение применяется к панели (там же
	// срабатывает minKeyScale), поэтому тест видит то же, что пользователь.
	h := newOSKResizeHandle(p, func(v float32) {
		p.SetKeyScale(v)
		got = fyneosk.KeyScale()
	}, nil, nil)
	h.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(0, 10)}) // вниз на 10 px
	require.True(t, got > 0.2001,
		"протяжка на 10 px из авто не должна уводить в минимум: auto=%v got=%v",
		auto, got)
	require.True(t, got > auto-0.05,
		"сдвиг на 10 px — небольшое уменьшение: auto=%v got=%v", auto, got)
	require.True(t, got < auto,
		"вниз — уменьшение относительно авто: auto=%v got=%v", auto, got)
	h.DragEnd()
}

// Test_OSK_DragUsesDeltaNotPosition - регресс бага 0192: смещение считается
// по ev.Dragged, а не по абсолютной ev.Position. При изменении высоты
// ручка уезжает вместе с панелью, Fyne компенсирует сдвиг объекта в
// Position — абсолютная координата искажается (клавиатура «дёргается»).
func Test_OSK_DragUsesDeltaNotPosition(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	oldRow, oldTop := fyneosk.RowHeights()
	oldScale := fyneosk.KeyScale()
	t.Cleanup(func() {
		fyneosk.SetRowHeights(oldRow, oldTop)
		fyneosk.SetKeyScale(oldScale)
	})
	fyneosk.SetRowHeights(56, 44)

	p := fyneosk.New(fyneosk.Sink{})
	p.SetLanguage(fyneosk.Russian)
	p.Resize(fyne.NewSize(800, 600))
	p.SetKeyScale(0.85)
	unit := oskScaleUnit(p)
	require.True(t, unit > 0, "единица масштаба должна вычисляться")

	var got float32
	h := newOSKResizeHandle(p, func(v float32) { got = v }, nil, nil)
	h.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{
		Position: fyne.NewPos(100, 300)}, Dragged: fyne.NewDelta(0, 10)})
	time.Sleep(20 * time.Millisecond)
	// Вторая позиция «скачет» на 260 px, как при переезде ручки вниз
	// после пересборки панели; дельта та же — 10 px.
	h.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{
		Position: fyne.NewPos(100, 40)}, Dragged: fyne.NewDelta(0, 10)})
	want := float32(0.85) - 20/unit
	diff := got - want
	if diff < 0 {
		diff = -diff
	}
	require.True(t, diff < 0.001,
		"масштаб должен считаться по сумме дельт: want=%v got=%v", want, got)
	h.DragEnd()
}

// Test_OSK_HalfHeightDegenerate - регресс бага 0193: до первого кадра
// канва отдаёт 0 или 1 px; «половина окна» в 0.5 px пределом высоты не
// является (иначе клавиатура схлопывается в minKeyScale).
func Test_OSK_HalfHeightDegenerate(t *testing.T) {
	for _, h := range []float32{0, 0.5, 1} {
		require.Equal(t, float32(0), oskHalfHeight(h),
			"высота окна %v px — размер ещё неизвестен", h)
	}
	require.Equal(t, float32(300), oskHalfHeight(600))
}

// Test_OSK_MobileDefaultSurvivesDegenerateStart - регресс бага 0193:
// старт в --mobile после --reset (файла osk.json нет, канва 1 px, ширина
// панели неизвестна) не должен схлопывать клавиатуру в минимум.
func Test_OSK_MobileDefaultSurvivesDegenerateStart(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	oldRow, oldTop := fyneosk.RowHeights()
	oldScale := fyneosk.KeyScale()
	t.Cleanup(func() {
		fyneosk.SetRowHeights(oldRow, oldTop)
		fyneosk.SetKeyScale(oldScale)
	})
	fyneosk.SetRowHeights(110, 110)
	fyneosk.SetKeyScale(0)

	p := fyneosk.New(fyneosk.Sink{})
	p.SetLanguage(fyneosk.Russian)
	p.SetKeyScale(mobileOSKKeyScale) // умолчание --mobile, ширина ещё 0

	if lim, ok := oskClampForWindow(p, oskHalfHeight(1), false); ok {
		t.Fatalf("предел по вырожденной высоте 1 px неприменим: lim=%v", lim)
	}
	require.Equal(t, float32(mobileOSKKeyScale), fyneosk.KeyScale())
	// Пока ширина панели неизвестна, MinSize не отражает key-scale —
	// предел половины окна тоже не считается.
	if lim, ok := oskClampForWindow(p, 300, false); ok {
		t.Fatalf("без известной ширины предел не считается: lim=%v", lim)
	}
	require.Equal(t, float32(mobileOSKKeyScale), fyneosk.KeyScale())

	// После первой раскладки (ширина известна) политика половины окна
	// работает как раньше.
	p.Resize(fyne.NewSize(1920, 600))
	if lim, ok := oskClampForWindow(p, 300, false); !ok || lim <= 0 {
		t.Fatalf("после раскладки предел должен применяться: lim=%v ok=%v",
			lim, ok)
	}
}

// Test_OSK_ResizeHandleCursor - полоса показывает вертикальный resize-
// курсор (как граница плитки).
func Test_OSK_ResizeHandleCursor(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	h := newOSKResizeHandle(nil, func(float32) {}, nil, nil)
	require.Equal(t, desktop.VResizeCursor, h.Cursor())
	require.Equal(t, oskResizeHandleHeight, h.MinSize().Height)
}

// Test_OSK_AutoClampOnWidthGrowth - регресс 2026.11.25: при горизонтальном
// расширении авто-высота клавиатуры могла стать больше половины окна.
// Авто-режим (keyScale=0) обязан уложиться в половину.
func Test_OSK_AutoClampOnWidthGrowth(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	oldRow, oldTop := fyneosk.RowHeights()
	oldScale := fyneosk.KeyScale()
	t.Cleanup(func() {
		fyneosk.SetRowHeights(oldRow, oldTop)
		fyneosk.SetKeyScale(oldScale)
	})
	fyneosk.SetRowHeights(110, 110)
	fyneosk.SetKeyScale(0)
	p := fyneosk.New(fyneosk.Sink{})
	p.SetLanguage(fyneosk.Russian)
	p.Resize(fyne.NewSize(1920, 600))
	maxH := float32(300)
	require.True(t, p.MinSize().Height > maxH,
		"авто-высота уже выше половины: %v", p.MinSize().Height)
	lim, ok := oskClampForWindow(p, maxH, false)
	require.True(t, ok, "авто-высота должна быть ограничена")
	p.SetKeyScale(lim)
	require.True(t, p.MinSize().Height <= maxH+1,
		"после clamp: %v > %v", p.MinSize().Height, maxH)
}

// Test_OSK_ManualNotClamped - ручной выбор пользователя (даже больше
// половины окна) не перетирается автоматическим клампом.
func Test_OSK_ManualNotClamped(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	oldRow, oldTop := fyneosk.RowHeights()
	oldScale := fyneosk.KeyScale()
	t.Cleanup(func() {
		fyneosk.SetRowHeights(oldRow, oldTop)
		fyneosk.SetKeyScale(oldScale)
	})
	fyneosk.SetRowHeights(110, 110)
	fyneosk.SetKeyScale(mobileOSKKeyScale)
	p := fyneosk.New(fyneosk.Sink{})
	p.Resize(fyne.NewSize(1920, 600))
	if lim, ok := oskClampForWindow(p, 300, true); ok {
		t.Fatalf("ручной масштаб перетёрт: lim=%v", lim)
	}
	require.Equal(t, float32(mobileOSKKeyScale), fyneosk.KeyScale())
}

// Test_OSK_ResizeHandleGapMinimal - регресс 2026.11.25: ручка не должна
// скрадывать строку терминала; 8 px были заметным зазором.
func Test_OSK_ResizeHandleGapMinimal(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	h := newOSKResizeHandle(nil, func(float32) {}, nil, nil)
	require.Equal(t, float32(4), h.MinSize().Height,
		"высота ручки OSK должна быть 4 px")
}

// Test_OSK_FitToWindowHeight - регресс 2026.11.25: если окно стало ниже
// клавиатуры, нижние ряды не должны уходить за край окна; клавиатура
// уменьшается до физически помещающейся высоты.
func Test_OSK_FitToWindowHeight(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	oldRow, oldTop := fyneosk.RowHeights()
	oldScale := fyneosk.KeyScale()
	t.Cleanup(func() {
		fyneosk.SetRowHeights(oldRow, oldTop)
		fyneosk.SetKeyScale(oldScale)
	})
	fyneosk.SetRowHeights(110, 110)
	p := fyneosk.New(fyneosk.Sink{})
	p.SetLanguage(fyneosk.Russian)
	p.Resize(fyne.NewSize(1200, 600))
	p.SetKeyScale(mobileOSKKeyScale)
	maxTotal := float32(250)
	require.True(t, p.MinSize().Height > maxTotal,
		"клавиатура должна быть выше окна: %v", p.MinSize().Height)
	lim, ok := oskFitScale(p, maxTotal)
	require.True(t, ok)
	p.SetKeyScale(lim)
	require.True(t, p.MinSize().Height <= maxTotal+1,
		"после fit: %v > %v", p.MinSize().Height, maxTotal)
}

// Test_OSK_FitIgnoresDegenerateHeight - на первом layout окно/слой ещё
// имеет высоту 1 px; fit не должен принимать это за реальное окно и
// сжимать клавиатуру до минимума (и сохранять минимум в osk.json).
func Test_OSK_FitIgnoresDegenerateHeight(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	p := fyneosk.New(fyneosk.Sink{})
	p.Resize(fyne.NewSize(1000, 600))
	p.SetKeyScale(0.4)
	if lim, ok := oskFitScale(p, 1); ok {
		t.Fatalf("fit по высоте 1 px не должен применяться: lim=%v", lim)
	}
	require.Equal(t, float32(0.4), fyneosk.KeyScale())
}

// Test_OSK_CollapsedHandleRespectsExpandedRows - регресс 2026.11.25:
// в СВЁРНУТОМ виде ручка/шаг не должны разрешать key-scale, при котором
// РАСКРЫТАЯ клавиатура (5/6 рядов) не влезает в окно.
func Test_OSK_CollapsedHandleRespectsExpandedRows(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	oldRow, oldTop := fyneosk.RowHeights()
	oldScale := fyneosk.KeyScale()
	t.Cleanup(func() {
		fyneosk.SetRowHeights(oldRow, oldTop)
		fyneosk.SetKeyScale(oldScale)
	})
	fyneosk.SetRowHeights(110, 110)
	p := fyneosk.New(fyneosk.Sink{})
	p.SetLanguage(fyneosk.Russian)
	p.Resize(fyne.NewSize(1188, 600))
	p.SetCollapsed(true)
	p.SetKeyScale(3.0) // свёрнутый вид: один ряд, «помещается»
	maxH := float32(600)
	lim, ok := oskFitScale(p, maxH)
	require.True(t, ok, "свёрнутый 3.0 должен быть ограничен")
	p.SetKeyScale(lim)
	p.SetCollapsed(false)
	require.True(t, p.MinSize().Height <= maxH+1,
		"раскрытая панель должна влезть: %.0f > %.0f", p.MinSize().Height, maxH)
}

// EOF: "osk_resize_test.go"
