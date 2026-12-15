package otl

import "testing"

func TestJoiningFormsContext(t *testing.T) {
	ain := []rune("ع")
	for _, c := range []struct {
		before, after string
		want          uint8
	}{
		{"", "", FormIsol},
		{"ع", "", FormFina},
		{"", "ع", FormInit},
		{"ع", "ع", FormMedi},
		{"ع\u064e", "\u064eع", FormMedi}, // transparent marks are skipped
		{"ا", "", FormIsol},              // alef does not join to the left
		{"ع\u200c", "", FormIsol},        // ZWNJ breaks joining
	} {
		if got := JoiningFormsContext([]rune(c.before), ain, []rune(c.after))[0]; got != c.want {
			t.Errorf("%q|ع|%q: form %d, want %d", c.before, c.after, got, c.want)
		}
	}
}
