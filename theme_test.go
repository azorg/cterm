// File: "theme_test.go"

package cterm

import (
	"github.com/azorg/cterm/pkg/vt"
)

// marshalThemeForTest возвращает YAML встроенной темы (для тестов тем).
func marshalThemeForTest() ([]byte, error) {
	th, _ := vt.BuiltinTheme("dark")
	return vt.MarshalTheme(th)
}

// EOF: "theme_test.go"
