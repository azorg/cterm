# cterm — СПЕЦИФИКАЦИЯ: ИНТЕРФЕЙСЫ

| Поле | Значение |
|---|---|
| doc/SPEC/SPEC-D-interfaces.txt | Дата: 2026.12.12 |
| Автор: AI-ассистент (pi) | Статус: действует |

Ссылки: SPEC.md §8 (E), §9 (C), §11 (X)

Контракт API: SPEC-contracts.snapshot (генерируется)

## 1. CLI

cterm [флаги] [-- команда]; ключевые: --config, --mobile, --layout, --font-size, --theme, -e/--command, -x, --version, --help. Коды возврата и сообщения - English; справка--helpполная.

## 2. Конфигурация

YAML-ключи kebab-case (tabs.*, layout.*, window.*, font.*, theme.*, osk.*, touch.*, log.*); умолчания безопасны; старый конфиг обязан работать; confdoc генерирует комментарии ключей.

## 3. Публичный API пакетов

pkg/vt, pkg/fyneterm, pkg/fynelog, pkg/fyneosk, pkg/fynelayout, pkg/fynemd, pkg/fynetouch, pkg/yconf, pkg/tabtitle и др. Контракт - экспортируемые типы/функции; изменение - по CR, снимок обновляется scripts/api-snapshot.sh --write.

## 4. Внутренние интерфейсы

Session (pty/pipe), ввод/вывод, mouse-report, OSC 52, заголовки вкладок, темы; ошибки - sentinel/обёртки, без паники.

## 5. Совместимость

Linux X11/Wayland, Astra/Aurora, Windows GUI (mingw, без ConPTY), macOS - остаточно; версия - VERSION.txt; SemVer.
