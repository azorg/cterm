package require // import "github.com/azorg/cterm/pkg/testify/require"

Package require - локальная замена github.com/stretchr/testify/require
(набор функций) поверх github.com/azorg/cterm/pkg/testify/assert: при неудаче
останавливает тест (FailNow).

FUNCTIONS

func Contains(t *testing.T, list, element any, args ...any) bool
    Contains требует наличия элемента в списке/строке.

func Equal(t *testing.T, expected, actual any, args ...any) bool
    Equal требует глубокого равенства.

func EqualError(t *testing.T, theError error, errString string, args ...any) bool
    EqualError требует совпадения текста ошибки.

func EqualValues(t *testing.T, expected, actual any, args ...any) bool
    EqualValues требует равенства с приведением типов.

func Error(t *testing.T, err error, args ...any) bool
    Error требует наличия ошибки.

func ErrorIs(t *testing.T, err, target error, args ...any) bool
    ErrorIs требует errors.Is(err, target).

func False(t *testing.T, value bool, args ...any) bool
    False требует ложного значения.

func Len(t *testing.T, object any, length int, args ...any) bool
    Len требует заданной длины.

func Nil(t *testing.T, object any, args ...any) bool
    Nil требует nil-значения.

func NoError(t *testing.T, err error, args ...any) bool
    NoError требует отсутствия ошибки.

func NotContains(t *testing.T, list, element any, args ...any) bool
    NotContains требует отсутствия элемента в списке/строке.

func NotEqual(t *testing.T, expected, actual any, args ...any) bool
    NotEqual требует неравенства.

func NotNil(t *testing.T, object any, args ...any) bool
    NotNil требует не-nil значения.

func True(t *testing.T, value bool, args ...any) bool
    True требует истинности значения.

