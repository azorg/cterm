// File: "widget.go"

package fyneterm

import (
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"io"
	"math"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
	"github.com/azorg/cterm/pkg/fynetouch"
	"github.com/azorg/cterm/pkg/proc"
	"github.com/azorg/cterm/pkg/vt"
	"github.com/azorg/xlog"
)

// BaseWidget - базовый виджет Fyne (псевдоним для краткости).
type BaseWidget = widget.BaseWidget

// maxSessionReplyBytes - предел очереди ответов терминала программе.
const maxSessionReplyBytes = 64 << 10

// Terminal - виджет терминала Fyne.
//
// Виджет связывает движок (vt.Terminal), сеанс (Session), шрифты и
// отрисовку. Создаётся функцией NewTerminal; нулевое значение
// неработоспособно.
type Terminal struct {
	BaseWidget

	cfg      Config
	log      *xlog.Logger
	actions  *Registry  // реестр действий (хоткеи, меню, настройки)
	baseFont FontConfig // базовый шрифт (для ZoomReset)

	baseOpacity float64 // прозрачность при старте (для OpacityReset)
	term        *vt.Terminal
	sess        Session
	fonts       *fontSet

	cellW, cellH     float64 // логические метрики (единицы Fyne) - для сетки
	pxCellW, pxCellH float64 // пиксельные метрики - для рисования
	scale            float64 // текущий масштаб экрана (device pixel ratio)
	ascent           float64
	cols, rows       int
	minCols, minRows int // минимальный размер виджета (сетка при создании)

	scrollOff int // строк вверх от «живого» экрана
	// bottomAnchor - смещение, при котором низ вида «прилипает» к низу
	// ЖИВОГО экрана после роста видимой области (клавиатура свёрнута,
	// шрифт мельче): тогда последняя строка остаётся у нижнего края, а
	// добавленная высота заполняется предысторией (баг 0117/0118).
	// 0 - обычный режим "живого" экрана. Ручная прокрутка сбрасывает якорь.
	bottomAnchor int
	// Двойной клик (выделение слова) определяется САМИ: реализация
	// fyne.DoubleTappable заставляла драйвер Fyne ждать окончания
	// двойного клика перед одиночным - выбор плитки/вкладки кликом
	// запаздывал (замечание пользователя 2026.11.20).
	lastTap    time.Time
	lastTapPos fyne.Position
	// taps - счётчик кликов подряд в одной точке (1/2/3): 2 - слово,
	// 3 - строка (баг 0146). После тройного серия завершается.
	taps int

	// oscTitle - последний заголовок, присланный программой (OSC 0/2):
	// переживает перенос листа между контейнерами (SPEC U3 п.7).
	oscTitle string

	// paneNumber - порядковый номер плитки для знака в правом нижнем углу
	// (SPEC U9): 0 - не рисовать (одна плитка/режим вкладок/выключено).
	paneNumber int

	// suppressHint гасит плашку размера шрифта на время одного изменения
	// (глобальный масштаб приложения меняет шрифт во всех листах, а плашку
	// показывает только активный - SPEC I10).
	suppressHint bool
	sel          selection

	// Снимок строк под выделением (баг 0240): по нему видно, что
	// программа перерисовала текст под подсветкой (alternate screen:
	// vim/mc) - тогда выделение снимается, а не «висит» на старом месте.
	selSnap      map[int]rowSnap
	selSnapSig   selSignature
	selSnapAlt   bool
	selSnapValid bool
	mods         Modifiers
	// keyCode - X11 keycode последней нажатой клавиши (Physical.ScanCode):
	// по нему берётся СИМВОЛ ИЗ РАСКЛАДКИ для Meta-сочетаний (баг 0227).
	// Fyne не передаёт символ раскладки вместе с сочетанием, а только
	// аппаратный код клавиши.
	keyCode int
	focused bool
	blinkOn bool
	flash   bool

	// Подложка псевдопрозрачности: исходник, режим раскладки и кэши.
	//
	// Фон рабочего стола готовится в размере ЭКРАНА один раз, а в
	// каждом кадре из него только вырезается часть под окном: иначе
	// при каждом изменении размера окна картинка масштабировалась бы
	// целиком (медленно, баг 0015).
	wallMu    sync.Mutex
	wallSrc   image.Image
	wallMode  WallpaperMode
	wallStyle DesktopStyle
	wallBlur  int
	wallWin   *image.RGBA  // WallpaperFill: картинка под размер окна
	wallWinSz [2]int       // размер wallWin (w, h)
	wallDesk  *image.RGBA  // Desktop/Pixels: фон экрана
	wallKey   wallpaperKey // ключ кэша wallDesk
	// wallComp - готовый фон кадра: цвет темы + подложка +
	// полупрозрачная заливка темы. Пересобирается только при смене
	// входных данных (bgStamp), а в кадре только копируется: заливка
	// всего окна с альфой (draw.Over) стоила ~94 мс на кадр против ~7 мс
	// копии (замер 2026.11.23, ARMv7).
	wallComp    *image.RGBA
	wallCompKey bgStamp
	winRect     image.Rectangle // положение окна (пиксели экрана)
	// scrollBottomReq - заявка «вернуться к низу» от горутины вывода
	// (ScrollOnOutput, U-7б); применяется в кадре (UI-поток).
	scrollBottomReq atomic.Bool
	screenRec       image.Rectangle // прямоугольник экрана (пиксели экрана)
	rectKnown       bool            // положение окна известно
	rectWarn        bool            // предупреждение о недоступности выведено
	rectRun         bool            // горутина опроса положения окна запущена
	closed          bool            // виджет уничтожен (фоновые горутины стоят)

	// Сеанс и его завершение (SPEC U3 п.9, баг 0023).
	//
	// Сторож сеанса - ОДИН на лист (WatchSession): контейнеры не ждут
	// Session.Wait сами, а подписываются на уведомление
	// SetOnSessionExit и отписываются при переносе листа. Так
	// завершившийся процесс не может закрыть чужой лист: количество
	// сторожей не растёт при переключении вкладки<->плитки, а решение
	// принимает контейнер, которому лист принадлежит СЕЙЧАС.
	sessExited atomic.Bool     // процесс сеанса завершился (Wait вернул)
	onExit     func(*Terminal) // обработчик завершения (nil - не подписан)
	watchOnce  sync.Once       // сторож сеанса запускается один раз
	// titleHook - подменяемый слот уведомления о заголовке (вкладки/
	// плитки): контейнеры не оборачивают cb.Title цепочкой (аудит AUD-2-51).
	titleHook func(string)

	// replyQueue - ограниченная очередь ответов терминала программе
	// (DSR/DA/OSC): запись ответа не должна блокировать горутину чтения
	// PTY (аудит AUD-2-04).
	replyMu      sync.Mutex
	replyQueue   [][]byte
	replyBytes   int
	replyRunning bool

	// paneID - идентификатор листа в контейнере плиток (SPEC U4/L1).
	// Живёт на ЛИСТЕ, а не вычисляется из позиции: перенос между
	// вкладками и плитками не меняет идентификатор, поэтому запомненный
	// где-то id не может «переехать» на другую плитку (баг 0023).
	paneID PaneID

	buf frameBuf

	// Инкрементальный кадр (баг 0162 §8): снимок сетки прошлого кадра,
	// ключ кадра и служебные срезы. Владелец - UI-поток (drawFrame),
	// поэтому отдельного мьютекса не нужно.
	runeCache    [128]string     // строки ASCII-рун (см. runeText)
	runeCacheBig map[rune]string // строки остальных рун
	// frameMismatch - отчёт о нарушении инварианта кадра уже напечатан
	// (баг 0030): не флудим в журнал на каждый кадр.
	frameMismatch   atomic.Bool
	frameCells      []vt.Cell             // сетка текущего кадра
	frameExtras     []string              // комбинирующие символы текущего кадра
	frameCellsPrev  []vt.Cell             // сетка прошлого кадра
	frameExtrasPrev []string              // комбинирующие символы прошлого кадра
	frameImages     []vt.GraphicPlacement // изображения текущего кадра (SPEC IMG)
	frameImagesPrev []vt.GraphicPlacement // изображения прошлого кадра
	frameBands      []image.Rectangle     // полосы перерисовки изображений
	frameDirty      []int                 // строки к перерисовке (переиспользуется)
	frameMark       []bool                // маска строк (переиспользуется)
	frameKey        frameKey              // что нарисовано сейчас
	frameValid      bool                  // прошлый кадр полный и пригоден для diff
	frameCursorOn   bool                  // курсор рисовался в прошлом кадре
	frameCursorRow  int                   // строка курсора в прошлом кадре
	frameRects      []image.Rectangle     // изменённые прямоугольники кадра
	frameFull       bool                  // последний кадр перерисован целиком
	fontGen         uint64                // поколение набора шрифтов (ключ кадра)
	composed        uint64                // цикл отрисовки, собранный в буфере
	saveBar         overlaySave           // пиксели под полосой прокрутки
	savePane        overlaySave           // пиксели под номером плитки
	saveHint        overlaySave           // пиксели под плашкой размера
	saveHandleS     overlaySave           // пиксели под ручкой НАЧАЛА выделения
	saveHandleE     overlaySave           // пиксели под ручкой КОНЦА выделения

	mu        sync.Mutex
	refreshMu sync.Mutex
	blinkOnce sync.Once

	// Полоса прокрутки (SPEC W12): показ в режиме auto и перетаскивание.
	barUntil time.Time // до какого времени показывать полосу
	barTimer bool      // запущен таймер скрытия
	barDrag  bool      // бегунок полосы перетаскивают

	// Протяжка ОДНИМ пальцем по терминалу листает историю (Config.
	// TouchScroll, мобильный режим, как в Termux): touchDrag - жест
	// начат, touchAcc - накопленное движение в пикселях (дробный
	// остаток переносится в следующее событие, чтобы медленный жест не
	// терялся).
	touchDrag bool
	touchAcc  float64
	// Инерция прокрутки пальцем (SPEC-TOUCH T3): оценка скорости по
	// движению пальца, текущая анимация «доброса» и точка последнего
	// касания (для колеса в alt-screen).
	touchVel  fynetouch.Velocity
	touchAnim *fyne.Animation
	touchPos  fyne.Position

	// Режим выделения пальцем (SPEC-TOUCH §5): ручки, какая граница
	// тянется, ожидание длинного нажатия и его состояние.
	// Протяжка при ОТЧЁТЕ мыши (SPEC I7): прореживание движение по
	// клетке, ось жеста для drag→wheel (SPEC I14) и накопитель колеса.
	dragCellX, dragCellY int
	dragCellValid        bool
	dragAxis             int8 // 0 - не решено, 1 - вертикаль, 2 - горизонталь
	dragAccX, dragAccY   float64
	dragWheelPx          float64
	// wheelAcc - накопитель колеса мыши в строках истории (дробный
	// остаток для плавного колеса/тачпада): один щелчок -
	// WheelScrollLines строк (баг 0215, см. WheelLines).
	wheelAcc float64

	selMode       bool
	selHandle     handleKind
	pressPos      fyne.Position
	pressAt       time.Time
	pressMoved    bool
	longPressDone bool
	// selExtend - текущий жест РАСШИРЯЕТ выделение пальцем (а не
	// листает): отпускание показывает меню и НЕ запускает инерцию.
	selExtend bool
	longTimer *time.Timer

	bellAt    time.Time   // время последнего звонка (rate limit)
	hint      hint        // плашка-индикатор (размер окна/шрифта)
	hintTimer bool        // запущен таймер скрытия плашки
	pending   atomic.Bool // кадр уже поставлен в очередь
	lastInput time.Time   // момент последнего ввода (диагностика задержки)
	// hintHold гасит плашку размера на время ПРОГРАММНЫХ перестроек
	// раскладки (перенос/перестановка плиток): размер плитки при этом не
	// меняется пользователем, и плашка только мешает (баг 2026.11.20).
	hintHold atomic.Bool
	// sizeHold приостанавливает пересчёт сетки/pty на время ПЕРЕНОСА листа
	// между контейнерами (вкладки<->плитки): промежуточные размеры Fyne
	// слали программе лишние SIGWINCH, а vt при временном сужении
	// «загрязнял» историю строками, которых в терминале не было (баг
	// 2026.11.20). Пока флаг стоит, размер движка не меняется; при снятии
	// применяется ТЕКУЩИЙ размер виджета (один раз).
	sizeHold atomic.Bool

	// Уведомления для контейнера вкладок (SPEC U3 п.7): пришёл вывод,
	// был BEL. Хранятся атомарно: вызываются из горутины чтения pty,
	// поэтому мьютекс виджета в хот-пути не берётся.
	onOutput atomic.Pointer[func()]
	onBell   atomic.Pointer[func()]
	// onFocus - плитка получила фокус клавиатуры (контейнер плиток
	// делает её активной; SPEC U4/L3).
	onFocus atomic.Pointer[func()]
	painted bool // был хотя бы один кадр (окно существует)
	// deferredReq - сколько раз перерисовку просили, когда кадр заказать
	// было нельзя (виджета нет на полотне или первого кадра ещё не было).
	// Кадр, собранный РАНЬШЕ такого запроса, содержит не всё: его нужно
	// повторить, иначе изменения пропадут навсегда (баг 0026: новая вкладка
	// без строки приглашения). Счётчик - из любых горутин.
	deferredReq atomic.Uint64
	// frameCovered - значение deferredReq на момент снимка экрана, из
	// которого собран последний кадр (только главная горутина Fyne).
	frameCovered uint64
	pxWidth      int // размер растра в пикселях (последний кадр)
	pxHeight     int

	// noScheduledRefresh - не планировать ОТЛОЖЕННУЮ перерисовку; кадр
	// рисуется только явными вызовами (тесты). Кадр принадлежит
	// UI-потоку Fyne, а тестовый драйвер выполняет fyne.Do в горутине
	// вызывающего: фоновый кадр гонялся бы с кадром теста.
	noScheduledRefresh bool
}

// NewTerminal создаёт виджет терминала.
//
// Если cfg.Session задан, виджет сразу начинает читать вывод программы.
// Ошибку шрифтов возвращает только при полной невозможности подобрать
// шрифт (обычно используется встроенный Go Mono).
func NewTerminal(cfg Config) (*Terminal, error) {
	cfg.normalize()
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	fonts, err := loadFontSet(cfg.Font, 1)
	if err != nil {
		return nil, err
	}

	t := &Terminal{
		cfg:         cfg,
		log:         cfg.Log,
		baseFont:    cfg.Font,
		term:        cfg.Terminal,
		sess:        cfg.Session,
		fonts:       fonts,
		cellW:       fonts.cellW,
		cellH:       fonts.cellH,
		pxCellW:     fonts.cellW,
		pxCellH:     fonts.cellH,
		scale:       1,
		ascent:      fonts.ascent,
		blinkOn:     true,
		baseOpacity: cfg.Opacity,
	}
	t.ExtendBaseWidget(t)

	// Реестр действий (SPEC U1-U2): встроенные действия + добавленные
	// приложением (вкладки, настройки). Привязки из конфигурации
	// (Config.Keybindings) применяются как замена умолчаний.
	t.actions = t.registry(cfg)

	// Применяем глубину истории к движку, если она задана.
	if cfg.Scrollback >= 0 {
		t.term.SetScrollback(cfg.Scrollback)
	}
	t.term.SetTheme(cfg.Theme)
	// Терминальная графика (SPEC IMG): политика и метрики клетки для
	// авторазмеров изображений.
	if mask, ok := vt.ParseGraphicsMask(cfg.Graphics); ok {
		t.term.SetGraphics(mask)
	}
	t.term.SetCellSize(int(math.Round(t.pxCellW)), int(math.Round(t.pxCellH)))
	t.cols, t.rows = t.term.Size()
	// Минимальный размер окна - исходная сетка: иначе Fyne сначала
	// выставит окну 80x24, а потом настоящий размер, и программа получит
	// лишний SIGWINCH (баг 0001).
	t.minCols, t.minRows = t.cols, t.rows

	// Обработчики движка: заголовок, звонок, повреждение экрана.
	cb := t.term.Callbacks()
	// Прежний Title (если задан приложением до создания виджета -
	// withTitle для заголовка окна) обязан остаться в цепочке: иначе
	// OSC 0/2 программы не доходил до заголовка окна (баг 0242).
	prevTitle := cb.Title
	cb.Damage = func() { t.scheduleRefresh() }
	cb.Bell = func() {
		if fn := t.onBell.Load(); fn != nil {
			(*fn)()
		}
		t.mu.Lock()
		bell := t.cfg.Bell
		t.mu.Unlock()
		if bell != nil {
			bell()
			return
		}
		t.bell()
	}
	cb.Title = func(s string) {
		// Последний заголовок от ПРОГРАММЫ (OSC 0/2) храним в виджете: он
		// нужен при переносе листа между контейнерами (плитки -> вкладки),
		// иначе новая вкладка показывала имя процесса «bash» вместо
		// заголовка оболочки (баг 2026.11.20). Заголовок санитизируется
		// (аудит AUD-CT-01): управляющие символы из вывода не попадают в
		// UI и в прикладной callback.
		title := trimTitle(s)
		t.mu.Lock()
		t.oscTitle = title
		changed := t.cfg.TitleChanged
		hook := t.titleHook
		t.mu.Unlock()
		if prevTitle != nil {
			prevTitle(s)
		}
		if changed != nil {
			changed(title)
		}
		if hook != nil {
			hook(title)
		}
	}
	cb.Clipboard = func(payload string) {
		// OSC 52: программа просит положить текст в буфер обмена.
		// Политика deny (по умолчанию) | ask | allow (SPEC S3):
		// канал утечки данных, поэтому без явного разрешения молчим.
		// Читаем t.cfg, а не захваченный cfg: настройка применяется на
		// ходу из окна настроек (баг 0041).
		text, err := base64.StdEncoding.DecodeString(payload)
		if err != nil {
			if t.log != nil {
				t.log.Debug("OSC 52 clipboard write: bad base64", "err", err)
			}
			return
		}
		t.mu.Lock()
		policy := t.cfg.OSC52Policy
		ask := t.cfg.OSC52Ask
		legacy := t.cfg.AllowOSC52
		t.mu.Unlock()
		if policy == "" {
			policy = "deny"
			if legacy {
				policy = "allow"
			}
		}
		switch policy {
		case "allow":
			val := string(text)
			fyne.Do(func() { setClipboard(val) })
		case "ask":
			if ask != nil {
				val := string(text)
				fyne.Do(func() { ask(val) })
				return
			}
			if t.log != nil {
				t.log.Debug("OSC 52 clipboard write: no ask handler")
			}
		default: // deny
			if t.log != nil {
				t.log.Debug("OSC 52 clipboard write ignored")
			}
		}
	}
	// Ответы терминала программе (DSR, OSC 10/11/12 - цвет фона/текста):
	// без них nvim завершается с E1568 (спрашивает фон через OSC 11),
	// а vim/readline не получают позицию курсора (баг 2026.11.21).
	cb.Reply = func(b []byte) { t.enqueueReply(b) }
	t.term.SetCallbacks(cb)

	if cfg.Wallpaper != nil {
		t.SetWallpaperMode(cfg.Wallpaper, cfg.WallpaperMode,
			cfg.WallpaperStyle, cfg.WallpaperBlur)
	}
	if t.sess != nil {
		go t.pump()
	}
	if t.cfg.CursorBlink {
		t.startBlink()
	}
	return t, nil
}

// registry собирает реестр действий виджета.
//
// Встроенные действия добавляются, если их ещё нет (реестр мог быть создан
// приложением), обработчики привязываются к этому экземпляру; затем
// применяются привязки из конфигурации (nil - умолчание, пустой список -
// действие отключено).
func (t *Terminal) registry(cfg Config) *Registry {
	reg := cfg.Actions
	if reg == nil {
		reg = NewRegistry()
	}
	for _, a := range DefaultActions() {
		if !reg.Has(a.ID) {
			reg.Add(a)
		}
	}
	bindHandlers(reg, t)
	applyKeybindings(reg, cfg.Keybindings)
	return reg
}

// applyKeybindings применяет привязки из конфигурации к реестру.
func applyKeybindings(reg *Registry, kb Keybindings) {
	set := func(id ActionID, list []Binding) {
		if list == nil || reg.Get(id) == nil {
			return
		}
		_ = reg.SetBindings(id, list)
	}
	set(ActionZoomIn, kb.ZoomIn)
	set(ActionZoomOut, kb.ZoomOut)
	set(ActionZoomReset, kb.ZoomReset)
	set(ActionOpacityUp, kb.OpacityUp)
	set(ActionOpacityDown, kb.OpacityDown)
	set(ActionOpacityReset, kb.OpacityReset)
	set(ActionFullScreen, kb.FullScreen)
	set(ActionCopy, kb.Copy)
	set(ActionPaste, kb.Paste)
	set(ActionSelectAll, kb.SelectAll)
	set(ActionClear, kb.Clear)
	set(ActionScrollUp, kb.ScrollUp)
	set(ActionScrollDown, kb.ScrollDown)
	set(ActionScrollTop, kb.ScrollTop)
	set(ActionScrollBottom, kb.ScrollBottom)
}

// refresh перерисовывает виджет в главной горутине Fyne.
//
// Fyne требует, чтобы Refresh вызывался на его главной горутине; попытка
// вызывать его из горутин вывода/таймеров (и сериализовать своим
// мьютексом) приводила к зависаниям (баги 0004/0005). Поэтому все
// обновления идут через fyne.Do.
func (t *Terminal) refresh() {
	t.mu.Lock()
	painted := t.painted
	t.mu.Unlock()
	if !painted {
		// Виджета ещё нет на экране (создаётся до окна Fyne)
		// перерисовывать нечего.
		return
	}
	fyne.Do(func() {
		t.refreshMu.Lock()
		t.Refresh()
		t.refreshMu.Unlock()
	})
}

// Terminal возвращает движок терминала (для прямого доступа к экрану
// и истории, например для поиска).
func (t *Terminal) Terminal() *vt.Terminal { return t.term }

// Session возвращает текущий сеанс (может быть nil).
func (t *Terminal) Session() Session {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.sess
}

// SetSession подключает сеанс к уже созданному виджету.
//
// Нужен, когда процесс запускается ПОСЛЕ того, как окно получило
// окончательный размер: иначе первая раскладка Fyne (минимальный размер
// 80x24) успевает сжать pty до старта программы, а SIGWINCH после
// настоящего ресайза теряется - и полноэкранные приложения (mc, vim)
// рисуют в старом размере (баг 0001).
//
// Размер pty выставляется по текущей сетке виджета. Повторный вызов
// заменяет сеанс (старый не закрывается).
// WatchSession запускает единственный сторож сеанса листа (SPEC U3 п.9,
// баг 0023).
//
// Сторож ждёт завершения процесса и уведомляет ТЕКУЩЕГО подписчика
// (SetOnSessionExit) из своей горутины: обработчик обязан быть дешёвым и
// потокобезопасным, а изменения Fyne делать через fyne.Do. Повторный
// вызов безопасен - сторож один на лист.
func (t *Terminal) WatchSession() {
	t.watchOnce.Do(func() {
		sess := t.Session()
		if sess == nil {
			return
		}
		go func() {
			_ = sess.Wait()
			t.sessExited.Store(true)
			t.notifySessionExit()
		}()
	})
}

// SetOnSessionExit задаёт обработчик завершения сеанса листа.
//
// Вызывается контейнером при подключении листа; nil - отписка при
// переносе в другой контейнер (баг 0023). Если процесс уже завершился,
// пока лист был без владельца, обработчик вызывается сразу.
func (t *Terminal) SetOnSessionExit(fn func(*Terminal)) {
	t.mu.Lock()
	t.onExit = fn
	t.mu.Unlock()
	if fn != nil && t.Exited() {
		fn(t)
	}
}

// Exited сообщает, что процесс сеанса листа завершился.
func (t *Terminal) Exited() bool { return t.sessExited.Load() }

// notifySessionExit передаёт уведомление текущему подписчику.
func (t *Terminal) notifySessionExit() {
	t.mu.Lock()
	fn := t.onExit
	t.mu.Unlock()
	if fn != nil {
		fn(t)
	}
}

// PaneID возвращает идентификатор листа в контейнере плиток (SPEC U4/L1).
// Пустая строка - лист ещё не был плиткой.
func (t *Terminal) PaneID() PaneID {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.paneID
}

// SetPaneID запоминает идентификатор листа в контейнере плиток.
// Пустая строка - лист больше не плитка (перенос в вкладки).
func (t *Terminal) SetPaneID(id PaneID) {
	t.mu.Lock()
	t.paneID = id
	t.mu.Unlock()
}

func (t *Terminal) SetSession(sess Session) {
	if sess == nil {
		return
	}
	t.mu.Lock()
	t.sess = sess
	cols, rows := t.cols, t.rows
	t.mu.Unlock()
	if cols > 0 && rows > 0 {
		_ = sess.Resize(cols, rows)
	}
	go t.pump()
	t.refresh()
}

// SetOnOutput задаёт уведомление «пришёл вывод программы» (SPEC U3 п.7).
//
// Нужно контейнеру вкладок: активность неактивной вкладки показывается
// на её кнопке. Вызывается из горутины чтения pty, поэтому обработчик
// обязан быть дешёвым и потокобезопасным. nil - отключить.
func (t *Terminal) SetOnOutput(fn func()) {
	if fn == nil {
		t.onOutput.Store(nil)
		return
	}
	t.onOutput.Store(&fn)
}

// SetOnBell задаёт уведомление «программа подала BEL» (SPEC U3 п.7).
//
// Вызывается до обработки звонка (rate limit не влияет): индикатор на
// вкладке должен появиться и при подавленном сигнале. nil - отключить.
func (t *Terminal) SetOnBell(fn func()) {
	if fn == nil {
		t.onBell.Store(nil)
		return
	}
	t.onBell.Store(&fn)
}

// SetOnFocus задаёт уведомление «плитка получила фокус» (SPEC U4/L3).
//
// Нужно контейнеру плиток: клик по плитке или переход фокуса делает её
// активной. Вызывается из главной горутины Fyne; nil - отключить.
func (t *Terminal) SetOnFocus(fn func()) {
	if fn == nil {
		t.onFocus.Store(nil)
		return
	}
	t.onFocus.Store(&fn)
}

// WorkingDirectory возвращает рабочий каталог, сообщённый программой
// через OSC 7 (file://host/path); "" - программа его не сообщала.
//
// Строка СЫРАЯ (как в движке vt): потребитель обязан проверить путь.
// Нужен для наследования логического каталога (симлинки, ~) новым
// листом - /proc/<pid>/cwd отдаёт физический путь.
func (t *Terminal) WorkingDirectory() string {
	if t == nil || t.term == nil {
		return ""
	}
	return t.term.WorkingDirectory()
}

// ProcInfo возвращает сведения о foreground-процессе сеанса (SPEC U3
// п.7): имя программы и рабочий каталог для заголовка вкладки.
//
// Если сеанс не умеет этого (PipeSession, платформа без слоя) -
// proc.ErrUnsupportedPlatform.
func (t *Terminal) ProcInfo() (proc.Info, error) {
	t.mu.Lock()
	sess := t.sess
	t.mu.Unlock()
	if sess == nil {
		return proc.Info{}, proc.ErrUnsupportedPlatform
	}
	ps, ok := sess.(ProcessSession)
	if !ok {
		return proc.Info{}, proc.ErrUnsupportedPlatform
	}
	return ps.ProcInfo()
}

// Config возвращает действующую конфигурацию виджета.
func (t *Terminal) Config() Config { return t.cfg }

// ExactSize возвращает точный размер окна (в единицах Fyne) для сетки
// cols x rows - без полос фона справа и снизу (SPEC W11).
func (t *Terminal) ExactSize(cols, rows int) fyne.Size {
	if cols < 1 {
		cols = 1
	}
	if rows < 1 {
		rows = 1
	}
	return fyne.NewSize(
		float32(float64(cols)*t.cellW),
		float32(float64(rows)*t.cellH),
	)
}

// CellSize возвращает размер клетки в пикселях.
func (t *Terminal) CellSize() (w, h float64) { return t.cellW, t.cellH }

// GridSize возвращает текущий размер сетки в знаках.
func (t *Terminal) GridSize() (cols, rows int) { return t.cols, t.rows }

// SetTheme применяет новую цветовую тему.
func (t *Terminal) SetTheme(th vt.Theme) {
	t.cfg.Theme = th
	_ = t.cfg.Theme.Build()
	t.term.SetTheme(th)
	t.refresh()
}

// SetFontSize устанавливает РАЗМЕР шрифта size пунктов, сохраняя
// семейство, файл и межстрочный интервал (SPEC I10); масштаб (Zoom)
// сбрасывается в 1, как у ZoomIn/ZoomOut/ZoomReset.
//
// hint=false - не показывать плашку: глобальный масштаб приложения меняет
// шрифт ВО ВСЕХ вкладках и плитках, поэтому плашку показывает только
// активный лист, а остальные получают размер молча.
func (t *Terminal) SetFontSize(size float64, hint bool) error {
	if size < MinFontSize {
		size = MinFontSize
	}
	if size > MaxFontSize {
		size = MaxFontSize
	}
	cfg := t.baseFont
	cfg.Size, cfg.Zoom = normalizeFont(FontConfig{Size: size, Zoom: 1})
	t.mu.Lock()
	t.suppressHint = !hint
	t.mu.Unlock()
	err := t.applyFont(cfg)
	t.mu.Lock()
	t.suppressHint = false
	t.mu.Unlock()
	return err
}

// SetFont меняет шрифт терминала (размер, семейство, файл).
//
// При изменении размера шрифта показывается плашка с новым размером
// (SPEC W10).
func (t *Terminal) SetFont(cfg FontConfig) error {
	cfg.Size, cfg.Zoom = normalizeFont(cfg)
	t.baseFont = cfg
	return t.applyFont(cfg)
}

// applyFont применяет шрифт, не меняя базовый размер (используется
// масштабом: ZoomReset должен возвращать исходный размер).
func (t *Terminal) applyFont(cfg FontConfig) error {
	cfg.Size, cfg.Zoom = normalizeFont(cfg)
	oldSize := t.cfg.Font.Size * t.cfg.Font.Zoom
	newSize := cfg.Size * cfg.Zoom
	fonts, err := loadFontSet(cfg, t.scale)
	if err != nil {
		return err
	}
	t.cfg.Font = cfg
	t.fonts = fonts
	t.fontGen++
	t.applyFontMetrics(fonts)
	t.resizeToPixels(int(t.Size().Width), int(t.Size().Height))
	if math.Abs(newSize-oldSize) > 0.001 && !t.suppressHint {
		if t.log != nil {
			t.log.Debug("terminal font changed", "from_pt", oldSize,
				"to_pt", newSize, "family", cfg.Family, "file", cfg.File)
		}
		t.showFontHint(newSize)
	}
	t.refresh()
	return nil
}

// applyFontMetrics пересчитывает логические и пиксельные метрики клетки
// по загруженному набору шрифтов и текущему масштабу экрана.
func (t *Terminal) applyFontMetrics(fonts *fontSet) {
	scale := t.scale
	if scale <= 0 {
		scale = 1
	}
	if t.cfg.FontHintDelay >= 0 && fonts != nil {
		// Размер шрифта изменился - показать плашку (SPEC W10).
	}
	t.pxCellW, t.pxCellH, t.ascent = fonts.cellW, fonts.cellH, fonts.ascent
	t.cellW = fonts.cellW / scale
	t.cellH = fonts.cellH / scale
	if t.term != nil {
		t.term.SetCellSize(int(math.Round(t.pxCellW)), int(math.Round(t.pxCellH)))
	}
}

// syncScale подстраивает шрифты под масштаб экрана (device pixel ratio).
//
// Авторитетный источник - масштаб полотна (Canvas.Scale()): именно этим
// коэффициентом painter Fyne переводит логические единицы в пиксели растра
// (scale.ToScreenCoordinate). Settings().Scale() в режиме auto возвращает 0,
// а на экранах, где Fyne выбрал масштаб != 1 (например 1.4 при DPI монитора
// выше baseline 120), шрифты грузились в 1/scale от нужного: кадр покрывал
// лишь часть окна, и программа (mc, vim) рисовала в левом верхнем углу, а
// правый и нижний край окна оставались пустыми (баг 0007). Сетка считается
// в единицах Fyne, отрисовка - в пикселях.
func (t *Terminal) syncScale(deviceW int) {
	scale := canvasScaleOf(t)
	if scale <= 0 {
		scale = scaleFromSizes(deviceW, int(t.Size().Width))
	}
	if scale <= 0 {
		scale = settingsScale()
	}
	if scale <= 0 {
		scale = 1
	}
	t.applyScale(scale)
}

// canvasScaleOf возвращает масштаб полотна, на котором нарисован виджет
// (0 - полотно неизвестно). Переменная, чтобы тесты могли задать масштаб
// (в тестовом драйвере Fyne полотно всегда с масштабом 1).
var canvasScaleOf = func(t *Terminal) float64 {
	app := fyne.CurrentApp()
	if app == nil {
		return 0
	}
	d := app.Driver()
	if d == nil {
		return 0
	}
	c := d.CanvasForObject(t)
	if c == nil {
		return 0
	}
	return float64(c.Scale())
}

// settingsScale возвращает масштаб из настроек Fyne (0 - auto).
func settingsScale() float64 {
	app := fyne.CurrentApp()
	if app == nil {
		return 0
	}
	st := app.Settings()
	if st == nil {
		return 0
	}
	return float64(st.Scale())
}

// scaleFromSizes выводит масштаб отрисовки из пиксельного размера растра и
// логического размера виджета (0 - размеры неизвестны). Округление до 0.1 -
// как в самом Fyne (calculateScale).
func scaleFromSizes(device, logical int) float64 {
	if device <= 0 || logical <= 0 {
		return 0
	}
	return math.Round(float64(device)/float64(logical)*10) / 10
}

// applyScale применяет масштаб экрана: перезагружает шрифты в пиксельном
// размере и пересчитывает метрики клетки. Повторный вызов с тем же
// масштабом ничего не делает.
func (t *Terminal) applyScale(scale float64) {
	if scale <= 0 {
		scale = 1
	}
	if math.Abs(scale-t.scale) < 0.01 {
		return
	}
	fonts, err := loadFontSet(t.cfg.Font, scale)
	if err != nil {
		return
	}
	t.scale = scale
	t.fonts = fonts
	t.fontGen++
	t.applyFontMetrics(fonts)
	// Сетка в ЗНАКАХ не зависит от масштаба (логическая клетка та же):
	// пересчитываем её сразу, а не оставляем 0x0 до следующего Layout.
	// Иначе после смены DPI (монитор с другим масштабом) виджет до
	// перерисовки рапортовал сетку 0x0, подгонка окна видела 0x0, а
	// решение «менять ли размер pty» принималось бы по мусору.
	if w, h := t.Size().Width, t.Size().Height; w > 0 && h > 0 {
		t.cols = maxInt(1, int(float64(w)/t.cellW))
		t.rows = maxInt(1, int(float64(h)/t.cellH))
	}
}

// SetPixelScale задаёт масштаб экрана вручную (device pixel ratio).
//
// По умолчанию масштаб берётся из настроек Fyne; метод нужен
// платформенным слоям и тестам.
func (t *Terminal) SetPixelScale(scale float64) { t.applyScale(scale) }

// SetMinGrid задаёт минимальный размер виджета в знаках.
//
// По умолчанию минимум равен сетке на момент создания виджета - так окно
// не «прыгает» на минимальный размер до того, как ему задали настоящий
// (баг 0001). Приложение может разрешить уменьшать окно до 1x1, вызвав
// SetMinGrid(1, 1) после того, как окно получило размер.
func (t *Terminal) SetMinGrid(cols, rows int) {
	if cols < 1 {
		cols = 1
	}
	if rows < 1 {
		rows = 1
	}
	t.mu.Lock()
	t.minCols, t.minRows = cols, rows
	t.mu.Unlock()
	t.refresh()
}

// normalizeFont приводит настройки шрифта к допустимым значениям.
func normalizeFont(cfg FontConfig) (size, zoom float64) {
	size, zoom = cfg.Size, cfg.Zoom
	if size <= 0 {
		size = 13
	}
	if zoom <= 0 {
		zoom = 1
	}
	return size, zoom
}

// SetCopyOnSelect включает/выключает копирование выделения в X11 PRIMARY
// при отпускании мыши (SPEC I5).
func (t *Terminal) SetCopyOnSelect(on bool) {
	t.mu.Lock()
	t.cfg.CopyOnSelect = on
	t.mu.Unlock()
}

// SetCopyOnSelectTarget задаёт режим copy-on-select: off|primary|clipboard|
// both ("" - legacy CopyOnSelect). Применяется на ходу из настроек.
func (t *Terminal) SetCopyOnSelectTarget(target string) {
	t.mu.Lock()
	t.cfg.CopyOnSelectTarget = target
	t.mu.Unlock()
}

// SetMouseReporting разрешает/запрещает программам включать отчёт мыши
// (SPEC I7).
func (t *Terminal) SetMouseReporting(on bool) {
	t.mu.Lock()
	t.cfg.MouseReporting = on
	t.mu.Unlock()
}

// SetFocusOnPointer задаёт фокус плитки от действия указателя: нажатие ЛКМ
// и колесо делают её активной (SPEC U4). false - фокус ставит только клик
// (tmux/Terminator). Применяется на ходу из настроек.
func (t *Terminal) SetFocusOnPointer(on bool) {
	t.mu.Lock()
	t.cfg.FocusOnPointer = on
	t.mu.Unlock()
}

// SetDragToWheel включает/выключает преобразование вертикальной протяжки
// в колесо 64/65 при захваченной программой мыши (SPEC I14).
func (t *Terminal) SetDragToWheel(on bool) {
	t.mu.Lock()
	t.cfg.DragToWheel = on
	t.mu.Unlock()
}

// SetAlternateScroll включает/выключает alternate scroll: колесо в
// alternate screen без отчёта мыши отправляет стрелки ↑/↓ (SPEC I7).
func (t *Terminal) SetAlternateScroll(on bool) {
	t.mu.Lock()
	t.cfg.AlternateScrollOff = !on
	t.mu.Unlock()
}

// SetResizeIndicator включает/выключает плашку с размером окна и шрифта
// (SPEC W9/W10).
func (t *Terminal) SetResizeIndicator(on bool) {
	t.mu.Lock()
	t.cfg.ResizeIndicator = on
	t.mu.Unlock()
	t.refresh()
}

// SetOpacity задаёт псевдопрозрачность фона (1.0 - непрозрачный, 0 -
// полностью прозрачный).
func (t *Terminal) SetOpacity(v float64) {
	t.mu.Lock()
	t.cfg.Opacity = clampOpacity(v)
	t.cfg.OpacitySet = true
	t.mu.Unlock()
	t.refresh()
}

// SetWallpaper задаёт подложку псевдопрозрачности (nil - отключить).
//
// Картинка масштабируется «заполнить окно» (WallpaperFill): так ведёт
// себя произвольный файл, не связанный с фоном рабочего стола.
func (t *Terminal) SetWallpaper(img image.Image, blur int) {
	t.SetWallpaperMode(img, WallpaperFill, DesktopZoomed, blur)
}

// PrewarmWallpaper заранее готовит подложку (масштаб/размытие/раскладку)
// в фоновой горутине.
//
// При opacity >= 1 кадр подложку не рисует вообще (`paintBackground`
// выходит раньше), поэтому кэши `wallWin`/`wallDesk` не заполняются, и
// ПЕРВОЕ включение прозрачности платит подготовку целиком: на ARMv7 это
// сотни миллисекунд (масштаб/размытие обоев, 0162 §5.5). Окно настроек
// вызывает прогрев при открытии: пока пользователь идёт к шкале
// прозрачности, фон уже готов, и включение прозрачности стоит только
// заливку/перерисовку строк.
//
// Работа идёт в горутине; кадр может посчитать то же самое параллельно
// (результат одинаковый), оба пишут кэш под wallMu. Прогрев ничего не
// рисует и на видимый кадр не влияет.
func (t *Terminal) PrewarmWallpaper() {
	if t == nil {
		return
	}
	t.wallMu.Lock()
	has := t.wallSrc != nil
	mode := t.wallMode
	t.wallMu.Unlock()
	if !has {
		return
	}
	t.mu.Lock()
	w, h := t.pxWidth, t.pxHeight
	t.mu.Unlock()
	if w <= 0 || h <= 0 {
		return
	}
	go func() {
		if mode == WallpaperFill {
			t.windowBackdrop(w, h)
			return
		}
		if desk, _ := t.screenBackdrop(); desk == nil {
			// Положение окна ещё неизвестно - как и в кадре, остаётся
			// масштабирование по окну.
			t.windowBackdrop(w, h)
		}
	}()
}

// SetWallpaperDarken задаёт затемнение подложки (0..1) на ходу.
//
// Кэш подготовленного фона сбрасывается: иначе затемнение применялось бы
// только после перезапуска (баг 0146).
func (t *Terminal) SetWallpaperDarken(v float64) {
	if v < 0 {
		v = 0
	}
	if v > 1 {
		v = 1
	}
	t.mu.Lock()
	changed := t.cfg.WallpaperDarken != v
	t.cfg.WallpaperDarken = v
	t.mu.Unlock()
	if !changed {
		return
	}
	t.invalidateWallpaper()
	t.refresh()
}

// invalidateWallpaper сбрасывает кэш подготовленного фона (экран/окно):
// после смены картинки, стиля, размытия или затемнения его нужно
// перестроить.
func (t *Terminal) invalidateWallpaper() {
	t.wallMu.Lock()
	t.wallWin, t.wallDesk = nil, nil
	t.wallKey = wallpaperKey{}
	t.wallComp, t.wallCompKey = nil, bgStamp{}
	t.wallMu.Unlock()
}

// SetWallpaperMode задаёт подложку, способ её раскладки и стиль обоев.
//
// WallpaperDesktop раскладывает картинку по экрану согласно style и
// показывает в окне ту её часть, которая под окном: псевдопрозрачность
// выглядит как «дырка» в рабочем столе, а не как ужатый wallpaper внутри
// терминала. Требуется источник положения окна (Config.WindowRect); без
// него остаётся прежнее поведение - масштабирование по окну.
func (t *Terminal) SetWallpaperMode(img image.Image, mode WallpaperMode,
	style DesktopStyle, blur int) {
	// Конфигурация виджета повторяет действующее состояние (Config()
	// используется окном настроек и тестами).
	t.mu.Lock()
	t.cfg.WallpaperBlur = blur
	if img != nil {
		t.cfg.Wallpaper = img
	} else {
		t.cfg.Wallpaper = nil
	}
	t.cfg.WallpaperMode = mode
	t.cfg.WallpaperStyle = style
	t.mu.Unlock()
	t.wallMu.Lock()
	t.wallSrc, t.wallBlur = img, blur
	t.wallStyle = style
	t.wallMode = mode
	if img == nil {
		t.wallMode = WallpaperNone
	}
	t.wallWin, t.wallDesk = nil, nil
	t.wallKey = wallpaperKey{}
	needRect := t.wallMode == WallpaperDesktop || t.wallMode == WallpaperPixels
	t.wallMu.Unlock()
	if needRect {
		t.startRectPoll()
	}
	t.refresh()
}

// HasWallpaper сообщает, задана ли подложка псевдопрозрачности.
func (t *Terminal) HasWallpaper() bool { return t.hasWallpaper() }

// hasWallpaper сообщает, задана ли подложка.
func (t *Terminal) hasWallpaper() bool {
	t.wallMu.Lock()
	defer t.wallMu.Unlock()
	return t.wallSrc != nil
}

// wallpaperKey - ключ кэша фона экрана: при смене картинки, стиля,
// размытия или размера экрана фон перестраивается.
type wallpaperKey struct {
	src    image.Image
	style  DesktopStyle
	blur   int
	screen image.Rectangle
	pixels bool
}

// bgStamp - входные данные готового фона кадра (кэш wallComp). Всё, что
// влияет на пиксели фона, обязано быть в этом ключе, иначе кадр остался
// бы со старой подложкой.
type bgStamp struct {
	w, h   int
	base   color.RGBA      // цвет темы (непокрытые места)
	alpha  uint8           // альфа полупрозрачной заливки темы (0 - нет)
	src    image.Image     // подложка (nil - нет)
	mode   WallpaperMode   // способ раскладки
	style  DesktopStyle    // стиль обоев
	blur   int             // радиус размытия
	darken float64         // затемнение
	screen image.Rectangle // прямоугольник экрана
	crop   image.Rectangle // видимая часть (окно/виджет) в пикселях экрана
	known  bool            // положение окна известно
}

// screenBackdrop готовит (или берёт из кэша) фон экрана в натуральных
// пикселях: обои, разложенные по экрану, с размытием и затемнением.
//
// Возвращает nil, если подложки нет или неизвестен экран.
func (t *Terminal) screenBackdrop() (*image.RGBA, image.Rectangle) {
	t.wallMu.Lock()
	src, style, blur := t.wallSrc, t.wallStyle, t.wallBlur
	pixels := t.wallMode == WallpaperPixels
	screen, known := t.screenRec, t.rectKnown
	desk, key := t.wallDesk, t.wallKey
	t.wallMu.Unlock()
	if src == nil || !known {
		return nil, image.Rectangle{}
	}
	want := wallpaperKey{src: src, style: style, blur: blur,
		screen: screen, pixels: pixels}
	if desk != nil && key == want {
		return desk, screen
	}
	var img *image.RGBA
	if pixels {
		// Снимок экрана уже в его пикселях: только копия под общий тип.
		img = toRGBA(src)
	} else {
		img = desktopImage(src, screen, style)
	}
	if blur > 0 {
		img = boxBlur(img, blur)
	}
	t.applyDarken(img)
	t.wallMu.Lock()
	t.wallDesk, t.wallKey = img, want
	t.wallMu.Unlock()
	return img, screen
}

// applyDarken затемняет фон (затемнение считается один раз вместе с
// подготовкой фона, а не в каждом кадре).
func (t *Terminal) applyDarken(img *image.RGBA) {
	if img == nil {
		return
	}
	// Значение читается под замком: SetWallpaperDarken меняет его на
	// ходу из окна настроек (баг 0146), кадр рисуется в другой горутине.
	t.mu.Lock()
	darken := t.cfg.WallpaperDarken
	t.mu.Unlock()
	if darken <= 0 {
		return
	}
	overlay := color.RGBA{A: uint8(darken * 255)}
	draw.Draw(img, img.Bounds(), &image.Uniform{overlay}, image.Point{}, draw.Over)
}

// windowBackdrop готовит (или берёт из кэша) картинку под размер окна
// w×h для режима WallpaperFill.
func (t *Terminal) windowBackdrop(w, h int) *image.RGBA {
	t.wallMu.Lock()
	src, blur := t.wallSrc, t.wallBlur
	img, size := t.wallWin, t.wallWinSz
	t.wallMu.Unlock()
	if src == nil || w <= 0 || h <= 0 {
		return nil
	}
	if img != nil && size == [2]int{w, h} {
		return img
	}
	img = scaleCover(src, w, h)
	if blur > 0 {
		img = boxBlur(img, blur)
	}
	t.applyDarken(img)
	t.wallMu.Lock()
	t.wallWin, t.wallWinSz = img, [2]int{w, h}
	t.wallMu.Unlock()
	return img
}

// wallpaperWindow возвращает положение окна на экране (пиксели экрана).
func (t *Terminal) wallpaperWindow() (screen, win image.Rectangle, ok bool) {
	t.wallMu.Lock()
	defer t.wallMu.Unlock()
	return t.screenRec, t.winRect, t.rectKnown
}

// needsWindowRect сообщает, нужен ли опрос положения окна.
func (t *Terminal) needsWindowRect() bool {
	t.wallMu.Lock()
	defer t.wallMu.Unlock()
	return t.wallSrc != nil &&
		(t.wallMode == WallpaperDesktop || t.wallMode == WallpaperPixels)
}

// startRectPoll запускает фоновый опрос положения окна (один раз).
//
// Fyne v2.8 не сообщает о перемещении окна, поэтому положение
// перечитывается по таймеру: перемещение окна сдвигает подложку не
// позже чем через windowRectPoll.
func (t *Terminal) startRectPoll() {
	if t.cfg.WindowRect == nil {
		return
	}
	t.wallMu.Lock()
	run := t.rectRun
	t.rectRun = true
	t.wallMu.Unlock()
	if !run {
		go t.rectLoop()
	}
}

// windowRectPoll - период опроса положения окна.
const windowRectPoll = 250 * time.Millisecond

// rectLoop перечитывает положение окна, пока оно нужно подложке.
func (t *Terminal) rectLoop() {
	ticker := time.NewTicker(windowRectPoll)
	defer ticker.Stop()
	for range ticker.C {
		t.mu.Lock()
		closed := t.closed
		t.mu.Unlock()
		if closed || !t.needsWindowRect() {
			t.wallMu.Lock()
			t.rectRun = false
			t.wallMu.Unlock()
			return
		}
		t.updateWindowRect()
	}
}

// ensureWindowRect делает первый запрос положения окна.
//
// Виджет создаётся ДО окна Fyne, поэтому при старте окна ещё нет; запрос
// повторяется в каждом кадре, пока окно не найдётся, - так первый же
// кадр с подложкой уже выровнен по фону.
func (t *Terminal) ensureWindowRect() {
	if t.cfg.WindowRect == nil || !t.needsWindowRect() {
		return
	}
	if _, _, ok := t.wallpaperWindow(); ok {
		return
	}
	t.updateWindowRect()
}

// updateWindowRect перечитывает положение окна и просит перерисовку,
// если оно изменилось.
func (t *Terminal) updateWindowRect() {
	if t.cfg.WindowRect == nil {
		return
	}
	screen, win, err := t.cfg.WindowRect()
	if err != nil || screen.Empty() || win.Empty() {
		t.mu.Lock()
		painted := t.painted
		t.mu.Unlock()
		t.wallMu.Lock()
		same := t.rectKnown
		// До первого кадра окно Fyne могло ещё не появиться: это не
		// повод предупреждать пользователя.
		warn := painted && !t.rectWarn
		t.rectKnown = false
		if painted {
			t.rectWarn = true
		}
		t.wallMu.Unlock()
		if warn {
			t.warnRect(err)
		}
		if same {
			t.refresh()
		}
		return
	}
	t.wallMu.Lock()
	if t.rectKnown && t.screenRec == screen && t.winRect == win {
		t.wallMu.Unlock()
		return
	}
	t.screenRec, t.winRect, t.rectKnown = screen, win, true
	t.wallMu.Unlock()
	t.refresh()
}

// warnRect один раз сообщает, что положение окна недоступно.
func (t *Terminal) warnRect(err error) {
	if t.log == nil {
		return
	}
	t.log.Warn("window position unavailable, wallpaper is centered",
		"err", err)
}

// SetTitleHook задаёт единственный подменяемый обработчик заголовка
// (nil - снять). Контейнеры вкладок/плиток используют его вместо
// оборачивания cb.Title, чтобы переключения режимов не копили замыкания
// (аудит AUD-2-51).
func (t *Terminal) SetTitleHook(fn func(string)) {
	t.mu.Lock()
	t.titleHook = fn
	t.mu.Unlock()
}

// enqueueReply ставит ответ терминала в ограниченную неблокирующую
// очередь: горутина чтения PTY не должна блокироваться на записи в pty,
// иначе буфер ядра заполняется и эмулятор встаёт (аудит AUD-2-04).
func (t *Terminal) enqueueReply(b []byte) {
	if len(b) == 0 {
		return
	}
	t.replyMu.Lock()
	if t.replyBytes+len(b) > maxSessionReplyBytes {
		t.replyMu.Unlock()
		return
	}
	cp := append([]byte(nil), b...)
	t.replyQueue = append(t.replyQueue, cp)
	t.replyBytes += len(cp)
	start := !t.replyRunning
	t.replyRunning = true
	t.replyMu.Unlock()
	if start {
		go t.replyLoop()
	}
}

// replyLoop отправляет накопленные ответы в сеанс последовательно.
func (t *Terminal) replyLoop() {
	for {
		t.replyMu.Lock()
		if len(t.replyQueue) == 0 {
			t.replyRunning = false
			t.replyMu.Unlock()
			return
		}
		b := t.replyQueue[0]
		t.replyQueue = t.replyQueue[1:]
		t.replyBytes -= len(b)
		t.replyMu.Unlock()
		t.mu.Lock()
		sess := t.sess
		t.mu.Unlock()
		if sess != nil {
			_, _ = sess.Write(b)
		}
	}
}

// Write отправляет данные в программу (как если бы их ввёл пользователь).
func (t *Terminal) Write(p []byte) (int, error) {
	if t.sess == nil {
		return 0, ErrNoSession
	}
	t.releaseToBottom()
	return t.sess.Write(p)
}

// WriteString - удобная обёртка над Write.
func (t *Terminal) WriteString(s string) (int, error) { return t.Write([]byte(s)) }

// CopySelection копирует выделение в CLIPBOARD и (на Linux) в PRIMARY.
func (t *Terminal) CopySelection() bool {
	text := t.SelectionText()
	if text == "" {
		return false
	}
	setClipboard(text)
	setPrimary(text)
	return true
}

// Paste вставляет содержимое CLIPBOARD в программу. Если программа
// включила bracketed paste (режим 2004), текст оборачивается в
// ESC[200~ .. ESC[201~, чтобы редакторы не воспринимали его как команды.
func (t *Terminal) Paste() bool { return t.PasteOutcome() == PasteInserted }

// PasteOutcome - исход попытки вставки из CLIPBOARD (аудит AUD-2-07):
// пустой буфер, вставлено или отложено/заблокировано (диалог).
type PasteOutcome int

const (
	// PasteEmpty - буфер пуст (Ctrl+V можно отправить программе).
	PasteEmpty PasteOutcome = iota
	// PasteInserted - текст вставлен (или уже обработан pasteRaw).
	PasteInserted
	// PastePending - открыт диалог/вставка заблокирована/сеанса нет.
	PastePending
)

// PasteOutcome вставляет CLIPBOARD и различает пустой буфер и
// отложенную/заблокированную вставку (аудит AUD-2-07).
func (t *Terminal) PasteOutcome() PasteOutcome {
	text := getClipboard()
	if text == "" {
		return PasteEmpty
	}
	if t.sess == nil {
		return PastePending
	}
	if t.cfg.PasteConfirm != nil {
		if risks := PasteRisks(text); len(risks) > 0 &&
			!t.cfg.PasteConfirm(text, risks) {
			return PastePending
		}
	}
	if t.pasteRaw(text) {
		return PasteInserted
	}
	return PastePending
}

// SetBellMode задаёт поведение при BEL (SPEC T13); применяется на ходу
// из окна настроек.
func (t *Terminal) SetBellMode(mode BellMode) {
	t.mu.Lock()
	t.cfg.BellMode = mode
	t.mu.Unlock()
}

// SetBackspace задаёт код клавиши Backspace (0x7f - xterm, 0x08 - VT100);
// применяется на ходу (SPEC U2 «Совместимость»).
func (t *Terminal) SetBackspace(code byte) {
	t.mu.Lock()
	t.cfg.Backspace = code
	t.mu.Unlock()
}

// SetOSC52Policy задаёт политику OSC 52 (deny|ask|allow, SPEC S3);
// применяется на ходу. Пустое/неизвестное значение - deny.
func (t *Terminal) SetOSC52Policy(policy string) {
	switch policy {
	case "allow", "ask", "deny":
	default:
		policy = "deny"
	}
	t.mu.Lock()
	t.cfg.OSC52Policy = policy
	t.cfg.AllowOSC52 = policy == "allow" // совместимость
	t.mu.Unlock()
}

// SetGraphicsPolicy задаёт политику терминальной графики (SPEC IMG):
// all|off|sixel|iterm2|kitty или список через запятую; применяется на
// ходу. Неизвестное значение - ошибка, политика не меняется.
func (t *Terminal) SetGraphicsPolicy(policy string) error {
	mask, ok := vt.ParseGraphicsMask(policy)
	if !ok {
		return fmt.Errorf("%w: terminal.graphics: %q", ErrBadConfig, policy)
	}
	norm := vt.MaskString(mask)
	t.mu.Lock()
	t.cfg.Graphics = norm
	t.mu.Unlock()
	if t.term != nil {
		t.term.SetGraphics(mask)
	}
	t.refresh()
	return nil
}

// GraphicsPolicy возвращает текущую политику терминальной графики
// (SPEC IMG).
func (t *Terminal) GraphicsPolicy() string {
	t.mu.Lock()
	p := t.cfg.Graphics
	t.mu.Unlock()
	if mask, ok := vt.ParseGraphicsMask(p); ok {
		return vt.MaskString(mask)
	}
	return "all"
}

// SetAllowOSC52 разрешает или запрещает запись в буфер обмена через OSC 52
// (SPEC S3); применяется на ходу.
//
// Deprecated: используйте SetOSC52Policy.
func (t *Terminal) SetAllowOSC52(on bool) {
	t.mu.Lock()
	t.cfg.AllowOSC52 = on
	if on {
		t.cfg.OSC52Policy = "allow"
	} else {
		t.cfg.OSC52Policy = "deny"
	}
	t.mu.Unlock()
}

// allowOSC52 сообщает, разрешена ли запись в буфер обмена через OSC 52
// (настройка может измениться на ходу).
func (t *Terminal) allowOSC52() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.cfg.AllowOSC52
}

// SetBracketedPaste включает или выключает оборачивание вставки в
// ESC[200~..201~ (SPEC U2, «Совместимость»): некоторые программы плохо
// переносят bracketed paste, и его можно отключить настройкой.
func (t *Terminal) SetBracketedPaste(on bool) {
	t.mu.Lock()
	t.cfg.BracketedPasteOff = !on
	t.mu.Unlock()
}

// primaryText читает PRIMARY; переменная, чтобы тесты не зависели от
// реального содержимого PRIMARY в окружении разработчика.
var primaryText = getPrimary

// pastePrimary вставляет PRIMARY средней кнопкой мыши (SPEC I6).
//
// PRIMARY - соглашение X11: выделенный левой кнопкой текст лежит отдельным
// буфером, и средняя кнопка вставляет именно его (xterm, vte,
// gnome-terminal). На Windows/macOS PRIMARY нет - там средняя кнопка
// вставляет обычный буфер обмена (как Windows Terminal).
//
// Если PRIMARY прочитать не удалось (нет X11 и внешних утилит, владелец
// не отвечает), используется буфер обмена: пустая вставка была бы хуже.
func (t *Terminal) pastePrimary() bool {
	text := primaryText()
	if text == "" {
		text = getClipboard()
	}
	if text == "" {
		return false
	}
	return t.pasteText(text)
}

// pasteText вставляет произвольный текст с учётом bracketed paste.
//
// SPEC U8: если задан PasteConfirm и текст похож на команды (PasteRisks),
// сначала спрашиваем приложение; отказ - ничего не вставляем.
func (t *Terminal) pasteText(text string) bool {
	if text == "" || t.sess == nil {
		return false
	}
	if t.cfg.PasteConfirm != nil {
		if risks := PasteRisks(text); len(risks) > 0 &&
			!t.cfg.PasteConfirm(text, risks) {
			return false
		}
	}
	return t.pasteRaw(text)
}

// PasteConfirmed вставляет текст после подтверждения пользователем
// (SPEC U8): проверка безопасности уже пройдена, диалог не повторяется.
func (t *Terminal) PasteConfirmed(text string) bool {
	return t.pasteRaw(text)
}

// pasteRaw вставляет текст без проверки безопасности.
func (t *Terminal) pasteRaw(text string) bool {
	if text == "" || t.sess == nil {
		return false
	}
	t.releaseToBottom()
	t.mu.Lock()
	pasteOff := t.cfg.BracketedPasteOff
	t.mu.Unlock()
	if t.term.Modes().BracketedPaste && !pasteOff {
		// Текст не должен досрочно закрывать bracketed paste (аудит
		// AUD-2-05/-08): убираем ESC, C1 CSI (0x9b) и UTF-8 U+009B
		// целиком - тогда вложенные маркеры не собираются заново.
		safe := stripBracketedControls(text)
		_, _ = t.sess.Write([]byte("\x1b[200~" + safe + "\x1b[201~"))
		return true
	}
	_, _ = t.sess.Write([]byte(text))
	return true
}

// stripBracketedControls удаляет завершители bracketed paste (ESC[201~,
// 8-битный CSI 9b201~ и UTF-8 U+009B + 201~) в цикле до неподвижной
// точки: вложенные последовательности не собирают маркер заново
// (аудит AUD-2-05/-08).
func stripBracketedControls(text string) string {
	for {
		prev := text
		text = strings.ReplaceAll(text, "\x1b[201~", "")
		text = strings.ReplaceAll(text, "\x9b201~", "")
		text = strings.ReplaceAll(text, "\xc2\x9b201~", "")
		if text == prev {
			return text
		}
	}
}

// SelectionText возвращает выделенный текст ("" если выделения нет).
// Хвостовые пробелы строк отбрасываются, строки разделяются "\n".
func (t *Terminal) SelectionText() string {
	start, end := t.selectionRange()
	if start < 0 {
		return ""
	}
	if t.sel.grain == grainBlock {
		return t.blockSelectionText()
	}
	cols, _ := t.term.Size()
	histLen := t.term.ScrollbackLen()
	total := histLen + t.rows

	var b strings.Builder
	for pos := start; pos <= end; pos++ {
		line := pos / cols
		col := pos % cols
		if col == 0 && pos != start && b.Len() > 0 {
			trimTrailingSpaces(&b)
			b.WriteByte('\n')
		}
		if line >= total {
			break
		}
		var cell vt.Cell
		if line < histLen {
			cell, _ = t.term.HistoryCell(col, line)
		} else {
			cell = t.term.Cell(col, line-histLen)
		}
		if cell.R == 0 {
			b.WriteByte(' ')
			continue
		}
		b.WriteRune(cell.R)
	}
	trimTrailingSpaces(&b)
	// Хвостовые пустые строки (пустая часть экрана) не нужны.
	return strings.TrimRight(b.String(), "\n")
}

// trimTrailingSpaces удаляет пробелы в конце буфера.
func trimTrailingSpaces(b *strings.Builder) {
	s := b.String()
	trimmed := strings.TrimRight(s, " ")
	if len(trimmed) != len(s) {
		b.Reset()
		b.WriteString(trimmed)
	}
}

// SelectAll выделяет весь экран и историю.
func (t *Terminal) SelectAll() {
	cols, _ := t.term.Size()
	total := t.term.ScrollbackLen() + t.rows
	t.sel = selection{active: true, start: 0,
		end: total*cols - 1}
	t.refresh()
}

// ClearSelection снимает выделение.
func (t *Terminal) ClearSelection() {
	t.sel = selection{}
	t.taps = 0
	t.lastTap = time.Time{}
	t.refresh()
}

// Clear очищает экран и историю (как Ctrl+Shift+K в терминалах).
func (t *Terminal) Clear() {
	_, _ = t.term.Write([]byte("\x1b[H\x1b[2J\x1b[3J"))
	t.releaseAnchor()
	t.scrollOff = 0
	t.refresh()
}

// ScrollBy прокручивает историю на lines строк (положительное - вверх).
func (t *Terminal) ScrollBy(lines int) {
	maxOff := t.term.ScrollbackLen()
	t.releaseAnchor()
	t.scrollOff = clampInt(t.scrollOff+lines, 0, maxOff)
	t.showScrollbar()
	t.refresh()
}

// ScrollTo прокручивает историю к позиции off (0 - «живой» экран).
func (t *Terminal) ScrollTo(off int) {
	t.releaseAnchor()
	t.scrollOff = clampInt(off, 0, t.term.ScrollbackLen())
	t.showScrollbar()
	t.refresh()
}

// ScrollOffset возвращает текущее смещение прокрутки в строках.
func (t *Terminal) ScrollOffset() int { return t.scrollOff }

// anchorBottom сдвигает вид в историю так, чтобы низ «живого» экрана
// остался у нижнего края при росте видимой области на delta строк.
// История заполняет добавленную высоту; если истории меньше — сколько
// есть. Возвращает новое смещение.
func (t *Terminal) anchorBottom(delta int) int {
	hist := t.term.ScrollbackLen()
	want := t.scrollOff + delta
	if want > hist {
		want = hist
	}
	if want < 0 {
		want = 0
	}
	t.bottomAnchor = want
	return want
}

// releaseAnchor снимает «прилипание» низа (любая ручная прокрутка).
func (t *Terminal) releaseAnchor() { t.bottomAnchor = 0 }

// releaseToBottom возвращает вид к «живому» низу после ввода (клавиша,
// вставка, запись в PTY). Если якорь активен (bottomAnchor > 0), низ
// прижимается к последней строке контента/курсора — иначе после первого же
// нажатия под приглашением снова появлялись пустые строки (баг 0117,
// замечание пользователя «при возврате фокуса пустые строки»). Без якоря —
// обычное смещение 0 (низ движка).
// inputScroll возвращает вид к низу при вводе, если включён
// «Scroll on keystroke» (по умолчанию; U-7б). Выключено - прокрутка
// остаётся там, где её оставил пользователь.
func (t *Terminal) inputScroll() {
	if t.cfg.ScrollOnKeystrokeOff {
		return
	}
	t.releaseToBottom()
}

func (t *Terminal) releaseToBottom() {
	if t.bottomAnchor > 0 {
		t.scrollOff = t.stickBottom()
		return
	}
	t.scrollOff = 0
}

// lastScreenRow возвращает последнюю видимую строку «живого» экрана:
// последнюю НЕПУСТУЮ строку или строку курсора (курсор может стоять на
// пустой строке — при вводе она станет видимой). -1 — экран пуст.
func (t *Terminal) lastScreenRow() int {
	cols, rows := t.term.Size()
	last := -1
	if _, cy, vis := t.term.Cursor(); vis && cy >= 0 && cy < rows {
		last = cy
	}
	for y := rows - 1; y > last; y-- {
		for x := 0; x < cols; x++ {
			c := t.term.Cell(x, y)
			if c.R != 0 || c.BG != 0 {
				last = y
				break
			}
		}
		if last == y {
			break
		}
	}
	return last
}

// stickBottom ставит последнюю видимую строку (контент/курсор) к нижнему
// краю вида, заполняя свободную высоту предысторией. Возвращает смещение.
func (t *Terminal) stickBottom() int {
	off := 0
	if last := t.lastScreenRow(); last >= 0 {
		off = t.rows - 1 - last
	}
	if off < 0 {
		off = 0
	}
	if hist := t.term.ScrollbackLen(); off > hist {
		off = hist
	}
	t.bottomAnchor = off
	return off
}

// pump читает вывод программы и отдаёт его движку.
func (t *Terminal) pump() {
	defer t.term.Flush()
	buf := make([]byte, 32*1024)
	for {
		n, err := t.sess.Read(buf)
		if n > 0 {
			_, _ = t.term.Write(buf[:n])
			if fn := t.onOutput.Load(); fn != nil {
				(*fn)()
			}
			// Scroll on output (U-7б): попросить ближайший кадр вернуться к
			// низу. scrollOff принадлежит UI-потоку: горутина вывода только
			// ставит атомарный флаг, а кадр (новый вывод всё равно планирует
			// перерисовку повреждением экрана) применяет его - без гонки с
			// чтением scrollOff из тестов/UI.
			if t.cfg.ScrollOnOutput {
				t.scrollBottomReq.Store(true)
			}
		}
		if err != nil {
			if err != io.EOF {
				_ = err // safe-go-scan:ignore D-022: ошибка io.EOF/завершение чтения until=2027-12-31
			}
			return
		}
	}
}

// scheduleRefresh просит перерисовать виджет, объединяя вызовы: пока
// кадр не отрисован, повторные запросы не ставятся в очередь.
//
// Перерисовка выполняется через fyne.Do (главная горутина Fyne) - это
// обязательное требование Fyne; свой мьютекс здесь не нужен и опасен
// (давал самодедлок из-под раскладки, баги 0004/0005).
func (t *Terminal) scheduleRefresh() { t.scheduleRefreshIn(t.cfg.FrameInterval) }

// planRepaint заказывает кадр после ПЕРВОГО кадра виджета, если вывод
// пришёл раньше (см. scheduleRefreshIn, баг 0026). Переменная, а не прямой
// вызов: в тестах она подменяется, чтобы проверить сам факт заявки без
// фонового кадра (тестовый драйвер выполняет fyne.Do в чужой горутине -
// см. noScheduledRefresh).
var planRepaint = func(t *Terminal) { t.scheduleRefresh() }

// scheduleRefreshNow — перерисовать НЕМЕДЛЕННО (ввод пользователя): ждать
// кадрового интервала здесь нельзя, иначе каждая нажатая клавиша отстаёт
// на этот интервал (жалоба: «символ появляется через вечность»).
func (t *Terminal) scheduleRefreshNow() { t.scheduleRefreshIn(0) }

func (t *Terminal) scheduleRefreshIn(frameDelay time.Duration) {
	// Без сеанса (тесты, виджет до StartPTY) перерисовывать нечего:
	// отложенный fyne.Do из фоновой горутины пересекался бы с
	// изменениями виджетов из главной горутины (-race в кэше Fyne).
	// После SetSession/рисования Refresh вызовет сам виджет.
	t.mu.Lock()
	noSession := t.sess == nil
	painted := t.painted
	t.mu.Unlock()
	// Тесты рисуют кадр только явно: отложенный кадр шёл бы из горутины
	// вывода, а не UI-потока (см. noScheduledRefresh).
	if noSession || t.noScheduledRefresh {
		return
	}
	// Виджет ещё не на полотне или первого кадра ещё не было: кадр заказать
	// некуда, но запрос нельзя и терять. Первый кадр будет ПОЛНЫМ, однако
	// собрать его могли уже до этого вывода - тогда изменения не попадут ни
	// в него, ни в следующие. Так новая вкладка оставалась без строки
	// приглашения: оболочка печатала его, пока шла сборка первого кадра, и
	// оно терялось навсегда (баг 0026). Считаем такие запросы (deferredReq):
	// кадр, собранный раньше них, отрисовщик повторит (paintStale).
	if scale := canvasScaleOf(t); scale <= 0 || !painted {
		t.deferredReq.Add(1)
		if debugOn() {
			debugf("refresh: кадр не заказан (scale=%v, painted=%v)", scale, painted)
		}
		return
	}
	if !t.pending.CompareAndSwap(false, true) {
		if debugOn() {
			debugf("refresh: пропуск (кадр уже в очереди)")
		}
		return
	}
	enq := time.Now()
	// Обновление ОБЯЗАТЕЛЬНО откладывается: scheduleRefresh вызывается из
	// раскладки (Resize держит refreshMu), а Refresh берёт тот же мьютекс.
	// Прямой вызов давал самодедлок (баг 0004).
	delay := frameDelay
	if delay < 0 {
		delay = 0
	}
	go func() {
		if delay > 0 {
			time.Sleep(delay)
		}
		fyne.Do(func() {
			t.pending.Store(false)
			t.refreshMu.Lock()
			start := time.Now()
			t.Refresh()
			spent := time.Since(start)
			t.refreshMu.Unlock()
			if debugOn() {
				debugf("refresh: от постановки %v", time.Since(enq))
				t.mu.Lock()
				li := t.lastInput
				t.mu.Unlock()
				since := time.Duration(0)
				if !li.IsZero() {
					since = time.Since(li)
				}
				debugf("paint: %v (delay %v, от последнего ввода %v)", spent, delay, since)
			}
		})
	}()
}

// startBlink запускает мигание курсора (одна горутина на виджет).
func (t *Terminal) startBlink() {
	t.blinkOnce.Do(func() { go t.blinkLoop() })
}

// SetCursorBlink включает или выключает мигание курсора (SPEC W4).
// При выключении курсор рисуется постоянно; перерисовка не нужна -
// кадр с постоянным курсором рисуется при любом blinkOn.
func (t *Terminal) SetCursorBlink(on bool) {
	t.mu.Lock()
	t.cfg.CursorBlink = on
	t.blinkOn = true
	t.mu.Unlock()
	if on {
		t.startBlink()
	}
	t.refresh()
}

// SetCursorStyle задаёт форму курсора (auto/block/negative/underline/bar,
// SPEC W4) и перерисовывает виджет.
func (t *Terminal) SetCursorStyle(style CursorStyle) {
	t.mu.Lock()
	t.cfg.CursorStyle = style
	t.mu.Unlock()
	t.refresh()
}

// CursorStyleSetting возвращает действующую форму курсора.
func (t *Terminal) CursorStyleSetting() CursorStyle {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.cfg.CursorStyle
}

// CursorBlinkEnabled сообщает, включено ли мигание курсора.
func (t *Terminal) CursorBlinkEnabled() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.cfg.CursorBlink
}

// blinkLoop мигает курсором, пока мигание включено и виджет жив.
func (t *Terminal) blinkLoop() {
	ticker := time.NewTicker(530 * time.Millisecond)
	defer ticker.Stop()
	for range ticker.C {
		t.mu.Lock()
		closed, on := t.closed, t.cfg.CursorBlink
		t.mu.Unlock()
		if closed {
			return
		}
		if !on {
			// Мигание выключили: курсор постоянный, горутина не нужна.
			t.mu.Lock()
			t.blinkOn = true
			t.mu.Unlock()
			t.refresh()
			return
		}
		fyne.Do(func() {
			if _, _, visible := t.term.Cursor(); !visible {
				return
			}
			t.mu.Lock()
			t.blinkOn = !t.blinkOn
			t.mu.Unlock()
			t.refresh()
		})
	}
}

// bell выполняет звонок согласно режиму (SPEC T13) с ограничением
// частоты: не чаще одного сигнала за bellInterval.
func (t *Terminal) bell() {
	t.mu.Lock()
	mode := t.cfg.BellMode
	if mode == BellOff {
		t.mu.Unlock()
		return
	}
	now := time.Now()
	if !t.bellAt.IsZero() && now.Sub(t.bellAt) < bellInterval {
		t.mu.Unlock()
		return
	}
	t.bellAt = now
	t.mu.Unlock()

	switch mode {
	case BellAudible, BellBoth:
		if !t.audibleBell() {
			// Платформенного слоя нет - не молчим совсем.
			if t.log != nil {
				t.log.Debug("audible bell unavailable, using visual bell")
			}
			t.flashBell()
			return
		}
	}
	if mode == BellVisual || mode == BellBoth {
		t.flashBell()
	}
}

// flashBell коротко подсвечивает фон по BEL (если сигнал не настроен).
func (t *Terminal) flashBell() {
	t.mu.Lock()
	t.flash = true
	t.mu.Unlock()
	t.refresh()
	time.AfterFunc(120*time.Millisecond, func() {
		t.mu.Lock()
		t.flash = false
		t.mu.Unlock()
		t.refresh()
	})
}

// flashState сообщает, активна ли подсветка от BEL (потокобезопасно).
func (t *Terminal) flashState() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.flash
}

// cursorVisible возвращает, нужно ли рисовать курсор в этом кадре.
func (t *Terminal) cursorVisible() bool {
	t.mu.Lock()
	on, blink, focused := t.cfg.CursorBlink, t.blinkOn, t.focused
	t.mu.Unlock()
	if !on {
		return true // мигание выключено: курсор постоянный (SPEC W4)
	}
	if !focused {
		return true // без фокуса курсор рисуем «полым»
	}
	return blink
}

// Resize реализует fyne.CanvasObject: сериализуется с перерисовкой,
// потому что Fyne кэширует рендерер при изменении размера.
func (t *Terminal) Resize(size fyne.Size) {
	t.refreshMu.Lock()
	t.BaseWidget.Resize(size)
	t.refreshMu.Unlock()
	// U-106: maximize/resize меняет и размер, и (у WM) положение окна.
	// Периодический опрос (windowRectPoll, 250 мс) в этот момент ещё
	// отдаёт СТАРЫЙ прямоугольник, и первый кадр после разворота рисует
	// подложку не на весь экран. Перечитываем сразу - кадр уже с верной
	// вырезкой; опрос остаётся для перемещений окна без resize.
	t.updateWindowRect()
}

// MinSize реализует fyne.Widget: минимальный размер - исходная сетка.
// Сериализуется с перерисовкой, т.к. Fyne кэширует рендерер.
func (t *Terminal) MinSize() fyne.Size {
	t.refreshMu.Lock()
	defer t.refreshMu.Unlock()
	return t.minSize()
}

// minSize возвращает минимальный размер виджета - исходную сетку
// (размер движка на момент создания виджета).
func (t *Terminal) minSize() fyne.Size {
	cols, rows := t.minCols, t.minRows
	if cols <= 0 {
		cols = 80
	}
	if rows <= 0 {
		rows = 24
	}
	return fyne.NewSize(float32(t.cellW*float64(cols)), float32(t.cellH*float64(rows)))
}

// resizeToPixels пересчитывает сетку под размер виджета и сообщает
// программе новый размер.
func (t *Terminal) resizeToPixels(w, h int) {
	if t.sizeHold.Load() {
		// Идёт перенос листа между контейнерами: размер применим один раз
		// после него (SetResizeSuspended(false)).
		return
	}
	if t.cellW <= 0 || t.cellH <= 0 || w <= 0 || h <= 0 {
		return
	}
	cols := maxInt(1, int(float64(w)/t.cellW))
	rows := maxInt(1, int(float64(h)/t.cellH))
	if debugOn() {
		debugf("resize: pixels=%dx%d cell=%.2fx%.2f grid=%dx%d (было %dx%d)",
			w, h, t.cellW, t.cellH, cols, rows, t.cols, t.rows)
	}
	// Сообщаем приложению о ЛЮБОМ изменении размера (не только сетки):
	// по серии таких событий оно подгоняет окно до целых клеток после
	// того, как пользователь отпустил край окна (SPEC W11).
	if cb := t.cfg.OnResize; cb != nil {
		cb()
	}
	if cols == t.cols && rows == t.rows {
		return
	}
	// Журнал - только при смене СЕТКИ: при перетаскивании края окна Layout
	// вызывается на каждый пиксель, и запись в журнал на каждое событие
	// заметно тормозила ресайз (баг 0016).
	if t.log != nil {
		t.log.Debug("terminal resize", "pixels_w", w, "pixels_h", h,
			"cols", cols, "rows", rows, "cell_w", t.cellW, "cell_h", t.cellH)
	}
	oldRows := t.rows
	oldLast := t.lastScreenRow()
	t.cols, t.rows = cols, rows
	if err := t.term.Resize(cols, rows); err != nil {
		return
	}
	// «Прилипание» низа (баг 0117/0118): если вид у нижней границы
	// живого экрана, при ЛЮБОМ изменении высоты последняя строка остаётся
	// у нижнего края:
	//   - область выросла (клавиатура свёрнута, клавиши ниже, шрифт
	//     мельче) — добавленная высота заполняется ПРЕДЫСТОРИЕЙ, а не
	//     пустыми строками под приглашением;
	//   - область уменьшилась (клавиатура показана/крупнее) — смещение
	//     уменьшается на столько же строк, иначе приглашение уезжало выше
	//     нижней границы (история оставалась прокрученной).
	// На alternate screen истории нет — не сдвигаем.
	if oldRows > 0 && rows != oldRows && t.scrollOff == t.bottomAnchor &&
		!t.term.Modes().AltScreen {
		if oldLast >= oldRows-1 || t.bottomAnchor > 0 {
			// Перед resize экран был ЗАПОЛНЕН (как после большого
			// вывода): держим низ живым — последняя строка у нижнего
			// края, свободная высота — из предыстории (баг 0117).
			t.scrollOff = t.stickBottom()
		} else {
			// Экран не был заполнен: обычный вид (низ там, где был).
			t.bottomAnchor = 0
		}
	}
	if t.sess != nil {
		if err := t.sess.Resize(cols, rows); err != nil && debugOn() {
			debugf("resize: session: %v", err)
		}
	}
	// Подложка (кэш фона экрана) от размера окна не зависит: вырезка
	// нужной части выполняется в кадре, пересчёта масштаба нет.
	// Плашка с размером (SPEC W9): только когда размер меняет ПОЛЬЗОВАТЕЛЬ
	// (окно/границы). При программных перестройках раскладки (перенос и
	// перестановка плиток) размер плитки по смыслу не меняется, и плашка
	// была побочным эффектом (баг 2026.11.20).
	if !t.hintHold.Load() {
		t.showResizeHint()
	}
	// Сообщаем приложению новый размер сетки (SPEC W11: подгонка окна).
	if cb := t.cfg.OnGridChange; cb != nil {
		cb(cols, rows)
	}
}

// LinkAt возвращает гиперссылку (OSC 8) клетки (x, y) экрана с учётом
// прокрутки: (0,0) - левый верхний видимый символ. Пусто - ссылки нет.
//
// История сохраняет только клетки (без ссылок), поэтому для строк
// прокрученной истории возвращается пустая строка.
func (t *Terminal) LinkAt(x, y int) string {
	if t.term == nil {
		return ""
	}
	if y < 0 || y >= t.rows {
		return ""
	}
	// Прокрученная история: ссылки не хранятся.
	if t.scrollOff > 0 && y < 0 {
		return ""
	}
	return t.term.LinkAt(x, y)
}

// cellAt возвращает клетку с учётом прокрутки в историю.
func (t *Terminal) cellAt(x, y int) vt.Cell {
	histLen := t.term.ScrollbackLen()
	line := histLen - t.scrollOff + y
	if line < 0 {
		return vt.Cell{}
	}
	if line < histLen {
		c, _ := t.term.HistoryCell(x, line)
		return c
	}
	return t.term.Cell(x, line-histLen)
}

// clampInt ограничивает значение отрезком.
func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// maxInt возвращает большее из двух значений.
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Ассерты интерфейсов Fyne: виджет должен их реализовывать.
var (
	_ fyne.Widget       = (*Terminal)(nil)
	_ fyne.Tabbable     = (*Terminal)(nil)
	_ fyne.Focusable    = (*Terminal)(nil)
	_ fyne.Shortcutable = (*Terminal)(nil)
	_ fyne.Scrollable   = (*Terminal)(nil)
	_ desktop.Keyable   = (*Terminal)(nil)
	_ desktop.Mouseable = (*Terminal)(nil)
	_ desktop.Hoverable = (*Terminal)(nil)
	_ desktop.Mouseable = (*Terminal)(nil)
	_ fyne.Tappable     = (*Terminal)(nil)
	_ fyne.Draggable    = (*Terminal)(nil)
)

// EOF: "widget.go"
