// File: "windows_build_test.go"

package cterm

// Проверка сборки GUI-приложения под Windows (mingw) - баг 0032: символ,
// объявленный в файле с тегом `gui && !windows`, использовался из файла с
// тегом `gui`; ни один локальный гейт этого не видел (make cross идёт без
// тега gui и без cgo), ломался только шаг CI «windows GUI build».
//
// Нужен кросс-компилятор; без него проверка пропускается. В CI
// (GitHub Actions, GitLab) gcc-mingw-w64-x86-64 ставится ДО тестов,
// поэтому там сборка выполняется по-настоящему.
// spec: X2

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// mingwCC - кросс-компилятор mingw-w64 для GOOS=windows/GOARCH=amd64.
const mingwCC = "x86_64-w64-mingw32-gcc"

// Test_BuildWindowsGUI - приложение с тегом `gui` собирается под Windows:
// расхождение build-тегов между main.go и платформенными файлами иначе
// остаётся незамеченным до CI.
func Test_BuildWindowsGUI(t *testing.T) {
	if _, err := exec.LookPath(mingwCC); err != nil {
		t.Skip("нет " + mingwCC + " (gcc-mingw-w64-x86-64): сборка Windows GUI не проверена")
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("нет go в PATH")
	}

	out := filepath.Join(t.TempDir(), "cterm.exe")
	cmd := exec.Command("go", "build", "-tags", "gui", "-o", out, "./cmd/cterm")
	cmd.Env = append(os.Environ(),
		"GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=1", "CC="+mingwCC,
		"GOFLAGS=-buildvcs=false")
	log, err := cmd.CombinedOutput()
	require.NoError(t, err, "сборка Windows GUI: %s",
		strings.TrimSpace(string(log)))

	info, err := os.Stat(out)
	require.NoError(t, err, "бинарник Windows создан")
	require.True(t, info.Size() > 0, "бинарник Windows не пуст")
}
