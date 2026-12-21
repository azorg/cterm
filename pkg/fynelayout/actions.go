// File: "actions.go"

/*
Package fynelayout - общие действия и обработчики вкладок/плиток для cterm
и ctty.

Пакет не создаёт окно и не знает приложения: он принимает контейнеры
pkg/fyneterm (Tabs/Tiles) и callback'и продукта. Метаданные действий
(идентификаторы, подписи, сочетания по умолчанию) объявлены ЗДЕСЬ один
раз, чтобы cterm и ctty не расходились (SPEC SESS-06).
*/
package fynelayout

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/azorg/cterm/pkg/fyneterm"
)

// Mode - режим раскладки.
const (
	// ModeTabs - классические вкладки.
	ModeTabs = "tabs"

	// ModeTiles - плитки.
	ModeTiles = "tiles"
)

// Action - описание действия вкладки или раскладки.
type Action struct {
	ID       string
	Label    string
	Defaults []string
}

// Идентификаторы действий раскладки.
const (
	ActionLayoutTile        = fyneterm.ActionID("layout-tile")
	ActionLayoutSplitH      = fyneterm.ActionID("layout-split-h")
	ActionLayoutSplitV      = fyneterm.ActionID("layout-split-v")
	ActionLayoutZoom        = fyneterm.ActionID("layout-zoom")
	ActionLayoutCycle       = fyneterm.ActionID("layout-cycle")
	ActionLayoutResizeLeft  = fyneterm.ActionID("layout-resize-left")
	ActionLayoutResizeRight = fyneterm.ActionID("layout-resize-right")
	ActionLayoutResizeUp    = fyneterm.ActionID("layout-resize-up")
	ActionLayoutResizeDown  = fyneterm.ActionID("layout-resize-down")
	ActionLayoutEqualize    = fyneterm.ActionID("layout-equalize")
	ActionLayoutFocusLeft   = fyneterm.ActionID("layout-focus-left")
	ActionLayoutFocusRight  = fyneterm.ActionID("layout-focus-right")
	ActionLayoutFocusUp     = fyneterm.ActionID("layout-focus-up")
	ActionLayoutFocusDown   = fyneterm.ActionID("layout-focus-down")
)

// Идентификаторы действий вкладок.
const (
	ActionTabNew       = fyneterm.ActionID("tab-new")
	ActionTabClose     = fyneterm.ActionID("tab-close")
	ActionTabNext      = fyneterm.ActionID("tab-next")
	ActionTabPrev      = fyneterm.ActionID("tab-prev")
	ActionTabLast      = fyneterm.ActionID("tab-last")
	ActionTabMoveLeft  = fyneterm.ActionID("tab-move-left")
	ActionTabMoveRight = fyneterm.ActionID("tab-move-right")
	ActionTabMoveFirst = fyneterm.ActionID("tab-move-first")
	ActionTabMoveLast  = fyneterm.ActionID("tab-move-last")
)

// TabMoveToPrefix - префикс действий «переместить вкладку на позицию N».
const TabMoveToPrefix = "tab-move-to-"

// Bindings - настраиваемые сочетания вкладок/раскладки.
type Bindings struct {
	TabNew       []string
	TabClose     []string
	TabNext      []string
	TabPrev      []string
	TabLast      []string
	TabMoveLeft  []string
	TabMoveRight []string
	TabMoveFirst []string
	TabMoveLast  []string
	TabMoveTo    []string
	TabSelect    []string

	LayoutTile        []string
	LayoutSplitH      []string
	LayoutSplitV      []string
	LayoutCycle       []string
	LayoutResizeLeft  []string
	LayoutResizeRight []string
	LayoutResizeUp    []string
	LayoutResizeDown  []string
	LayoutZoom        []string
	LayoutFocusLeft   []string
	LayoutFocusRight  []string
	LayoutFocusUp     []string
	LayoutFocusDown   []string
	LayoutEqualize    []string
}

// DefaultBindings - умолчания cterm/ctty (SPEC SESS-06).
func DefaultBindings() Bindings {
	return Bindings{
		TabNew:   []string{"Ctrl+Shift+T"},
		TabClose: []string{"Ctrl+Shift+W"},
		TabNext:  []string{"Ctrl+PageDown"},
		TabPrev:  []string{"Ctrl+PageUp"},
		// Выбор по номеру: Super+1..9 - вкладка/плитка по порядку, Super+0 -
		// последняя. Alt+цифры не заняты и уходят программе (readline
		// digit-argument, mc); Super - Win в Windows, Command в macOS.
		// Некоторые WM/DE занимают и Super+цифры - сочетания настраиваются
		// (tab-select/tab-last).
		TabLast:      []string{"Super+0"},
		TabMoveLeft:  []string{"Ctrl+Shift+PageUp"},
		TabMoveRight: []string{"Ctrl+Shift+PageDown"},
		TabMoveFirst: []string{"Ctrl+Shift+Home"},
		TabMoveLast:  []string{"Ctrl+Shift+End"},
		TabMoveTo: []string{"Ctrl+Shift+1", "Ctrl+Shift+2",
			"Ctrl+Shift+3", "Ctrl+Shift+4", "Ctrl+Shift+5",
			"Ctrl+Shift+6", "Ctrl+Shift+7", "Ctrl+Shift+8",
			"Ctrl+Shift+9", "Ctrl+Alt+Shift+0"},
		TabSelect: []string{"Super+1", "Super+2", "Super+3", "Super+4",
			"Super+5", "Super+6", "Super+7", "Super+8", "Super+9"},

		LayoutTile:        []string{"Ctrl+Shift+backslash"},
		LayoutSplitH:      []string{"Ctrl+Shift+E", "Ctrl+Alt+Right"},
		LayoutSplitV:      []string{"Ctrl+Shift+O", "Ctrl+Alt+Down"},
		LayoutCycle:       []string{"Ctrl+Shift+L"},
		LayoutResizeLeft:  []string{"Ctrl+Shift+Left"},
		LayoutResizeRight: []string{"Ctrl+Shift+Right"},
		LayoutResizeUp:    []string{"Ctrl+Shift+Up"},
		LayoutResizeDown:  []string{"Ctrl+Shift+Down"},
		LayoutZoom:        []string{"Ctrl+Shift+Z"},
		// Фокус плиток/вкладок: Super+стрелки (Win в Windows, Command в
		// macOS), чтобы Alt+стрелки уходили программе (pi, vim, readline).
		// Некоторые WM/DE занимают Super+стрелки - сочетания настраиваются
		// в keybindings.layout-focus-*.
		LayoutFocusLeft:  []string{"Super+Left"},
		LayoutFocusRight: []string{"Super+Right"},
		LayoutFocusUp:    []string{"Super+Up"},
		LayoutFocusDown:  []string{"Super+Down"},
		LayoutEqualize:   []string{"Ctrl+Shift+0"},
	}
}

// pick возвращает src, если он задан, иначе fallback.
func pick(src, fallback []string) []string {
	if src == nil {
		return fallback
	}
	return src
}

// TabActions возвращает действия вкладок в порядке справки/меню.
func TabActions(kb Bindings) []Action {
	def := DefaultBindings()
	list := []Action{
		{"tab-new", fyneterm.ActionLabel("New Tab"), pick(kb.TabNew, def.TabNew)},
		{"tab-close", fyneterm.ActionLabel("Close Tab"), pick(kb.TabClose, def.TabClose)},
		{"tab-next", fyneterm.ActionLabel("Next Tab"), pick(kb.TabNext, def.TabNext)},
		{"tab-prev", fyneterm.ActionLabel("Previous Tab"), pick(kb.TabPrev, def.TabPrev)},
		{"tab-last", fyneterm.ActionLabel("Last Tab"), pick(kb.TabLast, def.TabLast)},
		{"tab-move-left", fyneterm.ActionLabel("Move Tab Left"),
			pick(kb.TabMoveLeft, def.TabMoveLeft)},
		{"tab-move-right", fyneterm.ActionLabel("Move Tab Right"),
			pick(kb.TabMoveRight, def.TabMoveRight)},
		{"tab-move-first", fyneterm.ActionLabel("Move Tab to First"),
			pick(kb.TabMoveFirst, def.TabMoveFirst)},
		{"tab-move-last", fyneterm.ActionLabel("Move Tab to Last"),
			pick(kb.TabMoveLast, def.TabMoveLast)},
	}
	moves := pick(kb.TabMoveTo, def.TabMoveTo)
	toLabels := []string{
		fyneterm.ActionLabel("Move Tab to 1"), fyneterm.ActionLabel("Move Tab to 2"),
		fyneterm.ActionLabel("Move Tab to 3"), fyneterm.ActionLabel("Move Tab to 4"),
		fyneterm.ActionLabel("Move Tab to 5"), fyneterm.ActionLabel("Move Tab to 6"),
		fyneterm.ActionLabel("Move Tab to 7"), fyneterm.ActionLabel("Move Tab to 8"),
		fyneterm.ActionLabel("Move Tab to 9"), fyneterm.ActionLabel("Move Tab to 10"),
	}
	for i := 0; i < 10 && i < len(moves); i++ {
		list = append(list, Action{
			ID:       "tab-move-to-" + strconv.Itoa(i+1),
			Label:    toLabels[i],
			Defaults: []string{moves[i]},
		})
	}
	selects := pick(kb.TabSelect, def.TabSelect)
	for i := 0; i < 9 && i < len(selects); i++ {
		list = append(list, Action{
			ID:       "tab-select-" + string(rune('1'+i)),
			Label:    fyneterm.ActionLabel("Tab ") + string(rune('1'+i)),
			Defaults: []string{selects[i]},
		})
	}
	return list
}

// LayoutActions возвращает действия раскладки в порядке меню/справки.
func LayoutActions(kb Bindings) []Action {
	def := DefaultBindings()
	return []Action{
		{string(ActionLayoutTile), fyneterm.ActionLabel("Tabs / Tiles"),
			pick(kb.LayoutTile, def.LayoutTile)},
		{string(ActionLayoutSplitH), fyneterm.ActionLabel("Split Right"),
			pick(kb.LayoutSplitH, def.LayoutSplitH)},
		{string(ActionLayoutSplitV), fyneterm.ActionLabel("Split Down"),
			pick(kb.LayoutSplitV, def.LayoutSplitV)},
		{string(ActionLayoutZoom), fyneterm.ActionLabel("Zoom Pane"),
			pick(kb.LayoutZoom, def.LayoutZoom)},
		{string(ActionLayoutCycle), fyneterm.ActionLabel("Next Layout"),
			pick(kb.LayoutCycle, def.LayoutCycle)},
		{string(ActionLayoutResizeLeft), fyneterm.ActionLabel("Resize Pane Left"),
			pick(kb.LayoutResizeLeft, def.LayoutResizeLeft)},
		{string(ActionLayoutResizeRight), fyneterm.ActionLabel("Resize Pane Right"),
			pick(kb.LayoutResizeRight, def.LayoutResizeRight)},
		{string(ActionLayoutResizeUp), fyneterm.ActionLabel("Resize Pane Up"),
			pick(kb.LayoutResizeUp, def.LayoutResizeUp)},
		{string(ActionLayoutResizeDown), fyneterm.ActionLabel("Resize Pane Down"),
			pick(kb.LayoutResizeDown, def.LayoutResizeDown)},
		{string(ActionLayoutEqualize), fyneterm.ActionLabel("Equalize Panes"),
			pick(kb.LayoutEqualize, def.LayoutEqualize)},
		{string(ActionLayoutFocusLeft), fyneterm.ActionLabel("Focus Pane Left"),
			pick(kb.LayoutFocusLeft, def.LayoutFocusLeft)},
		{string(ActionLayoutFocusRight), fyneterm.ActionLabel("Focus Pane Right"),
			pick(kb.LayoutFocusRight, def.LayoutFocusRight)},
		{string(ActionLayoutFocusUp), fyneterm.ActionLabel("Focus Pane Up"),
			pick(kb.LayoutFocusUp, def.LayoutFocusUp)},
		{string(ActionLayoutFocusDown), fyneterm.ActionLabel("Focus Pane Down"),
			pick(kb.LayoutFocusDown, def.LayoutFocusDown)},
	}
}

// TabHandler возвращает обработчик действия вкладки.
func TabHandler(id fyneterm.ActionID) func(*fyneterm.Tabs) {
	switch id {
	case ActionTabNew:
		return func(t *fyneterm.Tabs) { _, _ = t.NewTab() }
	case ActionTabClose:
		return func(t *fyneterm.Tabs) { _ = t.RequestCloseActive() }
	case ActionTabNext:
		return func(t *fyneterm.Tabs) { t.Next() }
	case ActionTabPrev:
		return func(t *fyneterm.Tabs) { t.Prev() }
	case ActionTabLast:
		return func(t *fyneterm.Tabs) {
			if n := t.Count(); n > 0 {
				t.Select(n - 1)
			}
		}
	case ActionTabMoveLeft:
		return func(t *fyneterm.Tabs) { MoveActiveTab(t, -1) }
	case ActionTabMoveRight:
		return func(t *fyneterm.Tabs) { MoveActiveTab(t, +1) }
	case ActionTabMoveFirst:
		return func(t *fyneterm.Tabs) { MoveActiveTo(t, 0) }
	case ActionTabMoveLast:
		return func(t *fyneterm.Tabs) {
			MoveActiveTo(t, t.Count()-1)
		}
	}
	if pos, ok := tabMovePos(id); ok {
		return func(t *fyneterm.Tabs) { MoveActiveTo(t, pos) }
	}
	const prefix = "tab-select-"
	if name := string(id); strings.HasPrefix(name, prefix) &&
		len(name) == len(prefix)+1 {
		index := int(name[len(prefix)] - '1')
		return func(t *fyneterm.Tabs) {
			if index >= 0 && index < t.Count() {
				t.Select(index)
			}
		}
	}
	return nil
}

// TabEnabled сообщает, доступно ли действие вкладки.
func TabEnabled(tabs *fyneterm.Tabs, id fyneterm.ActionID) bool {
	if tabs == nil {
		return false
	}
	if id == ActionTabNew {
		return true
	}
	n := tabs.Count()
	if n == 0 {
		return false
	}
	if id == ActionTabMoveLeft || id == ActionTabMoveRight {
		return n > 1
	}
	active := tabs.ActiveIndex()
	if id == ActionTabMoveFirst {
		return n > 1 && active > 0
	}
	if id == ActionTabMoveLast {
		return n > 1 && active < n-1
	}
	if pos, ok := tabMovePos(id); ok {
		return pos < n && pos != active
	}
	const prefix = "tab-select-"
	if name := string(id); strings.HasPrefix(name, prefix) &&
		len(name) == len(prefix)+1 {
		index := int(name[len(prefix)] - '1')
		return index >= 0 && index < n
	}
	return true
}

// MoveActiveTo перемещает активную вкладку на позицию index (0-based).
func MoveActiveTo(tabs *fyneterm.Tabs, index int) {
	if tabs == nil {
		return
	}
	from := tabs.ActiveIndex()
	if from < 0 || index < 0 || index >= tabs.Count() || index == from {
		return
	}
	_ = tabs.MoveTab(from, index)
}

// MoveActiveTab сдвигает активную вкладку на delta.
func MoveActiveTab(tabs *fyneterm.Tabs, delta int) {
	from := tabs.ActiveIndex()
	to := from + delta
	if from < 0 || to < 0 || to >= tabs.Count() {
		return
	}
	_ = tabs.MoveTab(from, to)
}

// TabMovePos разбирает tab-move-to-N (N=1..10) в 0-based позицию.
func TabMovePos(id fyneterm.ActionID) (int, bool) { return tabMovePos(id) }

// tabMovePos разбирает tab-move-to-N (N=1..10) в 0-based позицию.
func tabMovePos(id fyneterm.ActionID) (int, bool) {
	name := string(id)
	if !strings.HasPrefix(name, TabMoveToPrefix) {
		return 0, false
	}
	pos, err := strconv.Atoi(strings.TrimPrefix(name, TabMoveToPrefix))
	if err != nil || pos < 1 || pos > 10 {
		return 0, false
	}
	return pos - 1, true
}

// TileCallbacks - то, что нужно обработчику раскладки от приложения.
type TileCallbacks struct {
	GetTiles     func() *fyneterm.Tiles
	Mode         func() string
	Toggle       func() error
	EnsureTiles  func() *fyneterm.Tiles
	OnLayout     func(string)
	ResizeWindow func(dx, dy int) bool
}

// TileHandler возвращает обработчик действия раскладки.
func TileHandler(id fyneterm.ActionID, c TileCallbacks) func() {
	return func() {
		switch id {
		case ActionLayoutTile:
			if c.Toggle != nil {
				_ = c.Toggle()
			}
		case ActionLayoutSplitH, ActionLayoutSplitV:
			if c.EnsureTiles == nil {
				return
			}
			t := c.EnsureTiles()
			if t == nil {
				return
			}
			o := fyneterm.SplitH
			if id == ActionLayoutSplitV {
				o = fyneterm.SplitV
			}
			_, _ = t.NewPane(o)
		case ActionLayoutZoom:
			if t := c.GetTiles(); t != nil {
				_ = t.Zoom(t.ActiveID())
			}
		case ActionLayoutCycle:
			if t := c.GetTiles(); t != nil {
				if v, err := t.CycleLayout(+1); err == nil && c.OnLayout != nil {
					c.OnLayout(v)
				}
			}
		case ActionLayoutResizeLeft, ActionLayoutResizeRight,
			ActionLayoutResizeUp, ActionLayoutResizeDown:
			dx, dy := 0, 0
			switch id {
			case ActionLayoutResizeLeft:
				dx = -1
			case ActionLayoutResizeRight:
				dx = +1
			case ActionLayoutResizeUp:
				dy = -1
			case ActionLayoutResizeDown:
				dy = +1
			}
			if c.Mode != nil && c.Mode() == ModeTiles {
				if t := c.GetTiles(); t != nil && t.Count() > 1 && t.Zoomed() == "" {
					t.ResizeActive(dx, dy)
					return
				}
			}
			if c.ResizeWindow != nil {
				c.ResizeWindow(dx, dy)
			}
		case ActionLayoutEqualize:
			if t := c.GetTiles(); t != nil {
				t.Equalize()
			}
		case ActionLayoutFocusLeft, ActionLayoutFocusRight,
			ActionLayoutFocusUp, ActionLayoutFocusDown:
			t := c.GetTiles()
			if t == nil {
				return
			}
			// При РАЗВЁРНУТОЙ плите раскладка не видна, и геометрический
			// фокус уводил бы на скрытую плитку по координатам, которых
			// пользователь не видит (баг 0237). В зуме навигация идёт по
			// ПОРЯДКУ depth-first, как у вкладок: Left/Right - соседняя,
			// Up/Down - первая/последняя. В обычном виде плитки видны и
			// фокус остаётся геометрическим.
			if t.Zoomed() != "" {
				_ = focusOrdered(t, id)
				return
			}
			dx, dy := focusDelta(id)
			t.FocusNeighbor(dx, dy)
		}
	}
}

// focusDelta переводит действие фокуса плиток в направление (dx, dy).
func focusDelta(id fyneterm.ActionID) (int, int) {
	switch id {
	case ActionLayoutFocusLeft:
		return -1, 0
	case ActionLayoutFocusRight:
		return +1, 0
	case ActionLayoutFocusUp:
		return 0, -1
	case ActionLayoutFocusDown:
		return 0, +1
	}
	return 0, 0
}

// focusOrdered переключает фокус плиток по ПОРЯДКУ depth-first и БЕЗ
// перехода по кругу: Left/Right - соседняя плитка, Up/Down - первая или
// последняя. Это паритет с вкладками (там те же клавиши работают с
// вкладками, см. BindFocusToTabs); нужен, когда раскладка скрыта зумом
// (баг 0237). Возвращает false, если плитки в этом направлении нет.
func focusOrdered(t *fyneterm.Tiles, id fyneterm.ActionID) bool {
	if t == nil {
		return false
	}
	ids := t.IDs()
	if len(ids) < 2 {
		return false
	}
	index := t.PaneIndex(t.ActiveID())
	switch id {
	case ActionLayoutFocusLeft:
		index--
	case ActionLayoutFocusRight:
		index++
	case ActionLayoutFocusUp:
		index = 0
	case ActionLayoutFocusDown:
		index = len(ids) - 1
	default:
		return false
	}
	if index < 0 || index >= len(ids) {
		return false
	}
	return t.Select(ids[index]) == nil
}

// TileEnabled сообщает, доступно ли действие раскладки.
func TileEnabled(id fyneterm.ActionID, t *fyneterm.Tiles, mode string) bool {
	if id == ActionLayoutTile {
		return true
	}
	switch id {
	case ActionLayoutResizeLeft, ActionLayoutResizeRight,
		ActionLayoutResizeUp, ActionLayoutResizeDown:
		return true
	}
	if mode != ModeTiles || t == nil {
		return false
	}
	n := t.Count()
	switch id {
	case ActionLayoutSplitH, ActionLayoutSplitV:
		return true
	case ActionLayoutZoom:
		return n >= 1
	case ActionLayoutEqualize, ActionLayoutCycle,
		ActionLayoutFocusLeft, ActionLayoutFocusRight,
		ActionLayoutFocusUp, ActionLayoutFocusDown:
		return n >= 2
	}
	return false
}

// NewPaneOrTab - «новый лист»: вкладка/плитка в конец.
func NewPaneOrTab(tabs *fyneterm.Tabs, tiles *fyneterm.Tiles,
	inTiles func() bool, variant func(n int) string,
	onLayout func(string)) error {

	if inTiles != nil && inTiles() {
		if tiles == nil {
			return nil
		}
		_, err := tiles.AddPane(variant(tiles.Count() + 1))
		if onLayout != nil && err == nil {
			onLayout(tiles.LayoutVariant())
		}
		return err
	}
	if tabs == nil {
		return nil
	}
	_, err := tabs.NewTab()
	return err
}

// ErrNoLayout - нет контейнеров вкладок/плиток для операции.
var ErrNoLayout = errors.New("fynelayout: no layout containers")

// SwitchMode переносит терминалы между вкладками и плитками.
//
// target - ModeTabs|ModeTiles; preset - сетка для плиток; allowSingle
// разрешает плитки при одном листе (восстановление режима).
func SwitchMode(target, preset string, tabs *fyneterm.Tabs,
	tiles *fyneterm.Tiles, minCols, minRows int,
	allowSingle bool) (string, error) {

	if tabs == nil || tiles == nil {
		return "", fmt.Errorf("%w", ErrNoLayout)
	}
	switch target {
	case ModeTiles:
		if tiles.Count() > 0 {
			return ModeTiles, nil
		}
		if tabs.Count() < 2 && !allowSingle {
			return ModeTabs, nil
		}
		if tabs.Count() < 1 {
			return ModeTabs, nil
		}
		active := tabs.Active()
		items := tabs.DetachAll()
		if len(items) < 1 {
			_ = tabs.AttachAll(items)
			return ModeTabs, nil
		}
		if err := tiles.AttachAll(items, preset); err != nil {
			_ = tabs.AttachAll(items)
			return ModeTabs, err
		}
		tiles.SetMinCells(minCols, minRows)
		if active != nil {
			for i, w := range tiles.Panes() {
				if w == active {
					_ = tiles.Select(tiles.IDs()[i])
					break
				}
			}
		}
		return ModeTiles, nil

	case ModeTabs:
		if tabs.Count() > 0 {
			return ModeTabs, nil
		}
		active := tiles.Active()
		tiles.ClearPaneNumbers()
		items := tiles.DetachAll()
		if len(items) == 0 {
			return ModeTiles, fmt.Errorf("%w: no panes to tab", ErrNoLayout)
		}
		if err := tabs.AttachAll(items); err != nil {
			_ = tiles.AttachAll(items, "1x1")
			return ModeTiles, err
		}
		if active != nil {
			if index := tabs.IndexOf(active); index >= 0 {
				tabs.Select(index)
			}
		}
		return ModeTabs, nil
	}
	return "", fmt.Errorf("%w: unknown layout mode %q", ErrNoLayout, target)
}

// LockTabActions отключает действия вкладок в режиме плиток, кроме
// закрытия и выбора по номеру (они работают с плитками).
func LockTabActions(reg *fyneterm.Registry, mode func() string) {
	if reg == nil || mode == nil {
		return
	}
	for _, a := range reg.ByCategory(fyneterm.CategoryTab) {
		if a.ID == ActionTabClose || a.ID == ActionTabLast ||
			strings.HasPrefix(string(a.ID), "tab-select-") {
			continue
		}
		prev := a.Enabled
		a.Enabled = func() bool {
			if mode() != ModeTabs {
				return false
			}
			return prev == nil || prev()
		}
	}
}

// BindFocusToTabs делает Super+стрелки контекстными: в режиме вкладок они
// переключают ВКЛАДКИ (Left/Right - соседняя, Up/Down - первая/последняя),
// в плитках остаётся фокус плиток (в зуме - по порядку, см. TileHandler).
func BindFocusToTabs(reg *fyneterm.Registry, mode func() string,
	tabs func() *fyneterm.Tabs) {
	if reg == nil || mode == nil || tabs == nil {
		return
	}
	for _, id := range []fyneterm.ActionID{ActionLayoutFocusLeft,
		ActionLayoutFocusRight, ActionLayoutFocusUp, ActionLayoutFocusDown} {
		a := reg.Get(id)
		if a == nil {
			continue
		}
		prevHandler := a.Handler
		prevEnabled := a.Enabled
		actionID := id
		a.Handler = func() {
			if mode() == ModeTabs {
				t := tabs()
				if t == nil {
					return
				}
				idx := t.ActiveIndex()
				switch actionID {
				case ActionLayoutFocusLeft:
					t.Select(idx - 1)
				case ActionLayoutFocusRight:
					t.Select(idx + 1)
				case ActionLayoutFocusUp:
					t.Select(0)
				case ActionLayoutFocusDown:
					t.Select(t.Count() - 1)
				}
				return
			}
			if prevHandler != nil {
				prevHandler()
			}
		}
		a.Enabled = func() bool {
			if mode() == ModeTabs {
				t := tabs()
				return t != nil && t.Count() > 1
			}
			return prevEnabled == nil || prevEnabled()
		}
	}
}

// TileMoveEnabled - доступность перемещения активной плитки действием
// вкладок (паритет клавиш).
func TileMoveEnabled(t *fyneterm.Tiles, id fyneterm.ActionID) bool {
	if t == nil {
		return false
	}
	n := t.Count()
	if n < 2 {
		return false
	}
	index := t.PaneIndex(t.ActiveID())
	switch id {
	case ActionTabMoveLeft:
		return index > 0
	case ActionTabMoveRight:
		return index >= 0 && index < n-1
	case ActionTabMoveFirst:
		return index > 0
	case ActionTabMoveLast:
		return index >= 0 && index < n-1
	}
	if pos, ok := tabMovePos(id); ok {
		return pos < n && pos != index
	}
	return false
}

// TileMove перемещает активную плитку действием перемещения вкладок.
func TileMove(t *fyneterm.Tiles, id fyneterm.ActionID) {
	if t == nil {
		return
	}
	switch id {
	case ActionTabMoveLeft:
		t.MoveActiveBy(-1)
	case ActionTabMoveRight:
		t.MoveActiveBy(+1)
	case ActionTabMoveFirst:
		t.MoveActiveTo(0)
	case ActionTabMoveLast:
		t.MoveActiveTo(t.Count() - 1)
	default:
		if pos, ok := tabMovePos(id); ok {
			t.MoveActiveTo(pos)
		}
	}
}

// EOF: "actions.go"
