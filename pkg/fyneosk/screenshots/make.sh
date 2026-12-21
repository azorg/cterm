#!/bin/sh
# Скриншоты ВСЕХ раскладок экранной клавиатуры (pkg/fyneosk).
#
# Требует: Xvfb, xdotool, ImageMagick (import), Go с cgo (теги gui).
# Запуск: pkg/fyneosk/screenshots/make.sh [каталог]
# Результат: PNG 1200x420 с клавиатурой, прижатой к низу (одинаковый размер),
#            имена NN-<режим>-<язык>-<слой>.png; индекс — README.md.
set -eu

HERE=$(cd "$(dirname "$0")" && pwd)
ROOT=$(cd "$HERE/../../.." && pwd)
OUT=${1:-$HERE}
BIN=$(mktemp "${TMPDIR:-/tmp}/osk-shot.XXXXXX")
LOG=$(mktemp "${TMPDIR:-/tmp}/osk-shot.log.XXXXXX")
XVFB_PID=""

cleanup() {
	[ -n "${XVFB_PID:-}" ] && kill "$XVFB_PID" 2>/dev/null || true
	rm -f -- "$BIN" "$LOG"
}
trap cleanup EXIT INT TERM

echo "[*] сборка osk-shot"
(cd "$ROOT" && go build -tags gui -o "$BIN" ./pkg/fyneosk/cmd/osk-shot)

for d in $(seq 91 110); do
	Xvfb ":$d" -screen 0 1400x900x24 >/dev/null 2>&1 &
	XVFB_PID=$!
	sleep 0.4
	if DISPLAY=":$d" xdpyinfo >/dev/null 2>&1; then
		export DISPLAY=":$d"
		break
	fi
	kill "$XVFB_PID" 2>/dev/null || true
	XVFB_PID=""
done
[ -n "${XVFB_PID:-}" ] || { echo "не удалось запустить Xvfb" >&2; exit 1; }

export FYNE_SCALE=1.0
mkdir -p "$OUT"
# Чистим старые PNG: иначе после смены набора/нумерации остаются дубли.
rm -f "$OUT"/[0-9][0-9]-*.png

n=0
shot() { # shot <mode> <lang> <page> <shift> <ctrl> <collapsed> <имя>
	mode=$1 lang=$2 page=$3 shift=$4 ctrl=$5 coll=$6 name=$7
	n=$((n + 1))
	num=$(printf '%02d' "$n")
	OSKSHOT_MODE=$mode OSKSHOT_LANG=$lang OSKSHOT_PAGE=$page \
	OSKSHOT_SHIFT=$shift OSKSHOT_CTRL=$ctrl OSKSHOT_COLLAPSED=$coll \
		"$BIN" >>"$LOG" 2>&1 &
	pid=$!
	win=""
	for _ in $(seq 1 100); do
		win=$(xdotool search --pid "$pid" 2>/dev/null | head -1)
		[ -n "$win" ] && break
		sleep 0.1
	done
	if [ -z "$win" ]; then
		echo "FAIL: окно не появилось ($name)" >&2
		kill "$pid" 2>/dev/null || true
		return 1
	fi
	sleep 0.7
	import -window "$win" "$OUT/$num-$name.png"
	kill "$pid" 2>/dev/null || true
	wait "$pid" 2>/dev/null || true
	echo "  $num-$name.png"
}

for mode in portrait-full portrait-compact landscape-full landscape-compact; do
	case $mode in
	portrait-full) s=pf ;;
	portrait-compact) s=pc ;;
	landscape-full) s=lf ;;
	landscape-compact) s=lc ;;
	esac
	for lang in en ru; do
		for page in letters symbols fn; do
			shot "$mode" "$lang" "$page" off off 0 "$s-$lang-$page"
		done
	done
done

# Shift: ONE-SHOT и LOCK (буквенный слой, полные геометрии)
for lang in en ru; do
	shot portrait-full "$lang" letters once off 0 "pf-$lang-letters-shift-once"
	shot portrait-full "$lang" letters lock off 0 "pf-$lang-letters-shift-lock"
	shot landscape-full "$lang" letters once off 0 "lf-$lang-letters-shift-once"
	shot landscape-full "$lang" letters lock off 0 "lf-$lang-letters-shift-lock"
done

# Fn-слой с Shift: состояние модификатора видно (OFF/ONE-SHOT/LOCK)
shot portrait-full en fn once off 0 "pf-en-fn-shift-once"
shot portrait-full en fn lock off 0 "pf-en-fn-shift-lock"
shot landscape-full ru fn lock off 0 "lf-ru-fn-shift-lock"

# Ctrl ONE-SHOT — как выглядит «залипание» (для палитры состояний)
shot portrait-full en letters off once 0 "pf-en-letters-ctrl-once"

# Свёрнутый вид (один ряд) — для обоих языков
for lang in en ru; do
	shot portrait-full "$lang" letters off off 1 "collapsed-$lang"
done

echo "[*] готово: $n снимков в $OUT"
