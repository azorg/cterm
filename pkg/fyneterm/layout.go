// File: "layout.go"

package fyneterm

/*
Модель тайловой раскладки (плитки) без GUI: дерево сплитов с фракциями.

План 0057 (doc/ai/plans/0057.plan-cterm-tiles.txt), SPEC U4/L1-L10.
По умолчанию cterm работает вкладками; тайловый режим - тот же набор
терминалов (у каждого свой движок и pty), разложенный деревом:

    node  := Pane{id, title} | Split{orient, ratio, a, b}

orient H - дети слева/справа (вертикальная граница), V - сверху/снизу.
ratio - доля ПЕРВОГО ребёнка (0..1). Сетка 2x2/3x2 - не отдельная модель,
а пресет дерева (Preset): у каждого узла равные доли.

Модель отделена от Fyne: операции чистые, сериализация в JSON (формат
плана: {"split":["H",0.5,a,b]} и {"pane":{"id":...}}), поэтому она
проверяется юнит-тестами без GUI и годится для файла состояния (P6).
*/

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Ошибки модели раскладки.
var (
	// ErrPaneNotFound - плитки с таким идентификатором нет в дереве.
	ErrPaneNotFound = errors.New("fyneterm: pane not found")

	// ErrLastPane - нельзя закрыть последнюю плитку (окно закрывается
	// целиком, как и с последней вкладкой).
	ErrLastPane = errors.New("fyneterm: last pane cannot be closed")

	// ErrBadLayout - некорректное дерево/пресет/сериализация.
	ErrBadLayout = errors.New("fyneterm: bad layout")

	// ErrBadPreset - неизвестное имя пресета сетки.
	ErrBadPreset = errors.New("fyneterm: bad layout preset")
)

// Ограничения фракций (доля первого ребёнка): сплит не должен схлопывать
// сторону. Точный минимум в клетках применяется при перетаскивании
// границы (P3): там доля дополнительно ограничивается ClampRatio.
const (
	// MinRatio - минимальная доля первого ребёнка.
	MinRatio = 0.1
	// MaxRatio - максимальная доля первого ребёнка.
	MaxRatio = 0.9

	// FallbackPaneID - идентификатор плитки для fail-open разбора
	// испорченного состояния (одна плитка 1x1).
	FallbackPaneID = PaneID("pane-1")

	// maxPresetPanes - предел пресета для MVP (16 плиток): больше
	// терминалов с pty на одно окно не даёт разумного минимума клеток.
	maxPresetPanes = 16
)

// PaneID - стабильный идентификатор плитки (порядок и заголовки в
// состоянии сохраняются по нему).
type PaneID string

// Orient - ориентация сплита.
type Orient int

// Ориентации сплита.
const (
	// SplitH - дети слева/справа (вертикальная граница), ratio - доля
	// левого ребёнка.
	SplitH Orient = iota
	// SplitV - дети сверху/снизу (горизонтальная граница), ratio - доля
	// верхнего ребёнка.
	SplitV
)

// String возвращает "H" или "V" (формат сериализации).
func (o Orient) String() string {
	if o == SplitV {
		return "V"
	}
	return "H"
}

// parseOrient разбирает "H"/"V" (регистр не важен).
func parseOrient(s string) (Orient, error) {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "H":
		return SplitH, nil
	case "V":
		return SplitV, nil
	}
	return SplitH, fmt.Errorf("%w: orientation %q", ErrBadLayout, s)
}

// Node - узел дерева раскладки: *Pane или *Split.
type Node interface {
	layoutNode()
}

// Pane - лист дерева: одна плитка (независимый терминал со своим pty).
type Pane struct {
	// ID - идентификатор плитки (стабилен между запусками).
	ID PaneID
	// Title - пользовательский заголовок (пусто - из OSC/процесса).
	Title string
}

func (*Pane) layoutNode() {}

// Split - внутренний узел: два ребёнка и доля первого.
type Split struct {
	// Orient - H (слева/справа) или V (сверху/снизу).
	Orient Orient
	// Ratio - доля A в 0..1 (H: ширина, V: высота).
	Ratio float64
	// A, B - дети (A - левый/верхний).
	A, B Node
}

func (*Split) layoutNode() {}

// NewLeaf создаёт плитку. Пустой id заменяется на FallbackPaneID.
func NewLeaf(id PaneID) *Pane {
	if id == "" {
		id = FallbackPaneID
	}
	return &Pane{ID: id}
}

// NewSplit создаёт сплит: ratio ограничивается [MinRatio, MaxRatio].
//
// Дети обязательны: неполный сплит - ошибка программиста, но паника
// запрещена (CODING-STANDARD): возвращается nil, а вызывающий проверяет
// результат (SplitPane/Deserialize такого не создают).
func NewSplit(o Orient, ratio float64, a, b Node) *Split {
	if a == nil || b == nil {
		return nil
	}
	return &Split{Orient: o, Ratio: ClampRatio(ratio, MinRatio), A: a, B: b}
}

// ClampRatio ограничивает долю так, чтобы обе стороны были не меньше min
// (min в долях, 0..0.5); min <= 0 - ограничение MinRatio.
//
// NaN/Inf считаются серединой (0.5): они не должны «отравлять» дерево
// (их может дать деление на нулевой размер окна при перетаскивании).
func ClampRatio(ratio, min float64) float64 {
	if math.IsNaN(ratio) || math.IsInf(ratio, 0) {
		ratio = 0.5
	}
	if min <= 0 || min > 0.5 || math.IsNaN(min) {
		min = MinRatio
	}
	if ratio < min {
		return min
	}
	if ratio > 1-min {
		return 1 - min
	}
	return ratio
}

// Walk обходит плитки depth-first: порядок обхода = порядок вкладок при
// сборке обратно в панель (SPEC U4/L8). fn может остановить обход,
// вернув false.
func Walk(root Node, fn func(*Pane) bool) {
	if root == nil || fn == nil {
		return
	}
	walkNode(root, fn)
}

// walkNode - рекурсивная часть Walk: возвращает false, если обход
// остановлен (fn вернула false).
func walkNode(n Node, fn func(*Pane) bool) bool {
	switch t := n.(type) {
	case *Pane:
		return fn(t)
	case *Split:
		if !walkNode(t.A, fn) {
			return false
		}
		return walkNode(t.B, fn)
	}
	return true
}

// Panes возвращает плитки в порядке обхода depth-first.
func Panes(root Node) []*Pane {
	var out []*Pane
	Walk(root, func(p *Pane) bool {
		out = append(out, p)
		return true
	})
	return out
}

// Count возвращает число плиток в дереве.
func Count(root Node) int { return len(Panes(root)) }

// FindPane ищет плитку по идентификатору.
func FindPane(root Node, id PaneID) (*Pane, bool) {
	var found *Pane
	Walk(root, func(p *Pane) bool {
		if p.ID != id {
			return true
		}
		found = p
		return false
	})
	return found, found != nil
}

// SplitPane делит плитку target на сплит o с новой плиткой newID.
//
// Новая плитка - ВТОРОЙ ребёнок (справа/снизу), как «разбить вправо/вниз».
// Возвращается новый корень (дерево не мутируется на месте) и ошибка,
// если плитки нет или newID уже занят.
func SplitPane(root Node, target PaneID, o Orient, newID PaneID) (Node, error) {
	if _, ok := FindPane(root, target); !ok {
		return root, fmt.Errorf("%w: %q", ErrPaneNotFound, target)
	}
	if _, ok := FindPane(root, newID); ok {
		return root, fmt.Errorf("%w: pane %q already exists",
			ErrBadLayout, newID)
	}
	repl, err := replacePane(root, target, func(p *Pane) Node {
		return NewSplit(o, 0.5, p, NewLeaf(newID))
	})
	if err != nil {
		return root, err
	}
	return repl, nil
}

// replacePane заменяет лист target результатом fn, возвращая новый
// корень. Ошибка - плитки нет (дерево не меняется).
func replacePane(root Node, target PaneID, fn func(*Pane) Node) (Node, error) {
	switch n := root.(type) {
	case *Pane:
		if n.ID != target {
			return root, fmt.Errorf("%w: %q", ErrPaneNotFound, target)
		}
		return fn(n), nil
	case *Split:
		a, err := replacePane(n.A, target, fn)
		if err == nil {
			return &Split{Orient: n.Orient, Ratio: n.Ratio, A: a, B: n.B}, nil
		}
		b, berr := replacePane(n.B, target, fn)
		if berr == nil {
			return &Split{Orient: n.Orient, Ratio: n.Ratio, A: n.A, B: b}, nil
		}
		return root, berr
	}
	return root, fmt.Errorf("%w: unknown node %T", ErrBadLayout, root)
}

// ClosePane закрывает плитку: место переходит соседу (родительский сплит
// схлопывается). Последнюю плитку закрыть нельзя - ErrLastPane (окно
// закрывает приложение, как с последней вкладкой).
func ClosePane(root Node, id PaneID) (Node, error) {
	if root == nil {
		return root, fmt.Errorf("%w: %q", ErrPaneNotFound, id)
	}
	if _, ok := FindPane(root, id); !ok {
		return root, fmt.Errorf("%w: %q", ErrPaneNotFound, id)
	}
	if Count(root) <= 1 {
		return root, ErrLastPane
	}
	out, err := removePane(root, id)
	if err != nil {
		return root, err
	}
	return out, nil
}

// removePane удаляет лист id, схлопывая родителя в соседний ребёнок.
func removePane(n Node, id PaneID) (Node, error) {
	sp, ok := n.(*Split)
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrPaneNotFound, id)
	}
	if p, ok := sp.A.(*Pane); ok && p.ID == id {
		return sp.B, nil
	}
	if p, ok := sp.B.(*Pane); ok && p.ID == id {
		return sp.A, nil
	}
	if _, isSplit := sp.A.(*Split); isSplit {
		if next, err := removePane(sp.A, id); err == nil {
			return &Split{Orient: sp.Orient, Ratio: sp.Ratio, A: next,
				B: sp.B}, nil
		}
	}
	if _, isSplit := sp.B.(*Split); isSplit {
		if next, err := removePane(sp.B, id); err == nil {
			return &Split{Orient: sp.Orient, Ratio: sp.Ratio, A: sp.A,
				B: next}, nil
		}
	}
	return nil, fmt.Errorf("%w: %q", ErrPaneNotFound, id)
}

// SwapPanes меняет плитки местами (drag&drop swap, SPEC U4/L5): узлы
// дерева остаются, меняются местами содержимое листьев (id и заголовок).
func SwapPanes(root Node, a, b PaneID) error {
	if a == b {
		return nil
	}
	pa, ok := FindPane(root, a)
	if !ok {
		return fmt.Errorf("%w: %q", ErrPaneNotFound, a)
	}
	pb, ok := FindPane(root, b)
	if !ok {
		return fmt.Errorf("%w: %q", ErrPaneNotFound, b)
	}
	*pa, *pb = *pb, *pa
	return nil
}

// Equalize выравнивает все сплиты дерева (равные доли): двойной клик по
// разделителю и кнопка «Выровнять» (SPEC U4/L4).
func Equalize(root Node) {
	if sp, ok := root.(*Split); ok {
		equalizeSplit(sp)
	}
}

// equalizeSplit рекурсивно ставит ratio 0.5.
func equalizeSplit(sp *Split) {
	if sp == nil {
		return
	}
	sp.Ratio = 0.5
	if a, ok := sp.A.(*Split); ok {
		equalizeSplit(a)
	}
	if b, ok := sp.B.(*Split); ok {
		equalizeSplit(b)
	}
}

// ParsePreset разбирает имя сетки "КолxСтр" (регистр не важен), например
// 2x2, 3x2, 1x2. Границы: 1..8 в каждом измерении и не более 16 плиток.
func ParsePreset(name string) (cols, rows int, err error) {
	s := strings.ToLower(strings.TrimSpace(name))
	parts := strings.Split(s, "x")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("%w: %q", ErrBadPreset, name)
	}
	cols, err = strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return 0, 0, fmt.Errorf("%w: %q", ErrBadPreset, name)
	}
	rows, err = strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return 0, 0, fmt.Errorf("%w: %q", ErrBadPreset, name)
	}
	if cols < 1 || cols > 8 || rows < 1 || rows > 8 ||
		cols*rows > maxPresetPanes {
		return 0, 0, fmt.Errorf("%w: %q (1..8, максимум %d плиток)",
			ErrBadPreset, name, maxPresetPanes)
	}
	return cols, rows, nil
}

// Preset разворачивает сетку "КолxСтр" в дерево сплитов с равными долями
// (SPEC U4/L7). Плитки нумеруются pane-1..pane-N в порядке depth-first:
// 2x2 = H(0.5, V(0.5,p1,p2), V(0.5,p3,p4)) - как в плане.
func Preset(name string) (Node, error) {
	cols, rows, err := ParsePreset(name)
	if err != nil {
		return nil, err
	}
	n := 0
	next := func() *Pane {
		n++
		return NewLeaf(PaneID(fmt.Sprintf("pane-%d", n)))
	}
	// Колонка из rows плиток: доли 1/2, 2/3, ... (равные высоты).
	column := func() Node {
		node := Node(next())
		for i := 2; i <= rows; i++ {
			node = NewSplit(SplitV, float64(i-1)/float64(i), node, next())
		}
		return node
	}
	node := column()
	for i := 2; i <= cols; i++ {
		node = NewSplit(SplitH, float64(i-1)/float64(i), node, column())
	}
	return node, nil
}

// DropZone - куда отпущена перетаскиваемая плитка (SPEC U4/L4).
type DropZone int

// Зоны приёма плитки при перетаскивании.
const (
	// DropCenter - на другую плитку: обмен местами (swap).
	DropCenter DropZone = iota
	// DropLeft/DropRight - сплит целью влево/вправо (вертикальная граница).
	DropLeft
	DropRight
	// DropTop/DropBottom - сплит целью вверх/вниз.
	DropTop
	DropBottom
)

// String возвращает имя зоны (для журнала/тестов).
func (z DropZone) String() string {
	switch z {
	case DropLeft:
		return "left"
	case DropRight:
		return "right"
	case DropTop:
		return "top"
	case DropBottom:
		return "bottom"
	}
	return "center"
}

// DropZoneAt возвращает зону приёма по точке (x,y) внутри прямоугольника
// w x h: края (четверть стороны) - сплит, середина - swap.
//
// Углы относятся к ближайшей стороне: так перетаскивание в угол не
// «угадывает» между двумя сплитами.
func DropZoneAt(x, y, w, h float64) DropZone {
	if w <= 0 || h <= 0 {
		return DropCenter
	}
	// Расстояния до сторон; у края - сплит в эту сторону.
	dl, dr := x, w-x
	dt, db := y, h-y
	edgeW, edgeH := w/4, h/4
	best := DropCenter
	bestDist := math.Inf(1)
	consider := func(d float64, z DropZone, limit float64) {
		if d <= limit && d < bestDist {
			best, bestDist = z, d
		}
	}
	consider(dl, DropLeft, edgeW)
	consider(dr, DropRight, edgeW)
	consider(dt, DropTop, edgeH)
	consider(db, DropBottom, edgeH)
	return best
}

// MovePane переносит плитку from к цели to (SPEC U4/L4).
//
// DropCenter - обмен местами (SwapPanes), остальные зоны - сплит цели в
// указанную сторону. Дерево не мутируется на месте: возвращается новый
// корень; при ошибке - исходный.
func MovePane(root Node, from, to PaneID, zone DropZone) (Node, error) {
	if from == to {
		return root, nil
	}
	if _, ok := FindPane(root, from); !ok {
		return root, fmt.Errorf("%w: %q", ErrPaneNotFound, from)
	}
	if _, ok := FindPane(root, to); !ok {
		return root, fmt.Errorf("%w: %q", ErrPaneNotFound, to)
	}
	if zone == DropCenter {
		// Копия: MovePane не мутирует исходное дерево (как SplitPane/
		// ClosePane), иначе повторный вызов по тому же корню видел бы
		// уже переставленное дерево.
		out := cloneNode(root)
		if err := SwapPanes(out, from, to); err != nil {
			return root, err
		}
		return out, nil
	}
	if zone != DropLeft && zone != DropRight &&
		zone != DropTop && zone != DropBottom {
		return root, fmt.Errorf("%w: unknown drop zone %d",
			ErrBadLayout, zone)
	}
	// Запомнить содержимое листа (id + заголовок) и убрать его из дерева.
	src, _ := FindPane(root, from)
	moved := *src
	trimmed, err := removePane(root, from)
	if err != nil {
		return root, err
	}
	repl, err := replacePane(trimmed, to, func(t *Pane) Node {
		pane := &Pane{ID: moved.ID, Title: moved.Title}
		switch zone {
		case DropLeft:
			return NewSplit(SplitH, 0.5, pane, t)
		case DropRight:
			return NewSplit(SplitH, 0.5, t, pane)
		case DropTop:
			return NewSplit(SplitV, 0.5, pane, t)
		case DropBottom:
			return NewSplit(SplitV, 0.5, t, pane)
		}
		return t
	})
	if err != nil {
		return root, err
	}
	return repl, nil
}

// cloneNode глубоко копирует дерево (плитки копируются по значению).
func cloneNode(n Node) Node {
	switch t := n.(type) {
	case *Pane:
		if t == nil {
			return nil
		}
		cp := *t
		return &cp
	case *Split:
		if t == nil {
			return nil
		}
		return &Split{Orient: t.Orient, Ratio: t.Ratio,
			A: cloneNode(t.A), B: cloneNode(t.B)}
	}
	return nil
}

// Layout - раскладка окна: дерево, активная и зум-плитка (SPEC U4/L6).
//
// В режиме вкладок дерево вырождено (одна плитка на окно), но та же
// структура: переход tabs<->tiles не теряет терминалы (P5).
type Layout struct {
	// Root - дерево плиток (nil - раскладки нет).
	Root Node
	// Active - активная плитка (фокус клавиатуры).
	Active PaneID
	// Zoomed - плитка, развёрнутая на всё окно ("" - зум выключен).
	Zoomed PaneID
}

// NewLayout создаёт раскладку с активной первой плиткой.
func NewLayout(root Node) *Layout {
	l := &Layout{Root: root}
	if p, ok := FindPane(root, firstPaneID(root)); ok {
		l.Active = p.ID
	}
	return l
}

// firstPaneID возвращает id первой плитки дерева (DFS), если она есть.
func firstPaneID(root Node) PaneID {
	var id PaneID
	Walk(root, func(p *Pane) bool {
		id = p.ID
		return false
	})
	return id
}

// Zoom переключает зум плитки (SPEC U4/L6): повторный вызов для той же
// плитки возвращает раскладку.
func (l *Layout) Zoom(id PaneID) error {
	if l == nil {
		return fmt.Errorf("%w: nil layout", ErrBadLayout)
	}
	if _, ok := FindPane(l.Root, id); !ok {
		return fmt.Errorf("%w: %q", ErrPaneNotFound, id)
	}
	if l.Zoomed == id {
		l.Zoomed = ""
		return nil
	}
	l.Zoomed = id
	return nil
}

// Unzoom снимает зум (плитка остаётся активной).
func (l *Layout) Unzoom() {
	if l != nil {
		l.Zoomed = ""
	}
}

// Visible возвращает плитки, которые надо показать: при зуме - только
// зум-плитку, иначе все (в порядке depth-first).
func (l *Layout) Visible() []*Pane {
	if l == nil {
		return nil
	}
	if l.Zoomed != "" {
		if p, ok := FindPane(l.Root, l.Zoomed); ok {
			return []*Pane{p}
		}
	}
	return Panes(l.Root)
}

// Serialize кодирует дерево в JSON формата плана (§4.7):
//
//	{"pane":{"id":"pane-1","title":"..."}}
//	{"split":["H",0.5,<a>,<b>]}
func Serialize(root Node) ([]byte, error) {
	v, err := nodeValue(root)
	if err != nil {
		return nil, err
	}
	return json.Marshal(v)
}

// nodeValue превращает узел в значение для json.Marshal.
func nodeValue(n Node) (any, error) {
	switch t := n.(type) {
	case *Pane:
		if t == nil || t.ID == "" {
			return nil, fmt.Errorf("%w: empty pane id", ErrBadLayout)
		}
		pane := map[string]any{"id": string(t.ID)}
		if t.Title != "" {
			pane["title"] = t.Title
		}
		return map[string]any{"pane": pane}, nil
	case *Split:
		if t == nil || t.A == nil || t.B == nil {
			return nil, fmt.Errorf("%w: split without children", ErrBadLayout)
		}
		a, err := nodeValue(t.A)
		if err != nil {
			return nil, err
		}
		b, err := nodeValue(t.B)
		if err != nil {
			return nil, err
		}
		return map[string]any{
			"split": []any{t.Orient.String(),
				ClampRatio(t.Ratio, MinRatio), a, b},
		}, nil
	}
	return nil, fmt.Errorf("%w: unknown node %T", ErrBadLayout, n)
}

// Deserialize разбирает дерево из JSON.
//
// Fail-open (SPEC U4/L9): при любой ошибке возвращается одна плитка
// 1x1 (FallbackPaneID) ВМЕСТЕ с ошибкой - вызывающий пишет предупреждение
// в журнал и продолжает работу. Паники и «полудерева» нет.
func Deserialize(data []byte) (Node, error) {
	root, err := parseNode(data)
	if err != nil {
		return NewLeaf(FallbackPaneID), fmt.Errorf("%w: %v", ErrBadLayout, err)
	}
	return root, nil
}

// parseNode разбирает один узел (pane или split).
func parseNode(data []byte) (Node, error) {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(data, &obj); err != nil {
		return nil, err
	}
	if len(obj) != 1 {
		return nil, fmt.Errorf("node must have exactly one key, got %d",
			len(obj))
	}
	if raw, ok := obj["pane"]; ok {
		return parsePane(raw)
	}
	raw, ok := obj["split"]
	if !ok {
		return nil, errors.New("unknown node key")
	}
	var parts []json.RawMessage
	if err := json.Unmarshal(raw, &parts); err != nil {
		return nil, err
	}
	if len(parts) != 4 {
		return nil, fmt.Errorf("split must have 4 parts, got %d",
			len(parts))
	}
	var orient string
	if err := json.Unmarshal(parts[0], &orient); err != nil {
		return nil, err
	}
	o, err := parseOrient(orient)
	if err != nil {
		return nil, err
	}
	var ratio float64
	if err := json.Unmarshal(parts[1], &ratio); err != nil {
		return nil, err
	}
	if !(ratio > 0 && ratio < 1) {
		return nil, fmt.Errorf("ratio %v out of (0,1)", ratio)
	}
	a, err := parseNode(parts[2])
	if err != nil {
		return nil, err
	}
	b, err := parseNode(parts[3])
	if err != nil {
		return nil, err
	}
	return &Split{Orient: o, Ratio: ClampRatio(ratio, MinRatio), A: a, B: b}, nil
}

// parsePane разбирает лист {"id":...,"title":...}.
func parsePane(raw json.RawMessage) (Node, error) {
	var p struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, err
	}
	if strings.TrimSpace(p.ID) == "" {
		return nil, errors.New("empty pane id")
	}
	return &Pane{ID: PaneID(p.ID), Title: p.Title}, nil
}

// EOF: "layout.go"
