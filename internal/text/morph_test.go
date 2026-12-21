package text

import (
	"testing"

	"github.com/esoteric-programmer/weasyprint-go/internal/fonts"
)

// ligatures returns the glyphs of a shaped text that stand for several
// characters, as strings.
func ligatures(sh *Shaped) []string {
	var out []string
	for _, g := range sh.Glyphs {
		if g.End-g.Start > 1 {
			out = append(out, string(sh.Runes[g.Start:g.End]))
		}
	}
	return out
}

func TestLigatureBoundaries(t *testing.T) {
	s := NewShaper(fonts.NewLibrary())
	spec := Spec{Families: []string{"DejaVu Serif"}, Weight: 400, Size: 16}
	plain := s.Shape("Auflage offen", spec)
	if len(ligatures(plain)) != 2 {
		t.Skipf("font without fl and ff ligatures: %v", ligatures(plain))
	}
	spec.Lang = "de"
	got := ligatures(s.Shape("Auflage offen Kaufleute fließen", spec))
	want := []string{"ff", "fl"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("German: ligatures %q, want %q", got, want)
	}
	spec.Lang = "en"
	got = ligatures(s.Shape("selfless office", spec))
	if len(got) != 1 || got[0] != "ffi" && got[0] != "ff" {
		t.Errorf("English: ligatures %q", got)
	}
}

func TestShapePartKeepsBoundaries(t *testing.T) {
	// The part of a word cut by a line break keeps the ligature
	// boundaries of the whole word, which its own text may not show.
	s := NewShaper(fonts.NewLibrary())
	spec := Spec{Families: []string{"DejaVu Serif"}, Weight: 400, Size: 16, Lang: "de"}
	if len(ligatures(s.Shape("offen", spec))) != 1 {
		t.Skip("font without ff ligature")
	}
	for _, w := range []string{"Kaufleute", "Auflage", "Schilfflöte", "Dorffest"} {
		whole := s.Shape(w, spec)
		if len(ligatures(whole)) != 0 && w != "Schilfflöte" {
			t.Errorf("%s: ligatures %q", w, ligatures(whole))
		}
		for start := 1; start < len(whole.Runes)-1; start++ {
			part := s.ShapePart(whole, start, len(whole.Runes))
			for _, l := range ligatures(part) {
				if w != "Schilfflöte" || l != "fl" {
					t.Errorf("%s from %d: ligature %q", w, start, l)
				}
			}
		}
	}
}
