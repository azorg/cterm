#!/usr/bin/env bash
# cterm/harness/tiles.sh — e2e: режимы вкладки<->плитки, границы, сплит и
# восстановление раскладки (SPEC U4/L1-L9, план 0057 P5-P6).
#
# Сценарий (Xvfb + xdotool):
#   1. старт в вкладках, Ctrl+Shift+\ -> плитки (лог layout mode changed
#      mode=tiles panes=2), размер окна НЕ меняется;
#   2. перетаскивание границы мышью (+40 px) не роняет приложение;
#   3. Ctrl+Shift+E -> ещё одна плитка (три сеанса);
#   4. Ctrl+Shift+W -> плитка закрывается, её процесс завершается;
#   5. Ctrl+Shift+\ -> обратно вкладки (две вкладки, сеансы те же).
#
# ВНИМАНИЕ (2026.11.19): восстановление раскладки из состояния ВРЕМЕННО
# отключено (окно всегда стартует с одной сессией) - этап P6 вернётся
# после стабилизации плиток.
#
# Использование: cterm/harness/tiles.sh
# Код возврата: 0 — поведение верное, 1 — дефект; без инструментов — skip.
set -uo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "$here/../.." && pwd)"
bin="${CTERM_BIN:-$root/bin/cterm}"

for tool in Xvfb xdotool xwininfo xdpyinfo pgrep; do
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
	[ -n "${pid:-}" ] && kill -- -"$pid" 2>/dev/null
	[ -n "${pid:-}" ] && kill "$pid" 2>/dev/null
	[ -n "${xvfb_pid:-}" ] && kill "$xvfb_pid" 2>/dev/null
	rm -rf "$tmp"
}
trap cleanup EXIT

for d in $(seq 90 110); do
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
	echo "FAIL: failed to start Xvfb"
	exit 1
}
mkdir -p "$tmp/cfg/cterm" "$tmp/state/cterm"
printf 'tabs:\n  confirm-close: false\n' >"$tmp/cfg/cterm/cterm.yaml"

start_app() { # start_app <журнал>
	XDG_CONFIG_HOME="$tmp/cfg" XDG_STATE_HOME="$tmp/state" \
		setsid "$bin" -g 80x25 -log-level debug \
		-e bash --norc -i >"$1" 2>&1 &
	pid=$!
	for _ in $(seq 1 120); do
		main="$(xdotool search --pid "$pid" 2>/dev/null | head -1)"
		[ -n "$main" ] && { sleep 1; return 0; }
		sleep 0.1
	done
	echo "FAIL: window did not appear (see $1)"
	return 1
}

size() {
	xwininfo -id "$main" 2>/dev/null | awk \
		'/Width:/{w=$2} /Height:/{h=$2} END{if (w) print w"x"h}'
}
panes() { pgrep -P "$pid" 2>/dev/null | wc -l; }
key() { xdotool key --clearmodifiers "$1" 2>/dev/null; sleep 0.7; }
# Логи с tint-цветами: перед grep/awk снимаем ANSI-последовательности.
plain() { sed 's/\x1b\[[0-9;]*m//g' "$1"; }
last_mode() { plain "$1" | grep -o 'layout mode changed.*' | tail -1; }
stop_app() {
	[ -n "${pid:-}" ] && kill -- -"$pid" 2>/dev/null
	sleep 0.5
	pid=""
}

echo "== e2e: tabs <-> tiles"
start_app "$log" || exit 1
xdotool windowactivate --sync "$main" 2>/dev/null
sleep 0.4
# Две ВКЛАДКИ до перехода: вторая (активная) ранее была видима в панели -
# именно этот случай давал чёрную плитку (регресс 2026.11.19).
key "ctrl+shift+t"
before="$(size)"
key "ctrl+shift+backslash"
sleep 0.6
echo "  mode: $(last_mode "$log")"
plain "$log" | grep -q 'layout mode changed.*mode=tiles.*panes=2' || {
	echo "FAIL: switching to tiles did not produce 2 tiles"
	rc=1
}
after="$(size)"
[ "$after" = "$before" ] || {
	echo "FAIL: switching to tiles changed the window size ($before -> $after)"
	rc=1
}
[ "$(panes)" -ge 2 ] || {
	echo "FAIL: tiles do not have two sessions ($(panes))"
	rc=1
}
# Видимость ВТОРОЙ плитки: снимок правой половины окна не должен быть
# однотонным (чёрным) - иначе вторая плитка не отрисована (баг 0061).
shot="$tmp/tiles.xwd"
if xwd -id "$main" -silent >"$shot" 2>/dev/null &&
	convert "$shot" -gravity East -crop 45%x100%+0+0 "$tmp/right.png" 2>/dev/null; then
	colors="$(convert "$tmp/right.png" -format '%k' info: 2>/dev/null)"
	echo "  colors in the second tile: ${colors:-none}"
	if [ -n "$colors" ] && [ "$colors" -lt 32 ]; then
		echo "FAIL: second tile is empty (solid background, bug 0061)"
		rc=1
	fi
fi

# Перетаскивание границы: берём середину окна (вертикальная граница H).
w="${after%x*}"
h="${after#*x}"
x=$((w / 2))
y=$((h / 2))
xdotool mousemove --window "$main" "$x" "$y"
xdotool mousedown 1
xdotool mousemove --window "$main" "$((x + 40))" "$y"
xdotool mouseup 1
sleep 0.7
if plain "$log" | grep -Eq 'panic:|fatal error:|SIGSEGV'; then
	echo "FAIL: panic while dragging a border"
	rc=1
fi
[ "$(size)" = "$after" ] || {
	echo "FAIL: dragging a border changed the window size"
	rc=1
}

# Сплит активной плитки вправо: третий сеанс.
key "ctrl+shift+e"
sleep 0.8
[ "$(panes)" -ge 3 ] || {
	echo "FAIL: Ctrl+Shift+E did not create a third tile ($(panes))"
	rc=1
}

# Закрытие плитки: сеанс завершается, остаётся две плитки.
key "ctrl+shift+w"
sleep 1.5
[ "$(panes)" -eq 2 ] || {
	echo "FAIL: Ctrl+Shift+W did not close the tile/process ($(panes) sessions)"
	rc=1
}

# Обратно в вкладки: две вкладки, сеансы не пересозданы.
key "ctrl+shift+backslash"
sleep 0.8
echo "  mode: $(last_mode "$log")"
plain "$log" | grep -q 'layout mode changed.*mode=tabs.*tabs=2' || {
	echo "FAIL: switching back did not produce 2 tabs"
	rc=1
}
[ "$(panes)" -ge 2 ] || {
	echo "FAIL: sessions lost when returning to tabs ($(panes))"
	rc=1
}
stop_app

# Восстановление раскладки временно отключено (см. заголовок скрипта).

if [ "$rc" -eq 0 ]; then
	echo "OK: modes, borders, split, and tile close work"
fi
exit "$rc"

# EOF: "tiles.sh"
