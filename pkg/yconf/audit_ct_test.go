// File: "audit_ct_test.go"

package yconf

import "testing"

// Test_AllowSymlinkWrite проверяет fail-closed для симлинков под root
// (аудит AUD-CT-02).
func Test_AllowSymlinkWrite(t *testing.T) {
	if allowSymlinkWrite(0) {
		t.Fatal("root must not write config through symlink")
	}
	if !allowSymlinkWrite(1000) {
		t.Fatal("non-root symlink write should be allowed")
	}
}
