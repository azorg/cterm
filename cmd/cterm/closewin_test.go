// File: "closewin_test.go"

//go:build gui

package main

import (
	"errors"
	"testing"
	"time"

	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// windowConfirmSession - сеанс-заглушка: Wait блокируется до Close (как
// настоящий pty), поэтому сессия считается работающей.
type windowConfirmSession struct {
	*fyneterm.PipeSession
	done chan struct{}
}

func newWindowConfirmSession(cols, rows int) *windowConfirmSession {
	return &windowConfirmSession{
		PipeSession: fyneterm.NewPipeSession(cols, rows),
		done:        make(chan struct{}),
	}
}

func (s *windowConfirmSession) Wait() error {
	<-s.done
	return nil
}

func (s *windowConfirmSession) Close() error {
	select {
	case <-s.done:
	default:
		close(s.done)
	}
	return s.PipeSession.Close()
}

// windowConfirmTabs создаёт контейнер вкладок с живыми сеансами.
func windowConfirmTabs(t *testing.T, n int) (*fyneterm.Tabs,
	[]*windowConfirmSession) {

	t.Helper()
	var sessions []*windowConfirmSession
	tabs, err := fyneterm.NewTabs(fyneterm.TabsConfig{
		WidgetConfig: func(term *vt.Terminal) fyneterm.Config {
			return fyneterm.Config{Terminal: term, Scrollback: 100}
		},
		StartSession: func(cols, rows int) (fyneterm.Session, error) {
			s := newWindowConfirmSession(cols, rows)
			sessions = append(sessions, s)
			return s, nil
		},
	})
	require.NoError(t, err)
	for i := 0; i < n; i++ {
		_, err := tabs.NewTab()
		require.NoError(t, err)
	}
	t.Cleanup(tabs.Shutdown)
	return tabs, sessions
}

// Test_CloseWindow_ConfirmWithRunningSessions - регресс бага 0021 (вариант
// A): закрытие ОКНА с работающими сессиями показывает диалог, отказ
// оставляет окно и сессии живыми, согласие - закрывает (SPEC U3 п.8).
func Test_CloseWindow_ConfirmWithRunningSessions(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("confirm-window")
	t.Cleanup(win.Close)

	tabs, sessions := windowConfirmTabs(t, 2)

	var (
		closed   int
		saved    int
		shutdown int
		dialog   *appDialog
	)
	w := &windowCloser{
		Running:   tabs.Running,
		ConfirmOn: func() bool { return true },
		Confirm: func(n int, yes, no func()) {
			require.Equal(t, 2, n, "в диалоге число работающих сессий")
			dialog = showCloseWindowConfirm(win, n, yes, no)
			require.NotNil(t, dialog, "диалог подтверждения показан")
		},
		Save:     func() { saved++ },
		Shutdown: func() { shutdown++; tabs.Shutdown() },
		Close:    func() { closed++ },
	}
	win.SetCloseIntercept(w.CloseRequested)

	w.CloseRequested()
	require.Equal(t, 0, closed, "без согласия окно не закрывается")
	require.Equal(t, 0, saved, "состояние не сохраняется до согласия")
	require.Equal(t, 0, shutdown, "сеансы не закрываются до согласия")
	require.Equal(t, 2, tabs.Running(), "обе сессии живы")
	require.NotNil(t, dialog, "диалог показан")
	require.True(t, dialog.pop.Visible(), "диалог на экране")

	// Повторное нажатие «X» при открытом диалоге второй не открывает.
	w.CloseRequested()
	require.Equal(t, 0, closed)

	// Отказ: диалог закрыт, окно и сессии живы.
	buttons := dialogButtonsFlat(dialog)
	require.Equal(t, 2, len(buttons), "в диалоге две кнопки")
	test.Tap(buttons[0])
	require.False(t, dialog.pop.Visible(), "диалог закрыт")
	require.Equal(t, 0, closed, "отказ оставляет окно открытым")
	require.Equal(t, 2, tabs.Running(), "сессии живы после отказа")

	// Согласие: сохранить состояние, закрыть сеансы и окно.
	w.CloseRequested()
	require.NotNil(t, dialog)
	buttons = dialogButtonsFlat(dialog)
	test.Tap(buttons[1])
	require.Equal(t, 1, closed, "согласие закрывает окно")
	require.Equal(t, 1, saved, "состояние сохранено")
	require.Equal(t, 1, shutdown, "сеансы закрыты")
	for i, s := range sessions {
		select {
		case <-s.done:
		case <-time.After(time.Second):
			t.Fatalf("сеанс %d не закрыт", i)
		}
	}
}

// Test_CloseWindow_NoConfirmWithoutSessions - регресс бага 0021: без
// работающих процессов окно закрывается сразу, без диалога (прежнее
// поведение сохраняется - лишний вопрос не нужен).
func Test_CloseWindow_NoConfirmWithoutSessions(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("no-sessions")
	t.Cleanup(win.Close)

	tabs, _ := windowConfirmTabs(t, 1)
	tabs.Shutdown() // процессы завершились

	asked := 0
	saved, shutdown, closed := 0, 0, 0
	w := &windowCloser{
		Running:   tabs.Running,
		ConfirmOn: func() bool { return true },
		Confirm: func(int, func(), func()) {
			asked++
		},
		Save:     func() { saved++ },
		Shutdown: func() { shutdown++ },
		Close:    func() { closed++ },
	}
	w.CloseRequested()
	require.Equal(t, 0, asked, "без работающих сессий диалога нет")
	require.Equal(t, 1, saved, "состояние сохранено")
	require.Equal(t, 1, shutdown)
	require.Equal(t, 1, closed, "окно закрыто")

	// Повторный запрос (кнопка X дважды) не закрывает окно второй раз.
	w.CloseRequested()
	require.Equal(t, 1, closed)
	require.Equal(t, 1, saved)
}

// Test_CloseWindow_ConfirmOff - при window.confirm-close: false окно
// закрывается без вопроса даже с работающими сессиями (ключ можно
// выключить осознанно).
func Test_CloseWindow_ConfirmOff(t *testing.T) {
	tabs, _ := windowConfirmTabs(t, 1)
	asked, closed := 0, 0
	w := &windowCloser{
		Running:   tabs.Running,
		ConfirmOn: func() bool { return false },
		Confirm:   func(int, func(), func()) { asked++ },
		Shutdown:  func() { tabs.Shutdown() },
		Close:     func() { closed++ },
	}
	w.CloseRequested()
	require.Equal(t, 0, asked, "подтверждение выключено ключом")
	require.Equal(t, 1, closed)
}

// Test_OnEmpty_AfterWindowGone - регресс п.3 бага 0021: после потери окна
// завершение последней сессии НЕ вызывает Close (двойное разрушение окна =
// SIGABRT в C), а обычный OnEmpty закрывает окно ровно один раз.
func Test_OnEmpty_AfterWindowGone(t *testing.T) {
	tabs, _ := windowConfirmTabs(t, 1)
	closed, saved := 0, 0
	w := &windowCloser{
		Save:     func() { saved++ },
		Shutdown: func() { tabs.Shutdown() },
		Close:    func() { closed++ },
	}

	// Окно уничтожено извне: наблюдатель отметил потерю.
	require.True(t, w.MarkLost(), "первая отметка потери окна")
	require.True(t, w.WindowLost())
	require.False(t, w.MarkLost(), "вторая отметка игнорируется")

	// Последняя сессия завершилась: Close не вызывается (SIGABRT).
	w.Empty(false)
	require.Equal(t, 0, closed, "после потери окна Close не вызывается")
	require.Equal(t, 0, saved, "состояние уже сохранено при потере окна")

	// Контрольный опыт без потери окна: OnEmpty закрывает один раз.
	normal := &windowCloser{
		Save:     func() { saved++ },
		Shutdown: func() {},
		Close:    func() { closed++ },
	}
	normal.Empty(false)
	normal.Empty(false)
	require.Equal(t, 1, closed, "обычный OnEmpty закрывает окно ровно раз")
	require.Equal(t, 1, saved)

	// terminal.hold: сеансы закрываются, окно остаётся.
	hold := &windowCloser{
		Save:     func() { saved++ },
		Shutdown: func() {},
		Close:    func() { closed++ },
	}
	hold.Empty(true)
	require.Equal(t, 1, closed, "при --hold окно не закрывается")
	require.Equal(t, 2, saved, "состояние при --hold сохраняется")
}

// Test_OnWindowLost_SavesAndExits - потеря окна: состояние сохраняется,
// сеансы закрываются, процесс завершается, и ни Close, ни повторная уборка
// не выполняются (SPEC U3 п.8, баг 0021).
func Test_OnWindowLost_SavesAndExits(t *testing.T) {
	tabs, sessions := windowConfirmTabs(t, 2)
	var saved, waited, exitCode, closed int
	w := &windowCloser{
		Save:     func() { saved++ },
		Shutdown: func() { tabs.Shutdown() },
		Close:    func() { closed++ },
		Wait: func(timeout time.Duration) {
			waited++
			require.Equal(t, windowGoneExitWait, timeout)
		},
	}
	onWindowLost(w, func(code int) { exitCode = code })
	require.Equal(t, 1, saved, "состояние сохранено до выхода")
	require.Equal(t, 1, waited, "сеансам дали время выйти по SIGHUP")
	require.Equal(t, 0, exitCode, "код выхода штатный")
	require.Equal(t, 0, closed, "окно не закрывается (его нет)")
	for i, s := range sessions {
		select {
		case <-s.done:
		case <-time.After(time.Second):
			t.Fatalf("сеанс %d не получил SIGHUP", i)
		}
	}
	// Повторный вызов (гонка наблюдателя) ничего не делает.
	onWindowLost(w, func(code int) { exitCode = code })
	require.Equal(t, 1, saved)
	require.Equal(t, 0, exitCode, "повторной уборки нет")
}

// Test_WindowLostDetector - решает, потеряно ли окно: до первого успешного
// опроса ошибки игнорируются (окно ещё не показано), одиночный сбой не
// считается потерей, серия сбоев - считается (SPEC U3 п.8).
func Test_WindowLostDetector(t *testing.T) {
	var windowErr error
	probe := func() error { return windowErr }
	d := &windowLostDetector{probe: probe, needed: 3}

	// До показа окна ошибки - не потеря.
	windowErr = fyneterm.ErrNoWindow
	for i := 0; i < 5; i++ {
		require.False(t, d.Check(), "окно ещё не видели")
	}

	// Окно появилось.
	windowErr = nil
	require.False(t, d.Check())

	// Одиночный сбой (WM пересоздаёт атрибуты) - не потеря.
	windowErr = fyneterm.ErrNoWindow
	require.False(t, d.Check())
	windowErr = nil
	require.False(t, d.Check())

	// Устойчивая серия сбоев - потеря.
	windowErr = errors.New("x11: window is gone")
	require.False(t, d.Check())
	require.False(t, d.Check())
	require.True(t, d.Check(), "три сбоя подряд - окно потеряно")
}

// dialogButtonsFlat собирает кнопки диалога в один список (строки
// нижней панели - вложенные контейнеры, см. dialogButtons).
func dialogButtonsFlat(d *appDialog) []fyne.Tappable {
	var out []fyne.Tappable
	for _, row := range d.buttons.Objects {
		c, ok := row.(*fyne.Container)
		if !ok {
			continue
		}
		for _, o := range c.Objects {
			if t, ok := o.(fyne.Tappable); ok {
				out = append(out, t)
			}
		}
	}
	return out
}
