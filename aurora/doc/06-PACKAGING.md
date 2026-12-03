# 06. Упаковка: RPM `aurora-fyne-runtime`

Цель: один пакет, после установки которого **любое Fyne-приложение** собирается и
запускается на Aurora без ручной возни.

## 6.1 Раскладка файлов

```
/opt/aurora-fyne/
├── mesa/usr/lib/            # libEGL.so.1, libGLESv2.so.2, libglapi, libgbm, libdrm, dri/swrast_dri.so
├── include/                 # EGL/, GLES2/, GLES3/, GL/, KHR/, linux/input-event-codes.h
├── pc/                      # libdrm.pc, wayland-egl.pc (+ копии egl.pc/glesv2.pc)
├── libs/                    # симлинки lib*.so → системные .so.N
├── glfw/                    # GLFW 3.4 (Wayland-only) — опционально, для C-тестов
└── go-glfw/                 # ПАТЧЕННЫЙ Go-модуль github.com/go-gl/glfw/v3.3/glfw
/usr/bin/fyne-aurora-build   # сборка проекта
/usr/bin/fyne-aurora-run     # запуск приложения
/etc/profile.d/fyne-aurora.sh
```

Тулчейн Go **не включаем** в RPM по умолчанию (400 МБ, редко обновляется) — можно сделать
отдельный `aurora-fyne-go` или положить в `/opt/aurora-fyne/go`.

## 6.2 Скрипты (готовые драфты — `../pkg/`)

`fyne-aurora-build`:

```sh
#!/bin/sh
set -e
[ -x /opt/aurora-fyne/go/bin/go ] && PATH=/opt/aurora-fyne/go/bin:$PATH
export GOPATH=${GOPATH:-/home/user/.cache/go}
export GOMODCACHE=${GOMODCACHE:-$GOPATH/pkg/mod}
export GOCACHE=${GOCACHE:-$GOPATH/build-cache}
export PKG_CONFIG_PATH=/opt/aurora-fyne/pc:/opt/aurora-fyne/usr/lib/pkgconfig:/usr/lib/pkgconfig
export CGO_CFLAGS="-D_GNU_SOURCE -DEGL_NO_X11 -I/opt/aurora-fyne/include"
export CGO_LDFLAGS="-L/opt/aurora-fyne/libs -lwayland-client -lwayland-cursor \
                    -lwayland-egl -lxkbcommon -lEGL -lGLESv2 -lpthread -lm -ldl"
exec go build -tags "wayland gles egl" "$@"
```

`fyne-aurora-run`:

```sh
#!/bin/sh
UID_=$(id -u)
export XDG_RUNTIME_DIR=${XDG_RUNTIME_DIR:-/run/user/$UID_}
export WAYLAND_DISPLAY=${WAYLAND_DISPLAY:-/run/display/wayland-0}
export DBUS_SESSION_BUS_ADDRESS=${DBUS_SESSION_BUS_ADDRESS:-unix:path=$XDG_RUNTIME_DIR/dbus/user_bus_socket}
export LD_LIBRARY_PATH=/opt/aurora-fyne/mesa/usr/lib${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}
export LIBGL_DRIVERS_PATH=/opt/aurora-fyne/mesa/usr/lib/dri
export MESA_LOADER_DRIVER_OVERRIDE=swrast
export LIBGL_ALWAYS_SOFTWARE=1
export GALLIUM_DRIVER=llvmpipe
export EGL_PLATFORM=wayland
export FYNE_SCALE=${FYNE_SCALE:-2.5}
exec "$@"
```

`/etc/profile.d/fyne-aurora.sh` — экспорт `PATH=/opt/aurora-fyne/go/bin:$PATH`,
`FYNE_SCALE`, подсказка про `-replace`.

## 6.3 Как проект подключает патченный GLFW

**Способ A (рекомендуемый): `replace` на системную копию**

```bash
go mod edit -replace github.com/go-gl/glfw/v3.3/glfw=/opt/aurora-fyne/go-glfw
go mod tidy
```

**Способ B: vendor + патч**

```bash
go mod vendor
patch -p1 -d vendor/github.com/go-gl/glfw/v3.3/glfw < /usr/share/aurora-fyne/glfw-wl-shell.patch
go clean -cache
```

Оба способа требуют, чтобы `go-gl/glfw` был в зависимостях (он тянется через Fyne).

## 6.4 SPEC (драфт)

См. `../pkg/aurora-fyne-runtime.spec`. Ключевое:

* `BuildArch: armv7hl`, `Requires: wayland, libxkbcommon, glibc, gcc, mesa-llvmpipe-libEGL ...`
  (для runtime-библиотек Mesa указываем явные версии пакетов OMP);
* `%install` копирует дерево `/opt/aurora-fyne`, скрипты в `/usr/bin`, профиль в
  `/etc/profile.d`;
* `%post` — проверить `mount | grep ' /home '` на `noexec` и напечатать предупреждение;
* `%files` — `/opt/aurora-fyne`, `/usr/bin/fyne-aurora-*`, `/etc/profile.d/fyne-aurora.sh`,
  `/usr/share/aurora-fyne/glfw-wl-shell.patch`.

Сборка на устройстве:

```bash
rpmbuild -bb --define "_topdir $HOME/rpmbuild" \
  --define "__brp_strip_static_archive /bin/true" \
  pkg/aurora-fyne-runtime.spec
```

(требуется FQDN-hostname; `brp-strip-static-archive` обходим — busybox-`xargs` не умеет `-d`)

## 6.5 Установка собственного RPM на Aurora

Плагин `validation.so` требует подпись developer-сертификатом OMP. Варианты:

1. **Обход валидации** (при `ima_appraise=off` работает):
   ```bash
   rpm -i --define '__transaction_validation %{nil}' aurora-fyne-runtime-*.armv7hl.rpm
   ```
2. **Подпись своим CA**: добавить свой CA в `/etc/keys/packages/ca.pem` (бэкап сделать!) и
   подписать пакет `rpmsign-external sign`. Учтите: файлы получают `security.ima` от вашего
   ключа, но `.ima`-keyring его не примет — важно только при включённом IMA.

## 6.6 Что даст пакет разработчику

```bash
# 1. поставить пакет (один раз)
rpm -i --define '__transaction_validation %{nil}' aurora-fyne-runtime-*.rpm

# 2. в проекте
go mod edit -replace github.com/go-gl/glfw/v3.3/glfw=/opt/aurora-fyne/go-glfw
go mod tidy

# 3. собрать и запустить
fyne-aurora-build -o app .
fyne-aurora-run ./app
```

## 6.7 Замечания по переносимости

* Пакет собирается под конкретную версию Aurora (4.0.2.340) и ABI `armv7hl`.
* Mesa-библиотеки берутся из репозитория OMP — версия в `Requires` должна совпадать.
* При обновлении Aurora пакет надо пересобрать (пересчитать `Requires`/`Provides`).

## 6.8 RPM самого cterm (для тестов на планшете)

Готовые цели Makefile (корень репозитория `cterm`), работают с подключённым
планшетом (USB-RNDIS `root@192.168.2.15` или Wi-Fi):

```bash
make aurora-rpm                  # сборка RPM НА ПЛАНШЕТЕ -> dist/
make aurora-rpm-install          # установка свежего dist/*.rpm на планшет
make aurora-install-rpm          # то же (синоним)
make AURORA_VER=0.0.4 aurora-rpm # явная версия пакета
make test-aurora                 # контрактные тесты скриптов (без планшета)
```

Переменные окружения: `AURORA_HOST` (по умолчанию `root@192.168.2.15`),
`AURORA_PASS` (`1234`), `AURORA_DIR` (каталог сборки на планшете,
`/home/user/work/cterm`), `AURORA_SYNC`, `AURORA_VER`, `AURORA_RESTART`.
Корень репозитория скрипты вычисляют сами (`aurora/rpm` -> `aurora` -> корень):
оттуда берутся `deploy/`, `doc/man/`, `go.mod`, `VERSION.txt`.

Что делает `aurora/rpm/aurora-rpm.sh` (его вызывают цели):

1. `rsync` актуальных исходников на планшет (`AURORA_SYNC=0` — пропустить);
   перед сборкой скрипт делает `mount -o remount,exec /home`: на планшете
   `/home` смонтирован **noexec**, иначе `sh: go: Permission denied`;
2. сборка бинарника **на планшете** (cgo/wayland/EGL-стенд, патченный Fyne
   `KeepFocusOnTap` и патченный GLFW v3.4 под Wayland 1.19):

   | Параметр | Значение стенда |
   |---|---|
   | Go | `/home/opt/go127/bin` (go 1.27.4 linux/arm) |
   | GOPATH/GOCACHE | `/home/opt/gopath127`, `/home/opt/gocache127` |
   | Патченный GLFW | `replace github.com/go-gl/glfw/v3.4/glfw=/home/opt/aurora-fyne/go-glfw34` |
   | Патченный Fyne | `FYNE_PATCH_DIR=/home/opt/fyne-patched` |
   | Теги | `gui,wayland,gles,egl` (без `gui` файлы `cmd/cterm` не собираются; апстримный GLFW v3.4 требует более новый wayland-client, чем в Aurora 4.0 — нужен патченный `go-glfw34`) |

3. `rpmbuild` на планшете (`build-rpm.sh`), пакет
   `cterm-<версия>-1.armv7hl.rpm` кладётся ещё и в **`dist/`** корня проекта.

Установка: `rpm -U --force --nodeps --define '__transaction_validation %{nil}'`
(`--force` обязателен, когда NEVRA совпадает с установленной: без него
`rpm -U` молча ничего не делает); после установки проверяются `rpm -q cterm`,
`/usr/bin/cterm-launcher` и `Exec=cterm-launcher --mobile --mobile-fullscreen`
в `.desktop`. `AURORA_RESTART=1` — перезапустить приложение от `user`
(всегда с `--mobile`, иначе на планшете откроются отдельные окна справки).
Сам лаунчер без аргументов тоже запускает `--mobile --mobile-fullscreen`:
это планшетная точка входа (Aurora), явные аргументы не переопределяются.

Сборка вручную (без хоста) — из готового ARM-бинарника (на планшете есть
rpmbuild):

```bash
# на планшете: собрать cterm (см. 04-BUILD-RUN), затем
cd /home/user/work/cterm
sh aurora/rpm/build-rpm.sh bin/cterm          # -> aurora/rpm/out/
```

Внутрь пакета входит: `/usr/bin/cterm`, `/usr/share/applications/cterm.desktop`
(пункт меню «cterm», запуск от ПОЛЬЗОВАТЕЛЯ, не root), иконки
`hicolor/scalable` (svg) и `256x256` (png), man-страницы `cterm(1)` и
`cterm.yaml(5)`. `build-rpm.sh` сам отключает `__spec_install_post`/
`__os_install_post`: на Aurora BusyBox-`xargs` не понимает `-d`, и
`brp-compress` падал (man-страницы сжимаются заранее).

Установка на Aurora (подпись developer-сертификатом не требуется при
`ima_appraise=off`, см. 6.5):

```bash
rpm -U --force --nodeps --define '__transaction_validation %{nil}' \
    cterm-0.0.21-1.armv7hl.rpm
```

После установки приложение запускается из меню Aurora («cterm») или
командой `cterm`; окружение Wayland/EGL берётся из сессии пользователя.
Проверено на NS220: `/usr/bin/cterm` запускается от uid 100000, GPU Mali-T720.
