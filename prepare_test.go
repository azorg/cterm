// File: "prepare_test.go"

package cterm

// Проверки цели `make prepare` и scripts/cterm-prepare.sh: цель объявлена
// в Makefile, скрипт разбирается sh, требует root и под --dry-run только
// печатает план установки (ничего не ставит и не меняет систему).
//
// Причина (CT-0059): установка зависимостей сборки (gcc, заголовки
// X11/OpenGL/Wayland, Xvfb, mingw, pandoc, Go >= 1.27) должна быть
// воспроизводимой, а не «по README»; запуск без root обязан падать с
// понятным сообщением, а не половиной установки.

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

const prepareScript = "scripts/cterm-prepare.sh"

// prepareAsRoot запускает скрипт с правами root: напрямую, если тест уже
// под root, иначе в user-namespace (unshare -r). Без обоих тест
// пропускается - подменять root правами в скрипте нельзя.
func prepareAsRoot(t *testing.T, args ...string) string {
	t.Helper()
	var cmd *exec.Cmd
	if os.Geteuid() == 0 {
		cmd = exec.Command("sh", append([]string{prepareScript}, args...)...)
	} else {
		if _, err := exec.LookPath("unshare"); err != nil {
			t.Skip("нужен root или unshare (user namespace)")
		}
		probe := exec.Command("unshare", "-r", "id", "-u")
		if out, err := probe.CombinedOutput(); err != nil ||
			strings.TrimSpace(string(out)) != "0" {
			t.Skip("user namespace недоступен (unshare -r)")
		}
		toRun := append([]string{"-r", "sh", prepareScript}, args...)
		cmd = exec.Command("unshare", toRun...)
	}
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "%s %s: %s", prepareScript,
		strings.Join(args, " "), out)
	return string(out)
}

// Test_Prepare_ScriptSyntax - скрипт разбирается POSIX sh (запускается
// через `sh scripts/...` из Makefile) и лежит исполняемым.
func Test_Prepare_ScriptSyntax(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh недоступен")
	}
	out, err := exec.Command("sh", "-n", prepareScript).CombinedOutput()
	require.NoError(t, err, "%s: %s", prepareScript, strings.TrimSpace(string(out)))

	info, err := os.Stat(prepareScript)
	require.NoError(t, err, "нет файла %s", prepareScript)
	require.NotEqual(t, os.FileMode(0), info.Mode().Perm()&0o111,
		"%s должен быть исполняемым", prepareScript)
}

// Test_Prepare_MakeTarget - цель объявлена, входит в .PHONY, описана в
// справке и вызывает скрипт с подстановкой PREPARE_ARGS.
func Test_Prepare_MakeTarget(t *testing.T) {
	mk, err := os.ReadFile("Makefile")
	require.NoError(t, err)
	text := string(mk)

	require.Contains(t, text, "\nprepare:\n\t@sh scripts/cterm-prepare.sh",
		"цель prepare вызывает scripts/cterm-prepare.sh")
	require.Contains(t, text, "$(PREPARE_ARGS)",
		"аргументы скрипта передаются через PREPARE_ARGS")
	require.Contains(t, text, "PREPARE_ARGS ?=\nprepare:",
		"prepare объявлена сразу после PREPARE_ARGS")
	require.Contains(t, text, "make prepare",
		"цель описана в make help")
	require.Contains(t, text, ".PHONY: help all prepare ",
		"prepare входит в .PHONY")
}

// Test_Prepare_RootCheck - без root скрипт отказывается работать и прямо
// говорит, что нужен sudo: иначе установка падает на середине.
func Test_Prepare_RootCheck(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("тест идёт под root - отказ не проверить")
	}
	out, err := exec.Command("sh", prepareScript).CombinedOutput()
	require.Error(t, err, "без root скрипт обязан завершиться с ошибкой")
	require.Contains(t, string(out), "root",
		"сообщение объясняет необходимость root")
	require.Contains(t, string(out), "sudo make prepare",
		"сообщение подсказывает команду")
	require.NotContains(t, string(out), ">>> apt-get",
		"без root пакеты не ставятся")
}

// Test_Prepare_Arguments - --help не требует root и ничего не делает,
// неизвестный аргумент отклоняется.
func Test_Prepare_Arguments(t *testing.T) {
	out, err := exec.Command("sh", prepareScript, "--help").CombinedOutput()
	require.NoError(t, err, "help: %s", out)
	require.Contains(t, string(out), "usage:")

	out, err = exec.Command("sh", prepareScript, "--bogus").CombinedOutput()
	require.Error(t, err, "неизвестный аргумент обязан быть отклонён")
	require.Contains(t, string(out), "unknown argument: --bogus")
	require.NotContains(t, string(out), ">>> apt-get", "пакеты не ставятся")
}

// Test_Prepare_DryRun - под root --dry-run печатает план и НЕ исполняет
// команды: настоящие вызовы скрипт печатает с префиксом ">>> ",
// план - с "would run:". Набор пакетов: сборка - всегда, стенды/mingw/
// pandoc - только без --minimal.
func Test_Prepare_DryRun(t *testing.T) {
	out := prepareAsRoot(t, "--dry-run", "--minimal")
	require.Contains(t, out, "would run:",
		"план печатается")
	require.NotContains(t, out, "\n>>> apt-get",
		"под --dry-run apt-get не запускается")
	require.NotContains(t, out, "\n>>> dnf",
		"под --dry-run dnf не запускается")

	// Заголовки GUI (Fyne/GLFW): имена для apt-get или dnf.
	require.True(t,
		strings.Contains(out, "libgl1-mesa-dev") ||
			strings.Contains(out, "mesa-libGL-devel"),
		"в плане есть заголовки OpenGL")
	require.True(t,
		strings.Contains(out, "libwayland-dev") ||
			strings.Contains(out, "wayland-devel"),
		"в плане есть заголовки Wayland")

	for _, extra := range []string{"xvfb", "Xvfb", "mingw", "pandoc"} {
		require.NotContains(t, out, extra,
			"--minimal не ставит %s", extra)
	}

	full := prepareAsRoot(t, "--dry-run")
	for _, need := range []string{"xvfb", "mingw", "pandoc"} {
		require.True(t,
			strings.Contains(strings.ToLower(full), need),
			"полный набор ставит %s", need)
	}
}

// EOF: "prepare_test.go"
