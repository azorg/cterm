// File: "require.go"

// Package require - локальная замена github.com/stretchr/testify/require
// (набор функций) поверх github.com/azorg/cterm/pkg/testify/assert: при неудаче
// останавливает тест (FailNow).
package require

import (
	"testing"

	"github.com/azorg/cterm/pkg/testify/assert"
)

// NoError требует отсутствия ошибки.
func NoError(t *testing.T, err error, args ...any) bool {
	t.Helper()
	if !assert.NoError(t, err, args...) {
		t.FailNow()
	}
	return true
}

// Error требует наличия ошибки.
func Error(t *testing.T, err error, args ...any) bool {
	t.Helper()
	if !assert.Error(t, err, args...) {
		t.FailNow()
	}
	return true
}

// ErrorIs требует errors.Is(err, target).
func ErrorIs(t *testing.T, err, target error, args ...any) bool {
	t.Helper()
	if !assert.ErrorIs(t, err, target, args...) {
		t.FailNow()
	}
	return true
}

// EqualError требует совпадения текста ошибки.
func EqualError(t *testing.T, theError error, errString string, args ...any) bool {
	t.Helper()
	if !assert.EqualError(t, theError, errString, args...) {
		t.FailNow()
	}
	return true
}

// Equal требует глубокого равенства.
func Equal(t *testing.T, expected, actual any, args ...any) bool {
	t.Helper()
	if !assert.Equal(t, expected, actual, args...) {
		t.FailNow()
	}
	return true
}

// NotEqual требует неравенства.
func NotEqual(t *testing.T, expected, actual any, args ...any) bool {
	t.Helper()
	if !assert.NotEqual(t, expected, actual, args...) {
		t.FailNow()
	}
	return true
}

// EqualValues требует равенства с приведением типов.
func EqualValues(t *testing.T, expected, actual any, args ...any) bool {
	t.Helper()
	if !assert.EqualValues(t, expected, actual, args...) {
		t.FailNow()
	}
	return true
}

// True требует истинности значения.
func True(t *testing.T, value bool, args ...any) bool {
	t.Helper()
	if !assert.True(t, value, args...) {
		t.FailNow()
	}
	return true
}

// False требует ложного значения.
func False(t *testing.T, value bool, args ...any) bool {
	t.Helper()
	if !assert.False(t, value, args...) {
		t.FailNow()
	}
	return true
}

// Nil требует nil-значения.
func Nil(t *testing.T, object any, args ...any) bool {
	t.Helper()
	if !assert.Nil(t, object, args...) {
		t.FailNow()
	}
	return true
}

// NotNil требует не-nil значения.
func NotNil(t *testing.T, object any, args ...any) bool {
	t.Helper()
	if !assert.NotNil(t, object, args...) {
		t.FailNow()
	}
	return true
}

// Contains требует наличия элемента в списке/строке.
func Contains(t *testing.T, list, element any, args ...any) bool {
	t.Helper()
	if !assert.Contains(t, list, element, args...) {
		t.FailNow()
	}
	return true
}

// NotContains требует отсутствия элемента в списке/строке.
func NotContains(t *testing.T, list, element any, args ...any) bool {
	t.Helper()
	if !assert.NotContains(t, list, element, args...) {
		t.FailNow()
	}
	return true
}

// Len требует заданной длины.
func Len(t *testing.T, object any, length int, args ...any) bool {
	t.Helper()
	if !assert.Len(t, object, length, args...) {
		t.FailNow()
	}
	return true
}

// EOF: "require.go"
