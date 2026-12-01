// File: "window_state.go"

package fyneterm

// WindowState - состояние окна терминала: развёрнуто и/или полный экран.
//
// Тип объявлен здесь, а не в платформенном файле: он нужен и заглушке
// (x11_other.go), иначе сборка под Windows/macOS падала с «undefined:
// WindowState» (SPEC X4). Сама функция WindowStateOf - платформенная.
type WindowState struct {
	// Maximized - окно развёрнуто (по вертикали или горизонтали).
	Maximized bool

	// FullScreen - окно в полноэкранном режиме.
	FullScreen bool
}

// EOF: "window_state.go"
