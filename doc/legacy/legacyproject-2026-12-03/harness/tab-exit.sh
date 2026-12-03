#!/usr/bin/env bash
# cterm/harness/tab-exit.sh — e2e: завершение процесса в ОДНОЙ вкладке
# закрывает только её, а не приложение (баг 0064).
#
# Сценарий (Xvfb + xdotool):
#   1. две вкладки, вернуться в ПЕРВУЮ, набрать exit;
#   2. приложение живо, окно на месте, осталась одна вкладка (1 сеанс);
#   3. exit в последней вкладке - приложение завершилось, window.yaml
#      записан (состояние сохранено при OnEmpty).
#
# Использование: cterm/harness/tab-exit.sh
# Код возврата: 0 — верно, 1 — дефект; без инструментов — skip.
set -uo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "$here/../.." && pwd)"
bin="${CTERM_BIN:-$root/bin/cterm}"

for tool in Xvfb xdotool xwininfo xdpyinfo pgrep; do
	command -v "$tool" >/dev/null 2>&1 || {
		echo "skip: missing $tool"
		exit 0
	}
done
[ -x "$bin" ] || {
	echo "skip: $bin not found (build with make cterm)"
	exit 0
}

tmp="$(mktemp -d)"
rc=0
cleanup() {
	[ -n "${pid:-}" ] && kill -- -"$pid" 2>/dev/null
	[ -n "${pid:-}" ] && kill "$pid" 2>/dev/null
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

mkdir -p "$tmp/cfg/cterm"
printf 'tabs:\n  confirm-close: false\n' >"$tmp/cfg/cterm/cterm.yaml"
XDG_CONFIG_HOME="$tmp/cfg" XDG_STATE_HOME="$tmp/state" \
	setsid "$bin" -g 80x25 -log-level debug -e bash --norc -i \
	>"$tmp/log" 2>&1 &
pid=$!
main=""
for _ in $(seq 1 120); do
	main="$(xdotool search --pid "$pid" 2>/dev/null | head -1)"
	[ -n "$main" ] && break
	sleep 0.1
done
[ -n "$main" ] || {
	echo "FAIL: window did not appear (see $tmp/log)"
	exit 1
}
sleep 1.2
xdotool windowactivate --sync "$main" 2>/dev/null
sleep 0.4

key() { xdotool key --clearmodifiers "$1" 2>/dev/null; sleep 0.6; }
children() { pgrep -P "$pid" 2>/dev/null | wc -l; }

echo "== e2e: process exit in the first tab"
key "ctrl+shift+t"
[ "$(children)" -ge 2 ] || {
	echo "FAIL: second tab was not created"
	rc=1
}
key "ctrl+Page_Up" # первая вкладка
xdotool type --clearmodifiers 'exit'
xdotool key --clearmodifiers Return
sleep 2

if ! kill -0 "$pid" 2>/dev/null; then
	echo "FAIL: application exited after exit in the FIRST tab"
	rc=1
else
	[ -n "$(xwininfo -id "$main" 2>/dev/null | awk '/Width:/{print $2}')" ] || {
		echo "FAIL: window disappeared after exit in the first tab"
		rc=1
	}
	[ "$(children)" -eq 1 ] || {
		echo "FAIL: $(children) sessions remained after exit in the first tab"
		rc=1
	}
fi

# Выход из последней вкладки: приложение завершается, состояние записано.
xdotool type --clearmodifiers 'exit'
xdotool key --clearmodifiers Return
for _ in $(seq 1 60); do
	kill -0 "$pid" 2>/dev/null || break
	sleep 0.1
done
if kill -0 "$pid" 2>/dev/null; then
	echo "FAIL: application did not exit after the last tab closed"
	rc=1
fi
[ -f "$tmp/state/cterm/window.yaml" ] || {
	echo "FAIL: state was not saved when the last tab closed"
	rc=1
}

if [ "$rc" -eq 0 ]; then
	echo "OK: exit in the first tab closes only that tab"
fi
exit "$rc"

# EOF: "tab-exit.sh"
