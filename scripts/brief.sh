#!/usr/bin/env bash
# brief.sh — сводка состояния проекта для первой реплики агента.
#
# Регламент §5.1: в начале сессии агент читает AGENTS.md и даёт краткую
# справку по открытым работам, а не начинает с правок. Состав справки:
# TODO, техдолг, планы, незакрытые аудиты, нереализованные ADR; порядок
# выбора — §5.14b.
#
#   scripts/brief.sh [путь]        # по умолчанию текущий каталог
#
# Выход: текст (≤ 12 строк). Код 0 всегда: справка — не гейт.

set -uo pipefail
ROOT=${1:-.}
cd "$ROOT" 2>/dev/null || { echo "brief: нет каталога $ROOT"; exit 0; }

todo=0; todo_top=""; todo_block=0
if [ -f TODO.md ]; then
	# открытые пункты: «[ ]» в планах, «[~]» в работе, «[!]» заблокировано
	# (закрытые [x]/[-] в TODO не хранятся - D-05, §5.14/§5.14a);
	# пункты - строкой «[ ] …» или строкой таблицы «| [ ] ID …»
	open='^(\|[[:space:]]*)?\[[[:space:]~!]\]'
	blocked='^(\|[[:space:]]*)?\[!\]'
	todo=$(grep -cE "$open" TODO.md 2>/dev/null || true)
	todo_block=$(grep -cE "$blocked" TODO.md 2>/dev/null || true)
	todo_top=$(grep -E "$open" TODO.md 2>/dev/null \
		| grep -oE '\[[[:space:]~!]\][^A-Za-zА-Яа-я]*[A-Za-zА-Яа-я]+-[0-9]+' \
		| grep -oE '[A-Za-zА-Яа-я]+-[0-9]+' | head -3 | tr '\n' ' ')
fi
todo=${todo:-0}; todo_block=${todo_block:-0}

debt=0; debt_ids=""; debt_brief=""; debt_flag=""
for tool in "${AI_RND:-$HOME/work/ai-rnd}/tools/debt_check.py" "$HOME/work/ai-rnd/tools/debt_check.py"; do
	[ -f "$tool" ] && command -v python3 >/dev/null 2>&1 || continue
	line=$(python3 "$tool" --brief --root "$ROOT" 2>/dev/null || true)
	if [ -n "$line" ]; then
		debt_brief=$(printf '%s' "$line" | sed 's/^долг: //; s/ | красный флаг:.*//')
		debt_flag=$(printf '%s' "$line" | sed -n 's/.*красный флаг: //p')
		debt=$(printf '%s' "$debt_brief" | grep -oE '^[0-9]+' || true)
		debt_ids=$(printf '%s' "$debt_brief" | grep -oE 'TD-[0-9]+' | tr '\n' ' ')
		break
	fi
done
if [ -z "$debt_brief" ]; then
	f=doc/ai/debt/TECH-DEBT.md
	if [ -f "$f" ]; then
		debt=$(sed -n '/DEBT-SUMMARY:BEGIN/,/DEBT-SUMMARY:END/p' "$f" 2>/dev/null \
			| sed -n 's/^Активный долг: \([0-9]*\).*/\1/p' | head -1)
		debt_ids=$(sed -n '/DEBT-SUMMARY:BEGIN/,/DEBT-SUMMARY:END/p' "$f" 2>/dev/null \
			| sed -n 's/^Очередь возврата (FIFO): //p' | head -1 | grep -oE 'TD-[0-9]+' | tr '\n' ' ')
		debt_flag=$(sed -n '/DEBT-SUMMARY:BEGIN/,/DEBT-SUMMARY:END/p' "$f" 2>/dev/null \
			| sed -n 's/^Красный флаг: \([^— ]*\).*/\1/p' | head -1)
	fi
fi
debt=${debt:-0}

plans=0; plans_ids=""; drafts=0
for f in doc/ai/plans/*.md; do
	[ -f "$f" ] || continue
	case "$(basename "$f")" in README*|PLANS-STATUS*|INDEX*) continue ;; esac
	# статус — в шапке; отдельно «в работе» и «черновик»
	frag=$(head -10 "$f" 2>/dev/null | grep -m1 -i 'статус' \
		| sed 's/.*[Сс]татус//' | sed 's/^[[:space:]:|]*//' | cut -d'|' -f1 | cut -d';' -f1 | cut -d',' -f1)
	[ -z "${frag// /}" ] && continue
	if printf '%s' "$frag" | grep -qiE 'исполнен|выполнен|закрыт|заверш|отмен|принят|действует'; then
		continue
	fi
	if printf '%s' "$frag" | grep -qiE 'в работе|ожида|идёт|идет'; then
		plans=$((plans + 1))
		plans_ids="$plans_ids$(basename "$f" | grep -oE '^[0-9]+' || true) "
	elif printf '%s' "$frag" | grep -qiE 'черновик|предложен|согласован'; then
		drafts=$((drafts + 1))
	fi
done

audits=0
for f in doc/ai/audit/*.md doc/ai/audit/*.txt; do
	[ -f "$f" ] || continue
	case "$(basename "$f")" in README*) continue ;; esac
	if grep -qiE 'Статус[:|][^|]*\b(ОТКРЫТ|В РАБОТЕ|НЕ ЗАКРЫТ)' "$f" 2>/dev/null; then
		audits=$((audits + 1))
	fi
done

bugs=0; bugs_ids=""
for f in doc/ai/bugs/*.md doc/ai/bugs/*.txt; do
	[ -f "$f" ] || continue
	case "$(basename "$f")" in README*) continue ;; esac
	# статус — в шапке отчёта: строка таблицы «| Статус | … |» или проза
	# «Статус: ИСПРАВЛЕН.»; регистр перечислен явно — LC_ALL=C не
	# сворачивает кириллицу в grep -i. Документ без закрывающего маркера
	# считается незакрытым.
	hdr=$(head -20 "$f" 2>/dev/null || true)
	st=$(printf '%s\n' "$hdr" | grep -m1 -E 'Статус[[:space:]]*[:|]' || true)
	closed_re='ИСПРАВЛЕН|исправлен|Исправлен|ЗАКРЫТ|закрыт|Закрыт|РЕШЕН|решен|Решен|РЕШЁН|решён|Решён|ОТМЕН|отмен|Отмен|ПРИНЯТ|принят|Принят|НЕ ВОСПРОИЗВЕДЁН|НЕ ВОСПРОИЗВЕДЕН|не воспроизведён|не воспроизведен|Не воспроизведён|Не воспроизведен'
	open_re='ОТКРЫТ|открыт|Открыт|В РАБОТЕ|в работе|В работе|АКТИВ|актив|Актив|NEW|НЕ ЗАКРЫТ|не закрыт|Не закрыт|НЕ ИСПРАВЛЕН|не исправлен|Не исправлен'
	neg_re='(НЕ|не|Не)[[:space:]]+(ИСПРАВЛЕН|исправлен|Исправлен|ЗАКРЫТ|закрыт|Закрыт)'
	if [ -n "$st" ]; then
		if printf '%s' "$st" | grep -qE "$open_re"; then
			bugs=$((bugs + 1)); bugs_ids="$bugs_ids$(basename "$f" | grep -oE '^[0-9]+' || true) "
			continue
		fi
		printf '%s' "$st" | grep -qE "$closed_re" && continue
	else
		if printf '%s' "$hdr" | grep -qE "$neg_re"; then
			bugs=$((bugs + 1)); bugs_ids="$bugs_ids$(basename "$f" | grep -oE '^[0-9]+' || true) "
			continue
		fi
		printf '%s' "$hdr" | grep -qE "$closed_re" && continue
	fi
	bugs=$((bugs + 1)); bugs_ids="$bugs_ids$(basename "$f" | grep -oE '^[0-9]+' || true) "
done

adr=0; adr_ids=""
for f in doc/ai/adr/*.md; do
	[ -f "$f" ] || continue
	case "$(basename "$f")" in README*) continue ;; esac
	if grep -qiE 'Статус.*(ПРЕДЛОЖ|ОБСУЖД|НЕ ПРИНЯТ|ЧЕРНОВИК|ОТКРЫТ)' "$f" 2>/dev/null; then
		adr=$((adr + 1))
		adr_ids="$adr_ids$(basename "$f" | grep -oE '^[0-9]+' || true) "
	fi
done

backlog_line=""
for tool in "$ROOT/scripts/backlog_check.py" "${AI_RND:-$HOME/work/ai-rnd}/tools/backlog_check.py"; do
	if [ -f "$tool" ] && command -v python3 >/dev/null 2>&1; then
		line=$(python3 "$tool" --brief --root "$ROOT" 2>/dev/null || true)
		if [ -n "$line" ]; then backlog_line=$line; break; fi
	fi
done
if [ -z "$backlog_line" ] && [ -d doc/ai/backlog ]; then
	bn=0; bids=""
	for f in doc/ai/backlog/[0-9]*.md; do
		[ -f "$f" ] || continue
		st=$(grep -m1 -E '^- Статус:' "$f" 2>/dev/null | sed 's/^- Статус:[[:space:]]*//' || true)
		case "$st" in В\ ПЛАНАХ*|В\ ПРОЦЕССЕ*|ОТЛОЖЕНО*) bn=$((bn+1));
			bids="$bids BL-$(basename "$f" | grep -oE '^[0-9]+')" ;; esac
	done
	if [ "$bn" -gt 0 ]; then backlog_line="Бэклог: $bn [$bids ]"; backlog_line=${backlog_line% ]}]; else backlog_line="Бэклог: 0"; fi
fi

echo "[BRIEF] TODO: $todo${todo_top:+ (${todo_top% })}${todo_block:+; заблокировано: $todo_block} | долг: $debt${debt_ids:+ [${debt_ids% }]}"
echo "Планы: $plans${plans_ids:+ [${plans_ids% }]}${drafts:+ +${drafts} черновик} | аудиты: $audits | дефекты: $bugs${bugs_ids:+ [${bugs_ids% }]} | ADR: $adr${adr_ids:+ [${adr_ids% }]}"
if [ "$todo" -gt 6 ]; then
	echo "Внимание: открытых пунктов больше 6 — §5.14a (список стал хранилищем)"
fi
if [ "$debt_flag" = "ДА" ]; then
	echo "КРАСНЫЙ ФЛАГ ДОЛГА: новые функции не брать до решения владельца (SPEC-T §6)."
fi
[ -n "$backlog_line" ] && echo "$backlog_line"
lessons_line=""
for tool in "$ROOT/scripts/lessons_check.py" "${AI_RND:-$HOME/work/ai-rnd}/tools/lessons_check.py"; do
	if [ -f "$tool" ] && command -v python3 >/dev/null 2>&1; then
		line=$(python3 "$tool" --brief --root "$ROOT" 2>/dev/null || true)
		if [ -n "$line" ]; then lessons_line=$line; break; fi
	fi
done
[ -n "$lessons_line" ] && echo "$lessons_line"
echo "Порядок: класс I (без решений) → II (§5.14b): TODO, долг, аудит, планы, остатки."
# EOF: "brief.sh"
