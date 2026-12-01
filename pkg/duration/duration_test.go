// File: "duration_test.go"

package duration

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/goccy/go-yaml"
)

// testConfig используется для проверки работы тегов сериализации
type testConfig struct {
	Timeout Duration `json:"timeout" yaml:"timeout"`
}

func Test_TD_Method(t *testing.T) {
	tests := []struct {
		name     string
		input    Duration
		expected time.Duration
	}{
		{"zero", Duration(0), 0},
		{"milliseconds", Duration(100 * time.Millisecond), 100 * time.Millisecond},
		{"seconds", Duration(5 * time.Second), 5 * time.Second},
		{"negative", Duration(-200 * time.Millisecond), -200 * time.Millisecond},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				if got := tt.input.TD(); got != tt.expected {
					t.Errorf("TD() = %v, want %v", got, tt.expected)
				}
			})
	}
}

func Test_TD_Func(t *testing.T) {
	tests := []struct {
		name     string
		input    time.Duration
		expected Duration
	}{
		{"zero", 0, Duration(0)},
		{"hours", 2 * time.Hour, Duration(2 * time.Hour)},
		{"microseconds", 50 * time.Microsecond, Duration(50 * time.Microsecond)},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				if got := TD(tt.input); got != tt.expected {
					t.Errorf("TD() = %v, want %v", got, tt.expected)
				}
			})
	}
}

func Test_MarshalJSON(t *testing.T) {
	tests := []struct {
		name  string
		input Duration
		want  string
	}{
		{"zero", Duration(0), `"0s"`},
		{"milliseconds", Duration(100 * time.Millisecond), `"100ms"`},
		{"seconds_float", Duration(1500 * time.Millisecond), `"1.5s"`},
		{"mixed", Duration(2*time.Minute + 30*time.Second), `"2m30s"`},
		{"negative", Duration(-500 * time.Millisecond), `"-500ms"`},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				data, err := json.Marshal(tt.input)
				if err != nil {
					t.Fatalf("MarshalJSON() error = %v", err)
				}
				if string(data) != tt.want {
					t.Errorf("MarshalJSON() = %s, want %s", data, tt.want)
				}
			})
	}
}

func Test_MarshalYAML(t *testing.T) {
	tests := []struct {
		name  string
		input Duration
		want  string
	}{
		{"zero", Duration(0), "0s\n"},
		{"milliseconds", Duration(100 * time.Millisecond), "100ms\n"},
		{"seconds_float", Duration(1500 * time.Millisecond), "1.5s\n"},
		{"mixed", Duration(2*time.Minute + 30*time.Second), "2m30s\n"},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				data, err := yaml.Marshal(tt.input)
				if err != nil {
					t.Fatalf("MarshalYAML() error = %v", err)
				}
				if string(data) != tt.want {
					t.Errorf("MarshalYAML() = %q, want %q", data, tt.want)
				}
			})
	}
}

func Test_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Duration
		wantErr bool
	}{
		{"string_ms", `"100ms"`, Duration(100 * time.Millisecond), false},
		{"string_s", `"1.5s"`, Duration(1500 * time.Millisecond), false},
		{"string_hm", `"2m30s"`, Duration(150 * time.Second), false},
		{"string_negative", `"-200ms"`, Duration(-200 * time.Millisecond), false},
		{"number_int", `5000000000`, Duration(5 * time.Second), false},
		{"number_float", `1.5e9`, Duration(1500 * time.Millisecond), false},
		{"number_zero", `0`, Duration(0), false},
		{"invalid_string", `"not-a-duration"`, 0, true},
		{"invalid_type", `{"foo":"bar"}`, 0, true},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				var d Duration
				err := json.Unmarshal([]byte(tt.input), &d)
				if (err != nil) != tt.wantErr {
					t.Errorf("UnmarshalJSON() error = %v, wantErr %v", err, tt.wantErr)
					return
				}
				if !tt.wantErr && d != tt.want {
					t.Errorf("UnmarshalJSON() = %v, want %v", d, tt.want)
				}
			})
	}
}

func Test_UnmarshalYAML(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Duration
		wantErr bool
	}{
		{"string_ms", "100ms", Duration(100 * time.Millisecond), false},
		{"string_s", "1.5s", Duration(1500 * time.Millisecond), false},
		{"string_hm", "2m30s", Duration(150 * time.Second), false},
		{"string_negative", "-200ms", Duration(-200 * time.Millisecond), false},
		{"number_int", "5000000000", Duration(5 * time.Second), false},
		{"number_float", "1.5e9", Duration(1500 * time.Millisecond), false},
		{"number_zero", "0", Duration(0), false},
		{"invalid_string", "invalid-duration", 0, true},
		{"invalid_type", "{}", 0, true},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				var d Duration
				err := yaml.Unmarshal([]byte(tt.input), &d)
				if (err != nil) != tt.wantErr {
					t.Errorf("UnmarshalYAML() error = %v, wantErr %v", err, tt.wantErr)
					return
				}
				if !tt.wantErr && d != tt.want {
					t.Errorf("UnmarshalYAML() = %v, want %v", d, tt.want)
				}
			})
	}
}

// Test_UnmarshalYAML_MockBranches закрывает ветки, которые невозможно вызвать
// через стандартный yaml.Unmarshal из-за особенностей парсера:
// - goccy/go-yaml всегда декодирует числа в float64 при target=any
// - ошибки декодирования отлавливаются библиотекой до вызова метода
func Test_UnmarshalYAML_MockBranches(t *testing.T) {
	t.Run(
		"unmarshal returns error", func(t *testing.T) {
			var d Duration
			expectedErr := errors.New("mock decode failed")
			mock := func(v any) error { return expectedErr }

			err := d.UnmarshalYAML(mock)
			if err != expectedErr {
				t.Errorf("expected %v, got %v", expectedErr, err)
			}
		})

	t.Run(
		"int64 input branch", func(t *testing.T) {
			var d Duration
			// Имитируем gopkg.in/yaml.v3, который декодирует целые числа как int64
			mock := func(v any) error {
				if ptr, ok := v.(*any); ok {
					*ptr = int64(5000000000) // 5s в наносекундах
					return nil
				}
				return fmt.Errorf("unexpected pointer type")
			}

			err := d.UnmarshalYAML(mock)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if d != Duration(5*time.Second) {
				t.Errorf("got %v, want %v", d.TD(), 5*time.Second)
			}
		})

	t.Run(
		"uint64 input branch", func(t *testing.T) {
			var d Duration
			// Имитируем парсер, декодирующий большие положительные числа как uint64
			mock := func(v any) error {
				if ptr, ok := v.(*any); ok {
					*ptr = uint64(5000000000)
					return nil
				}
				return fmt.Errorf("unexpected pointer type")
			}

			err := d.UnmarshalYAML(mock)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if d != Duration(5*time.Second) {
				t.Errorf("got %v, want %v", d.TD(), 5*time.Second)
			}
		})
}

func Test_RoundTrip_JSON(t *testing.T) {
	original := testConfig{
		Timeout: Duration(2*time.Minute + 45*time.Second + 123*time.Millisecond),
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var restored testConfig
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if restored.Timeout != original.Timeout {
		t.Errorf(
			"JSON roundtrip failed: got %v, want %v\nRaw JSON: %s",
			restored.Timeout, original.Timeout, string(data))
	}
}

func Test_RoundTrip_YAML(t *testing.T) {
	original := testConfig{
		Timeout: Duration(500 * time.Millisecond),
	}

	data, err := yaml.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var restored testConfig
	if err := yaml.Unmarshal(data, &restored); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if restored.Timeout != original.Timeout {
		t.Errorf(
			"YAML roundtrip failed: got %v, want %v\nRaw YAML:\n%s",
			restored.Timeout, original.Timeout, string(data))
	}
}

func Test_StructTags(t *testing.T) {
	cfg := testConfig{Timeout: Duration(1 * time.Second)}

	jsonData, _ := json.Marshal(cfg)
	if string(jsonData) != `{"timeout":"1s"}` {
		t.Errorf("JSON tag failed: got %s, want {\"timeout\":\"1s\"}", jsonData)
	}

	yamlData, _ := yaml.Marshal(cfg)
	if string(yamlData) != "timeout: 1s\n" {
		t.Errorf("YAML tag failed: got %q, want \"timeout: 1s\\n\"", yamlData)
	}
}

// EOF: "duration_test.go"
