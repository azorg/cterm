// File: "utf8_chunk_test.go"

//go:build !windows

package fyneterm

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// Test_PTY_UTF8ChunkSplit - вывод программы, прочитанный порциями pty, не
// теряет многобайтовые символы на границах порций (регресс бага 0008).
//
// Движок получает вывод из pty порциями (widget.pump: Read -> Write), и
// ядро рвёт поток там, где кончился буфер tty (несколько КБ). Граница
// порции попадает ВНУТРЬ UTF-8 символа, поэтому парсер обязан хранить
// накопленную последовательность между вызовами Write.
func Test_PTY_UTF8ChunkSplit(t *testing.T) {
	const cols, rows = 1000, 200

	// Кириллица (2 байта), псевдографика (3 байта) и эмодзи (4 байта):
	// до исправления каждый разрыв давал 1-3 символа замены U+FFFD.
	payload := strings.Repeat("псевдографика─┬┐│😀 текст ", 2000)
	dir := t.TempDir()
	file := filepath.Join(dir, "payload.txt")
	require.NoError(t, os.WriteFile(file, []byte(payload), 0o600))

	s, err := StartPTY(PTYOptions{Command: "cat", Args: []string{file},
		Cols: cols, Rows: rows})
	require.NoError(t, err)
	t.Cleanup(func() { _ = s.Close() })

	term, err := vt.New(cols, rows)
	require.NoError(t, err)

	buf := make([]byte, 32*1024)
	chunks := 0
	for {
		n, rerr := s.Read(buf)
		if n > 0 {
			chunks++
			_, _ = term.Write(buf[:n])
		}
		if rerr != nil {
			break
		}
	}
	term.Flush()
	require.NoError(t, s.Wait())

	// Порций было много: проверка «рвали ли поток» имеет смысл только
	// тогда, когда читать пришлось больше одного раза.
	require.True(t, chunks > 4, "порций прочитано: %d", chunks)
	got := term.ScreenText()
	require.NotContains(t, got, "\ufffd",
		"вывод pty содержит символы замены: граница порции разорвала UTF-8")
	// Строка длиннее экрана, поэтому сверяем не целиком, а по фрагментам.
	require.Contains(t, got, "псевдографика─┬┐│😀")
}

// EOF: "utf8_chunk_test.go"
