package cli

import "testing"

func TestInterruptContextSelection(t *testing.T) {
	for _, tc := range []struct {
		command       string
		stock, custom bool
	}{
		{"apply", true, true}, {"run", true, true},
		{"plan", false, true}, {"status", false, true},
		{"doctor", false, false}, {"version", false, false},
		{"init", false, false}, {"secret", false, false},
	} {
		o := options{command: tc.command}
		if o.needsInterruptContext(false) != tc.stock || o.needsInterruptContext(true) != tc.custom {
			t.Errorf("unexpected interrupt handling for %s", tc.command)
		}
		o.help = true
		if o.needsInterruptContext(false) || o.needsInterruptContext(true) {
			t.Errorf("%s --help should not install signal handlers", tc.command)
		}
	}
}
