#!/bin/bash
#
# Первый запуск на десктопе (запрос пользователя 2026.11.22): главное окно
# 800x600 при сетке 80x25 знаков; явные размеры (-g) и полный экран (-F)
# главнее; оконный --mobile на десктопе масштаб шрифта не меняет.
#
# Запуск: bash harness/desktop-default-size.sh
set -u
ROOT=$(cd "$(dirname "$0")/.." && pwd)
BIN=${CTERM_BIN:-$ROOT/bin/cterm}
W=1600
H=1000

tmp=$(mktemp -d)
xpid=""
pids=""
cleanup() {
	for p in $pids; do kill "$p" 2>/dev/null; done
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

fail=0
ok() { printf 'OK: %s\n' "$*"; }
bad() { printf 'FAIL: %s\n' "$*"; fail=1; }

[ -x "$BIN" ] || {
	echo "skip: нет $BIN (соберите make)"
	exit 0
}
for tool in Xvfb xdotool xdpyinfo xwininfo; do
	command -v "$tool" >/dev/null 2>&1 || {
		echo "skip: нет $tool"
		exit 0
	}
done

# run <tag> [args...] -> geom ("WxH"), grid ("CxR"), scale, pt
# DPI-масштаб задаётся переменной FYNE_SCALE в окружении вызова.
run() {
	tag=$1; shift
	home=$tmp/$tag
	mkdir -p "$home/.config/cterm" "$home/.state/cterm"
	printf 'tabs:\n  confirm-close: false\n' >"$home/.config/cterm/cterm.yaml"
	env HOME=$home XDG_CONFIG_HOME=$home/.config XDG_STATE_HOME=$home/.state \
		setsid "$BIN" "$@" >"$tmp/$tag.raw" 2>&1 &
	p=$!
	pids="$p"
	sleep 5
	sed 's/\x1b\[[0-9;]*m//g' "$tmp/$tag.raw" >"$tmp/$tag.log"
	wid=$(xdotool search --pid "$p" 2>/dev/null | head -1)
	geom=$(xwininfo -id "$wid" 2>/dev/null |
		awk '/Width:/{w=$2}/Height:/{h=$2}END{print w"x"h}')
	grid=$(sed -n 's/.*session started.*cols=\([0-9]*\) rows=\([0-9]*\).*/\1x\2/p' \
		"$tmp/$tag.log" | tail -1)
	scale=$(sed -n 's/.*ui scale scale=\([0-9.]*\) font_pt=\([0-9.]*\).*/\1 \2/p' \
		"$tmp/$tag.log" | tail -1)
	kill "$p" 2>/dev/null
	wait "$p" 2>/dev/null
	pids=""
}

# После --reset (свежая конфигурация и без состояния окна): 800x600, 80x25.
reset_home=$tmp/first
mkdir -p "$reset_home/.config/cterm" "$reset_home/.state/cterm"
printf 'window:\n  width: 132\n  height: 43\nui:\n  scale: 2.0\n' \
	>"$reset_home/.config/cterm/cterm.yaml"
printf 'width: 132\nheight: 43\npx-width: 1400\npx-height: 900\n' \
	>"$reset_home/.state/cterm/window.yaml"
env HOME=$reset_home XDG_CONFIG_HOME=$reset_home/.config \
	XDG_STATE_HOME=$reset_home/.state "$BIN" --reset >/dev/null 2>&1

run first
[ "$geom" = "800x600" ] && ok "первый запуск: окно $geom" ||
	bad "первый запуск: окно $geom, ожидалось 800x600"
[ "$grid" = "80x25" ] && ok "сетка по умолчанию: $grid знаков" ||
	bad "сетка $grid, ожидалось 80x25"
[ "$scale" = "1 12" ] && ok "масштаб/кегль по умолчанию: $scale" ||
	bad "масштаб/кегль $scale, ожидалось «1 12»"

# Масштаб экрана (DPI) не должен «раздувать» окно: при FYNE_SCALE=1.4
# канонические 800x600 остаются 800x600 ФИЗИЧЕСКИХ пикселей, сетка 80x25
# (Fyne меряет в логических единицах - компенсация в fixDefaultSize).
FYNE_SCALE=1.4 run hidpi
[ "$geom" = "800x600" ] &&
	ok "FYNE_SCALE=1.4: окно $geom физических (компенсация DPI)" ||
	bad "FYNE_SCALE=1.4: окно $geom, ожидалось 800x600 физических"
[ "$grid" = "80x25" ] && ok "FYNE_SCALE=1.4: сетка $grid" ||
	bad "FYNE_SCALE=1.4: сетка $grid, ожидалось 80x25"

run geometry -g 100x30
[ "$grid" = "100x30" ] && ok "-g 100x30 главнее: $grid" ||
	bad "-g 100x30 дал $grid"

base_scale=$scale
run fullscreen -F
[ "$geom" = "1600x1000" ] && ok "-F разворачивает на весь экран: $geom" ||
	bad "-F дал $geom"
[ "$scale" = "$base_scale" ] &&
	ok "-F: кегль тот же, что в окне 800x600 ($scale)" ||
	bad "-F: кегль $scale, а в окне 800x600 был $base_scale"

run mobile --mobile
[ "$geom" = "800x600" ] && ok "--mobile без fullscreen: окно $geom" ||
	bad "--mobile без fullscreen: окно $geom, ожидалось 800x600"
[ "$grid" = "80x25" ] && ok "--mobile без fullscreen: сетка $grid" ||
	bad "--mobile без fullscreen: сетка $grid, ожидалось 80x25"
[ "$scale" = "$base_scale" ] && ok "--mobile без fullscreen: кегль $scale" ||
	bad "--mobile без fullscreen: кегль $scale, ожидалось $base_scale"

[ "$fail" = 0 ] && echo "OK: размеры окна по умолчанию" || echo "FAIL: см. выше"
exit $fail
