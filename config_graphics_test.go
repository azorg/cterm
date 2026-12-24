// File: "config_graphics_test.go"

package cterm

import "testing"

// Test_GraphicsPolicy - SPEC IMG: политика terminal.graphics all|off|список,
// пустое значение - all, неизвестное - off (fail-closed).
// spec: REQ-IMG-003
func Test_GraphicsPolicy(t *testing.T) {
	cases := []struct {
		g    string
		want string
	}{
		{"", "all"},
		{"all", "all"},
		{"off", "off"},
		{"sixel", "sixel"},
		{"KITTY", "kitty"},
		{"iterm2", "iterm2"},
		{"sixel,kitty", "sixel,kitty"},
		{"bogus", "off"},
	}
	for _, c := range cases {
		tc := TerminalConfig{Graphics: c.g}
		if got := tc.GraphicsPolicy(); got != c.want {
			t.Errorf("GraphicsPolicy(%q) = %q, want %q", c.g, got, c.want)
		}
	}
}

// Test_Validate_Graphics - неизвестная политика отвергается, умолчание all.
// spec: REQ-IMG-003
func Test_Validate_Graphics(t *testing.T) {
	c := DefaultConfig()
	if got := c.Terminal.GraphicsPolicy(); got != "all" {
		t.Errorf("default graphics = %q, want all", got)
	}
	if err := c.Validate(); err != nil {
		t.Errorf("default validate: %v", err)
	}
	c.Terminal.Graphics = "sixel,iterm2"
	if err := c.Validate(); err != nil {
		t.Errorf("list validate: %v", err)
	}
	c.Terminal.Graphics = "bogus"
	if err := c.Validate(); err == nil {
		t.Error("bogus graphics policy must be rejected")
	}
}
