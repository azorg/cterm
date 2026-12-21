#!/bin/sh
# Запуск cterm на Aurora OS: правильное окружение Wayland/EGL.
#
# Зачем: из меню ОС процесс запускается без EGL_PLATFORM=wayland, и
# libhybris выбирает Android-EGL -> eglCreateWindowSurface падает с
# assertion ANativeWindow (SIGABRT). Кроме того, LD_LIBRARY_PATH сессии
# может подменить libhybris/Mesa. Скрипт ставит нужное окружение (как
# aurora/scripts/run-cterm-hw.sh) и запускает cterm.
#
# Важно для диагностики (баг 0115, баг 0081): из меню ОС у приложения
# нет терминала, поэтому весь вывод и решение об откате пишутся в журнал
# $HOME/.local/state/cterm/launcher.log (или /tmp/cterm-launcher.log).
# Если GPU/EGL-путь падает при старте, скрипт ОДИН раз повторяет запуск с
# программным рендерингом (llvmpipe): «не запускается вовсе» превращается
# в «запускается медленнее».
#
# Переменные:
#   CTERM_BIN            - что запускать (по умолчанию /usr/bin/cterm);
#   CTERM_LAUNCHER_WAIT  - сколько секунд ждать успешного старта (3);
#   CTERM_LAUNCHER_LOG   - файл журнала (по умолчанию см. ниже);
#   CTERM_LAUNCHER_NO_FALLBACK=1 - не повторять запуск (отладка).
#
# Устанавливается пакетом как /usr/bin/cterm-launcher; .desktop вызывает его.

umask 077
BIN=${CTERM_BIN:-/usr/bin/cterm}
WAIT=${CTERM_LAUNCHER_WAIT:-3}
# Без аргументов — МОБИЛЬНОЕ представление на весь экран: это планшетный
# лаунчер (Aurora); иначе из меню/ярлыка открылось бы десктопное окно с
# отдельными окнами справки/настроек, которые на тачскрине не закрыть
# (ERRORS E-0033/E-0037). Явные аргументы не переопределяем.
if [ "$#" -eq 0 ]; then
	set -- --mobile --mobile-fullscreen
fi
case "$WAIT" in
''|*[!0-9]*) WAIT=3 ;;
esac

# --- журнал -----------------------------------------------------------------
LOG=${CTERM_LAUNCHER_LOG:-}
if [ -z "$LOG" ]; then
	if [ -n "${HOME:-}" ] && [ -d "$HOME" ]; then
		LOG="$HOME/.local/state/cterm/launcher.log"
	else
		STATE="${XDG_STATE_HOME:-/run/user/$(id -u)/state}"
		LOG="$STATE/cterm/launcher.log"
	fi
fi
LOG_DIR=${LOG%/*}
[ ! -L "$LOG_DIR" ] || LOG=/dev/null
if [ "$LOG" != /dev/null ]; then
    mkdir -p "$LOG_DIR" 2>/dev/null || true
fi
[ ! -L "$LOG" ] || LOG=/dev/null
if [ "$LOG" != /dev/null ]; then
    : >>"$LOG" 2>/dev/null || LOG=/dev/null
fi

log() {
    [ "$LOG" = /dev/null ] && return 0
    if [ -f "$LOG" ]; then
        sz=$(wc -c <"$LOG" 2>/dev/null || echo 0)
        if [ "${sz:-0}" -gt 1048576 ]; then
            : >"$LOG" 2>/dev/null || true
        fi
    fi
    msg=$(printf '%s' "$*" | tr -d '\000-\010\013\014\016-\037\177')
	printf '%s cterm-launcher: %s\n' "$(date '+%Y-%m-%d %H:%M:%S')" "$msg" \
		>>"$LOG" 2>/dev/null
}

# --- окружение --------------------------------------------------------------
# Wayland EGL (libhybris/Mali), без подмены библиотек из сессии.
export EGL_PLATFORM=wayland
unset LD_LIBRARY_PATH LIBGL_DRIVERS_PATH LIBGL_ALWAYS_SOFTWARE \
	MESA_LOADER_DRIVER_OVERRIDE GALLIUM_DRIVER

UID_=$(id -u 2>/dev/null || echo 100000)
export XDG_RUNTIME_DIR="${XDG_RUNTIME_DIR:-/run/user/$UID_}"
export WAYLAND_DISPLAY="${WAYLAND_DISPLAY:-/run/display/wayland-0}"
export DBUS_SESSION_BUS_ADDRESS="${DBUS_SESSION_BUS_ADDRESS:-unix:path=$XDG_RUNTIME_DIR/dbus/user_bus_socket}"

# xkbcommon: в Aurora нет каталога Compose — берём en_US таблицу, иначе
# «Failed to create XKB compose table» и мертвые клавиши не работают.
if [ -z "${XCOMPOSEFILE:-}" ]; then
	for f in /usr/share/X11/locale/en_US.UTF-8/Compose \
		/usr/share/X11/locale/ru_RU.UTF-8/Compose; do
		[ -r "$f" ] && { XCOMPOSEFILE=$f; export XCOMPOSEFILE; break; }
	done
fi
export LANG="${LANG:-ru_RU.UTF-8}"
export LC_ALL="${LC_ALL:-$LANG}"
# FYNE_SCALE - масштаб самого Fyne (плотность): на планшете 1.0; размер
# кегля/UI подбирает ПРИЛОЖЕНИЕ (U-57: 80 колонок в портрете), поэтому
# здесь масштаб не зашивается.
export FYNE_SCALE="${FYNE_SCALE:-1.0}"
# Планшетные клавиши (~квадрат при 10-11 в ряд), как в run-cterm-hw.sh:
# без этого мобильная клавиатура открывается десктопно-мелкой.
# Профиль NS220 (10", 1200x1920, ~236 dpi). ВАЖНО (U-59): в портрете
# высота клавиши считается от её ШИРИНЫ (11 клавиш на 1200 px) и
# множителя key-scale, поэтому FYNEOSK_ROW на высоту панели не влияет -
# «чуть ниже» задаётся приложением (mobileOSKKeyScale=0.85, если в
# osk.json нет сохранённого значения). Переменные оставлены для
# ландшафта/отладки.
export FYNEOSK_ROW="${FYNEOSK_ROW:-110}"
export FYNEOSK_TOP="${FYNEOSK_TOP:-110}"

log "start: bin=$BIN argc=$#"
log "env: WAYLAND_DISPLAY=$WAYLAND_DISPLAY XDG_RUNTIME_DIR=$XDG_RUNTIME_DIR EGL_PLATFORM=$EGL_PLATFORM LANG=$LANG FYNE_SCALE=$FYNE_SCALE XCOMPOSEFILE=${XCOMPOSEFILE:-}"

# --- запуск -----------------------------------------------------------------
# wait_start <pid> — ждёт окна успешного старта. Возвращает 0, если процесс
# жив через WAIT секунд (дальше ждём его штатного завершения), иначе
# дожидается и возвращает его код.
wait_start() {
	pid=$1
	i=0
	while [ "$i" -lt "$WAIT" ]; do
		kill -0 "$pid" 2>/dev/null || break
		i=$((i + 1))
		sleep 1
	done
	if kill -0 "$pid" 2>/dev/null; then
		return 0
	fi
	wait "$pid"
	return $?
}

# Сигналы системе/пользователю передаём ДОЧЕРНЕМУ процессу: launcher
# остаётся в переднем плане (нужно для журнала и отката), но убийство
# лаунчера не должно оставлять осиротевшее окно.
pid=""
trap '[ -n "$pid" ] && kill -TERM "$pid" 2>/dev/null' TERM INT HUP

"$BIN" "$@" >>"$LOG" 2>&1 &
pid=$!
wait_start "$pid"
rc=$?
# wait_start возвращает 0 и в случае «стартовало и живёт»: отличаем по
# kill -0. Иначе (процесс уже завершился) rc — его код возврата.
if [ "$rc" -eq 0 ] && kill -0 "$pid" 2>/dev/null; then
	# Стартовало: ждём штатного завершения и передаём код возврата.
	wait "$pid"
	arc=$?
	log "exit rc=$arc (normal)"
	exit "$arc"
fi
log "process exited rc=$rc within ${WAIT}s"
if [ "$rc" -eq 0 ]; then
	exit 0
fi
if [ "${CTERM_LAUNCHER_NO_FALLBACK:-0}" = "1" ]; then
	log "fallback disabled (CTERM_LAUNCHER_NO_FALLBACK=1)"
	exit "$rc"
fi

# Откат: программный рендеринг (llvmpipe) — тот же путь, что в
# run-cterm-hw.sh (CTERM_GPU=sw). Нужны Mesa/llvmpipe из <home>/opt (стенд)
# или системные; если их нет, запуск просто провалится с тем же кодом.
log "retry with software rendering (llvmpipe)"
export LIBGL_ALWAYS_SOFTWARE=1
export MESA_LOADER_DRIVER_OVERRIDE=swrast
export GALLIUM_DRIVER=llvmpipe
SYS_HOME=${AURORA_SYS_HOME:-/home}
for d in "$SYS_HOME/opt/mesa/usr/lib" /opt/aurora-fyne/mesa/usr/lib; do
	if [ -d "$d/dri" ] && [ ! -L "$d" ] && [ ! -L "$d/dri" ]; then
		perm=$(stat -c %a "$d" 2>/dev/null || echo 777)
		owner=$(stat -c %u "$d" 2>/dev/null || echo -1)
		if [ "$owner" = "0" ] && [ $((0$perm & 0022)) -eq 0 ]; then
			export LD_LIBRARY_PATH="$d"
			export LIBGL_DRIVERS_PATH="$d/dri"
			break
		fi
	fi
done
"$BIN" "$@" >>"$LOG" 2>&1
rc=$?
log "software path exit rc=$rc"
exit "$rc"
