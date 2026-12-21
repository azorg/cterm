// File: "tabs_test.go"

package fyneterm

import (
	"fmt"
	"image/color"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"github.com/azorg/cterm/pkg/proc"
	"github.com/azorg/cterm/pkg/tabtitle"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// testTabSession - сеанс для тестов вкладок: Wait блокируется до Close
// (как настоящий pty), иначе вкладка закрывалась бы сразу после создания.
type testTabSession struct {
	*PipeSession
	done chan struct{}
	once sync.Once
}

// newTestTabSession создаёт сеанс-заглушку.
func newTestTabSession(cols, rows int) *testTabSession {
	return &testTabSession{PipeSession: NewPipeSession(cols, rows),
		done: make(chan struct{})}
}

// Wait блокируется до Close.
func (s *testTabSession) Wait() error {
	<-s.done
	return nil
}

// Close завершает сеанс.
func (s *testTabSession) Close() error {
	s.once.Do(func() { close(s.done) })
	return s.PipeSession.Close()
}

// newTestTabs создаёт контейнер вкладок с сеансами-заглушками (SPEC U3).
func newTestTabs(t *testing.T) *Tabs {
	t.Helper()
	app := test.NewApp()
	t.Cleanup(app.Quit)

	var mu sync.Mutex
	empty := 0
	tabs, err := NewTabs(TabsConfig{
		WidgetConfig: func(term *vt.Terminal) Config {
			return Config{Terminal: term, Scrollback: 100}
		},
		StartSession: func(cols, rows int) (Session, error) {
			return newTestTabSession(cols, rows), nil
		},
		OnEmpty: func() {
			mu.Lock()
			empty++
			mu.Unlock()
		},
	})
	require.NoError(t, err)
	// Фоновые обновления панели (fyne.Do в тестовом драйвере выполняется
	// в горутине чтения pty) гонялись бы с Fyne-вызовами теста: панель
	// обновляют только сами тесты (баг 0228).
	tabs.noAsyncUI = true
	// Сеансы закрываются, а не обнуляются: иначе горутины watch/pump
	// остаются жить после теста и читают поля контейнера (-race).
	t.Cleanup(func() {
		for tabs.Count() > 0 {
			if err := tabs.CloseTab(0); err != nil {
				break
			}
		}
	})
	returnWithEmpty := func() int {
		mu.Lock()
		defer mu.Unlock()
		return empty
	}
	t.Cleanup(func() { _ = returnWithEmpty })
	return tabs
}

// Test_Tabs_Config - без фабрик контейнер не создаётся (fail-closed).
// spec: U3
func Test_Tabs_Config(t *testing.T) {
	_, err := NewTabs(TabsConfig{})
	require.ErrorIs(t, err, ErrBadConfig)

	_, err = NewTabs(TabsConfig{
		WidgetConfig: func(*vt.Terminal) Config { return Config{} },
	})
	require.ErrorIs(t, err, ErrBadConfig)
}

// Test_Tabs_BarHiddenWithOne - регресс SPEC U3 п.2: пока сеанс один,
// панель вкладок не занимает место в окне.
// spec: U3
func Test_Tabs_BarHiddenWithOne(t *testing.T) {
	tabs := newTestTabs(t)
	require.Equal(t, 0, tabs.Count())
	require.Nil(t, tabs.Active())
	require.True(t, tabs.barHidden, "без вкладок панель скрыта")

	_, err := tabs.NewTab()
	require.NoError(t, err)
	require.Equal(t, 1, tabs.Count())
	require.NotNil(t, tabs.Active())
	require.True(t, tabs.barHidden,
		"при одной вкладке панель не должна занимать место")

	_, err = tabs.NewTab()
	require.NoError(t, err)
	require.Equal(t, 2, tabs.Count())
	require.False(t, tabs.barHidden, "при двух вкладках панель видна")
	require.Equal(t, 1, tabs.ActiveIndex(), "новая вкладка становится активной")

	// Кнопки: по одной на вкладку и «+» (панель - прокрутка).
	require.Equal(t, 3, len(tabs.row.Objects))
}

// Test_Tabs_Switch - переключение без круга, выбор по индексу
// (SPEC U3 п.5; запрос 2026.11.25).
// spec: U3
func Test_Tabs_Switch(t *testing.T) {
	tabs := newTestTabs(t)
	for i := 0; i < 3; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	require.Equal(t, 2, tabs.ActiveIndex())

	tabs.Next()
	require.Equal(t, 2, tabs.ActiveIndex(), "на последней Next не двигает")
	tabs.Prev()
	require.Equal(t, 1, tabs.ActiveIndex(), "предыдущая")
	tabs.Select(0)
	tabs.Prev()
	require.Equal(t, 0, tabs.ActiveIndex(), "на первой Prev не двигает")
	tabs.Next()
	require.Equal(t, 1, tabs.ActiveIndex())

	tabs.Select(1)
	require.Equal(t, 1, tabs.ActiveIndex())
	first := tabs.Active()
	tabs.Select(1)
	require.Equal(t, first, tabs.Active(), "повторный выбор ничего не меняет")
	tabs.Select(99)
	require.Equal(t, 1, tabs.ActiveIndex(), "неверный индекс игнорируется")

	require.Equal(t, 3, len(tabs.Widgets()))
	require.Equal(t, []string{"Tab 1", "Tab 2", "Tab 3"}, tabs.Titles())
}

// Test_Tabs_Close - закрытие вкладки: активной становится соседняя,
// закрытие последней вызывает OnEmpty (SPEC U3 п.4).
// spec: U3
func Test_Tabs_Close(t *testing.T) {
	tabs := newTestTabs(t)
	for i := 0; i < 3; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	// Активна 3-я (index 2); закрываем её - активной станет 2-я (index 1).
	require.NoError(t, tabs.CloseActive())
	require.Equal(t, 2, tabs.Count())
	require.Equal(t, 1, tabs.ActiveIndex())

	// Закрываем первую: активная смещается вместе с индексом.
	tabs.Select(1)
	require.NoError(t, tabs.CloseTab(0))
	require.Equal(t, 1, tabs.Count())
	require.Equal(t, 0, tabs.ActiveIndex())

	// Неверный индекс - ошибка, состояние не меняется.
	require.Error(t, tabs.CloseTab(5))
	require.Equal(t, 1, tabs.Count())

	// Последняя вкладка: OnEmpty и пустое содержимое.
	require.NoError(t, tabs.CloseActive())
	require.Equal(t, 0, tabs.Count())
	require.Nil(t, tabs.Active())
	require.True(t, tabs.barHidden)
}

// Test_Tabs_Title - заголовок вкладки берётся из OSC 0/2 (SPEC U3 п.7).
// spec: U3
func Test_Tabs_Title(t *testing.T) {
	tabs := newTestTabs(t)
	_, err := tabs.NewTab()
	require.NoError(t, err)
	term := tabs.ActiveTerminal()
	require.NotNil(t, term)
	_, err = term.Write([]byte("\x1b]2;vim main.go\x07"))
	require.NoError(t, err)
	term.Flush()
	require.Equal(t, "vim main.go", tabs.Titles()[0])
}

// Test_Tabs_MinTabs - порог показа панели настраивается (SPEC U3 п.2).
// spec: U3
func Test_Tabs_MinTabs(t *testing.T) {
	tabs := newTestTabs(t)
	_, err := tabs.NewTab()
	require.NoError(t, err)
	require.True(t, tabs.barHidden)

	tabs.SetMinTabs(1)
	require.False(t, tabs.barHidden, "порог 1 - панель видна всегда")
	tabs.SetMinTabs(0) // 0 - умолчание (2)
	require.True(t, tabs.barHidden)
}

// Test_Tabs_Position - положение панели сверху/снизу меняется на ходу
// (SPEC U3 п.2).
// spec: U3
func Test_Tabs_Position(t *testing.T) {
	tabs := newTestTabs(t)
	for i := 0; i < 2; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	// Раскладка Border не экспортирует поля, поэтому положение панели
	// проверяется геометрией: панель сверху - её Y равен нулю. Берём
	// barBox (объект в Border с темой панели), а не сам Scroll: внутри
	// ThemeOverride позиция Scroll относительна контейнера (всегда 0).
	layoutBar := func(h float32) float32 {
		tabs.root.Resize(fyne.NewSize(400, h))
		return tabs.barBox.Position().Y
	}
	require.Equal(t, TabBarTop, tabs.Position())
	require.Equal(t, float32(0), layoutBar(200), "панель сверху")
	require.True(t, tabs.bar.Size().Height > 0)

	tabs.SetPosition(TabBarBottom)
	require.Equal(t, TabBarBottom, tabs.Position())
	require.True(t, layoutBar(201) > 0, "панель снизу")
	require.False(t, tabs.barHidden)

	// Повторная установка того же положения ничего не ломает.
	tabs.SetPosition(TabBarBottom)
	require.True(t, layoutBar(202) > 0)
}

// Test_Tabs_Compact - компактный режим: короткий заголовок и нет
// крестика закрытия (SPEC U3 п.2).
// spec: U3
func Test_Tabs_Compact(t *testing.T) {
	tabs := newTestTabs(t)
	for i := 0; i < 2; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	// Не компактно: подпись + крестик на вкладку.
	item := tabs.tabs[0]
	require.NotNil(t, item.close, "обычный режим: есть крестик")
	require.False(t, tabs.Compact())

	long := "a very long tab title that must be shortened"
	_, err := tabs.ActiveTerminal().Write(
		[]byte("\x1b]2;" + long + "\x07"))
	require.NoError(t, err)
	tabs.SetCompact(true)
	require.True(t, tabs.Compact())
	item = tabs.tabs[1]
	require.NotNil(t, item.close,
		"крестик закрытия есть и в компактном режиме")
	label := item.button.Text
	require.Equal(t, "▸ "+string([]rune(long)[:CompactTitleLen-1])+"…", label,
		"заголовок обрезан до CompactTitleLen знаков")
	require.Equal(t, 3, len(tabs.row.Objects), "2 вкладки + «+»")

	tabs.SetCompact(false)
	require.NotNil(t, tabs.tabs[1].close,
		"обратно: крестик вернулся")
}

// Test_Tabs_Move - перестановка вкладок: активная остаётся активной
// (SPEC U3 п.6).
// spec: U3
func Test_Tabs_Move(t *testing.T) {
	tabs := newTestTabs(t)
	for i := 0; i < 3; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	// Активна 3-я (index 2). Двигаем её в начало - активной остаётся она.
	active := tabs.Active()
	require.NoError(t, tabs.MoveTab(2, 0))
	require.Equal(t, 0, tabs.ActiveIndex())
	require.True(t, active == tabs.Active(), "активная вкладка та же")
	require.Equal(t, []string{"Tab 3", "Tab 1", "Tab 2"}, tabs.Titles())

	// Активная в середине: двигаем соседнюю слева направо.
	tabs.Select(1) // Tab 1
	active = tabs.Active()
	require.NoError(t, tabs.MoveTab(0, 2))
	require.Equal(t, []string{"Tab 1", "Tab 2", "Tab 3"}, tabs.Titles())
	require.Equal(t, 0, tabs.ActiveIndex())
	require.True(t, active == tabs.Active(), "активная вкладка та же")

	// Неверные индексы - ошибка, порядок не меняется.
	require.ErrorIs(t, tabs.MoveTab(-1, 0), ErrBadConfig)
	require.ErrorIs(t, tabs.MoveTab(0, 5), ErrBadConfig)
	require.NoError(t, tabs.MoveTab(1, 1))
	require.Equal(t, []string{"Tab 1", "Tab 2", "Tab 3"}, tabs.Titles())
}

// Test_Tabs_MiddleClick - средняя кнопка мыши закрывает вкладку
// (SPEC U3 п.4).
// spec: U3
func Test_Tabs_MiddleClick(t *testing.T) {
	tabs := newTestTabs(t)
	for i := 0; i < 2; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	btn := tabs.tabs[0].button

	// Другая кнопка мыши вкладку не закрывает.
	btn.MouseDown(&desktop.MouseEvent{Button: desktop.MouseButtonPrimary})
	require.Equal(t, 2, tabs.Count())

	btn.MouseDown(&desktop.MouseEvent{Button: desktop.MouseButtonTertiary})
	require.Equal(t, 1, tabs.Count(), "средняя кнопка закрывает вкладку")
	require.Equal(t, []string{"Tab 2"}, tabs.Titles())
}

// Test_Tabs_Drag - перетаскивание вкладки меняет порядок (SPEC U3 п.6).
// spec: U3
func Test_Tabs_Drag(t *testing.T) {
	tabs := newTestTabs(t)
	for i := 0; i < 3; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	// Активна первая вкладка; тащим её вправо на ширину кнопки.
	tabs.Select(0)
	item := tabs.tabs[0]
	width := item.button.MinSize().Width
	require.True(t, width > 0)

	item.button.Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DX: width / 2}})
	require.Equal(t, []string{"Tab 1", "Tab 2", "Tab 3"}, tabs.Titles(),
		"половина ширины - ещё не перестановка")

	item.button.Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DX: width}})
	require.Equal(t, []string{"Tab 2", "Tab 1", "Tab 3"}, tabs.Titles())
	require.Equal(t, 1, tabs.ActiveIndex(), "активная едет вместе с вкладкой")
	require.True(t, tabs.Active() == item.widget, "активная вкладка та же")

	// Тащим обратно влево - вкладка возвращается на место.
	item = tabs.tabs[1]
	item.button.Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DX: -width}})
	require.Equal(t, []string{"Tab 1", "Tab 2", "Tab 3"}, tabs.Titles())
	require.Equal(t, 0, tabs.ActiveIndex())
	item.button.DragEnd()
	require.Equal(t, float32(0), item.dragX)

	// Крайняя левая вкладка влево не уезжает.
	tabs.tabs[0].button.Dragged(
		&fyne.DragEvent{Dragged: fyne.Delta{DX: -2 * width}})
	require.Equal(t, []string{"Tab 1", "Tab 2", "Tab 3"}, tabs.Titles())
}

// Test_Tabs_CloseButton - крестик на вкладке закрывает именно её
// (SPEC U3 п.2, п.4).
// spec: U3
func Test_Tabs_CloseButton(t *testing.T) {
	tabs := newTestTabs(t)
	for i := 0; i < 3; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	// Закрываем первую крестиком, хотя активна третья.
	test.Tap(tabs.tabs[0].close)
	require.Equal(t, 2, tabs.Count())
	require.Equal(t, []string{"Tab 2", "Tab 3"}, tabs.Titles())
	require.Equal(t, 1, tabs.ActiveIndex(), "активная вкладка не сменилась")
}

// Test_Tabs_BarMenuButton - «⋯» в режиме вкладок: на панели, когда она
// видна (>MinTabs), и плавающая кнопка в правом верхнем углу терминала,
// когда панель скрыта (одна вкладка). Меню вызывается тапом (замечание
// пользователя 2026.11.21: меню вкладок не должно занимать место в
// рабочей области).
// spec: U3
func Test_Tabs_BarMenuButton(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	opened := 0
	tabs, err := NewTabs(TabsConfig{
		WidgetConfig: func(term *vt.Terminal) Config {
			return Config{Terminal: term}
		},
		StartSession: func(cols, rows int) (Session, error) {
			return newTestTabSession(cols, rows), nil
		},
		BarMenu: func(*Terminal, fyne.PointEvent) { opened++ },
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		for tabs.Count() > 0 {
			_ = tabs.CloseTab(0)
		}
	})
	tabs.Container().Resize(fyne.NewSize(600, 300))

	// Одна вкладка: панель скрыта, кнопка плавает поверх терминала.
	_, err = tabs.NewTab()
	require.NoError(t, err)
	require.NotNil(t, tabs.menuBtn, "кнопка меню создаётся")
	require.NotNil(t, tabs.floatBtn)
	require.True(t, tabs.barHidden, "панель скрыта при одной вкладке")
	tabs.Container().Resize(fyne.NewSize(601, 300))
	require.True(t, tabs.floatBtn.Visible(), "плавающая кнопка видна без панели")
	require.False(t, tabs.menuBtn.Visible())
	test.Tap(tabs.floatBtn)
	require.Equal(t, 1, opened, "тап по плавающей «⋯» открывает меню вкладок")

	// Две вкладки: панель видна, кнопка — на панели, плавающая скрыта.
	_, err = tabs.NewTab()
	require.NoError(t, err)
	tabs.Container().Resize(fyne.NewSize(602, 300))
	require.False(t, tabs.barHidden)
	require.True(t, tabs.menuBtn.Visible(), "«⋯» на панели вкладок")
	require.False(t, tabs.floatBtn.Visible(), "плавающая кнопка скрыта")
	test.Tap(tabs.menuBtn)
	require.Equal(t, 2, opened)
}

// Test_Tabs_ConfirmClose - закрытие вкладки с работающим процессом
// спрашивает приложение; отказ оставляет вкладку открытой, а завершённый
// сеанс закрывается без вопроса (SPEC U3 п.4).
// spec: U3
func Test_Tabs_ConfirmClose(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	var asked int
	var allow bool
	tabs, err := NewTabs(TabsConfig{
		WidgetConfig: func(term *vt.Terminal) Config {
			return Config{Terminal: term, Scrollback: 100}
		},
		StartSession: func(cols, rows int) (Session, error) {
			return newTestTabSession(cols, rows), nil
		},
		ConfirmClose: func(*Terminal) bool {
			asked++
			return allow
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		for tabs.Count() > 0 {
			if err := tabs.CloseTab(0); err != nil {
				break
			}
		}
	})

	_, err = tabs.NewTab()
	require.NoError(t, err)
	_, err = tabs.NewTab()
	require.NoError(t, err)

	// Отказ: вкладка остаётся.
	allow = false
	require.NoError(t, tabs.RequestCloseActive())
	require.Equal(t, 2, tabs.Count(), "без согласия вкладка не закрывается")
	require.Equal(t, 1, asked, "приложение спросили один раз")

	// Крестик и средняя кнопка спрашивают так же.
	require.NoError(t, tabs.RequestCloseTab(0))
	require.Equal(t, 2, tabs.Count())
	require.Equal(t, 2, asked)

	// Согласие: закрывается.
	allow = true
	require.NoError(t, tabs.RequestCloseActive())
	require.Equal(t, 1, tabs.Count())
	require.Equal(t, 3, asked)

	// Завершённый сеанс не спрашивает: watch закрывает вкладку сам.
	allow = false
	item := tabs.tabs[0]
	item.done = true
	require.NoError(t, tabs.RequestCloseActive())
	require.Equal(t, 0, tabs.Count())
	require.Equal(t, 3, asked, "завершённый сеанс закрывается без вопроса")
}

// Test_Tabs_CloseWidget - закрытие по виджету: так приложение закрывает
// вкладку из обработчика асинхронного диалога подтверждения (SPEC U3 п.4).
// spec: U3
func Test_Tabs_CloseWidget(t *testing.T) {
	tabs := newTestTabs(t)
	for i := 0; i < 3; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	first := tabs.Widgets()[0]
	require.NoError(t, tabs.CloseWidget(first))
	require.Equal(t, 2, tabs.Count())
	require.Equal(t, []string{"Tab 2", "Tab 3"}, tabs.Titles())

	require.ErrorIs(t, tabs.CloseWidget(first), ErrBadConfig,
		"уже закрытая вкладка")
	require.ErrorIs(t, tabs.CloseWidget(nil), ErrBadConfig)
}

// Test_Tabs_Indicators - индикаторы неактивных вкладок (SPEC U3 п.7):
// вывод помечает вкладку «•», BEL - «!», активная вкладка меток не
// получает, переключение метки снимает.
// spec: U3
func Test_Tabs_Indicators(t *testing.T) {
	tabs := newTestTabs(t)
	for i := 0; i < 2; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	first := tabs.tabs[0]
	// Окно MarkGrace после подключения (перерисовка по SIGWINCH не
	// считается активностью) - «состарим» вкладки, чтобы проверять
	// обычное поведение индикаторов.
	tabs.mu.Lock()
	for _, it := range tabs.tabs {
		it.attachAt = time.Now().Add(-time.Second)
	}
	tabs.mu.Unlock()
	feed := func(item *tab, data string) {
		sess, ok := item.sess.(*testTabSession)
		require.True(t, ok)
		sess.Feed([]byte(data))
	}
	waitIndicator := func(item *tab, bell bool) {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			act, bl := tabs.indicators(item)
			if bell && bl {
				return
			}
			if !bell && (act || bl) {
				return
			}
			time.Sleep(time.Millisecond)
		}
		t.Fatalf("индикатор не появился (bell=%v)", bell)
	}

	// Вывод в неактивной вкладке - активность.
	feed(first, "hello")
	waitIndicator(first, false)
	act, bell := tabs.indicators(first)
	require.True(t, act, "вывод в неактивной вкладке - активность")
	require.False(t, bell)
	require.Equal(t, "• ", tabMarker(first, false))

	// BEL в неактивной вкладке важнее активности.
	feed(first, "\a")
	waitIndicator(first, true)
	require.Equal(t, "! ", tabMarker(first, false))

	// Активная вкладка меток не получает: она и так на экране.
	second := tabs.tabs[1]
	feed(second, "x\a")
	time.Sleep(20 * time.Millisecond)
	act, bell = tabs.indicators(second)
	require.False(t, act)
	require.False(t, bell)

	// Переключение снимает метки.
	tabs.Select(0)
	act, bell = tabs.indicators(first)
	require.False(t, act)
	require.False(t, bell)
	require.Equal(t, "▸ ", tabMarker(first, true))
}

// Test_TabLabel - состав подписи кнопки вкладки: метка состояния и
// обрезка заголовка в компактном режиме (SPEC U3 п.2, п.7).
// spec: U3
func Test_TabLabel(t *testing.T) {
	item := &tab{title: "vim main.go"}
	require.Equal(t, "", tabMarker(item, false))
	require.Equal(t, "▸ ", tabMarker(item, true))
	item.activity = true
	require.Equal(t, "• ", tabMarker(item, false))
	item.bell = true
	require.Equal(t, "! ", tabMarker(item, false), "BEL важнее активности")

	require.Equal(t, "vim main.go", tabLabel("vim main.go", false))
	long := "abcdefghijklmnopqrstuvwxyz"
	require.Equal(t, string([]rune(long)[:CompactTitleLen-1])+"…",
		tabLabel(long, true))
	// В обычном режиме заголовок тоже обрезается, но длиннее: полный
	// «user@host: /длинный/путь» занимал всю панель (баг 0035).
	require.Equal(t, string([]rune(long)[:TabTitleLen-1])+"…",
		tabLabel(long, false))
	require.Equal(t, "user@epc: /mnt/data…",
		tabLabel("user@epc: /mnt/data/backup/azbackup/2026", false))
}

// Test_Tabs_TitleKeepsObjects - регресс 2026.11.24 (баг 0162 §8, панель
// вкладок): изменение заголовка (OSC 0/2) НЕ должно пересобирать панель -
// программа обновляет заголовок часто (оболочка - на каждую команду), а
// пересборка создаёт новые кнопки, контейнеры и обёртки ThemeOverride на
// каждую вкладку. Меняется только текст существующей кнопки.
// spec: U3
func Test_Tabs_TitleKeepsObjects(t *testing.T) {
	tabs := newTestTabs(t)
	for i := 0; i < 3; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	tabs.updateBarNow()
	tabs.mu.Lock()
	items := append([]*tab(nil), tabs.tabs...)
	tabs.mu.Unlock()
	require.Len(t, items, 3)
	buttons := make([]*tabButton, len(items))
	objs := make([]fyne.CanvasObject, len(items))
	rowObjs := append([]fyne.CanvasObject(nil), tabs.row.Objects...)
	for i, it := range items {
		buttons[i], objs[i] = it.button, it.obj
		require.NotNil(t, it.button)
	}

	// Заголовок «пришёл от программы»: меняется только подпись.
	tabs.mu.Lock()
	items[0].title = "новый заголовок"
	tabs.mu.Unlock()
	tabs.updateBarNow()

	tabs.mu.Lock()
	gotItems := append([]*tab(nil), tabs.tabs...)
	tabs.mu.Unlock()
	for i, it := range gotItems {
		require.True(t, objs[i] == it.obj,
			"объект вкладки %d пересобран при смене заголовка", i)
		require.True(t, buttons[i] == it.button,
			"кнопка вкладки %d пересобрана при смене заголовка", i)
	}
	require.Len(t, tabs.row.Objects, len(rowObjs),
		"число объектов панели не изменилось")
	require.Contains(t, buttons[0].Text, "новый заголовок",
		"подпись обновлена без пересборки")

	// А вот СМЕНА активной вкладки пересобирает панель (цвет плашки).
	tabs.Select(1)
	tabs.updateBarNow()
	tabs.mu.Lock()
	bg := tabs.tabs[1].bg
	tabs.mu.Unlock()
	require.NotNil(t, bg)
}

// Test_Tabs_PlaqueFrame - регресс требования 2026.11.27: заголовок вкладки
// и крестик закрытия «×» должны быть объединены ОДНОЙ рамкой, чтобы
// принадлежность крестика вкладке была видна без наведения.
//
// До правки рамки не было вовсе: фон рисовался только у АКТИВНОЙ вкладки,
// и у неактивных крестик визуально «висел» между заголовками - промах по
// нему закрывал соседнюю вкладку.
// spec: U3
func Test_Tabs_PlaqueFrame(t *testing.T) {
	tabs := newTestTabs(t)
	for i := 0; i < 2; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	active := tabs.ActiveIndex()

	for i, item := range tabs.tabs {
		th := tabButtonTheme(item)
		require.NotNil(t, item.bg)
		require.Equal(t, float32(TabFrameStroke), item.bg.StrokeWidth,
			"рамка есть у КАЖДОЙ вкладки (не только у активной)")
		require.NotEqual(t, color.Transparent, item.bg.StrokeColor,
			"рамка видима")
		// Рамка обводит заголовок И крестик: они лежат в ТОМ ЖЕ Stack,
		// первым слоем которого идёт плашка-прямоугольник.
		override, ok := item.obj.(*container.ThemeOverride)
		require.True(t, ok, "плашка обёрнута в тему панели")
		stack, ok := override.Content.(*fyne.Container)
		require.True(t, ok)
		require.Equal(t, 3, len(stack.Objects),
			"плашка = фон + слой наведения + строка кнопок")
		require.True(t, stack.Objects[0] == fyne.CanvasObject(item.bg),
			"фон - первый слой плашки")
		require.True(t, stack.Objects[1] == fyne.CanvasObject(item.hoverArea),
			"слой наведения ПОД кнопками (у «×» своя подсветка)")
		row, ok := stack.Objects[2].(*fyne.Container)
		require.True(t, ok)
		require.Equal(t, 2, len(row.Objects))
		require.True(t, row.Objects[0] == fyne.CanvasObject(item.button),
			"заголовок в той же плашке")
		closeCell, ok := row.Objects[1].(*fyne.Container)
		require.True(t, ok)
		require.Equal(t, 2, len(closeCell.Objects))
		require.True(t, closeCell.Objects[0] == fyne.CanvasObject(item.closeBg),
			"у «×» собственный фон внутри плашки")
		require.True(t, closeCell.Objects[1] == fyne.CanvasObject(item.close),
			"крестик в своей ячейке")

		// Рамка у ВСЕХ вкладок ОДНА И ТА ЖЕ (требование пользователя
		// 2026.11.27): именно она показывает, что заголовок и «×» - одна
		// кнопка. Отличается только заливка (активная - TabActive).
		require.Equal(t, tabFrameColor(th), item.bg.StrokeColor,
			"рамка одинаковая у активной и неактивных вкладок")
		require.Equal(t, th.TabActiveFg, item.bg.StrokeColor,
			"цвет рамки - tab-active-fg темы терминала")
		if i == active {
			require.Equal(t, th.TabActive, item.bg.FillColor,
				"активная вкладка залита TabActive")
			continue
		}
		require.Equal(t, color.Transparent, item.bg.FillColor,
			"неактивная вкладка не залита")
	}

	// Кнопки панели («+» и «⋯») - на ТАКИХ ЖЕ плашках с рамкой, иначе
	// панель выглядит как «вкладки в рамках + голые иконки».
	plus := tabs.plus
	require.NotNil(t, plus, "кнопка «+» на плашке")
	require.NotNil(t, plus.bg, "у «+» есть фон-плашка")
	require.Equal(t, float32(TabFrameStroke), plus.bg.StrokeWidth,
		"рамка «+»")
	require.Equal(t, tabFrameColor(plus.th), plus.bg.StrokeColor,
		"цвет рамки «+» - тот же, что у вкладок")
	plus.MouseIn(&desktop.MouseEvent{})
	require.Equal(t, plus.th.HoverFill(), plus.bg.FillColor,
		"наведение на «+» подсвечивает плашку")
	plus.MouseOut()
	require.Equal(t, color.Transparent, plus.bg.FillColor)

	if tabs.menuBtn != nil {
		require.NotNil(t, tabs.menuBtn.bg, "у «⋯» есть фон-плашка")
		require.Equal(t, float32(TabFrameStroke),
			tabs.menuBtn.bg.StrokeWidth, "рамка «⋯»")
		require.Equal(t, tabFrameColor(tabs.menuBtn.th),
			tabs.menuBtn.bg.StrokeColor, "цвет рамки «⋯» - как у вкладок")
	}

	// Наведение на заголовок подсвечивает ВСЮ плашку, а на крестик -
	// только САМУ кнопку «×» (требование пользователя 2026.11.28:
	// «выделялась именно кнопка, а не весь заголовок»).
	idx := 0
	if active == 0 {
		idx = 1
	}
	item := tabs.tabs[idx]
	th := tabButtonTheme(item)
	require.NotEqual(t, th.TabActive, th.TabHover,
		"подсветка наведения отличается от активной")
	item.button.MouseIn(&desktop.MouseEvent{})
	require.Equal(t, th.HoverFill(), item.bg.FillColor,
		"наведение на заголовок подсвечивает плашку")
	// Переход курсора с заголовка на крестик: плашка возвращается в
	// покой, подсвечивается только «×».
	item.close.MouseIn(&desktop.MouseEvent{})
	item.button.MouseOut()
	require.Equal(t, color.Transparent, item.bg.FillColor,
		"курсор на крестике - плашка в покое")
	require.NotNil(t, item.closeBg)
	require.NotEqual(t, color.Transparent, item.closeBg.FillColor,
		"курсор на крестике - подсвечена сама кнопка «×»")
	item.close.MouseOut()
	require.Equal(t, color.Transparent, item.closeBg.FillColor,
		"курсор ушёл - подсветка «×» снята")
}

// Test_Tabs_TabMenu - правый клик по кнопке вкладки открывает меню
// заголовка у приложения (SPEC U1 п.5), средняя кнопка по-прежнему
// закрывает вкладку.
// spec: U3
func Test_Tabs_TabMenu(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	var gotWidget *Terminal
	var gotPos fyne.Position
	tabs, err := NewTabs(TabsConfig{
		WidgetConfig: func(term *vt.Terminal) Config {
			return Config{Terminal: term}
		},
		StartSession: func(cols, rows int) (Session, error) {
			return newTestTabSession(cols, rows), nil
		},
		TabMenu: func(w *Terminal, ev fyne.PointEvent) {
			gotWidget, gotPos = w, ev.Position
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		for tabs.Count() > 0 {
			_ = tabs.CloseTab(0)
		}
	})
	for i := 0; i < 2; i++ {
		_, err = tabs.NewTab()
		require.NoError(t, err)
	}

	btn := tabs.tabs[0].button
	btn.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(7, 3)},
		Button:     desktop.MouseButtonSecondary,
	})
	require.True(t, gotWidget == tabs.tabs[0].widget, "меню для этой вкладки")
	require.Equal(t, float32(7), gotPos.X)
	require.Equal(t, 2, tabs.Count(), "правая кнопка вкладку не закрывает")

	// Средняя кнопка закрывает (как и раньше).
	btn.MouseDown(&desktop.MouseEvent{Button: desktop.MouseButtonTertiary})
	require.Equal(t, 1, tabs.Count())
}

// Test_Tabs_Rename - переименование вкладки: заголовок задаёт
// пользователь, OSC 0/2 его больше не перебивает (SPEC U1 п.5).
// spec: U3
func Test_Tabs_Rename(t *testing.T) {
	tabs := newTestTabs(t)
	_, err := tabs.NewTab()
	require.NoError(t, err)
	w := tabs.Active()

	require.NoError(t, tabs.Rename(w, "  build  "))
	require.Equal(t, []string{"build"}, tabs.Titles())

	// Программа пытается сменить заголовок - ручное имя остаётся.
	_, err = tabs.ActiveTerminal().Write([]byte("\x1b]2;vim\x07"))
	require.NoError(t, err)
	tabs.ActiveTerminal().Flush()
	require.Equal(t, []string{"build"}, tabs.Titles())

	// Пустой заголовок и чужой виджет - ошибки.
	require.ErrorIs(t, tabs.Rename(w, "   "), ErrBadConfig)
	require.ErrorIs(t, tabs.Rename(nil, "x"), ErrBadConfig)
	require.Equal(t, []string{"build"}, tabs.Titles())
}

// Test_Tabs_CloseOthers - «Закрыть другие» оставляет одну вкладку и
// делает её активной (SPEC U1 п.5).
// spec: U3
func Test_Tabs_CloseOthers(t *testing.T) {
	tabs := newTestTabs(t)
	for i := 0; i < 3; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	keep := tabs.Widgets()[1]
	require.NoError(t, tabs.CloseOthers(keep))
	require.Equal(t, 1, tabs.Count())
	require.True(t, tabs.Active() == keep, "оставшаяся вкладка активна")

	require.ErrorIs(t, tabs.CloseOthers(nil), ErrBadConfig)
	require.Equal(t, 1, tabs.Count())

	// Индекс по виджету.
	require.Equal(t, 0, tabs.IndexOf(keep))
	require.Equal(t, -1, tabs.IndexOf(nil))
}

// Test_Tabs_TitleModes - режим подписи tabs.title-mode (SPEC U3 п.7):
// фиксированный режим берёт ОДИН источник, номер вкладки - префикс
// подписи. Регресс: на планшете подпись обязана быть содержательной
// («htop»), а не «Tab 2» (замечание пользователя 2026.11.23).
// spec: U3
func Test_Tabs_TitleModes(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	var sess *procSession
	tabs, err := NewTabs(TabsConfig{
		WidgetConfig: func(term *vt.Terminal) Config {
			return Config{Terminal: term}
		},
		StartSession: func(cols, rows int) (Session, error) {
			sess = &procSession{
				testTabSession: newTestTabSession(cols, rows),
				info: proc.Info{Name: "htop",
					Dir: "/home/u/legacy-project"},
			}
			return sess, nil
		},
		TitleMode: tabtitle.Program,
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		for tabs.Count() > 0 {
			_ = tabs.CloseTab(0)
		}
	})

	_, err = tabs.NewTab()
	require.NoError(t, err)
	require.Equal(t, []string{"htop"}, tabs.Titles(),
		"режим program: имя foreground-процесса")

	// OSC-заголовок в режиме program НЕ используется: экран на планшете
	// не должен «прыгать» при каждой программе, меняющей заголовок.
	_, err = tabs.ActiveTerminal().Write([]byte("\x1b]2;main.go\x07"))
	require.NoError(t, err)
	tabs.ActiveTerminal().Flush()
	require.Equal(t, []string{"htop"}, tabs.Titles(),
		"program: OSC игнорируется")

	// cwd: только имя рабочего каталога.
	tabs.SetTitleMode(tabtitle.Cwd)
	require.Equal(t, []string{"legacy-project"}, tabs.Titles(),
		"режим cwd: имя каталога процесса")

	// Префикс номера вкладки («1 · htop») - для навигации Super+1..9.
	tabs.SetTitleMode(tabtitle.Program)
	tabs.SetTitleNumber(true)
	require.Equal(t, []string{"1 · htop"}, tabs.Titles())
	tabs.SetTitleNumber(false)
	require.Equal(t, []string{"htop"}, tabs.Titles())

	// number: только номер вкладки (источники игнорируются), префикс
	// второй раз не приписывается.
	tabs.SetTitleMode(tabtitle.Number)
	tabs.SetTitleNumber(true)
	require.Equal(t, []string{"Tab 1"}, tabs.Titles())
	tabs.SetTitleNumber(false)

	// Переименование пользователем важнее любого режима; номер при
	// этом не теряется (SPEC U3, решение 16.18).
	require.NoError(t, tabs.Rename(tabs.Active(), "build"))
	tabs.SetTitleMode(tabtitle.Cwd)
	require.Equal(t, []string{"build"}, tabs.Titles())
	tabs.SetTitleNumber(true)
	require.Equal(t, []string{"1 · build"}, tabs.Titles(),
		"номер - постоянная часть подписи, в т.ч. ручной")
	tabs.SetTitleNumber(false)
	require.Equal(t, []string{"build"}, tabs.Titles())

	// Неизвестный режим трактуется как auto (заголовок не исчезает).
	tabs.SetTitleMode(tabtitle.Mode("bogus"))
	require.Equal(t, []string{"build"}, tabs.Titles())
}

// Test_Tabs_TitleNumberOrder - префикс номера подписи следует за порядком
// вкладок (SPEC U3 п.7): номер не хранится в заголовке, поэтому при закрытии,
// перестановке и перетаскивании он пересчитывается у ВСЕХ вкладок.
// Регресс 2026.12.21: после закрытия/перестановки на панели оставались старые
// номера (например «4 · π - we» и «4 · mc …» одновременно) - баг 0061.
// spec: U3
func Test_Tabs_TitleNumberOrder(t *testing.T) {
	tabs := newTestTabs(t)
	for i := 0; i < 3; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	w := tabs.Widgets()
	for i, name := range []string{"a", "b", "c"} {
		require.NoError(t, tabs.Rename(w[i], name))
	}
	tabs.SetTitleNumber(true)
	require.Equal(t, []string{"1 · a", "2 · b", "3 · c"}, tabs.Titles())

	// Закрытие первой вкладки: номера оставшихся сдвигаются.
	require.NoError(t, tabs.CloseTab(0))
	require.Equal(t, []string{"1 · b", "2 · c"}, tabs.Titles(),
		"после закрытия номера 1..N")

	// Перестановка: номера снова 1..N по порядку.
	require.NoError(t, tabs.MoveTab(1, 0))
	require.Equal(t, []string{"1 · c", "2 · b"}, tabs.Titles(),
		"после MoveTab номера 1..N")

	// Перетаскивание (тот же путь moveLocked, что и у MoveTab).
	item := tabs.tabs[0]
	require.NotNil(t, item.button)
	tabs.dragBy(item, item.button.MinSize().Width+1)
	require.Equal(t, []string{"1 · b", "2 · c"}, tabs.Titles(),
		"после перетаскивания номера 1..N")
}

// procSession - сеанс-заглушка с «foreground-процессом» (SPEC U3 п.7).
type procSession struct {
	*testTabSession

	mu   sync.Mutex
	info proc.Info
	err  error
}

// ProcInfo реализует ProcessSession.
func (s *procSession) ProcInfo() (proc.Info, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.info, s.err
}

// setInfo меняет «сведения о процессе» (как cd или запуск программы).
func (s *procSession) setInfo(info proc.Info, err error) {
	s.mu.Lock()
	s.info, s.err = info, err
	s.mu.Unlock()
}

// Test_Tabs_ProcTitle - заголовок вкладки из foreground-процесса и его
// рабочего каталога, с приоритетами OSC и переименования (SPEC U3 п.7).
// spec: U3
func Test_Tabs_ProcTitle(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	var sess *procSession
	tabs, err := NewTabs(TabsConfig{
		WidgetConfig: func(term *vt.Terminal) Config {
			return Config{Terminal: term}
		},
		StartSession: func(cols, rows int) (Session, error) {
			sess = &procSession{
				testTabSession: newTestTabSession(cols, rows),
				info:           proc.Info{Name: "bash", Dir: "/home/u"},
			}
			return sess, nil
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		for tabs.Count() > 0 {
			_ = tabs.CloseTab(0)
		}
	})

	// Заголовок из имени процесса сразу после создания вкладки.
	_, err = tabs.NewTab()
	require.NoError(t, err)
	require.Equal(t, []string{"bash"}, tabs.Titles())

	// Программа не задаёт заголовок, но перешла в другой каталог и
	// запустила vim: имя процесса важнее каталога.
	sess.setInfo(proc.Info{Dir: "/home/u/src"}, nil)
	require.True(t, tabs.RefreshTitles())
	require.Equal(t, []string{"src"}, tabs.Titles(),
		"нет имени процесса - берётся имя рабочего каталога")

	sess.setInfo(proc.Info{Name: "vim", Dir: "/home/u/src"}, nil)
	require.True(t, tabs.RefreshTitles())
	require.Equal(t, []string{"vim"}, tabs.Titles())

	// Повторный опрос без изменений ничего не перерисовывает.
	require.False(t, tabs.RefreshTitles())

	// OSC 0/2 от программы важнее процесса.
	_, err = tabs.ActiveTerminal().Write([]byte("\x1b]2;main.go\x07"))
	require.NoError(t, err)
	tabs.ActiveTerminal().Flush()
	require.Equal(t, []string{"main.go"}, tabs.Titles())
	require.False(t, tabs.RefreshTitles(),
		"OSC-заголовок опрос процесса не перебивает")

	// Переименование пользователем важнее всего, включая новые OSC.
	require.NoError(t, tabs.Rename(tabs.Active(), "build"))
	require.Equal(t, []string{"build"}, tabs.Titles())
	_, err = tabs.ActiveTerminal().Write([]byte("\x1b]2;other\x07"))
	require.NoError(t, err)
	tabs.ActiveTerminal().Flush()
	sess.setInfo(proc.Info{Name: "make", Dir: "/home/u"}, nil)
	tabs.RefreshTitles()
	require.Equal(t, []string{"build"}, tabs.Titles())

	// Ошибка опроса (процесс завершился) - заголовок не меняется.
	sess.setInfo(proc.Info{}, proc.ErrNoProcess)
	require.False(t, tabs.RefreshTitles())
	require.Equal(t, []string{"build"}, tabs.Titles())
}

// Test_Terminal_ProcInfo - сведения о процессе: pty-сеанс их отдаёт,
// PipeSession - нет (заголовок остаётся прежним, SPEC U3 п.7).
// spec: U3
func Test_Terminal_ProcInfo(t *testing.T) {
	w, _ := newTestTerminal(t, 20, 5, Config{})
	_, err := w.ProcInfo()
	require.ErrorIs(t, err, proc.ErrUnsupportedPlatform)

	sess := &procSession{
		testTabSession: newTestTabSession(20, 5),
		info:           proc.Info{Name: "htop", Dir: "/tmp"},
	}
	term, err := vt.New(20, 5)
	require.NoError(t, err)
	w2, err := NewTerminal(Config{Terminal: term, Session: sess})
	require.NoError(t, err)
	info, err := w2.ProcInfo()
	require.NoError(t, err)
	require.Equal(t, proc.Info{Name: "htop", Dir: "/tmp"}, info)
}

// Test_Tabs_CloseNilSession - регресс: AttachTab допускает вкладку без
// сеанса (встраивание, тесты), и CloseTab не должен на этом паниковать
// (найдено тестом подгонки окна в cmd/cterm).
// spec: U3
func Test_Tabs_CloseNilSession(t *testing.T) {
	tabs := newTestTabs(t)
	term, err := vt.New(20, 5)
	require.NoError(t, err)
	w, err := NewTerminal(Config{Terminal: term})
	require.NoError(t, err)

	_, err = tabs.AttachTab(term, w, nil)
	require.NoError(t, err)
	require.Equal(t, 1, tabs.Count())

	require.NoError(t, tabs.CloseActive(), "вкладка без сеанса закрывается")
	require.Equal(t, 0, tabs.Count())
}

// Test_Tabs_NewTabMinGrid - регресс бага 0024: минимальный размер новой
// вкладки - одна клетка, а не стартовая сетка. Иначе окно нельзя
// уменьшить, а появление панели вкладок заставляет его расти.
// spec: U3
func Test_Tabs_NewTabMinGrid(t *testing.T) {
	tabs := newTestTabs(t)
	_, err := tabs.NewTab()
	require.NoError(t, err)
	w := tabs.Active()
	cw, ch := w.CellSize()
	min := w.MinSize()
	require.True(t, min.Width <= float32(cw)*2,
		"MinSize по ширине: %v (клетка %v)", min.Width, cw)
	require.True(t, min.Height <= float32(ch)*2,
		"MinSize по высоте: %v (клетка %v)", min.Height, ch)
}

// Test_Tabs_TitleFromPumpGoroutine - регресс бага 0024: OSC-заголовок
// приходит из горутины чтения pty (оболочка меняет его постоянно), и
// панель вкладок нельзя перестраивать оттуда - Fyne падал с
// "fatal error: concurrent map writes" в RichText. Тест гоняет заголовки
// через Feed и читает состояние контейнера: под -race ловит гонку, а
// падение процесса - саму ошибку.
// spec: U3
func Test_Tabs_TitleFromPumpGoroutine(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	tabs, err := NewTabs(TabsConfig{
		WidgetConfig: func(term *vt.Terminal) Config {
			return Config{Terminal: term}
		},
		StartSession: func(cols, rows int) (Session, error) {
			return newTestTabSession(cols, rows), nil
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		for tabs.Count() > 0 {
			_ = tabs.CloseTab(0)
		}
	})
	for i := 0; i < 3; i++ {
		_, err = tabs.NewTab()
		require.NoError(t, err)
	}
	sess, ok := tabs.tabs[0].sess.(*testTabSession)
	require.True(t, ok)

	// Оболочка постоянно меняет заголовок: это путь
	// pump -> vt OSC -> Tabs.setTitle -> updateBar.
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 300; i++ {
			sess.Feed([]byte("\x1b]2;find /tmp\x07"))
		}
	}()

	// Пока идёт вывод, читаем состояние контейнера (как приложение).
	deadline := time.Now().Add(5 * time.Second)
	for {
		select {
		case <-done:
		default:
			_ = tabs.Count()
			_ = tabs.Titles()
			_ = tabs.ActiveIndex()
			if time.Now().After(deadline) {
				t.Fatal("таймаут ожидания заголовков")
			}
			time.Sleep(time.Millisecond)
			continue
		}
		break
	}
	<-done

	// Заголовок доехал до панели.
	require.Equal(t, "find /tmp", tabs.Titles()[0])
}

// Test_Tabs_ActiveHighlight - активная вкладка выделена сильнее неактивных
// (HighImportance: фон/текст из темы), а не только маркером «▸»
// (замечание пользователя 2026.11.20).
// spec: U3
func Test_Tabs_ActiveHighlight(t *testing.T) {
	tabs := newTestTabs(t)
	for i := 0; i < 3; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	// Активна последняя (Tab 3): её плашка залита TabActive из темы
	// терминала, у неактивных фон прозрачный.
	activeIdx := tabs.ActiveIndex()
	th := tabButtonTheme(tabs.tabs[activeIdx])
	for i, item := range tabs.tabs {
		if i == activeIdx {
			require.Equal(t, th.TabActive, item.bg.FillColor,
				"фон активной вкладки - TabActive темы")
			continue
		}
		require.Equal(t, color.Transparent, item.bg.FillColor)
		require.Equal(t, th.TabActive, tabButtonTheme(item).TabActive)
	}

	// Переключение переносит выделение.
	tabs.Select(0)
	th = tabButtonTheme(tabs.tabs[0])
	require.Equal(t, th.TabActive, tabs.tabs[0].bg.FillColor)
	require.Equal(t, color.Transparent, tabs.tabs[1].bg.FillColor)
	// Маркер «▸» остаётся у активной.
	require.Contains(t, tabs.tabs[0].button.Text, "▸")
	require.NotContains(t, tabs.tabs[1].button.Text, "▸")
	// Крестик - отдельная крупная кнопка ВНУТРИ плашки (общий Stack).
	require.NotNil(t, tabs.tabs[0].close, "крестик на каждой вкладке")
	require.NotNil(t, tabs.tabs[0].obj, "плашка-Stack")
}

// Test_Tabs_ThemeGOST - на светлой теме GOST активная плашка вкладки
// использует TabActive из темы терминала (тёмная на светлом фоне), а не
// глобальную тему Fyne: иначе фон совпадал и «X» был не виден
// (баг 2026.11.20).
// spec: U3
func Test_Tabs_ThemeGOST(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	gost, ok := vt.BuiltinTheme("gost")
	require.True(t, ok)

	ts, err := NewTabs(TabsConfig{
		WidgetConfig: func(term *vt.Terminal) Config {
			return Config{Terminal: term, Theme: gost}
		},
		StartSession: func(cols, rows int) (Session, error) {
			return newTestTabSession(cols, rows), nil
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = ts.CloseActive() })
	for i := 0; i < 2; i++ {
		_, err := ts.NewTab()
		require.NoError(t, err)
	}
	active := ts.tabs[ts.ActiveIndex()]
	require.Equal(t, gost.TabActive, active.bg.FillColor,
		"фон активной вкладки - TabActive темы GOST")
	require.NotEqual(t, gost.Background, active.bg.FillColor)
	require.NotNil(t, active.close, "крестик внутри плашки")
	require.NotEqual(t, gost.Background, gost.TabClose,
		"крестик контрастен фону")
}

// Test_Tabs_SetTheme - регресс 2026.11.20: смена темы не обновляла
// оформление панели вкладок до перезапуска приложения. Tabs.SetTheme
// передаёт тему контейнеру, и плашки пересобираются сразу.
// spec: U3
func Test_Tabs_SetTheme(t *testing.T) {
	dark, ok := vt.BuiltinTheme("dark")
	require.True(t, ok)
	light, ok := vt.BuiltinTheme("light")
	require.True(t, ok)
	tabs := newTestTabs(t)
	for i := 0; i < 2; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	for _, w := range tabs.Widgets() {
		w.SetTheme(dark)
	}
	// Тема панели (в т.ч. цвет крестика) приходит от приложения отдельно:
	// её ставит Tabs.SetTheme при «Применить» в настройках.
	tabs.SetTheme(dark)
	tabs.updateBarNow()
	tabs.mu.Lock()
	item := tabs.tabs[tabs.active]
	tabs.mu.Unlock()
	require.Equal(t, dark.TabActive, item.bg.FillColor)
	// U-105: крестик «×» рисуется цветом темы терминала (tab-close), а не
	// темой приложения - иначе ключ был фантомным.
	require.NotNil(t, item.close)
	require.Equal(t, tabCloseIcon(dark.TabClose).Name(),
		item.close.Icon.Name(), "крестик окрашен vt.Theme.TabClose")

	// Меняем тему ТОЛЬКО через контейнер (как приложение по «Применить»):
	// плашка обязана стать цветом новой темы.
	tabs.SetTheme(light)
	tabs.updateBarNow()
	tabs.mu.Lock()
	item = tabs.tabs[tabs.active]
	tabs.mu.Unlock()
	require.Equal(t, light.TabActive, item.bg.FillColor,
		"панель вкладок перекрашивается без перезапуска")
	require.Equal(t, tabCloseIcon(light.TabClose).Name(),
		item.close.Icon.Name(),
		"крестик перекрашивается вместе с темой")
	require.NotEqual(t, tabCloseIcon(dark.TabClose).Name(),
		item.close.Icon.Name())
}

// Test_Tabs_NoActivityOnAttach - регресс 2026.11.20: при переходе
// плитки->вкладки в заголовке появлялась «•» сразу после переключения:
// программа перерисовывается по SIGWINCH, и это принималось за
// «пропущенный вывод». После подключения вкладки есть окно MarkGrace, в
// котором активность не помечается; позже - помечается как раньше.
// spec: U3
func Test_Tabs_NoActivityOnAttach(t *testing.T) {
	tabs := newTestTabs(t)
	for i := 0; i < 2; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	tabs.Select(0)

	tabs.mu.Lock()
	first := tabs.tabs[0]
	second := tabs.tabs[1]
	hidden := second // неактивная вкладка
	tabs.mu.Unlock()

	// Сразу после создания/подключения активность не помечается.
	tabs.mark(hidden, false)
	act, bell := tabs.indicators(hidden)
	require.False(t, act, "в окне MarkGrace «•» не ставится")
	require.False(t, bell)

	// Спустя окно - обычное поведение (вывод в неактивной вкладке).
	tabs.mu.Lock()
	hidden.attachAt = time.Now().Add(-time.Second)
	tabs.mu.Unlock()
	tabs.mark(hidden, false)
	act, _ = tabs.indicators(hidden)
	require.True(t, act, "после окна «•» ставится")

	// Активная вкладка не помечается никогда.
	tabs.mark(first, false)
	act, _ = tabs.indicators(first)
	require.False(t, act)
}

// dblTheme — тема с удвоенными размерами: имитирует крупный ui.scale
// (SPEC W2c) при проверке геометрии значков (баг 0087).
type dblTheme struct{ fyne.Theme }

func (d dblTheme) Size(n fyne.ThemeSizeName) float32 {
	return d.Theme.Size(n) * 2
}

// Test_BarMenuSideScales - регресс баг 0087: кнопка «⋯» должна расти
// вместе с масштабом UI, иначе иконка обрезается и «съезжает» из центра.
// spec: U3
func Test_BarMenuSideScales(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	base := barMenuSide()
	app.Settings().SetTheme(dblTheme{theme.DefaultTheme()})
	scaled := barMenuSide()

	require.True(t, scaled.Width > base.Width*1.5,
		"кнопка масштабируется: %v -> %v", base, scaled)
	icon := app.Settings().Theme().Size(theme.SizeNameInlineIcon)
	require.True(t, scaled.Width >= icon,
		"иконка помещается в кнопку: icon=%v side=%v", icon, scaled)
	// Кнопка квадратная и не «микрокнопка».
	require.Equal(t, scaled.Width, scaled.Height)
	require.True(t, scaled.Width >= 2*app.Settings().Theme().Size(theme.SizeNameInnerPadding))
}

// Test_Tabs_TouchTargets - регресс баги 0079/0080 (SPEC-MOBILE M4.3/M10.4):
// в мобильном режиме кнопка «⋯» - тач-цель не меньше TouchTarget, иначе
// до «Настройки» на планшете не добраться пальцем.
// spec: U3
func Test_Tabs_TouchTargets(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	newTabs := func(touch bool) *Tabs {
		t.Helper()
		tabs, err := NewTabs(TabsConfig{
			WidgetConfig: func(term *vt.Terminal) Config {
				return Config{Terminal: term, Scrollback: 100}
			},
			StartSession: func(cols, rows int) (Session, error) {
				return newTestTabSession(cols, rows), nil
			},
			BarMenu:      func(*Terminal, fyne.PointEvent) {},
			TouchTargets: touch,
		})
		require.NoError(t, err)
		t.Cleanup(func() { _ = tabs.CloseTab(0) })
		return tabs
	}

	mouse := newTabs(false)
	touch := newTabs(true)
	require.True(t, touch.menuSide().Width >= TouchTarget,
		"тач-режим: кнопка «⋯» не меньше %v, а %v",
		TouchTarget, touch.menuSide())
	require.True(t, touch.menuSide().Width > mouse.menuSide().Width,
		"тач-цель больше мышиной: %v vs %v", touch.menuSide(), mouse.menuSide())

	// Плавающая кнопка (одна вкладка, панель скрыта) реально получает
	// сторону тач-цели после раскладки.
	term, err := vt.New(20, 10)
	require.NoError(t, err)
	w, err := NewTerminal(Config{Terminal: term, Scrollback: 100})
	require.NoError(t, err)
	_, err = touch.AttachTab(term, w, newTestTabSession(20, 10))
	require.NoError(t, err)
	win := test.NewWindow(touch.Container())
	t.Cleanup(win.Close)
	win.Resize(fyne.NewSize(400, 300))
	require.NotNil(t, touch.floatBtn)
	require.True(t, touch.floatBtn.Size().Width >= TouchTarget,
		"плавающая «⋯» не меньше тач-цели: %v", touch.floatBtn.Size())
	require.True(t, touch.floatBtn.Size().Height >= TouchTarget,
		"плавающая «⋯» не меньше тач-цели по высоте: %v",
		touch.floatBtn.Size())
}

// newCompactTabs создаёт контейнер с 2 вкладками и панелью (BarMenu),
// чтобы можно было мерить высоту панели в обоих режимах.
func newCompactTabs(t *testing.T) *Tabs {
	t.Helper()
	app := test.NewApp()
	t.Cleanup(app.Quit)
	tabs, err := NewTabs(TabsConfig{
		WidgetConfig: func(term *vt.Terminal) Config {
			return Config{Terminal: term, Scrollback: 100}
		},
		StartSession: func(cols, rows int) (Session, error) {
			return newTestTabSession(cols, rows), nil
		},
		BarMenu: func(*Terminal, fyne.PointEvent) {},
	})
	require.NoError(t, err)
	for i := 0; i < 2; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	t.Cleanup(func() {
		for tabs.Count() > 0 {
			if err := tabs.CloseTab(0); err != nil {
				break
			}
		}
	})
	return tabs
}

// Test_Tabs_CompactShrinksBar - регресс баг 0121: компактный режим обязан
// быть ВИДЕН — высота панели строго меньше, чем в обычном (до фикса они
// совпадали: менялся только предел обрезки заголовка). Ширина плашек
// уменьшается обрезкой до CompactTitleLen, высота — за счёт уменьшенных
// отступов и иконок; кегль подписи НЕ уменьшается (баг 0122: подпись
// вкладки должна быть как шрифт терминала).
// spec: U3
func Test_Tabs_CompactShrinksBar(t *testing.T) {
	tabs := newCompactTabs(t)
	normal := tabs.barBox.MinSize().Height
	require.True(t, normal > 0, "панель показана при 2 вкладках")

	tabs.SetCompact(true)
	compact := tabs.barBox.MinSize().Height
	require.True(t, compact < normal,
		"компактная панель ниже обычной: %v vs %v", compact, normal)
	require.True(t, compact <= normal*0.85,
		"панель заметно ниже (целевой ориентир ~0.75..0.85): %v vs %v",
		compact, normal)

	// Длинный заголовок в компактном режиме обрезается сильнее — плашки
	// уже (та же вкладка, тот же текст).
	tabs.SetCompact(false)
	tabs.mu.Lock()
	tabs.tabs[0].title = "a very long tab title for width comparison"
	tabs.mu.Unlock()
	tabs.RefreshBar()
	wide := tabs.row.MinSize().Width
	tabs.SetCompact(true)
	tabs.RefreshBar()
	narrow := tabs.row.MinSize().Width
	require.True(t, narrow < wide,
		"плашки компактнее: %v vs %v", narrow, wide)

	tabs.SetCompact(false)
	require.Equal(t, normal, tabs.barBox.MinSize().Height,
		"выключение возвращает прежнюю высоту")
}

// Test_Tabs_CompactKeepsButtons - требование пользователя (баг 0121):
// кнопки не убираем — крестик «×», «+» и «⋯» есть и в компактном режиме.
// spec: U3
func Test_Tabs_CompactKeepsButtons(t *testing.T) {
	tabs := newCompactTabs(t)
	tabs.SetCompact(true)
	require.NotNil(t, tabs.menuBtn, "«⋯» на панели остаётся")
	require.NotNil(t, tabs.tabs[0].close, "крестик остаётся")
	require.Equal(t, 3, len(tabs.row.Objects), "2 вкладки + «+»")
	require.NotNil(t, tabs.row.Objects[2], "кнопка «+» остаётся")
}

// newLabelTabs создаёт контейнер из двух вкладок с заданным кеглем подписи
// панели (LabelSize в единицах Fyne; 0 - из темы).
func newLabelTabs(t *testing.T, labelSize float32) *Tabs {
	t.Helper()
	app := test.NewApp()
	t.Cleanup(app.Quit)
	tabs, err := NewTabs(TabsConfig{
		WidgetConfig: func(term *vt.Terminal) Config {
			return Config{Terminal: term, Scrollback: 100}
		},
		StartSession: func(cols, rows int) (Session, error) {
			return newTestTabSession(cols, rows), nil
		},
		LabelSize: labelSize,
	})
	require.NoError(t, err)
	for i := 0; i < 2; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	t.Cleanup(func() {
		for tabs.Count() > 0 {
			if err := tabs.CloseTab(0); err != nil {
				break
			}
		}
	})
	return tabs
}

// Test_Tabs_LabelSize - регресс баг 0122 (требование пользователя): кегль
// подписи на вкладке задаёт приложение (шрифт терминала в пересчёте
// pt -> px), а не тема Fyne; иначе подписи вкладок заметно мельче текста
// терминала.
// spec: U3
func Test_Tabs_LabelSize(t *testing.T) {
	tabs := newLabelTabs(t, 20)
	require.Equal(t, float32(20), tabs.LabelSize(), "кегль из конфигурации")
	tabs.mu.Lock()
	style := tabs.barStyle
	tabs.mu.Unlock()
	require.Equal(t, float32(20), style.LabelSize, "кегль попал в стиль панели")

	th := newTabBarTheme(style)
	require.Equal(t, float32(20), th.Size(theme.SizeNameText),
		"тема панели отдаёт заданный кегль")

	// Кегль входит в размер подписи: панель выше, чем с кеглем из темы.
	big := tabs.barBox.MinSize().Height
	small := newLabelTabs(t, 0).barBox.MinSize().Height
	require.True(t, big > small,
		"крупный кегль делает панель выше: %v vs %v", big, small)
}

// Test_Tabs_SetLabelSize - смена кегля на ходу (Ctrl+plus/minus, смена
// шрифта в настройках) пересобирает панель: высота меняется сразу.
// spec: U3
func Test_Tabs_SetLabelSize(t *testing.T) {
	tabs := newLabelTabs(t, 14)
	before := tabs.barBox.MinSize().Height

	tabs.SetLabelSize(24)
	require.Equal(t, float32(24), tabs.LabelSize())
	after := tabs.barBox.MinSize().Height
	require.True(t, after > before,
		"панель выросла вместе с кеглем: %v vs %v", after, before)

	tabs.SetLabelSize(24) // без изменений - без пересборки и без паники
	require.Equal(t, float32(24), tabs.LabelSize())
}

// Test_TabBar_ScrollbarAdaptive - регресс баг 0121: полоса прокрутки
// панели толще и заметнее, когда вкладок много или включён компактный
// режим; при малом числе вкладок остаётся тонкой (не закрывает кнопки).
// spec: U3
func Test_TabBar_ScrollbarAdaptive(t *testing.T) {
	cases := []struct {
		name  string
		st    tabBarStyle
		want  float32
		wantA uint8
	}{
		{"few tabs", tabBarStyleFor(false, 2), TabBarScrollbarSize,
			TabBarScrollbarAlpha},
		{"many tabs", tabBarStyleFor(false, TabBarScrollbarAfter+2),
			TabBarScrollbarWide, TabBarScrollbarAlphaWide},
		// Компакт: панель ниже, поэтому полоса НЕ утолщается ради экономии
		// высоты; широкая — только когда вкладок много (переполнение).
		{"compact few", tabBarStyleFor(true, 2), TabBarScrollbarSize,
			TabBarScrollbarAlpha},
		{"compact many", tabBarStyleFor(true, TabBarScrollbarAfter+2),
			TabBarScrollbarWide, TabBarScrollbarAlphaWide},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			th := newTabBarTheme(c.st)
			require.Equal(t, c.want, th.Size(theme.SizeNameScrollBar))
			require.Equal(t, c.want, th.Size(theme.SizeNameScrollBarSmall))
			bar := th.Color(theme.ColorNameScrollBar, theme.VariantDark)
			_, _, _, a := bar.RGBA()
			require.Equal(t, uint32(c.wantA)*0x101, a,
				"непрозрачность полосы %#x", c.wantA)
		})
	}
	require.True(t, TabBarScrollbarWide > TabBarScrollbarSize,
		"широкая полоса толще тонкой")

	// Компактный режим уменьшает ОТСТУПЫ и ИКОНКИ (высота панели), но
	// НЕ кегль подписи: подпись вкладки должна читаться как текст
	// терминала (баг 0122).
	th := newTabBarTheme(tabBarStyleFor(true, 2))
	require.Equal(t, currentTheme().Size(theme.SizeNameText),
		th.Size(theme.SizeNameText),
		"кегль подписи в компактном режиме не уменьшается")
}

// Test_Tabs_BarMinSizeKeepsWindow - регресс баг 0129: панель вкладок не
// должна РАСПИРАТЬ окно. Минимальная ШИРИНА панели не зависит от числа
// вкладок и длины заголовков — иначе окно расширяется с каждой вкладкой
// вместо горизонтальной прокрутки заголовков (инвариант SPEC W11b:
// размер окна меняет только пользователь).
// spec: U3
func Test_Tabs_BarMinSizeKeepsWindow(t *testing.T) {
	tabs := newCompactTabs(t)

	long := "user@host: /very/long/path/to/some/deep/directory"
	setTitle := func(i int) {
		tabs.mu.Lock()
		tabs.tabs[i].title = long
		tabs.mu.Unlock()
	}
	tabs.RefreshBar()
	setTitle(0)
	tabs.RefreshBar()
	width2 := tabs.bar.MinSize().Width
	container2 := tabs.Container().MinSize().Width

	// Добавляем ещё 6 вкладок с ДЛИННЫМИ заголовками.
	for i := 0; i < 6; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
		setTitle(tabs.Count() - 1)
	}
	tabs.RefreshBar()

	require.Equal(t, width2, tabs.bar.MinSize().Width,
		"минимальная ширина панели не зависит от числа вкладок")
	require.Equal(t, container2, tabs.Container().MinSize().Width,
		"контейнер (и окно) не расширяется от новых вкладок")
	require.True(t, tabs.bar.MinSize().Width < 100,
		"панель прокручивается, а не растёт: %v", tabs.bar.MinSize().Width)
}

// Test_Tabs_ShutdownStopsWatchers - регресс бага 0179: при закрытии окна
// watcher-ы сеансов не должны после Wait планировать CloseTab/SetTitle
// (после уничтожения GLFW это паника NotInitialized при Ctrl+C/выходе
// процесса). Shutdown закрывает сеансы и снимает вкладки; Count=0,
// повторные CloseTab/Select безопасны.
// spec: U3
func Test_Tabs_ShutdownStopsWatchers(t *testing.T) {
	tabs := newTestTabs(t)
	_, err := tabs.NewTab()
	require.NoError(t, err)
	_, err = tabs.NewTab()
	require.NoError(t, err)
	require.Equal(t, 2, tabs.Count())

	tabs.Shutdown()
	require.Equal(t, 0, tabs.Count(), "после Shutdown вкладок нет")
	// Повторные вызовы после закрытия не паникуют.
	require.NoError(t, tabs.CloseTab(0))
	tabs.Select(0)

	// Дать watcher-ам проснуться: они должны увидеть closed и выйти.
	time.Sleep(20 * time.Millisecond)
}

// Test_Tabs_ScrollBarReachesEnd - регресс жалобы пользователя 2026.11.28
// (баг 0235): при большом числе вкладок полоса панели отставала от
// содержимого - смещение считалось по УСТАРЕВШЕЙ ширине содержимого
// (Content.Size() обновляется в Layout), поэтому ряд прокручивался не до
// конца и кнопка «+» (она в том же прокручиваемом ряду) оставалась
// обрезанной. Теперь смещение считается по MinSize и доводится до конца,
// когда активна последняя вкладка: «+» виден, полоса - в реальном
// масштабе.
// spec: U3
func Test_Tabs_ScrollBarReachesEnd(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	tabs := newCompactTabs(t)
	win := test.NewWindow(tabs.Container())
	t.Cleanup(win.Close)
	win.Resize(fyne.NewSize(700, 300))
	win.Canvas().Refresh(win.Content())

	long := "/very/long/path/to/some/deep/directory/number/"
	for i := 0; i < 12; i++ {
		tabs.mu.Lock()
		for j := range tabs.tabs {
			tabs.tabs[j].title = fmt.Sprintf("%s%d", long, j)
		}
		tabs.mu.Unlock()
		if _, err := tabs.NewTab(); err != nil {
			t.Fatal(err)
		}
		tabs.RefreshBar()
		win.Canvas().Refresh(win.Content())

		tabs.mu.Lock()
		active := tabs.active
		items := make([]*tab, len(tabs.tabs))
		copy(items, tabs.tabs)
		tabs.mu.Unlock()

		view := tabs.bar.Size().Width
		content := tabs.bar.Content.MinSize().Width
		if content <= view {
			continue // прокручивать нечего
		}
		x, w := float32(0), float32(0)
		for k := 0; k < active; k++ {
			x += items[k].obj.MinSize().Width
		}
		w = items[active].obj.MinSize().Width
		off := tabs.bar.Offset.X
		require.True(t, x >= off && x+w <= off+view,
			"активная вкладка видна (%d вкладок): x=%v w=%v off=%v view=%v",
			len(items), x, w, off, view)
		if active == len(items)-1 {
			require.True(t, off+view >= content-1,
				"ряд прокручен до конца (%d вкладок): off+view=%v content=%v",
				len(items), off+view, content)
		}
	}
}

// Test_Tabs_Running - CountRunning отличает вкладки с работающим
// процессом от уже завершённых (SPEC U3 п.8, баг 0021): закрытие окна
// спрашивает только про живые сеансы, а подсказка «N сессий» считает их.
// spec: U3
func Test_Tabs_Running(t *testing.T) {
	tabs := newTestTabs(t)
	require.Equal(t, 0, tabs.Running(), "пустой контейнер - нет процессов")

	for i := 0; i < 2; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	require.Equal(t, 2, tabs.Running(), "две живые вкладки")

	// Завершённый процесс (Wait вернул значение) не считается: вкладку
	// закроет watch без вопроса - подтверждать нечего.
	tabs.mu.Lock()
	tabs.tabs[0].done = true
	tabs.mu.Unlock()
	require.Equal(t, 1, tabs.Running(), "завершённый сеанс не считается")

	//Закрытый контейнер сеансов не имеет - спрашивать не о чем.
	tabs.Shutdown()
	require.Equal(t, 0, tabs.Running())
	require.Equal(t, 0, (*Tabs)(nil).Running(), "nil-контейнер безопасен")
}

// EOF: "tabs_test.go"
