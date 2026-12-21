#!/bin/bash
#
# Регресс бага 0143: масштаб шрифта (Ctrl+plus/minus) и его «ручной» признак
# сохраняются при выходе — в том числе когда приложение закрывают СИГНАЛОМ
# (на планшете — системой/жестом), а на планшете ручной масштаб не
# пересчитывается автоподбором при следующем старте.
#
# Запуск: bash harness/state-save.sh
set -u
ROOT=$(cd "$(dirname "$0")/.." && pwd)
BIN=${CTERM_BIN:-$ROOT/bin/cterm}
W=1200
H=1920
tmp=$(mktemp -d)
xpid=""
p=""
cleanup() {
	[ -n "$p" ] && kill "$p" 2>/dev/null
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
for tool in Xvfb xdotool xdpyinfo; do
	command -v "$tool" >/dev/null 2>&1 || {
		echo "skip: нет $tool"
		exit 0
	}
done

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
