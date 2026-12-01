// File: "lookup_other.go"

//go:build !linux

package proc

// lookup - заглушка для платформ без платформенного слоя (SPEC U3 п.7).
//
// Точки расширения на будущее:
//   - macOS/BSD: libproc (proc_pidpath/proc_pidinfo) или sysctl KERN_PROC;
//   - Windows: CreateToolhelp32Snapshot + QueryFullProcessImageName,
//     рабочий каталог - через NtQueryInformationProcess (PEB).
//
// Пока сведения о процессе недоступны: заголовок вкладки остаётся из
// OSC 0/2 или именем по умолчанию, приложение работает как раньше.
func lookup(pid int) (Info, error) {
	return Info{}, ErrUnsupportedPlatform
}

// EOF: "lookup_other.go"
