# cterm — СПЕЦИФИКАЦИЯ: НОРМАТИВНЫЕ ССЫЛКИ

| Поле | Значение |
|---|---|
| doc/SPEC/SPEC-U-normative-refs.md | Дата: 2026.12.18 |
| Автор: AI-ассистент (pi) | Статус: действует |

Полные названия, редакции и ссылки на внешние источники, на которые
ссылаются `SPEC-F-security.md` и `SPEC-J-external-norms.md`. Статусы
применения — в `SPEC-J` (APPLIED/INFORMATIVE/NOT_APPLICABLE).

## 1. Стандарты и документы

| ID | Документ | Редакция (ориентир) | Статус в проекте |
|---|---|---|---|
| U-01 | ISO 9001 «Системы менеджмента качества. Требования» | 2015 | INFORMATIVE (принципы, §7.5) |
| U-02 | ISO/IEC/IEEE 29148 «Требования к инженерии систем и ПО» | 2018 | APPLIED (качество требований) |
| U-03 | ГОСТ Р 56939 «Защита информации. Разработка безопасного программного обеспечения. Общие требования» | 2016 | APPLIED (безопасная разработка) |
| U-04 | NIST SP 800-218 «Secure Software Development Framework (SSDF)» | v1.1 (2022) | APPLIED (8 практик, §4a) |
| U-05 | OWASP ASVS «Application Security Verification Standard» | 4.0.3 (ориентир) | APPLIED (7 тем, §4a) |
| U-06 | OWASP Top 10 | 2021 (ориентир) | INFORMATIVE |
| U-07 | CWE Top 25 «Most Dangerous Software Weaknesses» | актуальный | INFORMATIVE (классы ошибок) |
| U-08 | ISO/IEC 27034 «Инженерия безопасности приложений» | 2011 | INFORMATIVE (модель угроз) |
| U-09 | ISO/IEC 15408 «Common Criteria» | актуальный | NOT_APPLICABLE (cterm не СЗИ) |
| U-10 | RFC 2119 / RFC 8174 (MUST/SHOULD/MAY) | 1997/2017 | APPLIED (словарь требований) |
| U-11 | SLSA / OpenSSF Scorecard | актуальный | INFORMATIVE (цепочка поставки) |

## 2. Правила

2.1. Редакции и статусы пересматриваются раз в год или при смене
    регуляторики (`SPEC-J` §1.5); изменение — через CR.
2.2. Ссылка на стандарт не означает сертификацию/соответствие; формулировки
    «применяем положения», «ориентир» — обязательны.
2.3. Полнотекстовые внешние документы в репозиторий не копируются.

## 3. Ссылки

`doc/SPEC/SPEC-J-external-norms.md`, `SPEC-F-security.md`,
`SPEC-S-certification.md`.
