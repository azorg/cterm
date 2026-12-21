#!/usr/bin/env bash
#
# Стенд бага 0233 (cterm): смена ЦВЕТОВОЙ ТЕМЫ на ходу (окно настроек ->
# «Цвета» -> тема -> «Применить») обязана перекрашивать ВЕСЬ интерфейс,
# включая фон ПАНЕЛИ ВКЛАДОК. Панель прозрачна, её фон - прямоугольник под
# содержимым окна (bgRect, баг 0018); он задавался один раз при старте и
# после смены темы оставался прежним. На светлой теме (GOST) подписи
# неактивных вкладок (цвет текста НОВОЙ темы) сливались с фоном прежней
# («цвет фона совпадает с цветом шрифта»).
#
# Проверка - по пикселям снимка (без OCR):
#   1) фон панели вкладок (пустое место справа от вкладок) и
#   2) фон терминала
# после смены на GOST обязаны быть СВЕТЛЫМИ и совпадать: до фикса панель
# оставалась тёмной (#070b0f), а терминал уже светлым (#efe3cf).
#
# Запуск: bash harness/theme-live.sh [--keep]
# Требуется: Xvfb, xdotool, xwd, convert (ImageMagick), python3.
# Скрипт поднимает СВОЙ X-сервер и снимает только свои процессы (AGENTS.md:
# чужой дисплей/WM не трогать).
set -u
ROOT=$(cd "$(dirname "$0")/.." && pwd)
BIN=${CTERM_BIN:-$ROOT/bin/cterm}
W=1000
H=700
tmp=$(mktemp -d)
KEEP=${1:-}
xpid=""
cpid=""
win=""
sess=""

cleanup() {
	[ -n "$cpid" ] && kill -- -"$cpid" 2>/dev/null
	[ -n "$cpid" ] && kill "$cpid" 2>/dev/null
	[ -n "$xpid" ] && kill "$xpid" 2>/dev/null
	[ "$KEEP" = "--keep" ] || rm -rf "$tmp"
}
trap cleanup EXIT INT TERM

fail=0
ok() { printf 'OK: %s\n' "$*"; }
bad() { printf 'FAIL: %s\n' "$*"; fail=1; }

[ -x "$BIN" ] || {
	echo "skip: нет $BIN (соберите make)"
	exit 0
}
for tool in Xvfb xdotool xdpyinfo xwininfo xwd convert python3; do
	command -v "$tool" >/dev/null 2>&1 || {
		echo "skip: нет $tool"
		exit 0
	}
done

start_xvfb() {
	local d
	for d in $(seq 178 200); do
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
	echo "skip: не удалось поднять Xvfb"
	exit 0
}

# Изолированные каталоги: реальные cterm.yaml и window.yaml не трогаем.
export XDG_CONFIG_HOME="$tmp/config"
export XDG_STATE_HOME="$tmp/state"
export XDG_CACHE_HOME="$tmp/cache"
mkdir -p "$XDG_CONFIG_HOME" "$XDG_STATE_HOME" "$XDG_CACHE_HOME"

snap() { # snap <файл> <окно|root>
	xwd -silent -id "$2" -out "$tmp/shot.xwd" 2>/dev/null ||
		xwd -silent -root -out "$tmp/shot.xwd"
	convert "$tmp/shot.xwd" "$1"
}

# пиксель <файл> <x> <y> -> "R G B"
pixel() {
	convert "$1" -format "%[pixel:p{$2,$3}]" info: |
		sed -e 's/srgb(//' -e 's/)//' -e 's/,/ /g'
}

cd "$ROOT"
setsid "$BIN" --theme dark >"$tmp/cterm.log" 2>&1 &
cpid=$!
for _ in $(seq 1 60); do
	win=$(xdotool search --pid "$cpid" --name "cterm" 2>/dev/null | head -1)
	[ -n "$win" ] && break
	sleep 0.2
done
[ -n "$win" ] || {
	echo "FAIL: окно cterm не появилось"
	sed -n 1,20p "$tmp/cterm.log"
	exit 1
}
sleep 1
xdotool windowfocus "$win" 2>/dev/null
xdotool key --window "$win" ctrl+shift+t
sleep 0.7
xdotool key --window "$win" ctrl+shift+t
sleep 1

# Окно настроек: «Цвета» -> тема GOST -> «Применить».
xdotool key --window "$win" ctrl+comma
sleep 1.5
sw=""
for _ in $(seq 1 40); do
	for w in $(xdotool search --pid "$cpid" 2>/dev/null); do
		[ "$w" = "$win" ] && continue
		sw=$w
	done
	[ -n "$sw" ] && break
	sleep 0.2
done
[ -n "$sw" ] || {
	echo "FAIL: окно настроек не открылось"
	exit 1
}
geom=$(xwininfo -id "$sw" | awk '/Absolute upper-left X/{x=$4} /Absolute upper-left Y/{y=$4} /Width:/{w=$2} /Height:/{h=$2} END{print x, y, w, h}')
read -r sx sy swid sh <<<"$geom"
# Вкладка «Цвета» (третья в строке вкладок настроек).
xdotool mousemove $((sx + 176)) $((sy + 15)) click 1
sleep 1
# Выпадающий список тем: строки идут по 22-24 px (зависит от кегля темы
# Fyne), поэтому пункт GOST ищем САМОЙ ПРОВЕРКОЙ: после каждого тапа
# смотрим цвет образца предпросмотра («cterm preview», левый верх
# страницы «Цвета») - у GOST он светлый (бумага #efe3cf), у тёмной темы
# почти чёрный. Такой перебор не зависит от точного шага строк и от
# порядка тем в списке.
preview_lum() {
	local f=$tmp/preview.png
	snap "$f" "$sw"
	read -r r g b <<<"$(pixel "$f" 200 120)"
	echo $(( (299 * r + 587 * g + 114 * b) / 1000 ))
}
picked=0
for row in 56 80 104 128 152 176 200 224 248 272; do
	# открыть список (если уже открыт - закрылся; открываем снова)
	xdotool mousemove $((sx + 310)) $((sy + 48)) click 1
	sleep 0.7
	xdotool mousemove $((sx + 138)) $((sy + row)) click 1
	sleep 0.8
	if [ "$(preview_lum)" -ge 150 ]; then
		picked=1
		break
	fi
done
[ "$picked" -eq 1 ] || {
	echo "FAIL: не удалось выбрать тему GOST в списке тем"
	exit 1
}
# «ОК» - крайняя справа кнопка нижней строки: применяет тему и ЗАКРЫВАЕТ
# настройки. Кликаем до закрытия (первый клик может уйти в ещё открытый
# список тем), иначе снимок главного окна окажется перекрыт окном настроек
# и измерение будет не о том.
settings_open() {
	local w
	for w in $(xdotool search --pid "$cpid" 2>/dev/null); do
		[ "$w" = "$win" ] || return 0
	done
	return 1
}
for _ in 1 2 3 4; do
	xdotool mousemove $((sx + swid - 16)) $((sy + sh - 18)) click 1
	sleep 1.2
	settings_open || break
done
if settings_open; then
	echo "FAIL: окно настроек не закрылось (тему применить не удалось)"
	exit 1
fi
sleep 1.5
snap "$tmp/after.png" "$win"

# Пустое место панели вкладок: две вкладки занимают ~200 px слева.
read -r pr pg pb <<<"$(pixel "$tmp/after.png" 700 10)"
read -r tr tg tb <<<"$(pixel "$tmp/after.png" 200 200)"

lum() { echo $(( (299 * $1 + 587 * $2 + 114 * $3) / 1000 )); }
bl=$(lum "$pr" "$pg" "$pb")
tl=$(lum "$tr" "$tg" "$tb")
printf 'панель вкладок: RGB(%s,%s,%s) яркость %s; терминал: RGB(%s,%s,%s) яркость %s\n' \
	"$pr" "$pg" "$pb" "$bl" "$tr" "$tg" "$tb" "$tl"

[ "$bl" -ge 150 ] || bad "фон панели вкладок не перекрасился (тёмный, яркость $bl)"
[ "$tl" -ge 150 ] || bad "фон терминала не светлый (яркость $tl)"
d1=$(( bl > tl ? bl - tl : tl - bl ))
[ "$d1" -le 12 ] || bad "фон панели и терминала различаются на $d1 (панель — цвет прежней темы)"
[ "$fail" -eq 0 ] && ok "тема на ходу: панель вкладок и терминал одного (светлого) фона"

exit "$fail"
