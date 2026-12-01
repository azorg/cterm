// File: "nocomments_test.go"

package genconf

// Проверки --no-comments: шаблон (EmitWith/Docs) и действия над файлом
// (FileAction.NoComments) без комментариев ключей из документации;
// комментарии пользователя в существующем файле сохраняются.

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/azorg/cterm/pkg/testify/assert"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/yconf"
)

// docComments - документация поля структуры для проверок.
func docComments() yconf.DocComments {
	return yconf.DocComments{
		"github.com/azorg/cterm/pkg/genconf.sampleConf": {
			Doc: []string{"шаблон конфигурации"},
			Fields: map[string][]string{
				"Name": {"имя программы"},
				"Port": {"порт сервера"},
			},
		},
	}
}

// Test_Genconf_EmitWithNoComments - EmitWith с yconf.NoComments не
// добавляет комментариев, а с docs - добавляет.
func Test_Genconf_EmitWithNoComments(t *testing.T) {
	conf := sampleDefault()

	var plain bytes.Buffer
	require.NoError(t, EmitWith(&plain, FormatYAML, &conf,
		yconf.NoComments()))
	assert.NotContains(t, plain.String(), "#")
	assert.Contains(t, plain.String(), "name: cssh")

	var commented bytes.Buffer
	require.NoError(t, EmitWith(&commented, FormatYAML, &conf,
		docComments()))
	assert.Contains(t, commented.String(), "# порт сервера")

	// JSON: docs не влияют, комментариев нет.
	var js bytes.Buffer
	require.NoError(t, EmitWith(&js, FormatJSON, &conf, docComments()))
	assert.NotContains(t, js.String(), "#")
}

// Test_Genconf_Docs - Docs(noComments) выбирает набор комментариев.
func Test_Genconf_Docs(t *testing.T) {
	assert.Empty(t, Docs(true))
	assert.True(t, len(Docs(false)) > 0)
}

// Test_Genconf_FileAction_NoComments - --mkconf --no-comments создаёт
// чистый файл; --updateconf --no-comments добавляет ключи без
// комментариев, сохраняя комментарий пользователя.
func Test_Genconf_FileAction_NoComments(t *testing.T) {
	dir := t.TempDir()

	mk := FileAction{Make: true, NoComments: true}
	path := filepath.Join(dir, "make.yaml")
	changed, err := mk.Apply(fileDefault(), path)
	require.NoError(t, err)
	assert.True(t, changed)
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.NotContains(t, string(data), "#")
	assert.Contains(t, string(data), "name: cssh")

	upPath := filepath.Join(dir, "update.yaml")
	require.NoError(t, os.WriteFile(upPath,
		[]byte("# мой комментарий\nname: old\n"), 0o600))
	up := FileAction{Update: true, NoComments: true}
	_, err = up.Apply(fileDefault(), upPath)
	require.NoError(t, err)
	text, err := os.ReadFile(upPath)
	require.NoError(t, err)
	assert.Contains(t, string(text), "# мой комментарий\nname: old")
	assert.Contains(t, string(text), "port:")
	// Ни одного добавленного комментария (кроме пользовательского):
	// в файле ровно одна строка, начинающаяся с '#'.
	var heads []string
	for _, line := range strings.Split(string(text), "\n") {
		if strings.HasPrefix(line, "#") {
			heads = append(heads, line)
		}
	}
	assert.Equal(t, []string{"# мой комментарий"}, heads)
}

// EOF: "nocomments_test.go"
