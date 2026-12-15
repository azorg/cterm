package genconf // import "github.com/azorg/cterm/pkg/genconf"

Package genconf - общий механизм генерации шаблона конфигурации (заготовки)
в формате YAML или JSON для приложений/апплетов legacyproject и управления
существующим файлом конфигурации (--mkconf/--updateconf).

Шаблон печатается на stdout либо сохраняется в файл (опциональный аргумент
через знак =). Содержимое шаблона - ТОЛЬКО значения конфигурации по умолчанию
из Go-структуры с yaml/json-тегами. В YAML ключи поясняются комментариями из
doc-комментариев полей (pkg/confdoc, генерируется tools/confdocs); JSON - без
комментариев (их там не бывает).

FileAction/FilePath - действия над уже существующим файлом: --mkconf приводит
файл к текущей конфигурации, --updateconf только дополняет его новыми ключами;
в YAML в обоих случаях сохраняются комментарии, порядок и неизвестные ключи (см.
pkg/yconf).

По-полевые пояснения генерируются из самих doc-комментариев структур
(tools/confdocs -> pkg/confdoc), поэтому не дрейфуют относительно кода; образцы
в doc/config/ остаются для примеров.

CONSTANTS

const DIR_MODE = 0o750
    DIR_MODE - права каталога, создаваемого для файла конфигурации.


VARIABLES

var (
	// ErrNoneRequested - ни один genconf-флаг не задан.
	ErrNoneRequested = errors.New("genconf: no format flag given")
	// ErrConflicting - заданы оба взаимоисключающих genconf-флага.
	ErrConflicting = errors.New(
		"genconf: --genconf-yaml and --genconf-json are mutually exclusive")
	// ErrFileExists - целевой файл существует, а --force не задан.
	ErrFileExists = errors.New("genconf: target file exists (use --force)")
	// ErrBadFormat - неподдерживаемый формат вывода.
	ErrBadFormat = errors.New("genconf: unsupported format")
)
    Ошибки генерации шаблона.

var CONFIG_EXTS = []string{".yaml", ".yml", ".json"}
    CONFIG_EXTS - расширения файлов конфигурации в порядке поиска.

var ErrActionConflicting = errors.New(
	"genconf: --mkconf and --updateconf are mutually exclusive")
    ErrActionConflicting - одновременно заданы --mkconf и --updateconf.


FUNCTIONS

func Docs(noComments bool) yconf.DocComments
    Docs возвращает комментарии ключей для шаблона (--genconf*) и файлов
    конфигурации (--mkconf/--updateconf): noComments=true - yconf.NoComments()
    (без комментариев, --no-comments), иначе - confdoc.Docs (документация
    полей).

func Emit(w io.Writer, f Format, conf any) error
    Emit выводит конфигурацию conf в формате f в writer w. Без
    комментариев/шапки - чистые значения по умолчанию (round-trip-safe).

    Комментарии ключей - из документации полей (pkg/confdoc); явный выбор -
    EmitWith.

func EmitWith(w io.Writer, f Format, conf any,
	docs yconf.DocComments) error
    EmitWith - Emit с явными комментариями ключей YAML.

    docs == yconf.NoComments() - вывод без комментариев (--no-comments);
    docs == nil - комментарии из документации полей (confdoc.Docs). На JSON docs
    не влияют: комментариев там не бывает.

func FilePath(explicit, base string, dirs ...string) (string, error)
    FilePath выбирает файл конфигурации для --mkconf/--updateconf:

      - explicit (заданный -f/-F) - используется как есть; каталог при
        необходимости создаётся;
      - иначе первый НАЙДЕННЫЙ файл из dirs (порядок dirs - приоритет);
      - иначе первый каталог из dirs, доступный для записи, и имя <base>.yaml.

    Каталог по умолчанию создаётся с правами DIR_MODE.

func Open(path string, force bool) (io.WriteCloser, error)
    Open возвращает writer для цели path. Пустая строка или "-" - stdout (Close
    безопасен). Иначе создаётся файл: если файл уже существует и force == false
    - возвращается ErrFileExists; иначе файл создаётся с правами FILE_MODE
    (0640) с перезаписью.

func Requested(yamlT, jsonT Target) bool
    Requested возвращает true, если задан хотя бы один genconf-флаг.


TYPES

type FileAction struct {
	Make   bool // --mkconf
	Update bool // --updateconf
	Backup bool // --backup

	// NoComments - не добавлять комментарии ключей YAML
	// (--no-comments): при Apply выключает комментарии из Docs.
	NoComments bool

	// Docs - комментарии ключей YAML из документации полей структур
	// (yconf.DocComments). nil - использовать confdoc.Docs (общая
	// таблица, сгенерированная tools/confdocs); пустая не-nil карта -
	// писать без новых комментариев.
	Docs yconf.DocComments
}
    FileAction - действия с файлом конфигурации, задаваемые опциями командной
    строки:

        --mkconf     - привести файл к текущей конфигурации (Rewrite):
                       заданные значения заменяются, отсутствующие ключи
                       добавляются, комментарии YAML, порядок и неизвестные
                       ключи сохраняются; нет файла - он создаётся;
        --updateconf - дополнить файл ключами, появившимися в новой версии
                       (Migrate): заданные значения, комментарии, порядок и
                       неизвестные ключи не меняются;
        --backup     - с любым из действий сохранить прежний файл как
                       <файл>.bak (по умолчанию бэкап не создаётся).
        --no-comments - с --mkconf/--updateconf (и --genconf*, см.
                       genconf.Docs) не добавлять комментарии ключей из
                       документации; комментарии пользователя в файле
                       остаются (см. yconf.NoComments).

func (a FileAction) Apply(cfg any, path string) (bool, error)
    Apply выполняет действие над файлом path с конфигурацией cfg и сообщает,
    изменилось ли содержимое файла.

    cfg - итоговая конфигурация: для --mkconf обычно "дефолты + файл + env +
    CLI", для --updateconf - только значения по умолчанию (в файл не должны
    впечатываться окружение и флаги текущего запуска).

func (a FileAction) Requested() bool
    Requested возвращает true, если задано действие над файлом.

func (a FileAction) String() string
    String возвращает глагол действия для сообщений пользователю ("written" либо
    "updated").

func (a FileAction) Validate() error
    Validate проверяет, что действия не противоречат друг другу.

func (a FileAction) Write(w io.Writer, cfg any, path string) error
    Write выполняет действие над файлом path с конфигурацией cfg и сообщает
    результат в w (обычно stderr): "config written/updated: PATH" либо "config
    is up to date: PATH".

type Format int
    Формат вывода шаблона конфигурации.

const (
	// FormatYAML - формат YAML (по умолчанию; человекочитаемый).
	FormatYAML Format = iota
	// FormatJSON - формат JSON (без комментариев, для машин).
	FormatJSON
)
    Поддерживаемые форматы вывода.

func ParseFormat(s string) (Format, error)
    ParseFormat разбирает строку формата ("yaml", "yml", "json").

func Select(yamlT, jsonT Target) (Format, string, error)
    Select выбирает заданный genconf-флаг и возвращает формат и целевой путь.
    Допустимо задать ровно один из двух флагов; иначе - ошибка.

func (f Format) String() string
    String возвращает каноническое имя формата ("yaml"/"json").

type Target = flagoptional.Flag
    Target - значение опции --genconf-yaml/--genconf-json: необязательный путь к
    файлу, по умолчанию вывод на stdout.

    Поддерживается как --genconf-yaml (в stdout), так и
    --genconf-yaml=/путь/файлу (запись в файл). Пустая строка и "-" означают
    stdout.

