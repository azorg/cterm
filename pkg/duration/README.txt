package duration // import "github.com/azorg/cterm/pkg/duration"

Пакет duration предоставляет тип-обёртку над time.Duration для удобной
сериализации и десериализации в форматах JSON и YAML.

Стандартный тип time.Duration при маршалинге в JSON/YAML представляется как
целое число (наносекунды), что неудобно для чтения и редактирования человеком.
Этот пакет решает проблему, представляя длительности в человекочитаемом
строковом формате, совместимом с time.ParseDuration:

    "100ms", "1.5s", "2m30s", "1h" и т.д.

Использование:

    Объявите поля конфигурации с типом duration.Duration и тегами
    сериализации:
      type Config struct {
          Timeout duration.Duration `json:"timeout" yaml:"timeout"`
      }

    При маршалинге длительность всегда экспортируется строкой:
      {"timeout":"100ms"}

    При анмаршалинге поддерживаются два формата для максимальной
    обратной совместимости:
      1. Строка: "100ms", "1.5s", "2m30s" (рекомендуемый)
      2. Число: 100000000 (наносекунды, legacy-формат)

Совместимость:

    Пакет реализует интерфейсы:
      - encoding/json.Marshaler / Unmarshaler
      - gopkg.in/yaml.v3 и github.com/goccy/go-yaml Marshaler / Unmarshaler
      - метод String преобразует к строке
      - метод TD преобразует к time.Duration

TYPES

type Duration time.Duration
    Duration — тип-обёртка над time.Duration, реализующая интерфейсы
    сериализации для JSON и YAML.

    Позволяет представлять временные интервалы в человекочитаемом строковом
    формате (например, "5s", "2m30s") при экспорте в конфигурационные файлы,
    сохраняя при этом полную совместимость с методами и операциями стандартного
    time.Duration.

    Для преобразования к time.Duration используйте метод TD() или явное
    приведение типа: time.Duration(d).

func Parse(s string) (Duration, error)
    Parse парсит строку с задержкой. Поддерживаются форматы:
      - 1ms, 10us, 3s, 1000ns, ...
      - 1000, 1000_0000, ... [ns]

func ParseOr(s string, fallback time.Duration) Duration
    ParseOr парсит строку с задержкой, возвращая fallback при ошибке

func TD(d time.Duration) Duration
    TD преобразует значение time.Duration в тип Duration.

    Функция-конструктор для удобного создания значений Duration без явного
    приведения типа:

        cfg := Config{
            Timeout: duration.TD(30 * time.Second),
        }

    Эквивалентно: Duration(30 * time.Second).

func (d Duration) MarshalJSON() ([]byte, error)
    MarshalJSON реализует интерфейс json.Marshaler.

    Кодирует Duration в JSON-строку в формате, совместимом с
    time.Duration.String(): например, "100ms", "1.5s", "2m".

    Пример результата:

        {"timeout":"100ms"}

    Если требуется представление в наносекундах (числом), используйте
    стандартный time.Duration напрямую.

func (d Duration) MarshalYAML() (any, error)
    MarshalYAML реализует интерфейс yaml.Marshaler.

    Кодирует Duration в YAML-скаляр (строку) в формате, совместимом с
    time.Duration.String(): например, "100ms", "1.5s", "2m".

    Пример результата в YAML:

        timeout: 100ms

    Возвращаемое значение - строка, которая будет корректно сериализована
    библиотеками goccy/go-yaml и gopkg.in/yaml.v3.

func (d Duration) String() string
    String преобразует Duration к строке

func (d Duration) TD() time.Duration
    TD возвращает значение Duration как стандартный time.Duration.

    Метод удобен для передачи значения в функции, ожидающие time.Duration,
    или для выполнения арифметических операций над длительностями:

        d := duration.Duration(5 * time.Second)
        timeout := d.TD() * 2 // 10 секунд как time.Duration

func (d *Duration) UnmarshalJSON(b []byte) error
    UnmarshalJSON реализует интерфейс json.Unmarshaler.

    Декодирует JSON-значение в Duration, поддерживая два формата:

     1. Строка: форматы, совместимые с time.ParseDuration: "100ms", "1.5s",
        "2m30s", "1h", "-500ms" и т.д.

     2. Число: целое или с плавающей точкой, интерпретируемое как наносекунды
        (аналогично time.Duration): 100000000 -> 100ms, 1.5e9 -> 1.5s

    Возвращает ошибку, если:
      - входное значение имеет неподдерживаемый тип;
      - строка не может быть распарсена time.ParseDuration;
      - числовое значение выходит за пределы допустимого диапазона.

    Примеры допустимых входных данных:

        "5s"        -> Duration(5 * time.Second)
        2500000000  -> Duration(2500 * time.Millisecond)
        1.5e9       -> Duration(1500 * time.Millisecond)

func (d *Duration) UnmarshalYAML(unmarshal func(any) error) error
    UnmarshalYAML реализует интерфейс yaml.Unmarshaler.

    Декодирует YAML-значение в Duration, поддерживая два формата:
     1. Строка: форматы, совместимые с time.ParseDuration: "100ms", "1.5s",
        "2m30s", "1h", "-500ms" и т.д.
     2. Число: целое или с плавающей точкой, интерпретируемое как наносекунды:
        100000000 -> 100ms, 1.5e9 -> 1.5s

    Параметры:
      - unmarshal: функция для десериализации значения в целевой тип.

    Возвращает ошибку, если:
      - значение имеет неподдерживаемый тип;
      - строка не соответствует формату time.ParseDuration;
      - числовое значение выходит за пределы допустимого диапазона.

    Примеры допустимых входных данных в YAML:

        timeout: 5s         -> Duration(5 * time.Second)
        timeout: 2500000000 -> Duration(2500 * time.Millisecond)
        timeout: 1.5e9      -> Duration(1500 * time.Millisecond)

