# Известные проблемы и их решения (Aurora / Go+Fyne / MTK)

Формат: **симптом → причина → решение**. Всё ниже реально встречалось и проверено.

## B001. Патч GLFW применён, но поведение старое
**Симптом:** правки `.c` в Go-модуле не влияют на бинарник (тот же размер, те же ошибки).
**Причина:** cgo-кэш не учитывает содержимое файлов, подключённых через `#include`.
**Решение:** `go clean -cache && rm -rf $GOCACHE/* && touch vendor/.../c_glfw_lin.go`, затем сборка.

## B002. Планшет не грузится после правки cmdline boot-образа
**Причина:** cmdline писали по смещению `0x38` вместо `0x40` → поле `name[16]` затёрто,
строка сдвинута на 8 байт, потерян `bootopt=`.
**Решение:** писать строго в `0x40..0x23F`. Восстановление: заводской образ через
`fastboot flash boot` или preloader/DA (`scripts/mtkrun.sh`).

## B003. `Failed to find xdg-shell in your compositor`
**Причина:** lipstick отдаёт только `wl_shell` v1 (нет `xdg_wm_base`/`zxdg_shell_v6`).
**Решение:** патч GLFW `patches/glfw-aurora.patch` (fallback на `wl_shell`).

## B004. `eglCreateWindowSurface: Assertion ANativeWindow ... MAGIC failed`
**Причина:** системный EGL — libhybris, требует `ANativeWindow` (android_wlegl), а GLFW
передаёт `wl_egl_window`.
**Решение:** Mesa llvmpipe через `LD_LIBRARY_PATH=<home>/opt/mesa/usr/lib` +
`EGL_PLATFORM=wayland`, `GALLIUM_DRIVER=llvmpipe`, `MESA_LOADER_DRIVER_OVERRIDE=swrast`.

## B005. Окно создано, но не рисуется / «приложение не отвечает»
**Причина:** `swapBuffersEGL()` выходит по `if (!window->wl.visible) return;`, а в
`wl_shell`-пути `visible` не выставлялся (в xdg это делает `configure`).
**Решение:** патч: ставить `visible` в `configure`-обработчике и в `ShowWindow`.

## B006. На одну `wl_surface` создаются две shell-поверхности
**Причина:** `createShellObjects()` вызывается и при создании окна, и в `ShowWindow`.
**Решение:** guard `if (window->wl.shellSurface || window->wl.xdg.surface) return GLFW_TRUE;`.

## B007. `Permission denied` при запуске Go/бинарников из `/home`
**Причина:** `/home` смонтирован `noexec` (Aurora по умолчанию).
**Решение:** `mount -o remount,exec /home` (скрипты `build-fyne.sh`/`run-fyne.sh`/`debian-chroot`
делают это сами).

## B008. В Debian chroot `apt` не резолвит DNS
**Симптом:** `Could not resolve 'deb.debian.org'` / `Temporary failure resolving`.
**Причина:** 1) `_apt`-пользователь в chroot не получает ответ от connman-резолвера;

2) у планшета нет IPv6, а `deb.debian.org` отдаёт AAAA.
**Решение:** `APT::Sandbox::User "root";` + `Acquire::ForceIPv4 "true";` +
`nameserver 8.8.8.8` внутри chroot.

## B009. Режим «recovery» в boot-меню LK не грузит наш образ
**Причина:** пункт «Recovery Mode» грузит **boot-раздел** с флагом `boot-recovery`,
а не раздел `recovery`. Наша система в этом режиме висит на логотипе.
**Решение:** не использовать; переключать режимы скриптом `boot-mode` (образы в `/boot-modes`).

## B010. Нельзя снять скриншот
**Причина:** `/dev/fb0` → I/O error (framebuffer занят hwcomposer);
`grim/scrot/wayshot/screencapture` отсутствуют.
**Решение:** пока только визуальная проверка; в планах — клиент `lipstick_recorder_manager`.

## B011. Тапы не доходят до приложения
**Причина:** `wl_seat` отдаёт touch, но lipstick **не эмулирует мышь**, а GLFW 3.3
не поддерживает `wl_touch` вообще.
**Решение:** патч `wl_touch → mouse` (см. `doc/09-TOUCH-AND-KEYBOARD.md`).

## B012. Координаты тапа не совпадают с тем, что видит Fyne
**Симптом:** тап в пикселе (385,534) приходит в Fyne как (162,5.6) при `FYNE_SCALE=2.5`.
**Причина:** не согласован масштаб между координатами поверхности и логическими точками Fyne.
**Решение (TODO):** делить координаты на scale в touch-обработчике либо задать content scale
через GLFW; проверить с `FYNE_SCALE=1`.

## B013. Нет системной экранной клавиатуры для Fyne
**Причина:** в глобалах lipstick нет `zwp_text_input_manager*`/`input_method`.
**Решение:** собственная экранная клавиатура на canvas (EN/RU + модификаторы).

## B014. preloader зависает и не сбрасывается
**Причина:** отправлен `0x70 SEND_PARTITION_DATA` и не дослан пакет; watchdog выключен.
**Решение:** только сброс питания (отключить USB, Power 40–60 с). Не обрывать пакеты.

## B015. mtkclient не видит устройство / «Sync error»
**Причина:** окно preloader ~2.5 с; CDC-ACM; mtkclient не успевает и гасит watchdog.
**Решение:** pty-мост (`scripts/mtk_bridge7.py`) + `mtkrun.sh` + `--skipwdt`;
запись DA чанками 4 КБ, ACK до 5 с.

## B016. `usermod -l` не переименовывает пользователя
**Симптом:** `user defaultuser is currently used by process N`.
**Решение:** остановить сессию (`systemctl stop user@100000.service`), затем аккуратно
править `/etc/passwd|shadow|group|gshadow|subuid|subgid` (uid не меняется), `mv` домашнего
каталога. Бэкап обязателен.

## B017. Свой developer-сертификат не принимается `.ima` keyring
**Симптом:** `Could not load certificate (….) to the .ima keyring`; файлы с нашей подписью
не запускаются при `ima_appraise=enforce`.
**Причина:** ядро разрешает добавлять в `.ima` только ключи, подписанные доверенным (OMP).
**Решение (TODO):** проверить hash-аппрайз (`security.ima` = ima-ng хеш) при выключенном EVM;
иначе — developer-сертификат OMP / `sdk-deploy-rpm`.

## B018. `rpm -i` своего пакета: «does not have developer signature»
**Решение:** `rpm -i --define '__transaction_validation %{nil}'` (работает при `ima_appraise=off`)
либо подпись `rpmsign-external` с CA, добавленным в `/etc/keys/packages/ca.pem`.

## B019. Каталог `~/aurora` исчезал в окружении агента
**Симптом:** «Working directory does not exist».
**Решение:** пересоздать каталог (или сделать симлинк на рабочий), продолжить.

## B020. `SIGSEGV PC=0x0` в `glfwInit()` (Fyne 2.8 / GLFW v3.4)
**Причина:** GLFW v3.4 использует `wl_proxy_marshal_flags` (libwayland ≥1.20),
в Aurora libwayland 1.19 — символа нет, GLFW вызывает NULL.
**Решение:** перегенерировать Wayland-протоколы в модуле сканером 1.19
(см. `doc/13-GLFW-V34-AND-WAYLAND119.md` §13.2).

## B021. `WL_OUTPUT_NAME_SINCE_VERSION` не описан
**Причина:** событие `wl_output.name` появилось в core-протоколе 1.21, а системный
`wayland.xml` — 1.19.
**Решение:** генерировать core-протокол из `wayland.xml` 1.22 (`doc/13` §13.3).

## B022. Патч GLFW v3.3 не применяется к v3.4
**Симптом:** 15 из 20 хунков FAILED.
**Причина:** Fyne 2.8 использует `go-gl/glfw/v3.4`; другие имена функций, `window->title`,
libdecor-ветка.
**Решение:** `patches/patch_glfw34.py` (см. `doc/13` §13.1).
