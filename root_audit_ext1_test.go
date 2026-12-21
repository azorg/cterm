// File: "root_audit_ext1_test.go"

package cterm

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Test_Audit_InstallDesktopIconBehavior - поведенческий регресс
// install-desktop-icon.sh: ярлык создаётся с закавыченным Exec=, --remove
// удаляет его (аудит AUD-2-02/-21/-22/-57).
func Test_Audit_InstallDesktopIconBehavior(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh недоступен")
	}
	dir := t.TempDir()
	home := filepath.Join(dir, "home")
	desk := filepath.Join(home, "Desktop")
	if err := os.MkdirAll(desk, 0o700); err != nil {
		t.Fatal(err)
	}
	entry := filepath.Join("deploy", "cterm-linux.desktop")
	cmd := exec.Command("sh", "scripts/install-desktop-icon.sh",
		entry, "/usr/bin", desk, "", "", "")
	cmd.Env = append(os.Environ(), "HOME="+home, "SUDO_USER=")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("install: %v: %s", err, out)
	}
	target := filepath.Join(desk, "cterm.desktop")
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("ярлык не создан: %v", err)
	}
	if !strings.Contains(string(data), `Exec="/usr/bin/cterm"`) {
		t.Fatalf("Exec= не закавычен: %s", data)
	}
	cmd = exec.Command("sh", "scripts/install-desktop-icon.sh", "--remove",
		"", "", desk, "", "", "")
	cmd.Env = append(os.Environ(), "HOME="+home, "SUDO_USER=")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("remove: %v: %s", err, out)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatalf("ярлык не удалён: %v", err)
	}
}

// Test_Audit_SastGateFailClosed - при SAST_REQUIRE=1 и отсутствии
// сканеров гейт обязан завершиться ошибкой (аудит AUD-2-19/-20/-45).
func Test_Audit_SastGateFailClosed(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git недоступен")
	}
	bin := t.TempDir()
	for _, name := range []string{"git", "grep", "xargs", "awk", "cut",
		"date", "head", "tr", "wc", "cat", "mktemp", "rm", "mkdir", "tail",
		"dirname", "sort", "sed", "find", "basename"} {
		p, err := exec.LookPath(name)
		if err != nil {
			continue
		}
		_ = os.Symlink(p, filepath.Join(bin, name))
	}
	cmd := exec.Command("/bin/bash", "scripts/sast-gate.sh")
	cmd.Env = append(os.Environ(), "PATH="+bin, "SAST_REQUIRE=1")
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("гейт должен падать без сканеров: %s", out)
	}
	if !strings.Contains(string(out), "FAIL") {
		t.Fatalf("нет сообщения FAIL: %s", out)
	}
}

// Test_Audit_GlfwPatchHunks - все hunk-заголовки glfw-aurora.patch
// соответствуют фактическому числу строк (регресс AUD-2-17).
func Test_Audit_GlfwPatchHunks(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("aurora", "patches",
		"glfw-aurora.patch"))
	if err != nil {
		t.Skipf("нет патча: %v", err)
	}
	lines := strings.Split(string(data), "\n")
	for i := 0; i < len(lines); i++ {
		if !strings.HasPrefix(lines[i], "@@ -") {
			continue
		}
		oldN, newN := 0, 0
		parts := strings.Fields(lines[i])
		if len(parts) < 3 {
			t.Fatalf("битый заголовок hunk: %q", lines[i])
		}
		if err := parseHunkRange(parts[1], &oldN); err != nil {
			t.Fatalf("hunk %d: %v", i+1, err)
		}
		if err := parseHunkRange(parts[2], &newN); err != nil {
			t.Fatalf("hunk %d: %v", i+1, err)
		}
		co, cn := 0, 0
		j := i + 1
		for j < len(lines) && !strings.HasPrefix(lines[j], "@@ ") &&
			!strings.HasPrefix(lines[j], "--- ") &&
			!strings.HasPrefix(lines[j], "+++ ") &&
			!strings.HasPrefix(lines[j], "diff ") {
			l := lines[j]
			if strings.HasPrefix(l, `\`) {
				j++
				continue
			}
			if strings.HasPrefix(l, " ") {
				co++
				cn++
			} else if strings.HasPrefix(l, "-") {
				co++
			} else if strings.HasPrefix(l, "+") {
				cn++
			}
			j++
		}
		if co != oldN || cn != newN {
			t.Fatalf("hunk %d (%s): старых %d/%d, новых %d/%d",
				i+1, lines[i], co, oldN, cn, newN)
		}
		i = j - 1
	}
}

func parseHunkRange(s string, n *int) error {
	if i := strings.IndexByte(s, ','); i >= 0 {
		s = s[i+1:]
	} else {
		*n = 1
		return nil
	}
	v := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return os.ErrInvalid
		}
		v = v*10 + int(r-'0')
	}
	*n = v
	return nil
}

// Test_Audit_AuroraContract - контрактный тест скриптов Aurora проходит
// без планшета (SSH-инъекции/remdir/trap, аудит AUD-2-01/-18/-25).
func Test_Audit_AuroraContract(t *testing.T) {
	cmd := exec.Command("bash", "aurora/rpm/aurora-rpm_test.sh")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("aurora-rpm_test: %v: %s", err, out)
	}
}
