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

# если проект ещё не подключил патченный GLFW — сделаем это.
# Fyne 2.8 тянет github.com/go-gl/glfw/v3.4, а стенд содержит патченные
# модули и для v3.4 (AURORA_GLFW34), и для старого v3.3 (AURORA_GLFW):
# апстримный модуль требует wayland-client новее, чем в Aurora 4.0
# (WL_MARSHAL_FLAG_DESTROY), см. FYNE-ON-AURORA.md.
if [ -f go.mod ]; then
	if grep -q 'github.com/go-gl/glfw/v3.4' go.mod; then
		if ! grep -q 'replace github.com/go-gl/glfw/v3.4/glfw' go.mod; then
			echo "[*] replace GLFW v3.4 -> $AURORA_GLFW34"
			go mod edit -replace "github.com/go-gl/glfw/v3.4/glfw=$AURORA_GLFW34"
		fi
	elif grep -q 'github.com/go-gl/glfw/v3.3' go.mod; then
		if ! grep -q 'replace github.com/go-gl/glfw/v3.3/glfw' go.mod; then
			echo "[*] replace GLFW v3.3 -> $AURORA_GLFW"
			go mod edit -replace "github.com/go-gl/glfw/v3.3/glfw=$AURORA_GLFW"
		fi
	else
		echo "[i] go-gl/glfw пока не в зависимостях — подтянется через fyne"
	fi
fi

go build -tags "$AURORA_TAGS" -o "$OUT" "$PKG"
echo "[*] готово: $OUT"
