// File: "log_test.go"

package cterm

import (
	"testing"

	"github.com/azorg/xlog"
)

// Test_NewLogger_Default - журнал создаётся с настройками по умолчанию и
// пригоден для записи.
func Test_NewLogger_Default(t *testing.T) {
	cfg := xlog.DefaultConfig()
	cfg.Pipe = "null" // не засорять вывод теста

	log := NewLogger(cfg)
	if log == nil || log.Logger == nil || log.Level == nil {
		t.Fatal("NewLogger returned incomplete logger")
	}

	log.Info("logger-probe") // не должно паниковать
	if log.GetLevel() != xlog.ParseLevelOr(cfg.Level, xlog.DefaultLevel) {
		t.Errorf("level = %v", log.GetLevel())
	}
}

// EOF: "log_test.go"
