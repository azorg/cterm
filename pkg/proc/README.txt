package proc // import "github.com/azorg/cterm/pkg/proc"

Package proc - сведения о процессах для заголовков вкладок терминала

Пакет - универсальная обёртка над платформенным слоем (SPEC U3 п.7):
заголовок вкладки берётся из OSC 0/2, а если программа его не задаёт - из имени
foreground-процесса или его рабочего каталога. Всё платформенное (чтение /proc,
ioctl TIOCGPGRP, libproc, sysctl) спрятано за функциями этого пакета, поэтому
pkg/fyneterm и приложение не знают об ОС.

Точки расширения (каждая - отдельный файл с build-тегами):
  - lookup_linux.go - имя и рабочий каталог через /proc;
  - lookup_other.go - заглушка (macOS: libproc/sysctl, Windows: Toolhelp);
  - foreground_linux.go - группа foreground-процессов терминала (ioctl);
  - foreground_other.go - заглушка.

Пакет без cgo и без графики: собирается на любой платформе, а на неподдержанных
возвращает ErrUnsupportedPlatform (вызывающая сторона оставляет прежний
заголовок - fail-visible, но не падение).

VARIABLES

var (
	// ErrUnsupportedPlatform - сведения о процессах на этой платформе
	// недоступны (заглушка вместо реализации).
	ErrUnsupportedPlatform = errors.New("proc: unsupported platform")

	// ErrNoProcess - у терминала нет foreground-процесса (сеанс только
	// что создан, программа ещё не запустилась).
	ErrNoProcess = errors.New("proc: no foreground process")
)
    Ошибки пакета (сравнивать через errors.Is).


FUNCTIONS

func ForegroundPGID(fd uintptr) (int, error)
    ForegroundPGID возвращает группу foreground-процессов терминала fd
    (master-файл псевдотерминала).


TYPES

type Info struct {
	// Name - имя программы (comm), например "vim" или "bash".
	Name string

	// Dir - рабочий каталог процесса (может быть пустым, если недоступен).
	Dir string
}
    Info - сведения о процессе, нужные заголовку вкладки.

func Lookup(pid int) (Info, error)
    Lookup возвращает сведения о процессе pid.

    pid <= 0 - ошибка ErrNoProcess. Недоступные поля не считаются ошибкой:
    заголовок просто возьмёт то, что есть (имя или каталог).

func OfTerminal(fd uintptr) (Info, error)
    OfTerminal возвращает сведения о foreground-процессе терминала fd.

    Именно foreground-процесс, а не оболочка: иначе в заголовке вкладки всегда
    был бы "bash", даже когда работает vim (так делают xterm, gnome-terminal и
    vte - они спрашивают у pty группу процессов).

func (i Info) Title() string
    Title возвращает заголовок вкладки по сведениям о процессе: имя программы,
    иначе - имя рабочего каталога (SPEC U3 п.7). Пустая строка означает «взять
    имя вкладки по умолчанию».

