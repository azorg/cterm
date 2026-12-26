# Уточнение артефактов проекта (FEATURES)

## ADDED

### REQ-DOC-003

FEATURES — живой артефакт: `FEATURES.md` (корень проекта,
информативный) описывает возможности продукта для пользователя и
меняется вместе с поведением; номер версии в тексте не дублируется
(единый источник — `VERSION.txt`). `FEATURES.pdf` (корень) —
производный артефакт из Markdown, руками не правится. `make
features-pdf` пересобирает PDF; `make features-check` (отпечаток
`FEATURES-SHA256` и версия из `VERSION.txt`) входит в `make check`;
без FEATURES.md — `SKIP`. Проверка: GATE `make features-check`,
PROC — ревью FEATURES вместе с поведением (образец — REQ-DOC-002).

AC-DOC-003: `FEATURES.pdf` соответствует текущим `FEATURES.md` и
`VERSION.txt` (отпечаток и версия сходятся); при изменении одного из
источников гейт сообщает FAIL до пересборки.

TC-DOC-003: `make features-check` на устаревшем PDF — FAIL (отпечаток
и версия); после `make features-pdf` — PASS.

## Пакеты

Корень — `Makefile` (цели `features-check`, `features-pdf`, вход в
`check`), `scripts/features-check.py` (гейт), `FEATURES.md`/
`FEATURES.pdf` (артефакты). Go-пакеты не затрагиваются.
