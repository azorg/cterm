#!/usr/bin/env bash
# harness/fullscreen.sh — e2e: F11 (полный экран) сохраняет признак
# fullscreen отдельно и НЕ меняет размер/позицию окна (баг 0057).
#
# Сценарий (Xvfb + xfwm4 + xdotool):
#   1. окно стартует 80x25, его двигают в (300,200);
#   2. F11 -> окно размером экрана; F11 -> прежний размер и позиция;
#   3. F11, затем выход из сеанса (exit) -> в window.yaml:
#      fullscreen: true, width: 80, height: 25, x: 300, y: 200;
#   4. перезапуск -> окно открывается полным экраном, F11 -> 80x25
#      в (300,200); после закрытия fullscreen отсутствует (false).
#
# Использование: harness/fullscreen.sh
# Код возврата: 0 — поведение верное, 1 — дефект; без инструментов — skip.
set -uo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "$here/.." && pwd)"
bin="${CTERM_BIN:-$root/bin/cterm}"

for tool in Xvfb xdotool xwininfo xdpyinfo xprop pgrep; do
	command -v "$tool" >/dev/null 2>&1 || {
		echo "skip: нет $tool"
		exit 0
	}
done
[ -x "$bin" ] || {
	echo "skip: нет $bin (соберите make cterm)"
	exit 0
}

# Полный экран и разворот ставит оконный менеджер: без него _NET_WM_STATE
# не работает. Свой xfwm4 поднимаем ВСЕГДА на СВОЁМ дисплее: чужой WM
# (рабочего стола или параллельной сессии) живёт на другом дисплее и
# проверку отменять не должен.
command -v xfwm4 >/dev/null 2>&1 || {
	echo "skip: нет xfwm4 (полный экран требует WM)"
	exit 0
}

tmp="$(mktemp -d)"
log="$tmp/cterm.log"
rc=0
wm_pid=""

cleanup() {
	[ -n "${pid:-}" ] && kill -- -"$pid" 2>/dev/null
	[ -n "${pid:-}" ] && kill "$pid" 2>/dev/null
	[ -n "${wm_pid:-}" ] && kill -- -"$wm_pid" 2>/dev/null
	[ -n "${wm_pid:-}" ] && kill "$wm_pid" 2>/dev/null
	[ -n "${xvfb_pid:-}" ] && kill "$xvfb_pid" 2>/dev/null
	rm -rf "$tmp"
}
trap cleanup EXIT INT TERM

for d in $(seq 90 110); do
	if DISPLAY=":$d" xdpyinfo >/dev/null 2>&1; then
		continue # дисплей уже занят (чей-то Xvfb) - не трогаем
	fi
	Xvfb ":$d" -screen 0 1600x1000x24 >"$tmp/xvfb.log" 2>&1 &
	xvfb_pid=$!
	sleep 0.4
	if xdpyinfo -display ":$d" >/dev/null 2>&1; then
		DISPLAY=":$d"
		export DISPLAY
		break
	fi
	kill "$xvfb_pid" 2>/dev/null
	xvfb_pid=""
done
[ -n "${xvfb_pid:-}" ] || {
	echo "FAIL: не удалось запустить Xvfb"
	exit 1
}
# Свой WM - в отдельной сессии (setsid): xfwm4 раздваивается, и снятие
# только PID оставляло бы его копию на нашем дисплее после прогона.
setsid xfwm4 >"$tmp/wm.log" 2>&1 &
wm_pid=$!
sleep 0.6

mkdir -p "$tmp/cfg/cterm" "$tmp/state"
printf 'tabs:\n  confirm-close: false\n' >"$tmp/cfg/cterm/cterm.yaml"
state="$tmp/state/cterm/window.yaml"

start_app() { # start_app <журнал>
	XDG_CONFIG_HOME="$tmp/cfg" XDG_STATE_HOME="$tmp/state" \
		setsid "$bin" -g 80x25 -log-level debug >"$1" 2>&1 &
	pid=$!
	for _ in $(seq 1 120); do
		main="$(xdotool search --pid "$pid" 2>/dev/null | head -1)"
		[ -n "$main" ] && { sleep 1; return 0; }
		sleep 0.1
	done
	echo "FAIL: окно не появилось (см. $1)"
	return 1
}

# geom — фактическая геометрия окна: "ШxВ".
geom() {
	xwininfo -id "$main" 2>/dev/null | awk \
		'/Width:/{w=$2} /Height:/{h=$2} END{if (w) print w"x"h}'
}

# pos — позиция окна: "X,Y".
pos() {
	xwininfo -id "$main" 2>/dev/null | awk \
		'/Absolute upper-left X:/{x=$4}
		 /Absolute upper-left Y:/{y=$4} END{if (x != "") print x","y}'
}

# same — сравнение геометрии с допуском 2 px.
same() {
	[ "$1" = "$2" ] || {
		awk -v a="$1" -v b="$2" 'BEGIN{
			split(a, x, "x"); split(b, y, "x");
			exit !(x[1]-y[1] <= 2 && y[1]-x[1] <= 2 &&
			       x[2]-y[2] <= 2 && y[2]-x[2] <= 2)}' && return 0
		return 1
	}
}

# exit_session завершает программу в терминале (сохранение состояния).
exit_session() {
	xdotool type --window "$main" exit
	xdotool key --window "$main" Return
	for _ in $(seq 1 100); do
		kill -0 "$pid" 2>/dev/null || return 0
		sleep 0.1
	done
	return 1
}

echo "== e2e: F11 и геометрия окна"
start_app "$log" || exit 1
xdotool windowmove "$main" 300 200 2>/dev/null
sleep 1.2
before="$(geom)"
before_pos="$(pos)"
echo "  старт: $before @$before_pos"

xdotool key --window "$main" F11
sleep 1.5
full="$(geom)"
echo "  F11: $full"
same "$full" "$before" && {
	echo "FAIL: F11 не развернул окно на весь экран"
	rc=1
}

xdotool key --window "$main" F11
sleep 2
back="$(geom)"
echo "  F11 обратно: $back (ожидалось $before)"
same "$back" "$before" || {
	echo "FAIL: размер окна не вернулся к прежнему"
	rc=1
}
back_pos="$(pos)"
[ "$back_pos" = "$before_pos" ] || {
	echo "FAIL: позиция окна не вернулась ($before_pos -> $back_pos)"
	rc=1
}

# Закрытие В ПОЛНОМ ЭКРАНЕ: в состоянии - fullscreen отдельно, а размер и
# позиция - значения ДО разворота.
xdotool key --window "$main" F11
sleep 1.5
exit_session || {
	echo "FAIL: приложение не завершилось"
	rc=1
}
if [ -f "$state" ]; then
	echo "  window.yaml:"
	sed 's/^/    /' "$state"
	grep -q 'fullscreen: true' "$state" || {
		echo "FAIL: fullscreen не сохранён отдельным признаком"
		rc=1
	}
	grep -q 'width: 80' "$state" && grep -q 'height: 25' "$state" || {
		echo "FAIL: сохранён размер экрана, а не размер до F11"
		rc=1
	}
else
	echo "FAIL: файл состояния не создан ($state)"
	rc=1
fi

# Перезапуск: окно открывается полным экраном и по F11 возвращает
# сохранённую геометрию обычного окна.
start_app "$log.2" || exit 1
restored="$(geom)"
echo "  перезапуск: $restored (ожидался полный экран)"
same "$restored" "$before" && {
	echo "FAIL: окно не восстановило полный экран из состояния"
	rc=1
}
xdotool key --window "$main" F11
sleep 2
after="$(geom)"
echo "  F11 после перезапуска: $after (ожидалось $before)"
same "$after" "$before" || {
	echo "FAIL: геометрия до F11 не восстановлена из состояния"
	rc=1
}
exit_session || true
if [ -f "$state" ] && grep -q 'fullscreen: true' "$state"; then
	echo "FAIL: после выхода из полного экрана fullscreen остался true"
	rc=1
fi

# Разворот WM -> F11 -> F11 (баг 0029): окно остаётся РАЗВЁРНУТЫМ, и
# терминал заполняет его целиком. До фикса приложение навязывало размер
# обычного окна, WM его отвергал (окно развёрнуто), канва сжималась -
# свободная область оставалась мусором прежнего кадра.
echo "== e2e: F11 из развёрнутого окна (WM maximize)"
# Состояние после предыдущего этапа хранит fullscreen: true - иначе новый
# запуск откроется сразу полным экраном, и развернуть окно нечем.
rm -f "$state"
start_app "$log.max" || exit 1
xdotool windowmove "$main" 300 200 2>/dev/null
sleep 1
tool_x=$(xwininfo -id "$main" | awk '/Absolute upper-left X:/{print $4}')
tool_y=$(xwininfo -id "$main" | awk '/Absolute upper-left Y:/{print $4}')
tool_w=$(xwininfo -id "$main" | awk '/Width:/{print $2}')
# Кнопка разворота в заголовке xfwm4 - слева от крестика (тема по
# умолчанию: 29 px от правого края клиента, 12 px выше него).
xdotool mousemove "$((tool_x + tool_w - 29))" "$((tool_y - 12))" click 1
sleep 1.2
if ! xprop -id "$main" _NET_WM_STATE 2>/dev/null |
	grep -q 'MAXIMIZED' ; then
	echo "  skip: WM не развернул окно кнопкой заголовка"
else
	echo "  развёрнуто: $(geom)"
	# Журнал в ANSI-цветах: перед разбором снимаем escape-последовательности.
	count80() {
		sed 's/\x1b\[[0-9;]*m//g' "$log.max" 2>/dev/null |
			grep -c 'resize cols=80 rows=25' || true
	}
	before80=$(count80)
	# Клавиши - настоящими событиями X (XTEST): синтетические XSendEvent
	# после разворота до клавиатуры GLFW не доходят.
	xdotool windowactivate --sync "$main" 2>/dev/null
	xdotool key F11
	sleep 1.5
	xdotool key F11
	sleep 2
	after80=$(count80)
	echo "  F11 обратно: $(geom), resize80 $before80 -> $after80"
	if [ "$after80" -gt "$before80" ]; then
		echo "FAIL: после F11 канва сжалась до обычного окна (мусор)"
		rc=1
	fi
	xprop -id "$main" _NET_WM_STATE 2>/dev/null | grep -q 'MAXIMIZED' || {
		echo "FAIL: после F11 окно потеряло разворот"
		rc=1
	}
	last_resize=$(sed 's/\x1b\[[0-9;]*m//g' "$log.max" |
		grep 'terminal resize' | tail -1)
	case "$last_resize" in
	*'cols=80 rows=25'*)
		echo "FAIL: терминал остался размером обычного окна"
		rc=1
		;;
	esac
fi
exit_session || true

if [ "$rc" -eq 0 ]; then
	echo "OK: F11 сохраняет признак fullscreen и геометрию до разворота"
fi
exit "$rc"

