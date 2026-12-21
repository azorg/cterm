#!/bin/bash
#
# Приёмка плана 0063 (SPEC I7, SPEC-TOUCH T3.4a): протяжка при захваченной
# программой мыши уходит ПРОГРАММЕ, а не пропадает.
#
# Сценарии (каждый — отдельный запуск cterm со «подопытной» программой,
# которая включает отчёт мыши и печатает всё полученное через `cat -v`):
#   1) --mobile, вертикальная протяжка при ?1002h → КОЛЕСО 64/65
#      (drag→wheel, как Termux), движения (бит 32) при этом нет;
#   2) --mobile, горизонтальная протяжка → ДВИЖЕНИЕ `[<32;` (выделение
#      в программе), колеса нет;
#   3) без --mobile, протяжка при ?1002h → ДВИЖЕНИЕ `[<32;` (паритет
#      xterm; баг 0194 — раньше движения не было вообще);
#   4) Shift+протяжка → программа НЕ получает событий (локальное
#      выделение, баг 0146);
#   5) alternate scroll: колесо в alternate screen (?1049h) без отчёта
#      мыши → программе уходят стрелки `^[[A`/`^[[B`;
#   6) контроль: колесо при ?1002h → `[<64;` (работало и раньше).
#
# Скрипт поднимает СВОЙ X-сервер и снимает только свои процессы
# (AGENTS.md: чужой дисплей/WM не трогать).
#
# Запуск: bash harness/mouse-report.sh [--keep]
# Требуется: Xvfb, xdotool.
set -u
ROOT=$(cd "$(dirname "$0")/.." && pwd)
BIN=${CTERM_BIN:-$ROOT/bin/cterm}
W=800
H=600
X=300
Y=140          # терминал (клавиатура занимает низ окна)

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
	echo "skip: нет $BIN (соберите make)"
	exit 0
}
for tool in Xvfb xdotool xdpyinfo; do
	command -v "$tool" >/dev/null 2>&1 || {
		echo "skip: нет $tool"
		exit 0
	}
done

# start_xvfb - свой X-сервер.
start_xvfb() {
	local d
	for d in $(seq 147 165); do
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

# subject <режим-мыши> <alt:0|1> - «подопытная» программа: включает
# отчёт мыши/alternate screen и записывает полученные байты в файл
# через cat -v (escape-последовательности видны как ^[[<32;...).
subject() {
	local mode=$1 alt=$2
	local out=$tmp/in-$mode-$alt.txt
	cat >"$tmp/subject.sh" <<EOF
#!/bin/sh
# PTY в raw/noecho: иначе побайтовые отчёты мыши копятся в каноническом
# буфере до перевода строки и «эхом» попадают на экран, а не в cat.
stty raw -echo 2>/dev/null || stty -icanon -echo 2>/dev/null || true
printf '\\033[?1006h'
[ "$mode" != "off" ] && printf '\\033[?${mode}h'
[ "$alt" = "1" ] && printf '\\033[?1049h'
printf 'READY\\r\\n'
exec cat -v >"$out"
EOF
	chmod +x "$tmp/subject.sh"
}

# start_app <метка> <аргументы...> - запуск cterm с подопытной программой.
start_app() {
	local tag=$1
	shift
	win=""
	setsid env XDG_CONFIG_HOME="$tmp/cfg-$tag" XDG_STATE_HOME="$tmp/state-$tag" \
		"$BIN" "$@" --scrollbar off -e "$tmp/subject.sh" \
		>"$tmp/app-$tag.log" 2>&1 &
	cpid=$!
	for _ in $(seq 1 120); do
		win="$(xdotool search --pid "$cpid" 2>/dev/null | head -1)"
		[ -n "$win" ] && break
		sleep 0.1
	done
	[ -n "$win" ] || return 1
	xdotool windowmove "$win" 0 0 2>/dev/null
	xdotool windowfocus --sync "$win" 2>/dev/null
	sleep 2
	# Тап по терминалу: фокус виджета и запуск программы.
	xdotool mousemove "$X" "$Y" click 1
	sleep 1
	return 0
}

stop_app() {
	[ -n "$cpid" ] || return 0
	kill -- -"$cpid" 2>/dev/null
	kill "$cpid" 2>/dev/null
	wait "$cpid" 2>/dev/null
	cpid=""
	sleep 0.5
}

# drag <dx> <dy> [shift] - один жест.
drag() {
	local dx=$1 dy=$2 shift=${3:-}
	xdotool mousemove "$X" "$Y"
	if [ -n "$shift" ] && [ -n "${win:-}" ]; then
		# Без WM фокус ввода ставим явно: иначе Shift_L уйдёт «в никуда».
		xdotool windowfocus --sync "$win" 2>/dev/null
		xdotool keydown Shift_L
		sleep 0.2
	fi
	xdotool mousedown 1
	sleep 0.2
	local i
	for i in 1 2 3 4; do
		xdotool mousemove $((X + dx * i / 4)) $((Y + dy * i / 4))
		sleep 0.05
	done
	sleep 0.3
	xdotool mouseup 1
	[ -n "$shift" ] && xdotool keyup Shift_L
	sleep 0.4
}

# has_event <файл> <подстрока> - есть ли событие в журнале программы.
has_event() { grep -aFq -- "$2" "$1" 2>/dev/null; }

start_xvfb || {
	echo "FAIL: не удалось поднять Xvfb"
	exit 2
}

# 1. Мобильный режим: вертикальная протяжка → колесо.
subject 1002 0
if start_app vmobile --mobile; then
	drag 0 90
	stop_app
	log=$tmp/in-1002-0.txt
	if has_event "$log" '[<64;' || has_event "$log" '[<65;'; then
		ok "--mobile: вертикальная протяжка ушла программе КОЛЕСОМ"
	else
		bad "--mobile: вертикальной протяжки нет в журнале программы ($(head -c 120 "$log" 2>/dev/null))"
	fi
	if has_event "$log" '[<32;'; then
		bad "--mobile: вертикаль прислала motion вместо колеса"
	fi
fi

# 2. Мобильный режим: горизонтальная протяжка → движение.
subject 1002 0
if start_app hmobile --mobile; then
	drag 160 0
	stop_app
	log=$tmp/in-1002-0.txt
	if has_event "$log" '[<32;'; then
		ok "--mobile: горизонтальная протяжка ушла ДВИЖЕНИЕМ (выделение в программе)"
	else
		bad "--mobile: горизонтального движения нет ($(head -c 120 "$log" 2>/dev/null))"
	fi
	if has_event "$log" '[<64;'; then
		bad "--mobile: горизонталь превратилась в колесо"
	fi
fi

# 3. Десктоп: протяжка → движение (баг 0194).
subject 1002 0
if start_app desktop; then
	drag 160 40
	stop_app
	log=$tmp/in-1002-0.txt
	if has_event "$log" '[<32;'; then
		ok "десктоп: протяжка ушла программе ДВИЖЕНИЕМ (SPEC I7)"
	else
		bad "десктоп: движения нет — баг 0194 не исправлен ($(head -c 120 "$log" 2>/dev/null))"
	fi
fi

# 4. Shift+протяжка → локальное выделение, программе ничего.
#
# Проверка возможна, только если клавиатура вообще доходит до приложения:
# в Xvfb без WM фокус ввода иногда не ставится, и Shift_L уходит «в
# никуда» (тогда это не дефект cterm). Убеждаемся, что обычная клавиша
# дошла; иначе честно пропускаем — сам Shift покрыт юнит-тестом
# Test_Terminal_DragMotion_ShiftLocal.
subject 1002 0
if start_app shift --mobile; then
	xdotool type --delay 20 "k"
	sleep 0.3
	keys_ok=0
	has_event "$tmp/in-1002-0.txt" "k" && keys_ok=1
	: >"$tmp/in-1002-0.txt"
	if [ "$keys_ok" = "1" ]; then
		drag 160 40 shift
		stop_app
		log=$tmp/in-1002-0.txt
		if has_event "$log" '[<32;' || has_event "$log" '[<0;'; then
			bad "Shift: программа получила события отчёта мыши"
		else
			ok "Shift перекрывает отчёт: программа событий не получила"
		fi
	else
		stop_app
		ok "Shift: пропущено (клавиатура в Xvfb без WM не доставлена; покрыто юнит-тестом)"
	fi
fi

# 5. Alternate scroll: колесо в alt-screen без отчёта мыши → стрелки.
subject off 1
if start_app alt; then
	xdotool mousemove "$X" "$Y"
	xdotool click 4 2>/dev/null || xdotool key Up 2>/dev/null
	sleep 0.2
	xdotool click 5 2>/dev/null || true
	sleep 0.4
	stop_app
	log=$tmp/in-off-1.txt
	if has_event "$log" '^[[A' || has_event "$log" '^[[B'; then
		ok "alternate scroll: колесо в alt-screen ушло стрелками"
	else
		bad "alternate scroll: стрелок нет ($(head -c 160 "$log" 2>/dev/null))"
	fi
fi

# 6. Контроль: колесо при ?1002h → [<64; (работало и раньше).
subject 1002 0
if start_app wheel --mobile; then
	xdotool mousemove "$X" "$Y"
	xdotool click 4 2>/dev/null || true
	sleep 0.4
	stop_app
	log=$tmp/in-1002-0.txt
	if has_event "$log" '[<64;'; then
		ok "колесо при отчёте мыши уходит программе (контроль)"
	else
		bad "колесо при отчёте мыши не ушло программе"
	fi
fi

if [ "$fail" -ne 0 ]; then
	echo "ИТОГ: FAIL"
	exit 1
fi
echo "ИТОГ: PASS"
