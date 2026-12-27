// File: "windows_build_test.go"

package cterm

// Проверка сборки GUI-приложения под Windows (mingw) - баг 0032: символ,
// объявленный в файле с тегом `gui && !windows`, использовался из файла с
// тегом `gui`; ни один локальный гейт этого не видел (make cross идёт без
// тега gui и без cgo), ломался только шаг CI «windows GUI build».
//
// Без mingw пропускается сборка, без Wine - только запуск.
// spec: X3

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/azorg/cterm/pkg/testify/require"
)

const (
	mingwCC     = "x86_64-w64-mingw32-gcc"
	wineTimeout = 90 * time.Second
)

// Test_BuildWindowsGUI проверяет сборку приложения и запуск того же файла.
func Test_BuildWindowsGUI(t *testing.T) {
	if _, err := exec.LookPath(mingwCC); err != nil {
		t.Skip("Windows GUI build requires " + mingwCC)
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not in PATH")
	}

	out := filepath.Join(t.TempDir(), "cterm.exe")
	cmd := exec.Command("go", "build", "-tags", "gui", "-o", out, "./cmd/cterm")
	cmd.Env = append(os.Environ(),
		"GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=1", "CC="+mingwCC,
		"GOFLAGS=-buildvcs=false")
	log, err := cmd.CombinedOutput()
	require.NoError(t, err, "Windows GUI build: %s", strings.TrimSpace(string(log)))

	info, err := os.Stat(out)
	require.NoError(t, err, "stat Windows executable")
	require.True(t, info.Size() > 0, "empty Windows executable")

	if runtime.GOOS == "linux" {
		t.Run("Wine", func(t *testing.T) {
			wine, err := exec.LookPath("wine")
			if err != nil {
				t.Skip("wine not in PATH")
			}
			ctx, cancel := context.WithTimeout(t.Context(), wineTimeout)
			defer cancel()
			// Отдельный префикс не меняет настройки установленного Wine.
			cmd := exec.CommandContext(ctx, wine, out, "--version")
			cmd.Env = append(os.Environ(), "WINEPREFIX="+filepath.Join(t.TempDir(), "prefix"),
				"WINEARCH=win64", "WINEDEBUG=-all", "WINEDLLOVERRIDES=winemenubuilder.exe=d")
			// Службы Wine наследуют каналы вывода и продолжают писать в
			// префикс после выхода cterm. Не ждём EOF от служб и завершаем
			// сервер только этого префикса до удаления временного каталога.
			log, err := os.CreateTemp(t.TempDir(), "wine-*")
			require.NoError(t, err, "create Wine log")
			cmd.Stdout, cmd.Stderr = log, log
			runErr := cmd.Run()
			log.Close()
			stopCtx, stopCancel := context.WithTimeout(t.Context(), wineTimeout)
			defer stopCancel()
			stop := exec.CommandContext(stopCtx, "wineserver", "-k", "-w")
			stop.Env = cmd.Env
			stopErr := stop.Run()
			data, err := os.ReadFile(log.Name())
			require.NoError(t, err, "read Wine log")
			require.NoError(t, runErr, "wine cterm.exe --version: %s", data)
			require.NoError(t, stopErr, "stop private wineserver")
			text := string(data)
			require.True(t, strings.Contains(text, "cterm ") && strings.Contains(text, "fyne.io/fyne/v2"),
				"unexpected Windows GUI version: %s", text)
		})
	}
}

// EOF: "windows_build_test.go"
