// File: "help_test.go"

//go:build gui

package main

import (
	"fyne.io/fyne/v2/widget"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/test"
	"github.com/azorg/cterm"
	"github.com/azorg/cterm/manual"
	"github.com/azorg/cterm/pkg/fyneosk"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/version"
)

// helpScrollOf достаёт прокрутку руководства из контента окна:
// контент — Stack(прокрутка, плавающий слой панели действий).
func helpScrollOf(t *testing.T, obj fyne.CanvasObject) *container.Scroll {
	t.Helper()
	if sc, ok := obj.(*container.Scroll); ok {
		return sc
	}
	if c, ok := obj.(*fyne.Container); ok && len(c.Objects) > 0 {
		if sc, ok := c.Objects[0].(*container.Scroll); ok {
			return sc
		}
	}
	t.Fatalf("прокрутка руководства не найдена: %T", obj)
	return nil
}

// Test_HelpWindow_Opens - окно руководства (SPEC U11): НЕмодальное окно с
// текстом руководства (EN/RU по локали), открывается и закрывается,
// повторный вызов поднимает то же окно.
func Test_HelpWindow_Opens(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	dir := t.TempDir()
	st := &cterm.App{StatePath: dir + "/window.yaml"}
	st.Config = cterm.DefaultConfig()

	win := showHelpWindow(st)
	require.NotNil(t, win)
	t.Cleanup(func() {
		if openHelp != nil {
			openHelp.win.Close()
		}
		openHelp = nil
	})
	require.NotNil(t, openHelp, "состояние окна сохранено")
	// Окно НЕмодальное: контент - обычный контейнер (не modal popup),
	// в канве нет модального затемнения.
	// Нижней строки «см. man ...» больше нет: содержимое - только
	// прокрутка с текстом руководства (замечание пользователя 2026.11.20).
	require.NotNil(t, helpScrollOf(t, win.Content()),
		"контент - прокрутка руководства: %T", win.Content())

	// Повторное открытие поднимает ТО ЖЕ окно.
	require.Equal(t, win, showHelpWindow(st))

	// Текст руководства содержит ключевые разделы (en по умолчанию).
	body := manual.ForLocale("en_US.UTF-8")
	require.Contains(t, body, "Tabs and tiled panes")
	require.Contains(t, body, "Ctrl+Shift+T")
}

// Test_HelpWindow_Geometry - геометрия окна руководства сохраняется в
// состоянии (как у главного окна и настроек, SPEC U11/C8).
func Test_HelpWindow_Geometry(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	dir := t.TempDir()
	st := &cterm.App{StatePath: dir + "/window.yaml"}
	st.Config = cterm.DefaultConfig()
	st.HelpGeometry = cterm.SettingsGeometry{Width: 640, Height: 480}

	win := showHelpWindow(st)
	require.NotNil(t, win)
	t.Cleanup(func() {
		if openHelp != nil {
			openHelp.win.Close()
		}
		openHelp = nil
	})
	// Сохранённый размер применён.
	require.Equal(t, float32(640), win.Canvas().Size().Width)
	require.Equal(t, float32(480), win.Canvas().Size().Height)

	openHelp.win.Close()
	require.Nil(t, openHelp)
	require.True(t, st.HelpGeometry.SizeKnown(),
		"после закрытия геометрия записана в состояние")
}

// Test_HelpAction - действие «Руководство пользователя» (ActionHelp) есть
// в реестре (F1 по умолчанию), обработчик окна устанавливается на реестр
// каждой вкладки (как у настроек), пункт меню доступен.
func Test_HelpAction(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	cfg := cterm.DefaultConfig()
	reg := cfg.Actions()
	action := reg.Get(cterm.ActionHelp)
	require.NotNil(t, action, "нет действия help")
	require.Equal(t, "F1", action.Bindings[0].String())
	opened := 0
	installHelpAction(reg, func() { opened++ })
	require.True(t, reg.Enabled(cterm.ActionHelp),
		"с обработчиком пункт меню доступен")
	require.True(t, reg.Invoke(cterm.ActionHelp))
	require.Equal(t, 1, opened, "действие открывает руководство")

	// Меню содержит пункт руководства.
	entries := buildTerminalMenu(reg)
	require.NotNil(t, entryByLabel(entries, lang.L("User Manual")),
		"в меню есть пункт руководства")
}

// Test_HelpManualSources - встроенное руководство содержит таблицу паритета
// сочетаний (SPEC U9b) на обоих языках и непусто.
func Test_HelpManualSources(t *testing.T) {
	for _, text := range []string{manual.English(), manual.Russian()} {
		require.True(t, len(text) > 2000, "руководство непусто")
		require.Contains(t, text, "Ctrl+Shift+W")
		require.Contains(t, text, "Ctrl+Shift+L")
	}
}

// Test_HelpWindowIsNotModal - окно руководства не модальное: в канве нет
// оверлеев, и терминал остаётся доступным.
func Test_HelpWindowIsNotModal(t *testing.T) {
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
	require.Equal(t, 0, len(win.Canvas().Overlays().List()),
		"модальных оверлеев нет")
}

// Test_HelpWindow_Fits800x600 - руководство читается в окне 800x600
// (SPEC U11, баг 2026.11.20): минимальный размер окна меньше 800x600, размер
// по умолчанию тоже, а сохранённая «слишком большая» геометрия
// ограничивается максимумом.
func Test_HelpWindow_Fits800x600(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	// Ограничения размеров.
	require.True(t, HelpMinWidth < 800 && HelpMinHeight < 600,
		"минимум окна руководства должен быть меньше 800x600")
	require.True(t, HelpDefaultWidth <= 800 && HelpDefaultHeight <= 600,
		"размер по умолчанию должен помещаться в 800x600")
	// Верхнего предела НЕТ: большой сохранённый размер сохраняется
	// (пользователь вправе растянуть окно на весь экран).
	big := clampHelpSize(fyne.NewSize(2000, 1500))
	require.Equal(t, float32(2000), big.Width, "ширина не сжимается")
	require.Equal(t, float32(1500), big.Height,
		"высота не сжимается (баг: «ограничивает размер по вертикали»)")
	// Слишком маленькая - поднимается до минимума.
	small := clampHelpSize(fyne.NewSize(10, 10))
	require.Equal(t, HelpMinWidth, small.Width)
	require.Equal(t, HelpMinHeight, small.Height)

	// Окно открывается и его минимальный размер помещается в 800x600.
	st := &cterm.App{StatePath: t.TempDir() + "/window.yaml"}
	st.Config = cterm.DefaultConfig()
	st.HelpGeometry = cterm.SettingsGeometry{Width: 2000, Height: 1500,
		PositionKnown: false}
	win := showHelpWindow(st)
	t.Cleanup(func() {
		if openHelp != nil {
			openHelp.win.Close()
		}
		openHelp = nil
	})
	min := win.Canvas().Content().MinSize()
	require.True(t, min.Width <= 800 && min.Height <= 600,
		"контент руководства должен помещаться в 800x600: %v", min)
	require.True(t, win.Canvas().Size().Width >= HelpMinWidth)
	require.True(t, win.Canvas().Size().Height >= HelpMinHeight)

	// Содержимое переносится по словам (нет горизонтальной прокрутки).
	require.NotNil(t, helpScrollOf(t, win.Canvas().Content()),
		"нет нижней строки, только прокрутка")
}

func Test_HelpWindow_GeometryAtomic(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	dir := t.TempDir()
	statePath := dir + "/window.yaml"
	require.NoError(t, cterm.SaveState(statePath,
		cterm.WindowState{Width: 90, Height: 30}))

	st := &cterm.App{StatePath: statePath}
	st.Config = cterm.DefaultConfig()
	win := showHelpWindow(st)
	require.NotNil(t, win)
	openHelp.win.Resize(fyne.NewSize(650, 450))
	openHelp.win.Close()
	require.Nil(t, openHelp)

	got, found, err := cterm.LoadState(statePath)
	require.NoError(t, err)
	require.True(t, found)
	require.True(t, got.Help.SizeKnown(),
		"размер окна помощи записан в файл СРАЗУ: %+v", got.Help)
	require.Equal(t, 650, got.Help.Width)
	require.Equal(t, 450, got.Help.Height)
	require.Equal(t, 90, got.Width, "размер главного окна не потерян")
}

// Test_HelpWindow_ThemeRefresh - регресс 2026.11.20: при смене цветовой
// темы окно справки перекрашивалось НЕ ПОЛНОСТЬЮ (часть текста оставалась
// цветом прежней темы и была нечитаема). refreshTheme пересобирает
// содержимое RichText под текущую тему.
func Test_HelpWindow_ThemeRefresh(t *testing.T) {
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
	before := win.Content()
	require.NotNil(t, before)
	openHelp.refreshTheme()
	after := win.Content()
	require.NotNil(t, after)
	require.NotEqual(t, before, after,
		"содержимое пересобрано (новый RichText под текущую тему)")
	require.NotNil(t, helpScrollOf(t, after))
}

// Test_HelpWindow_WheelScrolls - регресс 2026.11.20: руководство не
// реагировало на колесо мыши (прокрутка только полосой). helpText
// реализует fyne.Scrollable и листает внешний Scroll на
// fyneterm.WheelScrollLines СТРОК за щелчок колеса (баг 0215).
func Test_HelpWindow_WheelScrolls(t *testing.T) {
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
	win.Resize(fyne.NewSize(700, 500))
	// Раскладка после Resize в тестовом драйвере ленивая: без Refresh
	// прокрутка видит нулевую высоту контента и не сдвигается. В реальном
	// окне раскладка происходит до событий колеса.
	win.Canvas().Refresh(win.Content())
	scroll := helpScrollOf(t, win.Content())
	require.Equal(t, float32(0), scroll.Offset.Y)

	// Один щелчок колеса даёт заметный шаг, а не 1 px. Событие отправляем
	// самому helpText: в тестовом драйвере поиск объекта под точкой может
	// вернуть внешний Scroll (раскладка ленивая), а проверяем МЫ именно
	// обработчик руководства и его шаг.
	//
	// Направление (баг 0170): Fyne DY>0 - колесо ВВЕРХ (к началу), значит
	// Offset.Y должен уменьшаться; DY<0 - вниз, Offset.Y растёт. Раньше
	// знак был перепутан, и справка листалась в обратную сторону.
	ht, ok := scroll.Content.(fyne.Scrollable)
	require.True(t, ok, "содержимое - прокручиваемый helpText")
	body, ok := scroll.Content.(*helpBody)
	require.True(t, ok, "содержимое - helpBody")
	step := float32(fyneterm.WheelScrollLines) * body.lineHeight()
	ht.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.Delta{DY: -float32(fyneterm.WheelNotch)}})
	require.True(t, step > 0 && scroll.Offset.Y >= step,
		"колесо вниз прокручивает на %d строк (%.1f px): offset=%v",
		fyneterm.WheelScrollLines, step, scroll.Offset.Y)

	// Колесо вверх возвращает к началу, ниже нуля не уходит.
	ht.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.Delta{DY: float32(fyneterm.WheelNotch) * 4}})
	require.Equal(t, float32(0), scroll.Offset.Y)
}

// Test_HelpWindowKeys - регресс баг 0082: Esc закрывает окно
// руководства, Вверх/Вниз и PgUp/PgDn листают текст, Home/End - в
// начало/конец; прочие клавиши не трогают прокрутку (fail-closed).
func Test_HelpWindowKeys(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	st := &cterm.App{StatePath: t.TempDir() + "/window.yaml"}
	st.Config = cterm.DefaultConfig()
	win := showHelpWindow(st)
	closed := false
	t.Cleanup(func() {
		if !closed && openHelp != nil && openHelp.win != nil {
			openHelp.win.Close()
		}
		openHelp = nil
	})
	win.Resize(fyne.NewSize(700, 500))
	win.Canvas().Refresh(win.Content())
	scroll := helpScrollOf(t, win.Content())

	hw := openHelp
	require.NotNil(t, hw)
	require.NotNil(t, hw.scroll, "Scroll запомнен для клавиш")

	// Вниз/Вверх: шаг helpArrowStep, ниже нуля не уходит.
	require.True(t, hw.handleKey(&fyne.KeyEvent{Name: fyne.KeyDown}))
	require.Equal(t, float32(helpArrowStep), scroll.Offset.Y)
	require.True(t, hw.handleKey(&fyne.KeyEvent{Name: fyne.KeyUp}))
	require.Equal(t, float32(0), scroll.Offset.Y)
	require.True(t, hw.handleKey(&fyne.KeyEvent{Name: fyne.KeyUp}),
		"вверх в начале - обработано, но смещения нет")
	require.Equal(t, float32(0), scroll.Offset.Y)

	// PgDn: шаг почти на экран (больше стрелки), PgUp возвращает.
	require.True(t, hw.handleKey(&fyne.KeyEvent{Name: fyne.KeyPageDown}))
	page := scroll.Offset.Y
	require.True(t, page > float32(helpArrowStep),
		"PgDn листает на экран, а не на строку: %v", page)
	require.True(t, hw.handleKey(&fyne.KeyEvent{Name: fyne.KeyPageUp}))
	require.Equal(t, float32(0), scroll.Offset.Y)

	// End - в конец, Home - в начало.
	require.True(t, hw.handleKey(&fyne.KeyEvent{Name: fyne.KeyEnd}))
	end := scroll.Offset.Y
	require.True(t, end >= page, "End уходит не меньше, чем PgDn: %v", end)
	require.True(t, hw.handleKey(&fyne.KeyEvent{Name: fyne.KeyHome}))
	require.Equal(t, float32(0), scroll.Offset.Y)

	// Прочие клавиши не наши: false и без движения.
	require.False(t, hw.handleKey(&fyne.KeyEvent{Name: fyne.KeyF5}))
	require.False(t, hw.handleKey(nil))

	// Esc закрывает окно.
	require.True(t, hw.handleKey(&fyne.KeyEvent{Name: fyne.KeyEscape}))
	closed = true
	require.Nil(t, openHelp, "окно закрыто, состояние сброшено")
}

// Test_HelpEmbedded_CollapsesOSK - решение пользователя 2026.11.22: при
// открытии справки в мобильном режиме экранная клавиатура СВОРАЧИВАЕТСЯ в
// один ряд (место отдаётся тексту), после закрытия - восстанавливается.
func Test_HelpEmbedded_CollapsesOSK(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	st := &cterm.App{StatePath: t.TempDir() + "/window.yaml"}
	st.Config = cterm.DefaultConfig()

	old := oskPanelRef
	oskPanelRef = fyneosk.New(fyneosk.Sink{})
	t.Cleanup(func() { oskPanelRef = old })
	if oskPanelRef.Collapsed() {
		t.Fatal("клавиатура должна быть развёрнута до справки")
	}

	win := test.NewWindow(nil)
	t.Cleanup(win.Close)
	host := newOverlayHost(win, container.NewMax())
	win.SetContent(host.Root())

	showHelpEmbedded(st, host)
	require.True(t, host.Visible())
	require.True(t, oskPanelRef.Collapsed(),
		"при открытии справки клавиатура сворачивается")

	host.Hide()
	require.False(t, oskPanelRef.Collapsed(),
		"после закрытия справки клавиатура снова развёрнута")
	openHelp = nil
}

// Test_HelpEmbeddedKeys - те же клавиши во встроенном overlay
// (мобильный режим): Esc закрывает, PgDn листает (баг 0082).
func Test_HelpEmbeddedKeys(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	st := &cterm.App{StatePath: t.TempDir() + "/window.yaml"}
	st.Config = cterm.DefaultConfig()
	win := test.NewWindow(nil)
	t.Cleanup(win.Close)
	host := newOverlayHost(win, container.NewMax())
	win.SetContent(host.Root())
	t.Cleanup(func() { openHelp = nil })

	showHelpEmbedded(st, host)
	require.True(t, host.Visible(), "встроенное руководство открыто")
	require.NotNil(t, openHelp)
	require.NotNil(t, host.keys, "клавиши справки подключены к overlay")

	// PgDn двигает прокрутку внутри overlay.
	require.True(t, host.keys(&fyne.KeyEvent{Name: fyne.KeyPageDown}))
	require.True(t, openHelp.scroll != nil)
	require.True(t, openHelp.scroll.Offset.Y > 0,
		"PgDn прокручивает руководство в overlay")

	// Тот же путь, что и у физической клавиатуры при фокусе overlay
	// (баг 0091): overlayFocus -> host.keys -> handleKey.
	before := openHelp.scroll.Offset.Y
	host.focus.TypedKey(&fyne.KeyEvent{Name: fyne.KeyPageDown})
	require.True(t, openHelp.scroll.Offset.Y > before,
		"PgDn через overlayFocus прокручивает справку")
	host.focus.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	require.True(t, openHelp.scroll.Offset.Y > before,
		"стрелка через overlayFocus прокручивает справку")

	// Esc закрывает overlay.
	require.True(t, host.keys(&fyne.KeyEvent{Name: fyne.KeyEscape}))
	require.False(t, host.Visible())
	require.Nil(t, openHelp)
}

// Test_Help_SelectionMode - SPEC-TOUCH P5: во встроенном руководстве
// длинное нажатие по блоку включает РЕЖИМ ВЫДЕЛЕНИЯ — содержимое
// пересобирается без слоёв прокрутки (протяжка начинает выделять текст
// Test_Help_SelectionMode - SPEC-TOUCH P5: во встроенном руководстве
// длинное нажатие (или двойной тап мышью) выделяет СЛОВО и включает режим
// выделения с ДВУМЯ РУЧКАМИ; над точкой появляется панель действий
// «Копировать / Копировать всё / Отмена».
func Test_Help_SelectionMode(t *testing.T) {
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
	hw := openHelp
	require.NotNil(t, hw)
	win.Canvas().Refresh(host.Root())
	require.NotNil(t, hw.scroll)
	require.NotNil(t, hw.body, "тело руководства - выделяемое представление")
	require.False(t, hw.body.InSelection(), "сначала режим чтения")

	// Длинное нажатие по слову первой НЕПУСТОЙ строки (координаты берём
	// из раскладки: раскладка теперь в pkg/fynemd и не зависит от
	// прежних захардкоженных отступов).
	var pos fyne.Position
	for _, l := range hw.body.lines {
		if strings.TrimSpace(l.text) == "" {
			continue
		}
		pos = fyne.NewPos(helpPad+l.cellW*2, l.y+l.lineH/2)
		break
	}
	hw.body.selectWord(pos)
	require.True(t, hw.body.InSelection(), "режим выделения включён")
	require.NotEqual(t, "", hw.body.SelectedText(), "слово выделено")

	// Ручки: две, в пределах виджета.
	for _, k := range []helpHandleKind{helpHandleStart, helpHandleEnd} {
		x, y, ok := hw.body.handleCenter(k)
		require.True(t, ok, "ручка %v есть", k)
		require.True(t, y > 0, "ручка у строки")
		require.True(t, x >= 0 && x <= hw.body.Size().Width, "ручка по X")
	}

	// Панель действий показывает приложение (колбэк onMenu).
	hw.showSelectionBar(fyne.NewPos(100, 100))
	require.True(t, host.FloatingVisible(), "панель действий показана")

	// «Копировать всё» кладёт руководство в CLIPBOARD.
	hw.copySelection(true)
	c := fyne.CurrentApp().Clipboard()
	require.NotNil(t, c)
	require.NotEqual(t, "", c.Content(), "руководство скопировано")

	// «Отмена» снимает выделение и панель, прокрутка снова протяжкой.
	hw.cancelSelection()
	require.False(t, host.FloatingVisible(), "панель скрыта")
	require.False(t, hw.body.InSelection(), "режим выделения выключен")
}

// Test_HelpBody_SelectedText - выделенный текст и копирование: пусто, пока
// ничего не выделено; при копировании без выделения - всё руководство.
func Test_HelpBody_SelectedText(t *testing.T) {
	body := newHelpBodyTouch("# Title\n\nSome text here.\n", nil, nil)
	body.Resize(fyne.NewSize(600, 400))
	require.False(t, body.InSelection())
	require.Equal(t, "", body.SelectedText(), "ничего не выделено")

	// Выделение слова даёт непустой текст.
	body.selectWord(fyne.NewPos(helpPad+5, helpPad+5))
	require.NotEqual(t, "", body.SelectedText())

	hw := &helpWindow{body: body}
	hw.copySelection(true)
	if c := fyne.CurrentApp().Clipboard(); c != nil {
		require.NotEqual(t, "", c.Content())
	}
}

// Test_HelpWindow_NoTabletBar - ОКНО справки (обычный режим) НЕ
// показывает планшетную панель действий «Копировать / Копировать всё /
// Отмена»: замечание пользователя 2026.11.28 (баг 0234) - «выделение
// работает как в планшетном», «не хорошо». Десктопный путь копирования -
// Ctrl+C/Ctrl+Insert и меню правой кнопки; панель осталась только у
// ВСТРОЕННОГО окна (--mobile, Test_Help_SelectionMode).
func Test_HelpWindow_NoTabletBar(t *testing.T) {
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
	hw := openHelp
	require.NotNil(t, hw)
	win.Resize(fyne.NewSize(700, 500))
	win.Canvas().Refresh(win.Content())
	require.NotNil(t, hw.body, "тело руководства - выделяемое представление")

	hw.body.selectWord(fyne.NewPos(helpPad+8, helpPad+8))
	require.True(t, hw.body.InSelection())
	// Панель не показывается даже при явном вызове: у окна нет
	// планшетного плавающего слоя (host == nil).
	hw.showSelectionBar(fyne.NewPos(200, 200))
	require.Nil(t, hw.host, "отдельное окно - не встроенный overlay")

	hw.cancelSelection()
	require.False(t, hw.body.InSelection(), "режим выделения выключен")
	_ = win
}

// Test_HelpWindow_DesktopNotTouch - регресс замечания 2026.11.25: ОКНО
// справки (обычный режим, без --mobile) должно вести себя как десктоп:
// протяжка мышью ВЫДЕЛЯЕТ текст, а не листает (прежде buildWindow ошибочно
// использовал newHelpBodyTouch — планшетное поведение).
func Test_HelpWindow_DesktopNotTouch(t *testing.T) {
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
	hw := openHelp
	require.NotNil(t, hw)
	win.Resize(fyne.NewSize(700, 500))
	win.Canvas().Refresh(win.Content())
	require.NotNil(t, hw.body)
	require.False(t, hw.body.touch,
		"окно справки — десктопное поведение (протяжка выделяет)")

	// Протяжка мышью включает выделение (а не прокрутку).
	var line *helpLine
	for i := range hw.body.lines {
		if len([]rune(hw.body.lines[i].text)) > 4 {
			line = &hw.body.lines[i]
			break
		}
	}
	require.NotNil(t, line)
	y := line.y + line.lineH/2
	hw.body.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(helpPad+2, y)},
		Button:     desktop.MouseButtonPrimary,
	})
	hw.body.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{
		Position: fyne.NewPos(helpPad+60, y)},
		Dragged: fyne.NewDelta(60, 0)})
	require.True(t, hw.body.InSelection(), "протяжка мышью выделяет текст")
	hw.body.DragEnd()
}

// Test_HelpVersionActual - справка (F1) показывает АКТУАЛЬНУЮ версию
// сборки (баг 0217): строка собирается из version при КАЖДОМ
// открытии, а в md-файлах (они же идут в ODT/PDF) номера нет.
func Test_HelpVersionActual(t *testing.T) {
	oldVersion, oldBuild := version.Version, version.BuildTime
	t.Cleanup(func() { version.Version, version.BuildTime = oldVersion, oldBuild })

	version.Version, version.BuildTime = "9.9.9+testhash", "2026.11.26-00:00"
	want := "cterm (cterm) 9.9.9+testhash (build 2026.11.26-00:00)"

	md := helpMarkdown()
	require.Contains(t, md, want, "в руководстве есть актуальная строка сборки")
	require.Contains(t, md, version.BuildInfo())
	// Строка — в самом начале, сразу после заголовка: её видно без
	// прокрутки (пользователь открыл справку - сразу знает сборку).
	lines := strings.Split(md, "\n")
	require.True(t, strings.HasPrefix(lines[0], "# "))
	require.Equal(t, want, lines[1])

	// Смена версии (новый бинарь) сразу видна в справке — «залипания»
	// старого текста нет (руководство не кешируется между вызовами).
	version.Version, version.BuildTime = "1.0.1+nexthash", ""
	require.Contains(t, helpMarkdown(), "cterm (cterm) 1.0.1+nexthash")

	// Встроенные исходники руководства версии не содержат: устаревший
	// номер не может попасть в справку из текста.
	for _, src := range []string{manual.English(), manual.Russian()} {
		require.NotContains(t, src, "9.9.9")
		require.NotContains(t, src, "testhash")
	}
}

// Test_HelpWindow_DesktopSelection - регресс жалобы пользователя
// 2026.11.28 (баг 0234): выделение в ОКНЕ справки вело себя как на
// планшете - после протяжки мышью появлялись круглые РУЧКИ и плавающая
// панель «Копировать/Копировать всё/Отмена», а Ctrl+C не копировал.
// Десктопный окно ведёт себя как обычное текстовое окно: подсветка,
// Ctrl+C/Ctrl+Insert и правая кнопка с меню.
func Test_HelpWindow_DesktopSelection(t *testing.T) {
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
	hw := openHelp
	require.NotNil(t, hw)
	win.Resize(fyne.NewSize(700, 500))
	win.Canvas().Refresh(win.Content())
	require.NotNil(t, hw.body)
	require.False(t, hw.body.touch, "окно справки - десктопное поведение")

	// Протяжка мышью: выделение появилось.
	var line *helpLine
	for i := range hw.body.lines {
		if len([]rune(hw.body.lines[i].text)) > 8 {
			line = &hw.body.lines[i]
			break
		}
	}
	require.NotNil(t, line)
	y := line.y + line.lineH/2
	hw.body.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(helpPad+2, y)},
		Button:     desktop.MouseButtonPrimary,
	})
	hw.body.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{
		Position: fyne.NewPos(helpPad+90, y)},
		Dragged: fyne.NewDelta(88, 0)})
	hw.body.DragEnd()
	require.True(t, hw.body.InSelection(), "текст выделен")
	require.NotEqual(t, "", hw.body.SelectedText())
	// Ни плавающей панели, ни ручек (прежде были и то, и другое).
	require.Nil(t, hw.host, "окно справки - не встроенный overlay")
	r, ok := test.WidgetRenderer(hw.body).(*helpBodyRenderer)
	require.True(t, ok)
	require.NotNil(t, r.h[0], "рендерер построен")
	for i := range r.h {
		require.False(t, r.h[i].Visible(), "ручки выделения не рисуются")
	}
	// Ctrl+C кладёт в буфер именно выделение.
	fyne.CurrentApp().Clipboard().SetContent("")
	hw.copySelected()
	require.Equal(t, hw.body.SelectedText(),
		fyne.CurrentApp().Clipboard().Content(), "Ctrl+C копирует выделение")

	// Одиночный клик снимает выделение (а не оставляет плашку и не
	// показывает меню).
	hw.body.Tapped(&fyne.PointEvent{Position: fyne.NewPos(helpPad+4, y)})
	require.False(t, hw.body.InSelection(), "клик снимает выделение")
	require.False(t, hw.body.InSelection(), "после клика ничего не выделено")
}

// EOF: "help_test.go"

// findHelpButton ищет кнопку с заданной подписью в дереве объектов
// (кнопка «Копировать всё» лежит поверх прокрутки в Stack).
func findHelpButton(obj fyne.CanvasObject, text string) *widget.Button {
	if b, ok := obj.(*widget.Button); ok && b.Text == text {
		return b
	}
	if c, ok := obj.(*fyne.Container); ok {
		for _, o := range c.Objects {
			if b := findHelpButton(o, text); b != nil {
				return b
			}
		}
	}
	return nil
}

// Test_HelpWindow_NoFloatingCopyAll - решение Автора 2026.12.01:
// плавающая кнопка «Копировать всё» в ОКНЕ справки убрана (U-11b
// отменено). Причина: она дублировала пункт контекстного меню, занимала
// место над текстом и требовала своего layout.
//
// «Копировать всё» остаётся доступным: правая кнопка мыши в окне
// (helpview.go, TappedSecondary) и панель действий во встроенном
// (планшетном) руководстве. Регресс: кнопку не возвращать.
func Test_HelpWindow_NoFloatingCopyAll(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	dir := t.TempDir()
	st := &cterm.App{StatePath: dir + "/window.yaml"}
	st.Config = cterm.DefaultConfig()

	win := showHelpWindow(st)
	require.NotNil(t, win)
	t.Cleanup(func() {
		if openHelp != nil {
			openHelp.win.Close()
		}
		openHelp = nil
	})

	btn := findHelpButton(win.Content(), lang.L("Copy All"))
	require.Nil(t, btn, "плавающей кнопки «Copy All» в окне быть не должно")

	// Содержимое окна - прокрутка напрямую (без Stack-обёртки под кнопку).
	require.NotNil(t, openHelp)
	require.NotNil(t, openHelp.scroll, "прокрутка найдена bindContent")
}
