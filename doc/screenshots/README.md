# Скриншоты

Кадры терминала cterm с «коридорных» прогонов (bash, vim, htop, mc, dialog)
под Xvfb — свидетельства соответствия SPEC T/Q3. Перенесены из проекта-
предшественника (каталог `doc/ai/terminal-emulator-research/shots` и
`cterm/doc/ai/ui`), тексты не перерисовывались.

| Файл | Что показывает |
|---|---|
| `A1-colors.png` | 16/256/truecolor, SGR-атрибуты |
| `A2-vim.png` | vim: alternate screen, курсор, статусная строка |
| `A3-htop.png` | htop: цвета, псевдографика, обновление экрана |
| `A4-mc.png` | midnight commander: рамки, функциональные клавиши |
| `B10-paste.png` | вставка текста (bracketed paste) |
| `menu-hover.png`, `menu-overflow-*.png` | меню приложения: наведение и переполнение |
| `aurora-desktop.png` | cterm 0.0.1 на планшете NS220 (Aurora OS 4.0.2, armv7, Mali-T720): 256 цветов, псевдографика, `ls -la`, `date` |
| `aurora-mobile.png` | режим `--mobile --osk`: полноэкранный терминал, экранная клавиатура целиком на экране |
| `aurora-osc52.png` | диалог OSC 52 при `terminal.osc52=ask`: «Скопировать в буфер обмена?» (компактный) |
| `aurora-paste.png` | диалог unsafe paste: причины риска и кнопки в 3 строки (не обрезаются) |

Скриншоты диалогов (OSC 52 и unsafe paste) сняты на том же планшете
после правок бага 0005; unsafe paste вызван настоящей вставкой
(Ctrl+Shift+V через виртуальную клавиатуру uinput, буфер заполнен
OSC 52 в режиме allow).

Скриншоты планшета Aurora сняты на NS220 через D-Bus lipstick
(`aurora/scripts/screenshot.sh`) после запуска `aurora/scripts/run-cterm-hw.sh`
на Mali-T720; это доказательство сборки/запуска (SPEC X7/X8).
