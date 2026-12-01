// File: "touchscroll_test.go"

//go:build gui

package main

/*
Протяжка пальцем/ЛКМ в мобильном представлении (SPEC-MOBILE M11a, U-95).

Регресс: в режиме --mobile перетаскивание листает справку, настройки и
историю терминала - как в Termux на Android. На десктопе поведение
прежнее (протяжка по тексту - выделение).

Проверяется ПУТЬ СОБЫТИЙ ДРАЙВЕРА (test.Drag ищет самый глубокий
fyne.Draggable, как настоящий драйвер), а не прямые вызовы методов.
*/

import (
	"testing"

	"github.com/azorg/cterm"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/fynetouch"
	"github.com/azorg/cterm/pkg/testify/require"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// Test_WidgetConfig_TouchScroll - мобильное представление включает
// протяжку-прокрутку историю, обычный запуск - нет (fail-closed: на
// десктопе протяжка остаётся выделением текста).
func Test_WidgetConfig_TouchScroll(t *testing.T) {
	_, w, _ := testSettingsApp(t)

	cfg := cterm.DefaultConfig()
	require.False(t, cfg.WidgetConfig(w.Terminal()).TouchScroll,
		"на десктопе протяжка - выделение")

	cfg.Mobile = true
	require.True(t, cfg.WidgetConfig(w.Terminal()).TouchScroll,
		"в --mobile протяжка листает историю")

	// --mobile-fullscreen - тоже мобильное представление.
	cfg.Mobile = false
	cfg.MobileFullScreen = true
	require.False(t, cfg.WidgetConfig(w.Terminal()).TouchScroll,
		"флаг --mobile-fullscreen сам по себе режим не включает")
}

// Test_WidgetConfig_DragToWheel - план 0063 P2/P3: в мобильном режиме
// включается drag→wheel и alternate scroll (по умолчанию), ключи
// terminal.drag-to-wheel / terminal.alternate-scroll работают.
func Test_WidgetConfig_DragToWheel(t *testing.T) {
	_, w, _ := testSettingsApp(t)
	cfg := cterm.DefaultConfig()

	require.False(t, cfg.WidgetConfig(w.Terminal()).DragToWheel,
		"на десктопе auto = выкл (паритет xterm: motion)")
	require.False(t, cfg.WidgetConfig(w.Terminal()).AlternateScrollOff,
		"alternate scroll по умолчанию включён")

	cfg.Mobile = true
	require.True(t, cfg.WidgetConfig(w.Terminal()).DragToWheel,
		"в --mobile auto = вкл (Termux-подобно)")

	cfg.Terminal.DragToWheel = "off"
	require.False(t, cfg.WidgetConfig(w.Terminal()).DragToWheel,
		"off выключает и в мобильном")

	off := false
	cfg.Terminal.AlternateScroll = &off
	require.True(t, cfg.WidgetConfig(w.Terminal()).AlternateScrollOff,
		"alternate-scroll: false выключает стрелки")
}

// Test_HelpEmbedded_TouchScroll - протяжка по тексту руководства во
// встроенном окне ЛИСТАЕТ его, а не выделяет текст: поверх блоков лежит
// слой fynetouch.Layer, а тапы (двойной - слово) до текста доходят.
func Test_HelpEmbedded_TouchScroll(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	st := &cterm.App{StatePath: t.TempDir() + "/window.yaml"}
	st.Config = cterm.DefaultConfig()

	win := test.NewWindow(nil)
	t.Cleanup(win.Close)
	host := newOverlayHost(win, container.NewMax())
	win.SetContent(host.Root())
	win.Resize(fyne.NewSize(700, 500))
	t.Cleanup(func() { openHelp = nil })

	showHelpEmbedded(st, host)
	require.True(t, host.Visible())
	require.NotNil(t, openHelp)
	require.NotNil(t, openHelp.scroll, "клавиши листания нашли Scroll")

	// Содержимое встроенного окна - Pane с протяжкой (обёртка Scroll).
	pane, ok := openHelp.content().(*fynetouch.Pane)
	require.True(t, ok, "в overlay справка в прокрутке с протяжкой")
	require.NotNil(t, pane.Scroll())

	// Раскладка в test-драйвере ленивая: без Refresh прокрутка видит
	// нулевую высоту содержимого и не двигается.
	win.Canvas().Refresh(host.Root())
	require.True(t, openHelp.scroll.Content.MinSize().Height >
		openHelp.scroll.Size().Height, "руководство выше окна")

	// Жест в области текста руководства.
	before := openHelp.scroll.Offset.Y
	test.Drag(win.Canvas(), fyne.NewPos(300, 300), 0, -80)
	require.True(t, openHelp.scroll.Offset.Y > before,
		"протяжка листает руководство: %v -> %v",
		before, openHelp.scroll.Offset.Y)
}

// Test_HelpWindow_DesktopKeepsSelection - обычное (отдельное) окно
// руководства не меняется: там протяжка по тексту остаётся выделением
// (в содержимом нет слоя прокрутки).
func Test_HelpWindow_DesktopKeepsSelection(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	st := &cterm.App{StatePath: t.TempDir() + "/window.yaml"}
	st.Config = cterm.DefaultConfig()
	win := showHelpWindow(st)
	t.Cleanup(func() {
		if openHelp != nil {
			openHelp.win.Close()
		}
		openHelp = nil
	})
	obj := win.Content()
	_, isPane := obj.(*fynetouch.Pane)
	require.False(t, isPane, "в отдельном окне Pane не нужен")
	// Контент окна — прокрутка (плавающего слоя планшетной панели
	// действий в окне нет, баг 0234), внутри — выделяемое представление.
	// С 2026.12.01 (U-11b) прокрутка лежит в Stack первым объектом, поверх
	// неё — кнопка «Copy All»: проверяем саму прокрутку.
	scroll := fynetouch.ScrollOf(obj)
	if scroll == nil {
		c, ok := obj.(*fyne.Container)
		require.True(t, ok, "контент окна - Stack(прокрутка, Copy All)")
		require.True(t, len(c.Objects) > 0, "в Stack есть объекты")
		scroll = fynetouch.ScrollOf(c.Objects[0])
	}
	require.NotNil(t, scroll, "контент окна - прокрутка")
	require.NotNil(t, scroll.Content)
}

// Test_SettingsEmbedded_TouchScroll - протяжка листает мобильный список
// настроек (элементы управления внутри - ползунки/поля - сохраняют
// приоритет: они драгируются сами).
func Test_SettingsEmbedded_TouchScroll(t *testing.T) {
	st, w, _ := testSettingsApp(t)
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := app.NewWindow("mobile")
	t.Cleanup(func() {
		win.Close()
		openSettings = nil
	})
	host := newOverlayHost(win, widget.NewLabel("terminal"))
	win.SetContent(host.Root())
	win.Resize(fyne.NewSize(600, 300))

	showSettingsEmbedded(st, w, nil, host)
	sw := openSettings
	require.NotNil(t, sw)
	require.NotNil(t, sw.body)
	win.Canvas().Refresh(host.Root())
	require.True(t, sw.body.Content.MinSize().Height > sw.body.Size().Height,
		"форма выше окна - есть что прокручивать")
	require.Equal(t, float32(0), sw.body.Offset.Y)

	// Жест в левой части списка (там подписи и заголовки секций, а не
	// ползунки): Fyne отдаёт перетаскивание fynetouch.Pane.
	test.Drag(win.Canvas(), fyne.NewPos(40, 120), 0, -60)
	require.True(t, sw.body.Offset.Y > 0,
		"протяжка листает список настроек: %v", sw.body.Offset.Y)

	// Назад к началу - тем же жестом в обратную сторону.
	test.Drag(win.Canvas(), fyne.NewPos(40, 120), 0, 1000)
	require.Equal(t, float32(0), sw.body.Offset.Y,
		"протяжка вниз возвращает к началу")
}

// Test_ToolbarPos - SPEC-TOUCH T5.1/T5.8: панель выделения ставится НАД
// выделением (не закрывает строку и ручки), при нехватке места сверху —
// под строкой, и всегда в пределах окна.
func Test_ToolbarPos(t *testing.T) {
	size := fyne.NewSize(400, 300)
	bar := fyne.NewSize(300, 44)

	// Место сверху есть: панель выше точки.
	x, y := toolbarPos(size, fyne.NewPos(100, 200), bar, 19)
	require.True(t, y+bar.Height <= 200, "панель выше точки: y=%.0f", y)
	require.True(t, x >= 0)

	// Точка у верха: панель уходит ПОД строку (ниже ручек).
	_, y = toolbarPos(size, fyne.NewPos(10, 4), bar, 20)
	require.True(t, y >= 4+2.5*20, "под строкой при нехватке места: y=%.0f", y)

	// Края окна не превышаются.
	x, y = toolbarPos(size, fyne.NewPos(395, 250), bar, 19)
	require.True(t, x+bar.Width <= 400, "не за правым краем: x=%.0f", x)
	require.True(t, y+bar.Height <= 300, "не за нижним краем: y=%.0f", y)

	// Нулевая высота строки не ломает расчёт.
	_, y = toolbarPos(size, fyne.NewPos(10, 4), bar, 0)
	require.True(t, y >= 0)
}

// Test_TouchToolbar_NotOverlay - регресс баг 2026.11.25: панель выделения
// НЕ overlay Fyne (PopUp перехватывает все события, и ручки нельзя тянуть).
// Панель — обычный объект содержимого: 4 кнопки, скрывается по dismiss.
func Test_TouchToolbar_NotOverlay(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	win := test.NewWindow(nil)
	t.Cleanup(win.Close)
	win.Resize(fyne.NewSize(400, 300))
	host := newOverlayHost(win, widget.NewLabel("terminal"))
	win.SetContent(host.Root())
	win.Canvas().Refresh(host.Root())

	reg := fyneterm.NewRegistry()
	called := 0
	reg.Add(&fyneterm.Action{ID: fyneterm.ActionCopy,
		Label: fyneterm.ActionLabel("Copy"), Category: fyneterm.CategoryEdit,
		Handler: func() { called++ }})
	reg.Add(&fyneterm.Action{ID: fyneterm.ActionPaste,
		Label: fyneterm.ActionLabel("Paste"), Category: fyneterm.CategoryEdit,
		Handler: func() {}})
	reg.Add(&fyneterm.Action{ID: fyneterm.ActionSelectAll,
		Label: fyneterm.ActionLabel("Select All"), Category: fyneterm.CategoryEdit,
		Handler: func() {}})

	cancelled := false
	bar := showTouchToolbar(host, nil, reg, fyne.NewPos(100, 150),
		func() { cancelled = true })
	require.NotNil(t, bar)
	require.True(t, host.FloatingVisible(), "панель показана в содержимом")
	require.Equal(t, 4, len(bar.Objects), "четыре кнопки в один ряд")
	// Панель не является overlay: в стеке overlay её нет (Fyne-оверлеев
	// окно не создавало).
	require.Nil(t, win.Canvas().Overlays().Top(), "панель не overlay")

	// «Копировать» работает и закрывает панель.
	for _, o := range bar.Objects {
		btn, ok := o.(*widget.Button)
		if !ok || btn.Text != lang.L("Copy") {
			continue
		}
		btn.OnTapped()
	}
	require.Equal(t, 1, called, "копирование вызвано")
	require.True(t, cancelled, "dismiss вызван")
	require.False(t, host.FloatingVisible(), "панель скрыта")

	// Без реестра панели нет (fail-closed).
	require.Nil(t, buildTouchToolbar(nil, nil))
}

// Test_TouchSelectionMenu_Compact - SPEC-TOUCH T5: состав панели
// выделения пальцем — «Копировать / Вставить / Выделить всё / Отмена»;
// пункты ведут в реестр действий, «Вырезать» отсутствует осознанно
// (вывод программы не редактируется, T5.6).
func Test_TouchSelectionMenu_Compact(t *testing.T) {
	reg := fyneterm.NewRegistry()
	called := 0
	reg.Add(&fyneterm.Action{ID: fyneterm.ActionCopy,
		Label: fyneterm.ActionLabel("Copy"), Category: fyneterm.CategoryEdit,
		Handler: func() { called++ }})
	reg.Add(&fyneterm.Action{ID: fyneterm.ActionPaste,
		Label: fyneterm.ActionLabel("Paste"), Category: fyneterm.CategoryEdit,
		Handler: func() {}})
	reg.Add(&fyneterm.Action{ID: fyneterm.ActionSelectAll,
		Label: fyneterm.ActionLabel("Select All"), Category: fyneterm.CategoryEdit,
		Handler: func() {}})

	cancelled := false
	entries := touchSelectionEntries(reg, func() { cancelled = true })
	var labels []string
	for _, e := range entries {
		if !e.Separator {
			labels = append(labels, e.Label)
		}
	}
	require.Equal(t, []string{lang.L("Copy"), lang.L("Paste"),
		lang.L("Select All"), lang.L("Cancel")}, labels,
		"состав панели выделения")
	for _, e := range entries {
		if e.Action == nil {
			continue
		}
		if e.Label == lang.L("Copy") || e.Label == lang.L("Cancel") {
			e.Action()
		}
	}
	require.Equal(t, 1, called, "копирование вызвано через реестр")
	require.True(t, cancelled, "отмена вызвана")

	// Без реестра пунктов нет (fail-closed), паники нет.
	require.Nil(t, touchSelectionEntries(nil, nil))
}

// EOF: "touchscroll_test.go"
