# cterm — РЕЕСТР ТЕХНИЧЕСКОГО ДОЛГА

| Поле | Значение |
|---|---|
| Файл | `doc/ai/debt/TECH-DEBT.md` |
| Дата | 2026-12-18 |
| Владелец | Автор проекта |
| Норматив | `doc/SPEC/SPEC-T-debt.md` |
| Статус | действует |

Реестр — единственный источник состояния долга. Правила —
`doc/SPEC/SPEC-T-debt.md` (`REQ-DEBT-001..008`), указатель —
`doc/ai/debt/README.md`. Запись `TD-NNN` не удаляется, ID не
переиспользуется. Сводка ниже генерируется
`python3 $AI_RND/tools/debt_check.py --update --root .` (гейт
`make debt-check`) и руками не правится. Очередь возврата — FIFO внутри
приоритета (P1 -> P4, затем ID); красный флаг — стоп новой разработки.

## Сводка (генерируется; не править вручную)

<!-- DEBT-SUMMARY:BEGIN -->
Активный долг: 0 (ОТКРЫТ 0, В РАБОТЕ 0, ЗАБЛОКИРОВАН 0)
Не активный: 16 (ПРИНЯТ 1, ПЕРЕДАНО 0, ЗАКРЫТ 15, ОТМЕНЁН 0)
Очередь возврата (FIFO): нет
Красный флаг: НЕТ
<!-- DEBT-SUMMARY:END -->

## Реестр

### TD-001
- Приоритет: P2
- Статус: ЗАКРЫТ 2026-12-12
- Тема: Приложения A-G к SPEC не выделены
- Пакеты: SPEC, doc/ai/debt
- Источник: аудит 2026-12-12, TD-001
- Доказательство: Созданы SPEC-A..G; смысл не менялся
- Ссылки: doc/SPEC/SPEC-A-architecture.md..SPEC-G-test-basis.md

### TD-002
- Приоритет: P2
- Статус: ЗАКРЫТ 2026-12-12
- Тема: Нет снимка контрактов API пакетов
- Пакеты: scripts/api-snapshot.sh, doc/SPEC
- Источник: аудит 2026-12-12, TD-002
- Доказательство: doc/SPEC/SPEC-contracts.snapshot + scripts/api-snapshot.sh; make api-check в check (CR-0001, D-02)
- Ссылки: doc/ai/quality/DECISIONS.md D-02; scripts/api-snapshot.sh; make api-check

### TD-003
- Приоритет: P2
- Статус: ЗАКРЫТ 2026-12-12
- Тема: Трассировка требований не привязана к тестам
- Пакеты: scripts/trace.sh, doc/ai/index
- Источник: аудит 2026-12-12, TD-003
- Доказательство: Теги // spec:, scripts/trace.sh, doc/ai/index/TRACE.txt, make trace-check в check
- Ссылки: scripts/trace.sh; doc/ai/index/TRACE.txt; make trace-check

### TD-004
- Приоритет: P2
- Статус: ЗАКРЫТ 2026-12-12
- Тема: IDEA отсутствовала
- Пакеты: IDEA.md, doc/SPEC
- Источник: аудит 2026-12-12, TD-004
- Доказательство: IDEA.md создан и перенесён в корень 2026-12-17; IDEA.pdf; make idea-check
- Ссылки: IDEA.md; IDEA.pdf; make idea-check

### TD-005
- Приоритет: P2
- Статус: ЗАКРЫТ 2026-12-12
- Тема: Приложения R/S/N/H отсутствовали
- Пакеты: doc/SPEC
- Источник: аудит 2026-12-12, TD-005
- Доказательство: Созданы SPEC-R-tools, SPEC-S-certification, SPEC-N-doc-tree, SPEC-H-traceability
- Ссылки: doc/SPEC/SPEC-R-tools.md; SPEC-S-certification.md; SPEC-N-doc-tree.md; SPEC-H-traceability.md

### TD-006
- Приоритет: P2
- Статус: ЗАКРЫТ 2026-12-12
- Тема: Реестры долга и решений отсутствовали
- Пакеты: doc/ai/debt, doc/ai/quality
- Источник: аудит 2026-12-12, TD-006
- Доказательство: Созданы doc/ai/debt/TECH-DEBT.md и doc/ai/quality/DECISIONS.md
- Ссылки: doc/ai/debt/TECH-DEBT.md; doc/ai/quality/DECISIONS.md

### TD-007
- Приоритет: P2
- Статус: ЗАКРЫТ 2026-12-12
- Тема: SPEC-MOBILE/SPEC-TOUCH не объявляют наследование
- Пакеты: doc/SPEC
- Источник: аудит 2026-12-12, TD-007
- Доказательство: Добавлен блок НАСЛЕДОВАНИЕ в SPEC-MOBILE/TOUCH; отклонения M1-M13/T1-T10
- Ссылки: doc/SPEC/SPEC-MOBILE.md; doc/SPEC/SPEC-TOUCH.md

### TD-009
- Приоритет: P2
- Статус: ЗАКРЫТ 2026-12-14
- Тема: Координационная обвязка agents/ неполная
- Пакеты: agents/
- Источник: аудит 2026-12-12, TD-009
- Доказательство: Добавлены agents/coord.sh, README.md, wait-continue.sh, HANDOFF.template.md, locks/ (план 0016)
- Ссылки: agents/coord.sh; agents/README.md; план 0016

### TD-010
- Приоритет: P2
- Статус: ЗАКРЫТ 2026-12-14
- Тема: Секреты и SAST не входили в гейт
- Пакеты: scripts/sast-gate.sh, doc/ai/quality
- Источник: план 0016, TD-010
- Доказательство: scripts/sast-gate.sh, SAST-BASELINE.tsv, make sast-gate в check/CI (secrets=0, sast=0)
- Ссылки: scripts/sast-gate.sh; doc/ai/quality/SAST-BASELINE.tsv; make sast-gate

### TD-011
- Приоритет: P2
- Статус: ЗАКРЫТ 2026-12-14
- Тема: История метрик — TXT-проза, не TSV
- Пакеты: scripts/quality-metrics.sh, doc/ai/quality
- Источник: план 0016, TD-011
- Доказательство: METRICS-HISTORY.tsv, scripts/quality-metrics.sh, make metrics; старая запись в doc/history
- Ссылки: doc/ai/quality/METRICS-HISTORY.tsv; scripts/quality-metrics.sh

### TD-012
- Приоритет: P2
- Статус: ЗАКРЫТ 2026-12-14
- Тема: Закрытые план/дефект без обязательных разделов §5.13
- Пакеты: doc/ai/plans, doc/ai/bugs
- Источник: план 0016, TD-012
- Доказательство: Добавлены разделы в план 0015 и дефект 0032; DOC-04/DOC-05 сняты
- Ссылки: doc/ai/plans/0015.plan-ai-rnd-0.0.2.md; doc/ai/bugs/0032.gui-windows-undefined-exitopts.md

### TD-013
- Приоритет: P2
- Статус: ЗАКРЫТ 2026-12-14
- Тема: Документация содержала внутренние адреса и личные пути
- Пакеты: scripts/check-docs.sh
- Источник: план 0016, TD-013
- Доказательство: IP заменены на 192.0.2.x, пути обезличены; scripts/check-docs.sh (ANON) в check/CI; 0 находок
- Ссылки: scripts/check-docs.sh; план 0016

### TD-014
- Приоритет: P2
- Статус: ЗАКРЫТ 2026-12-14
- Тема: Механизм evidence не применялся на практике
- Пакеты: doc/ai/quality/EVIDENCE.tsv
- Источник: план 0016, TD-014
- Доказательство: Записаны EV-* с артефактами в doc/ai/qa/artifacts/; evidence-check проверяет строки
- Ссылки: doc/ai/quality/EVIDENCE.tsv; doc/ai/qa/artifacts/

### TD-015
- Приоритет: P2
- Статус: ЗАКРЫТ 2026-12-14
- Тема: MD-01 и битые относительные ссылки в документации
- Пакеты: doc/, scripts/build-manual.sh
- Источник: план 0016, TD-015
- Доказательство: MD-01=0, исправлены ссылки; scripts/check-docs.sh в check/CI
- Ссылки: scripts/check-docs.sh; scripts/build-manual.sh; план 0016

### TD-008
- Приоритет: P3
- Статус: ПРИНЯТ 2026-12-12
- Тема: Локальные ID требований не унифицируются
- Пакеты: doc/SPEC/SPEC-H-traceability.md
- Источник: аудит 2026-12-12, TD-008
- Решение: doc/ai/quality/DECISIONS.md, D-17 (подтверждает TD-008)
- Пересмотр: 2027-06-30
- Ссылки: doc/SPEC/SPEC-H-traceability.md; doc/ai/quality/DECISIONS.md

### TD-016
- Приоритет: P3
- Статус: ЗАКРЫТ 2026-12-19
- Тема: Стендовая проверка исправлений Audit-1 на реальном ARMv7/Aurora
- Пакеты: pkg/fyneterm (X11/32-bit ABI), aurora/scripts, aurora/rpm
- Источник: внешний аудит Audit-1 (AUD-1-03/04/13/14/15/16/26)
- Симптом/место: исправления X11/32-bit ABI и скриптов Aurora не проверены на устройстве
- Обновлено: 2026-12-19
- Решение/объём: стендовая проверка исправлений X11/ARMv7 и сценариев Aurora на устройстве NS220
- Риск: низкий — код исправлен и покрыт юнит-тестами, не проверен на железе
- Пересмотр: 2027-03-31
- Доказательство: `doc/ai/qa/artifacts/TD-016-ns220-20261219.log` (NS220 armv7l: ptr=4, xevent24=96; тесты vt/yconf/atomicwrite/fynelog/genconf PASS; aurora-rpm_test/launcher_test PASS; sh/bash -n, debian-chroot fail-safe, GLFW-патч)
- Ссылки: doc/ai/audit/2026-12-external-audit-report.md, план 0021

## Журнал изменений состояний (append-only)

2026-12-18: TD-016 заведён по остатку отчёта внешнего аудита Audit-1.
2026-12-19: TD-016 закрыт — стендовая проверка NS220 выполненa, доказательство doc/ai/qa/artifacts/TD-016-ns220-20261219.log.
2026-12-18: реестр переведён на канонический формат `### TD-NNN`
(SPEC-T-debt.md, REQ-DEBT-001..008); TD-008 подтверждён решением D-17;
сводка генерируется debt_check.py; старые записи не переписываются.
