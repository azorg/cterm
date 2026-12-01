// File: "rewrite_yaml.go"

package yconf

import (
	"fmt"

	yamlv3 "go.yaml.in/yaml/v3"
)

// rewriteYAML применяет значения из defaults к существующему
// YAML-тексту, сохраняя комментарии/порядок/неизвестные ключи.
// Возвращает новый текст и число изменённых/добавленных ключей.
func rewriteYAML(data, defaults []byte) ([]byte, int, error) {
	// Файл без данных (только комментарии) - записать конфигурацию,
	// сохранив комментарии пользователя выше ключей.
	if isEmptyYAML(data) {
		out, changed, err := appendYAMLDefaults(data, defaults)
		if err != nil {
			return nil, 0, fmt.Errorf("rewrite: %w", err)
		}
		return out, changed, nil
	}
	cur, err := parseSingleYAML(data)
	if err != nil {
		return nil, 0, err
	}
	def, err := parseSingleYAML(defaults)
	if err != nil {
		return nil, 0, fmt.Errorf("rewrite: config: %w", err)
	}
	indent := detectIndent(string(data))
	changed := applyNodes(cur, def)
	if changed == 0 {
		return data, 0, nil
	}
	out := encodeNode(cur, indent)
	if _, err = parseSingleYAML([]byte(out)); err != nil {
		return nil, 0, fmt.Errorf("rewrite: merged config: %w", err)
	}
	return []byte(out), changed, nil
}

// applyNodes заменяет значения ключей cur значениями из def;
// отсутствующие ключи добавляет; комментирует - сохраняет.
func applyNodes(cur, def *yamlv3.Node) int {
	if cur.Kind == yamlv3.DocumentNode && len(cur.Content) > 0 {
		cur = cur.Content[0]
	}
	if def.Kind == yamlv3.DocumentNode && len(def.Content) > 0 {
		def = def.Content[0]
	}
	if cur.Kind != yamlv3.MappingNode ||
		def.Kind != yamlv3.MappingNode {
		return 0
	}
	idx := make(map[string]*yamlv3.Node, len(cur.Content)/2)
	for i := 0; i+1 < len(cur.Content); i += 2 {
		idx[cur.Content[i].Value] = cur.Content[i+1]
	}
	changed := 0
	for i := 0; i+1 < len(def.Content); i += 2 {
		key, val := def.Content[i], def.Content[i+1]
		if existing, ok := idx[key.Value]; ok {
			changed += applyValue(existing, val)
			continue
		}
		// Новый ключ: значение из def, комментарий берётся из ключа
		// def (у сгенерированной конфигурации его нет).
		cur.Content = append(cur.Content, key, val)
		idx[key.Value] = val
		changed++
	}
	return changed
}

// applyValue приводит одно значение cur к def.
func applyValue(cur, def *yamlv3.Node) int {
	// Значение уже такое же - не трогаем (сохраняем форматирование и
	// комментарии, даже если отличаются кавычки/отступ).
	if sameNode(cur, def) {
		return 0
	}
	// Оба отображения - обновляем вложенные ключи, оставляя
	// комментарии на месте.
	if cur.Kind == yamlv3.MappingNode &&
		def.Kind == yamlv3.MappingNode {
		return applyNodes(cur, def)
	}
	// Оба скаляра: меняем значение, сохраняя комментарий (он на узле
	// ключа) и стиль кавычек, если тип тот же.
	if cur.Kind == yamlv3.ScalarNode &&
		def.Kind == yamlv3.ScalarNode {
		if cur.Tag != def.Tag {
			cur.Style = def.Style
		}
		cur.Value = def.Value
		cur.Tag = def.Tag
		return 1
	}
	// Смена структуры (скаляр <-> секция, список и т.п.): поддерево
	// заменяется целиком; комментарии ВНУТРИ него относились к старым
	// значениям и теряются (это документировано).
	*cur = *def
	return 1
}

// sameNode - глубокое сравнение значений (без комментариев и стиля).
func sameNode(a, b *yamlv3.Node) bool {
	if a == nil || b == nil {
		return a == b
	}
	if a.Kind != b.Kind || a.Tag != b.Tag || a.Value != b.Value ||
		len(a.Content) != len(b.Content) {
		return false
	}
	for i := range a.Content {
		if !sameNode(a.Content[i], b.Content[i]) {
			return false
		}
	}
	return true
}

// EOF: "rewrite_yaml.go"
