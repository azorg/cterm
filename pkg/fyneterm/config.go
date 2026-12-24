// File: "config.go"

package fyneterm

import (
	"errors"
	"fmt"
	"image"
	"os"
	"strings"
	"time"

	"github.com/azorg/cterm/pkg/vt"
	"github.com/azorg/xlog"

	"fyne.io/fyne/v2"
)

// Ошибки пакета (сравнивать через errors.Is).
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

// debugOn сообщает, что включена отладочная печать (FYNETERM_DEBUG=1).
func debugOn() bool {
	v := os.Getenv("FYNETERM_DEBUG")
	return v == "1" || v == "true" || v == "on"
}

// debugf печатает отладочное сообщение в stderr (только при debugOn).
func debugf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "fyneterm: "+format+"\n", args...)
}

// FontConfig - настройки шрифта терминала.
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

// DefaultFontConfig возвращает настройки шрифта по умолчанию.
//
// 14 pt - как в типовом xfce4-terminal; при системном моноширинном шрифте
// это клетка 11x22 px, при Terminus (TTF) - 9x20 px (высота клетки -
// ascent+descent шрифта без межстрочного зазора, чтобы псевдографика
// не рвалась между строками).
func DefaultFontConfig() FontConfig {
	return FontConfig{Size: 14, Zoom: 1}
}

// pt возвращает действующий размер шрифта в пунктах с учётом Zoom.
func (f FontConfig) pt() float64 {
	size := f.Size
	if size <= 0 {
		size = 14
	}
	zoom := f.Zoom
	if zoom <= 0 {
		zoom = 1
	}
	return size * zoom
}

// Config - настройки виджета терминала. Нулевое значение допустимо:
// недостающие поля заменяются значениями по умолчанию (см. normalize).
// WallpaperMode - способ раскладки подложки псевдопрозрачности.
//
// Терминал не может быть действительно прозрачным (у Fyne нет API
// прозрачности окна), поэтому фон имитируется: под окно подкладывается
// та часть ФОНА РАБОЧЕГО СТОЛА, которая под ним находится (как в
// xfce4-terminal и konsole).
type WallpaperMode int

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

// String возвращает имя режима подложки.
func (m WallpaperMode) String() string {
	switch m {
	case WallpaperFill:
		return "fill"
	case WallpaperDesktop:
		return "desktop"
	case WallpaperPixels:
		return "pixels"
	}
	return "none"
}

// DesktopStyle - стиль раскладки обоев рабочего стола (значения XFCE:
// xfdesktop image-style).
type DesktopStyle int

// Стили раскладки обоев (как в xfdesktop: 0..5).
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

// String возвращает имя стиля раскладки обоев.
func (s DesktopStyle) String() string {
	switch s {
	case DesktopTiled:
		return "tiled"
	case DesktopCentered:
		return "centered"
	case DesktopStretched:
		return "stretched"
	case DesktopScaled:
		return "scaled"
	}
	return "zoomed"
}

// DesktopStyleFromXFCE переводит значение image-style из xfconf
// (0..5) в стиль раскладки. Неизвестное значение - DesktopZoomed:
// заполнить экран безопаснее, чем оставить пустые поля.
func DesktopStyleFromXFCE(style int) DesktopStyle {
	switch style {
	case 2:
		return DesktopTiled
	case 1:
		return DesktopCentered
	case 3:
		return DesktopStretched
	case 4:
		return DesktopScaled
	}
	return DesktopZoomed
}

// WindowRectFunc возвращает прямоугольник экрана и прямоугольник окна
// в пикселях экрана (начало координат - левый верхний угол экрана).
type WindowRectFunc func() (screen, win image.Rectangle, err error)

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

// BellMode - поведение терминала при получении символа BEL (0x07).
type BellMode int

// Режимы звонка (SPEC T13).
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

// String возвращает имя режима ("visual", "off", "audible", "both").
func (m BellMode) String() string {
	switch m {
	case BellOff:
		return "off"
	case BellAudible:
		return "audible"
	case BellBoth:
		return "both"
	}
	return "visual"
}

// ParseBellMode разбирает значение конфигурации (off|visual|audible|both).
func ParseBellMode(s string) (BellMode, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "visual", "on", "flash":
		return BellVisual, nil
	case "off", "none", "silent":
		return BellOff, nil
	case "audible", "sound", "beep":
		return BellAudible, nil
	case "both", "all":
		return BellBoth, nil
	}
	return BellVisual, fmt.Errorf("%w: bell mode %q (use off|visual|audible|both)",
		ErrBadConfig, s)
}

// bellInterval - минимальный интервал между сигналами BEL (rate limit).
const bellInterval = 100 * time.Millisecond

// DefaultConfig возвращает конфигурацию по умолчанию.
// defaultWordSeparators - умолчание границ слова (SPEC I5): близко к
// набору kitty/VTE/Windows Terminal; пробел/таб всегда разделители.
const defaultWordSeparators = " \t\n,.;:!?()[]{}\"'`/\\|<>@#$%^&*+=~"

func DefaultConfig() Config {
	th := vt.DefaultTheme()
	return Config{
		Theme:          th,
		Font:           DefaultFontConfig(),
		Scrollback:     10000,
		Opacity:        1,
		CopyOnSelect:   true,
		WordSeparators: defaultWordSeparators,
		FrameInterval:  0,
	}
}

// normalize дополняет нулевые поля значениями по умолчанию.
func (c *Config) normalize() {
	if c.Theme.Name == "" && len(c.Theme.Normal) == 0 {
		// Тема не задана - берём ту, что уже стоит у движка (у свежего
		// терминала это "classic"). Иначе виджет затирал тему, заданную
		// приложением через Terminal.SetTheme (баг 0009).
		if c.Terminal != nil {
			c.Theme = c.Terminal.Theme()
		} else {
			c.Theme = vt.DefaultTheme()
		}
	}
	_ = c.Theme.Build()
	if c.Font.Size <= 0 {
		c.Font.Size = DefaultFontSize
	}
	if c.Font.Zoom <= 0 {
		c.Font.Zoom = 1
	}
	// «Не задано» (нулевая конфигурация) - непрозрачный фон; явный 0
	// (OpacitySet) - полностью прозрачный (SPEC W7).
	if !c.OpacitySet && c.Opacity <= 0 {
		c.Opacity = 1
	}
	c.Opacity = clampOpacity(c.Opacity)
	if c.WordSeparators == "" {
		c.WordSeparators = defaultWordSeparators
	}
	if c.Graphics == "" {
		c.Graphics = vt.MaskString(vt.GraphicsAll)
	}
	if c.FrameInterval < 0 {
		c.FrameInterval = 0
	}
	if c.ResizeHintDelay <= 0 {
		c.ResizeHintDelay = ResizeHintDelay
	}
	if c.FontHintDelay <= 0 {
		c.FontHintDelay = FontHintDelay
	}
	if c.WallpaperDarken < 0 {
		c.WallpaperDarken = 0
	}
	if c.WallpaperDarken > 1 {
		c.WallpaperDarken = 1
	}
	// Пустые привязки означают «взять умолчания»: так конфигурация без
	// секции keybindings работает как раньше. Если приложение передало
	// свой реестр действий (Config.Actions), привязки берутся из него -
	// не затираем их умолчаниями.
	if c.Actions == nil && c.Keybindings.isZero() {
		c.Keybindings = DefaultKeybindings()
	}
}

// validate проверяет обязательные поля.
func (c *Config) validate() error {
	if c.Terminal == nil {
		return ErrNoTerminal
	}
	if _, ok := vt.ParseGraphicsMask(c.Graphics); !ok {
		return fmt.Errorf("%w: terminal.graphics: %q", ErrBadConfig, c.Graphics)
	}
	return nil
}

// CursorStyle - форма курсора терминала (SPEC W4).
type CursorStyle int

// Формы курсора.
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

// String возвращает имя формы курсора для конфигурации.
func (s CursorStyle) String() string {
	switch s {
	case CursorBlock:
		return "block"
	case CursorNegative:
		return "negative"
	case CursorUnderline:
		return "underline"
	case CursorBar:
		return "bar"
	}
	return "program"
}

// FontStyle - базовое начертание терминала (SPEC W2a).
type FontStyle int

// Начертания базового шрифта.
const (
	FontRegular FontStyle = iota
	FontBold
	FontItalic
	FontBoldItalic
)

// String возвращает строку начертания.
func (s FontStyle) String() string {
	switch s {
	case FontBold:
		return "bold"
	case FontItalic:
		return "italic"
	case FontBoldItalic:
		return "bold-italic"
	}
	return "regular"
}

// Bold сообщает, что начертание жирное (или жирный курсив).
func (s FontStyle) Bold() bool { return s == FontBold || s == FontBoldItalic }

// Italic сообщает, что начертание курсивное (или жирный курсив).
func (s FontStyle) Italic() bool { return s == FontItalic || s == FontBoldItalic }

// ParseFontStyle разбирает начертание шрифта ("regular"/"", "bold",
// "italic", "bold-italic"; псевдонимы normal/oblique/bolditalic/bi).
// Неизвестное значение - ошибка (fail-closed).
func ParseFontStyle(v string) (FontStyle, error) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "", "regular", "normal":
		return FontRegular, nil
	case "bold", "semi-bold", "semibold":
		return FontBold, nil
	case "italic", "oblique":
		return FontItalic, nil
	case "bold-italic", "bolditalic", "bold+italic", "bi":
		return FontBoldItalic, nil
	}
	return FontRegular, fmt.Errorf("%w: font style %q", ErrBadConfig, v)
}

// Режимы синтетического жирного начертания (font.synthetic-bold).
const (
	// SyntheticBoldAuto - синтезировать только при отсутствии Bold-файла.
	SyntheticBoldAuto = "auto"
	// SyntheticBoldOn - синтезировать всегда.
	SyntheticBoldOn = "on"
	// SyntheticBoldOff - не синтезировать.
	SyntheticBoldOff = "off"
)

// ParseSyntheticBold проверяет режим синтетического жирного начертания
// ("" и "auto" - auto, "on"/"true"/"yes"/"1" - on, "off"/"false"/"no"/"0" -
// off). Неизвестное значение - ошибка (fail-closed).
func ParseSyntheticBold(v string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "", "auto":
		return SyntheticBoldAuto, nil
	case "on", "true", "yes", "1", "always":
		return SyntheticBoldOn, nil
	case "off", "false", "no", "0", "never":
		return SyntheticBoldOff, nil
	}
	return SyntheticBoldAuto, fmt.Errorf("%w: synthetic bold %q",
		ErrBadConfig, v)
}

// ParseCursorStyle разбирает форму курсора ("" - negative, "program"/
// "auto", "block",
// "negative", "underline", "bar"; регистр не важен). Пустая строка - block
// (умолчание терминала - прямоугольник, как в SPEC W4).
func ParseCursorStyle(v string) (CursorStyle, error) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "":
		// Умолчание cterm - инверсия клетки (решение пользователя
		// 2026.11.20); у программ без DECSCUSR курсор тоже negative.
		return CursorNegative, nil
	case "auto", "program", "decscusr":
		return CursorAuto, nil
	case "block", "rectangle":
		return CursorBlock, nil
	case "negative", "inverse", "reverse":
		return CursorNegative, nil
	case "underline", "under":
		return CursorUnderline, nil
	case "bar", "ibeam", "i-beam":
		return CursorBar, nil
	}
	return CursorAuto, fmt.Errorf("%w: cursor style %q", ErrBadConfig, v)
}

// EOF: "config.go"
