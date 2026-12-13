// File: "tiles.go"

package fyneterm

/*
Контейнер тайловой раскладки (плитки) - SPEC U4/L1-L4, план 0057 P2.

Tiles держит дерево раскладки (layout.go) и набор терминалов: одна
плитка = один *Terminal со своим vt и pty. Раскладка считается в ОДНОЙ
функции (tileGeoms/minSize): MinSize и Layout не могут разойтись (R10,
уроки багов 0053/0054).

Размеры - в прямоугольниках, но пропорции задаёт дерево в долях, а
минимумы плиток - в клетках (Terminal.MinSize), поэтому ресайз окна
сохраняет фракции, а pty каждой плитки получает свою сетку.

В P2 нет перетаскивания границ и плиток (P3/P4): разделители рисуются,
фокус ставится кликом/программно, активная плитка подсвечивается рамкой
цвета темы.
*/

import (
	"fmt"
	"image/color"
	"math"
	"sync"

	"github.com/azorg/cterm/pkg/tabtitle"
	"github.com/azorg/cterm/pkg/vt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
)

// Минимумы и оформление плиток (SPEC U4/L4).
const (
	// MinTileCols - минимум колонок на плитку.
	MinTileCols = 2
	// MinTileRows - минимум строк на плитку.
	MinTileRows = 1
	// DefaultDivider - толщина разделителя между плитками (px).
	DefaultDivider = 4
	// DividerHit - минимальная зона захвата разделителя мышью (px,
	// SPEC U4/L4): видимая линия тоньше, но попасть по ней легко.
	DividerHit = 6
	// ActivePaneStroke - толщина рамки активной плитки (px). Рамка
	// рисуется в PaneInset, поэтому она тонкая: задача - обозначить
	// фокус, а не съесть место у текста.
	ActivePaneStroke = 1
	// PaneInset - ПОСТОЯННЫЙ отступ содержимого плитки от её края (px).
	// В этом отступе рисуется рамка активной плитки, поэтому символы у
	// края НИКОГДА не перекрываются (замечание пользователя 2026.11.21).
	// Отступ одинаков для активной и неактивной плитки, иначе содержимое
	// «прыгало» бы при смене фокуса.
	PaneInset = 2
	// GripSize - размер ручки перетаскивания активной плитки (px,
	// SPEC U4/L4): плитка тащится ТОЛЬКО за неё, чтобы не конфликтовать
	// с выделением текста в терминале (вопрос Q4 плана 0057).
	GripSize = 24
	// GripInset - отступ ручки от края плитки (px).
	GripInset = 2
)

// TilesConfig - параметры контейнера плиток (SPEC U4).
type TilesConfig struct {
	// WidgetConfig собирает конфигурацию виджета для созданного движка
	// (тема, шрифт, действия). Обязателен.
	WidgetConfig func(term *vt.Terminal) Config

	// StartSession создаёт сеанс (pty) нужного размера. Обязателен для
	// NewPane; если плитки только принимаются через Attach, может быть nil.
	StartSession func(cols, rows int) (Session, error)

	// Divider - толщина разделителя в px (0 - DefaultDivider).
	Divider float32

	// MinCols/MinRows - минимум клеток на плитку (0 - MinTileCols/
	// MinTileRows). Применяется к минимальному размеру виджета и к
	// ограничению при перетаскивании границ.
	MinCols int
	MinRows int

	// OnActiveChange вызывается после смены активной плитки.
	OnActiveChange func(*Terminal)

	// OnGripMenu вызывается по КЛИКУ на ручку активной плитки: приложение
	// показывает меню (закрыть/зум/сплит), drag ручки - перемещение.
	OnGripMenu func(*Terminal, fyne.Position)

	// OnEmpty вызывается, когда закрыта последняя плитка (приложение
	// решает, закрывать ли окно).
	OnEmpty func()

	// ShowNumbers - рисовать порядковые номера плиток (SPEC U9). nil -
	// включено (умолчание: в конфиге хранится признак ОТКЛЮЧЕНИЯ).
	ShowNumbers *bool

	// TouchTargets увеличивает ручку плитки до TouchTarget: на планшете
	// (--mobile) по ней должно быть легко попасть пальцем, иначе меню
	// плитки (а с ним настройки/справка) практически недоступно
	// (SPEC-MOBILE M4.3/M10.4, баги 0079/0080).
	TouchTargets bool

	// TitleMode - какой источник даёт заголовок плитки (SPEC U3 п.7):
	// tabtitle.Auto (и пусто) - OSC > программа > каталог. Тот же
	// режим, что у вкладок (ключ tabs.title-mode): при переходе
	// tiles<->tabs подпись не меняет вид.
	TitleMode tabtitle.Mode
}

// Tiles - контейнер плиток терминала.
//
// Все методы, меняющие виджеты, вызываются из главной горутины Fyne
// (как у Tabs); модель защищена мьютексом для чтения из тестов/фоновых
// проверок.
type Tiles struct {
	cfg TilesConfig

	// exitUI - доставка закрытия плитки в главную горутину Fyne.
	// nil - fyne.Do; подменяется тестами (см. Tabs.exitUI, баг 0228).
	exitUI func(func())

	mu     sync.Mutex
	layout *Layout
	panes  map[PaneID]*Terminal
	// objects - объекты текущей раскладки в порядке tileGeoms
	// (плитки/разделители), затем рамка активной плитки.
	objects   []fyne.CanvasObject
	dividers  []*canvas.Rectangle
	highlight *canvas.Rectangle
	grip      *tileGrip // «три точки» активной плитки: меню и перетаскивание
	drop      *canvas.Rectangle
	root      *fyne.Container

	// Состояние перетаскивания плитки за ручку (P4): активная плитка
	// (источник), цель и зона приёма. Ведётся на главной горутине.
	dragging   bool
	dropTarget PaneID
	dropZone   DropZone

	// titles - заголовки плиток: OSC 0/2 от программы и имя
	// foreground-процесса (SPEC U3 п.7). В режиме плиток панели нет, но
	// заголовки нужны при переходе в вкладки (баг 2026.11.20: в новой
	// вкладке показывалось «bash» вместо заголовка оболочки).
	titles map[PaneID]*paneTitle

	// titleMode - действующие правила заголовка плитки (SPEC U3 п.7):
	// из TilesConfig и меняются на ходу (SetTitleMode).
	titleMode tabtitle.Mode

	// variant - действующая раскладка каталога (doc/history/tiles-layouts/tiles.txt).
	// Пусто - раскладка не из каталога/структура менялась.
	variant string
	// lastRoot - последнее дерево (сохраняется при закрытии ПОСЛЕДНЕЙ
	// плитки: OnEmpty пишет состояние уже с пустым контейнером, а форму
	// раскладки нужно сохранить для следующего запуска).
	lastRoot Node

	// closed - контейнер закрыт вместе с окном (Tiles.Shutdown).
	// Как Tabs.closed: после этого watcher сеанса не имеет права
	// планировать ClosePane в Fyne - драйвер уже останавливается
	// (механизм бага 0179, баг 0021).
	closed bool
}

// NewTiles создаёт пустой контейнер плиток.
func NewTiles(cfg TilesConfig) (*Tiles, error) {
	if cfg.WidgetConfig == nil {
		return nil, fmt.Errorf("%w: TilesConfig.WidgetConfig is nil",
			ErrBadConfig)
	}
	if cfg.Divider <= 0 {
		cfg.Divider = DefaultDivider
	}
	if cfg.MinCols <= 0 {
		cfg.MinCols = MinTileCols
	}
	if cfg.MinRows <= 0 {
		cfg.MinRows = MinTileRows
	}
	t := &Tiles{
		cfg:       cfg,
		layout:    &Layout{},
		panes:     make(map[PaneID]*Terminal),
		titleMode: titleModeOf(cfg.TitleMode),
	}
	t.highlight = canvas.NewRectangle(color.Transparent)
	t.highlight.StrokeWidth = ActivePaneStroke
	thDefault := vt.DefaultTheme()
	t.highlight.StrokeColor = thDefault.TabActiveFg
	t.highlight.Hide()
	t.grip = newTileGrip(t)
	t.grip.Hide()
	t.drop = canvas.NewRectangle(color.Transparent)
	t.drop.StrokeWidth = ActivePaneStroke
	t.drop.CornerRadius = 2
	t.drop.Hide()
	t.root = container.New(tilesLayout{t})
	t.rebuild()
	return t, nil
}

// ShowNumbers сообщает, рисуются ли номера плиток (SPEC U9): выключено
// явно или терминал один (нумеровать нечего).
func (t *Tiles) ShowNumbers() bool {
	t.mu.Lock()
	on := true
	if t.cfg.ShowNumbers != nil {
		on = *t.cfg.ShowNumbers
	}
	n := len(t.panes)
	t.mu.Unlock()
	return on && n > 1
}

// SetShowNumbers включает/выключает номера плиток на ходу (SPEC U9) и
// сразу пересчитывает знаки.
func (t *Tiles) SetShowNumbers(on bool) {
	t.mu.Lock()
	t.cfg.ShowNumbers = &on
	t.mu.Unlock()
	t.refreshNumbers()
}

// ClearPaneNumbers убирает знаки номеров у всех плиток: вызывается при
// переходе в режим вкладок (там номера видны на панели, SPEC U9).
func (t *Tiles) ClearPaneNumbers() {
	for _, w := range t.Panes() {
		if w != nil {
			w.SetPaneNumber(0)
		}
	}
}

// refreshNumbers раздаёт плиткам номера по порядку DFS - тому же, в котором
// работают Ctrl+PageUp/PageDown и Ctrl+Shift+N (SPEC U9). При одной плите
// или выключенной настройке номера снимаются.
func (t *Tiles) refreshNumbers() {
	if !t.ShowNumbers() {
		for _, w := range t.Panes() {
			if w != nil {
				w.SetPaneNumber(0)
			}
		}
		return
	}
	i := 0
	for _, id := range t.IDs() {
		t.mu.Lock()
		w := t.panes[id]
		t.mu.Unlock()
		i++
		if w != nil {
			w.SetPaneNumber(i)
		}
	}
}

// DividerSize возвращает фактическую толщину разделителя: не меньше
// зоны захвата мышью (DividerHit), даже если видимая линия тоньше.
func (t *Tiles) DividerSize() float32 { return dividerExtent(t.cfg.Divider) }

// dividerExtent переводит толщину линии в размер объекта-разделителя.
func dividerExtent(divider float32) float32 {
	if divider < DividerHit {
		return DividerHit
	}
	return divider
}

// Container возвращает объект Fyne для окна.
func (t *Tiles) Container() fyne.CanvasObject { return t.root }

// canvas возвращает канву, на которой размещён контейнер (nil - ещё нет).
func (t *Tiles) canvas() fyne.Canvas {
	app := fyne.CurrentApp()
	if app == nil {
		return nil
	}
	return app.Driver().CanvasForObject(t.root)
}

// Count возвращает число плиток.
func (t *Tiles) Count() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.panes)
}

// Panes возвращает виджеты плиток в порядке depth-first (порядок сборки
// обратно в вкладки, SPEC U4/L8).
func (t *Tiles) Panes() []*Terminal {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]*Terminal, 0, len(t.panes))
	Walk(t.layout.Root, func(p *Pane) bool {
		if w := t.panes[p.ID]; w != nil {
			out = append(out, w)
		}
		return true
	})
	return out
}

// IDs возвращает идентификаторы плиток в порядке depth-first.
func (t *Tiles) IDs() []PaneID {
	t.mu.Lock()
	defer t.mu.Unlock()
	var out []PaneID
	Walk(t.layout.Root, func(p *Pane) bool {
		out = append(out, p.ID)
		return true
	})
	return out
}

// Active возвращает активную плитку (nil - плиток нет).
func (t *Tiles) Active() *Terminal {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.panes[t.layout.Active]
}

// ActiveID возвращает идентификатор активной плитки ("" - нет).
func (t *Tiles) ActiveID() PaneID {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.layout.Active
}

// Tree возвращает КОПИЮ раскладки (дерево общее - только для чтения/
// сохранения в состояние; менять через методы Tiles).
func (t *Tiles) Tree() Layout {
	t.mu.Lock()
	defer t.mu.Unlock()
	return *t.layout
}

// Attach принимает уже созданный терминал как плитку id.
//
// Если плиток нет - терминал становится корнем; иначе плитка делит
// активную вправо (SplitH). Используется приложением при переходе
// tabs->tiles: терминалы (и их pty) не пересоздаются (SPEC U4/L1).
func (t *Tiles) Attach(w *Terminal, id PaneID) error {
	return t.attach(w, id, SplitH)
}

// attach - Attach с ориентацией сплита активной плитки.
func (t *Tiles) attach(w *Terminal, id PaneID, o Orient) error {
	t.mu.Lock()
	target := t.layout.Active
	t.mu.Unlock()
	return t.attachAt(w, id, o, target)
}

// attachAt принимает терминал как плитку id, деля ПЛИТКУ target.
//
// target - плитка, которую делим; пустой или отсутствующий - активная
// (так ведёт себя Attach). Отдельный аргумент нужен «новой плите в
// конец»: делим ПОСЛЕДНЮЮ плитку раскладки, а не активную (SPEC U4/L12).
func (t *Tiles) attachAt(w *Terminal, id PaneID, o Orient,
	target PaneID) error {
	if w == nil {
		return fmt.Errorf("%w: nil terminal", ErrBadConfig)
	}
	if id == "" {
		return fmt.Errorf("%w: empty pane id", ErrBadConfig)
	}
	t.mu.Lock()
	if _, exists := t.panes[id]; exists {
		t.mu.Unlock()
		return fmt.Errorf("%w: pane %q already exists", ErrBadConfig, id)
	}
	if t.layout.Root == nil {
		t.layout.Root = NewLeaf(id)
	} else {
		if _, ok := FindPane(t.layout.Root, target); !ok {
			target = firstPaneID(t.layout.Root)
		}
		root, err := SplitPane(t.layout.Root, target, o, id)
		if err != nil {
			t.mu.Unlock()
			return err
		}
		t.layout.Root = root
	}
	t.panes[id] = w
	t.layout.Active = id
	t.variant = "" // структура изменилась - раскладка каталога больше не та
	t.mu.Unlock()

	// Минимум плитки - клетки из конфигурации (SPEC U4/L4), а не
	// стартовая сетка.
	w.SetMinGrid(t.cfg.MinCols, t.cfg.MinRows)
	// Клик/фокус на плитке делает её активной.
	w.SetOnFocus(func() { _ = t.Select(id) })
	// Заголовок из OSC 0/2 программы: в плитках панели нет, но заголовок
	// нужен при переходе в вкладки (баг 2026.11.20).
	if term := w.Terminal(); term != nil {
		cb := term.Callbacks()
		prev := cb.Title
		cb.Title = func(title string) {
			if prev != nil {
				prev(title)
			}
			t.setPaneTitle(id, title)
		}
		term.SetCallbacks(cb)
	}
	// Идентификатор принадлежит ЛИСТУ: пересчёт по позиции при переносе
	// между контейнерами не должен менять «адрес» плитки (баг 0023).
	w.SetPaneID(id)
	// Сторож сеанса ОБЯЗАТЕЛЕН и для новых плиток (NewPane -> attach):
	// без него завершившийся процесс не переиспользуется (зомби), см.
	// Test_Tiles_NewPaneWatch. Сторож один и живёт в листе (баг 0023).
	t.adopt(w)
	t.rebuild()
	_ = t.Select(id)
	return nil
}

// NewPane создаёт новую плитку (движок + pty) и делит ею активную.
//
// o - SplitH (вправо) или SplitV (вниз). Возвращает новый терминал.
func (t *Tiles) NewPane(o Orient) (*Terminal, error) {
	if t.cfg.StartSession == nil {
		return nil, fmt.Errorf("%w: TilesConfig.StartSession is nil",
			ErrBadConfig)
	}
	cols, rows := 80, 24
	t.mu.Lock()
	if a := t.panes[t.layout.Active]; a != nil {
		cols, rows = a.GridSize()
	}
	t.mu.Unlock()

	term, err := vt.New(cols, rows)
	if err != nil {
		return nil, err
	}
	w, err := NewTerminal(t.cfg.WidgetConfig(term))
	if err != nil {
		return nil, err
	}
	sess, err := t.cfg.StartSession(cols, rows)
	if err != nil {
		return nil, err
	}
	w.SetSession(sess)
	id := t.nextPaneID()
	if err := t.attach(w, id, o); err != nil {
		_ = sess.Close()
		return nil, err
	}
	return w, nil
}

// AppendPane создаёт новую плитку В КОНЦЕ раскладки (после последней
// плитки в порядке обхода) и делает её активной: то же, что новая вкладка
// в режиме вкладок + переход в плитки, но без пересоздания сеансов
// (SPEC U4/L12, требование пользователя 2026.11.20: Ctrl+Shift+T не
// должен быть «разбить активную плитку» - для этого есть Ctrl+Shift+E/O).
func (t *Tiles) AppendPane(o Orient) (*Terminal, error) {
	if t.cfg.StartSession == nil {
		return nil, fmt.Errorf("%w: TilesConfig.StartSession is nil",
			ErrBadConfig)
	}
	cols, rows := 80, 24
	t.mu.Lock()
	if a := t.panes[t.layout.Active]; a != nil {
		cols, rows = a.GridSize()
	}
	var target PaneID
	Walk(t.layout.Root, func(p *Pane) bool {
		target = p.ID
		return true
	})
	t.mu.Unlock()

	term, err := vt.New(cols, rows)
	if err != nil {
		return nil, err
	}
	w, err := NewTerminal(t.cfg.WidgetConfig(term))
	if err != nil {
		return nil, err
	}
	sess, err := t.cfg.StartSession(cols, rows)
	if err != nil {
		return nil, err
	}
	w.SetSession(sess)
	id := t.nextPaneID()
	if err := t.attachAt(w, id, o, target); err != nil {
		_ = sess.Close()
		return nil, err
	}
	return w, nil
}

// paneTitle - заголовок плитки: OSC 0/2, имя foreground-процесса и его
// рабочий каталог (SPEC U3 п.7). Видимый заголовок выбирает режим
// tabs.title-mode (pkg/tabtitle).
type paneTitle struct {
	osc      string
	procName string
	procDir  string
}

// paneOSCTitle возвращает OSC-заголовок плитки ("" - программа его не
// задавала).
func (t *Tiles) paneOSCTitle(id PaneID) string {
	t.mu.Lock()
	defer t.mu.Unlock()
	if tl := t.titles[id]; tl != nil {
		return tl.osc
	}
	return ""
}

// setPaneTitle запоминает OSC-заголовок плитки (вызывается движком при
// OSC 0/2) и обновляет Title листа дерева.
func (t *Tiles) setPaneTitle(id PaneID, title string) {
	title = trimTitle(title)
	if title == "" {
		return
	}
	t.mu.Lock()
	if t.titles == nil {
		t.titles = make(map[PaneID]*paneTitle)
	}
	tl := t.titles[id]
	if tl == nil {
		tl = &paneTitle{}
		t.titles[id] = tl
	}
	tl.osc = title
	if p, ok := FindPane(t.layout.Root, id); ok {
		p.Title = tl.display(t.titleMode)
	}
	t.mu.Unlock()
}

// display возвращает видимый заголовок плитки по режиму tabs.title-mode:
// переименования у плиток нет, Default пуст - неизвестное даёт «»
// (номер плитки рисуется отдельно, SPEC U9).
func (tl *paneTitle) display(mode tabtitle.Mode) string {
	if tl == nil {
		return ""
	}
	return tabtitle.Resolve(mode, tabtitle.Parts{
		OSC:     tl.osc,
		Program: tl.procName,
		Dir:     tl.procDir,
	}, false)
}

// RefreshTitles обновляет заголовки плиток по foreground-процессам
// (SPEC U3 п.7): в плитках панели нет, но заголовки нужны при переходе в
// вкладки (баг 2026.11.20). Возвращает true, если что-то изменилось.
func (t *Tiles) RefreshTitles() bool {
	t.mu.Lock()
	panes := make(map[PaneID]*Terminal, len(t.panes))
	for id, w := range t.panes {
		panes[id] = w
	}
	t.mu.Unlock()

	changed := false
	for id, w := range panes {
		info, err := w.ProcInfo()
		if err != nil {
			continue
		}
		t.mu.Lock()
		if t.titles == nil {
			t.titles = make(map[PaneID]*paneTitle)
		}
		tl := t.titles[id]
		if tl == nil {
			tl = &paneTitle{}
			t.titles[id] = tl
		}
		if tl.osc == "" {
			// Заголовок мог прийти до подписки: виджет помнит последний
			// OSC 0/2 сам (баг 2026.11.20).
			if osc := w.LastOSCTitle(); osc != "" {
				tl.osc = osc
				changed = true
			}
		}
		if tl.procName != info.Name || tl.procDir != info.Dir {
			tl.procName, tl.procDir = info.Name, info.Dir
			changed = true
		}
		if p, ok := FindPane(t.layout.Root, id); ok {
			if disp := tl.display(t.titleMode); p.Title != disp {
				p.Title = disp
				changed = true
			}
		}
		t.mu.Unlock()
	}
	return changed
}

// SetTitleMode задаёт режим заголовка плиток (SPEC U3 п.7, ключ
// tabs.title-mode) и пересчитывает их из уже известных источников.
//
// Режим общий с вкладками: при переходе tiles<->tabs подпись не меняет
// вид (приложение ставит его обоим контейнерам).
func (t *Tiles) SetTitleMode(m tabtitle.Mode) {
	m = titleModeOf(m)
	t.mu.Lock()
	if t.titleMode == m {
		t.mu.Unlock()
		return
	}
	t.titleMode = m
	Walk(t.layout.Root, func(p *Pane) bool {
		if tl := t.titles[p.ID]; tl != nil {
			p.Title = tl.display(m)
		}
		return true
	})
	t.mu.Unlock()
}

// AddPane создаёт новую плитку В КОНЦЕ и НЕ пересобирает раскладку:
// существующие плитки остаются на своих местах (SPEC U4/L13).
//
// Ориентация сплита выбирается так, чтобы клетки оставались «альбомными»
// (doc/history/tiles-layouts/tiles.txt: ширина терминала важнее высоты): широкая последняя
// плитка делится по вертикали (снизу), вытянутая - по горизонтали
// (справа). Каталог раскладок (1|4, 1+4, 2x2 …) - это Ctrl+Shift+L
// (layout-cycle), а не добавление: он переставляет все плитки, и при
// добавлении «в конец» пользователь терял бы карту расположения (баг
// 2026.11.20: после Ctrl+Shift+T раскладка выглядела «совсем иной»).
func (t *Tiles) AddPane(_ string) (*Terminal, error) {
	// Ориентация по форме ПОСЛЕДНЕЙ плитки (её и делим).
	o := SplitH
	t.mu.Lock()
	var last *Terminal
	var lastID PaneID
	Walk(t.layout.Root, func(p *Pane) bool {
		lastID = p.ID
		return true
	})
	last = t.panes[lastID]
	t.mu.Unlock()
	if last != nil {
		// Выбираем ось, при которой клетки ближе к «альбомной» форме
		// (4:3..16:9, doc/history/tiles-layouts/tiles.txt: ширина важнее высоты).
		size := last.Size()
		if size.Width > 0 && size.Height > 0 {
			w, h := float64(size.Width), float64(size.Height)
			const want = 1.6 // желаемое отношение ширины к высоте
			scoreH := math.Abs(math.Log((w / 2) / h / want))
			scoreV := math.Abs(math.Log(w / (h / 2) / want))
			if scoreV < scoreH {
				o = SplitV
			}
		}
	}
	return t.AppendPane(o)
}

// nextPaneID возвращает свободный идентификатор pane-N (максимальный
// номер + 1): после переноса из вкладок номера могут быть любыми.
func (t *Tiles) nextPaneID() PaneID {
	t.mu.Lock()
	defer t.mu.Unlock()
	max := 0
	for id := range t.panes {
		if n, ok := paneNumber(id); ok && n > max {
			max = n
		}
	}
	return PaneID(fmt.Sprintf("pane-%d", max+1))
}

// Select делает плитку активной и ставит ей фокус клавиатуры.
func (t *Tiles) Select(id PaneID) error {
	t.mu.Lock()
	if _, ok := FindPane(t.layout.Root, id); !ok {
		t.mu.Unlock()
		return fmt.Errorf("%w: %q", ErrPaneNotFound, id)
	}
	t.layout.Active = id
	// Переключение при РАЗВЁРНУТОЙ плите ПЕРЕНОСИТ зум на выбранную:
	// Ctrl+PageUp/Down и Super+стрелки должны переключать плитки, а
	// выбранная - разворачиваться на всё окно (требование пользователя
	// 2026.11.20). Обратная операция - отдельное действие «Уменьшить
	// плитку» (layout-unzoom).
	movedZoom := t.layout.Zoomed != "" && t.layout.Zoomed != id
	if movedZoom {
		t.layout.Zoomed = id
	}
	w := t.panes[id]
	t.mu.Unlock()

	if movedZoom {
		t.relayout()
	}
	t.RefreshColors()
	t.root.Refresh()
	if c := t.canvas(); c != nil && w != nil &&
		c.Focused() != fyne.Focusable(w) {
		c.Focus(w)
	}
	if t.cfg.OnActiveChange != nil {
		t.cfg.OnActiveChange(w)
	}
	return nil
}

// ClosePane закрывает плитку: сеанс завершается, место переходит соседу,
// фокус - первой оставшейся плите. Последняя плитка - OnEmpty (окно
// закрывает приложение).
func (t *Tiles) ClosePane(id PaneID) error {
	t.mu.Lock()
	if t.closed {
		// Окно закрывается/закрыто: модель и Fyne больше не трогаем
		// (закрытие сеансов уже сделал Shutdown, баг 0021).
		t.mu.Unlock()
		return nil
	}
	if _, ok := t.panes[id]; !ok {
		t.mu.Unlock()
		return fmt.Errorf("%w: %q", ErrPaneNotFound, id)
	}
	w := t.panes[id]
	if len(t.panes) == 1 {
		// Последняя плитка: дерево пустеет, окно закрывает приложение
		// (OnEmpty). Модель ClosePane такую операцию запрещает
		// (ErrLastPane) - на уровне контейнера это штатное закрытие.
		t.lastRoot = t.layout.Root
		delete(t.panes, id)
		t.layout.Root = nil
		t.layout.Active = ""
		t.layout.Zoomed = ""
		t.variant = ""
		t.mu.Unlock()
		w.SetOnFocus(nil)
		if sess := w.Session(); sess != nil {
			_ = sess.Close()
		}
		t.rebuild()
		if t.cfg.OnEmpty != nil {
			t.cfg.OnEmpty()
		}
		return nil
	}
	root, err := ClosePane(t.layout.Root, id)
	if err != nil {
		t.mu.Unlock()
		return err
	}
	delete(t.panes, id)
	t.layout.Root = root
	t.variant = ""
	if t.layout.Zoomed == id {
		t.layout.Zoomed = ""
	}
	if t.layout.Active == id {
		t.layout.Active = firstPaneID(root)
	}
	active := t.layout.Active
	empty := len(t.panes) == 0
	t.mu.Unlock()

	if w != nil {
		w.SetOnFocus(nil)
		if sess := w.Session(); sess != nil {
			_ = sess.Close()
		}
	}
	t.rebuild()
	if empty {
		if t.cfg.OnEmpty != nil {
			t.cfg.OnEmpty()
		}
		return nil
	}
	return t.Select(active)
}

// adopt подписывает плитку на завершение сеанса (баг 0023).
//
// Сторож сеанса один и живёт в листе (Terminal.WatchSession): контейнер
// только указывает, куда доставить уведомление. Повторный перенос листа не
// добавляет сторожей (раньше их число росло с каждым переключением
// вкладки<->плитки).
func (t *Tiles) adopt(w *Terminal) {
	if w == nil {
		return
	}
	w.SetOnSessionExit(t.onSessionExit)
	w.WatchSession()
}

// unadopt снимает подписку на завершение сеанса (перенос листа в другой
// контейнер): у листа нет владельца, закрывать нечего.
func (t *Tiles) unadopt(w *Terminal) {
	if w != nil {
		w.SetOnSessionExit(nil)
	}
}

// onSessionExit закрывает плитку вышедшего сеанса (SPEC U4, баг 0023).
//
// Вызывается из горутины сторожа листа; закрытие меняет виджеты Fyne,
// поэтому только через главную горутину и только если контейнер не закрыт
// (после остановки драйвера это паника NotInitialized, баг 0179). Плитка
// ищется по виджету: номер мог смениться при переносе между контейнерами.
func (t *Tiles) onSessionExit(w *Terminal) {
	if t.isClosed() {
		return
	}
	fn := func() {
		if t.isClosed() {
			return
		}
		_ = t.CloseWidget(w)
	}
	if t.exitUI != nil {
		t.exitUI(fn)
		return
	}
	fyne.Do(fn)
}

// CloseWidget закрывает плитку по её виджету (баг 0023).
//
// Нужно сторожу сеанса: к моменту закрытия плитка могла сменить номер, а
// виджет листа не меняется никогда.
func (t *Tiles) CloseWidget(w *Terminal) error {
	if w == nil {
		return fmt.Errorf("%w: nil terminal", ErrBadConfig)
	}
	t.mu.Lock()
	var id PaneID
	for pid, pw := range t.panes {
		if pw == w {
			id = pid
			break
		}
	}
	t.mu.Unlock()
	if id == "" {
		// Лист уже не здесь (закрыт/перенесён в вкладки): закрывать нечего.
		return nil
	}
	return t.ClosePane(id)
}

// Running сообщает, сколько плиток ещё выполняет процесс (SPEC U3 п.8,
// баг 0021). Завершившаяся плитка закрывается сама (onSessionExit), поэтому
// вышедшие сеансы не считаются (баг 0023).
func (t *Tiles) Running() int {
	if t == nil {
		return 0
	}
	t.mu.Lock()
	widgets := make([]*Terminal, 0, len(t.panes))
	for _, w := range t.panes {
		widgets = append(widgets, w)
	}
	t.mu.Unlock()
	n := 0
	for _, w := range widgets {
		if w != nil && w.Session() != nil && !w.Exited() {
			n++
		}
	}
	return n
}

// Shutdown закрывает плитки вместе с окном: сеансы получают SIGHUP,
// watcher-ы больше не трогают Fyne (после остановки драйвера это паника
// NotInitialized, баг 0179). Повторный вызов безопасен.
func (t *Tiles) Shutdown() {
	if t == nil {
		return
	}
	t.mu.Lock()
	if t.closed {
		t.mu.Unlock()
		return
	}
	t.closed = true
	widgets := make([]*Terminal, 0, len(t.panes))
	for _, w := range t.panes {
		widgets = append(widgets, w)
	}
	// Модель плиток пустеет, как у Tabs.Shutdown: закрытые сеансы больше
	// не считаются работающими (Running) и никто не ждёт, что плитка
	// останется в раскладке - окно уходит.
	t.panes = nil
	t.mu.Unlock()
	for _, w := range widgets {
		if w == nil {
			continue
		}
		w.SetOnFocus(nil)
		if sess := w.Session(); sess != nil {
			_ = sess.Close()
		}
	}
}

// Swap меняет плитки местами (drag&drop swap, SPEC U4/L5).
func (t *Tiles) Swap(a, b PaneID) error {
	t.mu.Lock()
	if err := SwapPanes(t.layout.Root, a, b); err != nil {
		t.mu.Unlock()
		return err
	}
	t.mu.Unlock()
	t.rebuild()
	return nil
}

// Move переносит плитку from к цели to (SPEC U4/L4): зона DropCenter -
// обмен местами, края - сплит цели в эту сторону.
func (t *Tiles) Move(from, to PaneID, zone DropZone) error {
	if from == to {
		return nil
	}
	t.mu.Lock()
	root, err := MovePane(t.layout.Root, from, to, zone)
	if err != nil {
		t.mu.Unlock()
		return err
	}
	t.layout.Root = root
	if _, ok := FindPane(root, t.layout.Active); !ok {
		t.layout.Active = firstPaneID(root)
	}
	active := t.layout.Active
	t.mu.Unlock()
	t.withSizesHold(func() {
		t.rebuild()
		_ = t.Select(active)
	})
	return nil
}

// SavedRoot возвращает дерево для сохранения в состоянии: текущее, а
// если контейнер уже пуст (закрыта последняя плитка) - последнее.
func (t *Tiles) SavedRoot() Node {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.layout.Root != nil {
		return t.layout.Root
	}
	return t.lastRoot
}

// LayoutVariant возвращает имя действующей раскладки каталога ("" -
// раскладка построена вручную/структура менялась).
func (t *Tiles) LayoutVariant() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.variant
}

// LayoutVariants возвращает доступные раскладки для текущего числа
// плиток (каталог doc/history/tiles-layouts/tiles.txt; >10 - эвристические auto-*).
func (t *Tiles) LayoutVariants() []string {
	t.mu.Lock()
	n := len(t.panes)
	t.mu.Unlock()
	return LayoutVariants(n)
}

// withSizesHold выполняет fn, приостановив пересчёт сетки у всех плиток, и
// после применяет ИТОГОВЫЙ размер по одному разу.
//
// Нужно для программных перестроек раскладки (перестановка, закрытие, зум,
// добавление): Fyne в процессе может дать плите промежуточные размеры, и vt
// выталкивал строки экрана в историю - полосой прокрутки было видно
// «ложную историю» (баг 2026.11.20).
func (t *Tiles) withSizesHold(fn func()) {
	widgets := t.Panes()
	for _, w := range widgets {
		w.SetResizeSuspended(true)
	}
	if fn != nil {
		fn()
	}
	for _, w := range t.Panes() {
		w.SetResizeSuspended(false)
	}
	for _, w := range widgets {
		if !containsTerminal(t.Panes(), w) {
			// Лист убран из контейнера - вернуть его в нормальный режим.
			w.SetResizeSuspended(false)
		}
	}
}

// containsTerminal сообщает, есть ли виджет в списке.
func containsTerminal(list []*Terminal, w *Terminal) bool {
	for _, it := range list {
		if it == w {
			return true
		}
	}
	return false
}

// suppressHints включает/выключает плашку размера у всех плиток на время
// ПРОГРАММНОЙ перестройки раскладки: размер меняется не пользователем, и
// плашки при перераспределении плиток лишние (SPEC W9, замечание
// пользователя 2026.11.20 - Ctrl+Shift+L).
func (t *Tiles) suppressHints(on bool) {
	for _, w := range t.Panes() {
		w.SetResizeHintSuppressed(on)
	}
}

// ApplyLayout перестраивает раскладку на variant, СОХРАНЯЯ плитки, их
// сеансы, заголовки и активную плитку (SPEC U4/L2/L11).
func (t *Tiles) ApplyLayout(variant string) error {
	// Размеры плиток меняются программно (смена сетки) - плашки размера
	// не показываем (см. suppressHints).
	t.suppressHints(true)
	defer t.suppressHints(false)
	t.mu.Lock()
	ids := make([]PaneID, 0, len(t.panes))
	Walk(t.layout.Root, func(p *Pane) bool {
		ids = append(ids, p.ID)
		return true
	})
	if len(ids) == 0 {
		t.mu.Unlock()
		return fmt.Errorf("%w: no panes", ErrBadLayout)
	}
	root, err := LayoutTreeFor(ids, variant)
	if err != nil {
		t.mu.Unlock()
		return err
	}
	// Заголовки переносим из действующего дерева (по id).
	titles := make(map[PaneID]string, len(ids))
	Walk(t.layout.Root, func(p *Pane) bool {
		titles[p.ID] = p.Title
		return true
	})
	Walk(root, func(p *Pane) bool {
		p.Title = titles[p.ID]
		return true
	})
	active := t.layout.Active
	t.layout.Root = root
	t.lastRoot = root
	t.layout.Zoomed = ""
	t.variant = variant
	t.mu.Unlock()
	t.rebuild()
	return t.Select(active)
}

// CycleLayout переключает раскладку по кругу (delta=+1/-1) для текущего
// числа плиток и возвращает её имя. Любимая раскладка запоминается
// приложением (state).
func (t *Tiles) CycleLayout(delta int) (string, error) {
	t.mu.Lock()
	n := len(t.panes)
	current := t.variant
	root := t.layout.Root
	ids := make([]PaneID, 0, n)
	Walk(root, func(p *Pane) bool {
		ids = append(ids, p.ID)
		return true
	})
	t.mu.Unlock()
	variants := LayoutVariants(n)
	if len(variants) == 0 {
		return "", fmt.Errorf("%w: no layouts", ErrBadLayout)
	}
	// Начинаем с текущего варианта, а если раскладка собрана вручную
	// (variant неизвестен) - с варианта, совпадающего по ФОРМЕ.
	cur := LayoutVariantIndex(n, current)
	if cur < 0 {
		cur = shapeVariantIndex(ids, variants, root)
	}
	// Следующий вариант, ФОРМА которого отличается от текущего дерева:
	// в каталоге есть варианты одной формы (например 2x1 и «tiled» для
	// двух плиток), и переход на такой вариант выглядел как «нажатие
	// ничего не изменило» - приходилось жать дважды (баг 2026.11.20).
	for k := 1; k <= len(variants); k++ {
		i := (cur + delta*k) % len(variants)
		if i < 0 {
			i += len(variants)
		}
		tree, err := LayoutTreeFor(ids, variants[i])
		if err != nil {
			continue
		}
		if root != nil && sameShape(root, tree) {
			continue
		}
		next := variants[i]
		if err := t.ApplyLayout(next); err != nil {
			return "", err
		}
		return next, nil
	}
	// Все варианты совпадают по форме с текущей: менять нечего.
	return current, nil
}

// shapeVariantIndex возвращает индекс варианта, ФОРМА которого совпадает
// с текущим деревом (доли не сравниваются), или -1.
func shapeVariantIndex(ids []PaneID, variants []string, root Node) int {
	if root == nil {
		return -1
	}
	for i, v := range variants {
		tree, err := LayoutTreeFor(ids, v)
		if err != nil {
			continue
		}
		if sameShape(root, tree) {
			return i
		}
	}
	return -1
}

// sameShape сравнивает деревья по ФОРМЕ: ориентации сплитов и вложенность,
// без долей и идентификаторов плиток.
func sameShape(a, b Node) bool {
	sa, okA := a.(*Split)
	sb, okB := b.(*Split)
	if !okA || !okB {
		_, pa := a.(*Pane)
		_, pb := b.(*Pane)
		return pa && pb
	}
	if sa.Orient != sb.Orient {
		return false
	}
	return sameShape(sa.A, sb.A) && sameShape(sa.B, sb.B)
}

// PaneIndex возвращает позицию плитки в порядке DFS (-1 - нет).
func (t *Tiles) PaneIndex(id PaneID) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	index := -1
	i := 0
	Walk(t.layout.Root, func(p *Pane) bool {
		if p.ID == id {
			index = i
			return false
		}
		i++
		return true
	})
	return index
}

// MoveActiveTo переносит активную плитку на позицию index (0-based) в
// порядке DFS. Активность сохраняется (SPEC U4/L4: «те же клавиши, что и
// для вкладок»). Возвращает false, если позиция недоступна.
func (t *Tiles) MoveActiveTo(index int) bool {
	t.mu.Lock()
	ids := make([]PaneID, 0, len(t.panes))
	Walk(t.layout.Root, func(p *Pane) bool {
		ids = append(ids, p.ID)
		return true
	})
	from := -1
	for i, id := range ids {
		if id == t.layout.Active {
			from = i
			break
		}
	}
	if from < 0 || index < 0 || index >= len(ids) || index == from {
		t.mu.Unlock()
		return false
	}
	// Перемещение - ОБМЕН ЛИСТЬЕВ в существующем дереве (пузырьком от from
	// к index): форма раскладки и доли всех сплитов сохраняются, заголовки
	// переезжают вместе с плиткой (*pa, *pb = *pb, *pa). Раньше дерево
	// пересобиралось через LayoutTreeFor, который ставит доли по
	// умолчанию - границы «выравнивались» при Ctrl+Shift+PgUp/PgDn, хотя
	// пользователь менял только порядок (баг 2026.11.20).
	moved := ids[from]
	root := t.layout.Root
	if root == nil {
		t.mu.Unlock()
		return false
	}
	step := 1
	if index < from {
		step = -1
	}
	for i := from; i != index; i += step {
		next := i + step
		if err := SwapPanes(root, ids[i], ids[next]); err != nil {
			t.mu.Unlock()
			return false
		}
		ids[i], ids[next] = ids[next], ids[i]
	}
	t.layout.Active = moved
	t.mu.Unlock()
	// Перестановка не должна менять размеры «промежуточно»: иначе vt
	// выталкивает строки в историю, и в прокрутке видно «ложную историю».
	t.withSizesHold(func() {
		t.rebuild()
		_ = t.Select(moved)
	})
	return true
}

// MoveActiveBy сдвигает активную плитку на delta позиций (за край - false).
func (t *Tiles) MoveActiveBy(delta int) bool {
	t.mu.Lock()
	active := t.layout.Active
	t.mu.Unlock()
	from := t.PaneIndex(active)
	if from < 0 {
		return false
	}
	return t.MoveActiveTo(from + delta)
}

// NextPane делает активной следующую плитку в порядке DFS (Ctrl+Tab,
// SPEC U4/L10). Tab остаётся программе - фокус переключается сочетанием.
func (t *Tiles) NextPane() bool { return t.cyclePane(+1) }

// PrevPane делает активной предыдущую плитку (Ctrl+Shift+Tab).
func (t *Tiles) PrevPane() bool { return t.cyclePane(-1) }

// cyclePane переключает активную плитку по кругу в порядке DFS.
func (t *Tiles) cyclePane(delta int) bool {
	t.mu.Lock()
	ids := make([]PaneID, 0, len(t.panes))
	Walk(t.layout.Root, func(p *Pane) bool {
		ids = append(ids, p.ID)
		return true
	})
	active := t.layout.Active
	t.mu.Unlock()
	if len(ids) < 2 {
		return false
	}
	index := 0
	for i, id := range ids {
		if id == active {
			index = i
			break
		}
	}
	index = (index + delta + len(ids)) % len(ids)
	return t.Select(ids[index]) == nil
}

// FocusNeighbor переключает фокус на ближайшую плитку в направлении
// (dx, dy): -1/0/1 (SPEC U4/L10, Super+стрелки). Возвращает false, если в
// этом направлении плиток нет.
func (t *Tiles) FocusNeighbor(dx, dy int) bool {
	t.mu.Lock()
	root := t.layout.Root
	active := t.layout.Active
	divider := dividerExtent(t.cfg.Divider)
	size := fyne.Size{}
	if t.root != nil {
		size = t.root.Size()
	}
	t.mu.Unlock()
	if root == nil || (dx == 0 && dy == 0) {
		return false
	}
	var cur tileRect
	ok := false
	geoms := tileGeoms(root, size, divider)
	for _, g := range geoms {
		if !g.Divider && g.Pane == active {
			cur, ok = g.Rect, true
			break
		}
	}
	if !ok {
		return false
	}
	cx := cur.Pos.X + cur.Size.Width/2
	cy := cur.Pos.Y + cur.Size.Height/2
	var best PaneID
	bestScore := float64(1 << 30)
	for _, g := range geoms {
		if g.Divider || g.Pane == active {
			continue
		}
		px := g.Rect.Pos.X + g.Rect.Size.Width/2
		py := g.Rect.Pos.Y + g.Rect.Size.Height/2
		var along, across float64
		switch {
		case dx > 0:
			along, across = float64(px-cx), math.Abs(float64(py-cy))
		case dx < 0:
			along, across = float64(cx-px), math.Abs(float64(py-cy))
		case dy > 0:
			along, across = float64(py-cy), math.Abs(float64(px-cx))
		default:
			along, across = float64(cy-py), math.Abs(float64(px-cx))
		}
		if along <= 1 {
			continue // не в этом направлении
		}
		// Ближе по оси - важнее; поперёк - штраф, чтобы не «прыгать»
		// через ряд.
		score := along + 2*across
		if score < bestScore {
			best, bestScore = g.Pane, score
		}
	}
	if best == "" {
		return false
	}
	return t.Select(best) == nil
}

// SetMinCells задаёт минимум клеток на плитку (SPEC U4/L4) и применяет
// его к существующим виджетам; раскладка пересчитывается.
func (t *Tiles) SetMinCells(cols, rows int) {
	if cols <= 0 {
		cols = MinTileCols
	}
	if rows <= 0 {
		rows = MinTileRows
	}
	t.mu.Lock()
	t.cfg.MinCols, t.cfg.MinRows = cols, rows
	list := make([]*Terminal, 0, len(t.panes))
	for _, w := range t.panes {
		list = append(list, w)
	}
	t.mu.Unlock()
	for _, w := range list {
		if w != nil {
			w.SetMinGrid(cols, rows)
		}
	}
	t.relayout()
}

// Equalize выравнивает доли всех сплитов (двойной клик по разделителю).
func (t *Tiles) Equalize() {
	t.mu.Lock()
	Equalize(t.layout.Root)
	t.mu.Unlock()
	t.rebuild()
}

// Zoom переключает зум плитки (SPEC U4/L6).
func (t *Tiles) Zoom(id PaneID) error {
	t.mu.Lock()
	if err := t.layout.Zoom(id); err != nil {
		t.mu.Unlock()
		return err
	}
	t.mu.Unlock()
	// Пересчитать раскладку: без relayout скрытые плитки остаются на
	// местах, и повторное нажатие не возвращало к обычному виду
	// (баг 2026.11.20: «увеличенную плитку нельзя уменьшить»).
	t.withSizesHold(t.relayout)
	return nil
}

// Unzoom возвращает обычную раскладку (все плитки видны) и оставляет
// активной прежнюю плитку. Отдельное действие с собственной горячей
// клавишей: «вернуть плитки» не должно требовать угадывать переключатель
// (требование пользователя 2026.11.20).
func (t *Tiles) Unzoom() bool {
	t.mu.Lock()
	zoomed := t.layout.Zoomed
	t.layout.Unzoom()
	t.mu.Unlock()
	if zoomed == "" {
		return false
	}
	t.withSizesHold(t.relayout)
	return true
}

// Zoomed возвращает идентификатор развёрнутой плитки ("" - обычный вид).
func (t *Tiles) Zoomed() PaneID {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.layout.Zoomed
}

// Refresh перекрашивает разделители и рамку активной плитки по текущей
// теме (приложение вызывает после смены темы) и перерисовывает контейнер.
func (t *Tiles) Refresh() {
	t.RefreshColors()
	t.root.Refresh()
}

// RefreshColors перекрашивает разделители и рамку активной плитки по
// ТЕМЕ ТЕРМИНАЛА (не глобальной Fyne): рамка активной - светлый
// TabActiveFg темы, видна на любой палитре (SPEC U4/L10).
func (t *Tiles) RefreshColors() {
	sep := theme.Current().Color(theme.ColorNameSeparator, theme.VariantDark)
	focus := color.Color(theme.Current().Color(theme.ColorNameFocus,
		theme.VariantDark))
	t.mu.Lock()
	active := t.panes[t.layout.Active]
	t.mu.Unlock()
	if active != nil {
		th := tabButtonTheme(&tab{widget: active})
		focus = th.TabActiveFg
	}
	t.mu.Lock()
	for _, d := range t.dividers {
		d.FillColor = sep
		d.Refresh()
	}
	t.highlight.StrokeColor = focus
	t.highlight.Refresh()
	t.drop.StrokeColor = focus
	t.drop.FillColor = dropFill(focus)
	t.drop.Refresh()
	t.mu.Unlock()
}

// rebuild пересобирает список объектов из дерева (порядок tileGeoms).
//
// Вызывается только из главной горутины Fyne.
func (t *Tiles) rebuild() {
	t.mu.Lock()
	root := t.layout.Root
	panes := make(map[PaneID]*Terminal, len(t.panes))
	for id, w := range t.panes {
		panes[id] = w
	}
	divider := dividerExtent(t.cfg.Divider)
	t.mu.Unlock()

	geoms := tileGeoms(root, fyne.NewSize(0, 0), divider)
	objs := make([]fyne.CanvasObject, 0, len(geoms)+1)
	divs := make([]*canvas.Rectangle, 0, len(geoms))
	sep := theme.Current().Color(theme.ColorNameSeparator, theme.VariantDark)
	for _, g := range geoms {
		if g.Divider {
			d := newTileDivider(t, g.Path, g.Orient)
			d.setColor(sep)
			divs = append(divs, d.rect)
			objs = append(objs, d)
			continue
		}
		if w := panes[g.Pane]; w != nil {
			objs = append(objs, w)
		}
	}
	t.mu.Lock()
	t.objects = objs
	t.dividers = divs
	t.root.Objects = append(objs, t.grip, t.highlight, t.drop)
	t.mu.Unlock()
	// Перерисовать КАЖДУЮ плитку: после переноса между контейнерами
	// (tabs<->tiles) Fyne не всегда перерисовывает виджет, пока он не
	// получит фокус - вторая плитка оставалась чёрной до Tab (регресс
	// 2026.11.19). Refresh всех листов дешевле, чем «лечить» фокусом.
	for _, w := range panes {
		if w != nil {
			w.Refresh()
		}
	}
	t.root.Refresh()
	// Структура изменилась (закрытие/сплит/смена режима): раскладку надо
	// пересчитать сразу. Fyne не вызывает Layout, если размер контейнера
	// не менялся, и оставшаяся плитка не занимала освободившееся место.
	t.relayout()
	// Номера плиток соответствуют порядку DFS (SPEC U9): пересчитываются
	// при каждом структурном изменении (создание/закрытие/перестановка/
	// смена раскладки).
	t.refreshNumbers()
}

// tileRect - прямоугольник в единицах Fyne (позиция + размер).
type tileRect struct {
	Pos  fyne.Position
	Size fyne.Size
}

// tileGeom - прямоугольник плитки или разделителя.
type tileGeom struct {
	Pane    PaneID
	Divider bool
	// Path - путь к сплиту от корня (false - A, true - B); только для
	// разделителя: по нему перетаскивание находит свой сплит.
	Path []bool
	// Orient/Extent - ориентация сплита и его размер по оси перетаскивания
	// (для пересчёта долей в P3).
	Orient Orient
	Extent float32
	Rect   tileRect
}

// tileGeoms раскладывает дерево в прямоугольники size.
//
// Порядок обхода: поддерево A, разделитель, поддерево B. Он же - порядок
// объектов в контейнере (rebuild) и порядок прямоугольников в Layout;
// поэтому MinSize и Layout используют одну модель.
func tileGeoms(root Node, size fyne.Size, divider float32) []tileGeom {
	if divider <= 0 {
		divider = DefaultDivider
	}
	var out []tileGeom
	addGeoms(root, fyne.NewPos(0, 0), size, divider, nil, &out)
	return out
}

// addGeoms рекурсивно добавляет прямоугольники узла.
func addGeoms(n Node, pos fyne.Position, size fyne.Size,
	divider float32, path []bool, out *[]tileGeom) {

	switch t := n.(type) {
	case *Pane:
		*out = append(*out, tileGeom{
			Pane: t.ID,
			Rect: tileRect{Pos: pos, Size: fyne.NewSize(
				maxFloat(size.Width, 0), maxFloat(size.Height, 0))},
		})
	case *Split:
		if t.A == nil || t.B == nil {
			return
		}
		if t.Orient == SplitH {
			avail := maxFloat(size.Width-divider, 0)
			lw := roundf(float64(avail) *
				ClampRatio(t.Ratio, MinRatio))
			rw := maxFloat(size.Width-divider-lw, 0)
			addGeoms(t.A, pos, fyne.NewSize(lw, size.Height),
				divider, appendPath(path, false), out)
			*out = append(*out, tileGeom{Divider: true,
				Path:   append([]bool(nil), path...),
				Orient: SplitH, Extent: size.Width,
				Rect: tileRect{Pos: fyne.NewPos(pos.X+lw, pos.Y),
					Size: fyne.NewSize(divider,
						maxFloat(size.Height, 0))}})
			addGeoms(t.B, fyne.NewPos(pos.X+lw+divider, pos.Y),
				fyne.NewSize(rw, size.Height), divider,
				appendPath(path, true), out)
			return
		}
		avail := maxFloat(size.Height-divider, 0)
		th := roundf(float64(avail) * ClampRatio(t.Ratio, MinRatio))
		bh := maxFloat(size.Height-divider-th, 0)
		addGeoms(t.A, pos, fyne.NewSize(size.Width, th),
			divider, appendPath(path, false), out)
		*out = append(*out, tileGeom{Divider: true,
			Path:   append([]bool(nil), path...),
			Orient: SplitV, Extent: size.Height,
			Rect: tileRect{Pos: fyne.NewPos(pos.X, pos.Y+th),
				Size: fyne.NewSize(maxFloat(size.Width, 0), divider)}})
		addGeoms(t.B, fyne.NewPos(pos.X, pos.Y+th+divider),
			fyne.NewSize(size.Width, bh), divider,
			appendPath(path, true), out)
	}
}

// tilesMinSize возвращает минимальный размер дерева: по ориентации
// складывает минимумы детей и разделитель, поперёк - максимум.
func tilesMinSize(root Node, minOf func(*Pane) fyne.Size,
	divider float32) fyne.Size {

	if divider <= 0 {
		divider = DefaultDivider
	}
	return nodeMinSize(root, minOf, divider)
}

// nodeMinSize - рекурсивная часть tilesMinSize.
func nodeMinSize(n Node, minOf func(*Pane) fyne.Size,
	divider float32) fyne.Size {

	switch t := n.(type) {
	case *Pane:
		if minOf == nil {
			return fyne.Size{}
		}
		return minOf(t)
	case *Split:
		if t.A == nil || t.B == nil {
			return fyne.Size{}
		}
		a := nodeMinSize(t.A, minOf, divider)
		b := nodeMinSize(t.B, minOf, divider)
		if t.Orient == SplitH {
			return fyne.NewSize(a.Width+b.Width+divider,
				maxFloat(a.Height, b.Height))
		}
		return fyne.NewSize(maxFloat(a.Width, b.Width),
			a.Height+b.Height+divider)
	}
	return fyne.Size{}
}

// tilesLayout - раскладчик Tiles: MinSize и Layout из одной модели.
type tilesLayout struct {
	t *Tiles
}

// MinSize реализует fyne.Layout.
func (l tilesLayout) MinSize([]fyne.CanvasObject) fyne.Size {
	return l.t.minSize()
}

// Layout реализует fyne.Layout.
func (l tilesLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	l.t.applyLayout(objects, size)
}

// minSize возвращает минимальный размер контейнера.
func (t *Tiles) minSize() fyne.Size {
	t.mu.Lock()
	root := t.layout.Root
	zoom := t.layout.Zoomed
	panes := make(map[PaneID]*Terminal, len(t.panes))
	for id, w := range t.panes {
		panes[id] = w
	}
	divider := dividerExtent(t.cfg.Divider)
	t.mu.Unlock()

	if zoom != "" {
		if w := panes[zoom]; w != nil {
			return w.MinSize()
		}
	}
	minOf := func(p *Pane) fyne.Size {
		// При одной плите отступа нет — минимум как у терминала
		// (паритет с режимом вкладок, баг 0123).
		pad := float32(2 * PaneInset)
		if len(panes) <= 1 {
			pad = 0
		}
		if w := panes[p.ID]; w != nil {
			m := w.MinSize()
			return fyne.NewSize(m.Width+pad, m.Height+pad)
		}
		// Плитки ещё нет (теоретически): минимум в клетках.
		return fyne.NewSize(float32(t.cfg.MinCols)*8+pad,
			float32(t.cfg.MinRows)*16+pad)
	}
	return tilesMinSize(root, minOf, divider)
}

// applyLayout расставляет объекты по прямоугольникам дерева и рамку
// активной плитки; при зуме показывает только зум-плитку.
func (t *Tiles) applyLayout(objects []fyne.CanvasObject, size fyne.Size) {
	t.mu.Lock()
	root := t.layout.Root
	zoom := t.layout.Zoomed
	active := t.layout.Active
	divider := dividerExtent(t.cfg.Divider)
	panes := len(t.panes)
	t.mu.Unlock()

	// При ОДНОЙ плите отступа нет: содержимое занимает всю площадь, как
	// в режиме вкладок (баг 0123: при переключении Ctrl+Shift+\ с mc
	// менялись чёрные полосы слева/справа — плитка была на 2*PaneInset
	// уже, и сетка теряла столбец). Отступ нужен только там, где
	// рисуется рамка активной плитки (2+ плитки).
	inset := float32(PaneInset)
	if panes <= 1 || zoom != "" {
		// Одна плитка или зум: рамки нет — содержимое занимает всю
		// площадь (как вкладка).
		inset = 0
	}

	geoms := tileGeoms(root, size, divider)
	for i := 0; i < len(geoms) && i < len(objects); i++ {
		g := geoms[i]
		obj := objects[i]
		switch {
		case g.Divider:
			if zoom != "" {
				obj.Hide()
				continue
			}
			obj.Show()
			obj.Move(g.Rect.Pos)
			obj.Resize(g.Rect.Size)
			if d, ok := obj.(*tileDivider); ok {
				d.extent = g.Extent
			}
		case g.Pane == zoom:
			obj.Show()
			c := insetRect(tileRect{Size: size}, inset)
			obj.Move(c.Pos)
			obj.Resize(c.Size)
		case zoom != "":
			obj.Hide()
		default:
			obj.Show()
			// Содержимое плитки отступает от края на PaneInset: там
			// рисуется рамка, символы не перекрываются (при одной
			// плите отступа нет).
			c := insetRect(g.Rect, inset)
			obj.Move(c.Pos)
			obj.Resize(c.Size)
		}
	}

	// Рамка активной плитки и ручка перетаскивания (SPEC U4/L4).
	hi := t.highlight
	rect, ok := tileRect{}, false
	for _, g := range geoms {
		if g.Pane == active {
			rect, ok = g.Rect, true
			break
		}
	}
	if zoom != "" {
		// Развёрнутая плитка занимает весь контейнер.
		rect, ok = tileRect{Size: size}, true
		active = zoom
	}
	// При ОДНОЙ плите и при РАЗВЁРНУТОЙ (зум) плите рамка не нужна: она
	// совпадает с краем окна и только «обводит» терминал (замечание
	// пользователя 2026.11.20). Ручка «три точки» ОСТАЁТСЯ: это индикатор
	// режима и вход в меню плитки (SPEC U10); при зуме - возврат к плиткам.
	if panes <= 1 || zoom != "" {
		hi.Hide()
		hi.Refresh()
		if active == "" || !ok {
			t.grip.Hide()
			t.grip.Refresh()
			return
		}
		placeGrip(t.grip, insetRect(rect, inset))
		return
	}
	if active == "" || !ok {
		hi.Hide()
		hi.Refresh()
		t.grip.Hide()
		t.grip.Refresh()
		return
	}
	hi.Show()
	hi.Move(rect.Pos)
	hi.Resize(rect.Size)
	hi.Refresh()

	// Ручка «три точки» - в правом верхнем углу содержимого активной
	// плитки: меню плитки и перетаскивание (SPEC U4/L4/U10).
	placeGrip(t.grip, insetRect(rect, inset))
}

// placeGrip ставит ручку «три точки» в правый верхний угол содержимого
// плитки (rect уже без отступа PaneInset).
func placeGrip(grip *tileGrip, rect tileRect) {
	if grip == nil {
		return
	}
	// Сторона ручки - от ТЕМЫ (иконка + отступы), а не фиксированные
	// GripSize: при крупном ui.scale иконка не вмещалась и «съезжала» в
	// угол (баг 0087). GripSize остаётся минимумом.
	side := grip.MinSize()
	min := theme.SizeForWidget(theme.SizeNameInlineIcon, grip) +
		2*theme.SizeForWidget(theme.SizeNameInnerPadding, grip)
	if min <= 0 {
		min = GripSize
	}
	if min < GripSize {
		min = GripSize
	}
	// Мобильный режим: ручка - полноценная тач-цель (SPEC-MOBILE
	// M4.3/M10.4), иначе меню плитки не нащупать пальцем (баги 0079/0080).
	if grip.owner != nil && grip.owner.cfg.TouchTargets && min < TouchTarget {
		min = TouchTarget
	}
	if side.Width < min {
		side.Width = min
	}
	if side.Height < min {
		side.Height = min
	}
	grip.Show()
	grip.Move(fyne.NewPos(
		rect.Pos.X+rect.Size.Width-side.Width-GripInset,
		rect.Pos.Y+GripInset))
	grip.Resize(side)
	grip.Refresh()
}

// maxFloat возвращает максимум a и b (b может быть 0).
func maxFloat(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

// insetRect уменьшает прямоугольник на d со всех сторон (не меньше нуля).
func insetRect(r tileRect, d float32) tileRect {
	w := r.Size.Width - 2*d
	h := r.Size.Height - 2*d
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	return tileRect{Pos: fyne.NewPos(r.Pos.X+d, r.Pos.Y+d),
		Size: fyne.NewSize(w, h)}
}

// roundf округляет до ближайшего целого (доли -> пиксели без «дрожания»).
func roundf(v float64) float32 {
	return float32(math.Round(v))
}

// panePath возвращает путь от корня к плитке id (true - правая/нижняя
// ветка сплита).
func panePath(n Node, id PaneID, path []bool) ([]bool, bool) {
	switch t := n.(type) {
	case *Pane:
		if t.ID == id {
			return append([]bool(nil), path...), true
		}
	case *Split:
		if p, ok := panePath(t.A, id, append(path, false)); ok {
			return p, true
		}
		if p, ok := panePath(t.B, id, append(path, true)); ok {
			return p, true
		}
	}
	return nil, false
}

// sizeAtPath вычисляет размер узла по пути от корня при размере окна size
// (разделители divider), как в tileGeoms.
func sizeAtPath(root Node, path []bool, size fyne.Size,
	divider float32) fyne.Size {

	n := root
	cur := size
	for _, toB := range path {
		sp, ok := n.(*Split)
		if !ok {
			return cur
		}
		if sp.Orient == SplitH {
			avail := maxFloat(cur.Width-divider, 0)
			lw := roundf(float64(avail) * ClampRatio(sp.Ratio, MinRatio))
			rw := maxFloat(cur.Width-divider-lw, 0)
			if toB {
				n, cur = sp.B, fyne.NewSize(rw, cur.Height)
			} else {
				n, cur = sp.A, fyne.NewSize(lw, cur.Height)
			}
			continue
		}
		avail := maxFloat(cur.Height-divider, 0)
		th := roundf(float64(avail) * ClampRatio(sp.Ratio, MinRatio))
		bh := maxFloat(cur.Height-divider-th, 0)
		if toB {
			n, cur = sp.B, fyne.NewSize(cur.Width, bh)
		} else {
			n, cur = sp.A, fyne.NewSize(cur.Width, th)
		}
	}
	return cur
}

// ResizeActive ДВИГАЕТ границу на dx/dy КЛЕТОК в сторону стрелки: находит
// ближайший (снизу вверх) сплит нужной ориентации и сдвигает его долю на
// ширину/высоту клетки с учётом минимумов (SPEC U4/L4/L12). Signы: +1 -
// вправо/вниз, -1 - влево/вверх; сторона активной плитки значения не
// имеет - граница уезжает туда, куда указывает стрелка (для левой плитки
// Right её растит, для правой - уменьшает). Вкладки окна не меняются.
// Возвращает false, если подходящего сплита нет.
func (t *Tiles) ResizeActive(dx, dy int) bool {
	if dx == 0 && dy == 0 {
		return false
	}
	t.mu.Lock()
	root := t.layout.Root
	active := t.layout.Active
	w := t.panes[active]
	size := fyne.Size{}
	if t.root != nil {
		size = t.root.Size()
	}
	divider := dividerExtent(t.cfg.Divider)
	panes := make(map[PaneID]*Terminal, len(t.panes))
	for id, p := range t.panes {
		panes[id] = p
	}
	t.mu.Unlock()
	if root == nil || w == nil || size.Width <= 0 || size.Height <= 0 {
		return false
	}
	path, ok := panePath(root, active, nil)
	if !ok {
		return false
	}
	cw, ch := w.CellSize()
	// Ближайший сплит нужной ориентации: снизу вверх по пути.
	for i := len(path) - 1; i >= 0; i-- {
		sp := splitAtPath(root, path[:i])
		if sp == nil {
			continue
		}
		horizontal := sp.Orient == SplitH
		if (dx != 0 && !horizontal) || (dy != 0 && horizontal) {
			continue
		}
		sz := sizeAtPath(root, path[:i], size, divider)
		avail := float64(sz.Width) - float64(divider)
		step := float64(cw)
		if !horizontal {
			avail = float64(sz.Height) - float64(divider)
			step = float64(ch)
		}
		if avail <= 0 || step <= 0 {
			continue
		}
		minOf := func(p *Pane) fyne.Size {
			if pw := panes[p.ID]; pw != nil {
				return pw.MinSize()
			}
			return fyne.NewSize(MinTileCols*8, MinTileRows*16)
		}
		aMin := nodeMinSize(sp.A, minOf, divider)
		bMin := nodeMinSize(sp.B, minOf, divider)
		minA, minB := 0.0, 0.0
		if horizontal {
			minA = float64(aMin.Width) / avail
			minB = float64(bMin.Width) / avail
		} else {
			minA = float64(aMin.Height) / avail
			minB = float64(bMin.Height) / avail
		}
		// Граница (доля первого ребёнка) сдвигается в сторону стрелки:
		// +1 - вправо/вниз (первый ребёнок растёт), -1 - влево/вверх.
		delta := dx
		if !horizontal {
			delta = dy
		}
		start := sp.Ratio
		ratio, valid := dragRatio(start, float64(delta)*step, avail,
			minA, minB)
		if !valid {
			return false
		}
		t.mu.Lock()
		sp.Ratio = ratio
		t.mu.Unlock()
		t.relayout()
		return true
	}
	return false
}

// EOF: "tiles.go"
