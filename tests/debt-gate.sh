#!/usr/bin/env bash
# File: "debt-gate.sh"
#
# Регресс AC-DEBT-02 / SPEC-T: гейт технического долга. Проверяет:
#   1) инструмент есть, реестр проекта проходит;
#   2) сводка-расхождение — FAIL (DB-03);
#   3) ЗАКРЫТ без доказательства — FAIL (DB-02);
#   4) ПЕРЕДАНО без подтверждения — FAIL (DB-02);
#   5) ЗАБЛОКИРОВАН/>3 активных/>30 дней — FAIL (DB-04).
#
# Сообщения - английские, комментарии - русский.

set -u
ROOT=$(cd "$(dirname "$0")" && pwd)
while [ ! -d "$ROOT/doc/ai" ] && [ "$ROOT" != "/" ]; do
	ROOT=$(dirname "$ROOT")
done
cd "$ROOT" || exit 1
AI_RND=${AI_RND:-$HOME/work/ai-rnd}
TOOL="$AI_RND/tools/debt_check.py"

fail() { echo "FAIL: $*" >&2; exit 1; }

[ -f "$TOOL" ] || { echo "SKIP: $TOOL not found (ai-rnd)"; exit 0; }
python3 "$TOOL" --check --root "$ROOT" >/dev/null ||
	fail "repository debt registry failed debt-check"

TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
mkdir -p "$TMP/doc/ai/debt"

reg() {
	local heading body tid
	heading=$(printf '%s\n' "$1" | head -1)
	tid=${heading:4}
	body=$(printf '%s\n' "$1" | tail -n +2)
	rm -f "$TMP/doc/ai/debt/"????.fixture.md
	printf '# ТЕХНИЧЕСКИЙ ДОЛГ %s\n%s\n' "$tid" "$body" >"$TMP/doc/ai/debt/0${tid:3}.fixture.md"
	printf '# Реестр\n' >"$TMP/doc/ai/debt/TECH-DEBT.md"
}

closed() {
	cat <<'EOF2'
### TD-001
- Приоритет: P2
- Статус: ЗАКРЫТ 2026-12-01
- Тема: пример
- Пакеты: pkg/x
- Источник: тест
- Доказательство: Test_X
EOF2
}

reg "$(closed)"
python3 "$TOOL" --update --root "$TMP" --today 2026-12-18 >/dev/null ||
	fail "clean registry did not pass --update"
python3 "$TOOL" --check --root "$TMP" --today 2026-12-18 >/dev/null ||
	fail "clean registry did not pass debt-check"

sed -i 's/Не активный: 1/Не активный: 9/' "$TMP/doc/ai/debt/TECH-DEBT.md"
python3 "$TOOL" --check --root "$TMP" --today 2026-12-18 >"$TMP/out" 2>&1 &&
	fail "stale summary passed the gate"
grep -q '^DB-03:' "$TMP/out" || fail "stale summary not reported as DB-03"

reg "$(closed | sed 's/Доказательство: Test_X/Доказательство: —/')"
python3 "$TOOL" --check --root "$TMP" --today 2026-12-18 >"$TMP/out" 2>&1 &&
	fail "closed without proof passed the gate"
grep -q '^DB-02:' "$TMP/out" || fail "closed without proof not reported as DB-02"

reg "$(cat <<'EOF2'
### TD-002
- Приоритет: P3
- Статус: ПЕРЕДАНО 2026-12-02
- Тема: пример
- Пакеты: pkg/x
- Источник: тест
- Куда: projB
- Подтверждение: —
EOF2
)"
python3 "$TOOL" --check --root "$TMP" --today 2026-12-18 >"$TMP/out" 2>&1 &&
	fail "transfer without acknowledgement passed the gate"
grep -q '^DB-02:' "$TMP/out" || fail "transfer without ack not reported as DB-02"

reg "$(cat <<'EOF2'
### TD-003
- Приоритет: P2
- Статус: ЗАБЛОКИРОВАН 2026-12-10
- Тема: нужен стенд
- Пакеты: pkg/x
- Источник: тест
- Условие/блокер: стенд
- Владелец: владелец
- Пересмотр: 2027-01-10
- Обновлено: 2026-12-10
EOF2
)"
python3 "$TOOL" --update --root "$TMP" --today 2026-12-18 >"$TMP/out" 2>&1 &&
	fail "blocked debt did not raise red flag"
grep -q '^DB-04:' "$TMP/out" || fail "red flag not reported as DB-04"

echo "OK: tech debt registry gate (SPEC-T/AC-DEBT-02)"
exit 0
