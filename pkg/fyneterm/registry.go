// File: "registry.go"

package fyneterm

import (
	"fmt"
	"sort"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
)

// ActionID - стабильный идентификатор действия терминала.
//
// Значения совпадают с именами полей секции keybindings в cterm.yaml, чтобы
// конфигурации оставались совместимыми.
type ActionID string

// Встроенные действия терминала.
const (
	// ActionCopy - скопировать выделение в CLIPBOARD и PRIMARY.
	ActionCopy ActionID = "copy"
	// ActionPaste - вставить из CLIPBOARD.
	ActionPaste ActionID = "paste"
	// ActionSelectAll - выделить экран и историю.
	ActionSelectAll ActionID = "select-all"
	// ActionClear - очистить экран и историю.
	ActionClear ActionID = "clear"
	// ActionScrollUp - история вверх на страницу.
	ActionScrollUp ActionID = "scroll-up"
	// ActionScrollDown - история вниз на страницу.
	ActionScrollDown ActionID = "scroll-down"
	// ActionScrollLineUp - история вверх на ОДНУ строку.
	ActionScrollLineUp ActionID = "scroll-line-up"
	// ActionScrollLineDown - история вниз на ОДНУ строку.
	ActionScrollLineDown ActionID = "scroll-line-down"
	// ActionScrollTop - к началу истории.
	ActionScrollTop ActionID = "scroll-top"
	// ActionScrollBottom - к «живому» экрану.
	ActionScrollBottom ActionID = "scroll-bottom"
	// ActionZoomIn - увеличить шрифт.
	ActionZoomIn ActionID = "zoom-in"
	// ActionZoomOut - уменьшить шрифт.
	ActionZoomOut ActionID = "zoom-out"
	// ActionZoomReset - вернуть размер шрифта из конфигурации.
	ActionZoomReset ActionID = "zoom-reset"
	// ActionOpacityUp - фон менее прозрачный.
	ActionOpacityUp ActionID = "opacity-up"
	// ActionOpacityDown - фон прозрачнее.
	ActionOpacityDown ActionID = "opacity-down"
	// ActionOpacityReset - вернуть стартовую прозрачность.
	ActionOpacityReset ActionID = "opacity-reset"
	// ActionFullScreen - переключить полноэкранный режим.
	ActionFullScreen ActionID = "fullscreen"
)

// Категории действий (для меню и окна настроек).
const (
	// CategoryEdit - правка и буфер обмена.
	CategoryEdit = "Edit"
	// CategoryView - вид и масштаб.
	CategoryView = "View"
	// CategoryScroll - прокрутка истории.
	CategoryScroll = "Scroll"
	// CategoryWindow - окно и полноэкранный режим.
	CategoryWindow = "Window"
	// CategoryTab - вкладки (действия приложения, SPEC U3).
	CategoryTab = "Tab"
	// CategoryLayout - раскладка окон: вкладки/плитки, сплиты, зум,
	// перемещение фокуса (SPEC U4/L5).
	CategoryLayout = "Layout"
	// CategoryApp - настройки и прочие действия приложения.
	CategoryApp = "Application"
)

// Action - одно действие терминала: единый источник для горячих клавиш,
// контекстного меню, окна настроек и справки (SPEC U1-U2).
//
// Обработчик и признак доступности задаёт владелец реестра: встроенные
// действия привязывает к себе виджет (DefaultActions), действия
// приложения (вкладки, настройки) добавляет приложение.
type Action struct {
	// ID - стабильный идентификатор.
	ID ActionID

	// Label - подпись для меню и редактора клавиш (английский, SPEC Q7).
	Label string

	// Category - группа (CategoryEdit, CategoryTab, ...).
	Category string

	// Defaults - привязки по умолчанию.
	Defaults []Binding

	// Bindings - действующие привязки (после ApplyBindings).
	Bindings []Binding

	// Handler - что делать; nil - действие описано, но не реализовано.
	Handler func()

	// Enabled - доступность действия в текущем контексте; nil - всегда
	// доступно. Меню показывает недоступные пункты отключёнными (U1).
	Enabled func() bool
}

// available сообщает, можно ли выполнить действие сейчас.
func (a *Action) available() bool {
	if a.Handler == nil {
		return false
	}
	if a.Enabled != nil && !a.Enabled() {
		return false
	}
	return true
}

// Registry - реестр действий терминала.
//
// Один экземпляр на окно/приложение: виджет добавляет в него встроенные
// действия (если их ещё нет), приложение - свои (вкладки, настройки).
// Все привязки хранятся здесь, поэтому редактор клавиш (U2) и контекстное
// меню (U1) работают с одним источником истины.
type Registry struct {
	mu   sync.RWMutex
	list []*Action
	byID map[ActionID]*Action
}

// NewRegistry создаёт пустой реестр действий.
func NewRegistry() *Registry {
	return &Registry{byID: make(map[ActionID]*Action)}
}

// Add добавляет действие. Повторное добавление с тем же ID заменяет
// описание (так приложение может переопределить подпись или обработчик,
// например в тестах), но сохраняет уже заданные привязки, если у нового
// описания они пусты.
func (r *Registry) Add(a *Action) *Action {
	if a == nil || a.ID == "" {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if old, ok := r.byID[a.ID]; ok {
		if len(a.Bindings) == 0 {
			a.Bindings = old.Bindings
		}
		if len(a.Defaults) == 0 {
			a.Defaults = old.Defaults
		}
		for i, item := range r.list {
			if item.ID == a.ID {
				r.list[i] = a
				break
			}
		}
		r.byID[a.ID] = a
		return a
	}
	r.list = append(r.list, a)
	r.byID[a.ID] = a
	return a
}

// Get возвращает действие по идентификатору.
func (r *Registry) Get(id ActionID) *Action {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.byID[id]
}

// Has сообщает, зарегистрировано ли действие.
func (r *Registry) Has(id ActionID) bool { return r.Get(id) != nil }

// All возвращает действия в порядке добавления.
func (r *Registry) All() []*Action {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*Action, len(r.list))
	copy(out, r.list)
	return out
}

// ByCategory возвращает действия категории (порядок - как в реестре).
func (r *Registry) ByCategory(category string) []*Action {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []*Action
	for _, a := range r.list {
		if a.Category == category {
			out = append(out, a)
		}
	}
	return out
}

// Invoke выполняет действие. Возвращает false, если действие неизвестно
// или недоступно.
func (r *Registry) Invoke(id ActionID) bool {
	a := r.Get(id)
	if a == nil || !a.available() {
		return false
	}
	a.Handler()
	return true
}

// Enabled сообщает, доступно ли действие сейчас.
func (r *Registry) Enabled(id ActionID) bool {
	a := r.Get(id)
	return a != nil && a.available()
}

// SetBindings заменяет действующие привязки действия.
func (r *Registry) SetBindings(id ActionID, list []Binding) error {
	a := r.Get(id)
	if a == nil {
		return fmt.Errorf("%w: unknown action %q", ErrBadBinding, id)
	}
	r.mu.Lock()
	a.Bindings = append([]Binding(nil), list...)
	r.mu.Unlock()
	return nil
}

// ResetBindings возвращает все действия к привязкам по умолчанию.
func (r *Registry) ResetBindings() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, a := range r.list {
		a.Bindings = append([]Binding(nil), a.Defaults...)
	}
}

// Dispatch выполняет действие, привязанное к нажатию клавиши с
// модификаторами. Возвращает true, если сочетание поглощено терминалом.
func (r *Registry) Dispatch(key fyne.KeyName, mods Modifiers) bool {
	if key == "" {
		return false
	}
	if a := r.match(key, mods); a != nil {
		// Недоступное действие всё равно поглощает сочетание (иначе оно
		// уйдёт программе), но не выполняется.
		if a.available() {
			a.Handler()
		}
		return true
	}
	return false
}

// DispatchShortcut выполняет действие для сочетания Fyne.
func (r *Registry) DispatchShortcut(sc *desktop.CustomShortcut) bool {
	if sc == nil {
		return false
	}
	return r.Dispatch(sc.KeyName, modsFromFyne(sc.Modifier))
}

// match ищет действие по привязке (без учёта доступности: недоступное
// действие всё равно поглощает сочетание, чтобы не уйти программе).
func (r *Registry) match(key fyne.KeyName, mods Modifiers) *Action {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, a := range r.list {
		for _, b := range a.Bindings {
			if b.Matches(key, mods) {
				return a
			}
		}
	}
	return nil
}

// BindingConflict - одно сочетание назначено нескольким действиям.
type BindingConflict struct {
	// Binding - спорное сочетание.
	Binding Binding

	// Actions - идентификаторы действий, претендующих на сочетание.
	Actions []ActionID
}

// Conflicts возвращает конфликты привязок: одно сочетание на несколько
// действий (редактор клавиш не даёт такое сохранить, SPEC U2 п.7).
func (r *Registry) Conflicts() []BindingConflict {
	r.mu.RLock()
	defer r.mu.RUnlock()
	owners := make(map[string][]ActionID)
	seen := make(map[string]map[ActionID]bool)
	var order []string
	for _, a := range r.list {
		for _, b := range a.Bindings {
			key := b.String()
			if seen[key] == nil {
				seen[key] = make(map[ActionID]bool)
				order = append(order, key)
			}
			// Одно и то же сочетание у одного действия (Ctrl+plus и
			// Ctrl+equal - это KeyEqual) конфликтом не является.
			if seen[key][a.ID] {
				continue
			}
			seen[key][a.ID] = true
			owners[key] = append(owners[key], a.ID)
		}
	}
	var out []BindingConflict
	for _, key := range order {
		ids := owners[key]
		if len(ids) < 2 {
			continue
		}
		var b Binding
		for _, a := range r.list {
			for _, cand := range a.Bindings {
				if cand.String() == key {
					b = cand
				}
			}
		}
		out = append(out, BindingConflict{Binding: b, Actions: ids})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Binding.String() < out[j].Binding.String()
	})
	return out
}

// ApplyBindings применяет привязки из конфигурации: непустой список
// заменяет привязки действия, пустой отключает его, nil - оставить по
// умолчанию. Неизвестное действие - ошибка (fail-closed).
func (r *Registry) ApplyBindings(spec map[ActionID][]Binding) error {
	ids := make([]string, 0, len(spec))
	for id, list := range spec {
		if !r.Has(id) {
			return fmt.Errorf("%w: unknown action %q", ErrBadBinding, id)
		}
		if list == nil {
			continue
		}
		if err := r.SetBindings(id, list); err != nil {
			return err
		}
		ids = append(ids, string(id))
	}
	sort.Strings(ids)
	return nil
}

// ActionLabel возвращает КАНОНИЧЕСКУЮ (английскую) подпись действия.
//
// Английский текст - ключ перевода интерфейса (SPEC Q9): окно меню и
// настройки переводят подпись через lang.L в момент показа, а справка
// `cterm --help` печатает её как есть. Поэтому справка CLI не зависит от
// локали пользователя (doc/CODING-STANDARD.md: тексты справок английские),
// а интерфейс остаётся переводимым.
func ActionLabel(key string) string { return key }

// DefaultActions возвращает встроенные действия терминала с привязками по
// умолчанию. Обработчики задаёт владелец реестра (виджет), потому что они
// работают с конкретным экземпляром Terminal.
func DefaultActions() []*Action {
	mustParse := func(list ...string) []Binding {
		out := make([]Binding, 0, len(list))
		for _, s := range list {
			if b, err := ParseBinding(s); err == nil {
				out = append(out, b)
			}
		}
		return out
	}
	newAction := func(id ActionID, label, category string, def ...string) *Action {
		bindings := mustParse(def...)
		return &Action{
			ID:       id,
			Label:    label,
			Category: category,
			Defaults: bindings,
			Bindings: append([]Binding(nil), bindings...),
		}
	}
	return []*Action{
		newAction(ActionCopy, ActionLabel("Copy"), CategoryEdit, "Ctrl+Shift+C"),
		newAction(ActionPaste, ActionLabel("Paste"), CategoryEdit, "Ctrl+Shift+V"),
		newAction(ActionSelectAll, ActionLabel("Select All"), CategoryEdit, "Ctrl+Shift+A"),
		newAction(ActionClear, ActionLabel("Clear"), CategoryEdit, "Ctrl+Shift+K"),
		newAction(ActionScrollUp, ActionLabel("Scroll Up"), CategoryScroll, "Shift+PageUp"),
		newAction(ActionScrollDown, ActionLabel("Scroll Down"), CategoryScroll, "Shift+PageDown"),
		newAction(ActionScrollLineUp, ActionLabel("Scroll Up One Line"),
			CategoryScroll, "Shift+Up"),
		newAction(ActionScrollLineDown, ActionLabel("Scroll Down One Line"),
			CategoryScroll, "Shift+Down"),
		newAction(ActionScrollTop, ActionLabel("Scroll to Top"), CategoryScroll, "Shift+Home"),
		newAction(ActionScrollBottom, ActionLabel("Scroll to Bottom"), CategoryScroll,
			"Shift+End"),
		newAction(ActionZoomIn, ActionLabel("Increase Font Size"), CategoryView,
			"Ctrl+plus", "Ctrl+equal", "Ctrl+Shift+equal"),
		newAction(ActionZoomOut, ActionLabel("Decrease Font Size"), CategoryView, "Ctrl+minus"),
		newAction(ActionZoomReset, ActionLabel("Reset Font Size"), CategoryView, "Ctrl+0"),
		// Прозрачность: Ctrl+Shift+period/comma (стрелки заняты размером
		// плиток/окна, SPEC U4/L12; Ctrl+Alt занят оконным менеджером).
		newAction(ActionOpacityUp, ActionLabel("Increase Opacity"), CategoryView,
			"Ctrl+Shift+period"),
		newAction(ActionOpacityDown, ActionLabel("Decrease Opacity"), CategoryView,
			"Ctrl+Shift+comma"),
		newAction(ActionOpacityReset, ActionLabel("Reset Opacity"), CategoryView,
			"Ctrl+Shift+;"),
		newAction(ActionFullScreen, ActionLabel("Toggle Fullscreen"), CategoryWindow, "F11"),
	}
}

// defaultRegistry создаёт реестр со встроенными действиями, привязанными к
// виджету t (обработчики используют его методы).
func defaultRegistry(t *Terminal) *Registry {
	reg := NewRegistry()
	for _, a := range DefaultActions() {
		reg.Add(a)
	}
	bindHandlers(reg, t)
	return reg
}

// bindHandlers привязывает встроенные обработчики к экземпляру виджета.
// Уже заданный обработчик (приложение/тест подменило действие) остаётся.
func bindHandlers(reg *Registry, t *Terminal) {
	handlers := map[ActionID]func(){
		ActionCopy:           func() { t.CopySelection() },
		ActionPaste:          func() { t.Paste() },
		ActionSelectAll:      func() { t.SelectAll() },
		ActionClear:          func() { t.Clear() },
		ActionScrollUp:       func() { t.ScrollBy(t.rows - 1) },
		ActionScrollLineUp:   func() { t.ScrollBy(1) },
		ActionScrollLineDown: func() { t.ScrollBy(-1) },
		ActionScrollDown:     func() { t.ScrollBy(-(t.rows - 1)) },
		ActionScrollTop:      func() { t.ScrollBy(t.term.ScrollbackLen()) },
		ActionScrollBottom:   func() { t.ScrollTo(0) },
		ActionZoomIn:         func() { t.ZoomIn() },
		ActionZoomOut:        func() { t.ZoomOut() },
		ActionZoomReset:      func() { t.ZoomReset() },
		ActionOpacityUp:      func() { t.OpacityIncrease() },
		ActionOpacityDown:    func() { t.OpacityDecrease() },
		ActionOpacityReset:   func() { t.OpacityReset() },
		ActionFullScreen: func() {
			if t.cfg.OnToggleFullScreen != nil {
				t.cfg.OnToggleFullScreen()
			}
		},
	}
	for id, fn := range handlers {
		if a := reg.Get(id); a != nil && a.Handler == nil {
			a.Handler = fn
		}
	}
}

// EOF: "registry.go"
