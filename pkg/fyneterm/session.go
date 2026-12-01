// File: "session.go"

package fyneterm

import (
	"io"

	"github.com/azorg/cterm/pkg/proc"
)

// Session - источник вывода и приёмник ввода для терминала.
//
// Session абстрагирует процесс в псевдотерминале: всё, что делает
// виджет - читает из него вывод, пишет ввод и сообщает новый размер
// экрана. Реализации: PTY (Linux/macOS/BSD, см. StartPTY),
// Windows (см. session_windows.go) и PipeSession (для тестов и
// встраивания без процесса).
type Session interface {
	// Reader отдаёт вывод программы (байты escape-последовательностей).
	io.Reader

	// Writer принимает ввод пользователя для программы.
	io.Writer

	// Close завершает сеанс (закрывает pty/процесс).
	io.Closer

	// Resize сообщает программе новый размер экрана в знаках.
	Resize(cols, rows int) error

	// Wait ожидает завершения программы и возвращает ошибку её
	// завершения (nil - успешное завершение).
	Wait() error
}

// ProcessSession - необязательный интерфейс сеанса: сведения о
// foreground-процессе для заголовка вкладки (SPEC U3 п.7).
//
// Реализуется pty-сеансом (Linux); сеансы без процесса (PipeSession,
// тестовые заглушки) интерфейс не реализуют - виджет вернёт
// proc.ErrUnsupportedPlatform, и заголовок останется прежним.
type ProcessSession interface {
	// ProcInfo возвращает имя foreground-процесса и его рабочий каталог.
	ProcInfo() (proc.Info, error)
}

// EOF: "session.go"
