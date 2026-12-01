// File: "logger.go"

package vt

import (
	"strings"

	"github.com/azorg/xlog"
)

// SetLogger задаёт журнал (nil - молчать). Используется логгер проекта
// github.com/azorg/xlog: в нём есть уровни trace/flood, которых нет в *slog.Logger
// (SPEC Q8 в cterm/SPEC.txt).
//
// Пакет vt - библиотека: он принимает логгер явно и никогда не пишет в
// хот-путь парсера без проверки уровня.
func (t *Terminal) SetLogger(log *xlog.Logger) {
	t.mu.Lock()
	t.log = log
	t.mu.Unlock()
}

// Logger возвращает текущий журнал (может быть nil).
func (t *Terminal) Logger() *xlog.Logger {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.log
}

// logDebug пишет отладочное сообщение, если журнал задан.
func (t *Terminal) logDebug(msg string, args ...any) {
	if t.log != nil {
		t.log.Debug(msg, args...)
	}
}

// logTrace пишет трассировочное сообщение, если журнал задан.
func (t *Terminal) logTrace(msg string, args ...any) {
	if t.log != nil {
		t.log.Trace(msg, args...)
	}
}

// logWarn пишет предупреждение, если журнал задан.
func (t *Terminal) logWarn(msg string, args ...any) {
	if t.log != nil {
		t.log.Warn(msg, args...)
	}
}

// Максимальное число повторов одного и того же вида неподдержанной
// последовательности в журнале: дальше только счётчик (защита от флуда
// при «злой» программе).
const maxUnsupportedRepeats = 5

// logUnsupported сообщает о неподдержанной/отброшенной последовательности.
//
// Сообщения агрегируются по виду (префикс + финальный байт): первые
// maxUnsupportedRepeats попадают в журнал на уровне trace, дальше только
// увеличивается счётчик. Так диагностика есть, а флуда нет.
func (t *Terminal) logUnsupported(kind string, final byte) {
	if t.log == nil {
		return
	}
	key := kind + ":" + string(final)
	// ОТДЕЛЬНЫЙ мьютекс: logUnsupported вызывается из parse(), который
	// работает ПОД t.mu (Write держит его). Взятие t.mu здесь давало
	// самодедлок: поток чтения pty вставал навсегда, и приложение
	// «зависало» (критический баг 2026.11.20 - vim при неподдержанной
	// последовательности).
	t.unsupportedMu.Lock()
	if t.unsupported == nil {
		t.unsupported = make(map[string]int)
	}
	n := t.unsupported[key]
	t.unsupported[key] = n + 1
	t.unsupportedMu.Unlock()
	if n >= maxUnsupportedRepeats {
		return
	}
	t.log.Trace("unsupported escape sequence ignored",
		"kind", strings.TrimSpace(kind), "final", string(final), "count", n+1)
}

// UnsupportedSequences возвращает счётчики неподдержанных
// последовательностей (для диагностики и тестов).
func (t *Terminal) UnsupportedSequences() map[string]int {
	t.unsupportedMu.Lock()
	defer t.unsupportedMu.Unlock()
	out := make(map[string]int, len(t.unsupported))
	for k, v := range t.unsupported {
		out[k] = v
	}
	return out
}

// EOF: "logger.go"
