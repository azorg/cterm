// File: "audit_ext1_test.go"

package fyneterm

import (
	"bytes"
	"image"
	"image/png"
	"testing"
)

// Test_Audit_PasteRisksCR - одиночный \r, C1 и разделители строк
// распознаются как риск (AUD-1-09).
func Test_Audit_PasteRisksCR(t *testing.T) {
	cases := []string{"echo ok\rsudo id", "a\u0085b", "a\u2028b", "a\u009b201~"}
	for _, s := range cases {
		risks := PasteRisks(s)
		if len(risks) == 0 {
			t.Fatalf("риск не найден для %q", s)
		}
	}
}

// Test_Audit_TrimTitleBidi - trimTitle удаляет Bidi и разделители строк
// (AUD-1-21).
func Test_Audit_TrimTitleBidi(t *testing.T) {
	got := trimTitle("ab\u202ecd\u2066e\u2028f")
	for _, r := range got {
		if r == 0x202e || r == 0x2066 || r == 0x2028 {
			t.Fatalf("Bidi/разделитель остался: %q", got)
		}
	}
}

// Test_Audit_ImageLimit - изображение огромных размеров отвергается по
// DecodeConfig до декодирования (AUD-1-20).
func Test_Audit_ImageLimit(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	// Подменяем IHDR width/height на огромные (без пересчёта CRC декодер
	// всё равно прочитает заголовок до проверки целостности).
	data := buf.Bytes()
	pos := bytes.Index(data, []byte("IHDR"))
	if pos < 0 {
		t.Fatal("IHDR not found")
	}
	big := append([]byte(nil), data...)
	for i := 0; i < 4; i++ {
		big[pos+4+i] = 0x7f // width
		big[pos+8+i] = 0x7f // height
	}
	if _, err := decodeImageFile(big); err == nil {
		t.Fatal("огромное изображение должно отвергаться")
	}
}

// Test_Audit_PasteRawStrip - терминатор bracketed paste удаляется
// (AUD-1-10).
func Test_Audit_PasteRawStrip(t *testing.T) {
	w, sess := newTestTerminal(t, 40, 5, Config{})
	_, _ = w.term.Write([]byte("\x1b[?2004h"))
	sess.reset()
	if !w.pasteRaw("a\x1b[201~b\x9b201~c") {
		t.Fatal("pasteRaw вернул false")
	}
	got := string(sess.Written())
	if got != "\x1b[200~abc\x1b[201~" {
		t.Fatalf("pasteRaw записал %q", got)
	}
}
