#!/bin/sh
# File: "build-docs.sh"
# Сборка ВСЕЙ документации проекта:
#   1) README.md/README.txt пакетов (gomarkdoc / go doc);
#   2) руководство пользователя RU/EN из manual/*.md:
#        doc/manual/dist/<имя>.txt, .odt, .pdf  (pandoc).
#
# Результат - ГЕНЕРИРУЕМЫЕ артефакты: README пакетов коммитятся (так принято
# в проекте), а PDF/ODT/TXT руководства - НЕТ (doc/manual/dist/ в .gitignore).
#
# Usage: scripts/build-docs.sh [--no-manual] [пакеты...]
#   --no-manual   только README пакетов
#   пакеты...     каталоги пакетов (по умолчанию - список из Makefile)
#
# Переменные: GO, GOMARKDOC, TAGS (как в Makefile).

set -eu

HERE=$(cd "$(dirname "$0")" && pwd)
ROOT=$(cd "$HERE/.." && pwd)
cd "$ROOT"

GO=${GO:-go}
TAGS=${TAGS:-gui}
GOMARKDOC=${GOMARKDOC:-$(command -v gomarkdoc 2>/dev/null || echo "$HOME/go/bin/gomarkdoc")}

# DOC_PKGS по умолчанию (Makefile передаёт свой список аргументами).
DOC_PKGS="
./cmd/cterm ./manual ./pkg/version
./pkg/confdoc ./pkg/genconf
./pkg/atomicwrite ./pkg/duration ./pkg/expandhome ./pkg/flagoptional
./pkg/fynelayout ./pkg/fynelog ./pkg/fynemd ./pkg/fyneosk ./pkg/fyneterm
./pkg/fynetouch ./pkg/proc ./pkg/tabtitle ./pkg/testify
./pkg/testify/assert ./pkg/testify/require ./pkg/touchscroll
./pkg/vt ./pkg/yconf
"

manual=yes
pkgs=""
for arg in "$@"; do
	case "$arg" in
	--no-manual) manual=no ;;
	-h|--help)
		sed -n '2,16p' "$0"
		exit 0
		;;
	*) pkgs="$pkgs $arg" ;;
	esac
done
[ -n "$pkgs" ] || pkgs=$DOC_PKGS

# build_readme <пакет> - README.md (gomarkdoc) и README.txt (go doc).
build_readme() {
	pkg=$1
	dir=${pkg#./}
	echo ">>> doc $pkg"

	if [ -x "$GOMARKDOC" ]; then
		(cd "$dir" && GOFLAGS= "$GOMARKDOC" --tags "$TAGS" -o README.md .) \
			|| { echo "error: gomarkdoc failed for $pkg" >&2; exit 1; }
	else
		echo "warning: gomarkdoc not found, README.md not updated for $pkg" >&2
	fi

	# go doc не умеет теги сборки: для gui-пакетов README.txt не собираем.
	if [ "$pkg" != "./cmd/cterm" ]; then
		(cd "$dir" && "$GO" doc -all . > README.txt) \
			|| { echo "error: go doc failed for $pkg" >&2; exit 1; }
	fi
}

for pkg in $pkgs; do
	build_readme "$pkg"
done

if [ "$manual" = yes ]; then
	"$HERE/build-manual.sh"
fi

echo ">>> docs done"
