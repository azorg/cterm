// File: "audit_ct_test.go"
// Регресс-тесты по аудиту cterm (AUD-CT-01).

package fyneterm

import (
	"strings"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

func Test_TrimTitle_Sanitizes(t *testing.T) {
	in := "bad\x1b[31m\ntitle\r\x07\x7f\u0085 ok"
	got := trimTitle(in)
	for _, bad := range []string{"\x1b", "\n", "\r", "\x07", "\x7f", "\u0085"} {
		require.False(t, strings.Contains(got, bad),
			"trimTitle left %q in %q", bad, got)
	}
	require.True(t, strings.Contains(got, "ok"))
	// Длина ограничена 64 рунами.
	long := strings.Repeat("я", 100)
	require.Equal(t, 64, len([]rune(trimTitle(long))))
}

// EOF: "audit_ct_test.go"
