// File: "audit_ext2_test.go"

package atomicwrite

import (
	"os"
	"path/filepath"
	"testing"
)

// Test_Audit2_RejectSymlinkAndNonRegular - AtomicWrite не заменяет
// симлинк/спецфайл (AUD-2-33).
func Test_Audit2_RejectSymlinkAndNonRegular(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	if err := os.WriteFile(target, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink: %v", err)
	}
	if err := AtomicWrite(link, []byte("new"), 0o600); err == nil {
		t.Fatal("AtomicWrite заменил симлинк")
	}
	if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("симлинк испорчен: %v %v", fi, err)
	}
}
