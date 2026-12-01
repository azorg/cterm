// File: "proc.go"

/*
Package proc - сведения о процессах для заголовков вкладок терминала

Пакет - универсальная обёртка над платформенным слоем (SPEC U3 п.7):
заголовок вкладки берётся из OSC 0/2, а если программа его не задаёт -
из имени foreground-процесса или его рабочего каталога. Всё платформенное
(чтение /proc, ioctl TIOCGPGRP, libproc, sysctl) спрятано за функциями
этого пакета, поэтому pkg/fyneterm и приложение не знают об ОС.

Точки расширения (каждая - отдельный файл с build-тегами):
  - lookup_linux.go     - имя и рабочий каталог через /proc;
  - lookup_other.go     - заглушка (macOS: libproc/sysctl, Windows: Toolhelp);
  - foreground_linux.go - группа foreground-процессов терминала (ioctl);
  - foreground_other.go - заглушка.

Пакет без cgo и без графики: собирается на любой платформе, а на
неподдержанных возвращает ErrUnsupportedPlatform (вызывающая сторона
оставляет прежний заголовок - fail-visible, но не падение).
*/
package proc

import "errors"

// Ошибки пакета (сравнивать через errors.Is).
var (
	// ErrUnsupportedPlatform - сведения о процессах на этой платформе
	// недоступны (заглушка вместо реализации).
	ErrUnsupportedPlatform = errors.New("proc: unsupported platform")

	// ErrNoProcess - у терминала нет foreground-процесса (сеанс только
	// что создан, программа ещё не запустилась).
	ErrNoProcess = errors.New("proc: no foreground process")
)

// Info - сведения о процессе, нужные заголовку вкладки.
type Info struct {
	// Name - имя программы (comm), например "vim" или "bash".
	Name string

	// Dir - рабочий каталог процесса (может быть пустым, если недоступен).
	Dir string
}

// Lookup возвращает сведения о процессе pid.
//
// pid <= 0 - ошибка ErrNoProcess. Недоступные поля не считаются ошибкой:
// заголовок просто возьмёт то, что есть (имя или каталог).
func Lookup(pid int) (Info, error) {
	if pid <= 0 {
		return Info{}, ErrNoProcess
	}
	return lookup(pid)
}

// ForegroundPGID возвращает группу foreground-процессов терминала fd
// (master-файл псевдотерминала).
func ForegroundPGID(fd uintptr) (int, error) {
	if fd == 0 {
		return 0, ErrNoProcess
	}
	return foregroundPGID(fd)
}

// OfTerminal возвращает сведения о foreground-процессе терминала fd.
//
// Именно foreground-процесс, а не оболочка: иначе в заголовке вкладки
// всегда был бы "bash", даже когда работает vim (так делают xterm,
// gnome-terminal и vte - они спрашивают у pty группу процессов).
func OfTerminal(fd uintptr) (Info, error) {
	pgid, err := ForegroundPGID(fd)
	if err != nil {
		return Info{}, err
	}
	if pgid <= 0 {
		return Info{}, ErrNoProcess
	}
	return Lookup(pgid)
}

// Title возвращает заголовок вкладки по сведениям о процессе: имя
// программы, иначе - имя рабочего каталога (SPEC U3 п.7). Пустая строка
// означает «взять имя вкладки по умолчанию».
func (i Info) Title() string {
	if i.Name != "" {
		return i.Name
	}
	return baseName(i.Dir)
}

// baseName возвращает последний элемент пути ("" - пустой путь).
func baseName(dir string) string {
	if dir == "" {
		return ""
	}
	end := len(dir)
	for end > 0 && dir[end-1] == '/' {
		end--
	}
	start := end
	for start > 0 && dir[start-1] != '/' {
		start--
	}
	return dir[start:end]
}

// EOF: "proc.go"
