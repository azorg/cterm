#!/usr/bin/env bash
# harness/new-tab-workdir.sh — e2e: новая вкладка стартует в рабочем
# каталоге активной (баг 0220, паритет с xfce4-terminal).
#
# Сценарий (Xvfb + xdotool):
#   1. cterm запускается в каталоге A (cwd процесса), оболочка - bash;
#   2. в первой вкладке набираем "cd <B>" - оболочка переходит в B;
#   3. Ctrl+Shift+T - новая вкладка;
#   4. рабочий каталог ОБОЛОЧКИ новой вкладки (/proc/<pid>/cwd) равен B,
#      а не A (до исправления там был A).
#
# Свой X-сервер и только свои PID: чужие окна/WM не трогаются (AGENTS.md).
#
# Использование: harness/new-tab-workdir.sh
# Код возврата: 0 — верно, 1 — дефект; без инструментов — skip.
set -uo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "$here/.." && pwd)"
bin="${CTERM_BIN:-$root/bin/cterm}"

for tool in Xvfb xdotool xdpyinfo pgrep readlink mktemp; do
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
dirA="$tmp/start"
dirB="$tmp/target"
mkdir -p "$dirA" "$dirB"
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
# cwd процесса cterm - каталог A (как ярлык из ~): оболочка должна начать там.
(cd "$dirA" && XDG_CONFIG_HOME="$tmp/cfg" XDG_STATE_HOME="$tmp/state" \
	exec setsid "$bin" -g 80x25 -log-level debug -e bash --norc -i \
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

key() { xdotool key --clearmodifiers "$1" 2>/dev/null; sleep 0.6; }
type_line() { xdotool type --clearmodifiers --delay 20 "$1" 2>/dev/null; key Return; }
# shell_pids - PID оболочек (прямые дети cterm), в порядке появления.
shell_pids() { pgrep -P "$pid" 2>/dev/null | sort -n | tr '\n' ' '; }
# cwd_of - рабочий каталог процесса.
cwd_of() { readlink "/proc/$1/cwd" 2>/dev/null; }

before="$(shell_pids)"
first="$(echo "$before" | awk '{print $1}')"
[ -n "$first" ] || {
	echo "FAIL: оболочка не запустилась (см. $tmp/log)"
	exit 1
}
got="$(cwd_of "$first")"
if [ "$got" != "$dirA" ]; then
	echo "FAIL: первая вкладка стартовала в '$got', ожидался '$dirA'"
	exit 1
fi
echo "== первая вкладка: $got"

echo "== e2e: cd $dirB, затем Ctrl+Shift+T"
type_line "cd '$dirB'"
got="$(cwd_of "$first")"
if [ "$got" != "$dirB" ]; then
	echo "FAIL: cd не сработал: '$got'"
	exit 1
fi
key "ctrl+shift+t"

second=""
for _ in $(seq 1 60); do
	second="$(comm -13 <(echo "$before" | tr ' ' '\n' | sed '/^$/d') \
		<(shell_pids | tr ' ' '\n' | sed '/^$/d') | head -1)"
	[ -n "$second" ] && break
	sleep 0.2
done
[ -n "$second" ] || {
	echo "FAIL: вторая вкладка не открылась (см. $tmp/log)"
	exit 1
}
sleep 0.6
got="$(cwd_of "$second")"
if [ "$got" = "$dirB" ]; then
	echo "PASS: новая вкладка стартовала в каталоге активной ($got)"
else
	echo "FAIL: новая вкладка стартовала в '$got', ожидался '$dirB'"
	echo "--- лог (последние строки terminal session started) ---"
	grep 'terminal session started' "$tmp/log" | tail -3
	rc=1
fi

# Логический путь (баг 0242): cd через симлинк, новая вкладка обязана
# сохранить логический PWD (симлинк), а не физический путь /proc/cwd.
echo "== e2e: симлинк ~/work -> $dirB, Ctrl+Shift+T"
link="$tmp/link"
ln -s "$dirB" "$link"
type_line "cd '$link'"
sleep 0.3
third_before="$(shell_pids)"
key "ctrl+shift+t"
third=""
for _ in $(seq 1 60); do
	third="$(comm -13 <(echo "$third_before" | tr ' ' '\n' | sed '/^$/d') \
		<(shell_pids | tr ' ' '\n' | sed '/^$/d') | head -1)"
	[ -n "$third" ] && break
	sleep 0.2
done
if [ -z "$third" ]; then
	echo "FAIL: третья вкладка не открылась (см. $tmp/log)"
	rc=1
else
	sleep 0.6
	type_line "pwd > '$tmp/pwd3'"
	for _ in $(seq 1 30); do
		[ -s "$tmp/pwd3" ] && break
		sleep 0.1
	done
	got="$(cat "$tmp/pwd3" 2>/dev/null)"
	if [ "$got" = "$link" ]; then
		echo "PASS: новая вкладка сохранила логический путь ($got)"
	else
		echo "FAIL: логический путь потерян: '$got', ожидался '$link'"
		rc=1
	fi
fi

# Явный --workdir главнее каталога активной вкладки.
echo "== e2e: --workdir $dirA при активной вкладке в $dirB"
[ -n "${pid:-}" ] && kill -- -"$pid" 2>/dev/null
sleep 0.5
(cd "$dirB" && XDG_CONFIG_HOME="$tmp/cfg" XDG_STATE_HOME="$tmp/state" \
	exec setsid "$bin" -g 80x25 --workdir "$dirA" -e bash --norc -i \
	>"$tmp/log2" 2>&1) &
pid=$!
main=""
for _ in $(seq 1 120); do
	main="$(xdotool search --pid "$pid" 2>/dev/null | head -1)"
	[ -n "$main" ] && break
	sleep 0.1
done
[ -n "$main" ] || {
	echo "FAIL: окно (--workdir) не появилось (см. $tmp/log2)"
	exit 1
}
sleep 1.2
xdotool windowactivate --sync "$main" 2>/dev/null
sleep 0.4
first="$(shell_pids | awk '{print $1}')"
got="$(cwd_of "$first")"
if [ "$got" = "$dirA" ]; then
	echo "PASS: --workdir действует ($got)"
else
	echo "FAIL: --workdir проигнорирован: '$got', ожидался '$dirA'"
	rc=1
fi

exit "$rc"

