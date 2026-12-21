#!/bin/bash
#
# Регресс бага 0015: панель задач XFCE4 иногда показывала cterm
# прямоугольником без «$_». Скрипт проверяет сторону cterm: после старта
# свойство окна _NET_WM_ICON непустое и содержит весь набор размеров
# (128, 64, 48, 32, 16), который виджет пишет по расписанию (баг 0161).
# Панель и её кеш проверяются глазами по снимку (см. отчёт 0015), здесь -
# только свойство окна: пустое/частичное свойство и есть причина заглушки.
#
# Запуск: bash harness/icon-panel.sh [число запусков]
set -u
ROOT=$(cd "$(dirname "$0")/.." && pwd)
BIN=${CTERM_BIN:-$ROOT/bin/cterm}
W=1280
H=800
RUNS=${1:-10}

tmp=$(mktemp -d)
xpid=""
wm=""
p=""
cleanup() {
	[ -n "$p" ] && kill "$p" 2>/dev/null
	[ -n "$wm" ] && kill "$wm" 2>/dev/null
	[ -n "$xpid" ] && kill "$xpid" 2>/dev/null
	rm -rf "$tmp"
}
trap cleanup EXIT INT TERM

# start_xvfb - свой X-сервер на СВОБОДНОМ дисплее.
#
# Занятый дисплей пропускается ДО запуска: иначе xdpyinfo ответит
# чужому серверу, стенд начнёт работать на чужом экране (и «снимет»
# чужие окна), а свой Xvfb молча завершится.
start_xvfb() {
	local d
	for d in $(seq 140 200); do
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
start_xvfb || {
	echo "FAIL: не удалось запустить Xvfb"
	exit 1
}
xfwm4 >"$tmp/wm.log" 2>&1 &
wm=$!
sleep 1

# Отдельные конфигурация и состояние: тест не читает настройки Автора.
export HOME=$tmp XDG_CONFIG_HOME=$tmp/.config XDG_STATE_HOME=$tmp/.state
mkdir -p "$HOME/.config/cterm"
printf 'tabs:\n  confirm-close: false\n' >"$HOME/.config/cterm/cterm.yaml"

fail=0
ok() { printf 'OK: %s\n' "$*"; }
bad() { printf 'FAIL: %s\n' "$*"; fail=1; }

[ -x "$BIN" ] || {
	echo "skip: нет $BIN (соберите make)"
	exit 0
}
for tool in Xvfb xdotool xdpyinfo xprop xfwm4; do
	command -v "$tool" >/dev/null 2>&1 || {
		echo "skip: нет $tool"
		exit 0
	}
done

for i in $(seq 1 "$RUNS"); do
	setsid "$BIN" >"$tmp/run-$i.log" 2>&1 &
	p=$!
	# Иконка пишется по расписанию до 2.4 с от старта.
	sleep 3
	wid=$(xdotool search --pid "$p" 2>/dev/null | head -1)
	if [ -z "$wid" ]; then
		bad "запуск $i: окно не найдено"
		kill "$p" 2>/dev/null
		wait "$p" 2>/dev/null
		p=""
		continue
	fi
	xprop -id "$wid" _NET_WM_ICON >"$tmp/icon-$i.xprop" 2>/dev/null
	sizes=$(grep -c 'Icon (' "$tmp/icon-$i.xprop")
	first=$(grep -o 'Icon ([0-9]* x [0-9]*)' "$tmp/icon-$i.xprop" | head -1)
	if [ "$sizes" -ge 5 ] && [ "$first" = "Icon (128 x 128)" ]; then
		ok "запуск $i: _NET_WM_ICON, размеров $sizes, $first"
	else
		bad "запуск $i: _NET_WM_ICON неполный (размеров $sizes, первый $first)"
	fi
	kill "$p" 2>/dev/null
	wait "$p" 2>/dev/null
	p=""
done

if [ "$fail" -eq 0 ]; then
	echo "все $RUNS запусков: иконка непустая"
else
	exit 1
fi

