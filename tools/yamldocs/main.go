// File: "main.go"

// Command yamldocs извлекает комментарии ключей из doc-комментариев
// Go-структур конфигурации и генерирует для yconf таблицу
// yconf.DocComments - «документацию ключей YAML» в виде данных.
//
// Зачем: конфигурация читается человеком, а смысл ключа уже описан в
// doc-комментарии поля структуры. Держать текст в двух местах (в
// комментарии и в yaml-теге `doc:`) - гарантированный дрейф, а читать
// исходники в рантайме нельзя: на целевой машине их нет. Поэтому
// комментарии переносятся в данные на этапе генерации, компилируются
// в бинарь и попадают в YAML через yconf (Write/Migrate/Rewrite).
//
// Источник истины - doc-комментарии полей структур. Изменили
// комментарий - перегенерируйте файл (`make confdocs`), расхождение
// ловит `make confdocs-check`.
//
// Использование:
//
//	go run ./tools/confdocs -out config/confdoc_gen.go \
//	    ./config ./proxy ./tunnel ./pkg/xlog
//	go run ./tools/confdocs -out config/confdoc_gen.go -check ./config ...
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	out := flag.String("out", "", "generated Go file")
	name := flag.String("var", "confDocComments",
		"name of the generated variable")
	pkg := flag.String("pkg", "",
		"package name of the generated file (default: derived)")
	check := flag.Bool("check", false,
		"verify that -out is up to date (the source is printed "+
			"to stdout otherwise)")
	flag.Parse()

	if *out == "" {
		fmt.Fprintln(os.Stderr,
			"confdocs: -out is required (generated Go file)")
		os.Exit(2)
	}
	if flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr,
			"confdocs: no package directories given")
		os.Exit(2)
	}

	docs, module, err := parseDirs(flag.Args())
	if err != nil {
		fmt.Fprintln(os.Stderr, "confdocs:", err)
		os.Exit(1)
	}
	pkgName := *pkg
	if pkgName == "" {
		pkgName, err = packageName(*out)
		if err != nil {
			fmt.Fprintln(os.Stderr, "confdocs:", err)
			os.Exit(1)
		}
	}
	src, err := render(renderParams{
		out:     *out,
		pkg:     pkgName,
		varName: *name,
		module:  module,
		docs:    docs,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "confdocs:", err)
		os.Exit(1)
	}
	if *check {
		if err = checkFile(*out, src); err != nil {
			fmt.Fprintln(os.Stderr, "confdocs:", err)
			os.Exit(1)
		}
		return
	}
	// Исходник печатается в stdout: файл создаёт Makefile
	// (перенаправление), так у генератора нет прав на запись и обрыв
	// не оставляет половину файла.
	if _, err = os.Stdout.Write(src); err != nil {
		fmt.Fprintln(os.Stderr, "confdocs:", err)
		os.Exit(1)
	}
}

// EOF: "main.go"
