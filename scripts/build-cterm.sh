#!/bin/sh
# Сборка cterm с ПАТЧЕННЫМ Fyne (безфокусная экранная клавиатура,
# KeepFocusOnTap: тап по клавише не снимает фокус/каретку поля ввода).
#
# Почему отдельный скрипт: патч Fyne нельзя держать в go.mod (replace на
# абсолютный путь сломает сборку на другой машине), а без него экранная
# клавиатура отнимает фокус у полей (баг 0103/E-0034). Поэтому
# генерируется ВРЕМЕННЫЙ modfile (go build -modfile): go.mod не меняется.
#
#   scripts/build-cterm.sh [-o выход] [доп. аргументы go build...]
#
# По умолчанию: -o bin/cterm, теги gui.
#
# Версия и хэш сборки попадают в бинарник через -ldflags (пакет
# github.com/azorg/cterm/version), поэтому `cterm -v` печатает VERSION.txt,
# git hash и время сборки, а не 0.0.0.
set -eu

HERE=$(cd "$(dirname "$0")" && pwd)
ROOT=$(cd "$HERE/.." && pwd)
# Каталог ВЫЗОВА: относительный -o считается от него (make cterm вызывает
# скрипт из cterm/ и передаёт ../bin/cterm).
CALLER=$(pwd)
OUT="$ROOT/bin/cterm"
TAGS="gui"

while [ $# -gt 0 ]; do
	case "$1" in
	-o) OUT=$2; shift 2 ;;
	-tags) TAGS=$2; shift 2 ;;
	*) break ;;
	esac
done
case "$OUT" in
/*) ;;
*) OUT="$CALLER/$OUT" ;;
esac

"$ROOT/scripts/patch-fyne.sh" >/dev/null
DST=${FYNE_PATCH_DIR:-$HOME/.cache/cterm/fyne-patched}

TMPMOD=$(mktemp -d "${TMPDIR:-/tmp}/cterm-build.XXXXXX") || exit 1
MOD="$TMPMOD/build.mod"
SUM="$TMPMOD/build.sum"
cp "$ROOT/go.mod" "$MOD"
[ -f "$ROOT/go.sum" ] && cp "$ROOT/go.sum" "$SUM"
trap 'rm -rf -- "$TMPMOD"' EXIT INT TERM

(cd "$ROOT" && go mod edit -modfile="$MOD" \
	-replace "fyne.io/fyne/v2=$DST")

cd "$ROOT"
VER=$(cat "$ROOT/VERSION.txt" 2>/dev/null | tr -d '[:space:]')
[ -n "$VER" ] || VER=0.0.0
GIT_HASH=$(git rev-parse --short HEAD 2>/dev/null || true)
BUILD_TIME=$(date '+%Y.%m.%d-%H:%M')
LDFLAGS="-s -w -X github.com/azorg/cterm/version.Version=$VER"
[ -n "$GIT_HASH" ] && LDFLAGS="$LDFLAGS -X github.com/azorg/cterm/version.GitHash=$GIT_HASH"
[ -n "$BUILD_TIME" ] && LDFLAGS="$LDFLAGS -X github.com/azorg/cterm/version.BuildTime=$BUILD_TIME"

CGO_ENABLED=1 go build -modfile="$MOD" -tags "$TAGS" \
	-ldflags "$LDFLAGS" -o "$OUT" ./cmd/cterm "$@"
echo "built (Fyne + KeepFocusOnTap): $OUT"
