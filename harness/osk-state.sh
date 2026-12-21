#!/usr/bin/env bash
# harness/osk-state.sh — e2e: клавиатура ВИДНА при сохранённом
# key-scale и остаётся видимой при изменении высоты клавиш (баги 0079/0080).
#
# Сценарий (Xvfb + xdotool + ImageMagick):
#   1. в состоянии приложения лежит osk.json с "key-scale": 0.53 (так
#      выглядит файл после того, как пользователь подстроил высоту клавиш);
#   2. запускаем `cterm --mobile --osk`: клавиатура должна быть ВИДНА
#      (нижняя полоса окна содержит клавиши, а не фон терминала), а в
#      журнале НЕ должно быть Fyne "Failed to focus object..." (баг 0168:
#      fyneosk зовёт onDone при первичной сборке панели до AttachTab);
#   3. дважды «уменьшить клавиши» (Ctrl+Alt+minus) — панель обязана
#      остасться видимой и пересчитанной (не «уехать» за край окна).
#
# До исправления шаг 2 давал пустую нижнюю полосу (высота панели считалась
# по неизвестной ширине), а после изменения высоты клавиш панель
# обрезалась — то есть ни настроек, ни клавиатуры на планшете не было.
#
# Использование: harness/osk-state.sh
# Код возврата: 0 — клавиатура видна, 1 — дефект; без инструментов — skip.
set -uo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "$here/.." && pwd)"
bin="${CTERM_BIN:-$root/bin/cterm}"

for tool in Xvfb xdotool xwininfo import convert; do
	command -v "$tool" >/dev/null 2>&1 || {
		echo "skip: нет $tool"
		exit 0
	}
done
[ -x "$bin" ] || {
	echo "skip: нет $bin (соберите make cterm)"
	exit 0
}

tmp="$(mktemp -d)"
artifacts="$(mktemp -d "${TMPDIR:-/tmp}/cterm-osk-artifacts.XXXXXX")"
log="$tmp/cterm.log"
rc=0

cleanup() {
	[ -n "${pid:-}" ] && kill -- -"$pid" 2>/dev/null
	[ -n "${pid:-}" ] && kill "$pid" 2>/dev/null
	[ -n "${xvfb_pid:-}" ] && kill "$xvfb_pid" 2>/dev/null
	if [ "${rc:-1}" = 0 ]; then
		rm -rf -- "$artifacts"
	else
		echo "  артефакты: $artifacts" >&2
	fi
	rm -rf -- "$tmp"
}
trap cleanup EXIT INT TERM

for d in $(seq 80 100); do
	if DISPLAY=":$d" xdpyinfo >/dev/null 2>&1; then
		continue # дисплей уже занят (чей-то Xvfb) - не трогаем
	fi
	Xvfb ":$d" -screen 0 1400x900x24 >"$tmp/xvfb.log" 2>&1 &
	xvfb_pid=$!
	sleep 0.4
	if xdotool getdisplaygeometry >/dev/null 2>&1; then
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

mkdir -p "$tmp/cfg/cterm" "$tmp/state/cterm"
printf 'tabs:\n  confirm-close: false\n' >"$tmp/cfg/cterm/cterm.yaml"
# Состояние клавиатуры «после подстройки высоты клавиш» (баг 0079) и
# сохранённый пиксельный размер окна (как у пользователя, который уже
# работал с приложением: размер восстанавливается ДО первого Layout).
printf '{"language":"ru","key-scale":0.53}\n' \
	>"$tmp/state/cterm/osk.json"
printf 'width: 67\nheight: 31\npx-width: 675\npx-height: 800\n' \
	>"$tmp/state/cterm/window.yaml"

XDG_CONFIG_HOME="$tmp/cfg" XDG_STATE_HOME="$tmp/state" \
	LANG=ru_RU.UTF-8 setsid "$bin" --mobile --osk --position 10,10 \
	-log-level debug >"$log" 2>&1 &
pid=$!
main=""
for _ in $(seq 1 120); do
	main="$(xdotool search --pid "$pid" 2>/dev/null | head -1)"
	[ -n "$main" ] && break
	sleep 0.1
done
[ -n "$main" ] || {
	echo "FAIL: окно не появилось (см. $log)"
	exit 1
}
sleep 2

# Баг 0168: fyneosk.Panel.rebuild зовёт onDone (SetOnDone/refocus) уже при
# первичной SetLanguage - до AttachTab. Focus на ещё не вставленном tw
# даёт Fyne "Failed to focus object which is not part of the canvas'
# content..." (обычно две строки: создание панели и применение UIScale).
# Это не меняет окно, но засоряет журнал и означает неверный порядок
# инициализации; регресс - отсутствие таких строк.
focus_errors=$(grep -c 'Failed to focus object' "$log" 2>/dev/null || true)
if [ "$focus_errors" -ne 0 ]; then
	echo "FAIL: $focus_errors 'Failed to focus object' при старте с --osk (баг 0168)"
	grep 'Failed to focus object' "$log" | head -3 | sed 's/^/  /'
	rc=1
fi

# geom — геометрия окна: "X Y Ш В".
geom() {
	xwininfo -id "$main" 2>/dev/null | awk \
		'/Absolute upper-left X:/{x=$4}
		 /Absolute upper-left Y:/{y=$4}
		 /Width:/{w=$2} /Height:/{h=$2}
		 END{if (w) print x, y, w, h}'
}

# shot <файл> — снимок ТОЛЬКО окна приложения.
shot() {
	read -r x y w h <<<"$(geom)"
	import -window root "$tmp/root.png"
	convert "$tmp/root.png" -crop "${w}x${h}+${x}+${y}" +repage "$1"
}

# osk_visible — в нижней полосе окна есть клавиатура (яркие клавиши), а не
# фон терминала: средняя яркость и разброс заметно выше, чем у пустой
# полосы (у фона mean≈0.06, std≈0.01; у клавиш mean>0.15, std>0.08).
osk_visible() { # osk_visible <снимок> <высота окна>
	convert "$1" -crop "$(( $(identify -format '%w' "$1") ))x120+0+$(( $2 - 120 ))" \
		+repage -colorspace gray \
		-format '%[fx:mean] %[fx:standard_deviation]' info:
}

main_h=$(geom | awk '{print $4}')
shot "$tmp/start.png"
read -r mean std <<<"$(osk_visible "$tmp/start.png" "$main_h")"
echo "  старт: mean=$mean std=$std"
awk -v m="$mean" -v s="$std" 'BEGIN{exit !(m > 0.10 && s > 0.04)}' || {
	echo "FAIL: клавиатура не видна при старте с сохранённым key-scale" \
		"(снимок: $tmp/start.png)"
	cp "$tmp/start.png" "$artifacts/cterm-osk-start.png" 2>/dev/null
	rc=1
}

# Изменение высоты клавиш: панель обязана пересчитаться и остаться видимой.
xdotool windowfocus "$main" 2>/dev/null
xdotool mousemove 60 300 click 1 2>/dev/null
sleep 0.5
for i in 1 2; do
	xdotool key --window "$main" alt+shift+minus
	sleep 1
	shot "$tmp/step$i.png"
	read -r mean std <<<"$(osk_visible "$tmp/step$i.png" "$main_h")"
	echo "  клавиши -$i: mean=$mean std=$std"
	awk -v m="$mean" -v s="$std" 'BEGIN{exit !(m > 0.10 && s > 0.04)}' || {
		echo "FAIL: после уменьшения клавиш клавиатура пропала/обрезалась" \
			"(снимок: $tmp/step$i.png)"
		cp "$tmp/step$i.png" "$artifacts/cterm-osk-step$i.png" 2>/dev/null
		rc=1
	}
done

[ "$rc" = 0 ] && echo "OK: клавиатура видна при старте и после смены высоты клавиш"
exit "$rc"
