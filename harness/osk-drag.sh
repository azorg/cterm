#!/usr/bin/env bash
# harness/osk-drag.sh — e2e: ручка высоты экранной клавиатуры и
# старт клавиатуры в --mobile (баги 0192/0193).
#
# Сценарий 1 (баг 0192): `--reset`, затем запуск с `--osk` (клавиатура в
#   АВТО-режиме, key-scale=0). Ручку высоты тянем мышью ВНИЗ на 40 px:
#   key-scale в osk.json обязан уменьшиться ПЛАВНО (≈ авто - 40/высота
#   панели), а не скачком в минимум 0.2. До исправления первое же движение
#   отдавало в SetKeyScale отрицательное значение (startSc=0 вместо
#   действующего масштаба авто-режима) — клавиатура схлопывалась.
# Сценарий 2 (баг 0193): `--reset`, затем запуск `--mobile` (файла
#   osk.json нет). Канва на старте отдаёт вырожденный размер (1 px),
#   «половина окна» получалась 0.5 px, и clamp сжимал клавиатуру в минимум
#   0.2 — пользователь видел «самый сжатый по вертикали» вид. После
#   исправления стартует мобильное умолчание (0.85, с поправкой на
#   половину окна), т.е. в журнале "osk shown ... scale=" заметно > 0.2.
#
# Сценарии независимы (каждый начинает с `--reset`), оба на одном Xvfb.
# Использование: harness/osk-drag.sh
# Код возврата: 0 — оба сценария прошли, 1 — дефект; без инструментов — skip.
set -uo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "$here/.." && pwd)"
bin="${CTERM_BIN:-$root/bin/cterm}"

for tool in Xvfb xdotool xwininfo import convert; do
	command -v "$tool" >/dev/null 2>&1 || {
		echo "skip: нет $tool"
		exit 0
	}
done
[ -x "$bin" ] || {
	echo "skip: нет $bin (соберите make cterm)"
	exit 0
}

tmp="$(mktemp -d)"
artifacts="$(mktemp -d "${TMPDIR:-/tmp}/cterm-osk-artifacts.XXXXXX")"
export XDG_CONFIG_HOME="$tmp/cfg" XDG_STATE_HOME="$tmp/state"
export LANG=ru_RU.UTF-8
mkdir -p "$tmp/cfg/cterm" "$tmp/state/cterm"
rc=0
xvfb_pid=""

cleanup() {
	[ -n "${pid:-}" ] && kill -- -"$pid" 2>/dev/null
	[ -n "${pid:-}" ] && kill "$pid" 2>/dev/null
	[ -n "$xvfb_pid" ] && kill "$xvfb_pid" 2>/dev/null
	if [ "${rc:-1}" = 0 ]; then
		rm -rf -- "$artifacts"
	else
		echo "  артефакты: $artifacts" >&2
	fi
	rm -rf -- "$tmp"
}
trap cleanup EXIT INT TERM

for d in $(seq 80 100); do
	if DISPLAY=":$d" xdpyinfo >/dev/null 2>&1; then
		continue # дисплей уже занят (чей-то Xvfb) - не трогаем
	fi
	Xvfb ":$d" -screen 0 1200x800x24 >"$tmp/xvfb.log" 2>&1 &
	xvfb_pid=$!
	sleep 0.4
	if DISPLAY=":$d" xdotool getdisplaygeometry >/dev/null 2>&1; then
		export DISPLAY=":$d"
		break
	fi
	kill "$xvfb_pid" 2>/dev/null
	xvfb_pid=""
done
[ -n "$xvfb_pid" ] || {
	echo "FAIL: не удалось запустить Xvfb"
	exit 1
}

# strip_ansi — журнал cterm пишет с цветами.
strip_ansi() { sed -r 's/\x1b\[[0-9;]*m//g'; }

# start_cterm <журнал> [флаги...] — `--reset`, затем запуск. Результат —
# глобальные win_id и pid (подстановкой функцию не звать: она в subshell).
start_cterm() {
	local log="$1"
	shift
	"$bin" --reset >/dev/null 2>&1
	setsid "$bin" "$@" --position 10,10 -log-level debug >"$log" 2>&1 &
	pid=$!
	win_id=""
	for _ in $(seq 1 120); do
		win_id="$(xdotool search --pid "$pid" 2>/dev/null | head -1)"
		[ -n "$win_id" ] && break
		sleep 0.1
	done
	[ -n "$win_id" ] || return 1
	sleep 2
	return 0
}

stop_cterm() {
	kill -- -"$pid" 2>/dev/null
	kill "$pid" 2>/dev/null
	sleep 0.5
	kill -9 -- -"$pid" 2>/dev/null
	pid=""
}

geom() { # geom <id окна> -> "X Y W H"
	xwininfo -id "$1" 2>/dev/null | awk \
		'/Absolute upper-left X:/{x=$4}
		 /Absolute upper-left Y:/{y=$4}
		 /Width:/{w=$2} /Height:/{h=$2}
		 END{if (w) print x, y, w, h}'
}

# osk_h <журнал> — высота оболочки клавиатуры из "osk shown h=NNN".
osk_h() {
	strip_ansi <"$1" | grep 'osk shown' | tail -1 |
		sed -n 's/.*h=\([0-9.]*\).*/\1/p'
}

# osk_scale <журнал> — key-scale из "osk shown ... scale=NNN".
osk_scale() {
	strip_ansi <"$1" | grep 'osk shown' | tail -1 |
		sed -n 's/.*scale=\([0-9.]*\).*/\1/p'
}

echo "== 1. ручка высоты OSK: уменьшение мышью (баг 0192)"
log="$tmp/drag.log"
start_cterm "$log" --osk || {
	echo "FAIL: окно не появилось (см. $log)"
	exit 1
}
read -r X Y W H <<<"$(geom "$win_id")"
sh="$(osk_h "$log")"
[ -n "$sh" ] || {
	echo "FAIL: в журнале нет 'osk shown h=...'"
	rc=1
}
echo "  окно ${W}x${H}, клавиатура ${sh:-?} px"
import -window root "$tmp/before.png"
hx=$((X + W / 2))
hy=$((Y + H - ${sh%.*} + 2))
xdotool mousemove "$hx" "$hy" sleep 0.3 mousedown 1 sleep 0.2
for i in $(seq 1 8); do xdotool mousemove "$hx" $((hy + i * 5)); sleep 0.05; done
sleep 0.3
xdotool mouseup 1
sleep 1
import -window root "$tmp/after.png"
stop_cterm

scale="$(sed -n 's/.*"key-scale":\([0-9.]*\).*/\1/p' "$tmp/state/cterm/osk.json" 2>/dev/null)"
echo "  key-scale после протяжки вниз на 40 px: ${scale:-нет}"
# Авто-режим на десктопе ≈ 0.77; 40 px — примерно 0.11 масштаба. Ждём
# заметное, но НЕ предельное уменьшение.
awk -v s="${scale:-0}" 'BEGIN{exit !(s > 0.4 && s < 0.75)}' || {
	echo "FAIL: ручка не уменьшила высоту плавно (ждали 0.4..0.75," \
		"получили ${scale:-нет}; минимум 0.2 — это баг 0192)"
	cp "$tmp/before.png" "$artifacts/cterm-osk-drag-before.png" 2>/dev/null
	cp "$tmp/after.png" "$artifacts/cterm-osk-drag-after.png" 2>/dev/null
	rc=1
}

echo "== 2. старт в --mobile после --reset (баг 0193)"
log="$tmp/mobile.log"
start_cterm "$log" --mobile || {
	echo "FAIL: окно не появилось (см. $log)"
	exit 1
}
sc="$(osk_scale "$log")"
read -r X Y W H <<<"$(geom "$win_id")"
echo "  окно ${W}x${H}, 'osk shown scale=${sc:-?}'"
read -r mean std <<<"$(import -window root png:- |
	convert - -crop "${W}x150+${X}+$((Y + H - 150))" +repage \
		-colorspace gray -format '%[fx:mean] %[fx:standard_deviation]' info:)"
echo "  нижняя полоса: mean=$mean std=$std"
stop_cterm
awk -v s="${sc:-0}" 'BEGIN{exit !(s > 0.5)}' || {
	echo "FAIL: клавиатура стартует сжатой (scale=${sc:-нет}; минимум 0.2 —" \
		"это баг 0193), ждали мобильное умолчание 0.85"
	rc=1
}
awk -v m="$mean" -v s="$std" 'BEGIN{exit !(m > 0.10 && s > 0.04)}' || {
	echo "FAIL: клавиатура не видна в нижней полосе (mean=$mean std=$std)"
	rc=1
}

[ "$rc" = 0 ] && echo "OK: ручка уменьшает высоту плавно, --mobile стартует с обычной клавиатурой"
exit "$rc"

