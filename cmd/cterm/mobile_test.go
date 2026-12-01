// File: "mobile_test.go"

//go:build gui

package main

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"github.com/azorg/cterm"
	"github.com/azorg/cterm/pkg/fyneosk"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// Test_MobileDims - размеры окна под ориентацию: портрет - узкая сторона
// по ширине, альбом - наоборот; auto выбирает по форме экрана.
func Test_MobileDims(t *testing.T) {
	screen := fyne.NewSize(1200, 1920)
	require.Equal(t, "portrait", mobileOrient(screen, "auto"))
	require.Equal(t, fyne.NewSize(1200, 1920),
		mobileDims(screen, "portrait"))

	wide := fyne.NewSize(1920, 1200)
	require.Equal(t, "landscape", mobileOrient(wide, "auto"))
	require.Equal(t, fyne.NewSize(1920, 1200),
		mobileDims(wide, "landscape"))

	// Принудительная ориентация важнее формы экрана.
	require.Equal(t, "landscape", mobileOrient(screen, "landscape"))
	require.Equal(t, fyne.NewSize(1920, 1200),
		mobileDims(screen, "landscape"))
	require.Equal(t, "portrait", mobileOrient(wide, "portrait"))
	require.Equal(t, fyne.NewSize(1200, 1920),
		mobileDims(wide, "portrait"))

	// Экран неизвестен - размер не выдумываем.
	require.Equal(t, fyne.NewSize(0, 0),
		mobileDims(fyne.NewSize(0, 0), "portrait"))
}

// Test_ToggleMobileOrient - поворот меняет ориентацию на противоположную.
func Test_ToggleMobileOrient(t *testing.T) {
	require.Equal(t, "landscape", toggleMobileOrient("portrait"))
	require.Equal(t, "portrait", toggleMobileOrient("landscape"))
}

// Test_MobileFitScale - автоподбор масштаба (U-57): в портрете 80 колонок
// или чуть больше, строк не меньше mobileMinRows, явный масштаб не
// ломается границами диапазона.
func Test_MobileFitScale(t *testing.T) {
	// Клетка DejaVu Sans Mono при кегле 12 (NS220, замер по журналу
	// устройства: 150 колонок на 1200 px).
	cell := fyne.NewSize(8, 19.6)
	screen := fyne.NewSize(1200, 1920)

	s := mobileFitScale(screen, cell, mobileTargetCols, mobileMinRows, 1)
	cols := int(1200 / (8 * float32(s)))
	require.True(t, cols >= mobileTargetCols,
		"колонок не меньше целевого: %d", cols)
	require.True(t, cols <= mobileTargetCols+2,
		"и не сильно больше: %d", cols)
	rows := int(1920 / (19.6 * float32(s)))
	require.True(t, rows >= mobileMinRows, "строк достаточно: %d", rows)

	// Телефон 800x1280: тоже >= 80 колонок.
	small := fyne.NewSize(800, 1280)
	s2 := mobileFitScale(small, cell, mobileTargetCols, mobileMinRows, 1)
	require.True(t, int(800/(8*float32(s2))) >= mobileTargetCols)

	// Альбом: ширина портрета - короткая сторона, значит колонок в
	// альбоме ещё больше, но масштаб тот же.
	wide := fyne.NewSize(1920, 1200)
	s3 := mobileFitScale(wide, cell, mobileTargetCols, mobileMinRows, 1)
	require.Equal(t, s, s3, "масштаб считается по короткой стороне")

	// Некорректные входы: масштаб не трогаем (fail-closed).
	require.Equal(t, float64(1.5), mobileFitScale(fyne.NewSize(0, 0), cell,
		mobileTargetCols, mobileMinRows, 1.5))
	require.Equal(t, float64(1.5), mobileFitScale(screen,
		fyne.NewSize(0, 0), mobileTargetCols, mobileMinRows, 1.5))
	require.Equal(t, float64(1.5), mobileFitScale(screen, cell, 0,
		mobileMinRows, 1.5))

	// Пределы: гигантский экран и крошечный.
	require.True(t, mobileFitScale(fyne.NewSize(100000, 100000),
		fyne.NewSize(1, 1), mobileTargetCols, mobileMinRows, 1) <= uiScaleMax)
	require.True(t, mobileFitScale(fyne.NewSize(10, 10), cell,
		mobileTargetCols, mobileMinRows, 1) >= uiScaleMin)
}

// Test_MenuTouchPadding - U-58: в мобильном режиме внутренний отступ
// элементов (а значит, и высота строк меню) вдвое больше десктопного;
// после выключения режима возвращается прежний.
func Test_MenuTouchPadding(t *testing.T) {
	th := newTerminalTheme(vt.DefaultTheme())
	t.Cleanup(func() { touchMenu.Store(false) })

	touchMenu.Store(false)
	desktop := th.Size(theme.SizeNameInnerPadding)
	require.Equal(t, float32(menuInnerPadding), desktop)

	touchMenu.Store(true)
	touch := th.Size(theme.SizeNameInnerPadding)
	require.Equal(t, float32(menuInnerPaddingTouch), touch)
	require.True(t, touch >= 2*desktop,
		"строка меню вдвое выше десктопной: %v vs %v", touch, desktop)

	// Остальные размеры темы не подменяются.
	require.Equal(t, th.Theme.Size(theme.SizeNamePadding),
		th.Size(theme.SizeNamePadding))
}

// Test_MobileOSKKeyScale - U-59: клавиатура по умолчанию чуть ниже
// квадрата (меньше высоты экрана), но выше нормы тач-цели: при 11
// клавишах на 1200 px высота клавиши ~82 px (>= 48 dp).
func Test_MobileOSKKeyScale(t *testing.T) {
	require.True(t, mobileOSKKeyScale < 1.0 && mobileOSKKeyScale >= 0.75,
		"чуть ниже квадрата: %v", mobileOSKKeyScale)
	// 1200 px / 11 клавиш * 0.85 = 92.7 px; на 10" планшете (~236 dpi)
	// это ~63 dp - выше 48 dp.
	keyPx := 1200.0 / 11 * mobileOSKKeyScale
	require.True(t, keyPx >= 48*236/160, "тач-цель: %.1f px", keyPx)
}

// Test_OSKDefaultKeyScale - умолчание высоты клавиш зависит от режима:
// мобильный - mobileOSKKeyScale (0.85), десктоп - авто (0). Сброс обязан
// возвращать именно это, а не безусловное авто: на планшете авто = rowH
// 110 px (баг 0171).
func Test_OSKDefaultKeyScale(t *testing.T) {
	require.Equal(t, float32(mobileOSKKeyScale), oskDefaultKeyScale(true))
	require.Equal(t, float32(0), oskDefaultKeyScale(false))
}

// Test_OSKReset_MobileUsesDefault - регресс бага 0171: на планшете
// (--mobile-fullscreen, rowH=110) сброс клавиш через «авто» (0) давал
// высоту 110 px, заметно больше обычной 0.85*ширина. resetOSKKeyScale
// должен вернуть 0.85; десктопный сброс - по-прежнему авто (0).
func Test_OSKReset_MobileUsesDefault(t *testing.T) {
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
	p.Resize(fyne.NewSize(1188, 700))
	p.SetKeyScale(0)
	autoH := p.MinSize().Height

	resetOSKKeyScale(p, true)
	require.Equal(t, float32(mobileOSKKeyScale), fyneosk.KeyScale(),
		"мобильный сброс - mobileOSKKeyScale")
	mobileH := p.MinSize().Height
	require.True(t, mobileH < autoH,
		"сброс не должен возвращать авто-rowH 110: auto=%.0f mobile=%.0f",
		autoH, mobileH)

	resetOSKKeyScale(p, false)
	require.Equal(t, float32(0), fyneosk.KeyScale(),
		"десктопный сброс - авто")
}

// Test_WantsDesktopDefaultSize - первый запуск на десктопе: окно 800x600.
// Главнее: мобильный/полноэкранный режимы, --maximize, -g, состояние окна
// и явный window.width/height в конфигурации.
func Test_WantsDesktopDefaultSize(t *testing.T) {
	newState := func() *cterm.App {
		// Конфигурация по умолчанию, без чтения файлов и состояния.
		return &cterm.App{Config: cterm.DefaultConfig()}
	}

	st := newState()
	require.True(t, wantsDesktopDefaultSize(&st.Config, st, false),
		"первый запуск десктопа - 800x600")

	// Полный экран (флаг/конфиг) и разворот - размер задаёт WM.
	c := st.Config
	c.Window.FullScreen = true
	require.False(t, wantsDesktopDefaultSize(&c, st, false))
	c = st.Config
	c.Window.Maximize = true
	require.False(t, wantsDesktopDefaultSize(&c, st, false))

	// --osk-fullscreen и планшетное представление — свои пути.
	require.False(t, wantsDesktopDefaultSize(&st.Config, st, true))
	c = st.Config
	c.Mobile = true
	c.MobileFullScreen = true
	require.False(t, wantsDesktopDefaultSize(&c, st, false))

	// Оконный --mobile на десктопе: те же 800x600 и 80x25.
	c = st.Config
	c.Mobile = true
	require.True(t, wantsDesktopDefaultSize(&c, st, false),
		"--mobile без --mobile-fullscreen — окно 800x600")

	// Состояние окна есть - размер оттуда.
	withState := newState()
	withState.StateFound = true
	require.False(t, wantsDesktopDefaultSize(&withState.Config, withState,
		false))

	// Явный размер в конфигурации (не умолчание 80x25).
	custom := newState()
	custom.Config.Window.Width = 132
	require.False(t, wantsDesktopDefaultSize(&custom.Config, custom, false))
}

// Test_MobileAutoScaleAllowed - автоподбор масштаба только для
// планшетного представления (--mobile-fullscreen) и только когда масштаб
// не задан явно; оконный --mobile на десктопе кегль не меняет.
func Test_MobileAutoScaleAllowed(t *testing.T) {
	require.False(t, mobileAutoScaleAllowed(false, false, false, false),
		"десктоп")
	require.False(t, mobileAutoScaleAllowed(true, false, false, false),
		"оконный --mobile на десктопе")
	require.True(t, mobileAutoScaleAllowed(true, true, false, false),
		"планшетное представление")
	require.False(t, mobileAutoScaleAllowed(true, true, true, false),
		"явный --ui-scale")
	require.False(t, mobileAutoScaleAllowed(true, true, false, true),
		"явный CTERM_UI_SCALE")
}

// Test_DefaultSizeForScale - канонические 800x600: при масштабе канвы
// (DPI/масштаб ОС) логический размер и масштаб UI делятся на него, поэтому
// физическое окно остаётся 800x600 (а не 1120x840 при 1.4), сетка - 80x25.
func Test_DefaultSizeForScale(t *testing.T) {
	size, ui := defaultSizeForScale(1)
	require.Equal(t, fyne.NewSize(800, 600), size)
	require.Equal(t, float64(1), ui)

	near := func(want, got float64) bool {
		d := want - got
		if d < 0 {
			d = -d
		}
		return d < 0.01
	}
	for _, s0 := range []float64{1.25, 1.375, 1.5, 2} {
		size, ui := defaultSizeForScale(s0)
		require.True(t, near(800, float64(size.Width)*s0),
			"физическая ширина 800 при масштабе %v: %v", s0,
			float64(size.Width)*s0)
		require.True(t, near(600, float64(size.Height)*s0),
			"физическая высота 600 при масштабе %v", s0)
		require.True(t, near(1/s0, ui), "масштаб UI компенсирует DPI")
		// Клетка при масштабе UI 1/s0 остаётся 10x24 физических px.
		require.True(t, near(10, 10*ui*s0))
		require.True(t, near(24, 24*ui*s0))
	}

	// Некорректный масштаб - канонический размер без компенсации.
	size, ui = defaultSizeForScale(0)
	require.Equal(t, fyne.NewSize(800, 600), size)
	require.Equal(t, float64(1), ui)
}

// Test_BottomPinnedPosition - регресс бага 0133: окно с клавиатурой
// прижимается к НИЖНЕМУ краю экрана в ОДНИХ единицах (физические пиксели).
// Раньше логический размер умножался на масштаб поверх вычитания из
// физического экрана, и при масштабе ≠1 окно уезжало за край.
func Test_BottomPinnedPosition(t *testing.T) {
	screen := fyne.NewSize(1600, 1000)

	// Масштаб 1: окно 800x600 внизу по центру.
	x, y := bottomPinnedPosition(screen, fyne.NewSize(800, 600), 1)
	require.Equal(t, 400, x)
	require.Equal(t, 400, y)

	// Масштаб 1.4: логическое окно 571x428 -> физическое 800x600.
	x, y = bottomPinnedPosition(screen, fyne.NewSize(571, 428), 1.4)
	require.Equal(t, 400, x, "по центру по горизонтали")
	require.Equal(t, 400, y, "низ окна на низу экрана")

	// Окно выше экрана - не уводим за пределы (баг «улетает»).
	x, y = bottomPinnedPosition(screen, fyne.NewSize(800, 1100), 1)
	require.Equal(t, 0, y, "окно выше экрана - верхний край")
	x, y = bottomPinnedPosition(screen, fyne.NewSize(1200, 200), 1.4)
	require.Equal(t, 0, x, "окно шире экрана - левый край")

	// Некорректный масштаб трактуется как 1.
	x, y = bottomPinnedPosition(screen, fyne.NewSize(800, 600), 0)
	require.Equal(t, 400, x)
	require.Equal(t, 400, y)
}

// Test_ApplyDefaultSizeFix - регресс бага 0136: компенсация DPI должна
// быть ИДЕМПОТЕНТНОЙ и срабатывать, когда масштаб канвы стал известен
// позже (до первого кадра Fyne отдаёт Scale()==1). Проверяем на тестовом
// окне: при масштабе 1 попытка ничего не делает и сообщает «готово».
func Test_ApplyDefaultSizeFix(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("size")
	t.Cleanup(win.Close)
	win.Resize(fyne.NewSize(desktopDefaultWidth, desktopDefaultHeight))

	var setScale []float64
	uiSet := func(v float64) { setScale = append(setScale, v) }

	if !applyDefaultSizeFix(win, uiSet, false) {
		t.Fatal("при масштабе 1 попытки должны прекращаться")
	}
	if len(setScale) != 0 {
		t.Fatalf("масштаб 1: компенсация не нужна, а вызвана: %v", setScale)
	}
	// Явно заданный масштаб: компенсации нет даже при масштабе канвы.
	win.Resize(fyne.NewSize(800, 600))
	if !applyDefaultSizeFix(win, uiSet, true) {
		t.Fatal("при явном масштабе попытки должны прекращаться")
	}
	// nil-окно не паникует.
	if !applyDefaultSizeFix(nil, uiSet, false) {
		t.Fatal("nil-окно: попытки должны прекращаться")
	}
	if len(setScale) != 0 {
		t.Fatalf("лишние вызовы масштаба: %v", setScale)
	}
}

// Test_DetectedScale - расчёт масштаба экрана по DPI (как у Fyne: baseline
// 120 dpi, шаг 0.1): нужен ДО показа окна, иначе старт после --reset
// «маргает»: окно появляется раздутым и скачком уменьшается (баг 0136).
func Test_DetectedScale(t *testing.T) {
	cases := []struct {
		mm, px int
		want   float64
	}{
		{300, 1200, 1},   // 101.6 dpi -> 0.85 -> минимум 1
		{254, 1200, 1},   // 120 dpi -> 1.0
		{254, 1600, 1.3}, // 160 dpi -> 1.33 -> шаг 0.1
		{254, 1680, 1.4}, // 168 dpi -> 1.4
		{0, 1200, 1},     // нет физического размера
		{254, 0, 1},      // нет ширины
		{254, 100000, 1}, // мусорный DPI -> 1
	}
	for _, c := range cases {
		got := detectedScale(c.mm, c.px)
		require.True(t, got >= 1, "масштаб не меньше 1: %v", got)
		require.True(t, got <= 4, "масштаб в разумных пределах: %v", got)
		if c.want > 1 {
			require.Equal(t, c.want, got, "mm=%d px=%d", c.mm, c.px)
		}
	}
}

// Test_ShouldPinToBottom - регресс бага 0138: прижимаем окно к нижнему
// краю ТОЛЬКО в полноэкранных представлениях. В оконном --mobile/--osk
// позицию выбирает WM (иначе окно «прыгало» при открытии и уезжало за
// край при масштабе экрана).
func Test_ShouldPinToBottom(t *testing.T) {
	cfg := cterm.DefaultConfig()
	require.False(t, shouldPinToBottom(&cfg, false, false),
		"обычное окно - позицию ставит WM")
	cfg.OSK = true
	require.False(t, shouldPinToBottom(&cfg, false, false),
		"оконный --osk - без прижатия")
	require.True(t, shouldPinToBottom(&cfg, true, false),
		"--osk-fullscreen - прижимаем")
	cfg = cterm.DefaultConfig()
	cfg.OSK = true
	cfg.Mobile = true
	require.False(t, shouldPinToBottom(&cfg, false, false),
		"оконный --mobile - без прижатия")
	cfg.MobileFullScreen = true
	cfg.OSKFullScreen = true
	require.True(t, shouldPinToBottom(&cfg, false, false),
		"--mobile --mobile-fullscreen - прижимаем")
	require.False(t, shouldPinToBottom(&cfg, false, true),
		"позиция из состояния/флага главнее")
	cfg.Window.Maximize = true
	require.False(t, shouldPinToBottom(&cfg, false, false),
		"развёрнутое окно не трогаем")
	require.False(t, shouldPinToBottom(nil, true, false))
}

// EOF: "mobile_test.go"
