package fyneterm // import "github.com/azorg/cterm/pkg/fyneterm"

fyneterm - виджет терминала для Fyne на основе движка pkg/vt

Назначение ----------

Пакет fyneterm реализует переиспользуемый компонент: виджет Fyne, который
показывает экран терминала (движок pkg/vt), принимает клавиатуру и мышь,
поддерживает историю строк, выделение, копирование в CLIPBOARD и X11 PRIMARY,
mouse reporting для программ (vim, mc, htop) и псевдопрозрачность по снимку
рабочего стола.

Виджет не запускает процессы сам: источник вывода и приёмник ввода описываются
интерфейсом Session. Готовая реализация для pty - NewPTY / StartPTY (Linux,
macOS, *BSD); для Windows - см. session_windows.go.

Минимальный пример ------------------

    // Движок: экран 100x30, история 100000 строк.
    term, err := vt.New(100, 30)
    if err != nil {
    	return err
    }
    term.SetScrollback(100000)

    // Процесс в pty.
    sess, err := fyneterm.StartPTY(fyneterm.PTYOptions{
    	Command: "/bin/bash",
    	Cols:    100,
    	Rows:    30,
    })
    if err != nil {
    	return err
    }

    // Виджет.
    w := fyneterm.NewTerminal(fyneterm.Config{
    	Terminal: term,
    	Session:  sess,
    	Theme:    vt.DefaultTheme(), // тема по умолчанию - classic
    	Font:     fyneterm.FontConfig{Size: 13},
    })

    win := app.New().NewWindow("cterm")
    win.SetContent(w)
    win.Canvas().Focus(w)
    win.ShowAndRun()

Конфигурация ------------

Config описывает только поведение виджета (шрифт, тема, история, прозрачность,
буфер обмена). Размер окна, позиция и параметры запуска процесса - забота
приложения (см. cterm), виджет подстраивается под размер, который ему дали.

    Config{
    	Theme:           vt.Theme,      // палитра и цвета
    	Font:            FontConfig,    // семейство/размер/файл
    	Scrollback:      int,           // глубина истории (0 - без истории)
    	Opacity:         float64,       // 1.0 - непрозрачный
    	Wallpaper:       image.Image,   // подложка (псевдопрозрачность)
    	WallpaperMode:   WallpaperMode, // как раскладывается подложка
    	WallpaperStyle:  DesktopStyle,  // стиль обоев (zoom/scaled/...)
    	WindowRect:      WindowRectFunc, // положение окна на экране (X11)
    	WallpaperDarken: float64,       // затемнение подложки 0..1
    	CopyOnSelect:    bool,          // копировать выделение в PRIMARY
    	MouseReporting:  bool,          // разрешить mouse reporting программам
    	Bell:            func(),        // сигнал BEL
    	TitleChanged:    func(string),  // заголовок от программы (OSC 0/2)
    }

Приоритет источников значений (флаги > окружение > конфиг > умолчания)
реализуется приложением (cterm), а не виджетом: виджет получает уже готовый
Config.

Клавиатура ----------

Поддерживаются: печатные символы (с учётом раскладки и IME), Enter, Backspace,
Tab/Shift+Tab, Esc, стрелки (в обычном и «прикладном» режиме DECCKM), Home/End,
PgUp/PgDn (в истории - прокрутка, в программе - как клавиши), Insert/Delete,
F1..F12, сочетания Ctrl+буква, Alt+буква.

Сочетания терминала (всегда наши, в программу не уходят):

    Ctrl+Shift+C   - копировать выделение в CLIPBOARD и PRIMARY
    Ctrl+Shift+V   - вставить из CLIPBOARD (с bracketed paste, если
                     программа включила режим 2004)
    Ctrl+Shift+A   - выделить всё (экран и историю)
    Ctrl+Shift+K   - очистить экран и историю
    Shift+PgUp/PgDn, Shift+Home/End - прокрутка истории
    Средняя кнопка мыши - вставить из X11 PRIMARY (Linux)

Мышь ----

Поведение зависит от того, что запросила программа:

  - программа не просила мышь: колесо прокручивает историю, левая кнопка
    выделяет текст (двойной клик - слово, тройной - строка, Ctrl/Alt+протяжка
    - прямоугольник, Shift+клик расширяет уже начатое выделение), выделение
    копируется в PRIMARY при отпускании (если CopyOnSelect); границы слова
    задаёт Config.WordSeparators;
  - программа включила mouse reporting (1000/1002/1003): нажатия, отпускания и
    движение уходят в программу в виде escape- последовательностей (SGR 1006 или
    X10). Прокрутка истории в этом режиме недоступна - так же ведут себя xterm и
    xfce4-terminal.

Мобильное представление -----------------------

Config.TouchScroll включает поведение планшета/телефона (как в Termux): протяжка
ОДНИМ пальцем (на десктопе - нажатой левой кнопкой мыши) ЛИСТАЕТ историю,
а не выделяет текст. Контент следует за пальцем 1:1, шаг - высота строки
(дробный остаток переносится). Выделение остаётся двойным (слово) и тройным
(строка) тапом, одиночный тап его снимает; Shift+клик и Ctrl/Alt+протяжка
работают как обычно. Если программа включила mouse reporting, жест уходит ей;
в альтернативном экране (vim/mc/htop) протяжка отправляет колесо или стрелки
вверх/вниз.

Псевдопрозрачность ------------------

Полноценный композитинг (альфа-канал окна) Fyne не поддерживает. Поэтому
используется «псевдопрозрачность»: один раз снимается снимок рабочего
стола (CaptureDesktop), при необходимости размывается и затемняется,
и рисуется под клетками терминала; фон темы накладывается с альфой Opacity.
Функция CaptureDesktop реализована для Linux/X11 (через xwd) и возвращает
ErrUnsupportedPlatform на прочих платформах - там подложку можно передать файлом
(cterm --wallpaper FILE).

Производительность ------------------

Кадр рисуется в image.RGBA и отдаётся Fyne как canvas.Raster. Кадр
перерисовывается не чаще, чем раз в кадр (FrameInterval), поэтому флуд вывода
(cat большого файла) не «съедает» CPU: движок разбирает поток, а рендер
объединяет изменения. Тяжёлые операции (растеризация глифов) кэшируются по
(руна, начертание).

Проверка --------

Пакет покрыт юнит-тестами (без X11: fyne.io/fyne/v2/test) и коридорными
прогонами под Xvfb (внешний harness) - с реальным bash, vim, htop, mc, dialog.

CONSTANTS

const (
	// ZoomStep - шаг изменения размера шрифта (≈10%).
	ZoomStep = 1.1
	// MinFontSize - минимальный размер шрифта в пунктах.
	MinFontSize = 6.0
	// MaxFontSize - максимальный размер шрифта в пунктах.
	MaxFontSize = 72.0
)
    Пределы и шаг масштаба шрифта (SPEC I10).

const (
	// MinUIScale - минимальный масштаб UI (0.1).
	MinUIScale = 0.1
	// MaxUIScale - максимальный масштаб UI (10).
	MaxUIScale = 10.0
)
    Пределы масштаба всего интерфейса (SPEC W2c).

const (
	// OpacityStep - шаг изменения прозрачности горячими клавишами (5%).
	OpacityStep = 0.05
	// MinOpacity - минимальная непрозрачность фона: 0 - фон полностью
	// прозрачный (видна только подложка/обои), 1 - непрозрачный.
	//
	// Шкала в интерфейсе - проценты непрозрачности 0..100% с шагом 5%.
	MinOpacity = 0.0
	// MaxOpacity - непрозрачный фон.
	MaxOpacity = 1.0
)
    Пределы и шаг псевдопрозрачности (SPEC W7).

const (
	// SyntheticBoldAuto - синтезировать только при отсутствии Bold-файла.
	SyntheticBoldAuto = "auto"
	// SyntheticBoldOn - синтезировать всегда.
	SyntheticBoldOn = "on"
	// SyntheticBoldOff - не синтезировать.
	SyntheticBoldOff = "off"
)
    Режимы синтетического жирного начертания (font.synthetic-bold).

const (
	// WheelScrollLines - сколько строк листает ОДИН щелчок колеса. Так
	// ведёт себя xfce4-terminal (VTE): шаг мелкий и предсказуемый, в
	// отличие от «пиксельного» шага обычных Fyne-виджетов, который на
	// терминале с историей выглядит как улетание на экраны вперёд.
	WheelScrollLines = 3
)
    Параметры прокрутки колесом мыши (баг 0215).

    Единицы события колеса: fyne.ScrollEvent.Scrolled - это «пиксели» Fyne, а НЕ
    строки. glfw-драйвер Fyne умножает деления GLFW (одно деление = один щелчок)
    на внутреннюю константу scrollSpeed: 25 на Linux/BSD/Windows и 10 на macOS.
    Поэтому дельту нельзя считать строками - её переводит в строки WheelLines.

const (
	// MinRatio - минимальная доля первого ребёнка.
	MinRatio = 0.1
	// MaxRatio - максимальная доля первого ребёнка.
	MaxRatio = 0.9

	// FallbackPaneID - идентификатор плитки для fail-open разбора
	// испорченного состояния (одна плитка 1x1).
	FallbackPaneID = PaneID("pane-1")
)
    Ограничения фракций (доля первого ребёнка): сплит не должен схлопывать
    сторону. Точный минимум в клетках применяется при перетаскивании границы
    (P3): там доля дополнительно ограничивается ClampRatio.

const (
	// PaneNumberScale - размер знака относительно клетки: равен шрифту
	// терминала (1.0), а не крупнее - иначе цифры выглядят чужеродно
	// (замечание пользователя 2026.11.20).
	PaneNumberScale = 1.0
	// PaneNumberMarginPx - минимальный отступ знака от правой/нижней
	// границы в пикселях. Должен быть БОЛЬШЕ половины толщины рамки
	// активной плитки (ActivePaneStroke) и запаса на курсив, иначе цифра
	// накладывается на границу и обрезается (баг 2026.11.20).
	PaneNumberMarginPx = 6
	// PaneNumberMinContrast - минимальный контраст знака к фону
	// (WCAG 2.1 SC 1.4.11, как у выделения).
	PaneNumberMinContrast = 3.0
	// PaneNumberAlpha - непрозрачность знака (0..255): знак заметен, но не
	// мешает читать содержимое под ним.
	PaneNumberAlpha = 0xd0
)
    Параметры знака номера плитки.

const (
	// CategoryEdit - правка и буфер обмена.
	CategoryEdit = "Edit"
	// CategoryView - вид и масштаб.
	CategoryView = "View"
	// CategoryScroll - прокрутка истории.
	CategoryScroll = "Scroll"
	// CategoryWindow - окно и полноэкранный режим.
	CategoryWindow = "Window"
	// CategoryTab - вкладки (действия приложения, SPEC U3).
	CategoryTab = "Tab"
	// CategoryLayout - раскладка окон: вкладки/плитки, сплиты, зум,
	// перемещение фокуса (SPEC U4/L5).
	CategoryLayout = "Layout"
	// CategoryApp - настройки и прочие действия приложения.
	CategoryApp = "Application"
)
    Категории действий (для меню и окна настроек).

const (
	// ScrollbarWidth - ширина полосы у правого края.
	ScrollbarWidth = 8.0

	// ScrollbarMinThumb - минимальная высота бегунка.
	ScrollbarMinThumb = 16.0

	// ScrollbarHideDelay - через сколько гаснет полоса в режиме auto.
	ScrollbarHideDelay = 1200 * time.Millisecond
)
    Параметры полосы прокрутки (единицы Fyne).

const (
	// TabBarScrollbarSize - тонкая полоса (мало вкладок, панель не
	// прокручивается): не закрывает низ кнопок вкладок (замечание
	// пользователя 2026.11.20).
	TabBarScrollbarSize = 4
	// TabBarScrollbarWide - толстая полоса, когда вкладок много и панель
	// прокручивается: за неё можно взяться мышью/пальцем (замечание
	// пользователя 2026.11.22, баг 0121). В компактном режиме полоса НЕ
	// утолщается: иначе её высота съедала экономию от компактной панели.
	TabBarScrollbarWide = 8
	// TabBarScrollbarAlpha - непрозрачность тонкой полосы (0..255).
	TabBarScrollbarAlpha = 0x88
	// TabBarScrollbarAlphaWide - непрозрачность толстой полосы.
	TabBarScrollbarAlphaWide = 0xC0
	// TabBarScrollbarAfter - число вкладок, после которого полоса
	// считается «широкой» (панель с большой вероятностью прокручивается).
	TabBarScrollbarAfter = 6
	// CompactPadScale - внутренние отступы вкладок в компактном режиме
	// (доля от темы: 0.34 от 2 px у cterm - доли пикселя, панель ниже без
	// ущерба для читаемости подписи).
	//
	// Кегль подписи компактный режим НЕ уменьшает: подпись вкладки должна
	// быть примерно равна шрифту терминала (требование пользователя
	// 2026.11.22, баг 0122) - иначе заголовки вкладок читаются хуже
	// текста в терминале. Панель становится ниже за счёт отступов,
	// иконок и высоты кнопок.
	CompactPadScale = 0.34
	// CompactIconScale - размер иконок (крестик, «+», «⋯») в компактном.
	CompactIconScale = 0.6
)
    Параметры полосы прокрутки и оформления панели вкладок (SPEC U3 п.2).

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
    Раскладка плашки вкладки (SPEC U3 п.2).

const (
	// MinTileCols - минимум колонок на плитку.
	MinTileCols = 2
	// MinTileRows - минимум строк на плитку.
	MinTileRows = 1
	// DefaultDivider - толщина разделителя между плитками (px).
	DefaultDivider = 4
	// DividerHit - минимальная зона захвата разделителя мышью (px,
	// SPEC U4/L4): видимая линия тоньше, но попасть по ней легко.
	DividerHit = 6
	// ActivePaneStroke - толщина рамки активной плитки (px). Рамка
	// рисуется в PaneInset, поэтому она тонкая: задача - обозначить
	// фокус, а не съесть место у текста.
	ActivePaneStroke = 1
	// PaneInset - ПОСТОЯННЫЙ отступ содержимого плитки от её края (px).
	// В этом отступе рисуется рамка активной плитки, поэтому символы у
	// края НИКОГДА не перекрываются (замечание пользователя 2026.11.21).
	// Отступ одинаков для активной и неактивной плитки, иначе содержимое
	// «прыгало» бы при смене фокуса.
	PaneInset = 2
	// GripSize - размер ручки перетаскивания активной плитки (px,
	// SPEC U4/L4): плитка тащится ТОЛЬКО за неё, чтобы не конфликтовать
	// с выделением текста в терминале (вопрос Q4 плана 0057).
	GripSize = 24
	// GripInset - отступ ручки от края плитки (px).
	GripInset = 2
)
    Минимумы и оформление плиток (SPEC U4/L4).

const (
	// TouchLongPressDelay - через сколько удержание включает выделение.
	TouchLongPressDelay = 500 * time.Millisecond

	// TouchLongPressSlop - допустимое движение до срабатывания (px):
	// больше - это протяжка (прокрутка), а не удержание.
	TouchLongPressSlop = 10.0

	// SelectionHandleHit - радиус хит-зоны ручки (логические px): тап-цель
	// не меньше 44x44 px (SPEC-MOBILE M10.4), поэтому 22 px радиуса.
	SelectionHandleHit = 22.0
)
    Параметры выделения пальцем (SPEC-TOUCH §5).

const CaptureTimeout = 5 * time.Second
    CaptureTimeout - предел ожидания xwd. Снимок экрана - синхронный запрос ко
    ВСЕМУ X-серверу (XGetImage корневого окна), и зависший X-сервер не должен
    подвешивать запуск терминала.

const CompactTitleLen = 12
    CompactTitleLen - сколько знаков заголовка видно в компактном режиме панели
    вкладок (SPEC U3 п.2).

const DefaultFontSize = 14
    DefaultFontSize - размер шрифта по умолчанию, пункты.

const DefaultMinTabs = 2
    DefaultMinTabs - сколько вкладок должно быть, чтобы панель появилась.

    При одном сеансе панель НЕ занимает место в окне (SPEC U3): это отличие от
    терминалов, которые всегда показывают полосу вкладок.

const FontDPI = 96.0
    loadFontSet загружает шрифты по настройкам FontConfig с учётом масштаба
    экрана: size - размер в пунктах, scale - коэффициент (device pixel ratio).
    Метрики fontSet получаются в ПИКСЕЛЯХ. FontDPI - разрешение, с которым
    растрируются глифы терминала: размер шрифта в конфигурации задан в ПУНКТАХ
    (font.size), а Fyne рисует и раскладывает в пикселях, поэтому em в px = size
    * FontDPI / 72.

    Константа экспортирована, чтобы приложение могло привести кегль подписи
    панели вкладок к шрифту терминала (баг 0122).

const FontHintDelay = 2 * time.Second
    FontHintDelay - сколько держится плашка при смене размера шрифта (SPEC W10).

const GripTranslucency = 0.55
    GripTranslucency - прозрачность иконки ручки плитки в покое.

    Ручка 2x2 - накладка поверх РАБОЧЕЙ ОБЛАСТИ терминала, поэтому иконка в
    покое полупрозрачна (не заслоняет вывод); при наведении становится полностью
    видимой и получает подсветку, как кнопки «+»/«⋯» панели вкладок (требование
    пользователя 2026.11.28, SPEC U4/L6b).

    ВАЖНО: в Fyne canvas.Image.Translucency 0 - НЕПРОЗРАЧНО, 1 - полностью
    прозрачно (обратная интуитивной шкала). Поэтому 0.55 - «чуть просвечивает»,
    а полностью видимая иконка - 0, а не 1 (прежнее 1.0 делало иконку невидимой,
    и при наведении кнопка выглядела «тусклой», баг 0236, третья итерация).

const MarkGrace = 400 * time.Millisecond
    MarkGrace - окно после подключения вкладки, в котором активность не
    помечается: перерисовка программы по SIGWINCH при переносе листа - не
    «пропущенный вывод» (баг 2026.11.20).

const ResizeHintDelay = 800 * time.Millisecond
    ResizeHintDelay - сколько держится плашка размера после последнего изменения
    размера (SPEC W9).

const TabTitleLen = 20
    TabTitleLen - сколько знаков заголовка видно на кнопке вкладки в обычном
    режиме.

    Полный заголовок (OSC 0/2 у оболочки - это «user@host: /длинный/путь»)
    занимал всю ширину окна: в панель влезало две вкладки, а активная (новая)
    уезжала за край прокрутки - «создал вкладку, ничего не изменилось» (баг
    0035). Полный заголовок остаётся в Tabs.Titles и в заголовке окна.

const TouchTarget = 48
    TouchTarget - минимальная сторона нажимаемой области для пальца (px):
    SPEC-MOBILE M4.3/M10.4 и WCAG 2.5.5 требуют не меньше 44 px; берём 48 - как
    у кнопки «⋮» в мобильном меню.

const WheelNotch = 25.0
    WheelNotch - дельта fyne.ScrollEvent.Scrolled на ОДИН щелчок колеса:
    glfw-драйвер Fyne умножает одно деление GLFW (1.0) на scrollSpeed = 25
    (internal/driver/glfw/scroll_speed_default.go). На macOS scrollSpeed
    другой - см. wheel_notch_darwin.go; значение сверяется стендом
    harness/wheel-scroll.sh (он падает, если Fyne поменяет единицы).


VARIABLES

var (
	// ErrNoTerminal - не передан движок терминала.
	ErrNoTerminal = errors.New("fyneterm: terminal is nil")
	// ErrNoSession - не передан источник ввода-вывода.
	ErrNoSession = errors.New("fyneterm: session is nil")
	// ErrUnsupportedPlatform - операция недоступна на этой платформе.
	ErrUnsupportedPlatform = errors.New("fyneterm: unsupported platform")

	// ErrNoWindow - окно текущего процесса не найдено на X-сервере
	// (на не-Linux платформах не возникает).
	ErrNoWindow = errors.New("fyneterm: window not found on display")

	// ErrBadIcon - файл иконки не PNG или неверного размера.
	ErrBadIcon = errors.New("fyneterm: bad window icon")
	// ErrNoDesktopWallpaper - обои рабочего стола не найдены: рабочее
	// окружение не сообщает путь к файлу обоев (или файл недоступен).
	ErrNoDesktopWallpaper = errors.New("fyneterm: desktop wallpaper not found")
	// ErrNoFont - не удалось найти ни одного моноширинного шрифта.
	ErrNoFont = errors.New("fyneterm: no usable monospace font")
	// ErrBadSize - недопустимый размер экрана (колонки/строки <= 0).
	ErrBadSize = errors.New("fyneterm: bad screen size")

	// ErrSessionClosed - сеанс уже закрыт (pty закрывается вместе с
	// вкладкой): операция с файлом терминала невозможна.
	ErrSessionClosed = errors.New("fyneterm: session closed")
	// ErrBadConfig - значение настройки вне допустимых пределов.
	ErrBadConfig = errors.New("fyneterm: bad config value")
)
    Ошибки пакета (сравнивать через errors.Is).

var (
	// ErrPaneNotFound - плитки с таким идентификатором нет в дереве.
	ErrPaneNotFound = errors.New("fyneterm: pane not found")

	// ErrLastPane - нельзя закрыть последнюю плитку (окно закрывается
	// целиком, как и с последней вкладкой).
	ErrLastPane = errors.New("fyneterm: last pane cannot be closed")

	// ErrBadLayout - некорректное дерево/пресет/сериализация.
	ErrBadLayout = errors.New("fyneterm: bad layout")

	// ErrBadPreset - неизвестное имя пресета сетки.
	ErrBadPreset = errors.New("fyneterm: bad layout preset")
)
    Ошибки модели раскладки.

var ErrBadBinding = fmt.Errorf("fyneterm: bad key binding")
    ErrBadBinding - строка сочетания не разбирается.


FUNCTIONS

func ActionLabel(key string) string
    ActionLabel возвращает КАНОНИЧЕСКУЮ (английскую) подпись действия.

    Английский текст - ключ перевода интерфейса (SPEC Q9): окно меню и настройки
    переводят подпись через lang.L в момент показа, а справка `cterm --help`
    печатает её как есть. Поэтому справка CLI не зависит от локали пользователя
    (doc/CODING-STANDARD.md: тексты справок английские), а интерфейс остаётся
    переводимым.

func CaptureDesktop() (image.Image, error)
    CaptureDesktop снимает снимок рабочего стола для псевдопрозрачности.

    Реализация для Linux/X11: вызывается утилита xwd (x11-apps) и разбирается
    формат XWD. На Wayland без XWayland снимок недоступен - в этом случае
    возвращается ошибка, и приложение может передать подложку файлом
    (Config.Wallpaper).

    ВНИМАНИЕ: в снимок попадают ВСЕ видимые окна, поэтому как подложка
    он годится только как явный выбор пользователя (--wallpaper screen).
    По умолчанию подложкой служат обои рабочего стола (DesktopWallpaper).

    Запрос ограничен CaptureTimeout: xwd читает весь экран через XGetImage,
    и на сбойном X-сервере/драйвере вызов может не вернуться.

func ClampRatio(ratio, min float64) float64
    ClampRatio ограничивает долю так, чтобы обе стороны были не меньше min (min
    в долях, 0..0.5); min <= 0 - ограничение MinRatio.

    NaN/Inf считаются серединой (0.5): они не должны «отравлять» дерево (их
    может дать деление на нулевой размер окна при перетаскивании).

func ClosePane(root Node, id PaneID) (Node, error)
    ClosePane закрывает плитку: место переходит соседу (родительский сплит
    схлопывается). Последнюю плитку закрыть нельзя - ErrLastPane (окно закрывает
    приложение, как с последней вкладкой).

func Count(root Node) int
    Count возвращает число плиток в дереве.

func Deserialize(data []byte) (Node, error)
    Deserialize разбирает дерево из JSON.

    Fail-open (SPEC U4/L9): при любой ошибке возвращается одна плитка 1x1
    (FallbackPaneID) ВМЕСТЕ с ошибкой - вызывающий пишет предупреждение в журнал
    и продолжает работу. Паники и «полудерева» нет.

func DesktopWallpaper() (string, error)
    DesktopWallpaper возвращает путь к файлу обоев рабочего стола.

    Нужен для псевдопрозрачности: подложкой должен быть ТОЛЬКО фон рабочего
    стола. Снимок экрана (CaptureDesktop) для этого не годится: в него попадают
    чужие окна, и при перетаскивании терминала подложка «замирает» вместе с их
    изображениями (баг cterm 0013).

    Источники перебираются по таблице wallpaperSources (см.
    desktop_sources_linux.go): сначала источник текущего сеанса, затем
    остальные. Если ничего не найдено - ErrNoDesktopWallpaper: вызывающий
    решает, что делать (предупредить и остаться без псевдопрозрачности либо
    взять снимок экрана).

func DesktopWallpaperStyle() (DesktopStyle, error)
    DesktopWallpaperStyle возвращает стиль раскладки обоев рабочего стола:
    подложка должна повторять именно то, как окружение рисует обои, иначе
    видимая под окном часть фона не совпадёт с настоящей.

    Источники стиля те же, что у файла обоев (desktop_sources_linux.go).
    Если стиль узнать не удалось - DesktopZoomed: заполнить экран безопаснее,
    чем оставить поля.

func EncodeKey(ev KeyEvent) []byte
    EncodeKey превращает событие в байты для программы.

    Возвращает nil, если событие не нужно передавать (например, неизвестная
    клавиша). Функция чистая: не зависит ни от виджета, ни от состояния процесса
    - это позволяет покрыть её табличными тестами.

func EncodeMouse(ev MouseEvent, modes vt.Modes) []byte
    EncodeMouse кодирует событие мыши в escape-последовательность.

    Поддерживаются: SGR (1006) - современный формат, и классический X10 (CSI M
    Cb Cx Cy). Возвращает nil, если режим мыши выключен или событие не требуется
    для текущего режима.

func Equalize(root Node)
    Equalize выравнивает все сплиты дерева (равные доли): двойной клик по
    разделителю и кнопка «Выровнять» (SPEC U4/L4).

func InitX11Threads() error
    InitX11Threads вызывает XInitThreads один раз ДО создания подключений Xlib
    (Fyne/GLFW или нашего слоя) и проверяет ненулевой возврат (аудит AUD-2-06).
    Без libX11 возвращает ErrUnsupportedPlatform.

func LayoutTreeFor(ids []PaneID, variant string) (Node, error)
    LayoutTreeFor строит дерево раскладки variant для плиток ids (порядок
    DFS сохраняется: ids[i] - i-я плитка в обходе). Пустой variant - первая
    раскладка для числа.

func LayoutVariantIndex(n int, variant string) int
    LayoutVariantIndex возвращает индекс варианта в списке для числа.

func LayoutVariants(n int) []string
    LayoutVariants возвращает имена раскладок для числа плиток (для >10 -
    эвристические auto-*). Первый вариант - по умолчанию.

func LoadWallpaper(path string) (image.Image, error)
    LoadWallpaper читает подложку из файла (PNG/JPEG/GIF).

func MovePane(root Node, from, to PaneID, zone DropZone) (Node, error)
    MovePane переносит плитку from к цели to (SPEC U4/L4).

    DropCenter - обмен местами (SwapPanes), остальные зоны - сплит цели в
    указанную сторону. Дерево не мутируется на месте: возвращается новый корень;
    при ошибке - исходный.

func NewBinding(key fyne.KeyName, mods Modifiers) (Binding, error)
    NewBinding собирает сочетание из клавиши и модификаторов.

    Нужно записи сочетания НАЖАТИЕМ (окно настроек, SPEC U2 п.7): виджет ловит
    клавишу и модификаторы, а в конфигурации сочетание должно выглядеть так же,
    как набранное руками. Поэтому результат проверяется обратным разбором:
    если строка не разбирается (клавиши нет в таблице имён), это не привязка,
    а ошибка.

    Отвергаются: пустая клавиша, сами модификаторы (Ctrl/Alt/Shift) и служебные
    клавиши без имени в конфигурации.

func NewTabs(cfg TabsConfig) (*Tabs, error)
    NewTabs создаёт пустой контейнер вкладок.

func NewTerminal(cfg Config) (*Terminal, error)
    NewTerminal создаёт виджет терминала.

    Если cfg.Session задан, виджет сразу начинает читать вывод программы.
    Ошибку шрифтов возвращает только при полной невозможности подобрать шрифт
    (обычно используется встроенный Go Mono).

func NewTiles(cfg TilesConfig) (*Tiles, error)
    NewTiles создаёт пустой контейнер плиток.

func PaneNumberColor(th vt.Theme) color.RGBA
    PaneNumberColor возвращает цвет знака номера для темы: акцент (курсор),
    доведённый до контраста PaneNumberMinContrast к фону (метрика WCAG).

func ParseBellMode(s string) (BellMode, error)
    ParseBellMode разбирает значение конфигурации (off|visual|audible|both).

func ParseBinding(s string) (Binding, error)
    ParseBinding разбирает строку сочетания: "Ctrl+Shift+C", "Shift+PageUp",
    "Ctrl+plus", "Ctrl+=", "F11".

    Регистр имён модификаторов не важен; допускаются синонимы Control/Ctrl,
    Meta/Alt, Option/Alt, Super/Win/Cmd/Command.

func ParseBindings(list []string) ([]Binding, error)
    ParseBindings разбирает список строк сочетаний (для конфигурации). Пустые
    строки пропускаются; ошибка содержит исходную строку.

func ParseCursorStyle(v string) (CursorStyle, error)
    ParseCursorStyle разбирает форму курсора ("" - negative, "program"/ "auto",
    "block", "negative", "underline", "bar"; регистр не важен). Пустая строка -
    block (умолчание терминала - прямоугольник, как в SPEC W4).

func ParseFontStyle(v string) (FontStyle, error)
    ParseFontStyle разбирает начертание шрифта ("regular"/"", "bold", "italic",
    "bold-italic"; псевдонимы normal/oblique/bolditalic/bi). Неизвестное
    значение - ошибка (fail-closed).

func ParsePreset(name string) (cols, rows int, err error)
    ParsePreset разбирает имя сетки "КолxСтр" (регистр не важен), например 2x2,
    3x2, 1x2. Границы: 1..8 в каждом измерении и не более 16 плиток.

func ParseScrollbarMode(s string) (ScrollbarMode, error)
    ParseScrollbarMode разбирает режим полосы прокрутки ("off", "auto",
    "always"; пустая строка - off).

func ParseSyntheticBold(v string) (string, error)
    ParseSyntheticBold проверяет режим синтетического жирного начертания ("" и
    "auto" - auto, "on"/"true"/"yes"/"1" - on, "off"/"false"/"no"/"0" - off).
    Неизвестное значение - ошибка (fail-closed).

func Preset(name string) (Node, error)
    Preset разворачивает сетку "КолxСтр" в дерево сплитов с равными долями (SPEC
    U4/L7). Плитки нумеруются pane-1..pane-N в порядке depth-first: 2x2 = H(0.5,
    V(0.5,p1,p2), V(0.5,p3,p4)) - как в плане.

func Serialize(root Node) ([]byte, error)
    Serialize кодирует дерево в JSON формата плана (§4.7):

        {"pane":{"id":"pane-1","title":"..."}}
        {"split":["H",0.5,<a>,<b>]}

func SetPrimaryLogger(log *xlog.Logger)
    SetPrimaryLogger задаёт журнал для сообщений о X11 PRIMARY.

func SetWindowIcon(data []byte) error
    SetWindowIcon ставит иконку главного окна в свойство _NET_WM_ICON
    (Linux/X11): её показывают панель задач, док-панель и заголовок окна.

    Иконка передаётся PNG-файлом: он декодируется здесь же и уменьшается
    до набора размеров. Значения _NET_WM_ICON - ARGB по 32 бита на точку,
    упакованные в младшие 32 бита long (историческая особенность ABI Xlib).

    Зачем сами, если у Fyne есть Window.SetIcon: Fyne 2.8 до X11 иконку не
    доносит (свойство остаётся пустым, панель задач показывает заглушку WM),
    поэтому ставим её напрямую через Xlib (SPEC W13). На других ОС Fyne
    справляется сам, там эта функция возвращает ErrUnsupportedPlatform.

func SetWindowIconByTitle(title string, data []byte) error
    SetWindowIconByTitle ставит _NET_WM_ICON вспомогательному окну процесса с
    заданным заголовком (окна настроек и справки).

    Иначе на панели задач у этих окон нет своей иконки, и WM показывает заглушку
    или масштабирует иконку приложения так, что знак «$_» пропадает (баг
    2026.11.20: «иконка cterm без $_»).

func SplitPane(root Node, target PaneID, o Orient, newID PaneID) (Node, error)
    SplitPane делит плитку target на сплит o с новой плиткой newID.

    Новая плитка - ВТОРОЙ ребёнок (справа/снизу), как «разбить вправо/вниз».
    Возвращается новый корень (дерево не мутируется на месте) и ошибка, если
    плитки нет или newID уже занят.

func StartPTY(opts PTYOptions) (Session, error)
    StartPTY запускает программу в псевдотерминале.

    Возвращает ErrUnsupportedPlatform на платформах без pty (Windows - см.
    session_windows.go).

func SwapPanes(root Node, a, b PaneID) error
    SwapPanes меняет плитки местами (drag&drop swap, SPEC U4/L5): узлы дерева
    остаются, меняются местами содержимое листьев (id и заголовок).

func Walk(root Node, fn func(*Pane) bool)
    Walk обходит плитки depth-first: порядок обхода = порядок вкладок при сборке
    обратно в панель (SPEC U4/L8). fn может остановить обход, вернув false.

func WheelLines(dy float64, acc *float64) int
    WheelLines переводит дельту колеса мыши dy (единицы fyne.ScrollEvent) в
    число строк прокрутки: один щелчок (WheelNotch единиц) - WheelScrollLines
    строк, как в xfce4-terminal/VTE.

    *acc - накопитель дробного остатка (состояние жеста, не самого виджета):
    плавное колесо и тачпад присылают дельты меньше щелчка, и без накопления
    такие события либо терялись бы, либо (при принудительном минимуме в одну
    строку) листали бы БЫСТРЕЕ обычного колеса. Смена направления начинает счёт
    заново - иначе первый обратный щелчок тратился бы на погашение остатка,
    и вид «залипал».

func WindowPosition() (int, int, error)
    WindowPosition возвращает позицию окна на экране (левый верхний угол
    клиентской области, пиксели экрана).

    Это те же координаты, в которых работает desktop.Window.RequestPosition:
    XMoveWindow запрашивает позицию клиентской области, и оконный менеджер
    ставит оформление вокруг неё (проверено на xfwm4). Сохранение и
    восстановление ровно одного и того же значения даёт стабильное положение
    окна при каждом запуске (SPEC C8).

func WindowPositionByTitle(title string) (int, int, error)
    WindowPositionByTitle возвращает позицию вспомогательного окна процесса с
    заданным заголовком (_NET_WM_NAME/WM_NAME), в пикселях экрана.

    Нужно, когда у процесса НЕСКОЛЬКО вспомогательных окон (настройки и
    справка): WindowPositionOfOther берёт «самое большое», и позиция одного окна
    сохранялась в геометрию другого (баг 2026.11.20).

func WindowPositionOfOther() (int, int, error)
    WindowPositionOfOther возвращает позицию окна процесса, отличного от
    главного (окно настроек), в пикселях экрана.

    Fyne позицию окна не отдаёт, а XID окна настроек приложению неизвестен:
    поэтому берём самое большое окно процесса, кроме главного (SPEC U2/C8).

func WindowScreenRect() (image.Rectangle, image.Rectangle, error)
    WindowScreenRect возвращает прямоугольник экрана и прямоугольник окна
    терминала в ПИКСЕЛЯХ экрана (Linux/X11, без CGO).

    Окно находится по свойству _NET_WM_PID (его ставит GLFW при создании окна):
    так подложка псевдопрозрачности выравнивается с настоящим фоном рабочего
    стола - видна та его часть, которая скрыта под окном, а не весь wallpaper,
    ужатый в окно.

func WindowStateOf() (WindowState, error)
    WindowState описывает состояние окна, которое сообщает оконный менеджер
    (_NET_WM_STATE). WindowStateOf возвращает состояние окна терминала
    (Linux/X11).

    Нужно, чтобы приложение не «подгоняло» размер развёрнутого окна под целые
    клетки: такой запрос WM отвергает, а Fyne считает его выполненным - канва и
    настоящее окно расходятся, и незакрытая область остаётся белой (баг 0018).


TYPES

type Action struct {
	// ID - стабильный идентификатор.
	ID ActionID

	// Label - подпись для меню и редактора клавиш (английский, SPEC Q7).
	Label string

	// Category - группа (CategoryEdit, CategoryTab, ...).
	Category string

	// Defaults - привязки по умолчанию.
	Defaults []Binding

	// Bindings - действующие привязки (после ApplyBindings).
	Bindings []Binding

	// Handler - что делать; nil - действие описано, но не реализовано.
	Handler func()

	// Enabled - доступность действия в текущем контексте; nil - всегда
	// доступно. Меню показывает недоступные пункты отключёнными (U1).
	Enabled func() bool
}
    Action - одно действие терминала: единый источник для горячих клавиш,
    контекстного меню, окна настроек и справки (SPEC U1-U2).

    Обработчик и признак доступности задаёт владелец реестра: встроенные
    действия привязывает к себе виджет (DefaultActions), действия приложения
    (вкладки, настройки) добавляет приложение.

func DefaultActions() []*Action
    DefaultActions возвращает встроенные действия терминала с привязками по
    умолчанию. Обработчики задаёт владелец реестра (виджет), потому что они
    работают с конкретным экземпляром Terminal.

type ActionID string
    ActionID - стабильный идентификатор действия терминала.

    Значения совпадают с именами полей секции keybindings в cterm.yaml, чтобы
    конфигурации оставались совместимыми.

const (
	// ActionCopy - скопировать выделение в CLIPBOARD и PRIMARY.
	ActionCopy ActionID = "copy"
	// ActionPaste - вставить из CLIPBOARD.
	ActionPaste ActionID = "paste"
	// ActionSelectAll - выделить экран и историю.
	ActionSelectAll ActionID = "select-all"
	// ActionClear - очистить экран и историю.
	ActionClear ActionID = "clear"
	// ActionScrollUp - история вверх на страницу.
	ActionScrollUp ActionID = "scroll-up"
	// ActionScrollDown - история вниз на страницу.
	ActionScrollDown ActionID = "scroll-down"
	// ActionScrollLineUp - история вверх на ОДНУ строку.
	ActionScrollLineUp ActionID = "scroll-line-up"
	// ActionScrollLineDown - история вниз на ОДНУ строку.
	ActionScrollLineDown ActionID = "scroll-line-down"
	// ActionScrollTop - к началу истории.
	ActionScrollTop ActionID = "scroll-top"
	// ActionScrollBottom - к «живому» экрану.
	ActionScrollBottom ActionID = "scroll-bottom"
	// ActionZoomIn - увеличить шрифт.
	ActionZoomIn ActionID = "zoom-in"
	// ActionZoomOut - уменьшить шрифт.
	ActionZoomOut ActionID = "zoom-out"
	// ActionZoomReset - вернуть размер шрифта из конфигурации.
	ActionZoomReset ActionID = "zoom-reset"
	// ActionOpacityUp - фон менее прозрачный.
	ActionOpacityUp ActionID = "opacity-up"
	// ActionOpacityDown - фон прозрачнее.
	ActionOpacityDown ActionID = "opacity-down"
	// ActionOpacityReset - вернуть стартовую прозрачность.
	ActionOpacityReset ActionID = "opacity-reset"
	// ActionFullScreen - переключить полноэкранный режим.
	ActionFullScreen ActionID = "fullscreen"
)
    Встроенные действия терминала.

type BaseWidget = widget.BaseWidget
    BaseWidget - базовый виджет Fyne (псевдоним для краткости).

type BellMode int
    BellMode - поведение терминала при получении символа BEL (0x07).

const (
	// BellVisual - визуальный звонок: краткая подсветка/инверсия фона
	// окна (по умолчанию).
	BellVisual BellMode = iota
	// BellOff - игнорировать BEL.
	BellOff
	// BellAudible - звуковой сигнал средствами платформы; если
	// платформенного слоя нет, остаётся визуальный звонок.
	BellAudible
	// BellBoth - визуальный и звуковой.
	BellBoth
)
    Режимы звонка (SPEC T13).

func (m BellMode) String() string
    String возвращает имя режима ("visual", "off", "audible", "both").

type Binding struct {
	// Key - клавиша Fyne (fyne.KeyC, fyne.KeyPageUp, ...).
	Key fyne.KeyName

	// Mods - модификаторы (Ctrl/Alt/Shift).
	Mods Modifiers
}
    Binding - одно сочетание клавиш: клавиша и модификаторы.

    Сочетания задаются строками в конфигурации ("Ctrl+Shift+C", "Shift+PageUp",
    "Ctrl+plus", "F11") и разбираются ParseBinding.

func (b Binding) Matches(key fyne.KeyName, mods Modifiers) bool
    Matches сообщает, что событие клавиши соответствует сочетанию.

func (b Binding) String() string
    String возвращает каноническое представление сочетания.

type BindingConflict struct {
	// Binding - спорное сочетание.
	Binding Binding

	// Actions - идентификаторы действий, претендующих на сочетание.
	Actions []ActionID
}
    BindingConflict - одно сочетание назначено нескольким действиям.

type Config struct {
	// Terminal - движок терминала (обязателен).
	Terminal *vt.Terminal

	// Session - источник вывода и приёмник ввода (обязателен для
	// интерактивной работы; без него виджет работает как «просмотрщик»).
	Session Session

	// Theme - цветовая тема. Нулевое значение - тема движка
	// (у нового терминала это "classic").
	Theme vt.Theme

	// Font - настройки шрифта.
	Font FontConfig

	// Scrollback - глубина истории в строках (0 - использовать значение
	// движка, отрицательное - отключить историю).
	Scrollback int

	// OpacitySet - Opacity задана явно, в том числе 0 (полностью
	// прозрачный фон). Нулевая конфигурация без этого признака означает
	// «не задано» - непрозрачный фон (обратная совместимость).
	OpacitySet bool

	// Opacity - псевдопрозрачность фона клеток: 1.0 - непрозрачный,
	// 0 - полностью прозрачный (SPEC W7).
	Opacity float64

	// Wallpaper - подложка для псевдопрозрачности (см. CaptureDesktop).
	Wallpaper image.Image

	// WallpaperMode - как раскладывается подложка (см. WallpaperMode).
	WallpaperMode WallpaperMode

	// WallpaperStyle - стиль раскладки обоев на экране (стили рабочего
	// стола: по центру, мозаикой, растянуть, вписать, заполнить).
	// Действует только для WallpaperDesktop.
	WallpaperStyle DesktopStyle

	// WindowRect - источник положения окна на экране (X11); nil -
	// положение неизвестно, и вырезается центральная часть фона.
	WindowRect WindowRectFunc

	// WallpaperDarken - затемнение подложки: 0 - без затемнения, 1 - чёрный фон.
	WallpaperDarken float64

	// WallpaperBlur - радиус размытия подложки в пикселях (0 - без размытия).
	WallpaperBlur int

	// OnToggleFullScreen вызывается по привязке fullscreen (F11):
	// виджет не управляет окном, переключение делает приложение.
	OnToggleFullScreen func()

	// OnOpacityChange вызывается после изменения псевдопрозрачности
	// горячими клавишами/методами виджета: приложение может догрузить
	// подложку, если прозрачность включили впервые (SPEC W7).
	OnOpacityChange func(opacity float64)

	// OSC52Policy - политика записи в буфер обмена по OSC 52 (SPEC S3):
	// "deny" (по умолчанию), "ask" (спросить хозяина через OSC52Ask) или
	// "allow". Пустая строка - совместимость: AllowOSC52=true -> allow.
	OSC52Policy string

	// Graphics - политика терминальной графики (SPEC IMG):
	// "all" (по умолчанию), "off", "sixel", "kitty", "iterm2" или список
	// через запятую. Пустая строка - "all".
	Graphics string

	// OSC52Ask вызывается при политике "ask": хозяин показывает
	// подтверждение и сам решает, писать ли в буфер обмена
	// (fyne.App.Clipboard). Виджет в этом случае буфер НЕ трогает.
	OSC52Ask func(text string)

	// AllowOSC52 - устаревший синоним OSC52Policy="allow".
	//
	// Deprecated: используйте OSC52Policy.
	AllowOSC52 bool

	// Backspace - код клавиши Backspace: 0 (0x7f, как в xterm) или 0x08
	// (как в VT100). Остальные значения считаются 0x7f.
	Backspace byte

	// CopyOnSelect - копировать выделение в X11 PRIMARY при отпускании
	// мыши (устаревший bool; явный CopyOnSelectTarget его перекрывает).
	CopyOnSelect bool

	// CopyOnSelectTarget - куда копировать выделение при отпускании:
	// auto/"" (legacy: CopyOnSelect true -> primary), off, primary,
	// clipboard или both. Значение задаёт cterm.yaml
	// terminal.copy-on-select-target.
	CopyOnSelectTarget string

	// WordSeparators - символы-разделители слов для двойного клика и
	// протяжки по словам (SPEC I5; как semantic_escape_chars в Alacritty
	// и wordDelimiters в Windows Terminal). Пустая строка - умолчание
	// defaultWordSeparators. Сами разделители в слово не входят.
	WordSeparators string

	// Scrollbar - полоса прокрутки истории у правого края (SPEC W12):
	// off (по умолчанию), auto (появляется при прокрутке и гаснет),
	// always. Нужна, когда у мыши нет колеса.
	Scrollbar ScrollbarMode

	// ScrollbarHideDelay - через сколько гаснет полоса в режиме auto
	// (0 - ScrollbarHideDelay, 1.2 с).
	ScrollbarHideDelay time.Duration

	// ScrollOnOutput - при новом выводе программы возвращаться к низу
	// (как «Scroll on output» в xfce4-terminal). По умолчанию ВЫКЛЮЧЕНО:
	// прокрученная история не должна «убегать» при фоновом выводе.
	ScrollOnOutput bool

	// PasteConfirm - необязательное подтверждение небезопасной вставки
	// (SPEC U8): вызывается для текста, у которого PasteRisks вернул
	// непустой список причин. nil - вставлять без вопросов. Возвращает
	// true - вставить, false - отменить (приложение может показать
	// диалог и позже вызвать PastedConfirmed).
	PasteConfirm func(text string, reasons []PasteRiskReason) bool

	// ScrollOnKeystrokeOff - НЕ возвращаться к низу при вводе (инверсия
	// ради умолчания «включено», как BracketedPasteOff): по умолчанию
	// любая клавиша возвращает к приглашению, как в xfce4-terminal
	// («Scroll on keystroke»).
	ScrollOnKeystrokeOff bool

	// BracketedPasteOff - не оборачивать вставку в ESC[200~..201~, даже
	// если программа включила режим 2004 (SPEC U2, «Совместимость»).
	//
	// Инверсия нужна ради умолчания: нулевое значение означает «как
	// просит программа» (штатное поведение), а выключают его только явно.
	BracketedPasteOff bool

	// MouseReporting - разрешить программам включать mouse reporting.
	MouseReporting bool

	// FocusOnPointer - плитка становится активной от действия указателя:
	// нажатие ЛКМ (в т.ч. когда жест стал выделением протяжкой) и колесо
	// над ней (SPEC U4). Так работают GNOME Terminal и Windows Terminal.
	//
	// false - фокус ставит только клик (Tapped), как в tmux (mouse=on) и
	// Terminator. Ctrl+колесо (масштаб UI) фокус не меняет ни в одном
	// режиме.
	//
	// Нулевое значение - false: библиотека не навязывает политику
	// хозяину, приложение выставляет умолчание явно (cterm включает).
	FocusOnPointer bool

	// DragToWheel - вертикальная ПРОТЯЖКА при включённом программой
	// отчёте мыши превращается в КОЛЕСО 64/65 (SPEC I14, SPEC-TOUCH T3):
	// полноэкранные TUI (pi, vim, mc, htop) листают содержимое именно
	// колесом, а drag-события используют для выделения. Так ведут себя
	// Android-терминалы (Termux). Включается приложением в мобильном
	// представлении (--mobile); без захвата мыши протяжка по-прежнему
	// листает историю (TouchScroll).
	DragToWheel bool

	// AlternateScrollOff - НЕ отправлять стрелки ↑/↓ в alternate screen,
	// когда колесо пришло без отчёта мыши (инверсия ради умолчания
	// «включено», как BracketedPasteOff): в less/man/vim без захвата
	// мыши истории нет, и колесо должно листать программу, как в
	// VTE/GNOME Terminal (xterm - DECSET 1007).
	AlternateScrollOff bool

	// TouchScroll - протяжка ОДНИМ пальцем (или нажатой левой кнопкой
	// мыши) по терминалу ЛИСТАЕТ ИСТОРИЮ, как в Termux/Android, а не
	// выделяет текст. Включается в мобильном представлении
	// (--mobile, SPEC-MOBILE M11a).
	//
	// Выделение при этом остаётся доступным двойным (слово) и тройным
	// (строка) тапом; Shift+клик и Ctrl/Alt-блок тоже работают -
	// они обрабатываются раньше протяжки. Если программа включила
	// отчёт мыши, жест уходит ей (прокрутка при этом не начинается),
	// как и колесо (см. Scrolled).
	TouchScroll bool

	// CursorStyle - форма курсора (auto/block/negative/underline/bar,
	// SPEC W4). Нулевое значение - auto (уважать DECSCUSR программы).
	CursorStyle CursorStyle

	// CursorBlink - мигать курсором. По умолчанию ВЫКЛЮЧЕНО: курсор
	// постоянный (мигание раздражает при чтении и на записи экрана,
	// SPEC W4); включается флагом --cursor-blink / terminal.cursor-blink.
	CursorBlink bool

	// Actions - реестр действий (хоткеи, меню, настройки). nil - виджет
	// создаст свой со встроенными действиями; приложение может передать
	// реестр со своими действиями (вкладки, настройки - SPEC U1-U3).
	Actions *Registry

	// Keybindings - настраиваемые сочетания клавиш; нулевое значение
	// заменяется DefaultKeybindings (см. normalize).
	Keybindings Keybindings

	// Log - журнал проекта (github.com/azorg/xlog). nil - молчать (SPEC Q8).
	Log *xlog.Logger

	// OnResize вызывается при каждом изменении размера виджета, даже
	// если сетка осталась прежней: по этой серии событий приложение
	// подгоняет окно под целые клетки после того, как пользователь
	// отпустил край окна (SPEC W11). Вызывается из раскладки, поэтому
	// менять окно/Canvas нужно отложенно (fyne.Do), иначе самодедлок.
	OnResize func()

	// OnGridChange вызывается после пересчёта сетки (например, чтобы
	// окно подогнало свой размер до целых клеток, SPEC W11).
	// Вызывается вне блокировок, из горутины раскладки.
	OnGridChange func(cols, rows int)

	// ResizeIndicator - показывать плашку с размером при изменении
	// размера окна (по умолчанию включено; см. SPEC W9).
	ResizeIndicator bool

	// ResizeHintDelay - сколько держать плашку после последнего ресайза
	// (0 - значение по умолчанию ResizeHintDelay).
	ResizeHintDelay time.Duration

	// FontHintDelay - сколько держать плашку при смене размера шрифта
	// (0 - значение по умолчанию FontHintDelay, 2 с).
	FontHintDelay time.Duration

	// FrameInterval - минимальный интервал между кадрами. 0 - рисовать
	// сразу (коалесинг делает флаг pending): иначе КАЖДАЯ нажатая клавиша
	// и её эхо отстают на этот интервал.
	FrameInterval time.Duration

	// Bell - вызывается при получении BEL (сигнал терминала). Может
	// вызываться из фоновой горутины чтения PTY: UI-действия оборачивайте
	// в fyne.Do (аудит AUD-2-32).
	Bell func()

	// TitleChanged - вызывается при смене заголовка программой (OSC 0/2).
	// Может вызываться из фоновой горутины чтения PTY: UI-действия
	// оборачивайте в fyne.Do (аудит AUD-2-32).
	TitleChanged func(string)

	// LinkClick - вызывается при Ctrl+клике по клетке (x, y в координатах
	// экрана). Возвращает true, если клик обработан (например, открыта
	// гиперссылка OSC 8): тогда выделение слова/строки не выполняется.
	// Приложение само решает, что делать (подтверждение + открытие).
	LinkClick func(x, y int) bool

	// SelectionChanged - вызывается при ВКЛЮЧЕНИИ (true) и ВЫКЛЮЧЕНИИ
	// (false) режима выделения пальцем (SPEC-TOUCH T4/T5). Приложение
	// показывает/скрывает плавающую панель действий; сама панель не
	// должна быть overlay Fyne (иначе ручки не потянуть).
	SelectionChanged func(active bool)

	// ContextMenu - вызывается, когда пользователь просит контекстное
	// меню терминала (SPEC U1): Shift+правая кнопка мыши всегда, обычная
	// правая - только когда программа не включила отчёт мыши.
	//
	// Позиция - в координатах ВИДЖЕТА (там, где нажали или где стоит
	// курсор при Shift+F10): абсолютные координаты знает только
	// приложение. nil - меню нет, правая кнопка уходит программе как
	// обычное событие мыши.
	ContextMenu func(*Terminal, fyne.PointEvent)

	// BellMode - что делать при получении BEL (SPEC T13).
	// Нулевое значение - BellVisual.
	BellMode BellMode
}

func DefaultConfig() Config

type CursorStyle int
    CursorStyle - форма курсора терминала (SPEC W4).

const (
	// CursorAuto - как просит программа (DECSCUSR); без запроса - блок.
	// В конфигурации имя "program" (псевдоним "auto") - это НЕ детект ОС.
	CursorAuto CursorStyle = iota
	// CursorBlock - прямоугольник-рамка (как раньше).
	CursorBlock
	// CursorNegative - «негативный» блок как в xfce4-terminal: клетка под
	// курсором инвертируется (фон = цвет текста темы, символ - цветом
	// фона). Не зависит от цветов программы в клетке.
	CursorNegative
	// CursorUnderline - подчёркивание (DECSCUSR 3/4).
	CursorUnderline
	// CursorBar - вертикальная черта (DECSCUSR 5/6).
	CursorBar
)
    Формы курсора.

func (s CursorStyle) String() string
    String возвращает имя формы курсора для конфигурации.

type DesktopStyle int
    DesktopStyle - стиль раскладки обоев рабочего стола (значения XFCE:
    xfdesktop image-style).

const (
	// DesktopTiled - мозаика без масштабирования.
	DesktopTiled DesktopStyle = iota
	// DesktopCentered - по центру без масштабирования.
	DesktopCentered
	// DesktopStretched - растянуть на весь экран без сохранения пропорций.
	DesktopStretched
	// DesktopScaled - вписать целиком (пропорции сохранены, поля по краям).
	DesktopScaled
	// DesktopZoomed - заполнить экран (пропорции сохранены, края обрезаны).
	DesktopZoomed
)
    Стили раскладки обоев (как в xfdesktop: 0..5).

func DesktopStyleFromXFCE(style int) DesktopStyle
    DesktopStyleFromXFCE переводит значение image-style из xfconf (0..5) в стиль
    раскладки. Неизвестное значение - DesktopZoomed: заполнить экран безопаснее,
    чем оставить пустые поля.

func (s DesktopStyle) String() string
    String возвращает имя стиля раскладки обоев.

type DropZone int
    DropZone - куда отпущена перетаскиваемая плитка (SPEC U4/L4).

const (
	// DropCenter - на другую плитку: обмен местами (swap).
	DropCenter DropZone = iota
	// DropLeft/DropRight - сплит целью влево/вправо (вертикальная граница).
	DropLeft
	DropRight
	// DropTop/DropBottom - сплит целью вверх/вниз.
	DropTop
	DropBottom
)
    Зоны приёма плитки при перетаскивании.

func DropZoneAt(x, y, w, h float64) DropZone
    DropZoneAt возвращает зону приёма по точке (x,y) внутри прямоугольника w x
    h: края (четверть стороны) - сплит, середина - swap.

    Углы относятся к ближайшей стороне: так перетаскивание в угол не «угадывает»
    между двумя сплитами.

func (z DropZone) String() string
    String возвращает имя зоны (для журнала/тестов).

type FontConfig struct {
	// Family - семейство шрифта ("monospace", "DejaVu Sans Mono",
	// "JetBrains Mono", ...). Пустая строка - системный моноширинный по
	// умолчанию.
	Family string `yaml:"family,omitempty" json:"family,omitempty"`

	// File - явный путь к файлу шрифта (ttf/otf). Перекрывает Family.
	File string `yaml:"file,omitempty" json:"file,omitempty"`

	// SyntheticBold - синтетическое жирное начертание (SPEC W2a):
	//   "auto" (умолчание) - синтезировать, только если в системе нет
	//      настоящего Bold-файла (fontconfig отдаёт тот же файл);
	//   "on"  - всегда утолщать двойной отрисовкой (как Pango/VTE);
	//   "off" - никогда: используется только реальное начертание.
	SyntheticBold string `yaml:"synthetic-bold,omitempty" json:"synthetic-bold,omitempty"`

	// Style - базовое начертание обычного текста: "regular" (умолчание),
	// "bold", "italic", "bold-italic" (SPEC W2a). Атрибуты программы
	// (bold/italic из SGR) применяются ПОВЕРХ: жирный базовый шрифт +
	// жирный атрибут дают жирное начертание, обычный текст - тоже жирный.
	Style string `yaml:"style,omitempty" json:"style,omitempty"`

	// Size - размер в пунктах (pt). По умолчанию 13.
	Size float64 `yaml:"size,omitempty" json:"size,omitempty"`

	// Zoom - дополнительный масштаб (1.0 - как задано в Size).
	Zoom float64 `yaml:"zoom,omitempty" json:"zoom,omitempty"`

	// LineSpacing - дополнительный межстрочный интервал в пикселях.
	// Увеличивает высоту клетки; при значении > 0 вертикальные штрихи
	// псевдографики (│, █) перестают смыкаться между строками.
	LineSpacing float64 `yaml:"line-spacing,omitempty" json:"line-spacing,omitempty"`
}
    FontConfig - настройки шрифта терминала.

func DefaultFontConfig() FontConfig
    DefaultFontConfig возвращает настройки шрифта по умолчанию.

    14 pt - как в типовом xfce4-terminal; при системном моноширинном шрифте
    это клетка 11x22 px, при Terminus (TTF) - 9x20 px (высота клетки -
    ascent+descent шрифта без межстрочного зазора, чтобы псевдографика не
    рвалась между строками).

type FontStyle int
    FontStyle - базовое начертание терминала (SPEC W2a).

const (
	FontRegular FontStyle = iota
	FontBold
	FontItalic
	FontBoldItalic
)
    Начертания базового шрифта.

func (s FontStyle) Bold() bool
    Bold сообщает, что начертание жирное (или жирный курсив).

func (s FontStyle) Italic() bool
    Italic сообщает, что начертание курсивное (или жирный курсив).

func (s FontStyle) String() string
    String возвращает строку начертания.

type KeyEvent struct {
	// Name - имя клавиши Fyne (fyne.KeyEnter, fyne.KeyUp, ...).
	Name fyne.KeyName

	// Rune - печатный символ (для TypedRune), 0 - нет.
	Rune rune

	// Mod - модификаторы.
	Mod Modifiers

	// AppCursor - программа включила «прикладной» режим клавиш (DECCKM):
	// стрелки и Home/End кодируются через SS3 (ESC O ...).
	AppCursor bool

	// Backspace - код клавиши Backspace (0 - 0x7f, как в xterm; 0x08 -
	// как в VT100; иное значение игнорируется).
	Backspace byte
}
    KeyEvent - клавиатурное событие в терминах терминала.

type Keybindings struct {
	// ZoomIn - увеличить шрифт (по умолчанию Ctrl+plus, Ctrl+equal,
	// Ctrl+Shift+equal).
	ZoomIn []Binding

	// ZoomOut - уменьшить шрифт (Ctrl+minus).
	ZoomOut []Binding

	// ZoomReset - вернуть размер шрифта из конфигурации (Ctrl+0).
	ZoomReset []Binding

	// FullScreen - переключить полноэкранный режим (F11).
	FullScreen []Binding

	// OpacityUp - сделать фон менее прозрачным (Ctrl+Shift+period).
	OpacityUp []Binding

	// OpacityDown - сделать фон прозрачнее (Ctrl+Shift+comma).
	OpacityDown []Binding

	// OpacityReset - вернуть прозрачность, с которой терминал запущен
	// (Ctrl+Shift+;).
	OpacityReset []Binding

	// Copy - скопировать выделение в CLIPBOARD и PRIMARY (Ctrl+Shift+C).
	Copy []Binding

	// Paste - вставить из CLIPBOARD (Ctrl+Shift+V).
	Paste []Binding

	// SelectAll - выделить экран и историю (Ctrl+Shift+A).
	SelectAll []Binding

	// Clear - очистить экран и историю (Ctrl+Shift+K).
	Clear []Binding

	// ScrollLineUp - история вверх на одну СТРОКУ (Shift+Up).
	ScrollLineUp []Binding
	// ScrollLineDown - история вниз на одну СТРОКУ (Shift+Down).
	ScrollLineDown []Binding
	// ScrollUp - прокрутить историю вверх на страницу (Shift+PageUp).
	ScrollUp []Binding

	// ScrollDown - прокрутить историю вниз на страницу (Shift+PageDown).
	ScrollDown []Binding

	// ScrollTop - перейти к началу истории (Shift+Home).
	ScrollTop []Binding

	// ScrollBottom - вернуться к «живому» экрану (Shift+End).
	ScrollBottom []Binding

	// Layout-действия (SPEC U4/L5): раскладка tabs<->tiles, сплиты,
	// зум и перемещение фокуса. Применяет приложение (Tiles), поэтому
	// виджет их сам не обрабатывает.
	LayoutTile        []Binding
	LayoutSplitH      []Binding
	LayoutSplitV      []Binding
	LayoutZoom        []Binding
	LayoutCycle       []Binding
	LayoutResizeLeft  []Binding
	LayoutResizeRight []Binding
	LayoutResizeUp    []Binding
	LayoutResizeDown  []Binding
	LayoutFocusLeft   []Binding
	LayoutFocusRight  []Binding
	LayoutFocusUp     []Binding
	LayoutFocusDown   []Binding
	LayoutEqualize    []Binding
}

func DefaultKeybindings() Keybindings
    DefaultKeybindings возвращает сочетания по умолчанию - такие же, как в
    привычных Linux-терминалах.

    Источник умолчаний - DefaultActions (registry.go): одно описание действия на
    всех потребителей (горячие клавиши, контекстное меню, окно настроек - SPEC
    U1-U2).

func (k Keybindings) String() string
    String возвращает сочетания через запятую (для --showconf и логов).

type Layout struct {
	// Root - дерево плиток (nil - раскладки нет).
	Root Node
	// Active - активная плитка (фокус клавиатуры).
	Active PaneID
	// Zoomed - плитка, развёрнутая на всё окно ("" - зум выключен).
	Zoomed PaneID
}
    Layout - раскладка окна: дерево, активная и зум-плитка (SPEC U4/L6).

    В режиме вкладок дерево вырождено (одна плитка на окно), но та же структура:
    переход tabs<->tiles не теряет терминалы (P5).

func NewLayout(root Node) *Layout
    NewLayout создаёт раскладку с активной первой плиткой.

func (l *Layout) Unzoom()
    Unzoom снимает зум (плитка остаётся активной).

func (l *Layout) Visible() []*Pane
    Visible возвращает плитки, которые надо показать: при зуме - только
    зум-плитку, иначе все (в порядке depth-first).

func (l *Layout) Zoom(id PaneID) error
    Zoom переключает зум плитки (SPEC U4/L6): повторный вызов для той же плитки
    возвращает раскладку.

type MenuEntry struct {
	// Label - подпись пункта (переводимая).
	Label string

	// Shortcut - сочетание клавиш для правой колонки (пусто - колонки нет).
	Shortcut string

	// Action - что выполнить при выборе. nil у пункта-подменю.
	Action func()

	// Disabled - пункт виден, но недоступен (не скрывается молча).
	Disabled bool

	// Separator - горизонтальная линия вместо пункта.
	Separator bool

	// Children - подменю (один уровень).
	Children []MenuEntry
}
    MenuEntry - пункт меню приложения (SPEC U1).

    Подпись и сочетание клавиш - РАЗНЫЕ поля: штатное меню Fyne рисует их в две
    колонки (подпись слева, сочетание справа), поэтому сочетания не «пляшут»
    вместе с длиной подписи.

type Modifiers struct {
	// Ctrl - нажат Control (или Command на macOS - см. ShortcutDefault).
	Ctrl bool

	// Alt - нажат Alt (Option).
	Alt bool

	// Shift - нажат Shift.
	Shift bool

	// Super - нажат Super (Windows - Win, macOS - Command).
	// Сочетания с Super не кодируются в терминальные последовательности:
	// это локальные действия приложения/оконного менеджера.
	Super bool
}
    Modifiers - состояние модификаторов клавиатуры.

    Fyne не передаёт модификаторы в KeyEvent: он присылает отдельные события
    нажатия/отпускания самих клавиш-модификаторов (desktop.KeyControlLeft и
    т.п.), поэтому виджет их отслеживает.

type MouseEvent struct {
	// X, Y - координаты в клетках (0-based).
	X, Y int

	// Button - кнопка: 0 - левая, 1 - средняя, 2 - правая,
	// 64 - колесо вверх, 65 - колесо вниз (значения xterm).
	Button int

	// Release - событие отпускания кнопки.
	Release bool

	// Motion - событие движения (при drag/any-режимах).
	Motion bool

	// Alt, Ctrl, Shift - модификаторы.
	Mod Modifiers
}
    MouseEvent - событие мыши для передачи программе.

type NewPaneFactory func(id PaneID, title string, cols, rows int) (*Terminal, error)
    NewPaneFactory создаёт терминал с НОВЫМ сеансом для восстановленной плитки
    (сеансы в состоянии не сохраняются, SPEC U4 §4.7).

type Node interface {
	// Has unexported methods.
}
    Node - узел дерева раскладки: *Pane или *Split.

func TreeFromItems(items []PaneItem, preset string) Node
    TreeFromItems строит дерево раскладки для листов (SPEC U4/L2/L7).

    Если пресет задан и его число плиток совпадает с числом листов,
    берётся форма пресета (2x2, 3x2, ...); иначе - равные вертикальные колонки.
    Идентификаторы и заголовки листов сохраняются в порядке depth-first.

type Orient int
    Orient - ориентация сплита.

const (
	// SplitH - дети слева/справа (вертикальная граница), ratio - доля
	// левого ребёнка.
	SplitH Orient = iota
	// SplitV - дети сверху/снизу (горизонтальная граница), ratio - доля
	// верхнего ребёнка.
	SplitV
)
    Ориентации сплита.

func (o Orient) String() string
    String возвращает "H" или "V" (формат сериализации).

type PTYOptions struct {
	// Command - путь к программе; пустая строка - использовать Shell.
	Command string

	// Args - аргументы программы.
	Args []string

	// Env - окружение; nil - унаследовать текущее (с добавлением TERM).
	Env []string

	// Dir - рабочий каталог; пустая строка - текущий.
	Dir string

	// Cols, Rows - начальный размер псевдотерминала в знаках.
	Cols, Rows int

	// Login - запустить как login-shell (argv[0] с префиксом "-").
	Login bool

	// Term - значение переменной TERM (по умолчанию xterm-256color).
	Term string
}
    PTYOptions - параметры запуска процесса в псевдотерминале.

type Pane struct {
	// ID - идентификатор плитки (стабилен между запусками).
	ID PaneID
	// Title - пользовательский заголовок (пусто - из OSC/процесса).
	Title string
}
    Pane - лист дерева: одна плитка (независимый терминал со своим pty).

func FindPane(root Node, id PaneID) (*Pane, bool)
    FindPane ищет плитку по идентификатору.

func NewLeaf(id PaneID) *Pane
    NewLeaf создаёт плитку. Пустой id заменяется на FallbackPaneID.

func Panes(root Node) []*Pane
    Panes возвращает плитки в порядке обхода depth-first.

type PaneID string
    PaneID - стабильный идентификатор плитки (порядок и заголовки в состоянии
    сохраняются по нему).

type PaneItem struct {
	// ID - идентификатор плитки (стабилен в пределах сеанса).
	ID PaneID
	// Title - видимый заголовок (OSC/процесс/переименование).
	Title string
	// OSCTitle - заголовок, присланный ПРОГРАММОЙ (OSC 0/2), "" - не было.
	// Нужен, чтобы при переносе плитки в вкладки не «заморозить» имя
	// процесса как OSC-заголовок (баг 2026.11.20: в новой вкладке
	// показывалось «bash» вместо заголовка оболочки).
	OSCTitle string
	// Terminal - движок терминала (своя история и режимы).
	Terminal *vt.Terminal
	// Widget - виджет Fyne.
	Widget *Terminal
	// Session - pty/pipe сеанс (НЕ закрывается при переносе).
	Session Session
}
    PaneItem - лист раскладки, переносимый между Tabs и Tiles.

    Terminal/Widget/Session обязательны (nil-виджет пропускается).

type PasteOutcome int
    PasteOutcome - исход попытки вставки из CLIPBOARD (аудит AUD-2-07): пустой
    буфер, вставлено или отложено/заблокировано (диалог).

const (
	// PasteEmpty - буфер пуст (Ctrl+V можно отправить программе).
	PasteEmpty PasteOutcome = iota
	// PasteInserted - текст вставлен (или уже обработан pasteRaw).
	PasteInserted
	// PastePending - открыт диалог/вставка заблокирована/сеанса нет.
	PastePending
)
type PasteRiskReason string
    PasteRiskReason - причина, по которой вставка текста считается небезопасной
    (SPEC U8): такой текст похож на команды, которые могут выполниться сразу
    после вставки.

const (
	// PasteRiskMultiline - несколько непустых строк: вставка в shell
	// выполнит их все, включая случайно скопированные.
	PasteRiskMultiline PasteRiskReason = "multiline"
	// PasteRiskTrailingNewline - текст заканчивается переводом строки:
	// последняя команда выполнится без возможности поправить.
	PasteRiskTrailingNewline PasteRiskReason = "trailing-newline"
	// PasteRiskPrivileged - строка начинается с sudo/su/doas (с учётом
	// пробелов): привилегированная команда.
	PasteRiskPrivileged PasteRiskReason = "privileged-command"
	// PasteRiskControlChars - есть управляющие символы (не \t/\n/\r),
	// которые терминал передаст программе.
	PasteRiskControlChars PasteRiskReason = "control-characters"
)
func PasteRisks(text string) []PasteRiskReason
    PasteRisks анализирует вставляемый текст и возвращает причины, по которым
    вставку стоит подтвердить (SPEC U8, «небезопасная вставка»). Пустой срез -
    текст безопасен.

    Эвристика намеренно простая и предсказуемая (fail-closed - при сомнении
    показать диалог, а не вставить молча):
      - несколько непустых строк (многострочная вставка);
      - текст заканчивается \n или \r (команда выполнится сразу);
      - строка начинается с sudo/su/doas/pkexec;
      - управляющие символы (ESC, ^C и т.п.), которые нельзя набрать случайно
        при копировании обычного текста.

type PipeSession struct {
	// Has unexported fields.
}
    PipeSession - сеанс без процесса, построенный на каналах.

    Предназначен для тестов виджета и для встраивания: приложение само пишет
    «вывод программы» через Feed и читает ввод пользователя через Input, поэтому
    не нужно ни pty, ни дочерний процесс.

func NewPipeSession(cols, rows int) *PipeSession
    NewPipeSession создаёт сеанс с заданным начальным размером экрана.

func (s *PipeSession) Close() error
    Close реализует Session.

func (s *PipeSession) Feed(b []byte)
    Feed отправляет «вывод программы» в терминал.

func (s *PipeSession) Input() io.Reader
    Input возвращает поток ввода, который записал терминал.

func (s *PipeSession) Read(p []byte) (int, error)
    Read реализует Session.

func (s *PipeSession) Resize(cols, rows int) error
    Resize реализует Session.

func (s *PipeSession) SetSizeHandler(f func(cols, rows int))
    SetSizeHandler задаёт обработчик изменения размера (для тестов).

func (s *PipeSession) Size() (cols, rows int)
    Size возвращает последний известный размер.

func (s *PipeSession) Wait() error
    Wait реализует Session (для сеанса без процесса всегда nil).

func (s *PipeSession) Write(p []byte) (int, error)
    Write реализует Session: ввод пользователя (то, что набрал терминал) уходит
    приложению через Input.

    ВНИМАНИЕ: раньше здесь был s.pw (поток ВЫВОДА программы): набранное
    эхо-отображалось терминалом, а в Input() не попадало вообще - приложение не
    получало ввод (баг 0048).

type ProcessSession interface {
	// ProcInfo возвращает имя foreground-процесса и его рабочий каталог.
	ProcInfo() (proc.Info, error)
}
    ProcessSession - необязательный интерфейс сеанса: сведения о
    foreground-процессе для заголовка вкладки (SPEC U3 п.7).

    Реализуется pty-сеансом (Linux); сеансы без процесса (PipeSession,
    тестовые заглушки) интерфейс не реализуют - виджет вернёт
    proc.ErrUnsupportedPlatform, и заголовок останется прежним.

type Registry struct {
	// Has unexported fields.
}
    Registry - реестр действий терминала.

    Один экземпляр на окно/приложение: виджет добавляет в него встроенные
    действия (если их ещё нет), приложение - свои (вкладки, настройки).
    Все привязки хранятся здесь, поэтому редактор клавиш (U2) и контекстное меню
    (U1) работают с одним источником истины.

func NewRegistry() *Registry
    NewRegistry создаёт пустой реестр действий.

func (r *Registry) Add(a *Action) *Action
    Add добавляет действие. Повторное добавление с тем же ID заменяет описание
    (так приложение может переопределить подпись или обработчик, например в
    тестах), но сохраняет уже заданные привязки, если у нового описания они
    пусты.

func (r *Registry) All() []*Action
    All возвращает действия в порядке добавления.

func (r *Registry) ApplyBindings(spec map[ActionID][]Binding) error
    ApplyBindings применяет привязки из конфигурации: непустой список заменяет
    привязки действия, пустой отключает его, nil - оставить по умолчанию.
    Неизвестное действие - ошибка (fail-closed).

func (r *Registry) ByCategory(category string) []*Action
    ByCategory возвращает действия категории (порядок - как в реестре).

func (r *Registry) Conflicts() []BindingConflict
    Conflicts возвращает конфликты привязок: одно сочетание на несколько
    действий (редактор клавиш не даёт такое сохранить, SPEC U2 п.7).

func (r *Registry) Dispatch(key fyne.KeyName, mods Modifiers) bool
    Dispatch выполняет действие, привязанное к нажатию клавиши с модификаторами.
    Возвращает true, если сочетание поглощено терминалом.

func (r *Registry) DispatchShortcut(sc *desktop.CustomShortcut) bool
    DispatchShortcut выполняет действие для сочетания Fyne.

func (r *Registry) Enabled(id ActionID) bool
    Enabled сообщает, доступно ли действие сейчас.

func (r *Registry) Get(id ActionID) *Action
    Get возвращает действие по идентификатору.

func (r *Registry) Has(id ActionID) bool
    Has сообщает, зарегистрировано ли действие.

func (r *Registry) Invoke(id ActionID) bool
    Invoke выполняет действие. Возвращает false, если действие неизвестно или
    недоступно.

func (r *Registry) ResetBindings()
    ResetBindings возвращает все действия к привязкам по умолчанию.

func (r *Registry) SetBindings(id ActionID, list []Binding) error
    SetBindings заменяет действующие привязки действия.

type ScrollbarMode int
    ScrollbarMode - показывать ли полосу прокрутки истории (SPEC W12).

    Полоса нужна, когда у мыши нет колеса: историю можно тянуть бегунком.

const (
	// ScrollbarOff - не показывать (по умолчанию: вид терминала не
	// меняется без явного включения).
	ScrollbarOff ScrollbarMode = iota

	// ScrollbarAuto - появляется при прокрутке/наведении и гаснет через
	// ScrollbarHideDelay, когда история не прокручена.
	ScrollbarAuto

	// ScrollbarAlways - видна всегда, пока есть история.
	ScrollbarAlways
)
    Режимы полосы прокрутки.

func (m ScrollbarMode) String() string
    String возвращает имя режима (для конфигурации и журнала).

type Session interface {
	// Reader отдаёт вывод программы (байты escape-последовательностей).
	io.Reader

	// Writer принимает ввод пользователя для программы.
	io.Writer

	// Close завершает сеанс (закрывает pty/процесс).
	io.Closer

	// Resize сообщает программе новый размер экрана в знаках.
	Resize(cols, rows int) error

	// Wait ожидает завершения программы и возвращает ошибку её
	// завершения (nil - успешное завершение).
	Wait() error
}
    Session - источник вывода и приёмник ввода для терминала.

    Session абстрагирует процесс в псевдотерминале: всё, что делает виджет -
    читает из него вывод, пишет ввод и сообщает новый размер экрана. Реализации:
    PTY (Linux/macOS/BSD, см. StartPTY), Windows (см. session_windows.go) и
    PipeSession (для тестов и встраивания без процесса).

type Split struct {
	// Orient - H (слева/справа) или V (сверху/снизу).
	Orient Orient
	// Ratio - доля A в 0..1 (H: ширина, V: высота).
	Ratio float64
	// A, B - дети (A - левый/верхний).
	A, B Node
}
    Split - внутренний узел: два ребёнка и доля первого.

func NewSplit(o Orient, ratio float64, a, b Node) *Split
    NewSplit создаёт сплит: ratio ограничивается [MinRatio, MaxRatio].

    Дети обязательны: неполный сплит - ошибка программиста, но паника запрещена
    (CODING-STANDARD): возвращается nil, а вызывающий проверяет результат
    (SplitPane/Deserialize такого не создают).

type TabBarPosition int
    TabBarPosition - положение панели вкладок.

const (
	// TabBarTop - панель сверху (по умолчанию).
	TabBarTop TabBarPosition = iota

	// TabBarBottom - панель снизу.
	TabBarBottom
)
    Положения панели вкладок.

type Tabs struct {
	// Has unexported fields.
}
    Tabs - контейнер вкладок терминала (SPEC U3).

    Каждая вкладка - независимый сеанс (движок vt.Terminal, pty, виджет,
    история, режимы). Панель вкладок скрывается, пока вкладок меньше MinTabs:
    при одном сеансе она не занимает место в окне.

func (t *Tabs) Active() *Terminal
    Active возвращает активный виджет терминала (nil - вкладок нет).

func (t *Tabs) ActiveIndex() int
    ActiveIndex возвращает индекс активной вкладки (-1 - вкладок нет).

func (t *Tabs) ActiveTerminal() *vt.Terminal
    ActiveTerminal возвращает активный движок (nil - вкладок нет).

func (t *Tabs) AttachAll(items []PaneItem) error
    AttachAll принимает листы (обратный переход tiles->tabs): вкладки идут в
    порядке DFS, сеансы не пересоздаются.

func (t *Tabs) AttachTab(term *vt.Terminal, widget *Terminal,
	sess Session) (int, error)
    AttachTab добавляет УЖЕ созданную вкладку (движок, виджет, сеанс).

    Нужен приложению для первой вкладки: окно должно получить окончательный
    размер до старта процесса (баг 0001), поэтому первый виджет и сеанс
    создаются снаружи, а контейнер их принимает.

func (t *Tabs) BarSize() fyne.Size
    BarSize возвращает размер панели вкладок (нулевой, если панель скрыта).

    Приложению нужен он при подгонке размера окна: видимая панель занимает
    место, и целевой размер окна = сетка + панель, иначе при появлении панели у
    активной вкладки пропадали бы строки.

func (t *Tabs) CloseActive() error
    CloseActive закрывает активную вкладку без подтверждения.

    Используется, когда согласие уже получено (например, после диалога).

func (t *Tabs) CloseOthers(w *Terminal) error
    CloseOthers закрывает все вкладки, кроме указанной (SPEC U1 п.5).

    Подтверждение закрытия не спрашивается: пункт меню «Закрыть другие» - явное
    согласие пользователя закрыть остальные вкладки.

func (t *Tabs) CloseTab(index int) error
    CloseTab закрывает вкладку index (сеанс закрывается, вкладка удаляется).

func (t *Tabs) CloseWidget(w *Terminal) error
    CloseWidget закрывает вкладку по её виджету.

    Нужно приложению: диалог подтверждения закрытия асинхронный, и по согласию
    пользователя вкладку закрывают уже из обработчика диалога.

func (t *Tabs) Compact() bool
    Compact сообщает, включён ли компактный режим панели.

func (t *Tabs) Container() fyne.CanvasObject
    Container возвращает объект Fyne для окна.

func (t *Tabs) Count() int
    Count возвращает число вкладок.

func (t *Tabs) DetachAll() []PaneItem
    DetachAll изымает ВСЕ вкладки из панели, не закрывая сеансы (переход
    tabs->tiles, SPEC U4/L1). Контейнер остаётся пустым, OnEmpty не вызывается:
    приложение само решает, что делать с листами.

func (t *Tabs) IndexOf(w *Terminal) int
    IndexOf возвращает индекс вкладки по виджету (-1 - нет такой).

func (t *Tabs) LabelSize() float32
    LabelSize возвращает действующий кегль подписи вкладок (0 - из темы).

func (t *Tabs) MoveTab(from, to int) error
    MoveTab перемещает вкладку from на место to (SPEC U3 п.6).

    Активная вкладка остаётся активной (индекс следует за ней), а заголовки и
    кнопки перестраиваются в новом порядке.

func (t *Tabs) NewTab() (*Terminal, error)
    NewTab создаёт вкладку и делает её активной (SPEC U3 п.3).

func (t *Tabs) Next()
    Next переключает на следующую вкладку по кругу (SPEC U3 п.5).

func (t *Tabs) Position() TabBarPosition
    Position возвращает положение панели вкладок.

func (t *Tabs) Prev()
    Prev переключает на предыдущую вкладку. На первой вкладке остаётся на месте:
    переключение НЕ по кругу.

func (t *Tabs) RefreshBar()
    RefreshBar пересобирает панель вкладок (например, после смены темы):
    цвета плашек берутся из темы терминала.

func (t *Tabs) RefreshTitles() bool
    RefreshTitles обновляет заголовки вкладок по foreground-процессам (SPEC U3
    п.7) и сообщает, изменился ли хоть один.

    Вызывается приложением по таймеру (раз в секунду): cd и запуск/выход
    программы меняют имя процесса и рабочий каталог, а хуков на это в pty нет.
    Читаются два файла /proc (или платформенный эквивалент) на вкладку, поэтому
    чаще не нужно.

func (t *Tabs) Rename(w *Terminal, title string) error
    Rename задаёт заголовок вкладки вручную (SPEC U1 п.5).

    Заголовок, заданный пользователем, важнее OSC 0/2: программа больше не
    перебивает его (иначе переименование «отскакивало» бы на каждом обновлении
    заголовка оболочкой). Пустой заголовок - ошибка.

func (t *Tabs) RequestCloseActive() error
    RequestCloseActive закрывает активную вкладку, спрашивая приложение о
    подтверждении (SPEC U3 п.4).

func (t *Tabs) RequestCloseTab(index int) error
    RequestCloseTab закрывает вкладку index, но только если приложение не
    возражает (TabsConfig.ConfirmClose).

    Если сеанс ещё работает и приложение вернуло false, вкладка остаётся
    открытой: диалог подтверждения покажет приложение, а по согласию закроет
    вкладку через CloseWidget/CloseTab.

func (t *Tabs) Running() int
    Running сообщает, сколько вкладок ещё выполняет процесс (SPEC U3 п.8,
    баг 0021).

    Завершённые сеансы не считаются (tab.alive): вкладка с вышедшей программой
    закрывается без подтверждения (SPEC U3 п.4). Нужно приложению: закрытие ОКНА
    спрашивает, если есть что терять.

func (t *Tabs) Select(index int)
    Select делает вкладку активной (0 <= i < Count).

func (t *Tabs) SetCompact(on bool)
    SetCompact включает или выключает компактный режим панели (SPEC U3 п.2).

func (t *Tabs) SetConfirmClose(fn func(*Terminal) bool)
    SetConfirmClose задаёт обработчик подтверждения закрытия вкладки (nil -
    закрывать без вопросов); применяется на ходу из окна настроек.

func (t *Tabs) SetLabelSize(size float32)
    SetLabelSize задаёт кегль подписи на кнопке вкладки в единицах Fyne (px).

    Приложение передаёт шрифт терминала (pt -> px), чтобы надпись на вкладке
    была примерно равна тексту терминала (баг 0122). 0 - из темы приложения.
    Панель пересобирается сразу: размер подписи входит в высоту панели.

func (t *Tabs) SetMinTabs(n int)
    SetMinTabs задаёт порог показа панели вкладок.

func (t *Tabs) SetPosition(pos TabBarPosition)
    SetPosition меняет положение панели вкладок (сверху/снизу, SPEC U3 п.2).

func (t *Tabs) SetTheme(th vt.Theme)
    SetTheme задаёт тему оформления панели вкладок и ПЕРЕСОБИРАЕТ её.

    Вызывается приложением при смене темы (окно настроек): панель не должна
    ждать перезапуска. Цвета плашек/заголовков берутся из этой темы.

func (t *Tabs) SetTitleMode(m tabtitle.Mode)
    SetTitleMode задаёт режим подписи вкладок (SPEC U3 п.7, ключ
    tabs.title-mode) и пересчитывает все заголовки.

    Вызывается приложением при старте и по «Применить» окна настроек: без
    пересчёта новые правила подействовали бы только на следующие OSC-заголовки,
    и панель оставалась бы с прежними подписями.

func (t *Tabs) SetTitleNumber(on bool)
    SetTitleNumber включает/выключает префикс номера вкладки в подписи («2 ·
    htop», ключ tabs.title-number). Действует и на переименованную вкладку:
    номер - постоянная часть подписи (SPEC U3, решение 16.18).

func (t *Tabs) Shutdown()
    Shutdown закрывает контейнер вместе с окном: watcher-ы сеансов больше не
    должны планировать CloseTab/updateBar в Fyne (после завершения GLFW это
    даёт панику NotInitialized, баг 0179). Сеансы закрываются, чтобы их Wait
    вернулся; повторный вызов безопасен.

func (t *Tabs) Titles() []string
    Titles возвращает заголовки вкладок (копия среза).

func (t *Tabs) Widgets() []*Terminal
    Tabs возвращает виджеты всех вкладок (копия среза).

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
    TabsConfig - параметры контейнера вкладок (SPEC U3).

type Terminal struct {
	BaseWidget

	// Has unexported fields.
}
    Terminal - виджет терминала Fyne.

    Виджет связывает движок (vt.Terminal), сеанс (Session), шрифты и отрисовку.
    Создаётся функцией NewTerminal; нулевое значение неработоспособно.

func (t *Terminal) AcceptsTab() bool
    AcceptsTab реализует fyne.Tabbable.

    Без этого метода Fyne забирает Tab себе (переход фокуса между виджетами) и в
    программу он не попадает: в шелле и редакторах автодополнение/отступ по Tab
    не работали.

func (t *Terminal) Actions() *Registry
    Actions возвращает реестр действий терминала: в нём встроенные действия (с
    обработчиками этого виджета) и добавленные приложением (вкладки, настройки).
    Меню и окно настроек работают с ним (SPEC U1-U2).

func (t *Terminal) CellSize() (w, h float64)
    CellSize возвращает размер клетки в пикселях.

func (t *Terminal) Clear()
    Clear очищает экран и историю (как Ctrl+Shift+K в терминалах).

func (t *Terminal) ClearFind()
    ClearFind снимает выделение, поставленное поиском.

func (t *Terminal) ClearSelection()
    ClearSelection снимает выделение.

func (t *Terminal) Config() Config
    Config возвращает действующую конфигурацию виджета.

func (t *Terminal) CopySelection() bool
    CopySelection копирует выделение в CLIPBOARD и (на Linux) в PRIMARY.

func (t *Terminal) CreateRenderer() fyne.WidgetRenderer
    CreateRenderer реализует fyne.Widget.

func (t *Terminal) CursorBlinkEnabled() bool
    CursorBlinkEnabled сообщает, включено ли мигание курсора.

func (t *Terminal) CursorStyleSetting() CursorStyle
    CursorStyleSetting возвращает действующую форму курсора.

func (t *Terminal) DragEnd()
    DragEnd реализует fyne.Draggable.

func (t *Terminal) Dragged(ev *fyne.DragEvent)
    Dragged реализует fyne.Draggable: перетаскивание бегунка полосы, прокрутка
    истории пальцем (TouchScroll) или выделение мышью с автопрокруткой.

func (t *Terminal) ExactSize(cols, rows int) fyne.Size
    ExactSize возвращает точный размер окна (в единицах Fyne) для сетки cols x
    rows - без полос фона справа и снизу (SPEC W11).

func (t *Terminal) ExitTouchSelection()
    ExitTouchSelection выходит из режима выделения (для приложения: Esc,
    смена листа, закрытие overlay).

func (t *Terminal) Exited() bool
    Exited сообщает, что процесс сеанса листа завершился.

func (t *Terminal) FindNext(text string, backward bool) bool
    FindNext ищет text в истории и на экране, начиная от текущего выделения (или
    от верха видимой части), прокручивает к совпадению и ВЫДЕЛЯЕТ его (подсветка
    + «Копировать» работает сразу). backward - искать назад.

    Возвращает false, если вхождений нет (тогда выделение/прокрутка не
    меняются). Общий код cterm/ctty (TERM-02: поиск по прокрутке).

func (t *Terminal) FocusGained()
    FocusGained реализует fyne.Focusable.

func (t *Terminal) FocusLost()
    FocusLost реализует fyne.Focusable.

func (t *Terminal) GraphicsPolicy() string
    GraphicsPolicy возвращает текущую политику терминальной графики (SPEC IMG).

func (t *Terminal) GridSize() (cols, rows int)
    GridSize возвращает текущий размер сетки в знаках.

func (t *Terminal) HasWallpaper() bool
    HasWallpaper сообщает, задана ли подложка псевдопрозрачности.

func (t *Terminal) InTouchSelection() bool
    InTouchSelection сообщает, что включён режим выделения пальцем.

func (t *Terminal) KeyDown(ev *fyne.KeyEvent)
    KeyDown реализует desktop.Keyable: отслеживание модификаторов.

    Fyne присылает нажатия самих клавиш-модификаторов отдельными событиями,
    поэтому состояние Ctrl/Alt/Shift хранит виджет. Здесь же запоминается
    keyCode последней НЕ модификаторной клавиши: по нему Terminal.TypedShortcut
    берёт символ из раскладки (баг 0227).

func (t *Terminal) KeyUp(ev *fyne.KeyEvent)
    KeyUp реализует desktop.Keyable.

func (t *Terminal) LastOSCTitle() string
    LastOSCTitle возвращает последний заголовок, присланный программой (OSC
    0/2); "" - программа его не задавала.

func (t *Terminal) LinkAt(x, y int) string
    LinkAt возвращает гиперссылку (OSC 8) клетки (x, y) экрана с учётом
    прокрутки: (0,0) - левый верхний видимый символ. Пусто - ссылки нет.

    История сохраняет только клетки (без ссылок), поэтому для строк прокрученной
    истории возвращается пустая строка.

func (t *Terminal) MinSize() fyne.Size
    MinSize реализует fyne.Widget: минимальный размер - исходная сетка.
    Сериализуется с перерисовкой, т.к. Fyne кэширует рендерер.

func (t *Terminal) MouseDown(ev *desktop.MouseEvent)
    MouseDown реализует desktop.Mouseable.

func (t *Terminal) MouseIn(*desktop.MouseEvent)
    MouseIn реализует desktop.Hoverable.

func (t *Terminal) MouseMoved(ev *desktop.MouseEvent)
    MouseMoved реализует desktop.Hoverable: движение мыши без нажатия.

func (t *Terminal) MouseOut()
    MouseOut реализует desktop.Hoverable.

func (t *Terminal) MouseUp(ev *desktop.MouseEvent)
    MouseUp реализует desktop.Mouseable.

func (t *Terminal) Opacity() float64
    Opacity возвращает действующую псевдопрозрачность фона (1.0 - непрозрачный).

func (t *Terminal) OpacityDecrease() bool
    OpacityDecrease делает фон прозрачнее на один шаг.

func (t *Terminal) OpacityIncrease() bool
    OpacityIncrease делает фон менее прозрачным на один шаг (SPEC W7).
    Возвращает false, если уже непрозрачный.

func (t *Terminal) OpacityReset() bool
    OpacityReset возвращает прозрачность, с которой терминал запущен (значение
    из флагов или файла состояния окна).

func (t *Terminal) PaneID() PaneID
    PaneID возвращает идентификатор листа в контейнере плиток (SPEC U4/L1).
    Пустая строка - лист ещё не был плиткой.

func (t *Terminal) PaneNumber() int
    PaneNumber возвращает порядковый номер плитки (0 - не рисуется).

func (t *Terminal) Paste() bool
    Paste вставляет содержимое CLIPBOARD в программу. Если программа включила
    bracketed paste (режим 2004), текст оборачивается в ESC[200~ .. ESC[201~,
    чтобы редакторы не воспринимали его как команды.

func (t *Terminal) PasteConfirmed(text string) bool
    PasteConfirmed вставляет текст после подтверждения пользователем (SPEC U8):
    проверка безопасности уже пройдена, диалог не повторяется.

func (t *Terminal) PasteOutcome() PasteOutcome
    PasteOutcome вставляет CLIPBOARD и различает пустой буфер и
    отложенную/заблокированную вставку (аудит AUD-2-07).

func (t *Terminal) PrewarmWallpaper()
    PrewarmWallpaper заранее готовит подложку (масштаб/размытие/раскладку) в
    фоновой горутине.

    При opacity >= 1 кадр подложку не рисует вообще (`paintBackground` выходит
    раньше), поэтому кэши `wallWin`/`wallDesk` не заполняются, и ПЕРВОЕ
    включение прозрачности платит подготовку целиком: на ARMv7 это сотни
    миллисекунд (масштаб/размытие обоев, 0162 §5.5). Окно настроек вызывает
    прогрев при открытии: пока пользователь идёт к шкале прозрачности, фон уже
    готов, и включение прозрачности стоит только заливку/перерисовку строк.

    Работа идёт в горутине; кадр может посчитать то же самое параллельно
    (результат одинаковый), оба пишут кэш под wallMu. Прогрев ничего не рисует и
    на видимый кадр не влияет.

func (t *Terminal) ProcInfo() (proc.Info, error)
    ProcInfo возвращает сведения о foreground-процессе сеанса (SPEC U3 п.7):
    имя программы и рабочий каталог для заголовка вкладки.

    Если сеанс не умеет этого (PipeSession, платформа без слоя) -
    proc.ErrUnsupportedPlatform.

func (t *Terminal) Resize(size fyne.Size)
    Resize реализует fyne.CanvasObject: сериализуется с перерисовкой, потому что
    Fyne кэширует рендерер при изменении размера.

func (t *Terminal) ScrollBy(lines int)
    ScrollBy прокручивает историю на lines строк (положительное - вверх).

func (t *Terminal) ScrollOffset() int
    ScrollOffset возвращает текущее смещение прокрутки в строках.

func (t *Terminal) ScrollTo(off int)
    ScrollTo прокручивает историю к позиции off (0 - «живой» экран).

func (t *Terminal) Scrollbar() ScrollbarMode
    Scrollbar возвращает действующий режим полосы прокрутки.

func (t *Terminal) Scrolled(ev *fyne.ScrollEvent)
    Scrolled реализует fyne.Scrollable.

    Если программа запросила mouse reporting, колесо уходит ей как кнопки 64/65
    (так ведут себя xterm и xfce4-terminal); иначе прокручивается история.

    Дельта колеса приходит в «пиксельных» единицах Fyne (щелчок = WheelNotch),
    а не в строках, поэтому она переводится в строки функцией WheelLines: один
    щелчок - WheelScrollLines строк, как в VTE. До бага 0215 дельта трактовалась
    как строки и ещё умножалась на 3 - одно деление колеса улетало на 75 строк
    истории.

func (t *Terminal) SelectAll()
    SelectAll выделяет весь экран и историю.

func (t *Terminal) SelectionText() string
    SelectionText возвращает выделенный текст ("" если выделения нет). Хвостовые
    пробелы строк отбрасываются, строки разделяются "\n".

func (t *Terminal) SendKey(name fyne.KeyName, mods Modifiers) bool
    SendKey отправляет НАЗВАННУЮ клавишу с модификаторами так же, как
    физическую: сначала привязки из конфигурации, затем кодирование с учётом
    режимов терминала (DECCKM/прикладные стрелки, код Backspace). true - клавиша
    обработана (действие выполнено, в программу писать не нужно).

    Нужен экранной клавиатуре: она не знает режимов программы, а mc ждёт SS3
    (\x1bOA) после \x1b[?1h — жёсткие CSI-последовательности он игнорирует (баг
    0145).

func (t *Terminal) Session() Session
    Session возвращает текущий сеанс (может быть nil).

func (t *Terminal) SetAllowOSC52(on bool)
    SetAllowOSC52 разрешает или запрещает запись в буфер обмена через OSC 52
    (SPEC S3); применяется на ходу.

    Deprecated: используйте SetOSC52Policy.

func (t *Terminal) SetAlternateScroll(on bool)
    SetAlternateScroll включает/выключает alternate scroll: колесо в alternate
    screen без отчёта мыши отправляет стрелки ↑/↓ (SPEC I7).

func (t *Terminal) SetBackspace(code byte)
    SetBackspace задаёт код клавиши Backspace (0x7f - xterm, 0x08 - VT100);
    применяется на ходу (SPEC U2 «Совместимость»).

func (t *Terminal) SetBellMode(mode BellMode)
    SetBellMode задаёт поведение при BEL (SPEC T13); применяется на ходу из окна
    настроек.

func (t *Terminal) SetBracketedPaste(on bool)
    SetBracketedPaste включает или выключает оборачивание вставки в
    ESC[200~..201~ (SPEC U2, «Совместимость»): некоторые программы плохо
    переносят bracketed paste, и его можно отключить настройкой.

func (t *Terminal) SetCopyOnSelect(on bool)
    SetCopyOnSelect включает/выключает копирование выделения в X11 PRIMARY при
    отпускании мыши (SPEC I5).

func (t *Terminal) SetCopyOnSelectTarget(target string)
    SetCopyOnSelectTarget задаёт режим copy-on-select: off|primary|clipboard|
    both ("" - legacy CopyOnSelect). Применяется на ходу из настроек.

func (t *Terminal) SetCursorBlink(on bool)
    SetCursorBlink включает или выключает мигание курсора (SPEC W4).
    При выключении курсор рисуется постоянно; перерисовка не нужна - кадр с
    постоянным курсором рисуется при любом blinkOn.

func (t *Terminal) SetCursorStyle(style CursorStyle)
    SetCursorStyle задаёт форму курсора (auto/block/negative/underline/bar,
    SPEC W4) и перерисовывает виджет.

func (t *Terminal) SetDragToWheel(on bool)
    SetDragToWheel включает/выключает преобразование вертикальной протяжки в
    колесо 64/65 при захваченной программой мыши (SPEC I14).

func (t *Terminal) SetFocusOnPointer(on bool)
    SetFocusOnPointer задаёт фокус плитки от действия указателя: нажатие ЛКМ
    и колесо делают её активной (SPEC U4). false - фокус ставит только клик
    (tmux/Terminator). Применяется на ходу из настроек.

func (t *Terminal) SetFont(cfg FontConfig) error
    SetFont меняет шрифт терминала (размер, семейство, файл).

    При изменении размера шрифта показывается плашка с новым размером (SPEC
    W10).

func (t *Terminal) SetFontSize(size float64, hint bool) error
    SetFontSize устанавливает РАЗМЕР шрифта size пунктов, сохраняя семейство,
    файл и межстрочный интервал (SPEC I10); масштаб (Zoom) сбрасывается в 1,
    как у ZoomIn/ZoomOut/ZoomReset.

    hint=false - не показывать плашку: глобальный масштаб приложения меняет
    шрифт ВО ВСЕХ вкладках и плитках, поэтому плашку показывает только активный
    лист, а остальные получают размер молча.

func (t *Terminal) SetGraphicsPolicy(policy string) error
    SetGraphicsPolicy задаёт политику терминальной графики (SPEC IMG):
    all|off|sixel|iterm2|kitty или список через запятую; применяется на ходу.
    Неизвестное значение - ошибка, политика не меняется.

func (t *Terminal) SetMinGrid(cols, rows int)
    SetMinGrid задаёт минимальный размер виджета в знаках.

    По умолчанию минимум равен сетке на момент создания виджета - так окно
    не «прыгает» на минимальный размер до того, как ему задали настоящий
    (баг 0001). Приложение может разрешить уменьшать окно до 1x1, вызвав
    SetMinGrid(1, 1) после того, как окно получило размер.

func (t *Terminal) SetMouseReporting(on bool)
    SetMouseReporting разрешает/запрещает программам включать отчёт мыши (SPEC
    I7).

func (t *Terminal) SetOSC52Policy(policy string)
    SetOSC52Policy задаёт политику OSC 52 (deny|ask|allow, SPEC S3); применяется
    на ходу. Пустое/неизвестное значение - deny.

func (t *Terminal) SetOnBell(fn func())
    SetOnBell задаёт уведомление «программа подала BEL» (SPEC U3 п.7).

    Вызывается до обработки звонка (rate limit не влияет): индикатор на вкладке
    должен появиться и при подавленном сигнале. nil - отключить.

func (t *Terminal) SetOnFocus(fn func())
    SetOnFocus задаёт уведомление «плитка получила фокус» (SPEC U4/L3).

    Нужно контейнеру плиток: клик по плитке или переход фокуса делает её
    активной. Вызывается из главной горутины Fyne; nil - отключить.

func (t *Terminal) SetOnOutput(fn func())
    SetOnOutput задаёт уведомление «пришёл вывод программы» (SPEC U3 п.7).

    Нужно контейнеру вкладок: активность неактивной вкладки показывается на её
    кнопке. Вызывается из горутины чтения pty, поэтому обработчик обязан быть
    дешёвым и потокобезопасным. nil - отключить.

func (t *Terminal) SetOnSessionExit(fn func(*Terminal))
    SetOnSessionExit задаёт обработчик завершения сеанса листа.

    Вызывается контейнером при подключении листа; nil - отписка при переносе в
    другой контейнер (баг 0023). Если процесс уже завершился, пока лист был без
    владельца, обработчик вызывается сразу.

func (t *Terminal) SetOpacity(v float64)
    SetOpacity задаёт псевдопрозрачность фона (1.0 - непрозрачный, 0 - полностью
    прозрачный).

func (t *Terminal) SetPaneID(id PaneID)
    SetPaneID запоминает идентификатор листа в контейнере плиток. Пустая строка
    - лист больше не плитка (перенос в вкладки).

func (t *Terminal) SetPaneNumber(n int)
    SetPaneNumber задаёт порядковый номер плитки (0 - не рисовать).

func (t *Terminal) SetPixelScale(scale float64)
    SetPixelScale задаёт масштаб экрана вручную (device pixel ratio).

    По умолчанию масштаб берётся из настроек Fyne; метод нужен платформенным
    слоям и тестам.

func (t *Terminal) SetResizeHintSuppressed(on bool)
    SetResizeHintSuppressed включает/выключает плашку размера. Контейнеры
    плиток вызывают его на время ПРОГРАММНЫХ перестроек раскладки (перенос,
    перестановка, смена раскладки): размер плитки тогда меняется не по желанию
    пользователя, и плашка не нужна (баг 2026.11.20).

func (t *Terminal) SetResizeIndicator(on bool)
    SetResizeIndicator включает/выключает плашку с размером окна и шрифта (SPEC
    W9/W10).

func (t *Terminal) SetResizeSuspended(on bool)
    SetResizeSuspended приостанавливает пересчёт сетки и отправку SIGWINCH на
    время переноса листа между контейнерами (вкладки<->плитки). При снятии флага
    применяется ТЕКУЩИЙ размер виджета - один раз, поэтому программа не получает
    промежуточных (0x0/1x1) размеров, а история vt не пополняется «ложными»
    строками (баг 2026.11.20).

func (t *Terminal) SetScrollbar(mode ScrollbarMode)
    SetScrollbar включает режим полосы прокрутки (SPEC W12); применяется на ходу
    из окна настроек.

func (t *Terminal) SetSession(sess Session)

func (t *Terminal) SetTheme(th vt.Theme)
    SetTheme применяет новую цветовую тему.

func (t *Terminal) SetTitleHook(fn func(string))
    SetTitleHook задаёт единственный подменяемый обработчик заголовка (nil
    - снять). Контейнеры вкладок/плиток используют его вместо оборачивания
    cb.Title, чтобы переключения режимов не копили замыкания (аудит AUD-2-51).

func (t *Terminal) SetWallpaper(img image.Image, blur int)
    SetWallpaper задаёт подложку псевдопрозрачности (nil - отключить).

    Картинка масштабируется «заполнить окно» (WallpaperFill): так ведёт себя
    произвольный файл, не связанный с фоном рабочего стола.

func (t *Terminal) SetWallpaperDarken(v float64)
    SetWallpaperDarken задаёт затемнение подложки (0..1) на ходу.

    Кэш подготовленного фона сбрасывается: иначе затемнение применялось бы
    только после перезапуска (баг 0146).

func (t *Terminal) SetWallpaperMode(img image.Image, mode WallpaperMode,
	style DesktopStyle, blur int)
    SetWallpaperMode задаёт подложку, способ её раскладки и стиль обоев.

    WallpaperDesktop раскладывает картинку по экрану согласно style и показывает
    в окне ту её часть, которая под окном: псевдопрозрачность выглядит как
    «дырка» в рабочем столе, а не как ужатый wallpaper внутри терминала.
    Требуется источник положения окна (Config.WindowRect); без него остаётся
    прежнее поведение - масштабирование по окну.

func (t *Terminal) ShowTransparencyHint(v float64)
    ShowTransparencyHint показывает плашку с действующей прозрачностью (SPEC
    W10).

    Приложение меняет псевдопрозрачность сразу у ВСЕХ листов (фон окна общий),
    поэтому плашку показывает только активный лист - так же, как у глобального
    размера шрифта. Без этого вызова плашка прозрачности исчезла при переходе на
    общий обработчик (регресс 2026.11.20).

func (t *Terminal) Tapped(ev *fyne.PointEvent)
    Tapped реализует fyne.Tappable: клик передаёт терминалу фокус, второй клик в
    том же месте выделяет слово, третий - строку (SPEC I5).

    Fyne НЕ фокусирует Focusable-виджет по клику автоматически. Без этого
    клик по второй ПЛИТКЕ не делал её активной, и клавиатурный ввод продолжал
    уходить в первую (баг 2026.11.20: «ввод при двух плитках не работает»).
    В Tiles.FocusGained -> SetOnFocus -> Tiles.Select.

    Двойной клик распознаётся ЗДЕСЬ, а не через fyne.DoubleTappable: драйвер
    Fyne, увидев DoubleTappable, откладывает одиночный клик до истечения окна
    двойного клика, и выбор плитки кликом запаздывал на 300-500 мс (замечание
    пользователя 2026.11.20). Так фокус ставится сразу, а выделение слова/строки
    - по второму/третьему клику (баг 0146).

func (t *Terminal) Terminal() *vt.Terminal
    Terminal возвращает движок терминала (для прямого доступа к экрану и
    истории, например для поиска).

func (t *Terminal) TypedKey(ev *fyne.KeyEvent)
    TypedKey реализует fyne.Focusable: служебная клавиша.

func (t *Terminal) TypedRune(r rune)
    TypedRune реализует fyne.Focusable: печатный символ.

func (t *Terminal) TypedShortcut(s fyne.Shortcut)
    TypedShortcut реализует fyne.Shortcutable: сочетания клавиш.

    Терминал забирает себе только «свои» сочетания; остальные, которые Fyne
    считает стандартными (Ctrl+C и т.п.), передаются программе как управляющие
    символы - иначе нельзя было бы прервать процесс по Ctrl+C.

func (t *Terminal) WatchSession()
    SetSession подключает сеанс к уже созданному виджету.

    Нужен, когда процесс запускается ПОСЛЕ того, как окно получило окончательный
    размер: иначе первая раскладка Fyne (минимальный размер 80x24) успевает
    сжать pty до старта программы, а SIGWINCH после настоящего ресайза теряется
    - и полноэкранные приложения (mc, vim) рисуют в старом размере (баг 0001).

    Размер pty выставляется по текущей сетке виджета. Повторный вызов заменяет
    сеанс (старый не закрывается). WatchSession запускает единственный сторож
    сеанса листа (SPEC U3 п.9, баг 0023).

    Сторож ждёт завершения процесса и уведомляет ТЕКУЩЕГО подписчика
    (SetOnSessionExit) из своей горутины: обработчик обязан быть дешёвым и
    потокобезопасным, а изменения Fyne делать через fyne.Do. Повторный вызов
    безопасен - сторож один на лист.

func (t *Terminal) WorkingDirectory() string
    WorkingDirectory возвращает рабочий каталог, сообщённый программой через OSC
    7 (file://host/path); "" - программа его не сообщала.

    Строка СЫРАЯ (как в движке vt): потребитель обязан проверить путь.
    Нужен для наследования логического каталога (симлинки, ~) новым листом -
    /proc/<pid>/cwd отдаёт физический путь.

func (t *Terminal) Write(p []byte) (int, error)
    Write отправляет данные в программу (как если бы их ввёл пользователь).

func (t *Terminal) WriteString(s string) (int, error)
    WriteString - удобная обёртка над Write.

func (t *Terminal) ZoomIn() bool
    ZoomIn увеличивает шрифт на один шаг. Возвращает false, если достигнут
    предел (или шрифт не удалось перезагрузить).

func (t *Terminal) ZoomOut() bool
    ZoomOut уменьшает шрифт на один шаг.

func (t *Terminal) ZoomReset() bool
    ZoomReset возвращает размер шрифта из конфигурации (font.size).

    Базовый размер запоминается при создании виджета и при явном вызове SetFont,
    поэтому серия ZoomIn/ZoomOut всегда сбрасывается к исходному.

type Tiles struct {
	// Has unexported fields.
}
    Tiles - контейнер плиток терминала.

    Все методы, меняющие виджеты, вызываются из главной горутины Fyne (как у
    Tabs); модель защищена мьютексом для чтения из тестов/фоновых проверок.

func (t *Tiles) Active() *Terminal
    Active возвращает активную плитку (nil - плиток нет).

func (t *Tiles) ActiveID() PaneID
    ActiveID возвращает идентификатор активной плитки ("" - нет).

func (t *Tiles) AddPane(_ string) (*Terminal, error)
    AddPane создаёт новую плитку В КОНЦЕ и НЕ пересобирает раскладку:
    существующие плитки остаются на своих местах (SPEC U4/L13).

    Ориентация сплита выбирается так, чтобы клетки оставались «альбомными»
    (doc/history/tiles-layouts/tiles.txt: ширина терминала важнее высоты):
    широкая последняя плитка делится по вертикали (снизу), вытянутая -
    по горизонтали (справа). Каталог раскладок (1|4, 1+4, 2x2 …) - это
    Ctrl+Shift+L (layout-cycle), а не добавление: он переставляет все плитки,
    и при добавлении «в конец» пользователь терял бы карту расположения (баг
    2026.11.20: после Ctrl+Shift+T раскладка выглядела «совсем иной»).

func (t *Tiles) AppendPane(o Orient) (*Terminal, error)
    AppendPane создаёт новую плитку В КОНЦЕ раскладки (после последней плитки
    в порядке обхода) и делает её активной: то же, что новая вкладка в режиме
    вкладок + переход в плитки, но без пересоздания сеансов (SPEC U4/L12,
    требование пользователя 2026.11.20: Ctrl+Shift+T не должен быть «разбить
    активную плитку» - для этого есть Ctrl+Shift+E/O).

func (t *Tiles) ApplyLayout(variant string) error
    ApplyLayout перестраивает раскладку на variant, СОХРАНЯЯ плитки, их сеансы,
    заголовки и активную плитку (SPEC U4/L2/L11).

func (t *Tiles) Attach(w *Terminal, id PaneID) error
    Attach принимает уже созданный терминал как плитку id.

    Если плиток нет - терминал становится корнем; иначе плитка делит активную
    вправо (SplitH). Используется приложением при переходе tabs->tiles:
    терминалы (и их pty) не пересоздаются (SPEC U4/L1).

func (t *Tiles) AttachAll(items []PaneItem, preset string) error
    AttachAll принимает листы (переход tabs->tiles): дерево строится по пресету
    сетки, если число листов совпадает, иначе - равными колонками. Сеансы и их
    pty сохраняются.

func (t *Tiles) ClearPaneNumbers()
    ClearPaneNumbers убирает знаки номеров у всех плиток: вызывается при
    переходе в режим вкладок (там номера видны на панели, SPEC U9).

func (t *Tiles) ClosePane(id PaneID) error
    ClosePane закрывает плитку: сеанс завершается, место переходит соседу,
    фокус - первой оставшейся плите. Последняя плитка - OnEmpty (окно закрывает
    приложение).

func (t *Tiles) CloseWidget(w *Terminal) error
    CloseWidget закрывает плитку по её виджету (баг 0023).

    Нужно сторожу сеанса: к моменту закрытия плитка могла сменить номер,
    а виджет листа не меняется никогда.

func (t *Tiles) Container() fyne.CanvasObject
    Container возвращает объект Fyne для окна.

func (t *Tiles) Count() int
    Count возвращает число плиток.

func (t *Tiles) CycleLayout(delta int) (string, error)
    CycleLayout переключает раскладку по кругу (delta=+1/-1) для текущего числа
    плиток и возвращает её имя. Любимая раскладка запоминается приложением
    (state).

func (t *Tiles) DetachAll() []PaneItem
    DetachAll изымает ВСЕ плитки из дерева, не закрывая сеансы (переход
    tiles->tabs, SPEC U4/L1). Порядок - depth-first.

func (t *Tiles) DividerSize() float32
    DividerSize возвращает фактическую толщину разделителя: не меньше зоны
    захвата мышью (DividerHit), даже если видимая линия тоньше.

func (t *Tiles) Equalize()
    Equalize выравнивает доли всех сплитов (двойной клик по разделителю).

func (t *Tiles) FocusNeighbor(dx, dy int) bool
    FocusNeighbor переключает фокус на ближайшую плитку в направлении (dx,
    dy): -1/0/1 (SPEC U4/L10, Super+стрелки). Возвращает false, если в этом
    направлении плиток нет.

func (t *Tiles) IDs() []PaneID
    IDs возвращает идентификаторы плиток в порядке depth-first.

func (t *Tiles) LayoutVariant() string
    LayoutVariant возвращает имя действующей раскладки каталога ("" - раскладка
    построена вручную/структура менялась).

func (t *Tiles) LayoutVariants() []string
    LayoutVariants возвращает доступные раскладки для текущего числа плиток
    (каталог doc/history/tiles-layouts/tiles.txt; >10 - эвристические auto-*).

func (t *Tiles) Move(from, to PaneID, zone DropZone) error
    Move переносит плитку from к цели to (SPEC U4/L4): зона DropCenter - обмен
    местами, края - сплит цели в эту сторону.

func (t *Tiles) MoveActiveBy(delta int) bool
    MoveActiveBy сдвигает активную плитку на delta позиций (за край - false).

func (t *Tiles) MoveActiveTo(index int) bool
    MoveActiveTo переносит активную плитку на позицию index (0-based) в
    порядке DFS. Активность сохраняется (SPEC U4/L4: «те же клавиши, что и для
    вкладок»). Возвращает false, если позиция недоступна.

func (t *Tiles) NewPane(o Orient) (*Terminal, error)
    NewPane создаёт новую плитку (движок + pty) и делит ею активную.

    o - SplitH (вправо) или SplitV (вниз). Возвращает новый терминал.

func (t *Tiles) NextPane() bool
    NextPane делает активной следующую плитку в порядке DFS (Ctrl+Tab, SPEC
    U4/L10). Tab остаётся программе - фокус переключается сочетанием.

func (t *Tiles) PaneIndex(id PaneID) int
    PaneIndex возвращает позицию плитки в порядке DFS (-1 - нет).

func (t *Tiles) Panes() []*Terminal
    Panes возвращает виджеты плиток в порядке depth-first (порядок сборки
    обратно в вкладки, SPEC U4/L8).

func (t *Tiles) PrevPane() bool
    PrevPane делает активной предыдущую плитку (Ctrl+Shift+Tab).

func (t *Tiles) Refresh()
    Refresh перекрашивает разделители и рамку активной плитки по текущей теме
    (приложение вызывает после смены темы) и перерисовывает контейнер.

func (t *Tiles) RefreshColors()
    RefreshColors перекрашивает разделители и рамку активной плитки по ТЕМЕ
    ТЕРМИНАЛА (не глобальной Fyne): рамка активной - светлый TabActiveFg темы,
    видна на любой палитре (SPEC U4/L10).

func (t *Tiles) RefreshTitles() bool
    RefreshTitles обновляет заголовки плиток по foreground-процессам (SPEC U3
    п.7): в плитках панели нет, но заголовки нужны при переходе в вкладки (баг
    2026.11.20). Возвращает true, если что-то изменилось.

func (t *Tiles) ResizeActive(dx, dy int) bool
    ResizeActive ДВИГАЕТ границу на dx/dy КЛЕТОК в сторону стрелки: находит
    ближайший (снизу вверх) сплит нужной ориентации и сдвигает его долю на
    ширину/высоту клетки с учётом минимумов (SPEC U4/L4/L12). Signы: +1 -
    вправо/вниз, -1 - влево/вверх; сторона активной плитки значения не имеет
    - граница уезжает туда, куда указывает стрелка (для левой плитки Right её
    растит, для правой - уменьшает). Вкладки окна не меняются. Возвращает false,
    если подходящего сплита нет.

func (t *Tiles) Restore(root Node, newPane NewPaneFactory) error
    Restore применяет сохранённое дерево раскладки (SPEC U4/L7/L9).

    Существующие плитки с теми же идентификаторами переиспользуются (их сеансы
    живы), для остальных листьев вызывается newPane; плитки, которых нет в
    дереве, закрываются. Содержимое терминалов не восстанавливается.

func (t *Tiles) Running() int
    Running сообщает, сколько плиток ещё выполняет процесс (SPEC U3 п.8,
    баг 0021). Завершившаяся плитка закрывается сама (onSessionExit), поэтому
    вышедшие сеансы не считаются (баг 0023).

func (t *Tiles) SavedRoot() Node
    SavedRoot возвращает дерево для сохранения в состоянии: текущее, а если
    контейнер уже пуст (закрыта последняя плитка) - последнее.

func (t *Tiles) Select(id PaneID) error
    Select делает плитку активной и ставит ей фокус клавиатуры.

func (t *Tiles) SetMinCells(cols, rows int)
    SetMinCells задаёт минимум клеток на плитку (SPEC U4/L4) и применяет его к
    существующим виджетам; раскладка пересчитывается.

func (t *Tiles) SetShowNumbers(on bool)
    SetShowNumbers включает/выключает номера плиток на ходу (SPEC U9) и сразу
    пересчитывает знаки.

func (t *Tiles) SetTitleMode(m tabtitle.Mode)
    SetTitleMode задаёт режим заголовка плиток (SPEC U3 п.7, ключ
    tabs.title-mode) и пересчитывает их из уже известных источников.

    Режим общий с вкладками: при переходе tiles<->tabs подпись не меняет вид
    (приложение ставит его обоим контейнерам).

func (t *Tiles) ShowNumbers() bool
    ShowNumbers сообщает, рисуются ли номера плиток (SPEC U9): выключено явно
    или терминал один (нумеровать нечего).

func (t *Tiles) Shutdown()
    Shutdown закрывает плитки вместе с окном: сеансы получают SIGHUP, watcher-ы
    больше не трогают Fyne (после остановки драйвера это паника NotInitialized,
    баг 0179). Повторный вызов безопасен.

func (t *Tiles) Swap(a, b PaneID) error
    Swap меняет плитки местами (drag&drop swap, SPEC U4/L5).

func (t *Tiles) Tree() Layout
    Tree возвращает КОПИЮ раскладки (дерево общее - только для чтения/
    сохранения в состояние; менять через методы Tiles).

func (t *Tiles) Unzoom() bool
    Unzoom возвращает обычную раскладку (все плитки видны) и оставляет активной
    прежнюю плитку. Отдельное действие с собственной горячей клавишей: «вернуть
    плитки» не должно требовать угадывать переключатель (требование пользователя
    2026.11.20).

func (t *Tiles) Zoom(id PaneID) error
    Zoom переключает зум плитки (SPEC U4/L6).

func (t *Tiles) Zoomed() PaneID
    Zoomed возвращает идентификатор развёрнутой плитки ("" - обычный вид).

type TilesConfig struct {
	// WidgetConfig собирает конфигурацию виджета для созданного движка
	// (тема, шрифт, действия). Обязателен.
	WidgetConfig func(term *vt.Terminal) Config

	// StartSession создаёт сеанс (pty) нужного размера. Обязателен для
	// NewPane; если плитки только принимаются через Attach, может быть nil.
	StartSession func(cols, rows int) (Session, error)

	// Divider - толщина разделителя в px (0 - DefaultDivider).
	Divider float32

	// MinCols/MinRows - минимум клеток на плитку (0 - MinTileCols/
	// MinTileRows). Применяется к минимальному размеру виджета и к
	// ограничению при перетаскивании границ.
	MinCols int
	MinRows int

	// OnActiveChange вызывается после смены активной плитки.
	OnActiveChange func(*Terminal)

	// OnGripMenu вызывается по КЛИКУ на ручку активной плитки: приложение
	// показывает меню (закрыть/зум/сплит), drag ручки - перемещение.
	OnGripMenu func(*Terminal, fyne.Position)

	// OnEmpty вызывается, когда закрыта последняя плитка (приложение
	// решает, закрывать ли окно).
	OnEmpty func()

	// ShowNumbers - рисовать порядковые номера плиток (SPEC U9). nil -
	// включено (умолчание: в конфиге хранится признак ОТКЛЮЧЕНИЯ).
	ShowNumbers *bool

	// TouchTargets увеличивает ручку плитки до TouchTarget: на планшете
	// (--mobile) по ней должно быть легко попасть пальцем, иначе меню
	// плитки (а с ним настройки/справка) практически недоступно
	// (SPEC-MOBILE M4.3/M10.4, баги 0079/0080).
	TouchTargets bool

	// TitleMode - какой источник даёт заголовок плитки (SPEC U3 п.7):
	// tabtitle.Auto (и пусто) - OSC > программа > каталог. Тот же
	// режим, что у вкладок (ключ tabs.title-mode): при переходе
	// tiles<->tabs подпись не меняет вид.
	TitleMode tabtitle.Mode
}
    TilesConfig - параметры контейнера плиток (SPEC U4).

type WallpaperMode int
    Config - настройки виджета терминала. Нулевое значение допустимо:
    недостающие поля заменяются значениями по умолчанию (см. normalize).
    WallpaperMode - способ раскладки подложки псевдопрозрачности.

    Терминал не может быть действительно прозрачным (у Fyne нет API прозрачности
    окна), поэтому фон имитируется: под окно подкладывается та часть ФОНА
    РАБОЧЕГО СТОЛА, которая под ним находится (как в xfce4-terminal и konsole).

const (
	// WallpaperNone - подложки нет: фон заливается цветом темы.
	WallpaperNone WallpaperMode = iota
	// WallpaperFill - картинка масштабируется «заполнить окно»
	// (старое поведение для произвольного файла).
	WallpaperFill
	// WallpaperDesktop - картинка раскладывается по экрану согласно
	// WallpaperStyle, из неё вырезается часть под окном 1:1.
	WallpaperDesktop
	// WallpaperPixels - картинка уже в пикселях экрана (снимок), из неё
	// вырезается часть под окном 1:1 без масштабирования.
	WallpaperPixels
)
func (m WallpaperMode) String() string
    String возвращает имя режима подложки.

type WindowRectFunc func() (screen, win image.Rectangle, err error)
    WindowRectFunc возвращает прямоугольник экрана и прямоугольник окна в
    пикселях экрана (начало координат - левый верхний угол экрана).

type WindowState struct {
	// Maximized - окно развёрнуто (по вертикали или горизонтали).
	Maximized bool

	// FullScreen - окно в полноэкранном режиме.
	FullScreen bool
}
    WindowState - состояние окна терминала: развёрнуто и/или полный экран.

    Тип объявлен здесь, а не в платформенном файле: он нужен и заглушке
    (x11_other.go), иначе сборка под Windows/macOS падала с «undefined:
    WindowState» (SPEC X4). Сама функция WindowStateOf - платформенная.

