#!/bin/bash
# File: "ctrl-letters.sh"
#
# Стенд бага 0232: Ctrl+буква обязана уходить ПРОГРАММЕ управляющим
# кодом (cterm/SPEC.txt I2: Ctrl+буква -> управляющий код).
#
# Почему это отдельный стенд: Fyne перехватывает часть Ctrl-сочетаний как
# СВОИ (Ctrl+C/V/X/A, Ctrl+Z/Y) и доставляет их виджету не как нажатие
# клавиши, а как fyne.Shortcut. Терминал разбирает такие сочетания
# (`TypedShortcut`), и забытая ветка означает, что сочетание МОЛЧА не
# доходит до программы. Юнит-тест вызывает TypedShortcut напрямую, а этот
# стенд проверяет реальную доставку через X/GLFW - драйвер решает, что
# станет shortcut'ом, а что TypedKey.
#
# Проверка без снимков и OCR: терминал запускает пробник, который
# переводит PTY в raw-режим и пишет всё полученное в файл; стенд нажимает
# клавиши через xdotool и сверяет БАЙТЫ.
#
# Скрипт поднимает СВОЙ X-сервер (занятые дисплеи пропускает) и снимает
# только свои процессы (AGENTS.md: чужой дисплей/WM не трогать).
#
# Запуск: bash cterm/harness/ctrl-letters.sh [--keep]
# Требуется: Xvfb, xdotool.
set -u
ROOT=$(cd "$(dirname "$0")/../.." && pwd)
BIN=${CTERM_BIN:-$ROOT/bin/cterm}
W=800
H=600
X=400
Y=200

tmp=$(mktemp -d)
KEEP=${1:-}
xpid=""
cpid=""
win=""
cleanup() {
	[ -n "$cpid" ] && kill -- -"$cpid" 2>/dev/null
	[ -n "$cpid" ] && kill "$cpid" 2>/dev/null
	[ -n "$xpid" ] && kill "$xpid" 2>/dev/null
	[ "$KEEP" = "--keep" ] || rm -rf "$tmp"
}
trap cleanup EXIT

fail=0
ok() { printf 'OK: %s\n' "$*"; }
bad() { printf 'FAIL: %s\n' "$*"; fail=1; }

[ -x "$BIN" ] || {
	echo "FAIL: $BIN not found (build with: make cterm)" >&2
	exit 2
}
for tool in Xvfb xdotool xdpyinfo od; do
	command -v "$tool" >/dev/null 2>&1 || {
		echo "skip: missing $tool"
		exit 0
	}
done
mkdir -p "$tmp/cfg/cterm" "$tmp/state"
printf 'tabs:\n  confirm-close: false\n' >"$tmp/cfg/cterm/cterm.yaml"

# start_xvfb - свой X-сервер на СВОБОДНОМ дисплее.
start_xvfb() {
	local d
	for d in $(seq 161 183); do
		if DISPLAY=":$d" xdpyinfo >/dev/null 2>&1; then
			continue # дисплей уже занят (чей-то Xvfb) - не трогаем
		fi
		Xvfb ":$d" -screen 0 ${W}x${H}x24 >"$tmp/xvfb.log" 2>&1 &
		xpid=$!
		sleep 0.4
		if DISPLAY=":$d" xdpyinfo >/dev/null 2>&1; then
			export DISPLAY=":$d"
			return 0
		fi
		kill "$xpid" 2>/dev/null
		xpid=""
	done
	return 1
}

# run_phase <подпись> <ожидаемый hex> <клавиша>...
run_phase() {
	local name=$1 want=$2
	shift 2
	local keys=$tmp/keys.bin probe=$tmp/probe.sh log=$tmp/app-$name.log
	: >"$keys"
	{
		echo '#!/bin/bash'
		echo "stty raw -echo -isig 2>/dev/null"
		echo "cat >\"$keys\""
	} >"$probe"
	chmod +x "$probe"

	setsid env XDG_CONFIG_HOME="$tmp/cfg" XDG_STATE_HOME="$tmp/state" \
		"$BIN" -e "$probe" >"$log" 2>&1 &
	cpid=$!
	win=""
	for _ in $(seq 1 150); do
		win="$(xdotool search --pid "$cpid" 2>/dev/null | head -1)"
		[ -n "$win" ] && break
		sleep 0.1
	done
	if [ -z "$win" ]; then
		bad "$name: cterm window not found (see $log)"
		return 1
	fi
	xdotool windowfocus --sync "$win" 2>/dev/null
	xdotool windowmove "$win" 0 0 2>/dev/null
	# Клик по терминалу: фокус уходит виджету терминала, а не контейнеру
	# вкладок (иначе нажатия обрабатывает приложение, а не терминал).
	xdotool mousemove "$X" "$Y" click 1 2>/dev/null
	sleep 2

	local k
	for k in "$@"; do
		xdotool key --clearmodifiers "$k" 2>/dev/null
		sleep 0.7
	done
	sleep 0.5

	local got
	got=$(od -An -tx1 -v "$keys" 2>/dev/null | tr -d ' \n')
	printf '%s: got (hex) %s, expected %s\n' "$name" "$got" "$want"
	if [ "$got" = "$want" ]; then
		ok "$name: $want"
	else
		bad "$name: bytes did not match (see $log)"
	fi
	kill -- -"$cpid" 2>/dev/null
	kill "$cpid" 2>/dev/null
	cpid=""
	sleep 0.5
}

start_xvfb || {
	bad "failed to start Xvfb"
	exit 1
}

echo "== e2e: Ctrl+letter -> control code (SPEC I2)"
# Ctrl+Y (redo в vim/readline) - баг 0232: не доходил вовсе, потому что
# Fyne отдаёт его как fyne.ShortcutRedo.
run_phase ctrl_y "19" ctrl+y
# Ctrl+Z (undo/suspend в оболочке) - то же семейство fyne.ShortcutUndo.
run_phase ctrl_z "1a" ctrl+z
# Ctrl+V - в xterm это 0x16 (вставка - Ctrl+Shift+V); проверяем, что
# shortcut Fyne не съедает код.
run_phase ctrl_v "16" ctrl+v
# Соседние сочетания, которые уже работали: не сломать.
run_phase ctrl_c "03" ctrl+c
run_phase ctrl_a "01" ctrl+a
run_phase ctrl_x "18" ctrl+x
run_phase ctrl_b "02" ctrl+b
run_phase ctrl_e "05" ctrl+e
# Ctrl+Shift+Z занят действием терминала (zoom плитки) и в программу НЕ
# уходит; Ctrl+Shift+Y - не занят, уходит как Ctrl+Y (0x19).
run_phase ctrl_shift_y "19" ctrl+shift+y

if [ "$fail" != 0 ]; then
	echo "--- logs: $tmp"
	[ "$KEEP" = "--keep" ] || echo "(for debugging: $0 --keep)"
	exit 1
fi
echo "PASS"
