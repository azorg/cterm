// File: "buildtag_test.go"

package fyneosk

import (
	"os"
	"strings"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_OskShot_HasGUIBuildTag — структурный страж бага 0212: генератор
// скриншотов (cmd/osk-shot) тянет fyne/app → glfw → go-gl и собирается
// только с cgo/OpenGL. Без `//go:build gui` файл попадает в `go vet ./...`
// при CGO_ENABLED=0 (цель installer-openssl1) и ломает `make`, `make
// installer` и `make windows`.
func Test_OskShot_HasGUIBuildTag(t *testing.T) {
	const file = "cmd/osk-shot/main.go"
	data, err := os.ReadFile(file)
	require.NoError(t, err)
	require.True(t, strings.Contains(string(data), "//go:build gui"),
		"%s без `//go:build gui`: пакет требует cgo/OpenGL", file)
}

// EOF: "buildtag_test.go"
