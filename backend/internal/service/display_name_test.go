package service

import "testing"

func TestDefaultDisplayName(t *testing.T) {
	if got := defaultDisplayName("  Sahil Kumar "); got == nil || *got != "Sahil Kumar" {
		t.Errorf("got %v, want Sahil Kumar", got)
	}
	for _, n := range []string{"", "   ", "+91 98765 43210"} {
		if got := defaultDisplayName(n); got != nil {
			t.Errorf("defaultDisplayName(%q) = %q, want nil", n, *got)
		}
	}
}
