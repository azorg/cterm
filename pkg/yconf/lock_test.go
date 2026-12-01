// File: "lock_test.go"

package yconf

// P2: межпроцессная блокировка записи конфигурации.

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// TestWithLockSerializes - вторая блокировка ждёт первую; файл
// блокировки 0600 остаётся (удалять его нельзя - гонка с flock).
func TestWithLockSerializes(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cchat.yaml")
	var mu sync.Mutex
	var order []string
	hold := make(chan struct{})
	started := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		err := WithLock(path, func() error {
			mu.Lock()
			order = append(order, "first")
			mu.Unlock()
			close(started)
			<-hold
			return nil
		})
		if err != nil {
			t.Errorf("first lock: %v", err)
		}
	}()
	<-started
	go func() {
		defer wg.Done()
		err := WithLock(path, func() error {
			mu.Lock()
			order = append(order, "second")
			mu.Unlock()
			return nil
		})
		if err != nil {
			t.Errorf("second lock: %v", err)
		}
	}()
	// Дадим второй горутине попытаться взять блокировку и отпустим.
	time.Sleep(100 * time.Millisecond)
	close(hold)
	wg.Wait()
	mu.Lock()
	defer mu.Unlock()
	if len(order) != 2 || order[0] != "first" || order[1] != "second" {
		t.Fatalf("order = %v", order)
	}
	info, err := os.Stat(path + ".lock")
	if err != nil {
		t.Fatalf("lock file: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("lock mode = %v", info.Mode().Perm())
	}
	// Ошибка внутри fn возвращается наружу.
	want := os.ErrPermission
	if err = WithLock(path, func() error { return want }); err != want {
		t.Fatalf("error inside lock = %v", err)
	}
}

// TestWithLockTimeout - чужой flock дольше LockTimeout: понятная
// ошибка, а не вечное ожидание.
func TestWithLockTimeout(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cchat.yaml")
	old := LockTimeout
	LockTimeout = 100 * time.Millisecond
	t.Cleanup(func() { LockTimeout = old })
	hold := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = WithLock(path, func() error {
			<-hold
			return nil
		})
	}()
	time.Sleep(50 * time.Millisecond)
	err := WithLock(path, func() error { return nil })
	if err == nil {
		t.Fatal("second lock did not time out")
	}
	close(hold)
	<-done
}

// EOF: "lock_test.go"
