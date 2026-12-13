// File: "layout_catalog.go"

package fyneterm

/*
Каталог раскладок плиток по числу (doc/history/tiles-layouts/tiles.txt, SPEC U4/L2/L11).

Пользовательские требования:
  - первая плитка (по порядку DFS) имеет приоритет по площади;
  - для каждого числа 1..10 есть НЕСКОЛЬКО раскладок (переключаются по
    кругу), любимая на число запоминается;
  - при переходе tabs->tiles выбирается раскладка по числу листов;
  - для >10 плиток - эвристика: сетка с ячейками, вытянутыми по
    горизонтали (ширина важнее высоты: сужение терминала по ширине
    вреднее).

Классика (tmux tiled/main-*, Terminator/Tilix presets): «главная» плитка
занимает целую сторону/полосу, остальные - сетка. Имена раскладок -
как в doc/history/tiles-layouts/tiles.txt: "1|4" (главная слева, 4 справа),
"1+4" (главная сверху), "2x3" (2 колонки x 3 строки) и т.п.
*/

import "fmt"

// layoutDef - одна раскладка: имя и построитель по идентификаторам
// плиток в порядке DFS (первый - «главный»).
type layoutDef struct {
	name  string
	build func(ids []PaneID) Node
}

// lcLeaf возвращает плитку ids[i] (i уже проверен).
func lcLeaf(ids []PaneID, i int) Node { return NewLeaf(ids[i]) }

// lcSplitSeq делит nodes на равные доли: первый gets 1/n, затем 1/(n-1)...
// (рекурсивно, чтобы доли были равными и дерево оставалось бинарным).
func lcSplitSeq(o Orient, nodes []Node) Node {
	if len(nodes) == 0 {
		return nil
	}
	node := nodes[0]
	for i := 1; i < len(nodes); i++ {
		node = NewSplit(o, float64(i)/float64(i+1), node, nodes[i])
	}
	return node
}

// lcRow раскладывает плитки в ряд (горизонтально, SplitH).
func lcRow(nodes []Node) Node { return lcSplitSeq(SplitH, nodes) }

// lcCol раскладывает плитки в колонку (вертикально, SplitV).
func lcCol(nodes []Node) Node { return lcSplitSeq(SplitV, nodes) }

// lcGrid раскладывает nodes в сетку cols колонок (построчно), последняя
// строка может быть неполной; ширины строк выравниваются долями.
func lcGrid(nodes []Node, cols int) Node {
	if cols < 1 {
		cols = 1
	}
	var rows []Node
	for i := 0; i < len(nodes); i += cols {
		j := i + cols
		if j > len(nodes) {
			j = len(nodes)
		}
		rows = append(rows, lcRow(nodes[i:j]))
	}
	return lcCol(rows)
}

// layoutCatalog - варианты раскладок по числу плиток (порядок - порядок
// переключения; первый - по умолчанию). Числа/схемы - doc/history/tiles-layouts/tiles.txt.
var layoutCatalog = map[int][]layoutDef{
	1: {{"1x1", func(ids []PaneID) Node { return lcLeaf(ids, 0) }}},
	2: {
		{"2x1", func(ids []PaneID) Node { // 1 | 2
			return lcRow([]Node{lcLeaf(ids, 0), lcLeaf(ids, 1)})
		}},
		{"1x2", func(ids []PaneID) Node { // 1 / 2
			return lcCol([]Node{lcLeaf(ids, 0), lcLeaf(ids, 1)})
		}},
	},
	3: {
		{"1|2", func(ids []PaneID) Node { // 1 | (2/3)
			return lcRow([]Node{lcLeaf(ids, 0),
				lcCol([]Node{lcLeaf(ids, 1), lcLeaf(ids, 2)})})
		}},
		{"1+2", func(ids []PaneID) Node { // 1 / (2|3)
			return lcCol([]Node{lcLeaf(ids, 0),
				lcRow([]Node{lcLeaf(ids, 1), lcLeaf(ids, 2)})})
		}},
	},
	4: {
		{"2x2", func(ids []PaneID) Node {
			return lcGrid([]Node{lcLeaf(ids, 0), lcLeaf(ids, 1),
				lcLeaf(ids, 2), lcLeaf(ids, 3)}, 2)
		}},
	},
	5: {
		{"1|4", func(ids []PaneID) Node { // 1 | 2/3/4/5
			return lcRow([]Node{lcLeaf(ids, 0),
				lcCol([]Node{lcLeaf(ids, 1), lcLeaf(ids, 2),
					lcLeaf(ids, 3), lcLeaf(ids, 4)})})
		}},
		{"1+4", func(ids []PaneID) Node { // 1 / 2x2
			return lcCol([]Node{lcLeaf(ids, 0),
				lcGrid([]Node{lcLeaf(ids, 1), lcLeaf(ids, 2),
					lcLeaf(ids, 3), lcLeaf(ids, 4)}, 2)})
		}},
		{"2+3", func(ids []PaneID) Node { // (1|2) / (3|4|5)
			return lcCol([]Node{
				lcRow([]Node{lcLeaf(ids, 0), lcLeaf(ids, 1)}),
				lcRow([]Node{lcLeaf(ids, 2), lcLeaf(ids, 3),
					lcLeaf(ids, 4)})})
		}},
		{"1|2x2", func(ids []PaneID) Node { // 1 | (2x2: 2,3/4,5)
			return lcRow([]Node{lcLeaf(ids, 0),
				lcCol([]Node{
					lcRow([]Node{lcLeaf(ids, 1), lcLeaf(ids, 2)}),
					lcRow([]Node{lcLeaf(ids, 3), lcLeaf(ids, 4)})})})
		}},
	},
	6: {
		{"2x3", func(ids []PaneID) Node {
			return lcGrid([]Node{lcLeaf(ids, 0), lcLeaf(ids, 1),
				lcLeaf(ids, 2), lcLeaf(ids, 3), lcLeaf(ids, 4),
				lcLeaf(ids, 5)}, 2)
		}},
		{"3x2", func(ids []PaneID) Node {
			return lcGrid([]Node{lcLeaf(ids, 0), lcLeaf(ids, 1),
				lcLeaf(ids, 2), lcLeaf(ids, 3), lcLeaf(ids, 4),
				lcLeaf(ids, 5)}, 3)
		}},
	},
	7: {
		{"1|6", func(ids []PaneID) Node { // 1 | 2..7
			return lcRow([]Node{lcLeaf(ids, 0),
				lcCol([]Node{lcLeaf(ids, 1), lcLeaf(ids, 2),
					lcLeaf(ids, 3), lcLeaf(ids, 4), lcLeaf(ids, 5),
					lcLeaf(ids, 6)})})
		}},
		{"1+6", func(ids []PaneID) Node { // 1 / 2x3
			return lcCol([]Node{lcLeaf(ids, 0),
				lcGrid([]Node{lcLeaf(ids, 1), lcLeaf(ids, 2),
					lcLeaf(ids, 3), lcLeaf(ids, 4), lcLeaf(ids, 5),
					lcLeaf(ids, 6)}, 2)})
		}},
		{"2+5", func(ids []PaneID) Node { // (1/2 | 3/4) / 5|6|7
			return lcCol([]Node{
				lcRow([]Node{
					lcCol([]Node{lcLeaf(ids, 0), lcLeaf(ids, 1)}),
					lcCol([]Node{lcLeaf(ids, 2), lcLeaf(ids, 3)})}),
				lcRow([]Node{lcLeaf(ids, 4), lcLeaf(ids, 5),
					lcLeaf(ids, 6)})})
		}},
		{"2|5", func(ids []PaneID) Node { // (1|2|3/4) / 5|6|7
			return lcCol([]Node{
				lcRow([]Node{lcLeaf(ids, 0), lcLeaf(ids, 1),
					lcCol([]Node{lcLeaf(ids, 2), lcLeaf(ids, 3)})}),
				lcRow([]Node{lcLeaf(ids, 4), lcLeaf(ids, 5),
					lcLeaf(ids, 6)})})
		}},
	},
	8: {
		{"2x4", func(ids []PaneID) Node {
			return lcGrid([]Node{lcLeaf(ids, 0), lcLeaf(ids, 1),
				lcLeaf(ids, 2), lcLeaf(ids, 3), lcLeaf(ids, 4),
				lcLeaf(ids, 5), lcLeaf(ids, 6), lcLeaf(ids, 7)}, 2)
		}},
		{"1|7", func(ids []PaneID) Node { // 1 | (2x2) / 6|7|8
			return lcCol([]Node{
				lcRow([]Node{lcLeaf(ids, 0),
					lcGrid([]Node{lcLeaf(ids, 1), lcLeaf(ids, 2),
						lcLeaf(ids, 3), lcLeaf(ids, 4)}, 2)}),
				lcRow([]Node{lcLeaf(ids, 5), lcLeaf(ids, 6),
					lcLeaf(ids, 7)})})
		}},
		{"1+7", func(ids []PaneID) Node { // 1|2 / 3|4|5 / 6|7|8
			return lcCol([]Node{
				lcRow([]Node{lcLeaf(ids, 0), lcLeaf(ids, 1)}),
				lcRow([]Node{lcLeaf(ids, 2), lcLeaf(ids, 3),
					lcLeaf(ids, 4)}),
				lcRow([]Node{lcLeaf(ids, 5), lcLeaf(ids, 6),
					lcLeaf(ids, 7)})})
		}},
		{"4x2", func(ids []PaneID) Node {
			return lcGrid([]Node{lcLeaf(ids, 0), lcLeaf(ids, 1),
				lcLeaf(ids, 2), lcLeaf(ids, 3), lcLeaf(ids, 4),
				lcLeaf(ids, 5), lcLeaf(ids, 6), lcLeaf(ids, 7)}, 4)
		}},
	},
	9: {
		{"3x3", func(ids []PaneID) Node {
			var nodes []Node
			for i := 0; i < 9; i++ {
				nodes = append(nodes, lcLeaf(ids, i))
			}
			return lcGrid(nodes, 3)
		}},
	},
	10: {
		{"2+8", func(ids []PaneID) Node { // (1/2|3/4) / 5|6|7 / 8|9|10
			return lcCol([]Node{
				lcRow([]Node{
					lcCol([]Node{lcLeaf(ids, 0), lcLeaf(ids, 1)}),
					lcCol([]Node{lcLeaf(ids, 2), lcLeaf(ids, 3)})}),
				lcRow([]Node{lcLeaf(ids, 4), lcLeaf(ids, 5),
					lcLeaf(ids, 6)}),
				lcRow([]Node{lcLeaf(ids, 7), lcLeaf(ids, 8),
					lcLeaf(ids, 9)})})
		}},
		{"2|8", func(ids []PaneID) Node { // 3x2 сверху / 4 в нижнем ряду
			nodes := make([]Node, len(ids))
			for i := range ids {
				nodes[i] = lcLeaf(ids, i)
			}
			return lcCol([]Node{
				lcGrid(nodes[:6], 3),
				lcRow(nodes[6:])})
		}},
	},
}

// LayoutVariants возвращает имена раскладок для числа плиток (для >10 -
// эвристические auto-*). Первый вариант - по умолчанию.
func LayoutVariants(n int) []string {
	if n < 1 {
		return nil
	}
	if defs, ok := layoutCatalog[n]; ok {
		out := make([]string, len(defs))
		for i, d := range defs {
			out[i] = d.name
		}
		if n >= 2 {
			out = appendTiled(out, n)
		}
		return uniqueShapes(out, n)
	}
	// >10: tmux-совместимый tiled (растём строками, затем колонками) и
	// tiled-wide (колонками вперёд - ячейки шире; ширина важнее).
	return []string{"tiled", "tiled-wide"}
}

// uniqueShapes убирает варианты, ФОРМА которых совпадает с уже
// перечисленными: в каталоге бывают дубли (например, для 4 плиток «2x2» и
// «tiled» строят одну и ту же сетку). Переключение на такой вариант
// выглядело как «нажатие ничего не изменило» (баг 2026.11.20).
func uniqueShapes(names []string, n int) []string {
	ids := make([]PaneID, n)
	for i := range ids {
		ids[i] = PaneID(fmt.Sprintf("u%d", i+1))
	}
	out := make([]string, 0, len(names))
	var seen []Node
	for _, name := range names {
		tree, err := buildVariant(ids, name)
		if err != nil {
			continue
		}
		dup := false
		for _, s := range seen {
			if sameShape(s, tree) {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		seen = append(seen, tree)
		out = append(out, name)
	}
	if len(out) == 0 {
		return names
	}
	return out
}

// tiledCols возвращает число колонок tmux-tiled: rows и columns растут
// поочерёдно (rows первым), пока rows*columns < n. wide - расти сначала
// колонками (ячейки вытянуты по горизонтали).
func tiledCols(n int, wide bool) int {
	rows, cols := 1, 1
	for rows*cols < n {
		if wide {
			cols++
			if rows*cols < n {
				rows++
			}
			continue
		}
		rows++
		if rows*cols < n {
			cols++
		}
	}
	return cols
}

// tiledTree строит tmux-подобную сетку: строки по cols, последняя строка
// может быть неполной (её ячейки шире - tmux тоже растягивает).
func tiledTree(nodes []Node, cols int) Node {
	return lcGrid(nodes, cols)
}

// appendTiled добавляет tmux-tiled в каталог (если раскладка отличается по
// числу колонок от уже имеющихся).
func appendTiled(names []string, n int) []string {
	// tiled для 2..10 добавляется последним вариантом; для 1 не нужен.
	return append(names, "tiled")
}

// gridRows возвращает число строк сетки для n плиток и cols колонок.
func gridRows(n, cols int) int {
	if cols < 1 {
		return n
	}
	return (n + cols - 1) / cols
}

// autoGridCols выбирает два лучших числа колонок для n>10: ячейки должны
// быть вытянуты по горизонтали (ширина важнее), соотношение около 4:3.
func autoGridCols(n int) (best, second int) {
	best, second = 1, 1
	bestScore := 1e9
	secondScore := 1e9
	for cols := 1; cols <= n; cols++ {
		rows := gridRows(n, cols)
		ratio := float64(cols) / float64(rows)
		// Штраф за «портретные» ячейки и за отклонение от 4:3.
		score := catalogAbs(ratio - 4.0/3.0)
		if ratio < 1 {
			score += 1
		}
		if score < bestScore {
			second, secondScore = best, bestScore
			best, bestScore = cols, score
		} else if score < secondScore {
			second, secondScore = cols, score
		}
	}
	if second == best {
		second = best + 1
	}
	return best, second
}

// catalogAbs - модуль float64 (без math в горячем пути каталога).
func catalogAbs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// LayoutTreeFor строит дерево раскладки variant для плиток ids (порядок
// DFS сохраняется: ids[i] - i-я плитка в обходе). Пустой variant -
// первая раскладка для числа.
func LayoutTreeFor(ids []PaneID, variant string) (Node, error) {
	n := len(ids)
	if n == 0 {
		return nil, fmt.Errorf("%w: no panes", ErrBadLayout)
	}
	if n == 1 {
		return NewLeaf(ids[0]), nil
	}
	if variant == "" {
		// Пустой вариант - первая раскладка каталога. Имена получаем БЕЗ
		// дедупликации по форме (uniqueShapes строит деревья через
		// buildVariant, а не через эту функцию - иначе рекурсия).
		if defs, ok := layoutCatalog[n]; ok && len(defs) > 0 {
			variant = defs[0].name
		} else if variants := LayoutVariants(n); len(variants) > 0 {
			variant = variants[0]
		}
	}
	return buildVariant(ids, variant)
}

// buildVariant строит дерево по конкретному имени варианта (variant не
// пустой). Отдельно от LayoutTreeFor, чтобы дедупликация вариантов по
// форме не вызывала рекурсию (uniqueShapes -> buildVariant).
func buildVariant(ids []PaneID, variant string) (Node, error) {
	n := len(ids)
	if defs, ok := layoutCatalog[n]; ok {
		for _, d := range defs {
			if d.name == variant {
				return d.build(ids), nil
			}
		}
	}
	if variant == "tiled" || variant == "tiled-wide" {
		nodes := make([]Node, n)
		for i := range ids {
			nodes[i] = lcLeaf(ids, i)
		}
		return tiledTree(nodes, tiledCols(n, variant == "tiled-wide")), nil
	}
	if _, ok := layoutCatalog[n]; !ok {
		// auto-<cols>x<rows>: построчная сетка.
		var cols, rows int
		if _, err := fmt.Sscanf(variant, "auto-%dx%d", &cols, &rows); err == nil &&
			cols > 0 && gridRows(n, cols) == rows {
			nodes := make([]Node, n)
			for i := range ids {
				nodes[i] = lcLeaf(ids, i)
			}
			return lcGrid(nodes, cols), nil
		}
	}
	return nil, fmt.Errorf("%w: layout %q for %d panes",
		ErrBadLayout, variant, n)
}

// LayoutVariantIndex возвращает индекс варианта в списке для числа.
func LayoutVariantIndex(n int, variant string) int {
	for i, name := range LayoutVariants(n) {
		if name == variant {
			return i
		}
	}
	return -1
}

// EOF: "layout_catalog.go"
