#!/usr/bin/env bash
#
# harness/tile-exit-cascade.sh - e2e бага 0023 (CT-0050): Ctrl+D в ОДНОЙ
# плитке закрывает только её, а не соседние.
#
# Сценарий (как у Автора 2026.12.04): несколько листов, переключение
# вкладки<->плитки, закрытие одного листа в промежутке - и после этого
# Ctrl+D в плите не должен убивать соседние сеансы.
#
#   1. четыре вкладки (Ctrl+Shift+T x3), переключение в плитки
#      (Ctrl+Shift+backslash) - четыре сеанса (процесса-ребёнка);
#   2. обратно во вкладки, Super+2, exit во ВТОРОЙ вкладке - лист исчез
#      (3 сеанса): номера плиток при следующем переходе не пересчитываются;
#   3. снова плитки; Ctrl+D (exit) в активной плите - ОДИН сеанс, то есть
#      осталось 2, окно и приложение живы.
#
# До исправления шаг 3 закрывал две плитки (соседняя получала SIGHUP) -
# именно так терялись сессии pi.
#
# Использование: harness/tile-exit-cascade.sh [путь-к-бинарнику]
# Код возврата: 0 - верно, 1 - дефект; без инструментов - skip.
set -uo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "$here/.." && pwd)"
bin="${1:-${CTERM_BIN:-$root/bin/cterm}}"

for tool in Xvfb xdotool xwininfo xdpyinfo pgrep; do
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
rc=0
pid=""
xvfb_pid=""
cleanup() {
	[ -n "$pid" ] && kill -- -"$pid" 2>/dev/null
	[ -n "$pid" ] && kill "$pid" 2>/dev/null
	[ -n "$xvfb_pid" ] && kill "$xvfb_pid" 2>/dev/null
	sleep 0.3
	rm -rf "$tmp" 2>/dev/null
}
trap cleanup EXIT INT TERM

# Свой X-сервер: чужие дисплеи и процессы не трогаем (AGENTS.md).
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
[ -n "$xvfb_pid" ] || {
	echo "FAIL: не удалось запустить Xvfb"
	exit 1
}

mkdir -p "$tmp/cfg/cterm"
printf 'tabs:\n  confirm-close: false\n' >"$tmp/cfg/cterm/cterm.yaml"
XDG_CONFIG_HOME="$tmp/cfg" XDG_STATE_HOME="$tmp/state" \
	setsid "$bin" -g 100x30 -log-level debug -e bash --norc -i \
	>"$tmp/log" 2>&1 &
pid=$!
main=""
for _ in $(seq 1 120); do
	main="$(xdotool search --pid "$pid" 2>/dev/null | head -1)"
	[ -n "$main" ] && break
	sleep 0.1
done
[ -n "$main" ] || {
	echo "FAIL: окно не появилось (см. $tmp/log)"
	exit 1
}
sleep 1.2
xdotool windowactivate --sync "$main" 2>/dev/null
sleep 0.4

key() { xdotool key --clearmodifiers "$1" 2>/dev/null; sleep 0.7; }
type_exit() {
	xdotool type --clearmodifiers 'exit'
	xdotool key --clearmodifiers Return
	sleep 2
}
# sessions - сколько процессов-детей (по одному на лист).
sessions() { pgrep -P "$pid" 2>/dev/null | wc -l; }

echo "== e2e: Ctrl+D в плитке закрывает только её"
for _ in 1 2 3; do key "ctrl+shift+t"; done
[ "$(sessions)" -ge 4 ] || {
	echo "FAIL: вкладки не создались ($(sessions) сеансов)"
	exit 1
}

key "ctrl+shift+backslash" # вкладки -> плитки
key "ctrl+shift+backslash" # плитки -> вкладки
key "super+2"               # вторая вкладка
type_exit                  # exit во второй вкладке: лист исчезает
if [ "$(sessions)" -ne 3 ]; then
	echo "FAIL: после exit во второй вкладке сеансов $(sessions), ждали 3"
	rc=1
fi

key "ctrl+shift+backslash" # снова плитки
key "alt+Right"            # вторая плитка (первый перенос был третьим листом)
before=$(sessions)
echo "== до Ctrl+D в плитке: сеансов $before"
type_exit                  # Ctrl+D (exit) в активной плите

after=$(sessions)
if [ "$after" -ne $((before - 1)) ]; then
	echo "FAIL: одним Ctrl+D закрыто $((before - after)) листов, ждали 1"
	rc=1
fi
if ! kill -0 "$pid" 2>/dev/null; then
	echo "FAIL: приложение завершилось после Ctrl+D в одной плите"
	rc=1
fi
[ -n "$(xwininfo -id "$main" 2>/dev/null | awk '/Width:/{print $2}')" ] || {
	echo "FAIL: окно исчезло после Ctrl+D в одной плите"
	rc=1
}

[ "$rc" -eq 0 ] && echo "OK: Ctrl+D в плитке закрывает только её ($after сеанса)"
exit "$rc"

