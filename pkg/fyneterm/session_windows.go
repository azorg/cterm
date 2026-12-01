// File: "session_windows.go"

//go:build windows

package fyneterm

// PTYOptions - параметры запуска процесса (Windows).
type PTYOptions struct {
	// Command - путь к программе; пустая строка - comspec (cmd.exe).
	Command string

	// Args - аргументы программы.
	Args []string

	// Env - окружение; nil - унаследовать текущее.
	Env []string

	// Dir - рабочий каталог.
	Dir string

	// Cols, Rows - начальный размер в знаках.
	Cols, Rows int

	// Login - не используется на Windows (оставлен для совместимости).
	Login bool

	// Term - значение TERM (по умолчанию xterm-256color).
	Term string
}

// StartPTY на Windows пока не реализован.
//
// Псевдотерминал в Windows - это ConPTY (CreatePseudoConsole, Windows 10
// 1809+). Реализация требует отдельного слоя (syscall + job objects) и
// проверки на реальной Windows; до этого виджет работает как «просмотрщик»
// (Session можно передать свою) либо с PipeSession.
//
// TODO(cterm): ConPTY - см. doc/ai/terminal-emulator-research/
// 03-estimate-fyne.txt, блок M4 (Windows).
func StartPTY(opts PTYOptions) (Session, error) {
	return nil, ErrUnsupportedPlatform
}

// EOF: "session_windows.go"
