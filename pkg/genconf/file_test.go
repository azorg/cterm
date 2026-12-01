// File: "file_test.go"

package genconf

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/azorg/cterm/pkg/testify/assert"
	"github.com/azorg/cterm/pkg/testify/require"
)

// fileConf - конфигурация для проверок --mkconf/--updateconf.
type fileConf struct {
	Name string   `json:"name" yaml:"name"`
	Port int      `json:"port" yaml:"port"`
	Tags []string `json:"tags" yaml:"tags"`
}

func fileDefault() fileConf {
	return fileConf{Name: "cssh", Port: 22, Tags: []string{"a"}}
}

// Test_Genconf_FileAction_Requested проверяет признак запроса действия и
// взаимоисключение --mkconf/--updateconf.
func Test_Genconf_FileAction_Requested(t *testing.T) {
	var none FileAction
	assert.False(t, none.Requested())
	assert.NoError(t, none.Validate())

	mk := FileAction{Make: true}
	assert.True(t, mk.Requested())
	assert.Equal(t, "written", mk.String())

	up := FileAction{Update: true}
	assert.True(t, up.Requested())
	assert.Equal(t, "updated", up.String())
	assert.NoError(t, up.Validate())

	both := FileAction{Make: true, Update: true}
	assert.True(t, both.Requested())
	require.ErrorIs(t, both.Validate(), ErrActionConflicting)
	_, err := both.Apply(fileDefault(), filepath.Join(t.TempDir(), "c.yaml"))
	require.ErrorIs(t, err, ErrActionConflicting)
}

// Test_Genconf_FileAction_NoAction проверяет, что без действия Apply
// ничего не делает.
func Test_Genconf_FileAction_NoAction(t *testing.T) {
	path := filepath.Join(t.TempDir(), "absent.yaml")
	changed, err := FileAction{}.Apply(fileDefault(), path)
	require.NoError(t, err)
	assert.False(t, changed)
	_, serr := os.Stat(path)
	assert.Error(t, serr)
}

// Test_Genconf_FileAction_Make проверяет --mkconf: файл создаётся, а при
// повторном запуске значения приводятся к конфигурации с сохранением
// комментариев, порядка и неизвестных ключей.
func Test_Genconf_FileAction_Make(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cssh.yaml")
	action := FileAction{Make: true}

	changed, err := action.Apply(fileDefault(), path)
	require.NoError(t, err)
	assert.True(t, changed)
	created, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.True(t, strings.Contains(string(created), "name: cssh"))

	// Существующий файл: комментарии и чужие ключи остаются, значения
	// заменяются, новые ключи добавляются.
	old := "# мой комментарий\nname: custom  # inline\nunknown: 1\n"
	require.NoError(t, os.WriteFile(path, []byte(old), 0o640))
	cfg := fileDefault()
	cfg.Tags = []string{"x", "y"}
	changed, err = action.Apply(cfg, path)
	require.NoError(t, err)
	assert.True(t, changed)
	got, err := os.ReadFile(path)
	require.NoError(t, err)
	text := string(got)
	assert.True(t, strings.Contains(text, "# мой комментарий"))
	assert.True(t, strings.Contains(text, "# inline"))
	assert.True(t, strings.Contains(text, "unknown: 1"))
	assert.True(t, strings.Contains(text, "name: cssh"))
	assert.True(t, strings.Contains(text, "- x"))

	// Повторный прогон ничего не меняет.
	changed, err = action.Apply(cfg, path)
	require.NoError(t, err)
	assert.False(t, changed)
}

// Test_Genconf_FileAction_Update проверяет --updateconf: новые ключи
// добавляются, а заданное пользователем значение не заменяется.
func Test_Genconf_FileAction_Update(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cssh.yaml")
	old := "# комментарий\nname: custom\n"
	require.NoError(t, os.WriteFile(path, []byte(old), 0o600))

	changed, err := FileAction{Update: true}.Apply(fileDefault(), path)
	require.NoError(t, err)
	assert.True(t, changed)
	got, err := os.ReadFile(path)
	require.NoError(t, err)
	text := string(got)
	assert.True(t, strings.Contains(text, "name: custom"))
	assert.True(t, strings.Contains(text, "# комментарий"))
	assert.True(t, strings.Contains(text, "port: 22"))
	// Непустой список по умолчанию при обновлении не добавляется.
	assert.False(t, strings.Contains(text, "tags:"))

	changed, err = FileAction{Update: true}.Apply(fileDefault(), path)
	require.NoError(t, err)
	assert.False(t, changed)
}

// Test_Genconf_FileAction_Backup проверяет, что .bak появляется только
// при явной опции --backup и содержит прежнее содержимое.
func Test_Genconf_FileAction_Backup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cssh.yaml")
	old := "name: custom\n"
	require.NoError(t, os.WriteFile(path, []byte(old), 0o600))

	_, err := FileAction{Update: true}.Apply(fileDefault(), path)
	require.NoError(t, err)
	_, serr := os.Stat(path + ".bak")
	assert.Error(t, serr)

	require.NoError(t, os.WriteFile(path, []byte(old), 0o600))
	_, err = FileAction{Update: true, Backup: true}.Apply(
		fileDefault(), path)
	require.NoError(t, err)
	bak, err := os.ReadFile(path + ".bak")
	require.NoError(t, err)
	assert.Equal(t, old, string(bak))
}

// Test_Genconf_FilePath проверяет выбор целевого файла: -f/-F, найденный
// файл в каталогах, каталог для записи и создание каталога.
func Test_Genconf_FilePath(t *testing.T) {
	root := t.TempDir()
	sysDir := filepath.Join(root, "sys")
	userDir := filepath.Join(root, "user")
	require.NoError(t, os.MkdirAll(sysDir, 0o750))
	require.NoError(t, os.MkdirAll(userDir, 0o750))

	// Явный путь: каталог создаётся.
	explicit := filepath.Join(root, "new", "deep", "my.yaml")
	path, err := FilePath(explicit, "cssh", userDir, sysDir)
	require.NoError(t, err)
	assert.Equal(t, explicit, path)
	_, serr := os.Stat(filepath.Dir(explicit))
	assert.NoError(t, serr)

	// Найденный файл: порядок каталогов - приоритет.
	sysPath := filepath.Join(sysDir, "cssh.yaml")
	userPath := filepath.Join(userDir, "cssh.yaml")
	require.NoError(t, os.WriteFile(sysPath, []byte("a: 1\n"), 0o600))
	path, err = FilePath("", "cssh", userDir, sysDir)
	require.NoError(t, err)
	assert.Equal(t, sysPath, path)

	require.NoError(t, os.WriteFile(userPath, []byte("a: 1\n"), 0o600))
	path, err = FilePath("", "cssh", userDir, sysDir)
	require.NoError(t, err)
	assert.Equal(t, userPath, path)

	// Файла нет: берётся первый доступный для записи каталог.
	require.NoError(t, os.Remove(userPath))
	require.NoError(t, os.Remove(sysPath))
	path, err = FilePath("", "cssh", userDir, sysDir)
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(userDir, "cssh.yaml"), path)
}

// Test_Genconf_FilePath_Errors проверяет ошибки выбора пути.
func Test_Genconf_FilePath_Errors(t *testing.T) {
	_, err := FilePath("", "")
	require.Error(t, err)

	// Нет ни одного каталога - ошибка.
	_, err = FilePath("", "cssh")
	require.Error(t, err)
}

// EOF: "file_test.go"
