package assert // import "github.com/azorg/cterm/pkg/testify/assert"

Package assert - локальная замена github.com/stretchr/testify/assert (набор
функций, используемых в тестах проекта) на стандартном testing.

FUNCTIONS

func Contains(t *testing.T, list, element any, args ...any) bool
    Contains проверяет вхождение element в list (для строк - подстрока).

func Empty(t *testing.T, object any, args ...any) bool
    Empty проверяет, что значение пустое.

func Equal(t *testing.T, expected, actual any, args ...any) bool
    Equal проверяет глубокое равенство expected и actual.

func EqualError(t *testing.T, theError error, errString string, args ...any) bool
    EqualError проверяет совпадение текста ошибки.

func EqualValues(t *testing.T, expected, actual any, args ...any) bool
    EqualValues сравнивает значения с приведением типов (как testify).

func Error(t *testing.T, err error, args ...any) bool
    Error проверяет наличие ошибки.

func ErrorIs(t *testing.T, err, target error, args ...any) bool
    ErrorIs проверяет errors.Is(err, target).

func Exactly(t *testing.T, expected, actual any, args ...any) bool
    Exactly проверяет совпадение типов и глубокое равенство значений.

func False(t *testing.T, value bool, args ...any) bool
    False проверяет, что value ложно.

func IsType(t *testing.T, expectedType, object any, args ...any) bool
    IsType проверяет, что object имеет тип expectedType.

func Len(t *testing.T, object any, length int, args ...any) bool
    Len проверяет длину объекта (строка/срез/массив/карта/канал).

func Nil(t *testing.T, object any, args ...any) bool
    Nil проверяет, что значение nil.

func NoError(t *testing.T, err error, args ...any) bool
    NoError проверяет отсутствие ошибки.

func NotContains(t *testing.T, list, element any, args ...any) bool
    NotContains проверяет отсутствие вхождения element в list.

func NotEqual(t *testing.T, expected, actual any, args ...any) bool
    NotEqual проверяет неравенство expected и actual.

func NotNil(t *testing.T, object any, args ...any) bool
    NotNil проверяет, что значение не nil.

func True(t *testing.T, value bool, args ...any) bool
    True проверяет, что value истинно.

