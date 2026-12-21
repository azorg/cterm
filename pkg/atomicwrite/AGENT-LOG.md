# AGENT-LOG — журнал ИИ-агента (pkg/atomicwrite)

До 2026-12-13 файл назывался `ChangeLog.ai` (ai-rnd D-09/D-16, playbook E).


2026.12.21 [Пн] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (Audit-2 AUD-2-33, баг 0094): validateTarget до записи и перед
   rename отвергает симлинк/не-обычный файл и симлинки родителей под root.
   Тест `audit_ext2_test.go`.

2026.12.18 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (Audit-1 AUD-1-24, баг 0056): preserveOwner до Chmod/Close,
   Lstat и отказ от симлинка под root. Тест `audit_ext1_test.go`.
2026.10.16 [ПТ] (модель deepseek-v4.1-flash, opencode)
 * ДОБАВЛЕНО: atomicwrite_test.go - атомарная запись (новый файл + права,
 * перезапись существующего), ошибка при отсутствующем каталоге без
 * оставшегося временного файла.