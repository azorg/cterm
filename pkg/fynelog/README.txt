package fynelog // import "github.com/azorg/cterm/pkg/fynelog"

Package fynelog - форма журнала для Fyne: показ, фильтрация и экспорт записей
(журналов приложений, отчётов, мониторинга).

Назначение (SPEC E4-E5): пакет встраивается в чужие Fyne-приложения и не зависит
от пакета cterm. Общий с терминалом только слой оформления: цвета уровней
задаются вызывающим (по умолчанию - встроенная палитра).

Возможности:

  - кольцевой буфер записей (память ограничена, старые вытесняются);
  - виртуализованный список Fyne: миллионы строк не тормозят прокрутку;
  - уровни, время, источник и текст записи; произвольные поля;
  - фильтр по уровню/источнику/подстроке;
  - пауза обновления (записи продолжают копиться) и автопрокрутка;
  - копирование и экспорт: text, CSV, JSON.

Потокобезопасность: Append можно вызывать из любой горутины (например, из
горутины чтения журнала); обновление виджета выполняется через fyne.Do в потоке
UI.

Типовое использование:

    j := fynelog.NewJournal(fynelog.Config{Capacity: 100000})
    win.SetContent(j)
    go func() {
    	for entry := range source {
    		j.Append(entry) // из любой горутины
    	}
    }()
    j.SetFilter(fynelog.Filter{MinLevel: slog.LevelWarn})

CONSTANTS

const DEFAULT_CAPACITY = 10000
    DEFAULT_CAPACITY - размер кольцевого буфера записей по умолчанию.


FUNCTIONS

func Export(w io.Writer, entries []Entry, format Format) error
    Export записывает записи в w в заданном формате.

func LevelLabel(l slog.Level) string
    LevelLabel возвращает метку уровня без выравнивания (ERROR, WARN, ...).


TYPES

type Config struct {
	// Capacity - размер кольцевого буфера записей (<=0 - DEFAULT_CAPACITY).
	Capacity int

	// Follow - автопрокрутка к последней записи (по умолчанию false;
	// включается методом SetFollow).
	Follow bool

	// Colors - цвета метки уровня; nil - встроенная палитра.
	Colors map[slog.Level]color.Color
}
    Config - параметры формы журнала.

type Entry struct {
	// Time - время записи (нулевое допустимо).
	Time time.Time

	// Level - уровень записи.
	Level slog.Level

	// Source - источник (имя сервиса, файл, модуль).
	Source string

	// Message - текст записи.
	Message string

	// Fields - дополнительные поля (порядок сохраняется).
	Fields []Field
}
    Entry - одна запись журнала.

func FilterEntries(entries []Entry, f Filter) []Entry
    FilterEntries возвращает записи, прошедшие фильтр (порядок сохраняется).

func (e Entry) String() string
    String возвращает запись одной строкой в текстовом формате:

        15:04:05.000 INFO  service: сообщение key=value

type Field struct {
	Key string

	Value string
}
    Field - дополнительное поле записи (ключ/значение).

type Filter struct {
	// MinLevel - минимальный уровень (записи ниже отбрасываются).
	MinLevel slog.Level

	// MaxLevel - максимальный уровень; 0 - без ограничения.
	MaxLevel slog.Level

	// Source - подстрока источника (без учёта регистра); "" - любой.
	Source string

	// Text - подстрока в тексте записи, источнике или полях
	// (без учёта регистра); "" - любой.
	Text string
}
    Filter - условия отбора записей. Нулевое значение пропускает всё: MinLevel=0
    (INFO и выше), MaxLevel=0 означает "без верхней границы".

func (f Filter) Match(e Entry) bool
    Match сообщает, попадает ли запись под фильтр.

type Format int
    Format - формат экспорта.

const (
	// FormatText - по строке на запись (Entry.String).
	FormatText Format = iota

	// FormatCSV - CSV с колонками time, level, source, message, fields.
	FormatCSV

	// FormatJSON - массив объектов JSON.
	FormatJSON
)
func (f Format) String() string
    String реализует fmt.Stringer для удобной диагностики.

type Journal struct {
	widget.BaseWidget

	// Has unexported fields.
}
    Journal - виджет формы журнала: виртуализованный список записей, фильтр,
    пауза обновления, автопрокрутка, экспорт.

    Append можно вызывать из любой горутины: данные попадают в кольцевой буфер
    сразу, а интерфейс обновляется в потоке UI через fyne.Do.

func NewJournal(cfg Config) *Journal
    NewJournal создаёт форму журнала.

func (j *Journal) Append(entries ...Entry) int
    Append добавляет записи; можно вызывать из любой горутины. Возвращает число
    вытесненных старых записей.

func (j *Journal) Clear()
    Clear очищает буфер и вид.

func (j *Journal) CreateRenderer() fyne.WidgetRenderer
    CreateRenderer реализует fyne.Widget: внутри - виртуализованный список.

func (j *Journal) Entries() []Entry
    Entries возвращает видимые (прошедшие фильтр) записи.

func (j *Journal) Export(w io.Writer, format Format) error
    Export выгружает видимые записи в w (FormatText/FormatCSV/FormatJSON).

func (j *Journal) Filter() Filter
    Filter возвращает текущий фильтр.

func (j *Journal) Follow() bool
    Follow сообщает, включена ли автопрокрутка.

func (j *Journal) Len() int
    Len возвращает число записей в буфере.

func (j *Journal) Paused() bool
    Paused сообщает, включена ли пауза.

func (j *Journal) SetFilter(f Filter)
    SetFilter задаёт фильтр отображения.

func (j *Journal) SetFollow(on bool)
    SetFollow включает автопрокрутку к последней записи.

func (j *Journal) SetPaused(on bool)
    SetPaused включает/выключает паузу обновления: записи продолжают копиться в
    буфер, список перестраивается при снятии паузы.

func (j *Journal) ViewLen() int
    ViewLen возвращает число видимых (прошедших фильтр) записей.

type Store struct {
	// Has unexported fields.
}
    Store - кольцевой буфер записей: память ограничена, старые записи
    вытесняются новыми. Потокобезопасен.

func NewStore(capacity int) *Store
    NewStore создаёт буфер на capacity записей. capacity <= 0 - умолчание
    DEFAULT_CAPACITY.

func (s *Store) Append(entries ...Entry) (dropped int)
    Append добавляет записи; возвращает число вытесненных старых записей.

func (s *Store) Capacity() int
    Capacity возвращает ёмкость буфера.

func (s *Store) Clear()
    Clear очищает буфер.

func (s *Store) Len() int
    Len возвращает число записей в буфере.

func (s *Store) Snapshot() []Entry
    Snapshot возвращает копию записей в порядке добавления (старые первыми).

