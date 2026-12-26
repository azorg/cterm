# Задачи CHG-0003

| Шаг | Что | Владелец | Проверка | Статус |
|---|---|---|---|---|
| 1 | proposal/дельта/задачи пакета CHG-0003 | агент | `make change-check` | ВЫПОЛНЕНО |
| 2 | SPEC: REQ-DOC-003, §16.25, §15 | агент | ревью SPEC | ВЫПОЛНЕНО |
| 3 | `scripts/features-check.py` (отпечаток + версия) | агент | гейт ловит stale PDF | ВЫПОЛНЕНО |
| 4 | Makefile: `features-check`, `features-pdf`, вход в `check` и help | агент | `make features-check` | ВЫПОЛНЕНО |
| 5 | FEATURES.md: номер версии без дублирования; раздел 12 (сравнение) | агент | `make docs-check` | ВЫПОЛНЕНО |
| 6 | Пересборка FEATURES.pdf | агент | `make features-check` PASS | ВЫПОЛНЕНО |
| 7 | План 0027, PLANS-STATUS, AGENT-LOG | агент | `make plan-check` | ВЫПОЛНЕНО |

## Пакеты

Корень — `Makefile`, `scripts/features-check.py`, `FEATURES.md`,
`FEATURES.pdf`, `doc/SPEC/SPEC.md`, план 0027. Go-пакеты не
затрагиваются.

## Приёмка

| AC | TC | Доказательство |
|---|---|---|
| AC-DOC-003 | TC-DOC-003 | `make features-check` до пересборки: FAIL (отпечаток + версия 0.0.3 != 0.0.7); после `make features-pdf`: PASS |
