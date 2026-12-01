// File: "find_test.go"

// TERM-02: поиск по истории и экрану (Find).
package vt

import (
	"strings"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_VT_Find - вперёд/назад, регистр, история+экран, повторы.
func Test_VT_Find(t *testing.T) {
	term, err := New(40, 4)
	require.NoError(t, err)
	term.SetScrollback(100)
	for i := 0; i < 20; i++ {
		_, err = term.Write([]byte("line " + itoa(i) + " ERROR here\r\n"))
		require.NoError(t, err)
	}
	hist := term.ScrollbackLen()
	require.True(t, hist > 5, "история заполнена")

	// Первое вхождение - с начала истории.
	res, ok := term.Find("error", -1, 0, false)
	require.True(t, ok)
	require.Equal(t, 0, res.Line)
	// "line 0 ERROR here": "line " (5) + "0" (1) + пробел (1) = 7.
	require.Equal(t, 7, res.Col)
	require.Equal(t, 5, res.Len)

	// Поиск с этой строки вперёд находит следующее.
	next, ok := term.Find("error", res.Line, res.Col+1, false)
	require.True(t, ok)
	require.True(t, next.Line > res.Line)

	// Назад от последней строки.
	back, ok := term.Find("ERROR", hist+3, 0, true)
	require.True(t, ok)
	require.True(t, back.Line <= hist+3)

	// Регистр не важен.
	low, ok := term.Find("Line", 0, 0, false)
	require.True(t, ok)
	require.Equal(t, 0, low.Line)

	// Отсутствующий текст.
	_, ok = term.Find("nope-nope", 0, 0, false)
	require.False(t, ok)
	// Пустой запрос.
	_, ok = term.Find("", 0, 0, false)
	require.False(t, ok)
}

// Test_VT_FindInScreen - поиск в видимом экране (не только истории).
func Test_VT_FindInScreen(t *testing.T) {
	term, err := New(30, 3)
	require.NoError(t, err)
	_, err = term.Write([]byte("alpha\r\nbeta\r\ngamma"))
	require.NoError(t, err)
	hist := term.ScrollbackLen()
	res, ok := term.Find("gamma", -1, 0, false)
	require.True(t, ok)
	require.Equal(t, hist+2, res.Line, "строка экрана = histLen + y")
	require.Equal(t, 0, res.Col)
	require.Equal(t, 5, res.Len)
}

// Test_VT_FindUnicode - совпадение с юникодом считает символы, а не байты.
func Test_VT_FindUnicode(t *testing.T) {
	term, err := New(40, 2)
	require.NoError(t, err)
	_, err = term.Write([]byte("привет мир\r\n"))
	require.NoError(t, err)
	res, ok := term.Find("мир", -1, 0, false)
	require.True(t, ok)
	require.Equal(t, 7, res.Col, "колонка в символах экрана")
	require.Equal(t, 3, res.Len)
}

// Test_VT_FindLong - поиск по длинной истории не деградирует по
// результату (находит первое и последнее вхождение).
func Test_VT_FindLong(t *testing.T) {
	term, err := New(40, 4)
	require.NoError(t, err)
	term.SetScrollback(500)
	var sb strings.Builder
	for i := 0; i < 200; i++ {
		sb.WriteString("row ")
		sb.WriteString(itoa(i))
		if i%50 == 0 {
			sb.WriteString(" marker")
		}
		sb.WriteString("\r\n")
	}
	_, err = term.Write([]byte(sb.String()))
	require.NoError(t, err)
	count := 0
	line := 0
	for {
		res, ok := term.Find("marker", line, 0, false)
		if !ok {
			break
		}
		count++
		line = res.Line + 1
	}
	require.True(t, count >= 4, "найдены все вхождения: %d", count)
}

// itoa - десятичное число (без импорта strconv в тесте).
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [8]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

// EOF: "find_test.go"
