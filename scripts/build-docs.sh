#!/bin/sh
# File: "build-docs.sh"
# Сборка ВСЕЙ документации проекта:
#   1) README.md/README.txt пакетов (ai-rnd/tools/godocmd + go doc -all,
#      см. `make readme` и godocmd.conf; gomarkdoc выведен — ai-rnd D-20);
#   2) руководство пользователя RU/EN из manual/*.md:
#        doc/manual/dist/<имя>.txt, .odt, .pdf  (pandoc).
#
# Результат - ГЕНЕРИРУЕМЫЕ артефакты: README пакетов коммитятся (так принято
# в проекте), а PDF/ODT/TXT руководства - НЕТ (doc/manual/dist/ в .gitignore).
#
# Usage: scripts/build-docs.sh [--no-manual] [--readme]
#   --no-manual   только README пакетов
#   --readme      только README пакетов (синоним --no-manual)
# Список пакетов и их флаги (-tags, skip) — godocmd.conf; перечень пакетов
# берётся из `go list ./...` (README.md) и того же конфига (README.txt).
#
# Переменные: AI_RND, GODOCMD, README_TXT (как в Makefile).

set -eu

HERE=$(cd "$(dirname "$0")" && pwd)
ROOT=$(cd "$HERE/.." && pwd)
cd "$ROOT"

GO=${GO:-go}
AI_RND=${AI_RND:-$HOME/work/ai-rnd}
GODOCMD=${GODOCMD:-$AI_RND/bin/godocmd}
README_TXT=${README_TXT:-$AI_RND/tools/readme-txt.sh}

manual=yes
for arg in "$@"; do
	case "$arg" in
	--no-manual|--readme) manual=no ;;
	-h|--help)
		sed -n '2,17p' "$0"
		exit 0
		;;
	*)
		echo "build-docs.sh: unknown option $arg" >&2
		exit 2
		;;
	esac
done

# README пакетов: MD — godocmd (исключения/теги — godocmd.conf),
# TXT — go doc -all через readme-txt.sh (тот же конфиг).
[ -x "$GODOCMD" ] || { echo "error: no $GODOCMD (make -C $AI_RND godocmd)" >&2; exit 1; }
"$GODOCMD" -all -outdir . -links relative
sh "$README_TXT" .

if [ "$manual" = yes ]; then
	"$HERE/build-manual.sh"
fi

echo ">>> docs done"
