// File: "doc.go"

/*
cterm - конфигурация и опции терминала

Назначение
----------

Пакет cterm - «мозг» графического терминала без графики: разбор
командной строки, чтение и запись конфигурации (YAML/JSON), действия над
файлом конфигурации, справка и подготовка запуска (тема, подложка,
параметры процесса). Графическая часть (окно, виджет, pty) живёт в
cmd/cterm и использует fyne.io/fyne/v2/app, поэтому пакет cterm
собирается без cgo и тестируется без X11.

Состав:
  - корень модуля   - библиотека cterm: конфиг, флаги, действия, темы;
  - cmd/cterm/      - package main с тегом gui: окно и цикл Fyne;
  - manual/         - руководство пользователя (go:embed, ru/en);
  - version/        - версия сборки (ldflags);
  - internal/genconf, internal/confdoc - генерация и миграция конфигурации;

Переиспользуемые библиотеки лежат в pkg (их могут взять другие приложения):
  - pkg/vt          - движок терминала (ECMA-48);
  - pkg/fyneterm    - виджет терминала для Fyne;
  - pkg/fyneosk     - экранная клавиатура;
  - pkg/fynelayout, pkg/fynemd, pkg/fynetouch, pkg/touchscroll;
  - pkg/yconf, pkg/duration, pkg/atomicwrite, pkg/expandhome,
    pkg/flagoptional, pkg/proc, pkg/tabtitle, pkg/testify.

Приоритет источников значений
-----------------------------

Флаги > переменные окружения CTERM_* > файл конфигурации > DefaultConfig.
Проверить, что получилось: `cterm --showconf`.

Позиции окна в конфигурации намеренно НЕТ: она задаётся только флагом
(--geometry WxH+X+Y, --position X,Y) или CTERM_POSITION - конфигурация
переносится между машинами и мониторами, а координаты нет.

Пример использования (так это делает cmd/cterm)
-----------------------------------------------

	appState, err := cterm.Setup(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return nil // справка уже напечатана
	}
	if err != nil {
		return err
	}
	if appState.Done {
		return nil // --genconf/--showconf/--mkconf/... уже выполнено
	}
	// appState.Config, appState.Theme, appState.Wallpaper, appState.Flags
	// готовы к созданию окна.

Опции командной строки
----------------------

Имена взяты из двух традиций: терминальной (gnome-terminal,
xfce4-terminal, konsole, lxterminal, qterminal) и проектной
(cnet/cchat). Подробная таблица - в
doc/ai/terminal-emulator-research/06-cterm-cli.txt.

Конфигурация (как в cnet/cchat):

	-c, --config <path>       путь к YAML/JSON-конфигурации;
	--config-file <name>      имя файла, ищется в --config-dir;
	--config-dir <dirs>       каталоги поиска (CSV);
	--genconf                 шаблон (YAML/JSON по расширению -c);
	--genconf-yaml[=FILE]     шаблон YAML в stdout или файл;
	--genconf-json[=FILE]     шаблон JSON в stdout или файл;
	--showconf                печать действующей конфигурации;
	--mkconf                  записать конфигурацию, сохранив комментарии;
	--updateconf              дополнить файл ключами новой версии;
	--backup                  с --mkconf/--updateconf: <file>.bak;
	--no-comments             без комментариев ключей YAML
	                          (--genconf-*, --showconf, --mkconf,
	                          --updateconf; комментарии пользователя
	                          сохраняются);
	--theme-list              список встроенных и внешних тем.

Окно:

	-g, --geometry <WxH[+X+Y]> размер в знаках и позиция (как в X11,
	                          поддерживаются отрицательные координаты);
	--position <X,Y>          позиция окна (важнее файла состояния);
	--maximize, -F/--full-screen/--fullscreen;
	--role, --name/--class, -I/--icon;
	--opacity <0.0..1.0>      псевдопрозрачность фона (при < 1
	                          подложка включается сама);
	--wallpaper desktop|screen|FILE, --wallpaper-blur,
	--wallpaper-darken.

Терминал:

	-T, -t, --title; --font; --font-size; --font-file; --zoom;
	--theme <name|FILE>; --scrollback <N>; --mouse auto|on|off;
	--copy-on-select on|off|auto|primary|clipboard|both.

Запуск:

	-e, --command, --execute, -x (всё после -e - команда, как в xterm);
	--working-directory/--workdir (без него новый лист наследует
	рабочий каталог активного - как новая вкладка xfce4-terminal);
	-l, --login; -H, --hold/--noclose; --wait; `-- команда...`.

Служебное: -h/--help, -v/-V/--version, --verbose, -q/--quiet,
--log-level, --log-file.

Конфигурация
------------

		window:
		  width: 100          # размер в знаках
		  height: 30
		  title: cterm
		  maximize: false
		  fullscreen: false
		  name: cterm
		  wallpaper: none     # auto|screen|none|путь к картинке
		  wallpaper-blur: 0
		  wallpaper-darken: 0.25
		state:
		  save-size: true    # что сохранять в window.yaml
		  save-position: true
		  save-opacity: true
		  save-fullscreen: true
		tabs:
		  min: 2             # показывать панель начиная с N вкладок
		  position: top      # top|bottom
		  compact: false     # компактная панель: меньше отступы и иконки,
	                     # кегль подписи как у терминала
	                     # (крестики закрытия остаются)
		  confirm-close: true
		  title-mode: auto   # auto|osc|program|cwd|number - что писать на
	                     # вкладке: auto - OSC > программа > каталог >
	                     # номер; остальные - ОДИН источник
		  title-number: true  # префикс номера в подписи («2 · htop»);
	                     # false - скрыть номер
		log:
		  level: info        # flood..silent
		  pipe: stderr       # stdout|stderr|null
		  format: tint
		  rotate: true
		font:
		  family: monospace
		  size: 13
		  zoom: 1.0
		theme:
		  name: dark          # dark|light|green-unix|youth|cyberpunk|dracula|
		                      # gruvbox|nord|catppuccin|tokyo-night|one-dark|
		                      # one-half|gost
		terminal:
		  scrollback: 100000
		  copy-on-select: true
		  copy-on-select-target: auto
		  mouse-reporting: true
		  drag-to-wheel: auto      # в --mobile протяжка листает колесом
		  alternate-scroll: true   # колесо в fullscreen без мыши - стрелки
		  workdir: ""         # каталог всех листов; пусто - новый лист
		                      # в каталоге активного (xfce4-terminal)
		  command: []
		  hold: false
		  login: false
		  term: xterm-256color

Файл ищется так: --config, CTERM_CONFIG, затем --config-file в каталогах
--config-dir, XDG_CONFIG_HOME/cterm, ~/.config/cterm, /etc/cterm;
по умолчанию ~/.config/cterm/cterm.yaml. Отсутствующий файл не ошибка.

Темы
----

Шесть встроенных тем вкомпилированы в бинарь (перенесены 1:1 из
android/doc/TERMINAL-THEMES.txt): dark, light, green-unix, youth,
cyberpunk, gost. Внешняя тема - YAML-файл: `--theme file.yaml` или
`--theme имя`, если файл лежит в каталоге тем
(~/.config/cterm/themes/имя.yaml, либо в --theme-dir). Имена тем пишутся
строчными через дефис; прежнее имя green_unix принимается как псевдоним,
чтобы сохранённые конфигурации продолжали работать. Выбранная тема
применяется к отрисовке (единственный источник истины - тема движка
vt.Terminal, виджет получает её через Config.WidgetConfig).

Вкладки
-------

Несколько сеансов в одном окне (SPEC U3): каждая вкладка - свой движок
vt.Terminal, свой pty и свой виджет (история, курсор, режимы и выделение
у каждой свои), общий у них только размер окна. Контейнер -
fyneterm.Tabs; панель вкладок не занимает место, пока сеанс один (порог
tabs.min, по умолчанию 2). На вкладке есть крестик закрытия, средняя
кнопка мыши тоже её закрывает, перетаскивание кнопки меняет порядок.
Положение панели (tabs.position: top|bottom) и компактный режим
(tabs.compact: меньше отступы и иконки, заголовок до 12 знаков, кегль
подписи как у терминала; крестики остаются) меняются на ходу -
как и порог показа, из вкладки «Вкладки» окна настроек. Кегль подписи на
вкладке равен шрифту терминала (font.size в пересчёте пунктов в пиксели),
поэтому заголовки читаются как текст в терминале (баг 0122).

Журнал
------

Журнал - штатный логгер проекта (xlog). Источники (по убыванию
приоритета): флаги `-log-*` (xlog.FlagSet: уровень, файл, поток, формат,
ротация), переменные `CTERM_LOG_*`, секция `log:` файла конфигурации,
умолчания (info, stderr, tint). Секция `log:` - подмножество
xlog.Config: level, file, file-mode, pipe, format, rotate,
rotate-max-size/-backups/-age; уровень меняется на ходу из окна
настроек, остальное применяется при следующем запуске. В GUI-режиме
журнал никогда не попадает на экран терминала: программа работает в pty,
а журнал идёт в stderr процесса-терминала.

Псевдопрозрачность
------------------

Форк Fyne не используется: у Fyne v2.8 нет API прозрачности окна.
Вместо этого под клетки терминала кладётся подложка: ОБОИ рабочего стола
(wallpaper: desktop - обои рабочего стола; путь к файлу берётся из настроек рабочего
окружения - XFCE/xfconf, GNOME/MATE/Cinnamon/gsettings, LXDE/LXQt/pcmanfm,
feh, nitrogen), картинка из файла (wallpaper: путь), снимок экрана
(wallpaper: screen; содержит все видимые окна - только как явный выбор)
или ничего; --wallpaper-blur и --wallpaper-darken готовят подложку,
--opacity задаёт альфу фона клеток; без флага прозрачность берётся из
файла состояния окна (window.yaml), где и сохраняется при закрытии -
в cterm.yaml ключа opacity нет (старые конфигурации с ним читаются как
запасной источник). Прозрачность видна только поверх подложки, поэтому
при opacity < 1 подложка включается сама (обои рабочего стола), если не
задана явно; при явном wallpaper: none программа предупреждает, что
прозрачности не будет.

Ввод: Alt+Backspace удаляет слово (ESC + Backspace, backward-kill-word,
паритет с xterm/vte). Прозрачность меняется на ходу: Ctrl+Shift+Up -
менее прозрачно, Ctrl+Shift+Down - прозрачнее, Ctrl+Shift+; - вернуть
стартовое значение
(шаг 0.1, пределы 0.2..1.0, с плашкой на 2 с; сочетания настраиваются в
секции keybindings). Если подложки не было, она подхватывается
автоматически. F11 переключает полноэкранный режим (keybindings.fullscreen):
при закрытии в нём в файле состояния остаются признак fullscreen и
геометрия обычного окна, поэтому после перезапуска из полного экрана
можно выйти той же клавишей. Если обои не
найдены (fyneterm.ErrNoDesktopWallpaper), снимок экрана НЕ подставляется:
программа предупреждает и остаётся без псевдопрозрачности, пока не задан
файл (--wallpaper FILE) или явный снимок (--wallpaper screen).

Снимок экрана - синхронный запрос ко всему X-серверу (XGetImage
корневого окна через xwd), поэтому он ограничен таймаутом
fyneterm.CaptureTimeout: сбойный X-сервер или драйвер не должен
подвешивать запуск терминала. На платформах без снимка (Windows, macOS,
Wayland без xwd) режим screen возвращает fyneterm.ErrUnsupportedPlatform.

Прозрачность изображается «как в xfce4-terminal»: обои раскладываются по
экрану тем же стилем, каким их рисует окружение (zoom/scaled/stretched/
tiled/centered - xfconf image-style, gsettings picture-options), и в окне
показывается ровно тот участок фона, который скрыт под окном
(fyneterm.WallpaperDesktop). Поэтому виден не весь wallpaper, ужатый в
окно, а часть настоящего фона рабочего стола; при перемещении окна
подложка следует за ним (положение читается через X11 по _NET_WM_PID,
опрос - раз в 250 мс).

Фон экрана готовится один раз в его натуральных пикселях и кэшируется, а
в каждом кадре из него копируется нужный прямоугольник: изменение размера
окна и его перемещение не пересчитывают масштаб картинки (иначе ресайз
съедал процессор). Снимок экрана (wallpaper: screen) уже в пикселях
экрана и вырезается 1:1 по тому же положению окна. Файл подложки
(wallpaper: путь) не связан с фоном рабочего стола и по-прежнему
масштабируется «заполнить окно» (fyneterm.WallpaperFill).

Положение окна известно только в Linux/X11; на других платформах и в
Wayland без XWayland остаётся прежнее поведение - картинка заполняет
окно, а программа один раз предупреждает об этом в журнале.

Ограничение Fyne: --position
----------------------------

Fyne v2.8 не предоставляет API перемещения окна, поэтому --position
принимается (чтобы скрипты не ломались), но не применяется, и в
App.Warnings попадает предупреждение, которое точка входа печатает в
stderr. Это осознанное fail-visible поведение вместо тихого игнорирования.

Возвращаемые ошибки
-------------------

ErrBadConfig - конфигурация не проходит проверку (размер окна, размер
шрифта, opacity, scrollback); ErrUsage - действие требует пути к файлу
конфигурации (например, --mkconf без -c). Ошибки флагов приходят из
пакета flag (включая flag.ErrHelp для -h).
*/
package cterm

// EOF: "doc.go"
