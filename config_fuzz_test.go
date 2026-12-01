// File: "config_fuzz_test.go"

package cterm

// Fuzz-тесты конфигурации (SPEC S1): произвольные YAML/JSON не должны
// приводить к панике - только к ошибке разбора/валидации. Файл пишется
// во временный каталог, разбор идёт через yconf.Read.

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/azorg/cterm/pkg/yconf"
)

// FuzzConfigRead - fuzz разбора конфигурации из YAML.
func FuzzConfigRead(f *testing.F) {
	seeds := []string{
		"",
		"window:\n  width: 80\n  height: 24\n",
		"terminal:\n  scrollback: -1\n  osc52: ask\n",
		"window: 42\nfont: [1,2,3]\n",
		"\x00\x01\x02: [\n",
		"layout:\n  pane-numbers: true\n  mode: tiles\n",
	}
	for _, s := range seeds {
		f.Add([]byte(s))
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		dir := t.TempDir()
		path := filepath.Join(dir, "cterm.yaml")
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Skip(err)
		}
		var cfg Config
		// Ошибка разбора допустима; паника - нет.
		if err := yconf.Read(&cfg, path); err != nil {
			return
		}
		_ = cfg.Validate()
	})
}
