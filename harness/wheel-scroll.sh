#!/bin/bash
#
# Стенд бага 0215: ШАГ КОЛЕСА МЫШИ. Один щелчок колеса обязан листать
# историю терминала на WheelScrollLines строк (3, как в xfce4-terminal/VTE),
# а не на «дельту события, помноженную на три».
#
# Проверка без снимков и OCR: терминал печатает отладочную строку
# `fyneterm: wheel lines=N off=M` (FYNETERM_DEBUG=1), стенд щёлкает колесом
# через xdotool (кнопки 4/5 = вверх/вниз) и сверяет шаги:
#
#   1) один щелчок вверх   - lines=3, off=3;
#   2) ещё один            - lines=3, off=6;
#   3) два щелчка подряд   - off=0 (вниз тем же шагом);
#   4) вниз до края        - off остаётся 0 (история не уходит в минус).
#
# Стенд же ловит дрейф единиц Fyne: wheelNotch (25) сверяется с реальной
# дельтой `wheel dy=...` в журнале. Если Fyne поменяет scrollSpeed или
# GLFW начнёт отдавать другую величину на щелчок, стенд упадёт и напомнит
# пересчитать pkg/fyneterm/wheel_notch*.go.
#
# Скрипт поднимает СВОЙ X-сервер и снимает только свои процессы
# (AGENTS.md: чужой дисплей/WM не трогать).
#
# Запуск: bash harness/wheel-scroll.sh [--keep]
# Требуется: Xvfb, xdotool.
set -u
ROOT=$(cd "$(dirname "$0")/.." && pwd)
BIN=${CTERM_BIN:-$ROOT/bin/cterm}
W=800
H=600
STEPS=3            # WheelScrollLines: строк истории за один щелчок
X=400              # точка колеса: область терминала
Y=200

tmp=$(mktemp -d)
KEEP=${1:-}
xpid=""
cpid=""
win=""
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
	echo "FAIL: нет $BIN (соберите: make cterm)" >&2
	exit 2
}
for tool in Xvfb xdotool xdpyinfo; do
	command -v "$tool" >/dev/null 2>&1 || {
		echo "skip: нет $tool"
		exit 0
	}
done

# start_xvfb - свой X-сервер на свободном дисплее.
start_xvfb() {
	local d
	for d in $(seq 138 160); do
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

# Команда сеанса: много строк истории, чтобы было что листать.
CMD=$tmp/cmd.sh
{
	echo '#!/bin/bash'
	echo 'for i in $(seq 1 400); do echo line-$i; done'
	echo 'sleep 600'
} >"$CMD"
chmod +x "$CMD"

# start_app - запуск cterm с изолированными каталогами состояния и
# отладочной печатью колеса.
start_app() {
	setsid env XDG_CONFIG_HOME="$tmp/cfg" XDG_STATE_HOME="$tmp/state" \
		FYNETERM_DEBUG=1 \
		"$BIN" --scrollbar off -e "$CMD" >"$tmp/app.log" 2>&1 &
	cpid=$!
	win=""
	for _ in $(seq 1 150); do
		win="$(xdotool search --pid "$cpid" 2>/dev/null | head -1)"
		[ -n "$win" ] && break
		sleep 0.1
	done
	[ -n "$win" ] || {
		bad "окно cterm не найдено (см. $tmp/app.log)"
		return 1
	}
	xdotool windowfocus --sync "$win" 2>/dev/null
	xdotool windowmove "$win" 0 0 2>/dev/null
	# Клик по терминалу: Fyne ставит фокус виджета, и колесо попадает
	# в него, а не в контейнер вкладок.
	xdotool mousemove "$X" "$Y" click 1 2>/dev/null
	sleep 2
	return 0
}

# wheel <кнопка> <сколько> - щелчки колеса (4 - вверх, 5 - вниз).
wheel() {
	xdotool mousemove "$X" "$Y"
	xdotool click --repeat "$2" "$1"
	sleep 0.6
}

# last_off - последнее напечатанное смещение истории (строк).
last_off() {
	grep -o 'wheel lines=[-0-9]* off=[0-9]*' "$tmp/app.log" |
		tail -1 | sed 's/.*off=//'
}

# wheel_dy - дельта колеса из журнала (единицы Fyne), для сверки WheelNotch.
last_dy() {
	grep -o 'wheel dy=[-0-9.]*' "$tmp/app.log" | tail -1 | sed 's/.*=//'
}

start_xvfb || {
	bad "не удалось поднять Xvfb"
	exit 1
}
start_app || {
	echo "--- app.log ($tmp/app.log):"
	cat "$tmp/app.log"
	exit 1
}

# Дельты и шаг: один щелчок вверх.
wheel 4 1
dy=$(last_dy)
off=$(last_off)
printf 'wheel dy, off: %s, %s\n' "$dy" "$off"
[ -n "$off" ] || {
	bad "колесо не дошло до виджета (нет отладочной строки)"
	echo "--- app.log:"
	cat "$tmp/app.log"
	exit 1
}
[ "$off" = "$STEPS" ] &&
	ok "один щелчок = $STEPS строки (off=$off)" ||
	bad "один щелчок: ожидалось $STEPS, получено off=$off"
case "$dy" in
25 | 25.0) ok "дельта щелчка 25 единиц (WheelNotch)" ;;
*) bad "дельта щелчка $dy: сверить pkg/fyneterm/wheel_notch*.go" ;;
esac

# Второй щелчок: шаг тот же.
wheel 4 1
off=$(last_off)
[ "$off" = "$((STEPS * 2))" ] &&
	ok "второй щелчок: off=$off" ||
	bad "второй щелчок: ожидалось $((STEPS * 2)), получено off=$off"

# Вниз двумя щелчками: возврат к живому экрану.
wheel 5 2
off=$(last_off)
[ "$off" = "0" ] &&
	ok "два щелчка вниз вернули к живому экрану (off=0)" ||
	bad "вниз: ожидалось off=0, получено off=$off"

# Ниже нуля история не уходит.
wheel 5 3
off=$(last_off)
[ "$off" = "0" ] &&
	ok "край истории не уходит в минус (off=0)" ||
	bad "край истории: ожидалось off=0, получено off=$off"

if [ "$fail" != 0 ]; then
	echo "--- журнал: $tmp/app.log"
	[ "$KEEP" = "--keep" ] || echo "(для разбора: $0 --keep)"
	exit 1
fi
echo "PASS"
