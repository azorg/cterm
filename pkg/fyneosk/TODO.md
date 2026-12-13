# # pkg/fyneosk/TODO.md — остаток работ по экранной клавиатуре cterm.

| Поле | Значение |
|---|---|
| # | pkg/fyneosk |

#

# Источник требований — OSK-SPEC.md (ред. 2.1), разбор — §18/§19.

# Формат: [ ] запланировано, [~] в работе, [x] сделано, [!] нужно решение.

# Одна задача = одна строка/абзац; после правки — тест и запись в ChangeLog.ai.

#

# Пакеты:

```
#   cmd/cterm    — main.go, oskstate.go, flags.go, usage.go;
#   cterm        — flags.go, config.go, manual/*, man/cterm.1;
#   pkg/fyneterm — только через Sink/KeyMods (без изменений без нужды).
#
# Порядок: сначала D-решения (они меняют поведение), затем код, тесты,
# артефакты и cterm-интеграция. Не брать несколько D сразу: каждое решение
# меняет раскладку и требует отдельного регресса.
```

## 0. Решения, без которых нельзя кодировать # (каждое — строка в OSK-SPEC §19.5 + запись в PLAN.md при необходимости)

[~] D1. ОТЛОЖЕНО (осознанно): fallback остаётся аварийным путём до интеграции с cterm; data path — основной. Один источник раскладок: `New()` грузит встроенные layouts; fallback (жёсткие EN/RU, подсказки q…p, AltSpec/onAlt) удаляется. Compact-цифры — только ?123. Файлы: panel.go:1093-1120 (New), 1893-1955 (setAlt/ attachHints), 1910/2307/2326 (подсказки); layout.go:54 (LoadLayouts). Тест: TestPanel_CompactDigitsOnlySymbolsPage (prod-путь, не fallback).

[x] D2. Ландшафт — 12 колонок. R21/R28, maxRowKeys=12, F1…F12 одним рядом. СДЕЛАНО 2026-11-24 (см. OSK-SPEC §20).

[x] D3. Стартовый слой: оставить поведение cterm (первый запуск — язык локали) и переписать R26; либо убрать oskLanguageFromLocale (cmd/cterm/oskstate.go:92-99). Сейчас R26 говорит EN, cterm — RU.

[x] D4. keyScale: 0.2..3.0 (запрос пользователя); const.go; R46=0.2.

[x] D5. keyScale до 0.2; жёсткий кламп 44 px снят (44 — рекомендация); TestKeyScale_Min020.

[x] D6. Контраст LOCK-заливки: белая надпись на жёлтом/циане < 3:1. Файл: panel.go:606-680 (keyRenderer/baseColor/Refresh); тест WCAG.

[x] D7. Локали: uk → [uk, en] только после uk.yaml; de — после de.yaml. Центральной карты locales больше нет: locales/priority в самом YAML. Файл: layout.go (localeIDs).

[~] D8. ОТЛОЖЕНО (cterm на паузе): State: хранить layout-id (en/ru/de/…), а не Language; cterm пишет и читает id. Файлы: panel.go:1385-1414 (State/SetState), cmd/cterm/ oskstate.go:33-170. Тест: третья раскладка переживает перезапуск.

[~] D9. ОТЛОЖЕНО (cterm на паузе): Приоритет --osk-mode/--osk-layout над сохранённым State.Compact/ Language. Файлы: cmd/cterm/main.go:1717-1765, panel.go:1398-1414.

[x] D10. Приложение A и screenshots — генерируемые артефакты. Golden-тест Test_DumpASCII ↔ OSK-SPEC; отдельная цель/скрипт снимков; ручные правки Приложения A запрещены (уже разошлись, §18.4).

[~] D11. ОТЛОЖЕНО (нужно UX-решение): ?123/Fn: один тап = LOCK (как Android), ABC/Fn = OFF; ONE-SHOT — только Ctrl/Alt/Shift (или настройка). Файлы: panel.go:1469-1486 (consume), 2412-2425 (sym key), modKey (три состояния). Тест: «?123 → 3 символа → ABC» без возврата после первого.

[x] D12. Символы оболочки: ~ слева, < > и / \ парами, ( ) справа; порядок совпадает с ?123. СДЕЛАНО 2026-11-24 (OSK-SPEC §20). Осталось: тест покрытия печатного ASCII (см. §3).

[x] D13. Свёрнутый ряд задаётся `rows.collapsed` языка; авто-BkSp/языка нет; TestPanel_CollapsedFromYAML.

## 0a. Сделано 2026-11-24 (зафиксировано) [x] Fn-раскладки P-F/L-F/P-C/L-C: F1…F12 в альбоме, ~ слева, < > и / \ парами, ( ) справа, Ctrl+C слева, Ins и Ctrl+\ сохранены. [x] ?123: ~ перенесена в начало ряда 3; порядок согласован с Fn. [x] Fn-данные в layout.go + layouts/en.yaml и ru.yaml; FnSpec/DefaultFnSpec удалены. [x] panel.go переключён на YAML-данные; тесты Fn-инвариантов; Appendix A перегенерировано и сверено с Test_DumpASCII (34 блока). [ ] Перечитать OSK-SPEC §18.2/§18.3 после фиксации: часть пунктов уже «РЕШЕНО», не оставлять противоречий.

## 1. Человеко-читаемый формат layouts — СДЕЛАНО 2026-11-24 [x] Грамматика: YAML как каркас, блоки `|`, строка = ряд, токены через пробелы, незначащие пробелы/табы, комментарии только вне блоков. [x] Токены: `q`, `1/!`, `{Ctrl+C}`, `{Space:3.2}`, `{BkSp}`, `{Lang}`, `{?123}`, `{#}`; документация — в layouts/en.yaml. [x] Каждый язык — независимый YAML (top/letters/symbols/fn/bottom), без общего include; локали/priority в самом файле. [x] Парсер + токенизация (layout.go), тесты TestParseToken, TestParseRowsWhitespace, TestLoadLayoutsYAML, TestLayouts_FnMatchesDefault. [x] JSON удалён; layouts/en.json, ru.json, locales.json больше нет. [x] panel.go использует данные для top/letters/symbols/fn/bottom (data path). [x] Appendix A перегенерирован из Test_DumpASCII (34 блока). [x] Скриншоты перегенерированы: 38 PNG, screenshots/README.md обновлён. [ ] Пользовательские раскладки из `~/.config/cterm/layouts/*.yaml` (сейчас только встроенные). [ ] Проверить на реальном cterm: --osk-layout с новым YAML и сохранение состояния (после D8).

## 1a. Спецификация и документация — приведена в порядок 2026-11-24 [x] R21/R28: ландшафт 12, F1…F12 одним рядом. [x] R26: стартовый слой из состояния; первый запуск — локаль (C/POSIX → EN). [x] R31: помечен устаревшим (верхний ряд не скрывается). [x] R46: 0.2..3.0; R48: без клампа 44 (44 — рекомендация). [x] R9: collapsed из YAML (без авто-BkSp/языка); R13: контраст LOCK. [x] §4: Fn — страница; Fn+цифры помечены как нереализованные. [x] §16.2–16.6: YAML-формат описан как реализованный; §11 VOL — проект. [x] §12: историческая сводка, актуальное состояние — §18.5. [x] R24: 44/56 и 110; Appendix B обновлено. [~] manual/config (osk-layout/osk-mode) — отложено вместе с cterm.

## 2. Код пакета [~] D1 ОТЛОЖЕНО (осознанно): fallback остаётся аварийным путём; data path (YAML) — основной. Удаление fallback/AltSpec/attachHints/anim/key2 — после интеграции с cterm (D8/D9). [~] D8/D9 ОТЛОЖЕНО: State layout-id и приоритет флагов — cterm на паузе. [~] D11 ОТЛОЖЕНО: ?123/Fn LOCK вместо ONE-SHOT — нужно UX-решение. [x] D2: maxRowKeys=12; F1…F12 в альбоме одним рядом. [x] D5: keyScale 0.2, без клампа 44 px; TestKeyScale_Min020. [x] D6: readableFG по фактическому фону; TestKey_LockContrast. [x] D12: ~ слева, < > и / \ парами, ( ) справа; порядок с ?123. [x] D13: collapsed из YAML; TestPanel_CollapsedFromYAML. [x] Ширина: ряд всегда на всю ширину; base=L/макс.клавиш буквенных рядов; weight; Space:stretch; Hide/▴ weight=1 (без pxW); TestRowLayoutStretch/TestRowLayoutWidths. [x] Канонические EN-имена в rows (Space/Hide/Enter), подписи — в translations (RU: Пробел/Скрыть/Ввод); TestLayouts_CanonicalNamedKeys, TestSpaceFn_Label; Appendix A и 38 скриншотов перегенерированы. [x] Схема YAML: rows.top — общий инвариант; rows.views.<4 геометрии>. {letters,symbols,fn} — полные содержательные ряды, последний ряд (нижний) принадлежит раскладке; collapsed — отдельно. Отдельного bottom.*/top во view нет; нижний ряд убирается удалением строки. TestLayoutViews_LastRowOwn; TestLoadLayoutsYAML проверяет 5/4 ряда. [x] Resize/ориентация: autoLandscape w > h*1.2; R1 обновлён; TestAutoLandscapeThreshold. [~] Комментарии «двойной тап» у AltSpec/attachHints — удалятся с D1. [~] SetLanguage при --osk-layout=en + сохранён ru — закрыть вместе с D8. [~] SetMode + SetOrientation(Auto): ранний return — закрыть вместе с D9.

## 3. Тесты [~] TestPanel_CompactDigitsOnlySymbolsPage — отложен вместе с D1. [x] TestRowLimit: 12; TestLayouts_FnMatchesDefault; Fn-инварианты. [x] TestLayouts_LocaleMap: uk/de/C/POSIX → en. [x] TestKeys_ASCIIReachable: печатный ASCII/пунктуация во всех геометриях. [x] TestKey_LockContrast: контраст ≥ 3:1 для всех групп. [x] TestKeyScale_Min020: keyScale 0.2; TestRowLayoutStretch: base/weight/stretch. [x] TestPanel_CollapsedFromYAML: свёрнутый ряд из YAML, без авто-клавиш. [x] Golden-тест Test_AppendixA_MatchesDump: OSK-SPEC == схемы кода. [x] Скриншоты: 38 PNG, дубли убраны; будут перегенерированы после collapsed. [~] TestState_LayoutID / TestFlags_OverrideSavedState — отложены с D8/D9. [~] TestSymbolsPage_LocksOnFirstTap — отложен с D11. [~] TestShiftRUPunctuation — нужно решение: RU Shift+,/. даёт < > или , ; (отложено до UX-решения).

## 4. Артефакты и сборка [x] Приложение A перегенерировано из Test_DumpASCII (34 блока). [x] Golden-тест в go test (отдельная make-цель не нужна). [x] make doc выполнен; README.md/README.txt актуальны. [x] go test -race ./pkg/fyneosk/ и go vet — PASS. [x] screenshots/make.sh чистит старые PNG и генерирует 38 снимков. [x] Скриншоты перегенерированы после collapsed/^C/ YAML-правок.

## 5. cterm-интеграция и UX — ОТЛОЖЕНО (cterm на паузе)

[~] oskstate.go: сохранять layout-id, а не только ru/en; старый формат (`ru`) читать как fallback. [~] Приоритет флагов: --osk-layout/--osk-mode/--osk-orientation выше сохранённого State; тест. [~] Меню «⋮»: подписи/подсказки для ?123/Fn, compact, языка; проверить R47 и Test_MobileMenuEntries. [~] Свёрнутый ряд в мобильном режиме: проверить `rows.collapsed` языка в cterm/e2e (после D8/D9). [~] e2e: --osk, --osk-landscape, --osk-mode=*, compact (Fn+Space), ?123/Fn, смена языка, сохранение/восстановление, 4 геометрии × 4 слоя. [~] Матрица несовместимостей/тач: 800×480, 1200×1920, 1920×1200; проверить 44 dp и отсутствие обрезанных подписей.

## 6. Отложено (не брать до D1-D13)

[ ] R6 VOL-клавиши: /dev/input/event*, KEY_VOLUMEDOWN/UP, права, lipstick; сначала проверить, перехватывает ли lipstick (открытый вопрос §15). [ ] Отдельный ряд F1…F12 в полном режиме (сейчас страница Fn) — только если пользователи попросят; иначе не раздувать высоту. [ ] Жесты: свайп по пробелу (курсор/язык), двухпальцевый скролл. [ ] Буфер обмена/вставка, шпаргалка сочетаний, темы, тактильность/звук. [ ] Другие языки (UK/DE/FR), фонетическая RU, dead keys/AltGr для DE/FR. [ ] Macros/сниппеты — только если появится безопасный UI (не долгое нажатие).
