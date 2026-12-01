// File: "paste_safety.go"

package fyneterm

import "strings"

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

	normalized := strings.ReplaceAll(text, "\r\n", "\n")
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
	for _, r := range text {
		if (r < 0x20 && r != '\n' && r != '\r' && r != '\t') ||
			r == 0x7f {
			add(PasteRiskControlChars)
			break
		}
	}
	return out
}

// EOF: "paste_safety.go"
