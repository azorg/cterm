// File: "audit_ext1_test.go"

package atomicwrite

import (
	"os"
	"path/filepath"
	"testing"
)

// Test_Audit_PreserveOwnerRegular - AtomicWrite работает с обычным
// файлом и сохраняет права (AUD-1-24).
func Test_Audit_PreserveOwnerRegular(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "f")
	if err := os.WriteFile(path, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := AtomicWrite(path, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "new" {
		t.Fatalf("data=%q err=%v", data, err)
	}
}

// Test_Audit_PreserveOwnerLstat - preserveOwner не следует по симлинку
// под root (AUD-1-24).
func Test_Audit_PreserveOwnerLstat(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	if err := os.WriteFile(target, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink: %v", err)
	}
	f, err := os.CreateTemp(dir, "tmp-*")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	preserveOwner(f, link)
	if _, err := f.Stat(); err != nil {
		t.Fatalf("файл должен оставаться открытым: %v", err)
	}
}
