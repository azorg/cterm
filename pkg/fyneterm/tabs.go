// File: "tabs.go"

package fyneterm

import (
	"fmt"
	"image/color"
	"strings"
	"sync"
	"time"

	"github.com/azorg/cterm/pkg/tabtitle"
	"github.com/azorg/cterm/pkg/vt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
)

// TabBarPosition - положение панели вкладок.
type TabBarPosition int

// Положения панели вкладок.
const (
	// TabBarTop - панель сверху (по умолчанию).
	TabBarTop TabBarPosition = iota

	// TabBarBottom - панель снизу.
	TabBarBottom
)

// DefaultMinTabs - сколько вкладок должно быть, чтобы панель появилась.
//
// При одном сеансе панель НЕ занимает место в окне (SPEC U3): это
// отличие от терминалов, которые всегда показывают полосу вкладок.
const DefaultMinTabs = 2

// TabsConfig - параметры контейнера вкладок (SPEC U3).
type TabsConfig struct {
	// WidgetConfig собирает конфигурацию виджета для созданного движка.
	// Обязателен: контейнер не знает про темы, шрифты и хуки приложения.
	WidgetConfig func(term *vt.Terminal) Config

	// StartSession создаёт сеанс (pty) нужного размера. Обязателен.
	StartSession func(cols, rows int) (Session, error)

	// MinTabs - порог показа панели (0 - DefaultMinTabs).
	MinTabs int

	// BarPosition - где показывать панель (по умолчанию сверху).
	BarPosition TabBarPosition

	// Compact - компактный режим панели (SPEC U3 п.2): меньше высота
	// панели, отступы и иконки; заголовок обрезан сильнее. Кнопки
	// закрытия/«+»/«⋯» и КЕГЛЬ ПОДПИСИ остаются прежними (баг 0121/0122).
	Compact bool

	// LabelSize - кегль подписи на кнопке вкладки в единицах Fyne (px), уже
	// с учётом масштаба UI. 0 - из темы приложения.
	//
	// Приложение (cterm) передаёт сюда шрифт терминала в пересчёте
	// pt -> px, чтобы надпись на вкладке была примерно такой же, как текст
	// в терминале: иначе заголовки читаются заметно мельче вывода
	// (требование пользователя 2026.11.22, баг 0122).
	LabelSize float32

	// OnActiveChange вызывается после переключения вкладки (приложение
	// может обновить заголовок окна и состояние подгонки размера).
	OnActiveChange func(*Terminal)

	// OnEmpty вызывается, когда закрыта последняя вкладка: приложение
	// решает, закрывать ли окно.
	OnEmpty func()

	// TabMenu вызывается при правом клике по кнопке вкладки (SPEC U1
	// п.5): приложение показывает меню заголовка. Позиция - в координатах
	// кнопки. nil - меню нет.
	TabMenu func(*Terminal, fyne.PointEvent)

	// BarMenu вызывается тапом по кнопке «⋯» в режиме вкладок: приложение
	// показывает меню вкладок (новая/закрыть/экранная клавиатура).
	// Кнопка живёт НА ПАНЕЛИ вкладок, когда она видна (>MinTabs вкладок),
	// и «плавает» в правом верхнем углу рабочей области, когда панель
	// скрыта (одна вкладка) - иначе меню было бы недоступно. nil - нет
	// кнопки и меню.
	BarMenu func(*Terminal, fyne.PointEvent)

	// ConfirmClose спрашивает, можно ли закрывать вкладку, в которой ещё
	// работает процесс (SPEC U3 п.4). nil - закрывать без вопроса.
	//
	// Возврат false означает «пока нельзя»: приложение показывает диалог
	// и по подтверждению закрывает вкладку само (Tabs.CloseWidget) -
	// диалог Fyne асинхронный, ждать его в этом вызове нельзя.
	ConfirmClose func(*Terminal) bool

	// TouchTargets увеличивает нажимаемые области до TouchTarget: так
	// мобильный режим (--mobile) соблюдает SPEC-MOBILE M4.3/M10.4 -
	// кнопка «⋯» на планшете должна ловиться пальцем, а не мышью.
	TouchTargets bool

	// TitleMode - что писать на кнопке вкладки (SPEC U3 п.7):
	// tabtitle.Auto (и пустое значение) - OSC > программа > каталог >
	// номер, остальные режимы фиксируют ОДИН источник (ключ
	// tabs.title-mode). Правила и приоритет - пакет pkg/tabtitle.
	TitleMode tabtitle.Mode

	// TitleNumber - показывать номер вкладки в подписи («2 · htop»):
	// подсказка к навигации Super+1..9 и Ctrl+PageUp/Down (ключ
	// tabs.title-number). Приложение cterm включает номер по умолчанию
	// (SPEC U3, решение 16.18); хозяин виджета решает сам - нулевое
	// значение поля означает «без номера».
	TitleNumber bool
}

// tab - одна вкладка: свой движок, свой виджет и свой сеанс.
type tab struct {
	term   *vt.Terminal
	widget *Terminal
	sess   Session

	// Заголовок (SPEC U3 п.7). Источники, по убыванию важности:
	// manualTitle (переименование) > oscTitle (OSC 0/2) > procName
	// (имя foreground-процесса) > procDir (его рабочий каталог) >
	// defaultTitle («Tab N»). Какой из них виден - решает режим
	// tabs.title-mode (pkg/tabtitle.Resolve); title - вычисленный
	// заголовок, его показывает панель.
	title        string
	defaultTitle string
	oscTitle     string
	manualTitle  string
	procName     string
	procDir      string

	// tabs - контейнер: по нему tabButtonTheme берёт ТЕМУ панели
	// (Tabs.SetTheme), не завися от порядка обновления виджетов.
	tabs *Tabs

	button *tabButton
	close  *tabCloseButton
	bg     *canvas.Rectangle
	// closeBg - собственный фон кнопки «×»: при наведении на крестик
	// подсвечивается ТОЛЬКО он, а не вся плашка (2026.11.28).
	closeBg *canvas.Rectangle
	// hoverArea - прозрачный слой наведения на ВСЮ плашку (включая
	// промежуток между подписью и «×»): см. plaquehover.go.
	hoverArea *plaqueHover
	obj       fyne.CanvasObject

	// hover - счётчик наведения на плашку вкладки (заголовок ИЛИ «×»).
	// Счётчик, а не флаг: при переходе курсора с заголовка на крестик
	// Fyne присылает MouseOut одной кнопки и MouseIn другой, и флаг гасил
	// бы подсветку в момент, когда курсор ещё на плашке.
	hover int

	// dragX - накопленное смещение перетаскивания кнопки (SPEC U3 п.6).
	dragX float32

	// done - сеанс вкладки завершился (процесс вышел). Такой сеанс
	// закрывается без подтверждения (SPEC U3 п.4).
	//
	// Признак принадлежит ЛИСТУ (widget.Exited), а не вкладке: сеанс
	// живёт дольше записи о вкладке и переезжает вместе с листом между
	// вкладками и плитками (баг 0023). hidden=false; done - принудительная
	// отметка для тестов и встраивания.
	done bool

	// activity - в неактивной вкладке был вывод, bell - программа подала
	// BEL (SPEC U3 п.7). Снимаются при переключении на вкладку.
	activity bool
	bell     bool
	// attachAt - когда вкладка подключена (создана/перенесена). Первые
	// MarkGrace после подключения индикаторы не ставим: при переносе
	// плитки в вкладки программа перерисовывается по SIGWINCH, и «•»
	// появлялся сразу после переключения, хотя пользователь ничего не
	// пропустил (баг 2026.11.20).
	attachAt time.Time
}

// CompactTitleLen - сколько знаков заголовка видно в компактном режиме
// панели вкладок (SPEC U3 п.2).
const CompactTitleLen = 12

// TabTitleLen - сколько знаков заголовка видно на кнопке вкладки в
// обычном режиме.
//
// Полный заголовок (OSC 0/2 у оболочки - это «user@host: /длинный/путь»)
// занимал всю ширину окна: в панель влезало две вкладки, а активная
// (новая) уезжала за край прокрутки - «создал вкладку, ничего не
// изменилось» (баг 0035). Полный заголовок остаётся в Tabs.Titles и в
// заголовке окна.
const TabTitleLen = 20

// Tabs - контейнер вкладок терминала (SPEC U3).
//
// Каждая вкладка - независимый сеанс (движок vt.Terminal, pty, виджет,
// история, режимы). Панель вкладок скрывается, пока вкладок меньше
// MinTabs: при одном сеансе она не занимает место в окне.
type Tabs struct {
	cfg TabsConfig

	mu     sync.Mutex
	tabs   []*tab
	active int
	// paneSeq - счётчик идентификаторов листов, выданных этому контейнеру
	// при переносе в плитки (SPEC U4/L1, баг 0023). Идентификатор живёт на
	// листе и не пересчитывается по позиции.
	paneSeq int

	// closed - контейнер закрыт вместе с окном. После этого watcher
	// сеансов не имеет права планировать CloseTab/updateBar в Fyne:
	// на завершении GLFW уже может быть уничтожен (баг 0179: паника
	// NotInitialized при Ctrl+C/выходе процесса).
	closed bool

	// exitUI - доставка закрытия листа в главную горутину Fyne. nil - fyne.Do.
	//
	// Точка подмены для тестов: в тестовом драйвере fyne.Do выполняет замыкание
	// в горутине сторожа сеанса, и проверки гонялись бы с перестройкой панели
	// (баг 0228). Тест забирает замыкания и выполняет их на своей горутине.
	exitUI func(func())

	// noAsyncUI - не обновлять панель из ГОРУТИНЫ ЧТЕНИЯ pty (только для
	// тестов, как Terminal.noScheduledRefresh).
	//
	// Зачем: updateBar идёт через fyne.Do, а тестовый драйвер Fyne
	// выполняет DoFromGoroutine В ТОЙ ЖЕ горутине ("tests all run on a
	// single thread"). Горутина чтения pty тогда перестраивает виджеты
	// параллельно с Fyne-вызовами теста, и `go test -race` видит гонку
	// внутри кэша Fyne (баг 0228). Метки активности при этом ставятся -
	// тесты читают их через indicators()/tabMarker(); панель, если нужна,
	// обновляют сами (updateBarNow). Вызовы из UI-горутины (NewTab,
	// Select, RefreshTitles из теста) работают как обычно.
	noAsyncUI bool

	// theme - тема терминала для ОФОРМЛЕНИЯ панели вкладок (плашки,
	// заголовки, крестик). Ставится приложением при смене темы
	// (Tabs.SetTheme): раньше цвета брались только из конфигурации
	// виджетов, и при смене темы из окна настроек плашки оставались
	// прежними до перезапуска (баг 2026.11.20).
	theme    vt.Theme
	themeSet bool

	// barStyle - действующий стиль панели (компактный режим, толщина
	// полосы прокрутки); пересобирается в updateBarNow при изменении
	// (баг 0121).
	barStyle tabBarStyle

	// barBuiltItems/barBuiltActive/barBuiltTheme - что уже собрано на
	// панели. Пока состав вкладок, активная и тема те же, панель НЕ
	// пересобирается: обновляются только подписи. Заголовок (OSC 0/2)
	// приходит от программ часто, а пересборка - новые widget.Button,
	// контейнеры и обёртки ThemeOverride на каждую вкладку (баг 0121).
	barBuiltItems  []*tab
	barBuiltActive int
	barBuiltTheme  uint64

	bar       *tabBarScroll     // панель вкладок (горизонтальная прокрутка)
	barBox    fyne.CanvasObject // bar в теме панели (тонкая полоса прокрутки)
	menuBtn   *plaqueButton     // «⋯» на панели (BarMenu)
	menuPl    fyne.CanvasObject // плашка «⋯» (обновляется при смене стиля)
	floatBtn  *floatMenuButton  // «⋯» поверх терминала, если панель скрыта
	plus      *plaqueButton     // «+» (новая вкладка) на панели
	barHidden bool              // панель скрыта (видна с MinTabs вкладок)
	row       *fyne.Container   // кнопки вкладок внутри панели
	content   *fyne.Container
	root      *fyne.Container
	buttons   []fyne.CanvasObject

	// titleMode/titleNumber - действующие правила подписи (SPEC U3 п.7):
	// берутся из TabsConfig и меняются на ходу (SetTitleMode/
	// SetTitleNumber из окна настроек).
	titleMode   tabtitle.Mode
	titleNumber bool

	// barScrollPending - уже запланирован отложенный доскролл панели к
	// активной вкладке (см. scrollBarToActive).
	barScrollPending bool
}

// NewTabs создаёт пустой контейнер вкладок.
func NewTabs(cfg TabsConfig) (*Tabs, error) {
	if cfg.WidgetConfig == nil {
		return nil, fmt.Errorf("%w: TabsConfig.WidgetConfig is nil", ErrBadConfig)
	}
	if cfg.StartSession == nil {
		return nil, fmt.Errorf("%w: TabsConfig.StartSession is nil", ErrBadConfig)
	}
	if cfg.MinTabs <= 0 {
		cfg.MinTabs = DefaultMinTabs
	}
	t := &Tabs{cfg: cfg, active: -1,
		titleMode:   titleModeOf(cfg.TitleMode),
		titleNumber: cfg.TitleNumber}
	// Панель - горизонтальная прокрутка: при большом числе вкладок кнопки
	// не должны раздвигать окно. Раньше панель была обычным HBox, и её
	// MinSize (сумма кнопок) заставлял окно расти при появлении второй
	// вкладки (баг 0024: окно раздувалось и «ползло»).
	t.row = container.NewHBox()
	t.bar = newTabBarScroll(t.row)
	// Кнопка «⋯» закреплена СПРАВА панели (не прокручивается вместе
	// с вкладками) и не занимает место в рабочей области терминала
	// (замечание пользователя 2026.11.21).
	if cfg.BarMenu != nil {
		// Кнопки панели («+», «⋯») - на таких же плашках с рамкой, как
		// вкладки: панель выглядит одним набором элементов, а не
		// «вкладки в рамках + голые иконки» (требование пользователя
		// 2026.11.27). Тема плашек ставится/обновляется в updateBarNow.
		t.menuBtn = newPlaqueButton(barFallbackTheme(), theme.MoreHorizontalIcon(),
			func() { t.openBarMenu(t.menuBtn) })
		// Когда панель скрыта (одна вкладка), кнопка «⋯» ПЛАВАЕТ в
		// правом верхнем углу терминала - это накладка поверх текста,
		// поэтому без рамки: рамка должна принадлежать панели.
		// Плавающая «⋯» - той же конструкции, что ручка плиток
		// (overlayicon.go): паритет вида и наведения в режимах
		// «вкладки»/«плитки» (требование пользователя 2026.11.28).
		t.floatBtn = newFloatMenuButton(t)
	}
	t.barBox = t.newBarBox()
	t.content = container.NewMax()
	bar := t.barBox
	var area fyne.CanvasObject
	if cfg.BarPosition == TabBarBottom {
		area = container.NewBorder(nil, bar, nil, nil, t.content)
	} else {
		area = container.NewBorder(bar, nil, nil, nil, t.content)
	}
	// Корень — ОДИН контейнер с постоянным указателем: при смене
	// раскладки подменяем объекты, а не struct (копирование Container
	// теряло состояние BaseWidget и раскладка не применялась —
	// Test_Tabs_Position).
	objs := []fyne.CanvasObject{area}
	if t.floatBtn != nil {
		objs = append(objs, t.floatBtn)
	}
	t.root = container.New(&barOverlayLayout{side: t.floatSide()}, objs...)
	t.updateBar()
	return t, nil
}

// Container возвращает объект Fyne для окна.
func (t *Tabs) Container() fyne.CanvasObject { return t.root }

// Count возвращает число вкладок.
func (t *Tabs) Count() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.tabs)
}

// BarSize возвращает размер панели вкладок (нулевой, если панель скрыта).
//
// Приложению нужен он при подгонке размера окна: видимая панель занимает
// место, и целевой размер окна = сетка + панель, иначе при появлении
// панели у активной вкладки пропадали бы строки.
func (t *Tabs) BarSize() fyne.Size {
	t.mu.Lock()
	hidden := t.barHidden
	t.mu.Unlock()
	if hidden {
		return fyne.Size{}
	}
	// Фактическая высота, если панель уже разложена: MinSize может быть
	// меньше (панель только что перестроена, кнопки ещё не учтены), и
	// тогда окно выравнивалось на несколько пикселей меньше - снизу
	// оставалась тёмная полоса (баг 0036).
	if h := t.bar.Size().Height; h > 0 {
		return fyne.Size{Height: h}
	}
	// Окно расширять не нужно: панель занимает только высоту (кнопки
	// вкладок ужимаются по ширине окна).
	return fyne.Size{Height: t.bar.MinSize().Height}
}

// ActiveIndex возвращает индекс активной вкладки (-1 - вкладок нет).
func (t *Tabs) ActiveIndex() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.active
}

// Active возвращает активный виджет терминала (nil - вкладок нет).
func (t *Tabs) Active() *Terminal {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.active < 0 || t.active >= len(t.tabs) {
		return nil
	}
	return t.tabs[t.active].widget
}

// ActiveTerminal возвращает активный движок (nil - вкладок нет).
func (t *Tabs) ActiveTerminal() *vt.Terminal {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.active < 0 || t.active >= len(t.tabs) {
		return nil
	}
	return t.tabs[t.active].term
}

// Tabs возвращает виджеты всех вкладок (копия среза).
func (t *Tabs) Widgets() []*Terminal {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]*Terminal, len(t.tabs))
	for i, item := range t.tabs {
		out[i] = item.widget
	}
	return out
}

// Titles возвращает заголовки вкладок (копия среза).
func (t *Tabs) Titles() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]string, len(t.tabs))
	for i, item := range t.tabs {
		out[i] = item.title
	}
	return out
}

// NewTab создаёт вкладку и делает её активной (SPEC U3 п.3).
func (t *Tabs) NewTab() (*Terminal, error) {
	t.mu.Lock()
	cols, rows, pos := 80, 24, len(t.tabs)
	if t.active >= 0 && t.active < len(t.tabs) {
		cols, rows = t.tabs[t.active].term.Size()
	}
	t.mu.Unlock()

	term, err := vt.New(cols, rows)
	if err != nil {
		return nil, err
	}
	widget, err := NewTerminal(t.cfg.WidgetConfig(term))
	if err != nil {
		return nil, err
	}
	// Минимальный размер новой вкладки - 1x1, как у первой (SPEC W1):
	// иначе её MinSize равен стартовой сетке и окно НЕЛЬЗЯ уменьшить, а
	// при появлении панели вкладок Fyne заставляет окно расти под этот
	// минимум (баг 0024: окно раздувалось и «ползло»).
	widget.SetMinGrid(1, 1)
	sess, err := t.cfg.StartSession(cols, rows)
	if err != nil {
		return nil, err
	}
	item := &tab{tabs: t, term: term, widget: widget, sess: sess,
		defaultTitle: fmt.Sprintf("Tab %d", pos+1), attachAt: time.Now()}
	item.title = item.defaultTitle
	t.watchSignals(item)

	// Заголовок вкладки - из OSC 0/2 (SPEC U3 п.7).
	cb := term.Callbacks()
	prev := cb.Title
	cb.Title = func(title string) {
		if prev != nil {
			prev(title)
		}
		t.setTitle(item, title)
	}
	term.SetCallbacks(cb)

	widget.SetSession(sess)

	t.mu.Lock()
	t.tabs = append(t.tabs, item)
	index := len(t.tabs) - 1
	t.recalcAllLocked()
	t.mu.Unlock()

	t.Select(index)
	// Заголовок из foreground-процесса (SPEC U3 п.7): у pty-сеанса он
	// известен сразу, у остальных остаётся "Tab N".
	t.RefreshTitles()
	// Сторож сеанса - на ЛИСТЕ (баг 0023): завершившийся процесс
	// закрывает ровно свою вкладку, сколько бы раз лист ни переносили
	// между контейнерами.
	t.adopt(item)
	return widget, nil
}

// AttachTab добавляет УЖЕ созданную вкладку (движок, виджет, сеанс).
//
// Нужен приложению для первой вкладки: окно должно получить окончательный
// размер до старта процесса (баг 0001), поэтому первый виджет и сеанс
// создаются снаружи, а контейнер их принимает.
func (t *Tabs) AttachTab(term *vt.Terminal, widget *Terminal,
	sess Session) (int, error) {

	if term == nil || widget == nil {
		return -1, fmt.Errorf("%w: nil tab", ErrBadConfig)
	}
	item := &tab{tabs: t, term: term, widget: widget, sess: sess,
		defaultTitle: fmt.Sprintf("Tab %d", t.Count()+1), attachAt: time.Now()}
	item.title = item.defaultTitle
	t.watchSignals(item)
	cb := term.Callbacks()
	prev := cb.Title
	cb.Title = func(title string) {
		if prev != nil {
			prev(title)
		}
		t.setTitle(item, title)
	}
	term.SetCallbacks(cb)

	t.mu.Lock()
	t.tabs = append(t.tabs, item)
	index := len(t.tabs) - 1
	t.recalcAllLocked()
	t.mu.Unlock()

	t.Select(index)
	t.adopt(item)
	return index, nil
}

// indicators сообщает метки состояния вкладки (SPEC U3 п.7).
func (t *Tabs) indicators(item *tab) (activity, bell bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if item == nil {
		return false, false
	}
	return item.activity, item.bell
}

// watchSignals подключает индикаторы вкладки: вывод в неактивной вкладке
// и BEL (SPEC U3 п.7).
func (t *Tabs) watchSignals(item *tab) {
	if item.widget == nil {
		return
	}
	item.widget.SetOnOutput(func() { t.mark(item, false) })
	item.widget.SetOnBell(func() { t.mark(item, true) })
}

// MarkGrace - окно после подключения вкладки, в котором активность не
// помечается: перерисовка программы по SIGWINCH при переносе листа - не
// «пропущенный вывод» (баг 2026.11.20).
const MarkGrace = 400 * time.Millisecond

// mark отмечает активность (bell=false) или звонок (bell=true) вкладки.
//
// Активная вкладка ничего не помечает: пользователь и так видит её вывод.
// Панель перерисовывается только при изменении состояния - обработчик
// вызывается из горутины чтения pty на каждый пакет вывода.
func (t *Tabs) mark(item *tab, bell bool) {
	if item == nil {
		return
	}
	t.mu.Lock()
	index := t.indexOfLocked(item)
	if index < 0 || index == t.active {
		t.mu.Unlock()
		return
	}
	if !item.attachAt.IsZero() && time.Since(item.attachAt) < MarkGrace {
		// Только что подключили (перенос плитки в вкладки): это отклик
		// программы на новый размер, а не вывод, который пропустили.
		t.mu.Unlock()
		return
	}
	changed := false
	if bell && !item.bell {
		item.bell, changed = true, true
	}
	if !bell && !item.activity && !item.bell {
		item.activity, changed = true, true
	}
	t.mu.Unlock()
	if changed && !t.noAsyncUI {
		// Fyne требует главную горутину - updateBar это обеспечивает.
		// В тестах вызов пропускается: тестовый драйвер выполняет fyne.Do
		// в ЭТОЙ ЖЕ горутине чтения pty, и панель перестраивалась бы
		// параллельно с Fyne-вызовами теста (баг 0228). Метки при этом
		// ставятся, тесты читают их через indicators()/tabMarker().
		t.updateBar()
	}
}

// Shutdown закрывает контейнер вместе с окном: watcher-ы сеансов
// больше не должны планировать CloseTab/updateBar в Fyne (после
// завершения GLFW это даёт панику NotInitialized, баг 0179).
// Сеансы закрываются, чтобы их Wait вернулся; повторный вызов безопасен.
func (t *Tabs) Shutdown() {
	if t == nil {
		return
	}
	t.mu.Lock()
	if t.closed {
		t.mu.Unlock()
		return
	}
	t.closed = true
	items := append([]*tab(nil), t.tabs...)
	t.tabs = nil
	t.active = -1
	t.mu.Unlock()
	for _, item := range items {
		if item != nil && item.sess != nil {
			_ = item.sess.Close()
		}
	}
}

// Running сообщает, сколько вкладок ещё выполняет процесс (SPEC U3 п.8,
// баг 0021).
//
// Завершённые сеансы не считаются (tab.alive): вкладка с вышедшей
// программой закрывается без подтверждения (SPEC U3 п.4). Нужно
// приложению: закрытие ОКНА спрашивает, если есть что терять.
func (t *Tabs) Running() int {
	if t == nil {
		return 0
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	n := 0
	for _, item := range t.tabs {
		if item.alive() {
			n++
		}
	}
	return n
}

// isClosed сообщает, что окно/контейнер закрыт.
func (t *Tabs) isClosed() bool {
	if t == nil {
		return true
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.closed
}

// adopt подписывает лист на завершение сеанса (баг 0023).
//
// Сторож сеанса один и живёт в виджете (Terminal.WatchSession):
// контейнер только сообщает, куда доставить уведомление. Поэтому
// повторный перенос листа не добавляет сторожей, а отписка (unadopt)
// делает завершение сеанса безопасным: у листа нет владельца.
func (t *Tabs) adopt(item *tab) {
	if item == nil || item.widget == nil {
		return
	}
	if item.sess != nil && item.widget.Session() == nil {
		item.widget.SetSession(item.sess)
	}
	item.widget.SetOnSessionExit(t.onSessionExit)
	item.widget.WatchSession()
}

// unadopt снимает подписку на завершение сеанса (перенос листа в другой
// контейнер).
func (t *Tabs) unadopt(item *tab) {
	if item != nil && item.widget != nil {
		item.widget.SetOnSessionExit(nil)
	}
}

// onSessionExit закрывает вкладку вышедшего сеанса (SPEC U3 п.4, баг 0023).
//
// Вызывается из горутины сторожа листа; закрытие меняет виджеты Fyne,
// поэтому только через главную горутину и только если контейнер не закрыт
// (после остановки драйвера это паника NotInitialized, баг 0179).
// Вкладка ищется по виджету: позиция к моменту доставки могла измениться.
func (t *Tabs) onSessionExit(w *Terminal) {
	if t.isClosed() {
		return
	}
	t.dispatchExit(func() {
		if t.isClosed() {
			return
		}
		_ = t.CloseWidget(w)
	})
}

// dispatchExit передаёт закрытие листа в главную горутину Fyne (или в
// подменённый тестом приёмник).
func (t *Tabs) dispatchExit(fn func()) {
	if t.exitUI != nil {
		t.exitUI(fn)
		return
	}
	fyne.Do(fn)
}

// alive сообщает, что во вкладке ещé работает процесс.
func (i *tab) alive() bool {
	if i == nil || i.sess == nil || i.done {
		return false
	}
	return i.widget == nil || !i.widget.Exited()
}

// Select делает вкладку активной (0 <= i < Count).
func (t *Tabs) Select(index int) { t.selectTab(index, false) }

// selectTab делает вкладку активной; force - показать содержимое, даже если
// активная вкладка та же (после закрытия соседней: содержимое виджета нужно
// переустановить). t.active меняется только здесь и под мьютексом.
func (t *Tabs) selectTab(index int, force bool) {
	t.mu.Lock()
	if t.closed {
		t.mu.Unlock()
		return
	}
	if index < 0 || index >= len(t.tabs) {
		t.mu.Unlock()
		return
	}
	if index == t.active && !force {
		t.mu.Unlock()
		return
	}
	var prev *Terminal
	if t.active >= 0 && t.active < len(t.tabs) {
		prev = t.tabs[t.active].widget
	}
	t.active = index
	item := t.tabs[index]
	// Индикаторы активности снимаются: пользователь смотрит эту вкладку.
	item.activity, item.bell = false, false
	t.mu.Unlock()
	// Режим выделения пальцем относится к листу: на ушедшей вкладке он
	// снимается (SPEC-TOUCH T4.6), иначе ручки останутся «висеть» при
	// возврате.
	if prev != nil && prev != item.widget {
		prev.ExitTouchSelection()
	}

	// Подмена содержимого: Fyne пересчитает размер нового виджета, и
	// его pty получит актуальную сетку (общий размер окна для всех
	// вкладок, как в xterm/gnome-terminal).
	t.content.Objects = []fyne.CanvasObject{item.widget}
	t.content.Refresh()
	t.updateBar()
	if t.cfg.OnActiveChange != nil {
		t.cfg.OnActiveChange(item.widget)
	}
	item.widget.refresh()
}

// Next переключает на следующую вкладку по кругу (SPEC U3 п.5).
func (t *Tabs) Next() { t.selectRelative(+1) }

// Prev переключает на предыдущую вкладку. На первой вкладке остаётся на
// месте: переключение НЕ по кругу.
func (t *Tabs) Prev() { t.selectRelative(-1) }

// selectRelative переключает вкладку со сдвигом, не выходя за края.
func (t *Tabs) selectRelative(delta int) {
	t.mu.Lock()
	n := len(t.tabs)
	cur := t.active
	t.mu.Unlock()
	if n < 2 {
		return
	}
	next := cur + delta
	if next < 0 || next >= n {
		return
	}
	t.Select(next)
}

// CloseActive закрывает активную вкладку без подтверждения.
//
// Используется, когда согласие уже получено (например, после диалога).
func (t *Tabs) CloseActive() error {
	t.mu.Lock()
	index := t.active
	t.mu.Unlock()
	return t.CloseTab(index)
}

// RequestCloseActive закрывает активную вкладку, спрашивая приложение о
// подтверждении (SPEC U3 п.4).
func (t *Tabs) RequestCloseActive() error {
	t.mu.Lock()
	index := t.active
	t.mu.Unlock()
	return t.RequestCloseTab(index)
}

// RequestCloseTab закрывает вкладку index, но только если приложение не
// возражает (TabsConfig.ConfirmClose).
//
// Если сеанс ещё работает и приложение вернуло false, вкладка остаётся
// открытой: диалог подтверждения покажет приложение, а по согласию
// закроет вкладку через CloseWidget/CloseTab.
func (t *Tabs) RequestCloseTab(index int) error {
	t.mu.Lock()
	if index < 0 || index >= len(t.tabs) {
		t.mu.Unlock()
		return fmt.Errorf("%w: tab %d", ErrBadConfig, index)
	}
	item := t.tabs[index]
	ask := t.cfg.ConfirmClose
	running := item.alive()
	t.mu.Unlock()

	if ask != nil && running && !ask(item.widget) {
		return nil
	}
	return t.CloseTab(index)
}

// CloseWidget закрывает вкладку по её виджету.
//
// Нужно приложению: диалог подтверждения закрытия асинхронный, и по
// согласию пользователя вкладку закрывают уже из обработчика диалога.
func (t *Tabs) CloseWidget(w *Terminal) error {
	if w == nil {
		return fmt.Errorf("%w: nil widget", ErrBadConfig)
	}
	t.mu.Lock()
	index := -1
	for i, item := range t.tabs {
		if item.widget == w {
			index = i
			break
		}
	}
	t.mu.Unlock()
	if index < 0 {
		return fmt.Errorf("%w: no such tab", ErrBadConfig)
	}
	return t.CloseTab(index)
}

// tabMenu отдаёт правый клик по кнопке вкладки приложению (SPEC U1 п.5).
func (t *Tabs) tabMenu(item *tab, ev *desktop.MouseEvent) {
	t.mu.Lock()
	cb, w := t.cfg.TabMenu, item.widget
	t.mu.Unlock()
	if cb != nil {
		cb(w, fyne.PointEvent{Position: ev.Position})
	}
}

// IndexOf возвращает индекс вкладки по виджету (-1 - нет такой).
func (t *Tabs) IndexOf(w *Terminal) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	for i, item := range t.tabs {
		if item.widget == w {
			return i
		}
	}
	return -1
}

// Rename задаёт заголовок вкладки вручную (SPEC U1 п.5).
//
// Заголовок, заданный пользователем, важнее OSC 0/2: программа больше не
// перебивает его (иначе переименование «отскакивало» бы на каждом
// обновлении заголовка оболочкой). Пустой заголовок - ошибка.
func (t *Tabs) Rename(w *Terminal, title string) error {
	title = trimTitle(strings.TrimSpace(title))
	if title == "" {
		return fmt.Errorf("%w: empty tab title", ErrBadConfig)
	}
	t.mu.Lock()
	index := -1
	for i, item := range t.tabs {
		if item.widget == w {
			index = i
			break
		}
	}
	if index < 0 {
		t.mu.Unlock()
		return fmt.Errorf("%w: no such tab", ErrBadConfig)
	}
	t.tabs[index].manualTitle = title
	t.tabs[index].recalcTitleLocked()
	t.mu.Unlock()
	t.updateBar()
	return nil
}

// CloseOthers закрывает все вкладки, кроме указанной (SPEC U1 п.5).
//
// Подтверждение закрытия не спрашивается: пункт меню «Закрыть другие» -
// явное согласие пользователя закрыть остальные вкладки.
func (t *Tabs) CloseOthers(w *Terminal) error {
	t.mu.Lock()
	keep := -1
	for i, item := range t.tabs {
		if item.widget == w {
			keep = i
			break
		}
	}
	if keep < 0 {
		t.mu.Unlock()
		return fmt.Errorf("%w: no such tab", ErrBadConfig)
	}
	drop := make([]*tab, 0, len(t.tabs)-1)
	for i, item := range t.tabs {
		if i != keep {
			drop = append(drop, item)
		}
	}
	t.mu.Unlock()
	for _, item := range drop {
		if err := t.CloseWidget(item.widget); err != nil {
			return err
		}
	}
	return nil
}

// SetConfirmClose задаёт обработчик подтверждения закрытия вкладки
// (nil - закрывать без вопросов); применяется на ходу из окна настроек.
func (t *Tabs) SetConfirmClose(fn func(*Terminal) bool) {
	t.mu.Lock()
	t.cfg.ConfirmClose = fn
	t.mu.Unlock()
}

// CloseTab закрывает вкладку index (сеанс закрывается, вкладка удаляется).
func (t *Tabs) CloseTab(index int) error {
	t.mu.Lock()
	if t.closed {
		t.mu.Unlock()
		return nil
	}
	if index < 0 || index >= len(t.tabs) {
		t.mu.Unlock()
		return fmt.Errorf("%w: tab %d", ErrBadConfig, index)
	}
	item := t.tabs[index]
	t.tabs = append(t.tabs[:index], t.tabs[index+1:]...)
	if len(t.tabs) == 0 {
		t.active = -1
	} else if t.active > index {
		t.active--
	} else if t.active == index {
		// Закрыли активную: активируется ПРЕДЫДУЩАЯ (как в xterm и
		// gnome-terminal), а если закрыли первую - новая первая.
		t.active = index - 1
		if t.active < 0 {
			t.active = 0
		}
	}
	next := t.active
	empty := len(t.tabs) == 0
	// Номера в подписях (tabs.title-number) следуют за порядком: после
	// закрытия вкладки у оставшихся номер меняется (баг 0061).
	t.recalcAllLocked()
	t.mu.Unlock()

	// Сеанс может быть nil: AttachTab принимает вкладку без процесса
	// (встраивание, тесты). Публичный метод не должен паниковать.
	if item.sess != nil {
		_ = item.sess.Close()
	}
	if empty {
		t.content.Objects = nil
		t.content.Refresh()
		t.updateBar()
		if t.cfg.OnEmpty != nil {
			t.cfg.OnEmpty()
		}
		return nil
	}
	// Активная вкладка та же - перерисовать содержимое и панель.
	// Принудительный выбор: t.active не трогаем вне блокировки (гонка с
	// RequestCloseTab/Select, баг 0023).
	t.selectTab(next, true)
	return nil
}

// SetMinTabs задаёт порог показа панели вкладок.
func (t *Tabs) SetMinTabs(n int) {
	if n <= 0 {
		n = DefaultMinTabs
	}
	t.mu.Lock()
	changed := t.cfg.MinTabs != n
	t.cfg.MinTabs = n
	t.mu.Unlock()
	if changed {
		t.updateBar()
	}
}

// SetPosition меняет положение панели вкладок (сверху/снизу, SPEC U3 п.2).
func (t *Tabs) SetPosition(pos TabBarPosition) {
	t.mu.Lock()
	if t.cfg.BarPosition == pos {
		t.mu.Unlock()
		return
	}
	t.cfg.BarPosition = pos
	visible := len(t.tabs) >= t.cfg.MinTabs
	t.mu.Unlock()
	// Панель видна: пересобрать корень с новым положением; скрыта -
	// пересборка не нужна (updateBar ничего не покажет).
	if visible {
		t.rebuildRoot(true)
	}
	t.updateBar()
}

// SetCompact включает или выключает компактный режим панели (SPEC U3 п.2).
func (t *Tabs) SetCompact(on bool) {
	t.mu.Lock()
	if t.cfg.Compact == on {
		t.mu.Unlock()
		return
	}
	t.cfg.Compact = on
	t.mu.Unlock()
	t.updateBar()
}

// Compact сообщает, включён ли компактный режим панели.
func (t *Tabs) Compact() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.cfg.Compact
}

// SetLabelSize задаёт кегль подписи на кнопке вкладки в единицах Fyne (px).
//
// Приложение передаёт шрифт терминала (pt -> px), чтобы надпись на вкладке
// была примерно равна тексту терминала (баг 0122). 0 - из темы приложения.
// Панель пересобирается сразу: размер подписи входит в высоту панели.
func (t *Tabs) SetLabelSize(size float32) {
	if t == nil {
		return
	}
	t.mu.Lock()
	changed := t.cfg.LabelSize != size
	t.cfg.LabelSize = size
	t.mu.Unlock()
	if changed {
		t.updateBar()
	}
}

// LabelSize возвращает действующий кегль подписи вкладок (0 - из темы).
func (t *Tabs) LabelSize() float32 {
	if t == nil {
		return 0
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.cfg.LabelSize
}

// Position возвращает положение панели вкладок.
func (t *Tabs) Position() TabBarPosition {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.cfg.BarPosition
}

// MoveTab перемещает вкладку from на место to (SPEC U3 п.6).
//
// Активная вкладка остаётся активной (индекс следует за ней), а
// заголовки и кнопки перестраиваются в новом порядке.
func (t *Tabs) MoveTab(from, to int) error {
	t.mu.Lock()
	n := len(t.tabs)
	if from < 0 || from >= n || to < 0 || to >= n {
		t.mu.Unlock()
		return fmt.Errorf("%w: move tab %d -> %d", ErrBadConfig, from, to)
	}
	if from == to {
		t.mu.Unlock()
		return nil
	}
	t.moveLocked(from, to)
	t.mu.Unlock()
	t.updateBar()
	return nil
}

// moveLocked переставляет вкладку (t.mu удерживается вызывающим).
func (t *Tabs) moveLocked(from, to int) {
	moved := t.tabs[from]
	rest := make([]*tab, 0, len(t.tabs))
	rest = append(rest, t.tabs[:from]...)
	rest = append(rest, t.tabs[from+1:]...)
	out := make([]*tab, 0, len(t.tabs))
	out = append(out, rest[:to]...)
	out = append(out, moved)
	out = append(out, rest[to:]...)
	t.tabs = out
	// Активная вкладка остаётся той же самой, меняется только её индекс.
	switch {
	case t.active == from:
		t.active = to
	case from < t.active && to >= t.active:
		t.active--
	case from > t.active && to <= t.active:
		t.active++
	}
	// Перестановка меняет номера в подписях (tabs.title-number): номер не
	// хранится в вкладке, поэтому пересчитываем заголовки всех (баг 0061).
	t.recalcAllLocked()
}

// dragBy обрабатывает перетаскивание кнопки вкладки: как только
// накопленное смещение превышает ширину кнопки, вкладка меняется местами
// с соседней (SPEC U3 п.6).
//
// Смещение относительное (DX), поэтому абсолютные координаты панели и
// окна не нужны - работает одинаково на всех платформах.
func (t *Tabs) dragBy(item *tab, dx float32) {
	if dx == 0 || item == nil || item.button == nil {
		return
	}
	width := item.button.MinSize().Width
	if width <= 0 {
		return
	}

	t.mu.Lock()
	index := t.indexOfLocked(item)
	if index < 0 {
		t.mu.Unlock()
		return
	}
	item.dragX += dx
	delta := 0
	switch {
	case item.dragX >= width && index < len(t.tabs)-1:
		delta = +1
	case item.dragX <= -width && index > 0:
		delta = -1
	}
	if delta != 0 {
		t.moveLocked(index, index+delta)
		item.dragX = 0
	}
	t.mu.Unlock()
	if delta != 0 {
		t.updateBar()
	}
}

// endDrag сбрасывает накопленное смещение перетаскивания.
func (t *Tabs) endDrag(item *tab) {
	if item == nil {
		return
	}
	t.mu.Lock()
	item.dragX = 0
	t.mu.Unlock()
}

// indexOfLocked возвращает индекс вкладки по указателю (-1 - нет такой).
func (t *Tabs) indexOfLocked(item *tab) int {
	for i, it := range t.tabs {
		if it == item {
			return i
		}
	}
	return -1
}

// selectItem делает вкладку активной по указателю (индекс мог измениться
// после перестановки или закрытия соседней).
func (t *Tabs) selectItem(item *tab) {
	t.mu.Lock()
	index := t.indexOfLocked(item)
	t.mu.Unlock()
	t.Select(index)
}

// closeItem закрывает вкладку по указателю (крестик, средняя кнопка).
//
// Спрашивает подтверждение у приложения (SPEC U3 п.4): закрытие мышью
// ничем не отличается от закрытия сочетанием клавиш.
func (t *Tabs) closeItem(item *tab) {
	t.mu.Lock()
	index := t.indexOfLocked(item)
	t.mu.Unlock()
	if index >= 0 {
		_ = t.RequestCloseTab(index)
	}
}

// setTitle обновляет заголовок вкладки (из OSC 0/2).
func (t *Tabs) setTitle(item *tab, title string) {
	title = trimTitle(title)
	if title == "" {
		return
	}
	t.mu.Lock()
	item.oscTitle = title
	changed := item.recalcTitleLocked()
	t.mu.Unlock()
	if !changed {
		return
	}
	// Заголовок приходит из ПРОГРАММЫ (OSC 0/2) - то есть из горутины
	// чтения pty; updateBar сам перерисует панель в главной горутине
	// (баг 0024: оттуда строить виджеты Fyne нельзя).
	t.updateBar()
}

// recalcTitleLocked пересчитывает видимый заголовок вкладки по режиму
// tabs.title-mode (SPEC U3 п.7, pkg/tabtitle) и сообщает, изменился ли он
// (t.mu удерживается).
func (it *tab) recalcTitleLocked() bool {
	title := it.displayTitleLocked(it.numberPrefixLocked())
	if title == it.title {
		return false
	}
	it.title = title
	return true
}

// displayTitleLocked возвращает подпись вкладки по её источникам
// (t.mu удерживается); prefix включает префикс номера (tabs.title-number).
// Без префикса подпись передаётся при переносе в плитки: номер вкладки
// принадлежит контейнеру, а не листу (баг 0061).
func (it *tab) displayTitleLocked(prefix bool) string {
	return tabtitle.Resolve(it.modeLocked(), tabtitle.Parts{
		Manual:  it.manualTitle,
		OSC:     it.oscTitle,
		Program: it.procName,
		Dir:     it.procDir,
		Default: it.defaultTitle,
		Number:  it.numberLocked(),
	}, prefix)
}

// modeLocked возвращает действующий режим подписи (t.mu удерживается).
func (it *tab) modeLocked() tabtitle.Mode {
	if it.tabs == nil {
		return tabtitle.Auto
	}
	return it.tabs.titleMode
}

// numberPrefixLocked сообщает, включён ли префикс номера (t.mu удерживается).
func (it *tab) numberPrefixLocked() bool {
	return it.tabs != nil && it.tabs.titleNumber
}

// numberLocked возвращает номер вкладки (1..N) для префикса подписи.
//
// Номер не хранится в самой вкладке: при перетаскивании и перемещении
// вкладок он меняется вместе с порядком, а не с моментом создания.
func (it *tab) numberLocked() int {
	if it.tabs == nil {
		return 0
	}
	for i, item := range it.tabs.tabs {
		if item == it {
			return i + 1
		}
	}
	return 0
}

// SetTitleMode задаёт режим подписи вкладок (SPEC U3 п.7, ключ
// tabs.title-mode) и пересчитывает все заголовки.
//
// Вызывается приложением при старте и по «Применить» окна настроек: без
// пересчёта новые правила подействовали бы только на следующие
// OSC-заголовки, и панель оставалась бы с прежними подписями.
func (t *Tabs) SetTitleMode(m tabtitle.Mode) {
	m = titleModeOf(m)
	t.mu.Lock()
	if t.titleMode == m {
		t.mu.Unlock()
		return
	}
	t.titleMode = m
	changed := t.recalcAllLocked()
	t.mu.Unlock()
	if changed {
		t.updateBar()
	}
}

// SetTitleNumber включает/выключает префикс номера вкладки в подписи
// («2 · htop», ключ tabs.title-number). Действует и на переименованную
// вкладку: номер - постоянная часть подписи (SPEC U3, решение 16.18).
func (t *Tabs) SetTitleNumber(on bool) {
	t.mu.Lock()
	if t.titleNumber == on {
		t.mu.Unlock()
		return
	}
	t.titleNumber = on
	changed := t.recalcAllLocked()
	t.mu.Unlock()
	if changed {
		t.updateBar()
	}
}

// recalcAllLocked пересчитывает заголовки всех вкладок (t.mu удерживается).
func (t *Tabs) recalcAllLocked() bool {
	changed := false
	for _, item := range t.tabs {
		if item.recalcTitleLocked() {
			changed = true
		}
	}
	return changed
}

// titleModeOf разбирает режим подписи; пустое и неизвестное значение -
// Auto: заголовок не должен исчезать из-за плохого значения (опечатку в
// конфигурации отдельно отвергает Validate, C5).
func titleModeOf(m tabtitle.Mode) tabtitle.Mode {
	parsed, err := tabtitle.Parse(string(m))
	if err != nil {
		return tabtitle.Auto
	}
	return parsed
}

// RefreshTitles обновляет заголовки вкладок по foreground-процессам
// (SPEC U3 п.7) и сообщает, изменился ли хоть один.
//
// Вызывается приложением по таймеру (раз в секунду): cd и запуск/выход
// программы меняют имя процесса и рабочий каталог, а хуков на это в pty
// нет. Читаются два файла /proc (или платформенный эквивалент) на
// вкладку, поэтому чаще не нужно.
func (t *Tabs) RefreshTitles() bool {
	t.mu.Lock()
	items := make([]*tab, len(t.tabs))
	copy(items, t.tabs)
	t.mu.Unlock()

	changed := false
	for _, item := range items {
		if item.widget == nil {
			continue
		}
		info, err := item.widget.ProcInfo()
		if err != nil {
			// Сеанс завершился или платформа без слоя: прежний заголовок.
			continue
		}
		t.mu.Lock()
		if item.procName != info.Name || item.procDir != info.Dir {
			item.procName, item.procDir = info.Name, info.Dir
			if item.recalcTitleLocked() {
				changed = true
			}
		}
		t.mu.Unlock()
	}
	if changed {
		t.updateBar()
	}
	return changed
}

// trimTitle ограничивает заголовок вкладки разумной длиной.
func trimTitle(title string) string {
	const max = 64
	// Управляющие символы и ESC из заголовка OSC 0/2 не пропускаем
	// (аудит AUD-CT-01): недоверенный вывод не должен ломать/подменять
	// подпись вкладки.
	var b strings.Builder
	for _, r := range title {
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) ||
			(r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069) ||
			(r >= 0x200e && r <= 0x200f) || r == 0x061c ||
			r == 0x2028 || r == 0x2029 {
			continue
		}
		b.WriteRune(r)
	}
	runes := []rune(strings.TrimSpace(b.String()))
	if len(runes) > max {
		return string(runes[:max])
	}
	return string(runes)
}

// rebuildRoot пересобирает корневой контейнер с панелью или без неё.
//
// Просто Hide() панели недостаточно: layout Border продолжает резервировать
// место скрытого объекта, и в окне оставалась пустая полоса (проверено на
// Xvfb: 40 px над терминалом после закрытия второй вкладки).
func (t *Tabs) rebuildRoot(visible bool) {
	var area fyne.CanvasObject
	if !visible {
		area = container.NewMax(t.content)
	} else if t.cfg.BarPosition == TabBarBottom {
		area = container.NewBorder(nil, t.barBox, nil, nil, t.content)
	} else {
		area = container.NewBorder(t.barBox, nil, nil, nil, t.content)
	}
	// Приложение держит указатель на t.root: подменяем ОБЪЕКТЫ, а не сам
	// контейнер (копия struct ломала раскладку — тест Test_Tabs_Position).
	objs := []fyne.CanvasObject{area}
	if t.floatBtn != nil {
		objs = append(objs, t.floatBtn)
	}
	t.root.Objects = objs
	t.root.Layout = &barOverlayLayout{side: t.floatSide()}
	t.root.Refresh()
	t.root.Resize(t.root.Size())
	t.syncMenuVisibility(visible)
}

// syncMenuVisibility показывает «⋯» на панели (панель видна) или
// плавающую кнопку в правом верхнем углу терминала (панель скрыта).
func (t *Tabs) syncMenuVisibility(barVisible bool) {
	hasTabs := t.Count() > 0
	if t.menuBtn != nil {
		if barVisible {
			t.menuBtn.Show()
		} else {
			t.menuBtn.Hide()
		}
	}
	if t.floatBtn != nil {
		if !barVisible && hasTabs {
			t.floatBtn.Show()
		} else {
			t.floatBtn.Hide()
		}
	}
}

// openBarMenu вызывает меню вкладок у кнопки «⋯».
//
// Принимает любой объект панели: кнопка меню может быть как плашкой
// (plaqueButton, панель вкладок), так и обычной кнопкой (плавающая «⋯»,
// когда панель скрыта).
func (t *Tabs) openBarMenu(btn fyne.CanvasObject) {
	if t == nil || btn == nil || t.cfg.BarMenu == nil {
		return
	}
	w := t.Active()
	if w == nil {
		return
	}
	app := fyne.CurrentApp()
	if app == nil {
		return
	}
	pos := app.Driver().AbsolutePositionForObject(btn)
	t.cfg.BarMenu(w, fyne.PointEvent{Position: pos, AbsolutePosition: pos})
}

// barOverlayLayout - слой «рабочая область + плавающая кнопка»: кнопка
// стоит в правом верхнем углу терминала и не сдвигает содержимое.
// barMenuSide - сторона квадратной кнопки меню «⋯» (панель вкладок и
// плавающая кнопка): иконка темы + её отступы. Размер считается ОТ ТЕМЫ, а
// не фиксированными 28 px: при крупном ui.scale (SPEC W2c) кнопка обрезала
// иконку и знак «съезжал» из центра (баг 0087).
func barMenuSide() fyne.Size {
	icon := theme.Size(theme.SizeNameInlineIcon)
	pad := theme.Size(theme.SizeNameInnerPadding)
	side := icon + 2*pad
	if min := 2 * pad; side < min {
		side = min
	}
	if side <= 0 {
		side = 28
	}
	return fyne.NewSize(side, side)
}

// newBarBox собирает панель вкладок (прокрутка + «⋯») в теме ТЕКУЩЕГО
// стиля: компактный режим уменьшает кегль/отступы/иконки, большое число
// вкладок делает полосу прокрутки толще (баг 0121).
func (t *Tabs) newBarBox() fyne.CanvasObject {
	var box fyne.CanvasObject = container.NewThemeOverride(t.bar,
		newTabBarTheme(t.barStyle))
	if t.menuBtn != nil {
		t.menuPl = newBarPlaque(t.menuBtn, t.barStyle)
		box = container.NewBorder(nil, nil, nil,
			container.NewGridWrap(t.menuSide(), t.menuPl), box)
	}
	return box
}

// TouchTarget - минимальная сторона нажимаемой области для пальца (px):
// SPEC-MOBILE M4.3/M10.4 и WCAG 2.5.5 требуют не меньше 44 px; берём 48 -
// как у кнопки «⋮» в мобильном меню.
const TouchTarget = 48

// menuSide - сторона кнопки меню для этого контейнера: от темы (E-0008),
// в тач-режиме не меньше TouchTarget (SPEC-MOBILE M4.3/M10.5: до «⋮» на
// планшете должно быть легко дотянуться пальцем).
func (t *Tabs) menuSide() fyne.Size {
	// Размеры берём из темы ПАНЕЛИ (стиль): в компактном режиме кнопка
	// «⋯» меньше, иначе панель не станет ниже (баг 0121).
	var s fyne.Size
	if t != nil {
		th := newTabBarTheme(t.barStyle)
		s = fyne.NewSize(th.Size(theme.SizeNameInlineIcon)+
			2*th.Size(theme.SizeNameInnerPadding),
			th.Size(theme.SizeNameInlineIcon)+
				2*th.Size(theme.SizeNameInnerPadding))
	} else {
		s = barMenuSide()
	}
	if t != nil && t.cfg.TouchTargets {
		if s.Width < TouchTarget {
			s.Width = TouchTarget
		}
		if s.Height < TouchTarget {
			s.Height = TouchTarget
		}
	}
	return s
}

// floatSide возвращает сторону плавающей «⋯»: РОВНО по формуле ручки
// плиток (placeGrip): иконка темы + отступы, минимум GripSize, в
// тач-режиме - не меньше TouchTarget. Иначе кнопка в режиме одной
// вкладки была бы мельче ручки в режиме одной плитки (видимая разница,
// замечание пользователя 2026.11.28).
func (t *Tabs) floatSide() fyne.Size {
	if t == nil || t.floatBtn == nil {
		return barMenuSide()
	}
	side := t.floatBtn.MinSize()
	min := theme.SizeForWidget(theme.SizeNameInlineIcon, t.floatBtn) +
		2*theme.SizeForWidget(theme.SizeNameInnerPadding, t.floatBtn)
	if min <= 0 {
		min = GripSize
	}
	if min < GripSize {
		min = GripSize
	}
	if t.cfg.TouchTargets && min < TouchTarget {
		min = TouchTarget
	}
	if side.Width < min {
		side = fyne.NewSquareSize(min)
	}
	return side
}

type barOverlayLayout struct {
	// side - сторона плавающей кнопки (menuSide); нулевая - barMenuSide().
	side fyne.Size
}

func (l *barOverlayLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	if len(objs) == 0 {
		return fyne.Size{}
	}
	return objs[0].MinSize()
}

func (l *barOverlayLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	if len(objs) == 0 {
		return
	}
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(size)
	if len(objs) > 1 {
		// Размер плавающей кнопки считается В МОМЕНТ раскладки (по
		// текущей теме/кеглю), а не берётся из сохранённого l.side:
		// иначе после смены шрифта/масштаба «⋯» и ручка плиток
		// расходились по размеру (паритет режимов, 2026.11.28).
		var s fyne.Size
		if ss, ok := objs[1].(interface{ overlaySide() fyne.Size }); ok {
			s = ss.overlaySide()
		}
		if s.Width <= 0 || s.Height <= 0 {
			s = l.side
		}
		if s.Width <= 0 || s.Height <= 0 {
			s = barMenuSide()
		}
		objs[1].Resize(s)
		objs[1].Move(fyne.NewPos(size.Width-s.Width-2, 2))
	}
}

// updateBar перестраивает панель вкладок в главной горутине Fyne.
//
// ВСЕГДА через fyne.Do: панель перестраивают и действия приложения
// (главная горутина), и горутина чтения pty (OSC-заголовок), и watch
// (сеанс завершился). Мутировать виджеты Fyne вне главной горутины нельзя -
// это давало fatal error "concurrent map writes" в RichText (баг 0024).
func (t *Tabs) updateBar() {
	if t == nil || t.isClosed() {
		return
	}
	fyne.Do(t.updateBarNow)
}

// SetTheme задаёт тему оформления панели вкладок и ПЕРЕСОБИРАЕТ её.
//
// Вызывается приложением при смене темы (окно настроек): панель не должна
// ждать перезапуска. Цвета плашек/заголовков берутся из этой темы.
func (t *Tabs) SetTheme(th vt.Theme) {
	if t == nil {
		return
	}
	_ = th.Build()
	t.mu.Lock()
	t.theme = th
	t.themeSet = true
	t.mu.Unlock()
	t.RefreshBar()
}

// RefreshBar пересобирает панель вкладок (например, после смены темы):
// цвета плашек берутся из темы терминала.
func (t *Tabs) RefreshBar() {
	if t == nil {
		return
	}
	t.updateBar()
}

// updateBarNow перестраивает панель вкладок и её видимость.
//
// Кнопка вкладки - составной объект: подпись (выбор вкладки) и крестик
// закрытия (SPEC U3 п.2). В компактном режиме меньше высота панели,
// отступы и иконки, а заголовок обрезан сильнее; крестик и кегль подписи
// те же (баг 0121/0122).
func (t *Tabs) updateBarNow() {
	t.mu.Lock()
	if t.closed {
		t.mu.Unlock()
		return
	}
	n := len(t.tabs)
	min := t.cfg.MinTabs
	compact := t.cfg.Compact
	items := make([]*tab, n)
	copy(items, t.tabs)
	active := t.active
	t.mu.Unlock()

	visible := n >= min
	style := tabBarStyleFor(compact, n)
	style.LabelSize = t.cfg.LabelSize
	var stamp uint64
	// barTheme - тема плашек кнопок панели («+», «⋯»): та же, что у
	// вкладок (тема АКТИВНОЙ вкладки; пока вкладок нет - умолчание).
	barTheme := barFallbackTheme()
	if len(items) > 0 {
		th := tabButtonTheme(items[0])
		stamp = themeStamp(&th)
		if active >= 0 && active < len(items) {
			barTheme = tabButtonTheme(items[active])
		} else {
			barTheme = th
		}
	}
	// Рамка «⋯» следует за темой на любой смене темы (кнопка создаётся
	// один раз в NewTabs, а не пересобирается с вкладками).
	if t.menuBtn != nil {
		t.menuBtn.setTheme(barTheme)
	}
	t.mu.Lock()
	changed := t.barHidden == visible
	if changed {
		t.barHidden = !visible
	}
	styleChanged := t.barStyle != style
	t.barStyle = style
	// Пересобирать панель нужно только при смене СОСТАВА вкладок,
	// активной, видимости, стиля или темы. Заголовок (OSC 0/2) приходит
	// от программ часто (оболочка обновляет его на каждую команду), а
	// полная пересборка - это новые widget.Button, контейнеры и обёртки
	// ThemeOverride на каждую вкладку плюс обход дерева (баг 0121,
	// замер: перестройка панели дороже самого кадра). Меняем только текст.
	rebuild := changed || styleChanged || active != t.barBuiltActive ||
		stamp != t.barBuiltTheme || !sameTabs(t.barBuiltItems, items)
	for _, it := range items {
		if it.button == nil || it.obj == nil {
			rebuild = true
			break
		}
	}
	t.mu.Unlock()
	// Резерв под полосу прокрутки равен её действующей толщине: полоса
	// рисуется ПОВЕРХ содержимого и иначе накрывает нижнюю 1 px рамку
	// плашек (баг 0027).
	t.bar.setPad(style.scrollbarSize())
	if rebuild && visible {
		t.row.Objects = t.row.Objects[:0]
	} else if visible {
		// Только подписи: у вкладок тот же набор объектов.
		labelsChanged := false
		for i, item := range items {
			label := tabMarker(item, i == active) + tabLabel(item.title, compact)
			if item.button.Text == label {
				continue
			}
			item.button.Text = label
			item.button.Refresh()
			labelsChanged = true
		}
		if labelsChanged {
			t.row.Refresh()
			t.bar.Refresh()
		}
		t.syncMenuVisibility(visible)
		t.scrollBarToActive(items, active)
		return
	}
	t.mu.Lock()
	t.barBuiltItems = append(t.barBuiltItems[:0], items...)
	t.barBuiltActive = active
	t.barBuiltTheme = stamp
	t.mu.Unlock()
	if visible {
		for i, item := range items {
			i, item := i, item
			label := tabMarker(item, i == active) +
				tabLabel(item.title, compact)
			// Вкладка - ОДНА плашка: общий фон С РАМКОЙ + прозрачные кнопки
			// заголовка и «×» поверх него (SPEC U3 п.2). Рамка нарисована
			// у КАЖДОЙ вкладки, а не только у активной: заголовок и «×»
			// должны читаться как одна кнопка (требование пользователя
			// 2026.11.27) - иначе у неактивных вкладок крестик визуально
			// ничей, и промах по нему закрывает соседнюю вкладку.
			btn := newTabButton(t, item, label)
			item.button = btn
			closeBtn := newTabCloseButton(t, item)
			item.close = closeBtn
			th := tabButtonTheme(item)
			bg := newPlaqueBg(th)
			applyTabPlaque(bg, th, i == active, false)
			item.bg = bg
			// Собственный фон «×»: при наведении на крестик выделяется
			// именно кнопка, а не заголовок (требование пользователя
			// 2026.11.28 - «как было, когда [X] был отдельной кнопкой»).
			closeBg := canvas.NewRectangle(color.Transparent)
			closeBg.CornerRadius = theme.Size(theme.SizeNameButtonRadius)
			closeBtn.bg = closeBg
			item.closeBg = closeBg
			// Слой наведения на плашку лежит ПОД кнопками: на заголовке
			// и в промежутке до «×» подсвечивается вся плашка, а над
			// крестиком срабатывает его собственный фон.
			item.hoverArea = newPlaqueHover(
				func() { t.setHover(item, true) },
				func() { t.setHover(item, false) })
			item.obj = container.NewStack(bg, item.hoverArea,
				container.NewHBox(btn,
					container.NewStack(closeBg, closeBtn)))
			// Плашка обёрнута в тему ПАНЕЛИ: иначе кнопки, созданные ПОСЛЕ
			// применения темы к панели (при добавлении вкладки/смене
			// заголовка), остаются с темой приложения, и компактный режим
			// «исчезает» на второй вкладке (баг 0121).
			item.obj = container.NewThemeOverride(item.obj,
				newTabBarTheme(style))
			t.row.Objects = append(t.row.Objects, item.obj)
		}
		// Кнопка «+» — ТОГО ЖЕ РАЗМЕРА, что «×» закрытия вкладки (паритет
		// размеров, замечание 2026.11.21), и на такой же ПЛАШКЕ С РАМКОЙ:
		// панель - один набор элементов (требование 2026.11.27).
		plus := newPlaqueButton(barTheme, theme.ContentAddIcon(),
			func() { _, _ = t.NewTab() })
		t.plus = plus
		t.row.Objects = append(t.row.Objects,
			newBarPlaque(plus, style))
	}
	// Тему панели применяем ПОСЛЕ сборки кнопок: ThemeOverride обходит
	// УЖЕ существующие объекты, и новые кнопки иначе остались бы с темой
	// приложения (баг 0121: подписи в компактном режиме не уменьшались).
	if changed || styleChanged {
		t.barBox = t.newBarBox()
		t.rebuildRoot(visible)
	}
	t.syncMenuVisibility(visible)
	if !visible {
		return
	}
	t.row.Refresh()
	t.bar.Refresh()
	// Панель прокручивается к активной вкладке: при длинных заголовках и
	// нескольких вкладках она иначе уезжает за правый край, и новая
	// вкладка выглядит как «ничего не произошло» (баг 0035).
	t.scrollBarToActive(items, active)
}

// Раскладка плашки вкладки (SPEC U3 п.2).
const (
	// TabFrameStroke - толщина рамки плашки вкладки (px). Рамка обводит
	// ЗАГОЛОВОК И «×» одной фигурой: принадлежность крестика вкладке
	// видна без наведения (требование пользователя 2026.11.27).
	TabFrameStroke = 1

	// TabFrameHoverStroke - толщина рамки плашки ПРИ НАВЕДЕНИИ: подсветка
	// должна быть ЯВНОЙ, а не «на грани заметности» (замечание
	// пользователя 2026.11.28, баг 0236, третья итерация). Заливка
	// TabHover (50% текста) + утолщённая рамка цвета текста дают двойной
	// признак: и фон, и контур.
	TabFrameHoverStroke = 2
)

// tabFillColor возвращает заливку плашки: активная залита цветом темы,
// неактивная прозрачна (иначе панель выглядела бы сплошной полосой), а при
// наведении - лёгкая подсветка TabHover. Ключ темы tab-hover до этого не
// использовался вовсе (фантомный параметр).
func tabFillColor(th vt.Theme, active, hovered bool) color.Color {
	switch {
	case hovered:
		// Наведение ВСЕГДА даёт TabHover - и у активной вкладки тоже
		// (замечание пользователя 2026.11.28: наведение на «×» активной
		// вкладки не было видно). HoverFill гарантирует ВИДИМЫЙ контраст
		// с фоном: пользовательская тема могла задать tab-hover почти
		// равным фону (баг 0236, четвёртая итерация).
		return th.HoverFill()
	case active:
		return th.TabActive
	default:
		return color.Transparent
	}
}

// applyTabPlaque применяет заливку и рамку плашки по состоянию:
// активность/наведение. Наведение усиливает и заливку (TabHover), и
// рамку (TabFrameHoverStroke) - подсветка видна независимо от палитры.
func applyTabPlaque(bg *canvas.Rectangle, th vt.Theme,
	active, hovered bool) {
	if bg == nil {
		return
	}
	bg.FillColor = tabFillColor(th, active, hovered)
	bg.StrokeColor = tabFrameColor(th)
	if hovered {
		bg.StrokeWidth = TabFrameHoverStroke
	} else {
		bg.StrokeWidth = TabFrameStroke
	}
	bg.Refresh()
}

// tabFrameColor возвращает цвет рамки плашки.
//
// Рамка у ВСЕХ плашек панели одна и та же - цвет текста темы
// (TabActiveFg): и у активной вкладки, и у неактивных, и у кнопок «+»/
// «⋯» (требование пользователя 2026.11.27: рамка должна быть такой же у
// всех вкладок - именно она показывает, что заголовок и «×» - ОДНА кнопка).
// Активная вкладка отличается ЗАЛИВКОЙ (TabActive), а не рамкой; у
// неактивных - TabHover при наведении.
func tabFrameColor(th vt.Theme) color.Color { return th.TabActiveFg }

// newPlaqueBg создаёт фон-плашку панели: прозрачная заливка и общая рамка
// (TabFrameStroke). Нужен и вкладке, и кнопкам «+»/«⋯» - вид один.
func newPlaqueBg(th vt.Theme) *canvas.Rectangle {
	bg := canvas.NewRectangle(color.Transparent)
	bg.CornerRadius = theme.Size(theme.SizeNameButtonRadius)
	bg.StrokeWidth = TabFrameStroke
	bg.StrokeColor = tabFrameColor(th)
	return bg
}

// barFallbackTheme возвращает тему для плашек панели, пока вкладок нет
// (при создании контейнера): цвета будут заменены на тему первой вкладки
// в updateBarNow.
func barFallbackTheme() vt.Theme {
	th := vt.DefaultTheme()
	return th
}

// setHover отмечает наведение на плашку вкладки (заголовок ИЛИ «×») и
// перерисовывает её заливку.
func (t *Tabs) setHover(item *tab, in bool) {
	if item == nil {
		return
	}
	t.mu.Lock()
	if in {
		item.hover++
	} else if item.hover > 0 {
		item.hover--
	}
	hovered := item.hover > 0
	bg := item.bg
	active := t.active >= 0 && t.active < len(t.tabs) && t.tabs[t.active] == item
	t.mu.Unlock()
	if bg == nil {
		return
	}
	th := tabButtonTheme(item)
	applyTabPlaque(bg, th, active, hovered)
}

// sameTabs сообщает, что состав и порядок вкладок не изменились.
func sameTabs(a, b []*tab) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// tabLabel возвращает текст кнопки вкладки.
//
// Метку состояния («▸», «!», «•») добавляет tabMarker: подпись - это
// заголовок, обрезанный до TabTitleLen знаков (в компактном режиме - до
// CompactTitleLen). Длинный заголовок иначе занимает всю панель, и в неё
// влезает всего пара вкладок (баг 0035).
func tabLabel(title string, compact bool) string {
	limit := TabTitleLen
	if compact {
		limit = CompactTitleLen
	}
	runes := []rune(title)
	if len(runes) > limit {
		return string(runes[:limit-1]) + "…"
	}
	return title
}

// tabMarker возвращает метку состояния вкладки для панели (SPEC U3 п.7):
// «▸» - активная, «!» - был BEL, «•» - был вывод в неактивной вкладке.
func tabMarker(item *tab, active bool) string {
	switch {
	case active:
		return "▸ "
	case item != nil && item.bell:
		return "! "
	case item != nil && item.activity:
		return "• "
	}
	return ""
}

// scrollBarToActive прокручивает панель так, чтобы активная вкладка была
// видна целиком.
//
// Ширина содержимого берётся из MinSize (актуальна всегда), а не из
// Size(): Size обновляется в Layout, и в момент вызова после добавления
// вкладки он ещё старый - полоса прокрутки и смещение панели отставали на
// один шаг («полоса не перерисовывается в реальном масштабе времени»,
// жалоба пользователя 2026.11.28, баг 0235).
//
// Смещение ограничивается концом содержимого и, если активна ПОСЛЕДНЯЯ
// вкладка, доводится до конца: иначе «+» (новая вкладка) - она в том же
// прокручиваемом ряду - оставалась обрезанной справа.
func (t *Tabs) scrollBarToActive(items []*tab, active int) {
	t.scrollBarToActiveMode(items, active, true)
}

// scrollBarToActiveMode - общая часть scrollBarToActive; mayRetry разрешает
// ОДИН отложенный повтор (панель ещё не разложена), чтобы не зациклиться.
func (t *Tabs) scrollBarToActiveMode(items []*tab, active int, mayRetry bool) {
	if active < 0 || active >= len(items) || t.bar == nil {
		return
	}
	view := t.bar.Size().Width
	if view <= 0 || t.bar.Content == nil {
		// Панель ещё не разложена: повторим в следующем кадре, иначе
		// смещение так и останется старым (раньше выхода не было вовсе).
		if mayRetry && !t.barScrollPending {
			t.barScrollPending = true
			fyne.Do(func() {
				t.barScrollPending = false
				t.scrollBarToActiveNow()
			})
		}
		return
	}
	x := float32(0)
	for i := 0; i < active; i++ {
		if items[i].obj != nil {
			x += items[i].obj.MinSize().Width
		}
	}
	width := float32(0)
	if items[active].obj != nil {
		width = items[active].obj.MinSize().Width
	}
	off := t.bar.Offset.X
	if x < off {
		off = x
	}
	if x+width > off+view {
		off = x + width - view
	}
	// Активна последняя вкладка - доводим ряд до конца: за ней в ряду
	// стоят «+» и остальные кнопки панели.
	contentW := t.bar.Content.MinSize().Width
	if active == len(items)-1 && contentW > view {
		off = contentW - view
	}
	if max := contentW - view; off > max {
		off = max
	}
	if off < 0 {
		off = 0
	}
	if off != t.bar.Offset.X {
		t.bar.Offset = fyne.NewPos(off, 0)
		t.bar.Refresh()
	}
}

// scrollBarToActiveNow повторяет прокрутку к активной вкладке по текущему
// составу (отложенный вызов из scrollBarToActive).
func (t *Tabs) scrollBarToActiveNow() {
	if t == nil || t.isClosed() || t.bar == nil || t.bar.Content == nil {
		return
	}
	t.mu.Lock()
	items := make([]*tab, len(t.tabs))
	copy(items, t.tabs)
	active := t.active
	t.mu.Unlock()
	t.scrollBarToActiveMode(items, active, false)
}

// wrapIndex приводит индекс кольцом к диапазону [0, n).
func wrapIndex(i, n int) int {
	if n <= 0 {
		return 0
	}
	i %= n
	if i < 0 {
		i += n
	}
	return i
}

// EOF: "tabs.go"
