// File: "expandhome_test.go"

package expandhome

import (
	"testing"
)

func Test_ExpandHome(t *testing.T) {
	inputPath := "~/.config/some-dir"

	normalPath, err := ExpandHome(inputPath)
	if err != nil {
		t.Fatalf("ExpandHome(%s) error: %v", inputPath, err)
	}

	t.Logf("ExpandHome(%s): %s", inputPath, normalPath)

	// На Linux выведет: /home/user/.config/some-dir
	// На Windows выведет: C:\Users\user\.config\some-dir
}

func Test_ExpandHomeNop(t *testing.T) {
	inputPath := ".config/some-dir"

	normalPath, err := ExpandHome(inputPath)
	if err != nil {
		t.Fatalf("ExpandHome(%s) error: %v", inputPath, err)
	}

	if normalPath != inputPath {
		t.Fatalf("ExpandHome(%s) return %s", inputPath, normalPath)
	}

	t.Logf("ExpandHome(%s): %s", inputPath, normalPath)

	// Выведет .config/some-dir
}

func Test_ExpandHomeNop2(t *testing.T) {
	inputPath := "/etc/some-dir"

	normalPath, err := ExpandHome(inputPath)
	if err != nil {
		t.Fatalf("ExpandHome(%s) error: %v", inputPath, err)
	}

	if normalPath != inputPath {
		t.Fatalf("ExpandHome(%s) return %s", inputPath, normalPath)
	}

	t.Logf("ExpandHome(%s): %s", inputPath, normalPath)

	// Выведет /etc/some-dir
}

func Test_ExpandHomeWithError(t *testing.T) {
	inputPath := "~.config/some-dir"

	normalPath, err := ExpandHome(inputPath)
	if err == nil {
		t.Fatalf("ExpandHome(%s) no error (?!)", inputPath)
	}

	t.Logf("ExpandHome(%s): %q", inputPath, normalPath)

	// Вернет пустую строку
}

func Test_MustExpandHome(t *testing.T) {
	inputPath := "~/.config/some-dir"

	normalPath := MustExpandHome(inputPath)

	t.Logf("MustExpandHome(%s): %s", inputPath, normalPath)
}

func Test_MustExpandHomeWithError(t *testing.T) {
	inputPath := "~config/some-dir"

	normalPath := MustExpandHome(inputPath)

	if normalPath != inputPath {
		t.Fatalf("MustExpandHome(%s) return %s", inputPath, normalPath)
	}

	t.Logf("MustExpandHome(%s): %s", inputPath, normalPath)
}

// EOF: "expandhome_test.go"
