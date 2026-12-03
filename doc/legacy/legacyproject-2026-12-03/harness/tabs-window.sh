#!/usr/bin/env bash
# cterm/harness/tabs-window.sh — e2e-проверка: операции с вкладками не
# должны менять размер окна (регресс бага 0024).
#
# Сценарий (Xvfb + xdotool):
#   1. запускаем bin/cterm с оболочкой в окне 80x25;
#   2. запоминаем геометрию окна (xwininfo);
#   3. Ctrl+Shift+T (новая вкладка) — панель появляется, окно НЕ меняется
#      (SPEC W11b: размер меняет только пользователь), но терминал отдаёт
#      панели строки;
#   4. Ctrl+PageUp/PageDown — размер НЕ меняется;
#   5. Ctrl+Shift+W (закрыть вкладку) — окно то же, строки возвращаются;
#   6. настройки (Ctrl+,) не двигают главное окно, в т.ч. из 2-й вкладки.
#
# Использование: cterm/harness/tabs-window.sh [КОЛxСТРОК]
# Код возврата: 0 — окно стабильно, 1 — «ползёт»/ошибка.
set -uo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "$here/../.." && pwd)"
bin="${CTERM_BIN:-$root/bin/cterm}"
grid="${1:-80x25}"

for tool in Xvfb xdotool xwininfo; do
	command -v "$tool" >/dev/null 2>&1 || {
		echo "skip: missing $tool"
		exit 0
	}
done
[ -x "$bin" ] || {
	echo "skip: $bin not found (build with make cterm)"
	exit 0
}

tmp="$(mktemp -d)"
log="$tmp/cterm.log"
rc=0

cleanup() {
	# Приложение запускается в отдельной СЕССИИ (setsid), поэтому снимаем
	# всю группу процессов: иначе дочерние оболочки (в т.ч. флуд-циклы
	# OSC-сценария) остаются сиротами и жгут процессор.
	if [ -n "${cterm_pid:-}" ]; then
		kill -- -"$cterm_pid" 2>/dev/null
		kill "$cterm_pid" 2>/dev/null
	fi
	[ -n "${xvfb_pid:-}" ] && kill "$xvfb_pid" 2>/dev/null
	rm -rf "$tmp"
}
trap cleanup EXIT

# settings_window_id - окно настроек (не главное окно приложения).
#
# Ищем по PID и исключаем главное окно: заголовок настроек переводится
# (SPEC Q9), искать по имени «Preferences - cterm» нельзя.
settings_window_id() {
	local w
	for w in $(xdotool search --pid "$cterm_pid" 2>/dev/null); do
		[ "$w" = "$main_win" ] && continue
		echo "$w"
		return
	done
}

# settings_geometry - геометрия окна настроек: "X,Y ШxВ".
settings_geometry() {
	local id
	id="$(settings_window_id)"
	[ -n "$id" ] || return 0
	xwininfo -id "$id" 2>/dev/null | awk '
		/Absolute upper-left X:/ {x=$4}
		/Absolute upper-left Y:/ {y=$4}
		/Width:/  {w=$2}
		/Height:/ {h=$2}
		END {if (w && h) print x","y" "w"x"h}'
}

# Размер окна приложения по X11 в пикселях: "ШxВ".
#
# Окно ищется по PID приложения (xdotool search --pid): WM_CLASS без
# оконного менеджера не выставляется, а заголовок программа меняет через
# OSC - на него опираться нельзя.
window_size() {
	local id="${main_win:-}"
	[ -n "$id" ] || return 0
	xwininfo -id "$id" 2>/dev/null | awk '
		/Width:/  {w=$2}
		/Height:/ {h=$2}
		END {if (w && h) print w"x"h}'
}

# start_app поднимает свой Xvfb: xvfb-run прячет PID приложения, а он нужен
# для поиска окна.
start_app() {
	# Свой Xvfb (xvfb-run прячет PID приложения, а он нужен для поиска
	# окна). Дисплей проверяется запуском: занятый или «залипший» номер
	# (lock-файл от прошлого прогона) пропускается.
	local display
	for display in $(seq 90 110); do
		Xvfb ":$display" -screen 0 1600x1000x24 >"$tmp/xvfb.log" 2>&1 &
		xvfb_pid=$!
		sleep 0.4
		if xdpyinfo -display ":$display" >/dev/null 2>&1; then
			DISPLAY=":$display"
			export DISPLAY
			break
		fi
		kill "$xvfb_pid" 2>/dev/null
		xvfb_pid=""
	done
	if [ -z "${xvfb_pid:-}" ]; then
		echo "FAIL: failed to start Xvfb"
		return 1
	fi

	# Подтверждение закрытия вкладки выключаем: диалог ждёт нажатия и
	# ломает сценарий (проверяется отдельно, SPEC U3 п.4).
	mkdir -p "$tmp/cfg/cterm"
	printf 'tabs:\n  confirm-close: false\n  compact: %s\n' \
		"${COMPACT:-false}" >"$tmp/cfg/cterm/cterm.yaml"
	XDG_CONFIG_HOME="$tmp/cfg" XDG_STATE_HOME="$tmp/state" \
		"$bin" -g "$grid" -log-level debug "$@" >"$log" 2>&1 &
	cterm_pid=$!
	# Главное окно запоминаем СРАЗУ (пока оно одно): при открытых
	# настройках xdotool search --pid вернёт и второе окно (баг 0028).
	for _ in $(seq 1 100); do
		main_win="$(xdotool search --pid "$cterm_pid" 2>/dev/null | head -1)"
		[ -n "$main_win" ] && [ -n "$(window_size)" ] && return 0
		sleep 0.1
	done
	echo "FAIL: window did not appear (see $log)"
	return 1
}

key() { xdotool key --clearmodifiers "$1" 2>/dev/null; sleep 0.6; }

check() { # check <этап> <ожидание: same|grow|shrink> <было>
	local stage="$1" expect="$2" before="$3" after
	after="$(window_size)"
	echo "  $stage: $before -> $after"
	# Пустой размер - не «совпало»: значит окно не найдено (проверка
	# должна падать, а не проходить вхолостую).
	if [ -z "$before" ] || [ -z "$after" ]; then
		echo "FAIL: $stage: failed to read window size"
		rc=1
		return
	fi
	case "$expect" in
	same)
		[ "$after" = "$before" ] || {
			echo "FAIL: $stage changed the window size (SPEC W11b: " \
				"only the user may change the size)"
			rc=1
		}
		;;
	esac
}

# bar_height - высота панели вкладок из журнала (отладочная строка
# "snap window ... bar=.."); пусто, если подгонки ещё не было.
bar_height() {
	sed 's/\x1b\[[0-9;]*m//g' "$log" 2>/dev/null |
		grep 'snap window' | tail -1 |
		sed -n 's/.*bar="{Width:[0-9.]* Height:\([0-9.]*\)}".*/\1/p'
}

# label_font_px - кегль подписи вкладок из журнала (отладочная строка
# "ui scale ... tab_label_px=.."); font_pt - кегль терминала в пунктах.
# Регресс бага 0122: подпись вкладки должна быть как шрифт терминала.
label_font_px() {
	sed 's/\x1b\[[0-9;]*m//g' "$log" 2>/dev/null |
		grep 'ui scale' | tail -1 |
		sed -n 's/.*tab_label_px=\([0-9.]*\).*/\1/p'
}

echo "== e2e: tabs and window size ($grid)"
start_app || exit 1
first="$(window_size)"
echo "  start: $first"

# Фокус в терминал и новая вкладка.
xdotool search --pid "$cterm_pid" windowactivate --sync 2>/dev/null
sleep 0.5
key "ctrl+shift+t"
check "новая вкладка" same "$first"
with_bar="$(window_size)"
bar_normal="$(bar_height)"
echo "  bar height (normal mode): ${bar_normal:-?} px"

# Кегль подписи вкладок = шрифт терминала в px (баг 0122): при 12 pt это
# 16 px, при 14 pt - 18.67 px. Сравниваем с допуском 0.5 px.
label_px="$(label_font_px)"
font_pt="$(sed 's/\x1b\[[0-9;]*m//g' "$log" 2>/dev/null |
	grep 'ui scale' | tail -1 |
	sed -n 's/.*font_pt=\([0-9.]*\).*/\1/p')"
echo "  tab label size: ${label_px:-?} px (terminal ${font_pt:-?} pt)"
if [ -n "$label_px" ] && [ -n "$font_pt" ]; then
	ok="$(awk -v a="$label_px" -v b="$font_pt" \
		'BEGIN { d = a - b * 96 / 72; if (d < 0) d = -d; print (d <= 0.5) ? 1 : 0 }')"
	if [ "$ok" != "1" ]; then
		echo "FAIL: tab label size $label_px px does not match the terminal font" \
			"$font_pt pt (expected $(awk -v b="$font_pt" \
			'BEGIN { printf "%.2f", b * 96 / 72 }') px, bug 0122)"
		rc=1
	fi
elif [ -n "$font_pt" ]; then
	echo "FAIL: log has no tab_label_px (bug 0122: tab label size" \
		"is not passed to the bar)"
	rc=1
fi

# Переключение туда-обратно несколько раз: размер не должен «ползти».
for _ in 1 2 3; do
	key "ctrl+Page_Up"
	check "возврат на первую вкладку" same "$with_bar"
	key "ctrl+Page_Down"
	check "переход на вторую вкладку" same "$with_bar"
done

key "ctrl+shift+w"
check "закрытие вкладки" same "$with_bar"
back="$(window_size)"
[ "$back" = "$first" ] || {
	echo "FAIL: after closing the tab window is $back, expected $first"
	rc=1
}

# Регресс бага 0129: панель вкладок НЕ должна распирать окно. Длинные
# заголовки (OSC 2) + много вкладок: окно остаётся прежним, заголовки
# уходят в горизонтальную прокрутку панели (раньше окно расширялось с
# каждой вкладкой — сломали при переделке высоты панели).
echo "== e2e: many tabs with long titles (window does not grow)"
grow_before="$(window_size)"
for i in 1 2 3 4 5; do
	xdotool windowfocus "$main_win" 2>/dev/null
	xdotool type --window "$main_win" --delay 1 \
		"printf '\\033]2;user@host: /very/long/path/to/dir $i\\007'"
	xdotool key --window "$main_win" Return
	sleep 0.5
	key "ctrl+shift+t"
	sleep 1
	check "вкладка с длинным заголовком #$i" same "$grow_before"
done
# Закрываем добавленные вкладки — размер не «ползёт» и обратно.
for i in 1 2 3 4 5; do
	key "ctrl+shift+w"
	sleep 1
	check "закрытие лишней вкладки #$i" same "$grow_before"
done

# Контент должен занимать целое число клеток: иначе снизу/справа остаётся
# тёмная полоса (регресс бага 0036 - BarSize возвращал MinSize панели,
# а реально она выше).
check_cells() { # check_cells <этап>
	local line cells
	line="$(sed 's/\x1b\[[0-9;]*m//g' "$log" | grep 'terminal resize' |
		tail -1)"
	[ -n "$line" ] || {
		echo "FAIL: $1: no content size record"
		rc=1
		return
	}
	cells="$(echo "$line" | awk '
		{for (i = 1; i <= NF; i++) {
			if ($i ~ /^pixels_w=/) { pw = substr($i, 10) }
			if ($i ~ /^pixels_h=/) { ph = substr($i, 10) }
			if ($i ~ /^cell_w=/) { cw = substr($i, 8) }
			if ($i ~ /^cell_h=/) { ch = substr($i, 8) }
		}
		printf "%d %d", pw - int(pw / cw) * cw, ph - int(ph / ch) * ch}')"
	echo "  $1: content remainder in cells: $cells px"
	if [ "$cells" != "0 0" ]; then
		echo "FAIL: $1: content is not a multiple of the cell (dark strip)"
		rc=1
	fi
}

# Окно настроек не должно влиять на размер терминала (регресс бага 0028:
# поиск окна по _NET_WM_PID брал самое большое окно процесса, и главное
# окно подгонялось под размер настроек - размер «флуктуировал»).
echo "== e2e: settings window does not move the terminal"
before_settings="$(window_size)"
xdotool key --clearmodifiers ctrl+comma
sleep 2.5
during="$(window_size)"
check "открытые настройки" same "$before_settings"
[ "$during" = "$before_settings" ] || rc=1
check_cells "после второй вкладки"

# Окно настроек не должно «прыгать»: положение и размер сразу после
# появления и через 1.5 с совпадают (регресс бага 0034 - поправка позиции
# читала позицию ГЛАВНОГО окна и уводила настройки в чужое место).
geo_first="$(settings_geometry)"
sleep 1.5
geo_later="$(settings_geometry)"
echo "  settings: $geo_first -> $geo_later"
if [ -z "$geo_first" ] || [ "$geo_first" != "$geo_later" ]; then
	echo "FAIL: settings window jumps (geometry changed)"
	rc=1
fi
# Закрываем настройки (Esc) и проверяем, что размер не «уплыл».
xdotool key --clearmodifiers Escape
sleep 1.5
check "после закрытия настроек" same "$before_settings"


# Регресс BUGS.txt ("Enter в окне настроек схлопывает главное окно"):
# растягиваем ОКНО НАСТРОЕК и нажимаем Enter - главное окно не меняется
# (геометрия настроек хранится отдельно, bug 0028/0034).
echo "== e2e: Enter in a stretched settings window does not affect the main window"
before_enter="$(window_size)"
xdotool mousemove 100 200 click 1 2>/dev/null
sleep 0.5
key "ctrl+comma"
sleep 1.5
sid="$(settings_window_id)"
if [ -n "$sid" ]; then
	xdotool windowsize "$sid" 900 700 2>/dev/null
	sleep 1
	xdotool windowfocus "$sid" 2>/dev/null
	xdotool key --window "$sid" Return
	sleep 2
	check "после Enter в растянутых настройках" same "$before_enter"
else
	echo "FAIL: settings window did not open for the Enter check"
	rc=1
fi

# Компактная панель (баг 0121): панель НИЖЕ обычной, окно при этом не
# меняется. Проверяем запуском с tabs.compact: true (переключение
# тумблера в UI — в настройках; здесь важна геометрия).
echo "== e2e: compact bar is lower than normal"
COMPACT=true
kill -- -"$cterm_pid" 2>/dev/null
kill "$cterm_pid" 2>/dev/null
sleep 2
start_app || {
	# редкий сбой старта после kill: чистое состояние и повтор
	rm -rf "$tmp/state"
	start_app || exit 1
}
xdotool search --pid "$cterm_pid" windowactivate --sync 2>/dev/null
sleep 0.5
key "ctrl+shift+t"
sleep 1
bar_compact="$(bar_height)"
echo "  bar height (compact): ${bar_compact:-?} px"
if [ -n "$bar_normal" ] && [ -n "$bar_compact" ]; then
	awk -v a="$bar_compact" -v b="$bar_normal" 'BEGIN{exit !(a < b)}' || {
		echo "FAIL: compact bar is not lower than normal ($bar_compact vs $bar_normal)"
		rc=1
	}
else
	echo "FAIL: failed to measure bar height from the log"
	rc=1
fi

# Регресс бага 0056: окно настроек открывается и из ВТОРОЙ вкладки.
# Меню и горячие клавиши вызывают реестр АКТИВНОЙ вкладки, поэтому
# обработчик действия должен быть у каждой вкладки, а не только у первой.
echo "== e2e: settings from the second tab"
# После закрытия окна настроек фокус может оказаться нигде (окно
# уничтожено) — кликаем по терминалу, иначе сочетание уйдёт в пустоту.
xdotool mousemove 100 200 click 1 2>/dev/null
sleep 0.5
key "ctrl+shift+t"
sleep 1
settings_from_tab2_before="$(window_size)"
key "ctrl+comma"
sleep 2
[ -n "$(settings_window_id)" ] || {
	echo "FAIL: settings window did not open from the second tab (bug 0056)"
	rc=1
}
xdotool key --clearmodifiers Escape
sleep 0.8
key "ctrl+shift+w"
check "закрытие второй вкладки после настроек" same "$settings_from_tab2_before"

# Быстрое создание/закрытие вкладок, пока программа ПОСТОЯННО меняет
# заголовок через OSC 0/2: панель перестраивается из горутины чтения pty.
# Регресс бага 0024 (fatal error: concurrent map writes в Fyne RichText).
echo "== e2e: OSC titles + fast tabs"
cleanup
tmp="$(mktemp -d)"
log="$tmp/cterm.log"
start_app -e sh -c 'while :; do printf "\033]2;title %s\007" "$RANDOM"; done' ||
	exit 1
xdotool windowactivate --sync "$(xdotool search --pid "$cterm_pid" | head -1)" 2>/dev/null
for _ in $(seq 1 15); do
	xdotool key --clearmodifiers ctrl+shift+t
	sleep 0.04
	xdotool key --clearmodifiers ctrl+shift+w
	sleep 0.04
done
sleep 1

if grep -Eiq 'panic:|fatal error:|SIGSEGV' "$log"; then
	echo "FAIL: panic in application output"
	sed -n '1,60p' "$log"
	rc=1
fi

if [ "$rc" -eq 0 ]; then
	echo "OK: window size is stable during tab operations"
fi
exit "$rc"

# EOF: "tabs-window.sh"
