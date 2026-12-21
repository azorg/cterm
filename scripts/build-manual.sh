#!/bin/sh
# File: "build-manual.sh"
# Сборка руководства пользователя из Markdown:
#   manual/cterm-manual-ru.md, manual/cterm-manual-en.md
#     -> doc/manual/dist/<имя>.txt, .odt, .pdf
#
# Те же markdown-файлы встраиваются в бинарь (go:embed, пакет manual),
# поэтому текст существует в одном месте - без копий (SPEC U6, Q9).
#
# Usage: scripts/build-manual.sh [--out DIR]
# Требуется pandoc; PDF - weasyprint/lualatex, иначе LibreOffice из ODT.

set -eu

HERE=$(cd "$(dirname "$0")" && pwd)
ROOT=$(cd "$HERE/.." && pwd)
OUT="$ROOT/doc/manual/dist"
SRC="$ROOT/manual"
AI_RND=${AI_RND:-$HOME/work/ai-rnd}
MD_LIST_CHECK=${MD_LIST_CHECK:-$AI_RND/tools/check-md-lists.py}

while [ $# -gt 0 ]; do
	case "$1" in
	--out) OUT="${2:-}"; shift 2 ;;
	--help|-h) sed -n '2,14p' "$0"; exit 0 ;;
	*) echo "unknown arg: $1" >&2; exit 2 ;;
	esac
done

command -v pandoc >/dev/null 2>&1 || {
	echo "error: pandoc is required (apt install pandoc)" >&2
	exit 1
}

mkdir -p "$OUT"

# convert <имя-без-.md> <исходный.md>
convert() {
	name=$1
	md=$2
	[ -f "$md" ] || { echo "error: missing $md" >&2; exit 1; }
	if [ -f "$MD_LIST_CHECK" ] && ! python3 "$MD_LIST_CHECK" --check "$md"; then
		echo "error: MD-01 in $md" >&2
		exit 1
	fi

	echo ">>> $name"
	pandoc -f gfm -t plain --wrap=none -o "$OUT/$name.txt" "$md"
	pandoc -f gfm -o "$OUT/$name.odt" "$md"

	if command -v weasyprint >/dev/null 2>&1; then
		pandoc -f gfm --pdf-engine=weasyprint \
			-o "$OUT/$name.pdf" "$md" 2>/dev/null && return 0
	fi
	if command -v lualatex >/dev/null 2>&1 || command -v xelatex >/dev/null 2>&1; then
		pandoc -f gfm -o "$OUT/$name.pdf" "$md" 2>/dev/null && return 0
	fi
	if command -v soffice >/dev/null 2>&1; then
		profile=$(mktemp -d) || return 1
		trap 'rm -rf -- "$profile"' EXIT INT TERM
		set +e
		timeout 120 soffice --headless \
			"-env:UserInstallation=file://$profile" \
			--convert-to pdf --outdir "$OUT" "$OUT/$name.odt" \
			>/dev/null 2>&1
		rc=$?
		set -e
		rm -rf -- "$profile"
		trap - EXIT INT TERM
		[ "$rc" = 0 ] && return 0
	fi
	echo "warning: no PDF engine found, $name.pdf not built" >&2
}

for md in "$SRC"/cterm-manual-*.md; do
	[ -f "$md" ] || continue
	base=$(basename "$md" .md)
	convert "$base" "$md"
done

echo ">>> done: $OUT"
ls -l "$OUT"
