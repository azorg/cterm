// File: "workdir_test.go"

//go:build gui

package main

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"
	"github.com/azorg/cterm"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/proc"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// fakeProc - источник сведений о процессе-заглушке (без pty).
type fakeProc struct {
	info proc.Info
	err  error
}

// ProcInfo отдаёт заготовленные сведения.
func (f fakeProc) ProcInfo() (proc.Info, error) { return f.info, f.err }

// Test_InheritWorkDir - регресс бага 0220: новый лист наследует рабочий
// каталог foreground-процесса активного листа (как xfce4-terminal), а
// недоступные/непригодные сведения не мешают открыть лист.
func Test_InheritWorkDir(t *testing.T) {
	dir := t.TempDir()

	// Известный существующий каталог - наследуется.
	require.Equal(t, dir, inheritWorkDir(fakeProc{info: proc.Info{Dir: dir}}))
	// Хвостовые пробелы/переводы строки не ломают путь.
	require.Equal(t, dir, inheritWorkDir(fakeProc{info: proc.Info{Dir: " " + dir + "\n"}}))

	// Нет сведений: процесс недоступен, каталог пуст (fail-open).
	require.Equal(t, "", inheritWorkDir(fakeProc{err: proc.ErrUnsupportedPlatform}))
	require.Equal(t, "", inheritWorkDir(fakeProc{err: errors.New("нет процесса")}))
	require.Equal(t, "", inheritWorkDir(fakeProc{info: proc.Info{Name: "bash"}}))
	require.Equal(t, "", inheritWorkDir(nil))

	// Путь непригоден: относительный, не существует, указывает на файл.
	require.Equal(t, "", inheritWorkDir(fakeProc{info: proc.Info{Dir: "rel/dir"}}))
	require.Equal(t, "", inheritWorkDir(fakeProc{info: proc.Info{
		Dir: filepath.Join(dir, "deleted (deleted)")}}))
	file := filepath.Join(dir, "file")
	require.NoError(t, os.WriteFile(file, []byte("x"), 0o600))
	require.Equal(t, "", inheritWorkDir(fakeProc{info: proc.Info{Dir: file}}))
}

// Test_ExtraSheetOptions - регресс бага 0220: параметры нового листа
// берутся у активного листа, но явный рабочий каталог конфигурации
// (--workdir/terminal.workdir) главнее.
func Test_ExtraSheetOptions(t *testing.T) {
	dir := t.TempDir()
	cfg := &cterm.Config{}
	active := fakeProc{info: proc.Info{Dir: dir}}

	// Каталог не задан - наследуется от активного листа.
	require.Equal(t, dir, extraSheetOptions(cfg, active).Dir)

	// Каталог задан явно - действует для всех листов (значение "~/..."
	// разворачивается в домашний каталог, как и в ptyOptions).
	explicit := t.TempDir()
	cfg.Terminal.WorkDir = explicit
	require.Equal(t, explicit, extraSheetOptions(cfg, active).Dir,
		"явный workdir главнее каталога активной вкладки")

	// Активного листа ещё нет (первый лист) - параметры как раньше.
	cfg.Terminal.WorkDir = ""
	require.Equal(t, "", extraSheetOptions(cfg, nil).Dir)
}

// Test_InheritWorkDir_PTY - регресс бага 0220 на реальном pty: после cd в
// активном листе новый лист стартует в том же каталоге (как новая вкладка
// xfce4-terminal), а не в каталоге запуска cterm.
func Test_InheritWorkDir_PTY(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("сведения о foreground-процессе pty есть только на Unix")
	}
	dirA, dirB := t.TempDir(), t.TempDir()
	sess, err := fyneterm.StartPTY(fyneterm.PTYOptions{
		Command: "sh",
		Args:    []string{"-c", "cd '" + dirB + "' && sleep 30"},
		Dir:     dirA,
		Cols:    40, Rows: 10,
	})
	if err != nil {
		t.Skipf("pty недоступен: %v", err)
	}
	t.Cleanup(func() { _ = sess.Close() })

	eng, err := vt.New(40, 10)
	require.NoError(t, err)
	term, err := fyneterm.NewTerminal(fyneterm.Config{Terminal: eng})
	require.NoError(t, err)
	term.SetSession(sess)

	// Процесс выполняет cd асинхронно - ждём, пока каталог сменится.
	deadline := time.Now().Add(5 * time.Second)
	got := ""
	for time.Now().Before(deadline) {
		if got = inheritWorkDir(term); got == dirB {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	require.Equal(t, dirB, got,
		"новый лист должен открыться в каталоге активного")

	require.Equal(t, dirB, extraSheetOptions(&cterm.Config{}, term).Dir)
}

// Test_Tabs_NewTabInheritsWorkDir - регресс бага 0220 на уровне
// контейнера вкладок: вторая вкладка стартует в рабочем каталоге первой
// (как новая вкладка xfce4-terminal), а не в каталоге запуска cterm.
func Test_Tabs_NewTabInheritsWorkDir(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("сведения о foreground-процессе pty есть только на Unix")
	}
	app := test.NewApp()
	t.Cleanup(app.Quit)

	dirB := t.TempDir()
	cfg := &cterm.Config{} // terminal.workdir не задан

	var tabs *fyneterm.Tabs
	// Как в runGUI: активный лист известен только после создания
	// контейнера, поэтому берётся на момент вызова.
	active := func() procInfoer {
		if w := tabs.Active(); w != nil {
			return w
		}
		return nil
	}
	start := func(cols, rows int) (fyneterm.Session, error) {
		opts := extraSheetOptions(cfg, active())
		opts.Cols, opts.Rows = cols, rows
		opts.Command = "sh"
		opts.Args = []string{"-c", "sleep 30"}
		return fyneterm.StartPTY(opts)
	}
	widgetConfig := func(term *vt.Terminal) fyneterm.Config {
		def := cterm.DefaultConfig()
		return fyneterm.Config{Terminal: term, Scrollback: 100,
			Actions: def.Actions()}
	}
	var err error
	tabs, err = fyneterm.NewTabs(fyneterm.TabsConfig{
		WidgetConfig: widgetConfig, StartSession: start})
	require.NoError(t, err)
	t.Cleanup(func() {
		for tabs.Count() > 0 {
			_ = tabs.CloseTab(0)
		}
	})

	// Первая вкладка: процесс перешёл в dirB (аналог cd в терминале).
	eng, err := vt.New(40, 10)
	require.NoError(t, err)
	first, err := fyneterm.NewTerminal(widgetConfig(eng))
	require.NoError(t, err)
	sess, err := fyneterm.StartPTY(fyneterm.PTYOptions{
		Command: "sh",
		Args:    []string{"-c", "cd '" + dirB + "' && sleep 30"},
		Cols:    40, Rows: 10,
	})
	if err != nil {
		t.Skipf("pty недоступен: %v", err)
	}
	first.SetSession(sess)
	_, err = tabs.AttachTab(eng, first, sess)
	require.NoError(t, err)

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if inheritWorkDir(first) == dirB {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	require.Equal(t, dirB, inheritWorkDir(first), "cd в первой вкладке")

	// Вторая вкладка - в том же каталоге, что и первая.
	_, err = tabs.NewTab()
	require.NoError(t, err)
	require.Equal(t, 1, tabs.ActiveIndex())
	info, err := tabs.Active().ProcInfo()
	require.NoError(t, err)
	require.Equal(t, dirB, info.Dir,
		"новая вкладка должна стартовать в каталоге активной")
}

// EOF: "workdir_test.go"
