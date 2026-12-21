#!/bin/bash
#
# Приёмка бага 0240 (cterm + vim/less, alternate screen): выделение мышью
# (Shift+протяжка) при прокрутке/перерисовке содержимого должно
# СНИМАТЬСЯ, а не оставаться на прежнем месте экрана над другим текстом.
#
# Проверка наблюдаемая: по снимкам экрана считается число пикселей цвета
# выделения (тема dark по умолчанию; Selection даёт #AA372F). До
# прокрутки выделение есть (тысячи пикселей), после прокрутки/перерисовки
# программы - нет.
#
# Скрипт поднимает СВОЙ Xvfb (AGENTS.md: чужой дисплей/WM не трогать),
# снимает только свои процессы по PID. Запуск:
#   bash harness/selection-scroll.sh [--keep]
# Требуется: Xvfb, xdotool, import (ImageMagick), convert, vim/less.
set -u
ROOT=$(cd "$(dirname "$0")/.." && pwd)
BIN=${CTERM_BIN:-$ROOT/bin/cterm}
W=900
H=600
KEEP=${1:-}

tmp=$(mktemp -d)
xpid=""
cpid=""
fail=0
cleanup() {
	[ -n "$cpid" ] && kill -- -"$cpid" 2>/dev/null
	[ -n "$cpid" ] && kill "$cpid" 2>/dev/null
	[ -n "$xpid" ] && kill "$xpid" 2>/dev/null
	[ "$KEEP" = "--keep" ] || rm -rf "$tmp"
}
trap cleanup EXIT INT TERM

ok() { printf 'OK: %s\n' "$*"; }
bad() { printf 'FAIL: %s\n' "$*"; fail=1; }

[ -x "$BIN" ] || {
	echo "skip: нет $BIN (соберите make)"
	exit 0
}
for tool in Xvfb xdotool xdpyinfo xwininfo import convert; do
	command -v "$tool" >/dev/null 2>&1 || {
		echo "skip: нет $tool"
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

home=$tmp/home
mkdir -p "$home/.config" "$home/.state"
file=$tmp/lines.txt
seq 1 400 >"$file"

# vim с mouse=a (как у товарища автора); less - запасной вариант.
if command -v vim >/dev/null 2>&1; then
	prog=vim
	args=(-u NONE -N --cmd "set mouse=a" --cmd "set scrolloff=0" "$file")
else
	prog=less
	args=(-R "$file")
fi

# Тема закреплена: стенд сверяет пиксели конкретного цвета выделения
# (баг 0020 сменил умолчание на classic), поэтому явно просим dark.
env HOME=$home XDG_CONFIG_HOME=$home/.config XDG_STATE_HOME=$home/.state \
	setsid "$BIN" --theme dark -e "$prog" "${args[@]}" >"$tmp/cterm.log" 2>&1 &
cpid=$!
sleep 6

wid=$(xdotool search --pid "$cpid" 2>/dev/null | head -1)
[ -n "$wid" ] || { bad "окно cterm не найдено"; exit 1; }
xdotool windowactivate "$wid" 2>/dev/null
sleep 0.5

geom=$(xwininfo -id "$wid" 2>/dev/null |
	awk '/Absolute upper-left X:/{x=$4}
	     /Absolute upper-left Y:/{y=$4}
	     /Width:/{w=$2}
	     /Height:/{h=$2}
	     END{print x, y, w, h}')
read -r wx wy ww wh <<<"$geom"
echo "window=$wid geom=$geom prog=$prog"

# Область терминала: ниже панели вкладок, с отступами от краёв.
x1=$((wx + 30))
x2=$((wx + ww - 60))
y1=$((wy + 90))
y2=$((y1 + 30))
[ "$x2" -gt "$x1" ] && [ "$y2" -gt "$y1" ] ||
	{ bad "окно слишком мало ($geom)"; exit 2; }

shot() {
	import -window root "$tmp/$1.png" 2>/dev/null
	convert "$tmp/$1.png" -crop "$((x2 - x1))x$((y2 - y1))+$x1+$y1" \
		+repage txt:- 2>/dev/null
}

# count_sel считает пиксели цвета выделения темы dark
# (Selection #66A8322A поверх фона #070B0F даёт #AA372F) с допуском.
count_sel() {
	shot "$1" | awk '
		/^[0-9]+,[0-9]+:/ {
			if (match($0, /#[0-9A-Fa-f][0-9A-Fa-f][0-9A-Fa-f][0-9A-Fa-f][0-9A-Fa-f][0-9A-Fa-f]/)) {
				h = substr($0, RSTART + 1, 6);
				r = strtonum("0x" substr(h, 1, 2));
				g = strtonum("0x" substr(h, 3, 2));
				b = strtonum("0x" substr(h, 5, 2));
				if (r >= 164 && r <= 176 && g >= 49 && g <= 61 &&
				    b >= 41 && b <= 53) n++
			}
		}
		END { print n + 0 }'
}

# Shift+протяжка по строке (локальное выделение; vim мышь перекрыта).
xdotool mousemove "$x1" "$y1" 2>/dev/null
xdotool keydown shift 2>/dev/null
xdotool mousedown 1 2>/dev/null
for dx in 20 60 120 180 240; do
	xdotool mousemove $((x1 + dx)) "$y1" 2>/dev/null
	sleep 0.05
done
xdotool mouseup 1 2>/dev/null
xdotool keyup shift 2>/dev/null
sleep 0.7

before=$(count_sel before)
echo "selection pixels before scroll: $before"
[ "$before" -gt 1000 ] && ok "выделение видно (пикселей: $before)" ||
	bad "выделение не появилось (пикселей: $before)"

# Прокрутка содержимого: колесо в alternate screen уходит программе,
# vim/less перерисовывают экран (баг 0240 - подсветка «зависала»).
xdotool mousemove $((x1 + 120)) $((y1 + 5)) 2>/dev/null
for _ in 1 2 3 4 5; do
	xdotool click 5 2>/dev/null
	sleep 0.15
done
sleep 1.2

after=$(count_sel after)
echo "selection pixels after scroll:  $after"
[ "$after" -lt $((before / 5)) ] &&
	ok "после перерисовки выделение снято (пикселей: $after)" ||
	bad "выделение осталось на прежнем месте (пикселей: $after "$"из $before)"

# Снимки - артефакт приёмки.
out=$ROOT/build/cterm-selection-scroll
mkdir -p "$out"
cp "$tmp/before.png" "$tmp/after.png" "$tmp/cterm.log" "$out/" 2>/dev/null
printf 'before=%s after=%s prog=%s\n' "$before" "$after" "$prog" \
	>"$out/report.txt"
echo "артефакты: $out (report.txt, before.png, after.png)"

[ "$fail" -eq 0 ] && echo "PASS: выделение снимается при перерисовке" ||
	echo "FAIL: баг 0240 воспроизводится"
exit "$fail"
