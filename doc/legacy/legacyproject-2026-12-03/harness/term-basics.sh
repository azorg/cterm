#!/usr/bin/env bash
# cterm/harness/term-basics.sh — базовые сценарии ЭМУЛЯТОРА терминала
# (регресс бага 0164): очистка экрана и выход из полноэкранной программы
# не должны оставлять старое содержимое в кадре.
#
# Проверка не по журналу, а по СНИМКУ ОКНА: нижняя половина экрана после
# очистки/выхода обязана быть фоном (мало уникальных цветов). Именно так
# проявлялся дефект: vt.VisibleCells при переиспользовании срезов не
# очищал пустые строки, и после `mc` + F10 (или Ctrl+L) на экране
# оставались панели/строки.
#
# Сценарии:
#   1. clear: `seq 1 40`, затем Ctrl+L (bash clear-screen) — низ экрана
#      становится фоном;
#   2. mc: `mc`, затем F10 — низ экрана становится фоном (панелей нет).
#
# Использование: cterm/harness/term-basics.sh
# Переменные: CTERM_BIN (по умолчанию ../bin/cterm), CORRIDOR_DIR (снимки).
# Код возврата: 0 — все сценарии прошли, 1 — есть падение.
set -uo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "$here/../.." && pwd)"
bin="${CTERM_BIN:-$root/bin/cterm}"
shots="${CORRIDOR_DIR:-$(mktemp -d)}"
mkdir -p "$shots"

for tool in Xvfb xdotool xwd convert; do
	command -v "$tool" >/dev/null 2>&1 || {
		echo "skip: missing $tool"
		exit 0
	}
done
[ -x "$bin" ] || {
	echo "skip: $bin not found (build with make cterm)"
	exit 0
}

rc=0
tmp="$(mktemp -d)"
xvfb_pid=""
cterm_pid=""
cleanup() {
	[ -n "$cterm_pid" ] && kill -- -"$cterm_pid" 2>/dev/null
	[ -n "$cterm_pid" ] && kill "$cterm_pid" 2>/dev/null
	[ -n "$xvfb_pid" ] && kill "$xvfb_pid" 2>/dev/null
	# Чужой оконный менеджер НЕ трогаем (этот скрипт свой не запускает).
	cterm_pid=""
	xvfb_pid=""
}
trap 'cleanup; exit 1' INT TERM

# start_xvfb поднимает X-сервер на свободном дисплее.
start_xvfb() {
	local d
	for d in $(seq 60 100); do
		Xvfb ":$d" -screen 0 1200x800x24 >"$tmp/xvfb.log" 2>&1 &
		xvfb_pid=$!
		sleep 0.4
		if xdpyinfo -display ":$d" >/dev/null 2>&1; then
			DISPLAY=":$d"
			export DISPLAY
			return 0
		fi
		kill "$xvfb_pid" 2>/dev/null
		xvfb_pid=""
	done
	return 1
}

# start_app запускает cterm с интерактивной оболочкой и ждёт окно.
start_app() {
	local win=""
	setsid env XDG_CONFIG_HOME="$tmp/cfg-$1" XDG_STATE_HOME="$tmp/state-$1" \
		"$bin" -g 100x30 -e bash --norc -i \
		>"$tmp/log-$1" 2>&1 &
	cterm_pid=$!
	for _ in $(seq 1 150); do
		win="$(xdotool search --pid "$cterm_pid" 2>/dev/null | head -1)"
		[ -n "$win" ] && break
		sleep 0.1
	done
	[ -n "$win" ] || return 1
	xdotool windowactivate --sync "$win" 2>/dev/null
	sleep 2
	echo "$win"
}

# shot делает снимок окна.
shot() { # shot <win> <name>
	xwd -id "$1" -silent >"$tmp/$2.xwd" 2>/dev/null &&
		convert "$tmp/$2.xwd" "$shots/$2.png" 2>/dev/null
}

# region_colors — число уникальных цветов в прямоугольнике снимка.
region_colors() { # region_colors <img> <x> <y> <w> <h>
	convert "$1" -crop "$4x$5+$2+$3" +repage -format '%k' info: 2>/dev/null
}

# check_bottom_bg — низ экрана после действия должен быть фоном.
check_bottom_bg() { # check_bottom_bg <name> <win> <before-png> <after-png>
	local name="$1" win="$2" before="$3" after="$4"
	local w h x y cw ch beforeC afterC
	w="$(identify -format '%w' "$after" 2>/dev/null)"
	h="$(identify -format '%h' "$after" 2>/dev/null)"
	[ -n "$w" ] && [ -n "$h" ] || {
		echo "FAIL $name: screenshot cannot be read"
		return 1
	}
	# Левые колонки: там текст (seq/mc), середина экрана может быть пуста.
	x=0
	y=$((h / 2))
	cw=$((w / 3))
	ch=$((h / 2 - 4))
	beforeC="$(region_colors "$before" "$x" "$y" "$cw" "$ch")"
	afterC="$(region_colors "$after" "$x" "$y" "$cw" "$ch")"
	if [ -z "$beforeC" ] || [ -z "$afterC" ]; then
		echo "FAIL $name: failed to count colors"
		return 1
	fi
	if [ "$beforeC" -le 8 ]; then
		echo "FAIL $name: scenario drew nothing (colors $beforeC)"
		return 1
	fi
	# После очистки/выхода в нижней половине остаётся только фон
	# (допускаем курсор/полосу прокрутки: несколько цветов).
	if [ "$afterC" -gt 8 ]; then
		echo "FAIL $name: screen bottom was not cleared (colors $afterC, before: $beforeC), screenshots: $shots/$name-before.png $shots/$name-after.png"
		return 1
	fi
	echo "OK   $name (bottom colors: $beforeC -> $afterC)"
	return 0
}

# case_clear — Ctrl+L очищает экран.
case_clear() {
	start_xvfb || {
		echo "FAIL clear: no Xvfb"
		return 1
	}
	local win
	win="$(start_app clear)" || {
		echo "FAIL clear: window did not appear"
		cleanup
		return 1
	}
	# Долгий вывод: экран заполнен текстом.
	xdotool type --clearmodifiers "seq 1 40"
	xdotool key Return
	sleep 1.5
	shot "$win" "clear-before"
	xdotool key --clearmodifiers ctrl+l
	sleep 1.5
	shot "$win" "clear-after"
	check_bottom_bg "clear" "$win" "$shots/clear-before.png" "$shots/clear-after.png"
	local rc=$?
	cleanup
	return "$rc"
}

# case_mc — выход из mc (F10) не оставляет панелей.
case_mc() {
	start_xvfb || {
		echo "FAIL mc: no Xvfb"
		return 1
	}
	local win
	win="$(start_app mc)" || {
		echo "FAIL mc: window did not appear"
		cleanup
		return 1
	}
	xdotool type --clearmodifiers "mc"
	xdotool key Return
	sleep 3
	shot "$win" "mc-before"
	xdotool key --clearmodifiers F10
	sleep 2
	shot "$win" "mc-after"
	check_bottom_bg "mc" "$win" "$shots/mc-before.png" "$shots/mc-after.png"
	local rc=$?
	cleanup
	return "$rc"
}

echo "== basic emulator scenarios (screenshots: $shots)"
case_clear || rc=1
case_mc || rc=1
if [ "$rc" = "0" ]; then
	echo "OK: screen clear and mc exit leave no artifacts"
else
	echo "FAIL: artifacts found (see screenshots in $shots)"
fi
exit "$rc"

# EOF: "term-basics.sh"
