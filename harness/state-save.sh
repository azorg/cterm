#!/bin/bash
# File: "state-save.sh"
#
# Регресс бага 0143: масштаб шрифта (Ctrl+plus/minus) и его «ручной» признак
# сохраняются при выходе — в том числе когда приложение закрывают СИГНАЛОМ
# (на планшете — системой/жестом), а на планшете ручной масштаб не
# пересчитывается автоподбором при следующем старте.
#
# Запуск: bash harness/state-save.sh
set -u
ROOT=$(cd "$(dirname "$0")/../.." && pwd)
BIN=$ROOT/bin/cterm
DISP=:163
tmp=$(mktemp -d)
xpid=""
p=""
cleanup() {
	[ -n "$p" ] && kill "$p" 2>/dev/null
	[ -n "$xpid" ] && kill "$xpid" 2>/dev/null
	rm -rf "$tmp"
}
trap cleanup EXIT

Xvfb $DISP -screen 0 1200x1920x24 >/dev/null 2>&1 &
xpid=$!
sleep 1
export DISPLAY=$DISP
export HOME=$tmp XDG_CONFIG_HOME=$tmp/.config XDG_STATE_HOME=$tmp/.state
mkdir -p "$HOME/.config/cterm"
printf 'tabs:\n  confirm-close: false\n' >"$HOME/.config/cterm/cterm.yaml"

fail=0
ok() { printf 'OK: %s\n' "$*"; }
bad() { printf 'FAIL: %s\n' "$*"; fail=1; }

start() { # log-file
	setsid "$BIN" --mobile --mobile-fullscreen --log-level debug \
		>"$1" 2>&1 &
	p=$!
	sleep 7
}
scale() { sed 's/\x1b\[[0-9;]*m//g' "$1" |
	sed -n 's/.*ui scale scale=\([0-9.]*\).*/\1/p' | tail -1; }

start "$tmp/l1.log"
auto=$(scale "$tmp/l1.log")
wid=$(xdotool search --pid "$p" 2>/dev/null | head -1)
xdotool windowfocus "$wid" 2>/dev/null
xdotool mousemove 600 400 click 1 2>/dev/null
sleep 1
xdotool key ctrl+equal 2>/dev/null
sleep 1
manual=$(scale "$tmp/l1.log")
[ -n "$manual" ] && [ "$manual" != "$auto" ] &&
	ok "ручной масштаб: $auto -> $manual" ||
	bad "масштаб не изменился ($auto -> ${manual:-нет})"

# Выход СИГНАЛОМ (как на планшете), а не через меню.
kill -TERM "$p" 2>/dev/null
wait "$p" 2>/dev/null
p=""
sleep 1

grep -q "ui-scale: $manual" "$HOME/.state/cterm/window.yaml" 2>/dev/null &&
	ok "масштаб сохранён при выходе по SIGTERM" ||
	bad "в состоянии нет ui-scale: $manual ($(grep -a ui-scale \
		"$HOME/.state/cterm/window.yaml" 2>/dev/null))"
grep -q "ui-scale-auto: false" "$HOME/.state/cterm/window.yaml" 2>/dev/null &&
	ok "признак «ручной масштаб» сохранён" ||
	bad "признак «авто» не сброшен"

start "$tmp/l2.log"
restored=$(scale "$tmp/l2.log")
[ "$restored" = "$manual" ] &&
	ok "после перезапуска масштаб восстановлен: $restored" ||
	bad "после перезапуска $restored, ожидался $manual"

# Ctrl+0 в планшетном режиме возвращает к автоподбору.
wid=$(xdotool search --pid "$p" 2>/dev/null | head -1)
xdotool windowfocus "$wid" 2>/dev/null
xdotool key ctrl+0 2>/dev/null
sleep 1
reset=$(scale "$tmp/l2.log")
[ "$reset" = "$auto" ] && ok "Ctrl+0 вернул автоподбор: $reset" ||
	bad "Ctrl+0 дал $reset, ожидался автоподбор $auto"

[ "$fail" = 0 ] && echo "OK: состояние масштаба" || echo "FAIL: см. выше"
exit $fail
