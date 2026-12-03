#!/bin/bash
# File: "icon-panel.sh"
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
BIN=$ROOT/bin/cterm
DISP=:167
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
trap cleanup EXIT

Xvfb "$DISP" -screen 0 1280x800x24 >/dev/null 2>&1 &
xpid=$!
sleep 1
export DISPLAY=$DISP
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

