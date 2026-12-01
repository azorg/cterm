package fyneosk // import "github.com/azorg/cterm/pkg/fyneosk"

Package fyneosk — экранная клавиатура (OSK) для приложений на Fyne.

Пакет не зависит от cterm: это обычный виджет Fyne, который можно встроить
в любое приложение (терминал, поле ввода, киоск, планшет). Требования и
обоснование раскладки — OSK-SPEC.txt в этом же каталоге; cterm использует пакет
через флаг --osk (см. cmd/cterm).

# Возможности

  - Android-подобная раскладка QWERTY/ЙЦУКЕН + верхний «терминальный» ряд (Esc,
    Tab, Ctrl, Alt, Del, стрелки, Backspace);
  - страницы ?123 (символы) и Fn (F1…F12, Ins/Home/End/PgUp/PgDn);
  - Ctrl/Alt/Shift/Fn/?123 — ТРИ состояния по нажатиям: OFF → ONE-SHOT (на одну
    следующую клавишу) → LOCK (залипание);
  - спецклавиши с модификаторами дают xterm-последовательности (стрелки,
    Home/End, PgUp/PgDn, Del/Ins, Shift+Tab);
  - свёрнутый режим — один ряд с самым нужным (Esc, Tab, пробел, стрелки,
    Ctrl+C, Enter);
  - ввод по НАЖАТИЮ (эхо без ожидания отпускания) и автоповтор при удержании
    (пауза 400 мс, затем каждые 80 мс) - как у клавиатур Android; служебные
    клавиши (Enter, смена языка, ?123) не повторяются;
  - вспышка клавиши при нажатии (отключается FYNEOSK_ANIM=0);
  - палитра настраивается, раскладка и свёрнутость сохраняются силами приложения
    (пакет не пишет файлов).

# Быстрый старт

    sink := fyneosk.Sink{
    	Rune: func(r rune) { target.TypedRune(r) },
    	Key:  func(k fyne.KeyName) { target.KeyDown(&fyne.KeyEvent{Name: k}) },
    	Raw:  func(b []byte) { _, _ = target.Write(b) },
    }
    kb := fyneosk.New(sink)

    // Тап по клавише забирает фокус канвы: верните его целевому
    // виджету, иначе перестанет работать физическая клавиатура.
    kb.SetOnDone(func() { win.Canvas().Focus(target) })

    // Внизу окна: терминал (или поле ввода) сверху, клавиатура снизу.
    win.SetContent(container.NewBorder(nil, kb, nil, nil, target))

Высота клавиатуры — kb.MinSize().Height; если окно позиционируется по сетке
(терминал в клетках), добавьте её к высоте окна, чтобы строки не объедались
клавиатурой.

# Sink: куда уходят нажатия

  - Rune — обычный символ (уже с учётом Shift/раскладки/Alt: Alt+X приходит как
    ESC + X);
  - Key — именованная клавиша (fyne.KeyEscape и т.п.), когда для неё нет
    xterm-последовательности;
  - Raw — готовая последовательность байт (Ctrl+буква, стрелки с модификаторами,
    Esc, Tab, F1…F12).

Sink может быть частично заполнен: nil-функция просто игнорируется.

# Раскладка, состояние, палитра

    kb.SetLanguage(fyneosk.Russian) // English (умолчание) | Russian
    st := kb.State()                // {Language, Collapsed}
    kb.SetState(st)                 // восстановление при старте
    kb.SetCollapsed(true)           // свёрнутый ряд
    kb.SetPalette(fyneosk.DefaultPalette())

Файл состояния пакет НЕ пишет: у разных приложений разные каталоги и форматы.
cterm хранит его в ~/.local/state/cterm/osk.json (cmd/cterm/oskstate.go) - это
пример для подражания.

# Переменные окружения

Все необязательны и нужны в основном для отладки внешнего вида:

    FYNEOSK_ROW=56                высота обычного ряда (умолчание - компактно;
                                  планшет: 110)
    FYNEOSK_TOP=44                высота верхнего (терминального) ряда
                                  (планшет: 110)
    FYNEOSK_COMPACT=1             без цифрового ряда в базовой раскладке
    FYNEOSK_DEBUG_MODS=once|lock  предустановить состояния модификаторов
    FYNEOSK_DEBUG=1               печать геометрии в stderr
    FYNEOSK_ANIM=0                без вспышки; FYNEOSK_ANIM_MS=160 — длительность

Исторические имена CTERM_OSK_* / CTERM_ANIM / CTERM_ANIM_MS продолжают работать
(совместимость с cterm).

# Ограничения

  - панель рисует только себя: системная клавиатура ОС не отключается;
  - жесты (свайпы по пробелу, долгое нажатие) не поддерживаются - только тапы и
    состояния модификаторов (см. OSK-SPEC.txt, план);
  - шрифт клавиш берётся из темы Fyne: размер и начертание меняются только темой
    приложения.

Экранная клавиатура на Fyne (пакет fyneosk).

См. OSK-SPEC.txt - требования и обоснование; doc.go - как использовать виджет
автономно, вне cterm.

Кратко: Android-подобный основной блок + терминальный ряд сверху;
Ctrl/Alt/Shift/Fn/?123 - ТРИ состояния по нажатиям (OFF → ONE-SHOT → LOCK),
модификаторы применяются к следующей клавише; спецклавиши с модификаторами дают
xterm-последовательности.

CONSTANTS

const (
	ModOff     = modOff
	ModOneShot = modOnce
	ModLock    = modLock
)
    Состояния модификатора (для SetModifiers).


FUNCTIONS

func KeyScale() float32
    KeyScale возвращает действующий масштаб высоты клавиш (0 — авто).

func LocaleLayoutIDs(locale string) []string
    LocaleLayoutIDs выбирает коды раскладок для локали: LC_ALL → LC_CTYPE
    → LANG, без `.UTF-8`/`@mod`; точное совпадение, затем язык без региона;
    английская добавляется всегда (R25).

func RowHeights() (row, top float32)
    RowHeights возвращает действующие высоты рядов (обычный, верхний) в единицах
    Fyne: нужно тестам и диагностике (U-59).

func SelectLayouts(locale string, all []Layout) ([]Layout, int)
    SelectLayouts возвращает раскладки для локали в порядке показа и индекс
    первой (первая — из локали; английская — запасная).

func SetKeyScale(f float32)
    SetKeyScale задаёт высоту клавиш как долю их ширины: 0 — авто, иначе
    значение ограничивается 0.2..3.0 (утверждённое правило 2026.11.21: ширина
    клавиш фиксирована, высота регулируется в этих пределах). Действует на все
    ряды.

func SetRowHeights(row, top float32)
    SetRowHeights задаёт высоты рядов клавиатуры (px): обычного и верхнего
    «терминального». 0/отрицательное значение — оставить как есть. Вызывать до
    New (панель читает высоты при построении); используется мобильным режимом
    cterm для планшетных (крупных) клавиш.

func SetUIScale(f float32)
    SetUIScale задаёт масштаб интерфейса для клавиатуры: высоты рядов (и,
    соответственно, клавиши) умножаются на f (SPEC cterm W2c). Значение
    ограничивается 0.1..10.

func Validate(l Layout) error
    Validate проверяет раскладку (R28): обязательные блоки, пределы рядов,
    наличие ключевых символов/клавиш в Fn.


TYPES

type AltSpec struct {
	T string
	O string
}
    AltSpec - альтернативный символ клавиши (заготовка; в YAML-раскладках
    встроенных языков не используется).

type KeySpec struct {
	T         string
	S         string
	O         string
	Act       string
	Code      int
	N         int
	W         float32
	HasWeight bool
	Stretch   bool
	Fixed     bool
	Icon      string
	Alt       *AltSpec
}
    KeySpec - клавиша раскладки.

        T/S/O — надпись, Shift-надпись и вводимый символ для простых клавиш;
        Act   — действие (escape/tab/ctrl/raw/fkey/...), если клавиша не символ;
        Code  — код для Act=raw (Ctrl+C=3 и т.п.);
        N     — номер для Act=fkey (F1..F12);
        W     — вес/ширина (Space 3.2, Enter 1.5; 0 = 1);
        Fixed — символ не зависит от Shift (?123 и Fn);
        Icon  — векторная иконка вместо надписи (backspace).

type Language int
    Language - раскладка панели.

const (
	// English - латинская раскладка (умолчание).
	English Language = iota

	// Russian - русская раскладка (ЙЦУКЕН).
	Russian
)
type Layer int
    Layer - СЛОЙ содержимого (R35). Вторая ось матрицы: 4 геометрии × 4 слоя =
    16 состояний. Слой задаёт, что показывают буквенные места клавиатуры.

const (
	// LayerEN - латинские буквы (английская раскладка, «как POSIX»).
	LayerEN Layer = iota
	// LayerRU - русские буквы (ЙЦУКЕН).
	LayerRU
	// LayerSymbols - страница ?123 (цифры и пунктуация).
	LayerSymbols
	// LayerFn - страница Fn (F1…F12, навигация).
	LayerFn
)
func (l Layer) String() string
    String возвращает код слоя: EN, RU, ?123, Fn.

type Layout struct {
	ID       string
	Name     string
	Locales  []string
	Priority int

	// Top — общий верхний терминальный ряд (инвариант).
	Top []KeySpec
	// Views: portrait-full, portrait-compact, landscape-full,
	// landscape-compact. В каждом — содержательные ряды с нижним.
	Views     map[string]LayoutView
	Collapsed []KeySpec
	// Translations — подписи на экране для канонических имён клавиш
	// (Space, Hide, Enter, ...). В rows всегда английские имена.
	Translations map[string]string
}
    Layout - одна языковая раскладка целиком. Все ряды — данные (R27).

func LoadLayouts() ([]Layout, error)
    LoadLayouts читает встроенные YAML-раскладки, проверяет и возвращает их.

type LayoutView struct {
	Letters [][]KeySpec
	Symbols [][]KeySpec
	Fn      [][]KeySpec
}
    LayoutView - содержательные ряды одной геометрии/слоя сверху вниз. Верхний
    терминальный ряд общий (Layout.Top), последний ряд — нижний, он принадлежит
    раскладке.

type Mode int
    Mode - ГЕОМЕТРИЯ клавиатуры (R34). Язык (EN/RU) — ортогональное измерение,
    поэтому состояний 8: 4 режима × 2 языка. Свёрнутый вид — отдельное
    состояние, не режим.

const (
	// ModePortraitFull - портрет, полный (ряд цифр + 3 буквенных).
	ModePortraitFull Mode = iota
	// ModePortraitCompact - портрет, без ряда цифр (цифры на q…p).
	ModePortraitCompact
	// ModeLandscapeFull - альбом, полный.
	ModeLandscapeFull
	// ModeLandscapeCompact - альбом, без ряда цифр.
	ModeLandscapeCompact
)
func ModeByName(name string) (Mode, bool)
    ModeByName разбирает имя режима (portrait-full, p-c, landscape-compact …).

func (m Mode) String() string
    String возвращает короткий код режима: P-F, P-C, L-F, L-C.

type ModifierState = modState
    ModifierState — состояние залипающего модификатора (ModOff → ModOneShot →
    ModLock). Экспортируется для демонстраций/скриншотов и тестов.

type Orientation int
    Orientation - как выбирать раскладку: автоматически по окну (альбомная —
    когда окно шире, чем выше) или принудительно.

const (
	// OrientAuto - по размеру канвы (умолчание).
	OrientAuto Orientation = iota
	// OrientPortrait - всегда портретная (10/11 колонок).
	OrientPortrait
	// OrientLandscape - всегда альбомная (11 колонок, пунктуация в рядах).
	OrientLandscape
)
type Palette struct {
	KeyBG                             color.Color // фон клавиши
	KeyFG                             color.Color // надпись
	Fill                              color.Color // заливка модификатора (ONE-SHOT/LOCK)
	Cyan, Magenta, Yellow, Red, Green color.Color
	Blue                              color.Color // Del — отдельно от блока стрелок
}
    Palette - цвета клавиш. Нулевое значение заменяется DefaultPalette (см.
    New): акценты дают лёгкую тонировку фона, а не цвет надписи.

func DefaultPalette() Palette
    DefaultPalette - палитра по умолчанию («Varmilo VPM87 CMYK», R13).

type Panel struct {
	widget.BaseWidget

	// Has unexported fields.
}

func New(s Sink) *Panel

func (p *Panel) Collapsed() bool
    Collapsed сообщает, свёрнута ли панель в один ряд.

func (p *Panel) Compact() bool
    Compact сообщает, включён ли compact-режим.

func (p *Panel) CreateRenderer() fyne.WidgetRenderer

func (p *Panel) Language() Language
    Language возвращает текущую раскладку.

func (p *Panel) Layer() Layer
    Layer возвращает текущий слой содержимого (R35).

func (p *Panel) Layouts() []Layout
    Layouts возвращает активные раскладки.

func (p *Panel) MinSize() fyne.Size
    MinSize учитывает масштаб высоты клавиш: родитель должен отдать панели
    больше/меньше места, иначе при увеличении клавиш они вылезали/не прилипали к
    низу (баг 2026.11.21).

    Высота зависит от ТЕКУЩЕЙ ширины панели, но до первой раскладки ширина
    ещё не известна (0 или 1 px). Такая вырожденная ширина даёт доли пикселя —
    родитель отвёл бы клавиатуре «нулевую» высоту, и она бы пропала (баг 0079).
    Поэтому для неинформативной ширины отдаём базовый MinSize (авто-высоты
    рядов), а точная высота появится на следующем проходе раскладки — когда
    ширина уже известна.

func (p *Panel) Mode() Mode
    Mode возвращает текущую геометрию.

func (p *Panel) Orientation() Orientation
    Orientation возвращает текущий режим выбора раскладки.

func (p *Panel) Palette() Palette
    Palette возвращает действующую палитру.

func (p *Panel) Resize(size fyne.Size)
    Resize перестраивает панель при смене ориентации (R1). Ориентацию берём у
    КАНВЫ (окна), а не у самой панели: панель всегда шире, чем выше, и по ней
    ландшафт определялся бы всегда.

func (p *Panel) ScaleWidth() float32
    ScaleWidth возвращает ширину панели, к которой привязан key-scale. Нужна
    приложению, чтобы сохранить/восстановить ВЫСОТУ клавиш в пикселях при смене
    ширины окна/fullscreen (0177/0183).

func (p *Panel) SetCollapsed(v bool)
    SetCollapsed сворачивает/разворачивает панель.

func (p *Panel) SetCompact(v bool)
    SetCompact включает/выключает compact-режим (R8): цифровой ряд убран,
    цифры — подсказкой в углу клавиш q…p (ввод — двойным тапом).

func (p *Panel) SetKeyMods(h func(n fyne.KeyName, ctrl, alt, shift bool) bool)
    SetKeyMods задаёт обработчик НАЗВАННЫХ клавиш с модификаторами: их кодирует
    приложение/терминал (режимы DECCKM, код Backspace), а не панель. true -
    клавиша обработана.

func (p *Panel) SetKeyScale(v float32)
    SetKeyScale задаёт высоту клавиш (доля ширины, 0.2..3.0) как StepKeyScale с
    абсолютным значением; 0 — авто.

func (p *Panel) SetLanguage(l Language)
    SetLanguage переключает раскладку (English/Russian) и перестраивает панель.

func (p *Panel) SetLayer(l Layer)
    SetLayer переключает слой содержимого (R35), сохраняя геометрию.

func (p *Panel) SetLayouts(ls []Layout)
    SetLayouts задаёт раскладки из данных (R27): первый элемент — активный.
    Пустой список возвращает встроенные EN/RU.

func (p *Panel) SetMode(m Mode)
    SetMode задаёт геометрию клавиатуры (R34): ориентацию и полноту.

func (p *Panel) SetModifiers(shift, ctrl, alt, fn ModifierState)
    SetModifiers задаёт состояния Shift/Ctrl/Alt/Fn и пересобирает панель
    (демонстрации, скриншоты, тесты).

func (p *Panel) SetOnDone(fn func())
    SetOnDone задаёт обработчик после любой перестройки панели: типовое
    применение - вернуть фокус целевому виджету (тап по клавише не должен
    отбирать клавиатуру у терминала/поля ввода).

func (p *Panel) SetOrientation(o Orientation)
    SetOrientation задаёт способ выбора раскладки (R30): авто по окну или
    принудительно портрет/ландшафт.

func (p *Panel) SetPalette(pal Palette)
    SetPalette задаёт цвета клавиш; нулевая палитра - DefaultPalette.

func (p *Panel) SetScaleWidth(w float32)
    SetScaleWidth восстанавливает ширину, при которой был выбран key-scale.
    Вызывать после SetKeyScale/SetState; сохраняет высоту клавиш в пикселях при
    старте в окне другой ширины.

func (p *Panel) SetShortcutHook(h func(fyne.KeyName, fyne.KeyModifier) bool)
    SetShortcutHook задаёт обработчик сочетаний, набранных на клавиатуре
    (Ctrl/Alt + клавиша): true — обработано приложением.

func (p *Panel) SetState(st State)
    SetState восстанавливает состояние (без перестройки, если совпадает).

func (p *Panel) State() State
    State возвращает сохраняемое состояние панели (раскладка, свёрнутость).
    Файл пишет приложение: пакет не знает про его каталоги.

func (p *Panel) StateName() string
    StateName возвращает системное имя состояния: "P-F/EN", "L-C/Fn" и т.п.
    Свёрнутый вид кодируется отдельно (R34/R35).

func (p *Panel) StepKeyScale(delta float32) float32
    StepKeyScale меняет высоту клавиш на delta (доля ширины). При первом шаге из
    авто-режима (keyScale=0) за базу берётся ТЕКУЩАЯ высота ряда относительно
    ширины: иначе первый «уменьшить» делал клавиши больше (было 0.9 от ширины
    против авто 56 px — баг 2026.11.21).

func (p *Panel) StopRepeats()
    StopRepeats снимает автоповтор всех клавиш: нужен, когда нажатие
    превратилось в действие приложения (Ctrl+, = настройки) - иначе удержание
    клавиши продолжало бы печатать символ в терминал уже без модификатора (баг
    0099).

type Sink struct {
	Rune func(r rune)
	Key  func(name fyne.KeyName)
	Raw  func(b []byte)
	// Special спрашивает приложение о СПЕЦклавише (стрелки, Home/End,
	// PgUp/PgDn, Tab, Enter, Backspace) ДО преобразования в
	// xterm-последовательность: true - клавиша обработана приложением
	// (например, полем ввода в настройках), иначе она уходит в PTY
	// (баг 0101/E-0023). mods - активные модификаторы клавиатуры:
	// Shift+Tab переводит фокус назад.
	Special func(name fyne.KeyName, mods fyne.KeyModifier) bool
	// KeyMods отдаёт НАЗВАННУЮ клавишу с модификаторами приложению для
	// штатного кодирования (как физическую): терминал знает про режим
	// прикладных стрелок DECCKM, код Backspace и т.п. Без этого ЭКРАННАЯ
	// клавиатура всегда слала CSI-последовательности (\x1b[A), и в mc
	// стрелки не работали — он ждёт SS3 (\x1bOA) после \x1b[?1h
	// (баг 0145). true - клавиша обработана (писать в сеанс не нужно).
	KeyMods func(name fyne.KeyName, ctrl, alt, shift bool) bool
}
    Sink принимает нажатия панели: символ, именованную клавишу или готовую
    последовательность байт (xterm).

type State struct {
	Language  Language
	Collapsed bool
	// Compact — компактная клавиатура (5 рядов) или расширенная (6).
	Compact bool
	// KeyScale — высота клавиш (доля ширины, 0.2..3.0; 0 - авто).
	KeyScale float32
}
    State - сохраняемое состояние панели (раскладка и свёрнутость).
    Файл состояния пишет вызывающее приложение: у пакета нет своего каталога
    конфигурации.

