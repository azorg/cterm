// File: "audit_ext1_test.go"

package yconf

import (
	"os"
	"path/filepath"
	"testing"
)

// Test_Audit_ParentSymlinkRoot - под root родительский симлинк
// отвергается (AUD-1-06).
func Test_Audit_ParentSymlinkRoot(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "real")
	if err := os.Mkdir(real, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("symlink unsupported: %v", err)
	}
	old := geteuid
	geteuid = func() int { return 0 }
	t.Cleanup(func() { geteuid = old })
	if err := checkParentSymlinksAs(filepath.Join(link, "conf.yaml"), 0); err == nil {
		t.Fatal("родительский симлинк под root должен отвергаться")
	}
	if err := checkParentSymlinksAs(filepath.Join(link, "conf.yaml"), 1000); err != nil {
		t.Fatalf("не-root: %v", err)
	}
}

// Test_Audit_LockNoFollow - .lock-симлинк отвергается O_NOFOLLOW (AUD-1-06).
func Test_Audit_LockNoFollow(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "c.yaml")
	if err := os.Symlink(filepath.Join(dir, "target"), cfg+".lock"); err != nil {
		t.Skipf("symlink unsupported: %v", err)
	}
	if _, err := acquireLock(cfg + ".lock"); err == nil {
		t.Fatal("symlink .lock должен отвергаться")
	}
}
