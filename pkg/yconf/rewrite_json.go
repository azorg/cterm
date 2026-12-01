// File: "rewrite_json.go"

package yconf

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// rewriteJSON применяет значения cfg к существующему JSON: значения
// ключей заменяются, отсутствующие добавляются, неизвестные ключи
// остаются. Комментариев в JSON нет.
func rewriteJSON(cfg any, data []byte) ([]byte, int, error) {
	defData, err := json.Marshal(cfg)
	if err != nil {
		return nil, 0, fmt.Errorf("rewrite: marshal config: %w", err)
	}
	var cur, def map[string]json.RawMessage
	if err = json.Unmarshal(data, &cur); err != nil {
		return nil, 0, fmt.Errorf("parse JSON: %w", err)
	}
	if cur == nil {
		return nil, 0, errJSONRootNotObject
	}
	if err = json.Unmarshal(defData, &def); err != nil {
		return nil, 0, fmt.Errorf("rewrite: config: %w", err)
	}
	changed := applyJSONMaps(cur, def)
	if changed == 0 {
		return data, 0, nil
	}
	out, err := json.MarshalIndent(cur, "", "  ")
	if err != nil {
		return nil, 0, fmt.Errorf("marshal JSON: %w", err)
	}
	return append(out, '\n'), changed, nil
}

// applyJSONMaps заменяет/добавляет значения def в dst (рекурсивно по
// объектам), сохраняя неизвестные ключи.
func applyJSONMaps(dst, def map[string]json.RawMessage) int {
	changed := 0
	for key, defVal := range def {
		curVal, ok := dst[key]
		if !ok {
			dst[key] = defVal
			changed++
			continue
		}
		if sameJSON(curVal, defVal) {
			continue
		}
		curObj, curOK := jsonObject(curVal)
		defObj, defOK := jsonObject(defVal)
		if curOK && defOK {
			n := applyJSONMaps(curObj, defObj)
			if n > 0 {
				data, err := json.Marshal(curObj)
				if err != nil {
					continue
				}
				dst[key] = data
				changed += n
			}
			continue
		}
		dst[key] = defVal
		changed++
	}
	return changed
}

// sameJSON сравнивает JSON-значения без учёта пробелов.
func sameJSON(a, b json.RawMessage) bool {
	var ab, bb bytes.Buffer
	if err := json.Compact(&ab, a); err != nil {
		return false
	}
	if err := json.Compact(&bb, b); err != nil {
		return false
	}
	return ab.String() == bb.String()
}

// EOF: "rewrite_json.go"
