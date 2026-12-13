# cterm — СПЕЦИФИКАЦИЯ: ИНСТРУМЕНТЫ

| Поле | Значение |
|---|---|
| doc/SPEC/SPEC-R-tools.txt | Дата: 2026.12.12 |
| Автор: AI-ассистент (pi) | Статус: действует (v0.1) |

Область: внешние утилиты сборки, тестов, стендов, документации,

упаковки; версии - снимок на дату

## 1. Правила

1.1. Любая внешняя утилита, от которой зависит результат, указывается здесь. Скрытая зависимость - дефект сборки.

1.2. Для каждой: назначение, минимальная версия, обязательность (required/optional), проверка, поведение при отсутствии (FAIL/SKIP), альтернатива.

1.3. Скрипты и Makefile проверяют наличие утилиты и печатают понятный SKIP/FAIL; молчаливый обход запрещён.

1.4. Разработка - Linux; Windows/macOS - цели продукта, не среда.

## 2. Базовая среда (всегда)

| Утилита | Мин. | Обяз. | Проверка | При отсутствии |
|---|---|---|---|---|
| bash | 4.4 | да | bash --version | FAIL |
| git | 2.30 | да | git --version | FAIL |
| make | 4.3 | да | make --version | FAIL |
| go | 1.27 | да | go version | FAIL |
| gcc | 10 | да | gcc --version | FAIL (cgo/GUI) |
| pkg-config | 0.29 | да | pkg-config --version | FAIL (Fyne/X11/GL) |

## 3. Сборка GUI и проверки

| Утилита | Назначение | Обяз. | Проверка | При отсутствии |
|---|---|---|---|---|
| X11/GL dev-пакеты | заголовки Fyne | да | pkg-config --exists gl x11 | FAIL (GUI) |
| Xvfb / xvfb-run | стенды без дисплея | optional | command -v Xvfb | SKIP (harness) |
| xdotool | ввод в стендах | optional | xdotool --version | SKIP (harness) |
| ImageMagick (import/convert) | скриншоты стендов | optional | command -v convert | SKIP (harness) |
| ai-rnd/tools/godocmd | README.md пакетов | да | `make readme-check` | FAIL (make doc) |
| pandoc | руководство/документы | optional | pandoc --version | SKIP (make manual) |
| rpmbuild | Aurora RPM | optional | rpmbuild --version | SKIP (make aurora-rpm) |
| x86_64-w64-mingw32-gcc | Windows GUI | optional | command -v ... | SKIP (make windows-gui) |

## 4. Документация

  - manual/*.md -> manual/{txt,odt,pdf} (pandoc; scripts/build-manual.sh);
  - пакетные README.md/README.txt - godocmd + go doc -all (make readme);
    исключения и теги - godocmd.conf, гейт - make readme-check;
  - артефакты - dist/, вне git.

## 5. Стенды

| Стенд | Доступ | Что проверяет | Владелец |
|---|---|---|---|
| NS220 (Aurora 4, armv7l) | RNDIS/ssh | тач, OSK, GUI | Автор |
| Xvfb (локально) | автоматически | harness-сценарии | CI/агент |

## 6. Обновление

6.1. Новая утилита -> строка здесь + проверка в Makefile.

6.2. Мажорное обновление -> проверка совместимости + AGENT-LOG.md.

6.3. Удаление -> статус DEPRECATED, дата, замена.
