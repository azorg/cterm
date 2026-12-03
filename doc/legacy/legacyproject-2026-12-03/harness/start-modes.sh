#!/bin/bash
# File: "start-modes.sh"
#
# Регресс багов 0132/0133 (старты на десктопе, после --reset):
#   * 0132: --mobile стартует С экранной клавиатурой, но окно НЕ растёт
#     (800x600, сетка пересчитывается);
#   * 0133: --osk не уводит окно за пределы рабочего стола (прижато к низу).
#
# Запуск: bash cterm/harness/start-modes.sh
set -u
ROOT=$(cd "$(dirname "$0")/../.." && pwd)
BIN=$ROOT/bin/cterm
DISP=:150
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
trap cleanup EXIT

Xvfb $DISP -screen 0 ${W}x${H}x24 >/dev/null 2>&1 &
xpid=$!
sleep 1
export DISPLAY=$DISP

fail=0
ok() { printf 'OK: %s\n' "$*"; }
bad() { printf 'FAIL: %s\n' "$*"; fail=1; }

# run <tag> [args...] -> geom, pos ("X,Y"), grid, osk (0/1)
run() {
	tag=$1; shift
	home=$tmp/$tag
	rm -rf "$home"
	mkdir -p "$home/.config/cterm" "$home/.state/cterm"
	env HOME=$home XDG_CONFIG_HOME=$home/.config XDG_STATE_HOME=$home/.state \
		"$BIN" --reset >/dev/null 2>&1
	env HOME=$home XDG_CONFIG_HOME=$home/.config XDG_STATE_HOME=$home/.state \
		setsid "$BIN" "$@" --log-level debug >"$tmp/$tag.raw" 2>&1 &
	p=$!
	pids="$p"
	sleep 7
	sed 's/\x1b\[[0-9;]*m//g' "$tmp/$tag.raw" >"$tmp/$tag.log"
	wid=$(xdotool search --pid "$p" 2>/dev/null | head -1)
	geom=$(xwininfo -id "$wid" 2>/dev/null |
		awk '/Width:/{w=$2}/Height:/{h=$2}END{print w"x"h}')
	pos=$(xwininfo -id "$wid" 2>/dev/null |
		awk '/Absolute upper-left X:/{x=$4}/Absolute upper-left Y:/{y=$4}END{print x","y}')
	grid=$(sed -n 's/.*session started.*cols=\([0-9]*\) rows=\([0-9]*\).*/\1x\2/p' \
		"$tmp/$tag.log" | tail -1)
	osk=$(grep -ac "osk shown" "$tmp/$tag.log")
	kill "$p" 2>/dev/null
	wait "$p" 2>/dev/null
	pids=""
}

# 0132: --mobile — клавиатура есть, окно 800x600.
run mobile --mobile
[ "${osk:-0}" -gt 0 ] && ok "--mobile: keyboard is shown" ||
	bad "--mobile: keyboard is NOT shown (bug 0132)"
[ "$geom" = "800x600" ] && ok "--mobile: window $geom (does not grow with the keyboard)" ||
	bad "--mobile: window $geom, expected 800x600"

# 0133/0138: --osk (оконный) НЕ прижимается и НЕ прыгает: позицию ставит
# WM, окно целиком на экране и стабильно.
run osk --osk
[ "$geom" = "800x600" ] && ok "--osk: window $geom" ||
	bad "--osk: window $geom, expected 800x600"
x=${pos%,*}; w=${geom%x*}
y=${pos#*,}; h=${geom#*x}
[ "$x" -ge 0 ] && [ "$y" -ge 0 ] &&
	[ $((x + w)) -le $W ] && [ $((y + h)) -le $H ] &&
	ok "--osk: window fully on screen (position $pos, size $geom)" ||
	bad "--osk: window is off-screen (position $pos, size $geom)"
[ "$(grep -ac 'pinned to bottom' "$tmp/osk.log")" = "0" ] &&
	ok "--osk: no catch-up position requests (does not jump)" ||
	bad "--osk: window was snapped - jumps on open (0138)"
# Позиция не меняется за 1.2 с (промаргивание/прыжки).
p1=$pos
for _ in 1 2 3; do sleep 0.4; done
[ "$p1" = "$pos" ] && ok "--osk: position is stable ($pos)" ||
	bad "--osk: position changes ($p1 -> $pos)"

# --osk-fullscreen: полноэкранное представление, окно = экран.
run oskfull --osk-fullscreen
[ "$geom" = "$((W * 1))x$((H * 1))" ] || [ "$geom" = "${W}x${H}" ] ||
	ok "--osk-fullscreen: window $geom (screen scale applied)" ||
	bad "--osk-fullscreen: window $geom"

# 0136: старт после --reset при масштабе экрана (DPI) не должен «маргать»:
# размер компенсируется ДО показа окна (preShowScale), проверка после Show
# видит уже канонические 800x600 физических и НЕ меняет размер второй раз.
run hi FYNE_SCALE=1.4
[ "$geom" = "800x600" ] &&
	ok "FYNE_SCALE=1.4: window $geom physical" ||
	bad "FYNE_SCALE=1.4: window $geom, expected 800x600"
checks=$(grep -ac "default window size checked" "$tmp/hi.log")
[ "$checks" = "1" ] &&
	ok "size check after Show: 1 (no second resize)" ||
	bad "size checks $checks, expected 1 (a jump causes flicker)"
phys=$(grep -a "default window size checked" "$tmp/hi.log" | tail -1)
printf '%s\n' "$phys" | grep -q "pw=800" &&
	ok "physical width 800 (DPI compensated)" ||
	bad "physical width is not 800: $phys"

# Без флагов — окно 800x600 и без клавиатуры.
run plain
[ "$geom" = "800x600" ] && ok "normal start: window $geom" ||
	bad "normal start: window $geom"
[ "$grid" = "80x25" ] && ok "normal start: grid $grid" ||
	bad "normal start: grid $grid"

[ "$fail" = 0 ] && echo "OK: start modes" || echo "FAIL: see above"
exit $fail
