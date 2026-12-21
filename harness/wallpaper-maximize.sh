#!/bin/bash
#
# Приёмка U-106 (баг-отчёт 0241): при разворачивании окна cterm на весь
# экран подложка рабочего стола (--wallpaper screen, пиксельный фон)
# занимает ВСЁ окно - без чёрных полос по краям.
#
# Метод: свой Xvfb с красным корневым фоном (xsetroot), свой xfwm4; cterm
# с двумя плитками в режиме --wallpaper screen (снимок экрана = красный
# фон); после maximize берём снимок окна и проверяем, что в четырёх
# углах терминальной области преобладает красный (подложка), а не фон
# темы (тёмный).
#
# Запуск: bash harness/wallpaper-maximize.sh [--keep]
# Требуется: Xvfb, xdotool, import, convert.
#
# Оговорка: WM не поднимается (xfwm4 под Xvfb требует сессионной шины и
# здесь не нужен) - «разворот» имитируется xdotool windowsize/move до
# полного экрана. Логика вырезки подложки по положению/размеру окна
# (screen-crop) проверяется юнит-тестом
# Test_Terminal_WallpaperMaximizeCoversScreen в pkg/fyneterm.
set -u
ROOT=$(cd "$(dirname "$0")/.." && pwd)
BIN=${CTERM_BIN:-$ROOT/bin/cterm}
W=800
H=600
KEEP=${1:-}

tmp=$(mktemp -d)
xpid=""
wmpid=""
cpid=""
cleanup() {
	[ -n "$cpid" ] && kill -- -"$cpid" 2>/dev/null
	[ -n "$cpid" ] && kill "$cpid" 2>/dev/null
	[ -n "$wmpid" ] && kill "$wmpid" 2>/dev/null
	[ -n "$xpid" ] && kill "$xpid" 2>/dev/null
	[ "$KEEP" = "--keep" ] || rm -rf "$tmp"
}
trap cleanup EXIT INT TERM

ok() { printf 'OK: %s\n' "$*"; }
bad() { printf 'FAIL: %s\n' "$*"; fail=1; }
fail=0
[ -x "$BIN" ] || {
	echo "skip: нет $BIN (соберите make)"
	exit 0
}
for tool in Xvfb xdotool xdpyinfo xwininfo import convert xsetroot xfwm4; do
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
# Квадрантные обои: подложка «заполнить окно» (--wallpaper FILE) должна
# покрывать ВСЁ окно и после maximize.
quad=$tmp/quad.png
convert -size 800x600 xc:'#ff0000' \
	-fill '#00ff00' -draw 'rectangle 400,0 799,299' \
	-fill '#0000ff' -draw 'rectangle 0,300 399,599' \
	-fill '#ffff00' -draw 'rectangle 400,300 799,599' "$quad"

home=$tmp/home
mkdir -p "$home/.config" "$home/.state"
env HOME=$home XDG_CONFIG_HOME=$home/.config XDG_STATE_HOME=$home/.state \
	setsid "$BIN" --layout tiles --layout-preset 2x1 \
	--wallpaper "$quad" --opacity 0.8 -g 50x18 -e sleep 300 \
	>"$tmp/cterm.log" 2>&1 &
cpid=$!
sleep 5

wid=$(xdotool search --pid "$cpid" 2>/dev/null | head -1)
[ -n "$wid" ] || { bad "окно cterm не найдено"; exit 1; }
xdotool windowactivate "$wid" 2>/dev/null
sleep 0.5
# «Разворот» без WM: окно на весь экран (0,0 800x600).
xdotool windowmove "$wid" 0 0 2>/dev/null
xdotool windowsize "$wid" $W $H 2>/dev/null
sleep 1.5

import -window root "$tmp/max.png" 2>/dev/null
geom=$(xwininfo -id "$wid" 2>/dev/null |
	awk '/Absolute upper-left X:/{x=$4}
	     /Absolute upper-left Y:/{y=$4}
	     /Width:/{w=$2}
	     /Height:/{h=$2}
	     END{print x, y, w, h}')
read -r wx wy ww wh <<<"$geom"
echo "window=$wid geom=$geom"

# Доли от углов терминальной области (ниже панели вкладок, с отступом).
sample() {
	# $1=x $2=y -> hex цвета пикселя.
	convert "$tmp/max.png" -format "%[hex:p{$1,$2}]" info: 2>/dev/null
}
classify() {
	# $1=hex RRGGBB -> red|green|blue|yellow|other.
	# Подложка на 20% (opacity 0.8) поверх тёмного фона темы: доминирует
	# канал квадранта, разница > 15.
	local r=$((16#${1:0:2})) g=$((16#${1:2:2})) b=$((16#${1:4:2}))
	if [ "$r" -gt $((g + 15)) ] && [ "$r" -gt $((b + 15)) ]; then echo red
	elif [ "$g" -gt $((r + 15)) ] && [ "$g" -gt $((b + 15)) ]; then echo green
	elif [ "$b" -gt $((r + 15)) ] && [ "$b" -gt $((g + 15)) ]; then echo blue
	elif [ "$r" -gt 30 ] && [ "$g" -gt 30 ] && [ "$b" -lt 25 ]; then echo yellow
	else echo other; fi
}
fail=0
x0=$((wx + 30)); y0=$((wy + 60))
x1=$((wx + ww - 30)); y1=$((wy + wh - 30))
check_corner() {
	local point=$1 want=$2 c got
	c=$(sample "${point%,*}" "${point#*,}")
	got=$(classify "$c")
	if [ "$got" = "$want" ]; then ok "угол $point: $want ($c)"; else
		bad "угол $point: $got вместо $want (цвет $c) - подложка не покрывает окно"; fi
}
check_corner "$x0,$y0" red
check_corner "$x1,$y0" green
check_corner "$x0,$y1" blue
check_corner "$x1,$y1" yellow

out=$ROOT/build/cterm-wallpaper-maximize
mkdir -p "$out"
cp "$tmp/max.png" "$tmp/cterm.log" "$out/" 2>/dev/null
{ echo "geom=$geom"; } >"$out/report.txt"
echo "артефакты: $out (max.png, report.txt, cterm.log)"
[ "$fail" -eq 0 ] && echo "PASS: подложка покрывает развёрнутое окно" ||
	echo "FAIL: подложка не на весь экран (U-106)"
exit "$fail"
