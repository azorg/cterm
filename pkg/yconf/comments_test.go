// File: "comments_test.go"

package yconf

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	yamlv3 "go.yaml.in/yaml/v3"
)

// comSub - вложенная секция конфигурации для тестов комментариев.
type comSub struct {
	// Listen - адрес прослушивания
	Listen string `json:"listen" yaml:"listen"`
	// Port - порт прослушивания
	Port int `json:"port" yaml:"port"`
}

// comCore - встраиваемая (inline) часть конфигурации.
type comCore struct {
	// Node - имя узла
	Node string `json:"node" yaml:"node"`
}

// comConf - конфигурация для тестов комментариев.
type comConf struct {
	// User - логин пользователя
	User string `json:"user" yaml:"user"`
	// Empty - ключ, которого нет в YAML при нулевом значении
	Empty string `json:"empty,omitempty" yaml:"empty,omitempty"`
	// Skip - не сериализуется
	Skip    string `json:"-" yaml:"-"`
	comCore `json:",inline" yaml:",inline"`
	// Sub - вложенная секция
	Sub comSub `json:"sub" yaml:"sub"`
	// List - список адресов
	List []string `json:"list" yaml:"list"`
	// Subs - список секций
	Subs []comSub `json:"subs" yaml:"subs"`
}

// comDocs - документация для типов из comments_test.go.
func comDocs() DocComments {
	return DocComments{
		"github.com/azorg/cterm/pkg/yconf.comConf": {
			Doc: []string{"Файл конфигурации узла"},
			Fields: map[string][]string{
				"User": {"логин пользователя"},
				"Sub":  {"вложенная секция"},
				"List": {"список адресов"},
				"Subs": {"список секций"},
				"Node": {"имя узла"},
			},
		},
		"github.com/azorg/cterm/pkg/yconf.comCore": {
			Doc: []string{"общая часть"},
			Fields: map[string][]string{
				"Node": {"имя узла"},
			},
		},
		"github.com/azorg/cterm/pkg/yconf.comSub": {
			Doc: []string{"секция"},
			Fields: map[string][]string{
				"Listen": {"адрес прослушивания"},
				"Port":   {"порт прослушивания"},
			},
		},
	}
}

// comConfValue - заполненная конфигурация для тестов.
func comConfValue() *comConf {
	return &comConf{
		User:  "user",
		Empty: "",
		Sub:   comSub{Listen: "127.0.0.1", Port: 80},
		List:  []string{"a"},
		Subs:  []comSub{{Listen: "x", Port: 1}},
	}
}

// readText читает файл или падает.
func readText(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

// containsLines проверяет, что в тексте есть все строки.
func containsLines(t *testing.T, text string, lines ...string) {
	t.Helper()
	for _, line := range lines {
		if !strings.Contains(text, line) {
			t.Fatalf("text does not contain %q:\n%s", line, text)
		}
	}
}

// TestWriteCommentedYAML - создание файла: комментарии из DocComments
// попадают в YAML, включая вложенные секции и inline-поля; JSON - без
// комментариев.
func TestWriteCommentedYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	conf := comConfValue()
	if err := WriteCommented(conf, path, comDocs()); err != nil {
		t.Fatalf("WriteCommented: %v", err)
	}
	text := readText(t, path)
	containsLines(t, text,
		"# Файл конфигурации узла",
		"# логин пользователя\nuser: user",
		"# имя узла\nnode: \"\"",
		"# вложенная секция\nsub:",
		"# адрес прослушивания",
		"# список адресов\nlist:",
		"# список секций\nsubs:",
	)
	if strings.Contains(text, "# Ключ") {
		t.Fatalf("unexpected comment:\n%s", text)
	}
	// Ключи, которых нет в тексте (omitempty, "-"), комментариев не
	// получают - их просто нет.
	for _, key := range []string{"empty:", "skip:"} {
		if strings.Contains(text, key) {
			t.Fatalf("unexpected key %q in:\n%s", key, text)
		}
	}
	// Документация типа - у вложенной секции; пользовательский текст
	// остальных типов не нужен.
	if !strings.Contains(text, "# секция") {
		t.Logf("note: type doc for sequence elements is not printed: "+
			"\n%s", text)
	}

	// JSON: комментариев нет, docs игнорируются.
	jpath := filepath.Join(dir, "conf.json")
	if err := WriteCommented(conf, jpath, comDocs()); err != nil {
		t.Fatalf("WriteCommented(JSON): %v", err)
	}
	if jtext := readText(t, jpath); strings.Contains(jtext, "#") {
		t.Fatalf("JSON must have no comments:\n%s", jtext)
	}
}

// TestWriteCommentedNoDocs - без документации вывод совпадает с Write.
func TestWriteCommentedNoDocs(t *testing.T) {
	dir := t.TempDir()
	plain := filepath.Join(dir, "plain.yaml")
	if err := Write(comConfValue(), plain); err != nil {
		t.Fatal(err)
	}
	empty := filepath.Join(dir, "empty.yaml")
	if err := WriteCommented(comConfValue(), empty, DocComments{}); err != nil {
		t.Fatal(err)
	}
	if a, b := readText(t, plain), readText(t, empty); a != b {
		t.Fatalf("empty docs changed output:\n%s\n---\n%s", a, b)
	}
}

// TestWriteCommentedUnknownType - документация «не про эту
// конфигурацию» не ломает запись: комментариев нет, ошибки нет.
func TestWriteCommentedUnknownType(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	docs := DocComments{"other.Type": {Doc: []string{"чужой"}}}
	if err := WriteCommented(comConfValue(), path, docs); err != nil {
		t.Fatalf("WriteCommented: %v", err)
	}
	if text := readText(t, path); strings.Contains(text, "чужой") {
		t.Fatalf("unexpected comment for unknown type:\n%s", text)
	}
}

// TestMigrateCommented - миграция существующего файла: новые ключи
// приходят с комментариями, комментарий пользователя сохраняется,
// повторная миграция ничего не меняет (идемпотентность).
func TestMigrateCommented(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	// Существующий файл: пользовательский комментарий и только один
	// ключ верхнего уровня.
	if err := os.WriteFile(path, []byte(
		"# мой комментарий к user\nuser: old\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := MigrateCommented(comConfValue(), path, false,
		comDocs()); err != nil {
		t.Fatalf("MigrateCommented: %v", err)
	}
	text := readText(t, path)
	containsLines(t, text,
		"# мой комментарий к user\nuser: old",
		"# вложенная секция\nsub:",
		"# адрес прослушивания",
	)
	if !strings.Contains(text, "user: old") {
		t.Fatalf("user value was overwritten:\n%s", text)
	}
	// Непустые списки Migrate не добавляет (правило пакета): их
	// отсутствие - выбор пользователя, а не незаданное значение.
	for _, key := range []string{"list:", "subs:"} {
		if strings.Contains(text, key) {
			t.Fatalf("Migrate must not add non-empty sequence %q:\n%s",
				key, text)
		}
	}
	// Идемпотентность: второй прогон не добавляет ничего.
	if err := MigrateCommented(comConfValue(), path, false,
		comDocs()); err != nil {
		t.Fatalf("MigrateCommented (second): %v", err)
	}
	if again := readText(t, path); again != text {
		t.Fatalf("second migrate changed the file:\n%s\n---\n%s",
			text, again)
	}
}

// TestMigrateCommentedCreatesFile - файла нет: создаётся целиком,
// со всеми комментариями (путь Write).
func TestMigrateCommentedCreatesFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	if err := MigrateCommented(comConfValue(), path, false,
		comDocs()); err != nil {
		t.Fatalf("MigrateCommented: %v", err)
	}
	containsLines(t, readText(t, path), "# логин пользователя")
}

// TestRewriteCommented - приведение существующего файла к
// конфигурации: комментарий пользователя сохраняется, новые ключи
// приходят с комментариями.
func TestRewriteCommented(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	if err := os.WriteFile(path, []byte(
		"# мой комментарий\nuser: old\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := RewriteCommented(comConfValue(), path, false,
		comDocs()); err != nil {
		t.Fatalf("RewriteCommented: %v", err)
	}
	text := readText(t, path)
	containsLines(t, text,
		"# мой комментарий\nuser: user",
		"# вложенная секция\nsub:",
	)
}

// TestNoComments - NoComments() выключает добавление комментариев:
// новый файл чистый, новые ключи при Migrate/Rewrite приходят без
// пояснений, а комментарии пользователя остаются.
func TestNoComments(t *testing.T) {
	dir := t.TempDir()

	// Новый файл: ни одного комментария, вывод как у Write.
	ncPath := filepath.Join(dir, "no.yaml")
	if err := WriteCommented(comConfValue(), ncPath,
		NoComments()); err != nil {
		t.Fatalf("WriteCommented(NoComments): %v", err)
	}
	text := readText(t, ncPath)
	if strings.Contains(text, "#") {
		t.Fatalf("NoComments must not add comments:\n%s", text)
	}
	plainPath := filepath.Join(dir, "plain.yaml")
	if err := Write(comConfValue(), plainPath); err != nil {
		t.Fatal(err)
	}
	if plain := readText(t, plainPath); plain != text {
		t.Fatalf("NoComments differs from Write:\n%s\n---\n%s",
			plain, text)
	}

	// Migrate: комментарий пользователя сохранён, новые ключи - без
	// комментариев.
	migPath := filepath.Join(dir, "migrate.yaml")
	if err := os.WriteFile(migPath, []byte(
		"# мой комментарий\nuser: old\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := MigrateCommented(comConfValue(), migPath, false,
		NoComments()); err != nil {
		t.Fatalf("MigrateCommented(NoComments): %v", err)
	}
	migrated := readText(t, migPath)
	containsLines(t, migrated, "# мой комментарий\nuser: old",
		"sub:")
	for _, unwanted := range []string{
		"# вложенная секция", "# адрес прослушивания",
		"# логин пользователя"} {
		if strings.Contains(migrated, unwanted) {
			t.Fatalf("Migrate added %q:\n%s", unwanted, migrated)
		}
	}

	// Rewrite: то же самое для приведения файла к конфигурации.
	rwPath := filepath.Join(dir, "rewrite.yaml")
	if err := os.WriteFile(rwPath, []byte(
		"# мой комментарий\nuser: old\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := RewriteCommented(comConfValue(), rwPath, false,
		NoComments()); err != nil {
		t.Fatalf("RewriteCommented(NoComments): %v", err)
	}
	rewritten := readText(t, rwPath)
	containsLines(t, rewritten, "# мой комментарий\nuser: user",
		"sub:")
	if strings.Contains(rewritten, "# вложенная секция") {
		t.Fatalf("Rewrite added comments:\n%s", rewritten)
	}

	// Preview: предпросмотр тоже без комментариев (иначе --dry-run
	// показывал бы то, чего Migrate не пишет).
	out, _, _, err := PreviewMigrateCommented(
		comConfValue(), filepath.Join(dir, "absent.yaml"),
		NoComments())
	if err != nil {
		t.Fatalf("PreviewMigrateCommented(NoComments): %v", err)
	}
	if bytes.Contains(out, []byte("#")) {
		t.Fatalf("preview has comments:\n%s", out)
	}

	// Пустой набор - именно nil-безопасное значение: len == 0.
	if n := len(NoComments()); n != 0 {
		t.Fatalf("len(NoComments()) = %d, want 0", n)
	}
}

// TestPreviewMigrateCommented - предпросмотр совпадает с миграцией.
func TestPreviewMigrateCommented(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	if err := os.WriteFile(path, []byte("user: old\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	preview, changed, missing, err := PreviewMigrateCommented(
		comConfValue(), path, comDocs())
	if err != nil {
		t.Fatalf("PreviewMigrateCommented: %v", err)
	}
	if changed == 0 || missing {
		t.Fatalf("changed = %d, missing = %v", changed, missing)
	}
	if err := MigrateCommented(comConfValue(), path, false,
		comDocs()); err != nil {
		t.Fatal(err)
	}
	if got := readText(t, path); got != string(preview) {
		t.Fatalf("preview differs from migrate:\n%s\n---\n%s",
			preview, got)
	}
	// Файла нет: preview отдаёт полную конфигурацию с комментариями.
	missingPath := filepath.Join(dir, "new.yaml")
	out, _, missing, err := PreviewMigrateCommented(
		comConfValue(), missingPath, comDocs())
	if err != nil || !missing {
		t.Fatalf("preview(missing): %v, missing = %v", err, missing)
	}
	if !bytes.Contains(out, []byte("# логин пользователя")) {
		t.Fatalf("preview(missing) has no comments:\n%s", out)
	}
}

// TestDecoratedYAMLIsStable - комментарии с абзацами (пустая строка)
// переживают повторный разбор/миграцию: файл после Migrate, который
// получился из декорированных defaults, повторно не меняется.
func TestDecoratedYAMLIsStable(t *testing.T) {
	docs := DocComments{
		"github.com/azorg/cterm/pkg/yconf.comConf": {Fields: map[string][]string{
			"User": {"первый абзац", "", "второй абзац"},
		}},
	}
	data, err := marshalYAML(comConfValue(), docs)
	if err != nil {
		t.Fatalf("marshalYAML: %v", err)
	}
	if !bytes.Contains(data, []byte("первый абзац")) {
		t.Fatalf("no comment:\n%s", data)
	}
	var doc struct {
		User string `yaml:"user"`
	}
	if err = decodeYAML(data, &doc); err != nil {
		t.Fatalf("decorated YAML is not readable: %v", err)
	}
	// Второй проход: миграция в пустой файл даёт тот же текст.
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	if err = os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	before := readText(t, path)
	if err = MigrateCommented(comConfValue(), path, false, docs); err != nil {
		t.Fatalf("MigrateCommented: %v", err)
	}
	if after := readText(t, path); after != before {
		t.Fatalf("comments with paragraph break are unstable:\n%s\n---\n%s",
			before, after)
	}
}

// comMapConf - конфигурация со отображениями, массивами и
// неэкспортированным полем (крайние ветви обхода).
type comMapConf struct {
	// Map - отображение секций
	Map map[string]comSub `json:"map" yaml:"map"`
	// Nums - список чисел
	Nums []int `json:"nums" yaml:"nums"`
	// Arr - массив секций
	Arr [1]comSub `json:"arr" yaml:"arr"`

	unexported string //nolint:unused // неэкспортированное поле
}

// TestTypeKey - ключ типа для DocComments.
func TestTypeKey(t *testing.T) {
	if got := typeKey(reflect.TypeOf(comConf{})); got !=
		"github.com/azorg/cterm/pkg/yconf.comConf" {
		t.Fatalf("typeKey = %q", got)
	}
	if got := typeKey(reflect.TypeOf(0)); got != "int" {
		t.Fatalf("typeKey(int) = %q", got)
	}
	if got := typeKey(nil); got != "" {
		t.Fatalf("typeKey(nil) = %q", got)
	}
}

// TestStructTypeElemType - снятие указателей и тип элемента.
func TestStructTypeElemType(t *testing.T) {
	sub := reflect.TypeOf(comSub{})
	ptr := reflect.TypeOf(&comSub{})
	c := &comConf{}
	if structType(reflect.TypeOf(&c).Elem()) !=
		reflect.TypeOf(comConf{}) {
		t.Fatal("structType(**comConf) != comConf")
	}
	if structType(ptr) != sub {
		t.Fatal("structType(*comSub) != comSub")
	}
	if structType(reflect.TypeOf(0)) != nil || structType(nil) != nil {
		t.Fatal("structType of non-struct must be nil")
	}
	cases := map[string]reflect.Type{
		"slice": reflect.TypeOf([]comSub{}),
		"ptr":   reflect.TypeOf(&[]comSub{}),
		"array": reflect.TypeOf([2]comSub{}),
		"map":   reflect.TypeOf(map[string]comSub{}),
	}
	for name, typ := range cases {
		if got := elemType(typ); got != sub {
			t.Fatalf("elemType(%s) = %v, want comSub", name, got)
		}
	}
	if elemType(reflect.TypeOf(0)) != nil || elemType(nil) != nil {
		t.Fatal("elemType of scalar must be nil")
	}
}

// TestFieldDoc - комментарий поля: своё, иначе типа значения.
func TestFieldDoc(t *testing.T) {
	docs := DocComments{
		"github.com/azorg/cterm/pkg/yconf.comConf": {Fields: map[string][]string{
			"User": {"логин"},
		}},
		"github.com/azorg/cterm/pkg/yconf.comSub": {Doc: []string{"секция"}},
	}
	fields := structFields(reflect.TypeOf(comConf{}))
	if got := fieldDoc(docs, fields["user"]); len(got) != 1 ||
		got[0] != "логин" {
		t.Fatalf("fieldDoc(user) = %v", got)
	}
	if got := fieldDoc(docs, fields["sub"]); len(got) != 1 ||
		got[0] != "секция" {
		t.Fatalf("fieldDoc(sub) = %v", got)
	}
	if got := fieldDoc(docs, fields["list"]); got != nil {
		t.Fatalf("fieldDoc(list) = %v", got)
	}
	// Тип без документации - nil.
	if got := fieldDoc(DocComments{}, fields["user"]); got != nil {
		t.Fatalf("fieldDoc without docs = %v", got)
	}
}

// TestStructFieldsCache - повторный запрос отдаёт ту же карту, а
// неэкспортированные поля в неё не попадают.
func TestStructFieldsCache(t *testing.T) {
	typ := reflect.TypeOf(comMapConf{})
	first := structFields(typ)
	second := structFields(typ)
	if len(first) == 0 || reflect.ValueOf(first).Pointer() !=
		reflect.ValueOf(second).Pointer() {
		t.Fatalf("structFields is not cached: %v vs %v", first,
			second)
	}
	if _, ok := first["unexported"]; ok {
		t.Fatal("unexported field is exported to YAML")
	}
	if _, ok := first["map"]; !ok {
		t.Fatalf("fields = %v", first)
	}
	if structFields(reflect.TypeOf(0)) != nil {
		t.Fatal("structFields(non-struct) != nil")
	}
}

// TestDecorateCollections - комментарии в отображениях, массивах и
// списках скаляров; незнакомые ключи не ломают запись.
func TestDecorateCollections(t *testing.T) {
	docs := DocComments{
		"github.com/azorg/cterm/pkg/yconf.comMapConf": {
			Doc: []string{"конфигурация"},
			Fields: map[string][]string{
				"Map":  {"отображение"},
				"Nums": {"числа"},
				"Arr":  {"массив"},
			},
		},
		"github.com/azorg/cterm/pkg/yconf.comSub": {
			Doc: []string{"секция"},
			Fields: map[string][]string{
				"Listen": {"адрес"},
			},
		},
	}
	data, err := marshalYAML(&comMapConf{
		Map:  map[string]comSub{"k": {Listen: "l", Port: 1}},
		Nums: []int{1},
		Arr:  [1]comSub{{Listen: "a", Port: 2}},
	}, docs)
	if err != nil {
		t.Fatalf("marshalYAML: %v", err)
	}
	containsLines(t, string(data),
		"# конфигурация", "# отображение", "# числа", "# массив",
		"# адрес")

	// Ключ, которого нет в структуре: подсказки нет, но запись
	// проходит.
	out, err := decorateYAML([]byte("user: x\nextra: 1\n"), comConf{},
		comDocs())
	if err != nil {
		t.Fatalf("decorateYAML(extra key): %v", err)
	}
	containsLines(t, string(out), "# логин пользователя", "extra: 1")

	// Битый YAML - ошибка, а не паника.
	if _, err = decorateYAML([]byte("{bad"), comConf{}, comDocs()); err == nil {
		t.Fatal("decorateYAML(bad YAML) succeeded")
	}
}

// TestShowYAMLCommented - вывод на stdout: комментарии есть.
func TestShowYAMLCommented(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	saved := os.Stdout
	os.Stdout = w
	done := make(chan string, 1)
	go func() {
		data, _ := io.ReadAll(r)
		done <- string(data)
	}()
	serr := ShowYAMLCommented(comConfValue(), comDocs())
	os.Stdout = saved
	_ = w.Close()
	out := <-done
	if serr != nil {
		t.Fatalf("ShowYAMLCommented: %v", serr)
	}
	containsLines(t, out, "# логин пользователя")
}

// comUntagged - структура с полем без тегов: ключ YAML - имя поля в
// нижнем регистре (как у goccy/go-yaml).
type comUntagged struct {
	// UserName - имя пользователя
	UserName string
}

// TestDecorateUntagged - поле без yaml/json-тега: комментарий
// привязывается к ключу, который сгенерировал маршалер.
func TestDecorateUntagged(t *testing.T) {
	docs := DocComments{"github.com/azorg/cterm/pkg/yconf.comUntagged": {
		Fields: map[string][]string{"UserName": {"имя пользователя"}},
	}}
	data, err := marshalYAML(&comUntagged{UserName: "u"}, docs)
	if err != nil {
		t.Fatalf("marshalYAML: %v", err)
	}
	containsLines(t, string(data), "# имя пользователя\nusername: u")

	// Комментарий не ставится, если ключа в тексте нет.
	data, err = marshalYAML(&comUntagged{}, DocComments{
		"github.com/azorg/cterm/pkg/yconf.comUntagged": {Fields: map[string][]string{
			"Other": {"чужой"}}},
	})
	if err != nil {
		t.Fatalf("marshalYAML: %v", err)
	}
	if strings.Contains(string(data), "чужой") {
		t.Fatalf("unexpected comment:\n%s", data)
	}

	// Пустой документ (крайняя ветвь обхода) - не паника.
	decorateNode(&yamlv3.Node{Kind: yamlv3.DocumentNode},
		reflect.TypeOf(comConf{}), comDocs())
}

// TestPreviewMigrateCommentedJSON - preview JSON-конфигурации: значения
// сохранены, комментариев нет (в JSON их не бывает).
func TestPreviewMigrateCommentedJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.json")
	if err := os.WriteFile(path, []byte(`{"user":"old"}`),
		0o600); err != nil {
		t.Fatal(err)
	}
	out, changed, missing, err := PreviewMigrateCommented(
		comConfValue(), path, comDocs())
	if err != nil {
		t.Fatalf("PreviewMigrateCommented(JSON): %v", err)
	}
	if changed == 0 || missing {
		t.Fatalf("changed = %d, missing = %v", changed, missing)
	}
	if bytes.Contains(out, []byte("#")) {
		t.Fatalf("JSON preview has comments:\n%s", out)
	}
	// Пустой файл: полная конфигурация с комментариями.
	empty := filepath.Join(dir, "empty.yaml")
	if err := os.WriteFile(empty, []byte("\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out, _, missing, err = PreviewMigrateCommented(comConfValue(), empty,
		comDocs())
	if err != nil || !missing {
		t.Fatalf("preview(empty): %v, missing = %v", err, missing)
	}
	if !bytes.Contains(out, []byte("# логин пользователя")) {
		t.Fatalf("empty preview has no comments:\n%s", out)
	}
}

// TestMarshalYAMLCommented - текст конфигурации в память: с
// комментариями из DocComments и без них (docs=nil - обычный
// маршалинг, байт-в-байт).
func TestMarshalYAMLCommented(t *testing.T) {
	out, err := MarshalYAMLCommented(comConfValue(), comDocs())
	if err != nil {
		t.Fatalf("MarshalYAMLCommented: %v", err)
	}
	containsLines(t, string(out), "# логин пользователя")
	plain, err := MarshalYAMLCommented(comConfValue(), nil)
	if err != nil {
		t.Fatalf("MarshalYAMLCommented(nil): %v", err)
	}
	if strings.Contains(string(plain), "#") {
		t.Fatalf("no docs - no comments:\n%s", plain)
	}
	if err = Write(comConfValue(), filepath.Join(t.TempDir(),
		"plain.yaml")); err != nil {
		t.Fatal(err)
	}
}

// TestCommentsOnlyFile - файл, в котором только комментарии
// пользователя (нет ни одного ключа): Migrate/Rewrite добавляют
// конфигурацию, СОХРАНЯЯ комментарии, а не падают с "parse YAML: EOF"
// (найдено при синхронизации с legacy-project, 2026.11.19).
func TestCommentsOnlyFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	header := "# Мой конфиг\n# (пока только план)\n\n# секция ниже\n"
	if err := os.WriteFile(path, []byte(header), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := MigrateCommented(comConfValue(), path, false,
		comDocs()); err != nil {
		t.Fatalf("MigrateCommented(comments-only): %v", err)
	}
	text := readText(t, path)
	containsLines(t, text, "# Мой конфиг", "# (пока только план)",
		"# секция ниже", "user: user", "# логин пользователя")
	// Порядок сохранён: шапка пользователя выше добавленных ключей.
	if strings.Index(text, "# Мой конфиг") > strings.Index(text, "user:") {
		t.Fatalf("user header moved below keys:\n%s", text)
	}
	// Повторный прогон ничего не меняет.
	if err := MigrateCommented(comConfValue(), path, false,
		comDocs()); err != nil {
		t.Fatalf("MigrateCommented(second): %v", err)
	}
	if again := readText(t, path); again != text {
		t.Fatalf("second migrate changed the file:\n%s\n---\n%s",
			text, again)
	}

	// Rewrite - то же самое.
	rpath := filepath.Join(dir, "rewrite.yaml")
	if err := os.WriteFile(rpath, []byte(header), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := RewriteCommented(comConfValue(), rpath, false,
		comDocs()); err != nil {
		t.Fatalf("RewriteCommented(comments-only): %v", err)
	}
	rtext := readText(t, rpath)
	containsLines(t, rtext, "# Мой конфиг", "user: user",
		"# логин пользователя")

	// PreviewMigrateCommented на таком файле совпадает с Migrate.
	ppath := filepath.Join(dir, "preview.yaml")
	if err := os.WriteFile(ppath, []byte(header), 0o600); err != nil {
		t.Fatal(err)
	}
	out, changed, missing, err := PreviewMigrateCommented(comConfValue(),
		ppath, comDocs())
	if err != nil {
		t.Fatalf("PreviewMigrateCommented(comments-only): %v", err)
	}
	if changed == 0 || missing {
		t.Fatalf("preview: changed = %d, missing = %v", changed, missing)
	}
	if !bytes.Contains(out, []byte("# Мой конфиг")) {
		t.Fatalf("preview lost user header:\n%s", out)
	}
}

// TestCommentsOnlyNoNewline - файл из одних комментариев БЕЗ перевода
// строки в конце: ключи дописываются с новой строки, разбор проходит.
func TestCommentsOnlyNoNewline(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	if err := os.WriteFile(path, []byte("# только шапка"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := MigrateCommented(comConfValue(), path, false,
		comDocs()); err != nil {
		t.Fatalf("MigrateCommented: %v", err)
	}
	text := readText(t, path)
	containsLines(t, text, "# только шапка", "# логин пользователя",
		"user: user")
	if strings.Index(text, "# только шапка") > strings.Index(text,
		"user:") {
		t.Fatalf("user comment moved below keys:\n%s", text)
	}
	// Данные читаются как конфигурация.
	var conf struct {
		User string `yaml:"user"`
	}
	if err := decodeYAML([]byte(text), &conf); err != nil {
		t.Fatalf("merged comments-only config is not readable: %v", err)
	}
	if conf.User != "user" {
		t.Fatalf("user = %q", conf.User)
	}
}

// EOF: "comments_test.go"
