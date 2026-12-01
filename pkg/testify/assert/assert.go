// File: "assert.go"

// Package assert - локальная замена github.com/stretchr/testify/assert
// (набор функций, используемых в тестах проекта) на стандартном testing.
package assert

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// msgAndArgs форматирует сообщение как testify: первый аргумент - строка-
// формат (при наличии остальных аргументов) либо текст.
func msgAndArgs(args []any) string {
	if len(args) == 0 {
		return ""
	}
	if f, ok := args[0].(string); ok {
		if len(args) == 1 {
			return f
		}
		return fmt.Sprintf(f, args[1:]...)
	}
	return fmt.Sprint(args...)
}

// fail фиксирует ошибку и возвращает ok.
func fail(t *testing.T, ok bool, args ...any) bool {
	t.Helper()
	if !ok {
		if m := msgAndArgs(args); m != "" {
			t.Errorf("%s", m)
		} else {
			t.Errorf("assertion failed")
		}
	}
	return ok
}

// Equal проверяет глубокое равенство expected и actual.
func Equal(t *testing.T, expected, actual any, args ...any) bool {
	t.Helper()
	return fail(t, reflect.DeepEqual(expected, actual), args...)
}

// NotEqual проверяет неравенство expected и actual.
func NotEqual(t *testing.T, expected, actual any, args ...any) bool {
	t.Helper()
	return fail(t, !reflect.DeepEqual(expected, actual), args...)
}

// EqualValues сравнивает значения с приведением типов (как testify).
func EqualValues(t *testing.T, expected, actual any, args ...any) bool {
	t.Helper()
	if reflect.DeepEqual(expected, actual) {
		return fail(t, true, args...)
	}
	et, at := reflect.TypeOf(expected), reflect.TypeOf(actual)
	if et != nil && at != nil && at.ConvertibleTo(et) {
		conv := reflect.ValueOf(actual).Convert(et).Interface()
		return fail(t, reflect.DeepEqual(expected, conv), args...)
	}
	return fail(t, false, args...)
}

// Exactly проверяет совпадение типов и глубокое равенство значений.
func Exactly(t *testing.T, expected, actual any, args ...any) bool {
	t.Helper()
	ok := reflect.TypeOf(expected) == reflect.TypeOf(actual) &&
		reflect.DeepEqual(expected, actual)
	return fail(t, ok, args...)
}

// isNil сообщает, является ли значение nil (в т.ч. nil-указатель/срез/карта).
func isNil(object any) bool {
	if object == nil {
		return true
	}
	switch v := reflect.ValueOf(object); v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface,
		reflect.Map, reflect.Pointer, reflect.Slice:
		return v.IsNil()
	}
	return false
}

// Nil проверяет, что значение nil.
func Nil(t *testing.T, object any, args ...any) bool {
	t.Helper()
	return fail(t, isNil(object), args...)
}

// NotNil проверяет, что значение не nil.
func NotNil(t *testing.T, object any, args ...any) bool {
	t.Helper()
	return fail(t, !isNil(object), args...)
}

// True проверяет, что value истинно.
func True(t *testing.T, value bool, args ...any) bool {
	t.Helper()
	return fail(t, value, args...)
}

// False проверяет, что value ложно.
func False(t *testing.T, value bool, args ...any) bool {
	t.Helper()
	return fail(t, !value, args...)
}

// NoError проверяет отсутствие ошибки.
func NoError(t *testing.T, err error, args ...any) bool {
	t.Helper()
	return fail(t, err == nil, args...)
}

// Error проверяет наличие ошибки.
func Error(t *testing.T, err error, args ...any) bool {
	t.Helper()
	return fail(t, err != nil, args...)
}

// ErrorIs проверяет errors.Is(err, target).
func ErrorIs(t *testing.T, err, target error, args ...any) bool {
	t.Helper()
	return fail(t, errors.Is(err, target), args...)
}

// EqualError проверяет совпадение текста ошибки.
func EqualError(t *testing.T, theError error, errString string, args ...any) bool {
	t.Helper()
	if theError == nil || theError.Error() != errString {
		return fail(t, false, args...)
	}
	return fail(t, true, args...)
}

// Len проверяет длину объекта (строка/срез/массив/карта/канал).
func Len(t *testing.T, object any, length int, args ...any) bool {
	t.Helper()
	ok := false
	if object != nil {
		switch v := reflect.ValueOf(object); v.Kind() {
		case reflect.Array, reflect.Chan, reflect.Map,
			reflect.Slice, reflect.String:
			ok = v.Len() == length
		}
	}
	return fail(t, ok, args...)
}

// IsType проверяет, что object имеет тип expectedType.
func IsType(t *testing.T, expectedType, object any, args ...any) bool {
	t.Helper()
	et := reflect.TypeOf(expectedType)
	if rt, ok := expectedType.(reflect.Type); ok {
		et = rt
	}
	return fail(t, et != nil && et == reflect.TypeOf(object), args...)
}

// Empty проверяет, что значение пустое.
func Empty(t *testing.T, object any, args ...any) bool {
	t.Helper()
	ok := isNil(object)
	if !ok {
		switch v := reflect.ValueOf(object); v.Kind() {
		case reflect.Array, reflect.Chan, reflect.Map,
			reflect.Slice, reflect.String:
			ok = v.Len() == 0
		default:
			ok = reflect.DeepEqual(
				object,
				reflect.Zero(v.Type()).Interface())
		}
	}
	return fail(t, ok, args...)
}

// containsElement проверяет вхождение element в list.
func containsElement(list, element any) bool {
	if s, ok := list.(string); ok {
		if e, ok := element.(string); ok {
			return strings.Contains(s, e)
		}
	}
	v := reflect.ValueOf(list)
	switch v.Kind() {
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			if reflect.DeepEqual(v.Index(i).Interface(), element) {
				return true
			}
		}
	case reflect.Map:
		for _, k := range v.MapKeys() {
			if reflect.DeepEqual(k.Interface(), element) {
				return true
			}
		}
	}
	return false
}

// Contains проверяет вхождение element в list (для строк - подстрока).
func Contains(t *testing.T, list, element any, args ...any) bool {
	t.Helper()
	return fail(t, containsElement(list, element), args...)
}

// NotContains проверяет отсутствие вхождения element в list.
func NotContains(t *testing.T, list, element any, args ...any) bool {
	t.Helper()
	return fail(t, !containsElement(list, element), args...)
}

// EOF: "assert.go"
