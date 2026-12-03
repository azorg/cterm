#!/bin/bash
# File: "space-bytes.sh"
#
# Стенд бага 0231: пробел (и соседние клавиши) должен уходить программе
# РОВНО ОДИН раз и с правильными модификаторами.
#
# Почему это отдельный стенд: нажатие пробела glfw-драйвер Fyne доставляет
# ДВУМЯ вызовами - нажатие клавиши (`TypedKey` с `fyne.KeySpace`) и
# печатный символ (`TypedRune` из char-колбэка). Пока пробел кодировался в
# `plainKeys`, оба пути отправляли байты, и программа получала `20 20`:
# «cd - x» превращалось в «cd -  x». Юнит-тест ловит правило кодирования,
# а этот стенд - реальную доставку через X/GLFW (юнит-тест драйвер не
# воспроизводит).
#
# С Ctrl/Alt char-событие не приходит (GLFW отдаёт его с plain=false, см.
# баг 0227), поэтому там байты даёт путь модифицированных клавиш:
# Ctrl+Space = NUL 0x00 (readline: set-mark), Alt+Space = ESC + пробел.
#
# Проверка без снимков и OCR: терминал запускает пробник, который
# переводит PTY в raw-режим и пишет всё полученное в файл; стенд нажимает
# клавиши через xdotool и сверяет БАЙТЫ.
#
# Скрипт поднимает СВОЙ X-сервер (занятые дисплеи пропускает) и снимает
# только свои процессы (AGENTS.md: чужой дисплей/WM не трогать).
#
# Запуск: bash cterm/harness/space-bytes.sh [--keep]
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
for tool in Xvfb xdotool; do
	command -v "$tool" >/dev/null 2>&1 || {
		echo "skip: missing $tool"
		exit 0
	}
done

# start_xvfb - свой X-сервер на СВОБОДНОМ дисплее.
#
# Занятый дисплей пропускается ДО запуска: иначе xdpyinfo ответит
# чужому серверу, стенд начнёт работать на чужом экране (и «снимет»
# чужие окна), а свой Xvfb молча завершится.
start_xvfb() {
	local d
	for d in $(seq 138 160); do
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

# run_phase <подпись> <ожидаемый hex> <клавиша>... - запуск cterm, нажатия,
# сверка склеенных байтов.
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

# Один пробел - один байт 0x20 (до бага 0231 было 20 20).
run_phase space "20" space
# Два нажатия - два байта, а не четыре (дефект не «накопительный»).
run_phase space2 "2020" space space
# Пробел между буквами: ровно один, порядок не меняется («cd x»).
run_phase words "63642078" c d space x
# Shift+пробел - тот же пробел, тоже один.
run_phase shift_space "20" shift+space
# Ctrl+Space = NUL (readline: set-mark); было 20 (пробел).
run_phase ctrl_space "00" ctrl+space
# Alt+Space = Meta-Space: ESC + пробел (баг 0227 - не сломать).
run_phase alt_space "1b20" alt+space
# Соседняя клавиша не затронута: TAB = 09 (проверка «вместо пробела - TAB»).
run_phase tab "09" Tab
run_phase tab_space "0920" Tab space

if [ "$fail" != 0 ]; then
	echo "--- logs: $tmp"
	[ "$KEEP" = "--keep" ] || echo "(for debugging: $0 --keep)"
	exit 1
fi
echo "PASS"
