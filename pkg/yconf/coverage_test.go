// File: "coverage_test.go"
// Тесты ветвей пакета yconf: определения формата по расширению,
// коды ошибок Write/Read, права файла, обработка битого ввода.
// Заведены для повышения мутационной оценки (план 0053/P3): гейт
// мутаций требует, чтобы тесты ЛОВИЛИ изменения логики.

package yconf

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type doc struct {
	Name  string `json:"name" yaml:"name"`
	Count int    `json:"count" yaml:"count"`
}

// Test_IsYAML_IsJSON проверяет определение формата по расширению,
// включая регистр и «короткие» имена.
func Test_IsYAML_IsJSON(t *testing.T) {
	yamlCases := map[string]bool{
		"x.yaml":      true,
		"x.YAML":      true,
		"x.yml":       true,
		"x.yconf":     true,
		"x.yml.conf":  true,
		"x.yaml.conf": true,
		"x.json":      false,
		"yaml":        false, // без точки/слишком короткое
		"":            false,
		"a/b/c.yaml":  true,
	}
	for in, want := range yamlCases {
		if got := IsYAML(in); got != want {
			t.Errorf("IsYAML(%q) = %v, want %v", in, got, want)
		}
	}
	jsonCases := map[string]bool{
		"x.json":      true,
		"x.JSON":      true,
		"x.jconf":     true,
		"x.json.conf": true,
		"x.yaml":      false,
		"json":        false,
		"":            false,
	}
	for in, want := range jsonCases {
		if got := IsJSON(in); got != want {
			t.Errorf("IsJSON(%q) = %v, want %v", in, got, want)
		}
	}
}

// Test_WriteRead_EmptyName проверяет отказ на пустом имени файла.
func Test_WriteRead_EmptyName(t *testing.T) {
	var d doc
	if err := Write(&d, ""); !errors.Is(err, ErrEmptyFileName) {
		t.Fatalf("Write(\"\") = %v, want ErrEmptyFileName", err)
	}
	if err := Read(&d, ""); !errors.Is(err, ErrEmptyFileName) {
		t.Fatalf("Read(\"\") = %v, want ErrEmptyFileName", err)
	}
}

// Test_Write_ModeAndRoundTrip проверяет права созданного файла и
// round-trip для обоих форматов.
func Test_Write_ModeAndRoundTrip(t *testing.T) {
	for _, name := range []string{"c.yaml", "c.json"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), name)
			in := doc{Name: "example", Count: 7}
			if err := Write(&in, path); err != nil {
				t.Fatalf("Write: %v", err)
			}
			fi, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			if got := fi.Mode().Perm(); got != FILE_MODE {
				t.Fatalf("mode = %04o, want %04o", got, FILE_MODE)
			}
			var out doc
			if err := Read(&out, path); err != nil {
				t.Fatalf("Read: %v", err)
			}
			if out != in {
				t.Fatalf("round-trip: got %+v, want %+v", out, in)
			}
		})
	}
}

// Test_WriteYAML_WriteJSON проверяет явный выбор формата независимо от
// расширения файла.
func Test_WriteYAML_WriteJSON(t *testing.T) {
	dir := t.TempDir()
	in := doc{Name: "host", Count: 42}

	jsonAsYAML := filepath.Join(dir, "forced.yaml")
	if err := WriteJSON(&in, jsonAsYAML); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}
	data, err := os.ReadFile(jsonAsYAML)
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid(data) {
		t.Fatalf("WriteJSON wrote non-JSON:\n%s", data)
	}

	yamlAsJSON := filepath.Join(dir, "forced.json")
	if err := WriteYAML(&in, yamlAsJSON); err != nil {
		t.Fatalf("WriteYAML: %v", err)
	}
	var out doc
	if err := Read(&out, yamlAsJSON); err == nil {
		t.Fatalf("Read(.json) parsed YAML, want error: %+v", out)
	}
}

// Test_Write_BadPath проверяет ошибку создания файла (нет каталога).
func Test_Write_BadPath(t *testing.T) {
	d := doc{}
	path := filepath.Join(t.TempDir(), "no-such-dir", "c.yaml")
	if err := Write(&d, path); err == nil {
		t.Fatal("Write in missing dir must fail")
	}
}

// Test_Read_MissingAndBroken проверяет ошибки чтения: нет файла,
// битый YAML, битый JSON, несовпадение типов.
func Test_Read_MissingAndBroken(t *testing.T) {
	dir := t.TempDir()
	var d doc

	if err := Read(&d, filepath.Join(dir, "absent.yaml")); err == nil {
		t.Fatal("Read of missing YAML file must fail")
	}
	if err := Read(&d, filepath.Join(dir, "absent.json")); err == nil {
		t.Fatal("Read of missing JSON file must fail")
	}

	badYAML := filepath.Join(dir, "bad.yaml")
	if err := os.WriteFile(badYAML, []byte("name: [unclosed\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Read(&d, badYAML); err == nil {
		t.Fatal("Read of broken YAML must fail")
	}

	badJSON := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(badJSON, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Read(&d, badJSON); err == nil {
		t.Fatal("Read of broken JSON must fail")
	}

	// Тип не совпадает: YAML-список в структуру.
	shape := filepath.Join(dir, "shape.yaml")
	if err := os.WriteFile(shape, []byte("- a\n- b\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Read(&d, shape); err == nil {
		t.Fatal("Read of mismatched shape must fail")
	}
}

// Test_Read_DecoderPanic проверяет, что паника стороннего YAML-декодера
// на крафтовом вводе ("network:\n ports: !00 00") превращается в
// ошибку, а не роняет процесс.
func Test_Read_DecoderPanic(t *testing.T) {
	type net struct {
		Ports []int `yaml:"ports"`
	}
	type cfg struct {
		Network net `yaml:"network"`
	}
	path := filepath.Join(t.TempDir(), "bad.yaml")
	payload := "network:\n ports: !00 00"
	if err := os.WriteFile(path, []byte(payload), 0o600); err != nil {
		t.Fatal(err)
	}
	var c cfg
	err := Read(&c, path)
	if err == nil {
		t.Fatal("Read must fail on decoder panic")
	}
	if !errors.Is(err, ErrDecodePanic) {
		t.Fatalf("err = %v, want ErrDecodePanic", err)
	}
}

// Test_Show_Errors проверяет ошибки сериализации (маршалинг
// неподдерживаемого типа) - раньше эти ветви не покрывались.
func Test_Show_Errors(t *testing.T) {
	ch := make(chan int)
	if err := ShowYAML(ch); err == nil {
		t.Fatal("ShowYAML(chan) must fail")
	}
	if err := ShowJSON(ch); err == nil {
		t.Fatal("ShowJSON(chan) must fail")
	}
}

// Test_Read_UnknownExtIsYAML проверяет, что файл без известного
// расширения разбирается как YAML.
func Test_Read_UnknownExtIsYAML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "conf.txt")
	if err := os.WriteFile(path, []byte("name: cfg\ncount: 3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var d doc
	if err := Read(&d, path); err != nil {
		t.Fatalf("Read: %v", err)
	}
	if d.Name != "cfg" || d.Count != 3 {
		t.Fatalf("got %+v", d)
	}
}

// Test_Read_YAMLvsJSON проверяет, что формат определяется именно
// расширением: JSON-содержимое в .yaml не парсится как JSON.
func Test_Read_YAMLvsJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "looks.yaml")
	if err := os.WriteFile(path, []byte(strings.TrimSpace(`{"name":"x","count":1}`)), 0o600); err != nil {
		t.Fatal(err)
	}
	// JSON является подмножеством YAML: должен разобраться.
	var d doc
	if err := Read(&d, path); err != nil {
		t.Fatalf("Read: %v", err)
	}
	if d.Name != "x" || d.Count != 1 {
		t.Fatalf("got %+v", d)
	}
}

// Test_Write_Symlink проверяет, что атомарная запись не заменяет
// символьную ссылку: данные попадают в цель, ссылка остаётся ссылкой.
func Test_Write_Symlink(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "real.yaml")
	if err := os.WriteFile(real, []byte("name: old\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link.yaml")
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("symlink is not available: %v", err)
	}
	if err := Write(doc{Name: "new"}, link); err != nil {
		t.Fatalf("Write via symlink: %v", err)
	}
	fi, err := os.Lstat(link)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode()&os.ModeSymlink == 0 {
		t.Fatal("symlink was replaced by a regular file")
	}
	data, err := os.ReadFile(real)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "name: new") {
		t.Fatalf("symlink target was not updated:\n%s", data)
	}
}

// Test_Migrate_Symlink проверяет, что Migrate через symlink обновляет
// цель ссылки, а сама ссылка остаётся ссылкой.
func Test_Migrate_Symlink(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "real.yaml")
	if err := os.WriteFile(real, []byte("name: old\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link.yaml")
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("symlink is not available: %v", err)
	}
	if err := Migrate(doc{Name: "new", Count: 1}, link, false); err != nil {
		t.Fatalf("Migrate via symlink: %v", err)
	}
	fi, err := os.Lstat(link)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode()&os.ModeSymlink == 0 {
		t.Fatal("symlink was replaced by a regular file")
	}
	data, err := os.ReadFile(real)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "name: old") ||
		!strings.Contains(string(data), "count: 1") {
		t.Fatalf("symlink target was not migrated:\n%s", data)
	}
}

// Test_Write_DanglingSymlink: битая ссылка не заменяется файлом.
func Test_Write_DanglingSymlink(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "dangling.yaml")
	if err := os.Symlink(filepath.Join(dir, "absent.yaml"), link); err != nil {
		t.Skipf("symlink is not available: %v", err)
	}
	if err := Write(doc{Name: "x"}, link); err == nil {
		t.Fatal("Write via dangling symlink must fail")
	}
	fi, err := os.Lstat(link)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode()&os.ModeSymlink == 0 {
		t.Fatal("dangling symlink was replaced by a file")
	}
}

// Test_Write_NonRegular проверяет отказ на специальных файлах: устройство
// не должно быть заменено обычным файлом (актуально под root).
func Test_Write_NonRegular(t *testing.T) {
	for _, name := range []string{"/dev/null"} {
		fi, err := os.Stat(name)
		if err != nil || fi.Mode().IsRegular() {
			t.Skipf("%s is not a special file", name)
		}
		if err := Write(doc{Name: "x"}, name); err == nil {
			t.Fatalf("Write(%s) must fail", name)
		}
		fi, err = os.Stat(name)
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode().IsRegular() {
			t.Fatalf("%s was replaced by a regular file", name)
		}
	}
}

// EOF: "coverage_test.go"
