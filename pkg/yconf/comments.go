// File: "comments.go"

package yconf

// Комментарии в YAML-конфигурации из документации Go-структур.
//
// Зачем: конфигурация - это данные, которые человек читает и правит
// руками. Без комментариев смысл ключа приходится искать в документации
// программы. Комментарий уже написан - в doc-комментарии поля
// структуры конфигурации; остаётся перенести его в YAML.
//
// Схема (вариант «генератор», см. tools/confdocs):
//   - комментарии извлекаются из doc-комментариев Go-полей на этапе
//     генерации (tools/confdocs) и попадают в код пакета конфигурации
//     как значение DocComments;
//   - yconf добавляет их в YAML при создании файла и при миграции
//     (Migrate/Rewrite): новые ключи приходят со своими комментариями,
//     а комментарии пользователя не перезаписываются.
//
// Источник истины - doc-комментарии полей; DocComments - производное
// (перегенерируется, дрейф ловится `make confdocs-check`).
//
// Комментарии расставляются по дереву go.yaml.in/yaml/v3: комментарий
// висит на узле КЛЮЧА, то есть на том же узле, который Migrate/Rewrite
// сохраняют при обновлении файла. Поэтому механика одна и та же для
// Write и для Migrate/Rewrite, а комментарии пользователя остаются на
// своих местах.
//
// Ограничения:
//   - только YAML (в JSON комментариев нет - docs игнорируются);
//   - ключи, которых нет в тексте (omitempty с нулевым значением),
//     комментария не получают;
//   - комментарий относится к ключу: для элементов последовательности
//     (например proxy[0].listen) он печатается перед ключом элемента.

import (
	"bytes"
	"fmt"
	"reflect"
	"strings"
	"sync"

	"github.com/goccy/go-yaml"
	yamlv3 "go.yaml.in/yaml/v3"
)

// TypeDoc - документация одного Go-типа конфигурации.
type TypeDoc struct {
	// Doc - комментарий к самому типу (печатается перед секцией).
	Doc []string
	// Fields - комментарии к полям по имени Go-поля (не YAML-ключа):
	// переименование yaml/json-тега не ломает связь.
	Fields map[string][]string
}

// DocComments - комментарии из документации Go-структур конфигурации.
//
// Ключ - полное имя типа в виде "путь-пакета.Имя" (например,
// "cssh/proxy.Config"), то есть reflect.Type.PkgPath() + "." + Name().
// Значение - документация полей этого типа.
type DocComments map[string]TypeDoc

// typeKey - ключ типа в DocComments.
func typeKey(t reflect.Type) string {
	if t == nil {
		return ""
	}
	if t.PkgPath() == "" { // встроенные типы идентифицируются именем
		return t.Name()
	}
	return t.PkgPath() + "." + t.Name()
}

// fieldEntry - поле структуры в терминах YAML: ключ, Go-имя, тип и
// тип, в котором поле объявлено (для поиска документации при inline).
type fieldEntry struct {
	key   string
	name  string
	typ   reflect.Type
	owner reflect.Type
}

// fieldsCache - кэш разобранных тегов структур: reflect.Type ->
// YAML-ключ -> поле.
var fieldsCache sync.Map

// structFieldEntry разбирает тег поля в формате json/yaml.
// Возвращает YAML-ключ, признак inline и признак «поле не
// сериализуется» (тег "-").
func structFieldEntry(f reflect.StructField) (key string, inline, skip bool) {
	tag := f.Tag.Get("yaml")
	if tag == "" {
		tag = f.Tag.Get("json")
	}
	name, opts, _ := strings.Cut(tag, ",")
	switch name {
	case "-":
		return "", false, true
	case "":
		name = strings.ToLower(f.Name)
	}
	return name, strings.Contains(opts, "inline"), false
}

// structFields возвращает карту YAML-ключей структуры t (с учётом
// inline-полей). nil - t не структура.
func structFields(t reflect.Type) map[string]fieldEntry {
	if t == nil || t.Kind() != reflect.Struct {
		return nil
	}
	if v, ok := fieldsCache.Load(t); ok {
		m, _ := v.(map[string]fieldEntry)
		return m
	}
	m := make(map[string]fieldEntry, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() && !f.Anonymous {
			continue // неэкспортированные поля не сериализуются
		}
		key, inline, skip := structFieldEntry(f)
		if skip {
			continue
		}
		if inline {
			// Поля inline-структуры лежат в том же отображении.
			for _, e := range structFields(structType(f.Type)) {
				if _, exists := m[e.key]; !exists {
					m[e.key] = e
				}
			}
			continue
		}
		m[key] = fieldEntry{key: key, name: f.Name, typ: f.Type,
			owner: t}
	}
	fieldsCache.Store(t, m)
	return m
}

// structType снимает указатели и возвращает тип, если это структура.
func structType(t reflect.Type) reflect.Type {
	for t != nil && t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t == nil || t.Kind() != reflect.Struct {
		return nil
	}
	return t
}

// elemType возвращает тип элемента последовательности/отображения
// (указатели снимаются).
func elemType(t reflect.Type) reflect.Type {
	for t != nil && t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t == nil {
		return nil
	}
	switch t.Kind() {
	case reflect.Slice, reflect.Array, reflect.Map:
		return t.Elem()
	}
	return nil
}

// fieldDoc возвращает комментарий поля: свой, иначе документацию типа
// значения (тогда описание секции берётся из её типа).
func fieldDoc(docs DocComments, f fieldEntry) []string {
	if td, ok := docs[typeKey(f.owner)]; ok {
		if lines := td.Fields[f.name]; len(lines) > 0 {
			return lines
		}
	}
	if td, ok := docs[typeKey(structType(f.typ))]; ok &&
		len(td.Doc) > 0 {
		return td.Doc
	}
	return nil
}

// decorateNode расставляет комментарии в дереве YAML, двигаясь
// параллельно по типам Go-структуры t.
func decorateNode(n *yamlv3.Node, t reflect.Type, docs DocComments) {
	if n == nil {
		return
	}
	switch n.Kind {
	case yamlv3.DocumentNode:
		if len(n.Content) == 0 {
			return
		}
		root := n.Content[0]
		if td, ok := docs[typeKey(structType(t))]; ok &&
			len(td.Doc) > 0 && root.HeadComment == "" {
			root.HeadComment = strings.Join(td.Doc, "\n")
		}
		decorateNode(root, t, docs)

	case yamlv3.MappingNode:
		st := structType(t)
		if st == nil {
			// Отображение (map): его ключи - данные, а не поля
			// структуры; комментарии могут быть только у значений.
			if et := elemType(t); et != nil &&
				(t.Kind() == reflect.Map) {
				for i := 1; i < len(n.Content); i += 2 {
					decorateNode(n.Content[i], et, docs)
				}
			}
			return
		}
		fields := structFields(st)
		for i := 0; i+1 < len(n.Content); i += 2 {
			key, val := n.Content[i], n.Content[i+1]
			f, ok := fields[key.Value]
			if !ok {
				// Неизвестный (или runtime) ключ: подсказки нет,
				// но поддерево может содержать документированные
				// вложенные типы - их ключи ищутся по своему типу,
				// о котором здесь ничего не известно.
				continue
			}
			if key.HeadComment == "" {
				if lines := fieldDoc(docs, f); len(lines) > 0 {
					key.HeadComment = strings.Join(lines, "\n")
				}
			}
			decorateNode(val, f.typ, docs)
		}

	case yamlv3.SequenceNode:
		if et := elemType(t); et != nil {
			for _, c := range n.Content {
				decorateNode(c, et, docs)
			}
		}
	}
}

// decorateYAML добавляет комментарии в готовый YAML-текст.
// Пустые docs - текст возвращается как есть.
func decorateYAML(data []byte, conf any, docs DocComments) ([]byte, error) {
	if len(docs) == 0 {
		return data, nil
	}
	var doc yamlv3.Node
	dec := yamlv3.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&doc); err != nil {
		return nil, fmt.Errorf("decorate YAML: %w", err)
	}
	decorateNode(&doc, reflect.TypeOf(conf), docs)

	var b bytes.Buffer
	enc := yamlv3.NewEncoder(&b)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return nil, fmt.Errorf("decorate YAML: %w", err)
	}
	if err := enc.Close(); err != nil {
		return nil, fmt.Errorf("decorate YAML: %w", err)
	}
	return b.Bytes(), nil
}

// NoComments - пустой набор документации: комментарии ключей НЕ
// добавляются (выключатель комментариев для *Commented-функций).
//
// Нужен там, где генерация с комментариями - правило, но конкретный
// вывод должен быть чистым (например, ключ --no-comments у --genconf:
// конфигурация без пояснений - для машинной обработки и сравнения).
//
// Уже имеющиеся в файле комментарии пользователя Migrate/Rewrite
// сохраняют: выключаются только комментарии, которые пакет добавил бы
// из документации (файл - источник истины для пользовательских правок).
func NoComments() DocComments { return DocComments{} }

// MarshalYAMLCommented кодирует конфигурацию в YAML с комментариями
// ключей из DocComments (см. doc.go).
//
// Нужен там, где YAML пишется не в файл, а в свой io.Writer (например,
// шаблон конфигурации в stdout): сам текст - тот же, что у
// WriteYAMLCommented. Без docs - обычный yaml.Marshal (goccy/go-yaml).
func MarshalYAMLCommented(conf any, docs DocComments) ([]byte, error) {
	return marshalYAML(conf, docs)
}

// marshalYAML кодирует конфигурацию в YAML: с комментариями (docs)
// или без них.
//
// Без docs - ровно прежнее поведение (yaml.Marshal из goccy/go-yaml).
// С docs - маршалинг тот же, а затем комментарии расставляются по
// дереву YAML (см. decorateYAML): так не зависит от синтаксиса путей
// CommentMap и работает вложенность/последовательности.
func marshalYAML(conf any, docs DocComments) ([]byte, error) {
	data, err := yaml.Marshal(conf)
	if err != nil {
		return nil, err
	}
	if len(docs) == 0 {
		return data, nil
	}
	return decorateYAML(data, conf, docs)
}

// EOF: "comments.go"
