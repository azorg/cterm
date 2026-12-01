# cterm/deploy - файлы интеграции ClearTERM в рабочий стол

Здесь лежат файлы для установки терминала в меню приложений и для
упаковки (SPEC W13). Бинарник **не** содержит `.desktop`-файл: он кладётся
инсталлятором или вручную.

| Файл | Назначение |
|------|------------|
| `cterm.desktop` | пункт меню приложений (категория `System;TerminalEmulator;`) |
| `cterm.svg` | иконка для `Icon=cterm` |

## `cterm.svg` - копия, а не второй источник

Источник истины - **`cmd/cterm/icon.svg`**: эта иконка встраивается в
бинарник через `go:embed` (`cmd/cterm/icon.go`) и показывается как иконка
приложения/окна (и в `_NET_WM_ICON` из `icon.png`, см. `pkg/fyneterm`).
Файл `cterm/deploy/cterm.svg` - **копия** для установки в тему иконок:

    make cterm-icon     # обновить копию из cmd/cterm/icon.svg

Рассинхронизация ловится тестом `cmd/cterm/icon_test.go`
(`Test_DeployIconInSync`): правьте `cmd/cterm/icon.svg`, затем
`make cterm-icon`.

## Установка

Системная (root):

    install -Dm755 bin/cterm /usr/local/bin/cterm
    install -Dm644 cterm/deploy/cterm.desktop \
        /usr/local/share/applications/cterm.desktop
    install -Dm644 cterm/deploy/cterm.svg \
        /usr/local/share/icons/hicolor/scalable/apps/cterm.svg
    gtk-update-icon-cache -f -t /usr/local/share/icons/hicolor 2>/dev/null || true
    update-desktop-database /usr/local/share/applications 2>/dev/null || true

Пользовательская (без root):

    install -Dm755 bin/cterm ~/.local/bin/cterm
    install -Dm644 cterm/deploy/cterm.desktop \
        ~/.local/share/applications/cterm.desktop
    install -Dm644 cterm/deploy/cterm.svg \
        ~/.local/share/icons/hicolor/scalable/apps/cterm.svg

Проверка файла:

    desktop-file-validate cterm/deploy/cterm.desktop

## Замечания

- `Icon=cterm` берётся из темы иконок по имени без расширения; PNG-версия
  (если положить `cterm.png` в `.../icons/hicolor/256x256/apps/`) - из
  `cmd/cterm/icon.png`.
- Иконка также вшита в бинарник: при запуске из терминала без
  `.desktop`-файла окно всё равно получает свою иконку.
- `StartupWMClass=cterm` совпадает с `window.name` по умолчанию
  (`cterm`), поэтому WM связывает окна с пунктом меню.
- Шаблоны systemd/PAM - `deploy/` в корне репозитория; этот каталог
  относится только к cterm.
