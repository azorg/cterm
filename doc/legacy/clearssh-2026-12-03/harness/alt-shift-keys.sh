#!/bin/bash
# File: "alt-shift-keys.sh"
#
# Стенд багов 0224/0225: Meta-сочетания (Alt) в ClearTERM.
#
# Терминал обязан отправлять программе последовательность xterm
# (SPEC I13):
#   * Alt+<знак>      = ESC + знак, с учётом Shift;
#   * Alt+<клавиша без CSI-формы> (Tab, Enter, Esc, Space, F5..F12)
#                     = ESC + обычная последовательность (Meta-префикс);
#   * символ знака берётся ИЗ РАСКЛАДКИ (как в xterm), а не из
#     аппаратного кода клавиши: на русской раскладке Shift+7 - это "?".
#
# Почему это важно: mc берёт «Поиск файла» по `Find = alt-question`
# (ESC "?"), «дополнение» - по `alt-tab`, «поставить выбранное» - по
# `alt-enter` (/etc/mc/mc.keymap). До исправлений в cterm уходили
# ESC "/" (alt-slash), TAB и CR - и эти действия в mc не работали.
#
# Проверка без снимков и OCR: терминал запускает пробник, который
# переводит PTY в raw-режим и пишет всё полученное в файл; стенд нажимает
# сочетания через xdotool и сверяет БАЙТЫ. Фаза одна - раскладка US;
# почему путь «символ из не-US раскладки» проверяется юнит-тестами, а не
# здесь, - см. комментарий в конце файла.
#
# Скрипт поднимает СВОЙ X-сервер (занятые дисплеи пропускает) и снимает
# только свои процессы (AGENTS.md: чужой дисплей/WM не трогать).
#
# Запуск: bash cterm/harness/alt-shift-keys.sh [--keep]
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
	# вкладок (иначе сочетания обрабатывает приложение, а не терминал).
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

# Фаза US: знаки с Shift, Meta-префикс для клавиш без CSI-формы.
run_phase us "1b1f1b3f1b2f1b211b5f1b2b1b091b0d1b1b1b201b1b5b31357e3f" \
	ctrl+alt+slash \
	alt+shift+slash \
	alt+slash \
	alt+shift+1 \
	alt+shift+minus \
	alt+shift+equal \
	alt+Tab \
	alt+Return \
	alt+Escape \
	alt+space \
	alt+F5 \
	shift+slash

# Фаза «не-US раскладка» в стенде НЕ автоматизирована: на этой машине
# setxkbmap -layout ru грузит вариант xkb-data, где Shift+7 даёт "&" (а не
# "?"), а xkbcomp напрямую карту не применяет ("Error loading new keyboard
# description"), да и xdotool ищет клавишу ПО KEYSYM - то есть на разных
# прогонах попадал то существующий keycode, то пере-назначенный запасной.
# Проверка пути «символ из раскладки» остаётся на юнит-тестах
# (pkg/fyneterm Test_Terminal_MetaUsesLayout, Test_KeysymRune): хук
# keyRuneLayout подменяется и проверяется и первый уровень, и Shift-уровень.
# Разовый ручной прогон на X11 с ru-раскладкой: Alt+Shift+<ф> -> 1b d0 a4
# (ESC + «Ф»), Alt+<ф> -> 1b d1 84 (ESC + «ф»), Alt+Shift+7 -> 1b 3f
# (ESC "?" - открывается «Поиск файла» в mc).
echo "info: non-US layout phase - see the comment in the script (unit tests)"

if [ "$fail" != 0 ]; then
	echo "--- logs: $tmp"
	[ "$KEEP" = "--keep" ] || echo "(for debugging: $0 --keep)"
	exit 1
fi
echo "PASS"
