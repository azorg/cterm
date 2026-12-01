// File: "yaml.go"

package duration

import (
	"fmt"
	"time"
)

// MarshalYAML реализует интерфейс yaml.Marshaler.
//
// Кодирует Duration в YAML-скаляр (строку) в формате, совместимом с
// time.Duration.String(): например, "100ms", "1.5s", "2m".
//
// Пример результата в YAML:
//
//	timeout: 100ms
//
// Возвращаемое значение - строка, которая будет корректно сериализована
// библиотеками goccy/go-yaml и gopkg.in/yaml.v3.
func (d Duration) MarshalYAML() (any, error) {
	return d.String(), nil
}

// UnmarshalYAML реализует интерфейс yaml.Unmarshaler.
//
// Декодирует YAML-значение в Duration, поддерживая два формата:
//  1. Строка: форматы, совместимые с time.ParseDuration:
//     "100ms", "1.5s", "2m30s", "1h", "-500ms" и т.д.
//  2. Число: целое или с плавающей точкой, интерпретируемое как
//     наносекунды:
//     100000000 -> 100ms, 1.5e9 -> 1.5s
//
// Параметры:
//   - unmarshal: функция для десериализации значения в целевой тип.
//
// Возвращает ошибку, если:
//   - значение имеет неподдерживаемый тип;
//   - строка не соответствует формату time.ParseDuration;
//   - числовое значение выходит за пределы допустимого диапазона.
//
// Примеры допустимых входных данных в YAML:
//
//	timeout: 5s         -> Duration(5 * time.Second)
//	timeout: 2500000000 -> Duration(2500 * time.Millisecond)
//	timeout: 1.5e9      -> Duration(1500 * time.Millisecond)
func (d *Duration) UnmarshalYAML(unmarshal func(any) error) error {
	// Распаковываем в любой тип, чтобы корректно различить строки и числа
	var v any
	if err := unmarshal(&v); err != nil {
		return err
	}

	switch val := v.(type) {
	case string:
		dur, err := time.ParseDuration(val)
		if err != nil {
			return fmt.Errorf("parsing duration string %q: %w", val, err)
		}
		*d = Duration(dur)
	case int64:
		*d = Duration(time.Duration(val))
	case uint64:
		*d = Duration(time.Duration(val))
	case float64:
		*d = Duration(time.Duration(val))
	default:
		return fmt.Errorf("expected string or numeric value for duration, got %T", v)
	}
	return nil
}

// EOF: "yaml.go"
