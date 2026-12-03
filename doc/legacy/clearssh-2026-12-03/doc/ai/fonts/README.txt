# Шрифт Terminus и строчная «в» (разбор 2026.11.21)

Вопрос пользователя: в cterm строчная русская «в» выглядит как прописная
(«В»), в xfce4-terminal - «нормально». Проверено экспериментально.

## Что проверяли

1. `pango-view --font="Terminus (TTF) 28" --text="в В b B"` - рендер Pango
   (тем же движком, что у VTE/xfce4-terminal): см. `terminus-ttf-pango.png`.
2. xfce4-terminal с `--font="Terminus (TTF) Bold 14"`, вывод
   `v V в В 0123456789`: см. `terminus-ttf-xfce-bold.png`.
3. cterm с `font.family: Terminus (TTF)`, `size: 14`,
   `style: bold`: см. `terminus-ttf-cterm-bold.png`.
4. Метрики глифов в файле `/usr/share/fonts/truetype/terminus/
   TerminusTTF-4.46.0.ttf` через `golang.org/x/image/font/sfnt`:
   - «в» (U+0432) - glyph 496, bbox {0,9.03}..{6.08,-0.18} em;
   - «В» (U+0412) - glyph 464, bbox ТОТ ЖЕ;
   - «a», «ж» - x-height (bbox ниже);
   - `fc-match "Terminus (TTF):bold"` возвращает ТОТ ЖЕ Medium-файл
     (настоящего Bold в системе нет; жирный синтезируется Pango, а в cterm -
     двойной отрисовкой, font.synthetic-bold=auto).

## Вывод

**Все три рендера дают одинаковую «B-образную» строчную «в».** Это свойство
именно этого TTF-файла Terminus (4.46.0): глиф U+0432 нарисован как
уменьшенная прописная. cterm не «портит» букву и не подменяет шрифт - он
рисует то, что есть в файле; Pango/VTE делает то же самое.

«Нормальная» строчная «в», которую видно в настроенном xfce4-terminal, -
это, скорее всего, **растровый Terminus** (`terminus-normal.otb`, семейство
`Terminus`, а не `Terminus (TTF)`) либо запасной шрифт: Pango умеет
растровые шрифты, а `x/image/font/sfnt` (cterm/Fyne) - нет, поэтому
растровый Terminus в cterm недоступен.

## Что делать пользователю

| Вариант | Как |
|---|---|
| Остаться на Terminus TTF | принять «B-образную» строчную «в»: так её рисует и Pango (см. снимки), cterm тут не отличается от xfce |
| Другой моноширинный с корректной кириллицей | `font.family: DejaVu Sans Mono` (или `Liberation Mono`, `JetBrains Mono`); `font.style: bold` |
| Свой файл шрифта | `font.file: /путь/к/шрифту.ttf` - если найден TTF-вариант Terminus с нормальной строчной «в» |
| Растровый Terminus | недоступен: Fyne/`sfnt` не грузит `.otb`/`.pcf` (ограничение платформы) |

## Умолчания cterm

С 2026.11.21 после `cterm --reset` действует `Terminus (TTF) 14`,
`font.style: bold`, `font.synthetic-bold: auto` - как типовой
`xfce4-terminal` («Terminus (TTF) Bold 14»).

// EOF: "README.txt"
