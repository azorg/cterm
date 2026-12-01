// File: "atomicwrite_test.go"

package atomicwrite

import (
	"os"
	"path/filepath"
	"testing"
)

func Test_AtomicWrite_NewFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "a.txt")
	if err := AtomicWrite(file, []byte("hello"), 0o600); err != nil {
		t.Fatalf("AtomicWrite: %v", err)
	}
	got, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "hello" {
		t.Fatalf("content=%q; want hello", got)
	}
	st, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0o600 {
		t.Fatalf("mode=%#o; want 0600", st.Mode().Perm())
	}
}

func Test_AtomicWrite_Overwrite(t *testing.T) {
	file := filepath.Join(t.TempDir(), "b.txt")
	if err := os.WriteFile(file, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := AtomicWrite(file, []byte("new-content"), 0o640); err != nil {
		t.Fatalf("AtomicWrite: %v", err)
	}
	got, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "new-content" {
		t.Fatalf("content=%q; want new-content", got)
	}
	if st, _ := os.Stat(file); st.Mode().Perm() != 0o640 {
		t.Fatalf("mode=%#o; want 0640", st.Mode().Perm())
	}
}

func Test_AtomicWrite_MissingDir(t *testing.T) {
	file := filepath.Join(t.TempDir(), "nope", "c.txt")
	if err := AtomicWrite(file, []byte("x"), 0o600); err == nil {
		t.Fatal("expected error for missing directory")
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatalf("target file exists unexpectedly")
	}
	// Временный файл не должен остаться.
	entries, _ := os.ReadDir(filepath.Dir(filepath.Dir(file)))
	for _, e := range entries {
		if e.Name() == filepath.Base(file) {
			t.Fatalf("leftover target %q", e.Name())
		}
	}
}

// EOF: "atomicwrite_test.go"
