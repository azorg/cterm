#!/bin/sh
# Сборка Go+Fyne приложения под Aurora.
#   ./build.sh [-o выход] [пакет]
# Пример:  ./build.sh -o /tmp/fyne-demo .
set -e
HERE=$(cd "$(dirname "$0")" && pwd)
. "$HERE/env.sh"
aurora_exec_home

OUT="./app"
if [ "$1" = "-o" ]; then OUT="$2"; shift 2; fi
PKG="${1:-.}"

echo "[*] Go: $(go version)"
echo "[*] tags: $AURORA_TAGS"
echo "[*] GLFW: $AURORA_GLFW"

# если проект ещё не подключил патченный GLFW — сделаем это
if [ -f go.mod ] && [ -d go.sum ] || [ -f go.mod ]; then
    if ! grep -q "go-gl/glfw" go.mod; then
        echo "[i] go-gl/glfw пока не в зависимостях — подтянется через fyne"
    fi
    if ! grep -q "replace github.com/go-gl/glfw" go.mod; then
        echo "[*] добавляю replace на патченный GLFW"
        go mod edit -replace github.com/go-gl/glfw/v3.3/glfw="$AURORA_GLFW"
    fi
fi

go build -tags "$AURORA_TAGS" -o "$OUT" "$PKG"
echo "[*] готово: $OUT"
