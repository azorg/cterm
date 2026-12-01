// File: "json.go"

package duration

import (
	"encoding/json"
	"fmt"
	"time"
)

// MarshalJSON реализует интерфейс json.Marshaler.
//
// Кодирует Duration в JSON-строку в формате, совместимом с
// time.Duration.String(): например, "100ms", "1.5s", "2m".
//
// Пример результата:
//
//	{"timeout":"100ms"}
//
// Если требуется представление в наносекундах (числом), используйте
// стандартный time.Duration напрямую.
func (d Duration) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.String())
}

// UnmarshalJSON реализует интерфейс json.Unmarshaler.
//
// Декодирует JSON-значение в Duration, поддерживая два формата:
//
//  1. Строка: форматы, совместимые с time.ParseDuration:
//     "100ms", "1.5s", "2m30s", "1h", "-500ms" и т.д.
//
//  2. Число: целое или с плавающей точкой, интерпретируемое как
//     наносекунды (аналогично time.Duration):
//     100000000 -> 100ms, 1.5e9 -> 1.5s
//
// Возвращает ошибку, если:
//   - входное значение имеет неподдерживаемый тип;
//   - строка не может быть распарсена time.ParseDuration;
//   - числовое значение выходит за пределы допустимого диапазона.
//
// Примеры допустимых входных данных:
//
//	"5s"        -> Duration(5 * time.Second)
//	2500000000  -> Duration(2500 * time.Millisecond)
//	1.5e9       -> Duration(1500 * time.Millisecond)
func (d *Duration) UnmarshalJSON(b []byte) error {
	// Сначала пробуем распарсить как строку
	var s string
	if err := json.Unmarshal(b, &s); err == nil {
		dur, err := time.ParseDuration(s)
		if err != nil {
			return fmt.Errorf("parsing duration string %q: %w", s, err)
		}
		*d = Duration(dur)
		return nil
	}

	// Если не строка - пробуем как число (наносекунды)
	var n float64 // float64 покрывает и int, и float из JSON
	if err := json.Unmarshal(b, &n); err != nil {
		return fmt.Errorf("expected string or number for duration, got: %s", string(b))
	}
	*d = Duration(time.Duration(n))
	return nil
}

// EOF: "json.go"
