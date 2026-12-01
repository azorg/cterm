// File: "main.go"

package main

// Точка входа ctermidx: разбор команд и вывод.

import (
	"fmt"
	"os"
	"strings"
)

// usage печатает краткую справку.
func usage() {
	fmt.Print(`ctermidx - индекс кода и документации cterm

Usage:
  ctermidx [index]            собрать индекс и doc/ai/index/*.txt
  ctermidx reindex            то же (явно)
  ctermidx search <текст>     поиск по объявлениям и документам
  ctermidx sym <имя>          объявления символа
  ctermidx refs <имя>         все упоминания (код и документы)
  ctermidx map [фильтр]       карта пакетов
  ctermidx docs [фильтр]      индекс документов
  ctermidx stats              состояние индекса

Индекс: ${XDG_CACHE_HOME:-~/.cache}/cterm-idx/index.json (0600, вне git).
`)
}

func main() {
	os.Exit(run(os.Args[1:]))
}

// run выполняет команду и возвращает код выхода.
func run(args []string) int {
	cmd := "index"
	if len(args) > 0 {
		cmd = args[0]
		args = args[1:]
	}

	switch cmd {
	case "-h", "--help", "help":
		usage()
		return 0
	}

	root, err := findRoot()
	if err != nil {
		fmt.Fprintf(os.Stderr, "ctermidx: %v\n", err)
		return 2
	}

	switch cmd {
	case "index", "reindex":
		idx, err := buildIndex(root)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ctermidx: build: %v\n", err)
			return 1
		}
		path, err := saveIndex(idx)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ctermidx: save: %v\n", err)
			return 1
		}
		if err := writeIndexDocs(root, idx); err != nil {
			fmt.Fprintf(os.Stderr, "ctermidx: docs: %v\n", err)
			return 1
		}
		fmt.Printf(">>> index: %d decls, %d docs, %d packages\n",
			len(idx.Decls), len(idx.Docs), len(idx.Pkgs))
		fmt.Printf(">>> cache: %s\n", path)
		return 0
	case "stats":
		idx, err := loadIndex()
		if err != nil {
			fmt.Fprintf(os.Stderr, "ctermidx: %v\n", err)
			return 1
		}
		cmdStats(os.Stdout, idx)
		return 0
	}

	idx, err := loadIndex()
	if err != nil {
		fmt.Fprintf(os.Stderr, "ctermidx: %v\n", err)
		return 1
	}

	arg := strings.Join(args, " ")
	var n int
	switch cmd {
	case "search":
		n = cmdSearch(os.Stdout, idx, arg)
	case "sym":
		n = cmdSym(os.Stdout, idx, arg)
	case "refs":
		n = cmdRefs(os.Stdout, root, idx, arg)
	case "map":
		n = cmdMap(os.Stdout, idx, arg)
	case "docs":
		n = cmdDocs(os.Stdout, idx, arg)
	default:
		fmt.Fprintf(os.Stderr, "ctermidx: unknown command %q\n", cmd)
		return 2
	}
	if n == 0 {
		return 1 // ничего не найдено: как grep
	}
	return 0
}
