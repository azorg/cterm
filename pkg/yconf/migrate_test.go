// File: "migrate_test.go"

package yconf

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// тестовые структуры миграции: вложенные секции, map, списки.
type migTLS struct {
	Enabled bool   `yaml:"enabled" json:"enabled"`
	Cert    string `yaml:"cert" json:"cert"`
}

type migNet struct {
	Mode    string `yaml:"mode" json:"mode"`
	Timeout int    `yaml:"timeout" json:"timeout"`
	TLS     migTLS `yaml:"tls" json:"tls"`
}

type migConf struct {
	Profile string            `yaml:"profile" json:"profile"`
	Port    int               `yaml:"port" json:"port"`
	Net     migNet            `yaml:"net" json:"net"`
	Events  map[string]string `yaml:"events" json:"events"`
	Rules   []string          `yaml:"rules" json:"rules"`
	Empty   []string          `yaml:"empty" json:"empty"`
}

func migDefaults() migConf {
	return migConf{
		Profile: "default",
		Port:    7400,
		Net: migNet{Mode: "none", Timeout: 10,
			TLS: migTLS{Enabled: false, Cert: ""}},
		Events: map[string]string{"msg": "msg", "mention": "mention"},
		Rules:  []string{"first", "second"},
	}
}

// requireNonRoot пропускает проверки прав: root обходит chmod 000.
func requireNonRoot(t *testing.T) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("file permission checks are bypassed by root")
	}
}

// readMig - прочитать файл или упасть.
func readMig(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return data
}

// asInt приводит число из YAML к int (goccy даёт uint64/int).
func asInt(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case uint64:
		return int(n)
	case float64:
		return int(n)
	}
	return -1 << 30
}

// isSubsequence проверяет, что все непустые строки old встречаются в
// new в том же порядке (то есть старый текст не переписан).
func isSubsequence(old, new string) bool {
	i := 0
	for _, line := range strings.Split(old, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		j := strings.Index(new[i:], line)
		if j < 0 {
			return false
		}
		i += j + len(line)
	}
	return true
}

// Test_MigrateCreatesMissingFile: файла нет - ведём себя как Write.
func Test_MigrateCreatesMissingFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	conf := migDefaults()
	if err := Migrate(conf, path, false); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	got := readMig(t, path)
	// эталон - Write во втором файле
	want := filepath.Join(dir, "want.yaml")
	if err := Write(conf, want); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if !bytes.Equal(got, readMig(t, want)) {
		t.Fatalf("Migrate without file differs from Write:\n%s",
			got)
	}
	if fi, err := os.Stat(path); err != nil {
		t.Fatal(err)
	} else if fi.Mode().Perm() != FILE_MODE {
		t.Fatalf("mode = %04o, want %04o", fi.Mode().Perm(),
			FILE_MODE)
	}
}

// Test_MigrateEmptyFile: пустой файл - как отсутствующий.
func Test_MigrateEmptyFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	if err := os.WriteFile(path, []byte("  \n\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	conf := migDefaults()
	if err := Migrate(conf, path, false); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	want := filepath.Join(dir, "want.yaml")
	if err := Write(conf, want); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(readMig(t, path), readMig(t, want)) {
		t.Fatalf("empty file must be written like Write")
	}
}

// Test_MigrateNothingToAdd: полный файл не переписывается.
func Test_MigrateNothingToAdd(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	conf := migDefaults()
	if err := Write(conf, path); err != nil {
		t.Fatal(err)
	}
	before := readMig(t, path)
	if err := Migrate(conf, path, false); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if after := readMig(t, path); !bytes.Equal(before, after) {
		t.Fatalf("file rewritten without changes:\n%s", after)
	}
}

// Test_MigrateDefaultValuesFromConf: значения новых ключей берутся из
// переданной структуры, а не из констант пакета.
func Test_MigrateDefaultValuesFromConf(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	if err := os.WriteFile(path, []byte("profile: epc\n"),
		0o600); err != nil {
		t.Fatal(err)
	}
	conf := migDefaults()
	conf.Events = map[string]string{"msg": "custom"}
	if err := Migrate(conf, path, false); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	m := yamlMap(t, readMig(t, path))
	events, _ := m["events"].(map[string]any)
	if events["msg"] != "custom" {
		t.Fatalf("defaults must come from conf: %v", events)
	}
	if m["profile"] != "epc" {
		t.Fatalf("existing value changed: %v", m["profile"])
	}
}

// Test_MigrateErrors: ошибки API - пустое имя, каталог, битые дефолты.
func Test_MigrateErrors(t *testing.T) {
	if err := Migrate(migDefaults(), "", false); !errors.Is(err,
		ErrEmptyFileName) {
		t.Fatalf("empty name: %v", err)
	}
	dir := t.TempDir()
	if err := Migrate(migDefaults(), dir, false); err == nil {
		t.Fatalf("directory: want error")
	}
	path := filepath.Join(dir, "conf.yaml")
	if err := os.WriteFile(path, []byte("a: 1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Дефолты не отображение (число): YAML не годится как конфиг.
	if err := Migrate(42, path, false); err == nil {
		t.Fatalf("scalar defaults: want error")
	}
}

// Test_MigrateReadWriteErrors: нет прав на чтение/запись - ошибка,
// файл не портится.
func Test_MigrateReadWriteErrors(t *testing.T) {
	requireNonRoot(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	body := "profile: epc\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	// Нет прав на чтение.
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	err := Migrate(migDefaults(), path, false)
	_ = os.Chmod(path, 0o600)
	if err == nil {
		t.Fatalf("unreadable file: want error")
	}
	if got := string(readMig(t, path)); got != body {
		t.Fatalf("file changed: %s", got)
	}
	// Нет прав на запись в каталог (нужно добавить ключи).
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	err = Migrate(migDefaults(), path, false)
	_ = os.Chmod(dir, 0o700)
	if err == nil {
		t.Fatalf("read-only dir: want error")
	}
	if got := string(readMig(t, path)); got != body {
		t.Fatalf("file changed: %s", got)
	}
}

// Test_MigrateMarshalError: дефолты нельзя сериализовать (канал) -
// ошибка, файл не меняется.
func Test_MigrateMarshalError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	body := "profile: epc\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(make(chan int), path, false); err == nil {
		t.Fatalf("channel defaults: want error")
	}
	if got := string(readMig(t, path)); got != body {
		t.Fatalf("file changed: %s", got)
	}
}

// Test_MigrateBackup: бэкап только по явной опции; без неё файла
// .bak не появляется, с ней - копия прежнего содержимого.
func Test_MigrateBackup(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	body := "# комментарий\nprofile: epc\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	// По умолчанию бэкапа нет.
	if err := Migrate(migDefaults(), path, false); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	bak := path + ".bak"
	if _, err := os.Stat(bak); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("backup created without asking: %v", err)
	}
	// С опцией - копия того, что было ДО этого запуска.
	current := readMig(t, path)
	if err := Migrate(migDefaults(), path, true); err != nil {
		t.Fatalf("MigrateWithOptions: %v", err)
	}
	// Добавлять нечего - записи не было, значит и бэкапа нет.
	if _, err := os.Stat(bak); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("backup made without changes")
	}
	// Добавим ключ и попросим бэкап.
	old := strings.Replace(string(current), "empty: []\n", "", 1)
	if old == string(current) {
		t.Fatalf("fixture: empty list not found")
	}
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(migDefaults(), path, true); err != nil {
		t.Fatalf("MigrateWithOptions(backup): %v", err)
	}
	if got := string(readMig(t, bak)); got != old {
		t.Fatalf("backup is not the previous file:\n%s", got)
	}
	if got := string(readMig(t, path)); got == old {
		t.Fatalf("file was not updated")
	}
}

// Test_MigrateBackupFailure: бэкап не удался - файл не меняется.
func Test_MigrateBackupFailure(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	body := "profile: epc\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	// Цель бэкапа - каталог: rename не удастся.
	if err := os.Mkdir(path+".bak", 0o700); err != nil {
		t.Fatal(err)
	}
	err := Migrate(migDefaults(), path, true)
	if err == nil {
		t.Fatalf("backup failure: want error")
	}
	if got := string(readMig(t, path)); got != body {
		t.Fatalf("file changed without backup: %s", got)
	}
}

// Test_WriteAtomic: права по умолчанию и ошибка rename (цель -
// каталог), временный файл не остаётся.
func Test_WriteAtomic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	if err := writeAtomic(path, []byte("a: 1\n"), 0); err != nil {
		t.Fatalf("writeAtomic: %v", err)
	}
	if fi, err := os.Stat(path); err != nil {
		t.Fatal(err)
	} else if fi.Mode().Perm() != FILE_MODE {
		t.Fatalf("mode = %04o, want %04o", fi.Mode().Perm(),
			FILE_MODE)
	}
	// Цель - каталог: rename не удастся.
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := writeAtomic(sub, []byte("a: 1\n"), 0o600); err == nil {
		t.Fatalf("rename onto directory: want error")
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

// Test_MigrateKeepsOwner: атомарная замена (temp+rename) не должна
// менять владельца/группу файла - иначе после записи под sudo
// конфиг стал бы root:root и сервис под своим пользователем потерял
// бы к нему доступ.
func Test_MigrateKeepsOwner(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	if err := os.WriteFile(path, []byte("profile: epc\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	uid, gid, ok := fileOwner(fi)
	if !ok {
		t.Skip("file owner is not available on this platform")
	}
	if err = Migrate(migDefaults(), path, false); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	fi, err = os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	uid2, gid2, _ := fileOwner(fi)
	if uid2 != uid || gid2 != gid {
		t.Fatalf("owner changed: %d:%d -> %d:%d", uid, gid,
			uid2, gid2)
	}
	if fi.Mode().Perm() != 0o640 {
		t.Fatalf("mode = %04o, want 0640", fi.Mode().Perm())
	}
}

// Test_MigrateKeepsForeignOwnerAsRoot: под root файл, принадлежащий
// другому пользователю сервиса, после миграции остаётся его.
func Test_MigrateKeepsForeignOwnerAsRoot(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("requires root")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "node.yaml")
	if err := os.WriteFile(path, []byte("profile: epc\n"),
		0o640); err != nil {
		t.Fatal(err)
	}
	const uid, gid = 65534, 65534 // nobody/nogroup
	if err := os.Chown(path, uid, gid); err != nil {
		t.Skipf("chown: %v", err)
	}
	if err := Migrate(migDefaults(), path, true); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	// Бэкап - копия файла: тот же владелец/группа и права.
	bak, err := os.Stat(path + ".bak")
	if err != nil {
		t.Fatalf("backup: %v", err)
	}
	if buid, bgid, bok := fileOwner(bak); bok &&
		(buid != uid || bgid != gid) {
		t.Fatalf(".bak owner = %d:%d, want %d:%d", buid, bgid,
			uid, gid)
	}
	if bak.Mode().Perm() != 0o640 {
		t.Fatalf(".bak mode = %04o, want 0640", bak.Mode().Perm())
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	uid2, gid2, ok := fileOwner(fi)
	if !ok {
		t.Skip("file owner is not available")
	}
	if uid2 != uid || gid2 != gid {
		t.Fatalf("owner changed: %d:%d -> %d:%d", uid, gid,
			uid2, gid2)
	}
	if fi.Mode().Perm() != 0o640 {
		t.Fatalf("mode = %04o, want 0640", fi.Mode().Perm())
	}
}

// EOF: "migrate_test.go"
