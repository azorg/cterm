# Процессы ai-rnd 0.0.2

| Поле | Значение |
|---|---|
| Дата | 2026-12-14 |
| Норма | §4.8, §5.3, §6.1, §7.12 |
| План миграции | `0015.plan-ai-rnd-0.0.2.md` |

## 1. Приоритет

Локальные правила дополняют ai-rnd. При расхождении в части процесса
действует ai-rnd; при риске потери данных, контракта или необратимой
операции — остановка и вопрос владельцу.

## 2. Пакет изменения SPEC (`PR-49`)

Изменение `REQ/AC/INV` или контракта живёт в `doc/ai/changes/NNNN-<slug>/`:
`proposal.md`, `spec-delta.md`, `tasks.md`. Шаблоны — в ai-rnd
`templates/`; дельта — `ADDED/MODIFIED/REMOVED`; после применения —
`doc/ai/changes/archive/YYYY-MM-DD-NNNN-<slug>/`. Гейт:
`make change-check`. `SPEC` не правится вне дельты.

## 3. Готовность и решения (`PR-50`)

Планы `0015+` содержат раздел «Готовность»: владелец, решения класса
B, AC/тест-план, откат, доказательства. Открытый B блокирует старт.
Очередь — `doc/ai/quality/DECISION-QUEUE.tsv`; бриф — `make decisions`.

## 4. Волны и findings (`PR-51`)

План содержит таблицу волн: вход, шаги, выход, проверка, свежая сессия.
Память волны — `doc/ai/plans/NNNN.findings.md`, не чат; следующая волна
читает файлы. Гейт — `make plan-check`.

## 5. Доказательства и retirement (`PR-52`)

Для каждого `AC` — `EV-*` в `doc/ai/quality/EVIDENCE.tsv`: команда,
exit, файлы, fingerprint, артефакт, остаточный риск. Правка файла после
записи — `STALE`; гейт `make evidence-check`. Мёртвая ветка/fallback
имеет «Триггер удаления» в пункте долга.

## 6. Проверки

```bash
make change-check
make plan-check
make decisions
make evidence-check
```

`process-check` объединяет четыре гейта; `AI_RND`/`PLAN_SINCE` — в
`Makefile`. Без ai-rnd цели дают `SKIP`, а не ложный PASS. Сюда же входят
`make sast-gate` (baseline секретов/SAST) и `make docs-check` (MD-01 и
обезличивание ANON-01/02); история метрик — `doc/ai/quality/METRICS-HISTORY.tsv`.

## 7. Протоколы проверок

Стенд, железо, ручная и приёмочная проверка оформляются протоколом
`doc/ai/qa/NNNN.protocol-<тема>.md` (шаблон — `templates/protocol.md`).
Протокол — историческое событие: время/место, объект, средства, условия,
воспроизводимость, методика, ожидание/факт, недостатки, основание,
выводы, рекомендации, метрики, evidence. Проверка — `make qa-check`.

## 8. Практики RSCH-0016 (план 0007)

Перенесено по свойству проекта (исследование 0016, план 0007 ai-rnd).
Термины — по ai-rnd `REGULATION.md` §13.F, `FAQ.md`, `ABBREVIATIONS.md`;
локальный глоссарий — `doc/ai/GLOSSARY.md`/`FAQ.md`.

- Классы знания: инварианты реализации — `doc/ai/quality/CODE-INVARIANTS.md`
  (`INV-01`), ловушки — `doc/ai/quality/PITFALLS.md` (`PIT-01`),
  журнал значимых замеров `doc/ai/load/BENCH-LOG.md`, статусы актуальности/отзыва.
- Гейты и приёмка: негативный контроль/мутант для нового гейта;
  эталон с измеренным шумом; штамп исполняемого артефакта, чистота
  контура и точка раскатки в приёмке (`ACC-01`).
- Передача и решения: `HANDOFF-*.md` о состоянии не заводятся (кроме
  `agents/HANDOFF-*` с TTL) — `HAND-01`; вход сессии — в постоянном
  плане/`STATE`; развилка владельцу — пакетом (варианты, цена,
  рекомендация, что блокирует); аудит дрейфа — с опровержением;
  записка потребителю — при изменении внешнего контракта (`CONS-01`).
- Шаблоны ai-rnd: `templates/CODE-INVARIANTS.md`, `pitfall.md`,
  `bench-log.md`, `baseline.md`, `acceptance.md`, `protocol.md`,
  `decision.md`, `drift-audit.md`, `notice.md`.
- Проверки: `make process-check`, `make audit` (P2-коды ai-rnd-check);
  старые записи не переписываются, для них — `P2`/waiver.
