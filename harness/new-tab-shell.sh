#!/usr/bin/env bash
# harness/new-tab-shell.sh — e2e: новый лист (Ctrl+Shift+T) запускает
# ОБОЛОЧКУ, а не повторяет команду первого листа (баг 0024).
#
# Сценарий (Xvfb + xdotool):
#   1. cterm запускается как `cterm -e sleep 300`: в окне первый лист -
#      команда, а не оболочка (так Автор запускал `cterm -e pi`);
#   2. Ctrl+Shift+T - новая вкладка;
#   3. прямой потомок cterm в новой вкладке - оболочка (bash/sh/...), а не
#      повторённая команда: до исправления там был `sleep 300`, у Автора -
#      вторая сессия pi.
#
# Свой X-сервер и только свои PID: чужие окна/WM не трогаются (AGENTS.md).
#
# Использование: harness/new-tab-shell.sh
# Код возврата: 0 — верно, 1 — дефект; без инструментов — skip.
set -uo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "$here/.." && pwd)"
bin="${CTERM_BIN:-$root/bin/cterm}"

for tool in Xvfb xdotool xdpyinfo pgrep mktemp; do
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
rc=0
cleanup() {
	[ -n "${pid:-}" ] && kill -- -"$pid" 2>/dev/null
	[ -n "${pid:-}" ] && kill "$pid" 2>/dev/null
	[ -n "${xvfb_pid:-}" ] && kill "$xvfb_pid" 2>/dev/null
	rm -rf "$tmp"
}
trap cleanup EXIT INT TERM

for d in $(seq 90 110); do
	if DISPLAY=":$d" xdpyinfo >/dev/null 2>&1; then
		continue # дисплей уже занят (чей-то Xvfb) - не трогаем
	fi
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
	echo "FAIL: не удалось запустить Xvfb"
	exit 1
}

mkdir -p "$tmp/cfg/cterm"
printf 'tabs:\n  confirm-close: false\n' >"$tmp/cfg/cterm/cterm.yaml"
(cd "$tmp" && XDG_CONFIG_HOME="$tmp/cfg" XDG_STATE_HOME="$tmp/state" \
	exec setsid "$bin" -g 80x25 -log-level debug -e sleep 300 \
	>"$tmp/log" 2>&1) &
pid=$!
main=""
for _ in $(seq 1 120); do
	main="$(xdotool search --pid "$pid" 2>/dev/null | head -1)"
	[ -n "$main" ] && break
	sleep 0.1
done
[ -n "$main" ] || {
	echo "FAIL: окно не появилось (см. $tmp/log)"
	exit 1
}
sleep 1.2
xdotool windowactivate --sync "$main" 2>/dev/null
sleep 0.4

# cmdline_of - командная строка процесса (аргументы через пробел).
cmdline_of() { tr '\0' ' ' <"/proc/$1/cmdline" 2>/dev/null; }

before="$(pgrep -P "$pid" 2>/dev/null | sort -n | tr '\n' ' ')"
first="$(echo "$before" | awk '{print $1}')"
[ -n "$first" ] || {
	echo "FAIL: первый лист не запустился (см. $tmp/log)"
	exit 1
}
case "$(cmdline_of "$first")" in
sleep*)
	echo "== первый лист: $(cmdline_of "$first")" ;;
*)
	echo "FAIL: первый лист запустил '$(cmdline_of "$first")', ждали sleep"
	exit 1 ;;
esac

echo "== e2e: Ctrl+Shift+T в окне с командой вместо оболочки"
xdotool key --clearmodifiers ctrl+shift+t 2>/dev/null
sleep 1.2

second=""
for _ in $(seq 1 60); do
	second="$(comm -13 <(echo "$before" | tr ' ' '\n' | sed '/^$/d') \
		<(pgrep -P "$pid" 2>/dev/null | sort -n | tr '\n' '\n' | sed '/^$/d') \
		| head -1)"
	[ -n "$second" ] && break
	sleep 0.2
done
[ -n "$second" ] || {
	echo "FAIL: новая вкладка не открылась (см. $tmp/log)"
	exit 1
}
got="$(cmdline_of "$second")"
case "$got" in
*sleep*)
	echo "FAIL: новая вкладка повторила команду первого листа: '$got'"
	echo "--- лог (последние строки terminal session started) ---"
	grep 'terminal session started' "$tmp/log" | tail -3
	rc=1 ;;
*)
	echo "PASS: новая вкладка запустила оболочку ('$got')" ;;
esac

exit "$rc"

