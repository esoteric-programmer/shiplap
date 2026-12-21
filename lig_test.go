package weasyprint

import (
	"math"
	"strconv"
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

// Lines with ligatures split between them or broken at morpheme
// boundaries (Auflage, Kaufleute), with italic corrections, are as wide
// as they were measured: no
// line runs out of its box, and text boxes are as wide as their glyphs.
func TestSplitLigatureBoundaries(t *testing.T) {
	text := "Die Auflage der Kaufleute offensteht im Schiffffahrtsbüro, wo Stofffluss, Hoffnung, Auffahrt, Schilfflöte, Pfiffikus, Briefträger, (<i>Kaufhof</i>) und offiziell auffällig hoffentlich (<i>Ausflüge</i>), <i>Dorffest</i>) und Einflussnahme stehen. "
	for _, lang := range []string{"de", "en"} {
		for w := 30; w <= 160; w += 3 {
			for _, align := range []string{"left", "justify"} {
				src := `<style>p{font:16px "DejaVu Serif";margin:0;hyphens:auto;width:` + strconv.Itoa(w) + `mm;text-align:` + align + `;-weasyprint-go-margin-protrusion:none}</style><p lang=` + lang + `>` + text + text + `</p>`
				doc, _ := render(t, src, nil)
				for _, p := range doc.lpages() {
					p.Box.Descendants(func(l *layout.Box) {
						if l.Kind != layout.KLine {
							return
						}
						right := l.X
						l.Descendants(func(b *layout.Box) {
							if b.Kind != layout.KText || b.Shaped == nil {
								return
							}
							right = math.Max(right, b.X+b.W)
							gw := 0.0
							for _, g := range b.Shaped.GlyphsInRange(b.Start, b.End) {
								adv := g.Advance
								if b.Expansion != 0 && b.Shaped.Runes[g.Start] != ' ' {
									adv *= b.Expansion
								}
								gw += adv
								for k := g.Start; k < g.End; k++ {
									if b.Shaped.Runes[k] == ' ' {
										gw += b.JustifySpacing
									}
								}
							}
							if b.Spec.Italic && b.W > gw+b.HyphenW && b.W < gw+b.HyphenW+5 {
								// (The italic correction.)
								return
							}
							if math.Abs(gw+b.HyphenW-b.W) > 0.05 {
								t.Errorf("%s %dmm %s: %q is %.2f wide, its glyphs %.2f", lang, w, align, b.AllText(), b.W, gw+b.HyphenW)
							}
						})
						if avail := float64(w) * 96 / 25.4; right-l.X > avail+0.05 {
							t.Errorf("%s %dmm %s: line of %.2f in %.2f", lang, w, align, right-l.X, avail)
						}
					})
				}
			}
		}
	}
}
