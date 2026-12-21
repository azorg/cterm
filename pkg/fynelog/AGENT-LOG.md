# AGENT-LOG — журнал ИИ-агента (pkg/fynelog)

До 2026-12-13 файл назывался `ChangeLog.ai` (ai-rnd D-09/D-16, playbook E).


2026.12.21 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (Audit-2 AUD-2-14/53, баги 0075/0114): escapeLogString расширен
   Cf/Bidi/тегами; CSV обезвреживает формулы ('), JSON/GUI очищаются. Тест
   `audit_ext2_test.go`.

2026.12.18 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (Audit-1 AUD-1-21, баг 0053): Entry.String экранирует
   управляющие символы/Bidi/разделители строк всех текстовых полей. Тест
   `audit_ext1_test.go`.
2026.12.03 [Чт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (баг 0007, замечание Автора): в форме журнала строки
   налезали друг на друга - время, источник и сообщение рисовались в
   одной точке. Причина: строка собиралась container.NewHBox из
   widget.Label с Wrapping=TextTruncate, а такая метка сообщает в
   MinSize только отступы темы (16 pt), не ширину текста; HBox укладывал
   все поля с шагом 20 pt, тексты выходили за рамки и перекрывались.
   Второй слой: шаблон строки widget.List получает размер до заполнения
   текстом, а Container.Resize при неизменном размере раскладку не
   пересчитывает.
   - journal.go: строка раскладывается rowLayout - ширины полей по
     фактическому тексту (fyne.MeasureText в моноширинном шрифте плюс
     внутренние отступы метки), метка уровня выровнена по «ERROR»,
     колонка времени - по формату 15:04:05.000, источник не шире 1/4
     строки, сообщение занимает остаток и обрезается с многоточием;
   - journal.go: updateItem после SetText вызывает box.Refresh() -
     раскладка переиспользованного шаблона пересчитывается;
   - journal.go: label - Wrapping=TextWrapOff + Truncation=TextTruncateClip
     вместо устаревшего Wrapping=TextTruncate.
 * ТЕСТЫ: Test_Journal_RowLayout (шаблон получает размер до заполнения,
   затем проверяются порядок полей без наложения, достаточная ширина
   поля под текст и общая колонка времени для INFO и ERROR). До фикса
   тест падал ("field 0 width 0.0 is less than its text width 28.9").
 * ПРОВЕРКИ: go test -race -count=1 ./pkg/fynelog/ и
   go test -tags gui ./pkg/fynelog/ - зелено; go vet, gofmt -s,
   scripts/cterm-arch.sh - чисто; рендер cmd/cterm-demo под Xvfb, снимки
   doc/screenshots/fynelog-overlap-{before,after}.png.
 * Отчёт: doc/ai/bugs/0007.journal-row-overlap.txt (CT-0030).

2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕНО (CT-0010, SPEC E4-E5): пакет fynelog - форма журнала для Fyne
   для встраивания в чужие приложения (не зависит от пакета cterm).
   - Entry/Field: время, уровень (log/slog), источник, текст, поля;
     LevelLabel (FLOOD..FATAL), Entry.String;
   - Store: кольцевой буфер с ограничением памяти (DEFAULT_CAPACITY),
     Append (счётчик вытеснения), Snapshot, Len, Clear; потокобезопасен;
   - Filter: уровень (min/max), источник, подстрока (сообщение/источник/
     поля, без учёта регистра); FilterEntries;
   - Export: text / CSV / JSON (io.Writer);
   - Journal: виджет Fyne (BaseWidget + виртуализованный widget.List):
     Append из любой горутины (fyne.Do), фильтр, пауза обновления,
     автопрокрутка, очистка, экспорт видимых записей; цвета уровней
     задаются Config.Colors (по умолчанию встроенная палитра).
 * ТЕСТЫ: store (порядок, кольцо, Clear, конкурентная запись/-race),
   filter (уровни, источник, текст, поля), export (text/CSV/JSON валидность),
   entry (метки, форматирование, квотирование), journal (append, фильтр,
   пауза, очистка, follow, экспорт) под test.NewApp.
 * ПРОВЕРКИ: go test -tags gui ./pkg/fynelog/ - ok; go test -race - ok;
   go vet - чисто.