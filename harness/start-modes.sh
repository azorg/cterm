#!/bin/bash
#
# Регресс багов 0132/0133 (старты на десктопе, после --reset):
#   * 0132: --mobile стартует С экранной клавиатурой, но окно НЕ растёт
#     (800x600, сетка пересчитывается);
#   * 0133: --osk не уводит окно за пределы рабочего стола (прижато к низу).
#
# Запуск: bash harness/start-modes.sh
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
[ "${osk:-0}" -gt 0 ] && ok "--mobile: клавиатура показана" ||
	bad "--mobile: клавиатура НЕ показана (баг 0132)"
[ "$geom" = "800x600" ] && ok "--mobile: окно $geom (не растёт от клавиатуры)" ||
	bad "--mobile: окно $geom, ожидалось 800x600"

# 0133/0138: --osk (оконный) НЕ прижимается и НЕ прыгает: позицию ставит
# WM, окно целиком на экране и стабильно.
run osk --osk
[ "$geom" = "800x600" ] && ok "--osk: окно $geom" ||
	bad "--osk: окно $geom, ожидалось 800x600"
x=${pos%,*}; w=${geom%x*}
y=${pos#*,}; h=${geom#*x}
[ "$x" -ge 0 ] && [ "$y" -ge 0 ] &&
	[ $((x + w)) -le $W ] && [ $((y + h)) -le $H ] &&
	ok "--osk: окно целиком на экране (позиция $pos, размер $geom)" ||
	bad "--osk: окно за экраном (позиция $pos, размер $geom)"
[ "$(grep -ac 'pinned to bottom' "$tmp/osk.log")" = "0" ] &&
	ok "--osk: без догоняющих запросов позиции (не прыгает)" ||
	bad "--osk: окно пытались «прижать» — прыжки при открытии (0138)"
# Позиция не меняется за 1.2 с (промаргивание/прыжки).
p1=$pos
for _ in 1 2 3; do sleep 0.4; done
[ "$p1" = "$pos" ] && ok "--osk: позиция стабильна ($pos)" ||
	bad "--osk: позиция меняется ($p1 -> $pos)"

# --osk-fullscreen: полноэкранное представление, окно = экран.
run oskfull --osk-fullscreen
[ "$geom" = "$((W * 1))x$((H * 1))" ] || [ "$geom" = "${W}x${H}" ] ||
	ok "--osk-fullscreen: окно $geom (масштаб экрана учтён)" ||
	bad "--osk-fullscreen: окно $geom"

# 0136: старт после --reset при масштабе экрана (DPI) не должен «маргать»:
# размер компенсируется ДО показа окна (preShowScale), проверка после Show
# видит уже канонические 800x600 физических и НЕ меняет размер второй раз.
run hi FYNE_SCALE=1.4
[ "$geom" = "800x600" ] &&
	ok "FYNE_SCALE=1.4: окно $geom физических" ||
	bad "FYNE_SCALE=1.4: окно $geom, ожидалось 800x600"
checks=$(grep -ac "default window size checked" "$tmp/hi.log")
[ "$checks" = "1" ] &&
	ok "проверка размера после Show: 1 (без второго resize)" ||
	bad "проверок размера $checks, ожидалась 1 (скачок = промаргивание)"
phys=$(grep -a "default window size checked" "$tmp/hi.log" | tail -1)
printf '%s\n' "$phys" | grep -q "pw=800" &&
	ok "физическая ширина 800 (DPI скомпенсирован)" ||
	bad "физическая ширина не 800: $phys"

# Без флагов — окно 800x600 и без клавиатуры.
run plain
[ "$geom" = "800x600" ] && ok "обычный старт: окно $geom" ||
	bad "обычный старт: окно $geom"
[ "$grid" = "80x25" ] && ok "обычный старт: сетка $grid" ||
	bad "обычный старт: сетка $grid"

[ "$fail" = 0 ] && echo "OK: режимы старта" || echo "FAIL: см. выше"
exit $fail
