# AGENT-LOG — журнал ИИ-агента (pkg/testify)

До 2026-12-13 файл назывался `ChangeLog.ai` (ai-rnd D-09/D-16, playbook E).

2026.10.20 [ВТ] (модель deepseek-v4.1-flash, opencode)
 * ИСПРАВЛЕНО: в подпакет require добавлены Contains/NotContains
   (реализованы в assert, но отсутствовали в require); разблокирован
   go test для csshd/privsep_monitor_more_test.go.

2026.10.20 [ВТ] (модель deepseek-v4.1-flash, opencode)
 * ИСПРАВЛЕНО: в подпакет require добавлены Nil/NotNil (заявлены в
   ChangeLog и реализованы в assert, но в require отсутствовали);
   это разблокировало go vet для csshd/privsep_fd_unix_test.go.

2026.10.16 [ПТ] (модель big-pickle, opencode)
 * ИСПРАВЛЕНО: в подпакет assert добавлена функция Contains (в списке
   исходной записи заявлена, но отсутствовала); реализована через общий
   containsElement (для строк - проверка подстроки), симметрично
   NotContains.

2026.10.16 [ПТ] (модель deepseek-v4.1-flash, opencode)
 * ДОБАВЛЕНО: пакет pkg/testify - локальная замена
   github.com/stretchr/testify для тестов legacyproject. Подпакеты assert и
   require реализованы на стандартном testing (Equal/NotEqual/EqualValues/
   Exactly/Nil/NotNil/True/False/NoError/Error/ErrorIs/EqualError/Len/
   IsType/Empty/Contains/NotContains/...) и повторяют семантику testify
   (assert - Errorf+false, require - FailNow). Внешняя зависимость testify
   НЕ используется (нет в go.mod/go.sum); импорт -
   github.com/azorg/cterm/pkg/testify/{assert,require}. Перенесено из временных
   forked/github.com/pkg/sftp/internal/{assert,require}.
