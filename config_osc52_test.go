// File: "config_osc52_test.go"

package cterm

import "testing"

// Test_OSC52Policy - SPEC S3: политика deny|ask|allow, устаревший
// allow-osc52 читается как allow, неизвестное значение - deny (fail-closed).
// spec: S2
func Test_OSC52Policy(t *testing.T) {
	cases := []struct {
		osc52  string
		legacy *bool
		want   string
	}{
		{"", nil, "deny"},
		{"deny", nil, "deny"},
		{"ask", nil, "ask"},
		{"ALLOW", nil, "allow"},
		{"", boolPtr(true), "allow"},
		{"", boolPtr(false), "deny"},
		{"ask", boolPtr(true), "ask"}, // явная политика важнее
		{"bogus", nil, "deny"},
	}
	for _, c := range cases {
		tc := TerminalConfig{OSC52: c.osc52, AllowOSC52: c.legacy}
		if got := tc.OSC52Policy(); got != c.want {
			t.Errorf("OSC52Policy(%q, %v) = %q, want %q",
				c.osc52, c.legacy, got, c.want)
		}
	}
}

// Test_Validate_OSC52 - неизвестная политика отвергается, умолчание deny.
// spec: S2
func Test_Validate_OSC52(t *testing.T) {
	c := DefaultConfig()
	if got := c.Terminal.OSC52Policy(); got != "deny" {
		t.Errorf("default OSC52 = %q, want deny", got)
	}

	c.Terminal.OSC52 = "ask"
	if err := c.Validate(); err != nil {
		t.Errorf("ask: %v", err)
	}

	c.Terminal.OSC52 = "bogus"
	if err := c.Validate(); err == nil {
		t.Error("bogus policy must be rejected")
	}
}
