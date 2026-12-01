// File: "yconf_test.go"

package yconf

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Настроить логгер: yconf пишет через slog, в тестах вывод не нужен.
func init() {
	slog.SetDefault(slog.New(slog.DiscardHandler))
}

// Простая тестовая структура
type Conf struct {
	URL       string            `json:"url"`        // some URL
	Port      int               `json:"port"`       // listen port
	SomeValue int               `json:"some-value"` // some value
	Log       map[string]string `json:"log"`        // logger settings
}

const JSON_CONF_FILE_NAME = "simple.jconf"
const YAML_CONF_FILE_NAME = "simple.yaml"
const TEST_YAML = "test.yaml"

func Test_Show(t *testing.T) {
	conf := &Conf{
		URL:  "tls://host.name:PORT",
		Port: 7777,
		Log:  map[string]string{},
	}

	fmt.Println("*** YAML ***")
	err := ShowYAML(conf)
	if err != nil {
		t.Fatalf("ShowYAML() error: %v", err)
	}

	fmt.Println("*** JSON ***")
	err = ShowJSON(conf)
	if err != nil {
		t.Fatalf("ShowJSON() error: %v", err)
	}
}

func Test_Write(t *testing.T) {
	conf := &Conf{
		URL:  "https://host.name:8443",
		Port: 6666,
		Log:  map[string]string{},
	}

	err := Write(conf, JSON_CONF_FILE_NAME)
	if err != nil {
		t.Fatalf("Write(%s) error: %v", JSON_CONF_FILE_NAME, err)
	}

	err = Write(conf, YAML_CONF_FILE_NAME)
	if err != nil {
		t.Fatalf("Write(%s) error: %v", YAML_CONF_FILE_NAME, err)
	}
}

func Test_ReadJSON(t *testing.T) {
	conf := &Conf{}

	err := Read(conf, JSON_CONF_FILE_NAME)
	if err != nil {
		t.Fatalf("Read(%s) error: %v", JSON_CONF_FILE_NAME, err)
	}

	fmt.Println("*** JSON ***")
	err = ShowJSON(conf)
	if err != nil {
		t.Fatalf("ShowJSON() error: %v", err)
	}

	err = os.Remove(JSON_CONF_FILE_NAME)
	if err != nil {
		t.Fatalf("os.Remove(%s) error: %v", JSON_CONF_FILE_NAME, err)
	}
}

func Test_ReadYAML(t *testing.T) {
	conf := &Conf{}

	err := Read(conf, YAML_CONF_FILE_NAME)
	if err != nil {
		t.Fatalf("Read(%s) error: %v", YAML_CONF_FILE_NAME, err)
	}

	fmt.Println("*** YAML ***")
	err = ShowYAML(conf)
	if err != nil {
		t.Fatalf("ShowYAML() error: %v", err)
	}

	err = os.Remove(YAML_CONF_FILE_NAME)
	if err != nil {
		t.Fatalf("os.Remove(%s) error: %v", YAML_CONF_FILE_NAME, err)
	}
}

func Test_ReadTestYAML(t *testing.T) {
	conf := &Conf{}

	err := Read(conf, TEST_YAML)
	if err != nil {
		t.Fatalf("Read(%s) error: %v", TEST_YAML, err)
	}

	fmt.Printf("*** YAML (%s )***\n", TEST_YAML)
	err = ShowYAML(conf)
	if err != nil {
		t.Fatalf("ShowYAML() error: %v", err)
	}
}

// Test_IsYAML_IsJSON_Boundaries проверяет границу длины: имя, равное
// расширению (".yaml"/".json"), - это файл с этим расширением, а не
// «слишком короткое имя» (граница >= в grapheme не должна становиться >).
func Test_IsYAML_IsJSON_Boundaries(t *testing.T) {
	if !IsYAML(".yaml") {
		t.Fatal("IsYAML(.yaml) must be true (len == ext)")
	}
	if !IsYAML(".YAML") {
		t.Fatal("IsYAML must ignore case")
	}
	if !IsJSON(".json") {
		t.Fatal("IsJSON(.json) must be true (len == ext)")
	}
	if IsYAML("yaml") {
		t.Fatal("IsYAML without dot must be false")
	}
	if IsJSON("json") {
		t.Fatal("IsJSON without dot must be false")
	}
}

// Test_Write_EncodeError проверяет fail-closed при ошибке кодирования:
// Write обязан вернуть ошибку (не nil) и для YAML, и для JSON. Канал не
// сериализуется ни одним из кодировщиков.
func Test_Write_EncodeError(t *testing.T) {
	dir := t.TempDir()
	bad := map[string]any{"ch": make(chan int)}
	for _, name := range []string{"bad.yaml", "bad.json", "bad.yml"} {
		path := filepath.Join(dir, name)
		if err := Write(bad, path); err == nil {
			t.Fatalf("Write(%s) must return encode error", name)
		}
	}
	if err := WriteYAML(bad, filepath.Join(dir, "bad2.yaml")); err == nil {
		t.Fatal("WriteYAML must return encode error")
	}
	if err := WriteJSON(bad, filepath.Join(dir, "bad2.json")); err == nil {
		t.Fatal("WriteJSON must return encode error")
	}
}

// Test_Write_WriteError проверяет fail-closed при ошибке записи (не
// только кодирования): целевой путь - существующий каталог, поэтому
// атомарный rename невозможен. Без этой ветки мутант "err == nil" в
// writeAtomic выживал.
//
// Раньше здесь использовался /dev/full (ENOSPC), но после перехода на
// атомарную запись (temp+rename) запись в /dev/full под root заменила
// бы устройство обычным файлом - тест не должен так делать.
func Test_Write_WriteError(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := Write(map[string]string{"a": "b"}, target); err == nil {
		t.Fatal("Write(directory target) must return write error")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".yconf-") {
			t.Fatalf("temporary file left: %s", e.Name())
		}
	}
}

// EOF: "yconf_test.go"
