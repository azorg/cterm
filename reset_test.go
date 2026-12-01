// File: "reset_test.go"

//go:build gui || !gui

package cterm

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// resetEnv изолирует пути приложения: конфигурация и состояние - во
// временном каталоге, локаль сети тестов на окружение не влияет.
func resetEnv(t *testing.T) (cdir, statePath string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "cfg"))
	t.Setenv("CTERM_CONFIG", "")
	t.Setenv("CTERM_CONFIG_DIRS", "")
	statePath = filepath.Join(dir, "state", "window.yaml")
	t.Setenv("CTERM_STATE", statePath)
	// OSKStatePath не зависит от CTERM_STATE (это отдельный каталог
	// состояния); изолируем и его, иначе тест --reset тронул бы
	// настоящий ~/.local/state/cterm/osk.json.
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
	return filepath.Join(dir, "cfg", AppName), statePath
}

// Test_Reset_RemovesConfigAndState - регресс --reset: удаляются файлы
// конфигурации (действующий, .bak, файлы в каталоге поиска), файл
// состояния окна, устаревшее состояние в каталоге конфигурации и
// недописанные временные файлы; каталог тем остаётся.
func Test_Reset_RemovesConfigAndState(t *testing.T) {
	cfgDir, statePath := resetEnv(t)
	require.NoError(t, os.MkdirAll(cfgDir, 0o700))
	require.NoError(t, os.MkdirAll(filepath.Dir(statePath), 0o700))

	cfgPath := filepath.Join(cfgDir, AppName+".yaml")
	legacyState := filepath.Join(cfgDir, "window.yaml")
	tmpState := filepath.Join(filepath.Dir(statePath), "window-123.yaml")
	oskState := OSKStatePath()
	oskTmp := filepath.Join(filepath.Dir(oskState), "osk-123.json")
	theme := filepath.Join(cfgDir, "themes", "mine.yaml")
	for _, p := range []string{cfgPath, cfgPath + ".bak", legacyState,
		statePath, tmpState, oskState, oskTmp, theme} {
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o700))
		require.NoError(t, os.WriteFile(p, []byte("x: 1\n"), 0o600))
	}

	res, err := Reset(DefaultConfigPath(), statePath)
	require.NoError(t, err)
	require.True(t, len(res.Removed) >= 5,
		"ожидалось удаление файлов, получено %v", res.Removed)
	for _, p := range []string{cfgPath, cfgPath + ".bak", legacyState,
		statePath, tmpState, oskState, oskTmp} {
		_, statErr := os.Stat(p)
		require.True(t, os.IsNotExist(statErr), "файл не удалён: %s", p)
	}
	// Темы - пользовательские данные: --reset их не трогает.
	_, statErr := os.Stat(theme)
	require.NoError(t, statErr)
	_, statErr = os.Stat(filepath.Dir(theme))
	require.NoError(t, statErr)
}

// Test_Reset_Empty - на чистой системе удалять нечего: это не ошибка.
func Test_Reset_Empty(t *testing.T) {
	_, statePath := resetEnv(t)
	res, err := Reset(DefaultConfigPath(), statePath)
	require.NoError(t, err)
	require.True(t, res.Empty())
	require.Equal(t, 0, len(res.Warnings))
}

// Test_Reset_FlagRunsBeforeConfigRead - регресс --reset: сброс работает
// даже при ПОВРЕЖДЁННОМ файле конфигурации (обычный запуск на нём
// завершается ошибкой), удаляет его и завершает работу без GUI.
func Test_Reset_FlagRunsBeforeConfigRead(t *testing.T) {
	cfgDir, statePath := resetEnv(t)
	cfgPath := filepath.Join(cfgDir, AppName+".yaml")
	require.NoError(t, os.MkdirAll(cfgDir, 0o700))
	require.NoError(t, os.WriteFile(cfgPath,
		[]byte("window: [::: broken\n"), 0o600))
	require.NoError(t, os.MkdirAll(filepath.Dir(statePath), 0o700))
	require.NoError(t, os.WriteFile(statePath, []byte("width: 1\n"), 0o600))

	app, err := Setup([]string{"--reset", "--quiet"})
	require.NoError(t, err)
	require.NotNil(t, app)
	require.True(t, app.Done, "после --reset GUI не запускается")

	_, statErr := os.Stat(cfgPath)
	require.True(t, os.IsNotExist(statErr), "конфигурация не удалена")
	_, statErr = os.Stat(statePath)
	require.True(t, os.IsNotExist(statErr), "состояние не удалено")
}

// Test_Reset_ExplicitConfigPath - сброс удаляет файл, заданный -c
// (CTERM_CONFIG), а не только путь по умолчанию.
func Test_Reset_ExplicitConfigPath(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "my-cterm.yaml")
	statePath := filepath.Join(dir, "window.yaml")
	t.Setenv("CTERM_CONFIG", cfgPath)
	t.Setenv("CTERM_STATE", statePath)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "cfg"))
	require.NoError(t, os.WriteFile(cfgPath, []byte("font: {size: 20}\n"), 0o600))

	_, err := Setup([]string{"--reset", "--quiet"})
	require.NoError(t, err)
	_, statErr := os.Stat(cfgPath)
	require.True(t, os.IsNotExist(statErr), "явный файл не удалён")
}

// Test_ResetTargets_NoThemes - список целей сброса не содержит тем и не
// повторяет пути.
func Test_ResetTargets_NoThemes(t *testing.T) {
	cfgDir, statePath := resetEnv(t)
	cfgPath := filepath.Join(cfgDir, AppName+".yaml")
	targets := ResetTargets(cfgPath, statePath)

	seen := make(map[string]bool)
	for _, p := range targets {
		require.False(t, seen[p], "повтор пути: %s", p)
		seen[p] = true
		require.NotContains(t, p, string(os.PathSeparator)+"themes")
	}
	require.True(t, seen[cfgPath])
	require.True(t, seen[statePath])
	require.True(t, seen[OSKStatePath()], "osk.json должен входить в --reset")
}

// EOF: "reset_test.go"
