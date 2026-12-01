// File: "helptext_test.go"

//go:build gui

package main

/*
Тесты представления руководства (cmd/cterm/helpview.go): выборка, перенос,
таблицы, ручки. Разбор Markdown и раскладка строк вынесены в pkg/fynemd и
проверяются там (pkg/fynemd/*_test.go); здесь — ИНТЕГРАЦИЯ и выделение.
*/

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/azorg/cterm/pkg/fynemd"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/testify/require"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

// Test_HelpContent_LinesSelectable - руководство рисуется выделяемой
// сеткой (SPEC-TOUCH P5): слово выделяется, режим включается, ручки есть.
func Test_HelpContent_LinesSelectable(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	body := newHelpBody("# Заголовок\n\nАбзац текста.\n", nil)
	body.Resize(fyne.NewSize(400, 200))
	require.NotNil(t, body)
	require.True(t, len(body.lines) > 0, "строки руководства разложены")

	body.selectWord(fyne.NewPos(helpPad+2, helpPad+2))
	require.True(t, body.InSelection())
	require.NotEqual(t, "", body.SelectedText())
	_, _, ok := body.handleCenter(helpHandleEnd)
	require.True(t, ok)
}

// Test_HelpContent_HeadingSizes - заголовки — КРУПНЕЕ базового кегля
// (замечание пользователя 2026.11.25: и полужирный, и подчёркивание
// «ужасны», а bold-моноширинного нет в каждой теме); шапка таблицы —
// базовый кегль без подчёркивания (её отделяет ряд ───┼───). Строки при
// этом не выходят за ширину, ручки считаются по кеглю строки.
func Test_HelpContent_HeadingsBold(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	body := newHelpBody("# H\n\n| a | b |\n|---|---|\n| 1 | 2 |\n", nil)
	body.Resize(fyne.NewSize(400, 300))
	require.True(t, len(body.lines) > 0)

	base := theme.Size(theme.SizeNameText)
	var hasHeading, hasTableHeader, hasTableRule bool
	avail := float32(400) - 2*helpPad
	for _, l := range body.lines {
		require.False(t, l.style.Underline, "без подчёркивания: %q", l.text)
		if strings.Contains(l.text, "H") {
			hasHeading = true
			require.True(t, l.size > base,
				"заголовок крупнее базового: %.1f > %.1f", l.size, base)
		}
		if strings.Contains(l.text, "┼") {
			hasTableRule = true
		}
		if strings.Contains(l.text, "a") && strings.Contains(l.text, "│") {
			hasTableHeader = true
			require.Equal(t, base, l.size, "шапка базового кегля")
		}
		require.True(t, float32(len([]rune(l.text)))*l.cellW <= avail+1,
			"строка влезает в ширину: %q (%.1f)", l.text,
			float32(len([]rune(l.text)))*l.cellW)
	}
	require.True(t, hasHeading, "заголовок есть")
	require.True(t, hasTableHeader, "шапка таблицы есть")
	require.True(t, hasTableRule, "разделитель шапки ─┼─")
}

// Test_HelpContent_TableColumns - таблица в справке рисуется колонками
// (выравнивание по «│»), а не сплошным текстом (баг 0150/запрос 2026.11.25).
func Test_HelpContent_TableColumns(t *testing.T) {
	md := "| имя | значение |\n|:----|---------:|\n| a | 1 |\n| bb | 22 |\n"
	body := newHelpBody(md, nil)
	body.Resize(fyne.NewSize(600, 300))

	var rows []string
	for _, l := range body.lines {
		if strings.Contains(l.text, "│") {
			rows = append(rows, l.text)
		}
	}
	require.True(t, len(rows) >= 3, "строки таблицы: %v", rows)
	pos := runeIndexOf(rows[0], '│')
	require.True(t, pos > 0)
	for _, r := range rows {
		require.Equal(t, pos, runeIndexOf(r, '│'),
			"колонки выровнены: %q", r)
	}
}

// Test_CtermFiles_HaveGUIBuildTag - структурный страж бага 0211: ВСЕ
// файлы пакета cmd/cterm (и продуктовые, и тестовые) собираются только с
// тегом gui. Файл без тега попадает в базовую сборку один, ссылается на
// исключённые символы и ломает `make vet`/`make all`.
func Test_CtermFiles_HaveGUIBuildTag(t *testing.T) {
	files, err := filepath.Glob("*.go")
	require.NoError(t, err)
	require.True(t, len(files) > 0, "файлы пакета найдены")
	var bad []string
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		if !strings.Contains(string(data), "//go:build gui") {
			bad = append(bad, f)
		}
	}
	require.Len(t, bad, 0,
		"файлы cmd/cterm без `//go:build gui`: %v", bad)
}

// runeIndexOf возвращает индекс знака (не байта) в строке: колонки
// таблицы считаются в знаках, а IndexRune даёт байтовый индекс.
func runeIndexOf(s string, r rune) int {
	b := strings.IndexRune(s, r)
	if b < 0 {
		return -1
	}
	return len([]rune(s[:b]))
}

// Test_HelpContent_ListIndent - пункты списков идут с новой строки и с
// висячим отступом (баг 0150).
func Test_HelpContent_ListIndent(t *testing.T) {
	body := newHelpBody("- первый очень длинный пункт списка\n- второй\n", nil)
	body.Resize(fyne.NewSize(200, 200))
	var bullets int
	for _, l := range body.lines {
		if strings.HasPrefix(l.text, "• ") {
			bullets++
		}
	}
	require.Equal(t, 2, bullets, "два пункта: %v", body.lines)
}

// Test_HelpBody_WheelStep - колесо листает руководство на
// fyneterm.WheelScrollLines СТРОК за щелчок (баг 0215), знак DY
// переводится правильно (баг 0170).
func Test_HelpBody_WheelStep(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	var got float64
	body := newHelpBody("# Заголовок\n\nАбзац.\n", func(dy float64) {
		got += dy
	})
	step := float64(fyneterm.WheelScrollLines) * float64(body.lineHeight())
	require.True(t, step > 0, "шаг колеса положительный: %v", step)

	body.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.Delta{DY: float32(fyneterm.WheelNotch)}})
	require.Equal(t, -step, got,
		"колесо вверх (DY>0) уменьшает Offset.Y на %d строк", fyneterm.WheelScrollLines)
	body.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.Delta{DY: float32(-fyneterm.WheelNotch)}})
	require.Equal(t, float64(0), got,
		"колесо вниз (DY<0) возвращает Offset.Y")

	// nil-функция прокрутки и nil-событие не паникуют (fail-closed).
	body2 := newHelpBody("текст\n", nil)
	body2.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.Delta{DY: float32(fyneterm.WheelNotch)}})
	body.Scrolled(nil)
}

// Test_HelpBody_SelectionDrag - слово при удержании, протяжка расширяет
// диапазон, ручка двигает свою границу (SPEC-TOUCH P5).
func Test_HelpBody_SelectionDrag(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	body := newHelpBodyTouch("alpha beta gamma delta epsilon\n", nil, nil)
	body.Resize(fyne.NewSize(600, 300))
	require.True(t, len(body.lines) > 0)

	l := body.lines[0]
	y := l.y + l.lineH*0.5
	x := helpPad + l.cellW*6.5
	body.selectWord(fyne.NewPos(x, y))
	require.Equal(t, "beta", body.SelectedText())

	_, _, ok := body.handleCenter(helpHandleStart)
	require.True(t, ok)
	xEnd, yEnd, ok := body.handleCenter(helpHandleEnd)
	require.True(t, ok)

	startBefore := body.sel.start
	body.moveHandle(helpHandleEnd, fyne.NewPos(xEnd+l.cellW*4, yEnd))
	require.Equal(t, startBefore, body.sel.start, "начало не сдвинулось")
	require.Contains(t, body.SelectedText(), "beta")
	require.NotEqual(t, "beta", body.SelectedText(),
		"конец расширился: %q", body.SelectedText())

	before := body.SelectedText()
	body.extendTo(fyne.NewPos(xEnd+l.cellW*8, yEnd))
	require.True(t, len(body.SelectedText()) >= len(before))
}

// Test_HelpBody_WordBoundsUnicode - границы слова на кириллице и
// пунктуации (выделение не режет слово по байтам).
func Test_HelpBody_WordBoundsUnicode(t *testing.T) {
	body := newHelpBody("привет, мир!\n", nil)
	body.Resize(fyne.NewSize(400, 100))
	l := body.lines[0]
	y := l.y + l.lineH*0.5
	body.selectWord(fyne.NewPos(helpPad+l.cellW*2, y))
	require.Equal(t, "привет", body.SelectedText())
}

// Test_HelpBody_DesktopDragNoBar - десктопное представление (touch=false)
// после протяжки мышью НЕ показывает планшетную панель действий: она
// осталась только у встроенного окна (баг 0234, замечание 2026.11.28).
// Прежде здесь ожидалось обратное (панель после выделения мышью) — это
// поведение и оказалось «как на планшете».
func Test_HelpBody_DesktopDragNoBar(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	called := 0
	body := newHelpBodyMode("alpha beta gamma\n", nil, false,
		func(fyne.Position) { called++ })
	body.Resize(fyne.NewSize(600, 300))
	require.True(t, len(body.lines) > 0)
	l := body.lines[0]
	y := l.y + l.lineH*0.5

	body.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(helpPad+5, y)},
		Button:     desktop.MouseButtonPrimary,
	})
	body.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{
		Position: fyne.NewPos(helpPad+l.cellW*8, y)},
		Dragged: fyne.NewDelta(l.cellW*8, 0)})
	require.True(t, body.InSelection())
	body.DragEnd()
	require.Equal(t, 0, called, "в десктопном окне панели действий нет")
}

// Test_HelpContent_RealManual - реальное руководство разбирается и
// раскладывается: есть заголовки, таблицы и списки, строки не паникуют.
func Test_HelpContent_RealManual(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	md := "## 1. Запуск\n\n```\ncterm --mobile\n```\n\n| a | b |\n|---|---|\n| 1 | 2 |\n\n- пункт\n"
	body := newHelpBody(md, nil)
	body.Resize(fyne.NewSize(600, 400))
	require.True(t, len(body.lines) > 5)
	var hasTable bool
	for _, l := range body.lines {
		if strings.Contains(l.text, "│") || strings.Contains(l.text, "┼") {
			hasTable = true
		}
	}
	require.True(t, hasTable, "таблица в справке есть: %v", body.lines)
}

// Test_HelpBody_UsesFynemd - представление использует pkg/fynemd (модель
// документа), а не собственный разбор.
func Test_HelpBody_UsesFynemd(t *testing.T) {
	body := newHelpBody("# H\n\n| a |\n|---|\n| 1 |\n", nil)
	require.NotNil(t, body.doc)
	var hasTable bool
	for _, b := range body.doc.Blocks {
		if b.Kind == fynemd.Table {
			hasTable = true
		}
	}
	require.True(t, hasTable)
}

// EOF: "helptext_test.go"
