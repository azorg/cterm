ctermidx: сгенерированные артефакты (НЕ править руками)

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
