// File: "duration_old_test.go"

package duration

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/goccy/go-yaml" // yaml
)

type Config struct {
	Timeout Duration `json:"timeout"`
}

func Test_JSON_Duration(t *testing.T) {
	t.Log("*** test JSON Duration ***")
	cfg := Config{
		Timeout: Duration(100 * time.Millisecond),
	}

	data, _ := json.Marshal(cfg)
	fmt.Println(string(data)) // {"timeout":"100ms"}

	var cfg2 Config
	json.Unmarshal(data, &cfg2)
	t.Logf("Parsed: %v\n", time.Duration(cfg2.Timeout)) // Parsed: 100ms

	if cfg2.Timeout != cfg.Timeout {
		t.Fatalf("timeout mistmatch %v != %v", cfg2.Timeout, cfg.Timeout)
	}
}

func Test_UnmarshalJSON_Invalid(t *testing.T) {
	var d Duration
	err := json.Unmarshal([]byte(`"invalid"`), &d)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func Test_YAML_Duration(t *testing.T) {
	t.Log("*** test YAML Duration ***")
	cfg := Config{
		Timeout: Duration(1500 * time.Millisecond),
	}

	data, _ := yaml.Marshal(cfg)
	fmt.Print(string(data))

	var cfg2 Config
	yaml.Unmarshal(data, &cfg2)
	t.Logf("Parsed: %v\n", time.Duration(cfg2.Timeout)) // Parsed: 100ms

	if cfg2.Timeout != cfg.Timeout {
		t.Fatalf("timeout mistmatch %v != %v", cfg2.Timeout, cfg.Timeout)
	}
}

func Test_Parse(t *testing.T) {
	d, err := Parse("10ns")
	if err != nil {
		t.Fatalf("Parse(10ns) fail: %v", err)
	}
	want := Duration(10 * time.Nanosecond)
	if d != want {
		t.Fatalf("Parse(10s) return %v, want %v", d, want)
	}

	d = ParseOr("100ms", time.Second)
	want = Duration(100 * time.Millisecond)
	if d != want {
		t.Fatalf("ParseOr(100ms) return %v, want %v", d, want)
	}

	d = ParseOr("XXXXX", 10*time.Microsecond)
	want = Duration(10 * time.Microsecond)
	if d != want {
		t.Fatalf("ParseOr(XXX, 10us) return %v, want %v", d, want)
	}

	d = ParseOr("10_000", 100*time.Nanosecond)
	want = Duration(10 * time.Microsecond)
	if d != want {
		t.Fatalf("ParseOr(10_000, 100ns) return %v, want %v", d, want)
	}

	d = ParseOr("1e10", 0)
	want = Duration(10 * time.Second)
	if d != want {
		t.Fatalf("ParseOr(1e10, 0) return %v, want %v", d, want)
	}
}

// EOF: "duration_old_test.go"
