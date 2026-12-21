#!/usr/bin/env bash
# stress-find.sh — воспроизводимый стресс-прогон cterm на тяжёлом выводе.
#
# Что делает (SPEC Q3/T8):
#   1. go-тесты pkg/fyneterm с реальным pty (CTERM_STRESS=1, -race):
#      движок, виджет и ресайз во время флуда;
#   2. запуск собранного bin/cterm под Xvfb с той же командой и проверкой
#      stderr на паники/фатальные ошибки.
#
# Использование:
#   stress-find.sh [КОМАНДА]
#   stress-find.sh                 # по умолчанию: find /
#   stress-find.sh 'find / -xdev'  # только корневая ФС
#
# Переменные: CTERM_BIN (по умолчанию ../bin/cterm), TIMEOUT (300 c).
# Код возврата: 0 - падений нет, 1 - найдена паника/ошибка.
set -uo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$here"
cmd="${1:-find /}"
bin="${CTERM_BIN:-$root/bin/cterm}"
timeout="${TIMEOUT:-300}"
rc=0

say() { printf '== %s\n' "$*"; }

# 1. Тесты с реальным pty (движок, виджет, ресайз под флудом).
say "go test: pkg/fyneterm stress (command: $cmd)"
if ! (cd "$root" && CTERM_STRESS=1 CTERM_STRESS_CMD="$cmd" \
	go test -race -count=1 -timeout 30m -run 'Test_Stress' ./pkg/fyneterm/); then
	rc=1
fi

# 2. Само приложение под Xvfb: то, что видит пользователь.
if [ ! -x "$bin" ]; then
	say "пропуск GUI-прогона: нет $bin (соберите make cterm)"
	exit "$rc"
fi
if ! command -v xvfb-run >/dev/null 2>&1; then
	say "пропуск GUI-прогона: нет xvfb-run"
	exit "$rc"
fi

say "GUI: $bin -g 120x40 -e $cmd (timeout ${timeout}s)"
# Изоляция состояния: прогон не должен трогать настоящие cterm.yaml и
# window.yaml пользователя.
tmp_home="$(mktemp -d)"
out="$(mktemp)"
trap 'rm -rf -- "$tmp_home" "$out"' EXIT INT TERM
set +e
# setsid внутри xvfb-run: приложение и его дочерние программы (find) - в
# своей сессии, чтобы после прогона не осталось сирот.
XDG_CONFIG_HOME="$tmp_home/cfg" XDG_STATE_HOME="$tmp_home/state" \
	timeout "$timeout" xvfb-run -a setsid "$bin" -g 120x40 -e sh -c "$cmd" \
	>"$out" 2>&1
code=$?
set -e
# 124 - таймаут: команда не успела, это не падение.
if [ "$code" -ne 0 ] && [ "$code" -ne 124 ]; then
	say "GUI-прогон завершился с кодом $code"
	rc=1
fi
if grep -Eiq 'panic:|fatal error:|runtime: goroutine|SIGSEGV|SIGABRT' "$out"; then
	say "НАЙДЕНА ПАНИКА в выводе:"
	sed -n '1,120p' "$out"
	rc=1
else
	say "паник нет (код $code, вывод $(wc -c <"$out") байт)"
fi
trap - EXIT INT TERM
rm -rf -- "$tmp_home" "$out"

exit "$rc"

