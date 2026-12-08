// File: "proc_test.go"

package proc

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/creack/pty"
)

// Test_Info_Title - заголовок вкладки: имя программы, иначе имя рабочего
// каталога (SPEC U3 п.7).
func Test_Info_Title(t *testing.T) {
	require.Equal(t, "vim", Info{Name: "vim", Dir: "/home/u/src"}.Title())
	require.Equal(t, "src", Info{Dir: "/home/u/src"}.Title())
	require.Equal(t, "src", Info{Dir: "/home/u/src/"}.Title())
	require.Equal(t, "src", Info{Dir: "src"}.Title())
	require.Equal(t, "", Info{}.Title())
	require.Equal(t, "", Info{Dir: "/"}.Title())
}

// Test_Lookup_Self - сведения о собственном процессе: имя и рабочий
// каталог совпадают с настоящими (Linux; на прочих платформах - заглушка).
func Test_Lookup_Self(t *testing.T) {
	if runtime.GOOS != "linux" {
		_, err := Lookup(os.Getpid())
		require.ErrorIs(t, err, ErrUnsupportedPlatform)
		return
	}
	info, err := Lookup(os.Getpid())
	require.NoError(t, err)
	require.True(t, info.Name != "", "имя процесса не пустое")
	wd, err := os.Getwd()
	require.NoError(t, err)
	// /proc/<pid>/cwd - физический путь: если рабочий каталог
	// достигнут через симлинк ($PWD логический), os.Getwd() может
	// отличаться от него. Принимаем логический или физический путь.
	phys, physErr := filepath.EvalSymlinks(wd)
	require.True(
		t, info.Dir == wd || (physErr == nil && info.Dir == phys),
		"рабочий каталог процесса: %q, ожидался %q или %q",
		info.Dir, wd, phys)
}

// Test_Lookup_BadPID - некорректный pid: ErrNoProcess без обращения к ОС.
func Test_Lookup_BadPID(t *testing.T) {
	for _, pid := range []int{0, -1, -1000} {
		_, err := Lookup(pid)
		require.ErrorIs(t, err, ErrNoProcess, "pid %d", pid)
	}
}

// Test_ForegroundPGID_BadFD - не терминал: ошибка платформенного слоя, а
// не паника и не «нулевой» pgid.
func Test_ForegroundPGID_BadFD(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "notatty")
	require.NoError(t, err)
	defer f.Close()

	_, err = ForegroundPGID(f.Fd())
	require.Error(t, err)
	if runtime.GOOS != "linux" {
		require.ErrorIs(t, err, ErrUnsupportedPlatform)
	}
	_, err = ForegroundPGID(0)
	require.ErrorIs(t, err, ErrNoProcess)
}

// Test_OfTerminal - регресс SPEC U3 п.7: заголовок берётся из
// FOREGROUND-процесса терминала, а не из оболочки. Запускаем программу в
// pty и проверяем, что OfTerminal видит именно её.
func Test_OfTerminal(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("платформенный слой есть только для Linux")
	}
	cmd := exec.Command("sleep", "30")
	f, err := startPTYForTest(cmd)
	if err != nil {
		t.Skipf("pty недоступен: %v", err)
	}
	defer f.Close()
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()

	// Дочерний процесс может ещё не успеть стать foreground-группой
	// (pty.Start отдаёт управление) - ждём, а не падаем: гонка была
	// плавающим падением в CI (баг 0004).
	var info Info
	deadline := time.Now().Add(2 * time.Second)
	for {
		info, err = OfTerminal(f.Fd())
		if err == nil && info.Name == "sleep" {
			break
		}
		if time.Now().After(deadline) {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	require.NoError(t, err)
	require.Equal(t, "sleep", info.Name,
		"имя foreground-процесса, а не оболочки")
	require.True(t, info.Dir != "", "рабочий каталог известен")
}

// Test_OfTerminal_Exited - процесс завершился: сведений нет, ошибка
// (приложение оставляет прежний заголовок).
func Test_OfTerminal_Exited(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("платформенный слой есть только для Linux")
	}
	cmd := exec.Command("true")
	f, err := startPTYForTest(cmd)
	if err != nil {
		t.Skipf("pty недоступен: %v", err)
	}
	defer f.Close()
	_ = cmd.Wait()

	_, err = OfTerminal(f.Fd())
	if err != nil {
		require.False(t, errors.Is(err, ErrUnsupportedPlatform))
	}
}

// startPTYForTest запускает команду в псевдотерминале (для тестов
// платформенного слоя: нужен настоящий master-fd).
func startPTYForTest(cmd *exec.Cmd) (*os.File, error) {
	return pty.Start(cmd)
}

// EOF: "proc_test.go"
