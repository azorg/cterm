# CHG-0002 — терминальная графика (sixel, kitty graphics, iTerm2)

| Поле | Значение |
|---|---|
| CHG | CHG-0002 |
| Статус | APPLIED |
| Владелец | агент, утверждает Автор |
| Дата | 2026-12-24 |
| Решение | D-19, CR-0003, план 0026, CT-0066 |
| Основание | фича-реквест Автора: вывод изображений как в Kitty/iTerm2 |

## 1. Проблема и факты

DCS/APC/PM/SOS отбрасывались (`pkg/vt/parser.go`, `logUnsupported`);
изображения были вне границ версии 0.1 (SPEC §1.4). Программы
терминальной графики не могли показать картинку.

## 2. Предлагаемое изменение

Три протокола в потоке pty: iTerm2 inline images (OSC 1337 `File=`),
sixel (DCS `q`) и kitty graphics (APC `G`). Модель и лимиты — `pkg/vt`,
отрисовка в полосы кадра — `pkg/fyneterm`, политика
`terminal.graphics`. Формат текста, история и существующий API не
меняются; добавлены новые методы/поля и ключ с умолчанием `all`.

## 2a. Производное требование

Требования сформулированы в SPEC §4a (`REQ-IMG-001..005`, AC/TC-IMG),
безопасность — SPEC §13 (S11), SPEC-F (THR-06), границы — §1.4.
Дельта — `spec-delta.md`; исследование — `doc/ai/research/07-terminal-graphics.md`.

## 3. Альтернативы

* **A.** Только iTerm2 — дешевле, но не покрывает sixel/kitty.
* **B.** Все три протокола (выбрано) — единый растровый слой и лимиты.
* **C.** Только sixel — совместимость с xterm/tmux, но не с kitty.
* **D.** Оставить как есть — фича-реквест не закрыт.

## 4. Влияние

`pkg/vt` (graphics.go, const.go, parser.go, screen.go, terminal.go),
`pkg/fyneterm` (graphics.go, render.go, widget.go, config.go), корневой
пакет (config.go, settings.go), `cmd/cterm` (main.go, settings.go),
пример `doc/configs/cterm.yaml`, руководство, FEATURES, README пакетов.
Потребители библиотек получают новые методы без ломки контракта.

## 4a. Потребители и уведомление

* Потребители: cterm, встраивающие приложения `pkg/fyneterm`.
* Записка потребителям: не требуется — только добавления с умолчанием.
* Памятка интеграции: `pkg/vt/README.md`, `pkg/fyneterm/README.md`.

## 5. Риски и откат

Ресурсные бомбы закрыты лимитами до декодирования и LRU-вытеснением;
файлы/общая память/сжатие/анимация отвергаются. Откат — `git revert`
ветки; выключение без отката — `terminal.graphics: off`.

## 6. Проверки

`pkg/vt/graphics_test.go`, `pkg/fyneterm/graphics_test.go`,
`config_graphics_test.go`, настройки; `go test ./...`, `make check`,
GUI-приёмка под Xvfb, `-race` для `pkg/vt`/`pkg/fyneterm`.

## 7. Решение

Одобрено Автором в поручении 2026-12-24 (полный комплект IDEA → SPEC →
ADR → план, тесты, приёмка). Решение — D-19. Ответственный — агент.

## 8. Ссылки

D-19, CR-0003, план 0026, SPEC §4a/§13/§16.24, SPEC-F THR-06,
`doc/ai/research/07-terminal-graphics.md`.
