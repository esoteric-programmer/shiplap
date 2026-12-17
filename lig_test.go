package weasyprint

import (
	"math"
	"testing"

	"github.com/esoteric-programmer/weasyprint-go/internal/layout"
)

func textBoxes(doc *Document) []*layout.Box {
	var texts []*layout.Box
	for _, p := range doc.lpages() {
		p.Box.Descendants(func(b *layout.Box) {
			if b.Kind == layout.KText {
				texts = append(texts, b)
			}
		})
	}
	return texts
}

// A ligature split by a hyphenation point is shaped again on each line,
// like Pango does: each line gets its part, with its width.
func TestSplitLigature(t *testing.T) {
	style := `<style>p { font: 20px "DejaVu Serif"; margin: 0 }</style>`
	doc, _ := render(t, style+`<p>offensteht</p>`, nil)
	whole := textBoxes(doc)
	lig := func(b *layout.Box) bool {
		for _, g := range b.Shaped.GlyphsInRange(b.Start, b.End) {
			if g.End-g.Start > 1 {
				return true
			}
		}
		return false
	}
	if len(whole) != 1 || !lig(whole[0]) || whole[0].Shaped.Glyphs[0].Face.Info.Families[0] != "dejavu serif" {
		t.Skip("DejaVu Serif with its ff ligature is not available")
	}
	doc, _ = render(t, style+`<p lang=de style="hyphens: auto; width: 45px">offensteht</p>`, nil)
	texts := textBoxes(doc)
	if len(texts) < 2 || texts[0].AllText() != "of" || texts[1].AllText() != "fen" {
		t.Fatalf("%d lines", len(texts))
	}
	if lig(texts[0]) || lig(texts[1]) {
		t.Error("a line keeps the split ligature")
	}
	for _, b := range texts[:2] {
		w := 0.0
		for _, g := range b.Shaped.GlyphsInRange(b.Start, b.End) {
			w += g.Advance
		}
		if math.Abs(w+b.HyphenW-b.W) > 0.01 {
			t.Errorf("%q is %v wide, its glyphs %v", b.AllText(), b.W, w+b.HyphenW)
		}
	}
}
