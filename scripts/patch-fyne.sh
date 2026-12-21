#!/bin/sh
# Патч Fyne 2.8.x для БЕЗФОКУСНОЙ экранной клавиатуры (баг 0103).
#
# Проблема: драйвер Fyne (internal/driver/glfw/window.go) при клике по
# объекту, который не реализует fyne.Focusable, вызывает Canvas().Unfocus(),
# если сфокусированный виджет не под точкой клика. Тап по экранной
# клавиатуре снимал фокус с поля ввода (каретка/выделение пропадали).
#
# Патч даёт объектам опт-аут: интерфейс
#     KeepFocusOnTap() bool
# Если объект под курсором возвращает true, фокус НЕ снимается. Клавиши
# fyneosk реализуют его (см. pkg/fyneosk/panel.go).
#
# Использование:
#   scripts/patch-fyne.sh          # создать/обновить патченную копию Fyne
#   scripts/patch-fyne.sh --check  # только проверить, применён ли патч
#
# Копия: ${FYNE_PATCH_DIR:-$HOME/.cache/cterm/fyne-patched}
# Сборка с ней:
#   go mod edit -replace fyne.io/fyne/v2=$FYNE_PATCH_DIR
#   go build ...
#   go mod edit -dropreplace fyne.io/fyne/v2
set -eu

HERE=$(cd "$(dirname "$0")" && pwd)
ROOT=$(cd "$HERE/.." && pwd)
PATCH="$ROOT/patches/fyne-nofocus.patch"
DST=${FYNE_PATCH_DIR:-$HOME/.cache/cterm/fyne-patched}
case "$DST" in ""|"/"|"."|"..") echo "error: unsafe FYNE_PATCH_DIR: $DST" >&2; exit 1 ;; esac

command -v go >/dev/null 2>&1 || { echo "error: go not found" >&2; exit 1; }
[ -f "$PATCH" ] || { echo "error: patch not found: $PATCH" >&2; exit 1; }

if [ "${1:-}" = "--check" ]; then
	if [ -f "$DST/internal/driver/glfw/window.go" ] &&
		grep -q KeepFocusOnTap "$DST/internal/driver/glfw/window.go"; then
		echo "patch applied: $DST"
		exit 0
	fi
	echo "patch NOT applied: $DST" >&2
	exit 1
fi

MODCACHE=$(go env GOMODCACHE)
VER=$(cd "$ROOT" && go list -m -f '{{.Version}}' fyne.io/fyne/v2)
SRC="$MODCACHE/fyne.io/fyne/v2@$VER"
[ -d "$SRC" ] || { echo "error: Fyne module not found in cache: $SRC" >&2; exit 1; }

rm -rf -- "$DST"
mkdir -p "$(dirname "$DST")"
cp -a "$SRC" "$DST"
chmod -R u+w "$DST"
(cd "$DST" && patch -p1 --forward <"$PATCH")
chmod -R u+w "$DST"
echo "done: $DST (Fyne $VER + KeepFocusOnTap)"
