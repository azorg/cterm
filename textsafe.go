// File: "textsafe.go"

package cterm

import (
	"strings"
	"unicode"
)

// CleanText удаляет управляющие символы, Cf/Bidi, разделители строк и
// теговые руны из текста перед выводом в терминал/диалог/журнал
// (аудит AUD-2-49/-53). Текст ошибок и предупреждений недоверенный:
// имена файлов и YAML могут содержать ANSI/OSC.
func CleanText(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\t' {
			b.WriteByte(' ')
			continue
		}
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) ||
			r == 0x2028 || r == 0x2029 ||
			(r >= 0xe0000 && r <= 0xe007f) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}
