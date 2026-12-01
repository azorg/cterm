// File: "snap_test.go"

//go:build gui

package main

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/azorg/cterm"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// testSnapWindow создаёт окно тестового драйвера нужного размера.
func testSnapWindow(t *testing.T, size fyne.Size) fyne.Window {
	t.Helper()
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("snap")
	win.Resize(size)
	t.Cleanup(win.Close)
	return win
}

// Test_ContentGrid - сетка считается по КОНТЕНТУ (окно минус панель) и не
// бывает нулевой (SPEC W11).
func Test_ContentGrid(t *testing.T) {
	cell := fyne.NewSize(9, 20)
	require.Equal(t, [2]int{80, 25},
		gridOf(contentGrid(fyne.NewSize(720, 500), cell, fyne.Size{})))
	// Панель вкладок занимает 40 px: в те же 500 px влезает меньше строк.
	require.Equal(t, [2]int{80, 23},
		gridOf(contentGrid(fyne.NewSize(720, 500), cell,
			fyne.NewSize(0, 40))))
	// Окно меньше клетки - минимум 1x1, а не 0.
	require.Equal(t, [2]int{1, 1},
		gridOf(contentGrid(fyne.NewSize(3, 5), cell,
			fyne.NewSize(0, 40))))
}

// gridOf превращает результат contentGrid/Grid в пару для require.Equal.
func gridOf(cols, rows int) [2]int { return [2]int{cols, rows} }

// Test_GridWindow - размер окна под сетку: клетки плюс панель.
func Test_GridWindow(t *testing.T) {
	cell := fyne.NewSize(9, 20)
	require.Equal(t, fyne.NewSize(720, 500),
		gridWindow(cell, 80, 25, fyne.Size{}))
	require.Equal(t, fyne.NewSize(720, 540),
		gridWindow(cell, 80, 25, fyne.NewSize(0, 40)))
	require.Equal(t, fyne.NewSize(9, 20),
		gridWindow(cell, 0, 0, fyne.Size{}), "минимум 1x1")
}

// Test_ResizeWindow_AddsOSKHeight - регресс планшета MVK-2020
// (2026.11.21): размер окна по сетке обязан прибавлять высоту встроенной
// клавиатуры, иначе Border отдаёт клавиатуре почти всё окно и терминалу
// остаётся одна строка.
func Test_ResizeWindow_AddsOSKHeight(t *testing.T) {
	win := testSnapWindow(t, fyne.NewSize(300, 200))
	term, err := vt.New(80, 25)
	require.NoError(t, err)
	w, err := fyneterm.NewTerminal(fyneterm.Config{Terminal: term})
	require.NoError(t, err)
	cw, ch := w.CellSize()
	if cw <= 0 || ch <= 0 {
		t.Skip("нет шрифта: клетка неизвестна")
	}

	old := oskExtraHeight
	t.Cleanup(func() { oskExtraHeight = old })

	cfg := &cterm.Config{}
	cfg.Window.Width, cfg.Window.Height = 80, 25

	oskExtraHeight = 0
	resizeWindow(win, cfg, w)
	require.Equal(t, fyne.NewSize(float32(80*float64(cw)), float32(25*float64(ch))),
		win.Canvas().Size(), "без --osk - ровно сетка")

	oskExtraHeight = 240
	resizeWindow(win, cfg, w)
	require.Equal(t, fyne.NewSize(float32(80*float64(cw)), float32(25*float64(ch))+240),
		win.Canvas().Size(), "высота клавиатуры прибавлена к сетке")
}

// Test_Snapper_Rounding - регресс SPEC W11: подгонка убирает полосы, но
// не теряет клетки; повторная подгонка ничего не меняет (идемпотентна).
//
// Меньше половины клетки - НЕ трогаем окно (баг XFCE4 snap: WM двигает
// окно на 2-10 px, и подгонка «дёргает» его). Поэтому 1003x703 при клетке
// 9x20 остаётся как есть (недобор 4x3 px), а окно с большим остатком
// подтягивается к сетке.
func Test_Snapper_Rounding(t *testing.T) {
	win := testSnapWindow(t, fyne.NewSize(1003, 703))
	var s snapper
	cell := fyne.NewSize(9, 20)

	s.Snap(win, cell, fyne.Size{})
	require.Equal(t, [2]int{111, 35}, s.grid(),
		"1003x703 -> 111x35 клеток")
	require.Equal(t, fyne.NewSize(1003, 703), win.Canvas().Size(),
		"остаток меньше половины клетки: окно не двигаем")

	s.Snap(win, cell, fyne.Size{})
	require.Equal(t, fyne.NewSize(1003, 703), win.Canvas().Size(),
		"повторная подгонка идемпотентна")
	require.Equal(t, [2]int{111, 35}, s.grid())

	// Остаток больше половины клетки (7x15 px при клетке 9x20): окно
	// подтягивается к 112x36 клеткам.
	big := testSnapWindow(t, fyne.NewSize(1015, 735))
	var s2 snapper
	s2.Snap(big, cell, fyne.Size{})
	require.Equal(t, [2]int{112, 36}, s2.grid())
	require.Equal(t, fyne.NewSize(1008, 720), big.Canvas().Size())
}

// Test_Snapper_BarDoesNotStealRows - утверждено 2026.11.21: появление
// панели вкладок НЕ двигает окно — терминал получает меньше строк;
// окно меняет только пользователь.
func Test_Snapper_BarDoesNotStealRows(t *testing.T) {
	cell := fyne.NewSize(9, 20)
	win := testSnapWindow(t, fyne.NewSize(720, 500))
	var s snapper

	s.Snap(win, cell, fyne.Size{})
	require.Equal(t, [2]int{80, 25}, s.grid())
	require.Equal(t, fyne.NewSize(720, 500), win.Canvas().Size())

	// Вторая вкладка: панель 40 px — окно ТО ЖЕ, строк 23.
	s.Snap(win, cell, fyne.NewSize(0, 40))
	require.Equal(t, [2]int{80, 23}, s.grid())
	require.Equal(t, fyne.NewSize(720, 500), win.Canvas().Size(),
		"окно не двигается при появлении панели")

	// Закрыли вторую вкладку: панели нет, снова 25 строк, окно то же.
	s.Snap(win, cell, fyne.Size{})
	require.Equal(t, [2]int{80, 25}, s.grid())
	require.Equal(t, fyne.NewSize(720, 500), win.Canvas().Size())
}

// Test_Snapper_UserResize - пользователь тянет край: сетка пересчитывается
// по новому размеру окна (SPEC W11), панель учитывается.
func Test_Snapper_UserResize(t *testing.T) {
	cell := fyne.NewSize(9, 20)
	bar := fyne.NewSize(0, 40)
	win := testSnapWindow(t, fyne.NewSize(720, 540))
	var s snapper

	s.Snap(win, cell, bar)
	require.Equal(t, [2]int{80, 25}, s.grid())

	// Пользователь увеличил окно на 2 клетки вправо и 1 вниз (с панелью).
	win.Resize(fyne.NewSize(738, 560))
	s.Snap(win, cell, bar)
	require.Equal(t, [2]int{82, 26}, s.grid())
	require.Equal(t, fyne.NewSize(738, 560), win.Canvas().Size())

	// Окно стало меньше панели - не паникуем, сетка минимум 1x1.
	win.Resize(fyne.NewSize(5, 10))
	s.Snap(win, cell, bar)
	require.Equal(t, [2]int{1, 1}, s.grid())
}

// Test_Snapper_RegressionOldAlgorithmShrinks - документирует механизм бага
// 0024: прежний алгоритм брал сетку из АКТИВНОЙ вкладки и добавлял панель.
// Если вкладка в этот момент была разложена в меньшее окно (панель только
// появилась, вкладка только что переключена), окно уменьшалось на высоту
// панели - и «ползло» при каждом переключении.
func Test_Snapper_RegressionOldAlgorithmShrinks(t *testing.T) {
	cell := fyne.NewSize(9, 20)
	bar := fyne.NewSize(0, 40)

	// Окно 720x540 (место под панель уже есть), но активная вкладка была
	// разложена в 720x500 и имеет 23 строки. Старая формула
	// «строки вкладки * клетка + панель» даёт 23*20+40 = 500: окно
	// уменьшается на высоту панели, хотя сетка окна - 25 строк.
	win := testSnapWindow(t, fyne.NewSize(720, 540))
	oldWant := gridWindow(cell, 80, 23, bar)
	require.True(t, oldWant.Height < win.Canvas().Size().Height,
		"старая формула уменьшает окно: %v -> %v",
		win.Canvas().Size(), oldWant)

	// Новое поведение: та же ситуация, но окно не двигается, а сетка
	// берётся из фактического размера окна (25 строк).
	var s snapper
	s.Snap(win, cell, bar)
	require.Equal(t, [2]int{80, 25}, s.grid())
	require.Equal(t, fyne.NewSize(720, 540), win.Canvas().Size())
}

// Test_Snapper_BarChangeKeepsWindow - утверждено 2026.11.21: появление/
// исчезновение панели вкладок НЕ меняет размер окна — уменьшается/
// увеличивается число строк терминала; окно меняет только пользователь.
func Test_Snapper_BarChangeKeepsWindow(t *testing.T) {
	cell := fyne.NewSize(9, 20)
	bar := fyne.NewSize(0, 36)
	win := testSnapWindow(t, fyne.NewSize(720, 500))
	var s snapper

	s.Snap(win, cell, fyne.Size{})
	require.Equal(t, [2]int{80, 25}, s.grid())

	// Панель появилась: окно ТО ЖЕ, строк стало меньше (23).
	s.Snap(win, cell, bar)
	require.Equal(t, fyne.NewSize(720, 500), win.Canvas().Size(),
		"панель не должна менять размер окна")
	require.Equal(t, [2]int{80, 23}, s.grid())

	// Панель исчезла: снова 25 строк, окно не двигается.
	s.Snap(win, cell, fyne.Size{})
	require.Equal(t, fyne.NewSize(720, 500), win.Canvas().Size())
	require.Equal(t, [2]int{80, 25}, s.grid())
}

// grid возвращает желаемую сетку (для require.Equal).
func (s *snapper) grid() [2]int { return [2]int{s.cols, s.rows} }

// Test_Snapper_CellChange - утверждённое правило 2026.11.21: смена
// размера шрифта НЕ меняет окно (ни в пикселях, ни в знаках): меняется
// только сетка (число строк/колонок) под текущую площадь. Раньше окно
// подгонялось под клетку и «схлопывалось» при уменьшении шрифта.
func Test_Snapper_CellChange(t *testing.T) {
	win := testSnapWindow(t, fyne.NewSize(720, 500))
	var s snapper

	s.Snap(win, fyne.NewSize(9, 20), fyne.Size{})
	require.Equal(t, [2]int{80, 25}, s.grid())
	require.Equal(t, fyne.NewSize(720, 500), win.Canvas().Size())

	// Шрифт крупнее (клетка 11x22): окно ТО ЖЕ, сетка меньше.
	s.Snap(win, fyne.NewSize(11, 22), fyne.Size{})
	require.Equal(t, [2]int{65, 22}, s.grid())
	require.Equal(t, fyne.NewSize(720, 500), win.Canvas().Size(),
		"размер окна не меняется при увеличении шрифта")

	// Шрифт мельче (клетка 8x16): окно ТО ЖЕ, сетка больше.
	s.Snap(win, fyne.NewSize(8, 16), fyne.Size{})
	require.Equal(t, [2]int{90, 31}, s.grid())
	require.Equal(t, fyne.NewSize(720, 500), win.Canvas().Size(),
		"размер окна не меняется при уменьшении шрифта")
}

// Test_Snapper_ExternalResizeKeepsGrid - регресс баг 0116 (BUGS.txt):
// после изменения размера окна ПОЛЬЗОВАТЕЛЕМ сетка считается по
// ФАКТИЧЕСКОМУ размеру, и окно выравнивается по НЕЙ (SPEC W11), а не по
// прежней сетке — иначе окно «прыгало» к старому размеру при следующем
// событии.
func Test_Snapper_ExternalResizeKeepsGrid(t *testing.T) {
	cell := fyne.NewSize(9, 20)
	win := testSnapWindow(t, fyne.NewSize(720, 500))
	var s snapper
	s.Snap(win, cell, fyne.Size{})
	require.Equal(t, [2]int{80, 25}, s.grid())

	// Пользователь растянул окно мышью (событие внешнего resize).
	win.Resize(fyne.NewSize(730, 575))
	s.Snap(win, cell, fyne.Size{})

	// Сетка пересчитана по ФАКТИЧЕСКОМУ размеру (81x28), окно выровнено
	// по ней (729x560), а не по прежней 80x25 (720x500).
	require.Equal(t, [2]int{81, 28}, s.grid())
	require.Equal(t, fyne.NewSize(729, 560), win.Canvas().Size(),
		"окно выровнено по сетке ФАКТИЧЕСКОГО размера, а не прежней")

	// Повторная подгонка окно уже не двигает.
	before := win.Canvas().Size()
	s.Snap(win, cell, fyne.Size{})
	require.Equal(t, before, win.Canvas().Size())
}

// Test_Snapper_NoOpWhenUnchanged - регресс баг 0116: если окно там, где
// его оставили (появление панели вкладок / переключение вкладки), подгонка
// НЕ меняет размер (SPEC W11b: размер меняет только пользователь).
func Test_Snapper_NoOpWhenUnchanged(t *testing.T) {
	cell := fyne.NewSize(9, 20)
	win := testSnapWindow(t, fyne.NewSize(720, 500))
	var s snapper
	s.Snap(win, cell, fyne.Size{})
	// Панель вкладок появилась: окно то же, строк меньше (23).
	s.Snap(win, cell, fyne.NewSize(0, 32))
	require.Equal(t, fyne.NewSize(720, 500), win.Canvas().Size())
	require.Equal(t, [2]int{80, 23}, s.grid())

	// Переключение вкладки/повторная подгонка — окно НЕ трогаем.
	for i := 0; i < 3; i++ {
		s.Snap(win, cell, fyne.NewSize(0, 32))
		require.Equal(t, fyne.NewSize(720, 500), win.Canvas().Size(),
			"подгонка не должна менять размер окна")
	}
}

// Test_Snapper_AdoptStoresBar - регресс баг 0116 (BUGS.txt: «создать
// плитку, вернуться к вкладкам, переключить вкладку — меняется размер
// окна»). При возврате из плиток во вкладки панель вкладок ещё не
// разложена (tabs.BarSize() == 0), сетка принимается через adopt. Если
// adopt не запоминает «место панели», то первая же подгонка с реальной
// панелью считает, что bar не менялся, берёт строки, посчитанные БЕЗ
// панели, и окно вырастает на её высоту.
func Test_Snapper_AdoptStoresBar(t *testing.T) {
	cell := fyne.NewSize(9, 20)
	bar := fyne.NewSize(0, 32)
	win := testSnapWindow(t, fyne.NewSize(900, 572))
	var s snapper

	// Панель видна: bar учтён, сетка 90x27 (572-32=540 -> 27 строк).
	s.Snap(win, cell, bar)
	require.Equal(t, fyne.NewSize(900, 572), win.Canvas().Size())
	cols, rows := s.Grid()
	require.Equal(t, [2]int{100, 27}, [2]int{cols, rows})

	// Ушли в плитки: панели нет, окно то же (adopt с bar=0).
	noBar := fyne.Size{}
	c2, r2 := contentGrid(win.Canvas().Size(), cell, noBar)
	s.adopt(c2, r2, win.Canvas().Size(), noBar)
	// Первая подгонка после возврата во вкладки (панель уже видна).
	s.Snap(win, cell, bar)
	require.Equal(t, fyne.NewSize(900, 572), win.Canvas().Size(),
		"окно не должно вырастать на высоту панели при смене режима")
	// Переключение вкладки — окно тоже не двигается.
	s.Snap(win, cell, bar)
	gc, gr := s.Grid()
	t.Logf("after 2nd snap: size=%v grid=%d,%d bar=%v want=%v", win.Canvas().Size(), gc, gr, s.bar, s.want)
	require.Equal(t, fyne.NewSize(900, 572), win.Canvas().Size(),
		"переключение вкладки не меняет размер окна (баг 0116)")
}

// Test_Snapper_AdoptKeepsWindow - регресс 2026.11.21: включение/скрытие
// экранной клавиатуры меняет сетку, но НЕ должно менять окно (режим
// вкладок). adopt запоминает сетку и гасит одну подгонку.
func Test_Snapper_AdoptKeepsWindow(t *testing.T) {
	win := testSnapWindow(t, fyne.NewSize(800, 600))
	var s snapper
	cell := fyne.NewSize(10, 19)
	bar := fyne.Size{Width: 0, Height: 268} // экранная клавиатура

	// Окно 600, «место клавиатуры» 268 => 17 строк (332 px) + остаток.
	cols, rows := contentGrid(win.Canvas().Size(), cell, bar)
	s.adopt(cols, rows, win.Canvas().Size(), bar)
	s.Snap(win, cell, bar)
	require.Equal(t, fyne.NewSize(800, 600), win.Canvas().Size(),
		"adopt + Snap не должны менять окно")
	require.Equal(t, [2]int{cols, rows}, s.grid())
}

// Test_WindowSizeForGrid_OSK - регресс 2026.11.21: размер окна под сетку
// обязан включать высоту встроенной клавиатуры, иначе после fullscreen
// окно теряло её за каждый переход.
func Test_WindowSizeForGrid_OSK(t *testing.T) {
	term, err := vt.New(80, 25)
	require.NoError(t, err)
	w, err := fyneterm.NewTerminal(fyneterm.Config{Terminal: term})
	require.NoError(t, err)
	base := windowSizeForGrid(w, nil, 80, 25)

	old := oskExtraHeight
	t.Cleanup(func() { oskExtraHeight = old })

	oskExtraHeight = 0
	require.Equal(t, base, windowSizeForGrid(w, nil, 80, 25))
	oskExtraHeight = 268
	with := windowSizeForGrid(w, nil, 80, 25)
	require.Equal(t, base.Height+268, with.Height,
		"высота клавиатуры не вошла в размер окна")
	require.Equal(t, base.Width, with.Width)
}

// Test_AdoptLayout_KeyboardChangeKeepsWindow - регресс 2026.11.24 (баг
// 0167): изменение размера клавиатуры/масштаба UI меняет сетку и «место
// панели», но НЕ размер окна. adoptLayout фиксирует сетку под новый bar/
// клетку; следующая Snap не трогает окно.
func Test_AdoptLayout_KeyboardChangeKeepsWindow(t *testing.T) {
	win := testSnapWindow(t, fyne.NewSize(1000, 838))
	cell := fyne.NewSize(10, 19)
	var s snapper

	// Клавиатура показана: setOSK зовёт adoptLayout уже с НОВЫМ bar.
	adoptLayout(&s, win, cell, fyne.NewSize(0, 300))
	require.Equal(t, fyne.NewSize(1000, 838), win.Canvas().Size())
	s.Snap(win, cell, fyne.NewSize(0, 300))
	require.Equal(t, fyne.NewSize(1000, 838), win.Canvas().Size(),
		"показ клавиатуры не меняет окно")
	require.Equal(t, [2]int{100, 28}, s.grid())

	// Масштаб UI/высота клавиш: другая клетка и bar; окно то же.
	adoptLayout(&s, win, fyne.NewSize(15, 30), fyne.NewSize(0, 300))
	s.Snap(win, fyne.NewSize(15, 30), fyne.NewSize(0, 300))
	require.Equal(t, fyne.NewSize(1000, 838), win.Canvas().Size(),
		"смена клетки и клавиатуры не меняет окно")
	require.Equal(t, [2]int{66, 17}, s.grid())
}

// Test_Snapper_FirstSnapWithoutAdoptWouldResize - документирует механизм
// бага 0167: если раскладка изменилась ДО первой Snap (или без adopt), то
// первая Snap считает окно «внешним», выравнивает его по новой сетке и
// окно прыгает на несколько пикселей. Поэтому все пути раскладки обязаны
// звать adoptLayout.
func Test_Snapper_FirstSnapWithoutAdoptWouldResize(t *testing.T) {
	win := testSnapWindow(t, fyne.NewSize(1000, 850))
	cell := fyne.NewSize(10, 19)
	var s snapper
	// Без adopt: первая Snap с клавиатурой 300 подтягивает окно к сетке
	// (остаток 18 px больше половины клетки).
	s.Snap(win, cell, fyne.NewSize(0, 300))
	require.Equal(t, [2]int{100, 28}, s.grid())
	require.Equal(t, fyne.NewSize(1000, 832), win.Canvas().Size(),
		"без adopt окно «прыгает» - именно этого не должно быть")

	// С adoptLayout (как в setOSK/stepOSKKeys/applyUIScaleWith) окно
	// остаётся прежним.
	win2 := testSnapWindow(t, fyne.NewSize(1000, 850))
	var s2 snapper
	adoptLayout(&s2, win2, cell, fyne.NewSize(0, 300))
	s2.Snap(win2, cell, fyne.NewSize(0, 300))
	require.Equal(t, fyne.NewSize(1000, 850), win2.Canvas().Size())
}

// Test_AdoptLayout_NilSafe - adoptLayout не паникует без окна/клетки.
func Test_AdoptLayout_NilSafe(t *testing.T) {
	var s snapper
	adoptLayout(&s, nil, fyne.NewSize(10, 19), fyne.Size{})
	adoptLayout(nil, testSnapWindow(t, fyne.NewSize(100, 100)),
		fyne.NewSize(10, 19), fyne.Size{})
	adoptLayout(&s, testSnapWindow(t, fyne.NewSize(100, 100)),
		fyne.Size{}, fyne.Size{})
}

// Test_Snapper_LockedKeepsRestoredWindow - восстановленный/явно заданный
// размер окна не «подтягивается» под клетки (SPEC W11d): иначе с --osk
// окно теряло до клетки или высоту клавиатуры при первом кадре.
func Test_Snapper_LockedKeepsRestoredWindow(t *testing.T) {
	win := testSnapWindow(t, fyne.NewSize(1000, 850))
	cell := fyne.NewSize(10, 19)
	var s snapper
	s.locked = true
	s.Snap(win, cell, fyne.NewSize(0, 300))
	require.Equal(t, fyne.NewSize(1000, 850), win.Canvas().Size(),
		"заданный размер окна не выравнивается")
	require.Equal(t, [2]int{100, 28}, s.grid())
}

// EOF: "snap_test.go"
