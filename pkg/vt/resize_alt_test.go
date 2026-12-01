// File: "resize_alt_test.go"

package vt

import "testing"

// writeAltHelp пишет строки "a0".."aN" в alternate screen.
func fillAlt(t *testing.T, term *Terminal, rows int) {
	t.Helper()
	for i := 0; i < rows; i++ {
		s := []byte{'a', byte('0' + i)}
		if i != rows-1 {
			s = append(s, '\r', '\n')
		}
		if _, err := term.Write(s); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
}

// Test_Resize_AltScreenKeepsTop - регресс 2026.11.21 (mc: resize + Ctrl+O):
// alternate screen (vim/mc) при сужении сохраняет ВЕРХНИЕ строки и не
// пишет в историю, иначе экран «съезжал» вверх и оставался «грязным».
func Test_Resize_AltScreenKeepsTop(t *testing.T) {
	term, err := New(20, 6)
	if err != nil {
		t.Fatal(err)
	}
	term.SetScrollback(100)
	if _, err := term.Write([]byte("main")); err != nil {
		t.Fatal(err)
	}

	// Вход в alternate screen и заполнение шести строк.
	if _, err := term.Write([]byte("\x1b[?1049h")); err != nil {
		t.Fatal(err)
	}
	fillAlt(t, term, 6)

	if err := term.Resize(20, 3); err != nil {
		t.Fatal(err)
	}
	for y := 0; y < 3; y++ {
		cell := term.Cell(0, y)
		if cell.R != 'a' {
			t.Fatalf("строка %d: %q, ждали 'aN'", y, cell.R)
		}
		if want := rune('0' + y); term.Cell(1, y).R != want {
			t.Fatalf("строка %d: %q, ждали %q", y, term.Cell(1, y).R, want)
		}
	}
	if n := term.ScrollbackLen(); n != 0 {
		t.Fatalf("alternate screen попал в историю: %d строк", n)
	}

	// Увеличение: содержимое остаётся сверху, снизу - пусто.
	if err := term.Resize(20, 6); err != nil {
		t.Fatal(err)
	}
	if got := term.Cell(0, 0).R; got != 'a' {
		t.Fatalf("после роста первая строка %q, ждали 'a'", got)
	}
	if got := term.Cell(0, 1).R; got != 'a' {
		t.Fatalf("после роста вторая строка %q, ждали 'a'", got)
	}
	if got := term.Cell(0, 5).R; got != 0 && got != ' ' {
		t.Fatalf("после роста нижняя строка не пуста: %q", got)
	}

	// Возврат в основной экран: его содержимое не пострадало.
	if _, err := term.Write([]byte("\x1b[?1049l")); err != nil {
		t.Fatal(err)
	}
	if got := term.Cell(0, 0).R; got != 'm' {
		t.Fatalf("основной экран после возврата: %q, ждали 'm'", got)
	}
}

// Test_Resize_MainPaddingUsesLineBG - регресс бага 0075: resize во время
// работы mc (перо = цвет панели) не должен красить хвост ОСНОВНОГО экрана
// текущим цветом пера. Хвост строки обязан использовать фон самой строки.
func Test_Resize_MainPaddingUsesLineBG(t *testing.T) {
	term, err := New(10, 4)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("hi")); err != nil {
		t.Fatal(err)
	}
	// Входим в alternate и ставим «панельный» цвет пера (ANSI blue).
	if _, err := term.Write([]byte("\x1b[?1049h\x1b[44m")); err != nil {
		t.Fatal(err)
	}
	if err := term.Resize(30, 4); err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[?1049l")); err != nil {
		t.Fatal(err)
	}
	if got := term.Cell(0, 0).R; got != 'h' {
		t.Fatalf("main[0,0]=%q, ждали h", got)
	}
	if got := term.Cell(10, 0).BG; got != 0 {
		t.Fatalf("хвост main[10,0].BG=%#x: resize покрасил его пером mc", got)
	}
}

// EOF: "resize_alt_test.go"
