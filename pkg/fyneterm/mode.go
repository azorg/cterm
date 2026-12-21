// File: "mode.go"

package fyneterm

/*
Переход между режимами вкладок и плиток без потери терминалов
(SPEC U4/L1, план 0057 P5).

Режим меняет только ПРЕДСТАВЛЕНИЕ: у каждого листа остаётся свой движок
(vt.Terminal), свой pty (Session) и свой виджет (*Terminal). Поэтому
переключение выполняет «изъять из одного контейнера - передать другому»,
а не пересоздание сеансов.

PaneItem - переносимый лист: то, что нужно обоим контейнерам.
*/

import (
	"fmt"
	"time"

	"github.com/azorg/cterm/pkg/vt"
)

// PaneItem - лист раскладки, переносимый между Tabs и Tiles.
//
// Terminal/Widget/Session обязательны (nil-виджет пропускается).
type PaneItem struct {
	// ID - идентификатор плитки (стабилен в пределах сеанса).
	ID PaneID
	// Title - видимый заголовок (OSC/процесс/переименование).
	Title string
	// OSCTitle - заголовок, присланный ПРОГРАММОЙ (OSC 0/2), "" - не было.
	// Нужен, чтобы при переносе плитки в вкладки не «заморозить» имя
	// процесса как OSC-заголовок (баг 2026.11.20: в новой вкладке
	// показывалось «bash» вместо заголовка оболочки).
	OSCTitle string
	// Terminal - движок терминала (своя история и режимы).
	Terminal *vt.Terminal
	// Widget - виджет Fyne.
	Widget *Terminal
	// Session - pty/pipe сеанс (НЕ закрывается при переносе).
	Session Session
}

// paneItem готовит лист из вкладки/плитки.
func paneItem(id PaneID, title, oscTitle string, term *vt.Terminal,
	w *Terminal, sess Session) PaneItem {

	return PaneItem{ID: id, Title: title, OSCTitle: oscTitle,
		Terminal: term, Widget: w, Session: sess}
}

// DetachAll изымает ВСЕ вкладки из панели, не закрывая сеансы
// (переход tabs->tiles, SPEC U4/L1). Контейнер остаётся пустым, OnEmpty
// не вызывается: приложение само решает, что делать с листами.
func (t *Tabs) DetachAll() []PaneItem {
	if t == nil {
		return nil
	}
	t.mu.Lock()
	items := make([]PaneItem, 0, len(t.tabs))
	for _, item := range t.tabs {
		id := t.nextPaneID(item.widget)
		if item.widget != nil {
			item.widget.SetOnOutput(nil)
			item.widget.SetOnBell(nil)
			item.widget.SetTitleHook(nil)
			// Перенос: не меняем сетку/pty на промежуточных размерах.
			item.widget.SetResizeSuspended(true)
		}
		// Подпись без префикса номера: номер вкладки принадлежит контейнеру
		// и при обратной сборке подставляется заново (баг 0061).
		items = append(items, paneItem(id, item.displayTitleLocked(false),
			item.oscTitle, item.term, item.widget, item.sess))
	}
	t.tabs = nil
	t.active = -1
	// КРИТИЧНО: убрать последний виджет из content скрытого контейнера.
	// Иначе он остаётся ребёнком ДВУХ контейнеров: скрытые вкладки
	// раскладывают его в 0x0 уже после переноса в плитки, и вторая
	// плитка остаётся чёрной до фокуса/Tab (регресс 2026.11.19).
	t.content.Objects = nil
	t.mu.Unlock()
	for _, item := range items {
		// Лист переезжает: сторож сеанса остаётся у листа, но закрывать
		// вкладку больше некому (баг 0023).
		t.unadoptItem(item)
	}
	t.content.Refresh()
	t.updateBar()
	return items
}

// nextPaneID возвращает идентификатор листа для переноса в плитки.
//
// Идентификатор принадлежит ЛИСТУ и выдаётся один раз: пересчёт по позиции
// давал разным плиткам один и тот же номер после закрытия соседней, из-за
// чего сторож сеанса закрывал ЧУЖОЙ лист (баг 0023). Счётчик контейнера
// поднимается выше идентификаторов, пришедших из плиток, - иначе новый
// лист получил бы номер, уже занятый перенесённым.
func (t *Tabs) nextPaneID(w *Terminal) PaneID {
	if w == nil {
		return ""
	}
	if id := w.PaneID(); id != "" {
		return id
	}
	for _, item := range t.tabs {
		if item.widget == nil {
			continue
		}
		if n, ok := paneNumber(item.widget.PaneID()); ok && n > t.paneSeq {
			t.paneSeq = n
		}
	}
	t.paneSeq++
	id := PaneID(fmt.Sprintf("pane-%d", t.paneSeq))
	w.SetPaneID(id)
	return id
}

// paneNumber разбирает «pane-N» (0, false - не такой идентификатор).
func paneNumber(id PaneID) (int, bool) {
	var n int
	if _, err := fmt.Sscanf(string(id), "pane-%d", &n); err != nil {
		return 0, false
	}
	return n, true
}

// unadoptItem снимает подписку листа, перенесённого в другой контейнер.
func (t *Tabs) unadoptItem(item PaneItem) {
	if item.Widget != nil {
		item.Widget.SetOnSessionExit(nil)
	}
}

// AttachAll принимает листы (обратный переход tiles->tabs): вкладки идут
// в порядке DFS, сеансы не пересоздаются.
func (t *Tabs) AttachAll(items []PaneItem) error {
	if t == nil {
		return fmt.Errorf("%w: nil tabs", ErrBadConfig)
	}
	for _, it := range items {
		if it.Widget == nil {
			continue
		}
		if err := t.attachItem(it); err != nil {
			return err
		}
	}
	// Перенос завершён: применяем итоговый размер по одному разу.
	for _, it := range items {
		if it.Widget != nil {
			it.Widget.SetResizeSuspended(false)
		}
	}
	return nil
}

// attachItem добавляет один лист, сохраняя заголовок (не переименование
// пользователя: следующий OSC может его обновить).
func (t *Tabs) attachItem(it PaneItem) error {
	term := it.Terminal
	if term == nil {
		term = it.Widget.Terminal()
	}
	sess := it.Session
	if sess == nil {
		sess = it.Widget.Session()
	}
	item := &tab{tabs: t, term: term, widget: it.Widget, sess: sess,
		defaultTitle: fmt.Sprintf("Tab %d", t.Count()+1), attachAt: time.Now()}
	item.title = item.defaultTitle
	oscTitle := it.OSCTitle
	if oscTitle == "" && it.Widget != nil {
		// Виджет помнит OSC 0/2 сам: заголовок не теряется, даже если
		// контейнер плиток его не записал (баг 2026.11.20).
		oscTitle = it.Widget.LastOSCTitle()
	}
	if oscTitle != "" {
		// Программа сама задала заголовок (OSC 0/2) - он приоритетнее.
		item.oscTitle = trimTitle(oscTitle)
	}
	if it.Title != "" && it.Title != item.defaultTitle {
		it.Title = trimTitle(it.Title)
		// Видимый заголовок плитки (уже свёрнутый режимом
		// tabs.title-mode) - если это НЕ OSC, считаем его именем
		// программы, чтобы следующий OSC/переименование его обновили
		// (баг 2026.11.20). Настоящее имя процесса и каталог подставят
		// первый же опрос pty (RefreshTitles идёт раз в секунду и не
		// зависит от X11/полного экрана).
		if oscTitle == "" {
			item.procName = it.Title
		}
	}
	t.watchSignals(item)
	// Заголовок вкладки - из OSC 0/2 (SPEC U3 п.7): единый слот без
	// накопления замыканий при переходах (аудит AUD-2-51).
	it.Widget.SetTitleHook(func(title string) { t.setTitle(item, title) })

	t.mu.Lock()
	t.tabs = append(t.tabs, item)
	index := len(t.tabs) - 1
	// Заголовок считается после добавления: номер вкладки
	// (tabs.title-number) берётся из порядка, до append его нет (баг 0061).
	t.recalcAllLocked()
	t.mu.Unlock()

	t.Select(index)
	t.adopt(item)
	return nil
}

// DetachAll изымает ВСЕ плитки из дерева, не закрывая сеансы
// (переход tiles->tabs, SPEC U4/L1). Порядок - depth-first.
func (t *Tiles) DetachAll() []PaneItem {
	if t == nil {
		return nil
	}
	t.mu.Lock()
	root := t.layout.Root
	panes := make(map[PaneID]*Terminal, len(t.panes))
	for id, w := range t.panes {
		panes[id] = w
	}
	var items []PaneItem
	Walk(root, func(p *Pane) bool {
		w := panes[p.ID]
		if w == nil {
			return true
		}
		w.SetOnFocus(nil)
		w.SetTitleHook(nil)
		// Перенос между контейнерами: промежуточные размеры не применяем.
		w.SetResizeSuspended(true)
		// Заголовок берём напрямую из карты (t.mu уже удерживается:
		// paneOSCTitle заблокировал бы мьютекс повторно - дедлок).
		osc := ""
		if tl := t.titles[p.ID]; tl != nil {
			osc = tl.osc
			if p.Title == "" {
				p.Title = tl.display(t.titleMode)
			}
		}
		items = append(items, paneItem(p.ID, p.Title, osc,
			w.Terminal(), w, w.Session()))
		return true
	})
	t.panes = make(map[PaneID]*Terminal)
	t.titles = nil
	t.layout = &Layout{}
	t.mu.Unlock()
	for _, item := range items {
		// Лист переезжает в вкладки: подписку и номер плитки снимаем,
		// чтобы позднее уведомление о завершении не искало плитку с этим
		// номером в чужой раскладке (баг 0023).
		t.unadopt(item.Widget)
	}
	t.rebuild()
	t.root.Refresh()
	return items
}

// AttachAll принимает листы (переход tabs->tiles): дерево строится по
// пресету сетки, если число листов совпадает, иначе - равными колонками.
// Сеансы и их pty сохраняются.
func (t *Tiles) AttachAll(items []PaneItem, preset string) error {
	if t == nil {
		return fmt.Errorf("%w: nil tiles", ErrBadConfig)
	}
	var valid []PaneItem
	for _, it := range items {
		if it.Widget != nil {
			valid = append(valid, it)
		}
	}
	if len(valid) == 0 {
		return nil
	}
	for i := range valid {
		valid[i].Title = trimTitle(valid[i].Title)
	}
	root := TreeFromItems(valid, preset)
	first := firstPaneID(root)

	t.mu.Lock()
	if len(t.panes) != 0 {
		t.mu.Unlock()
		return fmt.Errorf("%w: tiles container is not empty", ErrBadConfig)
	}
	t.layout.Root = root
	t.layout.Active = first
	t.layout.Zoomed = ""
	t.variant = preset
	for _, it := range valid {
		t.panes[it.ID] = it.Widget
	}
	t.mu.Unlock()

	for _, it := range valid {
		w := it.Widget
		w.SetMinGrid(MinTileCols, MinTileRows)
		id := it.ID
		w.SetOnFocus(func() { _ = t.Select(id) })
		if it.Session != nil && w.Session() == nil {
			w.SetSession(it.Session)
		}
		w.SetPaneID(id)
		t.adopt(w)
	}
	t.rebuild()
	_ = t.Select(first)
	// Перенос завершён: применяем ИТОГОВЫЙ размер по одному разу (без
	// промежуточных SIGWINCH и без «ложной» истории vt).
	for _, it := range valid {
		it.Widget.SetResizeSuspended(false)
	}
	return nil
}

// TreeFromItems строит дерево раскладки для листов (SPEC U4/L2/L7).
//
// Если пресет задан и его число плиток совпадает с числом листов, берётся
// форма пресета (2x2, 3x2, ...); иначе - равные вертикальные колонки.
// Идентификаторы и заголовки листов сохраняются в порядке depth-first.
func TreeFromItems(items []PaneItem, preset string) Node {
	n := len(items)
	if n == 0 {
		return nil
	}
	var root Node
	// Каталог раскладок (doc/history/tiles-layouts/tiles.txt): точная схема по числу
	// плиток и выбранному имени. Старые grid-пресеты - запасной путь.
	ids := make([]PaneID, n)
	for i, it := range items {
		ids[i] = it.ID
	}
	if tree, err := LayoutTreeFor(ids, preset); err == nil {
		Walk(tree, func(p *Pane) bool {
			for _, it := range items {
				if it.ID == p.ID {
					p.Title = it.Title
					break
				}
			}
			return true
		})
		return tree
	}
	if preset != "" {
		if _, _, err := ParsePreset(preset); err == nil {
			if tree, err := Preset(preset); err == nil && Count(tree) == n {
				root = tree
			}
		}
	}
	if root == nil {
		root = Node(NewLeaf(items[0].ID))
		root.(*Pane).Title = items[0].Title
		for i := 1; i < n; i++ {
			leaf := NewLeaf(items[i].ID)
			leaf.Title = items[i].Title
			root = NewSplit(SplitH, float64(i)/float64(i+1), root, leaf)
		}
		return root
	}
	// Форма пресета: подставить реальные id/заголовки в порядке DFS.
	i := 0
	Walk(root, func(p *Pane) bool {
		if i < n {
			p.ID = items[i].ID
			p.Title = items[i].Title
		}
		i++
		return true
	})
	return root
}

// NewPaneFactory создаёт терминал с НОВЫМ сеансом для восстановленной
// плитки (сеансы в состоянии не сохраняются, SPEC U4 §4.7).
type NewPaneFactory func(id PaneID, title string, cols, rows int) (*Terminal, error)

// Restore применяет сохранённое дерево раскладки (SPEC U4/L7/L9).
//
// Существующие плитки с теми же идентификаторами переиспользуются (их
// сеансы живы), для остальных листьев вызывается newPane; плитки, которых
// нет в дереве, закрываются. Содержимое терминалов не восстанавливается.
func (t *Tiles) Restore(root Node, newPane NewPaneFactory) error {
	if t == nil {
		return fmt.Errorf("%w: nil tiles", ErrBadConfig)
	}
	if root == nil || Count(root) == 0 {
		return fmt.Errorf("%w: empty layout tree", ErrBadLayout)
	}
	wanted := make(map[PaneID]bool)
	Walk(root, func(p *Pane) bool {
		wanted[p.ID] = true
		return true
	})

	// Базовый размер для новых сеансов - сетка существующей плитки.
	t.mu.Lock()
	cols, rows := 80, 24
	for _, w := range t.panes {
		if w != nil {
			cols, rows = w.GridSize()
			break
		}
	}
	t.mu.Unlock()

	for _, p := range Panes(root) {
		t.mu.Lock()
		w := t.panes[p.ID]
		t.mu.Unlock()
		if w == nil {
			if newPane == nil {
				return fmt.Errorf("%w: no pane factory", ErrBadConfig)
			}
			nw, err := newPane(p.ID, p.Title, cols, rows)
			if err != nil {
				return err
			}
			if nw == nil {
				return fmt.Errorf("%w: pane factory returned nil", ErrBadConfig)
			}
			t.mu.Lock()
			t.panes[p.ID] = nw
			t.mu.Unlock()
		}
	}

	// Лишние плитки (не входят в сохранённое дерево) закрываются: место
	// в раскладке определяется файлом состояния.
	t.mu.Lock()
	var extra []*Terminal
	var extraIDs []PaneID
	for id, w := range t.panes {
		if wanted[id] {
			continue
		}
		extraIDs = append(extraIDs, id)
		if w != nil {
			extra = append(extra, w)
		}
	}
	for _, id := range extraIDs {
		delete(t.panes, id)
	}
	t.mu.Unlock()
	for _, w := range extra {
		w.SetOnFocus(nil)
		t.unadopt(w)
		w.SetPaneID("")
		if sess := w.Session(); sess != nil {
			_ = sess.Close()
		}
	}

	first := firstPaneID(root)
	t.mu.Lock()
	t.layout = &Layout{Root: root, Active: first}
	minCols, minRows := t.cfg.MinCols, t.cfg.MinRows
	t.mu.Unlock()

	for _, p := range Panes(root) {
		t.mu.Lock()
		w := t.panes[p.ID]
		t.mu.Unlock()
		if w == nil {
			continue
		}
		w.SetMinGrid(minCols, minRows)
		id := p.ID
		w.SetPaneID(id)
		w.SetOnFocus(func() { _ = t.Select(id) })
		// Сторож сеанса один на лист: его ставит подписка (баг 0023).
		t.adopt(w)
	}
	t.rebuild()
	return t.Select(first)
}

// isClosed сообщает, что окно/контейнер закрыт (Tiles.Shutdown).
func (t *Tiles) isClosed() bool {
	if t == nil {
		return true
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.closed
}

// EOF: "mode.go"
