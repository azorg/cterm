# AGENT-LOG — журнал ИИ-агента (pkg/confdoc)

До 2026-12-13 файл назывался `ChangeLog.ai` (ai-rnd D-09/D-16, playbook E).

2026.12.21 [Вс] (модель AI-ассистент, pi) <AI/pi>
 * РЕГЕНЕРИРОВАНО (CT-0064, SPEC 16.21, план 0022): комментарии ключей
   tab-last, tab-select, tabs.title-number описывают Super+0/Super+1..9;
   источник - doc-комментарии config.go. Сгенерировано make confdocs,
   confdocs-check зелёный.

2026.12.13 [Вс] (модель AI-ассистент, pi) <AI/pi>
 * РЕГЕНЕРИРОВАНО (CT-0061, SPEC 16.19): комментарии ключей
   layout-focus-* описывают Super+стрелки и предупреждают о возможном
   перехвате WM/DE; источник - doc-комментарии полей в cterm/config.go.
   Сгенерировано make confdocs, confdocs-check зелёный.

2026.12.05 [Пт] (модель AI-ассистент, pi) <AI/pi>
 * РЕГЕНЕРИРОВАНО (баг 0024, CT-0051): docs_gen.go - комментарий ключа
   terminal.command дополнен правилом «команда относится к первому листу;
   новая вкладка/плитка всегда запускает оболочку» (источник -
   doc-комментарий поля в cterm/config.go). Сгенерировано make confdocs,
   confdocs-check зелёный.

2026.12.02 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ПЕРЕМЕЩЕНО: internal/confdoc -> pkg/confdoc (TD-064, вынос cterm
   в отдельный репозиторий): пакет стал общим для приложений; импорты,
   Makefile (CONFDOC_DIRS/confdocs/confdocs-check), README и документация
   обновлены. Логика и данные не менялись.

2026.11.26 [Чт] (модель AI-ассистент, pi) <AI/pi>
 * ИСПРАВЛЕНО (грамотность YAML-комментариев): tools/yamldocs после
   снятия префикса "<Поле> - " делает первую строчную КИРИЛЛИЧЕСКУЮ
   букву заглавной. Латинские начала ("auto", "nil", "ssh_config",
   "key=value") не меняются - это значения/имена/код. docs_gen.go,
   README.md и README.txt перегенерированы; тест TestSentenceCase.

2026.11.19 [Ср] (модель AI-ассистент, pi) <AI/pi>
 * ДОБАВЛЕН пакет: таблица комментариев ключей YAML
   (yconf.DocComments) из doc-комментариев полей структур
   конфигурации. docs_gen.go ГЕНЕРИРУЕТСЯ tools/confdocs
   (`make confdocs`), руками не правится; исходники - каталоги
   CONFDOC_DIRS в Makefile (./internal/client ./csshd ./cterm
   ./pkg/xlog).
 * ЗАЧЕМ отдельный пакет: таблица нужна и genconf, и cterm, а
   импортировать их друг в друга нельзя (цикл); здесь только данные,
   зависимость - pkg/yconf.
 * ТЕСТЫ: docs_test.go (внешний пакет confdoc_test, иначе цикл
   импорта) - TestDocsComplete (каждый тип конфигурации, достижимый от
   DefaultConfig/Default, описан: новый пакет без CONFDOC_DIRS падает
   явно), TestDocsContent.

