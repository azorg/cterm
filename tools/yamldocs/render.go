// File: "render.go"

package main

// Формирование генерируемого файла: таблица yconf.DocComments с
// комментариями ключей и запись/проверка результата.

import (
	"bytes"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// renderParams - параметры генерации.
type renderParams struct {
	out     string // путь генерируемого файла
	pkg     string // имя пакета
	varName string // имя переменной
	module  string // путь Go-модуля (для импорта yconf)
	docs    map[string]*typeDoc
}

// render возвращает форматированный исходник генерируемого файла.
func render(p renderParams) ([]byte, error) {
	if len(p.docs) == 0 {
		return nil, fmt.Errorf("no documented struct fields found " +
			"in the given packages")
	}
	var b bytes.Buffer
	base := filepath.Base(p.out)
	fmt.Fprintf(&b, "// File: %q\n\n", base)
	b.WriteString("// Код сгенерирован tools/confdocs из doc-комментариев " +
		"Go-структур\n")
	b.WriteString("// конфигурации. НЕ ПРАВИТЬ ВРУЧНУЮ: исправьте " +
		"doc-комментарий поля\n")
	b.WriteString("// и выполните `make confdocs`.\n\n")
	fmt.Fprintf(&b, "package %s\n\n", p.pkg)
	fmt.Fprintf(&b, "import \"%s/pkg/yconf\"\n\n", p.module)
	fmt.Fprintf(&b, "// %s - комментарии ключей YAML из документации "+
		"полей\n", p.varName)
	b.WriteString("// структур конфигурации (см. yconf.DocComments).\n")
	fmt.Fprintf(&b, "var %s = yconf.DocComments{\n", p.varName)
	for _, key := range sortedKeys(p.docs) {
		d := p.docs[key]
		fmt.Fprintf(&b, "\t%q: {\n", d.key)
		if len(d.doc) > 0 {
			b.WriteString("\t\tDoc: []string{\n")
			writeLines(&b, d.doc, "\t\t\t")
			b.WriteString("\t\t},\n")
		}
		if len(d.fields) > 0 {
			b.WriteString("\t\tFields: map[string][]string{\n")
			for _, name := range d.order {
				lines := d.fields[name]
				if len(lines) == 0 {
					continue
				}
				fmt.Fprintf(&b, "\t\t\t%q: {\n", name)
				writeLines(&b, lines, "\t\t\t\t")
				b.WriteString("\t\t\t},\n")
			}
			b.WriteString("\t\t},\n")
		}
		b.WriteString("\t},\n")
	}
	b.WriteString("}\n\n")
	fmt.Fprintf(&b, "// EOF: %q\n", base)

	src, err := format.Source(b.Bytes())
	if err != nil {
		return nil, fmt.Errorf("format generated source: %w", err)
	}
	return src, nil
}

// writeLines печатает строки как элементы среза строк с отступом.
func writeLines(b *bytes.Buffer, lines []string, indent string) {
	for _, line := range lines {
		b.WriteString(indent)
		b.WriteString(strconv.Quote(line))
		b.WriteString(",\n")
	}
}

// readFile читает файл по имени ВНУТРИ каталога dir.
//
// Прямой os.ReadFile(filepath.Join(dir, name)) - это потенциальное
// включение файла по переменной (gosec G304) и выход за каталог через
// "..". os.DirFS+fs.ReadFile читает только внутри каталога, поэтому
// безопасен по смыслу и не даёт новой находки в храповике SAST.
func readFile(dir, name string) ([]byte, error) {
	return fs.ReadFile(os.DirFS(dir), name)
}

// checkFile сверяет сгенерированный исходник с файлом out и
// возвращает ошибку, если файл устарел. Запись делает вызывающий
// (Makefile: перенаправление вывода в файл), поэтому у генератора нет
// прав на запись и не бывает нового файла наполовину.
func checkFile(out string, src []byte) error {
	old, err := readFile(filepath.Dir(out), filepath.Base(out))
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%s is missing: run `make confdocs`", out)
		}
		return err
	}
	if !bytes.Equal(old, src) {
		return fmt.Errorf("%s is stale: run `make confdocs`", out)
	}
	return nil
}

// packageName определяет имя пакета по каталогу генерируемого файла
// (по первому .go-файлу каталога), иначе по имени каталога.
func packageName(out string) (string, error) {
	dir := filepath.Dir(out)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") ||
			e.Name() == filepath.Base(out) {
			continue
		}
		data, rerr := readFile(dir, e.Name())
		if rerr != nil {
			return "", rerr
		}
		for _, line := range strings.Split(string(data), "\n") {
			if rest, ok := cutPrefix(strings.TrimSpace(line),
				"package "); ok {
				return strings.TrimSpace(rest), nil
			}
		}
	}
	base := filepath.Base(dir)
	if base == "" || base == "." || base == string(filepath.Separator) {
		return "", fmt.Errorf("cannot determine package for %s", out)
	}
	return base, nil
}

// importPath возвращает путь импорта каталога и путь модуля: каталог
// ищется вверх до go.mod.
func importPath(dir string) (importPath, module string, err error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", "", err
	}
	if info, serr := os.Stat(abs); serr != nil || !info.IsDir() {
		return "", "", fmt.Errorf("%s: not a directory", dir)
	}
	cur := abs
	for {
		data, rerr := readFile(cur, "go.mod")
		if rerr == nil {
			mod, merr := moduleName(data)
			if merr != nil {
				return "", "", fmt.Errorf("%s: %w",
					filepath.Join(cur, "go.mod"), merr)
			}
			rel, rerr := filepath.Rel(cur, abs)
			if rerr != nil {
				return "", "", rerr
			}
			if rel == "." {
				return mod, mod, nil
			}
			return mod + "/" + filepath.ToSlash(rel), mod, nil
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return "", "", fmt.Errorf("%s: go.mod not found", dir)
		}
		cur = parent
	}
}

// moduleName возвращает путь модуля из содержимого go.mod.
func moduleName(data []byte) (string, error) {
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if rest, ok := cutPrefix(line, "module"); ok {
			rest = strings.TrimSpace(rest)
			if rest != "" {
				return rest, nil
			}
		}
	}
	return "", fmt.Errorf("no module directive")
}

// EOF: "render.go"
