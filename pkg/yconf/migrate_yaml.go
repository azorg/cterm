// File: "migrate_yaml.go"

package yconf

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"sort"
	"strings"

	yamlv3 "go.yaml.in/yaml/v3"
)

// mergeYAML сливает дефолты в существующий YAML-текст и
// возвращает новый текст и число добавленных ключей.
func mergeYAML(data, defaults []byte) ([]byte, int, error) {
	// Файл без данных (пустой или только комментарии) - дописать всё,
	// сохранив комментарии пользователя.
	if isEmptyYAML(data) {
		out, added, err := appendYAMLDefaults(data, defaults)
		if err != nil {
			return nil, 0, fmt.Errorf("migrate: %w", err)
		}
		return out, added, nil
	}
	cur, err := parseSingleYAML(data)
	if err != nil {
		return nil, 0, err
	}
	def, err := parseSingleYAML(defaults)
	if err != nil {
		return nil, 0, fmt.Errorf("migrate: defaults: %w", err)
	}
	indent := detectIndent(string(data))

	// Основной путь - хирургическая вставка (старые строки не
	// меняются). Не подошёл - полная перезапись дерева с
	// сохранением комментариев/значений.
	out, added, serr := insertYAML(string(data), cur, def, indent)
	if serr != nil || !migrated(string(out), def) {
		if serr != nil {
			slog.Warn("migrate config file: inserting keys in place "+
				"is not possible, rewriting the file",
				"reason", serr)
		} else {
			slog.Warn("migrate config file: in-place insert is " +
				"incomplete, rewriting the file")
		}
		var n int
		n = mergeNodes(cur, def)
		if n == 0 {
			return data, 0, nil
		}
		out = encodeNode(cur, indent)
		added = n
		if !migrated(string(out), def) {
			return nil, 0, errors.New(
				"migrate: merged config is incomplete")
		}
	}
	if _, err = parseSingleYAML([]byte(out)); err != nil {
		return nil, 0, fmt.Errorf("migrate: merged config: %w", err)
	}
	return []byte(out), added, nil
}

// migrated проверяет, что добавлять больше нечего.
func migrated(text string, def *yamlv3.Node) bool {
	cur, err := parseSingleYAML([]byte(text))
	if err != nil {
		return false
	}
	var patches []yamlPatch
	if err = planPatches(cur, def, &patches, nil); err != nil {
		return false
	}
	return len(patches) == 0
}

// isEmptyYAML сообщает, что в тексте нет данных: только пустые строки,
// пробелы и комментарии (или вообще ничего).
//
// Такой файл - «файла нет с комментариями»: например пользователь
// завёл конфиг с шапкой-описанием и ждёт, что при первом обновлении
// ключи появятся, а его шапка останется. Раньше такой файл давал
// ошибку разбора "parse YAML: EOF" (найдено на legacy-project, 2026.11.19).
func isEmptyYAML(data []byte) bool {
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") ||
			line == "---" || line == "..." {
			continue
		}
		return false
	}
	return true
}

// appendYAMLDefaults дописывает полный набор ключей defaults к тексту,
// в котором данных нет (см. isEmptyYAML): комментарии-заготовки
// пользователя остаются выше, ключи добавляются после них.
func appendYAMLDefaults(data, defaults []byte) ([]byte, int, error) {
	def, err := parseSingleYAML(defaults)
	if err != nil {
		return nil, 0, err
	}
	var b strings.Builder
	b.Write(data)
	if len(data) > 0 && !strings.HasSuffix(string(data), "\n") {
		b.WriteString("\n")
	}
	b.WriteString(encodeNode(def, detectIndent(string(defaults))))
	added := len(def.Content[0].Content) / 2
	if _, err = parseSingleYAML([]byte(b.String())); err != nil {
		return nil, 0, fmt.Errorf("merged config: %w", err)
	}
	return []byte(b.String()), added, nil
}

// parseSingleYAML разбирает РОВНО один YAML-документ и требует,
// чтобы корнем было отображение (конфигурация - это mapping).
func parseSingleYAML(data []byte) (*yamlv3.Node, error) {
	dec := yamlv3.NewDecoder(bytes.NewReader(data))
	var doc yamlv3.Node
	if err := dec.Decode(&doc); err != nil {
		return nil, fmt.Errorf("parse YAML: %w", err)
	}
	var extra yamlv3.Node
	switch err := dec.Decode(&extra); {
	case err == nil:
		return nil, errors.New(
			"parse YAML: multiple documents are not supported")
	case !errors.Is(err, io.EOF):
		return nil, fmt.Errorf("parse YAML: %w", err)
	}
	if doc.Kind != yamlv3.DocumentNode || len(doc.Content) == 0 ||
		doc.Content[0].Kind != yamlv3.MappingNode {
		return nil, errors.New("parse YAML: root is not a mapping")
	}
	if err := checkDuplicates(doc.Content[0]); err != nil {
		return nil, err
	}
	return &doc, nil
}

// checkDuplicates ищет повторяющиеся ключи в отображениях: YAML
// молча берёт последний, а для конфигурации это ошибка (непонятно,
// какое значение действует).
func checkDuplicates(n *yamlv3.Node) error {
	switch n.Kind {
	case yamlv3.MappingNode:
		seen := make(map[string]bool, len(n.Content)/2)
		for i := 0; i+1 < len(n.Content); i += 2 {
			k := n.Content[i].Value
			if seen[k] {
				return fmt.Errorf("parse YAML: duplicate key %q", k)
			}
			seen[k] = true
			if err := checkDuplicates(n.Content[i+1]); err != nil {
				return err
			}
		}
	case yamlv3.SequenceNode:
		for _, c := range n.Content {
			if err := checkDuplicates(c); err != nil {
				return err
			}
		}
	}
	return nil
}

// errFlowStyle - отображение записано в flow-style (в строках),
// текстовая вставка внутрь него невозможна.
var errFlowStyle = errors.New("flow-style mapping cannot be extended")

// yamlPatch - вставка блока текста перед строкой line (1-based) с
// отступом indent.
type yamlPatch struct {
	line   int
	indent int
	node   *yamlv3.Node
}

// planPatches собирает вставки отсутствующих ключей. В
// последовательности не заходим (их не расширяем), пустые списки
// считаем безопасными; flow-style, который надо расширить, -
// errFlowStyle. skipped (если не nil) пополняется путями ключей,
// которые не добавляются.
func planPatches(cur, def *yamlv3.Node, out *[]yamlPatch,
	skipped *[]string) error {

	if cur.Kind == yamlv3.DocumentNode && len(cur.Content) > 0 {
		cur = cur.Content[0]
	}
	if def.Kind == yamlv3.DocumentNode && len(def.Content) > 0 {
		def = def.Content[0]
	}
	if cur.Kind != yamlv3.MappingNode ||
		def.Kind != yamlv3.MappingNode {
		return nil
	}
	idx := make(map[string]*yamlv3.Node, len(cur.Content)/2)
	for i := 0; i+1 < len(cur.Content); i += 2 {
		idx[cur.Content[i].Value] = cur.Content[i+1]
	}
	// Отсутствующие ключи одного отображения добавляются одним
	// блоком, в порядке следования в дефолтах.
	var pairs []*yamlv3.Node
	for i := 0; i+1 < len(def.Content); i += 2 {
		key, val := def.Content[i], def.Content[i+1]
		if existing, ok := idx[key.Value]; ok {
			if existing.Kind == yamlv3.MappingNode &&
				val.Kind == yamlv3.MappingNode {
				if err := planPatches(existing, val, out,
					skipped); err != nil {
					return err
				}
			}
			continue
		}
		// Непустой список не добавляем: его отсутствие - выбор
		// пользователя, а не незаданное значение.
		if val.Kind == yamlv3.SequenceNode &&
			len(val.Content) > 0 {
			if skipped != nil {
				*skipped = append(*skipped, key.Value)
			}
			continue
		}
		pairs = append(pairs, key, val)
	}
	if len(pairs) == 0 {
		return nil
	}
	if cur.Style&yamlv3.FlowStyle != 0 {
		return errFlowStyle
	}
	if len(cur.Content) < 2 {
		return errFlowStyle
	}
	indent := cur.Content[0].Column - 1
	if indent < 0 {
		indent = 0
	}
	last := endLine(cur.Content[len(cur.Content)-1])
	*out = append(*out, yamlPatch{line: last + 1, indent: indent,
		node: &yamlv3.Node{Kind: yamlv3.MappingNode,
			Content: pairs}})
	return nil
}

// endLine - последняя строка поддерева (1-based).
func endLine(n *yamlv3.Node) int {
	last := n.Line
	if n.Kind == yamlv3.ScalarNode {
		last += strings.Count(n.Value, "\n")
	}
	for _, c := range n.Content {
		if e := endLine(c); e > last {
			last = e
		}
	}
	return last
}

// lineStarts - байтовые смещения начал строк.
func lineStarts(s string) []int {
	starts := []int{0}
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' && i+1 < len(s) {
			starts = append(starts, i+1)
		}
	}
	return starts
}

// insertYAML выполняет текстовую вставку новых ключей.
func insertYAML(text string, cur, def *yamlv3.Node,
	indent int) (string, int, error) {

	if strings.Contains(text, "\r\n") {
		return "", 0, errors.New("CRLF line endings")
	}
	var patches []yamlPatch
	if err := planPatches(cur, def, &patches, nil); err != nil {
		return "", 0, err
	}
	if len(patches) == 0 {
		return text, 0, nil
	}
	// Порядок: строки сверху вниз; при совпадении строки - более
	// глубокий отступ раньше (вложенный ключ до родительского).
	sort.SliceStable(patches, func(i, j int) bool {
		if patches[i].line != patches[j].line {
			return patches[i].line < patches[j].line
		}
		return patches[i].indent > patches[j].indent
	})
	starts := lineStarts(text)
	var b strings.Builder
	prev := 0
	added := 0
	for _, p := range patches {
		block := indentText(encodeNode(p.node, indent), p.indent)
		added += len(p.node.Content) / 2
		if p.line-1 >= len(starts) {
			// Вставка в конец файла.
			b.WriteString(text[prev:])
			prev = len(text)
			if !strings.HasSuffix(b.String(), "\n") {
				b.WriteString("\n")
			}
			b.WriteString(block)
			continue
		}
		off := starts[p.line-1]
		b.WriteString(text[prev:off])
		prev = off
		b.WriteString(block)
	}
	b.WriteString(text[prev:])
	return b.String(), added, nil
}

// indentText добавляет отступ indent к каждой строке блока.
func indentText(s string, indent int) string {
	s = strings.TrimSuffix(s, "\n")
	pad := strings.Repeat(" ", indent)
	var b strings.Builder
	for _, line := range strings.Split(s, "\n") {
		if line != "" {
			b.WriteString(pad)
			b.WriteString(line)
		}
		b.WriteString("\n")
	}
	return b.String()
}

// encodeNode печатает YAML-узел с заданным отступом.
func encodeNode(n *yamlv3.Node, indent int) string {
	var b strings.Builder
	enc := yamlv3.NewEncoder(&b)
	enc.SetIndent(indent)
	if err := enc.Encode(n); err != nil {
		return ""
	}
	_ = enc.Close()
	return b.String()
}

// mergeNodes добавляет отсутствующие ключи прямо в дерево узлов
// (резервный путь, когда вставка текстом невозможна): комментарии и
// значения сохраняются, форматирование при печати нормализуется.
func mergeNodes(cur, def *yamlv3.Node) int {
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
	added := 0
	for i := 0; i+1 < len(def.Content); i += 2 {
		key, val := def.Content[i], def.Content[i+1]
		if existing, ok := idx[key.Value]; ok {
			if existing.Kind == yamlv3.MappingNode &&
				val.Kind == yamlv3.MappingNode {
				added += mergeNodes(existing, val)
			}
			continue
		}
		if val.Kind == yamlv3.SequenceNode && len(val.Content) > 0 {
			continue
		}
		cur.Content = append(cur.Content, key, val)
		idx[key.Value] = val
		added++
	}
	return added
}

// detectIndent - отступ вложенности файла (2, 4, ...); по умолчанию 4.
func detectIndent(s string) int {
	best := 0
	for _, line := range strings.Split(s, "\n") {
		n := 0
		for n < len(line) && line[n] == ' ' {
			n++
		}
		if n == 0 || n == len(line) ||
			strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		if best == 0 || n < best {
			best = n
		}
	}
	if best == 0 {
		return 4
	}
	return best
}

// EOF: "migrate_yaml.go"
