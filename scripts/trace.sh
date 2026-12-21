#!/usr/bin/env bash
# File: "trace.sh"
#
# Матрица трассировки: теги // spec: в тестах -> требование/тест.
#   scripts/trace.sh --write   обновить doc/ai/index/TRACE.txt
#   scripts/trace.sh           проверить (exit 1 при расхождении)

set -uo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT" || exit 2
OUT=${TRACE_OUT:-doc/ai/index/TRACE.txt}

gen() {
    python3 - "$ROOT" <<'PY'
import glob, os, re, sys
root = sys.argv[1]
rows = []
for path in sorted(glob.glob(os.path.join(root, '**', '*_test.go'), recursive=True)):
    rel = os.path.relpath(path, root)
    if rel.startswith(('vendor/', 'doc/', 'build/', 'dist/', 'bin/')):
        continue
    lines = open(path, encoding='utf-8', errors='replace').read().splitlines()
    spec, origin = [], []
    for line in lines:
        m = re.match(r'\s*//\s*spec:\s*(.+)$', line)
        if m:
            spec.extend(x.strip() for x in m.group(1).split(',') if x.strip()); continue
        m = re.match(r'\s*//\s*origin:\s*(.+)$', line)
        if m:
            origin.extend(x.strip() for x in m.group(1).split(',') if x.strip()); continue
        f = re.match(r'func\s+(Test\w+)\(', line)
        if f and (spec or origin):
            for tid in spec:
                rows.append((tid, f'{rel}:{f.group(1)}', ','.join(origin)))
            spec, origin = [], []
print('cterm — матрица трассировки (сгенерировано scripts/trace.sh; DO NOT EDIT)')
print()
print('Требование | Тест | Происхождение')
print('-----------|-----|--------------')
for tid, test, org in sorted(set(rows)):
    print(f'{tid} | {test} | {org or "-"}')
PY
}

if [ "${1:-}" = "--write" ]; then
    trap 'rm -f "$OUT.tmp"' EXIT INT TERM
    gen > "$OUT.tmp" && mv "$OUT.tmp" "$OUT"
    echo "trace: written $OUT"; exit 0
fi
[ -f "$OUT" ] || { echo "trace: missing $OUT (run --write)" >&2; exit 2; }
gen > "$OUT.tmp"
diff_file=$(mktemp "${TMPDIR:-/tmp}/trace.XXXXXX.diff") || exit 2
trap 'rm -f "$OUT.tmp" "$diff_file"' EXIT INT TERM
if ! diff -u "$OUT" "$OUT.tmp" >"$diff_file"; then
    echo "trace: matrix is stale; run scripts/trace.sh --write" >&2
    sed -n '1,80p' "$diff_file" >&2
    rm -f "$OUT.tmp"; exit 1
fi
rm -f "$OUT.tmp"; echo "trace-check: ok"
