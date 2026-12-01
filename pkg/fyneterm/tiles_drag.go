// File: "tiles_drag.go"

package fyneterm

/*
Перетаскивание границ плиток (SPEC U4/L4, план 0057 P3).

Разделитель - отдельный виджет с зоной захвата не меньше DividerHit:
видимая линия тоньше, но попасть по ней мышью легко. Курсор -
HResize/VResize (как требует план), двойной клик выравнивает доли.

Доли пересчитываются в пикселях текущего сплита, но ограничиваются
минимумами детей В КЛЕТКАХ (Terminal.MinSize): окно не даёт утащить
границу так, чтобы плитка стала уже/ниже своего минимума.
*/

import (
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/azorg/cterm/pkg/vt"
)

// appendPath возвращает копию пути с добавленным шагом (false - A).
func appendPath(path []bool, toB bool) []bool {
	out := make([]bool, len(path)+1)
	copy(out, path)
	out[len(path)] = toB
	return out
}

// splitAtPath возвращает сплит по пути от корня (nil - нет такого).
func splitAtPath(root Node, path []bool) *Split {
	n := root
	for _, toB := range path {
		sp, ok := n.(*Split)
		if !ok {
			return nil
		}
		if toB {
			n = sp.B
		} else {
			n = sp.A
		}
	}
	sp, _ := n.(*Split)
	return sp
}

// dragRatio вычисляет новую долю сплита после смещения.
//
// start - доля до начала перетаскивания, delta - накопленное смещение в
// пикселях, avail - доступная длина по оси (без разделителя), minA/minB -
// минимумы детей в долях. Возвращает долю и признак «можно применить»
// (окно меньше суммы минимумов - перетаскивание запрещено).
func dragRatio(start, delta, avail, minA, minB float64) (float64, bool) {
	if avail <= 0 || math.IsNaN(avail) || math.IsInf(avail, 0) {
		return start, false
	}
	lo, hi := MinRatio, MaxRatio
	if minA > lo {
		lo = minA
	}
	if minB > 0 && 1-minB < hi {
		hi = 1 - minB
	}
	if lo > hi {
		return start, false
	}
	r := start + delta/avail
	if math.IsNaN(r) || math.IsInf(r, 0) {
		return start, false
	}
	if r < lo {
		r = lo
	}
	if r > hi {
		r = hi
	}
	return r, true
}

// tileDivider - разделитель плиток: Draggable, курсор, двойной клик.
type tileDivider struct {
	widget.BaseWidget

	owner  *Tiles
	path   []bool
	orient Orient

	rect   *canvas.Rectangle
	hit    float32 // зона захвата (объект целиком)
	visual float32 // толщина видимой линии

	// extent - размер сплита по оси перетаскивания (из Layout).
	extent float32

	dragging   bool
	startRatio float64
	accum      float64
}

// newTileDivider создаёт разделитель для сплита по пути path.
func newTileDivider(owner *Tiles, path []bool, o Orient) *tileDivider {
	d := &tileDivider{
		owner:  owner,
		path:   append([]bool(nil), path...),
		orient: o,
		hit:    DividerHit,
		visual: DefaultDivider,
	}
	if owner != nil {
		d.hit = dividerExtent(owner.cfg.Divider)
		if owner.cfg.Divider > 0 {
			d.visual = owner.cfg.Divider
		}
	}
	d.rect = canvas.NewRectangle(color.Transparent)
	d.ExtendBaseWidget(d)
	return d
}

// setColor задаёт цвет видимой линии (из темы).
func (d *tileDivider) setColor(c color.Color) {
	if d == nil || d.rect == nil {
		return
	}
	d.rect.FillColor = c
	d.rect.Refresh()
}

// CreateRenderer реализует fyne.Widget.
func (d *tileDivider) CreateRenderer() fyne.WidgetRenderer {
	return &tileDividerRenderer{d: d}
}

// Cursor реализует desktop.Cursorable: направление перетаскивания.
func (d *tileDivider) Cursor() desktop.Cursor {
	if d.orient == SplitH {
		return desktop.HResizeCursor
	}
	return desktop.VResizeCursor
}

// Dragged реализует fyne.Draggable.
func (d *tileDivider) Dragged(ev *fyne.DragEvent) {
	if d == nil || d.owner == nil || ev == nil {
		return
	}
	d.owner.dragDivider(d, ev.Dragged)
}

// DragEnd реализует fyne.Draggable.
//
// После перетаскивания возвращаем фокус клавиатуры активной ПЛИТКЕ:
// иначе клик по разделителю оставляет фокус вне терминала, и хоткеи
// (сплит/зум/вкладки) перестают работать до следующего клика.
func (d *tileDivider) DragEnd() {
	if d == nil {
		return
	}
	d.dragging = false
	d.accum = 0
	if d.owner != nil {
		_ = d.owner.Select(d.owner.ActiveID())
	}
}

// DoubleTapped реализует fyne.DoubleTappable: выровнять доли.
func (d *tileDivider) DoubleTapped(*fyne.PointEvent) {
	if d != nil && d.owner != nil {
		d.owner.Equalize()
	}
}

// tileDividerRenderer рисует тонкую линию по центру зоны захвата.
type tileDividerRenderer struct {
	d *tileDivider
}

// Layout реализует fyne.WidgetRenderer.
func (r *tileDividerRenderer) Layout(size fyne.Size) {
	d := r.d
	if d == nil || d.rect == nil {
		return
	}
	v := d.visual
	if v <= 0 {
		v = DefaultDivider
	}
	if d.orient == SplitH {
		d.rect.Move(fyne.NewPos((size.Width-v)/2, 0))
		d.rect.Resize(fyne.NewSize(v, size.Height))
		return
	}
	d.rect.Move(fyne.NewPos(0, (size.Height-v)/2))
	d.rect.Resize(fyne.NewSize(size.Width, v))
}

// MinSize реализует fyne.WidgetRenderer.
func (r *tileDividerRenderer) MinSize() fyne.Size {
	return fyne.NewSize(r.d.hit, r.d.hit)
}

// Refresh реализует fyne.WidgetRenderer.
func (r *tileDividerRenderer) Refresh() { r.d.rect.Refresh() }

// Objects реализует fyne.WidgetRenderer.
func (r *tileDividerRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.d.rect}
}

// Destroy реализует fyne.WidgetRenderer.
func (r *tileDividerRenderer) Destroy() {}

// dragDivider применяет смещение мыши к доле сплита разделителя.
func (t *Tiles) dragDivider(d *tileDivider, delta fyne.Delta) {
	if t == nil || d == nil {
		return
	}
	t.mu.Lock()
	sp := splitAtPath(t.layout.Root, d.path)
	panes := make(map[PaneID]*Terminal, len(t.panes))
	for id, w := range t.panes {
		panes[id] = w
	}
	divider := dividerExtent(t.cfg.Divider)
	t.mu.Unlock()
	if sp == nil || sp.Orient != d.orient || sp.A == nil || sp.B == nil {
		return
	}
	if !d.dragging {
		d.dragging = true
		d.startRatio = sp.Ratio
		d.accum = 0
	}

	avail := float64(d.extent) - float64(divider)
	if avail <= 0 {
		return
	}
	minOf := func(p *Pane) fyne.Size {
		if w := panes[p.ID]; w != nil {
			return w.MinSize()
		}
		return fyne.NewSize(MinTileCols*8, MinTileRows*16)
	}
	aMin := nodeMinSize(sp.A, minOf, divider)
	bMin := nodeMinSize(sp.B, minOf, divider)
	var minA, minB float64
	if d.orient == SplitH {
		minA = float64(aMin.Width) / avail
		minB = float64(bMin.Width) / avail
		d.accum += float64(delta.DX)
	} else {
		minA = float64(aMin.Height) / avail
		minB = float64(bMin.Height) / avail
		d.accum += float64(delta.DY)
	}
	ratio, ok := dragRatio(d.startRatio, d.accum, avail, minA, minB)
	if !ok {
		return
	}
	sp.Ratio = ratio
	t.relayout()
}

// relayout пересчитывает прямоугольники без изменения размера окна
// (после перетаскивания границы).
func (t *Tiles) relayout() {
	t.mu.Lock()
	root := t.root
	t.mu.Unlock()
	if root == nil {
		return
	}
	t.applyLayout(root.Objects, root.Size())
	root.Refresh()
}

// dropFill возвращает полупрозрачную заливку подсветки зоны приёма по
// цвету фокуса темы (не «на глаз», SPEC U4/L10).
func dropFill(focus color.Color) color.Color {
	r, g, b, a := focus.RGBA()
	if a == 0 {
		a = 0xffff
	}
	return color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8),
		B: uint8(b >> 8), A: 0x50}
}

// zoneRect возвращает прямоугольник подсветки зоны приёма внутри цели.
func zoneRect(target tileRect, zone DropZone) tileRect {
	out := target
	switch zone {
	case DropLeft:
		out.Size.Width /= 2
	case DropRight:
		out.Pos.X += out.Size.Width / 2
		out.Size.Width /= 2
	case DropTop:
		out.Size.Height /= 2
	case DropBottom:
		out.Pos.Y += out.Size.Height / 2
		out.Size.Height /= 2
	}
	return out
}

// GripTranslucency - прозрачность иконки ручки плитки в покое.
//
// Ручка 2x2 - накладка поверх РАБОЧЕЙ ОБЛАСТИ терминала, поэтому иконка
// в покое полупрозрачна (не заслоняет вывод); при наведении становится
// полностью видимой и получает подсветку, как кнопки «+»/«⋯» панели
// вкладок (требование пользователя 2026.11.28, SPEC U4/L6b).
//
// ВАЖНО: в Fyne canvas.Image.Translucency 0 - НЕПРОЗРАЧНО, 1 - полностью
// прозрачно (обратная интуитивной шкала). Поэтому 0.55 - «чуть
// просвечивает», а полностью видимая иконка - 0, а не 1 (прежнее 1.0
// делало иконку невидимой, и при наведении кнопка выглядела «тусклой»,
// баг 0236, третья итерация).
const GripTranslucency = 0.55

// gripHoverTranslucency - прозрачность иконки при наведении: 0 -
// полностью непрозрачная (см. комментарий у GripTranslucency).
const gripHoverTranslucency = 0

// tileGrip - ручка АКТИВНОЙ плитки (SPEC U4/L4): перетаскивание и
// меню действий. Иконка - сетка 2x2 (режим плиток отличается от вкладок
// с «⋯»), полупрозрачная, с подсветкой при наведении.
//
// Раньше это была штатная widget.Button (LowImportance): подсветки при
// наведении не было вовсе, а иконка была полностью непрозрачной и
// закрывала текст терминала под ней (замечание пользователя 2026.11.28).
type tileGrip struct {
	widget.BaseWidget

	owner *Tiles

	// bg - подсветка при наведении (цвет темы TabHover); в покое
	// прозрачна.
	bg *canvas.Rectangle
	// icon - иконка-сетка 2x2; Translucency меняется при наведении.
	icon *canvas.Image
	// hover - курсор над ручкой.
	hover bool
}

// newTileGrip создаёт ручку плитки.
func newTileGrip(owner *Tiles) *tileGrip {
	g := &tileGrip{owner: owner}
	g.ExtendBaseWidget(g)
	return g
}

// CreateRenderer создаёт отрисовщик ручки (фон + иконка). Геометрия и
// оформление - общие с плавающей «⋯» (overlayicon.go): паритет режимов
// «вкладки» и «плитки» (требование пользователя 2026.11.28).
func (g *tileGrip) CreateRenderer() fyne.WidgetRenderer {
	g.bg = canvas.NewRectangle(color.Transparent)
	g.icon = canvas.NewImageFromResource(theme.GridIcon())
	g.icon.FillMode = canvas.ImageFillContain
	g.icon.Translucency = GripTranslucency
	return &overlayIconRenderer{parent: g, bg: g.bg, icon: g.icon}
}

// MinSize возвращает минимальный размер ручки.
func (g *tileGrip) MinSize() fyne.Size { return overlayMinSize(g) }

// applyHover применяет цвета темы к фону и прозрачность иконке (общее
// оформление накладок-иконок).
func (g *tileGrip) applyHover() {
	overlayApply(g.bg, g.icon, g.theme(), g.hover)
}

// theme возвращает тему ТЕРМИНАЛА активной плитки для цвета подсветки
// (как у плашек вкладок: смена темы на ходу сразу видна).
func (g *tileGrip) theme() vt.Theme {
	if g.owner != nil {
		if w := g.owner.Active(); w != nil {
			th := w.Config().Theme
			if th.TabHover.A == 0 {
				_ = th.Build()
			}
			if th.TabHover.A != 0 {
				return th
			}
		}
	}
	th, _ := vt.BuiltinTheme("dark")
	_ = th.Build()
	return th
}

// MouseIn включает подсветку ручки (как у кнопок «+»/«⋯»).
func (g *tileGrip) MouseIn(*desktop.MouseEvent) {
	g.hover = true
	g.applyHover()
}

// MouseMoved требуется интерфейсом desktop.Hoverable (подсветка уже
// включена в MouseIn; движение внутри ручки ничего не меняет).
func (g *tileGrip) MouseMoved(*desktop.MouseEvent) {}

// MouseOut снимает подсветку и возвращает полупрозрачность.
func (g *tileGrip) MouseOut() {
	g.hover = false
	g.applyHover()
}

// Tapped открывает меню плитки (клик без перетаскивания).
func (g *tileGrip) Tapped(*fyne.PointEvent) {
	if g.owner != nil {
		g.owner.openGripMenu()
	}
}

// Cursor реализует desktop.Cursorable.
func (g *tileGrip) Cursor() desktop.Cursor { return desktop.PointerCursor }

// Dragged реализует fyne.Draggable.
func (g *tileGrip) Dragged(ev *fyne.DragEvent) {
	if g == nil || g.owner == nil || ev == nil {
		return
	}
	app := fyne.CurrentApp()
	if app == nil {
		return
	}
	abs := app.Driver().AbsolutePositionForObject(g).Add(ev.Position)
	g.owner.dragGrip(abs)
}

// DragEnd реализует fyne.Draggable.
func (g *tileGrip) DragEnd() {
	if g != nil && g.owner != nil {
		g.owner.finishDrop()
	}
}

// openGripMenu открывает меню плитки у ручки (клик без перетаскивания).
func (t *Tiles) openGripMenu() {
	if t == nil || t.grip == nil || t.cfg.OnGripMenu == nil {
		return
	}
	w := t.Active()
	if w == nil {
		return
	}
	app := fyne.CurrentApp()
	if app == nil {
		return
	}
	pos := app.Driver().AbsolutePositionForObject(t.grip)
	pos = pos.Add(fyne.NewPos(t.grip.Size().Width, 0))
	t.cfg.OnGripMenu(w, pos)
}

// dragGrip обновляет цель приёма по абсолютной позиции курсора.
func (t *Tiles) dragGrip(abs fyne.Position) {
	app := fyne.CurrentApp()
	if t == nil || app == nil || t.root == nil {
		return
	}
	local := abs.Subtract(app.Driver().AbsolutePositionForObject(t.root))
	t.updateDropTarget(local)
}

// updateDropTarget находит плитку под точкой и зону приёма, показывает
// подсветку (SPEC U4/L4). Точка - в координатах контейнера.
func (t *Tiles) updateDropTarget(local fyne.Position) {
	t.mu.Lock()
	root := t.layout.Root
	src := t.layout.Active
	zoom := t.layout.Zoomed
	count := len(t.panes)
	size := fyne.Size{}
	if t.root != nil {
		size = t.root.Size()
	}
	divider := dividerExtent(t.cfg.Divider)
	t.mu.Unlock()

	hide := func() {
		t.mu.Lock()
		t.dragging = false
		t.dropTarget = ""
		t.mu.Unlock()
		t.drop.Hide()
		t.drop.Refresh()
	}
	if root == nil || count < 2 || zoom != "" {
		hide()
		return
	}
	geoms := tileGeoms(root, size, divider)
	for _, g := range geoms {
		if g.Divider || g.Rect.Size.Width <= 0 || g.Rect.Size.Height <= 0 {
			continue
		}
		// Зона приёма - содержимое плитки (без отступа PaneInset):
		// подсветка не заходит на рамку/соседние плитки.
		content := insetRect(g.Rect, PaneInset)
		if local.X < content.Pos.X ||
			local.X >= content.Pos.X+content.Size.Width ||
			local.Y < content.Pos.Y ||
			local.Y >= content.Pos.Y+content.Size.Height {
			continue
		}
		zone := DropZoneAt(float64(local.X-content.Pos.X),
			float64(local.Y-content.Pos.Y),
			float64(content.Size.Width), float64(content.Size.Height))
		if g.Pane == src {
			hide()
			return
		}
		zr := zoneRect(content, zone)
		t.mu.Lock()
		t.dragging = true
		t.dropTarget, t.dropZone = g.Pane, zone
		t.mu.Unlock()
		t.drop.Show()
		t.drop.Move(zr.Pos)
		t.drop.Resize(zr.Size)
		t.drop.Refresh()
		return
	}
	hide()
}

// finishDrop применяет перестановку по последней цели (P4).
func (t *Tiles) finishDrop() {
	t.mu.Lock()
	src, target, zone, dragging := t.layout.Active, t.dropTarget,
		t.dropZone, t.dragging
	t.dragging = false
	t.dropTarget = ""
	t.mu.Unlock()
	t.drop.Hide()
	t.drop.Refresh()
	if !dragging || target == "" || target == src {
		return
	}
	_ = t.Move(src, target, zone)
}

// EOF: "tiles_drag.go"
