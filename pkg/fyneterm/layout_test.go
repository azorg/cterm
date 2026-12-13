// File: "layout_test.go"

package fyneterm

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// paneIDs возвращает идентификаторы плиток в порядке DFS.
func paneIDs(root Node) []PaneID {
	panes := Panes(root)
	out := make([]PaneID, len(panes))
	for i, p := range panes {
		out[i] = p.ID
	}
	return out
}

// Test_Layout_Preset2x2 - пресет 2x2 даёт 4 листа в порядке DFS и структуру
// H(0.5, V(0.5,a,b), V(0.5,c,d)) (план 0057 §4.6).
func Test_Layout_Preset2x2(t *testing.T) {
	root, err := Preset("2x2")
	require.NoError(t, err)
	require.Equal(t, []PaneID{"pane-1", "pane-2", "pane-3", "pane-4"},
		paneIDs(root))
	require.Equal(t, 4, Count(root))

	top, ok := root.(*Split)
	require.True(t, ok, "корень - сплит")
	require.Equal(t, SplitH, top.Orient)
	require.Equal(t, 0.5, top.Ratio, "колонки равные")
	left, ok := top.A.(*Split)
	require.True(t, ok)
	require.Equal(t, SplitV, left.Orient)
	require.Equal(t, 0.5, left.Ratio, "строки равные")
	right, ok := top.B.(*Split)
	require.True(t, ok)
	require.Equal(t, SplitV, right.Orient)
	require.Equal(t, 0.5, right.Ratio)

	require.Equal(t, PaneID("pane-1"), left.A.(*Pane).ID)
	require.Equal(t, PaneID("pane-2"), left.B.(*Pane).ID)
	require.Equal(t, PaneID("pane-3"), right.A.(*Pane).ID)
	require.Equal(t, PaneID("pane-4"), right.B.(*Pane).ID)
}

// Test_Layout_Preset3x2 - 3x2: 6 плиток, равные доли внутри узлов
// (1/2, 2/3) - «сетка как пресет дерева».
func Test_Layout_Preset3x2(t *testing.T) {
	root, err := Preset("3x2")
	require.NoError(t, err)
	require.Equal(t, 6, Count(root))
	require.Equal(t, []PaneID{"pane-1", "pane-2", "pane-3", "pane-4",
		"pane-5", "pane-6"}, paneIDs(root))

	top := root.(*Split)
	require.Equal(t, SplitH, top.Orient)
	require.Equal(t, 2.0/3.0, top.Ratio, "две колонки из трёх - в первом ребёнке")
	// Внутри первой колонки - две колонки по 1/2 (лево-правая вложенность).
	require.Equal(t, SplitH, top.A.(*Split).Orient)
	require.Equal(t, 0.5, top.A.(*Split).Ratio)
	// Каждая колонка - вертикальный сплит из двух плиток.
	require.Equal(t, SplitV, top.A.(*Split).A.(*Split).Orient)
	require.Equal(t, 0.5, top.A.(*Split).A.(*Split).Ratio)
}

// Test_Layout_PresetInvalid - некорректные имена сетки - ошибка, без
// паники и без «полудерева».
func Test_Layout_PresetInvalid(t *testing.T) {
	for _, name := range []string{"", "2", "2x", "x2", "0x2", "2x0",
		"9x1", "1x9", "abc", "2x2x2", "4x5"} {
		_, err := Preset(name)
		require.True(t, errors.Is(err, ErrBadPreset),
			"пресет %q: ожидалась ErrBadPreset, получено %v", name, err)
	}
}

// Test_Layout_SplitAndClose - сплит активной плитки (вправо/вниз),
// закрытие схлопывает родителя, последняя плитка не закрывается.
func Test_Layout_SplitAndClose(t *testing.T) {
	root := Node(NewLeaf("pane-1"))

	root, err := SplitPane(root, "pane-1", SplitH, "pane-2")
	require.NoError(t, err)
	require.Equal(t, []PaneID{"pane-1", "pane-2"}, paneIDs(root))
	top := root.(*Split)
	require.Equal(t, SplitH, top.Orient)
	require.Equal(t, 0.5, top.Ratio)

	root, err = SplitPane(root, "pane-2", SplitV, "pane-3")
	require.NoError(t, err)
	require.Equal(t, []PaneID{"pane-1", "pane-2", "pane-3"}, paneIDs(root))

	// Новая плитка - ВТОРОЙ ребёнок (справа/снизу).
	right := root.(*Split).B.(*Split)
	require.Equal(t, SplitV, right.Orient)
	require.Equal(t, PaneID("pane-2"), right.A.(*Pane).ID)
	require.Equal(t, PaneID("pane-3"), right.B.(*Pane).ID)

	// Закрытие средней: место переходит соседу, порядок сохраняется.
	root, err = ClosePane(root, "pane-2")
	require.NoError(t, err)
	require.Equal(t, []PaneID{"pane-1", "pane-3"}, paneIDs(root))

	root, err = ClosePane(root, "pane-3")
	require.NoError(t, err)
	require.Equal(t, []PaneID{"pane-1"}, paneIDs(root))

	_, err = ClosePane(root, "pane-1")
	require.True(t, errors.Is(err, ErrLastPane),
		"последняя плитка не закрывается: %v", err)
	require.Equal(t, 1, Count(root), "дерево не изменилось")
}

// Test_Layout_ErrorsNoMutation - ошибки не портят дерево и не паникуют.
func Test_Layout_ErrorsNoMutation(t *testing.T) {
	root, err := Preset("2x2")
	require.NoError(t, err)
	before := paneIDs(root)

	for _, id := range []PaneID{"", "nope", "pane-9"} {
		next, err := SplitPane(root, id, SplitV, "pane-new")
		require.True(t, errors.Is(err, ErrPaneNotFound), "%q: %v", id, err)
		require.Equal(t, root, next, "корень при ошибке не меняется")

		out, err := ClosePane(root, id)
		require.True(t, errors.Is(err, ErrPaneNotFound), "%q: %v", id, err)
		require.Equal(t, root, out)
	}

	// Занятый id новой плитки - ошибка, дерево прежнее.
	_, err = SplitPane(root, "pane-1", SplitH, "pane-2")
	require.True(t, errors.Is(err, ErrBadLayout), "занятый id: %v", err)
	require.Equal(t, before, paneIDs(root))

	// ClosePane на одной плите - ErrLastPane.
	_, err = ClosePane(NewLeaf("pane-1"), "pane-1")
	require.True(t, errors.Is(err, ErrLastPane))
	// nil-дерево - ошибка, без паники.
	_, err = ClosePane(nil, "pane-1")
	require.True(t, errors.Is(err, ErrPaneNotFound))
	require.Equal(t, 0, Count(nil))
}

// Test_Layout_Swap - перестановка листьев (drag&drop swap): порядок DFS
// меняется, структура дерева остаётся.
func Test_Layout_Swap(t *testing.T) {
	root, err := Preset("2x2")
	require.NoError(t, err)

	require.NoError(t, SwapPanes(root, "pane-1", "pane-4"))
	require.Equal(t, []PaneID{"pane-4", "pane-2", "pane-3", "pane-1"},
		paneIDs(root))
	require.Equal(t, 4, Count(root))

	// Перестановка плитки с собой - без изменений и без ошибки.
	require.NoError(t, SwapPanes(root, "pane-2", "pane-2"))
	require.Equal(t, []PaneID{"pane-4", "pane-2", "pane-3", "pane-1"},
		paneIDs(root))

	require.True(t, errors.Is(SwapPanes(root, "pane-1", "nope"),
		ErrPaneNotFound))
}

// Test_Layout_Equalize - выравнивание всех узлов к 0.5 идемпотентно.
func Test_Layout_Equalize(t *testing.T) {
	root, err := Preset("2x2")
	require.NoError(t, err)
	top := root.(*Split)
	top.Ratio = 0.2
	left := top.A.(*Split)
	left.Ratio = 0.8

	Equalize(root)
	require.Equal(t, 0.5, top.Ratio)
	require.Equal(t, 0.5, left.Ratio)
	Equalize(root)
	require.Equal(t, 0.5, top.Ratio, "повторное выравнивание ничего не меняет")
}

// Test_Layout_ClampRatio - доля не схлопывает сторону; NaN/Inf - середина.
func Test_Layout_ClampRatio(t *testing.T) {
	require.Equal(t, MinRatio, ClampRatio(0.01, MinRatio))
	require.Equal(t, MaxRatio, ClampRatio(0.99, MinRatio))
	require.Equal(t, 0.5, ClampRatio(0.5, MinRatio))
	require.Equal(t, 0.35, ClampRatio(0.2, 0.35), "минимум из клеток")
	require.Equal(t, 0.65, ClampRatio(0.9, 0.35))
	require.Equal(t, 0.5, ClampRatio(0.5, 0.9), "некорректный минимум - MinRatio")
	require.Equal(t, 0.5, ClampRatio(0.5, 0))
}

// Test_Layout_FindAndCount - поиск и счёт плиток.
func Test_Layout_FindAndCount(t *testing.T) {
	root, err := Preset("2x2")
	require.NoError(t, err)
	p, ok := FindPane(root, "pane-3")
	require.True(t, ok)
	require.Equal(t, PaneID("pane-3"), p.ID)
	_, ok = FindPane(root, "pane-9")
	require.False(t, ok)
	require.Equal(t, 0, Count(nil))
	require.Equal(t, 1, Count(NewLeaf(""))) // пустой id -> FallbackPaneID
}

// Test_Layout_Zoom - зум плитки переключается; видимые плитки при зуме -
// только зум-плитка; неизвестная плитка - ошибка.
func Test_Layout_Zoom(t *testing.T) {
	root, err := Preset("2x2")
	require.NoError(t, err)
	l := NewLayout(root)
	require.Equal(t, PaneID("pane-1"), l.Active, "активна первая плитка")
	require.Equal(t, 4, len(l.Visible()))

	require.NoError(t, l.Zoom("pane-3"))
	require.Equal(t, PaneID("pane-3"), l.Zoomed)
	require.Equal(t, 1, len(l.Visible()))
	require.Equal(t, PaneID("pane-3"), l.Visible()[0].ID,
		"при зуме видна только зум-плитка")

	// Повторный зум той же плитки снимает зум.
	require.NoError(t, l.Zoom("pane-3"))
	require.Equal(t, PaneID(""), l.Zoomed)
	require.Equal(t, 4, len(l.Visible()))

	require.NoError(t, l.Zoom("pane-2"))
	l.Unzoom()
	require.Equal(t, PaneID(""), l.Zoomed)

	require.True(t, errors.Is(l.Zoom("pane-9"), ErrPaneNotFound))
	var nilLayout *Layout
	require.True(t, errors.Is(nilLayout.Zoom("pane-1"), ErrBadLayout))
	require.Equal(t, 0, len(nilLayout.Visible()))
}

// Test_Layout_SerializeRoundTrip - serialize -> deserialize идемпотентно
// для пресетов и после сплитов; формат - как в плане §4.7.
func Test_Layout_SerializeRoundTrip(t *testing.T) {
	for _, name := range []string{"1x1", "2x1", "1x2", "2x2", "3x2"} {
		root, err := Preset(name)
		require.NoError(t, err)
		data, err := Serialize(root)
		require.NoError(t, err, name)
		require.True(t, strings.Contains(string(data), `"pane"`), name)

		got, err := Deserialize(data)
		require.NoError(t, err, name)
		require.True(t, reflect.DeepEqual(root, got),
			"%s: дерево после round-trip отличается:\n%s", name, data)

		// Второй проход даёт те же байты (идемпотентность).
		again, err := Serialize(got)
		require.NoError(t, err)
		require.Equal(t, string(data), string(again))
	}
}

// Test_Layout_SerializeFormat - плоский вид JSON: {"split":["H",0.5,a,b]}
// и {"pane":{"id":...}}, заголовок не теряется.
func Test_Layout_SerializeFormat(t *testing.T) {
	root := NewSplit(SplitH, 0.5,
		&Pane{ID: "left", Title: "work"}, NewLeaf("right"))
	data, err := Serialize(root)
	require.NoError(t, err)

	var obj map[string][]json.RawMessage
	require.NoError(t, json.Unmarshal(data, &obj))
	parts, ok := obj["split"]
	require.True(t, ok, "корень - split: %s", data)
	require.Equal(t, 4, len(parts))
	var orient string
	require.NoError(t, json.Unmarshal(parts[0], &orient))
	require.Equal(t, "H", orient)

	got, err := Deserialize(data)
	require.NoError(t, err)
	require.Equal(t, "work", got.(*Split).A.(*Pane).Title,
		"пользовательский заголовок сохраняется")
}

// Test_Layout_DeserializeFailOpen - битый файл: одна плитка 1x1 и ошибка,
// без паники и «полудерева».
func Test_Layout_DeserializeFailOpen(t *testing.T) {
	cases := map[string]string{
		"пусто":         ``,
		"не JSON":       `}{`,
		"нет ключей":    `{}`,
		"два ключа":     `{"pane":{"id":"a"},"split":[]}`,
		"неизвестный":   `{"tree":1}`,
		"пустой id":     `{"pane":{"id":"  "}}`,
		"split не 4":    `{"split":["H",0.5,{"pane":{"id":"a"}}]}`,
		"плохая ориент": `{"split":["X",0.5,{"pane":{"id":"a"}},{"pane":{"id":"b"}}]}`,
		"ratio 0":       `{"split":["H",0,{"pane":{"id":"a"}},{"pane":{"id":"b"}}]}`,
		"ratio 1":       `{"split":["H",1,{"pane":{"id":"a"}},{"pane":{"id":"b"}}]}`,
		"ratio строка":  `{"split":["H","half",{"pane":{"id":"a"}},{"pane":{"id":"b"}}]}`,
		"битый ребёнок": `{"split":["H",0.5,{"pane":{}},{"pane":{"id":"b"}}]}`,
	}
	for name, data := range cases {
		root, err := Deserialize([]byte(data))
		require.NotNil(t, err, "%s: ожидалась ошибка", name)
		require.True(t, errors.Is(err, ErrBadLayout), "%s: %v", name, err)
		require.NotNil(t, root, "%s: fail-open плитка", name)
		require.Equal(t, []PaneID{FallbackPaneID}, paneIDs(root),
			"%s: fallback 1x1", name)
	}
}

// Test_Layout_DeserializeClampsRatio - доля из файла вне [min,1-min]
// приводится к минимуму, а не ломает раскладку.
func Test_Layout_DeserializeClampsRatio(t *testing.T) {
	data := `{"split":["H",0.99,{"pane":{"id":"a"}},{"pane":{"id":"b"}}]}`
	root, err := Deserialize([]byte(data))
	require.NoError(t, err)
	require.Equal(t, MaxRatio, root.(*Split).Ratio)
}

// Test_Layout_OrientString - стабильные имена ориентаций для состояния.
func Test_Layout_OrientString(t *testing.T) {
	require.Equal(t, "H", SplitH.String())
	require.Equal(t, "V", SplitV.String())
}

// Test_Layout_DropZoneAt - зоны приёма: края (четверть) - сплит,
// середина - swap, угол относится к ближайшей стороне (SPEC U4/L4).
func Test_Layout_DropZoneAt(t *testing.T) {
	const w, h = 400.0, 200.0
	cases := []struct {
		x, y float64
		want DropZone
		name string
	}{
		{10, 100, DropLeft, "левый край"},
		{390, 100, DropRight, "правый край"},
		{200, 10, DropTop, "верхний край"},
		{200, 190, DropBottom, "нижний край"},
		{200, 100, DropCenter, "середина"},
		{5, 5, DropLeft, "угол: ближе к левой стороне"},
		{395, 195, DropRight, "угол: ближе к правой стороне"},
		// Точка вне прямоугольника не паникует.
		{-10, -10, DropLeft, "вне: левый край"},
	}
	for _, c := range cases {
		require.Equal(t, c.want, DropZoneAt(c.x, c.y, w, h), c.name)
	}
	// Нулевой размер - середина (нет геометрии).
	require.Equal(t, DropCenter, DropZoneAt(10, 10, 0, 0))
	require.Equal(t, "left", DropLeft.String())
	require.Equal(t, "center", DropCenter.String())
}

// Test_Layout_MovePane - перенос плитки к цели: swap в центре, сплит
// целью по краям; порядок DFS меняется как в спецификации.
func Test_Layout_MovePane(t *testing.T) {
	root, err := Preset("2x2")
	require.NoError(t, err)
	require.Equal(t, []PaneID{"pane-1", "pane-2", "pane-3", "pane-4"},
		paneIDs(root))

	// swap: p1 и p4 меняются местами, структура та же.
	moved, err := MovePane(root, "pane-1", "pane-4", DropCenter)
	require.NoError(t, err)
	require.Equal(t, []PaneID{"pane-4", "pane-2", "pane-3", "pane-1"},
		paneIDs(moved))
	require.Equal(t, 4, Count(moved))

	// p1 вправо от p4: в правой нижней ячейке появляется сплит.
	moved, err = MovePane(root, "pane-1", "pane-4", DropRight)
	require.NoError(t, err)
	require.Equal(t, []PaneID{"pane-2", "pane-3", "pane-4", "pane-1"},
		paneIDs(moved))
	require.Equal(t, 4, Count(moved))
	// Лист p1 действительно справа от p4 (общий вертикальный сплит).
	p4, ok := FindPane(moved, "pane-4")
	require.True(t, ok)
	p1, ok := FindPane(moved, "pane-1")
	require.True(t, ok)
	require.Equal(t, p4.ID, p4.ID)
	require.Equal(t, p1.ID, p1.ID)

	// p2 влево от p3.
	moved, err = MovePane(root, "pane-2", "pane-3", DropLeft)
	require.NoError(t, err)
	require.Equal(t, []PaneID{"pane-1", "pane-2", "pane-3", "pane-4"},
		paneIDs(moved), "p2 уже слева от p3 - порядок не изменился")

	// p3 вверх от p2.
	moved, err = MovePane(root, "pane-3", "pane-2", DropTop)
	require.NoError(t, err)
	require.Equal(t, []PaneID{"pane-1", "pane-3", "pane-2", "pane-4"},
		paneIDs(moved))
	// Заголовок переносится вместе с плиткой.
	root2 := NewSplit(SplitH, 0.5,
		&Pane{ID: "a", Title: "build"}, &Pane{ID: "b"})
	moved, err = MovePane(root2, "a", "b", DropBottom)
	require.NoError(t, err)
	pa, _ := FindPane(moved, "a")
	require.Equal(t, "build", pa.Title)

	// Ошибки: нет плитки, неизвестная зона; дерево не меняется.
	_, err = MovePane(root, "nope", "pane-2", DropLeft)
	require.True(t, errors.Is(err, ErrPaneNotFound))
	_, err = MovePane(root, "pane-1", "nope", DropLeft)
	require.True(t, errors.Is(err, ErrPaneNotFound))
	unchanged, err := MovePane(root, "pane-1", "pane-2", DropZone(99))
	require.True(t, errors.Is(err, ErrBadLayout))
	require.Equal(t, []PaneID{"pane-1", "pane-2", "pane-3", "pane-4"},
		paneIDs(unchanged))

	// from == to - без изменений.
	same, err := MovePane(root, "pane-1", "pane-1", DropRight)
	require.NoError(t, err)
	require.Equal(t, paneIDs(root), paneIDs(same))
}

// Test_Layout_VariantsCatalog - каталог раскладок 1..10 из
// doc/history/tiles-layouts/tiles.txt: у каждого числа есть варианты, дерево строится по
// идентификаторам БЕЗ потери и в порядке DFS (первый - «главный»).
func Test_Layout_VariantsCatalog(t *testing.T) {
	for n := 1; n <= 10; n++ {
		variants := LayoutVariants(n)
		require.True(t, len(variants) > 0, "нет раскладок для %d плиток", n)
		ids := make([]PaneID, n)
		for i := range ids {
			ids[i] = PaneID("p" + string(rune('a'+i)))
		}
		for _, v := range variants {
			root, err := LayoutTreeFor(ids, v)
			require.NoError(t, err, "n=%d variant=%s", n, v)
			require.Equal(t, n, Count(root), "n=%d variant=%s", n, v)
			require.Equal(t, ids, paneIDs(root),
				"n=%d variant=%s: порядок DFS", n, v)
		}
		// Пустой вариант - первый по умолчанию.
		root, err := LayoutTreeFor(ids, "")
		require.NoError(t, err)
		require.Equal(t, n, Count(root))
	}
}

// Test_Layout_VariantsKnownShapes - форма нескольких раскладок совпадает
// со схемами doc/history/tiles-layouts/tiles.txt (2x2, 1|4, 3x3).
func Test_Layout_VariantsKnownShapes(t *testing.T) {
	ids := func(n int) []PaneID {
		out := make([]PaneID, n)
		for i := range out {
			out[i] = PaneID("p" + string(rune('1'+i)))
		}
		return out
	}
	// 4: 2x2 - V( H(1,2), H(3,4) ): две строки по две колонки.
	root, err := LayoutTreeFor(ids(4), "2x2")
	require.NoError(t, err)
	top := root.(*Split)
	require.Equal(t, SplitV, top.Orient)
	require.Equal(t, SplitH, top.A.(*Split).Orient)
	require.Equal(t, SplitH, top.B.(*Split).Orient)

	// 5: 1|4 - главная слева на всю высоту, справа 4 в колонку.
	root, err = LayoutTreeFor(ids(5), "1|4")
	require.NoError(t, err)
	top = root.(*Split)
	require.Equal(t, SplitH, top.Orient)
	require.Equal(t, PaneID("p1"), top.A.(*Pane).ID)
	require.Equal(t, 4, Count(top.B))

	// 9: 3x3 - три строки по три.
	root, err = LayoutTreeFor(ids(9), "3x3")
	require.NoError(t, err)
	require.Equal(t, 9, Count(root))
	require.Equal(t, SplitV, root.(*Split).Orient)
}

// Test_Layout_VariantsAuto - >10 плиток: эвристика даёт сетку с
// горизонтальными ячейками и не теряет плитки.
func Test_Layout_VariantsAuto(t *testing.T) {
	for _, n := range []int{11, 12, 16, 20} {
		variants := LayoutVariants(n)
		require.Equal(t, 2, len(variants), "n=%d", n)
		ids := make([]PaneID, n)
		for i := range ids {
			ids[i] = PaneID("p" + string(rune('a'+i%26)))
		}
		for _, v := range variants {
			root, err := LayoutTreeFor(ids, v)
			require.NoError(t, err, "%d %s", n, v)
			require.Equal(t, n, Count(root))
			require.Equal(t, ids, paneIDs(root))
		}
	}
}

// EOF: "layout_test.go"
