// File: "paste_safety_test.go"

package fyneterm

import (
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_PasteRisks - эвристика небезопасной вставки (SPEC U8): многострочный
// текст, завершающий перевод строки, sudo/su/doas, управляющие символы;
// обычный однострочный текст безопасен.
func Test_PasteRisks(t *testing.T) {
	safe := []string{
		"echo hello",
		"ls -la /tmp",
		"sudo", // одно слово без аргументов - не привилегия
		"echo sudo later",
		"",
		"one line with spaces",
	}
	for _, s := range safe {
		require.Len(t, PasteRisks(s), 0, "безопасный текст: %q", s)
	}

	cases := []struct {
		text string
		want PasteRiskReason
	}{
		{"a\nb", PasteRiskMultiline},
		{"echo one\n", PasteRiskTrailingNewline},
		{"sudo systemctl restart csshd", PasteRiskPrivileged},
		{"  su - root", PasteRiskPrivileged},
		{"doas reboot", PasteRiskPrivileged},
		{"pkexec sh", PasteRiskPrivileged},
		{"echo hi\x1b[31m", PasteRiskControlChars},
		{"echo hi\x03", PasteRiskControlChars},
	}
	for _, c := range cases {
		got := PasteRisks(c.text)
		require.Contains(t, got, c.want, "текст %q: %v", c.text, got)
	}

	// Несколько причин сразу.
	got := PasteRisks("sudo reboot\nrm -rf /\n")
	require.Contains(t, got, PasteRiskMultiline)
	require.Contains(t, got, PasteRiskTrailingNewline)
	require.Contains(t, got, PasteRiskPrivileged)
}

// Test_Terminal_PasteConfirm - интеграция SPEC U8: при небезопасном тексте
// вызывается PasteConfirm; отказ - в программу ничего не уходит; после
// PasteConfirmed текст вставляется (проверка не повторяется); безопасный
// текст вставляется без вопросов.
func Test_Terminal_PasteConfirm(t *testing.T) {
	var asked []PasteRiskReason
	cfg := DefaultConfig()
	cfg.PasteConfirm = func(text string, reasons []PasteRiskReason) bool {
		asked = reasons
		return false // как асинхронный диалог: до ответа не вставляем
	}
	w, sess := newTestTerminal(t, 20, 4, cfg)
	sess.reset()

	require.False(t, w.pasteText("sudo reboot\n"))
	require.Equal(t, 0, len(sess.Written()), "отказ - ничего не вставлено")
	require.Contains(t, asked, PasteRiskPrivileged)

	// Подтверждённая вставка проходит без повторного вопроса.
	asked = nil
	require.True(t, w.PasteConfirmed("sudo reboot\n"))
	require.Contains(t, string(sess.Written()), "sudo reboot")
	require.Len(t, asked, 0, "PasteConfirmed не спрашивает повторно")

	// Безопасный текст - без подтверждения.
	sess.reset()
	asked = nil
	require.True(t, w.pasteText("echo hi"))
	require.Equal(t, "echo hi", string(sess.Written()))
	require.Len(t, asked, 0)
}

// EOF: "paste_safety_test.go"
