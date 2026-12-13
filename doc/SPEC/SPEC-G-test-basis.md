# cterm — СПЕЦИФИКАЦИЯ: БАЗА ТЕСТОВ

| Поле | Значение |
|---|---|
| doc/SPEC/SPEC-G-test-basis.txt | Дата: 2026.12.12 |
| Автор: AI-ассистент (pi) | Статус: действует |

Ссылки: SPEC.md §12 (Q), §11 (X), SPEC-H

## 1. Уровни

L0 fmt/vet/arch/confdocs/build; L1 unit (vt, config, layout, tabtitle); L2 интеграция/harness (Xvfb, xdotool, ImageMagick); L3 fuzz/нагрузка; L4 покрытие/мутации (по расписанию); L5 планшет/железо; L6 аудит.

## 2. Правила

Поведение, а не «не упало»; детерминизм (без голых sleep); изоляция процессов/дисплея (свой Xvfb, kill по PID, не pkill); негативы: битый поток, границы, отсутствие дисплея; имена/сообщения - English. GUI-тесты - под тегом gui и отдельными целями; долгие - вне default.

## 3. Команды

make check (fmt/simplify/vet/arch/index-test/confdocs-check/doc/api-check/trace-check) make test; make test-gui; make test-race; make harness; make harness-full; make cross; make test-aurora.

## 4. Покрытие

Критичные пакеты - по baseline; снижение - задача, не «шум»; покрытие не заменяет сценарные проверки.

## 5. Трассировка

// spec: <ID> над тестом; # spec: в harness; origin: bugs/NNNN; scripts/trace.sh -> doc/ai/index/TRACE.txt; make trace-check.
