Command ctermidx - индекс кода и документации cterm для AI-агентов (аналог
tools/csshidx проекта-предшественника, но без внешних зависимостей: только
стандартная библиотека).

Зачем: вопросы «где объявлено / кто использует / какой пакет» решаются индексом
за миллисекунды, а не поиском по дереву. Агент читает найденный диапазон
file:line, а не файл целиком.

Использование:

    ctermidx [index|reindex]   собрать индекс и doc/ai/index/*.txt
    ctermidx search <текст>    поиск по объявлениям и документам
    ctermidx sym <имя>         объявления символа (func/type/const/var)
    ctermidx refs <имя>        все упоминания в исходниках и документах
    ctermidx map [пакет]       карта пакетов (файлы, строки, импорты)
    ctermidx docs [фильтр]     индекс документов (doc/ai, man, md/txt)
    ctermidx stats             состояние индекса

Индекс хранится в ${XDG_CACHE_HOME:-~/.cache}/cterm-idx/index.json (0600,
вне git); doc/ai/index/{PACKAGES,DOCS}.txt генерируются заново. Тела приватных
ключей в индекс не попадают (индексируется только структура кода и заголовки
документов).

TYPES

type Decl struct {
	Name string `json:"name"`
	Kind string `json:"kind"` // func|method|type|const|var
	Recv string `json:"recv,omitempty"`
	File string `json:"file"`
	Line int    `json:"line"`
	Doc  string `json:"doc,omitempty"` // первая строка doc-комментария
}
    Decl - объявление в Go-коде.

type Doc struct {
	Path  string `json:"path"`
	Lines int    `json:"lines"`
	Title string `json:"title"`
}
    Doc - документ (md/txt/man) с заголовком.

type Index struct {
	Commit string    `json:"commit"`
	Built  time.Time `json:"built"`
	Root   string    `json:"root"`

	Decls []Decl    `json:"decls"`
	Docs  []Doc     `json:"docs"`
	Pkgs  []Package `json:"pkgs"`
}
    Index - сохраняемый индекс.

type Package struct {
	Path  string   `json:"path"`
	Dir   string   `json:"dir"`
	Files int      `json:"files"`
	Lines int      `json:"lines"`
	Tests int      `json:"tests"`
	Imps  []string `json:"imports,omitempty"`
}
    Package - пакет модуля.

