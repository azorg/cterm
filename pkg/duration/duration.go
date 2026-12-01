// File: "duration.go"

package duration

import "time"

// Duration — тип-обёртка над time.Duration, реализующая интерфейсы
// сериализации для JSON и YAML.
//
// Позволяет представлять временные интервалы в человекочитаемом строковом
// формате (например, "5s", "2m30s") при экспорте в конфигурационные файлы,
// сохраняя при этом полную совместимость с методами и операциями
// стандартного time.Duration.
//
// Для преобразования к time.Duration используйте метод TD() или явное
// приведение типа: time.Duration(d).
type Duration time.Duration

// TD возвращает значение Duration как стандартный time.Duration.
//
// Метод удобен для передачи значения в функции, ожидающие time.Duration,
// или для выполнения арифметических операций над длительностями:
//
//	d := duration.Duration(5 * time.Second)
//	timeout := d.TD() * 2 // 10 секунд как time.Duration
func (d Duration) TD() time.Duration {
	return time.Duration(d)
}

// TD преобразует значение time.Duration в тип Duration.
//
// Функция-конструктор для удобного создания значений Duration без
// явного приведения типа:
//
//	cfg := Config{
//	    Timeout: duration.TD(30 * time.Second),
//	}
//
// Эквивалентно: Duration(30 * time.Second).
func TD(d time.Duration) Duration {
	return Duration(d)
}

// EOF: "duration.go"
