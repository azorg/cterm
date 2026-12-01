// File: "help.go"

//go:build gui

/*
Окно встроенного руководства пользователя (SPEC U11).

Открывается клавишей F1 (привязка `help` в keybindings) и пунктом меню
«Руководство пользователя». Окно НЕмодальное: с терминалом можно работать
одновременно (читать документацию и вводить команды).

Содержимое - руководство в markdown, встроенное в бинарь
(manual, go:embed): русский или английский по локали, по умолчанию
АНГЛИЙСКИЙ. Те же исходники используются для сборки ODT/PDF - текст живёт в
одном месте.

Размер и позиция окна запоминаются в файле состояния так же, как у главного
окна и окна настроек (state.save-size/save-position; «Сбросить состояние
окна» очищает).
*/
package main

import (
	"fmt"
	"math"

	"github.com/azorg/cterm"
	"github.com/azorg/cterm/manual"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/fynetouch"
	"github.com/azorg/cterm/pkg/version"
	"github.com/azorg/xlog"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/widget"
)

// Размеры окна руководства (SPEC U11): руководство должно читаться в окне
// 800x600, поэтому и минимум, и максимум - в этих пределах.
const (
	// HelpMinWidth/HelpMinHeight - минимальный размер окна руководства.
	HelpMinWidth  float32 = 360
	HelpMinHeight float32 = 240
	// HelpDefaultWidth/HelpDefaultHeight - размер по умолчанию.
	HelpDefaultWidth  float32 = 740
	HelpDefaultHeight float32 = 520
)

// ОГРАНИЧЕНИЯ СВЕРХУ НЕТ: пользователь вправе растянуть окно руководства
// на весь экран (замечание пользователя 2026.11.20: «что-то ограничивает
// размер по вертикали» - раньше здесь был HelpMaxHeight=740, и сохранённый
// больший размер при следующем открытии «сжимался»). Минимум остаётся,
// чтобы окно всегда было читаемым.

// clampHelpSize ограничивает размер окна руководства разумными пределами
// (и экраном, если он меньше): 800x600 обязано помещаться.
func clampHelpSize(size fyne.Size) fyne.Size {
	w, h := size.Width, size.Height
	if w < HelpMinWidth {
		w = HelpMinWidth
	}
	if h < HelpMinHeight {
		h = HelpMinHeight
	}
	return fyne.NewSize(w, h)
}

// openHelp - открытое окно руководства (одно на приложение).
var openHelp *helpWindow

// helpWindow - состояние окна руководства.
type helpWindow struct {
	win   fyne.Window
	state *cterm.App

	// geometrySaved - геометрия уже запомнена (перехват закрытия и
	// SetOnClosed могут сработать оба).
	geometrySaved bool

	// content строит содержимое окна; refreshTheme пересобирает его после
	// смены темы/масштаба UI: RichText создаётся один раз, и часть
	// оформления/переносы оставались от прежних метрик (замечания
	// пользователя 2026.11.20 и 2026.11.21 - баг 0081).
	content func() fyne.CanvasObject

	// host - встроенный вариант (мобильный режим, SPEC-MOBILE P3);
	// nil - отдельное окно ОС.
	host *overlayHost
	// body - текущее тело руководства (для SelectedText).
	body *helpBody
	// scroll - текущий контейнер прокрутки (для клавиш листания).
	scroll *container.Scroll
}

// Шаг прокрутки руководства клавишами (баг 0082).
const (
	// helpArrowStep - шаг стрелки Вверх/Вниз (пиксели).
	helpArrowStep = 48.0
	// helpPageRatio - доля видимой высоты для PgUp/PgDn (0.9 экрана).
	helpPageRatio = 0.9
)

// helpBuildLine возвращает строку о сборке для справки: имя программы,
// версия, git-ревизия и время сборки из version (задаются линкером
// при сборке). Строка собирается при КАЖДОМ открытии справки, поэтому
// устаревшего номера там быть не может (SPEC U11).
func helpBuildLine() string {
	return fmt.Sprintf("%s (cterm) %s", cterm.ProgName, version.BuildInfo())
}

// helpMarkdown возвращает руководство для текущей локали с АКТУАЛЬНОЙ
// строкой сборки сразу после заголовка. Встроенные md-файлы версии не
// содержат: они же идут в ODT/PDF, а номер подставляет бинарь (баг 0217).
func helpMarkdown() string {
	return manual.WithBuildLine(manual.ForEnv(), helpBuildLine())
}

// buildHelpContent собирает содержимое руководства (общее для отдельного
// окна и встроенного overlay, SPEC U11/SPEC-MOBILE P3).
//
// Руководство разбирается на блоки, каждый блок - ВЫДЕЛЯЕМЫЙ Label
// (баг 0147): выделение, двойной клик (слово), тройной (строка), Ctrl+C и
// меню «Копировать» работают штатными средствами Fyne.
func buildHelpContent() fyne.CanvasObject {
	scroll := container.NewVScroll(nil)
	body := newHelpBody(helpMarkdown(), func(dy float64) {
		scrollBy(scroll, dy)
	})
	scroll.Content = body
	scroll.SetMinSize(fyne.NewSize(HelpMinWidth, HelpMinHeight))
	return scroll
}

// buildHelpTouchContent собирает руководство для ВСТРОЕННОГО окна
// (мобильное представление): протяжка листает, длинное нажатие включает
// выделение с ручками (SPEC-TOUCH P5).
func buildHelpTouchContent() fyne.CanvasObject {
	return helpTouchContent(nil)
}

// helpTouchContent собирает руководство в мобильном режиме с колбэком
// панели действий (onMenu может быть nil — панели не будет).
func helpTouchContent(onMenu func(fyne.Position)) fyne.CanvasObject {
	scroll := container.NewVScroll(nil)
	body := newHelpBodyTouch(helpMarkdown(), func(dy float64) {
		scrollBy(scroll, dy)
	}, onMenu)
	scroll.Content = body
	scroll.SetMinSize(fyne.NewSize(HelpMinWidth, HelpMinHeight))
	return fynetouch.New(scroll)
}

// buildWindow собирает содержимое ОКНА руководства: только прокрутка.
//
// ОКНО справки — ДЕСКТОПНОЕ поведение: протяжка мышью ВЫДЕЛЯЕТ текст
// (touch=false), ручек и плавающей панели нет. Копирование: Ctrl+C /
// Ctrl+Insert (выделение) и правая кнопка мыши — меню
// «Копировать / Копировать всё» (баг 0234).
//
// Плавающая кнопка «Копировать всё» (U-11b) УБРАНА решением Автора
// 2026.12.01: она дублировала пункт контекстного меню, занимала место над
// текстом и требовала своего layout. Не возвращать: «копировать всё» —
// пункт меню (десктоп) и панель действий (планшет), см. TappedSecondary
// в helpview.go.
func (hw *helpWindow) buildWindow() fyne.CanvasObject {
	scroll := container.NewVScroll(nil)
	body := newHelpBody(helpMarkdown(), func(dy float64) {
		scrollBy(scroll, dy)
	})
	scroll.Content = body
	scroll.SetMinSize(fyne.NewSize(HelpMinWidth, HelpMinHeight))
	return scroll
}

// buildEmbedded собирает содержимое встроенного руководства: выделение с
// ручками (SPEC-TOUCH P5) и панель действий приложения.
func (hw *helpWindow) buildEmbedded() fyne.CanvasObject {
	var onMenu func(fyne.Position)
	if hw.host != nil {
		onMenu = hw.showSelectionBar
	}
	return helpTouchContent(onMenu)
}

// cancelSelection выключает режим выделения: ручки, подсветка и панель
// действий убираются, протяжка снова листает руководство.
func (hw *helpWindow) cancelSelection() {
	if hw == nil {
		return
	}
	if hw.body != nil {
		hw.body.ExitSelection()
	}
	if hw.host != nil {
		hw.host.HideFloating()
	}
}

// showSelectionBar показывает панель действий над точкой удержания:
// «Копировать» (выделение), «Копировать всё» (всё руководство),
// «Отмена» (снять выделение и вернуть прокрутку протяжкой).
func (hw *helpWindow) showSelectionBar(pos fyne.Position) {
	if hw == nil {
		return
	}
	copySel := widget.NewButton(lang.L("Copy"), func() {
		hw.copySelection(false)
		hw.host.HideFloating()
	})
	copyAll := widget.NewButton(lang.L("Copy All"), func() {
		hw.copySelection(true)
		hw.host.HideFloating()
	})
	cancel := widget.NewButton(lang.L("Cancel"), func() { hw.cancelSelection() })
	bar := container.NewHBox(copySel, copyAll, cancel)
	// Панель — планшетный элемент ВСТРОЕННОГО окна (overlayHost, он же
	// плавающий слой поверх прокрутки — НЕ overlay Fyne, иначе ручки
	// нельзя было бы тянуть при показанной панели, баг 2026.11.25).
	// Отдельное ОКНО справки панели не показывает: там Ctrl+C и меню по
	// правой кнопке (баг 0234).
	if hw.host == nil || hw.host.win == nil {
		return
	}
	size := hw.host.win.Canvas().Size()
	x, y := toolbarPos(size, pos, bar.MinSize(), 0)
	hw.host.ShowFloating(bar, fyne.NewPos(x, y))
}

// copySelected кладёт в CLIPBOARD только ВЫДЕЛЕННЫЙ текст (Ctrl+C в окне
// справки): пустое выделение буфер не трогает - иначе Ctrl+C затирал бы
// буфер всем руководством (баг 0234).
func (hw *helpWindow) copySelected() {
	if hw == nil || hw.body == nil {
		return
	}
	text := hw.body.SelectedText()
	if text == "" {
		return
	}
	if app := fyne.CurrentApp(); app != nil && app.Clipboard() != nil {
		app.Clipboard().SetContent(text)
	}
}

// copySelection кладёт в CLIPBOARD выделенный текст (или всё руководство,
// если выделения нет и/или нажата «Копировать всё»).
func (hw *helpWindow) copySelection(all bool) {
	text := ""
	if !all && hw.body != nil {
		text = hw.body.SelectedText()
	}
	if text == "" {
		text = helpMarkdown()
	}
	if app := fyne.CurrentApp(); app != nil && app.Clipboard() != nil {
		app.Clipboard().SetContent(text)
	}
}

// bindContent собирает содержимое руководства и запоминает Scroll:
// клавиши листания (handleKey) работают и в окне, и в overlay.
func (hw *helpWindow) bindContent() fyne.CanvasObject {
	if hw == nil || hw.content == nil {
		return nil
	}
	obj := hw.content()
	// Контейнер прокрутки может быть обёрнут в fynetouch.Pane (мобильное
	// представление с протяжкой): клавиши листания работают с внутренним
	// Scroll в любом случае.
	sc := fynetouch.ScrollOf(obj)
	if sc == nil {
		// Окно: Stack(прокрутка, плавающий слой панели действий).
		if c, ok := obj.(*fyne.Container); ok && len(c.Objects) > 0 {
			sc = fynetouch.ScrollOf(c.Objects[0])
		}
	}
	if sc != nil {
		hw.scroll = sc
		if b, ok := sc.Content.(*helpBody); ok {
			hw.body = b
		}
	}
	return obj
}

// showHelpEmbedded открывает руководство ВНУТРИ главного окна
// (SPEC-MOBILE P3): без отдельного окна ОС.
//
// При открытии справки экранная клавиатура СВОРАЧИВАЕТСЯ в один ряд (решение
// пользователя 2026.11.22): руководство — это чтение, ввод не нужен, а
// освободившееся место отдаётся тексту. После закрытия восстанавливается
// прежнее состояние клавиатуры (свёрнута/развёрнута).
func showHelpEmbedded(st *cterm.App, host *overlayHost) {
	if st == nil || host == nil {
		return
	}
	hw := &helpWindow{state: st, host: host}
	hw.content = hw.buildEmbedded
	openHelp = hw
	// Стрелки/PgUp/PgDn листают руководство, Esc закрывает (E-0002).
	host.keys = hw.handleKey
	// Свернуть клавиатуру на время справки.
	wasCollapsed := false
	if oskPanelRef != nil {
		wasCollapsed = oskPanelRef.Collapsed()
		if !wasCollapsed {
			oskPanelRef.SetCollapsed(true)
			host.Relayout()
		}
	}
	host.Show(lang.L("User Manual"), hw.bindContent(), func() {
		if openHelp == hw {
			openHelp = nil
		}
		host.HideFloating()
		if oskPanelRef != nil && !wasCollapsed {
			oskPanelRef.SetCollapsed(false)
			host.Relayout()
		}
	})
}

// showHelpWindow открывает (или поднимает) окно руководства.
func showHelpWindow(st *cterm.App) fyne.Window {
	if openHelp != nil && openHelp.win != nil {
		openHelp.win.RequestFocus()
		return openHelp.win
	}
	if st == nil {
		return nil
	}
	w := fyne.CurrentApp().NewWindow(lang.L("User Manual") + " - " +
		cterm.ProgName)
	// Та же иконка приложения (иначе панель задач показывает заглушку).
	w.SetIcon(iconFor(st.Config.Window.Icon))
	// Подсказка «см. man ...» переехала в сам текст руководства (раздел
	// «Дополнительная справка»): нижняя строка окна не нужна (замечание
	// пользователя 2026.11.20).
	hw := &helpWindow{win: w, state: st}
	hw.content = hw.buildWindow
	w.SetContent(hw.bindContent())
	// Esc закрывает окно, стрелки/PgUp/PgDn листают руководство
	// (баг 0082): RichText не фокусируемый, поэтому обработчик
	// ставится на канву окна.
	w.Canvas().SetOnTypedKey(func(ev *fyne.KeyEvent) { hw.handleKey(ev) })
	// Ctrl+C / Ctrl+Insert (и Ctrl+Shift+C, как в терминале) копируют
	// ВЫДЕЛЕННЫЙ текст руководства (SPEC U11, баг 0234). В окне нет
	// фокусируемых полей, поэтому сочетание перехватывает канва.
	copySel := func(fyne.Shortcut) { hw.copySelected() }
	w.Canvas().AddShortcut(&fyne.ShortcutCopy{}, copySel)
	w.Canvas().AddShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyName("C"),
		Modifier: fyne.KeyModifierControl | fyne.KeyModifierShift}, copySel)
	// Геометрия: размер/позиция сохраняются как у главного окна и настроек,
	// но окно ОГРАНИЧЕНО разумным максимумом и экраном: руководство должно
	// читаться в 800x600 (SPEC U11).
	size := fyne.NewSize(HelpDefaultWidth, HelpDefaultHeight)
	if g := st.HelpGeometry; g.SizeKnown() {
		size = fyne.NewSize(float32(g.Width), float32(g.Height))
	}
	size = clampHelpSize(size)
	w.Resize(size)
	w.SetCloseIntercept(func() {
		hw.saveGeometryOnce()
		w.Close()
	})
	w.SetOnClosed(func() {
		openHelp = nil
		hw.saveGeometryOnce()
	})
	if g := st.HelpGeometry; g.PositionKnown {
		requestWindowPositionAt(w, [2]int{g.X, g.Y},
			func() (int, int, error) { return windowPositionByTitle(w) })
	}
	w.Show()
	// _NET_WM_ICON для окна справки (Linux/X11), как у главного окна.
	applyIconToAux(w)
	openHelp = hw
	if st.Log != nil {
		st.Log.Debug("help window opened", "bytes", len(helpMarkdown()))
	}
	return w
}

// scrollBy сдвигает прокрутку на dy пикселей (в пределах содержимого).
func scrollBy(scroll *container.Scroll, dy float64) {
	if scroll == nil {
		return
	}
	max := float64(scroll.Content.MinSize().Height - scroll.Size().Height)
	if max < 0 {
		max = 0
	}
	y := float64(scroll.Offset.Y) + dy
	if y > max {
		y = max
	}
	if y < 0 {
		y = 0
	}
	scroll.Offset = fyne.NewPos(scroll.Offset.X, float32(y))
	scroll.Refresh()
}

// refreshTheme пересобирает содержимое руководства после смены темы или
// масштаба UI (SPEC W2c, баг 0081).
//
// RichText создаётся один раз: при смене темы цвета части сегментов
// оставались от прежней палитры, а при смене ui.scale - размеры сегментов
// и переносы, рассчитанные по старым метрикам темы; вёрстка «съезжала»
// (замечания пользователя 2026.11.20 и 2026.11.21). Пересборка дешёвая
// (окно открыто редко).
func (hw *helpWindow) refreshTheme() {
	if hw == nil || hw.content == nil {
		return
	}
	obj := hw.bindContent()
	switch {
	case hw.win != nil:
		hw.win.SetContent(obj)
	case hw.host != nil:
		hw.host.SetBody(obj)
	default:
		return
	}
}

// handleKey обрабатывает клавиши руководства (баг 0082):
// Esc закрывает, Вверх/Вниз листают по шагу, PgUp/PgDn - на экран,
// Home/End - в начало/конец. Возвращает true, если клавиша обработана.
func (hw *helpWindow) handleKey(ev *fyne.KeyEvent) bool {
	if hw == nil || ev == nil {
		return false
	}
	switch ev.Name {
	case fyne.KeyEscape:
		hw.close()
		return true
	case fyne.KeyUp:
		hw.scrollBy(-helpArrowStep)
		return true
	case fyne.KeyDown:
		hw.scrollBy(helpArrowStep)
		return true
	case fyne.KeyPageUp:
		hw.scrollBy(-hw.pageStep())
		return true
	case fyne.KeyPageDown:
		hw.scrollBy(hw.pageStep())
		return true
	case fyne.KeyHome:
		hw.scrollToStart()
		return true
	case fyne.KeyEnd:
		hw.scrollToEnd()
		return true
	}
	return false
}

// pageStep - шаг листания PgUp/PgDn: почти видимая высота области.
func (hw *helpWindow) pageStep() float64 {
	if hw == nil || hw.scroll == nil {
		return helpArrowStep
	}
	h := float64(hw.scroll.Size().Height)
	if h < 1 {
		return helpArrowStep
	}
	return h * helpPageRatio
}

// scrollBy двигает прокрутку руководства на dy пикселей.
func (hw *helpWindow) scrollBy(dy float64) {
	if hw == nil {
		return
	}
	scrollBy(hw.scroll, dy)
}

// scrollToStart/scrollToEnd - Home/End.
func (hw *helpWindow) scrollToStart() { hw.scrollBy(-math.MaxFloat32) }
func (hw *helpWindow) scrollToEnd()   { hw.scrollBy(math.MaxFloat32) }

// close закрывает руководство: отдельное окно (с сохранением геометрии)
// или встроенный overlay.
func (hw *helpWindow) close() {
	if hw == nil {
		return
	}
	switch {
	case hw.win != nil:
		hw.saveGeometryOnce()
		hw.win.Close()
	case hw.host != nil:
		hw.host.Hide()
	}
}

// installHelpAction привязывает действие «Руководство пользователя» к
// реестру КАЖДОЙ вкладки/плитки: меню и F1 вызывают реестр активного листа
// (как у «Настроек», баг 0056).
func installHelpAction(reg *fyneterm.Registry, open func()) {
	if reg == nil || open == nil {
		return
	}
	if a := reg.Get(cterm.ActionHelp); a != nil {
		a.Handler = open
	}
}

// saveGeometryOnce запоминает геометрию окна руководства (один раз).
func (hw *helpWindow) saveGeometryOnce() {
	if hw == nil || hw.geometrySaved || hw.win == nil || hw.state == nil {
		return
	}
	hw.geometrySaved = true
	g := cterm.SettingsGeometry{}
	if size := hw.win.Canvas().Size(); size.Width > 0 && size.Height > 0 {
		g.Width = int(size.Width)
		g.Height = int(size.Height)
	}
	// Позиция - по ЗАГОЛОВКУ окна помощи (а не «самого большого»
	// вспомогательного окна) (баг 2026.11.20).
	if x, y, err := windowPositionByTitle(hw.win); err == nil {
		g.X, g.Y, g.PositionKnown = x, y, true
	}
	hw.state.HelpGeometry = hw.state.Config.FilterSettingsGeometry(g)
	// АТОМАРНАЯ запись в файл состояния СРАЗУ при закрытии окна: не ждём
	// закрытия главного окна (SPEC U11).
	// База для первого запуска: стартовый размер окна из конфигурации
	// (файла состояния может ещё не быть, см. SaveHelpGeometry).
	base := cterm.WindowState{Width: hw.state.Config.Window.Width,
		Height: hw.state.Config.Window.Height}
	if err := cterm.SaveHelpGeometry(hw.state.StatePath,
		hw.state.HelpGeometry, base); err != nil {
		if log := xlog.Current(); log != nil {
			log.Warn("save help window geometry failed",
				"path", hw.state.StatePath, "err", err)
		}
	}
	if log := xlog.Current(); log != nil {
		log.Debug("help window geometry", "w", g.Width, "h", g.Height,
			"x", g.X, "y", g.Y, "path", hw.state.StatePath)
	}
}

// EOF: "help.go"
