#!/bin/bash
#
# Приёмка U-95 / SPEC-MOBILE M11a на ПК (эмуляция пальца мышью):
# в режиме --mobile протяжка ЛКМ по терминалу ЛИСТАЕТ ИСТОРИЮ (как в
# Termux), а не выделяет текст. Проверяем «жёсткий» скролл 1:1 без OCR:
#
#   1) снимок A - исходный экран;
#   2) ОДИН жест: нажатие, движение вниз на DELTA px (снимок B), возврат в
#      исходную точку (снимок C), отпускание;
#   3) B != A  - содержимое сдвинулось (прокрутка работает);
#      C == A  - контент следует за пальцем 1:1 и вернулся ТОЧНО
#      (дробный остаток не «съедает» строку, залипания нет).
#
# Контроль (регресс): та же протяжка без --mobile - ВЫДЕЛЕНИЕ текста:
# B отличается сильно (подсветка выделения), C возвращается к исходному
# виду.
#
# Полоса прокрутки выключена (--scrollbar off): иначе она появляется на
# время прокрутки и мешает точному сравнению снимков (её поведение
# проверяют Test_Terminal_Scrollbar*). Перед снимком «до» выполняется
# прогрев-жест: Fyne ставит фокус виджета при нажатии, и курсор появляется
# только после него (иначе сравнивался бы курсор, а не прокрутка).
# Инерция после отрыва на «возврате пальца» насыщается нулём (край
# содержимого) и точный возврат вида не нарушает - это тоже проверяется.
#
# Справка и настройки в overlay проверяются юнит-тестами
# (cmd/cterm Test_HelpEmbedded_TouchScroll, Test_SettingsEmbedded_TouchScroll):
# их вид зависит от темы и шрифта и не годится для пиксельного сравнения.
#
# Скрипт поднимает СВОЙ X-сервер и снимает только свои процессы
# (AGENTS.md: чужой дисплей/WM не трогать).
#
# Запуск: bash harness/touch-scroll.sh [--keep]
# Требуется: Xvfb, xdotool, xwd/ImageMagick (convert, compare), python3.
set -u
ROOT=$(cd "$(dirname "$0")/.." && pwd)
BIN=${CTERM_BIN:-$ROOT/bin/cterm}
W=800
H=600
DELTA=100          # ход пальца вниз, px (несколько строк терминала)
X=400              # точка нажатия: область ТЕРМИНАЛА (выше клавиатуры:
Y=150              # в --mobile экранная клавиатура занимает низ окна)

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
for tool in Xvfb xdotool xdpyinfo xwd convert compare; do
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

# Команда сеанса: много строк истории, чтобы было что листать. Отдельный
# файл, а не строка: cterm разбирает -e по пробелам без shell.
CMD=$tmp/cmd.sh
{
	echo '#!/bin/bash'
	echo 'for i in $(seq 1 400); do echo line-$i; done'
	echo 'sleep 600'
} >"$CMD"
chmod +x "$CMD"

# shot <файл> - снимок окна cterm (только своё окно, без корня экрана).
shot() { xwd -id "$win" -silent >"$1.xwd" 2>/dev/null && convert "$1.xwd" "$1" 2>/dev/null; }

# diffpx <a> <b> - число различающихся пикселей (0 = совпадают).
diffpx() { compare -metric AE "$1" "$2" null: 2>&1 | head -1; }

# drag <dy> <shot-mid> <shot-end> - один жест: вниз на dy, назад, отпустить.
drag() {
	local dy=$1 mid=$2 end=$3 step
	xdotool mousemove "$X" "$Y" mousedown 1
	sleep 0.3
	# Дробим движение: драйвер начинает жест после порога 2 px, события
	# приходят по мере движения (как с настоящим пальцем).
	for step in 20 40 60 80 100 120; do
		[ "$step" -gt "$dy" ] && break
		xdotool mousemove "$X" $((Y + step))
		sleep 0.05
	done
	sleep 0.4
	shot "$mid"
	# Возврат в исходную точку - тем же шагом.
	for step in 100 80 60 40 20 0; do
		[ "$step" -gt "$dy" ] && continue
		xdotool mousemove "$X" $((Y + step))
		sleep 0.05
	done
	sleep 0.4
	shot "$end"
	xdotool mouseup 1
	sleep 0.2
}

# start_app <метка> <аргументы...> - запуск cterm с изолированными
# XDG-каталогами (иначе сохранённое состояние ставит окно за экран) и
# ожидание окна.
start_app() {
	local tag=$1
	shift
	setsid env XDG_CONFIG_HOME="$tmp/cfg-$tag" XDG_STATE_HOME="$tmp/state-$tag" \
		"$BIN" "$@" --scrollbar off -e "$CMD" >"$tmp/app-$tag.log" 2>&1 &
	cpid=$!
	win=""
	for _ in $(seq 1 150); do
		win="$(xdotool search --pid "$cpid" 2>/dev/null | head -1)"
		[ -n "$win" ] && break
		sleep 0.1
	done
	[ -n "$win" ] || {
		bad "окно cterm не найдено (см. $tmp/app-$tag.log)"
		return 1
	}
	xdotool windowactivate --sync "$win" 2>/dev/null
	xdotool windowfocus --sync "$win" 2>/dev/null
	xdotool windowmove "$win" 0 0 2>/dev/null
	# Один тап по терминалу: Fyne ставит фокус виджета, и курсор
	# появляется. Без этого снимок «до» и «после» различались бы
	# положением курсора, а не прокруткой.
	xdotool mousemove "$X" "$Y" click 1 2>/dev/null
	sleep 2
	shot "$tmp/probe-$tag.png"
	if [ ! -s "$tmp/probe-$tag.png" ]; then
		bad "снимок окна не получен"
		return 1
	fi
	return 0
}

# stop_app - завершить приложение и дать X отпустить окно.
stop_app() {
	[ -n "$cpid" ] || return 0
	kill -- -"$cpid" 2>/dev/null
	kill "$cpid" 2>/dev/null
	wait "$cpid" 2>/dev/null
	cpid=""
	win=""
	sleep 1
}

start_xvfb || {
	echo "FAIL: не удалось поднять Xvfb" >&2
	exit 2
}

# 1. Мобильный режим: протяжка листает историю (скролл 1:1).
if start_app mobile --mobile; then
	# Прогрев: один полный жест вниз-назад. Fyne ставит фокус виджета
	# при нажатии, и курсор появляется; иначе снимок «до» и «после»
	# различались бы курсором, а не прокруткой.
	drag "$DELTA" "$tmp/warm1.png" "$tmp/warm2.png"
	sleep 0.3
	shot "$tmp/a.png"
	drag "$DELTA" "$tmp/b.png" "$tmp/c.png"
	moved=$(diffpx "$tmp/a.png" "$tmp/b.png")
	back=$(diffpx "$tmp/a.png" "$tmp/c.png")
	if [ "$moved" = "0" ]; then
		bad "протяжка вниз не изменила экран (прокрутки нет)"
	else
		ok "протяжка вниз прокрутила историю (--mobile): $moved px"
	fi
	if [ "$back" = "0" ]; then
		ok "возврат пальца вернул вид ТОЧНО (скролл 1:1, без залипания)"
	else
		bad "после возврата пальца вид не совпал с исходным: $back px"
	fi
fi
stop_app

# 2. Контроль: без --mobile та же протяжка - выделение текста.
if start_app desktop; then
	shot "$tmp/d.png"
	drag "$DELTA" "$tmp/e.png" "$tmp/f.png"
	sel=$(diffpx "$tmp/d.png" "$tmp/e.png")
	rest=$(diffpx "$tmp/d.png" "$tmp/f.png")
	if [ "$sel" = "0" ]; then
		bad "на десктопе протяжка не выделяет текст (регресс выделения)"
	else
		ok "на десктопе протяжка по-прежнему выделяет текст: $sel px"
	fi
	# Возврат пальца к началу снимает выделение: остаются только
	# артефакты антиалиасинга - допускаем 0.1% площади окна.
	limit=$((W * H / 1000))
	if [ "${rest:-999999}" -le "$limit" ]; then
		ok "на десктопе возврат снял выделение (история не уехала)"
	else
		bad "на десктопе история сдвинулась или выделение осталось: $rest px"
	fi
fi
stop_app

if [ "$fail" -ne 0 ]; then
	echo "ИТОГ: FAIL"
	exit 1
fi
echo "ИТОГ: PASS"
