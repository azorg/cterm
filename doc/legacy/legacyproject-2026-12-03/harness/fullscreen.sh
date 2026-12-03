#!/usr/bin/env bash
# cterm/harness/fullscreen.sh — e2e: F11 (полный экран) сохраняет признак
# fullscreen отдельно и НЕ меняет размер/позицию окна (баг 0057).
#
# Сценарий (Xvfb + xfwm4 + xdotool):
#   1. окно стартует 80x25, его двигают в (300,200);
#   2. F11 -> окно размером экрана; F11 -> прежний размер и позиция;
#   3. F11, затем выход из сеанса (exit) -> в window.yaml:
#      fullscreen: true, width: 80, height: 25, x: 300, y: 200;
#   4. перезапуск -> окно открывается полным экраном, F11 -> 80x25
#      в (300,200); после закрытия fullscreen отсутствует (false).
#
# Использование: cterm/harness/fullscreen.sh
# Код возврата: 0 — поведение верное, 1 — дефект; без инструментов — skip.
set -uo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "$here/../.." && pwd)"
bin="${CTERM_BIN:-$root/bin/cterm}"

for tool in Xvfb xdotool xwininfo xdpyinfo; do
	command -v "$tool" >/dev/null 2>&1 || {
		echo "skip: missing $tool"
		exit 0
	}
done
[ -x "$bin" ] || {
	echo "skip: $bin not found (build with make cterm)"
	exit 0
}

# Полный экран ставит оконный менеджер: без него _NET_WM_STATE не работает.
use_wm=1
command -v xfwm4 >/dev/null 2>&1 || {
	echo "skip: xfwm4 not found (fullscreen requires a WM)"
	exit 0
}
pgrep -x xfwm4 >/dev/null 2>&1 && use_wm=0

tmp="$(mktemp -d)"
log="$tmp/cterm.log"
rc=0
wm_pid=""

cleanup() {
	[ -n "${pid:-}" ] && kill -- -"$pid" 2>/dev/null
	[ -n "${pid:-}" ] && kill "$pid" 2>/dev/null
	[ -n "${wm_pid:-}" ] && kill "$wm_pid" 2>/dev/null
	[ -n "${xvfb_pid:-}" ] && kill "$xvfb_pid" 2>/dev/null
	rm -rf "$tmp"
}
trap cleanup EXIT

for d in $(seq 90 110); do
	Xvfb ":$d" -screen 0 1600x1000x24 >"$tmp/xvfb.log" 2>&1 &
	xvfb_pid=$!
	sleep 0.4
	if xdpyinfo -display ":$d" >/dev/null 2>&1; then
		DISPLAY=":$d"
		export DISPLAY
		break
	fi
	kill "$xvfb_pid" 2>/dev/null
	xvfb_pid=""
done
[ -n "${xvfb_pid:-}" ] || {
	echo "FAIL: failed to start Xvfb"
	exit 1
}
if [ "$use_wm" = 1 ]; then
	# Свой WM запоминаем PID и снимаем только его: pkill -x xfwm4 убил бы
	# WM на других дисплеях (рабочий стол пользователя).
	xfwm4 >"$tmp/wm.log" 2>&1 &
	wm_pid=$!
	sleep 0.6
fi

mkdir -p "$tmp/cfg/cterm" "$tmp/state"
printf 'tabs:\n  confirm-close: false\n' >"$tmp/cfg/cterm/cterm.yaml"
state="$tmp/state/cterm/window.yaml"

start_app() { # start_app <журнал>
	XDG_CONFIG_HOME="$tmp/cfg" XDG_STATE_HOME="$tmp/state" \
		setsid "$bin" -g 80x25 -log-level debug >"$1" 2>&1 &
	pid=$!
	for _ in $(seq 1 120); do
		main="$(xdotool search --pid "$pid" 2>/dev/null | head -1)"
		[ -n "$main" ] && { sleep 1; return 0; }
		sleep 0.1
	done
	echo "FAIL: window did not appear (see $1)"
	return 1
}

# geom — фактическая геометрия окна: "ШxВ".
geom() {
	xwininfo -id "$main" 2>/dev/null | awk \
		'/Width:/{w=$2} /Height:/{h=$2} END{if (w) print w"x"h}'
}

# pos — позиция окна: "X,Y".
pos() {
	xwininfo -id "$main" 2>/dev/null | awk \
		'/Absolute upper-left X:/{x=$4}
		 /Absolute upper-left Y:/{y=$4} END{if (x != "") print x","y}'
}

# same — сравнение геометрии с допуском 2 px.
same() {
	[ "$1" = "$2" ] || {
		awk -v a="$1" -v b="$2" 'BEGIN{
			split(a, x, "x"); split(b, y, "x");
			exit !(x[1]-y[1] <= 2 && y[1]-x[1] <= 2 &&
			       x[2]-y[2] <= 2 && y[2]-x[2] <= 2)}' && return 0
		return 1
	}
}

# exit_session завершает программу в терминале (сохранение состояния).
exit_session() {
	xdotool type --window "$main" exit
	xdotool key --window "$main" Return
	for _ in $(seq 1 100); do
		kill -0 "$pid" 2>/dev/null || return 0
		sleep 0.1
	done
	return 1
}

echo "== e2e: F11 and window geometry"
start_app "$log" || exit 1
xdotool windowmove "$main" 300 200 2>/dev/null
sleep 1.2
before="$(geom)"
before_pos="$(pos)"
echo "  start: $before @$before_pos"

xdotool key --window "$main" F11
sleep 1.5
full="$(geom)"
echo "  F11: $full"
same "$full" "$before" && {
	echo "FAIL: F11 did not maximize the window"
	rc=1
}

xdotool key --window "$main" F11
sleep 2
back="$(geom)"
echo "  F11 back: $back (expected $before)"
same "$back" "$before" || {
	echo "FAIL: window size did not return to the previous value"
	rc=1
}
back_pos="$(pos)"
[ "$back_pos" = "$before_pos" ] || {
	echo "FAIL: window position did not return ($before_pos -> $back_pos)"
	rc=1
}

# Закрытие В ПОЛНОМ ЭКРАНЕ: в состоянии - fullscreen отдельно, а размер и
# позиция - значения ДО разворота.
xdotool key --window "$main" F11
sleep 1.5
exit_session || {
	echo "FAIL: application did not exit"
	rc=1
}
if [ -f "$state" ]; then
	echo "  window.yaml:"
	sed 's/^/    /' "$state"
	grep -q 'fullscreen: true' "$state" || {
		echo "FAIL: fullscreen flag was not saved separately"
		rc=1
	}
	grep -q 'width: 80' "$state" && grep -q 'height: 25' "$state" || {
		echo "FAIL: screen size was saved instead of the pre-F11 size"
		rc=1
	}
else
	echo "FAIL: state file was not created ($state)"
	rc=1
fi

# Перезапуск: окно открывается полным экраном и по F11 возвращает
# сохранённую геометрию обычного окна.
start_app "$log.2" || exit 1
restored="$(geom)"
echo "  restart: $restored (expected fullscreen)"
same "$restored" "$before" && {
	echo "FAIL: window did not restore fullscreen from state"
	rc=1
}
xdotool key --window "$main" F11
sleep 2
after="$(geom)"
echo "  F11 after restart: $after (expected $before)"
same "$after" "$before" || {
	echo "FAIL: pre-F11 geometry was not restored from state"
	rc=1
}
exit_session || true
if [ -f "$state" ] && grep -q 'fullscreen: true' "$state"; then
	echo "FAIL: after leaving fullscreen the flag remained true"
	rc=1
fi

if [ "$rc" -eq 0 ]; then
	echo "OK: F11 preserves the fullscreen flag and pre-maximize geometry"
fi
exit "$rc"

# EOF: "fullscreen.sh"
