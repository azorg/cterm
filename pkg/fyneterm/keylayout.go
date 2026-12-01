// File: "keylayout.go"

package fyneterm

// keyRuneLayout - источник символа клавиши ПО РАСКЛАДКЕ (keycode, Shift).
//
// Символ знака зависит от раскладки: на русской Shift+7 даёт "?", а
// fyne.Key7 всё равно остаётся "7". Поэтому для Meta-сочетаний символ
// спрашивается у платформы (X11: XkbKeycodeToKeysym), как это делает
// xterm. Недоступно или не удалось - false, и вызывающий берёт запасную
// таблицу US (shiftedSymbols): поведение не хуже прежнего.
//
// Переменная, а не функция, - чтобы тесты подменяли источник символа
// (так же подменяется x11WindowRect в x11_linux.go).
var keyRuneLayout = platformKeyRune

// EOF: "keylayout.go"
