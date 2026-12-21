// File: "paste_safety.go"

package fyneterm

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// PasteRiskReason - причина, по которой вставка текста считается
// небезопасной (SPEC U8): такой текст похож на команды, которые могут
// выполниться сразу после вставки.
type PasteRiskReason string

const (
	// PasteRiskMultiline - несколько непустых строк: вставка в shell
	// выполнит их все, включая случайно скопированные.
	PasteRiskMultiline PasteRiskReason = "multiline"
	// PasteRiskTrailingNewline - текст заканчивается переводом строки:
	// последняя команда выполнится без возможности поправить.
	PasteRiskTrailingNewline PasteRiskReason = "trailing-newline"
	// PasteRiskPrivileged - строка начинается с sudo/su/doas (с учётом
	// пробелов): привилегированная команда.
	PasteRiskPrivileged PasteRiskReason = "privileged-command"
	// PasteRiskControlChars - есть управляющие символы (не \t/\n/\r),
	// которые терминал передаст программе.
	PasteRiskControlChars PasteRiskReason = "control-characters"
)

// pastePrivilegedPrefixes - команды, требующие повышенных прав.
var pastePrivilegedPrefixes = []string{"sudo ", "sudo\t", "su ",
	"su\t", "doas ", "doas\t", "pkexec "}

// PasteRisks анализирует вставляемый текст и возвращает причины, по
// которым вставку стоит подтвердить (SPEC U8, «небезопасная вставка»).
// Пустой срез - текст безопасен.
//
// Эвристика намеренно простая и предсказуемая (fail-closed - при
// сомнении показать диалог, а не вставить молча):
//   - несколько непустых строк (многострочная вставка);
//   - текст заканчивается \n или \r (команда выполнится сразу);
//   - строка начинается с sudo/su/doas/pkexec;
//   - управляющие символы (ESC, ^C и т.п.), которые нельзя набрать
//     случайно при копировании обычного текста.
func PasteRisks(text string) []PasteRiskReason {
	if text == "" {
		return nil
	}
	var out []PasteRiskReason
	add := func(r PasteRiskReason) {
		for _, have := range out {
			if have == r {
				return
			}
		}
		out = append(out, r)
	}

	// Нормализуем все виды переводов/разделителей строк к \n, чтобы
	// одиночный \r, NEL и U+2028/U+2029 не обходили проверку.
	normalized := strings.ReplaceAll(text, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	normalized = strings.ReplaceAll(normalized, "\u0085", "\n")
	normalized = strings.ReplaceAll(normalized, "\x85", "\n")
	normalized = strings.ReplaceAll(normalized, "\u2028", "\n")
	normalized = strings.ReplaceAll(normalized, "\u2029", "\n")
	lines := strings.Split(normalized, "\n")
	nonEmpty := 0
	for _, line := range lines {
		if strings.TrimSpace(strings.TrimSuffix(line, "\r")) != "" {
			nonEmpty++
		}
	}
	if nonEmpty > 1 {
		add(PasteRiskMultiline)
	}
	if strings.HasSuffix(normalized, "\n") ||
		strings.HasSuffix(text, "\r") {
		add(PasteRiskTrailingNewline)
	}
	for _, line := range lines {
		l := strings.TrimLeft(strings.TrimSuffix(line, "\r"), " \t")
		for _, p := range pastePrivilegedPrefixes {
			if strings.HasPrefix(l, p) {
				add(PasteRiskPrivileged)
				break
			}
		}
	}
	if !utf8.ValidString(text) {
		add(PasteRiskControlChars)
	}
	for i := 0; i < len(text); i++ {
		if b := text[i]; b >= 0x80 && b <= 0x9f {
			add(PasteRiskControlChars)
			break
		}
	}
	for _, r := range text {
		if (r < 0x20 && r != '\n' && r != '\r' && r != '\t') ||
			r == 0x7f || (r >= 0x80 && r <= 0x9f) ||
			r == '\u2028' || r == '\u2029' || r == '\r' ||
			unicode.IsControl(r) || unicode.Is(unicode.Cf, r) ||
			(r >= 0xe0000 && r <= 0xe007f) {
			add(PasteRiskControlChars)
			break
		}
	}
	return out
}

// EOF: "paste_safety.go"
