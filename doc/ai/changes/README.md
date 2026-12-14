# Пакеты изменения SPEC

| Поле | Значение |
|---|---|
| Активные | `NNNN-<slug>/` |
| Архив | `archive/YYYY-MM-DD-NNNN-<slug>/` |
| Гейт | `make change-check` |

Пакет нужен для изменения `REQ/AC/INV` или контракта. Состав:
`proposal.md` (CR), `spec-delta.md`, `tasks.md`; шаблоны — ai-rnd
`templates/change-request.md`, `spec-delta.md`, `change-tasks.md`.
Опечатка, документация без поведения и обычный дефект идут без пакета.

## Правила

1. Один пакет — одно изменение поведения.
2. `MODIFIED` — «До»/«После»; `REMOVED` — причина; у нового/изменённого
   `REQ` есть `AC` и `TC`.

3. Пока пакет активен, SPEC не правится вне дельты.
4. После применения — `make change-archive ID=CHG-NNNN`.

## Архив

История не удаляется: архивный каталог остаётся в git.
