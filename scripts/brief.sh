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

debt=0; debt_ids=""
for f in doc/ai/debt/TECH-DEBT.md doc/ai/debt/TECH-DEBT.txt doc/ai/debt/*.md; do
	[ -f "$f" ] || continue
	ids=$(grep -oE 'TD-[0-9]+' "$f" 2>/dev/null | sort -u | tr '\n' ' ')
	for id in $ids; do
		# запись реестра — абзац с ID (до пустой строки): статус в конце
		line=$(awk -v id="$id" '
			index($0, id ".") == 1 { p = 1 }
			p { print; if ($0 ~ /^[[:space:]]*$/) exit }
			' "$f" 2>/dev/null || true)
		# нет записи (упоминание/перенос) — не открытый долг
		[ -z "$line" ] && continue
		if printf '%s' "$line" | grep -qiE \
			'закрыт|принят|передан|отмен|решён|решен'; then
			:
		else
			debt=$((debt + 1)); debt_ids="$debt_ids$id "
		fi
	done
	break
done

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

adr=0; adr_ids=""
for f in doc/ai/adr/*.md; do
	[ -f "$f" ] || continue
	case "$(basename "$f")" in README*) continue ;; esac
	if grep -qiE 'Статус.*(ПРЕДЛОЖ|ОБСУЖД|НЕ ПРИНЯТ|ЧЕРНОВИК|ОТКРЫТ)' "$f" 2>/dev/null; then
		adr=$((adr + 1))
		adr_ids="$adr_ids$(basename "$f" | grep -oE '^[0-9]+' || true) "
	fi
done

echo "[BRIEF] TODO: $todo${todo_top:+ (${todo_top% })}${todo_block:+; заблокировано: $todo_block} | долг: $debt${debt_ids:+ [${debt_ids% }]}"
echo "Планы: $plans${plans_ids:+ [${plans_ids% }]}${drafts:+ +${drafts} черновик} | аудиты: $audits | ADR: $adr${adr_ids:+ [${adr_ids% }]}"
if [ "$todo" -gt 6 ]; then
	echo "Внимание: открытых пунктов больше 6 — §5.14a (список стал хранилищем)"
fi
echo "Порядок: класс I (без решений) → II (§5.14b): TODO, долг, аудит, планы, остатки."
# EOF: "brief.sh"
