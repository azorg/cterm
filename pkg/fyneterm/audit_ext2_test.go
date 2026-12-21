// File: "audit_ext2_test.go"

package fyneterm

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Test_Audit2_PasteRawNested - вложенные маркеры bracketed paste не
// собираются заново (AUD-2-05/-08).
func Test_Audit2_PasteRawNested(t *testing.T) {
	w, sess := newTestTerminal(t, 40, 5, Config{})
	_, _ = w.term.Write([]byte("\x1b[?2004h"))
	sess.reset()
	in := "a\x1b[\x1b[201~201~b\xc2\x9b\x9b201~201~c"
	if !w.pasteRaw(in) {
		t.Fatal("pasteRaw false")
	}
	got := string(sess.Written())
	if !strings.HasPrefix(got, "\x1b[200~") || !strings.HasSuffix(got, "\x1b[201~") {
		t.Fatalf("нет обёртки: %q", got)
	}
	inner := got[len("\x1b[200~") : len(got)-len("\x1b[201~")]
	if strings.Contains(inner, "\x1b[201~") || inner != "abc" {
		t.Fatalf("маркер не удалён: %q", inner)
	}
}

// Test_Audit2_PasteRisksRawC1 - сырые байты C1, Cf и теги — риск
// (AUD-2-08).
func Test_Audit2_PasteRisksRawC1(t *testing.T) {
	raw := string([]byte{'a', 0x9b, '2', '0', '1', '~'})
	for _, s := range []string{raw, "ok\u2066x", "ok\U000E0041x"} {
		if len(PasteRisks(s)) == 0 {
			t.Fatalf("риск не найден: %q", s)
		}
	}
}

// Test_Audit2_TrimTitleCfTags - trimTitle удаляет Cf/Bidi/теги (AUD-2-53).
func Test_Audit2_TrimTitleCfTags(t *testing.T) {
	in := "ok\u2066\u200f\U000E0041bad\x1b"
	got := trimTitle(in)
	for _, r := range []rune{0x2066, 0x200f, 0xE0041, 0x1b} {
		if strings.ContainsRune(got, r) {
			t.Fatalf("символ %U остался: %q", r, got)
		}
	}
	if got != "okbad" {
		t.Fatalf("trimTitle=%q", got)
	}
}

// Test_Audit2_ParseXWD24 - корректная раскладка 24bpp и проверка
// bytesPerLine/границ (AUD-2-31).
func Test_Audit2_ParseXWD24(t *testing.T) {
	mk := func(width, height, bpp, bpl, order uint32, pixels []byte) []byte {
		h := make([]byte, 100)
		put := func(i int, v uint32) { binary.BigEndian.PutUint32(h[i*4:], v) }
		put(0, 100)
		put(4, width)
		put(5, height)
		put(7, order)
		put(11, bpp)
		put(12, bpl)
		put(19, 0)
		return append(h, pixels...)
	}
	// 1x1 24bpp LSBFirst: B G R
	img, err := parseXWD(mk(1, 1, 24, 4, 0, []byte{1, 2, 3, 0}))
	if err != nil {
		t.Fatal(err)
	}
	r, g, b, _ := img.At(0, 0).RGBA()
	if r>>8 != 3 || g>>8 != 2 || b>>8 != 1 {
		t.Fatalf("LSB24 цвет: %d,%d,%d", r>>8, g>>8, b>>8)
	}
	// MSBFirst
	img, err = parseXWD(mk(1, 1, 24, 4, 1, []byte{3, 2, 1, 0}))
	if err != nil {
		t.Fatal(err)
	}
	r, g, b, _ = img.At(0, 0).RGBA()
	if r>>8 != 3 || g>>8 != 2 || b>>8 != 1 {
		t.Fatalf("MSB24 цвет: %d,%d,%d", r>>8, g>>8, b>>8)
	}
	// bytesPerLine меньше width*bpp — отказ.
	if _, err := parseXWD(mk(2, 1, 24, 3, 0, make([]byte, 8))); err == nil {
		t.Fatal("bytesPerLine<width*bpp принят")
	}
	// 32bpp LSB BGRX
	img, err = parseXWD(mk(1, 1, 32, 4, 0, []byte{1, 2, 3, 0}))
	if err != nil {
		t.Fatal(err)
	}
	r, g, b, _ = img.At(0, 0).RGBA()
	if r>>8 != 3 || g>>8 != 2 || b>>8 != 1 {
		t.Fatalf("LSB32 цвет: %d,%d,%d", r>>8, g>>8, b>>8)
	}
}

// Test_Audit2_LoadWallpaperSymlinkRejected - симлинк подложки отвергается
// до чтения (AUD-2-30).
func Test_Audit2_LoadWallpaperSymlinkRejected(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "real.png")
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(real, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link.png")
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("symlink: %v", err)
	}
	if _, err := LoadWallpaper(link); err == nil {
		t.Fatal("симлинк подложки должен отвергаться")
	}
}

// Test_Audit2_TitleHookSingle - слот заголовка один, старый обработчик не
// вызывается после замены (AUD-2-51).
func Test_Audit2_TitleHookSingle(t *testing.T) {
	w, _ := newTestTerminal(t, 40, 5, Config{})
	first, second := 0, 0
	w.SetTitleHook(func(string) { first++ })
	w.SetTitleHook(func(string) { second++ })
	_, _ = w.term.Write([]byte("\x1b]2;hello\x07"))
	if first != 0 || second != 1 {
		t.Fatalf("hooks first=%d second=%d", first, second)
	}
	w.SetTitleHook(nil)
	_, _ = w.term.Write([]byte("\x1b]2;bye\x07"))
	if first != 0 || second != 1 {
		t.Fatalf("снятый hook вызван: %d/%d", first, second)
	}
}
