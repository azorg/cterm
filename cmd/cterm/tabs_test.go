// File: "tabs_test.go"

//go:build gui

package main

import (
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"github.com/azorg/cterm"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// blockSession - сеанс-заглушка для контейнера вкладок: Wait блокируется
// до Close, иначе вкладка закрылась бы сразу после создания.
type blockSession struct {
	*fyneterm.PipeSession
	done chan struct{}
	once sync.Once
}

// Wait блокируется до Close.
func (s *blockSession) Wait() error {
	<-s.done
	return nil
}

// Close завершает сеанс.
func (s *blockSession) Close() error {
	s.once.Do(func() { close(s.done) })
	return s.PipeSession.Close()
}

// Test_TabBarPosition - положение панели из конфигурации переводится в
// значение виджета; неизвестное значение - умолчание (SPEC U3 п.2).
func Test_TabBarPosition(t *testing.T) {
	require.Equal(t, fyneterm.TabBarTop, tabBarPosition(cterm.TabsTop))
	require.Equal(t, fyneterm.TabBarBottom, tabBarPosition(cterm.TabsBottom))
	require.Equal(t, fyneterm.TabBarTop, tabBarPosition(""))
	require.Equal(t, fyneterm.TabBarTop, tabBarPosition("left"))
}

// Test_TabLabelSize - регресс баг 0122: кегль подписи вкладки - это шрифт
// терминала в пунктах, пересчитанный в px (em = pt*96/72). Подписи не
// должны выходить мельче текста терминала.
func Test_TabLabelSize(t *testing.T) {
	// Умолчание cterm - 12 pt -> 16 px (шрифт терминала 12 pt рисуется с
	// тем же em).
	require.Equal(t, float32(16), tabLabelSize(12))
	// Формула pt -> px: em = pt*96/72 (14 pt -> 18.67 px).
	for _, pt := range []float64{6, 9, 12, 14, 20, 72} {
		want := float32(pt * fyneterm.FontDPI / 72)
		got := tabLabelSize(pt)
		diff := got - want
		if diff < 0 {
			diff = -diff
		}
		require.True(t, diff < 0.001, "pt=%v: %v, хотим %v", pt, got, want)
	}
	// Не задан/мусор - 0 (размер из темы), без отрицательных значений.
	require.Equal(t, float32(0), tabLabelSize(0))
	require.Equal(t, float32(0), tabLabelSize(-5))
}

// Test_TabActions - действия вкладок в реестре: категория Tab, подписи,
// привязки из конфигурации и работа через Invoke (SPEC U3 п.3-п.5).
func Test_TabActions(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	kb := cterm.DefaultKeybindingsConfig()
	list := tabActions(kb)
	require.Equal(t, 7+2+10+9, len(list),
		"7 базовых действий вкладок + в начало/конец + на позицию 1..10 "+
			"+ Super+1..Super+9")

	reg := fyneterm.NewRegistry()
	var tabs *fyneterm.Tabs
	getTabs := func() *fyneterm.Tabs { return tabs }
	addTabActions(reg, getTabs, kb)

	for _, a := range list {
		require.NotNil(t, a.handler,
			"у действия %q нет обработчика (tabHandler)", a.id)
		got := reg.Get(a.id)
		require.NotNil(t, got, "действие %q не зарегистрировано", a.id)
		require.Equal(t, fyneterm.CategoryTab, got.Category)
		require.True(t, got.Label != "", "подпись действия %q", a.id)
		require.False(t, got.Enabled(),
			"без контейнера вкладок действие %q недоступно", a.id)
	}

	// Контейнер создан: действия доступны и выполняются.
	tabs, err := fyneterm.NewTabs(fyneterm.TabsConfig{
		WidgetConfig: func(term *vt.Terminal) fyneterm.Config {
			return fyneterm.Config{Terminal: term}
		},
		StartSession: func(cols, rows int) (fyneterm.Session, error) {
			return &blockSession{PipeSession: fyneterm.NewPipeSession(cols, rows),
				done: make(chan struct{})}, nil
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = tabs.CloseActive() })

	require.True(t, reg.Get(actionTabNew).Enabled())
	require.True(t, reg.Invoke(actionTabNew))
	require.Equal(t, 1, tabs.Count())
	require.True(t, reg.Invoke(actionTabNew))
	require.Equal(t, 2, tabs.Count())
	require.Equal(t, 1, tabs.ActiveIndex())

	require.True(t, reg.Invoke(actionTabPrev))
	require.Equal(t, 0, tabs.ActiveIndex(), "предыдущая")
	require.True(t, reg.Invoke(actionTabNext))
	require.Equal(t, 1, tabs.ActiveIndex())
	require.True(t, reg.Invoke(actionTabLast))
	require.Equal(t, 1, tabs.ActiveIndex(), "последняя - вторая")

	require.True(t, reg.Invoke(actionTabClose))
	require.Equal(t, 1, tabs.Count())

	// Регресс бага 0134: сочетание, набранное на ЭКРАННОЙ клавиатуре,
	// приходит как DispatchShortcut (Ctrl+PgUp/PgDn) — вкладки обязаны
	// переключаться. Раньше панель отправляла спецклавишу с Ctrl в PTY.
	require.True(t, reg.Invoke(actionTabNew))
	require.Equal(t, 2, tabs.Count())
	require.Equal(t, 1, tabs.ActiveIndex())
	require.True(t, reg.DispatchShortcut(&desktop.CustomShortcut{
		KeyName: fyne.KeyPageUp, Modifier: fyne.KeyModifierControl}),
		"Ctrl+PgUp с экранной клавиатуры переключает вкладку")
	require.Equal(t, 0, tabs.ActiveIndex())
	require.True(t, reg.DispatchShortcut(&desktop.CustomShortcut{
		KeyName: fyne.KeyPageDown, Modifier: fyne.KeyModifierControl}))
	require.Equal(t, 1, tabs.ActiveIndex())
	require.True(t, reg.Invoke(actionTabClose))
}

// Test_TabActions_Move - перестановка активной вкладки сочетаниями
// Ctrl+Shift+PageUp/PageDown (SPEC U3 п.6): за край не уезжает, при одной
// вкладке действие недоступно.
func Test_TabActions_Move(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	kb := cterm.DefaultKeybindingsConfig()
	require.Equal(t, []string{"Ctrl+Shift+PageUp"}, kb.TabMoveLeft)
	require.Equal(t, []string{"Ctrl+Shift+PageDown"}, kb.TabMoveRight)
	require.Equal(t, []string{"Ctrl+Shift+Home"}, kb.TabMoveFirst)
	require.Equal(t, []string{"Ctrl+Shift+End"}, kb.TabMoveLast)

	reg := fyneterm.NewRegistry()
	var tabs *fyneterm.Tabs
	addTabActions(reg, func() *fyneterm.Tabs { return tabs }, kb)

	tabs, err := fyneterm.NewTabs(fyneterm.TabsConfig{
		WidgetConfig: func(term *vt.Terminal) fyneterm.Config {
			return fyneterm.Config{Terminal: term}
		},
		StartSession: func(cols, rows int) (fyneterm.Session, error) {
			return &blockSession{PipeSession: fyneterm.NewPipeSession(cols, rows),
				done: make(chan struct{})}, nil
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = tabs.CloseActive() })

	_, err = tabs.NewTab()
	require.NoError(t, err)
	require.False(t, reg.Get(actionTabMoveLeft).Enabled(),
		"при одной вкладке двигать нечего")
	require.False(t, reg.Invoke(actionTabMoveLeft),
		"недоступное действие не выполняется")
	require.Equal(t, 1, tabs.Count())

	for i := 0; i < 2; i++ {
		_, err = tabs.NewTab()
		require.NoError(t, err)
	}
	// Активна третья; двигаем влево до начала и ещё раз - без эффекта.
	require.True(t, reg.Get(actionTabMoveLeft).Enabled())
	require.True(t, reg.Invoke(actionTabMoveLeft))
	require.Equal(t, 1, tabs.ActiveIndex())
	require.Equal(t, []string{"Tab 1", "Tab 3", "Tab 2"}, tabs.Titles())
	require.True(t, reg.Invoke(actionTabMoveLeft))
	require.Equal(t, 0, tabs.ActiveIndex())
	require.Equal(t, []string{"Tab 3", "Tab 1", "Tab 2"}, tabs.Titles())
	require.True(t, reg.Invoke(actionTabMoveLeft))
	require.Equal(t, 0, tabs.ActiveIndex(), "левее первой не уезжает")

	require.True(t, reg.Invoke(actionTabMoveRight))
	require.Equal(t, 1, tabs.ActiveIndex())
	require.Equal(t, []string{"Tab 1", "Tab 3", "Tab 2"}, tabs.Titles())
	require.True(t, reg.Invoke(actionTabMoveRight))
	require.True(t, reg.Invoke(actionTabMoveRight))
	require.Equal(t, 2, tabs.ActiveIndex(), "правее последней не уезжает")
	require.Equal(t, []string{"Tab 1", "Tab 2", "Tab 3"}, tabs.Titles())
}

// w2Session достаёт сеанс вкладки для «вывода программы» в тесте.
func w2Session(w *fyneterm.Terminal) (*fyneterm.PipeSession, bool) {
	sess := w.Session()
	ps, ok := sess.(*blockSession)
	if !ok {
		return nil, false
	}
	return ps.PipeSession, true
}

// Test_TabCloseConfirm - подтверждение закрытия вкладки с работающим
// процессом (SPEC U3 п.4): при включённом tabs.confirm-close появляется
// модальное окно, вкладка не закрывается до согласия; при выключенном -
// закрывается сразу. «Close Tab» в диалоге закрывает именно эту вкладку.
func Test_TabCloseConfirm(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	win := app.NewWindow("confirm")
	t.Cleanup(win.Close)

	tabs, err := fyneterm.NewTabs(fyneterm.TabsConfig{
		WidgetConfig: func(term *vt.Terminal) fyneterm.Config {
			return fyneterm.Config{Terminal: term}
		},
		StartSession: func(cols, rows int) (fyneterm.Session, error) {
			return &blockSession{PipeSession: fyneterm.NewPipeSession(cols, rows),
				done: make(chan struct{})}, nil
		},
	})
	require.NoError(t, err)
	for i := 0; i < 2; i++ {
		_, err = tabs.NewTab()
		require.NoError(t, err)
	}

	// Выключено: закрытие без диалога.
	tabs.SetConfirmClose(func(*fyneterm.Terminal) bool { return true })
	require.NoError(t, tabs.RequestCloseActive())
	require.Equal(t, 1, tabs.Count())

	// Включено: диалог, вкладка остаётся.
	w := tabs.Active()
	shown := 0
	tabs.SetConfirmClose(func(widget *fyneterm.Terminal) bool {
		shown++
		require.True(t, widget == w)
		pop := showCloseTabConfirm(win, func() { _ = tabs.CloseWidget(w) })
		require.NotNil(t, pop)
		return false
	})
	require.NoError(t, tabs.RequestCloseActive())
	require.Equal(t, 1, shown)
	require.Equal(t, 1, tabs.Count(), "без согласия вкладка не закрывается")

	// Согласие (так его даёт кнопка диалога) закрывает вкладку.
	require.NoError(t, tabs.CloseWidget(w))
	require.Equal(t, 0, tabs.Count())
}

// Test_TabSwitchKeys - переключение вкладок Ctrl+PageDown/PageUp должно
// работать всегда и очевидно: вперёд/назад БЕЗ круга (на краях стоп,
// запрос 2026.11.25), независимо от прокрутки истории (баг 0029).
func Test_TabSwitchKeys(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	kb := cterm.DefaultKeybindingsConfig()
	var tabs *fyneterm.Tabs
	term, err := vt.New(40, 10)
	require.NoError(t, err)
	// Как в приложении: у КАЖДОЙ вкладки свой реестр с действиями вкладок
	// (иначе переключение с неактивной вкладки уходило бы программе).
	widgetConfig := func(term *vt.Terminal) fyneterm.Config {
		defCfg := cterm.DefaultConfig()
		cfg := fyneterm.Config{
			Terminal:   term,
			Scrollback: 100,
			Actions:    defCfg.Actions(),
		}
		addTabActions(cfg.Actions, func() *fyneterm.Tabs { return tabs }, kb)
		return cfg
	}
	// Сеанс нужен: TypedShortcut без него ничего не делает (как и в
	// приложении, где каждая вкладка запускает программу).
	first := &blockSession{PipeSession: fyneterm.NewPipeSession(40, 10),
		done: make(chan struct{})}
	w, err := fyneterm.NewTerminal(widgetConfig(term))
	require.NoError(t, err)
	w.SetSession(first)

	tabs, err = fyneterm.NewTabs(fyneterm.TabsConfig{
		WidgetConfig: widgetConfig,
		StartSession: func(cols, rows int) (fyneterm.Session, error) {
			return &blockSession{PipeSession: fyneterm.NewPipeSession(cols, rows),
				done: make(chan struct{})}, nil
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		for tabs.Count() > 0 {
			_ = tabs.CloseTab(0)
		}
	})
	_, err = tabs.AttachTab(term, w, first)
	require.NoError(t, err)
	for i := 0; i < 2; i++ {
		_, err = tabs.NewTab()
		require.NoError(t, err)
	}
	require.Equal(t, 3, tabs.Count())
	require.Equal(t, 2, tabs.ActiveIndex())

	press := func(key fyne.KeyName) {
		w.TypedShortcut(&desktop.CustomShortcut{KeyName: key,
			Modifier: fyne.KeyModifierControl})
	}

	// На последней (2) Ctrl+PageDown не двигает.
	press(fyne.KeyPageDown)
	require.Equal(t, 2, tabs.ActiveIndex(), "на последней PageDown не двигает")
	press(fyne.KeyPageUp)
	require.Equal(t, 1, tabs.ActiveIndex(), "Ctrl+PageUp - предыдущая")
	press(fyne.KeyPageUp)
	require.Equal(t, 0, tabs.ActiveIndex())
	press(fyne.KeyPageUp)
	require.Equal(t, 0, tabs.ActiveIndex(), "на первой PageUp не двигает")
	press(fyne.KeyPageDown)
	require.Equal(t, 1, tabs.ActiveIndex())

	// Прокрученная история не должна перехватывать переключение.
	// Прокручиваем историю через сеанс активной вкладки.
	for i := 0; i < 200; i++ {
		if ps, ok := w2Session(tabs.Active()); ok {
			ps.Feed([]byte("line\r\n"))
		}
	}
	time.Sleep(50 * time.Millisecond)
	w2 := tabs.Active()
	require.NotNil(t, w2)
	w2.ScrollBy(10)
	require.True(t, w2.ScrollOffset() > 0, "история прокручена")
	tabs.Select(1)
	before := tabs.ActiveIndex()
	press(fyne.KeyPageUp)
	require.NotEqual(t, before, tabs.ActiveIndex(),
		"при прокрученной истории вкладка всё равно переключается")

	// Тот же путь, но клавишей (Fyne присылает Ctrl+PageUp как TypedKey,
	// если сочетание не зарегистрировано как shortcut): прокрутка истории
	// не должна его перехватывать.
	tabs.Select(1)
	was := tabs.ActiveIndex()
	w2.KeyDown(&fyne.KeyEvent{Name: desktop.KeyControlLeft})
	w2.TypedKey(&fyne.KeyEvent{Name: fyne.KeyPageUp})
	w2.KeyUp(&fyne.KeyEvent{Name: desktop.KeyControlLeft})
	require.NotEqual(t, was, tabs.ActiveIndex(),
		"Ctrl+PageUp клавишей тоже переключает вкладку")

	// Прокрутка истории самой вкладки при переключении НЕ теряется
	// (SPEC U3 п.8): состояние живёт в движке вкладки.
	tabs.Select(2)
	require.True(t, w2.ScrollOffset() > 0,
		"прокрутка истории вкладки сохраняется")
}

// Test_TabActions_MoveTo - перемещение активной вкладки в начало/конец и
// на заданную позицию 1..10 (SPEC U3 п.6): активность сохраняется, за
// границы не уезжает, недоступные позиции отключены.
func Test_TabActions_MoveTo(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	kb := cterm.DefaultKeybindingsConfig()
	reg := fyneterm.NewRegistry()
	var tabs *fyneterm.Tabs
	addTabActions(reg, func() *fyneterm.Tabs { return tabs }, kb)

	tabs, err := fyneterm.NewTabs(fyneterm.TabsConfig{
		WidgetConfig: func(term *vt.Terminal) fyneterm.Config {
			return fyneterm.Config{Terminal: term}
		},
		StartSession: func(cols, rows int) (fyneterm.Session, error) {
			return &blockSession{PipeSession: fyneterm.NewPipeSession(cols, rows),
				done: make(chan struct{})}, nil
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = tabs.CloseActive() })

	for i := 0; i < 4; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	// Активна последняя (Tab 4).
	require.Equal(t, 3, tabs.ActiveIndex())
	require.True(t, reg.Get(actionTabMoveFirst).Enabled())
	require.True(t, reg.Invoke(actionTabMoveFirst))
	require.Equal(t, 0, tabs.ActiveIndex(), "в начало")
	require.Equal(t, []string{"Tab 4", "Tab 1", "Tab 2", "Tab 3"},
		tabs.Titles())
	require.False(t, reg.Get(actionTabMoveFirst).Enabled(),
		"уже первая - действие отключено")

	require.True(t, reg.Get(actionTabMoveLast).Enabled())
	require.True(t, reg.Invoke(actionTabMoveLast))
	require.Equal(t, 3, tabs.ActiveIndex(), "в конец")
	require.Equal(t, []string{"Tab 1", "Tab 2", "Tab 3", "Tab 4"},
		tabs.Titles())
	require.False(t, reg.Get(actionTabMoveLast).Enabled())

	// На позицию 2 (Ctrl+Shift+2): 0-based index 1, активность следует.
	require.True(t, reg.Get("tab-move-to-2").Enabled())
	require.True(t, reg.Invoke("tab-move-to-2"))
	require.Equal(t, 1, tabs.ActiveIndex())
	require.Equal(t, []string{"Tab 1", "Tab 4", "Tab 2", "Tab 3"},
		tabs.Titles())
	require.False(t, reg.Get("tab-move-to-2").Enabled(),
		"уже на этой позиции")

	// На позицию 10 при 4 вкладках - действие недоступно.
	require.False(t, reg.Get("tab-move-to-10").Enabled())
	require.False(t, reg.Invoke("tab-move-to-10"))
	require.Equal(t, 1, tabs.ActiveIndex())
}

// Test_TabActions_MoveBindings - альтернативные сочетания перемещения
// вкладок настраиваются (Ctrl+Shift+Left/Right заняты размером плиток),
// move-first/last и move-to используют свои списки (SPEC U3 п.6).
func Test_TabActions_MoveBindings(t *testing.T) {
	kb := cterm.DefaultKeybindingsConfig()
	list := tabActions(kb)
	byID := make(map[fyneterm.ActionID]tabAction)
	for _, a := range list {
		byID[a.id] = a
	}
	require.Equal(t, []string{"Ctrl+Shift+PageUp"},
		byID[fyneterm.ActionID("tab-move-left")].defaults)
	require.Equal(t, []string{"Ctrl+Shift+PageDown"},
		byID[fyneterm.ActionID("tab-move-right")].defaults)
	require.Equal(t, []string{"Ctrl+Shift+Home"},
		byID[fyneterm.ActionID("tab-move-first")].defaults)
	require.Equal(t, []string{"Ctrl+Shift+End"},
		byID[fyneterm.ActionID("tab-move-last")].defaults)
	require.Equal(t, []string{"Ctrl+Shift+1"},
		byID[fyneterm.ActionID("tab-move-to-1")].defaults)
	require.Equal(t, []string{"Ctrl+Shift+9"},
		byID[fyneterm.ActionID("tab-move-to-9")].defaults)
	require.Equal(t, []string{"Ctrl+Alt+Shift+0"},
		byID[fyneterm.ActionID("tab-move-to-10")].defaults)

	// Переназначение в конфигурации доезжает до действия.
	kb.TabMoveFirst = []string{"Ctrl+Alt+Home"}
	kb.TabMoveTo = []string{"", "Ctrl+Alt+2"}
	for _, a := range tabActions(kb) {
		if a.id == "tab-move-first" {
			require.Equal(t, []string{"Ctrl+Alt+Home"}, a.defaults)
		}
		if a.id == "tab-move-to-2" {
			require.Equal(t, []string{"Ctrl+Alt+2"}, a.defaults)
		}
	}
}

// Test_LayoutFocusKeysSwitchTabs - паритет режимов (запрос пользователя
// 2026.11.24): Super+Left/Super+Right, которые в плитках двигают фокус,
// в режиме ВКЛАДОК переключают вкладки Prev/Next. В плитках обработчик
// остаётся прежним (tileActionEnabled/geometry).
func Test_LayoutFocusKeysSwitchTabs(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	kb := cterm.DefaultKeybindingsConfig()
	mode := cterm.LayoutTabs
	var tabs *fyneterm.Tabs
	reg := fyneterm.NewRegistry()
	addTabActions(reg, func() *fyneterm.Tabs { return tabs }, kb)
	addTileActions(reg, func() *fyneterm.Tiles { return nil },
		func() string { return mode }, nil, nil, nil, nil, kb)
	bindLayoutFocusToTabs(reg, func() string { return mode },
		func() *fyneterm.Tabs { return tabs })

	tabs, err := fyneterm.NewTabs(fyneterm.TabsConfig{
		WidgetConfig: func(term *vt.Terminal) fyneterm.Config {
			return fyneterm.Config{Terminal: term}
		},
		StartSession: func(cols, rows int) (fyneterm.Session, error) {
			return &blockSession{PipeSession: fyneterm.NewPipeSession(cols, rows),
				done: make(chan struct{})}, nil
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = tabs.CloseActive() })
	for i := 0; i < 2; i++ {
		_, err = tabs.NewTab()
		require.NoError(t, err)
	}
	require.Equal(t, 2, tabs.Count())
	start := tabs.ActiveIndex()

	require.True(t, reg.Invoke(cterm.ActionLayoutFocusLeft))
	require.NotEqual(t, start, tabs.ActiveIndex(),
		"Super+Left в вкладках переключает на предыдущую")
	prev := tabs.ActiveIndex()
	require.True(t, reg.Invoke(cterm.ActionLayoutFocusRight))
	require.NotEqual(t, prev, tabs.ActiveIndex(),
		"Super+Right в вкладках переключает на следующую")

	// В плитках действие по-прежнему принадлежит геометрическому фокусу:
	// при nil Tiles оно недоступно (не должно «переключить вкладку»).
	mode = cterm.LayoutTiles
	require.False(t, reg.Get(cterm.ActionLayoutFocusLeft).Enabled())
}

// Test_LayoutFocusKeysTabsNoWrap - Super+Left/Right не должны переключать
// вкладки по кругу (запрос 2026.11.25): на первой Super+Left остаётся,
// на последней Super+Right остаётся. Ctrl+PageUp/PageDown не меняются.
func Test_LayoutFocusKeysTabsNoWrap(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	tabs, err := fyneterm.NewTabs(fyneterm.TabsConfig{
		WidgetConfig: func(term *vt.Terminal) fyneterm.Config {
			return fyneterm.Config{Terminal: term}
		},
		StartSession: func(cols, rows int) (fyneterm.Session, error) {
			return &blockSession{PipeSession: fyneterm.NewPipeSession(cols, rows),
				done: make(chan struct{})}, nil
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		for tabs.Count() > 0 {
			_ = tabs.CloseTab(0)
		}
	})
	for i := 0; i < 3; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	require.Equal(t, 3, tabs.Count())
	tabs.Select(0)
	require.Equal(t, 0, tabs.ActiveIndex())

	// Обработчик тот же, что в main (bindLayoutFocusToTabs): берём
	// действие из реестра с layout actions.
	mode := cterm.LayoutTabs
	reg := fyneterm.NewRegistry()
	kb := cterm.DefaultKeybindingsConfig()
	addTileActions(reg, func() *fyneterm.Tiles { return nil },
		func() string { return mode }, nil, nil, nil, nil, kb)
	bindLayoutFocusToTabs(reg, func() string { return mode },
		func() *fyneterm.Tabs { return tabs })

	require.True(t, reg.Invoke(cterm.ActionLayoutFocusLeft))
	require.Equal(t, 0, tabs.ActiveIndex(), "на первой вкладке Super+Left не двигает")
	require.True(t, reg.Invoke(cterm.ActionLayoutFocusRight))
	require.Equal(t, 1, tabs.ActiveIndex())
	tabs.Select(2)
	require.True(t, reg.Invoke(cterm.ActionLayoutFocusRight))
	require.Equal(t, 2, tabs.ActiveIndex(), "на последней Super+Right не двигает")
}

// EOF: "tabs_test.go"
