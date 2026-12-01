// File: "flagoptional_test.go"

package flagoptional

import (
	"flag"
	"testing"
)

// parse регистрирует флаг и разбирает args через Parse.
func parse(t *testing.T, args ...string) *Flag {
	t.Helper()
	f := new(Flag)
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	fs.Var(f, "genconf", "generate config [=FILE]")
	if err := Parse(fs, args); err != nil {
		t.Fatalf("Parse(%v): %v", args, err)
	}
	return f
}

func Test_Flag_Default(t *testing.T) {
	var f Flag
	if f.Enabled() {
		t.Fatal("zero flag is enabled")
	}
	if got := f.Value(); got != "" {
		t.Fatalf("Value = %q, want empty", got)
	}
	if got := f.String(); got != "" {
		t.Fatalf("String = %q, want empty", got)
	}
}

func Test_Flag_Forms(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		enabled bool
		value   string
	}{
		{"bare", []string{"--genconf"}, true, ""},
		{"true", []string{"--genconf=true"}, true, "true"},
		{"false", []string{"--genconf=false"}, true, "false"},
		{"value", []string{"--genconf=/tmp/out.yaml"}, true,
			"/tmp/out.yaml"},
		{"spaces", []string{"--genconf=some file.json"}, true,
			"some file.json"},
		{"empty", []string{"--genconf="}, true, ""},
		{"single dash", []string{"-genconf=x"}, true, "x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := parse(t, tt.args...)
			if f.Enabled() != tt.enabled {
				t.Fatalf("Enabled = %v, want %v", f.Enabled(), tt.enabled)
			}
			if got := f.Value(); got != tt.value {
				t.Fatalf("Value = %q, want %q", got, tt.value)
			}
			if got := f.String(); got != tt.value {
				t.Fatalf("String = %q, want %q", got, tt.value)
			}
		})
	}
}

func Test_Flag_LiteralTrueAndFalse(t *testing.T) {
	for _, value := range []string{"true", "false"} {
		f := parse(t, "--genconf="+value)
		if !f.Enabled() {
			t.Fatalf("--genconf=%s is not enabled", value)
		}
		if got := f.Value(); got != value {
			t.Fatalf("Value = %q, want %q", got, value)
		}
	}
}

func Test_Flag_LastWins(t *testing.T) {
	f := parse(t, "--genconf=first", "--genconf=false", "--genconf=last")
	if !f.Enabled() {
		t.Fatal("flag is disabled")
	}
	if got := f.Value(); got != "last" {
		t.Fatalf("Value = %q, want %q", got, "last")
	}
}

func Test_Flag_UnsetDoesNotConsumeNextArg(t *testing.T) {
	f := parse(t, "--genconf", "file.yaml")
	if !f.Enabled() {
		t.Fatal("flag is not enabled")
	}
	if got := f.Value(); got != "" {
		t.Fatalf("Value = %q, want empty", got)
	}
}

func Test_Normalize_BareForm(t *testing.T) {
	f := new(Flag)
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	fs.Var(f, "genconf", "generate config [=FILE]")

	got := Normalize(fs, []string{"--genconf", "-genconf=x", "arg"})
	want := []string{"--genconf=", "-genconf=x", "arg"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("args[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func Test_Normalize_Terminator(t *testing.T) {
	f := new(Flag)
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	fs.Var(f, "genconf", "generate config [=FILE]")

	got := Normalize(fs, []string{"--", "--genconf"})
	if got[1] != "--genconf" {
		t.Fatalf("argument after -- was changed: %q", got[1])
	}
}

func Test_Normalize_PositionalStop(t *testing.T) {
	f := new(Flag)
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	fs.Var(f, "genconf", "generate config [=FILE]")

	got := Normalize(fs, []string{"file", "--genconf"})
	if got[1] != "--genconf" {
		t.Fatalf("argument after positional was changed: %q", got[1])
	}
}

func Test_Normalize_AfterValueFlag(t *testing.T) {
	f := new(Flag)
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	fs.Var(f, "genconf", "generate config [=FILE]")
	fs.String("config", "", "config file")

	got := Normalize(fs, []string{"--config", "cfg.yaml", "--genconf"})
	if got[2] != "--genconf=" {
		t.Fatalf("Flag after value flag was not changed: %q", got[2])
	}
}

func Test_Normalize_OtherFlagsUntouched(t *testing.T) {
	f := new(Flag)
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	fs.Var(f, "genconf", "generate config [=FILE]")
	fs.Bool("force", false, "force")

	got := Normalize(fs, []string{"--force", "--genconf"})
	if got[0] != "--force" {
		t.Fatalf("non-Flag argument was changed: %q", got[0])
	}
	if got[1] != "--genconf=" {
		t.Fatalf("Flag argument was not changed: %q", got[1])
	}
}

func Test_Flag_Nil(t *testing.T) {
	var f *Flag
	if f.Enabled() {
		t.Fatal("nil flag is enabled")
	}
	if got := f.Value(); got != "" {
		t.Fatalf("Value = %q, want empty", got)
	}
	if got := f.String(); got != "" {
		t.Fatalf("String = %q, want empty", got)
	}
}

// EOF: "flagoptional_test.go"
