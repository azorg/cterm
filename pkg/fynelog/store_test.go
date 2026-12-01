// File: "store_test.go"

package fynelog

import (
	"fmt"
	"sync"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_Store_Defaults - ёмкость по умолчанию и пустой снимок.
func Test_Store_Defaults(t *testing.T) {
	s := NewStore(0)
	require.Equal(t, DEFAULT_CAPACITY, s.Capacity())
	require.Equal(t, 0, s.Len())
	require.Equal(t, 0, len(s.Snapshot()))

	s = NewStore(-5)
	require.Equal(t, DEFAULT_CAPACITY, s.Capacity())
}

// Test_Store_Order - снимок отдаёт записи в порядке добавления.
func Test_Store_Order(t *testing.T) {
	s := NewStore(3)
	s.Append(Entry{Message: "a"}, Entry{Message: "b"})

	got := s.Snapshot()
	require.Equal(t, 2, len(got))
	require.Equal(t, "a", got[0].Message)
	require.Equal(t, "b", got[1].Message)
}

// Test_Store_Ring - старые записи вытесняются, счётчик dropped верен.
func Test_Store_Ring(t *testing.T) {
	s := NewStore(3)
	require.Equal(t, 0, s.Append(
		Entry{Message: "1"}, Entry{Message: "2"}, Entry{Message: "3"}))
	require.Equal(t, 2, s.Append(
		Entry{Message: "4"}, Entry{Message: "5"}))

	got := s.Snapshot()
	require.Equal(t, 3, len(got))
	require.Equal(t, "3", got[0].Message)
	require.Equal(t, "4", got[1].Message)
	require.Equal(t, "5", got[2].Message)
}

// Test_Store_Clear - очистка обнуляет буфер.
func Test_Store_Clear(t *testing.T) {
	s := NewStore(2)
	s.Append(Entry{Message: "x"})
	s.Clear()

	require.Equal(t, 0, s.Len())
	require.Equal(t, 0, len(s.Snapshot()))
}

// Test_Store_Concurrent - конкурентная запись и чтение (проверяется -race).
func Test_Store_Concurrent(t *testing.T) {
	s := NewStore(100)

	var wg sync.WaitGroup
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				s.Append(Entry{Message: fmt.Sprintf("w%d-%d", w, i)})
			}
		}(w)
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 100; i++ {
			_ = s.Snapshot()
			_ = s.Len()
		}
	}()
	wg.Wait()

	require.Equal(t, 100, s.Len())
}

// EOF: "store_test.go"
