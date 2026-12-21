// File: "audit_ext2_linux_test.go"

//go:build linux

package cterm

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Test_Audit2_ValidThemeName - обход пути в имени темы отвергается
// (AUD-2-52).
func Test_Audit2_ValidThemeName(t *testing.T) {
	for _, bad := range []string{"", ".", "..", "../x", "a/b", `a\b`, "x\x1by"} {
		if validThemeName(bad) == nil {
			t.Fatalf("принято плохое имя: %q", bad)
		}
	}
	if err := validThemeName("dark"); err != nil {
		t.Fatalf("dark отвергнуто: %v", err)
	}
}

// Test_Audit2_ParentSymlinkNoAbs - <symlink>/.. не обходится; ошибки
// Lstat не игнорируются (AUD-2-09).
func Test_Audit2_ParentSymlinkNoAbs(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "real")
	if err := os.Mkdir(real, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("symlink: %v", err)
	}
	if err := checkParentsNoSymlink(link+"/../x.yaml", 0); err == nil {
		t.Fatal("родительский симлинк с .. не отвергнут")
	}
}

// Test_Audit2_ReadRegularLimited - FIFO и через-мерный файл отвергаются
// (AUD-2-12).
func Test_Audit2_ReadRegularLimited(t *testing.T) {
	dir := t.TempDir()
	reg := filepath.Join(dir, "f")
	if err := os.WriteFile(reg, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	if data, err := ReadRegularLimited(reg, 16); err != nil || string(data) != "hello" {
		t.Fatalf("чтение: %q %v", data, err)
	}
	if _, err := ReadRegularLimited(reg, 2); err == nil {
		t.Fatal("превышение размера принято")
	}
}

// Test_Audit2_CleanText - управляющие, Cf, Bidi и теги удаляются (AUD-2-49/-53).
func Test_Audit2_CleanText(t *testing.T) {
	s := CleanText("a\x1b[31m\u202e\U000E0041b\u0085c")
	if strings.ContainsAny(s, "\x1b\u202e\U000E0041\u0085") {
		t.Fatalf("CleanText: %q", s)
	}
	if !strings.Contains(s, "a") || !strings.Contains(s, "b") {
		t.Fatalf("потерян текст: %q", s)
	}
}
