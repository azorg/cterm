# cterm/deploy - файлы интеграции cterm в рабочий стол

Здесь лежат файлы для установки терминала в меню приложений и для
упаковки (SPEC W13). Бинарник **не** содержит `.desktop`-файл: он кладётся
инсталлятором или вручную.

| Файл | Назначение |
|------|------------|
| `cterm-linux.desktop` | пункт меню настольного Linux - шаблон для `make install` (`@BINDIR@` = `PREFIX/bin`, `@ICON@` = PNG, `@HOME@` = домашний каталог ярлыка) |
| `cterm.desktop` | пункт меню Aurora/NS220 через `cterm-launcher` (только RPM) |
| `cterm-debian.desktop` | пункт «cterm (debian)» – сеанс Debian в chroot (только RPM) |
| `cterm.svg` | иконка в тему `hicolor/scalable/apps` |
| `cterm.png` | иконка 256x256 для `Icon=` и темы `hicolor/256x256/apps` |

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

Штатная установка одной командой (`PREFIX` по умолчанию `/usr/local`):

    make && sudo make install

Что делает `make install`:

1. `bin/cterm` → `$(PREFIX)/bin/cterm`;
2. `deploy/cterm-linux.desktop` → `$(PREFIX)/share/applications/cterm.desktop`
   с подстановкой `@BINDIR@` = `$(PREFIX)/bin` и `@ICON@` =
   `$(PREFIX)/share/icons/hicolor/256x256/apps/cterm.png`; строка
   `Path=@HOME@` из системного пункта удаляется (у каждого свой дом);

3. `deploy/cterm.svg` и `deploy/cterm.png` → тема иконок
   `hicolor/scalable/apps` и `hicolor/256x256/apps`;

4. ярлык `cterm.desktop` на рабочий стол пользователя, вызвавшего sudo
   (`scripts/install-desktop-icon.sh`: каталог из `xdg-user-dir DESKTOP`,
   `Path=` = домашний каталог пользователя, `Icon=` = абсолютный путь к
   установленному PNG, владелец – пользователь, а не root);

5. обновление кэшей `update-desktop-database`/`gtk-update-icon-cache`,
   если они есть в системе;

6. man-страницы `cterm.1`, `cterm.yaml.5`.

Без root: `make install PREFIX=$HOME/.local`, ярлык – туда же.
Пакетная установка (`make install DESTDIR=...`) домашний каталог не
трогает и ярлык не ставит. `make uninstall` удаляет и ярлык.

Системная (root), вручную:

    install -Dm755 bin/cterm /usr/local/bin/cterm
    sed -e 's|@BINDIR@|/usr/local/bin|g' \
        -e 's|@ICON@|/usr/local/share/icons/hicolor/256x256/apps/cterm.png|g' \
        -e '/^Path=@HOME@$/d' deploy/cterm-linux.desktop \
        > /usr/local/share/applications/cterm.desktop
    install -Dm644 deploy/cterm.svg \
        /usr/local/share/icons/hicolor/scalable/apps/cterm.svg
    install -Dm644 deploy/cterm.png \
        /usr/local/share/icons/hicolor/256x256/apps/cterm.png
    gtk-update-icon-cache -f -t /usr/local/share/icons/hicolor 2>/dev/null || true
    update-desktop-database /usr/local/share/applications 2>/dev/null || true

## Почему `@BINDIR@` и почему `TryExec` – тот же бинарник

Рабочие столы (fly на Astra, KDE, GNOME folder-view) **скрывают** пункт,
если программа из `TryExec` не найдена. Именно на этом «пропадал» ярлык:
`make install` ставил Aurora-пункт с `TryExec=cterm-launcher`, которого
на настольном Linux нет, – файл на рабочем столе лежал, а иконки не было
(проверено снимком экрана 2026.12.04). Поэтому у десктопного шаблона
абсолютный путь (`Exec=`/`TryExec=` = `$(PREFIX)/bin/cterm`), и он
подставляется при установке – `PREFIX` не обязан быть в `PATH`
графической сессии.

Проверка файла:

    tmp=$(mktemp)
    sed -e 's|@BINDIR@|/usr/local/bin|g' \
        -e 's|@ICON@|/usr/local/share/icons/hicolor/256x256/apps/cterm.png|g' \
        -e '/^Path=@HOME@$/d' deploy/cterm-linux.desktop > "$tmp"
    desktop-file-validate "$tmp"
    rm -f "$tmp"

## Замечания

- `make install` ставит обе версии иконки: SVG в
  `hicolor/scalable/apps` и PNG 256x256 в `hicolor/256x256/apps`. В
  `.desktop` подставляется **абсолютный** путь
  `Icon=$(PREFIX)/share/icons/hicolor/256x256/apps/cterm.png`: так
  иконка не зависит от того, попал ли префикс в кэш темы `hicolor`
  (раньше ставился только SVG, и на рабочем столе ярлык оставался без
  иконки). PNG для установки - `deploy/cterm.png`.

- Иконка также вшита в бинарник: при запуске из терминала без
  `.desktop`-файла окно всё равно получает свою иконку.

- `StartupWMClass=cterm` совпадает с `WM_CLASS`/instance окна: cterm
  задаёт их из `window.name` (по умолчанию `cterm`,
  `setX11WindowClass`, SPEC X9, баг 0012), поэтому WM связывает окно с
  пунктом меню и устойчиво группирует окна.

- `StartupNotify=true`: лаунчер создаёт startup-последовательность, а
  cterm закрывает её сразу после появления окна (`remove: ID=...` по
  X11, SPEC X9) - иначе xfwm4 держит курсор «занято» до таймаута ~10 с.
  На Wayland (Aurora) завершение не отправляется (другой протокол).

- Шаблоны systemd/PAM - `deploy/` в корне репозитория; этот каталог
  относится только к cterm.
