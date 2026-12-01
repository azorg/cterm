package flagoptional // import "github.com/azorg/cterm/pkg/flagoptional"

flagoptional описывает флаг с необязательным аргументом.

Тип Flag реализует flag.Value и IsBoolFlag, поэтому регистрируется через
flag.FlagSet.Var. Опция допускает формы:

    --flag          Enabled, Value() == ""
    --flag=true     Enabled, Value() == "true"
    --flag=false    Enabled, Value() == "false"
    --flag=VALUE    Enabled, Value() == "VALUE"

Значение не интерпретируется: Enabled сообщает только о наличии опции в
командной строке, Value возвращает строку буквально.

ВАЖНО: разбирать аргументы нужно через flagoptional.Parse, а не через fs.Parse.
Пакет flag передаёт для голого --flag строку "true", поэтому без нормализации
--flag неотличим от --flag=true. Parse заменяет голые формы флагов Flag на
--flag= (пустое значение) и только затем вызывает fs.Parse.

Значение может содержать пробелы, если передано одним аргументом: --flag="some
file.json" (кавычки снимает оболочка).

Форма с пробелом (--flag VALUE) не поддерживается: VALUE станет позиционным
аргументом, а --flag будет воспринят как форма без значения.

Типичное применение:

    var out flagoptional.Flag
    fs.Var(&out, "genconf", "generate config [=FILE]")
    flagoptional.Parse(fs, os.Args[1:])
    // out.Enabled() - опция задана; out.Value() == "" - без аргумента.

FUNCTIONS

func Normalize(fs *flag.FlagSet, args []string) []string
    Normalize возвращает копию args, в которой голые флаги Flag (--flag или
    -flag) заменены на форму с пустым значением (--flag=). Сканирование
    повторяет разбор flag.FlagSet: оно прекращается на "--" или первом
    позиционном аргументе, а значение не-"булева" флага пропускается вместе с
    флагом.

func Parse(fs *flag.FlagSet, args []string) error
    Parse разбирает args для fs, сохраняя различие между --flag и --flag=true.
    Голые формы флагов Flag заменяются на --flag= (пустое значение);
    без этого пакет flag передаёт для --flag строку "true", и форма без значения
    становится неотличимой от явного --flag=true.


TYPES

type Flag struct {
	// Has unexported fields.
}
    Flag описывает флаг с необязательным аргументом.

        --flag          -> Enabled() == true, Value() == ""
        --flag=true     -> Enabled() == true, Value() == "true"
        --flag=false    -> Enabled() == true, Value() == "false"
        --flag=VALUE    -> Enabled() == true, Value() == "VALUE"

func (f *Flag) Enabled() bool
    Enabled сообщает, что опция присутствовала в командной строке.

func (f *Flag) IsBoolFlag() bool
    IsBoolFlag сообщает пакету flag, что опцию можно задавать без аргумента:
    --flag. Реализует необязательный интерфейс flag.boolFlag.

func (f *Flag) Set(str string) error
    Set сохраняет значение опции без интерпретации (реализует flag.Value).
    Голый --flag попадает сюда как "true", если разбор выполнялся не через
    flagoptional.Parse; Parse нормализует такую форму в пустое значение.

func (f *Flag) String() string
    String возвращает заданное значение (реализует flag.Value).

func (f *Flag) Value() string
    Value возвращает значение опции буквально. Для незаданной опции и формы без
    аргумента это пустая строка.

