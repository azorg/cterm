// File: "frame_test.go"

package fyneterm

import (
	"fmt"
	"image"
	"image/color"
	"io"
	"math"
	"os"
	"testing"
	"time"

	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

/*
Тесты инкрементального кадра (баг 0162 §8).

Главное свойство: инкрементальный кадр обязан давать ТУ ЖЕ картинку, что и
полный. Поэтому каждый тест сравнивает два кадра пиксель в пиксель:
последовательность инкрементальных обновлений и полную перерисовку в конце
(эмуляция включения frameValid=false). Если сравнение проходит, дефект
«пропущенной строки» невозможен ни при каком содержимом.
*/

// frameSize возвращает размер растра под сетку виджета (без масштаба).
func frameSize(t *testing.T, w *Terminal) (int, int) {
	t.Helper()
	cols, rows := w.GridSize()
	return int(math.Round(float64(cols) * w.cellW)),
		int(math.Round(float64(rows) * w.cellH))
}

// renderFrame рисует кадр текущим размером растра.
func renderFrame(t *testing.T, w *Terminal) *image.RGBA {
	t.Helper()
	fw, fh := frameSize(t, w)
	img, ok := w.drawFrame(fw, fh).(*image.RGBA)
	require.True(t, ok, "кадр должен быть *image.RGBA")
	return img
}

// showHintForTest показывает плашку размера БЕЗ горутины автоскрытия.
//
// Таймер плашки по истечении зовёт fyne.Do(Refresh), а тестовый драйвер
// Fyne исполняет замыкание в горутине ВЫЗЫВАЮЩЕГО (test/driver.go:53-56),
// поэтому пересборка кадра шла параллельно проверке и переиспользовала
// буфер кадра - ложные «НЕВЕРНЫЙ КАДР» и расхождения с полной
// перерисовкой (флейки CI, баг 0010). В приложении fyne.Do сериализован
// главным потоком, там гонки нет; тесты гасят плашку вручную.
func showHintForTest(t *testing.T, w *Terminal) {
	t.Helper()
	w.mu.Lock()
	w.hintTimer = true // признак «таймер идёт»: showHint не запустит горутину
	w.mu.Unlock()
	w.showResizeHint()
}

// requireFullRepaintMatches перерисовывает кадр ПОЛНОСТЬЮ и сравнивает с
// текущим (инкрементальным) изображением пиксель в пиксель.
func requireFullRepaintMatches(t *testing.T, w *Terminal, step string) {
	t.Helper()
	incremental := renderFrame(t, w)
	got := image.NewRGBA(incremental.Bounds())
	copy(got.Pix, incremental.Pix)

	// Полная перерисовка: тот же кадр, но без права на diff и накладки.
	w.frameValid = false
	w.saveBar = overlaySave{}
	w.savePane = overlaySave{}
	w.saveHint = overlaySave{}
	full := renderFrame(t, w)
	require.True(t, w.frameValid, "полный кадр должен снова включить diff")

	for y := full.Bounds().Min.Y; y < full.Bounds().Max.Y; y++ {
		for x := full.Bounds().Min.X; x < full.Bounds().Max.X; x++ {
			a, b := got.RGBAAt(x, y), full.RGBAAt(x, y)
			if a != b {
				t.Fatalf("%s: пиксель (%d,%d) инкрементального кадра %v != "+
					"полного %v", step, x, y, a, b)
			}
		}
	}
}

// Test_FrameCheck_ReportsMismatch - самопроверка кадра (CTERM_FRAME_CHECK)
// обязана ЗАМЕЧАТЬ расхождение: иначе диагностика «перерисовка неверна»
// молчала бы на реальном устройстве.
func Test_FrameCheck_ReportsMismatch(t *testing.T) {
	w, _ := newTestTerminal(t, 20, 6, DefaultConfig())
	_, err := w.term.Write([]byte("hello\r\n"))
	require.NoError(t, err)
	img := renderFrame(t, w)
	fw, fh := frameSize(t, w)
	g := w.frameGeom(fw, fh, 20, 6)

	// Портим кадр в одном пикселе - проверка должна это увидеть.
	img.SetRGBA(3, 3, color.RGBA{R: 0xff, A: 0xff})
	out := captureStderr(t, func() {
		w.checkFrame(img, g, w.collectOverlays(img, g), &w.cfg.Theme,
			false, -1, -1, w.cursorState(g))
	})
	require.Contains(t, out, "НЕВЕРНЫЙ КАДР")
	require.Contains(t, out, "1 пикселей")
}

// Test_FrameCheck_NoMismatchOnIncremental - самопроверка проходит на
// обычной последовательности кадров (инкрементальный путь верен).
func Test_FrameCheck_NoMismatchOnIncremental(t *testing.T) {
	w, _ := newTestTerminal(t, 20, 6, DefaultConfig())
	renderFrame(t, w)
	out := captureStderr(t, func() {
		for i := 0; i < 4; i++ {
			_, err := w.term.Write([]byte(fmt.Sprintf("строка %d\r\n", i)))
			require.NoError(t, err)
			renderFrame(t, w)
		}
		renderFrame(t, w) // кадр без изменений (курсор)
	})
	require.NotContains(t, out, "НЕВЕРНЫЙ КАДР")
}

// captureStderr перехватывает вывод в stderr на время вызова f.
func captureStderr(t *testing.T, f func()) string {
	t.Helper()
	old := os.Stderr
	r, wr, err := os.Pipe()
	require.NoError(t, err)
	os.Stderr = wr
	done := make(chan string, 1)
	go func() {
		b, _ := io.ReadAll(r)
		done <- string(b)
	}()
	f()
	os.Stderr = old
	_ = wr.Close()
	return <-done
}

// Test_FrameIncremental_MatchesFull - основной инвариант: любая
// последовательность изменений (ввод, прокрутка, выделение, тема,
// прозрачность, курсор) даёт тот же кадр, что и полная перерисовка.
func Test_FrameIncremental_MatchesFull(t *testing.T) {
	cfg := DefaultConfig()
	w, _ := newTestTerminal(t, 40, 10, cfg)
	renderFrame(t, w) // первый кадр - полный

	steps := []struct {
		name string
		do   func()
	}{
		{"вывод текста", func() {
			_, err := w.term.Write([]byte("Привет, cterm! 0123456789\r\n"))
			require.NoError(t, err)
		}},
		{"вторая строка", func() {
			_, err := w.term.Write([]byte("вторая строка вывода\r\n"))
			require.NoError(t, err)
		}},
		{"псевдографика", func() {
			_, err := w.term.Write([]byte("┌───┐\r\n│ x │\r\n└───┘\r\n"))
			require.NoError(t, err)
		}},
		{"широкие символы", func() {
			_, err := w.term.Write([]byte("漢字テスト\r\n"))
			require.NoError(t, err)
		}},
		{"атрибуты", func() {
			_, err := w.term.Write([]byte("\x1b[1;4;31mжирный\x1b[0m " +
				"\x1b[7mинверсия\x1b[0m\x1b[K\r\n"))
			require.NoError(t, err)
		}},
		{"прокрутка экрана", func() {
			for i := 0; i < 15; i++ {
				_, err := w.term.Write([]byte(fmt.Sprintf("строка %02d\r\n", i)))
				require.NoError(t, err)
			}
		}},
		{"курсор спрятан", func() {
			_, err := w.term.Write([]byte("\x1b[?25l"))
			require.NoError(t, err)
		}},
		{"курсор показан", func() {
			_, err := w.term.Write([]byte("\x1b[?25h"))
			require.NoError(t, err)
		}},
		{"очистка экрана", func() {
			_, err := w.term.Write([]byte("\x1b[2J\x1b[H"))
			require.NoError(t, err)
		}},
	}
	for _, st := range steps {
		st.do()
		requireFullRepaintMatches(t, w, st.name)
	}

	// Выделение меняет цвета всех клеток строки выделения - это ключ
	// кадра, значит полная перерисовка.
	w.sel.active, w.sel.start, w.sel.end = true, 0, 10
	requireFullRepaintMatches(t, w, "выделение")

	// Смена темы.
	th := w.term.Theme()
	th.Background = color.RGBA{R: 0x10, G: 0x20, B: 0x30, A: 0xff}
	th.Foreground = color.RGBA{R: 0xf0, G: 0xe0, B: 0xc0, A: 0xff}
	require.NoError(t, th.Build())
	w.cfg.Theme = th
	requireFullRepaintMatches(t, w, "тема")

	// Прозрачность и подложка (кэш фона пересобирается).
	w.cfg.Opacity = 0.7
	w.cfg.Wallpaper = testWallpaper(320, 200)
	requireFullRepaintMatches(t, w, "прозрачность")
}

// Test_FrameIncremental_OnlyDirtyRows - при изменении одной строки
// перерисовывается ровно она (плюс строка курсора): иначе выигрыша нет.
func Test_FrameIncremental_OnlyDirtyRows(t *testing.T) {
	w, _ := newTestTerminal(t, 40, 10, DefaultConfig())
	renderFrame(t, w)

	// Выводим текст в первой строке и возвращаем курсор: меняется
	// строка 0 (и курсор в ней же).
	_, err := w.term.Write([]byte("\x1b[H\x1b[2Kab"))
	require.NoError(t, err)
	fw, fh := frameSize(t, w)
	rows := w.dirtyRowsPath(t, fw, fh)
	require.Equal(t, []int{0}, rows, "перерисованы должны быть только строки 0")
}

// dirtyRowsPath - вспомогательный вызов dirtyRows так, как это делает
// drawFrame (снимок сетки уже сделан).
func (t *Terminal) dirtyRowsPath(tb testing.TB, w, h int) []int {
	tb.Helper()
	cells, extras, cols, rows := t.term.VisibleCells(t.scrollOff,
		t.frameCells, t.frameExtras)
	t.frameCells, t.frameExtras = cells, extras
	g := t.frameGeom(w, h, cols, rows)
	return t.dirtyRows(false, g, t.cursorState(g))
}

// Test_FrameIncremental_ScrollShiftsAllRows - прокрутка вывода меняет все
// строки экрана, поэтому кадр перерисовывается целиком (инкрементальный
// путь не должен «застрять»).
func Test_FrameIncremental_ScrollShiftsAllRows(t *testing.T) {
	w, _ := newTestTerminal(t, 20, 6, DefaultConfig())
	renderFrame(t, w)
	for i := 0; i < 3; i++ {
		_, err := w.term.Write([]byte(fmt.Sprintf("line %d\r\n", i)))
		require.NoError(t, err)
	}
	renderFrame(t, w)
	// Догоняем вывод до прокрутки: 6 строк экрана уже заняты.
	for i := 3; i < 10; i++ {
		_, err := w.term.Write([]byte(fmt.Sprintf("line %d\r\n", i)))
		require.NoError(t, err)
	}
	fw, fh := frameSize(t, w)
	rows := w.dirtyRowsPath(t, fw, fh)
	require.Equal(t, []int{0, 1, 2, 3, 4, 5}, rows,
		"после прокрутки меняются все строки")
	requireFullRepaintMatches(t, w, "прокрутка")
}

// Test_FrameIncremental_Overlays - накладки (полоса прокрутки, номер
// плитки, плашка размера) остаются идемпотентными: инкрементальный кадр
// не темнит их повторным наложением.
func Test_FrameIncremental_Overlays(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Scrollbar = ScrollbarAlways
	cfg.ResizeIndicator = true
	w, _ := newTestTerminal(t, 30, 8, cfg)
	w.SetPaneNumber(3)
	for i := 0; i < 30; i++ {
		_, err := w.term.Write([]byte(fmt.Sprintf("history %d\r\n", i)))
		require.NoError(t, err)
	}
	// Прокрутка в историю: полоса прокрутки видна.
	w.scrollOff = 5
	renderFrame(t, w)
	// Проверяем именно повторное наложение: кадр без изменений должен
	// остаться прежним.
	before := image.NewRGBA(renderFrame(t, w).Bounds())
	copy(before.Pix, renderFrame(t, w).Pix)
	_ = renderFrame(t, w)
	requireFullRepaintMatches(t, w, "накладки")

	// Появление плашки размера и её исчезновение.
	showHintForTest(t, w)
	requireFullRepaintMatches(t, w, "плашка показана")
	w.mu.Lock()
	w.hint.until = w.hint.until.Add(-time.Hour)
	w.mu.Unlock()
	requireFullRepaintMatches(t, w, "плашка скрыта")
}

// Test_FrameIncremental_CursorBlink - мигание курсора перерисовывает
// только его строку (ради этого всё и делалось: кадр 80 мс на мигание).
func Test_FrameIncremental_CursorBlink(t *testing.T) {
	w, _ := newTestTerminal(t, 30, 8, DefaultConfig())
	_, err := w.term.Write([]byte("\x1b[3;5H"))
	require.NoError(t, err)
	renderFrame(t, w)
	fw, fh := frameSize(t, w)
	rows := w.dirtyRowsPath(t, fw, fh)
	require.Equal(t, []int{2}, rows, "перерисовывается только строка курсора")
	requireFullRepaintMatches(t, w, "курсор")
}

// Test_FrameIncremental_ResizeGap - смена размера растра (сдвиг отступа
// центрирования) вызывает полную перерисовку: старые пиксели не остаются.
func Test_FrameIncremental_ResizeGap(t *testing.T) {
	w, _ := newTestTerminal(t, 20, 6, DefaultConfig())
	_, err := w.term.Write([]byte("hello\r\n"))
	require.NoError(t, err)
	renderFrame(t, w)
	fw, fh := frameSize(t, w)
	// Шире на 3 px: сетка центрируется, отступ меняется - кадр полный.
	img := w.drawFrame(fw+3, fh).(*image.RGBA)
	require.Equal(t, fw+3, img.Bounds().Dx())
	requireFullRepaintMatches(t, w, "сдвиг отступа")
}

// Test_FrameIncremental_SnapshotMatchesAccessors - снимок сетки
// (VisibleCells) совпадает с поштучными Cell/HistoryCell/LineExtra.
func Test_FrameIncremental_SnapshotMatchesAccessors(t *testing.T) {
	term := vt.MustNew(12, 4)
	_, err := term.Write([]byte("ab\r\ncd\u0301\r\n"))
	require.NoError(t, err)
	for i := 0; i < 10; i++ {
		_, err := term.Write([]byte(fmt.Sprintf("h%d\r\n", i)))
		require.NoError(t, err)
	}
	for _, off := range []int{0, 1, 3, 100} {
		cells, extras, cols, rows := term.VisibleCells(off, nil, nil)
		require.Equal(t, 12, cols)
		require.Equal(t, 4, rows)
		histLen := term.ScrollbackLen()
		for y := 0; y < rows; y++ {
			for x := 0; x < cols; x++ {
				line := histLen - off + y
				var want vt.Cell
				var wantEx string
				switch {
				case line < 0:
				case line < histLen:
					want, _ = term.HistoryCell(x, line)
				default:
					want = term.Cell(x, line-histLen)
					wantEx = term.LineExtra(x, line-histLen)
				}
				got := cells[y*cols+x]
				require.Equal(t, want, got,
					"клетка (%d,%d) при off=%d", x, y, off)
				require.Equal(t, wantEx, extras[y*cols+x],
					"комбинирующие (%d,%d) при off=%d", x, y, off)
			}
		}
	}
}

// Test_FrameIncremental_GlyphOverhangClipped - регресс 2026.11.24 (баг 0162
// §10): маска псевдографики выступает за клетку на 1 px вверх, и при
// перерисовке строки её пиксели оставались в неочищенной соседней строке
// («при перерисовке остались старые символы»). Строка теперь рисуется
// только в своей пиксельной полосе.
func Test_FrameIncremental_GlyphOverhangClipped(t *testing.T) {
	w, _ := newTestTerminal(t, 20, 8, DefaultConfig())
	// «│» в строке 2, курсор остаётся в строке 0: строка 1 не попадает в
	// набор перерисовки по содержимому.
	_, err := w.term.Write([]byte("\x1b[3;1H│\x1b[1;1H"))
	require.NoError(t, err)
	renderFrame(t, w)
	requireFullRepaintMatches(t, w, "псевдографика нарисована")

	// Заменяем рамку обычным символом: штрих из строки 1 обязан исчезнуть.
	_, err = w.term.Write([]byte("\x1b[3;1Hx\x1b[1;1H"))
	require.NoError(t, err)
	requireFullRepaintMatches(t, w, "псевдографика заменена")
}

// Test_FrameIncremental_FontGenerationRepaintsAll - регресс 2026.11.24
// (баг 0162 §10): смена начертания не меняет ни клеток сетки, ни метрик
// клетки, поэтому кадр оставался прежним во всех строках, кроме курсорной.
// Поколение шрифта теперь входит в ключ кадра.
func Test_FrameIncremental_FontGenerationRepaintsAll(t *testing.T) {
	w, _ := newTestTerminal(t, 20, 8, DefaultConfig())
	// Жирный текст: при syntheticBold глиф дорисовывается вторым блитом.
	_, err := w.term.Write([]byte("\x1b[1mabc\r\ndef\r\nghi\x1b[0m\x1b[1;1H"))
	require.NoError(t, err)
	renderFrame(t, w)
	requireFullRepaintMatches(t, w, "жирный текст")

	// Смена font.synthetic-bold - ровно тот случай: метрики те же, глифы
	// другие (applyFont заменил набор шрифтов и поднял поколение).
	w.fonts.syntheticBold = true
	w.fontGen++
	requireFullRepaintMatches(t, w, "синтетическое жирное начертание")
}

// Test_FrameIncremental_FontChangeBumpsGeneration - РЕАЛЬНАЯ смена шрифта
// (SetFont) обязана поднять поколение: иначе новые глифы не попадут в
// кадр ни в одной строке, кроме курсорной.
func Test_FrameIncremental_FontChangeBumpsGeneration(t *testing.T) {
	w, _ := newTestTerminal(t, 20, 6, DefaultConfig())
	_, err := w.term.Write([]byte("abc\r\ndef\r\nghi\x1b[1;1H"))
	require.NoError(t, err)
	renderFrame(t, w)

	before := w.fontGen
	cfg := w.cfg.Font
	cfg.Style = "bold"
	require.NoError(t, w.SetFont(cfg))
	require.NotEqual(t, before, w.fontGen, "поколение шрифта должно измениться")

	// Если в системе есть настоящее жирное начертание, кадр обязан
	// перерисоваться целиком (метрики могут совпасть с обычным).
	if w.fonts.main[faceBold] == w.fonts.main[faceRegular] {
		t.Skip("в системе нет отдельного жирного начертания")
	}
	requireFullRepaintMatches(t, w, "смена шрифта на жирный")
}

// Test_FrameCheck_UsesCapturedOverlays - эталон самопроверки рисует ТОТ ЖЕ
// набор накладок, что и кадр. Плашка размера живёт по таймеру: если она
// истечёт между отрисовкой кадра и эталоном, проверка НЕ должна сообщать
// расхождение (это был реальный ложный положительный результат при
// изменении размера окна на устройстве: 10 тыс. «неверных» пикселей).
func Test_FrameCheck_UsesCapturedOverlays(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ResizeIndicator = true
	w, _ := newTestTerminal(t, 20, 6, cfg)
	showHintForTest(t, w)
	fw, fh := frameSize(t, w)
	img := renderFrame(t, w) // кадр с плашкой
	g := w.frameGeom(fw, fh, 20, 6)
	ov := w.collectOverlays(img, g)
	require.True(t, ov.hintOn, "плашка должна быть активна в кадре")

	// «Истекаем» плашку между кадром и эталоном.
	w.mu.Lock()
	w.hint.until = time.Now().Add(-time.Hour)
	w.mu.Unlock()
	out := captureStderr(t, func() {
		w.checkFrame(img, g, ov, &w.cfg.Theme, false, -1, -1,
			w.cursorState(g))
	})
	require.NotContains(t, out, "НЕВЕРНЫЙ КАДР")
}

// Test_FrameIncremental_OverlayDisappearNoFreeze - регресс 2026.11.24
// (баг 0162 §10.4): после исчезновения накладки (плашка размера,
// автоскрытая полоса прокрутки) сохранённые под ней пиксели
// восстанавливались НА КАЖДОМ следующем кадре. Изменения содержимого под
// этой областью стирались следующим же кадром - область «замерзала»
// (на реальном устройстве: после плашки resize кусок строк оставался
// старым, пока в него не приходил новый кадр с полной перерисовкой).
func Test_FrameIncremental_OverlayDisappearNoFreeze(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ResizeIndicator = true
	w, _ := newTestTerminal(t, 30, 10, cfg)
	for i := 0; i < 8; i++ {
		_, err := w.term.Write([]byte(fmt.Sprintf("line %d\r\n", i)))
		require.NoError(t, err)
	}
	showHintForTest(t, w)
	fw, fh := frameSize(t, w)
	g := w.frameGeom(fw, fh, 30, 10)
	box, _, ok := w.hintBox(g)
	require.True(t, ok, "плашка должна быть активна")
	// Строка, центр которой попадает под плашку (номер 1-based).
	row := (box.Min.Y+box.Max.Y)/2/int(g.cellH) + 1
	renderFrame(t, w) // плашка видна и сохранила пиксели под собой

	// Плашка истекает; кадр убирает её (restore возвращает содержимое).
	w.mu.Lock()
	w.hint.until = time.Now().Add(-time.Hour)
	w.mu.Unlock()
	renderFrame(t, w)

	// Меняем содержимое строки ПОД бывшей плашкой; курсор уводим в
	// строку 0, чтобы строка перерисовалась именно по содержимому.
	_, err := w.term.Write([]byte(fmt.Sprintf("\x1b[%d;1HZZZZ ZZZZ ZZZZ\x1b[1;1H", row)))
	require.NoError(t, err)
	renderFrame(t, w) // эта строка должна быть перерисована
	requireFullRepaintMatches(t, w, "содержимое под исчезнувшей плашкой")
}

// Test_FrameIncremental_AltScreenRestoreNoStaleCells - регресс 2026.11.24
// (баг 0164): после выхода с alternate screen (mc/vim) пустые строки
// основного экрана обязаны попасть в снимок кадра. Раньше переиспользуемый
// снимок (vt.VisibleCells) сохранял клетки прошлого кадра, и на экране
// оставались панели mc (а самопроверка кадра этого не видела: эталон
// строился по тому же снимку).
func Test_FrameIncremental_AltScreenRestoreNoStaleCells(t *testing.T) {
	w, _ := newTestTerminal(t, 20, 6, DefaultConfig())
	_, err := w.term.Write([]byte("main\r\n"))
	require.NoError(t, err)
	renderFrame(t, w)

	// mc: alternate screen, заполняем все строки.
	_, err = w.term.Write([]byte("\x1b[?1049h\x1b[2J\x1b[H"))
	require.NoError(t, err)
	for i := 0; i < 6; i++ {
		_, err = w.term.Write([]byte("ALT-CONTENT-0123456789\r\n"))
		require.NoError(t, err)
	}
	renderFrame(t, w)

	// Выход: основной экран (одна строка, остальные пустые).
	_, err = w.term.Write([]byte("\x1b[?1049l"))
	require.NoError(t, err)
	renderFrame(t, w)

	// Снимок кадра обязан совпасть с Cell: клеток ALT в нём быть не может.
	cols, rows := w.GridSize()
	require.Len(t, w.frameCells, cols*rows)
	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			require.Equal(t, w.term.Cell(x, y), w.frameCells[y*cols+x],
				"клетка (%d,%d): в кадре осталось содержимое alt-экрана", x, y)
		}
	}
}

// EOF: "frame_test.go"
