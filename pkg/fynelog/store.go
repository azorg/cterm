// File: "store.go"

package fynelog

import "sync"

// DEFAULT_CAPACITY - размер кольцевого буфера записей по умолчанию.
const DEFAULT_CAPACITY = 10000

// Store - кольцевой буфер записей: память ограничена, старые записи
// вытесняются новыми. Потокобезопасен.
type Store struct {
	mu sync.RWMutex

	buf  []Entry // кольцевой буфер
	next int     // индекс следующей записи
	len  int     // число записей (0..cap(buf))
}

// NewStore создаёт буфер на capacity записей. capacity <= 0 - умолчание
// DEFAULT_CAPACITY.
func NewStore(capacity int) *Store {
	if capacity <= 0 {
		capacity = DEFAULT_CAPACITY
	}
	return &Store{buf: make([]Entry, capacity)}
}

// Capacity возвращает ёмкость буфера.
func (s *Store) Capacity() int { return len(s.buf) }

// Len возвращает число записей в буфере.
func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.len
}

// Append добавляет записи; возвращает число вытесненных старых записей.
func (s *Store) Append(entries ...Entry) (dropped int) {
	if len(entries) == 0 {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, e := range entries {
		if s.len == len(s.buf) {
			dropped++
		} else {
			s.len++
		}
		s.buf[s.next] = e
		s.next = (s.next + 1) % len(s.buf)
	}
	return dropped
}

// Snapshot возвращает копию записей в порядке добавления (старые первыми).
func (s *Store) Snapshot() []Entry {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]Entry, s.len)
	start := (s.next - s.len + len(s.buf)) % len(s.buf)
	for i := 0; i < s.len; i++ {
		out[i] = s.buf[(start+i)%len(s.buf)]
	}
	return out
}

// Clear очищает буфер.
func (s *Store) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.buf {
		s.buf[i] = Entry{}
	}
	s.next = 0
	s.len = 0
}

// EOF: "store.go"
