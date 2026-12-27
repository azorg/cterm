# cterm — СТАТУС ПЛАНОВ

| Поле | Значение |
|---|---|
| doc/ai/plans/PLANS-STATUS.md | Дата: 2026.12.14 |
| Автор: AI-ассистент (pi) | Статус: действует |

| Номер | План | Статус |
|---|---|---|
| 0001 | plan-bootstrap | выполнен 2026.12.01 |
| 0002 | plan-port | выполнен 2026.12.01 |
| 0003 | plan-port-final | закрыт 2026.12.01: CT-0009a выполнен, CT-0009b отменена (D-05) |
| 0004 | plan-ci-green | выполнен 2026.12.02 |
| 0005 | plan-pane-focus-pointer | выполнен 2026.12.03 (CT-0033) |
| 0006 | plan-version-to-root | выполнен 2026.12.03 (CT-0036) |
| 0007 | plan-startup-size | выполнен 2026.12.03 (CT-0037; CT-0038 отменена) |
| 0008 | plan-wallpaper-sources | выполнен 2026.12.04 (CT-0045; BUG-0017) |
| 0009 | plan-ui-scale-setting | выполнен 2026.12.10 (CT-0057; проверка: поле есть, добавлена документация) |
| 0010 | plan-make-prepare | выполнен 2026.12.12 (CT-0059) |
| 0011 | plan-tab-number | выполнен 2026.12.11 (CT-0060; SPEC U3, 16.18) |
| 0012 | plan-super-focus-keys | выполнен 2026.12.13 (CT-0061; SPEC 16.19) |
| 0013 | plan-install-desktop | выполнен 2026.12.13 (CT-0062; BUG-0031, SPEC W13a/16.20) |
| 0014 | plan-md-migration | выполнен 2026.12.13 (CT-0063) |
| 0015 | plan-ai-rnd-0.0.2 | выполнен 2026.12.14 |
| 0016 | plan-ai-rnd-closeout | выполнен 2026.12.14 (P2 закрыты) |

(без плана: CT-0046/BUG-0018 - запуск без дисплея; CT-0047/BUG-0019 - установка на ПК и ярлык на рабочем столе; CT-0048/BUG-0020 - палитра по умолчанию classic, паритет с xfce4-terminal)

2026.12.01 закрыты: CT-0017a (Aurora: сборка/установка/запуск, Debian chroot), CT-0019 (ссылки OSC 8), CT-0020 (OSC 52 deny|ask|allow), CT-0024 (страж импортов), CT-0014 (CI), CT-0015 этап 2 (fuzz), CT-0016 (руководство RU/EN), CT-0021 (сверка мобильных спецификаций + справка --help), CT-0022 (ctermidx), CT-0013 частично (кросс-сборка + Windows GUI), CT-0025 (стендовые диалоги на NS220 + скриншоты, BUG-0005), CT-0027 (покрытие fynelayout/ctermidx), CT-0028 (CI зелёный, PLAN-0004 закрыт), BUG-0003 (локаль в golden-тесте OSK). Осталось: CT-0013 GUI-стенды (Windows/macOS) - отложено Автором 2026.12.04 «на будущее» (нужны машины). 2026.12.04 закрыты: CT-0046 (запуск без дисплея - ошибка вместо паники GLFW, BUG-0018, SPEC X10), CT-0047 (установка на ПК и ярлык на рабочем столе, BUG-0019, SPEC W13a).

| 0017 | plan-ai-rnd-0007 | выполнен 2026.12.15 |

| 0018 | plan-ai-rnd-audit-process | выполнен 2026.12.18 |

| 0019 | plan-ai-rnd-debt-management | выполнен 2026.12.18 |

| 0020 | plan-ai-rnd-secure-development | выполнен 2026.12.18 |

| 0021 | plan-external-audit-quality | выполнен 2026.12.18 (Audit-1: 28 баг-отчётов, меры SPEC/чек-лист/инварианты) |
| PLAN-0022 | plan-super-tab-select | выполнен 2026.12.21 (CT-0064; SPEC 16.21) |
| 0023 | plan-external-audit-2-quality | выполнен 2026.12.21 (Audit-2: 58 баг-отчётов 0062..0119, меры качества) |
| 0024 | plan-dialog-esc-enter | выполнен 2026.12.21 (SPEC U13: ESC/ENTER во всех диалогах, тесты) |
| 0025 | plan-markdown-geometry | выполнен 2026.12.22, CT-0065, U6 |
| 0026 | plan-terminal-graphics | выполнен 2026.12.24 (CT-0066; SPEC IMG, D-19) |
| 0027 | plan-features-artifact | выполнен 2026.12.26 (REQ-DOC-003, 16.25; FEATURES раздел 12 + гейт `features-check`; BUG-0244; `--root` в build_features.py) |
| 0028 | plan-windows-wine | выполнен 2026.12.27, CT-0067, X3, cmd и PowerShell 7 под Wine: [RS-0008](../research/08-windows-wine.md) |
