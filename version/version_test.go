// File: "version_test.go"

package version

import (
	"strings"
	"testing"
)

// Test_BuildInfo_Default - без линкера версия 0.0.0 и без хвостов.
func Test_BuildInfo_Default(t *testing.T) {
	oldV, oldH, oldT := Version, GitHash, BuildTime
	t.Cleanup(func() { Version, GitHash, BuildTime = oldV, oldH, oldT })

	Version, GitHash, BuildTime = DEFAULT_VERSION, "", ""
	if got := BuildInfo(); got != DEFAULT_VERSION {
		t.Errorf("BuildInfo() = %q, want %q", got, DEFAULT_VERSION)
	}
}

// Test_BuildInfo_Full - версия, hash и время сборки попадают в строку.
func Test_BuildInfo_Full(t *testing.T) {
	oldV, oldH, oldT := Version, GitHash, BuildTime
	t.Cleanup(func() { Version, GitHash, BuildTime = oldV, oldH, oldT })

	Version, GitHash, BuildTime = "1.5.0", "abc1234", "2026.12.01-16:00"
	got := BuildInfo()

	for _, want := range []string{"1.5.0", "+abc1234", "(build 2026.12.01-16:00)"} {
		if !strings.Contains(got, want) {
			t.Errorf("BuildInfo() = %q, нет %q", got, want)
		}
	}
}

// Test_BuildInfo_NoBuildTime - без времени сборки скобок нет.
func Test_BuildInfo_NoBuildTime(t *testing.T) {
	oldV, oldH, oldT := Version, GitHash, BuildTime
	t.Cleanup(func() { Version, GitHash, BuildTime = oldV, oldH, oldT })

	Version, GitHash, BuildTime = "1.5.0", "abc1234", ""
	if got := BuildInfo(); got != "1.5.0+abc1234" {
		t.Errorf("BuildInfo() = %q, want 1.5.0+abc1234", got)
	}
}

// EOF: "version_test.go"
