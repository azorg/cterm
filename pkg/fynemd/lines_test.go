// File: "lines_test.go"

package fynemd

import (
	"strings"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// texts возвращает тексты строк (пустые строки-разделители сохраняются).
func texts(lines []Line) []string {
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		out = append(out, l.Text)
	}
	return out
}

// maxLen возвращает максимальную длину строки в знаках.
func maxLen(lines []Line) int {
	m := 0
	for _, l := range lines {
		if n := runeLen(l.Text); n > m {
			m = n
		}
	}
	return m
}

// Test_Render_WidthAndWrap - перенос по словам, ширина ≤ cols (§7.2).
func Test_Render_WidthAndWrap(t *testing.T) {
	doc := Parse("one two three four five six seven eight nine ten\n")
	lines := Render(doc, 20)
	require.True(t, len(lines) > 1, "текст перенесён: %v", texts(lines))
	require.True(t, maxLen(lines) <= 20, "ширина ≤ 20: %d", maxLen(lines))
	joined := strings.Join(texts(lines), " ")
	require.Equal(t, "one two three four five six seven eight nine ten", joined)

	// Минимальная ширина поднимается до 16 (§4.1).
	lines = Render(doc, 5)
	require.True(t, maxLen(lines) <= 16)
}

// Test_Render_ListMarkers - маркеры, висячий отступ, нумерация, task-list
// (§4.3).
func Test_Render_ListMarkers(t *testing.T) {
	doc := Parse("- один очень длинный пункт списка для переноса\n- второй\n\n1. раз\n2. два\n\n- [ ] todo\n- [x] done\n")
	lines := Render(doc, 24)
	var hasBullet, hasHang, hasNum, hasTodo, hasDone bool
	for _, l := range lines {
		switch {
		case strings.HasPrefix(l.Text, "• "):
			hasBullet = true
		case strings.HasPrefix(l.Text, "  ") && strings.TrimSpace(l.Text) != "":
			hasHang = true // продолжение пункта с отступом
		case strings.HasPrefix(l.Text, "1. "):
			hasNum = true
		case strings.HasPrefix(l.Text, "☐ "):
			hasTodo = true
		case strings.HasPrefix(l.Text, "☑ "):
			hasDone = true
		}
	}
	require.True(t, hasBullet && hasHang && hasNum && hasTodo && hasDone,
		"списки: %v", texts(lines))
}

// Test_Render_Code - строки кода сохраняются, длинная переносится с
// отступом (§4.4).
func Test_Render_Code(t *testing.T) {
	doc := Parse("```\nshort\n" + strings.Repeat("x", 30) + "\n```\n")
	lines := Render(doc, 20)
	require.Equal(t, "short", lines[0].Text)
	require.Equal(t, LineCode, lines[0].Kind)
	require.True(t, len(lines) > 2, "длинная строка перенесена")
	for _, l := range lines {
		require.True(t, runeLen(l.Text) <= 20, "строка кода ≤ 20: %q", l.Text)
	}
	// lines[0] - "short", lines[1] - первый кусок длинной строки (без
	// отступа), lines[2] - продолжение (с отступом 2).
	require.False(t, strings.HasPrefix(lines[1].Text, "  "))
	require.True(t, strings.HasPrefix(lines[2].Text, "  "),
		"продолжение с отступом: %q", lines[2].Text)
}

// Test_Render_QuoteAndRule - префикс цитаты и линейка (§4.5, §4.7).
func Test_Render_QuoteAndRule(t *testing.T) {
	doc := Parse("> цитата\n\n---\n")
	lines := Render(doc, 20)
	require.True(t, strings.HasPrefix(lines[0].Text, "│ "),
		"цитата с префиксом: %q", lines[0].Text)
	last := lines[len(lines)-1]
	require.Equal(t, LineRule, last.Kind)
	require.Equal(t, strings.Repeat("─", 20), last.Text)
}

// Test_Render_Table - ключевое требование: таблица выравнивается по
// колонкам, шапка отделена ─┼─, выравнивание :--/--:/:-: соблюдается
// (§4.6, §7.3).
func Test_Render_Table(t *testing.T) {
	doc := Parse("| name | qty | note |\n|:-----|----:|:----:|\n| a | 1 | x |\n| bb | 22 | yy |\n")
	lines := Render(doc, 40)
	require.True(t, len(lines) >= 3)
	require.Equal(t, LineTableHeader, lines[0].Kind)
	require.Equal(t, LineTableRule, lines[1].Kind)
	require.Contains(t, lines[1].Text, "┼")
	require.Equal(t, LineTableRow, lines[2].Kind)

	// Столбцы выровнены: позиции «│» одинаковы во всех строках данных
	// (разделитель шапки использует «┼»).
	pos := strings.IndexRune(lines[0].Text, '│')
	require.True(t, pos > 0)
	for _, l := range lines {
		if l.Kind != LineTableHeader && l.Kind != LineTableRow {
			continue
		}
		require.Equal(t, pos, strings.IndexRune(l.Text, '│'),
			"позиция разделителя: %q", l.Text)
	}

	// Правое выравнивание второго столбца: "1" добит слева, число
	// заканчивается в той же колонке, что и "22".
	require.Contains(t, lines[2].Text, " 1 ")
	require.Contains(t, lines[3].Text, "22")

	// Ширина таблицы ≤ 40.
	require.True(t, maxLen(lines) <= 40, "ширина таблицы: %d", maxLen(lines))
}

// Test_Render_TableWrap - длинная ячейка переносится, высота строки
// растёт, разделители колонок остаются на месте (§4.6).
func Test_Render_TableWrap(t *testing.T) {
	doc := Parse("| a | b |\n|---|---|\n| short | very long cell text here |\n")
	lines := Render(doc, 24)
	var rows []Line
	for _, l := range lines {
		if l.Kind == LineTableRow {
			rows = append(rows, l)
		}
	}
	require.True(t, len(rows) >= 2, "ячейка перенесена: %v", texts(rows))
	pos := strings.IndexRune(rows[0].Text, '│')
	for _, r := range rows {
		require.Equal(t, pos, strings.IndexRune(r.Text, '│'), "разделитель: %q", r.Text)
	}
}

// Test_Render_TableNarrow - узкая ширина: ужимаются широкие столбцы, а
// если не влезает даже минимум — строки могут быть шире cols (§4.6).
func Test_Render_TableNarrow(t *testing.T) {
	doc := Parse("| column one | column two |\n|---|---|\n| value one | value two |\n")
	lines := Render(doc, 30)
	for _, l := range lines {
		if l.Kind == LineTableRow || l.Kind == LineTableHeader {
			require.True(t, runeLen(l.Text) <= 30,
				"таблица ужата под 30: %q", l.Text)
		}
	}
	// Совсем узко: данные не теряются (длинные слова режутся по знакам,
	// поэтому сверяем по частям — SPEC.txt §6.6).
	lines = Render(doc, 16)
	joined := strings.Join(texts(lines), "\n")
	require.Contains(t, joined, "colu")
	require.Contains(t, joined, "valu")

	// Таблица из коротких ячеек влезает целиком и не рвётся по буквам.
	short := Parse("| aa | bb |\n|---|---|\n| 1 | 2 |\n")
	for _, l := range Render(short, 16) {
		require.True(t, runeLen(l.Text) <= 16, "короткая таблица ≤ 16: %q",
			l.Text)
	}
}

// Test_Render_TableEmptyCells - пустые ячейки не ломают раскладку.
func Test_Render_TableEmptyCells(t *testing.T) {
	doc := Parse("| a | b |\n|---|---|\n| | x |\n")
	lines := Render(doc, 30)
	for _, l := range lines {
		if l.Kind == LineTableRow || l.Kind == LineTableHeader {
			require.Equal(t, 1, strings.Count(l.Text, "│"), "две колонки: %q",
				l.Text)
		}
	}
}

// Test_Render_Pure - Render не меняет Document и детерминирован (§4.9).
func Test_Render_Pure(t *testing.T) {
	doc := Parse("# H\n\nОчень длинный абзац, который точно переносится по-разному " +
		"при разной ширине строки.\n\n| a | b |\n|---|---|\n| 1 | 2 |\n\n- x\n- y\n")
	before := len(doc.Blocks)
	first := texts(Render(doc, 30))
	second := texts(Render(doc, 30))
	require.Equal(t, first, second, "детерминизм")
	require.Equal(t, before, len(doc.Blocks), "документ не изменился")

	other := texts(Render(doc, 12))
	require.NotEqual(t, first, other, "другая ширина - другая раскладка")
}

// Test_Render_Empty - пустой документ и nil не паникуют (§4.9).
func Test_Render_Empty(t *testing.T) {
	require.Equal(t, 0, len(Render(nil, 40)))
	require.Equal(t, 0, len(Render(Parse(""), 40)))
}

// Test_Render_BlankBetweenBlocks - между блоками одна пустая строка (§4.8).
func Test_Render_BlankBetweenBlocks(t *testing.T) {
	doc := Parse("# a\n\ntext\n")
	lines := Render(doc, 40)
	require.Equal(t, 3, len(lines))
	require.Equal(t, "", lines[1].Text, "пустая строка между блоками")
}

// EOF: "lines_test.go"
