// File: "log.go"

package cterm

import "github.com/azorg/xlog"

// NewLogger создаёт журнал cterm на основе конфигурации xlog.
//
// Это единственная точка создания журнала в пакете: остальной код получает
// уже готовый *xlog.Logger и не работает с его внутренним устройством
// (см. doc/CODING-STANDARD.md, раздел 12).
//
//	xlog.Logger -> *slog.Logger (поле Logger) - для кода на slog;
//	xlog.Logger.Level (slog.LevelVar) - смена уровня в рантайме;
//	xlog.Logger.Writer - ротация файла журнала (Rotate/IsRotatable).
func NewLogger(cfg xlog.Config) *xlog.Logger {
	return xlog.New(cfg)
}

// EOF: "log.go"
