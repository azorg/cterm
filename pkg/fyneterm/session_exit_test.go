// File: "session_exit_test.go"

package fyneterm

/*
Регресс бага 0023 (CT-0050): завершение сеанса закрывает РОВНО СВОЙ лист.

Инцидент Автора 2026.12.04: «Ctrl+D в одной плитке закрывает несколько
плиток». Причина была в том, что контейнеры сами ждали Session.Wait:

  - сторожа не отменялись при переносе листа между вкладками и плитками и
    размножались на каждом переключении (у сеанса после N переключений
    N+1 ожидающих горутин);
  - идентификатор плитки вычислялся из ПОЗИЦИИ (pane-%d от индекса), поэтому
    сторож живого сеанса после закрытия соседнего листа закрывал чужую
    плитку, а её процесс получал SIGHUP/SIGKILL;
  - два сторожа одного сеанса дважды вызывали CloseTab(pos) - вторая
    вкладка (живая) закрывалась той же командой.

Теперь сторож ОДИН и живёт в листе (Terminal.WatchSession), контейнер лишь
подписывается (SetOnSessionExit) и отписывается при переносе, а лист ищется
по виджету и идентификатору, принадлежащему листу.
*/

import (
	"sync"
	"testing"
	"time"

	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"

	"fyne.io/fyne/v2/test"
)

// exitFixture - пара контейнеров окна (вкладки + плитки) и их сеансы.
type exitFixture struct {
	tabs  *Tabs
	tiles *Tiles

	mu   sync.Mutex
	sess []*testTabSession
	done chan struct{} // закрывается при OnEmpty любого контейнера
	once sync.Once
	// exits - закрытия листов, доставленные сторожем сеанса. Выполняются
	// на горутине теста (exitUI): иначе в тестовом драйвере fyne.Do
	// выполняется в горутине сторожа и проверки гонялись бы с перестройкой
	// панели (баг 0228).
	exits chan func()
}

// newExitFixture создаёт контейнеры с сеансами-заглушками.
func newExitFixture(t *testing.T) *exitFixture {
	t.Helper()
	app := test.NewApp()
	t.Cleanup(app.Quit)

	f := &exitFixture{done: make(chan struct{}), exits: make(chan func(), 32)}
	empty := func() { f.once.Do(func() { close(f.done) }) }
	start := func(cols, rows int) (Session, error) {
		s := newTestTabSession(cols, rows)
		f.mu.Lock()
		f.sess = append(f.sess, s)
		f.mu.Unlock()
		return s, nil
	}
	wcfg := func(term *vt.Terminal) Config {
		return Config{Terminal: term, Scrollback: 100}
	}
	var err error
	f.tabs, err = NewTabs(TabsConfig{
		WidgetConfig: wcfg,
		StartSession: start,
		OnEmpty:      empty,
	})
	require.NoError(t, err)
	f.tabs.noAsyncUI = true
	f.tabs.exitUI = f.pushExit
	f.tiles, err = NewTiles(TilesConfig{
		WidgetConfig: wcfg,
		StartSession: start,
		OnEmpty:      empty,
	})
	require.NoError(t, err)
	f.tiles.exitUI = f.pushExit
	t.Cleanup(func() {
		f.tabs.Shutdown()
		f.tiles.Shutdown()
		// Сторожа закрытых сеансов доставляют закрытия: выполняем их,
		// чтобы горутины не остались висеть до следующего теста.
		for {
			select {
			case fn := <-f.exits:
				fn()
				continue
			case <-time.After(20 * time.Millisecond):
			}
			break
		}
	})
	return f
}

// pushExit принимает закрытие листа от сторожа сеанса.
func (f *exitFixture) pushExit(fn func()) {
	select {
	case f.exits <- fn:
	default:
	}
}

// settle выполняет доставленные закрытия, пока условие не станет истинным.
func (f *exitFixture) settle(t *testing.T, cond func() bool, msg string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		if cond() {
			return
		}
		select {
		case fn := <-f.exits:
			fn()
		case <-time.After(time.Millisecond):
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s (сейчас %v)", msg, cond())
		}
	}
}

// session возвращает сеанс номер i (в порядке создания).
func (f *exitFixture) session(i int) *testTabSession {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.sess[i]
}

// toTiles переносит листы в плитки.
func (f *exitFixture) toTiles(t *testing.T) {
	t.Helper()
	require.NoError(t, f.tiles.AttachAll(f.tabs.DetachAll(), ""))
}

// toTabs переносит листы во вкладки.
func (f *exitFixture) toTabs(t *testing.T) {
	t.Helper()
	require.NoError(t, f.tabs.AttachAll(f.tiles.DetachAll()))
}

// exited сообщает, закрыт ли сеанс (Close вызван).
func exited(s *testTabSession) bool {
	select {
	case <-s.done:
		return true
	default:
		return false
	}
}

// Test_Tiles_Exit_ClosesOnlyOwnPane - регресс 0023: переключения режима и
// закрытие одного листа между ними не должны закрывать соседние плитки.
func Test_Tiles_Exit_ClosesOnlyOwnPane(t *testing.T) {
	f := newExitFixture(t)
	for i := 0; i < 4; i++ {
		_, err := f.tabs.NewTab()
		require.NoError(t, err)
	}
	// Сценарий Автора: плитки -> вкладки, выход во второй вкладке,
	// снова плитки (номера листов при этом не пересчитываются), выход в
	// третьей.
	f.toTiles(t)
	f.toTabs(t)
	f.session(1).Close()
	f.settle(t, func() bool { return f.tabs.Count() == 3 },
		"вышедшая вкладка не закрылась")
	f.toTiles(t)

	before := f.tiles.Count()
	third := f.session(2)
	fourth := f.session(3)
	third.Close()
	f.settle(t, func() bool { return f.tiles.Count() == before-1 },
		"вышедшая плитка не закрылась")

	require.True(t, exited(third), "сеанс вышедшей плитки закрыт")
	require.False(t, exited(fourth), "соседняя плитка осталась жива")
	require.Equal(t, 2, f.tiles.Running(),
		"работающими считаются только живые сеансы")
}

// Test_Tabs_Exit_ClosesOnlyOwnTab - регресс 0023: повторные переносы листов
// туда-обратно не превращают один выход в каскад закрытий.
func Test_Tabs_Exit_ClosesOnlyOwnTab(t *testing.T) {
	f := newExitFixture(t)
	for i := 0; i < 5; i++ {
		_, err := f.tabs.NewTab()
		require.NoError(t, err)
	}
	for i := 0; i < 3; i++ {
		f.toTiles(t)
		f.toTabs(t)
	}
	require.Equal(t, 5, f.tabs.Count())

	victim := f.session(1)
	neighbour := f.session(2)
	victim.Close()
	f.settle(t, func() bool { return f.tabs.Count() == 4 },
		"вышедшая вкладка не закрылась")

	require.True(t, exited(victim), "сеанс вышедшей вкладки закрыт")
	require.False(t, exited(neighbour), "соседняя вкладка осталась жива")
}

// Test_Detach_ExitDoesNotCloseAnywhere - регресс 0023: лист без владельца
// (между контейнерами) не закрывает ничего; после подключения он
// закрывается сам - уведомление не теряется.
func Test_Detach_ExitDoesNotCloseAnywhere(t *testing.T) {
	f := newExitFixture(t)
	for i := 0; i < 2; i++ {
		_, err := f.tabs.NewTab()
		require.NoError(t, err)
	}
	items := f.tabs.DetachAll()
	require.Equal(t, 0, f.tabs.Count())

	f.session(0).Close()
	time.Sleep(20 * time.Millisecond)
	f.settle(t, func() bool { return len(f.exits) == 0 }, "лишние закрытия")
	require.Equal(t, 0, f.tabs.Count(), "вкладок нет - закрывать нечего")

	// Лист подключён к плиткам: завершившийся сеанс закрывается сразу.
	require.NoError(t, f.tiles.AttachAll(items, ""))
	f.settle(t, func() bool { return f.tiles.Count() == 1 },
		"вышедшая плитка не закрылась после подключения")
	require.False(t, exited(f.session(1)), "живая плитка не тронута")
}

// Test_PaneID_StableAcrossModes - регресс 0023: идентификатор листа
// принадлежит листу и не меняется при переносе между контейнерами.
func Test_PaneID_StableAcrossModes(t *testing.T) {
	f := newExitFixture(t)
	for i := 0; i < 3; i++ {
		_, err := f.tabs.NewTab()
		require.NoError(t, err)
	}
	f.toTiles(t)
	first := f.tiles.IDs()
	f.toTabs(t)
	f.session(1).Close()
	f.settle(t, func() bool { return f.tabs.Count() == 2 },
		"вышедшая вкладка не закрылась")
	f.toTiles(t)
	require.Equal(t, []PaneID{first[0], first[2]}, f.tiles.IDs(),
		"номера оставшихся листов изменились при переносе")

	// Новый лист не занимает номер существующего.
	w, err := f.tiles.NewPane(SplitH)
	require.NoError(t, err)
	require.NotContains(t, first, w.PaneID())
}

// waitSession считает вызовы Wait: сторож сеанса должен быть ОДИН на лист,
// сколько бы раз лист ни переносили между контейнерами (баг 0023).
type waitSession struct {
	*testTabSession
	mu    sync.Mutex
	waits int
}

// Wait считает вызовы (сторожа контейнеров в прежней реализации звали его
// заново на каждом переносе).
func (s *waitSession) Wait() error {
	s.mu.Lock()
	s.waits++
	s.mu.Unlock()
	return s.testTabSession.Wait()
}

// waitsCount - сколько раз сеанс ждали.
func (s *waitSession) waitsCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.waits
}

// Test_ModeSwitch_SingleWatcher - регресс 0023: переключение вкладки<->плитки
// не добавляет сторожей сеансу (прежде их число росло с каждым переносом, и
// один выход превращался в каскад закрытий).
func Test_ModeSwitch_SingleWatcher(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	var mu sync.Mutex
	var sessions []*waitSession
	start := func(cols, rows int) (Session, error) {
		s := &waitSession{testTabSession: newTestTabSession(cols, rows)}
		mu.Lock()
		sessions = append(sessions, s)
		mu.Unlock()
		return s, nil
	}
	wcfg := func(term *vt.Terminal) Config {
		return Config{Terminal: term, Scrollback: 100}
	}
	tabs, err := NewTabs(TabsConfig{WidgetConfig: wcfg, StartSession: start})
	require.NoError(t, err)
	tabs.noAsyncUI = true
	tiles, err := NewTiles(TilesConfig{WidgetConfig: wcfg, StartSession: start})
	require.NoError(t, err)
	t.Cleanup(func() {
		tabs.Shutdown()
		for tiles.Count() > 0 {
			_ = tiles.ClosePane(tiles.ActiveID())
		}
	})

	for i := 0; i < 3; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	for i := 0; i < 3; i++ {
		require.NoError(t, tiles.AttachAll(tabs.DetachAll(), ""))
		require.NoError(t, tabs.AttachAll(tiles.DetachAll()))
	}
	mu.Lock()
	sess := sessions[0]
	mu.Unlock()
	require.Equal(t, 1, sess.waitsCount(),
		"у сеанса несколько сторожей: каждый перенос добавлял новый")
}

// Test_Tabs_Exit_AfterShutdown - регресс 0179/0023: выход сеанса после
// закрытия контейнера ничего не делает (драйвер Fyne уже остановлен).
func Test_Tabs_Exit_AfterShutdown(t *testing.T) {
	f := newExitFixture(t)
	_, err := f.tabs.NewTab()
	require.NoError(t, err)
	sess := f.session(0)
	f.tabs.Shutdown()
	sess.Close()
	time.Sleep(50 * time.Millisecond)
	require.Equal(t, 0, f.tabs.Count())
}

// EOF: "session_exit_test.go"
