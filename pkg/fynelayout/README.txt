package fynelayout // import "github.com/azorg/cterm/pkg/fynelayout"

Package fynelayout - общие действия и обработчики вкладок/плиток для cterm и
ctty.

Пакет не создаёт окно и не знает приложения: он принимает контейнеры
pkg/fyneterm (Tabs/Tiles) и callback'и продукта. Метаданные действий
(идентификаторы, подписи, сочетания по умолчанию) объявлены ЗДЕСЬ один раз,
чтобы cterm и ctty не расходились (SPEC SESS-06).

CONSTANTS

const (
	// ModeTabs - классические вкладки.
	ModeTabs = "tabs"

	// ModeTiles - плитки.
	ModeTiles = "tiles"
)
    Mode - режим раскладки.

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
    Идентификаторы действий раскладки.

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
    Идентификаторы действий вкладок.

const TabMoveToPrefix = "tab-move-to-"
    TabMoveToPrefix - префикс действий «переместить вкладку на позицию N».


VARIABLES

var ErrNoLayout = errors.New("fynelayout: no layout containers")
    ErrNoLayout - нет контейнеров вкладок/плиток для операции.


FUNCTIONS

func BindFocusToTabs(reg *fyneterm.Registry, mode func() string,
	tabs func() *fyneterm.Tabs)
    BindFocusToTabs делает Super+стрелки контекстными: в режиме вкладок они
    переключают ВКЛАДКИ (Left/Right - соседняя, Up/Down - первая/последняя),
    в плитках остаётся фокус плиток (в зуме - по порядку, см. TileHandler).

func LockTabActions(reg *fyneterm.Registry, mode func() string)
    LockTabActions отключает действия вкладок в режиме плиток, кроме закрытия и
    выбора по номеру (они работают с плитками).

func MoveActiveTab(tabs *fyneterm.Tabs, delta int)
    MoveActiveTab сдвигает активную вкладку на delta.

func MoveActiveTo(tabs *fyneterm.Tabs, index int)
    MoveActiveTo перемещает активную вкладку на позицию index (0-based).

func NewPaneOrTab(tabs *fyneterm.Tabs, tiles *fyneterm.Tiles,
	inTiles func() bool, variant func(n int) string,
	onLayout func(string)) error
    NewPaneOrTab - «новый лист»: вкладка/плитка в конец.

func SwitchMode(target, preset string, tabs *fyneterm.Tabs,
	tiles *fyneterm.Tiles, minCols, minRows int,
	allowSingle bool) (string, error)
    SwitchMode переносит терминалы между вкладками и плитками.

    target - ModeTabs|ModeTiles; preset - сетка для плиток; allowSingle
    разрешает плитки при одном листе (восстановление режима).

func TabEnabled(tabs *fyneterm.Tabs, id fyneterm.ActionID) bool
    TabEnabled сообщает, доступно ли действие вкладки.

func TabHandler(id fyneterm.ActionID) func(*fyneterm.Tabs)
    TabHandler возвращает обработчик действия вкладки.

func TabMovePos(id fyneterm.ActionID) (int, bool)
    TabMovePos разбирает tab-move-to-N (N=1..10) в 0-based позицию.

func TileEnabled(id fyneterm.ActionID, t *fyneterm.Tiles, mode string) bool
    TileEnabled сообщает, доступно ли действие раскладки.

func TileHandler(id fyneterm.ActionID, c TileCallbacks) func()
    TileHandler возвращает обработчик действия раскладки.

func TileMove(t *fyneterm.Tiles, id fyneterm.ActionID)
    TileMove перемещает активную плитку действием перемещения вкладок.

func TileMoveEnabled(t *fyneterm.Tiles, id fyneterm.ActionID) bool
    TileMoveEnabled - доступность перемещения активной плитки действием вкладок
    (паритет клавиш).


TYPES

type Action struct {
	ID       string
	Label    string
	Defaults []string
}
    Action - описание действия вкладки или раскладки.

func LayoutActions(kb Bindings) []Action
    LayoutActions возвращает действия раскладки в порядке меню/справки.

func TabActions(kb Bindings) []Action
    TabActions возвращает действия вкладок в порядке справки/меню.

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
    Bindings - настраиваемые сочетания вкладок/раскладки.

func DefaultBindings() Bindings
    DefaultBindings - умолчания cterm/ctty (SPEC SESS-06).

type TileCallbacks struct {
	GetTiles     func() *fyneterm.Tiles
	Mode         func() string
	Toggle       func() error
	EnsureTiles  func() *fyneterm.Tiles
	OnLayout     func(string)
	ResizeWindow func(dx, dy int) bool
}
    TileCallbacks - то, что нужно обработчику раскладки от приложения.

