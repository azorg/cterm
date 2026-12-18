#!/usr/bin/env bash
# File: "api-snapshot.sh"
#
# Снимок публичного API cterm (go doc -all по пакетам).
#   scripts/api-snapshot.sh --write   обновить doc/SPEC/SPEC-contracts.snapshot
#   scripts/api-snapshot.sh           проверить (exit 1 при расхождении)
#
# Заголовок снимка (дата/ревизия) в сравнение не входит.

set -uo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT" || exit 2
SNAP=${SNAP:-doc/SPEC/SPEC-contracts.snapshot}
PKGS=(
  . ./pkg/vt ./pkg/yconf ./pkg/duration ./pkg/atomicwrite
  ./pkg/expandhome ./pkg/flagoptional ./pkg/proc ./pkg/tabtitle
  ./pkg/testify ./pkg/confdoc ./pkg/genconf ./pkg/fyneterm
  ./pkg/fynelayout ./pkg/fynemd ./pkg/fyneosk ./pkg/fynetouch
)

gen() {
    local p
    for p in "${PKGS[@]}"; do
        echo "================================================================"
        echo "PACKAGE $p"
        echo "================================================================"
        go doc -all "$p" 2>/dev/null || return 1
        echo
    done
}

if [ "${1:-}" = "--write" ]; then
    tmp=$(mktemp) || exit 2
    trap 'rm -f "$tmp"' EXIT
    gen > "$tmp" || { echo "api-snapshot: go doc failed" >&2; exit 2; }
    {
        echo "cterm                                   СНИМОК КОНТРАКТОВ (СГЕНЕРИРОВАНО)"
        echo "doc/SPEC/SPEC-contracts.snapshot                 Дата: $(date -u +%Y-%m-%d)"
        echo "Ревизия: $(git rev-parse --short HEAD 2>/dev/null || echo no-git)  Инструмент: go doc -all"
        echo "DO NOT EDIT: обновлять scripts/api-snapshot.sh --write."
        echo "Примечание: включает doc-текст; AST-снимок полей - отдельная задача."
        echo
        cat "$tmp"
    } > "$SNAP"
    echo "api-snapshot: written $SNAP"
    exit 0
fi

[ -f "$SNAP" ] || { echo "api-snapshot: missing $SNAP (run --write)" >&2; exit 2; }
tmp=$(mktemp) || exit 2
old=$(mktemp) || exit 2
diff_file=$(mktemp) || exit 2
trap 'rm -f "$tmp" "$old" "$diff_file"' EXIT
gen > "$tmp" || { echo "api-snapshot: go doc failed" >&2; exit 2; }
tail -n +7 "$SNAP" > "$old"
if ! diff -u "$old" "$tmp" >"$diff_file"; then
    echo "api-snapshot: API changed. Review diff and run scripts/api-snapshot.sh --write" >&2
    sed -n '1,80p' "$diff_file" >&2
    exit 1
fi
echo "api-check: ok"
