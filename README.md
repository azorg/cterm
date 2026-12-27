# cterm — эмулятор терминала на Go и Fyne

**cterm (Go terminal emulator / Fyne terminal widget)** — эмулятор терминала
для Linux на [Go](https://go.dev) и [fyne.io](https://fyne.io): графическое
приложение (вкладки, плитки, темы, история, мобильный режим) и набор
Go-библиотек для встраивания терминала и форм журналов в чужие UI.
Поддерживаются VT100/xterm-последовательности (ECMA-48), встроенная экранная
клавиатура, сборка под Aurora OS и Windows (GUI).

[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![CI](https://github.com/azorg/cterm/actions/workflows/ci.yml/badge.svg)](https://github.com/azorg/cterm/actions/workflows/ci.yml)
[![Go 1.27+](https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go&logoColor=white)](go.mod)
[![Fyne](https://img.shields.io/badge/UI-Fyne%20v2-00A9E0)](https://fyne.io)
[![Platform: Linux](https://img.shields.io/badge/platform-Linux%20%7C%20Aurora%20OS%20%7C%20Windows-informational)](#сборка)

> **In English:** cterm is a terminal emulator written in Go with the Fyne
> toolkit, plus reusable libraries: `pkg/vt` (ECMA-48/xterm terminal emulation
> engine, no cgo, no UI), `pkg/fyneterm` (Fyne terminal widget), `pkg/fyneosk`
> (on-screen keyboard) and `pkg/fynelog` (journal/log form widget). Config in
> YAML/JSON, themes, tabs and tiles, scrollback up to 100k lines, truecolor,
> OSC 52 clipboard, bracketed paste, safe paste, HiDPI, mobile/touch mode.
> MIT licensed.

## Содержание

- [Зачем](#зачем)
- [Возможности (кратко)](#возможности-кратко)
- [Состав репозитория](#состав-репозитория)
- [Сборка](#сборка)
- [Документация](#документация)
- [Статус](#статус)
- [Лицензия](#лицензия)

## Зачем

Существующие Fyne-терминалы либо являются демонстрацией виджета, либо не
дают забрать терминал в свой проект. cterm решает обе задачи сразу:

1. **Приложение** — рабочий терминал: вкладки и плитки, темы, шрифты,
   прозрачность, поиск, настройки, справка, мобильный режим.

2. **Библиотеки** — `pkg/vt` (движок эмуляции), `pkg/fyneterm` (виджет),
   `pkg/fynelog` (форма журнала, в разработке), `pkg/fyneosk` (экранная
   клавиатура) и вспомогательные пакеты. API проектируется как отдельный
   контракт: без глобального состояния, с абстракцией сеанса и политикой
   хозяина.

## Возможности (кратко)

- Полная эмуляция ECMA-48/xterm: CSI, SGR (16/256/truecolor), alternate
  screen, UTF-8 с широкими символами, OSC (заголовок, ссылки, буфер
  обмена), mouse reporting, bracketed paste, терминальная графика
  (sixel, kitty graphics, iTerm2 inline images).

- История до 100 000 строк с поиском; инкрементальная перерисовка не чаще
  кадра; флуд вывода не блокирует ввод.

- Вкладки и плитки — равноправные режимы с паритетом горячих клавиш;
  у каждой плитки свой размер pty.

- Темы (встроенные и внешние YAML), шрифты с зумом, HiDPI,
  псевдопрозрачность; выделение с гарантированным контрастом (WCAG).

- Конфигурация YAML/JSON, командная строка и окно настроек равноправны.
- Мобильное/тач-представление (`--mobile`): полноэкранное окно, встроенные
  настройки и справка, экранная клавиатура (`SPEC-MOBILE.md`,
  `SPEC-TOUCH.md`).

- Безопасная вставка: `terminal.unsafe-paste=warn|allow|block` — диалог с
  причинами при многострочном/управляющем тексте, подавление на время;

- Прокрутка как в xfce4-terminal: `terminal.scroll-on-output` (выкл) и
  `terminal.scroll-on-keystroke` (вкл); `terminal.scrollback=-1` — без
  ограничения (растёт до памяти).

- Руководство пользователя встроено в бинарь (`manual/`, go:embed) и
  собирается в TXT/ODT/PDF (`make manual`).

Скриншоты — [`doc/screenshots/`](doc/screenshots/README.md) (коридорные
прогоны и запуск на планшете Aurora OS).

Подробный список — [`FEATURES.md`](FEATURES.md) (и [PDF](FEATURES.pdf));
требования — [`SPEC.md`](doc/SPEC/SPEC.md).

Ключевые слова: терминал, эмулятор терминала, terminal emulator, Go terminal,
Fyne terminal, terminal widget, VT100, xterm, ANSI, ECMA-48, truecolor,
## Состав репозитория

```
.                    пакет cterm: конфигурация, флаги, действия, темы, пути
cmd/cterm/           приложение: окно, меню, настройки, справка (тег gui)
cmd/cterm-demo/      демо-хозяин: терминал + форма журнала (тег gui)
manual/              руководство пользователя (ru/en) + go:embed
version/             версия сборки (ldflags, баннер)
pkg/vt/              движок эмуляции (ECMA-48), без Fyne и cgo
pkg/fyneterm/        виджет терминала для Fyne: отрисовка, ввод, вкладки, плитки
pkg/fyneosk/         экранная клавиатура
pkg/fynelayout/      раскладки виджетов и панелей
pkg/fynelog/         форма журнала: уровни, фильтр, пауза, экспорт text/CSV/JSON
pkg/confdoc/         комментарии ключей YAML из документации полей
pkg/genconf/         генерация и миграция файлов конфигурации
pkg/fynemd/          Markdown: перенос по графемам, адаптивные таблицы
pkg/fynetouch/       тач-жесты
pkg/touchscroll/     прокрутка жестами (evdev, тачпады)
pkg/yconf/           YAML/JSON с комментариями
pkg/duration/        YAML/JSON-safe длительности
pkg/atomicwrite/     атомарная запись файлов
pkg/expandhome/      раскрытие ~ и переменных в путях
pkg/flagoptional/    flag-значение «задано/не задано»
pkg/proc/            сведения о процессе
pkg/tabtitle/        заголовки вкладок по OSC
pkg/testify/         локальные assert/require на testing
doc/                 стандарт кода, man-страницы, каталог раскладок,
                     эталонный пример doc/configs/cterm.yaml, скриншоты, ai/*
tools/yamldocs/      генератор комментариев YAML из doc-комментариев полей
doc/ai/              планы, баг-отчёты, аудит (служебные документы AI)
scripts/             сборка (патченный Fyne), сборка руководства
harness/             e2e-стенды: свой Xvfb, снимки, коридорные прогоны
                     (make harness / harness-full; правила - harness/README.txt)
deploy/              desktop-файлы и иконки
aurora/              сборка RPM для Aurora OS (стенд)
```

Слои и направления зависимостей описаны в `doc/SPEC/SPEC.md` §3: движок не знает
о Fyne, библиотеки — о приложении, приложение собирает всё вместе.

Журналирование вынесено в отдельный проект Автора —
[`github.com/azorg/xlog`](https://github.com/azorg/xlog) (структурное
логирование над `log/slog`: уровни, форматы, ротация, контрольные суммы).
cterm подключает его как модуль, локальной копии нет.

## Сборка

Требования: Go 1.27+, `gcc`, заголовки X11/OpenGL (зависимости Fyne).
Ставятся одной командой (нужен root):

```sh
sudo make prepare   # gcc, X11/OpenGL/EGL/GLES/Wayland, Xvfb, mingw, pandoc, Go >= 1.27
sudo make prepare PREPARE_ARGS='--dry-run'    # только напечатать план
sudo make prepare PREPARE_ARGS='--minimal'    # минимум для make build
```

```sh
make                # = make build: bin/cterm (тег gui, версия из VERSION.txt)
make build          # то же явно
make prepare        # зависимости сборки (только root; см. выше)
make ci             # build + vet + arch + test + test-gui (как в CI)
make check          # fmt + simplify + vet + arch + doc + sast + docs-check
make sast-gate      # secrets/SAST gate (doc/ai/quality/SAST-BASELINE.tsv)
make docs-check     # MD-01 lists and anonymization (ai-rnd tools)
make metrics        # append row to doc/ai/quality/METRICS-HISTORY.tsv
make arch           # страж зависимостей (слои, без cssh/cnet)
make build-patched  # сборка с патченным Fyne (безфокусная экранная клавиатура)
make run            # собрать и запустить
make demo           # демо-хозяин: терминал + форма журнала
make test           # go test ./...
make test-gui       # go test -tags gui ./... (GUI и упаковка)
make test-race      # конкурентный код под -race (не-GUI пакеты)
make test-race-gui  # GUI-пакеты под -race (нужен Xvfb)
make cover          # покрытие по пакетам + test-cover.html
make confdocs       # pkg/confdoc/docs_gen.go из doc-комментариев полей
make doc            # README пакетов + руководство (TXT/ODT/PDF, RU/EN)
make manual         # только руководство: doc/manual/dist/*.txt|.odt|.pdf
make install        # bin/cterm, пункт меню, иконки, man1/man5 в PREFIX,
                    # ярлык на рабочем столе пользователя
                    # (запуск в домашнем каталоге, иконка cterm)
                    # (без сборки: сначала make build, затем sudo make install;
                    #  без root - make install PREFIX=$HOME/.local)
make aurora         # сборка для Aurora OS (нужен стенд, см. aurora/env.sh)
make windows-gui    # Linux → bin/cterm.exe (Windows amd64, cgo + mingw-w64)

# Проверено на планшете NS220 (Aurora 4.0.2, armv7): сборка в самой Aurora
# (Go 1.27 из <home>/opt/go127, теги "gui wayland gles egl", патченные
# GLFW 3.4 и Fyne), установка /usr/local/bin/cterm, запуск на Mali-T720.
# Debian 12 в chroot: aurora/scripts/debian-chroot (apt/tmux/vim/git).
```

Бинарники собираются только в `bin/`. Полный список целей — `make help`.

### Windows amd64: экспериментальная поддержка ConPTY

Для сеанса нужна Windows 10 версии 1809 или новее. На машине с Windows
работа терминала пока не проверена. Проверки под Wine её не заменяют.

По умолчанию cterm берёт оболочку из `COMSPEC`, а если переменная пуста
или не задана — запускает `cmd.exe`. После `-e` укажите программу и её
аргументы: cterm передаст их без промежуточной оболочки. Например,
`cterm.exe -e pwsh.exe -NoLogo` запускает PowerShell 7, если он установлен
отдельно и `pwsh.exe` доступен в `PATH`.

Запуск в графической сессии Linux после `make windows-gui` (Wine 10):

```sh
export WINEPREFIX="$HOME/.wine-cterm"
wine bin/cterm.exe -e cmd.exe /d

# Распакуйте Windows ZIP PowerShell 7 x64 отдельно. Укажите путь к pwsh.exe.
export CTERM_PWSH_EXE="$PWD/bin/PowerShell-7.4.22-win-x64/pwsh.exe"
wine bin/cterm.exe -e "$(winepath -w "$CTERM_PWSH_EXE")" -NoLogo -NoProfile -NoExit \
  -Command 'Remove-Module PSReadLine -ErrorAction SilentlyContinue'
```

В Wine 10 PSReadLine оставлял на экране фрагменты раскраски приглашения.
Команда выше отключает модуль только в открытом сеансе. Для кириллицы в
`cmd.exe` выполните `chcp 65001`.

Псевдопрозрачность в Wine: если в реестре Wine нет обоев Linux, передайте
путь к тому же файлу, который использует ваш рабочий стол. Например:

```sh
export CTERM_WINE_WALLPAPER="$(winepath -w "$HOME/Pictures/wallpaper.jpg")"
wine bin/cterm.exe --wallpaper desktop --opacity 0.5 -e cmd.exe /d
```

Для `desktop` и `auto` переменная приоритетнее реестра Wine. Фон
масштабируется с заполнением виртуального экрана (zoom), а окно показывает
участок под собой. Для совпадения с рабочим столом нужна такая же раскладка
обоев в Linux. `--wallpaper FILE` без переменной по-прежнему заполняет
само окно. Видны обои, а не другие приложения. Пиксельная проверка
(Xvfb, fvwm, xdotool, xwininfo, Pillow):
`xvfb-run -a python3 harness/conpty-wine/wallpaper.py`.

Проверки в Linux:

```sh
# Сборка во временном каталоге и проверка cterm.exe --version под Wine.
# Без Wine пропускается только запуск. Сеанс ConPTY этот тест не открывает.
go test -v -count=1 -run '^Test_BuildWindowsGUI$' .

# Приёмка обеих оболочек: нужны CTERM_PWSH_EXE, Xvfb, fvwm, xdotool, xclip, ImageMagick.
xvfb-run -a python3 harness/conpty-wine/gui.py
```

GUI-тест проверяет ввод, вывод, изменение размера и независимое закрытие
вкладок с `cmd.exe` и Windows PowerShell 7. Для приёмки обязательно задайте
в `CTERM_PWSH_EXE` путь в Linux к Windows-файлу `pwsh.exe`.

При встраивании терминала для работы под Wine 10 зарегистрируйте обработчик
в начале `main` Windows-сборки, до разбора аргументов и запуска GUI.
В `cterm` этот вызов уже есть:

```go
if code, handled := fyneterm.WinePTYMain(); handled {
    os.Exit(code)
}
```

## Документация

| Документ                  | Что внутри                                              |
|---------------------------|---------------------------------------------------------|
| [`SPEC.md`](doc/SPEC/SPEC.md) | спецификация требований, source of truth               |
| [`SPEC-MOBILE.md`](doc/SPEC/SPEC-MOBILE.md) | мобильное представление                  |
| [`SPEC-TOUCH.md`](doc/SPEC/SPEC-TOUCH.md)   | работа с сенсорным экраном               |
| [`FEATURES.md`](FEATURES.md) | возможности для пользователя (+ PDF)                 |
| [`TODO.md`](TODO.md)    | актуальный порядок работ                                |
| [`AGENTS.md`](AGENTS.md)  | правила работы AI-агентов                               |
| [`doc/CODING-STANDARD.md`](doc/CODING-STANDARD.md) | обязательный кодинг-стандарт |
| `doc/man/`                | man-страницы: `cterm.1`, `cterm.yaml.5`                 |
| [`manual/`](manual/)      | руководство пользователя (ru/en, встроено в бинарь)     |
| [`doc/ai/`](doc/ai/README.md) | планы, баг-отчёты, аудит                           |
| `CHANGELOG.md`               | дневник Автора проекта (ведётся только Автором)         |
| `AGENT-LOG.md`            | история работ AI-сессий                                 |

## Статус

2026.12.01 — проект создан и собран: спецификация, стандарт кода,
документация; пакеты и приложение перенесены из проекта-предшественника
с сохранением истории пакетов; `make build` и `make test-gui` зелёные
для Linux. История перенесённых пакетов сохраняется:
`CHANGELOG.md`/`AGENT-LOG.md` каждого пакета продолжаются.

## Лицензия

MIT, см. [LICENSE](LICENSE). Copyright (c) 2026 Alex Zorg.
