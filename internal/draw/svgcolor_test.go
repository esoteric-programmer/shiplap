package draw

import "testing"

func TestValidSVGValue(t *testing.T) {
	for _, c := range []struct {
		name, v string
		ok      bool
	}{
		{"fill", "#0000000", false}, {"fill", "#000", true}, {"fill", "red", true},
		{"fill", "none", true}, {"fill", "url(#g)", true}, {"fill", "url(#g) blue", true},
		{"fill", "url(#g) #12345", false}, {"stroke", "currentColor", true},
		{"stop-color", "nonsense", false}, {"stroke-width", "#0000000", true},
	} {
		if got := validSVGValue(c.name, c.v); got != c.ok {
			t.Errorf("%s: %q valid %v, want %v", c.name, c.v, got, c.ok)
		}
	}
}
