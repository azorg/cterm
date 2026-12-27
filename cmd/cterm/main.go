// File: "main.go"

//go:build gui

/*
Command cterm - графический терминал cterm.

Точка входа только собирает окно: разбор флагов, чтение конфигурации,
выбор темы и подложки делает пакет github.com/azorg/cterm (см. cterm.Setup), поэтому
вся логика покрыта тестами без GUI и без cgo.

Почему тег gui: пакет fyne.io/fyne/v2/app требует cgo и OpenGL, а базовая
сборка проекта и кросс-сборка Windows (CGO_ENABLED=0) должны оставаться
без них. Сборка: `make cterm`.
*/
package main

import (
	"errors"
	"flag"
	"fmt"
	"image/color"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"github.com/azorg/cterm"
	"github.com/azorg/cterm/pkg/fyneosk"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/vt"
	"github.com/azorg/xlog"
	"strings"
)

func main() {
	runWineWorker()
	// Окружение EGL — ДО инициализации GLFW/Fyne: на Aurora без
	// EGL_PLATFORM=wayland libhybris падает в eglCreateWindowSurface и
	// приложение не запускается из меню ОС (баг 0115).
	ensureEGLPlatform()
	// Переводы интерфейса (SPEC Q9) загружаются ДО Setup: подписи действий
	// строятся в cterm.DefaultConfig (реестр действий), и без этого они
	// остались бы английскими.
	if err := initTranslations(); err != nil {
		fmt.Fprintf(os.Stderr, "%s: translations: %s\n", cterm.ProgName, cterm.CleanText(err.Error()))
	}
	if err := run(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		// --wait: код возврата программы-ребёнка (SPEC C4).
		var ec *exitCode
		if errors.As(err, &ec) {
			os.Exit(ec.code)
		}
		fmt.Fprintf(os.Stderr, "%s: %s\n", cterm.ProgName, cterm.CleanText(err.Error()))
		os.Exit(1)
	}
}

// run подготавливает приложение пакетом cterm и запускает GUI.
func run(args []string) error {
	appState, err := cterm.Setup(args)
	if err != nil || appState == nil || appState.Done {
		return err
	}
	for _, w := range appState.Warnings {
		fmt.Fprintf(os.Stderr, "%s: %s\n", cterm.ProgName, cterm.CleanText(w))
	}
	// Дисплей проверяется ПОСЛЕ Setup: --help, --version и прочие режимы
	// без окна остаются доступны в headless-окружении (баг 0018).
	if err := checkDisplay(); err != nil {
		return err
	}
	// Справка и другие CLI-действия не создают файл профиля.
	startCPUProfile()
	return runGUI(appState)
}

// runGUI создаёт окно, терминал и запускает цикл Fyne.
func runGUI(state *cterm.App) error {
	cfg := &state.Config

	// Движок терминала создаётся сразу с размером из конфигурации:
	// процесс должен стартовать уже с правильным размером pty, иначе
	// полноэкранные программы (mc, vim) успевают нарисоваться в размере
	// по умолчанию и больше не перерисовываются (баг 0001).
	term, err := vt.New(cfg.Window.Width, cfg.Window.Height)
	if err != nil {
		return err
	}
	term.SetScrollback(cfg.Terminal.Scrollback)
	term.SetTheme(state.Theme)
	term.SetLogger(state.Log)
	if state.Log != nil {
		fyneterm.SetPrimaryLogger(state.Log)
	}

	// Виджет терминала создаётся БЕЗ сеанса: сначала окну даётся
	// окончательный размер, и только потом запускается процесс (см. ниже).
	var winRef fyne.Window
	var termWidget *fyneterm.Terminal
	var tabs *fyneterm.Tabs
	// Экранная клавиатура: setOSK включает/выключает её на ходу (Ctrl+Alt+K
	// и пункт меню), toggleOSK - обработчик действия реестра. oskShown -
	// текущая видимость (панель создаётся лениво).
	var setOSK func(on bool)
	var toggleOSK func()
	var oskShown bool
	// rotateMobile - поворот мобильного представления (ActionMobileRotate).
	var rotateMobile func()
	// uiScale — масштаб всего интерфейса (SPEC W2c); меняется действиями
	// zoom-in/out/reset, сохраняется в состоянии. Приоритет источников
	// (флаги > состояние > конфигурация) разрешён в setup/applyState.
	uiScale := cfg.UI.Scale
	if uiScale == 0 {
		uiScale = 1
	}
	// autoScale - масштаб, подобранный автоматически для мобильного
	// режима (U-57); 0 - автоподбор не применялся. «Сброс масштаба»
	// (Ctrl+0) возвращает именно к нему, а не к 1.0.
	var autoScale float64
	// applyUIScale назначается после создания окна/темы (нужны виджеты).
	var applyUIScale func(float64)
	var applyUIScaleWith func(float64, bool)
	// osh - слой встроенных окон (настройки/справка) поверх терминала;
	// используется в мобильном режиме (SPEC-MOBILE P3).
	var osh *overlayHost
	// snap — подгонка размера окна под клетки (объявлена здесь: её
	// используют и обработчики клавиатуры, назначенные выше по коду).
	var snap snapper
	// oskShellRef - нижний слой OSK (ручка изменения высоты + панель).
	// Ручка живёт в cmd/cterm (SPEC L6d/M5.2d), панель - pkg/fyneosk.
	var oskShellRef fyne.CanvasObject
	// termAttached - терминал уже в контейнере вкладок/плиток (и в
	// канве). До AttachTab первый OnActiveChange/показ OSK не должен
	// ставить фокус: Fyne пишет "Failed to focus object which is not part
	// of the canvas' content..." (баг 0165; --osk старт - 0167).
	termAttached := false
	// focusActiveSheet ставит фокус АКТИВНОМУ листу (вкладке/плитке).
	// Назначается ниже (нужен activeWidget), а вызывается из смены высоты
	// клавиш/показа клавиатуры: раньше там всегда фокусировался ПЕРВЫЙ
	// терминал, и активной становилась первая плитка (баг 0125).
	var focusActiveSheet func()

	// applyOSKKeyScale применяет новую высоту клавиш: панель
	// пересчитывает MinSize, Border отдаёт ей больше/меньше места,
	// клавиатура остаётся ПРИКЛЕЕННОЙ К НИЗУ (окно не меняется).
	applyOSKKeyScale := func() {
		if oskPanelRef == nil {
			return
		}
		// Потолок «не больше половины окна» (баг 0173) действует только
		// для АВТО-высоты. Если пользователь задал размер вручную, его
		// выбор не перетираем (уточнение 2026.11.25).
		if winRef != nil {
			if lim, ok := oskClampForWindow(oskPanelRef,
				oskMaxHeight(winRef), oskScaleManual); ok {
				oskPanelRef.SetKeyScale(lim)
			}
			// Физическая граница: клавиатура не должна уходить нижними
			// рядами за окно, даже если пользователь задал большой размер.
			if lim, ok := oskFitScale(oskPanelRef,
				winRef.Canvas().Size().Height); ok {
				oskPanelRef.SetKeyScale(lim)
			}
		}
		if oskShellRef != nil {
			oskExtraHeight = oskShellRef.MinSize().Height
		} else {
			oskExtraHeight = oskPanelRef.MinSize().Height
		}

		if osh != nil {
			// Корень встроенных окон пересчитывает высоту нижнего слоя
			// (клавиатуры) по новому MinSize; внешний размер окна не
			// меняется (SPEC W11b). Без этого при смене key-scale панель
			// оставалась в прежней полосе и обрезалась/уезжала
			// (баг 0079).
			osh.Relayout()

		}
		if winRef != nil && winRef.Content() != nil {
			// Высоту клавиш меняем БЕЗ подгонки окна: adoptLayout здесь
			// менял размер окна после Relayout и оставлял клавиатуру в
			// старой полосе (пустая полоса/уход за край). Сетка терминала
			// пересчитается обычной раскладкой.
			winRef.Content().Refresh()
			if focusActiveSheet != nil {
				focusActiveSheet()
			}
		}
	}

	// stepOSKKeys меняет высоту клавиш (доля ширины, 0.2..3.0).
	stepOSKKeys := func(delta float32) {
		if oskPanelRef == nil {
			return
		}
		oskScaleManual = true
		sc := oskPanelRef.StepKeyScale(delta)
		// Потолок (баг 0086): не даём клавиатуре занять всё окно -
		// иначе терминалу не остаётся места и сетка вырождается.
		if delta > 0 && winRef != nil {
			deckMin := float32(0)
			if termWidget != nil {
				deckMin = termWidget.MinSize().Height
			}
			if oskAtCeiling(winRef.Canvas().Size().Height, deckMin,
				oskPanelRef.MinSize().Height) {
				sc = oskPanelRef.StepKeyScale(-delta) // отменить шаг
				if state.Log != nil {
					state.Log.Info("osk keys at ceiling", "scale", sc,
						"window_h", winRef.Canvas().Size().Height)
				}
				return
			}
		}
		if state.Log != nil {
			state.Log.Debug("osk key scale", "scale", sc)
		}
		applyOSKKeyScale()
		// Сохраняем сразу: закрытие окна/сбой GLFW не должны терять размер.
		saveOSKState(oskPanelRef, oskShown)
	}

	// resetOSKKeys сбрасывает высоту клавиш к УМОЛЧАНИЮ режима,
	// сохраняя клавиатуру у нижнего края и фокус активного листа.
	// Для планшета это mobileOSKKeyScale, а НЕ «авто»: авто берёт
	// rowH=110 (SetRowHeights в --mobile-fullscreen) и клавиши становятся
	// заметно больше обычных (баг 0171).
	resetOSKKeys := func() {
		if oskPanelRef == nil {
			return
		}
		oskScaleManual = false
		resetOSKKeyScaleClamped(oskPanelRef, cfg.Mobile,
			oskMaxHeight(winRef))
		if state.Log != nil {
			state.Log.Debug("osk key scale reset",
				"scale", fyneosk.KeyScale())
		}
		applyOSKKeyScale()
		saveOSKState(oskPanelRef, oskShown)
	}

	// saveState определяется ниже (после настройки хуков), но нужен уже
	// в OnEmpty контейнеров: последняя вкладка/плитка сохраняет состояние
	// ДО закрытия окна (баг 0022).
	var saveState func()
	// activeWidget - виджет активной вкладки (SPEC U3). До создания
	// контейнера вкладок - единственный виджет.
	// Режим раскладки (SPEC U4/L1): tabs|tiles. Смена - только через
	// applyLayoutMode (переносит терминалы, не пересоздавая сеансы).
	var modeMu sync.Mutex
	// Стартовое представление - ВСЕГДА вкладки (первый сеанс создаётся до
	// окна, баг 0001); сохранённый/заданный режим применяется ниже через
	// applyLayoutMode. Инициализировать layoutMode значением конфигурации
	// нельзя: applyLayoutMode счёл бы режим уже применённым и не переключил
	// представление.
	layoutMode := cterm.LayoutTabs
	getMode := func() string {
		modeMu.Lock()
		defer modeMu.Unlock()
		return layoutMode
	}
	setMode := func(m string) {
		modeMu.Lock()
		layoutMode = m
		modeMu.Unlock()
	}
	inTiles := func() bool { return getMode() == cterm.LayoutTiles }

	var tiles *fyneterm.Tiles
	// baseOpacity - прозрачность, с которой приложение запущено (для
	// действия «сброс»); горячие клавиши меняют ВСЕ листы (см. applyOpacity).
	// Глобальный масштаб (SPEC W2c, требование пользователя 2026.11.20):
	// Ctrl+plus/minus/0 меняют масштаб ВСЕГО интерфейса, а размер шрифта
	// терминала = baseFontSize * uiScale (к базовому возвращает Ctrl+0).
	// baseFontSize - font.size из конфигурации; действующий размер листа
	// равен font.size*ui.scale и попадает в state.Config.Font.Size
	// (applyUIScale), поэтому новые листы создаются сразу с ним.
	baseFontSize := cfg.Font.Size
	// ensureWallpaperOnOpacity включает подложку псевдопрозрачности, если
	// непрозрачность уменьшили горячими клавишами, а подложки ещё нет.
	//
	// После `cterm --reset` (и на чистой системе) в cterm.yaml нет
	// window.wallpaper: при старте фон непрозрачен, обои не загружаются, и
	// изменение прозрачности было НЕВИДИМО, пока пользователь не откроет
	// настройки и не нажмёт «Применить» (баг 2026.11.20). Теперь подложка
	// подхватывается сразу и раздаётся ВСЕМ листам.
	ensureWallpaperOnOpacity := func(v float64) {
		if !needWallpaper(v, state.Wallpaper != nil) {
			return
		}
		img, style, src, err := cterm.AutoWallpaper()
		if err != nil {
			if state.Log != nil {
				state.Log.Warn("opacity: wallpaper unavailable",
					"opacity", v, "err", err)
			}
			return
		}
		state.Wallpaper = img
		state.WallpaperMode = fyneterm.WallpaperDesktop
		state.WallpaperStyle = style
		if state.Log != nil {
			state.Log.Info("opacity: desktop wallpaper enabled",
				"opacity", v, "source", src, "style", style.String())
		}
		for _, w := range sheetTargets(inTiles(), tiles, tabs, termWidget) {
			if w == nil || w.HasWallpaper() {
				continue
			}
			w.SetWallpaperMode(img, fyneterm.WallpaperDesktop, style,
				cfg.Window.WallpaperBlur)
		}
	}
	baseOpacity := cfg.Window.Opacity
	// applyOpacity применяет шаг прозрачности ко ВСЕМ листам (вкладкам или
	// плиткам): иначе каждый виджет менял только себя, и плитки выглядели
	// с разной прозрачностью (баг 2026.11.20).
	applyOpacity := func(id fyneterm.ActionID) {
		// Активный лист (до создания контейнеров - первый виджет).
		w := termWidget
		if inTiles() && tiles != nil {
			if a := tiles.Active(); a != nil {
				w = a
			}
		} else if tabs != nil {
			if a := tabs.Active(); a != nil {
				w = a
			}
		}
		if w == nil {
			return
		}
		target := w.Opacity()
		switch id {
		case fyneterm.ActionOpacityUp:
			target += fyneterm.OpacityStep
		case fyneterm.ActionOpacityDown:
			target -= fyneterm.OpacityStep
		case fyneterm.ActionOpacityReset:
			target = baseOpacity
		}
		if target < fyneterm.MinOpacity {
			target = fyneterm.MinOpacity
		}
		if target > fyneterm.MaxOpacity {
			target = fyneterm.MaxOpacity
		}
		list := sheetTargets(inTiles(), tiles, tabs, termWidget)
		applyOpacityToWidgets(list, target)
		// Плашку с процентами показывает активный лист: прозрачность
		// общая для всех листов, и без этого вызова плашка пропадала
		// (регресс 2026.11.20).
		w.ShowTransparencyHint(target)
		// Подложка нужна, чтобы изменение было видно (после --reset её нет).
		ensureWallpaperOnOpacity(target)
		// Действующая конфигурация и состояние: новые плитки/вкладки
		// должны появляться с той же прозрачностью, а window.yaml её
		// сохраняет.
		state.Config.Window.Opacity = target
		state.WindowState.SetOpacity(target)
	}
	// Любимая раскладка для каждого числа плиток (SPEC U4/L11): хранится
	// в window.yaml (Layouts), переживает смену режима и перезапуск.
	layoutFavorites := make(map[int]string)
	for k, v := range state.WindowState.Layouts {
		if n, err := strconv.Atoi(k); err == nil && v != "" {
			layoutFavorites[n] = v
		}
	}
	favoriteFor := func(n int) string { return layoutFavorites[n] }
	rememberLayout := func(variant string) {
		if tiles == nil || variant == "" {
			return
		}
		n := tiles.Count()
		if n <= 0 {
			return
		}
		layoutFavorites[n] = variant
		if state.WindowState.Layouts == nil {
			state.WindowState.Layouts = make(map[string]string)
		}
		state.WindowState.Layouts[strconv.Itoa(n)] = variant
	}

	var deck *fyne.Container
	// Назначаются после создания контейнеров и канвы (см. ниже): действия
	// раскладки вызывают их в момент нажатия.
	var applyLayoutMode func(string) error
	var ensureTiles func() *fyneterm.Tiles

	// activeWidget - виджет активной вкладки (SPEC U3) или активной
	// плитки (SPEC U4/L1). До создания контейнеров - единственный виджет.
	activeWidget := func() *fyneterm.Terminal {
		if inTiles() && tiles != nil {
			if w := tiles.Active(); w != nil {
				return w
			}
		}
		if tabs != nil {
			if w := tabs.Active(); w != nil {
				return w
			}
		}
		return termWidget
	}

	// focusActiveSheet — фокус активному листу (см. объявление выше).
	focusActiveSheet = func() {
		if winRef == nil {
			return
		}
		w := activeWidget()
		if w == nil {
			w = termWidget
		}
		// Через focusTab: он не фокусирует виджет вне дерева канвы
		// (иначе Fyne пишет "Failed to focus object which is not part of
		// the canvas' content..." на старте, баг 0054/0165).
		focusTab(winRef, w)
	}

	// applyTitle формирует заголовок окна по активному листу (SPEC U9d).
	// Назначается после создания окна; реестры/колбэки вызывают его позже.
	var applyTitle func(*fyneterm.Terminal)

	// openHelp открывает встроенное руководство (SPEC U11). Назначается
	// после создания контейнеров: обработчик нужен реестрам всех листов.
	openHelpWindow := func() {
		// Мобильный режим: руководство — ВСТРОЕННОЕ (overlay), без
		// отдельного окна ОС (SPEC-MOBILE P3).
		if cfg.Mobile && osh != nil {
			if osh.Visible() && openHelp != nil {
				return
			}
			showHelpEmbedded(state, osh)
			return
		}
		if openHelp != nil && openHelp.win != nil {
			openHelp.win.RequestFocus()
			return
		}
		showHelpWindow(state)
	}

	// openPreferences открывает окно настроек (SPEC U2). Назначается
	// после создания контейнера вкладок и подгонки размера: обработчику
	// нужны tabs и scheduleSnap; реестры вкладок получают этот вызов
	// через installSettingsAction (баг 0056).
	var openPreferences func()

	// appliedTheme - тема, уже применённая к интерфейсу: повторный «ОК»
	// без смены темы не пересобирает Fyne-тему (SetTheme на весь
	// интерфейс ~0.7 с; баг 0127).
	appliedTheme := cfg.Theme
	// Спрашивать ли подтверждение при закрытии вкладки с работающим
	// процессом (tabs.confirm-close); меняется на ходу из окна настроек.
	var tabConfirm atomic.Bool
	// Спрашивать ли подтверждение при закрытии ОКНА (window.confirm-close,
	// SPEC U3 п.8, баг 0021): тоже меняется на ходу.
	var windowConfirm atomic.Bool
	// wclose - обработчик закрытия/потери ОКНА (closewin.go): нужен уже в
	// OnEmpty контейнеров (баг 0021), назначается после их создания.
	var wclose *windowCloser

	snapCells := true
	if cfg.Window.SnapToCells != nil {
		snapCells = *cfg.Window.SnapToCells
	}
	var snapMu sync.Mutex
	var snapTimer *time.Timer
	// Пауза подгонки: сразу после переключения полного экрана WM ещё не
	// применил состояние, и подгонка успела бы «зафиксировать» размер
	// экрана как размер обычного окна (баг 0020).
	var snapPauseUntil time.Time
	// Геометрия «обычного» окна (не развёрнутого): именно её надо
	// сохранять, если терминал закрывают в полноэкранном режиме -
	// иначе следующий запуск восстановит размер экрана и выйти из
	// полноэкранного режима будет невозможно (баг 0020).
	var normal normalGeometry
	// Пиксельный размер «обычного» окна в режиме плиток (сетка там не
	// равна оконной): возврат после F11 ставит именно его.
	var normalPixels fyne.Size
	var normalPixelsKnown bool
	normal.set(cfg.Window.Width, cfg.Window.Height,
		[2]int{state.WindowState.X, state.WindowState.Y},
		state.StateFound && state.WindowState.PositionKnown)
	// Старт сразу в полном экране (состояние FULLSCREEN): «обычный»
	// ПИКСЕЛЬНЫЙ размер берём из состояния (px-width/px-height), иначе
	// выход по F11 восстанавливал только сетку, а в освободившейся
	// области оставался мусор (баг 0090).
	if cfg.Window.FullScreen && state.StateFound &&
		state.WindowState.PxW != nil && state.WindowState.PxH != nil {
		pw, ph := *state.WindowState.PxW, *state.WindowState.PxH
		if pw > 1 && ph > 1 {
			normalPixels = fyne.NewSize(float32(pw), float32(ph))
			normalPixelsKnown = true
		}
	}

	// fullScreenOn - признак полноэкранного режима ПРИЛОЖЕНИЯ.
	//
	// В файл состояния он попадает отдельным полем fullscreen (SPEC C8),
	// а не выводится из _NET_WM_STATE: не каждый WM выставляет состояние
	// (без WM свойства нет вовсе), и тогда закрытие в полном экране
	// сохраняло размер экрана как «обычный» (баг 0020/0057).
	var fullScreenOn atomic.Bool
	fullScreenOn.Store(cfg.Window.FullScreen)

	// preFullScreenMaximized - окно было РАЗВЁРНУТО средствами WM
	// (кнопка разворота, двойной щелчок по заголовку) в момент входа в
	// полный экран. После выхода WM вернёт разворот, и навязывать
	// геометрию «обычного» окна нельзя: Resize развёрнутого окна WM
	// игнорирует, Fyne считает запрос выполненным, канва сжимается до
	// размера обычного окна, а само окно остаётся развёрнутым - свободная
	// область забивается мусором прежнего кадра (баг 0029).
	var preFullScreenMaximized bool

	// windowClosed - окно закрыто/приложение выходит: отложенное
	// восстановление геометрии и обработчики не должны обращаться к
	// уничтоженному окну (баг 0045). Поднимается раньше всего в цепочке
	// завершения (обработчик сигналов), в CloseIntercept/OnClosed и сразу
	// после ShowAndRun — чтобы после остановки драйвера Fyne не паниковать
	// NotInitialized (баг 0006).
	var windowClosed atomic.Bool

	// appDone закрывается сразу после возврата из ShowAndRun: обработчик
	// сигналов ждёт его, чтобы отличить штатное завершение (цикл
	// остановил драйвер Fyne) от сигнала, который драйвер не обрабатывает
	// (баг 0006).
	appDone := make(chan struct{})

	// rememberNormalGeometry запоминает текущую геометрию обычного окна.
	rememberNormalGeometry := func() {
		w := activeWidget()
		if w == nil || winRef == nil {
			return
		}
		// В полном экране/развороте размер окна - размер экрана: его
		// нельзя принимать за обычный.
		if ws, err := fyneterm.WindowStateOf(); err == nil &&
			(ws.FullScreen || ws.Maximized) {
			return
		}
		x, y, err := fyneterm.WindowPosition()
		if inTiles() {
			// В плитках размер окна не равен сетке одной плитки: храним
			// и пиксельный размер, и пересчёт в клетки активной плитки.
			cw, ch := w.CellSize()
			size := winRef.Canvas().Size()
			cols, rows := 0, 0
			if cw > 0 && ch > 0 {
				cols = int(float64(size.Width) / cw)
				rows = int(float64(size.Height) / ch)
			}
			normal.set(cols, rows, [2]int{x, y}, err == nil)
			normalPixels, normalPixelsKnown = size, true
			return
		}
		cols, rows := w.GridSize()
		normal.set(cols, rows, [2]int{x, y}, err == nil)
		// Пиксельный размер запоминаем И в режиме вкладок: он точнее
		// сетки (учитывает клавиатуру, панель и остаток под клетки).
		// Иначе возврат из fullscreen с включённой клавиатурой терял её
		// высоту и окно уменьшалось с каждым переходом (баг 2026.11.21).
		normalPixels, normalPixelsKnown = winRef.Canvas().Size(), true
	}

	// restoreNormalGeometry возвращает окну геометрию ДО полного экрана.
	//
	// Сразу после SetFullScreen(false) восстанавливать нельзя: WM/GLFW
	// ещё не вернули окно, и Resize теряется - окно оставалось размером
	// экрана, а подгонка (SPEC W11) фиксировала этот размер как
	// «обычный» (регресс бага 0020). Поэтому ждём выхода из полного
	// экрана, ставим размер и позицию и проверяем ФАКТ, повторяя попытку.
	restoreNormalGeometry := func() {
		nCols, nRows, pos, known := normal.get()
		pixels, pixelsKnown := normalPixels, normalPixelsKnown
		tilesMode := inTiles()
		_ = tilesMode
		if nCols <= 0 || nRows <= 0 {
			return
		}
		go func() {
			deadline := time.Now().Add(fullScreenRestoreTimeout)
			for {
				if windowClosed.Load() || winRef == nil ||
					fullScreenOn.Load() {
					return
				}
				ws, err := fyneterm.WindowStateOf()
				if err != nil || !ws.FullScreen ||
					time.Now().After(deadline) {
					break
				}
				time.Sleep(fullScreenRestorePoll)
			}
			for attempt := 0; attempt < fullScreenRestoreTries; attempt++ {
				if windowClosed.Load() || winRef == nil ||
					fullScreenOn.Load() {
					return
				}
				fyne.Do(func() {
					w := activeWidget()
					if pixelsKnown {
						winRef.Resize(pixels)
					} else if w != nil {
						winRef.Resize(windowSizeForGrid(w, tabs,
							nCols, nRows))
					}
					if known {
						requestWindowPosition(winRef, pos)
					}
					// Освободившаяся после полного экрана область не
					// перерисовывалась - оставался «мусор» прежнего
					// кадра (баг 0090).
					if c := winRef.Content(); c != nil {
						c.Refresh()
						winRef.Canvas().Refresh(c)
					}
					for _, sheet := range sheetTargets(inTiles(), tiles,
						tabs, termWidget) {
						if sheet != nil {
							sheet.Refresh()
						}
					}
				})
				time.Sleep(fullScreenRestoreSettle)
				if pixelsKnown {
					if rw, rh, ok := realWindowSize(winRef); ok &&
						absFloat(float64(rw-pixels.Width)) < 2 &&
						absFloat(float64(rh-pixels.Height)) < 2 {
						break
					}
					continue
				}
				if windowMatchesGrid(winRef, activeWidget(), tabs,
					nCols, nRows) {
					break
				}
			}
			// Подгонка снова разрешена: до этого она не должна была
			// принять экранный размер за обычный.
			snapMu.Lock()
			snapPauseUntil = time.Now()
			snapMu.Unlock()
		}()
	}

	// resyncCanvasAfterFullScreen выравнивает канву по ФАКТИЧЕСКОМУ
	// размеру окна после выхода из полного экрана, если до F11 окно было
	// развёрнуто (баг 0029).
	//
	// Геометрию в этом случае не навязываем: WM сам возвращает разворот.
	// Но если канва отстала от окна (WM поменял размер, Fyne ещё не
	// получил configure), она остаётся меньше окна - тот же мусор. Ждём
	// выхода из fullscreen и совпадения канвы с окном, затем - на всякий
	// случай - выравниваем по факту и перерисовываем.
	resyncCanvasAfterFullScreen := func() {
		go func() {
			deadline := time.Now().Add(fullScreenRestoreTimeout)
			for {
				if windowClosed.Load() || winRef == nil ||
					fullScreenOn.Load() {
					return
				}
				ws, err := fyneterm.WindowStateOf()
				if err == nil && ws.FullScreen &&
					time.Now().Before(deadline) {
					time.Sleep(fullScreenRestorePoll)
					continue
				}
				if rw, rh, ok := realWindowSize(winRef); ok &&
					time.Now().Before(deadline) {
					cur := winRef.Canvas().Size()
					if absFloat(float64(cur.Width-rw)) > 2 ||
						absFloat(float64(cur.Height-rh)) > 2 {
						// Канва ещё не догнала окно.
						time.Sleep(fullScreenRestorePoll)
						continue
					}
				}
				break
			}
			fyne.Do(func() {
				if windowClosed.Load() || winRef == nil {
					return
				}
				// Окно осталось развёрнутым: если канва разошлась с
				// ним - приводим её к факту, а не к обычной геометрии.
				if rw, rh, ok := realWindowSize(winRef); ok {
					cur := winRef.Canvas().Size()
					if absFloat(float64(cur.Width-rw)) > 2 ||
						absFloat(float64(cur.Height-rh)) > 2 {
						if state.Log != nil {
							state.Log.Debug("fullscreen exit: resync canvas",
								"canvas_w", cur.Width,
								"canvas_h", cur.Height,
								"real_w", rw, "real_h", rh)
						}
						winRef.Resize(fyne.NewSize(rw, rh))
					}
				}
				if c := winRef.Content(); c != nil {
					c.Refresh()
					winRef.Canvas().Refresh(c)
				}
				for _, sheet := range sheetTargets(inTiles(), tiles,
					tabs, termWidget) {
					if sheet != nil {
						sheet.Refresh()
					}
				}
			})
			snapMu.Lock()
			snapPauseUntil = time.Now()
			snapMu.Unlock()
		}()
	}

	// Переключение полноэкранного режима (F11, SPEC I12): общее для всех
	// вкладок, поэтому функция объявлена до setupWidget.
	var toggleFullScreen func()
	toggleFullScreen = func() {
		if winRef == nil {
			return
		}
		if cfg.MobileFullScreen {
			// В полноэкранном планшетном режиме окно и так во весь
			// экран (SPEC-MOBILE M8.4): F11 ничего не переключает.
			if state.Log != nil {
				state.Log.Info("fullscreen ignored in mobile mode")
			}
			return
		}
		on := !fullScreenOn.Load()
		if on {
			// Развёрнуто ли окно ДО полного экрана: после выхода WM
			// вернёт разворот, и навязывать обычную геометрию нельзя
			// (баг 0029).
			preFullScreenMaximized = false
			if ws, err := fyneterm.WindowStateOf(); err == nil {
				preFullScreenMaximized = ws.Maximized
			}
			if state.Log != nil {
				state.Log.Debug("fullscreen on",
					"pre_maximized", preFullScreenMaximized)
			}
			// Геометрию запоминаем ДО перехода: после SetFullScreen(true)
			// размер окна уже экранный (SPEC C8: в файл идут размер и
			// позиция, выбранные до полного экрана).
			rememberNormalGeometry()
		}
		fullScreenOn.Store(on)
		state.Config.Window.FullScreen = on
		snapMu.Lock()
		snapPauseUntil = time.Now().Add(time.Second)
		snapMu.Unlock()
		winRef.SetFullScreen(on)
		// Размер клавиатуры не должен зависеть от того, закрыли приложение
		// в fullscreen или вышли из него: сохраняем key-scale сразу, не
		// полагаясь только на defer (баг 0183).
		if oskPanelRef != nil {
			saveOSKState(oskPanelRef, oskShown)
		}
		if on {
			return
		}
		// Выход из полного экрана: вернуть геометрию обычного окна
		// (асинхронно - WM восстанавливает окно не мгновенно). Если окно
		// было РАЗВЁРНУТО до F11, WM вернёт разворот сам, а нам остаётся
		// только выровнять канву по факту (баг 0029).
		if state.Log != nil {
			state.Log.Debug("fullscreen off",
				"restore_maximized", preFullScreenMaximized)
		}
		if plan := planFullScreenExit(preFullScreenMaximized); plan.resyncCanvas {
			resyncCanvasAfterFullScreen()
			return
		}
		restoreNormalGeometry()
	}

	// Дискретная подгонка окна под клетки (SPEC W11): размер окна
	// приводится к КОЛ*клетка x СТРОК*клетка, чтобы справа и снизу не
	// оставалось полос фона. Подгонка делается НЕ на каждое событие
	// ресайза, а когда серия событий затихла (пользователь отпустил край):
	// иначе окно дёргается под курсором, а очередь отложенных Resize
	// выполняет устаревшие размеры (баг 0016).

	var wallpaperWindow wallpaperGeometry

	// setupWidget собирает конфигурацию виджета (общую для всех вкладок):
	// подложка, положение окна, прозрачность, полный экран, действия.
	setupWidget := func(term *vt.Terminal) fyneterm.Config {
		wc := cfg.WidgetConfig(term)
		wc.Wallpaper = state.Wallpaper
		wc.WallpaperMode = state.WallpaperMode
		wc.WallpaperStyle = state.WallpaperStyle
		// Положение окна на экране: по нему подложка псевдопрозрачности
		// выравнивается с фоном рабочего стола (в окне видна та часть фона,
		// которая под ним, а не весь wallpaper).
		wc.WindowRect = wallpaperWindow.rect
		// Прозрачность включили горячими клавишами, а подложки нет: без неё
		// прозрачность не видна - подхватываем обои рабочего стола.
		wc.OnOpacityChange = func(v float64) { ensureWallpaperOnOpacity(v) }
		// F11 - переключение полноэкранного режима (как в xfce4-terminal).
		wc.OnToggleFullScreen = func() { toggleFullScreen() }
		// Небезопасная вставка (SPEC U8, S3): текст, похожий на команды,
		// подтверждается диалогом (terminal.unsafe-paste=warn|allow|block).
		// Вставка после подтверждения идёт в ТОТ лист, из которого
		// вставляли (в плитках - не в активный).
		wc.PasteConfirm = func(text string,
			reasons []fyneterm.PasteRiskReason) bool {
			return confirmUnsafePaste(winRef, cfg, text, reasons, func() {
				for _, w := range sheetTargets(inTiles(), tiles,
					tabs, termWidget) {
					if w.Terminal() == term {
						w.PasteConfirmed(text)
						return
					}
				}
			})
		}
		// OSC 52 (SPEC S3): политика deny|ask|allow; при ask диалог
		// показывает текст и копирует его только по согласию.
		wc.OSC52Policy = cfg.Terminal.OSC52Policy()
		wc.OSC52Ask = func(text string) {
			showOSC52Confirm(winRef, text, state.Log)
		}
		// Терминальная графика (SPEC IMG): политика all|off|список.
		wc.Graphics = cfg.Terminal.GraphicsPolicy()
		// Гиперссылки OSC 8 (SPEC T15, S4): Ctrl+клик по клетке со
		// ссылкой - проверка схемы (http/https/file) и подтверждение с
		// адресом; прочие схемы отвергаются (NOTICE).
		wc.LinkClick = linkClicker(term.LinkAt, func() fyne.Window { return winRef }, state.Log)
		// Контекстное меню (SPEC U1): Shift+правая кнопка всегда,
		// обычная правая - когда программа не захватила мышь. Меню
		// собирается по реестру АКТИВНОЙ вкладки: действия правки
		// привязаны к её виджету.
		// Контекстное меню: виджет приходит в вызове (w), а не берётся как
		// активный. В режиме плиток правая кнопка на НЕактивной плите
		// открывала меню у активной - «меню не под курсором» (баг
		// 2026.11.20). Плитка под курсором сначала становится активной,
		// меню действует на неё.
		wc.ContextMenu = func(w *fyneterm.Terminal, ev fyne.PointEvent) {
			if winRef == nil || w == nil {
				return
			}
			if inTiles() && tiles != nil {
				selectPaneWidget(tiles, w)
			}
			// Позиция приходит в координатах виджета (мышь или курсор
			// терминала): переводим в координаты канвы окна.
			abs := fyne.CurrentApp().Driver().
				AbsolutePositionForObject(w).Add(ev.Position)
			restore := func() {
				if aw := activeWidget(); aw != nil {
					focusTab(winRef, aw)
				}
			}
			// Мобильное представление (SPEC-TOUCH T5): у выделения пальцем
			// компактное меню рядом с пальцем, а не полное меню терминала.
			if cfg.Mobile {
				if osh != nil {
					showTouchToolbar(osh, w, w.Actions(), abs, restore)
					return
				}
			}
			showTerminalMenu(winRef, w.Actions(), abs, restore)
		}
		// Режим выделения пальцем выключен — убираем плавающую панель
		// действий (она не overlay, поэтому закрывается явно).
		wc.SelectionChanged = func(active bool) {
			if !active && osh != nil {
				osh.HideFloating()
			}
		}
		// Действия вкладок есть в реестре КАЖДОЙ вкладки: контейнер
		// создаётся позже, поэтому берём его через замыкание.
		addTabActions(wc.Actions, func() *fyneterm.Tabs { return tabs },
			cfg.Keybindings)
		// Действия раскладки (SPEC U4/L5) есть в реестре КАЖДОЙ
		// вкладки/плитки: хоткеи и меню вызывают реестр активного листа.
		addTileActions(wc.Actions, func() *fyneterm.Tiles { return tiles },
			getMode,
			func() error {
				if inTiles() {
					return applyLayoutMode(cterm.LayoutTabs)
				}
				return applyLayoutMode(cterm.LayoutTiles)
			},
			func() *fyneterm.Tiles { return ensureTiles() },
			rememberLayout,
			func(dx, dy int) bool {
				// В --mobile/полном экране/развёрнутом окне размер окна
				// НЕ меняем: планшетное окно занимает экран, и «рост»
				// уводил его за край (баг 0130). Внутри окна меняются
				// плитки и клавиатура — этого достаточно.
				wsFull, wsMax := false, false
				if ws, err := fyneterm.WindowStateOf(); err == nil {
					wsFull, wsMax = ws.FullScreen, ws.Maximized
				}
				if !windowResizeAllowed(cfg.Mobile, cfg.MobileFullScreen,
					fullScreenOn.Load(), wsFull, wsMax) {
					if state.Log != nil {
						state.Log.Info("window resize ignored (full screen)",
							"mobile", cfg.Mobile, "dx", dx, "dy", dy)
					}
					return false
				}
				var limit fyne.Size
				if app := fyne.CurrentApp(); app != nil {
					limit = screenSize(app)
				}
				return resizeWindowByCells(winRef, activeWidget(), dx, dy,
					limit)
			},
			cfg.Keybindings)
		// Super+стрелки контекстные: в плитках - фокус плитки (по
		// геометрии, в зуме - по порядку), в вкладках - предыдущая/
		// следующая вкладка и первая/последняя на Super+Up/Super+Down
		// (паритет режимов, запросы пользователя 2026.11.24 и 2026.11.29,
		// баг 0237). Alt+стрелки не заняты: они уходят программе.
		bindLayoutFocusToTabs(wc.Actions, getMode,
			func() *fyneterm.Tabs { return tabs })
		// Прозрачность - общая для всех листов (фон окна), поэтому
		// стандартные обработчики виджета (меняют только свой фон)
		// перекрываем приложением (баг 2026.11.20).
		for _, id := range []fyneterm.ActionID{
			fyneterm.ActionOpacityUp, fyneterm.ActionOpacityDown,
			fyneterm.ActionOpacityReset} {
			a := wc.Actions.Get(id)
			if a == nil {
				continue
			}
			actionID := id
			a.Handler = func() { applyOpacity(actionID) }
		}
		// Super+1..9 / Super+0 в режиме ПЛИТОК выбирают ПЛИТКУ по порядку
		// DFS - паритет со вкладками (SPEC U3/U4, решение 16.21; раньше
		// Alt+1..9: замечание 2026.11.20 «Alt+1 в плитках ничего не делает»).
		selectPaneByIndex := func(index int) {
			if tiles == nil {
				return
			}
			ids := tiles.IDs()
			if index >= 0 && index < len(ids) {
				_ = tiles.Select(ids[index])
			}
		}
		for i := 1; i <= 9; i++ {
			id := fyneterm.ActionID("tab-select-" + strconv.Itoa(i))
			a := wc.Actions.Get(id)
			if a == nil {
				continue
			}
			index := i - 1
			a.Enabled = func() bool {
				if inTiles() {
					return tiles != nil && index < tiles.Count()
				}
				return tabs != nil && index < tabs.Count()
			}
			a.Handler = func() {
				if inTiles() {
					selectPaneByIndex(index)
					return
				}
				if tabs != nil {
					tabs.Select(index)
				}
			}
		}
		// Super+0 - последняя вкладка/плитка.
		if a := wc.Actions.Get(actionTabLast); a != nil {
			a.Enabled = func() bool {
				if inTiles() {
					return tiles != nil && tiles.Count() > 0
				}
				return tabs != nil && tabs.Count() > 0
			}
			a.Handler = func() {
				if inTiles() {
					if tiles != nil {
						n := tiles.Count()
						if n > 0 {
							selectPaneByIndex(n - 1)
						}
					}
					return
				}
				if tabs != nil && tabs.Count() > 0 {
					tabs.Select(tabs.Count() - 1)
				}
			}
		}
		// Остальные действия вкладок в режиме плиток недоступны
		// (SPEC U4/L5); tab-select-N и tab-last обработаны выше.
		lockTabActionsToTabsMode(wc.Actions, getMode)
		// Ctrl+Shift+W закрывает вкладку в режиме вкладок и ПЛИТКУ в
		// режиме плиток (SPEC U4/L4) - одно действие, разное поведение.
		// Ctrl+PageDown/PageUp в плитках переключают ПЛИТКИ (по дереву),
		// в вкладках - вкладки (SPEC U4/L10). Tab остаётся программе:
		// Ctrl+Tab намеренно не занимаем (его перехватывают WM/IDE).
		for _, id := range []fyneterm.ActionID{actionTabNext, actionTabPrev} {
			a := wc.Actions.Get(id)
			if a == nil {
				continue
			}
			prevEnabled := a.Enabled
			actionID := id
			a.Enabled = func() bool {
				if inTiles() {
					return tiles != nil && tiles.Count() >= 2
				}
				if prevEnabled != nil {
					return prevEnabled()
				}
				return tabs != nil && tabs.Count() > 1
			}
			a.Handler = func() {
				if inTiles() && tiles != nil {
					if actionID == actionTabNext {
						tiles.NextPane()
					} else {
						tiles.PrevPane()
					}
					return
				}
				if tabs == nil {
					return
				}
				if actionID == actionTabNext {
					tabs.Next()
				} else {
					tabs.Prev()
				}
			}
		}
		// Перестановка ПЛИТОК теми же клавишами, что и вкладок (SPEC
		// U4/L4/L12): Ctrl+Shift+Left/Right/Home/End и Ctrl+Shift+N.
		moveIDs := []fyneterm.ActionID{actionTabMoveLeft, actionTabMoveRight,
			actionTabMoveFirst, actionTabMoveLast}
		for i := 1; i <= 10; i++ {
			moveIDs = append(moveIDs,
				fyneterm.ActionID(tabMoveToPrefix+strconv.Itoa(i)))
		}
		for _, id := range moveIDs {
			a := wc.Actions.Get(id)
			if a == nil {
				continue
			}
			actionID := id
			a.Enabled = func() bool {
				if inTiles() {
					return tileMoveEnabled(tiles, actionID)
				}
				return tabActionEnabled(tabs, actionID)
			}
			a.Handler = func() {
				if inTiles() && tiles != nil {
					tileMove(tiles, actionID)
					return
				}
				switch actionID {
				case actionTabMoveLeft:
					moveActiveTab(tabs, -1)
				case actionTabMoveRight:
					moveActiveTab(tabs, +1)
				case actionTabMoveFirst:
					moveActiveTo(tabs, 0)
				case actionTabMoveLast:
					moveActiveTo(tabs, tabs.Count()-1)
				default:
					if pos, ok := tabMovePos(actionID); ok {
						moveActiveTo(tabs, pos)
					}
				}
			}
		}
		// Ctrl+Shift+T: в вкладках - новая вкладка, в ПЛИТКАХ - новая
		// ПЛИТКА (SPEC U4/L12, требование пользователя 2026.11.20).
		if a := wc.Actions.Get(actionTabNew); a != nil {
			a.Enabled = func() bool {
				if inTiles() {
					return tiles != nil
				}
				return tabs != nil
			}
			// Новый лист В КОНЕЦ: вкладка или плитка (SPEC U4/L13).
			// В плитках - раскладка по каталогу для нового числа (как
			// новая вкладка + переход в плитки), сплит активной плитки -
			// отдельные сочетания Ctrl+Shift+E/O.
			a.Handler = func() {
				_ = newPaneOrTab(tabs, tiles, inTiles,
					func(n int) string {
						if v := favoriteFor(n); v != "" {
							return v
						}
						return state.Config.Layout.Preset
					},
					rememberLayout)
			}
		}
		if a := wc.Actions.Get(actionTabClose); a != nil {
			// Доступность: в плитках - при наличии плиток (tabs.Count()
			// там 0, и исходный Enabled отключал действие), в вкладках -
			// как обычно (SPEC U4/L5).
			a.Enabled = func() bool {
				if inTiles() {
					return tiles != nil && tiles.Count() > 0
				}
				return tabActionEnabled(tabs, actionTabClose)
			}
			a.Handler = func() {
				if inTiles() && tiles != nil {
					_ = tiles.ClosePane(tiles.ActiveID())
					return
				}
				if tabs != nil {
					_ = tabs.RequestCloseActive()
				}
			}
		}
		// Окно настроек (SPEC U2): обработчик нужен реестру КАЖДОЙ
		// вкладки - меню и горячие клавиши вызывают реестр АКТИВНОЙ
		// вкладки, и во второй вкладке пункт «Настройки» молча ничего
		// не делал (баг 0056). Сам обработчик назначается ниже, когда
		// созданы контейнер вкладок и подгонка размера.
		installSettingsAction(wc.Actions, func() {
			if openPreferences != nil {
				openPreferences()
			}
		})
		// Руководство пользователя (F1 и пункт меню) в реестре КАЖДОГО
		// листа, как у настроек (SPEC U11).
		installHelpAction(wc.Actions, openHelpWindow)
		// Экранная клавиатура: включение/выключение на ходу (SPEC-MOBILE).
		installOSKToggleAction(wc.Actions, func() {
			if toggleOSK != nil {
				toggleOSK()
			}
		})
		// Высота клавиш OSK: пункты меню, доступны только при показанной
		// клавиатуре (SPEC-MOBILE M5.2).
		installOSKKeysActions(wc.Actions,
			func() { stepOSKKeys(+oskKeyStep) },
			func() { stepOSKKeys(-oskKeyStep) },
			resetOSKKeys,
			func() bool { return oskActive })
		// Масштаб всего UI (SPEC W2c): те же действия, что Ctrl+plus/
		// minus/0, но меняют масштаб интерфейса, а не только кегль
		// терминала.
		for id, dir := range map[fyneterm.ActionID]int{
			fyneterm.ActionZoomIn:    +1,
			fyneterm.ActionZoomOut:   -1,
			fyneterm.ActionZoomReset: 0,
		} {
			d := dir
			if a := wc.Actions.Get(id); a != nil {
				a.Handler = func() {
					if applyUIScale == nil {
						return
					}
					if d == 0 {
						// Сброс масштаба: в планшетном режиме — обратно к
						// АВТОПОДБОРУ (80 колонок), иначе 1.0.
						if autoScale > 0 {
							state.WindowState.SetUIScaleAuto(true)
							applyUIScale(autoScale)
							return
						}
						state.WindowState.SetUIScaleAuto(false)
						applyUIScale(1)
						return
					}
					// Масштаб выбран пользователем: запоминаем и больше не
					// пересчитываем автоматически (баг 0143).
					state.WindowState.SetUIScaleAuto(false)
					applyUIScale(uiScaleNext(uiScale, d))
				}
			}
		}
		// Поворот мобильного представления (Ctrl+Shift+R по умолчанию).
		if a := wc.Actions.Get(cterm.ActionMobileRotate); a != nil {
			a.Handler = func() {
				if rotateMobile != nil {
					rotateMobile()
				}
			}
		}
		// Заголовок окна: принимаем OSC 0/2 только от АКТИВНОГО листа,
		// иначе фоновая вкладка меняла бы заголовок окна.
		term.SetCallbacks(withTitle(term.Callbacks(), func(t string) {
			aw := activeWidget()
			if aw == nil || aw.Terminal() != term {
				// Фоновая вкладка/плитка НЕ меняет заголовок окна
				// (SPEC U9d).
				return
			}
			fyne.Do(func() { applyTitle(aw) })
		}))
		wc.Log = state.Log
		return wc
	}
	wcfg := setupWidget(term)
	// snap держит желаемую сетку в знаках (SPEC W11): переключение
	// вкладок и появление панели её не меняют (баг 0024).
	// snapInputs возвращает клетку активного листа и занятую панелью
	// вкладок/клавиатурой площадь. Один источник для подгонки и для
	// запоминания ВНЕШНЕГО размера (баг 0116): иначе сетка считалась бы
	// по другим величинам.
	snapInputs := func() (cell, bar fyne.Size, ok bool) {
		w := activeWidget()
		if winRef == nil || w == nil {
			return fyne.Size{}, fyne.Size{}, false
		}
		cw, ch := w.CellSize()
		if cw <= 0 || ch <= 0 {
			return fyne.Size{}, fyne.Size{}, false
		}
		if tabs != nil {
			bar = tabs.BarSize()
		}
		bar.Height += oskExtraHeight
		return fyne.NewSize(float32(cw), float32(ch)), bar, true
	}
	// snapWindow приводит размер окна к целым клеткам текущей сетки.
	snapWindow := func() {
		w := activeWidget()
		if !snapCells || winRef == nil || w == nil {
			return
		}
		// В режиме плиток окно заполняет раскладка: подгонка под сетку
		// активной плитки сжала бы окно до одной плитки (SPEC U4/L1).
		if inTiles() {
			return
		}
		if time.Now().Before(snapPauseUntil) {
			return
		}
		// Развёрнутое/полноэкранное окно менять нельзя: WM такой
		// запрос отвергает, а Fyne считает его выполненным - канва
		// расходится с реальным окном, и непокрытая область остаётся
		// белой (баг 0018). Признак приложения проверяем ОТДЕЛЬНО от
		// _NET_WM_STATE: часть WM (или его отсутствие) состояние не
		// выставляет, и тогда подгонка записала бы размер экрана как
		// «обычный» (баг 0057).
		if fullScreenOn.Load() {
			return
		}
		if ws, err := fyneterm.WindowStateOf(); err == nil &&
			(ws.Maximized || ws.FullScreen) {
			return
		}
		// Канва могла разойтись с настоящим окном (WM отверг запрос
		// раньше): приводим её к реальности, иначе полосы останутся.
		// Окно обычное: запоминаем его геометрию как «до разворота».
		if cols, rows := w.GridSize(); cols > 0 && rows > 0 {
			x, y, err := fyneterm.WindowPosition()
			normal.set(cols, rows, [2]int{x, y}, err == nil)
		}
		if rw, rh, ok := realWindowSize(winRef); ok {
			cur := winRef.Canvas().Size()
			if absFloat(float64(cur.Width-rw)) > 2 ||
				absFloat(float64(cur.Height-rh)) > 2 {
				if state.Log != nil {
					state.Log.Debug("window size mismatch, resync canvas",
						"canvas_w", cur.Width, "canvas_h", cur.Height,
						"real_w", rw, "real_h", rh)
				}
				winRef.Resize(fyne.NewSize(rw, rh))
				return
			}
		}
		// Видимая панель вкладок занимает место в окне (SPEC U3): её
		// высота входит в целевой размер, а сетка считается по контенту.
		cellSize, bar, ok := snapInputs()
		if !ok {
			return
		}
		before := winRef.Canvas().Size()
		// Если WM только что изменил размер сам (прилипание к краю,
		// «четвертинка», плитка), наша подгонка под клетки вызывает
		// ответный configure — окно дёргается. Проверяем, остался ли
		// применённый размер, и при откате WM приостанавливаем подгонку.
		prevWant := snap.want
		snap.Snap(winRef, cellSize, bar)
		if prevWant.Width > 0 {
			wantCopy := snap.want
			time.AfterFunc(500*time.Millisecond, func() {
				fyne.Do(func() {
					if winRef == nil {
						return
					}
					got := winRef.Canvas().Size()
					if !sameSize(got, wantCopy) {
						// WM переиграл размер (tiling/snap): не боремся.
						snapMu.Lock()
						snapPauseUntil = time.Now().Add(2 * time.Second)
						snapMu.Unlock()
					}
				})
			})
		}
		if state.Log != nil {
			cols, rows := snap.Grid()
			state.Log.Debug("snap window", "before", before,
				"applied", snap.applied, "want", snap.want,
				"bar", bar, "cell_w", cellSize.Width,
				"cell_h", cellSize.Height,
				"grid", [2]int{cols, rows}, "after", winRef.Canvas().Size())
		}
	}
	// scheduleSnap взводит таймер подгонки (повторные события продлевают
	// ожидание). Вызывается из раскладки, поэтому сам Resize - только
	// через fyne.Do: иначе самодедлок блокировок Fyne (баг 0005).
	scheduleSnap := func() {
		if !snapCells {
			return
		}
		snapMu.Lock()
		if snapTimer != nil {
			snapTimer.Stop()
		}
		snapTimer = time.AfterFunc(snapSettleDelay, func() {
			fyne.Do(func() {
				// Если фактический размер отличается от того, что просили
				// МЫ, значит его выставил WM (прилипание к краю/углу,
				// плитка) или пользователь мышью — подгонять под клетки
				// нельзя: WM вернёт свой размер, окно задёргается.
				if winRef == nil {
					return
				}
				cur := winRef.Canvas().Size()
				if snap.want.Width > 0 && !sameSize(cur, snap.want) {
					if state.Log != nil {
						state.Log.Debug("snap skipped: external resize",
							"cur", cur, "our", snap.want)
					}
					// Внешний размер (пользователь/WM): НЕ запоминаем
					// его как «принятый» — иначе следующий вызов
					// подгонки увидел бы «окно на месте» и сетка
					// осталась бы старой, а окно «прыгнуло» бы позже
					// (баг 0116). Переходим к обычной подгонке: она
					// пересчитает сетку по фактическому размеру и
					// выровняет окно по клеткам (SPEC W11).
				}
				snapWindow()
			})
		})
		snapMu.Unlock()
	}
	// Уменьшение окна по высоте может сделать клавиатуру выше окна:
	// подрезаем её до физически помещающегося размера. При обычном
	// (помещающемся) размере высота клавиш не меняется.
	scheduleOSKFit := func(maxH float32) {
		if oskPanelRef == nil || winRef == nil {
			return
		}
		if oskFitTimer != nil {
			oskFitTimer.Stop()
		}
		oskFitTimer = time.AfterFunc(20*time.Millisecond, func() {
			fyne.Do(func() {
				if oskPanelRef == nil || winRef == nil {
					return
				}
				if maxH <= 0 {
					maxH = winRef.Canvas().Size().Height
				}
				if lim, ok := oskFitScale(oskPanelRef, maxH); ok {
					oskPanelRef.SetKeyScale(lim)
					applyOSKKeyScale()
					saveOSKState(oskPanelRef, oskShown)
				}
			})
		})
	}
	wcfg.OnResize = scheduleSnap
	// Смена сетки (например, смена шрифта) тоже подгоняет окно, но
	// отложенно - из раскладки окно не трогаем.
	// Сетка могла измениться из-за шрифта/масштаба (клетка другая -
	// пересчёт внутри snapper) или из-за панели вкладок (клетка та же -
	// сетку не трогаем).
	wcfg.OnGridChange = func(int, int) { scheduleSnap() }

	// Окно настроек (SPEC U2): действие реестра, доступное из хоткея
	// (Ctrl+,) и из контекстного меню (U1/U3). Один обработчик на
	// приложение; его вызывают реестры ВСЕХ вкладок (баг 0056).
	openPreferences = func() {
		applySettingsCB := func(c *cterm.Config, over *vt.Theme) error {
			// Горячие клавиши: привязки из формы применяются к
			// реестрам ВСЕХ вкладок сразу же (конфликт - ошибка в
			// строке состояния окна настроек, SPEC U2 п.7). Раньше -
			// только к первой, и во второй вкладке оставались старые
			// сочетания (баг 0056).
			bindTargets := []*fyneterm.Terminal{termWidget}
			if inTiles() && tiles != nil {
				bindTargets = tiles.Panes()
			} else if tabs != nil {
				if list := tabs.Widgets(); len(list) > 0 {
					bindTargets = list
				}
			}
			if err := applyBindingsToWidgets(c, bindTargets); err != nil {
				return err
			}
			// Настройки применяются ко ВСЕМ вкладкам (по кнопке
			// «Применить»/«ОК»): раньше шрифт и тема менялись
			// только у первой, и выбор темы «не оказывал
			// влияния», если работаешь во второй (баг 0030).
			th, err := cterm.ResolveTheme(c.Theme)
			if err != nil {
				return err
			}
			// Правка цветов без «Сохранить тему»: применяем то,
			// что видно в редакторе «Цветов».
			if over != nil {
				th = *over
			}
			// Одна установка темы — СРАЗУ с действующим масштабом UI:
			// раньше здесь ставилась newTerminalTheme, а затем
			// applyUIScale ставил newScaledTheme — два полных пересбора
			// интерфейса («ОК» в настройках ~1.5 с; баг 0127). И только
			// если тема/масштаб реально изменились: SetTheme пересобирает
			// весь интерфейс.
			scale := clampUIScale(c.UI.Scale)
			if over != nil || c.Theme != appliedTheme || scale != uiScale {
				if app := fyne.CurrentApp(); app != nil {
					app.Settings().SetTheme(
						newScaledTheme(newTerminalTheme(th), float32(scale)))
				}
				appliedTheme = c.Theme
			}
			// Фон окна (под прозрачной панелью вкладок) - в цвет НОВОЙ
			// темы: иначе панель остаётся в цвете прежней (баг 0233).
			setWindowBackground(th)
			// Шрифт листов — СРАЗУ с масштабом UI (иначе при
			// ui.scale != 1 кегль терял масштаб, если applyUIScaleWith
			// не вызывается на повторное «ОК»; баг 0127).
			cc := *c
			cc.Font.Size = c.Font.Size * scale
			if inTiles() && tiles != nil {
				// Режим плиток: настройки - каждому листу дерева.
				if err := applySettingsToWidgets(tiles.Panes(), &cc,
					th); err != nil {
					return err
				}
			} else if err := applySettingsToAllTabs(tabs, termWidget,
				&cc, th); err != nil {
				return err
			}
			// Раскладка: режим и минимумы клеток применяются на ходу
			// (SPEC U4/L1/L4); перенос листов не пересоздаёт сеансы.
			if tiles != nil {
				tiles.SetMinCells(c.Layout.MinCols, c.Layout.MinRows)
				// Номера плиток (SPEC U9) применяются на ходу.
				tiles.SetShowNumbers(c.Layout.PaneNumbersEnabled())
				tiles.Refresh()
			}
			// Цвета панели вкладок - из темы терминала: после смены
			// темы пересобрать кнопки и передать тему контейнеру
			// (иначе плашки остаются прежними до перезапуска).
			if tabs != nil {
				tabs.SetTheme(th)
			}
			if err := applyLayoutMode(c.Layout.Mode); err != nil {
				return err
			}
			// Тема запоминается в действующей конфигурации: новые
			// вкладки берут её из конфигурации (баг 0032), а не
			// тему свежего движка по умолчанию.
			state.Config.Theme = c.Theme
			state.Theme = th
			// Размер шрифта из формы - новый БАЗОВЫЙ размер (к нему
			// возвращает Ctrl+0), он же действующий: глобальный
			// масштаб общий для всех листов (SPEC I10).
			fontChanged := c.Font.Size != baseFontSize
			baseFontSize = c.Font.Size
			// Масштаб/шрифты: тема уже поставлена с нужным масштабом,
			// поэтому повторно её не ставим (setTheme=false). Полный
			// пересчёт нужен только при реальной смене масштаба/кегля
			// (иначе «ОК» в настройках ~1.5 с; баг 0127).
			if applyUIScaleWith != nil && (scale != uiScale || fontChanged) {
				applyUIScaleWith(scale, false)
			}
			// Панель вкладок: порог, положение и компактный
			// режим меняются на ходу (SPEC U3 п.2); высота
			// панели входит в размер окна - пересчитать сетку.
			if tabs != nil {
				tabs.SetMinTabs(c.Tabs.MinTabs())
				tabs.SetPosition(tabBarPosition(c.Tabs.BarPosition()))
				tabs.SetCompact(c.Tabs.CompactMode())
				// Подпись вкладок (SPEC U3 п.7): режим и номер меняются на
				// ходу - иначе новая настройка подействовала бы только
				// на следующий OSC-заголовок.
				tabs.SetTitleMode(c.Tabs.TitleModeValue())
				tabs.SetTitleNumber(c.Tabs.TitleNumberEnabled())
				scheduleSnap()
			}
			if tiles != nil {
				tiles.SetTitleMode(c.Tabs.TitleModeValue())
			}
			tabConfirm.Store(c.Tabs.ConfirmCloseMode())
			windowConfirm.Store(c.Window.ConfirmCloseMode())
			// Уровень журнала меняется на ходу (SPEC Q8);
			// файл/поток/формат - только при следующем запуске.
			if state.Log != nil {
				if lvl, err := xlog.ParseLevel(c.Log.Level); err == nil {
					state.Log.SetLevel(lvl)
				}
			}
			return nil
		}
		// Мобильный режим: настройки — ВСТРОЕННЫЕ (overlay), без
		// отдельного окна ОС (SPEC-MOBILE P3). Раньше здесь стоял
		// `return` без вызова, и «Настройки» молча ничего не делали
		// (баг 0094).
		if cfg.Mobile && osh != nil {
			showSettingsEmbedded(state, activeWidget(), applySettingsCB, osh)
			return
		}
		showSettingsWindow(state, activeWidget(), applySettingsCB)
	}

	termWidget, err = fyneterm.NewTerminal(wcfg)
	if err != nil {
		return err
	}
	// Масштаб UI (SPEC W2c): тема Fyne, шрифт ВСЕХ листов, клавиатура и
	// действующая конфигурация (чтобы новые листы создавались с тем же
	// кеглем). Окно при этом не меняется (SPEC W11b).
	// applyUIScaleWith применяет масштаб UI. setTheme=false — тему уже
	// поставил вызывающий (окно настроек ставит её с НУЖНЫМ масштабом
	// сразу): второй SetTheme пересобирал весь интерфейс и «ОК» в
	// настройках занимал ~1.5 с (замечание пользователя 2026.11.22,
	// баг 0127).
	applyUIScaleWith = func(s float64, setTheme bool) {
		s = clampUIScale(s)
		uiScale = s
		currentUIScale = s
		if app := fyne.CurrentApp(); app != nil && setTheme {
			app.Settings().SetTheme(
				newScaledTheme(newTerminalTheme(state.Theme), float32(s)))
		}
		// Масштаб меняется только вместе с темой (вызывающий передал её
		// уже с нужным масштабом), но фон окна держим в согласии всегда.
		if setTheme {
			setWindowBackground(state.Theme)
		}
		// Руководство (окно и встроенный overlay) пересобирается под новый
		// масштаб: иначе RichText остаётся с прежними метриками/переносами
		// и вёрстка «съезжает» (баг 0081). Размер окна не меняется.
		if openHelp != nil {
			openHelp.refreshTheme()
		}
		size := baseFontSize * s
		for _, w := range sheetTargets(inTiles(), tiles, tabs, termWidget) {
			if w != nil {
				_ = w.SetFontSize(size, false)
			}
		}
		// Новые вкладки/плитки берут кегль и масштаб из конфигурации.
		state.Config.Font.Size = size
		state.Config.UI.Scale = s
		state.WindowState.SetUIScale(s)
		// Подписи панели вкладок - того же кегля, что текст терминала
		// (баг 0122): при Ctrl+plus/minus они меняются вместе с ним.
		if tabs != nil {
			tabs.SetLabelSize(tabLabelSize(size))
		}
		fyneosk.SetUIScale(float32(s))
		if oskPanelRef != nil {
			oskExtraHeight = oskPanelRef.MinSize().Height
			if osh != nil {
				osh.Relayout()
			}
			if winRef != nil && winRef.Content() != nil {
				winRef.Content().Refresh()
				// Окно НЕ трогаем (SPEC W11b): смена масштаба меняет
				// кегль/клавиатуру, а не размер окна. Прежний
				// winRef.Resize(тем же размером) заставлял WM/канву
				// пересогласовать размер и провоцировал Snap; adopt
				// фиксирует сетку под новую клетку/клавиатуру без
				// изменения окна (баг 0167).
				if w := activeWidget(); w != nil {
					cw, ch := w.CellSize()
					if cw > 0 && ch > 0 {
						var bar fyne.Size
						if tabs != nil {
							bar = tabs.BarSize()
						}
						bar.Height += oskExtraHeight
						adoptLayout(&snap, winRef,
							fyne.NewSize(float32(cw), float32(ch)), bar)
						snapMu.Lock()
						snapPauseUntil = time.Now().Add(snapSettleDelay)
						snapMu.Unlock()
					}
				}
			}
		}
		if state.Log != nil {
			// tab_label_px - кегль подписи панели вкладок: он должен
			// совпадать со шрифтом терминала в px (pt*96/72), иначе
			// заголовки вкладок читаются мельче вывода (баг 0122).
			state.Log.Info("ui scale", "scale", s, "font_pt", size,
				"tab_label_px", tabLabelSize(size))
		}
	}
	// applyUIScale - обычный путь (смена масштаба действиями: Ctrl+plus).
	applyUIScale = func(s float64) { applyUIScaleWith(s, true) }

	// Окно. Тема Fyne перекрашивается под фон терминала: пока кадр
	// после изменения размера не отрисован, открывшаяся область
	// закрашивается цветом канвы (белым в светлой теме Fyne - баг 0018).
	// XInitThreads ДО создания первого подключения Xlib (Fyne/GLFW):
	// ленивый вызов после NewWithID небезопасен (аудит AUD-2-06).
	if err := fyneterm.InitX11Threads(); err != nil &&
		!errors.Is(err, fyneterm.ErrUnsupportedPlatform) {
		return fmt.Errorf("XInitThreads: %w", err)
	}
	a := app.NewWithID(appID)
	// Иконка приложения (панель задач, док, заголовок окна): встроенная
	// "$_" или файл window.icon (SPEC W13).
	a.SetIcon(iconFor(cfg.Window.Icon))
	// Мобильный режим: строки меню и списков вдвое выше (U-58) - пальцем
	// иначе не попасть в пункт (Material 48 dp, HIG 44 pt). Тема ставится
	// ниже, поэтому флаг выставляем до неё.
	touchMenu.Store(cfg.Mobile)
	// Высота клавиатуры в мобильном режиме задаётся НЕ высотой ряда, а
	// key-scale (долей ширины клавиши): в портрете ряды раскладываются по
	// ширине, и FYNEOSK_ROW на высоту не влияет (U-59). Значение - в
	// createOSK, чтобы не перебивать сохранённое пользователем.
	a.Settings().SetTheme(newTerminalTheme(state.Theme))
	win := a.NewWindow(cfg.Window.Title)
	// WM_CLASS/instance для X11: GLFW инициализирован CreateWindow выше,
	// окно создаётся в Show. Класс берётся из window.name (по умолчанию
	// "cterm", как StartupWMClass в .desktop); без явного класса WM
	// берёт его из заголовка окна (баг 0012).
	setX11WindowClass(cfg.Window.Name)
	winRef = win
	win.SetPadded(false)
	// Под терминалом - прямоугольник цвета темы: если канва окажется на
	// пиксель больше содержимого (округление HiDPI, отказ WM), полоса
	// будет цветом фона терминала, а не белой (баг 0018). Цвет следует
	// за темой и при смене её на ходу (баг 0233): прямоугольник лежит ПОД
	// панелью вкладок, у которой своего фона нет, поэтому устаревший цвет
	// выглядел как «фон вкладок не меняется».
	bgRect := canvas.NewRectangle(state.Theme.BackgroundColor())
	windowBg = bgRect

	// Контейнер вкладок (SPEC U3): панель скрыта, пока вкладка одна.
	// Первая вкладка создаётся приложением ниже (окно получает размер до
	// старта процесса, баг 0001), остальные - через StartSession ниже.
	// Новый лист стартует в рабочем каталоге активного (SPEC U3, баг
	// 0220): после cd в текущей вкладке новая вкладка открывается там же,
	// как в xfce4-terminal, а не в каталоге запуска cterm (обычно ~).
	newTabSession := func(cols, rows int) (fyneterm.Session, error) {
		opts := extraSheetOptions(cfg, activeWidget())
		opts.Cols, opts.Rows = cols, rows
		return fyneterm.StartPTY(opts)
	}
	// Спрашивать ли подтверждение при закрытии вкладки с работающим
	// процессом (tabs.confirm-close); меняется на ходу из окна настроек
	// (объявлено выше: нужно обработчику окна настроек).
	tabConfirm.Store(cfg.Tabs.ConfirmCloseMode())
	windowConfirm.Store(cfg.Window.ConfirmCloseMode())

	// Подтверждение закрытия вкладки с работающим процессом (SPEC U3 п.4):
	// диалог Fyne асинхронный, поэтому Tabs спрашивает «можно?», получает
	// false и ничего не закрывает; по согласию вкладку закрывает уже
	// обработчик диалога (Tabs.CloseWidget).
	confirmTabClose := func(w *fyneterm.Terminal) bool {
		if !tabConfirm.Load() {
			return true
		}
		showCloseTabConfirm(win, func() {
			if tabs != nil {
				_ = tabs.CloseWidget(w)
			}
		})
		return false
	}
	tabs, err = fyneterm.NewTabs(fyneterm.TabsConfig{
		WidgetConfig: setupWidget,
		StartSession: newTabSession,
		MinTabs:      cfg.Tabs.MinTabs(),
		BarPosition:  tabBarPosition(cfg.Tabs.BarPosition()),
		Compact:      cfg.Tabs.CompactMode(),
		// Кегль подписи вкладки - как у шрифта терминала (баг 0122):
		// иначе заголовки вкладок читаются заметно мельче текста в
		// терминале. Размер листа уже масштабирован (font.size*ui.scale).
		LabelSize:    tabLabelSize(cfg.Font.Size * uiScale),
		ConfirmClose: confirmTabClose,
		// Подпись вкладки (SPEC U3 п.7): режим и номер - в настройках
		// «Вкладки»; непонятный режим = auto (Validate сообщает).
		TitleMode:   cfg.Tabs.TitleModeValue(),
		TitleNumber: cfg.Tabs.TitleNumberEnabled(),
		// Мобильный режим: «⋯» и ручка плитки - тач-цели не меньше
		// TouchTarget (SPEC-MOBILE M4.3/M10.4): иначе до настроек
		// пальцем не добраться (баги 0079/0080).
		TouchTargets: cfg.Mobile,
		// Меню заголовка вкладки (SPEC U1 п.5): правый клик по кнопке.
		BarMenu: func(w *fyneterm.Terminal, ev fyne.PointEvent) {
			if winRef == nil {
				return
			}
			pos := ev.AbsolutePosition
			if pos == (fyne.Position{}) {
				pos = ev.Position
			}
			showBarMenu(winRef, tabs, w, pos)
		},
		TabMenu: func(w *fyneterm.Terminal, ev fyne.PointEvent) {
			if winRef == nil {
				return
			}
			abs := fyne.CurrentApp().Driver().
				AbsolutePositionForObject(w).Add(ev.Position)
			showTabMenu(winRef, tabs, w, abs)
		},
		// Последняя вкладка закрыта (процесс завершился или её закрыли):
		// сохранить состояние и закрыть ОКНО. Завершение процесса в
		// отдельной вкладке обрабатывает Tabs.watch - окно не трогается,
		// пока живы другие вкладки (баг 2026.11.20: выход в первой
		// вкладке завершал всё приложение).
		OnEmpty: func() {
			fyne.Do(func() {
				// Сеансы закрываются, состояние сохраняется, окно
				// закрывается - через общий обработчик (closewin.go,
				// баг 0021): после потери окна он НЕ вызывает Close
				// (двойное разрушение окна = SIGABRT).
				if wclose != nil {
					wclose.Empty(cfg.Terminal.Hold)
					return
				}
				tabs.Shutdown()
				saveOSKState(oskPanelRef, oskShown)
				if saveState != nil {
					saveState()
				}
				if cfg.Terminal.Hold {
					return
				}
				// Приложение уже выходит (сигнал, закрытие окна):
				// window.Close() после остановки драйвера Fyne паникует
				// NotInitialized (баг 0006).
				if windowClosed.Load() {
					return
				}
				win.Close()
			})
		},
		OnActiveChange: func(w *fyneterm.Terminal) {
			// Окно уже закрывается: не трогаем Fyne/GLFW (баг 0179:
			// watcher сеанса после Ctrl+C успевал вызвать SetTitle).
			if windowClosed.Load() {
				return
			}
			if w == nil {
				winRef.Canvas().Unfocus()
				return
			}
			if termAttached {
				focusTab(winRef, w)
			}
			applyTitle(w)
			scheduleSnap()
		},
	})
	if err != nil {
		return err
	}
	// Контейнер плиток (SPEC U4): создаётся всегда, режим переключается
	// без пересоздания терминалов (Tabs.DetachAll/Tiles.AttachAll).
	tiles, err = fyneterm.NewTiles(fyneterm.TilesConfig{
		WidgetConfig: setupWidget,
		// Номера плиток (SPEC U9): умолчание включено, в конфиге -
		// признак отключения.
		ShowNumbers:  boolPtr(cfg.Layout.PaneNumbersEnabled()),
		StartSession: newTabSession,
		Divider:      fyneterm.DefaultDivider,
		MinCols:      cfg.Layout.MinCols,
		MinRows:      cfg.Layout.MinRows,
		// Заголовки плиток - те же правила, что у вкладок (SPEC U3 п.7):
		// при переходе tiles<->tabs подпись не меняет вид.
		TitleMode: cfg.Tabs.TitleModeValue(),
		// Ручка плитки на планшете - тач-цель (SPEC-MOBILE M4.3/M10.4,
		// баги 0079/0080): меню плитки = путь к настройкам/справке.
		TouchTargets: cfg.Mobile,
		OnActiveChange: func(w *fyneterm.Terminal) {
			if w == nil || winRef == nil {
				return
			}
			if termAttached {
				focusTab(winRef, w)
			}
			applyTitle(w)
		},
		// Клик по ручке плитки (без drag) - меню плитки; drag - перемещение.
		OnGripMenu: func(w *fyneterm.Terminal, pos fyne.Position) {
			showPaneMenu(winRef, tiles, w, pos)
		},
		OnEmpty: func() {
			fyne.Do(func() {
				// См. вкладки выше: общий обработчик окна (closewin.go,
				// баг 0021).
				if wclose != nil {
					wclose.Empty(cfg.Terminal.Hold)
					return
				}
				if saveState != nil {
					saveState()
				}
				if cfg.Terminal.Hold {
					return
				}
				// См. вкладки выше: после остановки драйвера Fyne окно
				// не трогаем (баг 0006).
				if windowClosed.Load() {
					return
				}
				win.Close()
			})
		},
	})
	if err != nil {
		return err
	}
	deck = container.NewMax(bgRect, tabs.Container())
	// Запасной путь для одиночных клавиш (F1, F11): Fyne не считает
	// клавишу без модификатора сочетанием, поэтому она доходит только до
	// сфокусированного виджета, а при ПОТЕРЯННОМ фокусе (перестройка
	// содержимого окна/клавиатуры) уходит в canvas.OnTypedKey. Здесь она
	// отдаётся действиям приложения (баг 0095). Overlay сохраняет и
	// восстанавливает этот обработчик (prevKeys).
	win.Canvas().SetOnTypedKey(func(ev *fyne.KeyEvent) {
		if ev == nil {
			return
		}
		if aw := activeWidget(); aw != nil {
			dispatchSingleKey(aw.Actions(), ev.Name)
		}
	})
	// Слой встроенных окон: в мобильном режиме настройки и справка
	// открываются ПОВЕРХ терминала в этом же окне (SPEC-MOBILE P3).
	osh = newOverlayHost(win, deck)
	osh.onBottomOverflow = func(maxH float32) { scheduleOSKFit(maxH) }

	// Aurora/киоск/планшет: системной экранной клавиатуры нет (в lipstick
	// отсутствуют протоколы text-input/input-method), поэтому встраиваем
	// свою панель. Включается флагом --osk/CTERM_OSK=1, а также на ходу -
	// Ctrl+Alt+K или пунктом меню «Экранная клавиатура» (SPEC-MOBILE M10).
	// Из самой клавиатуры выключить её НЕЛЬЗЯ: такой клавиши в панели нет,
	// поэтому «запереться» без физической клавиатуры невозможно.
	// Планшетные размеры клавиш в мобильном режиме (SPEC-MOBILE M5.2):
	// ряд ~110 px — при 10-11 колонках клавиша почти квадратная. На
	// десктопе остаются компактные 56/44.
	if cfg.MobileFullScreen {
		// Планшетные (крупные) клавиши — только полноэкранный
		// планшетный режим; на десктопе --mobile оставляет компактные.
		fyneosk.SetRowHeights(110, 110)
	}
	createOSK := func() *fyneosk.Panel {
		// Ввод всегда идёт в АКТИВНЫЙ лист (вкладку/плитку), а не в
		// первую: при нескольких вкладках экранная клавиатура писала в
		// первую (баг 2026.11.21). activeWidget() возвращает текущий.
		target := func() *fyneterm.Terminal {
			if w := activeWidget(); w != nil {
				return w
			}
			return termWidget
		}
		// Тап по OSK забирает фокус канвы — после каждой клавиши возвращаем его
		// терминалу, иначе перестаёт работать физическая клавиатура (S1.1).
		refocus := func() {
			// До AttachTab терминала ещё нет в канве: fyneosk зовёт onDone
			// уже при первичной сборке панели (SetLanguage) и при смене
			// масштаба, и Focus на невставленном tw даёт "Failed to focus"
			// (баг 0168). После AttachTab фокус ставит focusActiveSheet.
			if !termAttached {
				return
			}
			// Встроенное окно (справка/настройки) открыто: фокус остаётся
			// у его перехватчика, иначе после тапа по экранной клавиатуре
			// физический Esc уходил в терминал и окно не закрывалось
			// (баг 0124).
			if osh != nil && osh.Visible() {
				osh.Focus()
				return
			}
			tw := target()
			if win == nil || tw == nil {
				return
			}
			// Уже в фокусе — не трогаем: смена фокуса тянет перерисовку и
			// добавляет задержку к каждому нажатию.
			if f := win.Canvas().Focused(); f != nil && f == fyne.Focusable(tw) {
				return
			}
			win.Canvas().Focus(tw)
		}
		// Ввод экранной клавиатуры при открытых встроенных настройках
		// идёт в поле формы, а не в терминал; фокус поля после тапа по
		// клавиатуре восстанавливается (Fyne снимает его при клике по
		// нефокусируемому объекту) - баг 0097/E-0022/E-0023.
		form := &oskFormRouter{win: win, term: termWidget,
			settingsShown: func() bool { return openSettings != nil }}
		// Fyne снимает фокус на ОТПУСКАНИИ кнопки мыши (после Tapped), даже
		// с нашим патчем: восстанавливаем фокус СЛЕДУЮЩИМ кадром — иначе
		// после тапа по клавиатуре перестаёт работать физическая
		// (баг 0113).
		restoreFocusSoon := func() {
			time.AfterFunc(40*time.Millisecond, func() {
				fyne.Do(func() {
					if f := form.target(); f != nil {
						win.Canvas().Focus(f)
						return
					}
					if tw := target(); tw != nil {
						win.Canvas().Focus(fyne.Focusable(tw))
					}
				})
			})
		}
		osk := fyneosk.New(fyneosk.Sink{
			Rune: func(r rune) {
				t0 := time.Now()
				if form.rune(r) {
					return
				}
				// Открыто встроенное окно (справка): символы не уходят в
				// терминал ПОД ним (баг 0124).
				if osh != nil && osh.Visible() {
					osh.Focus()
					return
				}
				if tw := target(); tw != nil {
					tw.TypedRune(r)
				}
				refocus()
				if os.Getenv("CTERM_DEBUG_OSK") == "1" {
					fmt.Fprintf(os.Stderr, "osk->term rune=%q %v\n", r, time.Since(t0))
				}
			},
			Key: func(n fyne.KeyName) {
				t0 := time.Now()
				if form.special(n, 0) {
					return
				}
				// Открыто встроенное окно (справка/настройки): Esc,
				// Enter и прочие клавиши обрабатывает ОНО, а не терминал
				// под ним (баг 0124: Esc с экранной клавиатуры не
				// закрывал справку).
				if osh != nil && osh.Visible() {
					osh.HandleKey(&fyne.KeyEvent{Name: n})
					osh.Focus()
					return
				}
				// F1/F11 и прочие действия приложения: панель шлёт
				// клавишу прямо виджету, а сочетания висят на канве -
				// без этой проверки справка/полный экран с экранной
				// клавиатуры не работали (баг 0085).
				if aw := activeWidget(); aw != nil &&
					oskKeyAction(aw.Actions(), n) {
					refocus()
					return
				}
				if tw := target(); tw != nil {
					// Полноценное нажатие: KeyDown только запоминает
					// модификаторы, кодирование делает TypedKey (баг 0145).
					tw.TypedKey(&fyne.KeyEvent{Name: n})
				}
				refocus()
				if os.Getenv("CTERM_DEBUG_OSK") == "1" {
					fmt.Fprintf(os.Stderr, "osk->term key=%v %v\n", n, time.Since(t0))
				}
			},
			Special: func(n fyne.KeyName, mods fyne.KeyModifier) bool {
				// Спецклавиши (стрелки, Backspace, Enter, Tab/Shift+Tab,
				// Home/End, PgUp/PgDn) при открытых настройках - В ПОЛЕ
				// ВВОДА, а не в PTY (баг 0101/E-0023).
				if form.special(n, mods) {
					return true
				}
				// Открыто встроенное окно (справка) - листаем ЕГО, а не
				// терминал под ним (баг 0124).
				if osh != nil && osh.Visible() {
					osh.HandleKey(&fyne.KeyEvent{Name: n})
					osh.Focus()
					return true
				}
				return false
			},
			KeyMods: func(n fyne.KeyName, ctrl, alt, shift bool) bool {
				// Стрелки и прочие НАЗВАННЫЕ клавиши с экранной
				// клавиатуры кодирует сам терминал: он знает про DECCKM
				// (mc ждёт SS3-стрелки) и настройку кода Backspace
				// (баг 0145).
				if osh != nil && osh.Visible() {
					return false // за встроенным окном не набираем
				}
				tw := target()
				if tw == nil {
					return false
				}
				mods := fyneterm.Modifiers{Ctrl: ctrl, Alt: alt, Shift: shift}
				if !tw.SendKey(n, mods) {
					return false
				}
				refocus()
				restoreFocusSoon()
				return true
			},
			Raw: func(b []byte) {
				if os.Getenv("CTERM_OSK_SINK_DEBUG") != "" {
					fmt.Fprintf(os.Stderr, "osk-sink raw %v widget=%v\n", b, termWidget != nil)
				}
				if osh != nil && osh.Visible() {
					// За встроенным окном не набираем (баг 0124).
					osh.Focus()
					return
				}
				if tw := target(); tw != nil {
					_, _ = tw.Write(b)
				}
				refocus()
				restoreFocusSoon()
			},
		})
		// Ctrl/Alt+клавиша, набранные НА клавиатуре, сначала проверяем как
		// действие приложения (Ctrl+Shift+T = новая вкладка): иначе с
		// экранной клавиатуры такие действия недоступны (баг 2026.11.21).
		osk.SetShortcutHook(func(k fyne.KeyName, mods fyne.KeyModifier) bool {
			aw := activeWidget()
			if aw == nil {
				return false
			}
			return aw.Actions().DispatchShortcut(&desktop.CustomShortcut{
				KeyName: normalizeOSKShortcutKey(k), Modifier: mods})
		})
		oskPanelRef = osk
		oskShellRef = newOSKShell(osk, func(sc float32) {
			// Ручка — явный выбор пользователя: половина окна не предел,
			// но за пределы окна по высоте клавиатура не выходит.
			oskScaleManual = true
			if winRef != nil {
				if lim, ok := oskFitScale(osk,
					winRef.Canvas().Size().Height); ok && lim < sc {
					sc = lim
				}
			}
			osk.SetKeyScale(sc)
			applyOSKKeyScale()
		}, func() {
			// Двойной клик по ручке — умолчание режима с потолком
			// половины окна (баг 0173).
			oskScaleManual = false
			resetOSKKeyScaleClamped(osk, cfg.Mobile,
				oskMaxHeight(winRef))
			applyOSKKeyScale()
		}, func() {
			saveOSKState(oskPanelRef, oskShown)
		})
		// Планшет: окно на весь экран, иначе Wayland-композитор не даёт
		// поставить окно к нижнему краю, и клавиатура «висит» в середине
		// (позиционирование клиентом в Wayland запрещено).
		// Resize до размера экрана делаем в блоке размера окна (ниже):
		// SetFullScreen на wl_shell/Aurora даёт чёрный кадр, а размер
		// экрана - работает и ставит клавиатуру у нижнего края.
		oskWantFullScreen = cfg.OSKFullScreen && !cfg.Window.Maximize &&
			!cfg.Window.FullScreen
		// Раскладки — из данных (R27): выбор по локали (R25/R26), флаг
		// --osk-layout переопределяет. Английская входит всегда.
		if all, err := fyneosk.LoadLayouts(); err == nil {
			chosen, _ := fyneosk.SelectLayouts("", all)
			if cfg.OSKLayout != "" {
				byID := make(map[string]fyneosk.Layout, len(all))
				for _, l := range all {
					byID[l.ID] = l
				}
				var mine []fyneosk.Layout
				for _, id := range strings.Split(cfg.OSKLayout, ",") {
					if l, ok := byID[strings.TrimSpace(id)]; ok {
						mine = append(mine, l)
					}
				}
				if len(mine) > 0 {
					chosen = mine
				}
			}
			osk.SetLayouts(chosen)
			if state.Log != nil {
				ids := make([]string, 0, len(chosen))
				for _, l := range chosen {
					ids = append(ids, l.ID)
				}
				state.Log.Info("osk layouts", "ids", ids,
					"locale", envLocale(), "forced", cfg.OSKLayout)
			}
		} else if state.Log != nil {
			state.Log.Warn("osk layouts: load failed", "err", err)
		}
		// Единая геометрия (R34): 4 режима × 2 языка = 8 состояний.
		if m, ok := fyneosk.ModeByName(cfg.OSKMode); ok && cfg.OSKMode != "" {
			osk.SetMode(m)
		}
		switch cfg.OSKOrientation {
		case "portrait":
			osk.SetOrientation(fyneosk.OrientPortrait)
		case "landscape":
			osk.SetOrientation(fyneosk.OrientLandscape)
		default:
			osk.SetOrientation(fyneosk.OrientAuto)
		}
		osk.SetOnDone(refocus)
		loaded := loadOSKState(osk)
		if !loaded {
			// Файла состояния нет: раскладка по локали (на планшете -
			// ru_RU.UTF-8, значит сразу ЙЦУКЕН).
			osk.SetLanguage(oskLanguageFromLocale())
		}
		if fyneosk.KeyScale() > 0 &&
			fyneosk.KeyScale() != oskDefaultKeyScale(cfg.Mobile) {
			oskScaleManual = true
		}
		// U-59: в мобильном режиме клавиши по умолчанию чуть ниже
		// квадрата. Сохранённый пользователем размер (osk.json) главнее,
		// НО key-scale=0 из старого файла (так писал прежний сброс) на
		// планшете означал «авто» с rowH=110 - клавиатура была огромной
		// (баг 0171). Поэтому 0 в мобильном режиме трактуем как умолчание.
		if cfg.Mobile && fyneosk.KeyScale() == 0 {
			osk.SetKeyScale(oskDefaultKeyScale(true))
		}
		return osk
	}

	// setOSK показывает/скрывает панель. ВНЕШНИЙ размер окна НЕ меняется
	// (SPEC-MOBILE M10/Д-M12): клавиатура занимает часть окна, терминал
	// получает меньше строк по SIGWINCH. Раньше окно росло/сжималось на
	// высоту клавиатуры — при включении/выключении «прыгало» и на
	// планшете уезжало за край экрана.
	setOSK = func(on bool) {
		if on {
			if oskPanelRef == nil {
				oskPanelRef = createOSK()
			}
			// Сохранённый размер тоже не должен превышать половину
			// окна; на старте размер канвы может быть ещё 0 - тогда
			// ограничение применится позже (reset/step/apply).
			if winRef != nil {
				if lim, ok := oskClampForWindow(oskPanelRef,
					oskMaxHeight(winRef), oskScaleManual); ok {
					oskPanelRef.SetKeyScale(lim)
				}
			}
			if oskShellRef != nil {
				oskExtraHeight = oskShellRef.MinSize().Height
			} else {
				oskExtraHeight = oskPanelRef.MinSize().Height
			}
			oskShown = true
			if state.Log != nil {
				state.Log.Info("osk shown", "h", oskExtraHeight,
					"scale", fyneosk.KeyScale(),
					"size", oskPanelRef.Size(),
					"min", oskPanelRef.MinSize())
			}
		} else {
			oskShown = false
			if state.Log != nil {
				state.Log.Info("osk hidden")
			}
		}
		oskActive = oskShown
		if osh != nil {
			// Клавиатура - НИЖНИЙ слой корня overlay, а не часть базового
			// слоя: иначе панель встроенного окна (настройки/справка)
			// закрывала её и ввести значения было невозможно
			// (баг 0097).
			if oskShown && oskShellRef != nil {
				osh.SetBottom(oskShellRef)
			} else {
				osh.SetBottom(nil)
			}
			osh.SetBase(deck)
			// Пересчитать раскладку: высота нижнего слоя (клавиатуры)
			// меняется, и без Relayout панель могла остаться нулевой
			// высоты до первого изменения размера окна (E-0036).
			osh.Relayout()
		}
		// Окно НЕ меняем: меняется лишь площадь терминала. Сетку в
		// «подгонке» запоминаем БЕЗ Resize, иначе следующая подгонка
		// растянула бы окно на высоту клавиатуры (баг: в режиме вкладок
		// включение OSK меняло размер окна).
		if termWidget != nil {
			cw, ch := termWidget.CellSize()
			if cw > 0 && ch > 0 {
				var bar fyne.Size
				if tabs != nil {
					bar = tabs.BarSize()
				}
				bar.Height += oskExtraHeight
				adoptLayout(&snap, win,
					fyne.NewSize(float32(cw), float32(ch)), bar)
				snapMu.Lock()
				snapPauseUntil = time.Now().Add(snapSettleDelay)
				snapMu.Unlock()
			}
			if termAttached && focusActiveSheet != nil {
				focusActiveSheet()
			}
		}
	}
	// Дебаунс: одно нажатие может прийти и в реестр терминала (когда он в
	// фокусе), и в глобальный shortcut канвы (когда фокус у клавиатуры).
	// Без этого Ctrl+Alt+K при фокусе на клавиатуре срабатывал дважды и
	// она «не скрывалась» (баг 2026.11.21).
	toggleOSK = newOSKToggler(func() { setOSK(!oskShown) })
	// Глобальные сочетания действий: работают при ЛЮБОМ фокусе, в том
	// числе когда фокус у экранной клавиатуры (иначе Ctrl+Alt+K «не
	// скрывает», Ctrl+Shift+T «не создаёт вкладку» — баг 2026.11.21).
	if reg := cfg.Actions(); reg != nil {
		// Действия вкладок добавляются в реестр КАЖДОГО листа (setupWidget),
		// но глобальные сочетания нужны и они: Ctrl+Shift+T должен
		// работать при фокусе на клавиатуре. Собираем полный набор.
		addTabActions(reg, func() *fyneterm.Tabs { return tabs },
			cfg.Keybindings)
		if a := reg.Get(cterm.ActionToggleOSK); a != nil {
			installOSKToggleShortcut(win, a.Bindings, toggleOSK)
		}
		installGlobalActionShortcuts(win, reg, activeWidget)
		// Ctrl+C при фокусе на OSK/канве: Fyne отдаёт ShortcutCopy
		// канве, а не терминалу; без страховки find / не остановить
		// (баг 0180).
		installGlobalInterruptShortcut(win, activeWidget, func() bool {
			return osh != nil && osh.Visible()
		})
	}
	// Корень окна - слой overlay (терминал ± клавиатура + встроенные окна).
	if osh != nil {
		// Действия по одиночным клавишам (F1, F11) внутри встроенных окон:
		// Fyne не доставляет такие клавиши канве, когда фокус у overlay, а
		// сочетаний без модификаторов Fyne вообще не считает сочетаниями
		// (баг 0089).
		osh.actionKey = func(ev *fyne.KeyEvent) bool {
			if ev == nil {
				return false
			}
			aw := activeWidget()
			if aw == nil {
				return false
			}
			return dispatchSingleKey(aw.Actions(), ev.Name)
		}
		win.SetContent(osh.Root())
	}
	// Видимость клавиатуры при старте (баг 0140): --osk/CTERM_OSK
	// принудительно показывает; иначе восстанавливаем сохранённую (в
	// мобильном режиме при первом запуске - показываем).
	startOSK := wantOSKAtStart(cfg.OSK, cfg.Mobile, false, false)
	if saved, ok := savedOSKVisible(); ok {
		startOSK = wantOSKAtStart(cfg.OSK, cfg.Mobile, saved, true)
	}
	if startOSK {
		setOSK(true)
	} else {
		setOSK(false)
	}
	// Страховка: первый Layout окна может прийти до того, как клавиатура
	// получила размер — повторяем через кадр (E-0036: «не отображается при
	// старте, помогает дважды Ctrl+Alt+K»). Здесь же применяется предел
	// «половина окна»: на старте размер канвы/панели ещё неизвестен, и
	// clamp откладывается до первого реального размера (баг 0193).
	if cfg.OSK || cfg.Mobile {
		time.AfterFunc(150*time.Millisecond, func() {
			fyne.Do(func() {
				if osh == nil || !oskShown {
					return
				}
				osh.Relayout()
				if oskPanelRef == nil || winRef == nil {
					return
				}
				if lim, ok := oskClampForWindow(oskPanelRef,
					oskMaxHeight(winRef), oskScaleManual); ok {
					oskPanelRef.SetKeyScale(lim)
					applyOSKKeyScale()
				}
			})
		})
	}

	// Мобильные пункты меню (SPEC-MOBILE M4): настройки, помощь,
	// шрифт ±, поворот — первыми в «⋮», чтобы они были доступны тапом.
	mobileMenu = cfg.Mobile

	// rotateMobile - поворот мобильного представления на 90° (SPEC-MOBILE
	// M2.2): меняем местами стороны окна и ориентацию клавиатуры; сеансы,
	// история и раскладка не пересоздаются.
	rotateMobile = func() {
		if !cfg.MobileFullScreen || winRef == nil {
			return
		}
		cur := mobileOrient(winRef.Canvas().Size(), cfg.MobileOrientation)
		next := toggleMobileOrient(cur)
		cfg.MobileOrientation = next
		if dims := mobileDims(screenSize(a), next); dims.Width > 0 {
			snapMu.Lock()
			snapPauseUntil = time.Now().Add(snapSettleDelay)
			snapMu.Unlock()
			winRef.Resize(dims)
		}
		if oskPanelRef != nil {
			if next == "portrait" {
				oskPanelRef.SetOrientation(fyneosk.OrientPortrait)
			} else {
				oskPanelRef.SetOrientation(fyneosk.OrientLandscape)
			}
		}
		if state.Log != nil {
			state.Log.Info("mobile rotate", "orient", next)
		}
	}

	// applyLayoutMode переключает представление, перенося листы между
	// контейнерами (SPEC U4/L1): сеансы и pty не пересоздаются.
	applyLayoutMode = func(target string) error {
		if getMode() == target {
			return nil
		}
		// Сначала показать ЦЕЛЕВОЙ контейнер и только потом переносить
		// листы: фокус ставится уже в канве. Иначе Fyne пишет «Failed to
		// focus object which is not part of the canvas' content» (баг
		// 0055) и ввод в терминал теряется (регресс при переключении).
		prev := fyne.CanvasObject(tabs.Container())
		next := fyne.CanvasObject(tiles.Container())
		if inTiles() {
			prev = tiles.Container()
			next = tabs.Container()
		}
		if deck != nil {
			deck.Objects = []fyne.CanvasObject{bgRect, next}
			deck.Refresh()
		}
		lc := state.Config.Layout
		mode, err := switchLayoutMode(target, lc.PresetName(),
			tabs, tiles, lc.MinCols, lc.MinRows, true)
		if err != nil {
			if deck != nil {
				deck.Objects = []fyne.CanvasObject{bgRect, prev}
				deck.Refresh()
			}
			return err
		}
		if mode != target {
			// Переключение отклонено (например, tabs->tiles с одной
			// вкладкой): вернуть прежнее представление, без ошибки.
			if deck != nil {
				deck.Objects = []fyne.CanvasObject{bgRect, prev}
				deck.Refresh()
			}
			return nil
		}
		setMode(mode)
		state.Config.Layout.Mode = mode
		if mode == cterm.LayoutTiles {
			// Раскладка по числу плиток: любимая пользователя, иначе
			// первый вариант каталога (SPEC U4/L11).
			n := tiles.Count()
			if n > 0 {
				v := favoriteFor(n)
				if v == "" {
					if list := tiles.LayoutVariants(); len(list) > 0 {
						v = list[0]
					}
				}
				if v != "" {
					_ = tiles.ApplyLayout(v)
					rememberLayout(v)
				}
			}
			tiles.SetMinCells(lc.MinCols, lc.MinRows)
			_ = tiles.Select(tiles.ActiveID())
			tiles.Refresh()
		} else if w := tabs.Active(); w != nil {
			focusTab(winRef, w)
		}
		// Смена контейнера в канве: Fyne не всегда перерисовывает всё
		// полотно, и на месте старых плиток остаются «призрачные» кадры
		// (визуальный регресс при возврате в вкладки). Refresh содержимого
		// и активного терминала принудительно.
		if c := winRef.Canvas(); c != nil && c.Content() != nil {
			c.Content().Refresh()
		}
		// Смена режима меняет «место панели» (в вкладках панель может
		// занимать высоту, в плитках её нет). Окно при этом НЕ меняем:
		// сетку принимаем от текущего размера через snap.adopt, иначе
		// подгонка растягивала/сжимала окно на высоту панели при каждом
		// переключении (баг 2026.11.21: одна вкладка-плитка, переключение
		// режимов меняло размер окна).
		if w := activeWidget(); w != nil && winRef != nil {
			w.Refresh()
			cw, ch := w.CellSize()
			if cw > 0 && ch > 0 {
				var bar fyne.Size
				if tabs != nil {
					bar = tabs.BarSize()
				}
				bar.Height += oskExtraHeight
				cols, rows := contentGrid(winRef.Canvas().Size(),
					fyne.NewSize(float32(cw), float32(ch)), bar)
				// bar может быть ещё 0 (панель target-режима
				// появится на следующем кадре): adopt запоминает
				// его как есть, и первая же подгонка с реальной
				// панелью пересчитает строки (баг 0116).
				snap.adopt(cols, rows, winRef.Canvas().Size(), bar)
				snapMu.Lock()
				snapPauseUntil = time.Now().Add(snapSettleDelay)
				snapMu.Unlock()
			}
		}
		scheduleSnap()
		if state.Log != nil {
			state.Log.Info("layout mode changed", "mode", mode,
				"tabs", tabs.Count(), "panes", tiles.Count())
		}
		return nil
	}
	ensureTiles = func() *fyneterm.Tiles {
		if !inTiles() {
			if err := applyLayoutMode(cterm.LayoutTiles); err != nil {
				return nil
			}
		}
		return tiles
	}
	// ВРЕМЕННО (2026.11.19): раскладка из файла состояния НЕ
	// восстанавливается - окно стартует с ОДНОЙ сессией, пока плитки
	// не стабилизированы. Tiles.Restore и LayoutState остаются для
	// будущего включения (P6 после исправления глюков).
	// Фокус ставится не здесь: вкладка ещё не добавлена (AttachTab ниже),
	// и Focus для виджета вне дерева канвы даёт ошибку Fyne. Фокус ставит
	// OnActiveChange при подключении первой вкладки (см. focusTab).
	// Заголовок окна (SPEC U9d): база + то, что сообщает активная программа
	// (пока программа молчит - «user@host: dir» по foreground-процессу).
	titleBase := cfg.Window.Title
	applyTitle = func(w *fyneterm.Terminal) {
		if winRef == nil || windowClosed.Load() {
			return
		}
		winRef.SetTitle(composeTitle(titleBase, programTitle(w),
			cfg.Window.TitleMode))
	}
	win.SetTitle(composeTitle(titleBase, "", cfg.Window.TitleMode))

	// Заголовок окна от АКТИВНОГО листа: подписка ставится в
	// setupWidget для КАЖДОГО движка, поэтому OSC 0/2 во второй вкладке
	// тоже меняет заголовок окна (раньше - только первая).

	// U-57: мобильный режим сам подбирает масштаб так, чтобы в портрете
	// было 80 колонок или чуть больше (NS220 при кегле 12 давал 150 -
	// символы мелкие). Масштаб, заданный явно (--ui-scale /
	// CTERM_UI_SCALE), не трогаем. Клетка при масштабе 1 - у только что
	// созданного терминала (applyUIScale ещё не вызывался).
	// Автоподбор — только для ПЛАНШЕТНОГО представления (мобильное окно во
	// весь экран). Оконный --mobile на десктопе оставляет масштаб
	// пользователя: иначе на большом экране кегль «прыгал» до 16 pt
	// (замечание пользователя 2026.11.22: «слишком большой шрифт»).
	// Пользователь менял масштаб сам (состояние: ui-scale-auto=false) —
	// восстанавливаем ЕГО значение, а не пересчитываем заново (баг 0143).
	autoByState := true
	if auto, known := state.WindowState.UIScaleAutoValue(); known {
		autoByState = auto
	}
	if mobileAutoScaleAllowed(cfg.Mobile, cfg.MobileFullScreen,
		state.Flags.Given("ui-scale"), os.Getenv("CTERM_UI_SCALE") != "") {
		if cw, ch := termWidget.CellSize(); cw > 0 && ch > 0 {
			// Автоподбор считаем ВСЕГДА: Ctrl+0 должен возвращать к нему
			// даже если сейчас действует ручной масштаб (баг 0143).
			if s := mobileFitScale(screenSize(a),
				fyne.NewSize(float32(cw), float32(ch)),
				mobileTargetCols, mobileMinRows, uiScale); s > 0 {
				autoScale = s
			}
			if autoByState && autoScale > 0 {
				if state.Log != nil {
					state.Log.Info("mobile auto scale",
						"scale", autoScale,
						"cell", fyne.NewSize(float32(cw), float32(ch)),
						"screen", screenSize(a))
				}
				uiScale = autoScale
				state.Config.UI.Scale = autoScale
				state.WindowState.SetUIScaleAuto(true)
			}
		}
	}
	// Масштаб UI из конфигурации/состояния/флага (SPEC W2c): тема и
	// шрифты всех виджетов выставляются ДО расчёта размера окна.
	if applyUIScale != nil {
		applyUIScale(uiScale)
	}

	// Размер окна: если в состоянии есть пиксельный размер - берём его
	// (точное восстановление независимо от клавиатуры), иначе по сетке.
	if cfg.Mobile && cfg.MobileFullScreen {
		// Мобильное представление: окно на весь экран в выбранной
		// ориентации (SPEC-MOBILE M2.1/M2.2). Клиент не может задать
		// позицию (Wayland), поэтому «у нижнего края» = полный экран.
		// Без --mobile-fullscreen окно остаётся обычным (десктоп).
		screen := screenSize(a)
		orient := mobileOrient(screen, cfg.MobileOrientation)
		cfg.MobileOrientation = orient
		if dims := mobileDims(screen, orient); dims.Width > 0 {
			var oskH float32
			if oskPanelRef != nil {
				oskH = oskPanelRef.MinSize().Height
			}
			clampGridToScreen(termWidget, cfg, dims, oskH)
			// В полноэкранном мобильном режиме окно НЕ подгоняется под
			// клетки: иначе snap возвращает сохранённую сетку (120x72)
			// шире экрана, и клавиатура уезжает за край (NS220).
			snap.locked = true
			snapMu.Lock()
			snapPauseUntil = time.Now().Add(snapSettleDelay)
			snapMu.Unlock()
			win.Resize(dims)
			if state.Log != nil {
				state.Log.Info("mobile window", "orient", orient,
					"w", dims.Width, "h", dims.Height)
			}
		} else {
			snap.locked = true
			resizeWindow(win, cfg, termWidget)
		}
	} else if oskWantFullScreen {
		// Планшет/киоск: окно на весь экран, клавиатура у нижнего края.
		if s := screenSize(a); s.Width > 0 && s.Height > 0 {
			var oskH float32
			if oskPanelRef != nil {
				oskH = oskPanelRef.MinSize().Height
			}
			clampGridToScreen(termWidget, cfg, s, oskH)
			// Клавиатура у нижнего края: окно не подгоняем под клетки,
			// иначе snap вернёт сохранённую сетку шире экрана (NS220).
			snap.locked = true
			snapMu.Lock()
			snapPauseUntil = time.Now().Add(snapSettleDelay)
			snapMu.Unlock()
			win.Resize(s)
			if state.Log != nil {
				state.Log.Info("osk window full screen", "w", s.Width, "h", s.Height)
			}
		} else {
			snap.locked = true
			resizeWindow(win, cfg, termWidget)
		}
	} else if wantsDesktopDefaultSize(cfg, state, oskWantFullScreen) {
		// Первый запуск на десктопе: окно 800x600 (запрос пользователя
		// 2026.11.22). Флаг -g, размер из cterm.yaml, состояние окна,
		// полный экран и --maximize главнее.
		w, h := desktopDefaultWidth, desktopDefaultHeight
		// Размер задан явно: первая подгонка не должна «выравнивать» его
		// под целые клетки (иначе после показа клавиатуры окно
		// 800x600 усыхало до 800x591, W11d).
		snap.locked = true
		// Масштаб канвы ДО показа окна оцениваем сами (DPI монитора /
		// FYNE_SCALE): иначе окно появлялось «раздутым» (800x600
		// логических), а через кадр скачком уменьшалось — гонка и
		// промаргивание при старте после --reset (баг 0136).
		if s0 := preShowScale(); s0 > 0 && s0 != 1 {
			if !state.Flags.Given("ui-scale") &&
				os.Getenv("CTERM_UI_SCALE") == "" && applyUIScale != nil {
				applyUIScale(1 / s0)
			}
			size, _ := defaultSizeForScale(s0)
			w, h = size.Width, size.Height
		}
		win.Resize(fyne.NewSize(w, h))
		// Fyne считает размеры в ЛОГИЧЕСКИХ единицах, а драйвер умножает
		// их на масштаб канвы (DPI/масштаб ОС): при масштабе 1.4 запрос
		// 800x600 давал 1120x840 физических пикселей (замечание
		// пользователя 2026.11.23). Масштаб ДО Show неизвестен (Fyne
		// отдаёт 1), поэтому компенсация — отложенная: см. fixDefaultSize.
		defaultSizePending = true
		if state.Log != nil {
			state.Log.Info("default window size", "w", w, "h", h)
		}
	} else if px, ok := state.WindowPixelSize(); ok {
		win.Resize(fyne.NewSize(float32(px[0]), float32(px[1])))
		// Размер восстановлен ТОЧНО из пикселей: не «подтягивать» его под
		// целые клетки на старте (иначе окно теряет до клетки и с --osk
		// меняет высоту на размер клавиатуры). locked снимается, когда
		// размер изменит пользователь/WM.
		snap.locked = true
		snapMu.Lock()
		snapPauseUntil = time.Now().Add(1500 * time.Millisecond)
		snapMu.Unlock()
	} else {
		// Размер задан сеткой из конфигурации/состояния: окно уже
		// точное (клетки + клавиатура), первая подгонка его не двигает.
		snap.locked = true
		resizeWindow(win, cfg, termWidget)
	}

	// Мобильное представление (SPEC-MOBILE): последняя ориентация из
	// состояния важнее "auto", но флаг/конфиг portrait|landscape главнее.
	if cfg.Mobile && state.StateFound &&
		(cfg.MobileOrientation == "" || cfg.MobileOrientation == "auto") &&
		state.WindowState.MobileOrientation != "" {
		cfg.MobileOrientation = state.WindowState.MobileOrientation
	}

	// Позиция окна (SPEC C8): флаг (--position, -g ...+X+Y) важнее файла
	// состояния. Запрос делается до Show и повторяется после старта:
	// часть оконных менеджеров игнорирует позицию ещё не отображённого
	// окна. При --maximize/--fullscreen позицию не трогаем.
	pos, havePos := state.WindowPosition()
	switch {
	case cfg.OSK && shouldPinToBottom(cfg, oskWantFullScreen, havePos):
		// Планшет/киоск: встроенная клавиатура должна стоять у НИЖНЕГО
		// края экрана, а не «висеть» в середине (замечание 2026.11.21).
		// Позиция из состояния/флагов важнее: её не перебиваем.
		// Оконное прижатие убрано (баг 0138): в `--mobile`/`--osk` без
		// fullscreen окно ставит WM, а наши догоняющие запросы позиции
		// (640/900/1800 мс + поправки) заставляли окно «прыгать» при
		// открытии и уводили его за край при масштабе экрана.
		if s := screenSize(a); s.Width > 0 {
			scale := pinScale(win)
			if scale <= 0 {
				scale = 1
			}
			// Единицы: screenSize - ФИЗИЧЕСКИЕ пиксели (видеорежим),
			// Canvas().Size() - ЛОГИЧЕСКИЕ. Раньше размер окна умножался
			// на масштаб ПОВЕРХ вычитания из физического экрана, и при
			// масштабе ≠1 окно уезжало за нижний/правый край (баг 0133:
			// «после --reset с --osk окно улетает с рабочего стола»).
			x, y := bottomPinnedPosition(s, win.Canvas().Size(), scale)
			requestWindowPosition(win, [2]int{x, y})
			if state.Log != nil {
				state.Log.Info("osk window pinned to bottom",
					"x", x, "y", y)
			}
		}
	case havePos && !cfg.Window.Maximize && !cfg.Window.FullScreen:
		requestWindowPosition(win, pos)
		if state.Log != nil {
			state.Log.Info("window position requested",
				"x", pos[0], "y", pos[1])
		}
	}

	// Процесс в псевдотерминале: стартует с размером сетки виджета.
	opts := ptyOptions(cfg)
	sess, err := fyneterm.StartPTY(opts)
	if err != nil {
		return fmt.Errorf("%s: %w", cterm.ProgName, err)
	}
	termWidget.SetSession(sess)
	if _, err := tabs.AttachTab(term, termWidget, sess); err != nil {
		return err
	}
	// Терминал теперь в контейнере/канве: можно ставить фокус (до этого
	// Fyne писал "Failed to focus object..." при --osk/OnActiveChange).
	termAttached = true
	if focusActiveSheet != nil {
		focusActiveSheet()
	}
	if state.Log != nil {
		state.Log.Info("terminal session started",
			"command", opts.Command, "dir", opts.Dir,
			"cols", cfg.Window.Width, "rows", cfg.Window.Height)
	}
	// Теперь, когда окно имеет рабочий размер, разрешаем уменьшать его
	// вплоть до 1x1 (SPEC W1); до этого минимум был равен стартовой сетке,
	// иначе Fyne сжимал pty до старта программы (баг 0001).
	termWidget.SetMinGrid(1, 1)

	// Стартовый режим (SPEC U4/L14): режим (tabs|tiles) - сохраняемое
	// состояние, но СОСТАВ листов/сеансы НЕТ: на старте одна сессия.
	// Поэтому сохранённый режим плиток применяется к ОДНОЙ плите
	// (allowSingle), без автодобавления второй: иначе выход с двумя
	// плитками давал на старте две панели, хотя две вкладки не
	// восстанавливались. Явный --layout/layout.mode с двумя и более
	// вкладками обрабатывается как раньше (вкладки пользователя).
	if cfg.Layout.Mode == cterm.LayoutTiles && getMode() != cterm.LayoutTiles {
		lc := state.Config.Layout
		mode, err := switchLayoutMode(cterm.LayoutTiles, lc.PresetName(),
			tabs, tiles, lc.MinCols, lc.MinRows, true)
		if err != nil {
			return err
		}
		if mode == cterm.LayoutTiles {
			setMode(mode)
			state.Config.Layout.Mode = mode
			deck.Objects = []fyne.CanvasObject{bgRect, tiles.Container()}
			deck.Refresh()
		}
	}

	// Код возврата программы (для --wait, SPEC C4): ждём первый сеанс.
	// Переменная под мьютексом: горутина сеанса пишет, run читает после
	// ShowAndRun.
	var sessionMu sync.Mutex
	var sessionExit error
	// Завершение процесса закрывает окно (если не задан --hold).
	go func() {
		err := sess.Wait()
		sessionMu.Lock()
		sessionExit = err
		sessionMu.Unlock()
		if state.Log != nil {
			if err != nil {
				state.Log.Info("terminal session finished", "err", err)
			} else {
				state.Log.Info("terminal session finished")
			}
		}
		// Окно здесь НЕ закрываем: при нескольких вкладках завершение
		// программы в первой не должно закрывать всё приложение. Вкладку
		// закроет Tabs.watch; когда не останется вкладок, OnEmpty сохранит
		// состояние и закроет окно (баг 2026.11.20).
	}()
	if state.Flags.Maximize {
		// Fyne не имеет API максимизации: разворачиваем на весь экран.
		if s := screenSize(a); s.Width > 0 {
			win.Resize(s)
		}
	}
	if fullScreenOn.Load() {
		snapMu.Lock()
		snapPauseUntil = time.Now().Add(time.Second)
		snapMu.Unlock()
		win.SetFullScreen(true)
	}
	// Иконка окна: файл из window.icon или встроенная "$_" (SPEC W13).
	win.SetIcon(iconFor(cfg.Window.Icon))
	// applyWindowIcon НЕ вызывается здесь: записи иконки идут через Xlib
	// из горутины, а glfwCreateWindow в ShowAndRun тоже работает с Xlib -
	// одновременный вызов валил процесс на assert
	// _glfwGrabErrorHandlerX11 (баг 0166). Запускаем записи после Show().

	// Сохранение размера окна при закрытии (SPEC C8): и по закрытию
	// пользователем, и по завершении дочернего процесса.
	// lastState - последнее сохранённое состояние: при повторном вызове
	// (закрытие окна, затем выход) окно уже может быть уничтожено, и
	// сохранённую позицию нельзя затирать нулями.
	lastState := state.WindowState
	savedOnce := false
	// layoutStateForSave собирает ПАРАМЕТРЫ раскладки для window.yaml:
	// режим и пресет. Дерево плиток, состав вкладок и сеансы НЕ
	// сохраняются (требование пользователя 2026.11.20): при следующем
	// запуске окно открывается с одной сессией, а вкладки/плитки
	// пользователь открывает сам.
	layoutStateForSave := func() cterm.LayoutState {
		return layoutParamsForSave(getMode(), state.Config.Layout.Preset)
	}
	layoutsForSave := func() map[string]string {
		if len(layoutFavorites) == 0 {
			return nil
		}
		out := make(map[string]string, len(layoutFavorites))
		for n, v := range layoutFavorites {
			out[strconv.Itoa(n)] = v
		}
		return out
	}
	// Состояние клавиатуры сохраняется ВСЕГДА, в том числе когда она не
	// была показана (тогда панели нет) и когда --osk не задавали: раньше
	// масштаб/раскладка терялись, если запуск был без -osk (баг 0140).
	defer func() { saveOSKState(oskPanelRef, oskShown) }()
	saveState = func() {
		// Состояние уже записано (обработчик закрытия окна или выход
		// сеанса): повторный вызов идёт из defer после ShowAndRun, когда
		// окно уничтожено. Любой запрос X11 к уничтоженному окну даёт
		// BadDrawable, а обработчик ошибок Xlib по умолчанию завершает
		// процесс с кодом 1 (баг 0045). Поэтому выходим ДО запросов.
		if savedOnce {
			return
		}
		cur := activeWidget()
		if cur == nil {
			cur = termWidget
		}
		cols, rows := cur.GridSize()
		if inTiles() && winRef != nil {
			// Режим плиток: сетка окна не равна сетке активной плитки -
			// пересчитываем размер окна в клетках для файла состояния.
			cw, ch := cur.CellSize()
			size := winRef.Canvas().Size()
			if cw > 0 && ch > 0 {
				cols = int(float64(size.Width) / cw)
				rows = int(float64(size.Height) / ch)
			}
		}
		if cols <= 0 || rows <= 0 {
			return
		}
		ws, wsErr := fyneterm.WindowStateOf()
		// Shutdown выставляет windowClosed ещё до Save и Close. Потерю
		// окна отличаем от штатного выхода по отдельному признаку.
		if useFallbackState(wsErr, wclose.WindowLost()) {
			// Окно уже уничтожено (выход после закрытия окна): состояние
			// записано в обработчике закрытия - не затираем его.
			if savedOnce {
				return
			}
			// Окно уже уничтожено: размер/позицию берём у трекера
			// обычной геометрии (он обновляется раз в секунду и при
			// подгонке размера), иначе записали бы ПРЕЖНЕЕ состояние
			// из файла (баг 0022).
			cols, rows, pos, known := normal.get()
			st := fallbackState(lastState, cols, rows, pos, known,
				termWidget.Opacity())
			// Масштаб и его «авто»-признак берём ЖИВЫЕ, а не из
			// lastState (снимок на старте): при выходе по сигналу окно уже
			// уничтожено, и сюда попадает только этот путь (баг 0143).
			scale := uiScale
			if v, ok := state.WindowState.UIScaleValue(); ok {
				scale = v
			}
			st.SetUIScale(scale)
			if auto, known := state.WindowState.UIScaleAutoValue(); known {
				st.SetUIScaleAuto(auto)
			}
			st.SetFontSize(baseFontSize)
			// Геометрия окна помощи (SPEC U11).
			st.Help = state.HelpGeometry
			// Признак полного экрана - свой (приложение знает его
			// точно), а не из _NET_WM_STATE (баг 0057).
			st.FullScreen = fullScreenOn.Load()
			st.Layout = layoutStateForSave()
			st.Layouts = layoutsForSave()
			lastState, savedOnce = st, true
			saveWindowState(state, st)
			return
		}
		scale := uiScale
		if v, ok := state.WindowState.UIScaleValue(); ok {
			// Масштаб, записанный applyUIScaleWith (последнее действие
			// пользователя), важнее локальной переменной: при выходе по
			// сигналу/закрытию окна она может быть уже сброшена (баг 0143).
			scale = v
		}
		st := cterm.WindowState{Width: cols, Height: rows,
			MobileOrientation: cfg.MobileOrientation,
			UIScale:           &scale,
			Layout:            layoutStateForSave(), Layouts: layoutsForSave()}
		// Признак «масштаб подобран автоматически» тоже сохраняем: иначе
		// ручной масштаб пересчитывался при следующем старте (баг 0143).
		if auto, known := state.WindowState.UIScaleAutoValue(); known {
			st.SetUIScaleAuto(auto)
		}
		// В полном экране/развороте размер канвы - размер ЭКРАНА: писать
		// его как «обычный» нельзя, иначе выход по F11 «восстанавливал»
		// экран и оставлял мусор (баг 0090; баг 0020).
		fullNow := fullScreenOn.Load()
		if ws, err := fyneterm.WindowStateOf(); err == nil {
			fullNow = fullNow || ws.FullScreen || ws.Maximized
		}
		if winRef != nil {
			pw, ph := float32(0), float32(0)
			if fullNow && normalPixelsKnown {
				pw, ph = normalPixels.Width, normalPixels.Height
			} else if cs := winRef.Canvas().Size(); !fullNow &&
				cs.Width > 1 && cs.Height > 1 {
				pw, ph = cs.Width, cs.Height
			}
			if pw > 1 && ph > 1 {
				w, h := int(pw), int(ph)
				st.PxW, st.PxH = &w, &h
			}
		}
		st.SetOpacity(termWidget.Opacity())
		// Действующий (глобальный) размер шрифта: следующий запуск начнётся
		// с него, если не заданы --font-size/CTERM_FONT_SIZE и не выключено
		// state.save-font-size (SPEC I10).
		st.SetFontSize(baseFontSize)
		// Геометрия окна настроек (SPEC U2/C8): могла обновиться при его
		// закрытии, а в файл попадает вместе с состоянием главного окна.
		st.Settings = state.SettingsGeometry
		st.Help = state.HelpGeometry
		// Полный экран - отдельный признак состояния (SPEC C8): WM
		// может его не выставлять, а приложение знает точно. Размер и
		// позиция при этом НЕ меняются - они запоминаются до разворота
		// (normalGeometry, баг 0020/0057).
		full := fullScreenOn.Load() || ws.FullScreen
		if full || ws.Maximized {
			nCols, nRows, nPos, nKnown := normal.get()
			st = stateWithNormal(st, nCols, nRows, nPos, nKnown, full)
		} else if x, y, err := fyneterm.WindowPosition(); err == nil {
			// Позицию Fyne v2.8 не отдаёт: её читает платформенный слой
			// X11 (SPEC C8/L1).
			st.X, st.Y, st.PositionKnown = x, y, true
		} else {
			// Позиция недоступна: не затираем сохранённую ранее нулями.
			st.X, st.Y = lastState.X, lastState.Y
			st.PositionKnown = lastState.PositionKnown
		}
		// Что выключено в state.save-* - НЕ обновляем: берём из прошлого
		// состояния (SPEC C8), иначе файл потерял бы прежние значения.
		st = state.Config.StateForSave(lastState, st)
		lastState, savedOnce = st, true
		saveWindowState(state, st)
	}
	// Сигналы завершения (планшет закрывает приложение системой):
	// сохраняем состояние и выходим штатно (баг 0143). Окно и приложение
	// обработчик не трогает — цикл останавливает драйвер Fyne, а любой
	// Close после этого паникует NotInitialized (баг 0006).
	// waitSessions ждёт завершения сеансов окна не дольше timeout (путь
	// потери окна): процесс не должен уйти раньше, чем сеансы получат и
	// отработают SIGHUP.
	waitSessions := func(timeout time.Duration) {
		var sessions []fyneterm.Session
		for _, w := range sheetTargets(inTiles(), tiles, tabs, termWidget) {
			if w == nil {
				continue
			}
			if s := w.Session(); s != nil {
				sessions = append(sessions, s)
			}
		}
		if len(sessions) == 0 {
			return
		}
		done := make(chan struct{})
		go func() {
			for _, s := range sessions {
				_ = s.Wait()
			}
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(timeout):
		}
	}

	signalState = state.Log
	var saveNow func()
	stopSignals := installExitSignals(
		func() {
			windowClosed.Store(true)
			wclose.MarkClosed()
		},
		func() {
			if saveNow != nil {
				saveNow()
			}
		}, appDone)
	defer stopSignals()
	saveNow = saveState
	// Реакция на закрытие ОКНА (SPEC U3 п.8, баг 0021): подтверждение при
	// работающих сессиях и защита от второго Close. Всё через windowCloser -
	// обработчик проверен тестами без GLFW (closewin_test.go).
	wclose = &windowCloser{
		Log:       state.Log,
		ConfirmOn: func() bool { return windowConfirm.Load() },
		Running: func() int {
			n := 0
			if tabs != nil {
				n += tabs.Running()
			}
			if tiles != nil {
				n += tiles.Running()
			}
			return n
		},
		Confirm: func(n int, yes, no func()) {
			showCloseWindowConfirm(win, n, yes, no)
		},
		// Сохраняем OSK до уничтожения окна: defer после ShowAndRun при
		// аварийном/полноэкранном выходе может не успеть (баг 0183).
		Save: func() {
			saveOSKState(oskPanelRef, oskShown)
			saveState()
		},
		Shutdown: func() {
			if tabs != nil {
				tabs.Shutdown()
			}
			if tiles != nil {
				tiles.Shutdown()
			}
			windowClosed.Store(true)
		},
		Close: func() { win.Close() },
		// Потеря окна: сеансам даём выйти по SIGHUP, чтобы процесс не
		// завершился раньше их (иначе SIGKILL остался бы неотправленным).
		Wait: waitSessions,
	}
	win.SetCloseIntercept(wclose.CloseRequested)
	win.SetOnClosed(func() {
		windowClosed.Store(true)
		wclose.MarkClosed()
		tabs.Shutdown()
		if tiles != nil {
			tiles.Shutdown()
		}
		saveOSKState(oskPanelRef, oskShown)
	})
	defer func() {
		windowClosed.Store(true)
		wclose.MarkClosed()
		tabs.Shutdown()
		if tiles != nil {
			tiles.Shutdown()
		}
		// OSK сохраняется и здесь: по сигналу (SIGTERM/SIGINT) окно не
		// закрывается через CloseIntercept, а состояние клавиатуры надо
		// сохранить до разрушения окна (баг 0183).
		saveOSKState(oskPanelRef, oskShown)
		saveState()
	}()

	// Наблюдатель потери окна (SPEC U3 п.8, баг 0021): Fyne/GLFW не
	// сообщают о внешнем разрушении окна (xkill, падение/перезапуск WM),
	// а жить без окна нельзя - следующая отрисовка падает в C, а Close по
	// уничтоженному окну даёт SIGABRT. Поэтому опрашиваем окно и уходим
	// штатно: состояние, SIGHUP сеансам, выход.
	stopWindowWatch := make(chan struct{})
	go watchWindowLost(stopWindowWatch, probeWindow, func() {
		onWindowLost(wclose, exitOptionsDefault.exit)
	})

	// Трекер «обычной» геометрии: Fyne не сообщает о перемещении окна, а
	// сохранить позицию до разворота нужно (баг 0020). Опрос раз в
	// секунду дешёвый (два X-запроса) и идёт только для обычного окна.
	stopTrack := make(chan struct{})
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-stopTrack:
				return
			case <-ticker.C:
			}
			if fullScreenOn.Load() {
				continue
			}
			// В режиме плиток «обычная геометрия» окна не выводится из
			// сетки плитки (запоминается при входе в полный экран).
			if inTiles() {
				continue
			}
			if ws, err := fyneterm.WindowStateOf(); err != nil ||
				ws.FullScreen || ws.Maximized {
				continue
			}
			x, y, err := fyneterm.WindowPosition()
			if err != nil {
				continue
			}
			fyne.Do(func() {
				cols, rows := termWidget.GridSize()
				normal.set(cols, rows, [2]int{x, y}, true)
			})
		}
	}()

	// Заголовки вкладок и плиток из foreground-процесса и его каталога
	// (SPEC U3 п.7): cd и запуск/выход программы меняют их, хуков в pty
	// нет - опрос раз в секунду.
	//
	// Отдельный тикер, а НЕ внутри трекера X11-геометрии: тот
	// пропускает итерации в полном экране, в режиме плиток и когда
	// позиция окна недоступна (Wayland на планшете) - из-за этого на
	// NS220 подпись навсегда оставалась «Tab 2», хотя процесс работал
	// (замечание пользователя 2026.11.23).
	go startTitleRefresh(time.Second, stopTrack, func() {
		fyne.Do(func() {
			if tabs != nil {
				tabs.RefreshTitles()
			}
			if tiles != nil {
				tiles.RefreshTitles()
			}
		})
	})

	// Отладочный хук для стендов без инжектора тача (Aurora/тачскрин):
	// CTERM_DEBUG_OPEN=settings|help|split открывает окно/сплит после старта.
	// В обычной работе не используется.
	if dbg := os.Getenv("CTERM_DEBUG_OPEN"); dbg != "" {
		go func() {
			time.Sleep(2 * time.Second)
			fyne.Do(func() {
				switch dbg {
				case "settings":
					if openPreferences != nil {
						openPreferences()
					}
				case "help":
					if openHelpWindow != nil {
						openHelpWindow()
					}
				case "split":
					if aw := activeWidget(); aw != nil {
						aw.Actions().Invoke(cterm.ActionLayoutSplitH)
					}
				}
			})
		}()
	}
	// Канонические 800x600: масштаб канвы известен только после показа
	// окна (до Show Fyne отдаёт 1), поэтому компенсируем через кадр.
	if defaultSizePending {
		// Масштаб канвы (DPI) драйвер сообщает не сразу: до первого кадра
		// Fyne отдаёт Scale()==1. Поэтому НЕСКОЛЬКО попыток за ~2 с, а не
		// одна через 250 мс: иначе на реальном рабочем столе с
		// дробным масштабом (1.375/1.4175) компенсация не срабатывала и
		// окно стартовало 1120x840 вместо 800x600 (баг 0136).
		scaleGiven := state.Flags.Given("ui-scale") ||
			os.Getenv("CTERM_UI_SCALE") != ""
		go func() {
			deadline := time.Now().Add(2 * time.Second)
			for time.Now().Before(deadline) {
				time.Sleep(100 * time.Millisecond)
				done := false
				// DoAndWait: результат нужен СРАЗУ (fyne.Do только
				// ставит задачу в очередь, и цикл крутился бы все 2 с).
				fyne.DoAndWait(func() {
					done = applyDefaultSizeFix(winRef, applyUIScale,
						scaleGiven)
					if done && state.Log != nil && winRef != nil {
						st := float64(winRef.Canvas().Scale())
						sz := winRef.Canvas().Size()
						state.Log.Info("default window size checked",
							"scale", st, "w", sz.Width, "h", sz.Height,
							"pw", float64(sz.Width)*st,
							"ph", float64(sz.Height)*st)
					}
				})
				if done {
					return
				}
			}
			if state.Log != nil {
				state.Log.Warn("default window size: canvas scale " +
					"not detected, size left as is")
			}
		}()
	}
	win.Show()
	wallpaperWindow.bind(win)
	// Окно на экране - сообщаем WM о завершении запуска: иначе курсор
	// "занято" от startup notification лаунчера висит до его таймаута
	// (~10 с на xfwm4), хотя терминал уже готов (баг 0012, SPEC X9).
	finishStartupNotification()
	if state.Log != nil {
		cs := win.Canvas().Size()
		rw, rh, rok := realWindowSize(win)
		scr := screenSize(a)
		state.Log.Debug("window metrics",
			"canvas_w", cs.Width, "canvas_h", cs.Height,
			"scale", win.Canvas().Scale(),
			"real_w", rw, "real_h", rh, "real_ok", rok,
			"screen_w", scr.Width, "screen_h", scr.Height)
	}
	applyWindowIcon()
	// Подложку прозрачности готовим ЗАРАНЕЕ: при opacity>=1 кадр её не
	// рисует (cterm.Setup заменяет wallpaper на "none"), и первое
	// включение прозрачности платило разбор/масштаб/размытие обоев
	// (0162 §5.5). Загружаем в фоне, ставим на листы и прогреваем кэш
	// активного листа; непрозрачный кадр это не меняет (paintBackground
	// выходит до подложки).
	stopPreload := make(chan struct{})
	if state.Wallpaper == nil && state.WallpaperSetting != "" &&
		state.WallpaperSetting != "none" {
		setting := state.WallpaperSetting
		go func() {
			img, mode, style, src, err := cterm.ResolveWallpaper(setting)
			if err != nil || img == nil {
				if state.Log != nil {
					state.Log.Debug("wallpaper preload skipped",
						"setting", setting, "err", err)
				}
				// Предупреждение о недоступной подложке раньше выдавал
				// Setup (синхронная загрузка); теперь поиск идёт здесь,
				// в фоне (CT-0037), - сообщаем тем же текстом.
				if msg := cterm.WallpaperWarnMessage(err,
					state.Config.Window.Opacity); msg != "" {
					fmt.Fprintf(os.Stderr, "%s: %s\n", cterm.ProgName, cterm.CleanText(msg))
				}
				return
			}
			select {
			case <-stopPreload:
				return
			default:
			}
			fyne.Do(func() {
				if state.Wallpaper != nil {
					return
				}
				state.Wallpaper, state.WallpaperMode = img, mode
				state.WallpaperStyle, state.WallpaperSource = style, src
				if state.Log != nil {
					state.Log.Debug("wallpaper preloaded",
						"source", src, "mode", mode.String())
				}
				aw := activeWidget()
				for _, w := range sheetTargets(inTiles(), tiles, tabs, termWidget) {
					if w == nil || w.HasWallpaper() {
						continue
					}
					w.SetWallpaperMode(img, mode, style, cfg.Window.WallpaperBlur)
					if w == aw {
						w.PrewarmWallpaper()
					}
				}
			})
		}()
	}
	// Паника драйвера Fyne при показе окна (битый сокет X, нет EGL) -
	// обычная ошибка, а не трассировка: уборка ниже выполняется штатно
	// (баг 0018).
	showErr := showAndRun(win)
	// Главный цикл Fyne вернул управление: драйвер разрушен, GLFW
	// уничтожен. С этого момента окно трогать нельзя — поднимаем признак
	// ДО остальной уборки, иначе наблюдатель сеанса/сигнал успеет вызвать
	// Close и получить панику NotInitialized (баг 0006).
	windowClosed.Store(true)
	close(appDone)
	close(stopPreload)
	close(stopTrack)
	close(stopWindowWatch)
	_ = sess.Close()
	if showErr != nil {
		return showErr
	}

	// --wait: дождаться команды и вернуть её код как код завершения cterm
	// (для скриптов). Без --wait код всегда 0, как раньше.
	if cfg.Terminal.Wait {
		sessionMu.Lock()
		err := sessionExit
		sessionMu.Unlock()
		return childExit(err)
	}
	return nil
}

// boolPtr возвращает указатель на bool (для конфигураций с «nil - да»).
func boolPtr(v bool) *bool { return &v }

// opacityOf возвращает прозрачность состояния (1, если неизвестна) - для
// журнала.
func opacityOf(st cterm.WindowState) float64 {
	if v, ok := st.OpacityValue(); ok {
		return v
	}
	return 1
}

// applySettingsToAllTabs применяет настройки ко всем вкладкам.
//
// Контейнер вкладок не знает про настройки (это дело приложения), поэтому
// обход здесь: без него смена шрифта/темы действовала только на первую
// вкладку (баг 0030).
func applySettingsToAllTabs(tabs *fyneterm.Tabs, first *fyneterm.Terminal,
	cfg *cterm.Config, theme vt.Theme) error {

	widgets := []*fyneterm.Terminal{first}
	if tabs != nil {
		if list := tabs.Widgets(); len(list) > 0 {
			widgets = list
		}
	}
	return applySettingsToWidgets(widgets, cfg, theme)
}

// applySettingsToWidgets применяет настройки к набору терминалов (вкладки
// или плитки). Подложка псевдопрозрачности загружается ОДИН раз на все
// листы: снимок экрана - синхронный запрос ко всему X-серверу (баг 0146).
func applySettingsToWidgets(widgets []*fyneterm.Terminal,
	cfg *cterm.Config, theme vt.Theme) error {

	wall := resolveWallpaperFor(cfg)
	for _, w := range widgets {
		if w == nil {
			continue
		}
		if err := applySettingsWall(w, cfg, nil, wall); err != nil {
			return err
		}
		w.SetTheme(theme)
	}
	return nil
}

// applyBindingsToAllTabs применяет привязки клавиш к реестрам ВСЕХ
// вкладок (SPEC U2 п.7): горячие клавиши обрабатывает реестр АКТИВНОЙ
// вкладки, поэтому новый набор сочетаний должен попасть в каждый реестр
// (баг 0056).
func applyBindingsToAllTabs(c *cterm.Config, tabs *fyneterm.Tabs,
	first *fyneterm.Terminal) error {

	widgets := []*fyneterm.Terminal{first}
	if tabs != nil {
		if list := tabs.Widgets(); len(list) > 0 {
			widgets = list
		}
	}
	return applyBindingsToWidgets(c, widgets)
}

// applyBindingsToWidgets применяет привязки клавиш к реестрам набора
// терминалов (вкладки или плитки).
func applyBindingsToWidgets(c *cterm.Config,
	widgets []*fyneterm.Terminal) error {

	if c == nil {
		return fmt.Errorf("%w: nil config", cterm.ErrBadConfig)
	}
	for _, w := range widgets {
		if w == nil {
			continue
		}
		if err := c.ApplyBindings(w.Actions()); err != nil {
			return err
		}
	}
	return nil
}

// childExit превращает ошибку завершения программы в ошибку cterm с кодом
// возврата (см. exitCoder).
func childExit(err error) error {
	if err == nil {
		return nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		if code := exitErr.ExitCode(); code > 0 {
			return &exitCode{code: code, err: err}
		}
	}
	return err
}

// exitCode - ошибка с кодом возврата: main() завершает процесс этим кодом,
// не печатая сообщение (программа уже сама объяснила причину).
type exitCode struct {
	code int
	err  error
}

// Error реализует error.
func (e *exitCode) Error() string { return e.err.Error() }

// Unwrap позволяет errors.Is/As до исходной ошибки.
func (e *exitCode) Unwrap() error { return e.err }

// withTitle добавляет обработчик заголовка к колбэкам движка.
func withTitle(cb vt.Callbacks, fn func(string)) vt.Callbacks {
	prev := cb.Title
	cb.Title = func(s string) {
		if prev != nil {
			prev(s)
		}
		fn(s)
	}
	return cb
}

// useFallbackState выбирает сохранение по трекеру вместо канвы окна.
// На Windows запрос состояния WM недоступен и у живого окна. При штатном
// выходе сохраняем размер канвы, а не только целые клетки (баг 0252).
func useFallbackState(err error, lost bool) bool {
	return err != nil && (lost || !errors.Is(err, fyneterm.ErrUnsupportedPlatform))
}

// fallbackState собирает состояние, когда окно уже уничтожено.
//
// Размер и позиция берутся у трекера обычной геометрии (он обновляется
// при подгонке размера и раз в секунду), прозрачность - у виджета;
// остальное (полный экран) сохраняется из предыдущего состояния. Иначе
// записалось бы ПРЕЖНЕЕ состояние из файла, и размер/позиция текущего
// сеанса терялись бы при завершении программы (баг 0022).
func fallbackState(prev cterm.WindowState, cols, rows int, pos [2]int,
	known bool, opacity float64) cterm.WindowState {

	st := prev
	if cols > 0 && rows > 0 {
		st.Width, st.Height = cols, rows
	}
	if known {
		st.X, st.Y, st.PositionKnown = pos[0], pos[1], true
	}
	st.SetOpacity(opacity)
	return st
}

// saveWindowState пишет файл состояния окна (SPEC C8).
//
// Запись атомарная (временный файл в том же каталоге + rename), поэтому
// оборванный запуск не оставит半-записанный window.yaml.
func saveWindowState(app *cterm.App, st cterm.WindowState) {
	if err := cterm.SaveState(app.StatePath, st); err != nil {
		fmt.Fprintf(os.Stderr, "%s: save window state: %s\n",
			cterm.ProgName, cterm.CleanText(err.Error()))
		if app.Log != nil {
			app.Log.Warn("save window state failed",
				"path", app.StatePath, "err", err)
		}
		return
	}
	if app.Log != nil {
		app.Log.Info("window state saved",
			"path", app.StatePath, "cols", st.Width, "rows", st.Height,
			"position_known", st.PositionKnown, "x", st.X, "y", st.Y,
			"opacity", opacityOf(st), "fullscreen", st.FullScreen)
	}
}

// windowBg - прямоугольник фона главного окна (под содержимым). Цвет
// задаётся темой терминала и обновляется при её смене на ходу (баг 0233).
var windowBg *canvas.Rectangle

// setWindowBackground перекрашивает фон главного окна под тему.
//
// Панель вкладок прозрачна (своего фона у неё нет), поэтому её фон - это
// именно этот прямоугольник: без обновления цвета панель оставалась в
// цвете ПРЕЖНЕЙ темы, и на светлой теме (GOST) подписи неактивных вкладок
// (цвет текста новой темы) сливались с ним (баг 0233).
func setWindowBackground(th vt.Theme) {
	if windowBg == nil {
		return
	}
	windowBg.FillColor = th.BackgroundColor()
	windowBg.Refresh()
}

// newTerminalTheme собирает тему Fyne из темы терминала: фон, текст,
// поля, меню и вариант (светлый/тёмный) - чтобы окно настроек было
// читаемым при любой теме терминала (баг 0038).
func newTerminalTheme(th vt.Theme) terminalTheme {
	bg := th.BackgroundColor()
	return terminalTheme{
		Theme:   theme.DarkTheme(),
		bg:      bg,
		fg:      th.ForegroundColor(),
		variant: themeVariant(bg),
	}
}

// terminalTheme - тема Fyne, выведенная из темы терминала.
//
// Канва Fyne заливается цветом ColorNameBackground: в светлой теме это
// белый, и при изменении размера окна (или при расхождении канвы с
// настоящим окном) на кадр появлялись белые полосы (баг 0018).
//
// Подменяются и цвета текста/полей/меню: иначе при светлой теме терминала
// окно настроек оставалось с белым текстом на светлом фоне и становилось
// нечитаемым (баг 0038).
type terminalTheme struct {
	fyne.Theme

	// bg, fg - цвета фона и текста темы терминала.
	bg color.Color
	fg color.Color
	// variant - светлый или тёмный вариант Fyne (влияет на оттенки).
	variant fyne.ThemeVariant
}

// Color возвращает цвет темы, выведенный из темы терминала.
func (t terminalTheme) Color(name fyne.ThemeColorName,
	_ fyne.ThemeVariant) color.Color {
	bg := colorRGBA(t.bg)
	fg := colorRGBA(t.fg)
	switch name {
	case theme.ColorNameBackground:
		return bg
	case theme.ColorNameForeground:
		return fg
	case theme.ColorNameForegroundOnPrimary,
		theme.ColorNameForegroundOnSuccess,
		theme.ColorNameForegroundOnWarning,
		theme.ColorNameForegroundOnError:
		return bg
	case theme.ColorNameButton:
		return blendRGBA(bg, fg, 0.12)
	case theme.ColorNameDisabledButton:
		return blendRGBA(bg, fg, 0.06)
	case theme.ColorNameDisabled:
		return withAlpha(fg, 0x60)
	case theme.ColorNamePlaceHolder:
		return withAlpha(fg, 0x90)
	case theme.ColorNameInputBackground:
		return blendRGBA(bg, fg, 0.07)
	case theme.ColorNameInputBorder:
		return blendRGBA(bg, fg, 0.25)
	case theme.ColorNameMenuBackground, theme.ColorNameOverlayBackground,
		theme.ColorNameHeaderBackground:
		return bg
	case theme.ColorNameSeparator:
		return blendRGBA(bg, fg, 0.18)
	case theme.ColorNameSelection:
		return blendRGBA(bg, fg, 0.25)
	case theme.ColorNameHover:
		return withAlpha(fg, 0x20)
	}
	return t.Theme.Color(name, t.variant)
}

// Variant сообщает вариант Fyne (светлый/тёмный) по фону терминала.
func (t terminalTheme) Variant() fyne.ThemeVariant { return t.variant }

// themeVariant выбирает светлый или тёмный вариант по яркости фона.
func themeVariant(bg color.Color) fyne.ThemeVariant {
	c := colorRGBA(bg)
	lum := (299*int(c.R) + 587*int(c.G) + 114*int(c.B)) / 1000
	if lum >= 128 {
		return theme.VariantLight
	}
	return theme.VariantDark
}

// colorRGBA приводит цвет к color.RGBA с непрозрачной альфой.
func colorRGBA(c color.Color) color.RGBA {
	if c == nil {
		return color.RGBA{A: 0xff}
	}
	r, g, b, a := c.RGBA()
	out := color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8),
		A: uint8(a >> 8)}
	if out.A == 0 {
		out.A = 0xff
	}
	return out
}

// blendRGBA смешивает fg с bg в пропорции k (0 - bg, 1 - fg).
func blendRGBA(bg, fg color.RGBA, k float64) color.RGBA {
	mix := func(a, b uint8) uint8 {
		return uint8(float64(a)*(1-k) + float64(b)*k)
	}
	return color.RGBA{R: mix(bg.R, fg.R), G: mix(bg.G, fg.G),
		B: mix(bg.B, fg.B), A: 0xff}
}

// withAlpha возвращает цвет с заданной альфой.
func withAlpha(c color.RGBA, a uint8) color.RGBA {
	c.A = a
	return c
}

// menuInnerPadding - внутренний отступ элементов (меню, кнопки).
//
// Меню Fyne считает высоту строки как высоту текста плюс два внутренних
// отступа; со штатным значением меню терминала не помещалось в окно и
// требовало прокрутки (SPEC U1). Уменьшаем отступ - строки становятся
// компактнее; на остальные элементы это влияет слабее (кнопки, поля).
const menuInnerPadding = 2

// menuInnerPaddingTouch - отступ в мобильном режиме (U-58): строка меню
// вдвое выше десктопной (16 + 2*12 = 40 px при масштабе 1; на планшете
// масштаб ~1.85 дает ~74 px, это ~50 dp - выше норм Material 48 dp и
// HIG 44 pt). Иначе пальцем в пункт не попасть (запрос пользователя
// 2026.11.22).
const menuInnerPaddingTouch = 12

// mobileTextSize - минимальный кегль текста (логические px) в мобильном
// режиме: на планшете с масштабом UI диалоги и списки иначе читаются
// «мелко» (баг 0141/0142: «шрифт мелковат»). Масштаб UI применяется к теме
// сверху, поэтому здесь базовое значение.
const mobileTextSize = 18

// mobileOSKKeyScale - высота клавиши как доля её ширины в мобильном
// режиме по умолчанию (U-59): чуть ниже квадрата, из-за чего клавиатура
// занимает меньше экрана. При 11 клавишах на 1200 px клавиша ~82 px по
// высоте (≈55 dp на 10" планшете) - выше нормы тач-цели 48 dp.
const mobileOSKKeyScale = 0.85

// oskDefaultKeyScale — высота клавиш по умолчанию для режима: мобильный
// (в т.ч. --mobile-fullscreen) — mobileOSKKeyScale, десктоп — авто (0,
// rowH/topH). Сброс и первый запуск должны возвращать ИМЕННО это, а не
// безусловный 0: на планшете авто = rowH 110 и выглядит как гигантские
// клавиши (баг 0171).
func oskDefaultKeyScale(mobile bool) float32 {
	if mobile {
		return mobileOSKKeyScale
	}
	return 0
}

// resetOSKKeyScale сбрасывает масштаб клавиш к умолчанию режима.
func resetOSKKeyScale(p *fyneosk.Panel, mobile bool) {
	if p == nil {
		return
	}
	p.SetKeyScale(oskDefaultKeyScale(mobile))
}

// touchMenu включает «крупные» строки меню/списков (мобильный режим).
var touchMenu atomic.Bool

// Size подменяет внутренний отступ темы, остальные размеры - штатные.
func (t terminalTheme) Size(name fyne.ThemeSizeName) float32 {
	if name == theme.SizeNameInnerPadding {
		if touchMenu.Load() {
			return menuInnerPaddingTouch
		}
		return menuInnerPadding
	}
	size := t.Theme.Size(name)
	if touchMenu.Load() && name == theme.SizeNameText && size < mobileTextSize {
		// Крупнее текст диалогов/списков/кнопок: на планшете базовые
		// 14 px после масштаба всё равно мелковаты (баг 0142).
		size = mobileTextSize
	}
	return size
}

// normalGeometry - геометрия «обычного» (не развёрнутого) окна.
//
// Нужна, чтобы при закрытии в полноэкранном режиме сохранить размер и
// позицию, которые были ДО разворота (баг 0020): иначе следующий запуск
// восстановил бы размер экрана.
type normalGeometry struct {
	mu    sync.Mutex
	cols  int
	rows  int
	pos   [2]int
	known bool
}

// set запоминает геометрию обычного окна.
func (g *normalGeometry) set(cols, rows int, pos [2]int, known bool) {
	if cols <= 0 || rows <= 0 {
		return
	}
	g.mu.Lock()
	g.cols, g.rows = cols, rows
	if known {
		g.pos, g.known = pos, true
	}
	g.mu.Unlock()
}

// get возвращает запомненную геометрию обычного окна.
func (g *normalGeometry) get() (cols, rows int, pos [2]int, known bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.cols, g.rows, g.pos, g.known
}

// fullScreenExitPlan - что делать после выхода из полного экрана.
type fullScreenExitPlan struct {
	// restoreNormal - вернуть геометрию обычного окна (до F11 окно не
	// было развёрнуто).
	restoreNormal bool

	// resyncCanvas - только выровнять канву по ФАКТИЧЕСКОМУ размеру
	// окна: до F11 окно было развёрнуто, и WM вернёт разворот сам.
	resyncCanvas bool
}

// planFullScreenExit выбирает действия после выхода из полного экрана.
//
// Вход в полный экран из РАЗВЁРНУТОГО окна - особый случай: WM оставляет
// разворот, а Resize развёрнутого окна игнорирует. Навязанная «обычная»
// геометрия расходится с окном: канва сжимается до размера обычного окна,
// а окно остаётся развёрнутым - свободная область забивается мусором
// прежнего кадра (баг 0029). Поэтому в этом случае геометрию не трогаем.
func planFullScreenExit(preMaximized bool) fullScreenExitPlan {
	if preMaximized {
		return fullScreenExitPlan{resyncCanvas: true}
	}
	return fullScreenExitPlan{restoreNormal: true}
}

// Тайминги восстановления геометрии после выхода из полного экрана
// (баг 0057): WM/GLFW возвращают окно асинхронно.
const (
	// fullScreenRestoreTimeout - сколько ждать, пока WM выйдет из
	// полного экрана, прежде чем всё равно поставить размер.
	fullScreenRestoreTimeout = 2 * time.Second
	// fullScreenRestorePoll - интервал опроса состояния окна.
	fullScreenRestorePoll = 50 * time.Millisecond
	// fullScreenRestoreSettle - пауза после Resize перед проверкой факта.
	fullScreenRestoreSettle = 120 * time.Millisecond
	// fullScreenRestoreTries - число попыток восстановления (GLFW может
	// отменить наш Resize своим «возвратом» размера).
	fullScreenRestoreTries = 10
)

// stateWithNormal складывает состояние к записи в полноэкранном
// (развёрнутом) режиме: признак fullscreen - отдельным полем, а размер и
// позиция - те, что были ВЫБРАНЫ ДО разворота (SPEC C8, баг 0020/0057).
func stateWithNormal(st cterm.WindowState, cols, rows int, pos [2]int,
	known, full bool) cterm.WindowState {

	st.FullScreen = full
	if cols > 0 && rows > 0 {
		st.Width, st.Height = cols, rows
	}
	if known {
		st.X, st.Y, st.PositionKnown = pos[0], pos[1], true
	}
	return st
}

// windowSizeForGrid возвращает размер окна для сетки cols x rows с учётом
// видимой панели вкладок (SPEC U3): панель занимает место в окне.
func windowSizeForGrid(w *fyneterm.Terminal, tabs *fyneterm.Tabs,
	cols, rows int) fyne.Size {

	size := w.ExactSize(cols, rows)
	if tabs != nil {
		bar := tabs.BarSize()
		size.Width += bar.Width
		size.Height += bar.Height
	}
	// Встроенная клавиатура занимает низ окна: её высота входит в размер
	// окна, иначе после fullscreen окно «худело» на её высоту за каждый
	// переход (баг 2026.11.21).
	size.Height += oskExtraHeight
	return size
}

// windowMatchesGrid сообщает, что окно уже имеет размер сетки cols x rows.
//
// Сравнивается ФАКТИЧЕСКИЙ размер окна (X11), а не канва Fyne: канва
// может показывать запрошенный размер, который WM ещё не применил.
func windowMatchesGrid(win fyne.Window, w *fyneterm.Terminal,
	tabs *fyneterm.Tabs, cols, rows int) bool {

	if win == nil || w == nil {
		return false
	}
	want := windowSizeForGrid(w, tabs, cols, rows)
	size := win.Canvas().Size()
	if rw, rh, ok := realWindowSize(win); ok {
		size = fyne.NewSize(rw, rh)
	}
	return absFloat(float64(size.Width-want.Width)) < 2 &&
		absFloat(float64(size.Height-want.Height)) < 2
}

// ptyOptions собирает параметры запуска процесса по конфигурации.
func ptyOptions(cfg *cterm.Config) fyneterm.PTYOptions {
	opts := fyneterm.PTYOptions{
		Cols:  cfg.Window.Width,
		Rows:  cfg.Window.Height,
		Dir:   expandHome(cfg.Terminal.WorkDir),
		Login: cfg.Terminal.Login,
		Term:  cfg.Terminal.Term,
	}
	if len(cfg.Terminal.Command) > 0 {
		opts.Command = cfg.Terminal.Command[0]
		opts.Args = cfg.Terminal.Command[1:]
	}
	// Явный рабочий каталог: PWD в окружении, чтобы оболочка сохранила
	// логический путь (например, ~/work вместо /mnt/.../work, баг 0122).
	if opts.Dir != "" {
		opts.Env = withPWD(nil, opts.Dir)
	}
	return opts
}

// realWindowSize возвращает ФАКТИЧЕСКИЙ размер окна в единицах Fyne по
// данным X11.
//
// Fyne считает размер окна тем, который запросил сам: если WM запрос
// отверг (развёрнутое окно, ограничения WM), канва остаётся больше или
// меньше настоящего окна, и разница видна как незакрашенная полоса.
func realWindowSize(w fyne.Window) (width, height float32, ok bool) {
	_, wr, err := fyneterm.WindowScreenRect()
	if err != nil || wr.Empty() {
		return 0, 0, false
	}
	scale := float64(w.Canvas().Scale())
	if scale <= 0 {
		scale = 1
	}
	return float32(float64(wr.Dx()) / scale),
		float32(float64(wr.Dy()) / scale), true
}

// positionRetryDelay - через сколько повторить запрос позиции окна
// после старта: часть оконных менеджеров игнорирует позицию ещё не
// отображённого окна.
const positionRetryDelay = 300 * time.Millisecond

// windowPositionByTitle читает позицию вспомогательного окна по его
// ЗАГОЛОВКУ: у процесса может быть несколько таких окон (настройки и
// справка), и «самое большое» - это не всегда нужное (баг 2026.11.20).
func windowPositionByTitle(w fyne.Window) (int, int, error) {
	if w == nil {
		return 0, 0, fyneterm.ErrNoWindow
	}
	x, y, err := fyneterm.WindowPositionByTitle(w.Title())
	if err == nil {
		return x, y, nil
	}
	// Запасной путь (старые версии/не-X11): прежнее поведение.
	return fyneterm.WindowPositionOfOther()
}

// requestWindowPosition просит оконный менеджер поставить окно в позицию
// x,y (координаты внешней рамки) и повторяет запрос после Show.
func requestWindowPosition(w fyne.Window, pos [2]int) {
	requestWindowPositionAt(w, pos, fyneterm.WindowPosition)
}

// requestWindowPositionAt - то же, но с явной функцией чтения позиции.
//
// Нужно окну настроек: fyneterm.WindowPosition() возвращает позицию
// ГЛАВНОГО окна, и поправка по ней уводила окно настроек в чужое место
// («прыгает и занимает непонятную позицию», баг 0034).
func requestWindowPositionAt(w fyne.Window, pos [2]int,
	at func() (int, int, error)) {

	dw, ok := w.(desktop.Window)
	if !ok {
		return
	}
	dw.RequestPosition(pos[0], pos[1])
	// Несколько поправок с интервалом: WM может применить первую позицию
	// ещё до отображения окна (или подвинуть его своей политикой
	// размещения), поэтому одной поправки не хватало - окно вставало со
	// сдвигом на толщину рамки (7x26 у xfwm4).
	for _, delay := range []time.Duration{positionRetryDelay, 900 * time.Millisecond, 1800 * time.Millisecond} {
		time.AfterFunc(delay, func() {
			fyne.Do(func() {
				dw.RequestPosition(pos[0], pos[1])
				// Сверяем и правим: сдвиг рамки постоянный, поэтому
				// поправка сходится за один-два прохода.
				fixWindowPositionAt(dw, pos, at)
			})
		})
	}
}

// fixWindowPosition сверяет фактическое положение окна с желаемым и при
// расхождении повторяет запрос с поправкой.
//
// Часть оконных менеджеров трактует координаты XMoveWindow как позицию
// РАМКИ, а не клиентской области: тогда окно уезжает на толщину
// заголовка. Одна поправка сходится, т.к. сдвиг постоянен.
func fixWindowPosition(w desktop.Window, pos [2]int) {
	fixWindowPositionAt(w, pos, fyneterm.WindowPosition)
}

// fixWindowPositionAt сверяет положение окна с желаемым, читая позицию
// заданной функцией (у окна настроек - своё окно).
func fixWindowPositionAt(w desktop.Window, pos [2]int,
	at func() (int, int, error)) {
	x, y, err := at()
	if err != nil {
		return
	}
	dx, dy := pos[0]-x, pos[1]-y
	if absInt(dx) <= 2 && absInt(dy) <= 2 {
		return
	}
	w.RequestPosition(pos[0]+dx, pos[1]+dy)
}

// absInt возвращает модуль целого числа.
func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// envLocale возвращает действующую локаль окружения (LC_ALL > LC_MESSAGES
// > LANG): по ней выбирается раскладка OSK и логируется причина выбора
// (раньше LC_ALL и LANG склеивались: "ru_RU.UTF-8ru_RU.UTF-8").
func envLocale() string {
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(name); v != "" {
			return v
		}
	}
	return ""
}

// oskExtraHeight — высота встроенной экранной клавиатуры (0, если --osk выключен).
// Учитывается при расчёте размера окна: состояние хранит сетку ТЕРМИНАЛА,
// а окно должно быть на высоту клавиатуры больше (баг: с --osk размер окна
// не восстанавливался, потому что окно ужималось на высоту клавиатуры).
var oskExtraHeight float32

// oskScaleManual — пользователь ЯВНО задал высоту клавиш (ручка/шаги).
// Авто-высота обязана укладываться в половину окна; ручная — нет.
var oskScaleManual bool
var oskFitTimer *time.Timer

// currentUIScale — действующий масштаб UI для тех, кто рисует НЕ через
// тему (canvas.Text в образце диалога шрифта): Fyne масштабирует размеры
// темы, но TextSize задаётся вручную, и образец выходил мельче реального
// текста (баг 0141). Обновляется в applyUIScaleWith.
var currentUIScale float64 = 1

// oskWantFullScreen - окно должно занять весь экран (--osk-fullscreen):
// в Wayland позицию окна задать нельзя, иначе клавиатура не у нижнего края.
var oskWantFullScreen bool

// oskPanelRef — панель OSK текущего окна (для сохранения состояния при выходе).
var oskPanelRef *fyneosk.Panel

// snapSettleDelay - сколько ждать тишины после последнего события
// изменения размера, прежде чем подгонять окно под целые клетки.
const snapSettleDelay = 400 * time.Millisecond

// mobileAutoScaleAllowed сообщает, можно ли подбирать масштаб
// автоматически (U-57): только ПЛАНШЕТНОЕ представление (--mobile
// --mobile-fullscreen) и только если масштаб не задан явно (флаг или
// CTERM_UI_SCALE). Оконный --mobile на десктопе масштаб не трогает
// (иначе кегль «прыгает» на большом экране — замечание 2026.11.22).
func mobileAutoScaleAllowed(mobile, mobileFull, scaleByFlag,
	scaleByEnv bool) bool {

	return mobile && mobileFull && !scaleByFlag && !scaleByEnv
}

// shouldPinToBottom сообщает, надо ли прижимать окно к нижнему краю
// экрана: только для полноэкранных представлений (киоск/планшет:
// --osk-fullscreen или --mobile-fullscreen), когда окно и так занимает
// экран и клавиатура должна быть у его нижней границы. В оконном режиме
// позицию выбирает WM — догоняющие запросы позиции заставляли окно
// «прыгать» и уводили за край (баг 0138).
func shouldPinToBottom(cfg *cterm.Config, oskFull, havePos bool) bool {
	if cfg == nil || havePos || cfg.Window.Maximize || cfg.Window.FullScreen {
		return false
	}
	return oskFull || cfg.OSKFullScreen || cfg.MobileFullScreen
}

// pinScale возвращает масштаб канвы для расчёта позиции. До первого кадра
// Fyne отдаёт Scale()==1, хотя окно уже компенсировано под DPI
// (preShowScale) — без этого окно ставилось по логическому размеру и
// уезжало за нижний край (баг 0138).
func pinScale(win fyne.Window) float64 {
	s := 1.0
	if win != nil && win.Canvas() != nil {
		s = float64(win.Canvas().Scale())
	}
	if s <= 0 {
		s = 1
	}
	if pre := preShowScale(); pre > s {
		s = pre
	}
	return s
}

// bottomPinnedPosition возвращает позицию окна, прижатую к НИЖНЕМУ краю
// экрана и центрированную по горизонтали (планшет/киоск с клавиатурой).
//
// screen - физические пиксели экрана (видеорежим), size - ЛОГИЧЕСКИЙ размер
// окна, scale - масштаб канвы. Позиция - в физических пикселях (в них же её
// потом сверяет fyneterm.WindowPosition). Если окно больше экрана, позиция
// 0,0: иначе «прилипание» уводило окно за пределы рабочего стола (баг 0133).
func bottomPinnedPosition(screen, size fyne.Size, scale float64) (int, int) {
	if scale <= 0 {
		scale = 1
	}
	winW := float64(size.Width) * scale
	winH := float64(size.Height) * scale
	x := int((float64(screen.Width) - winW) / 2)
	y := int(float64(screen.Height) - winH)
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	return x, y
}

// defaultSizePending — окну задан размер по умолчанию (800x600), и нужна
// отложенная компенсация масштаба канвы: до Show Fyne отдаёт Scale()==1,
// а настоящий масштаб (DPI) применяется драйвером при показе окна.
var defaultSizePending bool

// applyDefaultSizeFix приводит окно к КАНОНИЧЕСКИМ 800x600 физических
// пикселей при сетке 80x25, если у экрана задан масштаб (DPI/масштаб ОС):
// масштаб UI и размер окна делятся на масштаб канвы.
//
// Возвращает true, когда больше попыток не нужно: размер уже канонический
// (в т.ч. при масштабе 1) или компенсация только что применена. Вызывается
// НЕСКОЛЬКО раз после Show (баг 0136: до первого кадра Fyne отдаёт
// Scale()==1, и одной попытки не хватало).
func applyDefaultSizeFix(win fyne.Window, uiScaleSet func(float64),
	scaleGiven bool) bool {

	if win == nil || win.Canvas() == nil {
		return true
	}
	s0 := float64(win.Canvas().Scale())
	if s0 <= 0 {
		s0 = 1
	}
	cur := win.Canvas().Size()
	// Уже канонический размер (физические пиксели) - готово.
	if math.Abs(float64(cur.Width)*s0-float64(desktopDefaultWidth)) <= 1 &&
		math.Abs(float64(cur.Height)*s0-float64(desktopDefaultHeight)) <= 1 {
		return true
	}
	// Масштаб не определён или выбран человеком - компенсировать нечего.
	if s0 == 1 || scaleGiven {
		return true
	}
	size, ui := defaultSizeForScale(s0)
	if uiScaleSet != nil {
		uiScaleSet(ui)
	}
	win.Resize(size)
	return true
}

// fixDefaultSize - совместимое имя (одна попытка компенсации); оставлено
// для тестов и внешних вызовов.
func fixDefaultSize(win fyne.Window, uiScaleSet func(float64),
	scaleGiven bool) bool {

	return applyDefaultSizeFix(win, uiScaleSet, scaleGiven)
}

// defaultSizeForScale возвращает ЛОГИЧЕСКИЙ размер окна и масштаб UI для
// канонических 800x600 ФИЗИЧЕСКИХ пикселей при масштабе канвы s0:
// драйвер умножает логические единицы на s0, поэтому и размер, и масштаб
// UI делятся на него (сетка остаётся 80x25: клетка 10x24 физических px).
func defaultSizeForScale(s0 float64) (fyne.Size, float64) {
	if s0 <= 0 || s0 == 1 {
		return fyne.NewSize(desktopDefaultWidth, desktopDefaultHeight), 1
	}
	return fyne.NewSize(desktopDefaultWidth/float32(s0),
		desktopDefaultHeight/float32(s0)), 1 / s0
}

// Размер главного окна при ПЕРВОМ запуске на десктопе (запрос
// пользователя 2026.11.22): 800x600. Дальше размер берётся из состояния
// окна, как и раньше (SPEC C8/W11b: размер меняет пользователь).
const (
	desktopDefaultWidth  float32 = 800
	desktopDefaultHeight float32 = 600
)

// wantsDesktopDefaultSize сообщает, надо ли на старте дать окну размер
// 800x600: только десктоп, только первый запуск (файла состояния нет),
// без полного экрана/разворота, без --osk-fullscreen, и пользователь не
// задал размер явно (ни -g/--geometry, ни window.width/height в
// конфигурации).
func wantsDesktopDefaultSize(cfg *cterm.Config, state *cterm.App,
	oskFull bool) bool {

	if cfg == nil || state == nil {
		return false
	}
	// Планшетное представление (--mobile --mobile-fullscreen) — отдельный
	// путь: там масштаб подбирается под 80 колонок реального экрана
	// (U-57). Оконный --mobile на десктопе ведёт себя как обычное окно:
	// 800x600 и 80x25 (требование пользователя 2026.11.23).
	if cfg.MobileFullScreen || oskFull ||
		cfg.Window.FullScreen || cfg.Window.Maximize {
		return false
	}
	if state.StateFound {
		return false
	}
	if state.Flags.Given("g", "geometry") {
		return false
	}
	// Явный размер в cterm.yaml: значения отличаются от умолчаний.
	def := cterm.DefaultConfig()
	return cfg.Window.Width == def.Window.Width &&
		cfg.Window.Height == def.Window.Height
}

// resizeWindow выставляет размер окна по числу знаков.
//
// Высота встроенной клавиатуры (oskExtraHeight) прибавляется к сетке
// терминала: состояние хранит сетку ТЕРМИНАЛА, а окно должно быть выше
// на клавиатуру, иначе Border отдаёт клавиатуре почти всё окно и снизу
// остаётся одна строка (баг на планшете MVK-2020, 2026.11.21).
func resizeWindow(win fyne.Window, cfg *cterm.Config, w *fyneterm.Terminal) {
	cw, ch := w.CellSize()
	if cw <= 0 || ch <= 0 {
		return
	}
	win.Resize(fyne.NewSize(
		float32(float64(cfg.Window.Width)*cw),
		float32(float64(cfg.Window.Height)*ch)+oskExtraHeight,
	))
}

// screenSize возвращает размер основного экрана.
// clampGridToScreen уменьшает стартовую сетку (cfg.Window) так, чтобы окно
// гарантированно помещалось на экране size (логические единицы Fyne).
//
// Зачем: сохранённая сетка (например, 120 колонок на планшете) даёт
// MinSize шире экрана - окно в --osk/--mobile выходило за правый край, и
// экранная клавиатура уезжала за границу (NS220, 2026.12.01). Минимальный
// размер виджета тоже ослабляется: до старта сеанса он равен стартовой
// сетке (баг 0001), и без SetMinGrid окно не могло ужаться.
//
//	reserve - высота, которую занимает экранная клавиатура (её место
//	          вычитается из доступной высоты).
func clampGridToScreen(
	w *fyneterm.Terminal, cfg *cterm.Config, size fyne.Size,
	reserve float32) {
	if w == nil || cfg == nil || size.Width <= 0 || size.Height <= 0 {
		return
	}
	w.SetMinGrid(1, 1)
	cw, ch := w.CellSize()
	if cw <= 0 || ch <= 0 {
		return
	}
	cols := int(float64(size.Width) / cw)
	avail := float64(size.Height) - float64(reserve)
	if avail < ch {
		avail = float64(size.Height)
	}
	rows := int(avail / ch)
	if cols < 1 {
		cols = 1
	}
	if rows < 1 {
		rows = 1
	}
	if cfg.Window.Width > cols {
		cfg.Window.Width = cols
	}
	if cfg.Window.Height > rows {
		cfg.Window.Height = rows
	}
}

func screenSize(a fyne.App) fyne.Size {
	if s, ok := a.Driver().(interface{ ScreenSize() fyne.Size }); ok {
		if sz := s.ScreenSize(); sz.Width > 0 {
			return sz
		}
	}
	// desktop/glfw: своего ScreenSize нет, спрашиваем GLFW напрямую.
	return glfwScreenSize()
}

// loadIcon читает иконку окна из файла.
func loadIcon(path string) fyne.Resource {
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(expandHome(path))
	if err != nil {
		return nil
	}
	return fyne.NewStaticResource(filepath.Base(path), data)
}

// absFloat возвращает модуль числа.
func absFloat(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// expandHome разворачивает "~/" в домашний каталог.
func expandHome(p string) string {
	if len(p) == 0 || p[0] != '~' {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return p
	}
	return filepath.Join(home, p[1:])
}

// EOF: "main.go"
