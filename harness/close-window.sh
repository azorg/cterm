#!/bin/bash
#
# Регресс бага 0021 (SPEC U3 п.8): закрытие ОКНА и потеря окна.
#
#   a) window.confirm-close: true (умолчание) + работающая сессия:
#      штатное закрытие окна (alt+F4 через WM) показывает диалог:
#      окно на месте, сессия жива;
#   b) «Cancel» (фокус по умолчанию) оставляет окно и сессию;
#   c) «Close Window» (Tab+Enter) закрывает окно и завершает сессию,
#      состояние сохраняется;
#   d) window.confirm-close: false - окно закрывается сразу, без диалога;
#   e) внешнее разрушение окна (XDestroyWindow, как xkill/падение WM):
#      cterm сохраняет состояние и ВЫХОДИТ (код 0) за несколько секунд,
#      а не живёт без окна и не падает с SIGABRT (п.2/п.3 отчёта 0021).
#
# Запуск: bash harness/close-window.sh [путь-к-бинарнику]
# Стенд свой: Xvfb + xfwm4, отдельные HOME/XDG_STATE_HOME.
set -u
ROOT=$(cd "$(dirname "$0")/.." && pwd)
BIN=${1:-${CTERM_BIN:-$ROOT/bin/cterm}}
W=1280
H=800
WAIT_EXIT=8

tmp=$(mktemp -d)
xpid=""; wm=""
cleanup() {
	[ -n "$wm" ] && kill "$wm" 2>/dev/null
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
xfwm4 >"$tmp/wm.log" 2>&1 &
wm=$!
sleep 1

fail=0
ok() { printf 'OK: %s\n' "$*"; }
bad() { printf 'FAIL: %s\n' "$*"; fail=1; }

[ -x "$BIN" ] || {
	echo "skip: нет $BIN (соберите make)"
	exit 0
}
for tool in Xvfb xdotool xdpyinfo pgrep xfwm4; do
	command -v "$tool" >/dev/null 2>&1 || {
		echo "skip: нет $tool"
		exit 0
	}
done

# start_cterm <номер> <confirm-close> - запуск со своим HOME.
start_cterm() {
	local n=$1 confirm=$2
	export HOME=$tmp/run-$n
	export XDG_CONFIG_HOME=$HOME/.config XDG_STATE_HOME=$HOME/.state
	mkdir -p "$HOME/.config/cterm"
	[ -n "$confirm" ] && printf 'window:\n  confirm-close: %s\n' "$confirm" \
		>"$HOME/.config/cterm/cterm.yaml"
	"$BIN" -e "sleep 600" >"$HOME/cterm.log" 2>&1 &
	CPID=$!
	sleep 3
	CWID=$(xdotool search --name cterm | head -1)
	CSPID=$(pgrep -P "$CPID" -f "sleep 600" | head -1)
}

# wm_close - штатный запрос закрытия окна (кнопка X, alt+F4).
wm_close() {
	xdotool windowactivate --sync "$CWID" 2>/dev/null
	xdotool key --clearmodifiers alt+F4
}

window_exists() { xdotool search --name cterm 2>/dev/null | grep -q .; }
session_alive() { [ -n "${CSPID:-}" ] && kill -0 "$CSPID" 2>/dev/null; }
state_saved() { [ -n "$(find "$HOME/.state" -name window.yaml 2>/dev/null)" ]; }

# wait_exit <pid> <метка> - дождаться выхода процесса, не блокируясь вечно.
wait_exit() {
	for _ in $(seq 1 25); do
		kill -0 "$1" 2>/dev/null || break
		sleep 0.2
	done
	kill -9 "$1" 2>/dev/null
	wait "$1" 2>/dev/null
}

# --- a) подтверждение включено: диалог, сессия жива ---
start_cterm 1 ""
wm_close
sleep 2
if window_exists; then ok "a: окно осталось (диалог подтверждения)";
else bad "a: окно закрылось без подтверждения"; fi
if session_alive; then ok "a: сессия жива";
else bad "a: сессия убита без подтверждения"; fi
if grep -q "asking confirmation" "$HOME/cterm.log"; then
	ok "a: в журнале запрос подтверждения"
else bad "a: в журнале нет запроса подтверждения"; fi

# --- b) Cancel: фокус по умолчанию, Space активирует кнопку (Fyne) ---
xdotool key --clearmodifiers space
sleep 1
if window_exists; then ok "b: отказ оставил окно";
else bad "b: окно закрылось после отказа"; fi
if grep -q "window close cancelled" "$HOME/cterm.log"; then
	ok "b: отказ обработан (журнал)"
else bad "b: отказ не дошёл до обработчика"; fi
if session_alive; then ok "b: сессия жива после отказа";
else bad "b: сессия убита после отказа"; fi

# --- c) согласие закрывает окно и сессию ---
wm_close
sleep 1
# Фокус диалога - на «Cancel»; Tab переводит его на «Close Window»,
# Space активирует кнопку (Fyne: кнопка срабатывает по Enter/Space).
xdotool key --clearmodifiers Tab
xdotool key --clearmodifiers space
for _ in $(seq 1 20); do window_exists || break; sleep 0.2; done
if window_exists; then bad "c: окно не закрылось по согласию";
else ok "c: окно закрыто по согласию"; fi
for _ in $(seq 1 20); do session_alive || break; sleep 0.2; done
if session_alive; then bad "c: сессия жива после согласия";
else ok "c: сессия завершена"; fi
if state_saved; then ok "c: состояние сохранено";
else bad "c: состояние не сохранено"; fi
wait_exit "$CPID" "c"

# --- d) подтверждение выключено: закрытие сразу ---
start_cterm 2 false
wm_close
for _ in $(seq 1 20); do window_exists || break; sleep 0.2; done
if window_exists; then bad "d: окно не закрылось при confirm-close=false";
else ok "d: окно закрыто без диалога"; fi
for _ in $(seq 1 20); do session_alive || break; sleep 0.2; done
if session_alive; then bad "d: сессия жива"; else ok "d: сессия завершена"; fi
wait_exit "$CPID" "d"

# --- e) внешнее разрушение окна: состояние + штатный выход ---
start_cterm 3 ""
xdotool windowclose "$CWID" 2>/dev/null
sleep 0.5
if window_exists; then bad "e: окно не уничтожено"; fi
for _ in $(seq 1 $((WAIT_EXIT * 5))); do
	kill -0 "$CPID" 2>/dev/null || break
	sleep 0.2
done
if kill -0 "$CPID" 2>/dev/null; then
	bad "e: cterm жив без окна (п.2 бага 0021)"
	kill -9 "$CPID" 2>/dev/null
else
	wait "$CPID" 2>/dev/null; code=$?
	if [ "$code" -eq 0 ]; then ok "e: cterm вышел штатно (код 0)";
	else bad "e: cterm завершился с кодом $code (ждали 0)"; fi
fi
for _ in $(seq 1 20); do session_alive || break; sleep 0.2; done
if session_alive; then bad "e: сессия пережила выход"; else ok "e: сессия закрыта"; fi
if state_saved; then ok "e: состояние сохранено";
else bad "e: состояние не сохранено"; fi
cp "$HOME/cterm.log" "${CTERM_CLOSE_LOG:-/dev/null}" 2>/dev/null
if grep -qE "SIGABRT|munmap_chunk|SIGSEGV" "$HOME/cterm.log"; then
	bad "e: падение в C после потери окна"
else ok "e: без падений в C"; fi

printf '\n%s\n' "$([ "$fail" -eq 0 ] && echo 'ВСЕ ПРОВЕРКИ ПРОЙДЕНЫ' || echo 'ЕСТЬ ОШИБКИ')"
exit "$fail"
