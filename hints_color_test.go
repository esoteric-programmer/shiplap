package shiplap

import "testing"

func TestLegacyColor(t *testing.T) {
	// HTML's rules for parsing a legacy color value.
	for in, want := range map[string]string{
		"#0000000":     "#000000",
		"#000000":      "#000000",
		"000000":       "#000000",
		"#0f0":         "#0f0",
		"Red":          "red",
		"chucknorris":  "#c00000",
		"crap":         "#c0a000",
		"#1234567890":  "#125690",
		"  #ffcc00  ":  "#ffcc00",
		"transparent":  "",
		"":             "",
		"#12":          "#010200",
		"rgb(1, 2, 3)": "#001000",
	} {
		if got := legacyColor(in); got != want {
			t.Errorf("legacyColor(%q) = %q, want %q", in, got, want)
		}
	}
}
