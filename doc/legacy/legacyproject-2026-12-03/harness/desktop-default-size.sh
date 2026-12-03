#!/bin/bash
# File: "desktop-default-size.sh"
#
# Первый запуск на десктопе (запрос пользователя 2026.11.22): главное окно
# 800x600 при сетке 80x25 знаков; явные размеры (-g) и полный экран (-F)
# главнее; оконный --mobile на десктопе масштаб шрифта не меняет.
#
# Запуск: bash cterm/harness/desktop-default-size.sh
set -u
ROOT=$(cd "$(dirname "$0")/../.." && pwd)
BIN=$ROOT/bin/cterm
DISP=:141

tmp=$(mktemp -d)
xpid=""
pids=""
cleanup() {
	for p in $pids; do kill "$p" 2>/dev/null; done
	[ -n "$xpid" ] && kill "$xpid" 2>/dev/null
	rm -rf "$tmp"
}
trap cleanup EXIT

Xvfb $DISP -screen 0 1600x1000x24 >/dev/null 2>&1 &
xpid=$!
sleep 1
export DISPLAY=$DISP

fail=0
ok() { printf 'OK: %s\n' "$*"; }
bad() { printf 'FAIL: %s\n' "$*"; fail=1; }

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
[ "$geom" = "800x600" ] && ok "first start: window $geom" ||
	bad "first start: window $geom, expected 800x600"
[ "$grid" = "80x25" ] && ok "default grid: $grid columns" ||
	bad "grid $grid, expected 80x25"
[ "$scale" = "1 12" ] && ok "default scale/font size: $scale" ||
	bad "scale/font size $scale, expected "1 12""

# Масштаб экрана (DPI) не должен «раздувать» окно: при FYNE_SCALE=1.4
# канонические 800x600 остаются 800x600 ФИЗИЧЕСКИХ пикселей, сетка 80x25
# (Fyne меряет в логических единицах - компенсация в fixDefaultSize).
FYNE_SCALE=1.4 run hidpi
[ "$geom" = "800x600" ] &&
	ok "FYNE_SCALE=1.4: window $geom physical (DPI compensation)" ||
	bad "FYNE_SCALE=1.4: window $geom, expected 800x600 physical"
[ "$grid" = "80x25" ] && ok "FYNE_SCALE=1.4: grid $grid" ||
	bad "FYNE_SCALE=1.4: grid $grid, expected 80x25"

run geometry -g 100x30
[ "$grid" = "100x30" ] && ok "-g 100x30 takes precedence: $grid" ||
	bad "-g 100x30 gave $grid"

base_scale=$scale
run fullscreen -F
[ "$geom" = "1600x1000" ] && ok "-F maximizes to fullscreen: $geom" ||
	bad "-F gave $geom"
[ "$scale" = "$base_scale" ] &&
	ok "-F: font size matches the 800x600 window ($scale)" ||
	bad "-F: font size $scale, was $base_scale in the 800x600 window"

run mobile --mobile
[ "$geom" = "800x600" ] && ok "--mobile without fullscreen: window $geom" ||
	bad "--mobile without fullscreen: window $geom, expected 800x600"
[ "$grid" = "80x25" ] && ok "--mobile without fullscreen: grid $grid" ||
	bad "--mobile without fullscreen: grid $grid, expected 80x25"
[ "$scale" = "$base_scale" ] && ok "--mobile without fullscreen: font size $scale" ||
	bad "--mobile without fullscreen: font size $scale, expected $base_scale"

[ "$fail" = 0 ] && echo "OK: default window sizes" || echo "FAIL: see above"
exit $fail
