#!/bin/sh
# Тест launcher'а cterm для Aurora (баг 0115, баг 0081).
#
# Что проверяется:
#   1. контракт окружения: EGL_PLATFORM=wayland, LD_LIBRARY_PATH снят,
#      XDG_RUNTIME_DIR/WAYLAND_DISPLAY/DBUS_SESSION_BUS_ADDRESS/LANG/
#      LC_ALL/FYNE_SCALE/FYNEOSK_ROW/FYNEOSK_TOP выставлены;
#   2. аргументы командной строки передаются приложению как есть;
#   3. запуск идёт в ФОНЕ с журналом (из меню ОС нет терминала), код
#      возврата приложения возвращается вызывающему;
#   4. если GPU/EGL-путь падает при старте (rc != 0), launcher ОДИН раз
#      повторяет запуск с программным рендерингом (LIBGL_ALWAYS_SOFTWARE=1)
#      и возвращает код второго запуска — «не запускается вовсе»
#      превращается в «запускается медленнее»;
#   5. CTERM_LAUNCHER_NO_FALLBACK=1 отключает откат (отладка).
#
# Использование: aurora/rpm/cterm-launcher_test.sh
# Код возврата: 0 — все проверки прошли, 1 — дефект.
set -u

HERE=$(cd "$(dirname "$0")" && pwd)
LAUNCHER="$HERE/cterm-launcher.sh"
[ -x "$LAUNCHER" ] || {
	echo "skip: нет $LAUNCHER"
	exit 0
}

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$tmp/home"

# stub-«cterm»: пишет окружение и аргументы в $STUB_OUT, падает, пока
# существует $STUB_FAIL (затем удаляет маркер — второй запуск успешен).
stub="$tmp/cterm"
cat >"$stub" <<'STUB'
#!/bin/sh
{
	printf 'EGL_PLATFORM=%s\n' "${EGL_PLATFORM:-}"
	printf 'LD_LIBRARY_PATH=%s\n' "${LD_LIBRARY_PATH:-<unset>}"
	printf 'XDG_RUNTIME_DIR=%s\n' "${XDG_RUNTIME_DIR:-}"
	printf 'WAYLAND_DISPLAY=%s\n' "${WAYLAND_DISPLAY:-}"
	printf 'DBUS=%s\n' "${DBUS_SESSION_BUS_ADDRESS:-}"
	printf 'LANG=%s\n' "${LANG:-}"
	printf 'LC_ALL=%s\n' "${LC_ALL:-}"
	printf 'FYNE_SCALE=%s\n' "${FYNE_SCALE:-}"
	printf 'FYNEOSK_ROW=%s\n' "${FYNEOSK_ROW:-}"
	printf 'FYNEOSK_TOP=%s\n' "${FYNEOSK_TOP:-}"
	printf 'SOFTWARE=%s\n' "${LIBGL_ALWAYS_SOFTWARE:-<unset>}"
	printf 'ARGS=%s\n' "$*"
	printf -- '---\n'
} >>"$STUB_OUT"
if [ -n "${STUB_FAIL:-}" ] && [ -f "$STUB_FAIL" ]; then
	rm -f "$STUB_FAIL"
	exit 3
fi
exit "${STUB_RC:-0}"
STUB
chmod +x "$stub"

# run <журнал> <файл-вывода> <аргументы cterm...>
# Дополнительные переменные для launcher - в $EXTRA (словом, без пробелов).
EXTRA=""
run() {
	log=$1
	out=$2
	shift 2
	# shellcheck disable=SC2086
	env -u EGL_PLATFORM -u LD_LIBRARY_PATH -u XDG_RUNTIME_DIR \
		-u WAYLAND_DISPLAY -u DBUS_SESSION_BUS_ADDRESS -u LC_ALL \
		-u FYNE_SCALE -u FYNEOSK_ROW -u FYNEOSK_TOP \
		$EXTRA \
		STUB_OUT="$out" CTERM_BIN="$stub" CTERM_LAUNCHER_LOG="$log" \
		CTERM_LAUNCHER_WAIT=1 HOME="$tmp/home" \
		"$LAUNCHER" "$@"
}

rc=0
fail() {
	echo "FAIL: $*"
	rc=1
}

echo "== launcher: окружение, аргументы, журнал"
EXTRA=""
: >"$tmp/out1"
run "$tmp/log1" "$tmp/out1" --mobile --mobile-fullscreen >/dev/null 2>&1
rc1=$?
[ "$rc1" -eq 0 ] || fail "успешный запуск вернул rc=$rc1"
[ -s "$tmp/out1" ] || fail "приложение не запускалось (stub не вызван)"

grep -qx 'EGL_PLATFORM=wayland' "$tmp/out1" ||
	fail "EGL_PLATFORM не выставлен в wayland"
grep -qx 'LD_LIBRARY_PATH=<unset>' "$tmp/out1" ||
	fail "LD_LIBRARY_PATH сессии не снят"
grep -qx 'WAYLAND_DISPLAY=/run/display/wayland-0' "$tmp/out1" ||
	fail "WAYLAND_DISPLAY не выставлен"
grep -qx 'FYNE_SCALE=1.0' "$tmp/out1" || fail "FYNE_SCALE не выставлен"
grep -qx 'FYNEOSK_ROW=110' "$tmp/out1" ||
	fail "планшетная высота клавиш (FYNEOSK_ROW) не выставлена"
grep -qx 'FYNEOSK_TOP=110' "$tmp/out1" ||
	fail "планшетная высота верхнего ряда (FYNEOSK_TOP) не выставлена"
grep -qx 'LANG=ru_RU.UTF-8' "$tmp/out1" || fail "LANG не выставлен"
grep -qx 'LC_ALL=ru_RU.UTF-8' "$tmp/out1" || fail "LC_ALL не выставлен"
grep -qx 'ARGS=--mobile --mobile-fullscreen' "$tmp/out1" ||
	fail "аргументы не переданы приложению"
grep -q 'cterm-launcher: start' "$tmp/log1" ||
	fail "журнал запуска не создан ($tmp/log1)"
grep -q 'rc=0' "$tmp/log1" ||
	fail "в журнале нет кода возврата приложения"

echo "== launcher: без аргументов — мобильный режим"
EXTRA=""
: >"$tmp/out0"
run "$tmp/log0" "$tmp/out0" >/dev/null 2>&1
grep -qx 'ARGS=--mobile --mobile-fullscreen' "$tmp/out0" ||
	fail "без аргументов лаунчер должен запускать --mobile --mobile-fullscreen"

echo "== launcher: код возврата приложения"
EXTRA="STUB_RC=7"
: >"$tmp/out2"
run "$tmp/log2" "$tmp/out2" >/dev/null 2>&1
rc2=$?
[ "$rc2" -eq 7 ] ||
	fail "код возврата приложения не проброшен (rc=$rc2, ждали 7)"

echo "== launcher: откат на программный рендеринг"
EXTRA="STUB_FAIL=$tmp/fail-once"
: >"$tmp/fail-once"
: >"$tmp/out3"
run "$tmp/log3" "$tmp/out3" >/dev/null 2>&1
rc3=$?
runs3=$(grep -c '^---$' "$tmp/out3" 2>/dev/null || true)
[ "$runs3" = "2" ] ||
	fail "ждали два запуска (GPU + программный), а было $runs3"
[ "$rc3" -eq 0 ] || fail "после отката rc=$rc3 (ждали 0)"
grep -q '^SOFTWARE=1$' "$tmp/out3" ||
	fail "повторный запуск не включил программный рендеринг"
grep -q 'retry with software rendering' "$tmp/log3" ||
	fail "в журнале нет записи об откате"

echo "== launcher: откат отключается"
EXTRA="STUB_FAIL=$tmp/fail-once4 CTERM_LAUNCHER_NO_FALLBACK=1"
: >"$tmp/fail-once4"
: >"$tmp/out4"
run "$tmp/log4" "$tmp/out4" >/dev/null 2>&1
rc4=$?
runs4=$(grep -c '^---$' "$tmp/out4" 2>/dev/null || true)
[ "$runs4" = "1" ] ||
	fail "при CTERM_LAUNCHER_NO_FALLBACK=1 ждали один запуск, было $runs4"
[ "$rc4" -eq 3 ] || fail "ожидали код первой попытки (3), получили $rc4"

[ "$rc" = 0 ] &&
	echo "OK: launcher выставляет окружение, пишет журнал и откатывается на llvmpipe"
exit "$rc"
