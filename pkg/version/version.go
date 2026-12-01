// File: "version.go"

// Package version хранит версию сборки cterm.
//
// Значения Version, GitHash и BuildTime подставляются линкером при сборке
// (make build, scripts/build-cterm.sh):
//
//	-ldflags "-X github.com/azorg/cterm/pkg/version.Version=1.5.0 \
//	          -X github.com/azorg/cterm/pkg/version.GitHash=abc1234 \
//	          -X github.com/azorg/cterm/pkg/version.BuildTime=2026.12.01-16:00"
//
// Без линкера версия остаётся DEFAULT_VERSION (0.0.0) - сборка при этом
// работоспособна, падений и завершений процесса из-за версии нет.
package version

// DEFAULT_VERSION - версия, если она не задана при сборке.
const DEFAULT_VERSION = "0.0.0"

// Переменные, задаваемые при сборке (-ldflags -X).
var (
	// Version - версия сборки (например, 1.5.0).
	Version = DEFAULT_VERSION

	// GitHash - короткий git hash коммита сборки (может быть пустым).
	GitHash string

	// BuildTime - время сборки (может быть пустым).
	BuildTime string
)

// BuildInfo возвращает сведения о сборке одной строкой:
//
//	1.5.0+abc1234 (build 2026.12.01-16:00)
//
// GitHash и BuildTime добавляются только если заданы. Строка собирается
// при каждом вызове, поэтому в справке не бывает устаревшей версии.
func BuildInfo() string {
	info := Version
	if GitHash != "" {
		info += "+" + GitHash
	}
	if BuildTime != "" {
		info += " (build " + BuildTime + ")"
	}
	return info
}

// EOF: "version.go"
