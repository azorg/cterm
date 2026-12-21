// File: "query.go"

package main

// Команды поиска по индексу: search, sym, refs, map, docs, stats.

import (
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"
)

// timeLayout - формат даты сборки индекса.
const timeLayout = "2006.01.02 15:04"

// modulePath - путь модуля cterm.
const modulePath = "github.com/azorg/cterm"

// cmdSearch ищет подстроку в объявлениях и документах.
func cmdSearch(w io.Writer, idx *Index, query string) int {
	q := strings.ToLower(query)
	n := 0
	for _, d := range idx.Decls {
		if strings.Contains(strings.ToLower(d.Name), q) ||
			strings.Contains(strings.ToLower(d.Doc), q) {
			fmt.Fprintf(w, "%s:%d: %-6s %s%s%s\n", d.File, d.Line,
				d.Kind, recvPrefix(d.Recv), d.Name, docSuffix(d.Doc))
			n++
		}
	}
	for _, d := range idx.Docs {
		if strings.Contains(strings.ToLower(d.Path), q) ||
			strings.Contains(strings.ToLower(d.Title), q) {
			fmt.Fprintf(w, "%s: %d lines: %s\n", d.Path, d.Lines, d.Title)
			n++
		}
	}
	return n
}

// cmdSym печатает объявления символа (точное имя или подстрока).
func cmdSym(w io.Writer, idx *Index, name string) int {
	n := 0
	exact := false
	for _, d := range idx.Decls {
		if d.Name != name {
			continue
		}
		exact = true
	}
	for _, d := range idx.Decls {
		if d.Name != name && (exact || !strings.Contains(d.Name, name)) {
			continue
		}
		fmt.Fprintf(w, "%s:%d: %-6s %s%s%s\n", d.File, d.Line, d.Kind,
			recvPrefix(d.Recv), d.Name, docSuffix(d.Doc))
		n++
	}
	return n
}

// cmdRefs ищет все упоминания имени в проиндексированных файлах.
func cmdRefs(w io.Writer, root string, idx *Index, name string) int {
	files := indexFiles(root, idx)
	n := 0
	for _, rel := range files {
		path := filepath.Join(root, filepath.FromSlash(rel))
		// Индекс/кэш недоверенный: путь не должен выходить за root
		// (аудит AUD-2-43).
		inside, err := filepath.Rel(root, path)
		if err != nil || inside == ".." ||
			strings.HasPrefix(inside, ".."+string(filepath.Separator)) ||
			filepath.IsAbs(inside) {
			continue
		}
		data, err := readRegularLimited(path, 4<<20)
		if err != nil {
			continue
		}
		for i, line := range strings.Split(string(data), "\n") {
			if !strings.Contains(line, name) {
				continue
			}
			fmt.Fprintf(w, "%s:%d: %s\n", rel, i+1, strings.TrimSpace(line))
			n++
		}
	}
	return n
}

// cmdMap печатает карту пакетов (можно фильтровать по префиксу).
func cmdMap(w io.Writer, idx *Index, filter string) int {
	n := 0
	for _, p := range idx.Pkgs {
		short := strings.TrimPrefix(p.Path, modulePath)
		short = strings.TrimPrefix(short, "/")
		if short == "" {
			short = "."
		}
		if filter != "" && !strings.Contains(short, filter) &&
			!strings.Contains(p.Path, filter) {
			continue
		}
		fmt.Fprintf(w, "%-40s files=%-3d tests=%-3d lines=%d\n",
			short, p.Files, p.Tests, p.Lines)
		n++
	}
	return n
}

// cmdDocs печатает индекс документов.
func cmdDocs(w io.Writer, idx *Index, filter string) int {
	n := 0
	for _, d := range idx.Docs {
		if filter != "" && !strings.Contains(d.Path, filter) &&
			!strings.Contains(strings.ToLower(d.Title),
				strings.ToLower(filter)) {
			continue
		}
		fmt.Fprintf(w, "%-58s %6d  %s\n", d.Path, d.Lines, d.Title)
		n++
	}
	return n
}

// cmdStats печатает состояние индекса.
func cmdStats(w io.Writer, idx *Index) {
	path, _ := cachePath()
	fmt.Fprintf(w, "root:    %s\n", idx.Root)
	fmt.Fprintf(w, "commit:  %s\n", idx.Commit)
	fmt.Fprintf(w, "built:   %s\n", idx.Built.Format(timeLayout))
	fmt.Fprintf(w, "cache:   %s\n", path)
	fmt.Fprintf(w, "decls:   %d\n", len(idx.Decls))
	fmt.Fprintf(w, "docs:    %d\n", len(idx.Docs))
	fmt.Fprintf(w, "packages:%d\n", len(idx.Pkgs))
}

// indexFiles - список файлов для refs (исходники и документы).
func indexFiles(root string, idx *Index) []string {
	seen := make(map[string]bool)
	for _, d := range idx.Decls {
		seen[d.File] = true
	}
	for _, d := range idx.Docs {
		seen[d.Path] = true
	}
	files := make([]string, 0, len(seen))
	for f := range seen {
		files = append(files, f)
	}
	sort.Strings(files)
	return files
}

// recvPrefix - префикс получателя метода для вывода.
func recvPrefix(recv string) string {
	if recv == "" {
		return ""
	}
	return "(" + recv + ")."
}

// docSuffix - короткий doc-комментарий в выводе.
func docSuffix(doc string) string {
	if doc == "" {
		return ""
	}
	if len(doc) > 70 {
		doc = doc[:70] + "..."
	}
	return "  // " + doc
}
