// File: "migrate_yaml_test.go"

package yconf

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/goccy/go-yaml"
	yamlv3 "go.yaml.in/yaml/v3"
)

// yamlMap - разобрать YAML в map для проверки значений.
func yamlMap(t *testing.T, data []byte) map[string]any {
	t.Helper()
	m := map[string]any{}
	if err := yaml.Unmarshal(data, &m); err != nil {
		t.Fatalf("unmarshal merged YAML: %v\n%s", err, data)
	}
	return m
}

// Test_MigrateYAMLKeepsCommentsAndValues: главный случай - старые
// значения, комментарии, порядок и чужие ключи сохраняются, новые
// ключи добавляются, повторный прогон ничего не меняет.
func Test_MigrateYAMLKeepsCommentsAndValues(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	old := `# конфиг (комментарий пользователя)
profile: epc            # мой профиль
port: "7502"
net:
  # режим из документации
  mode: remote
  timeout: 30
  # хвост секции net
old-unknown-key: 1
`
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(migDefaults(), path, false); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	got := string(readMig(t, path))

	// 1. Старый текст не переписан (строки на месте в том же
	// порядке), включая комментарии и кавычки.
	if !isSubsequence(old, got) {
		t.Fatalf("old lines are not preserved:\n%s", got)
	}
	for _, want := range []string{
		"# конфиг (комментарий пользователя)",
		"# мой профиль",
		"# режим из документации",
		"# хвост секции net",
		`port: "7502"`,
		"profile: epc",
		"old-unknown-key: 1",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}

	// 2. Новые ключи добавлены со значениями по умолчанию.
	m := yamlMap(t, []byte(got))
	net, _ := m["net"].(map[string]any)
	if net["mode"] != "remote" || asInt(net["timeout"]) != 30 {
		t.Fatalf("existing values changed: %v", net)
	}
	tls, _ := net["tls"].(map[string]any)
	if tls == nil || tls["enabled"] != false || tls["cert"] != "" {
		t.Fatalf("nested section not added: %v", net)
	}
	events, _ := m["events"].(map[string]any)
	if events == nil || events["msg"] != "msg" ||
		events["mention"] != "mention" {
		t.Fatalf("missing map defaults: %v", m["events"])
	}
	// 3. Непустой список не добавляется, пустой - добавляется.
	if _, ok := m["rules"]; ok {
		t.Fatalf("non-empty default list must not be added: %v",
			m["rules"])
	}
	if _, ok := m["empty"]; !ok {
		t.Fatalf("empty default list is not added")
	}
	// 4. Права файла сохранены.
	if fi, err := os.Stat(path); err != nil {
		t.Fatal(err)
	} else if fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %04o, want 0600", fi.Mode().Perm())
	}

	// 5. Идемпотентность: повторный прогон - байт-в-байт.
	if err := Migrate(migDefaults(), path, false); err != nil {
		t.Fatalf("second Migrate: %v", err)
	}
	if again := string(readMig(t, path)); again != got {
		t.Fatalf("second Migrate changed the file:\n--- first ---\n%s"+
			"\n--- second ---\n%s", got, again)
	}
}

// Test_MigrateNestedIndent: новые вложенные ключи получают отступ
// файла (2 пробела), а не жёсткие 4.
func Test_MigrateNestedIndent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	old := "net:\n  mode: remote\n"
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(migDefaults(), path, false); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	got := string(readMig(t, path))
	for _, want := range []string{
		"  timeout: 10", "  tls:", "    enabled: false",
		"    cert: \"\"",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q (indent) in:\n%s", want, got)
		}
	}
}

// Test_MigrateFlowFallback: flow-style расширить текстом нельзя -
// файл переписывается деревом, значения/комментарии сохраняются.
func Test_MigrateFlowFallback(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	old := "# комментарий\nnet: {mode: remote}\n"
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(migDefaults(), path, false); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	got := readMig(t, path)
	if !strings.Contains(string(got), "# комментарий") {
		t.Fatalf("comment lost:\n%s", got)
	}
	m := yamlMap(t, got)
	net, _ := m["net"].(map[string]any)
	if net["mode"] != "remote" {
		t.Fatalf("value changed: %v", net)
	}
	if asInt(net["timeout"]) != 10 {
		t.Fatalf("new key not added: %v", net)
	}
}

// Test_MigrateBadYAML: битые/неподдерживаемые файлы - ошибка, файл
// не меняется.
func Test_MigrateBadYAML(t *testing.T) {
	cases := map[string]string{
		"broken":    "a: [1,\n",
		"multi-doc": "a: 1\n---\nb: 2\n",
		"duplicate": "a: 1\na: 2\n",
		"not-a-map": "- 1\n- 2\n",
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "conf.yaml")
			if err := os.WriteFile(path, []byte(body),
				0o600); err != nil {
				t.Fatal(err)
			}
			err := Migrate(migDefaults(), path, false)
			if err == nil {
				t.Fatalf("Migrate: want error for %s", name)
			}
			if got := string(readMig(t, path)); got != body {
				t.Fatalf("file changed on error:\n%s", got)
			}
		})
	}
}

// Test_MigrateCRLF: файл с CRLF переписывается (иначе смешанные
// переводы строк), значения и комментарии сохраняются.
func Test_MigrateCRLF(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	old := "# комментарий\r\nnet:\r\n  mode: remote\r\n"
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(migDefaults(), path, false); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	got := string(readMig(t, path))
	if strings.Contains(got, "\r") {
		t.Fatalf("CRLF not normalized:\n%q", got)
	}
	if !strings.Contains(got, "# комментарий") {
		t.Fatalf("comment lost:\n%s", got)
	}
	m := yamlMap(t, []byte(got))
	net, _ := m["net"].(map[string]any)
	if net["mode"] != "remote" || asInt(net["timeout"]) != 10 {
		t.Fatalf("values wrong: %v", net)
	}
}

// Test_MigrateNoTrailingNewline: файл без перевода строки в конце.
func Test_MigrateNoTrailingNewline(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	old := "profile: epc"
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(migDefaults(), path, false); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	got := string(readMig(t, path))
	if !strings.HasPrefix(got, "profile: epc\n") {
		t.Fatalf("old line broken:\n%q", got)
	}
	m := yamlMap(t, []byte(got))
	if asInt(m["port"]) != 7400 {
		t.Fatalf("new key wrong: %v", m["port"])
	}
}

// Test_MigrateDuplicateNested: дубликат ключа во вложенной секции и в
// элементе списка - отказ.
func Test_MigrateDuplicateNested(t *testing.T) {
	cases := []string{
		"net:\n  mode: a\n  mode: b\n",
		"items:\n  - k: 1\n    k: 2\n",
	}
	for _, body := range cases {
		dir := t.TempDir()
		path := filepath.Join(dir, "conf.yaml")
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := Migrate(migDefaults(), path, false); err == nil {
			t.Fatalf("want error for %q", body)
		}
		if got := string(readMig(t, path)); got != body {
			t.Fatalf("file changed: %s", got)
		}
	}
}

// Test_MigrateBlockScalar: многострочное значение (блочный скаляр)
// в существующем файле - новые ключи вставляются после него.
func Test_MigrateBlockScalar(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	old := "profile: |\n  строка один\n  строка два\nnet:\n  mode: remote\n"
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(migDefaults(), path, false); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	got := string(readMig(t, path))
	if !strings.Contains(got, "  строка два\n") {
		t.Fatalf("block scalar broken:\n%s", got)
	}
	m := yamlMap(t, []byte(got))
	if m["profile"] != "строка один\nстрока два\n" {
		t.Fatalf("block scalar value changed: %q", m["profile"])
	}
	net, _ := m["net"].(map[string]any)
	if asInt(net["timeout"]) != 10 {
		t.Fatalf("new nested key not added: %v", net)
	}
}

// Test_PlanPatchesSkipped: пути неподходящих ключей попадают в skipped
// (для отчёта/логов), а не добавляются молча.
func Test_PlanPatchesSkipped(t *testing.T) {
	cur, err := parseSingleYAML([]byte("profile: epc\n"))
	if err != nil {
		t.Fatal(err)
	}
	def, err := parseSingleYAML([]byte(
		"profile: \"\"\nrules:\n  - a\n  - b\nport: 1\n"))
	if err != nil {
		t.Fatal(err)
	}
	var patches []yamlPatch
	var skipped []string
	if err := planPatches(cur, def, &patches, &skipped); err != nil {
		t.Fatalf("planPatches: %v", err)
	}
	if len(patches) != 1 {
		t.Fatalf("patches = %d, want 1", len(patches))
	}
	if len(skipped) != 1 || skipped[0] != "rules" {
		t.Fatalf("skipped = %v, want [rules]", skipped)
	}
}

// Test_PlanPatchesEmptyMapping: пустое flow-отображение расширить
// нечем - errFlowStyle (вызывающий уйдёт на перезапись).
func Test_PlanPatchesEmptyMapping(t *testing.T) {
	cur := &yamlv3.Node{Kind: yamlv3.MappingNode,
		Style: yamlv3.FlowStyle}
	def, err := parseSingleYAML([]byte("port: 1\n"))
	if err != nil {
		t.Fatal(err)
	}
	var patches []yamlPatch
	err = planPatches(cur, def, &patches, nil)
	if !errors.Is(err, errFlowStyle) {
		t.Fatalf("err = %v, want errFlowStyle", err)
	}
}

// Test_MigrateInternals: защитные ветки внутренних функций (для
// покрытия и чтобы поведение было зафиксировано тестами).
func Test_MigrateInternals(t *testing.T) {
	def, err := parseSingleYAML([]byte("port: 1\n"))
	if err != nil {
		t.Fatal(err)
	}
	// migrated: текст не парсится - false.
	if migrated("a: [", def) {
		t.Fatalf("migrated(broken) = true")
	}
	// planPatches/mergeNodes: не-отображения - ничего не делают.
	scalar := &yamlv3.Node{Kind: yamlv3.ScalarNode, Value: "x"}
	var patches []yamlPatch
	if err := planPatches(scalar, def, &patches, nil); err != nil ||
		len(patches) != 0 {
		t.Fatalf("planPatches(scalar): %v, %d", err, len(patches))
	}
	if n := mergeNodes(scalar, def); n != 0 {
		t.Fatalf("mergeNodes(scalar) = %d, want 0", n)
	}
	// insertYAML: CRLF не поддерживается (вызывающий уходит на
	// перезапись).
	if _, _, err := insertYAML("a: 1\r\n", def, def, 2); err == nil {
		t.Fatalf("insertYAML(CRLF): want error")
	}
}

// Test_MigrateProperties - главное, что должен доказывать Migrate
// (YAML): старые значения сохраняются, новые добавляются,
// комментарии не удаляются, старые строки не переписываются,
// повторный прогон ничего не меняет.
func Test_MigrateProperties(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	// Нарочно пёстрый файл: комментарии всех видов, кавычки,
	// якорь, пустое значение, блочный скаляр, список и "#" в строке.
	old := `# ЗАГОЛОВОК: конфиг (head comment)
profile: epc                  # inline: мой профиль
port: "7502"
hash-in-value: "a # not a comment"
anchor: &base
  x: 1
# ПЕРЕД СЕКЦИЕЙ net
net:
  # ПЕРЕД mode
  mode: remote
  # МЕЖДУ ключами
  timeout: 30
  tls:
    # ПЕРЕД cert
    cert: "/tmp/cert.pem"
empty-value:
block: |
  первая строка
  вторая строка
list:
  - a   # элемент списка
  # комментарий в списке
  - b
# ХВОСТОВОЙ комментарий в конце файла
`
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	conf := migDefaults()
	if err := Migrate(conf, path, false); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	got := string(readMig(t, path))

	// 1. Старые строки не переписаны (подпоследовательность) -
	// значит, значения и комментарии остались теми же.
	if !isSubsequence(old, got) {
		t.Fatalf("old lines are not preserved:\n%s", got)
	}
	// 2. Все виды комментариев на месте.
	for _, c := range []string{
		"# ЗАГОЛОВОК: конфиг (head comment)",
		"# inline: мой профиль",
		"# ПЕРЕД СЕКЦИЕЙ net",
		"# ПЕРЕД mode",
		"# МЕЖДУ ключами",
		"# ПЕРЕД cert",
		"# элемент списка",
		"# комментарий в списке",
		"# ХВОСТОВОЙ комментарий в конце файла",
	} {
		if !strings.Contains(got, c) {
			t.Fatalf("comment lost: %q\n%s", c, got)
		}
	}
	// 3. Старые значения (включая хитрые) не изменились.
	m := yamlMap(t, []byte(got))
	checks := map[string]any{
		"profile":       "epc",
		"port":          "7502",
		"hash-in-value": "a # not a comment",
		"block":         "первая строка\nвторая строка\n",
	}
	for k, want := range checks {
		if m[k] != want {
			t.Fatalf("%s = %#v, want %#v", k, m[k], want)
		}
	}
	if _, ok := m["empty-value"]; !ok || m["empty-value"] != nil {
		t.Fatalf("empty value changed: %#v", m["empty-value"])
	}
	net, _ := m["net"].(map[string]any)
	if net["mode"] != "remote" || asInt(net["timeout"]) != 30 {
		t.Fatalf("net values changed: %v", net)
	}
	tls, _ := net["tls"].(map[string]any)
	if tls["cert"] != "/tmp/cert.pem" {
		t.Fatalf("nested value changed: %v", tls)
	}
	// 4. Новые ключи добавлены со значениями по умолчанию.
	if tls["enabled"] != false || tls["cert"] == nil {
		t.Fatalf("new nested key not added: %v", tls)
	}
	events, _ := m["events"].(map[string]any)
	if events == nil || events["msg"] != "msg" {
		t.Fatalf("new section not added: %v", m["events"])
	}
	// 5. Идемпотентность.
	if err := Migrate(conf, path, false); err != nil {
		t.Fatalf("second Migrate: %v", err)
	}
	if again := string(readMig(t, path)); again != got {
		t.Fatalf("second Migrate changed the file")
	}
}

// Test_MigrateStatError: ошибка stat (нет доступа к каталогу) - ошибка.
func Test_MigrateStatError(t *testing.T) {
	requireNonRoot(t)
	dir := t.TempDir()
	sub := filepath.Join(dir, "noaccess")
	if err := os.Mkdir(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(sub, "conf.yaml")
	if err := os.WriteFile(path, []byte("profile: epc\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(sub, 0); err != nil {
		t.Fatal(err)
	}
	err := Migrate(migDefaults(), path, false)
	_ = os.Chmod(sub, 0o700)
	if err == nil {
		t.Fatalf("stat without access: want error")
	}
}

// Test_MigrateYAMLInternals2: защитные ветки (для покрытия).
func Test_MigrateYAMLInternals2(t *testing.T) {
	// migrated: план вставки невозможен (flow-style) - false.
	def, err := parseSingleYAML([]byte("net:\n  timeout: 1\n"))
	if err != nil {
		t.Fatal(err)
	}
	if migrated("net: {mode: remote}\n", def) {
		t.Fatalf("migrated(flow) = true")
	}
	// planPatches: отображение без колонки (Column == 0) - отступ 0.
	cur := &yamlv3.Node{Kind: yamlv3.MappingNode, Content: []*yamlv3.Node{
		{Kind: yamlv3.ScalarNode, Value: "profile"},
		{Kind: yamlv3.ScalarNode, Value: "epc"},
	}}
	var patches []yamlPatch
	if err := planPatches(cur, def, &patches, nil); err != nil {
		t.Fatalf("planPatches: %v", err)
	}
	if len(patches) != 1 || patches[0].indent != 0 {
		t.Fatalf("patches = %+v, want indent 0", patches)
	}
}

// Test_MigrateCommentPlacement - как Migrate обходится с двумя видами
// комментариев:
//   - на отдельной строке ПЕРЕД ключом (head) - относится к тому,
//     что ниже; должен остаться непосредственно перед своим ключом;
//   - в конце строки ключа (inline) - относится к тому, что до него;
//     строка с значением и комментарием не должна меняться;
//   - комментарий в конце секции (foot) остаётся ХВОСТОМ секции:
//     новые ключи вставляются ПЕРЕД ним.
func Test_MigrateCommentPlacement(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	old := `# HEAD: конфиг целиком
profile: epc                 # INLINE: профиль
net:
  # HEAD: режим сети
  mode: remote               # INLINE: режим
  # FOOT: конец секции net
`
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(migDefaults(), path, false); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	got := string(readMig(t, path))
	lines := strings.Split(got, "\n")

	// 1. HEAD-комментарии остались НЕПОСРЕДСТВЕННО перед своими
	// ключами (сравниваем соседние значащие строки).
	beforeKey := func(comment, key string) {
		t.Helper()
		for i, line := range lines {
			if strings.TrimSpace(line) != comment {
				continue
			}
			j := i + 1
			for j < len(lines) && strings.TrimSpace(lines[j]) == "" {
				j++
			}
			if j >= len(lines) ||
				strings.TrimSpace(lines[j]) != key {
				t.Fatalf("comment %q is no longer before %q:\n%s",
					comment, key, got)
			}
			return
		}
		t.Fatalf("comment %q lost:\n%s", comment, got)
	}
	beforeKey("# HEAD: конфиг целиком", "profile: epc                 # INLINE: профиль")
	beforeKey("# HEAD: режим сети", "mode: remote               # INLINE: режим")

	// 2. INLINE-комментарии остались на своих строках со своими
	// значениями (точное совпадение строки).
	for _, line := range []string{
		"profile: epc                 # INLINE: профиль",
		"  mode: remote               # INLINE: режим",
	} {
		if !strings.Contains(got, line) {
			t.Fatalf("inline line changed: %q\n%s", line, got)
		}
	}

	// 3. Новые ключи секции net стоят ПЕРЕД её хвостовым
	// комментарием, а сам комментарий остался последним в секции.
	foot := -1
	for i, line := range lines {
		if strings.TrimSpace(line) == "# FOOT: конец секции net" {
			foot = i
			break
		}
	}
	if foot < 0 {
		t.Fatalf("foot comment lost:\n%s", got)
	}
	for _, key := range []string{"  timeout: 10", "  tls:"} {
		idx := -1
		for i, line := range lines {
			if line == key {
				idx = i
				break
			}
		}
		if idx < 0 {
			t.Fatalf("missing new key %q:\n%s", key, got)
		}
		if idx > foot {
			t.Fatalf("new key %q is after the section tail "+
				"comment (line %d > %d):\n%s", key, idx, foot,
				got)
		}
	}
	// После хвостового комментария в секции net новых строк нет -
	// следующие строки относятся уже к другому уровню вложенности.
	for _, line := range lines[foot+1:] {
		if strings.HasPrefix(line, "  ") {
			t.Fatalf("lines after foot comment belong to net:\n%s",
				got)
		}
	}
}

// Test_MigrateCommentsInFallback - при перезаписи (flow-style) оба
// вида комментариев тоже сохраняются и остаются при своих ключах.
func Test_MigrateCommentsInFallback(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	old := `# HEAD: файл
profile: epc             # INLINE: профиль
net: {mode: remote}      # INLINE: секция net
`
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(migDefaults(), path, false); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	got := string(readMig(t, path))
	if !strings.Contains(got, "# HEAD: файл") {
		t.Fatalf("head comment lost:\n%s", got)
	}
	if !strings.Contains(got, "# INLINE: профиль") {
		t.Fatalf("inline comment of profile lost:\n%s", got)
	}
	if !strings.Contains(got, "# INLINE: секция net") {
		t.Fatalf("inline comment of net lost:\n%s", got)
	}
	m := yamlMap(t, []byte(got))
	net, _ := m["net"].(map[string]any)
	if net["mode"] != "remote" || asInt(net["timeout"]) != 10 {
		t.Fatalf("fallback lost values: %v", net)
	}
	// Head-комментарий по-прежнему перед profile.
	if !strings.Contains(got, "# HEAD: файл\nprofile: epc") {
		t.Fatalf("head comment is not before profile:\n%s", got)
	}
}

// EOF: "migrate_yaml_test.go"
