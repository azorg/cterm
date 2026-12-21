// File: "util.go"

package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/azorg/cterm/pkg/atomicwrite"
)

// findRoot ищет корень модуля (каталог с go.mod) от текущего каталога вверх.
func findRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found")
		}
		dir = parent
	}
}

// cachePath возвращает путь файла индекса (вне git, 0600).
func cachePath() (string, error) {
	if dir := os.Getenv("CTERMIDX_CACHE"); dir != "" {
		return filepath.Join(dir, "index.json"), nil
	}
	base := os.Getenv("XDG_CACHE_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".cache")
	}
	return filepath.Join(base, "cterm-idx", "index.json"), nil
}

// runGo запускает go-команду в каталоге root и возвращает stdout.
func runGo(root string, args ...string) (string, error) {
	cmd := exec.Command("go", args...)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// gitCommit - короткий git hash текущего коммита (пусто, если git нет).
func gitCommit(root string) string {
	cmd := exec.Command("git", "rev-parse", "--short", "HEAD")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// readRegularLimited читает обычный файл с пределом размера без
// следования симлинку и блокировки на FIFO (аудит AUD-2-43).
func readRegularLimited(path string, maxBytes int64) ([]byte, error) {
	if fi, err := os.Lstat(path); err == nil {
		if fi.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("ctermidx: %q is a symlink", path)
		}
	} else {
		return nil, err
	}
	f, err := openReadNoFollow(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() {
		return nil, fmt.Errorf("ctermidx: %q is not a regular file", path)
	}
	if fi.Size() > maxBytes {
		return nil, fmt.Errorf("ctermidx: %q too large", path)
	}
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("ctermidx: %q too large", path)
	}
	return data, nil
}

// countLines считает строки файла (для карты пакетов).
func countLines(path string) int {
	data, err := readRegularLimited(path, 16<<20)
	if err != nil {
		return 0
	}
	n := 1
	for _, b := range data {
		if b == '\n' {
			n++
		}
	}
	return n
}

// writeIndexDocs генерирует doc/ai/index/{PACKAGES,DOCS,README}.txt.
func writeIndexDocs(root string, idx *Index) error {
	dir := filepath.Join(root, "doc", "ai", "index")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	var pkgs strings.Builder
	fmt.Fprintf(&pkgs, "# Карта пакетов cterm (сгенерировано ctermidx, не править руками)\n")
	fmt.Fprintf(&pkgs, "# commit: %s, built: %s\n\n", idx.Commit,
		idx.Built.Format(timeLayout))
	fmt.Fprintf(&pkgs, "%-46s %6s %6s %6s\n", "PACKAGE", "FILES", "TESTS", "LINES")
	for _, p := range idx.Pkgs {
		short := strings.TrimPrefix(p.Path, modulePath)
		short = strings.TrimPrefix(short, "/")
		if short == "" {
			short = "."
		}
		fmt.Fprintf(&pkgs, "%-46s %6d %6d %6d\n",
			short, p.Files, p.Tests, p.Lines)
	}

	var docs strings.Builder
	fmt.Fprintf(&docs, "# Индекс документов cterm (сгенерировано ctermidx, не править руками)\n")
	fmt.Fprintf(&docs, "# commit: %s, built: %s\n\n", idx.Commit,
		idx.Built.Format(timeLayout))
	fmt.Fprintf(&docs, "%-60s %6s  %s\n", "PATH", "LINES", "TITLE")
	for _, d := range idx.Docs {
		fmt.Fprintf(&docs, "%-60s %6d  %s\n", d.Path, d.Lines, d.Title)
	}

	readme := `ctermidx: сгенерированные артефакты (НЕ править руками)

PACKAGES.txt - карта пакетов модуля (файлы, тесты, строки).
DOCS.txt     - индекс документов (путь, строки, заголовок).

Обновление: make index (go run ./tools/ctermidx index).
Сам индекс (JSON) лежит вне git: ${XDG_CACHE_HOME:-~/.cache}/cterm-idx/index.json.

Поиск для агентов:
  ctermidx search <текст>   объявления и документы
  ctermidx sym <имя>        объявления символа
  ctermidx refs <имя>       все упоминания
  ctermidx map [пакет]      карта пакетов
  ctermidx docs [фильтр]    документы
`
	if err := atomicwrite.AtomicWrite(filepath.Join(dir, "PACKAGES.txt"),
		[]byte(pkgs.String()), 0o644); err != nil {
		return err
	}
	if err := atomicwrite.AtomicWrite(filepath.Join(dir, "DOCS.txt"),
		[]byte(docs.String()), 0o644); err != nil {
		return err
	}
	return atomicwrite.AtomicWrite(filepath.Join(dir, "README.txt"),
		[]byte(readme), 0o644)
}
