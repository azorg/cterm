// File: "genconf_test.go"

package genconf

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/goccy/go-yaml"

	"github.com/azorg/cterm/pkg/flagoptional"
	"github.com/azorg/cterm/pkg/testify/assert"
	"github.com/azorg/cterm/pkg/testify/require"
)

// sampleConf - репрезентативная структура с kebab-case тегами (как в
// sshd.Config / keygen.Config / client.Config).
type sampleConf struct {
	Name   string            `json:"name" yaml:"name"`
	Port   int               `json:"port" yaml:"port"`
	Tags   []string          `json:"tags" yaml:"tags"`
	Opts   map[string]string `json:"opts" yaml:"opts"`
	Enable bool              `json:"enable" yaml:"enable"`
}

func sampleDefault() sampleConf {
	return sampleConf{
		Name:   "cssh",
		Port:   22,
		Tags:   []string{"ssh", "gost"},
		Opts:   map[string]string{"k": "v"},
		Enable: true,
	}
}

// given возвращает заданный Target со значением v.
func given(v string) Target {
	var t Target
	_ = t.Set(v)
	return t
}

func Test_Genconf_ParseFormat(t *testing.T) {
	f, err := ParseFormat("yaml")
	require.NoError(t, err)
	assert.Equal(t, FormatYAML, f)

	f, err = ParseFormat("YML")
	require.NoError(t, err)
	assert.Equal(t, FormatYAML, f)

	f, err = ParseFormat(" json ")
	require.NoError(t, err)
	assert.Equal(t, FormatJSON, f)

	_, err = ParseFormat("toml")
	assert.Error(t, err)

	assert.Equal(t, "yaml", FormatYAML.String())
	assert.Equal(t, "json", FormatJSON.String())
}

func Test_Genconf_Target_FlagParsing(t *testing.T) {
	var y, j Target
	fs := flag.NewFlagSet("t", flag.ContinueOnError)
	fs.Var(&y, "genconf-yaml", "yaml")
	fs.Var(&j, "genconf-json", "json")

	// Без значения -> stdout (flagoptional.Parse нормализует в пустую
	// строку, поэтому форма отличима от --genconf-yaml=true).
	require.NoError(t, flagoptional.Parse(fs, []string{"--genconf-yaml"}))
	assert.True(t, y.Enabled())
	assert.Equal(t, "", y.Value())
	assert.False(t, j.Enabled())

	// --genconf-yaml=false - это литеральное значение, опция включена.
	y = Target{}
	j = Target{}
	fs2 := flag.NewFlagSet("t2", flag.ContinueOnError)
	fs2.Var(&y, "genconf-yaml", "yaml")
	require.NoError(t, flagoptional.Parse(fs2, []string{"--genconf-yaml=false"}))
	assert.True(t, y.Enabled())
	assert.Equal(t, "false", y.Value())

	// С путём через =.
	y = Target{}
	fs3 := flag.NewFlagSet("t3", flag.ContinueOnError)
	fs3.Var(&y, "genconf-yaml", "yaml")
	require.NoError(t, flagoptional.Parse(fs3, []string{"--genconf-yaml=/tmp/out.yaml"}))
	assert.True(t, y.Enabled())
	assert.Equal(t, "/tmp/out.yaml", y.Value())
}

func Test_Genconf_Select(t *testing.T) {
	f, path, err := Select(given(""), Target{})
	require.NoError(t, err)
	assert.Equal(t, FormatYAML, f)
	assert.Equal(t, "", path)

	f, path, err = Select(Target{}, given("/tmp/x.json"))
	require.NoError(t, err)
	assert.Equal(t, FormatJSON, f)
	assert.Equal(t, "/tmp/x.json", path)

	_, _, err = Select(given(""), given(""))
	assert.ErrorIs(t, err, ErrConflicting)

	_, _, err = Select(Target{}, Target{})
	assert.ErrorIs(t, err, ErrNoneRequested)

	assert.False(t, Requested(Target{}, Target{}))
	assert.True(t, Requested(given(""), Target{}))
}

func Test_Genconf_Emit_YAML_NoComments(t *testing.T) {
	var buf bytes.Buffer
	conf := sampleDefault()
	err := Emit(&buf, FormatYAML, &conf)
	require.NoError(t, err)

	out := buf.String()
	// Комментариев/шапки нет - только данные.
	assert.NotContains(t, out, "#")
	assert.Contains(t, out, "name: cssh")
	assert.Contains(t, out, "port: 22")

	// Round-trip: парсится обратно в sampleConf.
	var got sampleConf
	require.NoError(t, yaml.Unmarshal([]byte(out), &got))
	assert.Equal(t, "cssh", got.Name)
	assert.Equal(t, 22, got.Port)
	assert.True(t, got.Enable)
}

func Test_Genconf_Emit_JSON_NoHeader(t *testing.T) {
	var buf bytes.Buffer
	conf := sampleDefault()
	err := Emit(&buf, FormatJSON, &conf)
	require.NoError(t, err)

	out := buf.String()
	// У JSON нет комментариев: шапки в данных быть не должно.
	assert.NotContains(t, out, "Шаблон конфигурации")
	// Валидный JSON, значения на месте.
	var got map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &got))
	assert.Equal(t, "cssh", got["name"])
	assert.Equal(t, float64(22), got["port"])
}

func Test_Genconf_Open_StdoutAndFile(t *testing.T) {
	// stdout для "" и "-".
	w, err := Open("", false)
	require.NoError(t, err)
	require.NoError(t, w.Close())

	w, err = Open("-", false)
	require.NoError(t, err)
	require.NoError(t, w.Close())

	// Файл: не существует - создаётся.
	dir := t.TempDir()
	path := filepath.Join(dir, "out.yaml")
	w, err = Open(path, false)
	require.NoError(t, err)
	_, err = w.Write([]byte("a: 1\n"))
	require.NoError(t, err)
	require.NoError(t, w.Close())

	// Существующий файл без force - ошибка.
	_, err = Open(path, false)
	assert.ErrorIs(t, err, ErrFileExists)

	// С force - перезаписывается.
	w, err = Open(path, true)
	require.NoError(t, err)
	require.NoError(t, w.Close())
}

func Test_Genconf_Emit_BadFormat(t *testing.T) {
	var buf bytes.Buffer
	conf := sampleDefault()
	err := Emit(&buf, Format(99), &conf)
	assert.ErrorIs(t, err, ErrBadFormat)
}

// Test_Genconf_FileMode проверяет права созданного файла (0640).
func Test_Genconf_FileMode(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mode.yaml")
	w, err := Open(path, false)
	require.NoError(t, err)
	require.NoError(t, w.Close())

	fi, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o640), fi.Mode().Perm())
}

// Test_Genconf_NoComments гарантирует, что шаблон НЕ содержит
// комментариев/шапки (чистые значения; round-trip-safe).
func Test_Genconf_NoComments(t *testing.T) {
	var buf bytes.Buffer
	conf := sampleDefault()
	require.NoError(t, Emit(&buf, FormatYAML, &conf))
	out := buf.String()
	assert.NotContains(t, out, "#")
	assert.Contains(t, out, "name:")
}

// EOF: "genconf_test.go"
