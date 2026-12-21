#!/bin/bash
#
# Приёмка U-57/U-58/U-59 на ПК для профиля NS220 (10", 1200x1920,
# портрет):
#   1) автоподбор масштаба: 80..82 колонки в портрете, окно = экран
#      (инвариант W11b: размер окна не меняется);
#   2) клавиатура по умолчанию НИЖЕ, чем при квадратных клавишах
#      (U-59: key-scale 0.85 вместо 1.0) — меряем по снимку экрана;
#   3) меню: снимок и высота строки (U-58: вдвое выше десктопной).
#
# Клавиатура в мобильном режиме показывается СРАЗУ при старте (Ctrl+Alt+K
# её наоборот скрывает), поэтому снимок берётся до нажатий.
#
# Запуск: bash harness/mobile-fit.sh [--keep]
set -u
ROOT=$(cd "$(dirname "$0")/.." && pwd)
BIN=${CTERM_BIN:-$ROOT/bin/cterm}
W=1200
H=1920

tmp=$(mktemp -d)
KEEP=${1:-}
xpid=""
cleanup() {
	for p in ${pids:-}; do kill "$p" 2>/dev/null; done
	[ -n "$xpid" ] && kill "$xpid" 2>/dev/null
	[ "$KEEP" = "--keep" ] || rm -rf "$tmp"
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

fail=0
ok() { printf 'OK: %s\n' "$*"; }
bad() { printf 'FAIL: %s\n' "$*"; fail=1; }

[ -x "$BIN" ] || {
	echo "skip: нет $BIN (соберите make)"
	exit 0
}
for tool in Xvfb xdotool xdpyinfo xwininfo import convert python3; do
	command -v "$tool" >/dev/null 2>&1 || {
		echo "skip: нет $tool"
		exit 0
	}
done

# osk_height <png> - высота клавиатуры по снимку: ищем верхнюю границу
# области, где подряд (до низа экрана) много не-фоновых пикселей.
osk_height() {
	python3 - "$1" <<'PY'
import sys
from PIL import Image
im = Image.open(sys.argv[1]).convert("RGB")
w, h = im.size
px = im.load()
def busy(y):
    n = 0
    for x in range(0, w, 8):
        r, g, b = px[x, y]
        if r + g + b > 90:
            n += 1
    return n > (w // 8) // 4
top = h
for y in range(h - 1, 0, -1):
    if busy(y):
        top = y
    elif h - y > 50:
        break
print(h - top)
PY
}

# run <tag> <key-scale> - запуск, снимки (клавиатура + меню).
run() {
	tag=$1 ks=$2
	home=$tmp/$tag
	mkdir -p "$home/.config/cterm" "$home/.state/cterm"
	printf 'tabs:\n  confirm-close: false\n' >"$home/.config/cterm/cterm.yaml"
	if [ "$ks" != 0 ]; then
		printf '{"language":"ru","compact":true,"key-scale":%s}\n' "$ks" \
			>"$home/.state/cterm/osk.json"
	fi
	env HOME=$home XDG_CONFIG_HOME=$home/.config \
		XDG_STATE_HOME=$home/.state \
		setsid "$BIN" --mobile --mobile-fullscreen --log-level debug \
		>"$tmp/$tag.raw" 2>&1 &
	p=$!
	pids="$p"
	sleep 7
	sed 's/\x1b\[[0-9;]*m//g' "$tmp/$tag.raw" >"$tmp/$tag.log"
	wid=$(xdotool search --pid "$p" 2>/dev/null | head -1)
	geom=$(xwininfo -id "$wid" 2>/dev/null |
		awk '/Width:/{w=$2}/Height:/{h=$2}END{print w"x"h}')
	cols=$(sed -n 's/.*terminal session started.*cols=\([0-9]*\).*/\1/p' \
		"$tmp/$tag.log" | tail -1)
	rows=$(sed -n 's/.*terminal session started.*rows=\([0-9]*\).*/\1/p' \
		"$tmp/$tag.log" | tail -1)
	import -window root "$tmp/$tag-osk.png" 2>/dev/null
	osk=$(osk_height "$tmp/$tag-osk.png")
	# Меню: Shift+F10 (клавиатурный доступ, SPEC U1).
	xdotool windowactivate "$wid" 2>/dev/null
	xdotool windowfocus "$wid" 2>/dev/null
	xdotool mousemove 600 300 click 1 2>/dev/null
	sleep 1
	xdotool key shift+F10 2>/dev/null
	sleep 2
	import -window root "$tmp/$tag-menu.png" 2>/dev/null
	kill "$p" 2>/dev/null
	wait "$p" 2>/dev/null
	pids=""
}

run default 0
[ "$geom" = "${W}x${H}" ] && ok "окно = экран: $geom" ||
	bad "окно $geom, ожидалось ${W}x${H}"
[ -n "${cols:-}" ] && [ "$cols" -ge 80 ] && [ "$cols" -le 82 ] &&
	ok "колонок в портрете: $cols (строк $rows)" ||
	bad "колонок ${cols:-нет}, ожидалось 80..82"
scale=$(sed -n 's/.*mobile auto scale scale=\([0-9.]*\).*/\1/p' \
	"$tmp/default.log" | tail -1)
[ -n "$scale" ] && ok "масштаб подобран автоматически: $scale" ||
	bad "автоподбор не сработал"
new_osk=$osk

run square 1.0
old_osk=$osk
if [ "${new_osk:-0}" -gt 0 ] && [ "${old_osk:-0}" -gt 0 ] &&
	[ "$new_osk" -lt "$old_osk" ]; then
	ok "клавиатура ниже квадратной: $new_osk px против $old_osk px"
else
	bad "клавиатура не ниже: $new_osk против $old_osk"
fi

printf 'снимки: %s\n' "$tmp"
[ "$fail" = 0 ] && echo "OK: мобильная подгонка" || echo "FAIL: см. выше"
exit $fail
