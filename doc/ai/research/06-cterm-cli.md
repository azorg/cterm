# CLI CTERM: ТРАДИЦИОННЫЕ ОПЦИИ (СВОДКА И РЕШЕНИЕ)

================================================

## Задача, которую решает этот документ

Опции командной строки cterm должны быть максимально «как у людей»: тот, кто всю жизнь запускает gnome-terminal / konsole / xfce4-terminal / lxterminal / qterminal, должен узнать наши опции без чтения справки. Плюс сохраняем собственные соглашения проекта (cnet/cchat): --mkconf, --genconf-*, --updateconf, --backup, -c/--config, а также приоритет «флаги > окружение > конфиг > умолчания».

## Что именно изучено

| Терминал | Версия | Как получено |
|---|---|---|
| gnome-terminal | 3.56.2 (VTE 0.80.1) | --help, --help-all, |
| --help-window-options, |  |  |
| --help-terminal-options |  |  |
| xfce4-terminal | 1.1.4 (Xfce 4.20) | --help |
| alacritty | 0.15.1 | --help |
| kitty | 0.41.1 | --help |
| terminator | 2.1.4 | --help |
| lxterminal | 0.4.1 | man-страница |
| qterminal | 2.1.0 | man + src/main.cpp |
| konsole | master (KDE, 2026) | src/Application.cpp |
| (не установлены локально: konsole, lxterminal, qterminal — сверено по |  |  |
| исходникам и документации) |  |  |

## Матрица «кто как называет»

Столбцы: gnome-terminal / xfce4-terminal / konsole / lxterminal / qterminal. «—» — опции нет.

| Смысл | gnome | xfce4 | konsole | lxterm | qterm |
|---|---|---|---|---|---|
| размер окна в знаках | --geometry --geometry --geometry --geometry -s/--size |  |  |  |  |
| позиция окна | --geometry=..+X+Y (в составе геометрии) |  |  |  |  |
| заголовок | -t/--title -T/--title --title -t/--title — |  |  |  |  |
| рабоч. каталог | --working-directory --working-directory --workdir |  |  |  |  |
| --working-directory -w/--workdir |  |  |  |  |  |
| команда | -e/--command -e/--command -e -e/--command -e/--execute |  |  |  |  |
| (-x как синоним у xfce4) |  |  |  |  |  |
| удержать окно | --wait | -H/--hold | --hold/--noclose --hold — |  |  |
| на весь экран | --full-screen --fullscreen --fullscreen — — |  |  |  |  |
| максимизировать | --maximize --maximize — | — | — |  |  |
| скрыть меню | --hide-menubar --hide-menubar --hide-menubar — — |  |  |  |  |
| скрыть вкладки | — | --hide-toolbar --hide-tabbar — — |  |  |  |
| скрыть скроллбар | — | --hide-scrollbar — | — | — |  |
| масштаб (zoom) | --zoom | --zoom | — | — | — |
| шрифт | — | --font | — | — | — |
| цвета текста/фона | — | --color-text/--color-bg — — | — |  |  |
| роль/класс окна | --role | --role/--class --name — | — |  |  |
| иконка | — | -I/--icon --icon | — | — |  |
| профиль | --profile --profile --profile --profile -p/--profile |  |  |  |  |
| логин-шелл | — | — | — | -l/--loginshell — |  |
| выпадающее окно | — | --drop-down — | — | -d/--drop |  |
| справка/версия | -h/--help --help -V/--version -h/-v/-V --version |  |  |  |  |
| -v/--version -V/--version | --version | -v/--version |  |  |  |

Выводы из матрицы (что стало «традицией де-факто»):

## 1. --geometry=КОЛxСТРОК[+X+Y] — принимают все, включая упоминание

позиции в той же строке (gnome, xfce4). Это и есть «позиция окна».

## 2. -e/--command (у lxterminal/qterminal --execute, у xfce4 -x) —

команда в терминале; -e традиционно последняя опция.

## 3. -T/--title и -t/--title — заголовок; используем ОБА (-T как

у xfce4, -t как у gnome).

## 4. --working-directory (gnome/xfce4/lxterminal) или --workdir

(konsole/qterminal) — принимаем оба имени, плюс -d? нет: -d у qterminal это --drop, конфликт, поэтому только длинные имена.

5. -H/--hold (xfce4/lxterminal) и --noclose (konsole) — синонимы.

6. --full-screen (gnome) и --fullscreen (xfce4/konsole) — синонимы.

## 7. --font, --zoom, --color-text/--color-bg — только у xfce4; берём

--font и --zoom как традиционные, цвета отдаём темам.

## 8. --role/--class/--name — идентификация окна для WM; берём --role

и --name (--class — алиас --name, как у xfce4).

## 9. -v/--version и -V/--version встречаются вперемешку; берём оба

(-v и -V), --help/-h — как везде.

## Итоговый набор опций cterm

Сгруппирован так же, как в справках традиционных терминалов: сначала конфигурация (наше «фамильное», как в cnet/cchat), затем окно, затем терминал, затем параметры запуска.

1) Управление конфигурацией (соглашения cnet/cchat, менять нельзя)

```
    -c, --config <path>      - полный путь YAML/JSON конфига
    --config-file <file>     - имя файла конфига (ищется в --config-dir)
    --config-dir <dir>       - каталог(и) поиска конфига
    --genconf                - печать конфига (YAML/JSON по расширению -c)
    --genconf-yaml[=FILE]    - печать YAML-шаблона в stdout или FILE
    --genconf-json[=FILE]    - печать JSON-шаблона в stdout или FILE
    --showconf               - печать действующей конфигурации
    --mkconf                 - записать конфиг в файл, сохранив комментарии
    --updateconf             - дополнить файл ключами новой версии
    --backup                 - с --mkconf/--updateconf: сохранить <file>.bak
    --theme-list             - список доступных тем (вшитых и внешних)
```

2) Окно (традиционные имена, «позиция только флагами») -g, --geometry <КОЛxСТРОК[+X+Y]> - размер в знаках; +X+Y — позиция

```
    --position <X,Y>         - позиция окна (только флаг, в конфиге нет)
    --maximize               - развернуть окно
    -F, --full-screen, --fullscreen - на весь экран
    --role <role>            - роль окна для WM (X11)
    --name <name>, --class <name>   - имя/класс окна (WM_CLASS)
    -I, --icon <file>        - иконка окна (png/svg)
    --opacity <0.0..1.0>     - псевдопрозрачность фона терминала
    --wallpaper <auto|none|FILE>    - подложка: снимок рабочего стола,
                               без подложки, или файл-картинка
    --wallpaper-blur <N>     - размытие подложки (CPU, 0 = без размытия)
    --wallpaper-darken <0.0..1.0>   - затемнение подложки (читаемость)
```

3) Терминал (традиционные имена + наши темы)

```
    -T, -t, --title <text>   - заголовок терминала (по умолчанию — от shell)
    --font <family>          - семейство моноширинного шрифта
    --font-size <pt>         - размер шрифта
    --font-file <path>       - явный файл шрифта (перекрывает --font)
    --zoom <factor>          - масштаб поверх --font-size (1.0 = как задано)
    --theme <name|FILE>      - цветовая тема (вшитая или YAML-файл)
    --scrollback <N>         - глубина истории в строках (0 = без истории)
    --mouse [auto|on|off]    - mouse reporting: auto = как просит программа
    --copy-on-select [on|off] - копировать выделение в PRIMARY (по умолч. on)
```

4) Запуск (как у всех)

```
    -e, --command <cmd...>   - команда вместо shell; -e/--execute синоним
    -x                       - синоним -e (совместимость с xfce4-terminal)
    --working-directory <dir>, --workdir <dir> - рабочий каталог
    -l, --login              - запустить login-shell (с «-» в argv[0])
    -H, --hold, --noclose    - не закрывать окно после выхода команды
    --wait                   - ждать завершения дочернего процесса (для скриптов)
    -- <cmd...>              - всё после «--» — команда (как у gnome-terminal)
```

5) Служебное

```
    -h, --help               - справка (полная; --help-all — с примерами)
    -v, -V, --version        - версия и состав сборки (GUI-тулкит, движок)
    --verbose / -q, --quiet  - уровень диагностики (как в cnet: --verbose)
    --log-level <level>      - flood/trace/debug/info/notice/warn/error/crit
    --log-file <path>        - файл журнала
```

## Приоритет источников (соблюдаем как в cnet/cchat)

## 1. флаги командной строки        — высший приоритет;

## 2. переменные окружения CTERM_*  — только если флаг не задан;

## 3. файл конфигурации (YAML/JSON);

4. умолчания DefaultConfig().

Правило простое и проверяемое тестом: «флаг перекрывает конфиг, конфиг перекрывает умолчание, окружение работает только там, где флаг не задан». Действующая конфигурация печатается --showconf — по ней всегда видно, что именно победило.

Пример:

~/.config/cterm/cterm.yaml: window: {width: 100, height: 30} CTERM_WINDOW_WIDTH=120 cterm --geometry 80x24 итог: 80x24 (флаг), хотя в конфиге 100x30 и в env 120.

Позиция окна — исключение: её НЕТ в конфиге, только --geometry/--position и CTERM_POSITION. Так просил владелец проекта: конфиг переносим между машинами и мониторами, а координаты — нет.

## Чего сознательно НЕ берём

--display, --visual, --style, --stylesheet, --graphicssystem — X11/GTK/Qt-специфика; у нас Fyne и три ОС. --drop-down, --background-mode (guake-подобное) — требует интеграции с WM/треем; вне «минималок», возможный этап 2. --startup-id, --tabs-from-file, --new-tab, --new-window, --separator — мультиоконность/вкладки: это уже cssh-ui, не cterm. --daemon, --socket, --listen-on, --single-instance — серверная модель (как у gnome-terminal/kitty); cterm запускается и умирает как обычная программа. Единственное «но»: если понадобится «открыть ссылку в новом окне того же cterm» — вернёмся отдельно. --profile, -p — заменяем на --theme плюс именованные конфиги через -c. --fd — специфика gnome-terminal (проброс дескриптора). --login как единственный способ — оставляем -l/--login, но не включаем по умолчанию.

## Соответствие «наши ключи конфига ↔ флаги»

| Флаг | Ключ cterm.yaml | Env |
|---|---|---|
| --geometry WxH | window.width/height | CTERM_WINDOW_WIDTH, |
| CTERM_WINDOW_HEIGHT |  |  |
| --geometry +X+Y | — (только флаг) | CTERM_POSITION |
| --title | window.title | CTERM_TITLE |
| --font / --font-size | font.family/font.size | CTERM_FONT, |
| CTERM_FONT_SIZE |  |  |
| --font-file | font.file | CTERM_FONT_FILE |
| --zoom | font.zoom | CTERM_FONT_ZOOM |
| --ui-scale | ui.scale | CTERM_UI_SCALE |
| --theme | theme.name | CTERM_THEME |
| --scrollback | terminal.scrollback | CTERM_SCROLLBACK |
| --opacity | window.opacity | CTERM_OPACITY |
| --wallpaper | window.wallpaper | CTERM_WALLPAPER |
| --mouse | terminal.mouse | CTERM_MOUSE |
| --copy-on-select | terminal.copy-on-select | CTERM_COPY_ON_SELECT |
| --working-directory | terminal.workdir | CTERM_WORKDIR |
| --command/-e | terminal.command | CTERM_COMMAND |
| --hold | terminal.hold | CTERM_HOLD |
| --maximize/--full-screen window.maximize/ | CTERM_MAXIMIZE, |  |
| window.fullscreen | CTERM_FULLSCREEN |  |
| --role/--name/--icon | window.role/name/icon | CTERM_ROLE, ... |

## Что проверить тестами (обязательно, до реализации)

## 1. Приоритет: флаг > env > конфиг > умолчание — по каждому ключу из

таблицы выше (юнит-тест на merge, не «на глаз»).

## 2. Синонимы дают одинаковый результат: -T/-t/--title; -e/--command/

--execute/-x; --full-screen/--fullscreen; -H/--hold/--noclose; -d?/--workdir/--working-directory (без -d).

## 3. --geometry разбирается как у xfce4/gnome: "80x24", "80x24+100+50",

"80x24-10-10" (отрицательные координаты = от правого/нижнего края).

## 4. --genconf-yaml/--genconf-json/--mkconf/--updateconf/--backup —

те же тесты, что у cnet/config (сохранение комментариев и значений).

## 5. --showconf печатает действующую конфигурацию и НЕ содержит позиции

окна, если она задана только флагом (позиция не хранится).

## 6. --version печатает имя, версию, GUI-тулкит, движок и набор опций

сборки (как у xfce4/kitty), --help — полную справку в стиле cnet.
