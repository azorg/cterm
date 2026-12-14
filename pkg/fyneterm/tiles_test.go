// File: "tiles_test.go"

package fyneterm

import (
	"errors"
	"math"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/azorg/cterm/pkg/tabtitle"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// newTestTiles создаёт контейнер плиток и терминал (без сеанса) для теста.
func newTestTiles(t *testing.T) *Tiles {
	t.Helper()
	app := test.NewApp()
	t.Cleanup(app.Quit)

	tiles, err := NewTiles(TilesConfig{
		WidgetConfig: func(term *vt.Terminal) Config {
			return Config{Terminal: term, Scrollback: 100}
		},
		StartSession: func(cols, rows int) (Session, error) {
			return newTestTabSession(cols, rows), nil
		},
	})
	require.NoError(t, err)
	return tiles
}

// newTileTerminal создаёт виджет терминала для плитки.
func newTileTerminal(t *testing.T, cols, rows int) *Terminal {
	t.Helper()
	term, err := vt.New(cols, rows)
	require.NoError(t, err)
	w, err := NewTerminal(Config{Terminal: term, Scrollback: 100})
	require.NoError(t, err)
	t.Cleanup(func() { time.Sleep(20 * time.Millisecond) })
	return w
}

// geomsKinds считает плитки и разделители в раскладке.
func geomsKinds(geoms []tileGeom) (panes, dividers int) {
	for _, g := range geoms {
		if g.Divider {
			dividers++
			continue
		}
		panes++
	}
	return panes, dividers
}

// Test_Tiles_Geoms2x2 - раскладка 2x2: все плитки и разделители внутри
// окна, без перекрытий и щелей (сумма площадей = площади окна).
func Test_Tiles_Geoms2x2(t *testing.T) {
	root, err := Preset("2x2")
	require.NoError(t, err)

	const w, h, div = float32(1000), float32(500), float32(DefaultDivider)
	geoms := tileGeoms(root, fyne.NewSize(w, h), div)
	panes, dividers := geomsKinds(geoms)
	require.Equal(t, 4, panes)
	require.Equal(t, 3, dividers, "три границы в 2x2")

	var area float32
	for _, g := range geoms {
		require.True(t, g.Rect.Size.Width >= 0 && g.Rect.Size.Height >= 0)
		require.True(t, g.Rect.Pos.X >= 0 && g.Rect.Pos.Y >= 0)
		require.True(t, g.Rect.Pos.X+g.Rect.Size.Width <= w+0.5,
			"плитка выходит за окно: %v", g.Rect)
		require.True(t, g.Rect.Pos.Y+g.Rect.Size.Height <= h+0.5,
			"плитка выходит за окно: %v", g.Rect)
		area += g.Rect.Size.Width * g.Rect.Size.Height
	}
	require.Equal(t, w*h, area, "область покрыта без щелей и перекрытий")

	// Перекрытий нет: попарные пересечения пусты.
	for i := 0; i < len(geoms); i++ {
		for j := i + 1; j < len(geoms); j++ {
			a, b := geoms[i].Rect, geoms[j].Rect
			overlapX := maxFloat(a.Pos.X, b.Pos.X) <
				minFloat(a.Pos.X+a.Size.Width, b.Pos.X+b.Size.Width)
			overlapY := maxFloat(a.Pos.Y, b.Pos.Y) <
				minFloat(a.Pos.Y+a.Size.Height, b.Pos.Y+b.Size.Height)
			require.False(t, overlapX && overlapY,
				"перекрытие прямоугольников %v и %v", a, b)
		}
	}
}

// Test_Tiles_GeomsFractions - доли сохраняются при любом размере (ресайз
// окна не «съедает» сторону); порядок: A, разделитель, B.
func Test_Tiles_GeomsFractions(t *testing.T) {
	root := &Split{Orient: SplitH, Ratio: 0.25,
		A: NewLeaf("a"), B: NewLeaf("b")}
	for _, size := range []fyne.Size{fyne.NewSize(400, 200),
		fyne.NewSize(1000, 500), fyne.NewSize(101, 37)} {
		geoms := tileGeoms(root, size, 4)
		require.Equal(t, 3, len(geoms))
		require.Equal(t, PaneID("a"), geoms[0].Pane, "порядок A")
		require.True(t, geoms[1].Divider, "разделитель между A и B")
		require.Equal(t, PaneID("b"), geoms[2].Pane, "порядок B")
		require.Equal(t, size.Width,
			geoms[0].Rect.Size.Width+4+geoms[2].Rect.Size.Width,
			"ширины складываются в окно (%v)", size)
		require.Equal(t, size.Height, geoms[0].Rect.Size.Height)
		require.Equal(t, size.Height, geoms[2].Rect.Size.Height)
		require.True(t, geoms[0].Rect.Size.Width <
			geoms[2].Rect.Size.Width, "25% слева меньше 75% справа")
	}

	// Перевёрнутая доля (0.75) - стороны меняются местами.
	root.Ratio = 0.75
	geoms := tileGeoms(root, fyne.NewSize(400, 200), 4)
	require.True(t, geoms[0].Rect.Size.Width > geoms[2].Rect.Size.Width)
}

// Test_Tiles_MinSize - MinSize = сумма минимумов детей по ориентации +
// разделитель, поперёк - максимум (одна модель с Layout, R10).
func Test_Tiles_MinSize(t *testing.T) {
	minOf := func(p *Pane) fyne.Size {
		if p.ID == "a" {
			return fyne.NewSize(40, 20)
		}
		return fyne.NewSize(30, 30)
	}
	root := &Split{Orient: SplitH, Ratio: 0.5,
		A: NewLeaf("a"), B: NewLeaf("b")}
	require.Equal(t, fyne.NewSize(40+30+4, 30),
		tilesMinSize(root, minOf, 4))

	root.Orient = SplitV
	require.Equal(t, fyne.NewSize(40, 20+30+4),
		tilesMinSize(root, minOf, 4))

	// Вложенный 2x2: ширины колонок складываются, высоты строк.
	grid, err := Preset("2x2")
	require.NoError(t, err)
	square := func(*Pane) fyne.Size { return fyne.NewSize(20, 10) }
	require.Equal(t, fyne.NewSize(20*2+4, 10*2+4),
		tilesMinSize(grid, square, 4))

	require.Equal(t, fyne.Size{}, tilesMinSize(nil, minOf, 4))
	require.Equal(t, fyne.Size{}, tilesMinSize(NewLeaf("a"), nil, 4))
}

// Test_Tiles_AttachSelect - принятые терминалы становятся плитками,
// активна последняя; Select/фокус переключают активную.
func Test_Tiles_AttachSelect(t *testing.T) {
	tiles := newTestTiles(t)

	w1 := newTileTerminal(t, 20, 10)
	w2 := newTileTerminal(t, 20, 10)
	require.NoError(t, tiles.Attach(w1, "pane-1"))
	require.NoError(t, tiles.Attach(w2, "pane-2"))

	require.Equal(t, 2, tiles.Count())
	require.Equal(t, []PaneID{"pane-1", "pane-2"}, tiles.IDs())
	require.Equal(t, PaneID("pane-2"), tiles.ActiveID())
	require.True(t, tiles.Active() == w2)

	require.NoError(t, tiles.Select("pane-1"))
	require.Equal(t, PaneID("pane-1"), tiles.ActiveID())
	require.True(t, tiles.Active() == w1)

	// Фокус виджета (клик) делает плитку активной - через SetOnFocus.
	w2.FocusGained()
	require.Equal(t, PaneID("pane-2"), tiles.ActiveID(),
		"фокус плитки выбирает её")

	// Ошибки: nil, пустой id, занятый id, неизвестная плитка.
	require.ErrorIs(t, tiles.Attach(nil, "pane-3"), ErrBadConfig)
	require.ErrorIs(t, tiles.Attach(newTileTerminal(t, 20, 10), ""),
		ErrBadConfig)
	require.ErrorIs(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-2"),
		ErrBadConfig)
	require.ErrorIs(t, tiles.Select("nope"), ErrPaneNotFound)
	require.Equal(t, 2, tiles.Count())
}

// Test_Tiles_LayoutNoGaps - Layout контейнера: 2 плитки + разделители +
// постоянные отступы PaneInset занимают всё окно; активная плитка
// подсвечена рамкой в отступе (по внешнему прямоугольнику плитки).
func Test_Tiles_LayoutNoGaps(t *testing.T) {
	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-1"))
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-2"))

	size := fyne.NewSize(400, 240)
	tiles.Container().Resize(size)

	panes := tiles.Panes()
	require.Equal(t, 2, len(panes))
	pad := float32(2 * PaneInset)
	require.Equal(t, float32(size.Width),
		panes[0].Size().Width+tiles.DividerSize()+panes[1].Size().Width+2*pad,
		"ширины плиток, отступы и разделитель = ширина окна")
	require.Equal(t, size.Height-pad, panes[0].Size().Height)
	require.Equal(t, size.Height-pad, panes[1].Size().Height)

	// Объекты: 2 плитки + разделитель + ручка «три точки» + рамка +
	// подсветка зоны (отдельной кнопки-индикатора нет, SPEC U10).
	require.Equal(t, 6, len(tiles.root.Objects))
	hi := tiles.highlight
	require.Equal(t, fyne.NewSize(panes[1].Size().Width+pad,
		panes[1].Size().Height+pad), hi.Size(),
		"рамка охватывает отступ вокруг активной плитки")
	require.Equal(t, fyne.NewPos(panes[1].Position().X-PaneInset,
		panes[1].Position().Y-PaneInset), hi.Position())
	require.True(t, tiles.grip.Visible(), "ручка у активной плитки")
}

// Test_Tiles_PaneInset - регресс (замечание пользователя 2026.11.21):
// рамка активной плитки НЕ закрывает символы, потому что содержимое
// отступает от края на PaneInset, и отступ ОДИНАКОВ при смене фокуса.
func Test_Tiles_PaneInset(t *testing.T) {
	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-1"))
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-2"))

	size := fyne.NewSize(400, 240)
	tiles.Container().Resize(size)

	// Толщина рамки меньше отступа: рамка лежит в отступе, а не поверх
	// текста; отступ - постоянный (не зависит от активности).
	require.True(t, ActivePaneStroke < PaneInset,
		"рамка (%v) должна быть тоньше отступа (%v)",
		ActivePaneStroke, PaneInset)
	geo := tileGeoms(tiles.layout.Root, size, tiles.DividerSize())
	checkInset := func(id PaneID, w *Terminal) {
		for _, g := range geo {
			if g.Divider || g.Pane != id {
				continue
			}
			require.Equal(t, fyne.NewPos(g.Rect.Pos.X+PaneInset,
				g.Rect.Pos.Y+PaneInset), w.Position(),
				"плитка %q отступает от края на PaneInset", id)
			require.Equal(t, fyne.NewSize(g.Rect.Size.Width-2*PaneInset,
				g.Rect.Size.Height-2*PaneInset), w.Size())
		}
	}
	first, second := tiles.Panes()[0], tiles.Panes()[1]
	firstPos := first.Position()
	checkInset("pane-1", first)
	checkInset("pane-2", second)

	// Смена активной плитки не сдвигает содержимое.
	require.NoError(t, tiles.Select("pane-1"))
	require.Equal(t, firstPos, first.Position(),
		"отступ не зависит от активности")
	checkInset("pane-1", first)
	checkInset("pane-2", second)
}

// Test_Tiles_ClosePane - закрытие плитки отдаёт место соседу, фокус - на
// оставшуюся; последняя плитка вызывает OnEmpty; сеанс закрывается.
func Test_Tiles_ClosePane(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	empty := 0
	var sessions []*testTabSession
	tiles, err := NewTiles(TilesConfig{
		WidgetConfig: func(term *vt.Terminal) Config {
			return Config{Terminal: term}
		},
		StartSession: func(cols, rows int) (Session, error) {
			s := newTestTabSession(cols, rows)
			sessions = append(sessions, s)
			return s, nil
		},
		OnEmpty: func() { empty++ },
	})
	require.NoError(t, err)

	_, err = tiles.NewPane(SplitH)
	require.NoError(t, err)
	_, err = tiles.NewPane(SplitV)
	require.NoError(t, err)
	require.Equal(t, 2, tiles.Count())
	require.Equal(t, []PaneID{"pane-1", "pane-2"}, tiles.IDs())

	require.NoError(t, tiles.ClosePane("pane-2"))
	require.Equal(t, 1, tiles.Count())
	require.Equal(t, []PaneID{"pane-1"}, tiles.IDs())
	require.Equal(t, PaneID("pane-1"), tiles.ActiveID(), "фокус - соседу")
	require.Equal(t, 0, empty)
	require.Equal(t, 2, len(sessions))
	select {
	case <-sessions[1].done:
		// Сеанс закрытой плитки завершён.
	default:
		t.Fatal("сеанс закрытой плитки не завершён")
	}
	select {
	case <-sessions[0].done:
		t.Fatal("сеанс оставшейся плитки закрыт")
	default:
	}

	require.NoError(t, tiles.ClosePane("pane-1"))
	require.Equal(t, 0, tiles.Count())
	require.Equal(t, 1, empty, "последняя плитка - OnEmpty")
	require.Equal(t, PaneID(""), tiles.ActiveID())

	// Ошибки: нет такой плитки; закрытие пустого контейнера.
	require.ErrorIs(t, tiles.ClosePane("pane-1"), ErrPaneNotFound)
}

// Test_Tiles_Zoom - зум показывает одну плитку на всё окно, разделители
// скрыты; снятие возвращает раскладку.
func Test_Tiles_Zoom(t *testing.T) {
	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-1"))
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-2"))

	size := fyne.NewSize(500, 300)
	tiles.Container().Resize(size)
	require.NoError(t, tiles.Select("pane-1"))

	require.NoError(t, tiles.Zoom("pane-1"))
	require.Equal(t, PaneID("pane-1"), tiles.Tree().Zoomed)
	tiles.Container().Resize(size)
	panes := tiles.Panes()
	require.Equal(t, size, panes[0].Size(),
		"зум-плитка на всё окно (как одна вкладка, без отступа)")
	require.Equal(t, PaneID("pane-1"), tiles.ActiveID())

	// Снятие зума возвращает половины.
	require.NoError(t, tiles.Zoom("pane-1"))
	require.Equal(t, PaneID(""), tiles.Tree().Zoomed)
	tiles.Container().Resize(size)
	require.Equal(t, float32(size.Width),
		panes[0].Size().Width+tiles.DividerSize()+panes[1].Size().Width+
			2*float32(2*PaneInset))

	require.ErrorIs(t, tiles.Zoom("nope"), ErrPaneNotFound)
}

// Test_Tiles_NextPrevPane - переключение плиток с клавиатуры по кругу в
// порядке DFS (Ctrl+Tab / Ctrl+Shift+Tab, SPEC U4/L10); Tab остаётся
// программе.
func Test_Tiles_NextPrevPane(t *testing.T) {
	tiles := newTestTiles(t)
	items := []PaneItem{
		{ID: "a", Widget: newTileTerminal(t, 20, 10)},
		{ID: "b", Widget: newTileTerminal(t, 20, 10)},
		{ID: "c", Widget: newTileTerminal(t, 20, 10)},
	}
	require.NoError(t, tiles.AttachAll(items, "3x1"))
	require.Equal(t, PaneID("a"), tiles.ActiveID())

	require.True(t, tiles.NextPane())
	require.Equal(t, PaneID("b"), tiles.ActiveID())
	require.True(t, tiles.NextPane())
	require.Equal(t, PaneID("c"), tiles.ActiveID())
	require.True(t, tiles.NextPane())
	require.Equal(t, PaneID("a"), tiles.ActiveID(), "по кругу")

	require.True(t, tiles.PrevPane())
	require.Equal(t, PaneID("c"), tiles.ActiveID(), "назад по кругу")
	require.True(t, tiles.PrevPane())
	require.Equal(t, PaneID("b"), tiles.ActiveID())
}

// Test_Tiles_EqualizeAndSwap - выравнивание и перестановка плиток из
// контейнера (операции модели применяются и перерисовываются).
func Test_Tiles_EqualizeAndSwap(t *testing.T) {
	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-1"))
	w2 := newTileTerminal(t, 20, 10)
	require.NoError(t, tiles.Attach(w2, "pane-2"))

	root := tiles.Tree().Root.(*Split)
	root.Ratio = 0.2
	tiles.Equalize()
	require.Equal(t, 0.5, tiles.Tree().Root.(*Split).Ratio)

	require.NoError(t, tiles.Swap("pane-1", "pane-2"))
	require.Equal(t, []PaneID{"pane-2", "pane-1"}, tiles.IDs())
	require.True(t, tiles.Panes()[0] == w2, "виджеты следуют за id")
}

// Test_Tiles_RefreshTheme - Refresh перекрашивает разделители (цвет
// темы), не ломая раскладку.
func Test_Tiles_RefreshTheme(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-1"))
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-2"))
	tiles.Container().Resize(fyne.NewSize(300, 200))
	tiles.Refresh()
	require.Equal(t, 2, tiles.Count())
}

// Test_Tiles_ErrorsNewPane - NewPane без StartSession и пустой Attach не
// паникуют (fail-closed).
func Test_Tiles_ErrorsNewPane(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	tiles, err := NewTiles(TilesConfig{
		WidgetConfig: func(term *vt.Terminal) Config {
			return Config{Terminal: term}
		},
	})
	require.NoError(t, err)
	_, err = tiles.NewPane(SplitH)
	require.True(t, errors.Is(err, ErrBadConfig), "%v", err)

	_, err = NewTiles(TilesConfig{})
	require.True(t, errors.Is(err, ErrBadConfig))
}

// minFloat - минимум двух float32 (для проверок пересечений).
func minFloat(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

// Test_Terminal_SetOnFocus - уведомление о фокусе вызывается один раз и
// отключается nil (используется контейнером плиток).
func Test_Terminal_SetOnFocus(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	w := newTileTerminal(t, 20, 10)
	got := 0
	w.SetOnFocus(func() { got++ })
	w.FocusGained()
	require.Equal(t, 1, got)
	w.FocusLost()
	require.Equal(t, 1, got, "потеря фокуса уведомление не вызывает")

	w.SetOnFocus(nil)
	w.FocusGained()
	require.Equal(t, 1, got, "nil отключает уведомление")
}

// Test_Tiles_DragRatio - пересчёт доли по смещению: направление, минимумы
// в долях и запрет при нехватке места (SPEC U4/L4, P3).
func Test_Tiles_DragRatio(t *testing.T) {
	// Вправо на 50 px при доступных 196 px: доля растёт.
	r, ok := dragRatio(0.5, 50, 196, 0, 0)
	require.True(t, ok)
	require.True(t, math.Abs(r-(0.5+50.0/196.0)) < 1e-9, "%v", r)

	// Влево - уменьшается.
	r, ok = dragRatio(0.5, -50, 196, 0, 0)
	require.True(t, ok)
	require.True(t, math.Abs(r-(0.5-50.0/196.0)) < 1e-9, "%v", r)

	// Выход за MinRatio/MaxRatio ограничивается.
	r, _ = dragRatio(0.5, 10000, 196, 0, 0)
	require.Equal(t, MaxRatio, r)
	r, _ = dragRatio(0.5, -10000, 196, 0, 0)
	require.Equal(t, MinRatio, r)

	// Минимумы детей: доля упирается в них.
	r, ok = dragRatio(0.5, -10000, 200, 0.4, 0.2)
	require.True(t, ok)
	require.Equal(t, 0.4, r, "левая плитка не уже минимума")
	r, ok = dragRatio(0.5, 10000, 200, 0.4, 0.3)
	require.True(t, ok)
	require.Equal(t, 0.7, r, "правая плитка не уже минимума")

	// Места меньше суммы минимумов - двигать нельзя.
	_, ok = dragRatio(0.5, 10, 200, 0.7, 0.4)
	require.False(t, ok)
	_, ok = dragRatio(0.5, 10, 0, 0, 0)
	require.False(t, ok)
	// Некорректные значения не «отравляют» долю.
	_, ok = dragRatio(0.5, math.Inf(1), 196, 0, 0)
	require.False(t, ok)
}

// Test_Tiles_DividerDrag - перетаскивание разделителя мышью: доли
// меняются, плитки остаются в окне и не уже минимума; DragEnd завершает.
func Test_Tiles_DividerDrag(t *testing.T) {
	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-1"))
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-2"))

	size := fyne.NewSize(400, 240)
	tiles.Container().Resize(size)
	panes := tiles.Panes()
	div := tiles.root.Objects[1].(*tileDivider)
	require.Equal(t, desktop.HResizeCursor, div.Cursor())
	require.Equal(t, float32(400), div.extent, "размер сплита по оси")

	// Вправо на 50 px: первая плитка шире, сумма прежняя.
	w1 := panes[0].Size().Width
	div.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(50, 0)})
	require.True(t, panes[0].Size().Width > w1, "граница поехала вправо")
	require.Equal(t, float32(size.Width),
		panes[0].Size().Width+tiles.DividerSize()+panes[1].Size().Width+
			2*float32(2*PaneInset))
	div.DragEnd()

	// Утащить далеко влево: левая плитка не уже своего минимума.
	div.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(-10000, 0)})
	div.DragEnd()
	require.True(t, panes[0].Size().Width >= panes[0].MinSize().Width-1,
		"минимум левой плитки соблюдён: %v < %v",
		panes[0].Size().Width, panes[0].MinSize().Width)

	// И далеко вправо: правая не уже минимума, сумма прежняя.
	div.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(10000, 0)})
	div.DragEnd()
	require.True(t, panes[1].Size().Width >= panes[1].MinSize().Width-1,
		"минимум правой плитки соблюдён")
	require.Equal(t, float32(size.Width),
		panes[0].Size().Width+tiles.DividerSize()+panes[1].Size().Width+
			2*float32(2*PaneInset))
}

// Test_Tiles_DividerVerticalAndEqualize - вертикальный разделитель тянется
// по Y (курсор VResize), двойной клик выравнивает доли.
func Test_Tiles_DividerVerticalAndEqualize(t *testing.T) {
	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-1"))
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-2"))

	// Сделать сплит вертикальным (тест модели без API приложения).
	tiles.mu.Lock()
	root := tiles.layout.Root.(*Split)
	root.Orient = SplitV
	root.Ratio = 0.2
	tiles.mu.Unlock()
	tiles.rebuild()
	tiles.Container().Resize(fyne.NewSize(300, 400))

	div := tiles.root.Objects[1].(*tileDivider)
	require.Equal(t, desktop.VResizeCursor, div.Cursor())
	panes := tiles.Panes()
	h1 := panes[0].Size().Height
	div.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(0, 60)})
	require.True(t, panes[0].Size().Height > h1, "граница поехала вниз")
	div.DragEnd()

	// Двойной клик - все доли 0.5.
	root.Ratio = 0.2
	div.DoubleTapped(&fyne.PointEvent{})
	require.Equal(t, 0.5, tiles.Tree().Root.(*Split).Ratio)
}

// Test_Tiles_DividerHitArea - зона захвата не меньше DividerHit, видимая
// линия - из конфигурации; разделитель - отдельный Draggable-виджет.
func Test_Tiles_DividerHitArea(t *testing.T) {
	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-1"))
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-2"))
	tiles.Container().Resize(fyne.NewSize(300, 200))

	div := tiles.root.Objects[1].(*tileDivider)
	require.Equal(t, float32(DefaultDivider), div.visual, "видимая линия тонкая")
	require.True(t, div.hit >= DividerHit, "зона захвата >= %d px", DividerHit)
	// Объект (зона захвата) шире видимой линии - легко попасть мышью.
	require.Equal(t, float32(DividerHit), div.Size().Width)

	var _ fyne.Draggable = div
	var _ fyne.DoubleTappable = div
	var _ desktop.Cursorable = div
}

// Test_Tiles_Move - перенос плитки через контейнер: swap и сплит целью,
// виджеты следуют за идентификаторами, раскладка перерисовывается.
func Test_Tiles_Move(t *testing.T) {
	tiles := newTestTiles(t)
	w1 := newTileTerminal(t, 20, 10)
	w2 := newTileTerminal(t, 20, 10)
	require.NoError(t, tiles.Attach(w1, "pane-1"))
	require.NoError(t, tiles.Attach(w2, "pane-2"))
	size := fyne.NewSize(400, 240)
	tiles.Container().Resize(size)

	// swap: виджеты меняются местами (за id).
	require.NoError(t, tiles.Move("pane-1", "pane-2", DropCenter))
	require.Equal(t, []PaneID{"pane-2", "pane-1"}, tiles.IDs())
	require.True(t, tiles.Panes()[0] == w2)
	require.True(t, tiles.Panes()[1] == w1)

	// Сплит влево: порядок плиток, все в окне.
	require.NoError(t, tiles.Move("pane-2", "pane-1", DropLeft))
	require.Equal(t, []PaneID{"pane-2", "pane-1"}, tiles.IDs())
	require.Equal(t, 2, tiles.Count())
	tiles.Container().Resize(size)
	require.Equal(t, float32(size.Width),
		tiles.Panes()[0].Size().Width+tiles.DividerSize()+
			tiles.Panes()[1].Size().Width+2*float32(2*PaneInset))

	// Ошибки: нет плитки/зоны, пустой контейнер.
	require.ErrorIs(t, tiles.Move("nope", "pane-1", DropCenter),
		ErrPaneNotFound)
	require.ErrorIs(t, tiles.Move("pane-1", "pane-2", DropZone(42)),
		ErrBadLayout)
	require.NoError(t, tiles.Move("pane-1", "pane-1", DropRight),
		"from == to - без изменений")
}

// Test_Tiles_Grip - ручка «три точки» активной плитки: видна и при ОДНОЙ
// плите (это индикатор режима и вход в меню, SPEC U10), при двух - стоит в
// правом верхнем углу активной; тащить можно только за неё
// (SPEC U4/L4, решение Q4).
func Test_Tiles_Grip(t *testing.T) {
	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-1"))
	tiles.Container().Resize(fyne.NewSize(400, 240))
	require.True(t, tiles.grip.Visible(),
		"при одной плите ручка остаётся: индикатор режима/меню")

	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-2"))
	tiles.Container().Resize(fyne.NewSize(400, 240))
	require.True(t, tiles.grip.Visible())
	// Сторона - от темы (иконка + отступы), но не меньше GripSize
	// (баг 0087: фиксированные 24 px обрезали иконку при масштабе).
	side := tiles.grip.Size()
	require.True(t, side.Width >= GripSize && side.Height >= GripSize,
		"ручка не микрокнопка: %v", side)

	panes := tiles.Panes()
	active := panes[1] // активна последняя (pane-2)
	wantX := active.Position().X + active.Size().Width - side.Width - GripInset
	wantY := active.Position().Y + GripInset
	require.Equal(t, wantX, tiles.grip.Position().X, "ручка справа сверху")
	require.Equal(t, wantY, tiles.grip.Position().Y)
	require.Equal(t, desktop.PointerCursor, tiles.grip.Cursor())

	var _ fyne.Draggable = tiles.grip
	var _ desktop.Cursorable = tiles.grip
}

// Test_Tiles_DropSwap - перетаскивание за ручку на середину другой плитки
// подсвечивает цель и по отпусканию меняет плитки местами.
func Test_Tiles_DropSwap(t *testing.T) {
	tiles := newTestTiles(t)
	for _, id := range []string{"pane-1", "pane-2", "pane-3"} {
		require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10),
			PaneID(id)))
	}
	tiles.Container().Resize(fyne.NewSize(600, 300))
	require.Equal(t, []PaneID{"pane-1", "pane-2", "pane-3"}, tiles.IDs())

	// Тащим активную pane-3 на центр pane-1.
	require.NoError(t, tiles.Select("pane-3"))
	p1 := tiles.Panes()[0]
	center1 := fyne.NewPos(
		p1.Position().X+p1.Size().Width/2,
		p1.Position().Y+p1.Size().Height/2)
	tiles.updateDropTarget(center1)
	require.True(t, tiles.dragging)
	require.Equal(t, PaneID("pane-1"), tiles.dropTarget)
	require.Equal(t, DropCenter, tiles.dropZone)
	require.True(t, tiles.drop.Visible(), "цель подсвечена")
	require.Equal(t, p1.Size(), tiles.drop.Size(), "центр - вся плитка")

	tiles.finishDrop()
	require.Equal(t, []PaneID{"pane-3", "pane-2", "pane-1"}, tiles.IDs(),
		"swap по центру")
	require.True(t, !tiles.drop.Visible(), "подсветка убрана")
}

// Test_Tiles_DropSplit - перетаскивание на край другой плитки даёт сплит
// в эту сторону, подсветка - половина цели.
func Test_Tiles_DropSplit(t *testing.T) {
	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-1"))
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-2"))
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-3"))
	tiles.Container().Resize(fyne.NewSize(600, 300))
	require.Equal(t, []PaneID{"pane-1", "pane-2", "pane-3"}, tiles.IDs())

	// Тащим pane-1 на правый край pane-3: p1 встаёт справа от p3.
	require.NoError(t, tiles.Select("pane-1"))
	p3 := tiles.Panes()[2]
	right := fyne.NewPos(p3.Position().X+p3.Size().Width-3,
		p3.Position().Y+p3.Size().Height/2)
	tiles.updateDropTarget(right)
	require.Equal(t, PaneID("pane-3"), tiles.dropTarget)
	require.Equal(t, DropRight, tiles.dropZone)
	require.Equal(t, p3.Size().Width/2, tiles.drop.Size().Width,
		"подсветка - половина цели")

	// Перетаскивание на себя/вне плиток отменяет операцию.
	tiles.updateDropTarget(fyne.NewPos(-100, -100))
	require.False(t, tiles.dragging, "вне плиток - отмена")
	require.False(t, tiles.drop.Visible())
	tiles.finishDrop()
	require.Equal(t, []PaneID{"pane-1", "pane-2", "pane-3"}, tiles.IDs())

	p1 := tiles.Panes()[0]
	tiles.updateDropTarget(fyne.NewPos(
		p1.Position().X+p1.Size().Width/2,
		p1.Position().Y+p1.Size().Height/2))
	require.False(t, tiles.dragging, "на себя - отмена")
	tiles.finishDrop()
	require.Equal(t, []PaneID{"pane-1", "pane-2", "pane-3"}, tiles.IDs())

	// Повторяем приём на правый край p3 - применяется.
	tiles.updateDropTarget(right)
	require.True(t, tiles.dragging)
	tiles.finishDrop()
	require.Equal(t, []PaneID{"pane-2", "pane-3", "pane-1"}, tiles.IDs(),
		"pane-1 справа от pane-3")
}

// Test_Tiles_DropZoneRect - геометрия подсветки зон приёма.
func Test_Tiles_DropZoneRect(t *testing.T) {
	target := tileRect{Pos: fyne.NewPos(100, 50),
		Size: fyne.NewSize(200, 100)}
	full := zoneRect(target, DropCenter)
	require.Equal(t, target, full)
	left := zoneRect(target, DropLeft)
	require.Equal(t, float32(100), left.Pos.X)
	require.Equal(t, float32(100), left.Size.Width)
	right := zoneRect(target, DropRight)
	require.Equal(t, float32(200), right.Pos.X)
	require.Equal(t, float32(100), right.Size.Width)
	top := zoneRect(target, DropTop)
	require.Equal(t, float32(50), top.Size.Height)
	bottom := zoneRect(target, DropBottom)
	require.Equal(t, float32(100), bottom.Pos.Y)
	require.Equal(t, float32(50), bottom.Size.Height)
}

// Test_Tiles_CloseRelayout - после закрытия плитки оставшаяся занимает
// ВСЁ окно (Fyne не вызывает Layout без изменения размера контейнера).
func Test_Tiles_CloseRelayout(t *testing.T) {
	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-1"))
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-2"))
	size := fyne.NewSize(400, 240)
	tiles.Container().Resize(size)

	require.NoError(t, tiles.ClosePane("pane-2"))
	require.Equal(t, 1, tiles.Count())
	left := tiles.Active()
	require.NotNil(t, left)
	require.Equal(t, size, left.Size(),
		"оставшаяся плитка занимает всё окно (отступа нет — как вкладка)")
	// Разделитель тоже убран (объектов: плитка + ручка + рамка + подсветка).
	require.Equal(t, 4, len(tiles.root.Objects))
}

// Test_Tiles_DividerIndependent - перетаскивание одного разделителя в
// сетке 2x2 меняет только его сплит; соседний разделитель и доли других
// узлов остаются прежними (регресс «двигаются обе границы»).
func Test_Tiles_DividerIndependent(t *testing.T) {
	tiles := newTestTiles(t)
	items := []PaneItem{
		{ID: "a", Widget: newTileTerminal(t, 20, 10)},
		{ID: "b", Widget: newTileTerminal(t, 20, 10)},
		{ID: "c", Widget: newTileTerminal(t, 20, 10)},
		{ID: "d", Widget: newTileTerminal(t, 20, 10)},
	}
	require.NoError(t, tiles.AttachAll(items, "2x2"))
	tiles.Container().Resize(fyne.NewSize(600, 400))

	root := tiles.Tree().Root.(*Split) // H( V(a,b), V(c,d) )
	left := root.A.(*Split)
	right := root.B.(*Split)
	require.Equal(t, 0.5, root.Ratio)
	require.Equal(t, 0.5, left.Ratio)
	require.Equal(t, 0.5, right.Ratio)

	// Каталог 2x2: V(H(a,b), H(c,d)) - верхняя строка left/right.
	// Находим разделитель ВЕРХНЕЙ строки (вертикальная линия, SplitH).
	var topDiv *tileDivider
	for _, obj := range tiles.root.Objects {
		d, ok := obj.(*tileDivider)
		if ok && d.orient == SplitH && len(d.path) == 1 && !d.path[0] {
			topDiv = d
		}
	}
	require.NotNil(t, topDiv, "нет разделителя верхней строки")

	topDiv.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(40, 0)})
	topDiv.DragEnd()

	require.NotEqual(t, 0.5, left.Ratio, "верхняя граница сдвинулась")
	require.Equal(t, 0.5, root.Ratio, "общая граница строк не тронута")
	require.Equal(t, 0.5, right.Ratio, "нижняя граница не тронута")

	// Зеркально: нижняя строка.
	var bottomDiv *tileDivider
	for _, obj := range tiles.root.Objects {
		d, ok := obj.(*tileDivider)
		if ok && d.orient == SplitH && len(d.path) == 1 && d.path[0] {
			bottomDiv = d
		}
	}
	require.NotNil(t, bottomDiv, "нет разделителя нижней строки")
	bottomDiv.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(-40, 0)})
	bottomDiv.DragEnd()
	require.NotEqual(t, 0.5, right.Ratio, "нижняя граница сдвинулась")
	require.NotEqual(t, 0.5, left.Ratio, "верхняя сохранила своё значение")
	require.Equal(t, 0.5, root.Ratio, "общая граница не тронута")
}

// Test_Tiles_NewPaneWatch - новая плитка (NewPane) имеет сторож сеанса:
// после ClosePane процесс переиспользуется (нет зомби). Регресс
// 2026.11.19: у плиток из Ctrl+Shift+E сторож не ставился, закрытая
// плитка оставалась зомби и «не закрывалась».
func Test_Tiles_NewPaneWatch(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	var sessions []*testTabSession
	tiles, err := NewTiles(TilesConfig{
		WidgetConfig: func(term *vt.Terminal) Config {
			return Config{Terminal: term}
		},
		StartSession: func(cols, rows int) (Session, error) {
			s := newTestTabSession(cols, rows)
			sessions = append(sessions, s)
			return s, nil
		},
	})
	require.NoError(t, err)
	_, err = tiles.NewPane(SplitH)
	require.NoError(t, err)
	_, err = tiles.NewPane(SplitV)
	require.NoError(t, err)
	require.Equal(t, 2, len(sessions))

	last := sessions[len(sessions)-1]
	require.NoError(t, tiles.ClosePane(tiles.ActiveID()))
	// watchPane закрывает сеанс и ждёт его (Wait) - done закрыт.
	select {
	case <-last.done:
	case <-time.After(time.Second):
		t.Fatal("сеанс новой плитки не закрыт/не переиспользован")
	}
}

// Test_Tiles_ClickFocusesPane - клик по плитке делает её активной и
// передаёт ей клавиатурный фокус (регресс 2026.11.20: ввод при двух
// плитках уходил в первую, клик по второй ничего не менял).
func Test_Tiles_ClickFocusesPane(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-1"))
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-2"))
	win := test.NewWindow(tiles.Container())
	t.Cleanup(win.Close)
	win.Resize(fyne.NewSize(400, 240))

	require.NoError(t, tiles.Select("pane-1"))
	first := tiles.Active()
	require.True(t, win.Canvas().Focused() == fyne.Focusable(first),
		"фокус у первой плитки")

	// Клик по второй плитке: фокус и активная плитка меняются.
	second := tiles.Panes()[1]
	second.Tapped(&fyne.PointEvent{Position: fyne.NewPos(10, 10)})
	require.Equal(t, PaneID("pane-2"), tiles.ActiveID(),
		"клик активирует плитку")
	require.True(t, win.Canvas().Focused() == fyne.Focusable(second),
		"фокус клавиатуры у второй плитки")
	require.True(t, tiles.Active() == second)
}

// Test_Tiles_CatalogLayouts - применение/циклическое переключение
// раскладок каталога сохраняет плитки, сеансы, заголовки и активную
// плитку (SPEC U4/L2/L11).
func Test_Tiles_CatalogLayouts(t *testing.T) {
	tiles := newTestTiles(t)
	items := []PaneItem{
		{ID: "a", Widget: newTileTerminal(t, 20, 10)},
		{ID: "b", Widget: newTileTerminal(t, 20, 10)},
		{ID: "c", Widget: newTileTerminal(t, 20, 10)},
		{ID: "d", Widget: newTileTerminal(t, 20, 10)},
	}
	require.NoError(t, tiles.AttachAll(items, "2x2"))
	require.Equal(t, "2x2", tiles.LayoutVariant())
	// «tiled» для 4 плиток строит ТУ ЖЕ сетку, поэтому после дедупликации
	// по форме остаётся один вариант: переключать нечего (раньше второе
	// имя давало «холостое» нажатие, баг 2026.11.20).
	require.Equal(t, []string{"2x2"}, tiles.LayoutVariants())
	require.NoError(t, tiles.Select("c"))
	variant, err := tiles.CycleLayout(+1)
	require.NoError(t, err)
	require.Equal(t, "2x2", variant)
	require.Equal(t, 4, tiles.Count())
	require.Equal(t, PaneID("c"), tiles.ActiveID())

	// 5 плиток: несколько раскладок, переключение по кругу.
	_, err = tiles.NewPane(SplitH)
	require.NoError(t, err)
	newID := tiles.ActiveID()
	require.Equal(t, 5, tiles.Count())
	variants := tiles.LayoutVariants()
	require.True(t, len(variants) >= 3, "у 5 плиток несколько раскладок")
	require.Equal(t, "", tiles.LayoutVariant(), "после NewPane - без variant")

	// После NewPane вариант неизвестен, а форма раскладки уже совпадает с
	// одним из каталога: первое нажатие сразу переходит к ДРУГОЙ форме
	// (раньше брался variants[0] и нажатие могло «ничего не менять»).
	first, err := tiles.CycleLayout(+1)
	require.NoError(t, err)
	require.Contains(t, variants, first)
	second, err := tiles.CycleLayout(+1)
	require.NoError(t, err)
	require.Contains(t, variants, second)
	require.NotEqual(t, first, second)
	require.Equal(t, 5, tiles.Count(), "плитки не потеряны")
	require.Equal(t, items[0].Widget, tiles.Panes()[0], "порядок/виджеты")

	// Заголовки переносятся (дерево может быть вложенным - ищем плитку).
	tiles.mu.Lock()
	if tp, ok := FindPane(tiles.layout.Root, "a"); ok {
		tp.Title = "main"
	}
	tiles.mu.Unlock()
	require.NoError(t, tiles.ApplyLayout(variants[2]))
	p, ok := FindPane(tiles.Tree().Root, "a")
	require.True(t, ok)
	require.Equal(t, "main", p.Title, "заголовок сохранён при смене раскладки")

	// Активная плитка сохраняется.
	require.Equal(t, newID, tiles.ActiveID())
}

// Test_Tiles_MoveActiveTo - перемещение плиток «теми же клавишами, что и
// вкладки»: позиция в DFS, активность следует, за край - false.
func Test_Tiles_MoveActiveTo(t *testing.T) {
	tiles := newTestTiles(t)
	items := []PaneItem{
		{ID: "a", Widget: newTileTerminal(t, 20, 10)},
		{ID: "b", Widget: newTileTerminal(t, 20, 10)},
		{ID: "c", Widget: newTileTerminal(t, 20, 10)},
		{ID: "d", Widget: newTileTerminal(t, 20, 10)},
	}
	require.NoError(t, tiles.AttachAll(items, "2x2"))
	require.NoError(t, tiles.Select("a"))

	require.True(t, tiles.MoveActiveBy(+1))
	require.Equal(t, []PaneID{"b", "a", "c", "d"}, tiles.IDs())
	require.Equal(t, PaneID("a"), tiles.ActiveID())
	require.True(t, tiles.MoveActiveTo(3))
	require.Equal(t, []PaneID{"b", "c", "d", "a"}, tiles.IDs())
	require.Equal(t, PaneID("a"), tiles.ActiveID())
	require.False(t, tiles.MoveActiveBy(+1), "за край не уезжает")
	require.True(t, tiles.MoveActiveBy(-2))
	require.Equal(t, []PaneID{"b", "a", "c", "d"}, tiles.IDs())
}

// Test_Tiles_ResizeActive - размер активной плитки с клавиатуры на ±1
// клетку: меняется доля ближайшего сплита нужной ориентации, активная
// плитка сохраняется, за минимум не уходит (SPEC U4/L12).
func Test_Tiles_ResizeActive(t *testing.T) {
	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-1"))
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-2"))
	tiles.Container().Resize(fyne.NewSize(400, 240))
	require.NoError(t, tiles.Select("pane-1"))

	root := tiles.Tree().Root.(*Split)
	start := root.Ratio
	require.True(t, tiles.ResizeActive(+1, 0), "вправо на клетку")
	require.True(t, root.Ratio > start, "доля левой плитки выросла")
	require.Equal(t, PaneID("pane-1"), tiles.ActiveID())

	// Много шагов влево: доля упирается в минимум, а не в 0.
	for i := 0; i < 100; i++ {
		tiles.ResizeActive(-1, 0)
	}
	require.True(t, root.Ratio >= MinRatio, "минимум соблюдён")
	require.True(t, tiles.Panes()[0].Size().Width >=
		tiles.Panes()[0].MinSize().Width-1)

	// Нет сплита нужной ориентации - false (приложение меняет окно).
	one := newTestTiles(t)
	require.NoError(t, one.Attach(newTileTerminal(t, 20, 10), "pane-1"))
	one.Container().Resize(fyne.NewSize(200, 100))
	require.False(t, one.ResizeActive(0, +1))
}

// Test_Tiles_ResizeDividerDirection - стрелка ДВИГАЕТ границу в свою
// сторону, а не растит активную плитку: Down опускает горизонтальную
// границу, Up поднимает, Right двигает вертикальную вправо, Left - влево.
// Поэтому для плитки НАД границей Down её растит, а для плитки ПОД
// границей - уменьшает (требование пользователя 2026.11.20).
func Test_Tiles_ResizeDividerDirection(t *testing.T) {
	tiles := newTestTiles(t)
	items := []PaneItem{
		{ID: "a", Widget: newTileTerminal(t, 20, 10)},
		{ID: "b", Widget: newTileTerminal(t, 20, 10)},
		{ID: "c", Widget: newTileTerminal(t, 20, 10)},
		{ID: "d", Widget: newTileTerminal(t, 20, 10)},
	}
	require.NoError(t, tiles.AttachAll(items, "2x2"))
	tiles.Container().Resize(fyne.NewSize(600, 400))
	root := tiles.Tree().Root.(*Split) // V(H(a,b), H(c,d))

	// Активна ВЕРХНЯЯ плитка a: Down опускает границу - верхний ряд
	// выше, плитка растёт.
	require.NoError(t, tiles.Select("a"))
	h := tiles.Panes()[0].Size().Height
	require.True(t, tiles.ResizeActive(0, +1))
	require.True(t, tiles.Panes()[0].Size().Height > h,
		"Down опускает границу: верхняя плитка выросла")

	// Активна НИЖНЯЯ плитка c: та же граница опускается - нижний ряд
	// ниже, плитка уменьшается.
	require.NoError(t, tiles.Select("c"))
	h = tiles.Panes()[2].Size().Height
	require.True(t, tiles.ResizeActive(0, +1))
	require.True(t, tiles.Panes()[2].Size().Height < h,
		"Down опускает границу: нижняя плитка уменьшилась")

	// Up поднимает границу: нижняя плитка снова растёт.
	h = tiles.Panes()[2].Size().Height
	require.True(t, tiles.ResizeActive(0, -1))
	require.True(t, tiles.Panes()[2].Size().Height > h,
		"Up поднимает границу: нижняя плитка выросла")

	// Right двигает вертикальную границу вправо: правая плитка b
	// уменьшается, левая a растёт.
	require.NoError(t, tiles.Select("b"))
	w := tiles.Panes()[1].Size().Width
	require.True(t, tiles.ResizeActive(+1, 0))
	require.True(t, tiles.Panes()[1].Size().Width < w,
		"Right двигает границу вправо: правая плитка уменьшилась")
	require.True(t, root.Ratio > 0)
}

// Test_Tiles_GripMenu - клик по ручке активной плитки открывает меню
// (drag - перемещение); размер ручки заметный, а не микропиксель.
func Test_Tiles_GripMenu(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	var got *Terminal
	tiles, err := NewTiles(TilesConfig{
		WidgetConfig: func(term *vt.Terminal) Config {
			return Config{Terminal: term}
		},
		StartSession: func(cols, rows int) (Session, error) {
			return newTestTabSession(cols, rows), nil
		},
		OnGripMenu: func(w *Terminal, pos fyne.Position) { got = w },
	})
	require.NoError(t, err)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-1"))
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-2"))
	tiles.Container().Resize(fyne.NewSize(400, 240))
	require.True(t, tiles.grip.Visible())
	require.True(t, tiles.grip.Size().Width >= GripSize,
		"ручка не микрокнопка: %v", tiles.grip.Size())
	require.True(t, GripSize >= 20, "ручка не микрокнопка")
	require.NotNil(t, tiles.grip, "клик - меню плитки")

	test.Tap(tiles.grip)
	require.NotNil(t, got)
	require.True(t, got == tiles.Active(), "меню активной плитки")
}

// Test_Tiles_ActiveFrameTheme - рамка активной плитки берётся из темы
// ТЕРМИНАЛА (TabActiveFg), а не из глобальной Fyne: видна на любой
// палитре (SPEC U4/L10).
func Test_Tiles_ActiveFrameTheme(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	gost, _ := vt.BuiltinTheme("gost")
	_ = gost.Build()
	tiles, err := NewTiles(TilesConfig{
		WidgetConfig: func(term *vt.Terminal) Config {
			return Config{Terminal: term, Theme: gost}
		},
		StartSession: func(cols, rows int) (Session, error) {
			return newTestTabSession(cols, rows), nil
		},
	})
	require.NoError(t, err)
	mk := func() *Terminal {
		term, err := vt.New(20, 10)
		require.NoError(t, err)
		w, err := NewTerminal(Config{Terminal: term, Theme: gost})
		require.NoError(t, err)
		return w
	}
	require.NoError(t, tiles.Attach(mk(), "pane-1"))
	require.NoError(t, tiles.Attach(mk(), "pane-2"))
	tiles.Container().Resize(fyne.NewSize(400, 240))
	require.NoError(t, tiles.Select("pane-2"))
	require.NotNil(t, tiles.highlight)
	require.Equal(t, gost.TabActiveFg, tiles.highlight.StrokeColor,
		"рамка активной плитки - TabActiveFg темы (светлая/контрастная)")
	require.Equal(t, float32(ActivePaneStroke), tiles.highlight.StrokeWidth)
}

// Test_Tiles_AppendPaneEnd - AppendPane добавляет плитку В КОНЕЦ
// раскладки (после последней в порядке обхода), делает её активной и не
// разбивает прежнюю активную (SPEC U4/L12: Ctrl+Shift+T = новая плитка,
// как новая вкладка в режиме вкладок).
func Test_Tiles_AppendPaneEnd(t *testing.T) {
	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-1"))
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-2"))
	require.NoError(t, tiles.Select("pane-1"))

	w, err := tiles.AppendPane(SplitH)
	require.NoError(t, err)
	require.NotNil(t, w)

	ids := tiles.IDs()
	require.Len(t, ids, 3)
	require.Equal(t, PaneID("pane-1"), ids[0])
	require.Equal(t, PaneID("pane-2"), ids[1])
	require.Equal(t, tiles.ActiveID(), ids[2], "новая плитка в конце и активна")
	require.NotEqual(t, PaneID("pane-1"), tiles.ActiveID())

	// Дерево: H(pane-1, H(pane-2, new)) - вторая плитка разделена, а не
	// первая (активная).
	root := tiles.Tree().Root.(*Split)
	require.Equal(t, PaneID("pane-1"), root.A.(*Pane).ID)
	inner := root.B.(*Split)
	require.Equal(t, PaneID("pane-2"), inner.A.(*Pane).ID)
	require.Equal(t, ids[2], inner.B.(*Pane).ID)

	// Первая AppendPane при пустом дереве создаёт корень.
	empty := newTestTiles(t)
	first, err := empty.AppendPane(SplitH)
	require.NoError(t, err)
	require.NotNil(t, first)
	require.Len(t, empty.IDs(), 1)
}

// Test_Tiles_AddPane - Ctrl+Shift+T в плитках: новая плитка В КОНЦЕ,
// существующая раскладка НЕ пересобирается (плитки остаются на местах,
// добавляется одна), каталог раскладок - это Ctrl+Shift+L (SPEC U4/L13,
// doc/history/tiles-layouts/tiles.txt).
func Test_Tiles_AddPane(t *testing.T) {
	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-1"))
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-2"))
	tiles.Container().Resize(fyne.NewSize(400, 240))
	require.NoError(t, tiles.Select("pane-1"))
	before := tiles.Panes()[0]
	beforePos := before.Position()

	w, err := tiles.AddPane("")
	require.NoError(t, err)
	require.NotNil(t, w)

	ids := tiles.IDs()
	require.Len(t, ids, 3)
	require.Equal(t, []PaneID{"pane-1", "pane-2", tiles.ActiveID()}, ids,
		"новая плитка - последняя, порядок прежних сохранён")
	require.Equal(t, before, tiles.Panes()[0], "первая плитка - та же")
	require.Equal(t, beforePos, before.Position(),
		"существующая плитка не переехала")
	// Раскладка собрана вручную (добавлением), а не из каталога.
	require.Equal(t, "", tiles.LayoutVariant())

	// Каталог применяется отдельным действием (Ctrl+Shift+L).
	first, err := tiles.CycleLayout(+1)
	require.NoError(t, err)
	require.NotEqual(t, "", first)
	require.Contains(t, LayoutVariants(3), first)
}

// Test_Tiles_GripIsModeIndicator - «три точки» в правом верхнем углу -
// это РУЧКА активной плитки (меню плитки + перетаскивание). Отдельной
// кнопки-индикатора нет: раньше их было ДВЕ с одной иконкой, и в углу
// появлялось то две, то ни одной (баг 2026.11.20). Ручка видна и при ОДНОЙ
// плите - тогда это единственный признак режима и вход в меню (SPEC U10).
func Test_Tiles_GripIsModeIndicator(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	var got *Terminal
	tiles, err := NewTiles(TilesConfig{
		WidgetConfig: func(term *vt.Terminal) Config {
			return Config{Terminal: term}
		},
		StartSession: func(cols, rows int) (Session, error) {
			return newTestTabSession(cols, rows), nil
		},
		OnGripMenu: func(w *Terminal, _ fyne.Position) { got = w },
	})
	require.NoError(t, err)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-1"))
	tiles.Container().Resize(fyne.NewSize(400, 300))

	require.True(t, tiles.grip.Visible(), "ручка видна при одной плите")
	pos := tiles.grip.Position()
	require.True(t, pos.X+pos.X < 0 || pos.X > 0)
	// Ручка в правом верхнем углу: правее середины и у верхнего края.
	require.True(t, pos.X > 200, "правая половина окна: %v", pos)
	require.True(t, pos.Y < 40, "верхний край: %v", pos.Y)

	// Клик по ручке открывает меню плитки.
	test.Tap(tiles.grip)
	require.NotNil(t, got, "меню плитки у ручки")
	require.Equal(t, PaneID("pane-1"), tiles.ActiveID())

	// Вторая плитка: ручка переезжает в правый верх активной.
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-2"))
	require.True(t, tiles.grip.Visible())
}

// Test_Tiles_CycleLayoutNoDoublePress - регресс 2026.11.20: при двух
// плитках Ctrl+Shift+L (layout-cycle) иногда «не менял» раскладку, и
// нажимать приходилось дважды. Причины: (1) при неизвестном variant
// брался variants[0], форма которого могла совпадать с текущей;
// (2) в каталоге есть варианты ОДНОЙ формы. Теперь переход идёт к
// следующему варианту с ДРУГОЙ формой, каждое нажатие видно.
func Test_Tiles_CycleLayoutNoDoublePress(t *testing.T) {
	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "a"))
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "b"))
	require.Equal(t, "", tiles.LayoutVariant(), "раскладка собрана вручную")

	shape := func() Orient {
		sp, ok := tiles.Tree().Root.(*Split)
		require.True(t, ok, "корень - сплит")
		return sp.Orient
	}
	before := shape()
	first, err := tiles.CycleLayout(+1)
	require.NoError(t, err)
	require.NotEqual(t, before, shape(),
		"первое нажатие МЕНЯЕТ форму раскладки")
	require.Equal(t, first, tiles.LayoutVariant())

	prev := shape()
	second, err := tiles.CycleLayout(+1)
	require.NoError(t, err)
	require.NotEqual(t, first, second, "второе нажатие - следующий вариант")
	require.NotEqual(t, prev, shape(),
		"каждое нажатие меняет ФОРМУ, а не только имя варианта")

	// Обратный ход тоже сразу меняет форму.
	other := shape()
	back, err := tiles.CycleLayout(-1)
	require.NoError(t, err)
	require.NotEqual(t, other, shape(), "обратное нажатие меняет форму")
	require.NotEqual(t, "", back)
}

// Test_Tiles_TitlesToTabs - регресс 2026.11.20: у плитки, созданной в
// режиме плиток (Ctrl+Shift+T), не запоминался заголовок OSC 0/2, и при
// переходе в вкладки заголовок был «bash» вместо заданного оболочкой
// («user@epc:~/work...»). Плитки теперь ведут заголовки (OSC + процесс), а
// перенос во вкладки передаёт их корректно.
func Test_Tiles_TitlesToTabs(t *testing.T) {
	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-1"))
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-2"))

	// Программа во второй плите задаёт заголовок через OSC 2.
	second := tiles.Panes()[1]
	_, err := second.Terminal().Write([]byte("\x1b]2;user@epc:~/work/projA\x07"))
	require.NoError(t, err)
	waitOutput(t, second, "")
	waitTabTitle(t, func() bool {
		return tiles.Panes()[1].Terminal() != nil &&
			tiles.titles["pane-2"] != nil
	})

	items := tiles.DetachAll()
	require.Len(t, items, 2)
	require.Equal(t, "user@epc:~/work/projA", items[1].OSCTitle,
		"OSC-заголовок плитки сохранён")
	require.Equal(t, "user@epc:~/work/projA", items[1].Title)

	tabs := newTestTabs(t)
	require.NoError(t, tabs.AttachAll(items))
	require.Equal(t, "user@epc:~/work/projA", tabs.Titles()[1],
		"заголовок вкладки - из OSC, а не имя процесса")
}

// Test_Tiles_TitleMode - заголовок плитки следует режиму tabs.title-mode
// (SPEC U3 п.7): смена режима пересчитывает уже известные источники, а не
// ждёт следующего OSC.
func Test_Tiles_TitleMode(t *testing.T) {
	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-1"))

	pane := tiles.Panes()[0]
	_, err := pane.Terminal().Write([]byte("\x1b]2;vim main.go\x07"))
	require.NoError(t, err)
	waitTabTitle(t, func() bool {
		return tiles.titles["pane-1"] != nil
	})

	// auto: OSC от программы.
	require.Equal(t, "vim main.go", paneTitleOf(t, tiles, "pane-1"))

	// program: процесса в тестовой плитке нет - заголовок пуст (номер
	// плитки рисуется отдельно, SPEC U9).
	tiles.SetTitleMode(tabtitle.Program)
	require.Equal(t, "", paneTitleOf(t, tiles, "pane-1"))

	// osc: снова заголовок программы.
	tiles.SetTitleMode(tabtitle.OSC)
	require.Equal(t, "vim main.go", paneTitleOf(t, tiles, "pane-1"))
	require.Equal(t, "vim main.go", tiles.titles["pane-1"].display(tabtitle.OSC))
}

// paneTitleOf возвращает Title листа дерева раскладки (видимый заголовок
// плитки).
func paneTitleOf(t *testing.T, tiles *Tiles, id PaneID) string {
	t.Helper()
	p, ok := FindPane(tiles.Tree().Root, id)
	if !ok {
		t.Fatalf("нет плитки %q", id)
	}
	return p.Title
}

// waitTabTitle ждёт выполнения условия cond (OSC приходит из горутины pty).
func waitTabTitle(t *testing.T, cond func() bool) {
	t.Helper()
	for i := 0; i < 200; i++ {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("условие не выполнено за отведённое время")
}

// Test_Tiles_ZoomSemantics - поведение «Увеличить плитку» (SPEC U4/L6):
//   - Zoom разворачивает плитку на всё окно, повторный Zoom её уменьшает;
//   - Unzoom возвращает все плитки (отдельное действие «Уменьшить плитку»);
//   - переключение фокуса (Ctrl+PageUp/Down, Super+стрелки) при зуме ПЕРЕНОСИТ
//     разворот на выбранную плитку, а не снимает его.
func Test_Tiles_ZoomSemantics(t *testing.T) {
	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "a"))
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "b"))
	tiles.Container().Resize(fyne.NewSize(400, 240))

	// Развернуть первую: она занимает всё окно, вторая скрыта.
	require.NoError(t, tiles.Zoom("a"))
	require.Equal(t, PaneID("a"), tiles.Zoomed())
	require.Equal(t, fyne.NewSize(400, 240), tiles.Panes()[0].Size())
	require.False(t, tiles.Panes()[1].Visible(), "вторая плитка скрыта")

	// Повторный Zoom активной разворачивает обратно.
	require.NoError(t, tiles.Zoom("a"))
	require.Equal(t, PaneID(""), tiles.Zoomed())
	require.True(t, tiles.Panes()[1].Visible())

	// Unzoom при обычном виде - false (действие недоступно).
	require.False(t, tiles.Unzoom())

	// Зум + переключение фокуса: разворот переезжает на выбранную плитку.
	require.NoError(t, tiles.Zoom("a"))
	require.NoError(t, tiles.Select("b"))
	require.Equal(t, PaneID("b"), tiles.Zoomed(),
		"переключение при зуме разворачивает ВЫБРАННУЮ плитку")
	require.Equal(t, PaneID("b"), tiles.ActiveID())
	require.Equal(t, fyne.NewSize(400, 240), tiles.Panes()[1].Size(),
		"развёрнутая плитка занимает всё окно")

	// «Уменьшить плитку» возвращает все плитки.
	require.True(t, tiles.Unzoom())
	require.Equal(t, PaneID(""), tiles.Zoomed())
	require.True(t, tiles.Panes()[0].Visible())
	require.True(t, tiles.Panes()[1].Visible())
}

// Test_Tiles_OSCTitleSurvivesMove - регресс 2026.11.20: «вкладки получают
// имя bash» после Ctrl+Shift+T в плитках. Виджет теперь сам помнит
// последний OSC 0/2 (Terminal.LastOSCTitle), и при переносе плитки в
// вкладки заголовок берётся оттуда, даже если контейнер плиток его не
// записал (например, OSC пришёл до подписки/перестройки дерева).
func Test_Tiles_OSCTitleSurvivesMove(t *testing.T) {
	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "a"))
	w, err := tiles.AddPane("")
	require.NoError(t, err)

	// OSC приходит ДО переноса во вкладки.
	_, err = w.Terminal().Write([]byte("\x1b]2;user@epc:~/work/projA\x07"))
	require.NoError(t, err)
	waitTabTitle(t, func() bool { return w.LastOSCTitle() != "" })
	require.Equal(t, "user@epc:~/work/projA", w.LastOSCTitle())

	items := tiles.DetachAll()
	tabs := newTestTabs(t)
	require.NoError(t, tabs.AttachAll(items))
	titles := tabs.Titles()
	require.Contains(t, titles, "user@epc:~/work/projA",
		"вкладка показывает OSC-заголовок, а не «bash»")
}

// Test_Tiles_OneDotsButton - инвариант против «двоения трёх точек»
// (SPEC U10): в контейнере плиток ровно ОДНА кнопка с иконкой «⋯» -
// ручка активной плитки. Раньше рядом с ней жил отдельный индикатор режима
// с той же иконкой, и в зависимости от раскладки/фокуса в углу появлялись
// то две кнопки, то ни одной (баг 2026.11.20).
func Test_Tiles_OneDotsButton(t *testing.T) {
	countDots := func(tiles *Tiles) int {
		n := 0
		for _, o := range tiles.root.Objects {
			switch b := o.(type) {
			case *tileGrip:
				// Ручка плитки: иконка-сетка (2x2) — режим плиток
				// отличается от вкладок, где «⋯» стоит на панели
				// (замечание пользователя 2026.11.21). Иконка рисуется
				// canvas.Image внутри своего рендерера.
				if b.icon != nil && b.icon.Resource == theme.GridIcon() {
					n++
				}
			case *widget.Button:
				if b.Icon == theme.GridIcon() {
					n++
				}
			}
		}
		return n
	}

	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "a"))
	tiles.Container().Resize(fyne.NewSize(400, 240))
	require.Equal(t, 1, countDots(tiles), "одна плитка - одна кнопка «⋯»")

	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "b"))
	tiles.Container().Resize(fyne.NewSize(400, 240))
	require.Equal(t, 1, countDots(tiles), "две плитки - по-прежнему одна")

	// Зум и обратно не добавляют второй кнопки.
	require.NoError(t, tiles.Zoom(tiles.ActiveID()))
	require.Equal(t, 1, countDots(tiles), "при зуме - одна")
	require.True(t, tiles.Unzoom())
	require.Equal(t, 1, countDots(tiles), "после возврата - одна")

	// Перестройка раскладки - тоже одна.
	require.NoError(t, tiles.ApplyLayout("2x1"))
	require.Equal(t, 1, countDots(tiles), "после смены раскладки - одна")
}

// Test_Tiles_MoveNoResizeHint - регресс 2026.11.20: при перестановке
// плиток (Ctrl+Shift+PgUp/PgDn) показывалась плашка размера, хотя размер
// плиток не менялся. Плашка - ТОЛЬКО при изменении размера окна/плитки
// пользователем; программные перестройки раскладки её гасят.
func Test_Tiles_MoveNoResizeHint(t *testing.T) {
	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "a"))
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "b"))
	tiles.Container().Resize(fyne.NewSize(400, 240))
	// Плашки после первой раскладки не должно быть (это не действие
	// пользователя); ожидания сбрасываем.
	require.NoError(t, tiles.Select("b"))
	require.True(t, tiles.MoveActiveTo(0))
	for _, w := range tiles.Panes() {
		w.mu.Lock()
		until := w.hint.until
		w.mu.Unlock()
		require.True(t, until.IsZero() || time.Until(until) < time.Second,
			"при перестановке плашка размера не нужна")
	}

	// Настоящее изменение размера окна по-прежнему показывает плашку.
	w := tiles.Panes()[0]
	w.cfg.ResizeIndicator = true
	w.Resize(fyne.NewSize(w.Size().Width*0.5, w.Size().Height))
	w.mu.Lock()
	until := w.hint.until
	w.mu.Unlock()
	require.False(t, until.IsZero(), "пользовательский ресайз - плашка есть")
}

// Test_Tiles_LayoutCycleNoHints - регресс 2026.11.20: при перераспределении
// плиток (Ctrl+Shift+L, layout-cycle) показывались плашки размера у каждой
// плитки. Размер меняет ПРОГРАММА, а не пользователь - плашек быть не
// должно (SPEC W9). Пользовательский ресайз окна плашку по-прежнему даёт.
func Test_Tiles_LayoutCycleNoHints(t *testing.T) {
	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "a"))
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "b"))
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "c"))
	tiles.Container().Resize(fyne.NewSize(600, 400))

	_, err := tiles.CycleLayout(+1)
	require.NoError(t, err)
	for i, w := range tiles.Panes() {
		w.mu.Lock()
		until := w.hint.until
		w.mu.Unlock()
		require.True(t, until.IsZero(),
			"плитка %d: плашка размера при смене раскладки не нужна", i)
	}

	// После цикла пользовательский ресайз плитки плашку показывает.
	w := tiles.Panes()[0]
	w.cfg.ResizeIndicator = true
	w.Resize(fyne.NewSize(w.Size().Width/2, w.Size().Height))
	w.mu.Lock()
	until := w.hint.until
	w.mu.Unlock()
	require.False(t, until.IsZero(), "ресайз пользователя - плашка есть")
}

// Test_ModeSwitch_NoFalseHistory - регресс 2026.11.20: при переходе
// вкладки->плитки в истории vt появлялись строки, которых в терминале не
// было. Причина - промежуточные размеры при переносе листа; пока лист
// переносится, пересчёт сетки приостановлен и размер применяется один раз.
func Test_ModeSwitch_NoFalseHistory(t *testing.T) {
	tabs := newTestTabs(t)
	for i := 0; i < 2; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	w := tabs.Widgets()[0]
	sess := w.Session().(interface{ Feed([]byte) })
	sess.Feed([]byte("line1\r\nline2\r\nline3"))
	waitOutput(t, w, "line3")
	term := w.Terminal()
	before := term.ScrollbackLen()

	items := tabs.DetachAll()
	tiles := newTestTiles(t)
	require.NoError(t, tiles.AttachAll(items, ""))
	tiles.Container().Resize(fyne.NewSize(400, 240))

	after := term.ScrollbackLen()
	require.True(t, after-before <= 24,
		"ложная история: было %d, стало %d", before, after)
}

// Test_Move_NoFalseHistory - регресс 2026.11.20: после создания трёх плиток
// и нескольких перестановок (Ctrl+Shift+PgUp/PgDn) в терминале появлялась
// «ложная история» (прокрутка показывала строки, которых не печатали).
// Перестановка между РАВНЫМИ слотами не должна менять сетку/pty и,
// значит, не должна трогать историю.
func Test_Move_NoFalseHistory(t *testing.T) {
	tiles := newTestTiles(t)
	items := []PaneItem{
		{ID: "a", Widget: newTileTerminal(t, 20, 10)},
		{ID: "b", Widget: newTileTerminal(t, 20, 10)},
		{ID: "c", Widget: newTileTerminal(t, 20, 10)},
		{ID: "d", Widget: newTileTerminal(t, 20, 10)},
	}
	require.NoError(t, tiles.AttachAll(items, "2x2"))
	tiles.Container().Resize(fyne.NewSize(600, 400))

	w := tiles.Panes()[0]
	term := w.Terminal()
	before := term.ScrollbackLen()
	beforeCols, beforeRows := term.Size()

	// Перестановки по 2x2 (слоты одинаковые): сетка и история не меняются.
	for i := 0; i < 6; i++ {
		cur := tiles.PaneIndex(tiles.ActiveID())
		require.True(t, tiles.MoveActiveTo((cur+1)%4),
			"перестановка с %d", cur)
	}
	require.Equal(t, before, term.ScrollbackLen(),
		"перестановка не должна пополнять историю")
	cols, rows := term.Size()
	require.Equal(t, beforeCols, cols, "ширина не менялась")
	require.Equal(t, beforeRows, rows, "высота не менялась")
}

// Test_Tiles_ZoomNoFrame - при РАЗВЁРНУТОЙ плите (зум) рамка активной
// плитки не рисуется: она совпадает с краем окна (замечание пользователя
// 2026.11.20). Ручка «три точки» остаётся - это индикатор режима и возврат
// к плиткам.
func Test_Tiles_ZoomNoFrame(t *testing.T) {
	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "a"))
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "b"))
	tiles.Container().Resize(fyne.NewSize(400, 240))
	require.True(t, tiles.highlight.Visible(), "обычный вид - рамка есть")

	require.NoError(t, tiles.Zoom("a"))
	require.Equal(t, PaneID("a"), tiles.Zoomed())
	require.False(t, tiles.highlight.Visible(), "при зуме рамки нет")
	require.True(t, tiles.grip.Visible(), "«три точки» остаются")

	require.True(t, tiles.Unzoom())
	require.True(t, tiles.highlight.Visible(), "после возврата рамка снова есть")
}

// Test_Tiles_GripScales - регресс баг 0087: ручка «четыре плитки»
// должна вмещать иконку темы при крупном масштабе UI (раньше сторона была
// жёстко 24 px, и знак съезжал из центра).
func Test_Tiles_GripScales(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	app.Settings().SetTheme(dblTheme{theme.DefaultTheme()})

	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-1"))
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-2"))
	// ThemeOverride делает удвоенную тему действующей для виджета
	// (в тестовом драйвере theme.Current() без отрисовки возвращает
	// встроенную тему, поэтому app.Settings().SetTheme недостаточно).
	content := container.NewThemeOverride(tiles.Container(),
		dblTheme{theme.DefaultTheme()})
	w := test.NewWindow(content)
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(400, 240))

	icon := theme.CurrentForWidget(tiles.grip).Size(theme.SizeNameInlineIcon)
	side := tiles.grip.Size()
	require.True(t, side.Width >= icon,
		"иконка помещается в ручку: icon=%v side=%v", icon, side)
	require.True(t, side.Width > GripSize,
		"при масштабе 2 ручка больше минимума: %v", side)
	require.Equal(t, side.Width, side.Height, "ручка квадратная")
}

// Test_Tiles_GripTouchTarget - регресс баги 0079/0080 (SPEC-MOBILE
// M4.3/M10.4): в мобильном режиме ручка плитки («меню плитки» = путь к
// настройкам/справке) - тач-цель не меньше TouchTarget.
func Test_Tiles_GripTouchTarget(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	newTiles := func(touch bool) *Tiles {
		t.Helper()
		tiles, err := NewTiles(TilesConfig{
			WidgetConfig: func(term *vt.Terminal) Config {
				return Config{Terminal: term, Scrollback: 100}
			},
			StartSession: func(cols, rows int) (Session, error) {
				return newTestTabSession(cols, rows), nil
			},
			TouchTargets: touch,
		})
		require.NoError(t, err)
		return tiles
	}
	sizeOf := func(touch bool) fyne.Size {
		t.Helper()
		tiles := newTiles(touch)
		require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-1"))
		w := test.NewWindow(tiles.Container())
		t.Cleanup(w.Close)
		w.Resize(fyne.NewSize(400, 240))
		return tiles.grip.Size()
	}

	mouse := sizeOf(false)
	touch := sizeOf(true)
	require.True(t, touch.Width >= TouchTarget,
		"тач-режим: ручка плитки не меньше %v, а %v", TouchTarget, touch)
	require.True(t, touch.Width > mouse.Width,
		"тач-цель больше мышиной: %v vs %v", touch, mouse)
	require.Equal(t, touch.Width, touch.Height, "ручка квадратная")
}

// Test_Tiles_SinglePaneFullSize - регресс баг 0123 (BUGS.txt: «открыта
// одна вкладка/плитка, при переключении Ctrl+Shift+\ меняются отступы»):
// при ОДНОЙ плите содержимое занимает всю площадь контейнера — как в
// режиме вкладок, без PaneInset. Иначе сетка теряла столбец и в mc
// менялись чёрные полосы слева/справа.
func Test_Tiles_SinglePaneFullSize(t *testing.T) {
	tiles := newTestTiles(t)
	pane := newTileTerminal(t, 20, 10)
	require.NoError(t, tiles.Attach(pane, "pane-1"))
	size := fyne.NewSize(400, 240)
	tiles.Container().Resize(size)

	require.Equal(t, size, pane.Size(),
		"одна плитка = вся площадь (без отступа)")
	require.Equal(t, pane.MinSize(), tiles.Container().MinSize(),
		"минимум контейнера при одной плите — как у терминала")

	// Две плитки: отступ PaneInset появляется (рамка активной плитки).
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-2"))
	tiles.Container().Resize(size)
	for _, p := range tiles.Panes() {
		require.True(t, p.Size().Width <= size.Width-2*PaneInset+1,
			"с двумя плитками содержимое отступает: %v", p.Size())
	}
}

// Test_Tiles_ZoomFullSize - при зуме плитка тоже занимает всю площадь
// (без отступа): рамки нет, как при одной плите (баг 0123).
func Test_Tiles_ZoomFullSize(t *testing.T) {
	tiles := newTestTiles(t)
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-1"))
	require.NoError(t, tiles.Attach(newTileTerminal(t, 20, 10), "pane-2"))
	size := fyne.NewSize(400, 240)
	tiles.Container().Resize(size)
	require.NoError(t, tiles.Zoom("pane-1"))
	tiles.Container().Resize(fyne.NewSize(400, 241))
	tiles.Container().Resize(size)
	require.Equal(t, PaneID("pane-1"), tiles.Zoomed())
	// Видима только зум-плитка: она и должна занимать всю площадь.
	var p *Terminal
	for _, w := range tiles.Panes() {
		if w.Visible() {
			p = w
		}
	}
	require.NotNil(t, p)
	require.True(t, size == p.Size(),
		"зум = вся площадь: pane=%v size=%v", p.Size(), size)
}

// Test_Tiles_ShutdownRunning - Shutdown закрывает сеансы всех плиток, не
// трогая Fyne (окно уже умирает), а Running считает живые процессы
// (SPEC U3 п.8, баг 0021). После Shutdown watcher вышедшего сеанса НЕ
// планирует ClosePane: после остановки драйвера Fyne это паника
// NotInitialized (механизм бага 0179).
func Test_Tiles_ShutdownRunning(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	var mu sync.Mutex
	var sessions []*testTabSession
	tiles, err := NewTiles(TilesConfig{
		WidgetConfig: func(term *vt.Terminal) Config {
			return Config{Terminal: term, Scrollback: 100}
		},
		StartSession: func(cols, rows int) (Session, error) {
			s := newTestTabSession(cols, rows)
			mu.Lock()
			sessions = append(sessions, s)
			mu.Unlock()
			return s, nil
		},
	})
	require.NoError(t, err)

	_, err = tiles.NewPane(SplitH)
	require.NoError(t, err)
	_, err = tiles.NewPane(SplitV)
	require.NoError(t, err)
	require.Equal(t, 2, tiles.Running(), "две живые плитки")

	tiles.Shutdown()
	require.Equal(t, 0, tiles.Running(), "после Shutdown процессов нет")
	require.NotNil(t, tiles.Container(), "контейнер остаётся доступен (только для показа)")
	require.Equal(t, 0, (*Tiles)(nil).Running(), "nil-контейнер безопасен")

	// Сеансы закрыты: Wait вернулся у каждого.
	mu.Lock()
	list := append([]*testTabSession(nil), sessions...)
	mu.Unlock()
	for i, s := range list {
		select {
		case <-s.done:
		case <-time.After(2 * time.Second):
			t.Fatalf("сеанс %d не закрыт Shutdown", i)
		}
	}

	// Завершение сеанса после Shutdown ничего не ломает: ClosePane
	// возвращает ошибку/бездействие и не обращается к Fyne.
	_ = tiles.ClosePane(tiles.IDs()[0])
	(*Tiles)(nil).Shutdown()
}

// EOF: "tiles_test.go"
