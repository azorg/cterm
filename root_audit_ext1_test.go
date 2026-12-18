// File: "root_audit_ext1_test.go"

package cterm

import (
	"os"
	"strings"
	"testing"
)

// Test_Audit_ScriptsHardening - статические регрессы по сценариям аудита
// AUD-1 (секреты/пути/подмена/CI).
func Test_Audit_ScriptsHardening(t *testing.T) {
	read := func(p string) string {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("%s: %v", p, err)
		}
		return string(b)
	}
	checks := []struct {
		file, bad string
	}{
		{"aurora/scripts/debian-chroot", "DEB_SU_PASS:-1234"},
		{"aurora/rpm/aurora-rpm.sh", "StrictHostKeyChecking=no"},
		{"aurora/rpm/aurora-rpm.sh", "sshpass"},
	}
	for _, c := range checks {
		if strings.Contains(read(c.file), c.bad) {
			t.Fatalf("%s содержит небезопасный фрагмент %q", c.file, c.bad)
		}
	}
	if strings.Contains(read("scripts/install-desktop-icon.sh"), "chown \"$owner\" \"$target\" 2>/dev/null || true") &&
		!strings.Contains(read("scripts/install-desktop-icon.sh"), "runuser") {
		t.Fatal("install-desktop-icon не сбрасывает права до записи")
	}
	if !strings.Contains(read("scripts/cterm-prepare.sh"), "sha256sum -c") {
		t.Fatal("cterm-prepare не проверяет sha256")
	}
	if !strings.Contains(read("scripts/sast-gate.sh"), "SAST_REQUIRE") {
		t.Fatal("sast-gate не требует сканеры в CI")
	}
	if !strings.Contains(read(".gitignore"), "tools/ctermidx/ctermidx") {
		t.Fatal(".gitignore не игнорирует tools/ctermidx/ctermidx")
	}
	if !strings.Contains(read("aurora/patches/patch_glfw34.py"), "touchFocus = NULL") {
		t.Fatal("патч GLFW не сбрасывает touchFocus")
	}
	if !strings.Contains(read("scripts/cterm-prepare.sh"), "mktemp -d") {
		t.Fatal("cterm-prepare не использует mktemp -d")
	}
}
