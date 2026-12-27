// File: "settings.go"

//go:build gui

/*
Окно настроек cterm (SPEC U2).

Окно строится ИЗ ОПИСАНИЙ настроек (cterm.Settings): каждый элемент
управления связан с ключом конфигурации, а полнота покрытия ключей
проверяется тестом (cterm Test_Settings_KeysCovered). Поэтому новая
настройка добавляется в одном месте - cterm/settings.go, - и окно
подхватывает её автоматически.

Кнопки:
  - Apply  - записать cterm.yaml и применить к работающему терминалу;
  - OK     - то же и закрыть окно;
  - Cancel - откатить несохранённые изменения;
  - Reset  - вернуть значения вкладки к умолчаниям программы.

Прозрачность (вкладка State) живёт в файле состояния окна (SPEC C8/W7):
в cterm.yaml она не пишется, её сохраняет приложение при закрытии.
*/
package main

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/azorg/cterm"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/fynetouch"
	"github.com/azorg/cterm/pkg/vt"
	"github.com/azorg/xlog"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// settingsRow - одна строка формы: описание настройки и её элемент.
type settingsRow struct {
	setting cterm.Setting
	// obj - сам элемент управления (Entry/Check/Select): по нему refresh
	// обновляет значения после Cancel/Reset.
	obj fyne.CanvasObject
	// keyed - обёртка элемента с перехватом Esc/Enter (SPEC U2): именно она
	// стоит в форме и получает фокус.
	keyed fyne.CanvasObject
	// form - что кладём в форму: обычно тот же obj, но у строк клавиатуры
	// это обёртка «поле + кнопка записи сочетания», а у строки «Фон» -
	// список режимов + поле пути + кнопка выбора файла.
	form fyne.CanvasObject
	// fileForm - ОТДЕЛЬНАЯ строка формы для файла подложки («Файл фона»):
	// путь и кнопка выбора стоят своей строкой, а не рядом со списком
	// режимов (замечание пользователя 2026.11.20).
	fileForm fyne.CanvasObject

	// sync обновляет дополнительные элементы строки (поле пути к файлу
	// подложки, часы записи сочетания) из рабочей конфигурации.
	sync func()
}

// settingsWindow - открытое окно настроек (одно на приложение, SPEC U2).
type settingsWindow struct {
	win   fyne.Window
	state *cterm.App
	term  *fyneterm.Terminal

	// cfg - рабочая копия конфигурации: изменения применяются к ней, а не
	// к действующей, пока пользователь не нажмёт Apply/OK (Cancel).
	cfg cterm.Config

	// apply - применить настройки к работающему терминалу. Второй
	// аргумент - тема редактора «Цветов», если она отличается от темы,
	// разрешённой из конфигурации (правка цветов без «Сохранить тему»):
	// «Применить» применяет то, что видит пользователь. nil - брать тему
	// из конфигурации.
	apply func(cfg *cterm.Config, theme *vt.Theme) error

	// status - строка состояния окна (ошибки записи, подсказки).
	status *widget.Label

	// body - прокрутка страницы настроек (баг 0097/E-0019): на
	// планшете с экранной клавиатурой по вертикали мало места.
	body *container.Scroll
	// Мобильный список настроек (SPEC-MOBILE 6A/M13).
	mobileSearch   *widget.Entry
	mobileAdvanced *widget.Check
	mobileSections map[cterm.SettingsGroup]*fyne.Container
	// mobileSection - индекс секции мобильного списка, к которой пришли
	// Super+N или Ctrl+PageUp/PageDown: нужен для относительного перехода
	// (без него оба сочетания уходили в первую секцию).
	mobileSection int
	mobileBox     *fyne.Container

	// statusSep - разделитель над строкой состояния; statusBox - нижняя
	// панель. Оба видны только при сообщении (баг 0100).
	statusSep *widget.Separator
	statusBox *fyne.Container

	// rows - строки формы по ключам.
	rows map[string]*settingsRow

	// tabNames - построенные вкладки (для тестов и журнала).
	tabNames []string

	// tabs - вкладки окна; страницы строятся ЛЕНИВО (при первом показе):
	// построение всех сразу занимало ~0.8 с (69 строк, списки шрифтов и
	// тем), и окно настроек открывалось с заметной задержкой (баг 0031).
	tabs  *container.AppTabs
	built map[cterm.SettingsGroup]bool

	// errors - значения, которые не удалось применить (ключ -> ошибка):
	// пока они есть, Apply не пишет файл (fail-closed, SPEC U2 п.9).
	errors map[string]string

	// theme - редактируемая копия темы (вкладка «Цвета»), themeBase -
	// исходная тема (Reload/Cancel), themeRows - поля цветов,
	// themeSelect - выпадающий список тем.
	theme       vt.Theme
	themeSelect *keyedSelect
	themeBase   vt.Theme
	themeRows   map[string]*keyedEntry
	themeName   *keyedEntry
	preview     *fyne.Container

	// previewWords - слова образца текста (цвета темы). Каждое слово
	// окрашено СВОИМ слотом палитры: образец показывает цвета «в деле».
	previewWords []previewWord

	// onClose - закрыть ВСТРОЕННОЕ окно (overlay, SPEC-MOBILE P3) вместо
	// отдельного окна ОС. nil - обычный режим.
	onClose func()

	// geometrySaved - геометрия уже запомнена (перехват закрытия и
	// SetOnClosed могут сработать оба).
	geometrySaved bool

	// themeLoading защищает от рекурсии: loadTheme выставляет выбор в
	// списке тем, а SetSelected вызывает OnChanged -> loadTheme.
	themeLoading bool

	// wallpaper - строка «Фон» (window.wallpaper): список режимов, поле
	// пути и кнопка выбора файла (SPEC W7, баг 0056). nil, пока вкладка
	// «Внешний вид» не построена (страницы строятся лениво).
	wallpaper *wallpaperRowState
}

// newSettingsWindow создаёт состояние окна настроек (без окна ОС):
// встроенный режим (overlay, SPEC-MOBILE P3) использует то же содержимое.
func newSettingsWindow(st *cterm.App, term *fyneterm.Terminal,
	apply func(cfg *cterm.Config, theme *vt.Theme) error) *settingsWindow {

	base := settingsBase(st)
	theme, err := cterm.ResolveTheme(base.Theme)
	if err != nil {
		theme, _ = vt.BuiltinTheme("dark")
	}
	return &settingsWindow{
		state:     st,
		term:      term,
		cfg:       base,
		apply:     apply,
		status:    widget.NewLabel(""),
		rows:      make(map[string]*settingsRow),
		errors:    make(map[string]string),
		theme:     theme,
		themeBase: theme.Clone(),
		themeRows: make(map[string]*keyedEntry),
		built:     make(map[cterm.SettingsGroup]bool),
	}
}

// showSettingsEmbedded открывает настройки ВНУТРИ главного окна
// (SPEC-MOBILE P3): без отдельного окна ОС, поверх терминала.
func showSettingsEmbedded(st *cterm.App, term *fyneterm.Terminal,
	apply func(cfg *cterm.Config, theme *vt.Theme) error,
	host *overlayHost) {

	if host == nil || host.win == nil {
		return
	}
	if openSettings != nil {
		host.Hide()
	}
	if term != nil {
		term.PrewarmWallpaper()
	}
	sw := newSettingsWindow(st, term, apply)
	sw.win = host.win // popup-диалоги настроек рисуются в главном окне
	sw.onClose = host.Hide
	openSettings = sw
	// Клавиатура остаётся видимой НАД панелью (баг 0097) и не должна
	// «доигрывать» автоповтор открывшего меню нажатия (E-0020).
	if oskPanelRef != nil {
		oskPanelRef.StopRepeats()
	}
	// PgUp/PgDn листают форму, Esc/Enter - «Отмена»/«ОК»
	// (баг 0096/E-0018).
	host.keys = sw.handleEmbeddedKey
	// Super+1..9 и Ctrl+PageUp/PageDown переключают вкладки настроек и в
	// мобильном режиме - так же, как в отдельном окне (SPEC U9b/U9c).
	installEmbeddedSettingsShortcuts(host.win)
	host.Show(lang.L("Preferences"), sw.buildMobile(), func() {
		if openSettings == sw {
			openSettings = nil
		}
	})
}

// settingsScrollStep - шаг прокрутки формы настроек стрелками Up/Down (px):
// примерно одна строка формы с отступом (баг 0119, BUGS.txt: «в окне
// настроек стрелками Up/Down нужно обеспечить вертикальную прокрутку»).
const settingsScrollStep = 40

// handleEmbeddedKey обрабатывает клавиши встроенных настроек: Up/Down и
// PgUp/PgDn листают форму (в т.ч. с экранной клавиатуры), остальное -
// Esc/Enter.
func (sw *settingsWindow) handleEmbeddedKey(ev *fyne.KeyEvent) bool {
	if sw == nil || ev == nil {
		return false
	}
	switch ev.Name {
	case fyne.KeyDown:
		sw.scrollLines(1)
		return true
	case fyne.KeyUp:
		sw.scrollLines(-1)
		return true
	case fyne.KeyPageDown:
		sw.scrollPage(1)
		return true
	case fyne.KeyPageUp:
		sw.scrollPage(-1)
		return true
	}
	return sw.enterOK(ev)
}

// scrollPage листает страницу настроек на dir экранов (0.9 высоты).
func (sw *settingsWindow) scrollPage(dir int) {
	if sw == nil || sw.body == nil {
		return
	}
	step := float64(sw.body.Size().Height) * 0.9
	if step < 1 {
		step = 120
	}
	sw.scrollByPixels(float64(dir) * step)
}

// scrollLines прокручивает форму настроек на dir строк (стрелки Up/Down).
func (sw *settingsWindow) scrollLines(dir int) {
	sw.scrollByPixels(float64(dir) * settingsScrollStep)
}

// scrollByPixels сдвигает прокрутку формы на delta px с зажимом в границах
// содержимого (общий путь для стрелок и PgUp/PgDn).
func (sw *settingsWindow) scrollByPixels(delta float64) {
	if sw == nil || sw.body == nil {
		return
	}
	max := float64(sw.body.Content.MinSize().Height - sw.body.Size().Height)
	if max < 0 {
		max = 0
	}
	y := float64(sw.body.Offset.Y) + delta
	if y < 0 {
		y = 0
	}
	if y > max {
		y = max
	}
	sw.body.Offset = fyne.NewPos(sw.body.Offset.X, float32(y))
	sw.body.Refresh()
}

// installEmbeddedSettingsShortcuts ставит на канву ГЛАВНОГО окна
// сочетания переключения вкладок окна настроек (SPEC U9b/U9c) для
// ВСТРОЕННОГО (мобильного) режима: собственной канвы у overlay нет
// (баг 0096). Обработчики no-op, когда настройки закрыты.
func installEmbeddedSettingsShortcuts(win fyne.Window) {
	if win == nil || win.Canvas() == nil {
		return
	}
	installEmbeddedSettingsTabShortcuts(win.Canvas())
}

// settingsShortcutAdder - то, что умеет регистрировать сочетания
// (fyne.Canvas). Интерфейс нужен тесту: в тестовом драйвере Fyne
// сочетания нельзя «нажать», поэтому проверяем САМУ регистрацию и
// обработчики.
type settingsShortcutAdder interface {
	AddShortcut(fyne.Shortcut, func(fyne.Shortcut))
}

// installEmbeddedSettingsTabShortcuts регистрирует Super+1..9 и
// Ctrl+PageUp/PageDown для встроенных настроек на переданном приемнике
// (канва главного окна). Обработчики no-op, когда настройки закрыты
// (баг 0096, баг 0096).
func installEmbeddedSettingsTabShortcuts(c settingsShortcutAdder) {
	if c == nil {
		return
	}
	selectTab := func(idx int) {
		if openSettings != nil {
			openSettings.selectTab(idx)
		}
	}
	for i, key := range []fyne.KeyName{fyne.Key1, fyne.Key2, fyne.Key3,
		fyne.Key4, fyne.Key5, fyne.Key6, fyne.Key7, fyne.Key8, fyne.Key9} {
		idx := i
		c.AddShortcut(&desktop.CustomShortcut{KeyName: key,
			Modifier: fyne.KeyModifierSuper}, func(fyne.Shortcut) {
			selectTab(idx)
		})
	}
	c.AddShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyPageDown,
		Modifier: fyne.KeyModifierControl}, func(fyne.Shortcut) {
		if openSettings != nil {
			openSettings.selectSection(1)
		}
	})
	c.AddShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyPageUp,
		Modifier: fyne.KeyModifierControl}, func(fyne.Shortcut) {
		if openSettings != nil {
			openSettings.selectSection(-1)
		}
	})
}

// showSettingsWindow открывает (или поднимает) окно настроек.
func showSettingsWindow(st *cterm.App, term *fyneterm.Terminal,
	apply func(cfg *cterm.Config, theme *vt.Theme) error) fyne.Window {
	t0 := time.Now()
	if openSettings != nil && openSettings.win != nil {
		openSettings.win.RequestFocus()
		return openSettings.win
	}
	// Заранее готовим подложку: включение прозрачности не должно ждать
	// масштабирования/размытия обоев (0162 §5.5).
	if term != nil {
		term.PrewarmWallpaper()
	}
	sw := newSettingsWindow(st, term, apply)
	sw.win = fyne.CurrentApp().NewWindow(lang.L("Preferences - ") + cterm.ProgName)
	// Иконка окна: без неё панель задач показывала заглушку/иконку без
	// знака «$_» (баг 2026.11.20).
	sw.win.SetIcon(iconFor(st.Config.Window.Icon))
	sw.win.SetContent(sw.build())
	// Esc/Enter, когда НИЧЕГО не в фокусе (только что открытое окно, клик
	// по пустому месту): Fyne отдаёт такие клавиши канве. Без этого Esc и
	// Enter «не работали» до первого клика по полю (баг 2026.11.20).
	sw.win.Canvas().SetOnTypedKey(func(ev *fyne.KeyEvent) {
		// Когда фокус не на элементе формы (только открылось окно, клик
		// по пустому месту) стрелки листают форму (баг 0119).
		switch ev.Name {
		case fyne.KeyDown:
			sw.scrollLines(1)
			return
		case fyne.KeyUp:
			sw.scrollLines(-1)
			return
		case fyne.KeyPageDown:
			sw.scrollPage(1)
			return
		case fyne.KeyPageUp:
			sw.scrollPage(-1)
			return
		}
		sw.enterOK(ev)
	})
	// Переключение вкладок окна настроек ТЕМИ ЖЕ сочетаниями, что у
	// вкладок терминала (SPEC U9b), в том числе когда фокуса нет.
	c := sw.win.Canvas()
	c.AddShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyPageDown,
		Modifier: fyne.KeyModifierControl}, func(fyne.Shortcut) {
		sw.selectTab(sw.currentTab() + 1)
	})
	c.AddShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyPageUp,
		Modifier: fyne.KeyModifierControl}, func(fyne.Shortcut) {
		sw.selectTab(sw.currentTab() - 1)
	})
	for i, key := range []fyne.KeyName{fyne.Key1, fyne.Key2, fyne.Key3,
		fyne.Key4, fyne.Key5, fyne.Key6, fyne.Key7, fyne.Key8, fyne.Key9} {
		idx := i
		c.AddShortcut(&desktop.CustomShortcut{KeyName: key,
			Modifier: fyne.KeyModifierSuper}, func(fyne.Shortcut) {
			sw.selectTab(idx)
		})
	}
	// Геометрия окна настроек (SPEC U2/C8): размер и позиция сохраняются
	// между открытиями, как у главного окна.
	// Размер ставим ОДИН раз до Show: иначе окно успевает показаться в
	// размере по умолчанию и «прыгает».
	// Размер по умолчанию - по содержимому (плюс небольшой запас), а не
	// фиксированные 760x580: при коротких вкладках внизу оставалась
	// большая пустая область (замечание пользователя 2026.11.20).
	size := fyne.NewSize(760, 580)
	if c := sw.win.Content(); c != nil {
		min := c.MinSize()
		size = fyne.NewSize(clampf(min.Width+48, 640, 820),
			clampf(min.Height+48, 420, 640))
	}
	if g := st.SettingsGeometry; g.SizeKnown() {
		size = fyne.NewSize(float32(g.Width), float32(g.Height))
	}
	sw.win.Resize(size)
	// Геометрию запоминаем ДО закрытия (SetCloseIntercept): после
	// закрытия окно уничтожено, и позицию не прочитать (как у главного
	// окна, баг 0022). SetOnClosed - на случай программного закрытия
	// (приложение завершилось), когда перехват не вызывается.
	sw.win.SetCloseIntercept(func() {
		sw.saveGeometryOnce()
		sw.win.Close()
	})
	sw.win.SetOnClosed(func() {
		openSettings = nil
		sw.saveGeometryOnce()
	})
	if g := st.SettingsGeometry; g.PositionKnown {
		// Позицию читаем у ЭТОГО окна, а не у главного (баг 0034).
		requestWindowPositionAt(sw.win, [2]int{g.X, g.Y},
			func() (int, int, error) { return windowPositionByTitle(sw.win) })
	}
	sw.win.Show()
	// _NET_WM_ICON для вспомогательного окна (Linux/X11): Fyne доносит
	// иконку не везде (SPEC W13).
	applyIconToAux(sw.win)
	openSettings = sw
	if st.Log != nil {
		st.Log.Debug("settings window opened", "took", time.Since(t0))
	}
	return sw.win
}

// openSettings - открытое окно настроек (одно на приложение).
var openSettings *settingsWindow

// installSettingsAction привязывает действие «настройки» к реестру
// действий вкладки.
//
// Действие добавляет cterm.Config.Actions (умолчание Ctrl+comma), но
// обработчик - забота приложения. Реестр есть у КАЖДОЙ вкладки, а меню
// и горячие клавиши работают с реестром АКТИВНОЙ (SPEC U1/U3): без
// обработчика во второй и следующих вкладках пункт «Настройки» был
// виден, но молча ничего не делал (баг 0056).
func installSettingsAction(reg *fyneterm.Registry, open func()) {
	if reg == nil || open == nil {
		return
	}
	if a := reg.Get(cterm.ActionSettings); a != nil {
		a.Handler = open
	}
}

// settingsBase возвращает конфигурацию для формы.
//
// Основа - файл конфигурации (как его прочитали), а НЕ действующая
// конфигурация: иначе нажатие Apply сохранило бы в cterm.yaml значения из
// командной строки (-e, -g, --opacity). Текущая прозрачность - состояние
// (window.yaml) и показывается как есть.
func settingsBase(st *cterm.App) cterm.Config {
	base := st.FileConfig
	// Умолчания заполняем: в файле могут быть не все ключи, и пустые
	// значения не попадают в списки (window.wallpaper "" и т.п.). Из-за
	// этого Fyne рисовал в Select заглушку «(Select one)» и на каждый
	// список писал в журнал ошибку перевода (баг 0031).
	base.SetDefaults()
	base.Window.Opacity = st.Config.Window.Opacity
	// Масштаб UI (SPEC W2c) - тоже ДЕЙСТВУЮЩЕЕ значение: он меняется
	// Ctrl+колесом/клавишами и живёт в состоянии окна (window.yaml), а в
	// cterm.yaml остаётся прежним. Раньше форма показывала файловое
	// значение (обычно 1.0), и «Применить» после ЛЮБОЙ правки (например,
	// смены типа звонка) сбрасывал масштаб к 1.0 - кегль терминала
	// менялся на глазах (жалоба Автора 2026.12.03, баг 0011).
	if st.Config.UI.Scale > 0 {
		base.UI.Scale = st.Config.UI.Scale
	}
	// Режим раскладки (tabs|tiles) - СОСТОЯНИЕ (window.yaml), а не ключ
	// cterm.yaml. Показываем ДЕЙСТВУЮЩИЙ режим, иначе окно настроек в
	// плитках показывало «вкладки», и «ОК» без изменений переключал режим
	// (баг 2026.11.20). Пресет тоже берём действующий.
	base.Layout.Mode = st.Config.Layout.Mode
	if st.Config.Layout.Preset != "" {
		base.Layout.Preset = st.Config.Layout.Preset
	}
	return base
}

// build собирает содержимое окна: вкладки с формами и кнопки.
func (sw *settingsWindow) build() fyne.CanvasObject {
	sw.tabs = container.NewAppTabs()
	for _, group := range cterm.SettingsGroups() {
		sw.tabNames = append(sw.tabNames, string(group))
		sw.tabs.Append(container.NewTabItem(settingsGroupTitle(group),
			widget.NewLabel("")))
	}
	// Страница строится при выборе вкладки (лениво). Группа берётся по
	// ПОЗИЦИИ вкладки, а не по её подписи: подпись переводится (SPEC Q9),
	// и cterm.SettingsGroup("Цвета") не существует (баг 0048).
	sw.tabs.OnSelected = func(item *container.TabItem) {
		sw.buildPage(sw.groupOf(item), item)
	}
	// Первую вкладку строим сразу: окно не должно открываться пустым.
	if len(sw.tabs.Items) > 0 {
		first := cterm.SettingsGroups()[0]
		sw.buildPage(first, sw.tabs.Items[0])
		sw.tabs.SelectIndex(0)
	}
	tabs := sw.tabs

	bottom := sw.bottomBar()
	// Страница - в прокрутке: на планшете со экранной клавиатурой по
	// вертикали мало места, и все поля должны быть достижимы
	// (баг 0097/E-0019); на десктопе прокрутка появляется только
	// при нехватке высоты.
	sw.body = container.NewVScroll(tabs)
	sw.body.SetMinSize(fyne.NewSize(HelpMinWidth, 120))
	return container.NewBorder(nil, bottom, nil, nil, sw.body)
}

// setStatus показывает сообщение в строке состояния; пустое сообщение
// прячет строку и разделитель, чтобы они не занимали место в нижней
// панели (баг 0100).
func (sw *settingsWindow) setStatus(text string) {
	if sw == nil || sw.status == nil {
		return
	}
	sw.status.SetText(text)
	if text == "" {
		sw.status.Hide()
		if sw.statusSep != nil {
			sw.statusSep.Hide()
		}
	} else {
		sw.status.Show()
		if sw.statusSep != nil {
			sw.statusSep.Show()
		}
	}
	if sw.statusBox != nil {
		sw.statusBox.Refresh()
	}
}

// bottomBar собирает нижнюю панель: «Сброс» слева, «Отмена/Применить/ОК»
// справа и строку состояния (появляется только с сообщением, баг 0100).
func (sw *settingsWindow) bottomBar() *fyne.Container {
	if sw.status == nil {
		sw.status = widget.NewLabel("")
	}
	applyBtn := newKeyedButton(lang.L("Apply"), sw.escCancel,
		func() { sw.save(false) })
	okBtn := newKeyedButton(lang.L("OK"), sw.escCancel,
		func() { sw.save(true) })
	cancelBtn := newKeyedButton(lang.L("Cancel"), sw.escCancel,
		func() { sw.cancel() })
	resetBtn := newKeyedButton(lang.L("Reset"), sw.escCancel,
		func() { sw.reset() })
	for _, b := range []*keyedButton{applyBtn, okBtn, cancelBtn, resetBtn} {
		b.sc = sw.shortcut
	}
	buttons := container.NewHBox(resetBtn, layout.NewSpacer(),
		cancelBtn, applyBtn, okBtn)
	sw.status.Truncation = fyne.TextTruncateEllipsis
	sw.status.Wrapping = fyne.TextWrapOff
	sw.statusSep = widget.NewSeparator()
	sw.status.Hide()
	sw.statusSep.Hide()
	bottom := container.NewVBox(sw.statusSep, sw.status, buttons)
	sw.statusBox = bottom
	return bottom
}

// buildMobile собирает настройки для --mobile (SPEC-MOBILE 6A/M13): ОДИН
// скроллируемый список секций вместо вкладок, поиск первой строкой и
// переключатель «Расширенные» (базовый набор короче полного).
func (sw *settingsWindow) buildMobile() fyne.CanvasObject {
	sw.mobileSections = make(map[cterm.SettingsGroup]*fyne.Container)
	search := widget.NewEntry()
	search.SetPlaceHolder(lang.L("Search settings"))
	sw.mobileSearch = search
	advanced := widget.NewCheck(lang.L("Advanced settings"), func(bool) {
		sw.applyMobileFilter()
	})
	sw.mobileAdvanced = advanced

	// Порядок мобильного списка (баг 0169): СНАЧАЛА все секции базового
	// набора, ЗАТЕМ переключатель «Расширенные», ЗАТЕМ секции полного
	// набора. Иначе при включении переключателя дополнительные настройки
	// появлялись ВЫШЕ него (например, «Цвета» между «Оформлением» и
	// «Клавиатурой»); пользователь ожидает их ПОСЛЕ checkbox.
	base := mobileBaseGroups()
	box := container.NewVBox()
	addGroup := func(group cterm.SettingsGroup) {
		page := sw.page(group)
		sw.built[group] = true
		header := widget.NewLabelWithStyle(strings.ToUpper(settingsGroupTitle(group)),
			fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
		sec := container.NewVBox(header, page,
			widget.NewSeparator())
		sw.mobileSections[group] = sec
		box.Add(sec)
	}
	for _, group := range cterm.SettingsGroups() {
		if base[group] {
			addGroup(group)
		}
	}
	box.Add(container.NewHBox(advanced))
	for _, group := range cterm.SettingsGroups() {
		if !base[group] {
			addGroup(group)
		}
	}
	sw.mobileBox = box
	search.OnChanged = func(string) { sw.applyMobileFilter() }

	// Поле справа под полосу прокрутки: иначе она перекрывает поля и
	// флажки (замечание пользователя 2026.11.22) — как на вкладках.
	// Прокрутка в ОБЕ стороны: при крупном ui.scale и узком экране поля
	// шире окна, и без горизонтальной прокрутки часть элементов недостижима
	// (SPEC-MOBILE M13.12).
	body := container.NewScroll(withScrollbarGutter(box))
	body.SetMinSize(fyne.NewSize(HelpMinWidth, 120))
	sw.body = body
	// Протяжка пальцем листает список (мобильное представление,
	// SPEC-MOBILE M11a): на десктопе Fyne не листает Scroll
	// перетаскиванием, а на планшете это единственный привычный способ.
	// Ползунки, поля ввода и бегунок полосы остаются за собой: Fyne
	// передаёт перетаскивание самому глубокому Draggable.
	pane := fynetouch.New(body)
	bottom := sw.bottomBar()
	// Базовый режим применяется СРАЗУ: расширенные секции скрыты, пока
	// пользователь не включит «Расширенные» (SPEC-MOBILE M13.2).
	sw.applyMobileFilter()
	top := container.NewVBox(search, widget.NewSeparator())
	return container.NewBorder(top, bottom, nil, nil, pane)
}

// mobileBaseGroups — группы БАЗОВОГО набора (SPEC-MOBILE M13.2): всё
// остальное показывается только с включённым «Расширенные».
func mobileBaseGroups() map[cterm.SettingsGroup]bool {
	return map[cterm.SettingsGroup]bool{
		cterm.GroupGeneral:    true,
		cterm.GroupAppearance: true,
		cterm.GroupKeyboard:   true,
	}
}

// mobileGroupsOrder — порядок секций мобильного списка: сначала базовые
// (mobileBaseGroups), затем расширенные, внутри каждой части - порядок
// SettingsGroups(). Такой же порядок использует Super+N/Ctrl+PageUp/PageDown
// (баг 0169: визуальный порядок и навигация должны совпадать).
func mobileGroupsOrder() []cterm.SettingsGroup {
	base := mobileBaseGroups()
	groups := cterm.SettingsGroups()
	out := make([]cterm.SettingsGroup, 0, len(groups))
	for _, g := range groups {
		if base[g] {
			out = append(out, g)
		}
	}
	for _, g := range groups {
		if !base[g] {
			out = append(out, g)
		}
	}
	return out
}

// applyMobileFilter показывает секции по поиску и режиму «базовый/
// расширенный». Поиск ищет по названию/ключу настройки и по названию
// секции; внутри найденной секции строки не скрываются (v1).
func (sw *settingsWindow) applyMobileFilter() {
	if sw == nil || sw.mobileBox == nil {
		return
	}
	query := ""
	if sw.mobileSearch != nil {
		query = strings.ToLower(strings.TrimSpace(sw.mobileSearch.Text))
	}
	advanced := sw.mobileAdvanced != nil && sw.mobileAdvanced.Checked
	base := mobileBaseGroups()
	for group, sec := range sw.mobileSections {
		match := query == "" ||
			strings.Contains(strings.ToLower(settingsGroupTitle(group)), query) ||
			groupMatchesQuery(group, query)
		show := match && (advanced || base[group] || query != "")
		if show {
			sec.Show()
		} else {
			sec.Hide()
		}
	}
	if sw.body != nil {
		sw.body.Refresh()
	}
}

// groupMatchesQuery сообщает, есть ли в группе настройка, чьё название или
// ключ содержит query (поиск по настройкам).
func groupMatchesQuery(group cterm.SettingsGroup, query string) bool {
	if query == "" {
		return true
	}
	for _, s := range cterm.SettingsByGroup(group) {
		if strings.Contains(strings.ToLower(s.Key), query) ||
			strings.Contains(strings.ToLower(s.Label), query) {
			return true
		}
	}
	return false
}

// clampf ограничивает значение отрезком [lo, hi].
func clampf(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// groupOf возвращает группу настроек по вкладке окна.
//
// Вкладки добавляются в порядке cterm.SettingsGroups(), поэтому индекс
// вкладки - индекс группы (подписи переводятся и для поиска не годятся).
func (sw *settingsWindow) groupOf(item *container.TabItem) cterm.SettingsGroup {
	groups := cterm.SettingsGroups()
	for i, it := range sw.tabs.Items {
		if it == item && i < len(groups) {
			return groups[i]
		}
	}
	if item != nil {
		return cterm.SettingsGroup(item.Text)
	}
	return cterm.SettingsGroup("")
}

// loadThemeDraft загружает тему по имени в редактор «Цветов» и в
// образец, НЕ трогая терминал: выбор схемы на вкладке «Внешний вид» и на
// вкладке «Цвета» - один и тот же черновик (баг 0051).
func (sw *settingsWindow) loadThemeDraft(name string) {
	th, err := cterm.ResolveTheme(cterm.ThemeConfig{Name: name})
	if err != nil {
		return
	}
	sw.theme = th
	sw.themeLoading = true
	if sw.themeSelect != nil {
		sw.themeSelect.SetSelected(name)
	}
	sw.themeLoading = false
	if sw.themeName != nil {
		sw.themeName.SetText(name)
	}
	if sw.built[cterm.GroupColors] {
		sw.refreshTheme()
	}
}

// cancel закрывает окно и отбрасывает несохранённые правки (SPEC U2):
// к терминалу ничего не применялось, поэтому откатывать нечего, кроме
// черновика цветов в редакторе темы.
// closeWindow закрывает окно настроек: встроенное (overlay) или отдельное.
func (sw *settingsWindow) closeWindow() {
	if sw.onClose != nil {
		fn := sw.onClose
		sw.onClose = nil
		fn()
		return
	}
	if sw.win != nil {
		sw.win.Close()
	}
}

func (sw *settingsWindow) cancel() {
	sw.theme = sw.themeBase.Clone()
	if err := sw.theme.Build(); err != nil {
		sw.theme = sw.themeBase
	}
	sw.closeWindow()
}

// reset загружает умолчания в форму ТОЛЬКО текущей вкладки (SPEC U2
// «КОНТРАКТ КНОПОК» п.1): значения этой вкладки возвращаются к умолчаниям
// программы, настройки прочих вкладок не меняются, файл и терминал не
// трогаются - умолчания попадают в cterm.yaml и в интерфейс по
// «Применить»/«ОК» (баг 0153: раньше «Сброс» сбрасывал все вкладки).
func (sw *settingsWindow) reset() {
	group := sw.currentGroup()
	def := cterm.DefaultConfig()
	for _, s := range cterm.SettingsByGroup(group) {
		sw.setValue(s.Key, s.Value(&def))
	}
	if group == cterm.GroupColors {
		// Цвета живут в файле темы, а не в cterm.yaml: «Сброс» на этой
		// вкладке возвращает черновик редактора к последней применённой
		// теме (запись файла - по «Применить»/«ОК», как и всё остальное).
		sw.theme = sw.themeBase.Clone()
		sw.refreshTheme()
	}
	sw.setStatus(lang.L("Defaults loaded for this tab - press Apply to save"))
}

// currentGroup возвращает группу настроек видимой вкладки: кнопка «Сброс»
// действует только на неё (SPEC U2 «КОНТРАКТ КНОПОК» п.1). Если вкладок
// ещё нет - первая группа: с неё окно начинается.
func (sw *settingsWindow) currentGroup() cterm.SettingsGroup {
	groups := cterm.SettingsGroups()
	if sw.tabs == nil {
		return groups[0]
	}
	if g := sw.groupOf(sw.tabs.Selected()); g != "" {
		return g
	}
	return groups[0]
}

// settingsGroupTitle возвращает подпись вкладки окна настроек (SPEC Q9).
//
// Строки перечислены литералами, а не через lang.L(string(group)): тест
// полноты переводов находит ключи в исходниках, а значение-переменная ему
// не видна.
func settingsGroupTitle(group cterm.SettingsGroup) string {
	switch group {
	case cterm.GroupGeneral:
		return lang.L("General")
	case cterm.GroupAppearance:
		return lang.L("Appearance")
	case cterm.GroupColors:
		return lang.L("Colors")
	case cterm.GroupKeyboard:
		return lang.L("Keyboard")
	case cterm.GroupTabs:
		return lang.L("Tabs")
	case cterm.GroupLayout:
		return lang.L("Layout")
	case cterm.GroupState:
		return lang.L("State")
	case cterm.GroupCompatibility:
		return lang.L("Compatibility")
	case cterm.GroupAdvanced:
		return lang.L("Advanced")
	}
	return string(group)
}

// buildPage строит страницу вкладки при первом её показе.
//
// Лениво потому, что полное построение окна (все вкладки сразу) занимает
// заметное время: 69 строк формы, списки шрифтов (~70 значений) и тем,
// редактор палитры. Пользователь всё равно видит только одну вкладку.
func (sw *settingsWindow) buildPage(group cterm.SettingsGroup, item *container.TabItem) {
	if item == nil || sw.built[group] {
		return
	}
	sw.built[group] = true
	page := sw.page(group)
	// Отступ СПРАВА внутри прокручиваемого содержимого: полоса прокрутки
	// Fyne рисуется поверх правого края и перекрывала кнопки записи
	// сочетаний на вкладке «Клавиатура» (замечание пользователя
	// 2026.11.20).
	page = withScrollbarGutter(page)
	item.Content = container.NewPadded(container.NewVScroll(page))
	sw.tabs.Refresh()
}

// scrollbarGutter - ширина резервируемого поля под полосу прокрутки (px).
const scrollbarGutter = 16

// withScrollbarGutter резервирует поле справа, чтобы полоса прокрутки не
// перекрывала элементы формы (кнопки записи сочетаний и т.п.).
func withScrollbarGutter(page fyne.CanvasObject) fyne.CanvasObject {
	gutter := canvas.NewRectangle(color.Transparent)
	gutter.SetMinSize(fyne.NewSize(scrollbarGutter, 0))
	return container.NewBorder(nil, nil, nil, gutter, page)
}

// page собирает содержимое одной вкладки.
func (sw *settingsWindow) page(group cterm.SettingsGroup) fyne.CanvasObject {
	var page fyne.CanvasObject
	if group == cterm.GroupColors {
		// Редактор темы: цвета живут в файле темы, а не в cterm.yaml,
		// поэтому страница строится отдельно (SPEC U2 п.5).
		page = sw.themePage()
	} else {
		list := cterm.SettingsByGroup(group)
		form := widget.NewForm()
		for _, s := range list {
			obj, keyed := sw.entry(s)
			row := &settingsRow{setting: s, obj: obj, keyed: keyed,
				form: keyed}
			switch {
			case group == cterm.GroupKeyboard:
				// Запись сочетания нажатием (SPEC U2 п.7):
				// строка привязок + кнопка «Record».
				row.form = sw.keyboardRow(s, keyed)
			case s.Key == "font.family":
				// Шрифт выбирается целиком диалогом (SPEC W2a): семейство,
				// размер и начертание. В строке - сводка и кнопка, без
				// выпадающего списка семейств (он на 60+ значений не
				// работал по назначению, замечание 2026.11.21).
				row.obj, row.form = sw.fontRow(row.obj)
			case s.Key == "font.file":
				// Путь к файлу шрифта: поле ввода (можно набрать
				// руками) + кнопка файлового диалога (SPEC W2a).
				row.form = sw.fontFileRow(row.form)
			case s.Key == "window.wallpaper":
				// Выбор файла подложки диалогом (SPEC W7, баг 0056):
				// путь к обоине хранится в самом ключе.
				row.form, row.fileForm, row.sync =
					sw.wallpaperRow(s, obj, keyed)
			}
			sw.rows[s.Key] = row
			if !s.Hidden {
				form.Append(s.Label, row.form)
			}
			if row.fileForm != nil {
				form.Append(lang.L("Background file"), row.fileForm)
			}
		}
		page = form
	}
	if group == cterm.GroupAdvanced {
		// Пути, которые использует приложение (SPEC U2 п.10):
		// справочная информация, а не ключи cterm.yaml - поэтому
		// метки, а не поля ввода.
		page = container.NewVBox(page, widget.NewSeparator(),
			widget.NewForm(
				widget.NewFormItem(lang.L("Config file"),
					widget.NewLabel(pathLabel(sw.state.ConfigPath))),
				widget.NewFormItem(lang.L("Window state"),
					widget.NewLabel(pathLabel(sw.state.StatePath))),
				widget.NewFormItem(lang.L("Themes"),
					widget.NewLabel(pathLabel(cterm.ThemeDir()))),
			))
	}
	if group == cterm.GroupState {
		// Кнопка «сбросить состояние»: удаляет файл состояния окна
		// (SPEC C8/U2), конфигурацию и темы не трогает.
		page = container.NewVBox(page, widget.NewSeparator(),
			container.NewHBox(
				newKeyedButton(lang.L("Reset window state"), sw.escCancel,
					sw.resetState),
				widget.NewLabel(lang.L("removes ")+sw.state.StatePath)))
	}
	return page
}

// themePage - вкладка «Цвета»: редактор палитры темы с предпросмотром.
//
// Изменения сразу видны в терминале (живой предпросмотр), но в cterm.yaml
// попадают только после «Save theme» (имя темы) и Apply.
func (sw *settingsWindow) themePage() fyne.CanvasObject {
	// Выпадающий список тем (SPEC U2 п.5): выбрать готовую тему для
	// правки, а не набирать имя руками.
	names := cterm.ThemeNames()
	if sw.theme.Name != "" && !containsString(names, sw.theme.Name) {
		names = append(names, sw.theme.Name)
	}
	innerSel := &widget.Select{Options: names, PlaceHolder: "—"}
	themeSel := newKeyedSelect(innerSel, sw.enterOK)
	// Сначала выбор, потом обработчик: иначе SetSelected во время
	// построения страницы вызывал loadTheme с ещё не созданными полями.
	themeSel.SetSelected(sw.theme.Name)
	themeSel.OnChanged = func(v string) { sw.loadTheme(v) }
	sw.themeSelect = themeSel

	name := newKeyedEntry(sw.enterOK, false)
	name.SetText(sw.cfg.Theme.Name)
	name.SetPlaceHolder("Theme name")
	sw.themeName = name

	saveBtn := newKeyedButton(lang.L("Save theme"), sw.escCancel,
		func() { sw.saveTheme() })
	exportBtn := newKeyedButton(lang.L("Export…"), sw.escCancel,
		func() { sw.exportTheme() })
	importBtn := newKeyedButton(lang.L("Import…"), sw.escCancel,
		func() { sw.importTheme() })
	exportBtn.Importance = widget.LowImportance
	importBtn.Importance = widget.LowImportance
	reloadBtn := newKeyedButton(lang.L("Reload"), sw.escCancel, func() {
		sw.theme = sw.themeBase.Clone()
		sw.refreshTheme()
		sw.setStatus(lang.L("Theme reloaded"))
	})
	reloadBtn.Importance = widget.LowImportance

	form := widget.NewForm()
	for _, slot := range cterm.ThemeSlots() {
		slot := slot
		entry := newKeyedEntry(sw.enterOK, false)
		entry.SetText(cterm.FormatColor(slot.Get(&sw.theme)))
		swatch := canvas.NewRectangle(slot.Get(&sw.theme))
		swatch.SetMinSize(fyne.NewSize(24, 16))
		entry.OnChanged = func(v string) {
			c, err := cterm.ParseColor(v)
			if err != nil {
				sw.setStatus(lang.L("Error: ") + err.Error())
				return
			}
			slot.Set(&sw.theme, c)
			if err := sw.theme.Build(); err != nil {
				sw.setStatus(lang.L("Error: ") + err.Error())
				return
			}
			swatch.FillColor = c
			swatch.Refresh()
			// Терминал не трогаем: правка цветов - черновик до
			// «Применить»/«ОК» (баг 0051); пользователь видит её в
			// образце (refreshPreview).
			sw.refreshPreview()
			sw.setStatus("")
		}
		// Кнопка выбора цвета: hex-поле остаётся основным способом ввода,
		// а «…» открывает диалог с ползунками (SPEC U2 п.5).
		pick := newKeyedButton("…", sw.escCancel, func() {
			c := slot.Get(&sw.theme)
			showColorPicker(sw.win, slot.Label+" "+lang.L("color"), c,
				func(chosen color.RGBA) {
					entry.SetText(cterm.FormatColor(chosen))
				})
		})
		pick.Importance = widget.LowImportance
		sw.themeRows[slot.Key] = entry
		form.Append(slot.Label,
			container.NewBorder(nil, nil, swatch, pick, entry))
	}

	head := container.NewVBox(
		widget.NewForm(
			widget.NewFormItem(lang.L("Theme"), themeSel),
			widget.NewFormItem(lang.L("Save as"), name),
		),
		container.NewHBox(saveBtn, reloadBtn, importBtn, exportBtn),
		sw.previewArea(),
		widget.NewSeparator(),
	)
	return container.NewVBox(head, form)
}

// exportTheme сохраняет тему в выбранный файл (SPEC U2 п.5).
func (sw *settingsWindow) exportTheme() {
	showThemePath(sw.win, lang.L("Export theme to file"),
		themeExportPath(sw.themeName.Text), sw.exportThemeTo)
}

// importTheme читает тему из выбранного файла в редактор (SPEC U2 п.5).
//
// В cterm.yaml по-прежнему попадает только имя темы: импорт меняет то,
// что видно в редакторе и в терминале (живой предпросмотр), а сохранение -
// кнопкой «Save theme».
func (sw *settingsWindow) importTheme() {
	showThemePath(sw.win, lang.L("Import theme from file"),
		themeExportPath(sw.themeName.Text), sw.importThemeFrom)
}

// saveGeometry запоминает размер и позицию окна настроек (SPEC U2/C8).
//
// Пишется в App.SettingsGeometry, а в файл состояния попадает при
// закрытии терминала (общая атомарная запись) - иначе окно настроек
// перезаписывало бы файл, не зная свежей геометрии главного окна.
func (sw *settingsWindow) saveGeometryOnce() {
	if sw.geometrySaved {
		return
	}
	sw.geometrySaved = true
	sw.saveGeometry()
}

func (sw *settingsWindow) saveGeometry() {
	g := cterm.SettingsGeometry{}
	if size := sw.win.Canvas().Size(); size.Width > 0 && size.Height > 0 {
		g.Width = int(size.Width)
		g.Height = int(size.Height)
	}
	// Позиция - по ЗАГОЛОВКУ окна настроек: при открытой справке
	// WindowPositionOfOther мог вернуть позицию ДРУГОГО окна (баг
	// 2026.11.20: «сломали сохранение позиции окна с настройками»).
	if x, y, err := windowPositionByTitle(sw.win); err == nil {
		g.X, g.Y, g.PositionKnown = x, y, true
	}
	sw.state.SettingsGeometry =
		sw.state.Config.FilterSettingsGeometry(g)
}

// exportThemeTo сохраняет тему в файл и сообщает результат в строке
// состояния (отдельный метод - чтобы это можно было проверить без
// диалога).
func (sw *settingsWindow) exportThemeTo(path string) {
	if err := cterm.SaveThemeFile(path, sw.theme); err != nil {
		sw.setStatus(lang.L("Error: ") + err.Error())
		return
	}
	sw.setStatus(lang.L("Theme exported to ") + path)
}

// loadTheme загружает тему по имени в редактор «Цветов» (SPEC U2 п.5).
//
// Тема загружается в редактор и в образец; к терминалу она попадает
// только по «Применить»/«ОК» (баг 0051), в cterm.yaml - только её имя.
func (sw *settingsWindow) loadTheme(name string) {
	if sw.themeLoading {
		return
	}
	sw.themeLoading = true
	defer func() { sw.themeLoading = false }()

	th, err := cterm.ResolveTheme(cterm.ThemeConfig{Name: name})
	if err != nil {
		sw.setStatus(lang.L("Error: ") + err.Error())
		return
	}
	sw.theme = th
	// Выбор темы - это и есть настройка theme.name: без записи в
	// конфигурацию Apply/OK сохранял ПРЕЖНЮЮ тему и живой предпросмотр
	// отменялся (баг 0043).
	sw.cfg.Theme.Name = name
	sw.cfg.Theme.File = ""
	if sw.themeName != nil {
		sw.themeName.SetText(name)
	}
	// SetSelected здесь НЕ вызываем: loadTheme вызывается из OnChanged
	// самого списка, и повторный SetSelected внутри обработчика подвешивал
	// окно (баг 0037). Список уже показывает выбранную тему.
	sw.refreshTheme()
	sw.setStatus(lang.L("Theme ") + name + lang.L(" loaded"))
}

// importThemeFrom читает тему из файла в редактор (и в терминал).
func (sw *settingsWindow) importThemeFrom(path string) {
	th, err := cterm.LoadThemeFile(path)
	if err != nil {
		sw.setStatus(lang.L("Error: ") + err.Error())
		return
	}
	sw.theme = th
	if th.Name != "" {
		if err := cterm.ValidThemeName(th.Name); err != nil {
			sw.setStatus(lang.L("Error: ") + err.Error())
			return
		}
		// Импорт тоже меняет настройку: иначе Apply вернул бы прежнюю
		// тему (баг 0043).
		sw.cfg.Theme.Name = th.Name
		sw.cfg.Theme.File = ""
		sw.themeName.SetText(th.Name)
		if sel := sw.themeSelect; sel != nil {
			// Вне обработчика выбора: SetSelected синхронно вызывает
			// OnChanged, и повторный вход в список подвешивал окно
			// (баг 0037). Откладываем на следующий кадр.
			fyne.Do(func() { sel.SetSelected(th.Name) })
		}
	}
	if err := sw.theme.Build(); err != nil {
		sw.setStatus(lang.L("Error: ") + err.Error())
		return
	}
	sw.refreshTheme()
	sw.setStatus(lang.L("Theme imported from ") + path)
}

// previewWord - слово образца и ключ слота темы, которым оно красится.
//
// Ключ тот же, что у поля редактора цветов ("normal.1", "bright.5", ...),
// поэтому образец и таблица цветов не могут разойтись: источник один -
// cterm.ThemeSlots. Пустой ключ - цвет текста по умолчанию (Foreground).
type previewWord struct {
	text *canvas.Text
	key  string
}

// previewArea - образец текста в текущих цветах темы.
//
// Каждое слово нарисовано своим цветом палитры, а не вся строка одним:
// строка «red green blue yellow» целиком красным (Normal[1]) выглядела как
// ошибка вывода цветов, хотя показывала ровно один слот.
func (sw *settingsWindow) previewArea() fyne.CanvasObject {
	bg := canvas.NewRectangle(sw.theme.Background)
	bg.SetMinSize(fyne.NewSize(360, 100))

	word := func(text, key string) previewWord {
		return previewWord{text: canvas.NewText(text, sw.theme.Foreground), key: key}
	}
	rows := [][]previewWord{
		{word("cterm  preview  0123456789", "")},
		{
			word("red", "normal.1"),
			word("green", "normal.2"),
			word("yellow", "normal.3"),
			word("blue", "normal.4"),
		},
		{
			word("bright:", ""),
			word("magenta", "bright.5"),
			word("cyan", "bright.6"),
			word("white", "bright.7"),
		},
	}

	sw.previewWords = nil
	rowObjs := make([]fyne.CanvasObject, 0, len(rows))
	for _, row := range rows {
		items := make([]fyne.CanvasObject, 0, len(row))
		for _, w := range row {
			items = append(items, w.text)
			sw.previewWords = append(sw.previewWords, w)
		}
		rowObjs = append(rowObjs, container.NewHBox(items...))
	}
	box := container.NewStack(bg, container.NewPadded(container.NewVBox(rowObjs...)))
	sw.preview = container.NewStack(box)
	sw.refreshPreview()
	return sw.preview
}

// refreshPreview перерисовывает образец под текущую тему.
func (sw *settingsWindow) refreshPreview() {
	if sw.preview == nil {
		return
	}
	// Цвета берём из описаний полей редактора (cterm.ThemeSlots):
	// отдельной таблицы «ключ -> цвет» не заводим.
	slots := cterm.ThemeSlots()
	for _, w := range sw.previewWords {
		c := sw.theme.Foreground
		if w.key != "" {
			for _, s := range slots {
				if s.Key == w.key {
					c = s.Get(&sw.theme)
					break
				}
			}
		}
		w.text.Color = c
		w.text.Refresh()
	}
	if bg, ok := sw.preview.Objects[0].(*fyne.Container); ok {
		if rect, ok := bg.Objects[0].(*canvas.Rectangle); ok {
			rect.FillColor = sw.theme.Background
			rect.Refresh()
		}
	}
}

// refreshTheme обновляет поля цветов из темы.
func (sw *settingsWindow) refreshTheme() {
	for _, slot := range cterm.ThemeSlots() {
		if e := sw.themeRows[slot.Key]; e != nil {
			e.SetText(cterm.FormatColor(slot.Get(&sw.theme)))
		}
	}
	sw.refreshPreview()
}

// resetState удаляет файл состояния окна (размер, позиция, прозрачность,
// полноэкранный режим): после перезапуска действуют значения из
// конфигурации (SPEC C8).
func (sw *settingsWindow) resetState() {
	if err := cterm.ResetState(sw.state.StatePath); err != nil {
		sw.setStatus(lang.L("Error: ") + err.Error())
		return
	}
	sw.state.StateFound = false
	sw.state.WindowState = cterm.WindowState{}
	sw.setStatus(lang.L("Window state reset: ") + sw.state.StatePath)
}

// saveTheme сохраняет отредактированную тему в каталог пользовательских
// тем и выбирает её в конфигурации (в cterm.yaml попадёт при Apply).
func (sw *settingsWindow) saveTheme() {
	name := sw.themeName.Text
	path, err := cterm.SaveTheme(name, sw.theme)
	if err != nil {
		sw.setStatus(lang.L("Error: ") + err.Error())
		return
	}
	sw.cfg.Theme.Name = name
	sw.cfg.Theme.File = ""
	sw.themeBase = sw.theme.Clone()
	sw.setStatus(lang.L("Theme saved to ") + path)
}

// entry строит элемент управления для настройки.
//
// Первый результат - сам виджет (по нему refresh обновляет значение после
// Cancel/Reset), второй - обёртка с перехватом Esc/Enter (SPEC U2): она
// стоит в форме и получает фокус.
func (sw *settingsWindow) entry(s cterm.Setting) (fyne.CanvasObject,
	fyne.CanvasObject) {

	value := s.Value(&sw.cfg)
	switch s.Kind {
	case cterm.SettingBool:
		check := newKeyedCheck("", sw.enterOK, func(on bool) {
			sw.setValue(s.Key, strconv.FormatBool(on))
		})
		check.SetChecked(value == "true")
		check.sc = sw.shortcut
		return check.Check, check
	case cterm.SettingEnum:
		options := s.Options
		if value == "" && len(options) > 0 {
			// Незаданное значение показываем первым вариантом, а не
			// пустой строкой: иначе список выглядит «невыбранным», а
			// Fyne ищет перевод заглушки и пишет ошибку в журнал.
			value = options[0]
		}
		if !containsString(options, value) {
			// Текущее значение не из списка (например, путь к файлу
			// обоев): добавляем его, чтобы форма не «теряла» настройку.
			options = append(append([]string(nil), options...), value)
		}
		// Свой Select вместо widget.NewSelect: тот в конструкторе берёт
		// заглушку из перевода "(Select one)", которого нет для русского
		// языка, и пишет ошибку в журнал на КАЖДЫЙ список (баг 0031).
		inner := &widget.Select{
			Options:     options,
			PlaceHolder: "—",
			OnChanged:   func(v string) { sw.setValue(s.Key, v) },
		}
		// Esc - «Отмена», Enter - «ОК» (как у полей): раскрытый список
		// перехватывает клавиши сам (guard overlayOpen), а на закрытом
		// списке Enter сохраняет настройки (замечание пользователя
		// 2026.11.20: после выбора темы Enter «ничего не делал»).
		sel := newKeyedSelect(inner, sw.enterOK)
		sel.sc = sw.shortcut
		sel.SetSelected(value)
		return inner, sel
	default:
		e := newKeyedEntry(sw.enterOK, false)
		e.sc = sw.shortcut
		e.SetText(value)
		if s.Help != "" {
			e.SetPlaceHolder(s.Help)
		}
		e.OnChanged = func(v string) { sw.setValue(s.Key, v) }
		return e.Entry, e
	}
}

// keyboardRow добавляет к строке привязок кнопку записи сочетания.
//
// Кнопка открывает диалог записи (capture.go) и дописывает записанное
// сочетание к строке: поле остаётся обычным текстом, поэтому значение
// можно править и руками.
func (sw *settingsWindow) keyboardRow(s cterm.Setting,
	entry fyne.CanvasObject) fyne.CanvasObject {

	field, ok := entry.(*keyedEntry)
	if !ok {
		return entry
	}
	record := newKeyedButtonWithIcon("", theme.MediaRecordIcon(),
		sw.escCancel, func() {
			showBindingCapture(sw.win, s.Label, func(b fyneterm.Binding) {
				field.SetText(addBinding(field.Text, b.String()))
			})
		})
	record.Importance = widget.LowImportance
	return container.NewBorder(nil, nil, nil, record, field)
}

// fontRow - строка шрифта в форме «Внешний вид»: сводка действующего
// шрифта и кнопка «Выбрать…» (SPEC W2a).
//
// Отдельного выпадающего списка семейств в форме НЕТ: список системных
// семейств - 60+ значений (включая варианты Nerd Font), т.е. в узкой
// строке он был нерабочим; выбор целиком делает диалог. Размер и
// начертание тоже редактируются ТОЛЬКО в диалоге (строки font.size /
// font.style помечены cterm.Setting.Hidden) - иначе поля дублировались
// на форме и в диалоге (замечание пользователя 2026.11.21).
//
// Возвращает (сводка, строка формы): сводку держит settingsRow.obj,
// чтобы refresh() обновлял её после «ОК» диалога.
func (sw *settingsWindow) fontRow(_ fyne.CanvasObject) (
	fyne.CanvasObject, fyne.CanvasObject) {

	summary := widget.NewLabel(sw.fontSummaryText())
	summary.Truncation = fyne.TextTruncateEllipsis
	choose := newKeyedButton(lang.L("Choose…"), sw.escCancel, func() {
		sw.showFontDialog()
	})
	choose.Importance = widget.LowImportance
	return summary, container.NewBorder(nil, nil, nil, choose, summary)
}

// fontSummaryText - сводка шрифта для строки формы: семейство, размер,
// начертание (то, чем диалог управляет).
func (sw *settingsWindow) fontSummaryText() string {
	font := sw.cfg.Font
	style := font.Style
	if style == "" {
		style = "regular"
	}
	return fmt.Sprintf("%s · %s pt · %s", font.Family,
		strconv.FormatFloat(font.Size, 'f', -1, 64), style)
}

// fontFileRow добавляет к строке «Файл шрифта» кнопку файлового
// диалога: путь можно и набрать руками, и выбрать в диалоге (замечание
// пользователя 2026.11.21).
func (sw *settingsWindow) fontFileRow(field fyne.CanvasObject) fyne.CanvasObject {
	browse := newKeyedButtonWithIcon(lang.L("Choose…"),
		theme.FolderOpenIcon(), sw.escCancel, func() { sw.chooseFontFile() })
	browse.Importance = widget.LowImportance
	return container.NewBorder(nil, nil, nil, browse, field)
}

// fontStartDir выбирает каталог шрифтов для первого открытия диалога.
func fontStartDir(file, goos string) string {
	if file != "" {
		return pickerStartDirFor(file)
	}
	if goos == "windows" {
		if local := os.Getenv("LOCALAPPDATA"); filepath.IsAbs(local) {
			if dir := filepath.Join(local, "Microsoft", "Windows", "Fonts"); pickerIsDir(dir) {
				return dir
			}
		}
		for _, key := range []string{"WINDIR", "SystemRoot"} {
			root := os.Getenv(key)
			if dir := filepath.Join(root, "Fonts"); filepath.IsAbs(root) && pickerIsDir(dir) {
				return dir
			}
		}
	} else {
		if home, err := os.UserHomeDir(); err == nil {
			if dir := filepath.Join(home, ".fonts"); pickerIsDir(dir) {
				return dir
			} else if pickerIsDir("/usr/share/fonts") {
				return "/usr/share/fonts"
			}
		}
	}
	return pickerStartDirFor(file)
}

// chooseFontFile открывает диалог выбора файла шрифта (*.ttf/*.otf/*.ttc).
//
// Выбранный путь попадает в поле строки (его OnChanged запишет значение в
// рабочую конфигурацию), поэтому «Отмена» диалога ничего не меняет.
func (sw *settingsWindow) chooseFontFile() {
	if sw.win == nil {
		return
	}
	start := fontStartDir(sw.cfg.Font.File, runtime.GOOS)
	openFontFilePicker(sw.win, start, func(path string) {
		if row, ok := sw.rows["font.file"]; ok {
			if e, ok := row.obj.(*widget.Entry); ok {
				e.SetText(path)
			}
		}
		sw.setValue("font.file", path)
		sw.setStatus(lang.L("Font file: ") + path)
	})
}

// showFontDialog открывает диалог выбора шрифта (SPEC W2a).
//
// Диалог собран ТОЛЬКО из штатных виджетов Fyne (Form/Select/Entry/Label +
// modal popup) - без своего «виджета клавиатуры шрифтов». Пакет
// fyne.io/fyne/v2/dialog НЕ используется: он тянет внешнюю зависимость
// fancyfs (см. filepick.go), поэтому диалог делается так же, как выбор
// цвета/файла в этом окне. «ОК» применяет выбор к рабочей конфигурации
// (в файл и на терминал - по «Применить»/«ОК» окна настроек), «Отмена»
// ничего не меняет.
func (sw *settingsWindow) showFontDialog() {
	if sw.win == nil {
		return
	}
	d := &fontDialog{sw: sw}
	d.build(sw.win)
	openFontDialog = d
}

// fontDialog - состояние диалога выбора шрифта (SPEC W2a).
//
// Состояние отделено от виджетов (как у colorPicker/filePicker): образец,
// поле размера и кнопки [+] [-] проверяются юнит-тестами без разбора
// дерева модального окна.
type fontDialog struct {
	sw *settingsWindow

	// families - список семейств; familyName - выбранное (список ниже
	// рисует каждое имя своим шрифтом, поэтому widget.Select не годится).
	families   []string
	familyName string
	familyList *keyedList

	size  *keyedEntry
	style *keyedSelect

	// minus/plus - кнопки шага размера (проверяются нажатием в тестах).
	minus *keyedButton
	plus  *keyedButton

	// sample - образец текста; TextSize меняется вместе с размером,
	// поэтому видно, как шрифт смотрится на тестовой фразе.
	sample *canvas.Text

	// listSpacer/sampleSpacer - «распорки» под список семейств и образец:
	// их высота считается от площади диалога (баг 0141: фиксированные
	// 165/78 px оставляли пустое место и показывали 3-4 строки списка).
	listSpacer   *canvas.Rectangle
	sampleSpacer *canvas.Rectangle

	// dlg - модальное окно диалога (общий конструктор, dialog.go).
	dlg *appDialog
}

// openFontDialog - диалог шрифта, открытый showFontDialog (nil - нет).
var openFontDialog *fontDialog

// build собирает диалог и подписывает обработчики.
func (d *fontDialog) build(win fyne.Window) {
	sw := d.sw
	d.families = cterm.FontFamilies()
	if len(d.families) == 0 {
		d.families = []string{sw.cfg.Font.Family}
	}
	d.familyName = sw.cfg.Font.Family
	if d.familyName == "" {
		d.familyName = d.families[0]
	}

	// Esc = «Отмена», Enter = OK (применить шрифт) — SPEC U13.
	keys := newDialogKeys(d.cancel, d.accept)
	// Список семейств: каждое имя нарисовано СВОИМ шрифтом
	// (canvas.Text.FontSource), поэтому видно, как выглядит начертание,
	// ещё до выбора (замечание пользователя 2026.11.21). Widget.Select
	// так не умеет: его пункты рисуются шрифтом темы.
	d.familyList = newKeyedList(keys.handle,
		func() int { return len(d.families) },
		newFontFamilyRow,
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			if id < 0 || id >= len(d.families) {
				return
			}
			d.updateFamilyRow(obj, d.families[id])
		})
	d.familyList.OnSelected = func(id widget.ListItemID) {
		if id < 0 || id >= len(d.families) {
			return
		}
		d.selectFamily(d.families[id])
	}

	d.size = newKeyedEntry(keys.handle, false)
	d.size.SetText(strconv.FormatFloat(sw.cfg.Font.Size, 'f', -1, 64))
	cur := sw.cfg.Font.Style
	if cur == "" {
		cur = "regular"
	}
	d.style = newKeyedSelect(&widget.Select{
		Options:     []string{"regular", "bold", "italic", "bold-italic"},
		PlaceHolder: "—",
	}, keys.handle)
	d.style.SetSelected(cur)

	// Образец - canvas.Text, а НЕ Label: размер и СЕМЕЙСТВО у Label
	// задаёт тема, поэтому «14» и «28» и разные шрифты выглядели
	// одинаково. TextSize и FontSource меняются сразу.
	d.sample = canvas.NewText(
		lang.L("Sample: The quick brown fox 0123 {} [] <>"),
		theme.Color(theme.ColorNameForeground))
	d.sample.TextStyle = fontTextStyle(cur)
	d.updateSample()

	// Образец бывает шире диалога (кириллица на 72 pt); область с
	// прокруткой не даёт модальному окну раздуться и показывает остаток.
	d.sampleSpacer = canvas.NewRectangle(color.Transparent)
	// Образец прижат к ВЕРХУ области (пустое место под ним, а не над
	// текстом) и без прокрутки: прокрутка центрировала строку и она
	// «висела» внизу пустого прямоугольника (баг 0141).
	sampleArea := container.NewStack(d.sampleSpacer,
		container.NewVBox(container.NewPadded(d.sample)))

	d.listSpacer = canvas.NewRectangle(color.Transparent)
	familyArea := container.NewStack(d.listSpacer, d.familyList)

	d.size.OnChanged = func(string) { d.updateSample() }
	d.style.OnChanged = func(v string) {
		d.sample.TextStyle = fontTextStyle(v)
		d.updateSample()
	}

	// Кнопки [+] [-] одной высоты с полем: без GridWrap они выходили
	// узкими полосками и в них было трудно попасть мышью.
	d.minus = newKeyedButton("−", keys.handle, func() { d.step(-1) })
	d.plus = newKeyedButton("+", keys.handle, func() { d.step(1) })
	d.minus.Importance = widget.LowImportance
	d.plus.Importance = widget.LowImportance
	minus, plus := d.minus, d.plus
	btnSize := fyne.NewSize(44, 36)
	sizeBox := container.NewHBox(
		container.NewGridWrap(btnSize, minus),
		container.NewGridWrap(fyne.NewSize(96, 36), d.size),
		container.NewGridWrap(btnSize, plus),
		layout.NewSpacer(),
	)

	form := widget.NewForm(
		widget.NewFormItem(lang.L("Font size (pt)"), sizeBox),
		widget.NewFormItem(lang.L("Font style"), d.style),
	)
	okBtn := newKeyedButton(lang.L("OK"), keys.handle, d.accept)
	cancelBtn := newKeyedButton(lang.L("Cancel"), keys.handle, d.cancel)
	cancelBtn.Importance = widget.LowImportance
	body := container.NewVBox(
		widget.NewLabel(lang.L("Font family")),
		familyArea,
		form,
		widget.NewSeparator(),
		widget.NewLabel(lang.L("Sample")),
		sampleArea,
	)
	// Общий конструктор диалогов (баг 0139): размер от канвы, тело в
	// прокрутке, кнопки всегда видны, на планшете — не под клавиатурой.
	// Список семейств показываем не меньше пяти строк: на тач-экране
	// строка из темы уже крупная, иначе листать нечего.
	d.dlg = showAppDialog(win, dialogOpts{
		Title:   lang.L("Font"),
		Buttons: []fyne.CanvasObject{cancelBtn, okBtn},
		Width:   560,
		Height:  520,
		MinBody: 380,
		Grow:    true,
		Keys:    keys,
	}, body)
	d.layoutAreas()

	// Начальное выделение - текущее семейство (подсветка строки).
	d.familyList.Select(d.indexOfFamily(d.familyName))
	// Фокус на список семейств: Esc/Enter работают сразу после открытия
	// (SPEC U13), а стрелки листают список.
	if win != nil && win.Canvas() != nil {
		win.Canvas().Focus(d.familyList)
	}
}

// layoutAreas распределяет площадь диалога между списком семейств и
// образцом: список — половина, образец — треть прокручиваемого тела.
// Иначе на планшете список показывал 3-4 строки, а образец — одну строку
// в огромной пустой области (баг 0141).
func (d *fontDialog) layoutAreas() {
	if d == nil || d.dlg == nil || d.listSpacer == nil ||
		d.sampleSpacer == nil {
		return
	}
	bodyH := d.dlg.size.Height - 120 // заголовок/кнопки/формула - приблизительно
	if bodyH < 240 {
		bodyH = 240
	}
	// Список — основная площадь, образцу хватает двух-трех строк:
	// пустая «половина экрана» под одной строкой выглядела как ошибка
	// (баг 0141).
	d.listSpacer.SetMinSize(fyne.NewSize(0, bodyH*0.68))
	d.sampleSpacer.SetMinSize(fyne.NewSize(0, bodyH*0.16))
	d.listSpacer.Refresh()
	d.sampleSpacer.Refresh()
	if d.dlg.scroll != nil {
		d.dlg.scroll.Refresh()
	}
}

// newFontFamilyRow создаёт строку списка семейств: подложка (подсветка
// выбранной строки) и текст, который рисуется шрифтом своего семейства.
func newFontFamilyRow() fyne.CanvasObject {
	bg := canvas.NewRectangle(color.Transparent)
	text := canvas.NewText("", theme.Color(theme.ColorNameForeground))
	text.TextSize = theme.Size(theme.SizeNameText)
	return container.NewStack(bg, container.NewPadded(text))
}

// indexOfFamily возвращает индекс семейства в списке (-1 - нет такого).
func (d *fontDialog) indexOfFamily(name string) int {
	for i, family := range d.families {
		if family == name {
			return i
		}
	}
	return 0
}

// updateFamilyRow заполняет строку списка: имя семейства - его же
// шрифтом, выбранная строка подсвечена.
func (d *fontDialog) updateFamilyRow(obj fyne.CanvasObject, family string) {
	row, ok := obj.(*fyne.Container)
	if !ok || len(row.Objects) != 2 {
		return
	}
	bg, ok := row.Objects[0].(*canvas.Rectangle)
	if !ok {
		return
	}
	padded, ok := row.Objects[1].(*fyne.Container)
	if !ok || len(padded.Objects) == 0 {
		return
	}
	text, ok := padded.Objects[0].(*canvas.Text)
	if !ok {
		return
	}
	text.Text = family
	// Имя СВОИМ шрифтом; нет файла - остаётся шрифт темы (имя видно).
	text.FontSource = fontSourceFor(family)
	text.TextStyle = fyne.TextStyle{}
	if family == d.familyName {
		bg.FillColor = theme.Color(theme.ColorNameSelection)
		text.Color = theme.Color(theme.ColorNameForeground)
	} else {
		bg.FillColor = color.Transparent
		text.Color = theme.Color(theme.ColorNameForeground)
	}
	bg.Refresh()
	text.Refresh()
}

// selectFamily делает семейство выбранным: подсветка строки и образец
// сразу рисуются этим шрифтом.
func (d *fontDialog) selectFamily(family string) {
	if family == "" {
		return
	}
	d.familyName = family
	if d.familyList != nil {
		d.familyList.Refresh()
	}
	d.updateSample()
}

// updateSample подгоняет образец под текущий размер шрифта. Недописанное
// число (пусто, «1e», точка) образец не меняет.
func (d *fontDialog) updateSample() {
	pt, ok := parseFontSizePt(d.size.Text)
	if !ok {
		return
	}
	d.sample.TextSize = sampleTextSize(pt)
	d.sample.FontSource = fontSourceForStyle(d.familyName, d.style.Selected)
	d.sample.Refresh()
}

// sampleTextSize переводит кегль (pt) в размер образца (логические px):
// учитывает действующий масштаб UI (тема масштабируется сама, а
// canvas.Text — нет) и не опускается ниже 22 px, чтобы образец читался с
// руки на планшете (баг 0141: «пример шрифта явно мелкий»).
func sampleTextSize(pt float64) float32 {
	size := float32(pt) * float32(currentUIScale)
	if size < 22 {
		size = 22
	}
	return size
}

// step меняет размер на delta pt в пределах ключа font.size: кнопки
// [+] [-] дают сразу увидеть результат на образце.
func (d *fontDialog) step(delta float64) {
	pt, ok := parseFontSizePt(d.size.Text)
	if !ok {
		pt = d.sw.cfg.Font.Size
	}
	d.size.SetText(strconv.FormatFloat(clampFontSize(pt+delta), 'f', -1, 64))
}

// accept пишет семейство/размер/начертание в рабочую конфигурацию
// (в файл - по «Применить»/«ОК» окна настроек) и закрывает диалог.
func (d *fontDialog) accept() {
	sw := d.sw
	if v := strings.TrimSpace(d.size.Text); v != "" {
		sw.setValue("font.size", v)
	}
	if d.familyName != "" {
		sw.setValue("font.family", d.familyName)
	}
	if d.style.Selected != "" {
		sw.setValue("font.style", d.style.Selected)
	}
	// Сводка в строке формы показывает новые размер/начертание.
	sw.refresh()
	d.close()
}

// cancel закрывает диалог, ничего не меняя.
func (d *fontDialog) cancel() { d.close() }

// close скрывает диалог и забывает его.
func (d *fontDialog) close() {
	if d.dlg != nil {
		d.dlg.Hide()
	}
	if openFontDialog == d {
		openFontDialog = nil
	}
}

// fontTextStyle переводит начертание в стиль текста Fyne (для образца).
func fontTextStyle(style string) fyne.TextStyle {
	return fyne.TextStyle{
		Bold:   style == "bold" || style == "bold-italic",
		Italic: style == "italic" || style == "bold-italic",
	}
}

// Пределы размера шрифта в диалоге: те же, что у ключа font.size
// (cterm.Setting Min/Max), иначе диалог принял бы значение, которое
// конфигурация отвергнет (fail-closed).
const (
	fontSizeMinPt = 6.0
	fontSizeMaxPt = 72.0
)

// parseFontSizePt разбирает размер шрифта из поля ввода и ограничивает
// его пределами ключа font.size. Второй результат - false, если число
// ещё не набрано (пусто, «1e», точка): образец тогда не меняется.
func parseFontSizePt(text string) (float64, bool) {
	pt, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil {
		return 0, false
	}
	return clampFontSize(pt), true
}

// clampFontSize приводит размер к пределам fontSizeMinPt..fontSizeMaxPt.
func clampFontSize(pt float64) float64 {
	if pt < fontSizeMinPt {
		return fontSizeMinPt
	}
	if pt > fontSizeMaxPt {
		return fontSizeMaxPt
	}
	return pt
}

// wallpaperRowState - состояние строки «Фон» (window.wallpaper): список
// режимов, поле пути к файлу и кнопка выбора файла (SPEC W7, баг 0056).
//
// Путь хранится в самом ключе window.wallpaper (как у флага --wallpaper
// FILE): отдельного ключа в cterm.yaml нет, поэтому выбранный файл виден
// и в конфигурации, и в --wallpaper, и в списке (значение «file»).
type wallpaperRowState struct {
	sw      *settingsWindow
	setting cterm.Setting
	sel     *widget.Select
	path    *keyedEntry

	// updating защищает от рекурсии: SetText и SetSelected вызывают
	// OnChanged, который снова пишет значение в конфигурацию.
	updating bool
}

// sync показывает сохранённый путь в поле.
func (r *wallpaperRowState) sync() {
	r.updating = true
	r.path.SetText(cterm.WallpaperPath(r.sw.cfg.Window.Wallpaper))
	r.updating = false
}

// setPath записывает путь к файлу в конфигурацию и переключает список
// режимов на «file»: подложкой из файла управляет именно путь.
func (r *wallpaperRowState) setPath(p string) {
	p = strings.TrimSpace(p)
	if p == "" {
		return
	}
	r.updating = true
	r.sw.setValue(r.setting.Key, p)
	if r.sel != nil {
		r.sel.SetSelected("file")
	}
	r.updating = false
	r.sync()
	r.sw.setStatus(lang.L("Background file: ") + p)
}

// chooseFile открывает диалог выбора файла подложки.
func (r *wallpaperRowState) chooseFile() *widget.PopUp {
	if r.sw.win == nil {
		return nil
	}
	return showFilePicker(r.sw.win, lang.L("Choose a background image"),
		pickerStartDir(r.sw.cfg.Window.Wallpaper),
		cterm.WallpaperExtensions(), r.setPath, r.cancelPick)
}

// cancelPick возвращает список режимов к сохранённому значению: после
// отказа в диалоге он показывал бы «file», которого в конфигурации нет.
func (r *wallpaperRowState) cancelPick() {
	r.updating = true
	if r.sel != nil {
		r.sel.SetSelected(r.setting.Value(&r.sw.cfg))
	}
	r.updating = false
}

// wallpaperRow - строка «Фон»: список режимов, поле пути и кнопка выбора
// файла. Второй результат - функция синхронизации поля пути после
// Cancel/Reset (settingsRow.sync).
func (sw *settingsWindow) wallpaperRow(s cterm.Setting,
	obj, keyed fyne.CanvasObject) (fyne.CanvasObject, fyne.CanvasObject,
	func()) {

	sel, ok := obj.(*widget.Select)
	r := &wallpaperRowState{sw: sw, setting: s, sel: sel,
		path: newKeyedEntry(sw.enterOK, false)}
	if !ok || sel == nil {
		// Настройка перестала быть списком: строка остаётся как есть.
		return keyed, nil, nil
	}
	r.path.SetPlaceHolder("~/Pictures/wallpaper.png")
	sel.OnChanged = func(v string) {
		if r.updating {
			return
		}
		if v == "file" {
			if cterm.WallpaperPath(sw.cfg.Window.Wallpaper) != "" {
				return // путь уже выбран
			}
			// «file» без пути включается файлом, поэтому сразу
			// предлагаем выбрать его.
			r.chooseFile()
			return
		}
		sw.setValue(s.Key, v)
		r.sync()
	}
	r.path.OnChanged = func(v string) {
		if r.updating || strings.TrimSpace(v) == "" {
			return
		}
		r.setPath(v)
	}
	browse := newKeyedButtonWithIcon(lang.L("Choose…"),
		theme.FolderOpenIcon(), sw.escCancel, func() { r.chooseFile() })
	browse.Importance = widget.LowImportance
	r.sync()
	sw.wallpaper = r
	// «Фон» - список режимов; «Файл фона» - отдельная строка: поле пути и
	// кнопка выбора (замечание пользователя 2026.11.20).
	fileRow := container.NewBorder(nil, nil, nil, browse, r.path)
	return keyed, fileRow, r.sync
}

// setValue применяет значение к рабочей копии и (если настройка Live)
// сразу проверяет его на терминале - с ошибкой в строке состояния.
func (sw *settingsWindow) setValue(key, value string) {
	for _, s := range cterm.Settings() {
		if s.Key != key {
			continue
		}
		if err := s.Apply(&sw.cfg, value); err != nil {
			sw.errors[key] = err.Error()
			sw.setStatus(lang.L("Error: ") + err.Error())
			return
		}
		delete(sw.errors, key)
		// Изменение - только черновик: к работающему терминалу и в файл
		// оно попадает по «Применить»/«ОК» (баг 0051).
		sw.setStatus("")
		if key == "theme.name" {
			// Схема - тот же черновик, что и в редакторе «Цветов»:
			// иначе «Применить» взяло бы старую тему из редактора.
			sw.loadThemeDraft(value)
		}
	}
}

// applyToRunning применяет настройки к работающему приложению: по кнопке
// «Применить» и «ОК» (SPEC U2). Живого применения нет - до кнопки
// изменения остаются черновиком (баг 0051).
func (sw *settingsWindow) applyToRunning() error {
	if sw.apply == nil {
		return nil
	}
	return sw.apply(&sw.cfg, sw.themeOverride())
}

// userThemeDraftName - имя, под которым сохраняется отредактированная тема,
// если у темы не было своего имени (правка встроенной темы).
const userThemeDraftName = "custom"

// persistThemeDraft сохраняет правки цветов в файл темы при
// «Применить»/«ОК»: пользователь правит цвета в редакторе - и после
// перезапуска видит их же, без отдельного нажатия «Сохранить тему»
// (замечание 2026.11.23).
//
// Имя: имя текущей темы (файл в каталоге пользовательских тем перекрывает
// встроенную с тем же именем - баг 0137), пустое - userThemeDraftName.
// Конфигурация переключается на сохранённую тему.
func (sw *settingsWindow) persistThemeDraft() error {
	resolved, err := cterm.ResolveTheme(sw.cfg.Theme)
	if err != nil {
		resolved, _ = vt.BuiltinTheme("dark")
	}
	// Правок нет - тему не перезаписываем.
	if sameTheme(resolved, sw.theme) {
		return nil
	}
	name := strings.TrimSpace(sw.cfg.Theme.Name)
	if name == "" {
		name = userThemeDraftName
	}
	// Имя может совпадать со встроенной темой: пользовательский файл
	// ПЕРЕКРЫВАЕТ встроенную (resolveTheme), это и ожидает человек —
	// правка «dark» сохраняется как его «dark» (баг 0137).
	if _, err := cterm.SaveTheme(name, sw.theme); err != nil {
		return err
	}
	sw.cfg.Theme.Name = name
	sw.cfg.Theme.File = ""
	sw.themeBase = sw.theme.Clone()
	if sw.themeName != nil {
		sw.themeName.SetText(name)
	}
	return nil
}

// themeOverride возвращает тему редактора «Цветов», если пользователь
// правил цвета, но не сохранил тему в файл: «Применить» применяет то,
// что видно в редакторе. Иначе nil - тему берут из конфигурации.
func (sw *settingsWindow) themeOverride() *vt.Theme {
	resolved, err := cterm.ResolveTheme(sw.cfg.Theme)
	if err != nil || sameTheme(resolved, sw.theme) {
		return nil
	}
	th := sw.theme
	return &th
}

// refresh перерисовывает элементы формы из рабочей конфигурации.
func (sw *settingsWindow) refresh() {
	for _, row := range sw.rows {
		value := row.setting.Value(&sw.cfg)
		switch w := row.obj.(type) {
		case *widget.Label:
			// Сводка шрифта: семья + размер + начертание.
			w.SetText(sw.fontSummaryText())
		case *widget.Check:
			w.SetChecked(value == "true")
		case *widget.Select:
			w.SetSelected(value)
		case *widget.Entry:
			w.SetText(value)
		}
		if row.sync != nil {
			row.sync()
		}
	}
}

// save применяет рабочую копию: живые настройки - к терминалу, затем
// запись cterm.yaml (yconf.Rewrite сохраняет комментарии и формат).
func (sw *settingsWindow) save(closeAfter bool) {
	t0 := time.Now()
	defer func() {
		if sw.state.Log != nil {
			sw.state.Log.Debug("settings saved", "took", time.Since(t0),
				"close", closeAfter)
		}
	}()
	// Невалидные значения в форме не дают сохранить файл (fail-closed,
	// SPEC U2 п.9): иначе правка «999» молча откатилась бы к прежнему
	// значению и файл перезаписался бы.
	if len(sw.errors) > 0 {
		for _, msg := range sw.errors {
			sw.setStatus(lang.L("Error: ") + msg)
			break
		}
		return
	}
	// Сначала проверить все значения: невалидное не даёт сохранить.
	// Настройки состояния (окно) пишет приложение при закрытии терминала.
	for _, s := range cterm.Settings() {
		if s.State {
			continue
		}
		if err := s.Apply(&sw.cfg, s.Value(&sw.cfg)); err != nil {
			sw.setStatus(lang.L("Error: ") + err.Error())
			return
		}
	}
	if err := sw.cfg.Validate(); err != nil {
		sw.setStatus(lang.L("Error: ") + err.Error())
		return
	}
	// Правки цветов сохраняются в ТЕМУ при «Применить»/«ОК»
	// (замечание пользователя 2026.11.23: «тема сохраняется, но делать это
	// не очень просто»). Раньше правки жили только в сеансе, и без
	// отдельной кнопки «Сохранить тему» терялись после перезапуска.
	if err := sw.persistThemeDraft(); err != nil {
		sw.setStatus(lang.L("Error: ") + err.Error())
		return
	}
	if sw.state.ConfigPath != "" {
		if err := cterm.SaveConfig(sw.state.ConfigPath, &sw.cfg); err != nil {
			sw.setStatus(lang.L("Error: ") + err.Error())
			return
		}
	}
	// Файл сохранён: обновляем запомненную файловую конфигурацию, а
	// действующую собираем заново - сохранённые значения + флаги
	// командной строки (они по-прежнему важнее, SPEC C2).
	sw.state.FileConfig = sw.cfg
	effective := sw.cfg
	if err := sw.state.Flags.UpdateConfig(&effective); err != nil {
		sw.setStatus(lang.L("Error: ") + err.Error())
		return
	}
	effective.SetDefaults()
	sw.state.Config = effective
	sw.themeBase = sw.theme.Clone()
	if err := sw.applyToRunning(); err != nil {
		sw.setStatus(lang.L("Error: ") + err.Error())
		return
	}
	if sw.status.Text == "" {
		sw.setStatus(lang.L("Saved to ") + sw.state.ConfigPath)
	}
	if closeAfter {
		sw.closeWindow()
	}
}

// containsString сообщает, есть ли значение в списке.
func containsString(list []string, v string) bool {
	for _, item := range list {
		if item == v {
			return true
		}
	}
	return false
}

// pathLabel показывает путь или пояснение, если путь не определён.
func pathLabel(path string) string {
	if path == "" {
		return "(default search path)"
	}
	return path
}

// applySettings применяет к терминалу настройки окна настроек (шрифт,
// тема, прозрачность, курсор, буфер, история).
//
// Вызывается ТОЛЬКО по кнопке «Применить»/«ОК»: живого применения нет
// (баг 0051). Тема ставится через themeApply (cterm разрешает тему и
// обновляет её у движка). Подложка псевдопрозрачности загружается здесь
// же; для нескольких вкладок используйте applySettingsWall с общей
// подложкой (см. applySettingsToAllTabs).
func applySettings(term *fyneterm.Terminal, cfg *cterm.Config,
	themeApply func(cfg cterm.Config) error) error {

	return applySettingsWall(term, cfg, themeApply, nil)
}

// applySettingsWall - applySettings с уже загруженной подложкой.
//
// wall == nil - загрузить подложку из конфигурации.
func applySettingsWall(term *fyneterm.Terminal, cfg *cterm.Config,
	themeApply func(cfg cterm.Config) error, wall *wallpaperResolved) error {

	if err := term.SetFont(fyneterm.FontConfig{
		Family:      cfg.Font.Family,
		File:        cfg.Font.File,
		Size:        cfg.Font.Size,
		Style:       cfg.Font.Style,
		Zoom:        cfg.Font.Zoom,
		LineSpacing: cfg.Font.LineSpacing,
	}); err != nil {
		return fmt.Errorf("font: %w", err)
	}
	if themeApply != nil {
		if err := themeApply(*cfg); err != nil {
			return fmt.Errorf("theme: %w", err)
		}
	}
	term.SetOpacity(cfg.Window.Opacity)
	// Подложка псевдопрозрачности (window.wallpaper/-blur/-darken):
	// раньше «Background» в окне настроек применялся только после
	// перезапуска, потому что подложка собиралась лишь в Setup (баг 0146).
	applyWallpaper(term, cfg, wall)
	term.SetCursorBlink(cfg.Terminal.CursorBlink)
	// Форма курсора (SPEC W4): auto/block/negative/underline/bar.
	if style, err := fyneterm.ParseCursorStyle(cfg.Terminal.CursorStyle); err == nil {
		term.SetCursorStyle(style)
	}
	term.SetCopyOnSelect(cfg.Terminal.CopyOnSelect)
	term.SetCopyOnSelectTarget(cfg.Terminal.CopyOnSelectTarget)
	term.SetMouseReporting(cfg.Terminal.MouseReporting)
	// SPEC U4: фокус плитки от нажатия ЛКМ и колеса (layout.focus-on-pointer).
	// На ходу: иначе галочка действовала бы только на НОВЫЕ плитки.
	term.SetFocusOnPointer(cfg.Layout.FocusOnPointerEnabled())
	term.SetBracketedPaste(boolValue(cfg.Terminal.BracketedPaste, true))
	if mode, err := fyneterm.ParseScrollbarMode(cfg.Terminal.Scrollbar); err == nil {
		term.SetScrollbar(mode)
	}
	// Сигнализация и совместимость применяются на ходу: раньше режим BEL
	// менялся только после перезапуска (баг 0041).
	if mode, err := fyneterm.ParseBellMode(cfg.Terminal.Bell); err == nil {
		term.SetBellMode(mode)
	}
	term.SetBackspace(backspaceByte(cfg.Terminal.Backspace))
	term.SetOSC52Policy(cfg.Terminal.OSC52Policy())
	if err := term.SetGraphicsPolicy(cfg.Terminal.GraphicsPolicy()); err != nil {
		return err
	}
	term.SetResizeIndicator(boolValue(cfg.Window.ResizeIndicator, true))
	term.Terminal().SetScrollback(cfg.Terminal.Scrollback)
	return nil
}

// wallpaperResolved - готовая подложка псевдопрозрачности.
type wallpaperResolved struct {
	img   image.Image            // картинка (nil - подложки нет)
	mode  fyneterm.WallpaperMode // способ раскладки
	style fyneterm.DesktopStyle  // стиль обоев рабочего стола
}

// resolveWallpaperFor загружает подложку по конфигурации.
//
// Загружается ОДИН раз на применение настроек: «Применить» действует на
// все вкладки, а декодирование файла-обоев и тем более снимок экрана
// (window.wallpaper: screen, синхронный запрос ко всему X-серверу) нельзя
// повторять на каждую вкладку (баги 0014/0140).
//
// Ошибка загрузки НЕ отменяет применение остальных настроек: как и при
// старте (cterm.Setup), это предупреждение в журнал - без картинки
// прозрачность просто не видна.
func resolveWallpaperFor(cfg *cterm.Config) *wallpaperResolved {
	value := cfg.Window.Wallpaper
	if cfg.Window.Opacity < 1 && (value == "" || value == "none") {
		// Как при старте: прозрачность без подложки ничего не меняет.
		value = "desktop"
	}
	// Снимок экрана берём ОДИН раз за сеанс: повторный снимок в момент
	// «Применить» попадал в фон вместе с открытым окном настроек
	// (баг 2026.11.20).
	if res, ok := cachedScreenWallpaper(value); ok {
		return res
	}
	img, mode, style, src, err := cterm.ResolveWallpaper(value)
	if err != nil {
		if log := xlog.Current(); log != nil {
			log.Warn("wallpaper unavailable; pseudo-transparency is off",
				"wallpaper", value, "err", err)
		}
		return &wallpaperResolved{mode: fyneterm.WallpaperNone}
	}
	if log := xlog.Current(); log != nil && src != "" {
		log.Debug("wallpaper applied", "source", src, "blur",
			cfg.Window.WallpaperBlur, "darken", cfg.Window.WallpaperDarken)
	}
	res := &wallpaperResolved{img: img, mode: mode, style: style}
	rememberScreenWallpaper(value, res)
	return res
}

// screenWallpaper - кэш снимка экрана на время сеанса.
var screenWallpaper *wallpaperResolved

// cachedScreenWallpaper возвращает ранее снятый снимок экрана, если режим
// подложки - "screen": снимок НЕ переснимается, иначе в него попадает само
// окно настроек, открытое при нажатии «Применить» (баг 2026.11.20).
func cachedScreenWallpaper(value string) (*wallpaperResolved, bool) {
	if !wallpaperScreenValue(value) || screenWallpaper == nil ||
		screenWallpaper.img == nil {
		return nil, false
	}
	return &wallpaperResolved{img: screenWallpaper.img,
		mode: screenWallpaper.mode, style: screenWallpaper.style}, true
}

// rememberScreenWallpaper запоминает снимок экрана для последующих
// применений настроек.
func rememberScreenWallpaper(value string, res *wallpaperResolved) {
	if res == nil || !wallpaperScreenValue(value) {
		return
	}
	screenWallpaper = res
}

// wallpaperScreenValue сообщает, что значение window.wallpaper - снимок
// экрана.
func wallpaperScreenValue(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "screen", "snapshot":
		return true
	}
	return false
}

// applyWallpaper применяет подложку псевдопрозрачности к терминалу.
//
// При непрозрачном фоне (opacity 1) подложка не рисуется вовсе, но
// запоминается: включение прозрачности горячей клавишей сразу покажет фон
// (SPEC W7).
func applyWallpaper(term *fyneterm.Terminal, cfg *cterm.Config,
	wall *wallpaperResolved) {
	term.SetWallpaperDarken(cfg.Window.WallpaperDarken)
	if wall == nil {
		wall = resolveWallpaperFor(cfg)
	}
	term.SetWallpaperMode(wall.img, wall.mode, wall.style,
		cfg.Window.WallpaperBlur)
}

// backspaceByte переводит terminal.backspace в код (0x7f по умолчанию).
func backspaceByte(v string) byte {
	if cterm.ParseBackspace(v) != 0 {
		return cterm.ParseBackspace(v)
	}
	return 0x7f
}

// boolValue разворачивает указатель с умолчанием def.
func boolValue(p *bool, def bool) bool {
	if p == nil {
		return def
	}
	return *p
}

// EOF: "settings.go"
