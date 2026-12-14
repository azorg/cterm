# Aurora: индекс документации (cterm/aurora)

Каталог `aurora/` — стенд и знания по сборке **Go + Fyne** приложений на Aurora OS.
Здесь же собирается `cterm` (cterm) под Aurora.

```
aurora/
├── doc/                     ← документация (этот индекс)
├── scripts/                 ← сборка/запуск, chroot, прошивка, boot-mode
├── patches/                 ← патчи GLFW (unified diff + скрипты), утилиты Wayland
├── artifacts/               ← готовый пропатченный Go-модуль go-gl/glfw
├── build/                   ← рабочая директория сборки (артефакты, логи)
├── env.sh                   ← общие переменные окружения
├── build.sh                 ← сборка приложения (Go+Fyne)
└── Makefile                 ← удобные цели
```

## Документы

| # | Файл | О чём |
|---|---|---|
| — | [FYNE-ON-AURORA.md](FYNE-ON-AURORA.md) | **мастер-документ**: всё про Fyne на Aurora (с чего началось) |
| 00 | 00-INDEX.md | этот индекс |
| 01 | [01-ARCHITECTURE.md](01-ARCHITECTURE.md) | архитектура решения, отвергнутые варианты |
| 02 | [02-GLFW-PATCH.md](02-GLFW-PATCH.md) | патч GLFW (`wl_shell`, `wl_touch`) + ловушка cgo-кэша |
| 03 | [03-TOOLCHAIN.md](03-TOOLCHAIN.md) | установка тулчейна (Go, Mesa, заголовки, pkg-config) |
| 04 | [04-BUILD-RUN.md](04-BUILD-RUN.md) | сборка/запуск, теги, переменные окружения |
| 05 | [05-TROUBLESHOOTING.md](05-TROUBLESHOOTING.md) | симптомы и диагностика |
| 06 | [06-PACKAGING.md](06-PACKAGING.md) | RPM `aurora-fyne-runtime`, установка |
| 07 | [07-ROADMAP.md](07-ROADMAP.md) | trayIcon, GPU, план по фичам |
| 08 | [08-DEVICE-FACTS.md](08-DEVICE-FACTS.md) | факты об устройстве: разделы, cmdline, репозитории |
| 09 | [09-TOUCH-AND-KEYBOARD.md](09-TOUCH-AND-KEYBOARD.md) | тач/жесты/клавиатура: замеры |
| 10 | [10-ROOT-AND-IMA.md](10-ROOT-AND-IMA.md) | root, отключение проверки подписи, boot-mode, восстановление |
| 11 | [11-DEBIAN-CHROOT.md](11-DEBIAN-CHROOT.md) | Debian chroot: apt, утилиты |
| 12 | [12-AUDIO.md](12-AUDIO.md) | звук: PulseAudio/Qt → C/C++ → Go |
| 13 | [13-GLFW-V34-AND-WAYLAND119.md](13-GLFW-V34-AND-WAYLAND119.md) | **GLFW v3.4 + libwayland 1.19**: патч, перегенерация протоколов, сборка cterm |
| 14 | [14-HARDWARE-ACCELERATION.md](14-HARDWARE-ACCELERATION.md) | аппаратное ускорение: Mali-T720, libhybris, замеры, адаптер |

## Материалы (ai/)

| Файл | Содержание |
|---|---|
| [ai/bugs/README.md](ai/bugs/README.md) | каталог известных проблем: симптом → причина → решение |
| [ai/audit/audit-checklist.md](ai/audit/audit-checklist.md) | чек-лист аудита **нового** устройства (можно ли здесь разрабатывать) |
| [ai/plans/roadmap.md](ai/plans/roadmap.md) | план работ (P0…P7) |
| [ai/notes/experiment-log.md](ai/notes/experiment-log.md) | журнал экспериментов с выводами |

## Обозначения

* `<home>` — корень `/home` на стенде (внутренние имена не публикуются).
* `192.0.2.x` — адрес планшета из документационного диапазона RFC 5737.

## Быстрый старт (на планшете)

```bash
cd <home>/work/cterm/aurora   # или скопировать каталог на устройство
. ./env.sh                 # переменные (пути, теги, CGO)
./build.sh                 # собрать cterm (нужен Go >= 1.27.4 и патченный GLFW)
./scripts/boot-mode status # режим проверки подписи
debian-chroot              # Debian-окружение (nmap/mc/vim/tmux…)
```

## Главные правила (коротко)

1. **IMA**: свои бинарники работают только при `ima_appraise=off` (см. 10) — либо подпись (TODO).
2. **`/home` = noexec** → `mount -o remount,exec /home` (скрипты делают это сами).
3. **Патч GLFW** обязателен: в Aurora нет `xdg-shell` (только `wl_shell`).
4. **После правки `.c` в GLFW** — `go clean -cache` (иначе правки не попадут в бинарник).
5. **EGL**: системный libhybris/Mali работает при `EGL_PLATFORM=wayland` (аппаратно, см. 14);
   Mesa llvmpipe через `LD_LIBRARY_PATH` — резервный программный путь.

6. **Тач** приходит как `wl_touch` — нужен наш патч (`wl_touch → mouse`).
7. **Клавиатура** системная недоступна → своя экранная (EN/RU).
8. **Восстановление**: `scripts/mtkrun.sh w boot boot-stock-16m.img --skipwdt` (preloader/DA).
