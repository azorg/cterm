// File: "errors.go"

package vt

import "errors"

// Sentinel-ошибки пакета (сравнивать через errors.Is).
var (
	// ErrSmallSize - неположительный размер экрана.
	ErrSmallSize = errors.New("vt: screen size must be positive")
	// ErrNoTerminal - операция требует созданного терминала.
	ErrNoTerminal = errors.New("vt: terminal is nil")
)

// EOF: "errors.go"
