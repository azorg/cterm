// File: "keylayout_other.go"

//go:build !linux

package fyneterm

// platformKeyRune - на прочих ОС раскладку не спрашиваем: символа клавиши
// по раскладке здесь нет, для Meta-сочетаний остаётся запасная таблица
// US (shiftedSymbols) - то есть прежнее поведение (баг 0227).
func platformKeyRune(int, bool) (rune, bool) { return 0, false }

// EOF: "keylayout_other.go"
