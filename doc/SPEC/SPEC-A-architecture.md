# cterm — СПЕЦИФИКАЦИЯ: АРХИТЕКТУРА

| Поле | Значение |
|---|---|
| doc/SPEC/SPEC-A-architecture.txt | Дата: 2026.12.12 |
| Автор: AI-ассистент (pi) | Статус: действует |

Ссылки: SPEC.md §1.3, §3; IDEA.md

## 1. Компоненты

```
    cterm/          корневой пакет: конфигурация, флаги, действия, справка;
    cmd/cterm/      приложение: окно и цикл Fyne (build-тег gui);
    pkg/vt          движок ECMA-48: разбор потока, сетка, история, темы;
    pkg/fyneterm    виджет терминала: отрисовка, ввод, мышь, вкладки,
                    плитки, сеансы;
    pkg/fynelog     форма журнала; pkg/fyneosk, fynelayout, fynemd,
                    fynetouch, touchscroll - UI-библиотеки;
    pkg/yconf, duration, atomicwrite, expandhome, flagoptional, proc,
    tabtitle, testify, genconf, confdoc - утилиты;
    version         версия сборки (ldflags); manual - руководство (embed);
    scripts, harness, deploy, aurora - сборка, e2e, упаковка.
```

## 2. Слои и зависимости

vt (без Fyne, cgo, ОС-вызовов) <- fyneterm <- приложение. pkg/* не импортируют корневой пакет и cmd/*; корень не импортирует cmd. Внешние модули: github.com/azorg/xlog (без локальной копии), Fyne, pty; локальные копии внешних пакетов запрещены.

## 3. Проверки

make arch (страж импортов), сборка пакетов отдельно, make check; SPEC X (кросс-платформенность), SPEC Q (тесты).
