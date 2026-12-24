package vt // import "github.com/azorg/cterm/pkg/vt"

vt - движок эмулятора терминала (ECMA-48 / VT100-xterm)

Назначение ----------

Пакет vt реализует ЯДРО терминала: разбор потока байтов от программы
(escape-последовательности) и модель экрана (клетки, курсор, история строк,
режимы, изображения и их размещения в клетках). Пакет не занимается отрисовкой,
шрифтами, окнами и буфером обмена - это позволяет использовать его в любом
фронтенде (сегодня - пакет pkg/fyneterm на Fyne, завтра - webview или Android) и
тестировать headless, без X11 и без cgo.

Модель памяти -------------

Клетка (Cell) занимает 16 байт: руна (4), цвет текста (4), цвет фона (4),
упакованные атрибуты и ширина (4). Строка хранится как срез клеток, обрезанный
до последней непустой клетки; цвет фона «пустой части» строки хранится отдельно
(поле bg). История - кольцевой буфер срезов клеток многоразового использования,
поэтому в установившемся режиме работы прокрутка не порождает аллокаций.

Ориентиры по производительности: 1 000 000+ строк в секунду на потоке вывода,
1.1 КБ на строку истории при 120 колонках - то есть 100 тыс. строк истории
укладываются в ~100 МБ.

Пример использования --------------------

    term, err := vt.New(80, 24) // или vt.MustNew(80, 24)
    if err != nil {
    	return err
    }
    term.SetScrollback(100000)
    term.SetCallbacks(vt.Callbacks{
    	Title: func(s string) { setWindowTitle(s) },
    	Bell:  func() { flashWindow() },
    })

    // Вывод дочернего процесса (например, из pty):
    _, _ = term.Write(buf)

    // Чтение состояния для отрисовки:
    cols, rows := term.Size()
    for y := 0; y < rows; y++ {
    	for x := 0; x < cols; x++ {
    		c := term.Cell(x, y)
    		_ = c
    	}
    }
    x, y, visible := term.Cursor()

Что поддерживается ------------------

Управляющие символы C0: BEL, BS, HT, LF/VT/FF, CR, SO, SI, ESC.

CSI (_control sequence introducer_):

    @A B C D E F G H f  - движения курсора (в т.ч. CHA/VPA/CUP/HVP)
    I Z                 - табуляция вперёд/назад
    J K                 - стирание экрана/строки (ED/EL)
    L M                 - вставка/удаление строк (IL/DL)
    P                   - удаление символов (DCH)
    X                   - стирание символов (ECH)
    S T                 - прокрутка области вверх/вниз (SU/SD)
    `                   - позиция по колонке (HPA)
    a b                 - движение курсора (HPR/VPR)
    d                   - позиция по строке (VPA)
    e                   - вертикальный шаг (VPR)
    g                   - табуляционные остановки (TBC)
    h l                 - режимы (SM/RM), включая режимы с "?" (DEC)
    m                   - цвета и атрибуты (SGR)
    n                   - запросы состояния (DSR), в т.ч. 6 (позиция)
    r                   - область прокрутки (DECSTBM)
    s u                 - сохранение/восстановление курсора (SCOSC/SCORC)

CSI с "?" (DEC private): 1 (DECCKM - режим клавиш курсора), 3 (DECCOLM - 80/132
колонки), 6 (DECOM - origin mode), 7 (DECAWM - автоперенос), 12 (курсор мигает),
25 (показ курсора), 47/1047/1049 (alternate screen), 1000/1002/1003 (mouse
reporting), 1004 (focus events), 1006/1015 (SGR/urxvt кодирование мыши),
2004 (bracketed paste), 2026 (synchronized output).

ESC: 7/8 (сохранение/восстановление курсора), D (IND), E (NEL), H (HTS), M (RI),
Z (DECID), c (RIS - полный сброс), а также наборы символов G0..G3 (DEC special
graphics) через ESC ( ) * +.

OSC: 0/1/2 (заголовок и иконка окна), 7 (рабочий каталог), 8 (гиперссылки),
10/11/12 (цвета текста/фона/курсора), 52 (буфер обмена, только сообщается через
Callback), 1337 `File=` (inline-изображения iTerm2, SPEC IMG).

DCS/APC/PM/SOS: DCS `q` (sixel), APC `G` (kitty graphics) и OSC 1337 `File=`
(iTerm2 inline images) разбираются и декодируются в изображения с лимитами
памяти; размещения привязаны к клеткам экрана (SPEC §4a, graphics.go).
Передача kitty файлом/общей памятью, сжатие и анимация отвергаются (ENOTSUP),
неизвестные и битые последовательности отбрасываются; PM/SOS отбрасываются.

Чего НЕ делает пакет --------------------

  - не запускает процессы и не работает с pty (это pkg/fyneterm/Session);
  - не рисует (это pkg/fyneterm);
  - не работает с буфером обмена (кроме колбэка OSC 52 и bracketed paste);
  - не делает reflow истории при изменении ширины (строки истории сохраняют
    исходную ширину).

Соглашения ----------

Ошибки - sentinel-значения с префиксом Err (см. errors.go). Паники нет:
на некорректном вводе (мусорные байты, огромные параметры, обрезанные
последовательности) парсер продолжает работу и не выходит за границы. Это
проверяется fuzz-тестами (см. fuzz_test.go).

CONSTANTS

const (
	// AttrBold - жирный текст (SGR 1).
	AttrBold uint32 = 1 << iota
	// AttrFaint - приглушённый текст (SGR 2).
	AttrFaint
	// AttrItalic - курсив (SGR 3).
	AttrItalic
	// AttrUnderline - подчёркивание (SGR 4).
	AttrUnderline
	// AttrBlink - мигание (SGR 5), медленное.
	AttrBlink
	// AttrReverse - инверсия цветов (SGR 7).
	AttrReverse
	// AttrConceal - невидимый текст (SGR 8).
	AttrConceal
	// AttrStrike - зачёркивание (SGR 9).
	AttrStrike
)
    Атрибуты клетки (младшие биты поля Cell.A).

const (
	// UnderlineNone - без подчёркивания.
	UnderlineNone = iota
	// UnderlineSingle - обычная линия (SGR 4).
	UnderlineSingle
	// UnderlineDouble - двойная линия (SGR 4:2).
	UnderlineDouble
	// UnderlineCurly - волнистая линия (SGR 4:3).
	UnderlineCurly
	// UnderlineDotted - пунктир (SGR 4:4).
	UnderlineDotted
	// UnderlineDashed - штрих (SGR 4:5).
	UnderlineDashed
)
    Стили подчёркивания (SGR 4:x).

const (
	// SelectionMinContrast - фон выделения к обычному фону (SC 1.4.11).
	SelectionMinContrast = 3.0
	// SelectionTextMinContrast - текст на фоне выделения (SC 1.4.3 AA).
	SelectionTextMinContrast = 4.5
)
    Пороги контраста выделения (WCAG 2.1).

const HoverMinContrast = 3.0
    HoverMinContrast - минимальный контраст заливки НАВЕДЕНИЯ к фону (WCAG 2.1
    SC 1.4.11, Non-text Contrast): подсветка кнопки/плашки обязана быть видна,
    иначе «наведение не работает» (жалобы пользователя 2026.11.28, баг 0236).

const TabHoverMix = 0.50
    TabHoverMix - доля цвета текста в заливке наведения (SPEC U3/UI-STYLE).

    0.50 даёт контраст к фону 2.8..4.5 на встроенных палитрах (WCAG для
    элементов управления - 3:1) и остаётся читаемым для подписи (контраст текста
    к заливке >= 2.3). Прежние 0.10 (контраст ~1.2) и 0.32 (~2:1) пользователь
    воспринимал как отсутствие реакции (баг 0236, третья итерация 2026.11.28).


VARIABLES

var (
	// ErrSmallSize - неположительный размер экрана.
	ErrSmallSize = errors.New("vt: screen size must be positive")
	// ErrNoTerminal - операция требует созданного терминала.
	ErrNoTerminal = errors.New("vt: terminal is nil")
)
    Sentinel-ошибки пакета (сравнивать через errors.Is).

var ErrBadTheme = fmt.Errorf("vt: bad theme")
    ErrBadTheme - тема не проходит проверку (нет цветов, неверный hex и т.п.).

var StandardThemeNames = []string{
	"classic",
	"dark", "light", "green-unix", "youth", "cyberpunk",
	"dracula", "gruvbox", "nord", "catppuccin", "tokyo-night",
	"one-dark", "one-half",
	"gost",
}
    StandardThemeNames - имена встроенных тем в порядке показа.

    Первой идёт тема по умолчанию - classic (палитра классических эмуляторов,
    SPEC W6), затем собственные темы legacyproject, затем популярные палитры
    (Dracula, Gruvbox, Nord, Catppuccin, Tokyo Night, One Dark, One Half) - их
    значения взяты из официальных палитр авторов тем.


FUNCTIONS

func BuiltinThemeNames() []string
    BuiltinThemeNames возвращает отсортированный список встроенных тем.

func ContrastRatio(a, b color.RGBA) float64
    ContrastRatio возвращает отношение контраста двух цветов по WCAG 2.1 (от 1
    до 21). Альфа-канал игнорируется: цвета должны быть уже наложенными на фон
    (см. SelectionBackground).

func IsNone(c PackedColor) bool
    IsNone сообщает, что цвет не задан (используется умолчание темы).

func MarshalTheme(t Theme) ([]byte, error)
    MarshalTheme сериализует тему в YAML (используется для --genconf темы и для
    сохранения пользовательских тем).

func MaskString(m GraphicsMask) string
    MaskString возвращает нормализованную запись маски (all/off/список).

func PaletteIndex(c PackedColor) (int, bool)
    PaletteIndex возвращает индекс палитры и true, если цвет - индекс.

func RuneWidth(r rune) int
    RuneWidth возвращает ширину руны в колонках: 0 (не занимает места),
    1 (обычный символ) или 2 (широкий).

func Split(c PackedColor) (r, g, b uint8, ok bool)
    Split возвращает компоненты прямого цвета и true, если цвет - RGB.


TYPES

type Callbacks struct {
	// Title вызывается при смене заголовка окна (OSC 0/2).
	Title func(string)

	// IconName вызывается при смене имени иконки (OSC 1).
	IconName func(string)

	// WorkingDirectory вызывается при сообщении о рабочем каталоге (OSC 7).
	WorkingDirectory func(string)

	// Bell вызывается при получении BEL.
	Bell func()

	// AltScreen вызывается при переключении alternate screen.
	AltScreen func(on bool)

	// CursorPosition вызывается при перемещении курсора.
	CursorPosition func(x, y int)

	// Hyperlink вызывается при установке/снятии гиперссылки (OSC 8);
	// пустая строка означает снятие.
	Hyperlink func(url string)

	// Clipboard вызывается при OSC 52 (payload - base64 из
	// последовательности; декодирование - на стороне UI).
	Clipboard func(payload string)

	// Reply получает ответы терминала на запросы программы (DSR/DA).
	// Вызывающий должен отправить эти байты в pty.
	Reply func([]byte)

	// Damage вызывается, когда состояние экрана изменилось и нужна
	// перерисовка. Может вызываться очень часто: UI должен объединять
	// вызовы (например, перерисовывать не чаще кадра).
	Damage func()
}
    Callbacks - обработчики событий терминала. Все поля необязательны:
    nil-функция просто не вызывается.

    ВАЖНО: строковые аргументы Title, IconName, WorkingDirectory, Hyperlink и
    Clipboard передаются СЫРЫМИ (неэкранированными) из потока PTY. Потребитель
    библиотеки обязан сам очищать управляющие символы перед выводом в UI,
    журнал или системный API (аудит AUD-1-19).

type Cell struct {
	// R - базовая руна клетки; 0 означает пустую клетку.
	//
	// Комбинирующие символы (диакритика, эмодзи-последовательности) в
	// клетку не помещаются: они хранятся в line.extra по номеру колонки
	// (редкий случай, поэтому платим за него только когда он встречается).
	R rune

	// FG - цвет текста в упакованном виде (см. PackedColor), 0 - умолчание темы.
	FG uint32

	// BG - цвет фона в упакованном виде, 0 - умолчание темы.
	BG uint32

	// A - атрибуты: младшие 8 бит - Attr*, биты 16..23 - ширина (1 или 2),
	// биты 24..26 - стиль подчёркивания.
	A uint32
}
    Cell - клетка экрана. Размер структуры ровно 16 байт (проверяется тестом
    Test_Cell_Size): руна, цвет текста, цвет фона и упакованные атрибуты с
    шириной.

func (c Cell) IsZero() bool
    IsZero сообщает, что клетка пустая и без оформления.

func (c Cell) Underline() int
    Underline возвращает стиль подчёркивания клетки.

func (c Cell) Width() int
    Width возвращает ширину клетки в колонках (1 или 2).

type FindResult struct {
	// Line - абсолютная строка: 0..ScrollbackLen()-1 - история,
	// ScrollbackLen().. - видимый экран.
	Line int
	// Col - колонка начала вхождения (в символах экрана).
	Col int
	// Len - длина вхождения в символах экрана.
	Len int
}
    FindResult - найденное вхождение текста в историю/экран (TERM-02: поиск по
    прокрутке).

type GraphicPlacement struct {
	// ID - идентификатор изображения (kitty i=; для остальных - внутренний).
	ID uint32
	// Protocol - протокол, которым изображение получено.
	Protocol GraphicsProtocol
	// Revision растёт при каждом новом изображении (смена данных).
	Revision uint64
	// ImageWidth, ImageHeight - размеры изображения в пикселях.
	ImageWidth, ImageHeight int
	// Pix - пиксели RGBA (premultiplied), только чтение.
	Pix []byte
	// Col, Row - левый верхний угол размещения в клетках экрана.
	Col, Row int
	// Cols, Rows - размер размещения в клетках (дробный для px/%).
	Cols, Rows float64
	// OffsetX, OffsetY - смещение внутри клетки в долях клетки (kitty X/Y).
	OffsetX, OffsetY float64
	// SrcX, SrcY, SrcW, SrcH - исходный прямоугольник изображения.
	SrcX, SrcY, SrcW, SrcH int
	// Z - порядок наложения (меньше - раньше, ниже).
	Z int
}
    GraphicPlacement - видимое размещение изображения (снимок для отрисовки).

type GraphicsMask uint8
    GraphicsMask - включённые протоколы (политика terminal.graphics).

const (
	// GraphicsOff - графика выключена.
	GraphicsOff GraphicsMask = 0
	// GraphicsSixelMask - разрешён sixel.
	GraphicsSixelMask GraphicsMask = 1 << iota
	// GraphicsKittyMask - разрешён kitty graphics.
	GraphicsKittyMask
	// GraphicsITerm2Mask - разрешены iTerm2 inline images.
	GraphicsITerm2Mask
	// GraphicsAll - разрешены все поддерживаемые протоколы.
	GraphicsAll = GraphicsSixelMask | GraphicsKittyMask | GraphicsITerm2Mask
)
    Маска протоколов.

func ParseGraphicsMask(s string) (GraphicsMask, bool)
    ParseGraphicsMask разбирает значение terminal.graphics: "off" | "all" |
    "sixel" | "kitty" | "iterm2" | список через запятую. Пустая строка - "all"
    (умолчание). Неизвестное значение - false.

type GraphicsProtocol uint8
    GraphicsProtocol - протокол терминальной графики.

const (
	// GraphicsNone - нет протокола (нулевое значение).
	GraphicsNone GraphicsProtocol = iota
	// GraphicsSixel - sixel (DEC DCS ... q).
	GraphicsSixel
	// GraphicsKitty - kitty graphics (APC G).
	GraphicsKitty
	// GraphicsITerm2 - iTerm2 inline images (OSC 1337;File=...).
	GraphicsITerm2
)
    Протоколы изображений.

func (p GraphicsProtocol) String() string
    String возвращает имя протокола (для журнала и тестов).

type Modes struct {
	// CursorVisible - показывать курсор (DECSET 25).
	CursorVisible bool

	// CursorBlink - курсор мигает (DECSET 12).
	CursorBlink bool

	// AppCursor - клавиши курсора в «прикладном» режиме (DECSET 1, DECCKM):
	// стрелки кодируются как ESC O A вместо ESC [ A.
	AppCursor bool

	// BracketedPaste - вставка оборачивается в ESC[200~ .. ESC[201~ (2004).
	BracketedPaste bool

	// MouseMode - режим сообщения о мыши.
	MouseMode MouseMode

	// MouseSGR - расширенное кодирование мыши SGR (1006).
	MouseSGR bool

	// MouseURXVT - кодирование urxvt (1015).
	MouseURXVT bool

	// FocusEvents - сообщать о получении/потере фокуса (1004).
	FocusEvents bool

	// AltScreen - активен alternate screen (47/1047/1049).
	AltScreen bool

	// ReverseVideo - инверсия экрана (DECSCNM, режим 5).
	ReverseVideo bool

	// SyncOutput - синхронный вывод (2026): рендер откладывается до сброса.
	SyncOutput bool

	// InsertMode - режим вставки (IRM, CSI 4 h).
	InsertMode bool
}
    Modes - состояние режимов терминала (то, что программа включила
    escape-последовательностями).

type MouseMode int
    MouseMode - режим сообщения о мыши, запрошенный программой.

const (
	// MouseOff - программа не запрашивала события мыши; терминал
	// использует мышь локально (выделение, прокрутка истории).
	MouseOff MouseMode = iota
	// MouseX10 - только нажатия (DECSET 9).
	MouseX10
	// MouseButton - нажатия и отпускания (DECSET 1000).
	MouseButton
	// MouseDrag - то же плюс движение с нажатой кнопкой (DECSET 1002).
	MouseDrag
	// MouseAny - любое движение (DECSET 1003).
	MouseAny
)
    Режимы мыши (DECSET 9/1000/1002/1003).

func (m MouseMode) String() string
    String возвращает имя режима мыши ("off", "1000", ...).

type PackedColor = uint32
    PackedColor - цвет в упакованном виде для Cell.FG/Cell.BG.

func PaletteColor(i int) PackedColor
    PaletteColor упаковывает индекс палитры (0..255).

func RGBColor(r, g, b uint8) PackedColor
    RGBColor упаковывает прямой цвет (truecolor).

type Terminal struct {
	// Has unexported fields.
}
    Terminal - эмулятор терминала: разбирает поток байтов и ведёт модель экрана
    (основной экран, alternate screen, история строк, режимы).

    Terminal безопасен для одновременного использования из двух горутин: одна
    пишет вывод (Write), другая читает состояние (Cell, Cursor, ...). Внутренняя
    блокировка - мьютекс; для отрисовки кадра удобнее взять Lock()/Unlock() один
    раз на кадр (см. пример в doc.go пакета pkg/fyneterm).

func MustNew(cols, rows int) *Terminal
    MustNew - как New, но паникует при некорректном размере. Предназначен для
    тестов и инициализации с константами; в рабочем коде используйте New.

func New(cols, rows int) (*Terminal, error)
    New создаёт терминал заданного размера в знаках (колонки × строки).

    Начальные значения: тема по умолчанию "classic" (DefaultTheme), история
    отключена (см. SetScrollback), курсор виден, автоперенос включён.

func (t *Terminal) Callbacks() Callbacks
    Callbacks возвращает текущие обработчики.

func (t *Terminal) Cell(x, y int) Cell
    Cell возвращает клетку видимого экрана. Для координат вне экрана
    возвращается пустая клетка.

func (t *Terminal) ClearScrollback()
    ClearScrollback очищает историю.

func (t *Terminal) Cursor() (x, y int, visible bool)
    Cursor возвращает позицию курсора и его видимость.

func (t *Terminal) CursorShape() (shape int, blink bool)
    CursorShape возвращает форму курсора (DECSCUSR: 0..6) и признак мигания.

func (t *Terminal) Damage() bool
    Damage сообщает, что-то изменилось с прошлого вызова, и сбрасывает признак.
    Используется рендером для решения «рисовать ли кадр».

func (t *Terminal) Find(text string, from, fromCol int, backward bool) (
	FindResult, bool)
    Find ищет text (без учёта регистра) начиная с абсолютной строки from и
    колонки fromCol. backwards=true - в обратную сторону, до начала.

    Поиск идёт построчно: совпадение не переносится через границу строк (в
    терминале перенос - свойство вывода, а не текст программы). Пустой запрос и
    отсутствие вхождений дают (FindResult{}, false).

func (t *Terminal) Flush()
    Flush завершает разбор (сбрасывает неполную UTF-8 последовательность).
    Вызывается при закрытии потока, чтобы последний символ не потерялся.

func (t *Terminal) Graphics() GraphicsMask
    Graphics возвращает текущую политику терминальной графики.

func (t *Terminal) HistoryCell(x, line int) (Cell, bool)
    HistoryCell возвращает клетку истории: 0 - самая старая строка. Для
    координат вне истории возвращается пустая клетка и false.

func (t *Terminal) HistoryText() string
    HistoryText возвращает текст истории (0 - самая старая строка).

func (t *Terminal) LineExtra(x, y int) string
    LineExtra возвращает комбинирующие символы, накопленные для колонки x строки
    y (пустая строка, если их нет).

func (t *Terminal) LinkAt(x, y int) string
    LinkAt возвращает гиперссылку (OSC 8) клетки экрана (x, y); y - строка
    экрана, x - колонка. Пустая строка - ссылки нет (TERM-03: Ctrl+клик).
    URL СЫРОЙ: очищайте перед показом/открытием (аудит AUD-2-28).

func (t *Terminal) Lock()
    Lock захватывает блокировку терминала (для отрисовки кадра целиком).

func (t *Terminal) Logger() *xlog.Logger
    Logger возвращает текущий журнал (может быть nil).

func (t *Terminal) Modes() Modes
    Modes возвращает текущие режимы терминала.

func (t *Terminal) Reset()
    Reset выполняет полный сброс (RIS): экран, режимы, перо, история.

func (t *Terminal) Resize(cols, rows int) error
    Resize меняет размер экрана. Содержимое сохраняется, лишние строки сверху
    уходят в историю, строки истории ширину не меняют (reflow не выполняется).

func (t *Terminal) RowCells(line int) (cells []Cell, extras []string, ok bool)
    RowCells возвращает клетки строки в АБСОЛЮТНЫХ координатах
    (0..ScrollbackLen()-1 - история, ScrollbackLen().. - видимый экран) и её
    комбинирующие символы. ok=false - строка вне буфера (например, вытеснена
    из истории). Нужно сверке выделения (баг 0240): текст под выделением
    проверяется и когда строка прокручена из вида.

    Возвращаемые срезы - копии (можно хранить после снятия блокировки).

func (t *Terminal) ScreenText() string
    ScreenText возвращает текст видимого экрана (строки через "\n", хвостовые
    пробелы обрезаны). Предназначено для тестов и отладки.

func (t *Terminal) ScrollbackLen() int
    ScrollbackLen возвращает число строк в истории.

func (t *Terminal) ScrollbackMax() int
    ScrollbackMax возвращает предельную глубину истории (0 - отключена).

func (t *Terminal) SetCallbacks(cb Callbacks)
    SetCallbacks устанавливает обработчики событий.

func (t *Terminal) SetCellSize(w, h int)
    SetCellSize сообщает метрики клетки в пикселях (для авторазмеров
    kitty/iTerm2). Вызывается виджетом при смене шрифта/масштаба; значения <= 0
    возвращают умолчание.

func (t *Terminal) SetGraphics(mask GraphicsMask)
    SetGraphics задаёт политику терминальной графики (SPEC IMG).

func (t *Terminal) SetLogger(log *xlog.Logger)
    SetLogger задаёт журнал (nil - молчать). Используется логгер проекта
    github.com/azorg/xlog: в нём есть уровни trace/flood, которых нет в
    *slog.Logger (SPEC Q8 в cterm/SPEC.txt).

    Пакет vt - библиотека: он принимает логгер явно и никогда не пишет в
    хот-путь парсера без проверки уровня.

func (t *Terminal) SetScrollback(lines int)
    SetScrollback задаёт предельную глубину истории в строках (0 - отключить
    историю, отрицательное значение игнорируется).

func (t *Terminal) SetTheme(th Theme)
    SetTheme устанавливает цветовую тему.

func (t *Terminal) Size() (cols, rows int)
    Size возвращает текущий размер экрана в знаках.

func (t *Terminal) Theme() Theme
    Theme возвращает копию текущей темы.

func (t *Terminal) Title() string
    Title возвращает заголовок окна, установленный программой (OSC 0/2). Строка
    СЫРАЯ (управляющие символы не удалены): потребитель обязан очистить её перед
    показом/журналом (аудит AUD-2-28).

func (t *Terminal) Unlock()
    Unlock освобождает блокировку.

func (t *Terminal) UnsupportedSequences() map[string]int
    UnsupportedSequences возвращает счётчики неподдержанных последовательностей
    (для диагностики и тестов).

func (t *Terminal) VisibleCells(off int, cells []Cell, extras []string) (
	[]Cell, []string, int, int)
    VisibleCells отдаёт видимую часть экрана ДЛЯ ОТРИСОВКИ за один захват
    блокировки: cells[y*cols+x] - клетка, extras[y*cols+x] - её комбинирующие
    символы ("" если нет).

    off - прокрутка в историю в строках (0 - живой экран). Семантика клеток
    та же, что у Cell/HistoryCell/LineExtra: вне экрана и вне истории - пустая
    клетка. Срезы переиспользуются (рендер зовёт метод на каждый кадр):
    при нехватке длины они пересоздаются, поэтому результат надо брать из
    возвращённых значений.

func (t *Terminal) VisibleImages(off int, dst []GraphicPlacement) []GraphicPlacement
    VisibleImages отдаёт видимые размещения изображений для отрисовки.
    off - прокрутка в историю (как у VisibleCells). Пиксели Pix не копируются и
    доступны только для чтения; dst переиспользуется.

func (t *Terminal) WorkingDirectory() string
    WorkingDirectory возвращает рабочий каталог из OSC 7 (если программа его
    сообщила). Строка СЫРАЯ: очищайте перед показом (аудит AUD-2-28).

func (t *Terminal) Write(b []byte) (int, error)
    Write разбирает порцию вывода программы. Реализует io.Writer, поэтому вывод
    pty можно копировать напрямую: io.Copy(term, ptmx).

type Theme struct {
	// Name - идентификатор темы ("dark", "light", ...).
	Name string `yaml:"name" json:"name"`

	// Description - человекочитаемое описание (для --theme-list).
	Description string `yaml:"description,omitempty" json:"description,omitempty"`

	// Background - цвет фона терминала.
	Background color.RGBA `yaml:"background" json:"background"`

	// Foreground - цвет текста по умолчанию.
	Foreground color.RGBA `yaml:"foreground" json:"foreground"`

	// Cursor - цвет курсора.
	Cursor color.RGBA `yaml:"cursor" json:"cursor"`

	// Selection - цвет выделения (альфа-канал учитывается при отрисовке).
	Selection color.RGBA `yaml:"selection" json:"selection"`

	// Normal - 8 нормальных цветов ANSI (индексы палитры 0..7).
	Normal []color.RGBA `yaml:"normal" json:"normal"`

	// Bright - 8 ярких цветов ANSI (индексы палитры 8..15).
	Bright []color.RGBA `yaml:"bright" json:"bright"`

	// Цвета ПАНЕЛИ ВКЛАДОК (SPEC U3 п.2): активная/неактивная плашки,
	// наведение и крестик. Если не заданы в теме (старые/пользовательские
	// файлы), Build выводит их из Background/Foreground - контраст
	// гарантирован при любой палитре (баг 2026.11.20: на теме GOST
	// активная вкладка сливалась с фоном, крестик был почти невидим).
	TabActive   color.RGBA `yaml:"tab-active,omitempty" json:"tab-active,omitempty"`
	TabActiveFg color.RGBA `yaml:"tab-active-fg,omitempty" json:"tab-active-fg,omitempty"`
	TabHover    color.RGBA `yaml:"tab-hover,omitempty" json:"tab-hover,omitempty"`
	TabClose    color.RGBA `yaml:"tab-close,omitempty" json:"tab-close,omitempty"`

	// Opacity - псевдопрозрачность фона: 1.0 - непрозрачный, 0.0 -
	// полностью прозрачный (видна подложка). В yaml необязателен.
	Opacity float64 `yaml:"opacity,omitempty" json:"opacity,omitempty"`

	// Palette - итоговая палитра 256 цветов; заполняется Build.
	Palette [256]color.RGBA `yaml:"-" json:"-"`

	// BgDefault - фон темы с учётом Opacity (используется рендером).
	BgDefault color.RGBA `yaml:"-" json:"-"`
}
    Theme - цветовая тема терминала: палитра 256 цветов, цвета текста, фона,
    курсора и выделения.

    Палитра строится из 8 нормальных и 8 ярких цветов: индексы 0..15 - базовые,
    16..231 - куб 6x6x6, 232..255 - серая шкала. Такая раскладка совпадает с
    xterm, поэтому программы, использующие 256 цветов, выглядят предсказуемо.

func BuiltinTheme(name string) (Theme, bool)
    BuiltinTheme возвращает копию встроенной темы по имени. Второй результат -
    false, если темы с таким именем нет.

func DefaultTheme() Theme
    DefaultTheme возвращает встроенную тему "classic" - палитру классических
    эмуляторов (SPEC W6, баг 0020).

    Программа, рассчитанная на привычные цвета (mc, vim, htop), по умолчанию
    выглядит так же, как в xfce4-terminal и консоли Linux.

func LoadTheme(data []byte) (Theme, error)
    LoadTheme читает тему из YAML (или JSON - goccy/go-yaml понимает оба формата
    по содержимому).

func (t *Theme) BackgroundColor() color.RGBA
    BackgroundColor возвращает фон темы с учётом прозрачности.

func (t *Theme) Build() error
    Build проверяет тему и достраивает палитру 256 цветов и фон с учётом
    прозрачности. Метод идемпотентен; вызывается после загрузки YAML.

func (t Theme) Clone() Theme
    Clone возвращает глубокую копию темы (срезы цветов копируются).

func (t *Theme) Color(c PackedColor, def color.RGBA) color.RGBA
    Color преобразует упакованный цвет в color.RGBA с учётом палитры темы.
    Если цвет не задан, возвращается def.

func (t *Theme) EnsureHoverContrast()
    EnsureHoverContrast доводит TabHover до видимого контраста с фоном.

    Причина: автор темы (или экспорт темы) мог задать tab-hover почти равным
    фону - тогда наведение у кнопок «+»/«×»/«⋯» и ручки плиток не видно вовсе
    (реальный случай: tab-hover {27,32,36} при фоне {7,11,15}, контраст ~1.15).
    Смешиваем с TabActiveFg (цвет подписи плашки) - это нейтральный оттенок
    темы, поэтому палитра не «портится»; на тёмной теме заливка светлеет,
    на светлой - темнеет. Идемпотентно: если контраст уже достаточен, значение
    не меняется (Build можно звать многократно).

func (t *Theme) EnsurePalette()
    EnsurePalette достраивает палитру, если тема собрана не через Build.

func (t *Theme) EnsureSelectionContrast()
    EnsureSelectionContrast доводит фон выделения до порогов
    SelectionMinContrast/SelectionTextMinContrast (WCAG 2.1), сохраняя оттенок
    темы: цвет выделения смешивается с белым (тёмный фон) или с чёрным (светлый
    фон) до достижения порога.

    Вызывается из Build: тема со «слишком прозрачным» selection получает
    заметное выделение, а не бледный фон. Если порог недостижим (крайние цвета),
    берётся направление, максимизирующее контраст.

func (t *Theme) ForegroundColor() color.RGBA
    ForegroundColor возвращает цвет текста по умолчанию.

func (t *Theme) HoverFill() color.RGBA
    HoverFill возвращает заливку наведения, пригодную для отрисовки: TabHover
    темы, доведённый до HoverMinContrast (см. EnsureHoverContrast). Работает и
    для темы, не прошедшей Build (значение tab-hover не задано - выводится из
    фона/текста, как в Build).

func (t *Theme) SelectionBackground() color.RGBA
    SelectionBackground возвращает ФАКТИЧЕСКИЙ цвет фона выделения: цвет
    Selection темы (с альфой) поверх обычного фона. Именно он сравнивается с
    фоном по контрасту, поэтому метрика не зависит от значения альфы.

func (t *Theme) SelectionText(fg color.RGBA) color.RGBA
    SelectionText возвращает цвет ТЕКСТА на фоне выделения: из обычного цвета
    текста и цвета фона выбирается тот, что даёт больший контраст с фоном
    выделения (WCAG 2.1 SC 1.4.3, порог SelectionTextMinContrast).

    Нужен потому, что фон выделения ради видимости (3:1) на тёмной теме
    становится светлым: светлый текст на нём нечитаем, и выбранный текст
    рисуется цветом фона темы (инверсия), как в xterm.

func (t *Theme) SelectionVisible() color.RGBA
    SelectionVisible возвращает фон выделения, ДОВЕДЁННЫЙ до порогов контраста
    (SelectionMinContrast к фону, SelectionTextMinContrast к тексту темы):
    оттенок темы сохраняется (смешивание с белым на тёмном фоне и с чёрным на
    светлом), но бледное выделение не рисуется - пользователь должен видеть,
    что текст выделен (замечание пользователя 2026.11.20, метрика WCAG вместо
    «на глаз»).

