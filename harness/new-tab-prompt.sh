#!/usr/bin/env bash
# harness/new-tab-prompt.sh — e2e: в НОВОЙ вкладке видна строка приглашения
# оболочки (баг 0026).
#
# Сценарий (Xvfb + xdotool):
#   1. cterm запускается с обычной оболочкой (PS1 печатает метку PROMPT$),
#      старт оболочки задерживается на время сборки первого кадра вкладки
#      (RANDOM 0..40 мс) — так ловится окно гонки;
#   2. Ctrl+Shift+T (тот же обработчик, что у кнопки «+») создаёт вкладки;
#   3. каждая новая вкладка ОБЯЗАНА показать приглашение в первой строке
#      терминала.
#
# Почему это стенд уровня приложения: дефект — гонка между выводом программы
# и отрисовкой первого кадра виджета, юнит-тестом она ловится только
# инжектором задержки (pkg/fyneterm, first_frame_test.go), а здесь —
# настоящие pty, оболочка и драйвер Fyne.
#
# Проверка — по пикселям снимка (без OCR): в полосе первой строки текста
# обязаны быть пиксели, отличные от фона. Без приглашения виден только
# курсор (узкая заливка), поэтому порог — число НЕфоновых пикселей строки.
#
# Свой X-сервер и только свои PID: чужие окна не трогаются (AGENTS.md).
#
# Использование: harness/new-tab-prompt.sh
# Код возврата: 0 — верно, 1 — дефект; без инструментов — skip.
set -uo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "$here/.." && pwd)"
bin="${CTERM_BIN:-$root/bin/cterm}"
tabs="${TABS:-8}"

for tool in Xvfb xdotool xdpyinfo import python3 mktemp; do
	command -v "$tool" >/dev/null 2>&1 || {
		echo "skip: нет $tool"
		exit 0
	}
done
python3 -c 'import PIL' 2>/dev/null || {
	echo "skip: нет python3-PIL"
	exit 0
}
[ -x "$bin" ] || {
	echo "skip: нет $bin (соберите make)"
	exit 0
}

tmp="$(mktemp -d)"
rc=0
cleanup() {
	[ -n "${pid:-}" ] && kill -- -"$pid" 2>/dev/null
	[ -n "${pid:-}" ] && kill "$pid" 2>/dev/null
	[ -n "${xvfb_pid:-}" ] && kill "$xvfb_pid" 2>/dev/null
	rm -rf "$tmp"
}
trap cleanup EXIT INT TERM

for d in $(seq 90 110); do
	if DISPLAY=":$d" xdpyinfo >/dev/null 2>&1; then
		continue # дисплей уже занят (чей-то Xvfb) - не трогаем
	fi
	Xvfb ":$d" -screen 0 1200x800x24 >"$tmp/xvfb.log" 2>&1 &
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

export HOME="$tmp/home"
export XDG_CONFIG_HOME="$tmp/cfg"
export XDG_STATE_HOME="$tmp/state"
mkdir -p "$HOME" "$XDG_CONFIG_HOME/cterm"
printf 'tabs:\n  confirm-close: false\n' >"$XDG_CONFIG_HOME/cterm/cterm.yaml"
# Задержка печати приглашения: окно гонки с первым кадром вкладки.
printf "PS1='PROMPT$ '\nsleep 0.0\$((RANDOM %% 40))\n" >"$HOME/.bashrc"

(cd "$HOME" && exec setsid "$bin" -g 80x25 -log-level debug \
	>"$tmp/log" 2>&1) &
pid=$!
main=""
for _ in $(seq 1 150); do
	main="$(xdotool search --pid "$pid" 2>/dev/null | head -1)"
	[ -n "$main" ] && break
	sleep 0.1
done
[ -n "$main" ] || {
	echo "FAIL: окно не появилось (см. $tmp/log)"
	sed -n 1,20p "$tmp/log"
	exit 1
}
sleep 1.5
xdotool windowactivate --sync "$main" 2>/dev/null
sleep 0.4

# text_pixels — сколько пикселей первой строки терминала отличаются от фона.
text_pixels() {
	python3 - "$1" <<'PY'
import sys
from collections import Counter
from PIL import Image
im = Image.open(sys.argv[1]).convert('RGB')
w, h = im.size
# Панель вкладок ~30 px; первая строка текста идёт сразу под ней.
reg = im.crop((0, 32, min(w, 400), 62))
c = Counter(reg.getdata())
bg = c.most_common(1)[0][0]
print(sum(v for k, v in c.items() if k != bg))
PY
}

# Минимум: без приглашения в строке остаётся только курсор (клетка шрифта),
# с приглашением — глифы текста.
THRESHOLD=40

n=0
while [ "$n" -lt "$tabs" ]; do
	n=$((n + 1))
	# Ctrl+Shift+T и кнопка «+» панели идут через один обработчик
	# (Tabs.NewTab), поэтому стенд нажимает сочетание.
	xdotool key --clearmodifiers ctrl+shift+t 2>/dev/null
	sleep 0.7
	import -display "$DISPLAY" -window "$main" "$tmp/tab$n.png" 2>/dev/null
	px="$(text_pixels "$tmp/tab$n.png")"
	if [ "$px" -lt "$THRESHOLD" ]; then
		echo "FAIL: вкладка $n пустая — строки приглашения нет" \
			"(нефоновых пикселей строки: $px)"
		grep -c 'refresh: кадр не заказан' "$tmp/log" 2>/dev/null |
			sed 's/^/    отложенных запросов кадра: /'
		rc=1
		break
	fi
done
[ "$rc" -eq 0 ] && echo "PASS: во всех новых вкладках ($n) видна строка приглашения"

exit "$rc"
