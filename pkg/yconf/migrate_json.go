// File: "migrate_json.go"

package yconf

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"
)

// Миграция JSON-конфигурации.
//
// В отличие от YAML здесь нет комментариев и стиля, поэтому не нужен
// текст: значения сохраняются как json.RawMessage (числа - дословно,
// строки/объекты/массивы - как в файле), а недостающие ключи
// добавляются из cfg. Единственное форматирующее изменение - отступ
// и порядок ключей (алфавитный: в JSON порядок не семантичен).

// migrateJSON добавляет недостающие ключи из cfg в существующий
// JSON; заданные значения и неизвестные ключи сохраняются.
func migrateJSON(cfg any, data []byte) ([]byte, int, error) {
	defData, err := json.Marshal(cfg)
	if err != nil {
		return nil, 0, fmt.Errorf("migrate: marshal defaults: %w", err)
	}
	var cur map[string]json.RawMessage
	if err = json.Unmarshal(data, &cur); err != nil {
		return nil, 0, fmt.Errorf("parse JSON: %w", err)
	}
	if cur == nil {
		return nil, 0, errJSONRootNotObject
	}
	var def map[string]json.RawMessage
	if err = json.Unmarshal(defData, &def); err != nil {
		return nil, 0, fmt.Errorf("migrate: defaults: %w", err)
	}

	added, skipped := mergeJSONMaps(cur, def)
	if len(skipped) > 0 {
		sort.Strings(skipped)
		slog.Debug("migrate config file: non-empty lists are kept "+
			"as is", "skipped", skipped)
	}
	if added == 0 {
		return data, 0, nil
	}
	out, err := json.MarshalIndent(cur, "", "  ")
	if err != nil {
		return nil, 0, fmt.Errorf("marshal JSON: %w", err)
	}
	return append(out, '\n'), added, nil
}

// mergeJSONMaps рекурсивно добавляет отсутствующие ключи def в dst.
// Возвращает число добавленных ключей и пути пропущенных непустых
// массивов (их отсутствие - осознанный выбор пользователя).
func mergeJSONMaps(dst, def map[string]json.RawMessage) (
	int, []string) {

	added := 0
	var skipped []string
	for key, defVal := range def {
		curVal, ok := dst[key]
		if !ok {
			if isJSONArray(defVal) && !isEmptyJSONArray(defVal) {
				skipped = append(skipped, key)
				continue
			}
			dst[key] = defVal
			added++
			continue
		}
		// Оба значения - объекты: дополняем вложенную секцию.
		curObj, curOK := jsonObject(curVal)
		defObj, defOK := jsonObject(defVal)
		if !curOK || !defOK {
			// Тип в файле другой (скаляр/массив вместо секции) -
			// это выбор пользователя, не трогаем.
			continue
		}
		n, sk := mergeJSONMaps(curObj, defObj)
		if n > 0 {
			data, err := json.Marshal(curObj)
			if err != nil {
				continue
			}
			dst[key] = data
			added += n
		}
		for _, s := range sk {
			skipped = append(skipped, key+"."+s)
		}
	}
	return added, skipped
}

// jsonObject разбирает значение-объект в map.
func jsonObject(raw json.RawMessage) (map[string]json.RawMessage, bool) {
	if !isJSONObject(raw) {
		return nil, false
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil || m == nil {
		return nil, false
	}
	return m, true
}

// isJSONObject - значение начинается с '{'.
func isJSONObject(raw json.RawMessage) bool {
	t := bytes.TrimSpace(raw)
	return len(t) > 0 && t[0] == '{'
}

// isJSONArray - значение начинается с '['.
func isJSONArray(raw json.RawMessage) bool {
	t := bytes.TrimSpace(raw)
	return len(t) > 0 && t[0] == '['
}

// isEmptyJSONArray - массив без элементов.
func isEmptyJSONArray(raw json.RawMessage) bool {
	var a []json.RawMessage
	if err := json.Unmarshal(raw, &a); err != nil {
		return false
	}
	return len(a) == 0
}

// EOF: "migrate_json.go"
