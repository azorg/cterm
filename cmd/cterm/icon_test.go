// File: "icon_test.go"

//go:build gui

package main

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_Icon_Default - регресс «у терминала нет своей иконки» (SPEC W13):
// при пустом window.icon окно и приложение получают встроенную иконку -
// чёрный экран в белой рамке с белым приглашением "$_" в левом верхнем
// углу (основа - иконка xfce4-terminal, знак - из Android-клиента
// legacyproject).
func Test_Icon_Default(t *testing.T) {
	ic := iconFor("")
	require.NotNil(t, ic, "иконка по умолчанию должна быть")
	require.True(t, strings.HasSuffix(ic.Name(), ".svg"),
		"иконка - SVG (масштабируется без потерь), получено %q", ic.Name())
	data := string(ic.Content())
	require.True(t, strings.Contains(data, "<svg"), "это SVG")
	require.True(t, strings.Contains(data, "#211A16"),
		"чёрный экран (палитра legacyproject)")
	require.True(t, strings.Contains(data, "#FFFFFF"),
		"белая рамка и белое приглашение \"$_\"")
	// Рамка - внешний прямоугольник, приглашение - в ЛЕВОМ ВЕРХНЕМ углу
	// (основа - иконка xfce4-terminal), а не по центру.
	require.True(t, strings.Contains(data, `viewBox="0 0 108 108"`),
		"координатная сетка иконки")

	// SVG разбирается как XML: битый файл дал бы пустую иконку в WM.
	var doc struct {
		XMLName xml.Name `xml:"svg"`
	}
	require.NoError(t, xml.Unmarshal(ic.Content(), &doc))
	require.Equal(t, "svg", doc.XMLName.Local)
}

// Test_Icon_Custom - window.icon задан: берётся файл, иконка по умолчанию
// не подменяет пользовательскую; нечитаемый путь - откат на встроенную.
func Test_Icon_Custom(t *testing.T) {
	path := filepath.Join(t.TempDir(), "my.svg")
	const custom = `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"/>`
	require.NoError(t, os.WriteFile(path, []byte(custom), 0o600))

	ic := iconFor(path)
	require.NotNil(t, ic)
	require.Equal(t, "my.svg", ic.Name(), "взят файл из window.icon")
	require.Equal(t, custom, string(ic.Content()))

	bad := iconFor(filepath.Join(t.TempDir(), "nope.svg"))
	require.Equal(t, "cterm.svg", bad.Name(),
		"нет файла - встроенная иконка, а не пустая")
}

// Test_Icon_Embedded - встроенный SVG не пуст и не «заглушка»: файл
// icon.svg компилируется в бинарник (go:embed).
func Test_Icon_Embedded(t *testing.T) {
	require.True(t, len(defaultIconSVG) > 200,
		"icon.svg встроен целиком, получено %d байт", len(defaultIconSVG))
}

// Test_DeployIconInSync - иконка для меню приложений (deploy/cterm.svg)
// - КОПИЯ cmd/cterm/icon.svg, которая встраивается в бинарник. Расхождение
// означает, что забыли `make cterm-icon` (SPEC W13).
func Test_DeployIconInSync(t *testing.T) {
	if _, err := os.Stat("icon.svg"); err != nil {
		t.Skip("нет исходной иконки")
	}
	orig, err := os.ReadFile("icon.svg")
	require.NoError(t, err)
	deploy, err := os.ReadFile("../deploy/cterm.svg")
	if os.IsNotExist(err) {
		t.Skip("нет deploy/cterm.svg (не упаковочный контекст)")
	}
	require.NoError(t, err)
	require.Equal(t, string(orig), string(deploy),
		"deploy/cterm.svg устарел: выполните make cterm-icon")
}

// Test_AuxWindowsHaveIcon - регресс 2026.11.20: окна настроек и справки
// показывались на панели задач без иконки (или без знака «$_»), потому что
// иконка ставилась только главному окну. Теперь оба окна получают иконку
// приложения (Fyne SetIcon) и _NET_WM_ICON (applyIconToAux, Linux/X11).
//
// Тестовый драйвер Fyne SetIcon игнорирует, поэтому проверяем: окна
// открываются, иконка приложения доступна (defaultIcon), а applyIconToAux не
// блокирует вызывающего (ставит иконку в фоне, до 3 с).
func Test_AuxWindowsHaveIcon(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	st, w, _ := testSettingsApp(t)
	require.NotNil(t, defaultIcon(), "встроенная иконка есть")

	win := showSettingsWindow(st, w, nil)
	t.Cleanup(func() {
		if openSettings != nil {
			win.Close()
		}
		openSettings = nil
	})
	require.NotNil(t, win, "окно настроек открыто")

	hwin := showHelpWindow(st)
	t.Cleanup(func() {
		if openHelp != nil {
			openHelp.win.Close()
		}
		openHelp = nil
	})
	require.NotNil(t, hwin, "окно справки открыто")

	// applyIconToAux не блокирует (иконка ставится в фоне).
	done := make(chan struct{})
	go func() { applyIconToAux(win); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("applyIconToAux не должен блокировать")
	}
	applyIconToAux(nil) // nil - не паникует
}

// Test_Icon_WritesRepeatAfterSuccess - регресс баг 0161 («иконка cterm
// в панели задач без $_», XFCE4): Fyne пишет свою иконку окна в
// _NET_WM_ICON отложенно и на X11 пустым значением, поэтому одна удачная
// запись не гарантирует результат - расписание обязано пройти ЦЕЛИКОМ, в
// том числе после первого успеха (иначе поздняя пустая запись Fyne стирает
// иконку, и панель показывает заглушку).
func Test_Icon_WritesRepeatAfterSuccess(t *testing.T) {
	sched := []time.Duration{0, 10, 20, 30}
	calls := 0
	set := func() error { calls++; return nil }

	elapsed := time.Duration(0)
	base := time.Unix(0, 0)
	sleep := func(d time.Duration) { elapsed += d }
	now := func() time.Time { return base.Add(elapsed) }

	ok, lastErr := runIconWrites(sched, set, sleep, now)
	require.NoError(t, lastErr)
	require.Equal(t, len(sched), calls,
		"записи идут по всему расписанию, а не до первого успеха")
	require.Equal(t, len(sched), ok, "все записи удачны")
}

// Test_Icon_WritesKeepGoingAfterErrors - окно создаётся при Show: первые
// попытки могут не найти окно, но расписание продолжается и успешные записи
// восстанавливают иконку.
func Test_Icon_WritesKeepGoingAfterErrors(t *testing.T) {
	sched := []time.Duration{0, 10, 20, 30}
	calls := 0
	set := func() error {
		calls++
		if calls < 3 {
			return fyneterm.ErrNoWindow
		}
		return nil
	}
	elapsed := time.Duration(0)
	base := time.Unix(0, 0)
	sleep := func(d time.Duration) { elapsed += d }
	now := func() time.Time { return base.Add(elapsed) }

	ok, lastErr := runIconWrites(sched, set, sleep, now)
	require.NoError(t, lastErr, "последняя запись удачна")
	require.Equal(t, len(sched), calls, "ошибки не прерывают расписание")
	require.Equal(t, len(sched)-2, ok, "удачных записей - все после первых двух")
}

// EOF: "icon_test.go"
